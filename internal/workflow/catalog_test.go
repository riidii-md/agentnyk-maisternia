package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCompositionCatalogPinsSourceAndResourceSemantics(t *testing.T) {
	catalog, err := LoadCompositionCatalog(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if catalog.SchemaVersion != 1 || len(catalog.Resources) == 0 || len(catalog.Defaults) < 3 {
		t.Fatal("missing catalog/default compositions")
	}
	seen := map[string]bool{}
	for _, resource := range catalog.Resources {
		if seen[resource.Contract.ID] {
			t.Fatal("duplicate resource")
		}
		seen[resource.Contract.ID] = true
		if len(resource.Contract.Digest) != 64 || len(resource.SourceDigest) != 64 {
			t.Fatal("missing source/contract pin")
		}
		if resource.Contract.Digest == resource.SourceDigest {
			t.Fatal("descriptor semantics were not included in the pin")
		}
	}
	for _, recipe := range catalog.Defaults {
		if recipe.ID == "change" {
			i := slices.Index(recipe.Resources, "change-review")
			if i < 1 || recipe.Resources[i-1] != "verify" || i+1 >= len(recipe.Resources) || recipe.Resources[i+1] != "result" {
				t.Fatal("change requires a passive full report after verification and before its summary")
			}
		}
		if recipe.ID != "change" && slices.Contains(recipe.Resources, "change-review") {
			t.Fatal("change report leaked into unrelated recipe")
		}
		if recipe.ID == "change" && slices.Contains(recipe.Resources, "review") {
			t.Fatal("optional review was inserted into every change by default")
		}
		if recipe.ID == "pr-report" && !slices.Contains(recipe.Resources, "review") {
			t.Fatal("PR report lost its requested review")
		}
		if len(recipe.Resources) == 0 {
			t.Fatal("empty default")
		}
		for _, id := range recipe.Resources {
			if !seen[id] {
				t.Fatalf("unresolved default %s", id)
			}
		}
		if slices.Contains(recipe.TaskTypes, "report_only") || slices.Contains(recipe.TaskTypes, "research") {
			for _, id := range recipe.Resources {
				for _, r := range catalog.Resources {
					if r.Contract.ID == id && (slices.Contains(r.Contract.Effects, "workspace_write") || slices.Contains(r.Contract.Effects, "publication")) {
						t.Fatal("read-only default includes a mutator")
					}
				}
			}
		}
	}
	root := catalogFixture(t)
	before, err := LoadCompositionCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "config/workflow/phases/synthetic.md")
	if err := os.WriteFile(path, []byte("Changed synthetic phase\n"), 0600); err != nil {
		t.Fatal(err)
	}
	after, err := LoadCompositionCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("Changed synthetic phase\n"))
	if after.Resources[0].SourceDigest != hex.EncodeToString(digest[:]) || before.Resources[0].Contract.Digest == after.Resources[0].Contract.Digest {
		t.Fatal("changed phase retained its resource pin")
	}
}

func TestQualificationResourceCannotSupplyOrdinaryFactoryEffects(t *testing.T) {
	catalog, err := LoadCompositionCatalog(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, resource := range catalog.Resources {
		if resource.Contract.ID != "qualify-native" {
			continue
		}
		v := resource.Contract
		if resource.SourceResource != "work-native-qualification" || v.Kind != "phase" || v.Role != "worker" || len(v.Inputs) != 0 || len(v.Capabilities) != 0 || len(v.Effects) != 2 || !slices.Contains(v.Effects, "qualification_canary") || !slices.Contains(v.Effects, "artifact_write") {
			t.Fatal("qualification recipe exposes ordinary work or unbounded inputs")
		}
		for _, recipe := range catalog.Defaults {
			if slices.Contains(recipe.Resources, v.ID) {
				t.Fatal("ordinary default composition includes qualification authority")
			}
		}
		return
	}
	t.Fatal("missing fixed qualification resource")
}

func TestCompositionCatalogRejectsUnsafeOrUnresolvedDefinitions(t *testing.T) {
	for _, name := range []string{"unknown_source", "duplicate", "invented_pin", "unknown_default", "unsafe_source", "symlink_source", "duplicate_json", "unknown_field"} {
		t.Run(name, func(t *testing.T) {
			root := catalogFixture(t)
			path := filepath.Join(root, "config/workflow/composition-catalog.json")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var doc map[string]any
			if err := json.Unmarshal(data, &doc); err != nil {
				t.Fatal(err)
			}
			resources := doc["resources"].([]any)
			switch name {
			case "unknown_source":
				compositionMap(resources[0])["source_resource"] = "missing"
			case "duplicate":
				doc["resources"] = append(resources, resources[0])
			case "invented_pin":
				compositionMap(compositionMap(resources[0])["contract"])["digest"] = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			case "unknown_default":
				compositionMap(doc["defaults"].([]any)[0])["resources"] = []string{"missing"}
			case "unsafe_source":
				manifest := `{"schema_version":1,"resources":[{"id":"synthetic-phase","source":"../outside.md","targets":[{"agent":"codex","path":".codex/prompts/synthetic.md"}]}]}`
				if err := os.WriteFile(filepath.Join(root, "config/manifest.json"), []byte(manifest), 0600); err != nil {
					t.Fatal(err)
				}
			case "symlink_source":
				path := filepath.Join(root, "config/workflow/phases/synthetic.md")
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(t.TempDir(), "absent"), path); err != nil {
					t.Fatal(err)
				}
			case "unknown_field":
				doc["approved"] = true
			}
			data, err = json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if name == "duplicate_json" {
				data = append([]byte(`{"schema_version":1,`), data[1:]...)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadCompositionCatalog(root); err == nil {
				t.Fatal("unsafe catalog passed")
			}
		})
	}
}

func TestManagedCatalogConnectsCodeCandidateToIndependentJobVerification(t *testing.T) {
	root := repositoryRoot(t)
	catalog, err := LoadCompositionCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	resources := map[string]ResourceContract{}
	for _, resource := range catalog.Resources {
		resources[resource.Contract.ID] = resource.Contract
	}
	producer, verifier := resources["implement"], resources["verify"]
	var output, input string
	for _, port := range producer.Outputs {
		if port.Type == "candidate" {
			if output != "" {
				t.Fatal("code producer has ambiguous candidate outputs")
			}
			output = port.Name
		}
	}
	if len(verifier.Inputs) == 1 && verifier.Inputs[0].Type == "candidate" {
		input = verifier.Inputs[0].Name
	}
	if output == "" || input == "" {
		t.Fatal("managed implementation and verification phases cannot bind an exact code candidate")
	}
	if verifier.Role != "verifier" || verifier.Independence != "candidate_author" || slices.Contains(verifier.Effects, "model_call") || slices.Contains(verifier.Effects, "workspace_write") {
		t.Fatal("candidate verification must be an independent non-model check")
	}
	data, err := os.ReadFile(filepath.Join(root, "internal/workflow/testdata/composition-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var proposal map[string]any
	if err := json.Unmarshal(data, &proposal); err != nil {
		t.Fatal(err)
	}
	proposal["resources"] = []ResourceContract{producer, verifier}
	policy := compositionMap(proposal["control_policy"])
	policy["delivery"] = map[string]string{}
	digest, err := compositionDigest(policy)
	if err != nil {
		t.Fatal(err)
	}
	graph := compositionMap(proposal["graph"])
	graph["control_policy_digest"] = digest
	graph["body"] = GraphBody{
		Nodes: []GraphNode{
			{ID: "implement", Kind: "phase", DependsOn: []string{}, Resource: producer.ID, ResourceDigest: producer.Digest, Execution: &NodeExecution{Kind: "agent", Name: "Implement candidate"}},
			{ID: "verify", Kind: "phase", DependsOn: []string{"implement"}, Resource: verifier.ID, ResourceDigest: verifier.Digest, InputBindings: map[string]string{input: "implement:" + output}, Execution: &NodeExecution{Kind: "job", Name: "Verify exact candidate"}},
		},
		CompletionTargets: []string{"verify"},
	}
	path := filepath.Join(t.TempDir(), "managed-candidate-flow.json")
	if err := os.WriteFile(path, mustJSON(t, proposal), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadComposition(root, path); err != nil {
		t.Fatalf("managed descriptors cannot compose the code-verification path: %v", err)
	}
}

func catalogFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, path := range []string{"config/schema", "config/workflow/phases"} {
		if err := os.MkdirAll(filepath.Join(root, path), 0700); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := os.ReadFile(filepath.Join(repositoryRoot(t), compositionSchemaPath))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		compositionSchemaPath:                      schema,
		"config/workflow/phases/synthetic.md":      []byte("Synthetic phase\n"),
		"config/manifest.json":                     []byte(`{"schema_version":1,"resources":[{"id":"synthetic-phase","source":"config/workflow/phases/synthetic.md","targets":[{"agent":"codex","path":".codex/prompts/synthetic.md"}]}]}`),
		"config/workflow/composition-catalog.json": []byte(`{"schema_version":1,"resources":[{"source_resource":"synthetic-phase","contract":{"id":"synthetic","kind":"phase","role":"deterministic","independence":"none","inputs":[],"outputs":[{"name":"result","type":"result"}],"acceptance":["synthetic_pass"],"capabilities":[],"effects":["artifact_write"]}}],"defaults":[{"id":"synthetic","task_types":["report_only"],"resources":["synthetic"]}]}`),
	}
	for path, data := range files {
		if err := os.WriteFile(filepath.Join(root, path), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
