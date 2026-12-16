package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func syntheticEvaluation() map[string]any {
	// The default fixture is an actual agent source; non-agent cases omit its conversation.
	value := map[string]any{"home_id": "synthetic-home", "task_id": "synthetic-task", "root_run_id": "synthetic-root", "occurrence_id": "synthetic-occurrence", "attempt": 1, "producer_run_id": "synthetic-producer", "conversation_id": "synthetic-conversation", "role": "verifier", "generation": 1, "outcome": "accepted", "predicates": map[string]any{"checks_pass": "passed"}, "evidence_refs": []string{"synthetic-evidence"}}
	for _, key := range []string{"graph_digest", "input_digest", "policy_digest", "candidate_digest", "profile_digest", "check_recipe_digest"} {
		value[key] = strings.Repeat("a", 64)
	}
	value["producer_kind"] = "agent"
	return value
}

func writeCompositionValue(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "value.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSharedValueFixtures(t *testing.T) {
	t.Parallel()
	base := filepath.Join(repositoryRoot(t), "internal/workflow/testdata")
	if _, err := LoadNodeEvaluation(repositoryRoot(t), filepath.Join(base, "evaluation-v1.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRepeatDecision(repositoryRoot(t), filepath.Join(base, "repeat-v1.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRunContract(repositoryRoot(t), filepath.Join(base, "run-contract-v1.json")); err != nil {
		t.Fatal(err)
	}
}

func TestNodeEvaluationBoundedTypedProposal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		invalid bool
		mutate  func(map[string]any)
	}{
		{"accepted proposal", false, func(map[string]any) {}},
		{"real job without conversation", false, func(v map[string]any) { v["producer_kind"] = "job"; delete(v, "conversation_id") }},
		{"inline without conversation", false, func(v map[string]any) { v["producer_kind"] = "inline"; delete(v, "conversation_id") }},
		{"accepted with failed predicate", true, func(v map[string]any) { v["predicates"] = map[string]any{"checks_pass": "failed"} }},
		{"accepted with unknown predicate", true, func(v map[string]any) { v["predicates"] = map[string]any{"checks_pass": "unknown"} }},
		{"repair without failure", true, func(v map[string]any) { v["outcome"] = "needs_repair" }},
		{"typed repair", false, func(v map[string]any) {
			v["outcome"] = "needs_repair"
			v["predicates"] = map[string]any{"checks_pass": "failed"}
		}},
		{"worker approval flag", true, func(v map[string]any) { v["source_verified"] = true }},
		{"missing candidate binding", true, func(v map[string]any) { delete(v, "candidate_digest") }},
		{"too many evidence refs", true, func(v map[string]any) {
			refs := []string{}
			for i := 0; i < 65; i++ {
				refs = append(refs, "evidence-"+string(rune('a'+i/26))+string(rune('a'+i%26)))
			}
			v["evidence_refs"] = refs
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := syntheticEvaluation()
			tc.mutate(value)
			_, err := LoadNodeEvaluation(repositoryRoot(t), writeCompositionValue(t, value))
			if (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v error=%v", tc.invalid, err)
			}
		})
	}
	path := filepath.Join(t.TempDir(), "large.json")
	if err := os.WriteFile(path, []byte(strings.Repeat(" ", (256<<10)+1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadNodeEvaluation(repositoryRoot(t), path); err == nil {
		t.Fatal("accepted oversized evaluation")
	}
}

func TestRepeatDecisionNeedsConcreteCauseAndRemainingAllowance(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		invalid bool
		mutate  func(map[string]any)
	}{
		{"targeted repair", false, func(map[string]any) {}},
		{"no corrective action", true, func(v map[string]any) { v["corrective_action"] = "" }},
		{"no failed predicate", true, func(v map[string]any) { delete(v, "failed_predicate") }},
		{"changed binding", false, func(v map[string]any) {
			v["trigger"] = "semantic_input_changed"
			delete(v, "failed_predicate")
			v["changed_binding"] = "candidate_digest"
		}},
		{"document revision trigger", true, func(v map[string]any) { v["trigger"] = "new_document_revision" }},
		{"negative allowance", true, func(v map[string]any) { compositionMap(v["remaining_allowance"])["activations"] = -1 }},
		{"iteration beyond bound", true, func(v map[string]any) { v["iteration"] = 21 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := map[string]any{"occurrence_id": "synthetic-occurrence", "trigger": "failed_predicate", "trigger_evidence": "synthetic-result", "failed_predicate": "checks_pass", "affected_nodes": []string{"verify"}, "retained_evidence": []string{"synthetic-review"}, "corrective_action": "Repair the failed assertion", "convergence": map[string]any{"node": "verify", "outcomes": []string{"accepted"}}, "iteration": 1, "input_fingerprint": strings.Repeat("a", 64), "finding_fingerprint": strings.Repeat("b", 64), "progress_fingerprint": strings.Repeat("c", 64), "remaining_allowance": map[string]any{"activations": 20, "graph_revisions": 3, "model_micro_usd": 0}}
			tc.mutate(value)
			_, err := LoadRepeatDecision(repositoryRoot(t), writeCompositionValue(t, value))
			if (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v error=%v", tc.invalid, err)
			}
		})
	}
}
