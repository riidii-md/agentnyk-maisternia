package workflow

import (
	"testing"
)

func TestRunContractFiniteScopeAndSpendAssurance(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		invalid bool
		mutate  func(map[string]any)
	}{
		{"finite deterministic envelope", false, func(map[string]any) {}},
		{"factory policy pin", false, func(v map[string]any) {
			v["factory_policy_digest"] = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
		}},
		{"empty factory policy pin", true, func(v map[string]any) { v["factory_policy_digest"] = "" }},
		{"invalid factory policy pin", true, func(v map[string]any) { v["factory_policy_digest"] = "untrusted" }},
		{"worker approval flag", true, func(v map[string]any) { v["approved"] = true }},
		{"multiple roots", true, func(v map[string]any) { v["max_uses"] = 2 }},
		{"missing initial graph", true, func(v map[string]any) { delete(v, "initial_graph_digest") }},
		{"missing control policy", true, func(v map[string]any) { delete(v, "control_policy") }},
		{"missing user intent", true, func(v map[string]any) { delete(v, "user_intent") }},
		{"wrong control digest", true, func(v map[string]any) {
			v["control_policy_digest"] = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
		}},
		{"unbounded attempts", true, func(v map[string]any) { compositionMap(v["limits"])["max_attempts_per_occurrence"] = 4097 }},
		{"attempts beyond lifetime", true, func(v map[string]any) { compositionMap(v["limits"])["max_attempts_per_occurrence"] = 101 }},
		{"unknown assurance", true, func(v map[string]any) { compositionMap(v["budget"])["assurance"] = "native_flag_is_hard_cap" }},
		{"negative money", true, func(v map[string]any) { compositionMap(v["budget"])["max_model_micro_usd"] = -1 }},
		{"estimated without acceptance", true, func(v map[string]any) { compositionMap(v["budget"])["assurance"] = "estimated_stop" }},
		{"estimated explicit risk", false, func(v map[string]any) {
			compositionMap(v["budget"])["assurance"] = "estimated_stop"
			compositionMap(v["budget"])["estimated_overshoot_acknowledged"] = true
		}},
		{"invalid expiry", true, func(v map[string]any) { v["expires_at"] = "sometime" }},
		{"hidden repair scope", true, func(v map[string]any) { compositionMap(v["grants"])["actions"] = []string{"repair"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := runContractDocument(t)
			tc.mutate(value)
			_, err := LoadRunContract(repositoryRoot(t), writeCompositionValue(t, value))
			if (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v error=%v", tc.invalid, err)
			}
		})
	}
}

func runContractDocument(t *testing.T) map[string]any {
	t.Helper()
	value := map[string]any{
		"schema_version": 1, "kind": "run-contract-v1", "home_id": "synthetic-home", "task_id": "synthetic-task", "root_run_id": "synthetic-root", "owner_context": "synthetic-owner", "intent": "report_only", "identity_assurance": "local_interactive_owner", "max_uses": 1, "expires_at": "2030-01-01T00:00:00Z",
		"user_intent": "Produce a synthetic report", "constraints": []string{"No publication"}, "completion_criteria": []string{"Evidence recorded"},
		"initial_graph_digest": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "control_policy_digest": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "acceptance_policy_digest": "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		"resource_digests": []string{"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"}, "requested_targets": []any{},
		"grants": map[string]any{"actions": []string{"artifact_write"}, "repair_classes": []string{}, "publication_classes": []string{}, "integration_profiles": []string{}, "execution_profiles": []string{}, "model_routes": []string{}},
		"limits": map[string]any{"max_activations": 100, "max_graph_revisions": 8, "max_attempts_per_occurrence": 2, "max_loop_iterations": 2, "max_concurrency": 2},
		"budget": map[string]any{"assurance": "strict_provider_enforced", "max_model_micro_usd": 0, "max_invocation_micro_usd": 0, "max_concurrent_model_calls": 1, "max_turns": 10, "max_invocation_seconds": 600, "estimated_overshoot_acknowledged": false},
	}
	value["control_policy"] = compositionDocument(t)["control_policy"]
	digest, err := compositionDigest(value["control_policy"])
	if err != nil {
		t.Fatal(err)
	}
	value["control_policy_digest"] = digest
	return value
}

func TestModelRunContractRequiresPinnedEligibilityPolicy(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		invalid bool
		mutate  func(map[string]any)
	}{
		{"exact policy reference", false, func(map[string]any) {}},
		{"missing policy", true, func(v map[string]any) { delete(v, "eligibility_policy") }},
		{"worker eligible flag", true, func(v map[string]any) { compositionMap(v["eligibility_policy"])["eligible"] = true }},
		{"unknown policy", true, func(v map[string]any) { compositionMap(v["eligibility_policy"])["id"] = "worker-allow" }},
		{"missing revision", true, func(v map[string]any) { delete(compositionMap(v["eligibility_policy"]), "revision") }},
		{"invalid digest", true, func(v map[string]any) { compositionMap(v["eligibility_policy"])["digest"] = "permitted" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := runContractDocument(t)
			grants := compositionMap(v["grants"])
			grants["actions"] = []string{"artifact_write", "model_call"}
			grants["execution_profiles"] = []string{"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"}
			grants["model_routes"] = []string{"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"}
			budget := compositionMap(v["budget"])
			budget["max_model_micro_usd"] = 100
			budget["max_invocation_micro_usd"] = 100
			v["eligibility_policy"] = map[string]any{"id": "provider-eligibility-v1", "revision": 1, "digest": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
			tc.mutate(v)
			_, err := LoadRunContract(repositoryRoot(t), writeCompositionValue(t, v))
			if (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v error=%v", tc.invalid, err)
			}
		})
	}
}

func TestRunContractEligibilityReferenceMatchesSharedWire(t *testing.T) {
	t.Parallel()
	var composition, eligibility map[string]any
	if err := decodeRepositoryJSON(repositoryRoot(t), compositionSchemaPath, &composition); err != nil {
		t.Fatal(err)
	}
	if err := decodeRepositoryJSON(repositoryRoot(t), providerEligibilitySchemaPath, &eligibility); err != nil {
		t.Fatal(err)
	}
	actual, err := compositionDigest(compositionMap(composition["$defs"])["eligibility_policy_ref"])
	if err != nil {
		t.Fatal(err)
	}
	expected, err := compositionDigest(compositionMap(eligibility["$defs"])["policy_ref"])
	if err != nil || actual != expected {
		t.Fatal("run contract eligibility reference differs from the shared policy wire")
	}
}
