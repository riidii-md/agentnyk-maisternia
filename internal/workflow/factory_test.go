package workflow

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func factoryDocument(t *testing.T) map[string]any {
	t.Helper()
	composition := compositionDocument(t)
	policy := compositionMap(composition["control_policy"])
	policy["human_involvement"], policy["graph_adoption"] = "supervised", "human"
	compositionMap(composition["assessment"])["required_capabilities"] = []string{"composed-execution-v1", "factory-v1"}
	return map[string]any{"schema_version": 1, "composition": composition, "factory": map[string]any{
		"entry":           "new_work",
		"policy_ref":      map[string]any{"id": "factory-v1", "digest": strings.Repeat("c", 64)},
		"backend":         map[string]any{"kind": "plain", "profile_digest": strings.Repeat("e", 64), "host": map[string]any{"os": "linux", "cpu": "amd64"}, "workspace": map[string]any{"os": "linux", "cpu": "amd64"}},
		"repair_rule_ids": []string{"repair-failed-checks"}, "max_repair_iterations": 2,
		"integrations": []any{}, "verification_targets": []any{map[string]any{"os": "linux", "cpu": "amd64"}}, "publication": map[string]any{"kind": "none"},
	}}
}

func factoryFile(t *testing.T, doc map[string]any) string {
	t.Helper()
	inner := compositionFile(t, compositionMap(doc["composition"]))
	content, err := os.ReadFile(inner)
	if err != nil {
		t.Fatal(err)
	}
	var bound any
	if err := json.Unmarshal(content, &bound); err != nil {
		t.Fatal(err)
	}
	proposal := maps.Clone(doc)
	proposal["composition"] = bound
	content, err = json.Marshal(proposal)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "factory.json")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFactoryNativeExecutorBindsRouteAndPreservesGraph(t *testing.T) {
	doc := factoryDocument(t)
	root := repositoryRoot(t)
	load := func() FactoryProposal {
		t.Helper()
		p, err := LoadFactory(root, factoryFile(t, doc))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	managed := load()
	f := compositionMap(doc["factory"])
	c := compositionMap(doc["composition"])
	assessment := compositionMap(c["assessment"])
	f["executor"] = "native"
	assessment["required_capabilities"] = []string{"native-subagents"}
	native := load()
	if managed.FactoryDigest == native.FactoryDigest || managed.Composition.GraphDigest != native.Composition.GraphDigest {
		t.Fatal("native selection must change the approved binding without rewriting the DAG")
	}
	g := managed.Composition.Graph
	c["contract_ref"] = AcceptedRunContractRef{
		HomeID: g.HomeID, TaskID: g.TaskID, RootRunID: g.RootRunID,
		DecisionID: "synthetic-decision", ArtifactID: "synthetic-artifact",
		ArtifactRevision: 1, ArtifactDigest: strings.Repeat("d", 64),
		InitialGraphDigest: managed.Composition.GraphDigest, ControlPolicyDigest: g.ControlPolicyDigest,
	}
	if err := ValidateFactory(root, factoryFile(t, doc)); err == nil || !strings.Contains(err.Error(), "cannot inherit") {
		t.Fatalf("expected native route to reject a valid managed reference, got %v", err)
	}
	delete(c, "contract_ref")
	f["entry"] = "pr_review"
	f["pull_request"] = map[string]any{"reference": "SYNTHETIC:PR", "expected_head": strings.Repeat("a", 40)}
	assessment["evidence_refs"] = []string{"SYNTHETIC:PR"}
	load()
	assessment["evidence_refs"] = []string{}
	if err := ValidateFactory(root, factoryFile(t, doc)); err == nil {
		t.Fatal("native review lost its exact PR binding")
	}
}
func TestFactoryRepairPermissions(t *testing.T) {
	var c Composition
	policy := &c.ControlPolicy
	policy.AdaptationTriggers = []string{"failed_predicate"}
	policy.ReviewCadence = ReviewCadence{RepairBatches: 2, Recheck: "focused"}
	policy.RepeatRules = []RepeatRule{{ID: "rule", Trigger: "failed_predicate", Scope: "affected_closure", MaxIterations: 2}}
	c.Resources = []ResourceContract{
		{ID: "review", Role: "reviewer", Independence: "candidate_author", Effects: []string{"artifact_write", "model_call"}},
		{ID: "implement", Role: "worker", Effects: []string{"artifact_write", "workspace_write", "model_call"}},
	}
	c.Graph.Body.Nodes = []GraphNode{
		{ID: "review", Kind: "phase", Resource: "review", Execution: &NodeExecution{Kind: "agent"}},
		{ID: "fix", Kind: "phase", Resource: "implement", DependsOn: []string{"review"}, Execution: &NodeExecution{Kind: "agent"}},
		{ID: "check", Kind: "phase", Resource: "review", DependsOn: []string{"fix"}, Execution: &NodeExecution{Kind: "agent"}},
	}
	path := FactoryRepairPath{Rule: "rule", Review: "review", Batches: []FactoryRepairBatch{{Repair: "fix", Recheck: "check"}}}
	valid := func() bool { return path.valid(c, []string{"rule"}) }
	if !valid() {
		t.Fatal("catalog effects rejected")
	}
	c.Graph.Body.CompletionTargets = []string{"fix"}
	if valid() {
		t.Fatal("intermediate completion")
	}
	c.Graph.Body.CompletionTargets = []string{"check"}
	c.Resources[0].Effects = append(c.Resources[0].Effects, "workspace_write")
	if valid() {
		t.Fatal("review write")
	}
	c.Resources[0].Effects = nil
	c.Resources[1].Effects = []string{"workspace_write", "publication"}
	if valid() {
		t.Fatal("repair publication")
	}
}
func TestFactoryProfileBinding(t *testing.T) {
	doc := factoryDocument(t)
	f := compositionMap(doc["factory"])
	f["executor"] = "native"
	compositionMap(compositionMap(doc["composition"])["assessment"])["required_capabilities"] = []string{"native-subagents"}
	root := repositoryRoot(t)
	load := func(ok bool) string {
		t.Helper()
		p, err := LoadFactory(root, factoryFile(t, doc))
		if (err == nil) != ok {
			t.Fatal(f, err)
		}
		return p.FactoryDigest
	}
	original := load(true)
	f["permission_profile"] = "local"
	f["worker_mode"] = "session"
	if load(true) == original {
		t.Fatal("unbound profile")
	}
	f["permission_profile"] = "isolated"
	load(false)
	compositionMap(f["backend"])["kind"] = "devcontainer"
	load(false)
	f["worker_mode"] = "subagent"
	load(true)
	f["permission_profile"] = "supervised"
	load(false)
	f["permission_profile"] = "unrestricted"
	load(false)
}

func TestFactoryNativeCannotBypassManagedRequirements(t *testing.T) {
	for _, name := range []string{"legacy", "tatami", "unrecognized", "factory-v1", "composed-execution-v1", "resource", "qualification", "delegated", "publication"} {
		t.Run(name, func(t *testing.T) {
			doc := factoryDocument(t)
			f := compositionMap(doc["factory"])
			c := compositionMap(doc["composition"])
			r := compositionMap(c["resources"].([]any)[1])
			a := compositionMap(c["assessment"])
			f["executor"] = "native"
			a["required_capabilities"] = []string{}
			switch name {
			case "legacy":
				delete(f, "executor")
			case "tatami", "unrecognized":
				f["executor"] = name
			case "factory-v1", "composed-execution-v1":
				a["required_capabilities"] = []string{name}
			case "resource":
				r["capabilities"] = []string{"factory-v1"}
			case "qualification":
				r["effects"] = []string{"qualification_canary"}
			case "delegated":
				compositionMap(c["control_policy"])["graph_adoption"] = "delegated"
			case "publication":
				r["effects"] = []string{"publication"}
			}
			if err := ValidateFactory(repositoryRoot(t), factoryFile(t, doc)); err == nil {
				t.Fatalf("allowed invalid executor or scope: %s", name)
			}
		})
	}
}

func TestFactoryAcceptsOnlySelectedStops(t *testing.T) {
	for _, stops := range [][]string{{}, {"architecture"}, {"architecture", "before-publish"}} {
		t.Run("stops-"+strings.Join(stops, "-"), func(t *testing.T) {
			doc := factoryDocument(t)
			composition := compositionMap(doc["composition"])
			policy := compositionMap(composition["control_policy"])
			policy["human_checkpoints"] = stops
			body := compositionBody(composition)
			nodes := body["nodes"].([]any)
			last := compositionMap(nodes[0])["id"].(string)
			for _, stop := range stops {
				nodes = append(nodes, map[string]any{"id": stop, "kind": "checkpoint", "checkpoint": stop, "depends_on": []string{last}})
				last = stop
			}
			body["nodes"], body["completion_targets"] = nodes, []string{last}
			if err := ValidateFactory(repositoryRoot(t), factoryFile(t, doc)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestFactoryProposalCanReferenceAnUnlistedSkillWithoutGrantingEffects(t *testing.T) {
	doc := factoryDocument(t)
	composition := compositionMap(doc["composition"])
	skill := compositionMap(composition["resources"].([]any)[1])
	skill["kind"], skill["id"] = "skill", "project-custom-repair"
	body := compositionMap(compositionLoop(composition)["body"])
	node := compositionMap(body["nodes"].([]any)[0])
	node["resource"] = skill["id"]
	validate := func() error { return ValidateFactory(repositoryRoot(t), factoryFile(t, doc)) }
	if err := validate(); err != nil {
		t.Fatal(err)
	}
	node["resource_digest"] = strings.Repeat("e", 64)
	if validate() == nil {
		t.Fatal("accepted a changed skill binding")
	}
	node["resource_digest"] = skill["digest"]
	skill["effects"] = []string{"publication"}
	if validate() == nil {
		t.Fatal("custom skill gained publication authority")
	}
}

func TestFactoryPolicyUsesSharedGraphAndIndependentBackendChoice(t *testing.T) {
	for _, name := range []string{"plain", "sbx_macos", "devcontainer", "native_windows_arm64", "native_intel_mac"} {
		t.Run(name, func(t *testing.T) {
			doc := factoryDocument(t)
			factory := compositionMap(doc["factory"])
			backend := compositionMap(factory["backend"])
			switch name {
			case "sbx_macos":
				backend["kind"] = "sbx"
				backend["host"] = map[string]any{"os": "macos", "cpu": "arm64"}
				backend["workspace"] = map[string]any{"os": "linux", "cpu": "arm64"}
			case "devcontainer":
				backend["kind"] = "devcontainer"
			case "native_windows_arm64":
				backend["host"] = map[string]any{"os": "windows", "cpu": "arm64"}
				backend["workspace"] = map[string]any{"os": "windows", "cpu": "arm64"}
			case "native_intel_mac":
				backend["host"] = map[string]any{"os": "macos", "cpu": "amd64"}
				backend["workspace"] = map[string]any{"os": "macos", "cpu": "amd64"}
			}
			proposal, err := LoadFactory(repositoryRoot(t), factoryFile(t, doc))
			if err != nil {
				t.Fatal(err)
			}
			if proposal.Factory.Backend.ProfileDigest != strings.Repeat("e", 64) || proposal.Composition.Graph.RootRunID == "" {
				t.Fatal("factory lost the shared root or pinned profile")
			}
			if len(proposal.FactoryDigest) != 64 {
				t.Fatal("factory scope is not separately pinned for the owner contract")
			}
		})
	}
}

func TestFactoryPolicyRejectsHiddenHumanStepsAndWiderScope(t *testing.T) {
	for _, name := range []string{"delegated", "pretrusted", "legacy_mode", "absent_stop", "missing_policy", "plain_guest_mismatch", "non_linux_container", "unknown_backend", "unknown_rule", "unclassified_repair", "excess_repairs", "missing_pr", "unbound_pr", "hidden_publication", "report_mutation", "unqualified_flag"} {
		t.Run(name, func(t *testing.T) {
			doc := factoryDocument(t)
			factory := compositionMap(doc["factory"])
			composition := compositionMap(doc["composition"])
			switch name {
			case "delegated":
				compositionMap(composition["control_policy"])["graph_adoption"] = "delegated"
			case "pretrusted":
				policy := compositionMap(composition["control_policy"])
				policy["human_involvement"], policy["graph_adoption"] = "autonomous", "delegated"
			case "legacy_mode":
				factory["mode"] = "dark"
			case "absent_stop":
				compositionMap(composition["control_policy"])["human_checkpoints"] = []string{"missing"}
			case "missing_policy":
				delete(factory, "policy_ref")
			case "plain_guest_mismatch":
				compositionMap(compositionMap(factory["backend"])["workspace"])["os"] = "macos"
			case "non_linux_container":
				compositionMap(factory["backend"])["kind"] = "devcontainer"
				compositionMap(compositionMap(factory["backend"])["workspace"])["os"] = "macos"
			case "unknown_backend":
				compositionMap(factory["backend"])["kind"] = "install_anything"
			case "unknown_rule":
				factory["repair_rule_ids"] = []string{"unbound-rule"}
			case "unclassified_repair":
				factory["repair_rule_ids"] = []string{}
			case "excess_repairs":
				factory["max_repair_iterations"] = 1
			case "missing_pr":
				factory["entry"] = "pr_review"
			case "unbound_pr":
				factory["entry"] = "pr_review"
				factory["pull_request"] = map[string]any{"reference": "SYNTHETIC:PR", "expected_head": strings.Repeat("a", 40)}
			case "hidden_publication":
				compositionMap(composition["resources"].([]any)[0])["effects"] = []string{"publication"}
			case "report_mutation":
				compositionMap(composition["assessment"])["task_type"] = "report_only"
			case "unqualified_flag":
				factory["qualified"] = true
			}
			if _, err := LoadFactory(repositoryRoot(t), factoryFile(t, doc)); err == nil {
				t.Fatal("invalid factory policy became a valid proposal")
			}
		})
	}
}

func TestFactoryPRReviewPinsExistingReferenceAndHead(t *testing.T) {
	doc := factoryDocument(t)
	factory := compositionMap(doc["factory"])
	factory["entry"] = "pr_review"
	factory["pull_request"] = map[string]any{"reference": "SYNTHETIC:PR", "expected_head": strings.Repeat("a", 40)}
	compositionMap(compositionMap(doc["composition"])["assessment"])["evidence_refs"] = []string{"SYNTHETIC:PR"}
	if _, err := LoadFactory(repositoryRoot(t), factoryFile(t, doc)); err != nil {
		t.Fatal(err)
	}
}

func TestFactoryBrokenCatalogCannotMakeMalformedDocumentPanic(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "config/schema")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "composed-workflow.schema.json"), []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$defs":{"factory_proposal":true}}`), 0600); err != nil {
		t.Fatal(err)
	}
	document := filepath.Join(t.TempDir(), "malformed.json")
	if err := os.WriteFile(document, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFactory(root, document); err == nil {
		t.Fatal("malformed factory passed a broken catalog")
	}
}
