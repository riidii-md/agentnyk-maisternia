package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

const canaryTextForTest = "Reply exactly TATAMI_CANARY_OK. Do not use tools, delegate, or access project files.\n"

func qualificationContractDocument(t *testing.T) map[string]any {
	t.Helper()
	v := runContractDocument(t)
	v["intent"] = "qualification"
	v["user_intent"] = "Measure one synthetic native model canary"
	v["eligibility_policy"] = map[string]any{"id": "provider-eligibility-v1", "revision": 1, "digest": repeatHex("a")}
	v["requested_targets"] = []any{map[string]any{"os": "macos", "cpu": "arm64"}}
	v["resource_digests"] = []string{repeatHex("d")}
	v["grants"] = map[string]any{"actions": []string{"qualification_canary", "artifact_write"}, "repair_classes": []string{}, "publication_classes": []string{}, "integration_profiles": []string{}, "execution_profiles": []string{repeatHex("e")}, "model_routes": []string{repeatHex("f")}}
	v["limits"] = map[string]any{"max_activations": 1, "max_graph_revisions": 1, "max_attempts_per_occurrence": 1, "max_loop_iterations": 1, "max_concurrency": 1}
	v["budget"] = map[string]any{"assurance": "qualification_candidate", "max_model_micro_usd": 100000, "max_invocation_micro_usd": 100000, "max_concurrent_model_calls": 1, "max_turns": 1, "max_invocation_seconds": 60, "estimated_overshoot_acknowledged": true}
	policy := compositionMap(v["control_policy"])
	policy["human_involvement"], policy["graph_adoption"] = "supervised", "human"
	policy["human_checkpoints"], policy["adaptation_triggers"], policy["repeat_rules"] = []string{}, []string{}, []any{}
	policy["review_cadence"] = map[string]any{"repair_batches": 0, "recheck": "focused"}
	policy["delivery"] = map[string]any{"qualification": "chat"}
	digest, err := compositionDigest(policy)
	if err != nil {
		t.Fatal(err)
	}
	v["control_policy_digest"] = digest
	sum := sha256.Sum256([]byte(canaryTextForTest))
	v["qualification_scope"] = map[string]any{
		"kind": "native-model-canary-v1", "max_calls": 1, "prompt_digest": hex.EncodeToString(sum[:]), "recipe_digest": repeatHex("1"), "auth_source_digest": repeatHex("b"),
		"account_use_authorized": true, "unproven_accounting_acknowledged": true,
		"selection": map[string]any{"provider": "claude", "product": "claude_code", "interface": "cli_headless", "native_version": "2.1.332", "auth_method": "provider_login", "account_scope": "synthetic-owner-account", "use": "factory_worker", "deployment": "personal_local", "route_digest": repeatHex("f"), "profile_digest": repeatHex("e"), "model": "explicit-synthetic-model"},
	}
	return v
}

func repeatHex(char string) string {
	var value string
	for range 64 {
		value += char
	}
	return value
}

func TestQualificationContractIsClosedAndSeparateFromFactory(t *testing.T) {
	for _, tc := range []struct {
		name    string
		invalid bool
		mutate  func(map[string]any)
	}{
		{"one closed canary", false, func(map[string]any) {}},
		{"missing scope", true, func(v map[string]any) { delete(v, "qualification_scope") }},
		{"ordinary intent", true, func(v map[string]any) { v["intent"] = "report_only" }},
		{"normal model authority", true, func(v map[string]any) {
			compositionMap(v["grants"])["actions"] = []string{"model_call", "qualification_canary"}
		}},
		{"repair authority", true, func(v map[string]any) {
			compositionMap(v["grants"])["actions"] = []string{"qualification_canary", "repair"}
		}},
		{"missing canary authority", true, func(v map[string]any) { compositionMap(v["grants"])["actions"] = []string{"artifact_write"} }},
		{"ordinary assurance", true, func(v map[string]any) { compositionMap(v["budget"])["assurance"] = "estimated_stop" }},
		{"unaccepted overshoot", true, func(v map[string]any) { compositionMap(v["budget"])["estimated_overshoot_acknowledged"] = false }},
		{"unaccepted accounting", true, func(v map[string]any) {
			compositionMap(v["qualification_scope"])["unproven_accounting_acknowledged"] = false
		}},
		{"account declaration absent", true, func(v map[string]any) { compositionMap(v["qualification_scope"])["account_use_authorized"] = false }},
		{"arbitrary prompt", true, func(v map[string]any) { compositionMap(v["qualification_scope"])["prompt_digest"] = repeatHex("a") }},
		{"second call", true, func(v map[string]any) { compositionMap(v["qualification_scope"])["max_calls"] = 2 }},
		{"retry", true, func(v map[string]any) { compositionMap(v["limits"])["max_attempts_per_occurrence"] = 2 }},
		{"second activation", true, func(v map[string]any) { compositionMap(v["limits"])["max_activations"] = 2 }},
		{"long deadline", true, func(v map[string]any) { compositionMap(v["budget"])["max_invocation_seconds"] = 121 }},
		{"second turn", true, func(v map[string]any) { compositionMap(v["budget"])["max_turns"] = 2 }},
		{"large target", true, func(v map[string]any) {
			b := compositionMap(v["budget"])
			b["max_model_micro_usd"], b["max_invocation_micro_usd"] = 1000001, 1000001
		}},
		{"pooled allocation", true, func(v map[string]any) { compositionMap(v["budget"])["max_model_micro_usd"] = 200000 }},
		{"hosted", true, func(v map[string]any) {
			compositionMap(compositionMap(v["qualification_scope"])["selection"])["deployment"] = "hosted"
		}},
		{"credential replay", true, func(v map[string]any) {
			compositionMap(compositionMap(v["qualification_scope"])["selection"])["auth_method"] = "replayed_credentials"
		}},
		{"wrong profile", true, func(v map[string]any) {
			compositionMap(compositionMap(v["qualification_scope"])["selection"])["profile_digest"] = repeatHex("a")
		}},
		{"wrong route", true, func(v map[string]any) {
			compositionMap(compositionMap(v["qualification_scope"])["selection"])["route_digest"] = repeatHex("a")
		}},
		{"project scope", true, func(v map[string]any) {
			v["repository_scope"] = map[string]any{"repository": "synthetic", "base_ref": "main", "head_ref": "probe", "base_commit": "unborn", "head_commit": "unborn"}
		}},
		{"factory binding", true, func(v map[string]any) { v["factory_policy_digest"] = repeatHex("a") }},
		{"missing policy", true, func(v map[string]any) { delete(v, "eligibility_policy") }},
		{"autonomous adoption", true, func(v map[string]any) {
			compositionMap(v["control_policy"])["graph_adoption"] = "delegated"
		}},
		{"repeat rule", true, func(v map[string]any) {
			compositionMap(v["control_policy"])["repeat_rules"] = []any{map[string]any{"id": "retry", "trigger": "failed_predicate", "scope": "affected_closure", "max_iterations": 1}}
		}},
		{"adaptation", true, func(v map[string]any) {
			compositionMap(v["control_policy"])["adaptation_triggers"] = []string{"failed_predicate"}
		}},
		{"delivery", true, func(v map[string]any) {
			compositionMap(v["control_policy"])["delivery"] = map[string]any{"qualification": "desk"}
		}},
		{"second resource", true, func(v map[string]any) { v["resource_digests"] = []string{repeatHex("d"), repeatHex("e")} }},
		{"recipe missing", true, func(v map[string]any) { delete(compositionMap(v["qualification_scope"]), "recipe_digest") }},
		{"unknown selection field", true, func(v map[string]any) {
			compositionMap(compositionMap(v["qualification_scope"])["selection"])["qualified"] = true
		}},
		{"model missing", true, func(v map[string]any) {
			delete(compositionMap(compositionMap(v["qualification_scope"])["selection"]), "model")
		}},
		{"auth pin missing", true, func(v map[string]any) { delete(compositionMap(v["qualification_scope"]), "auth_source_digest") }},
		{"auth pin empty", true, func(v map[string]any) { compositionMap(v["qualification_scope"])["auth_source_digest"] = "" }},
		{"auth label in place of observed pin", true, func(v map[string]any) {
			compositionMap(v["qualification_scope"])["auth_source_digest"] = "synthetic-owner-account"
		}},
		{"auth pin null", true, func(v map[string]any) { compositionMap(v["qualification_scope"])["auth_source_digest"] = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := qualificationContractDocument(t)
			tc.mutate(v)
			digest, err := compositionDigest(v["control_policy"])
			if err != nil {
				t.Fatal(err)
			}
			v["control_policy_digest"] = digest
			path := writeCompositionValue(t, v)
			switch tc.name {
			case "autonomous adoption", "repeat rule", "adaptation", "delivery":
				schema, err := compileCompositionSchema(repositoryRoot(t), "#/$defs/run_contract")
				if err != nil {
					t.Fatal(err)
				}
				document, _, err := loadCompositionDocument(path, maxConfigurationSize)
				if err != nil {
					t.Fatal(err)
				}
				if err := schema.Validate(document); err != nil {
					t.Fatalf("test must exercise qualification semantics with a structurally valid control policy: %v", err)
				}
			}
			_, err = LoadRunContract(repositoryRoot(t), path)
			if (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v error=%v", tc.invalid, err)
			}
		})
	}
	ordinary := runContractDocument(t)
	compositionMap(ordinary["budget"])["assurance"] = "qualification_candidate"
	compositionMap(ordinary["budget"])["estimated_overshoot_acknowledged"] = true
	if _, err := LoadRunContract(repositoryRoot(t), writeCompositionValue(t, ordinary)); err == nil {
		t.Fatal("ordinary run acquired candidate accounting")
	}
}

func TestQualificationSelectionUsesSharedEligibilityWire(t *testing.T) {
	if QualificationCanaryPrompt != canaryTextForTest {
		t.Fatal("runtime prompt differs from the preserved fixed qualification prompt")
	}
	var composition, eligibility map[string]any
	if err := decodeRepositoryJSON(repositoryRoot(t), compositionSchemaPath, &composition); err != nil {
		t.Fatal(err)
	}
	if err := decodeRepositoryJSON(repositoryRoot(t), providerEligibilitySchemaPath, &eligibility); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(compositionMap(composition["$defs"])["qualification_selection"], compositionMap(eligibility["$defs"])["selection"]) {
		t.Fatal("qualification selection drifted from shared eligibility schema")
	}
}
