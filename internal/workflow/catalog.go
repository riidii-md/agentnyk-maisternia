package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/riidii-md/agentnyk-maisternia/internal/configurator"
)

const compositionCatalogPath = "config/workflow/composition-catalog.json"

// CompositionCatalog supplies pinned resources and optional starting sequences.
// It is not an adopted graph, execution profile or permission to invoke a phase.
type CompositionCatalog struct {
	SchemaVersion int                  `json:"schema_version"`
	Resources     []CatalogResource    `json:"resources"`
	Defaults      []DefaultComposition `json:"defaults"`
}

type CatalogResource struct {
	SourceResource string           `json:"source_resource"`
	SourceDigest   string           `json:"source_digest,omitempty"`
	Contract       ResourceContract `json:"contract"`
}

type DefaultComposition struct {
	ID        string   `json:"id"`
	TaskTypes []string `json:"task_types"`
	Resources []string `json:"resources"`
}

func LoadCompositionCatalog(repoRoot string) (CompositionCatalog, error) {
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		return CompositionCatalog{}, err
	}
	path := filepath.Join(root, filepath.FromSlash(compositionCatalogPath))
	if link, err := firstSymlink(root, path); err != nil || link != "" {
		return CompositionCatalog{}, fmt.Errorf("catalog path must not traverse symlinks")
	}
	document, data, err := loadCompositionDocument(path, maxConfigurationSize)
	if err != nil {
		return CompositionCatalog{}, err
	}
	var catalog CompositionCatalog
	if err := decodeStrictJSON(data, &catalog); err != nil {
		return CompositionCatalog{}, fmt.Errorf("invalid catalog fields")
	}
	object, ok := document.(map[string]any)
	if !ok || catalog.SchemaVersion != 1 || len(catalog.Resources) == 0 || len(catalog.Resources) > 256 || len(catalog.Defaults) == 0 || len(catalog.Defaults) > 64 {
		return CompositionCatalog{}, fmt.Errorf("invalid catalog shape")
	}
	definitions, ok := object["resources"].([]any)
	if !ok {
		return CompositionCatalog{}, fmt.Errorf("invalid catalog resources")
	}
	manifest, err := configurator.LoadManifest(root, "config/manifest.json")
	if err != nil {
		return CompositionCatalog{}, fmt.Errorf("resolve catalog manifest: %w", err)
	}
	sources := make(map[string]string, len(manifest.Resources))
	for _, resource := range manifest.Resources {
		sources[resource.ID] = resource.Source
	}
	schema, err := compileCompositionSchema(root, "#/$defs/resource")
	if err != nil {
		return CompositionCatalog{}, err
	}
	seen := map[string]bool{}
	for i := range catalog.Resources {
		entry := &catalog.Resources[i]
		definition, ok := definitions[i].(map[string]any)
		if !ok {
			return CompositionCatalog{}, fmt.Errorf("invalid catalog resource")
		}
		contract, ok := definition["contract"].(map[string]any)
		if !ok {
			return CompositionCatalog{}, fmt.Errorf("invalid catalog descriptor")
		}
		_, suppliedDigest := contract["digest"]
		_, suppliedSource := definition["source_digest"]
		if suppliedDigest || suppliedSource || seen[entry.Contract.ID] || !namePattern.MatchString(entry.SourceResource) || entry.Contract.Kind == "subflow" {
			return CompositionCatalog{}, fmt.Errorf("catalog needs unique unpinned phase/skill definitions")
		}
		seen[entry.Contract.ID] = true
		source, found := sources[entry.SourceResource]
		if !found {
			return CompositionCatalog{}, fmt.Errorf("catalog source is absent from manifest")
		}
		path := filepath.Join(root, filepath.FromSlash(source))
		if link, err := firstSymlink(root, path); err != nil || link != "" {
			return CompositionCatalog{}, fmt.Errorf("catalog source path must not traverse symlinks")
		}
		content, err := readBoundedRegularFile(path, maxConfigurationSize)
		if err != nil {
			return CompositionCatalog{}, fmt.Errorf("read catalog source: %w", err)
		}
		digest := sha256.Sum256(content)
		entry.SourceDigest = hex.EncodeToString(digest[:])
		// Pin the descriptor as well as its source. An effect/acceptance change
		// must invalidate the same resource even when prompt bytes are unchanged.
		entry.Contract.Digest, err = compositionDigest(map[string]any{"source_digest": entry.SourceDigest, "contract": contract})
		if err != nil {
			return CompositionCatalog{}, err
		}
		encoded, err := json.Marshal(entry.Contract)
		if err != nil {
			return CompositionCatalog{}, fmt.Errorf("invalid catalog resource")
		}
		var resolved any
		if err := json.Unmarshal(encoded, &resolved); err != nil || schema.Validate(resolved) != nil {
			return CompositionCatalog{}, fmt.Errorf("invalid catalog resource contract")
		}
	}
	defaults := map[string]bool{}
	for _, recipe := range catalog.Defaults {
		if !namePattern.MatchString(recipe.ID) || defaults[recipe.ID] || len(recipe.TaskTypes) == 0 || len(recipe.TaskTypes) > 5 || len(recipe.Resources) == 0 || len(recipe.Resources) > 256 {
			return CompositionCatalog{}, fmt.Errorf("invalid default composition")
		}
		defaults[recipe.ID] = true
		types, stages := map[string]bool{}, map[string]bool{}
		for _, taskType := range recipe.TaskTypes {
			if types[taskType] || !slices.Contains([]string{"change", "review", "research", "report_only", "operation"}, taskType) {
				return CompositionCatalog{}, fmt.Errorf("invalid default task type")
			}
			types[taskType] = true
		}
		for _, id := range recipe.Resources {
			if !seen[id] || stages[id] {
				return CompositionCatalog{}, fmt.Errorf("default composition has unresolved or repeated resources")
			}
			stages[id] = true
			if !types["report_only"] && !types["research"] {
				continue
			}
			for _, resource := range catalog.Resources {
				if resource.Contract.ID == id && (slices.Contains(resource.Contract.Effects, "workspace_write") || slices.Contains(resource.Contract.Effects, "publication")) {
					return CompositionCatalog{}, fmt.Errorf("read-only default contains mutation")
				}
			}
		}
	}
	return catalog, nil
}
