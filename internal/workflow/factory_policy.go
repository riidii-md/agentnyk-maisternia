package workflow

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/riidii-md/agentnyk-maisternia/internal/configurator"
)

const factoryPolicyPath = "config/workflow/factory-policy.json"
const factoryPolicySchemaPath = "config/schema/factory-policy.schema.json"

// FactoryPolicy is a managed ceiling over run choices, never a launch grant or
// a backend/model eligibility claim. Pins resolve against the shared catalog.
type FactoryPolicy struct {
	SchemaVersion int                           `json:"schema_version"`
	ID            string                        `json:"id"`
	Revision      int                           `json:"revision"`
	Entries       map[string]FactoryEntryPolicy `json:"entries"`
	PhaseBindings map[string]PinnedReference    `json:"phase_bindings"`

	RequiredCapabilities []string             `json:"required_capabilities"`
	EvidenceRules        FactoryEvidenceRules `json:"evidence_rules"`
	BudgetLimits         FactoryBudgetLimits  `json:"budget_limits"`
	Digest               string               `json:"-"`
}
type FactoryEntryPolicy struct {
	Command             string   `json:"command"`
	DefaultCompositions []string `json:"default_compositions"`
	RepairClasses       []string `json:"repair_classes"`
	PublicationClasses  []string `json:"publication_classes"`
}
type FactoryEvidenceRules struct {
	InitialAcceptance string `json:"initial_acceptance"`
	PhaseAcceptance   string `json:"phase_acceptance"`
	IndependentReview string `json:"independent_review"`
	Verification      string `json:"verification"`
	Publication       string `json:"publication"`
	Reuse             string `json:"reuse"`
}
type FactoryBudgetLimits struct {
	DefaultRepairIterations  int      `json:"default_repair_iterations"`
	MaxRepairIterations      int      `json:"max_repair_iterations"`
	MaxActivations           int      `json:"max_activations"`
	MaxGraphRevisions        int      `json:"max_graph_revisions"`
	MaxLoopIterations        int      `json:"max_loop_iterations"`
	MaxConcurrency           int      `json:"max_concurrency"`
	MaxAttemptsPerOccurrence int      `json:"max_attempts_per_occurrence"`
	MaxModelMicroUSD         int64    `json:"max_model_micro_usd"`
	MaxInvocationMicroUSD    int64    `json:"max_invocation_micro_usd"`
	MaxTurns                 int      `json:"max_turns"`
	MaxInvocationSeconds     int      `json:"max_invocation_seconds"`
	Assurances               []string `json:"assurances"`
	DefaultAssurance         string   `json:"default_assurance"`
}

func FactoryPolicyPresent(repoRoot string) (bool, error) {
	present := []bool{}
	for _, relative := range []string{factoryPolicyPath, factoryPolicySchemaPath} {
		path := filepath.Join(repoRoot, filepath.FromSlash(relative))
		if link, err := firstSymlink(repoRoot, path); err != nil || link != "" {
			return false, fmt.Errorf("factory policy path must not traverse symlinks")
		}
		exists, err := regularFileExists(path)
		if err != nil {
			return false, err
		}
		present = append(present, exists)
	}
	if present[0] != present[1] {
		return false, fmt.Errorf("factory policy and schema must be added together")
	}
	return present[0], nil
}

func LoadFactoryPolicy(repoRoot string) (FactoryPolicy, error) {
	path := filepath.Join(repoRoot, filepath.FromSlash(factoryPolicyPath))
	if link, err := firstSymlink(repoRoot, path); err != nil || link != "" {
		return FactoryPolicy{}, fmt.Errorf("factory policy path must not traverse symlinks")
	}
	_, data, err := loadCompositionDocument(path, maxConfigurationSize)
	if err != nil {
		return FactoryPolicy{}, err
	}
	return ParseFactoryPolicy(repoRoot, data)
}

func ValidateFactoryPolicy(repoRoot, path string) error {
	_, data, err := loadCompositionDocument(path, maxConfigurationSize)
	if err != nil {
		return err
	}
	_, err = ParseFactoryPolicy(repoRoot, data)
	return err
}

func ParseFactoryPolicy(repoRoot string, data []byte) (FactoryPolicy, error) {
	var policy FactoryPolicy
	document, _, err := parseCompositionDocument(data, maxConfigurationSize)
	if err != nil {
		return policy, err
	}
	schema, err := compileWorkflowSchema(repoRoot, factoryPolicySchemaPath, "factory policy", "")
	if err != nil {
		return policy, err
	}
	if err := schema.Validate(document); err != nil {
		return policy, fmt.Errorf("factory policy schema validation failed")
	}
	if err := decodeStrictJSON(data, &policy); err != nil {
		return FactoryPolicy{}, fmt.Errorf("invalid factory policy fields")
	}
	catalog, err := LoadCompositionCatalog(repoRoot)
	if err != nil {
		return FactoryPolicy{}, err
	}
	resources := map[string]ResourceContract{}
	for _, resource := range catalog.Resources {
		resources[resource.Contract.ID] = resource.Contract
	}
	if len(policy.PhaseBindings) == 0 {
		return FactoryPolicy{}, fmt.Errorf("factory policy needs shared phase references")
	}
	for name, binding := range policy.PhaseBindings {
		resource, found := resources[binding.ID]
		if !found || name != binding.ID || resource.Digest != binding.Digest || slices.Contains(resource.Effects, "qualification_canary") {
			return FactoryPolicy{}, fmt.Errorf("factory policy shared phase pin is unavailable or changed")
		}
	}
	defaults := map[string]bool{}
	for _, recipe := range catalog.Defaults {
		defaults[recipe.ID] = true
	}
	manifest, err := configurator.LoadManifest(repoRoot, "config/manifest.json")
	if err != nil {
		return FactoryPolicy{}, err
	}
	commands := map[string]bool{}
	for _, resource := range manifest.Resources {
		commands[resource.ID] = true
	}
	for id, entry := range policy.Entries {
		expected := map[string]string{"new_work": "work-factory-start", "pr_review": "work-factory-pr-review"}[id]
		if expected == "" || entry.Command != expected || !commands[entry.Command] {
			return FactoryPolicy{}, fmt.Errorf("factory entry command is not its canonical managed binding")
		}
		for _, id := range entry.DefaultCompositions {
			if !defaults[id] {
				return FactoryPolicy{}, fmt.Errorf("factory default composition is unavailable")
			}
		}
	}
	if policy.BudgetLimits.DefaultRepairIterations > policy.BudgetLimits.MaxRepairIterations || policy.BudgetLimits.MaxInvocationMicroUSD > policy.BudgetLimits.MaxModelMicroUSD || !slices.Contains(policy.BudgetLimits.Assurances, policy.BudgetLimits.DefaultAssurance) {
		return FactoryPolicy{}, fmt.Errorf("factory policy budget limits are inconsistent")
	}
	policy.Digest, err = compositionDigest(document)
	return policy, err
}
