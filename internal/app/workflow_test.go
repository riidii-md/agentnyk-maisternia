package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/riidii-md/agentnyk-maisternia/internal/workflow"
)

func TestCompositionCatalogCommandIsReadOnly(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"workflow", "catalog"}, {"workflow", "catalog", "--repo", appRepositoryRoot(t)}} {
		var out, errs bytes.Buffer
		if code := Run(args, &out, &errs); code != 0 {
			t.Fatalf("exit=%d err=%s", code, errs.String())
		}
		var doc struct {
			SchemaVersion int               `json:"schema_version"`
			Resources     []json.RawMessage `json:"resources"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil || doc.SchemaVersion != 1 || len(doc.Resources) == 0 {
			t.Fatalf("invalid catalog: %v", err)
		}
	}
	var out, errs bytes.Buffer
	if code := Run([]string{"workflow", "catalog", "unexpected"}, &out, &errs); code != 2 {
		t.Fatalf("unexpected argument accepted: %d", code)
	}
}

func TestPreviewDeliveryBoundaries(t *testing.T) {
	// A recovery feature has four criteria and one shared review/repair path.
	var p workflow.FactoryProposal
	c := &p.Composition
	w := &workflow.WorkDeclaration{Findings: []string{"identity", "shell", "agent", "dojo"}}
	c.Graph.Work = w
	c.Assessment.CompletionCriteria = []string{"Check ownership", "Open the saved folder", "Require confirmation before recovery", "Show the restored workspace"}
	for _, id := range w.Findings {
		w.Units = append(w.Units, workflow.WorkUnit{ID: id, Detail: "current", Findings: []string{id}, Exits: []string{"implement", "verify"}, Effects: []string{"workspace_write"}})
	}
	for _, id := range []string{"assess", "design", "plan", "implement", "review", "fix1", "check1", "fix2", "check2", "verify", "report", "result"} {
		w.Activities = append(w.Activities, workflow.WorkActivity{Node: id, Units: w.Findings})
	}
	p.Factory.RepairPath = &workflow.FactoryRepairPath{Review: "review", Batches: []workflow.FactoryRepairBatch{{Repair: "fix1", Recheck: "check1"}, {Repair: "fix2", Recheck: "check2"}}}
	preview := func(hint bool) {
		t.Helper()
		before, _ := json.Marshal(p)
		got := factoryPreview(p, workflow.CompositionCatalog{})
		after, _ := json.Marshal(p)
		if !bytes.Equal(before, after) || strings.Contains(got, "Shared workflow") != hint {
			t.Fatal(got)
		}
		for _, want := range []string{"Open the saved folder", "Require confirmation before recovery", "Only on findings · review → fix1 → check1", "Stops: none"} {
			if !strings.Contains(got, want) {
				t.Fatalf("missing %q in %s", want, got)
			}
		}
	}
	preview(true)
	w.Units[1].Exits = []string{"verify", "implement"}
	preview(true)
	w.Units[1].Exits = []string{"verify"}
	preview(false)
	w.Units[1].Exits = w.Units[0].Exits
	// Independent delivery or an explicit decision can justify separate units.
	w.Activities[3].Units = []string{"shell"}
	preview(false)
	w.Activities[3].Units = w.Findings
	w.Decisions = []workflow.WorkDecision{{Node: "accept-shell", Units: []string{"shell"}}}
	preview(false)
	w.Decisions = nil
	w.Units[1].DependsOn = []string{"identity"}
	preview(false)
	w.Units = w.Units[:1]
	w.Units[0].Findings = w.Findings
	for i := range w.Activities {
		w.Activities[i].Units = []string{"identity"}
	}
	preview(false)
}

func TestPreviewKeepsRequestedIncrements(t *testing.T) {
	// Eleven findings can share a roadmap and retain separate delivery criteria.
	var p workflow.FactoryProposal
	w := &workflow.WorkDeclaration{}
	p.Composition.Graph.Work = w
	for i := range 11 {
		w.Findings = append(w.Findings, fmt.Sprintf("finding-%d", i))
	}
	w.Units = []workflow.WorkUnit{
		{ID: "migration", Detail: "current", Findings: w.Findings[:6], Exits: []string{"implement", "verify"}},
		{ID: "reader", Detail: "current", Findings: w.Findings[6:], DependsOn: []string{"migration"}, Exits: []string{"implement", "verify"}},
	}
	w.Activities = []workflow.WorkActivity{{Node: "roadmap", Role: "plan", Units: []string{"migration", "reader"}}}
	for _, unit := range w.Units {
		for _, role := range []string{"plan", "implement", "verify"} {
			w.Activities = append(w.Activities, workflow.WorkActivity{Node: role + "-" + unit.ID, Role: role, Units: []string{unit.ID}})
		}
	}
	w.Decisions = []workflow.WorkDecision{{Node: "accept", Units: []string{"migration"}, Outputs: []string{"plan-migration"}}}
	p.Composition.ControlPolicy.HumanCheckpoints = []string{"accept"}
	p.Composition.Assessment.CompletionCriteria = []string{"Review each migration risk and its rollback test", "Read migrated records"}
	got := factoryPreview(p, workflow.CompositionCatalog{})
	for _, want := range []string{"units 2", "finding-10", "depends on migration", "Review each migration risk and its rollback test", "Decision accept for migration", "verify-reader"} {
		if !strings.Contains(got, want) {
			t.Fatalf("lost %q in %s", want, got)
		}
	}
	if strings.Contains(got, "Shared workflow") || strings.Count(got, "  Decision ") != 1 {
		t.Fatal(got)
	}
}

func TestPreviewFactoryShowsWorkAndRequirements(t *testing.T) {
	var p workflow.FactoryProposal
	p.Composition.Graph.Work = &workflow.WorkDeclaration{
		Findings:   []string{"f1", "f2", "f3", "f4"},
		Exclusions: map[string]string{"f3": "already resolved"},
		Units: []workflow.WorkUnit{
			{ID: "unit-a", Detail: "current", Scope: "Prepare design", Findings: []string{"f1"}, Exits: []string{"direction"}},
			{ID: "unit-b", Detail: "current", Scope: "Explain tradeoffs", Findings: []string{"f2"}, Exits: []string{"direction"}},
			{ID: "unit-c", Detail: "deferred", Scope: "Later fix", Findings: []string{"f4"}, DependsOn: []string{"unit-a"}},
		},
		Activities: []workflow.WorkActivity{{Path: []string{"prepare"}, Node: "design", Units: []string{"unit-a", "unit-b"}, Role: "direction", Exits: []string{"direction"}}},
		Decisions:  []workflow.WorkDecision{{Node: "select", Units: []string{"unit-a", "unit-b"}, Outputs: []string{"prepare/design"}}},
	}
	p.Composition.Graph.Body.Nodes = []workflow.GraphNode{{ID: "prepare", Kind: "subflow", Resource: "design-flow"}, {ID: "select", Kind: "checkpoint", DependsOn: []string{"prepare"}}}
	p.Composition.Resources = []workflow.ResourceContract{
		{ID: "design-flow", Kind: "subflow", Body: &workflow.GraphBody{Nodes: []workflow.GraphNode{{ID: "design", Kind: "phase", Resource: "direction"}}}},
		{ID: "direction", Kind: "phase", Capabilities: []string{"diagram-support"}, Effects: []string{"artifact_write"}},
		{ID: "unused", Kind: "phase", Capabilities: []string{"unneeded-capability"}},
	}
	got := factoryPreview(p, workflow.CompositionCatalog{})
	if strings.Contains(got, "unneeded-capability") || !strings.Contains(got, "diagram-support") {
		t.Fatal("route requirements must use reachable definitions", got)
	}
	for _, want := range []string{"findings f1", "f3", "already resolved", "Prepare design", "deferred", "depends on unit-a", "exits direction", "prepare/design", "unit-a, unit-b", "select", "subflow", "scoped evidence v2", "unverified"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}

func TestPreviewFactoryIsolatedHost(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	var p workflow.FactoryProposal
	p.Factory.Executor = "native"
	p.Factory.PermissionProfile = "isolated"
	p.Factory.Backend.Kind = "devcontainer"
	got := factoryPreview(p, workflow.CompositionCatalog{})
	if !strings.Contains(got, "devcontainer unavailable on this host") || !strings.Contains(got, "no host fallback") {
		t.Fatal(got)
	}
}
func TestPreviewFactorySessionProfile(t *testing.T) {
	var p workflow.FactoryProposal
	p.Factory.Executor = "native"
	p.Factory.WorkerMode = "session"
	p.Factory.PermissionProfile = "local"
	p.Factory.RepairPath = &workflow.FactoryRepairPath{Review: "audit", Batches: []workflow.FactoryRepairBatch{{Repair: "fix1", Recheck: "check1"}}}
	got := factoryPreview(p, workflow.CompositionCatalog{})
	for _, want := range []string{"local", "Tatami sessions", "audit → fix1 → check1", "skip", "Qualify receipt transport before launch", "Host permissions still apply"} {
		if !strings.Contains(got, want) {
			t.Fatal(want, got)
		}
	}
}

func TestProviderEligibilityPolicyCommandsExposeDefinitionWithoutGrant(t *testing.T) {
	root := appRepositoryRoot(t)
	for _, args := range [][]string{
		{"workflow", "provider-eligibility-policy", "--repo", root},
		{"workflow", "provider-eligibility-policy"},
	} {
		var out, errs bytes.Buffer
		if code := Run(args, &out, &errs); code != 0 {
			t.Fatalf("policy read exit=%d: %s", code, errs.String())
		}
		var value struct {
			Digest string `json:"digest"`
			Policy struct {
				ID              string `json:"id"`
				DefaultDecision string `json:"default_decision"`
			} `json:"policy"`
		}
		if err := json.Unmarshal(out.Bytes(), &value); err != nil || len(value.Digest) != 64 || value.Policy.ID != "provider-eligibility-v1" || value.Policy.DefaultDecision != "unresolved" {
			t.Fatal("missing bounded source policy definition", err)
		}
	}
	var out, errs bytes.Buffer
	path := filepath.Join(root, "config/policy/provider-eligibility.json")
	if code := Run([]string{"workflow", "validate-provider-eligibility-policy", "--repo", root, path}, &out, &errs); code != 0 || !strings.Contains(out.String(), "no execution authority") {
		t.Fatalf("validation exit=%d out=%s err=%s", code, out.String(), errs.String())
	}
	out.Reset()
	errs.Reset()
	if code := Run([]string{"doctor", "--repo", root, "--home", t.TempDir()}, &out, &errs); code != 0 || !strings.Contains(out.String(), "provider eligibility policy valid") {
		t.Fatalf("doctor exit=%d out=%s err=%s", code, out.String(), errs.String())
	}
}

func TestFactoryPolicyReadAndValidationHaveNoExecutionAuthority(t *testing.T) {
	root := appRepositoryRoot(t)
	fixture := filepath.Join(root, "config/workflow/factory-policy.json")
	for _, args := range [][]string{{"workflow", "factory-policy", "--repo", root}, {"workflow", "factory-policy"}} {
		var out, errs bytes.Buffer
		if code := Run(args, &out, &errs); code != 0 {
			t.Fatalf("exit=%d err=%s", code, errs.String())
		}
		var value struct {
			Digest string `json:"digest"`
			Policy struct {
				ID string `json:"id"`
			} `json:"policy"`
		}
		if err := json.Unmarshal(out.Bytes(), &value); err != nil || len(value.Digest) != 64 || value.Policy.ID != "factory-v1" {
			t.Fatal("missing managed policy reference", err)
		}
	}
	var out, errs bytes.Buffer
	if code := Run([]string{"workflow", "validate-factory-policy", "--repo", root, fixture}, &out, &errs); code != 0 || !strings.Contains(out.String(), "no execution authority") {
		t.Fatalf("exit=%d out=%s err=%s", code, out.String(), errs.String())
	}
	out.Reset()
	errs.Reset()
	if code := Run([]string{"doctor", "--repo", root, "--home", t.TempDir()}, &out, &errs); code != 0 || !strings.Contains(out.String(), "factory policy valid") {
		t.Fatalf("exit=%d out=%s err=%s", code, out.String(), errs.String())
	}
}

func TestValidateCompositionCommand(t *testing.T) {
	t.Parallel()
	root := appRepositoryRoot(t)
	fixture := filepath.Join(root, "internal/workflow/testdata/composition-v1.json")
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"valid", []string{"validate-composition", "--repo", root, fixture}, 0, "proposal valid"},
		{"embedded catalog", []string{"validate-composition", fixture}, 0, "proposal valid"},
		{"missing document", []string{"validate-composition", "--repo", root}, 2, "exactly one"},
		{"extra document", []string{"validate-composition", "--repo", root, fixture, fixture}, 2, "exactly one"},
		{"missing file", []string{"validate-composition", "--repo", root, filepath.Join(t.TempDir(), "absent.json")}, 1, "read composition"},
		{"unsupported mutation", []string{"run", fixture}, 2, "Usage"},
		{"help", []string{"--help"}, 0, "grants no execution authority"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errs bytes.Buffer
			code := Run(append([]string{"workflow"}, tc.args...), &out, &errs)
			if code != tc.code || !strings.Contains(out.String()+errs.String(), tc.want) {
				t.Fatalf("exit=%d out=%s err=%s", code, out.String(), errs.String())
			}
		})
	}
	invalid := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(invalid, []byte(`{"approved":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if code := Run([]string{"workflow", "validate-composition", "--repo", root, invalid}, &out, &errs); code != 1 || strings.Contains(errs.String(), "approved") {
		t.Fatalf("exit=%d err=%s", code, errs.String())
	}
}

func TestPreviewFactoryShowsExactDAGBeforeApproval(t *testing.T) {
	t.Parallel()
	var out, errs bytes.Buffer
	call := func(args ...string) int {
		out.Reset()
		errs.Reset()
		return Run(append([]string{"workflow"}, args...), &out, &errs)
	}
	if call("factory-policy") != 0 {
		t.Fatal(errs.String())
	}
	var policy struct{ Digest string }
	if err := json.Unmarshal(out.Bytes(), &policy); err != nil || len(policy.Digest) != 64 {
		t.Fatal("missing managed policy digest", err)
	}
	fixture := filepath.Join(appRepositoryRoot(t), "internal/workflow/testdata/factory-v1.json")
	if call("preview-factory", fixture) != 1 || !strings.Contains(errs.String(), "policy digest") || out.Len() != 0 {
		t.Fatalf("stale policy must block preview: %s %s", out.String(), errs.String())
	}
	raw, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["factory"].(map[string]any)["policy_ref"].(map[string]any)["digest"] = policy.Digest
	c := doc["composition"].(map[string]any)
	graph := c["graph"].(map[string]any)
	body := graph["body"].(map[string]any)
	control := c["control_policy"].(map[string]any)
	path := filepath.Join(t.TempDir(), "proposal.json")
	unscoped, _ := json.Marshal(doc)
	if err := os.WriteFile(path, unscoped, 0600); err != nil {
		t.Fatal(err)
	}
	if call("preview-factory", path) != 1 || out.Len() != 0 || !strings.Contains(errs.String(), "work declaration") {
		t.Fatal("updating a historical policy digest alone must not enable preview")
	}
	// Keep this synthetic verifier distinct from the managed verify contract.
	c["resources"].([]any)[0].(map[string]any)["id"] = "test-verifier"
	loop := body["nodes"].([]any)[0].(map[string]any)["loop"].(map[string]any)
	loop["body"].(map[string]any)["nodes"].([]any)[1].(map[string]any)["resource"] = "test-verifier"
	work := &workflow.WorkDeclaration{
		Version: 1, Findings: []string{"failed-check"}, Exclusions: map[string]string{},
		Units: []workflow.WorkUnit{
			{ID: "fix", Scope: "Repair failure", Detail: "current", Findings: []string{"failed-check"}, DependsOn: []string{}, Exits: []string{"implement", "verify"}, Effects: []string{"workspace_write"}},
		},
		Activities: []workflow.WorkActivity{
			{Path: []string{"repair-cycle"}, Node: "repair", Units: []string{"fix"}, Role: "implement", Inputs: []string{}, Exits: []string{"implement"}},
			{Path: []string{"repair-cycle"}, Node: "verify", Units: []string{"fix"}, Role: "verify", Inputs: []string{"repair-cycle/repair"}, Exits: []string{"verify"}},
		},
		Decisions: []workflow.WorkDecision{},
	}
	graph["work"] = work
	preview := func(stop string) {
		t.Helper()
		data, _ := json.Marshal(doc)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if call("preview-factory", path) != 0 {
			t.Fatal(errs.String())
		}
		rawGraph, _ := json.Marshal(graph)
		var graphObject map[string]any
		if err := json.Unmarshal(rawGraph, &graphObject); err != nil {
			t.Fatal(err)
		}
		canonical, _ := json.Marshal(graphObject)
		for _, want := range []string{"Approval required", "Skills and commands", "repair-cycle", "Repair failed checks", "repair -> verify", "Verify candidate", "workspace_write", "checks_pass", "Publication: none", stop, fmt.Sprintf("%x", sha256.Sum256(canonical))} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("missing %q in %s", want, out.String())
			}
		}
	}
	preview("Stops: none")
	if !strings.Contains(out.String(), "Executor: Tatami") {
		t.Fatal("legacy proposals must retain Tatami execution", out.String())
	}
	if !strings.Contains(out.String(), "retrospective=skip · cleanup=skip") || strings.Contains(out.String(), "draft findings") {
		t.Fatal(out.String())
	}
	if call("preview-factory", "--cleanup", "ask", path) != 0 || !strings.Contains(out.String(), "retrospective=skip · cleanup=ask") {
		t.Fatal(out.String())
	}
	for _, retro := range []string{"run", "ask", "skip"} {
		for _, cleanup := range []string{"run", "ask", "skip"} {
			for range 2 {
				if call("preview-factory", "--retrospective", retro, "--cleanup", cleanup, path) != 0 || !strings.Contains(out.String(), "retrospective="+retro+" · cleanup="+cleanup) {
					t.Fatal(errs.String(), out.String())
				}
			}
		}
	}
	if call("preview-factory", "--retrospective", "run", "--cleanup", "skip", "--improvement-target", "tatami:maisternia", path) != 0 || !strings.Contains(out.String(), "tatami:maisternia") {
		t.Fatal(errs.String(), out.String())
	}
	for _, args := range [][]string{{"--cleanup", "yes"}, {"--retrospective", "always"}, {"--improvement-target", "https://private.invalid/?secret"}, {"--retrospective", "skip", "--improvement-target", "project"}} {
		if call(append(append([]string{"preview-factory"}, args...), path)...) != 2 || out.Len() != 0 {
			t.Fatal("invalid session options accepted", args)
		}
	}
	doc["factory"].(map[string]any)["executor"] = "native"
	c["assessment"].(map[string]any)["required_capabilities"] = []string{"native-subagents"}
	preview("Executor: current harness")
	if !strings.Contains(out.String(), "no Tatami recovery or enforced spend cap") {
		t.Fatal("native preview omitted limitations", out.String())
	}
	control["human_checkpoints"] = []string{"inspect-result"}
	work.Decisions = []workflow.WorkDecision{{Path: []string{}, Node: "inspect-result", Units: []string{"fix"}, Outputs: []string{"repair-cycle/verify"}}}
	policyBytes, _ := json.Marshal(control)
	graph["control_policy_digest"] = fmt.Sprintf("%x", sha256.Sum256(policyBytes))
	body["nodes"] = append(body["nodes"].([]any), map[string]any{"id": "inspect-result", "kind": "checkpoint", "checkpoint": "inspect-result", "depends_on": []string{"repair-cycle"}})
	body["completion_targets"] = []string{"inspect-result"}
	preview("repair-cycle -> inspect-result")
	if !strings.Contains(out.String(), "retrospective=skip · cleanup=skip") {
		t.Fatal("a selected stop must not change close preferences", out.String())
	}
	// A coordinator may append a newly selected stop after its dependent.
	// Show dependencies first without rewriting the user's graph or its digest.
	nodes := body["nodes"].([]any)
	body["nodes"] = []any{nodes[1], nodes[0]}
	preview("repair-cycle -> inspect-result")
	if strings.Index(out.String(), "stop for approval") < strings.Index(out.String(), "Verify candidate") {
		t.Fatal("stop shown before its prerequisite", out.String())
	}
}

func TestValidateFactoryCommandDoesNotExecute(t *testing.T) {
	t.Parallel()
	root := appRepositoryRoot(t)
	fixture := filepath.Join(root, "internal/workflow/testdata/factory-v1.json")
	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"validate-factory", "--repo", root, fixture}, 0, "no execution authority"},
		{[]string{"validate-factory", fixture}, 0, "no execution authority"},
		{[]string{"validate-factory"}, 2, "exactly one"},
		{[]string{"run-factory", fixture}, 2, "Usage"},
	} {
		var out, errs bytes.Buffer
		code := Run(append([]string{"workflow"}, tc.args...), &out, &errs)
		if code != tc.code || !strings.Contains(out.String()+errs.String(), tc.want) {
			t.Fatalf("exit=%d out=%s err=%s", code, out.String(), errs.String())
		}
		if code == 0 && tc.args[0] == "validate-factory" && !strings.Contains(out.String(), "factory binding digest:") {
			t.Fatal("validated factory choices did not expose their exact contract pin")
		}
	}
}

func TestDoctorChecksCompositionSchemaOffline(t *testing.T) {
	t.Parallel()
	schema, err := os.ReadFile(filepath.Join(appRepositoryRoot(t), "config/schema/composed-workflow.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		schema []byte
		code   int
		want   string
	}{
		{"compatible", schema, 0, "composition schema validator compatible"},
		{"external reference", []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$ref":"https://untrusted.invalid/schema"}`), 1, "compile composition schema"},
		{"invalid schema", []byte(`{"type":42}`), 1, "compile composition schema"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, home := createCLIRepository(t, "codex", ".codex/synthetic.md")
			path := filepath.Join(repo, "config/schema/composed-workflow.schema.json")
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, tc.schema, 0600); err != nil {
				t.Fatal(err)
			}
			var out, errs bytes.Buffer
			code := Run([]string{"doctor", "--repo", repo, "--home", home}, &out, &errs)
			if code != tc.code || !strings.Contains(out.String()+errs.String(), tc.want) {
				t.Fatalf("exit=%d out=%s err=%s", code, out.String(), errs.String())
			}
		})
	}
}
func TestPreviewFactoryNamesOnlyVerifiedCatalogSources(t *testing.T) {
	r := workflow.ResourceContract{ID: "assess", Digest: strings.Repeat("a", 64), Kind: "phase"}
	catalog := workflow.CompositionCatalog{Resources: []workflow.CatalogResource{{Contract: r, SourceResource: "work-analyze"}}}
	var p workflow.FactoryProposal
	p.Composition.Resources = []workflow.ResourceContract{r}
	if !strings.Contains(factoryPreview(p, catalog), "assess → work-analyze") {
		t.Fatal("missing pinned source")
	}
	p.Composition.Resources[0].Digest = strings.Repeat("b", 64)
	if strings.Contains(factoryPreview(p, catalog), "work-analyze") {
		t.Fatal("catalog name used for a different contract")
	}
}
