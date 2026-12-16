package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestManagedFactoryPolicyResolvesSharedCatalogAndLimits(t *testing.T) {
	policy, err := LoadFactoryPolicy(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if policy.ID != "factory-v1" || policy.Revision != 1 || len(policy.Digest) != 64 || policy.BudgetLimits.DefaultRepairIterations != 2 {
		t.Fatal("factory policy lost its version or finite defaults")
	}
	if policy.EvidenceRules.IndependentReview != "when_required" || policy.EvidenceRules.Verification != "exact_candidate_required_for_code" {
		t.Fatal("optional review must not replace candidate verification")
	}
	catalog, err := LoadCompositionCatalog(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, resource := range catalog.Resources {
		binding, found := policy.PhaseBindings[resource.Contract.ID]
		if slices.Contains(resource.Contract.Effects, "qualification_canary") {
			if found {
				t.Fatal("ordinary factory policy includes qualification authority")
			}
			continue
		}
		if !found || binding.ID != resource.Contract.ID || binding.Digest != resource.Contract.Digest {
			t.Fatal("factory policy lost a shared phase pin")
		}
	}
}

func TestFactoryPolicyRejectsInventedOrUnboundedConfiguration(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repositoryRoot(t), "config/workflow/factory-policy.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"unknown", "wrong_version", "unknown_entry", "legacy_modes", "disable_review", "unbounded", "wrong_pin", "qualification_phase"} {
		t.Run(name, func(t *testing.T) {
			var doc map[string]any
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			switch name {
			case "unknown":
				doc["approved"] = true
			case "wrong_version":
				doc["schema_version"] = 2
			case "unknown_entry":
				compositionMap(doc["entries"])["shell"] = compositionMap(doc["entries"])["new_work"]
			case "legacy_modes":
				doc["mode_bindings"] = map[string]any{}
			case "disable_review":
				doc["evidence_rules"].(map[string]any)["independent_review"] = "never"
			case "unbounded":
				compositionMap(doc["budget_limits"])["max_activations"] = 0
			case "wrong_pin":
				compositionMap(compositionMap(doc["phase_bindings"])["assess"])["digest"] = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			case "qualification_phase":
				catalog, err := LoadCompositionCatalog(repositoryRoot(t))
				if err != nil {
					t.Fatal(err)
				}
				for _, resource := range catalog.Resources {
					if resource.Contract.ID == "qualify-native" {
						compositionMap(doc["phase_bindings"])["qualify-native"] = map[string]any{"id": "qualify-native", "digest": resource.Contract.Digest}
					}
				}
			}
			if _, err := ParseFactoryPolicy(repositoryRoot(t), mustJSON(t, doc)); err == nil {
				t.Fatal("invalid managed policy accepted")
			}
		})
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
