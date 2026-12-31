package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func preparationFactory(t *testing.T, stop, strip bool) (string, FactoryProposal) {
	t.Helper()
	root := repositoryRoot(t)
	path := "testdata/readiness-scoped-factory.json"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	c := compositionMap(doc["composition"])
	if strip {
		resources := c["resources"].([]any)
		delete(compositionMap(resources[2]), "obligations")
	}
	if !stop {
		compositionMap(compositionMap(c["graph"])["work"])["decisions"] = []any{}
		control := compositionMap(c["control_policy"])
		control["human_checkpoints"] = []string{}
		control["delivery"] = map[string]string{}
		body := compositionBody(c)
		body["nodes"] = body["nodes"].([]any)[:3]
		body["completion_targets"] = []string{"roadmap"}
	}
	path = factoryFile(t, doc)
	p, err := LoadFactory(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return path, p
}

func replayRequest(t *testing.T) ReadinessRequest {
	raw, err := os.ReadFile("testdata/readiness-t114.json")
	if err != nil {
		t.Fatal(err)
	}
	var q ReadinessRequest
	if err := json.Unmarshal(raw, &q); err != nil {
		t.Fatal(err)
	}
	return q
}

func preparedRequest(t *testing.T, p FactoryProposal, small bool) ReadinessRequest {
	q := replayRequest(t)
	if small {
		q.Complexity = "small"
	}
	g := p.Composition.Graph
	q.Access = map[string]string{"task": "confirmed", "workspace": "confirmed", "reports": "confirmed", "cache": "confirmed", "journal": "confirmed", "transport": "confirmed", "display": "deferred"}
	q.Access["run"] = "confirmed"
	var seq int64
	for _, r := range p.Composition.Resources {
		o := r.Obligations
		if o == nil {
			t.Fatalf("missing obligations for %s", r.ID)
		}
		add := func(role string, lane bool, depth string, inputs []string) {
			seq += 4
			ev := &PhaseEvidence{Subject: q.Subject, ResultRef: "result-" + role, EvaluationRef: "review-" + role, Disposition: "produced", CreatedAt: seq, AcceptedAt: seq + 1}
			q.Evidence[role] = ev
			ev.Evaluation = &NodeEvaluation{
				ProducerKind: "inline", HomeID: g.HomeID, TaskID: g.TaskID, RootRunID: g.RootRunID,
				GraphDigest: p.Composition.GraphDigest, OccurrenceID: role, Attempt: 1, ProducerRunID: q.Coordinator,
				Role: "coordinator", Generation: g.CoordinatorGeneration, InputDigest: q.InputDigest,
				PolicyDigest: p.Factory.PolicyRef.Digest, CandidateDigest: q.CandidateDigest,
				ProfileDigest: p.Factory.Backend.ProfileDigest, CheckRecipeDigest: r.Digest,
				Outcome: "accepted", Predicates: map[string]string{role: "passed"}, EvidenceRefs: []string{ev.ResultRef, ev.EvaluationRef},
			}
			v := ev.Evaluation
			if role == "plan" {
				v.OccurrenceID = q.OccurrenceID
			}
			if role == "brief" {
				ev.Disposition = "reuse"
				ev.ReasonRef = "accepted-task"
				v.EvidenceRefs = append(v.EvidenceRefs, ev.ReasonRef)
			}
			if small && (lane || role == "direction" || role == "direction-synthesis" || role == "plan-synthesis") {
				ev.Disposition = "skip"
				ev.ReasonRef = "local-scope"
				v.EvidenceRefs = append(v.EvidenceRefs, ev.ReasonRef)
				v.Predicates["inapplicable"] = "passed"
				return
			}
			if lane {
				v.Role = "worker"
				v.ProducerKind = "agent"
				v.ProducerRunID = "agent-" + role
				v.ConversationID = "thread-" + role
			}
			if depth != "" {
				doc := PhaseDocument{ID: "doc-" + role, Revision: 1, Digest: q.CandidateDigest, Depth: depth}
				ev.Document = &doc
				q.Current[role] = doc
				v.EvidenceRefs = append(v.EvidenceRefs, doc.ID)
				v.Predicates["readable"] = "passed"
				if role == o.Output {
					for _, key := range r.Acceptance {
						v.Predicates[key] = "passed"
					}
				}
			}
			if len(inputs) > 0 {
				ev.Release = &PhaseRelease{At: seq - 1, Inputs: map[string]string{}}
				for _, in := range inputs {
					ev.Release.Inputs[in] = q.Evidence[in].ResultRef
				}
			}
		}
		if r.ID == "assess" {
			add("brief", false, "brief", nil)
		}
		inputs := slices.Clone(o.Prerequisites)
		if len(o.Lanes) > 0 {
			for _, lane := range o.Lanes {
				add(lane, true, "", o.Prerequisites)
			}
			inputs = append(inputs, o.Lanes...)
			add(r.ID+"-synthesis", false, "", inputs)
			inputs = append(inputs, r.ID+"-synthesis")
		}
		add(o.Output, false, o.Depth, inputs)
	}
	q.SchemaVersion = 2
	q.Units = []string{"a"}
	q.Role = "plan"
	q.OccurrenceID = q.Node
	bindScopedTest(t, p, &q)
	return q
}

func checkPreparation(t *testing.T, path string, q ReadinessRequest, missing ...string) {
	t.Helper()
	if q.Stage == "checkpoint" && q.SchemaVersion == 2 {
		q = decisionRequest(q)
	}
	req := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(req, mustJSON(t, q), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := CheckReadiness(repositoryRoot(t), path, req)
	if err != nil {
		t.Fatal(err)
	}
	if result.Ready != (len(missing) == 0) {
		t.Fatalf("unexpected readiness %+v", result)
	}
	for _, role := range missing {
		if !slices.ContainsFunc(result.Gaps, func(g ReadinessGap) bool { return g.Role == role && g.Next != "" && g.Status != "" }) {
			t.Fatalf("missing %s: %+v", role, result)
		}
	}
}

func TestReadinessReplay(t *testing.T) {
	path, p := preparationFactory(t, true, false)
	replay := replayRequest(t)
	replay.SchemaVersion = 2
	replay.Role = "plan"
	replay.Units = []string{"a"}
	replay.OccurrenceID = replay.Node
	checkPreparation(t, path, replay, "brief", "discovery", "direction", "code-impact", "plan-synthesis", "plan")
	for _, small := range []bool{false, true} {
		checkPreparation(t, path, preparedRequest(t, p, small))
	}
	for _, tc := range []struct {
		name, role string
		change     func(*ReadinessRequest)
	}{
		{"backfill", "plan", func(q *ReadinessRequest) { q.Evidence["plan"].CreatedAt = 1 }},
		{"wrong task", "brief", func(q *ReadinessRequest) { q.Evidence["brief"].Evaluation.TaskID = "other" }},
		{"stale", "direction", func(q *ReadinessRequest) { q.Evidence["direction"].Evaluation.InputDigest = q.CandidateDigest }},
		{"restarted", "plan", func(q *ReadinessRequest) { q.Evidence["plan"].Evaluation.RootRunID = "other" }},
		{"no worker", "code-impact", func(q *ReadinessRequest) { delete(q.Evidence, "code-impact") }},
		{"inline", "code-impact", func(q *ReadinessRequest) { q.Evidence["code-impact"].Evaluation.ProducerRunID = q.Coordinator }},
		{"no synthesis", "direction-synthesis", func(q *ReadinessRequest) { delete(q.Evidence, "direction-synthesis") }},
		{"headings", "plan", func(q *ReadinessRequest) { q.Evidence["plan"].Evaluation.Predicates["readable"] = "unknown" }},
		{"missing output", "plan", func(q *ReadinessRequest) { q.Evidence["plan"].Document = nil }},
		{"release", "plan", func(q *ReadinessRequest) { delete(q.Evidence["plan"].Release.Inputs, "direction") }},
		{"wrong revision", "plan", func(q *ReadinessRequest) { q.Evidence["plan"].Document.Revision++ }},
		{"changed bytes", "plan", func(q *ReadinessRequest) {
			q.Evidence["plan"].Document.Digest = q.InputDigest
			q.Current["plan"] = *q.Evidence["plan"].Document
		}},
		{"reuse document as reason", "brief", func(q *ReadinessRequest) { q.Evidence["brief"].ReasonRef = q.Current["brief"].ID }},
		{"reuse binding as reason", "brief", func(q *ReadinessRequest) {
			brief := q.Evidence["brief"]
			refs := brief.Evaluation.EvidenceRefs
			brief.ReasonRef = refs[len(refs)-1]
		}},
		{"multiple bindings", "brief", func(q *ReadinessRequest) {
			v := q.Evidence["brief"].Evaluation
			v.EvidenceRefs = append(v.EvidenceRefs, "readiness-v1:"+q.InputDigest)
		}},
		{"unknown access", "journal", func(q *ReadinessRequest) { q.Stage = "release"; q.Checkpoint = ""; delete(q.Access, "journal") }},
		{"unqualified display", "display", func(q *ReadinessRequest) { q.Stage = "release"; q.Checkpoint = ""; delete(q.Access, "display") }},
		{"wrong checkpoint", "checkpoint", func(q *ReadinessRequest) { q.Node = "assess"; q.OccurrenceID = "discovery" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := preparedRequest(t, p, false)
			tc.change(&q)
			checkPreparation(t, path, q, tc.role)
		})
	}
	q := preparedRequest(t, p, true)
	q.Evidence["plan"].Disposition = "skip"
	q.Evidence["plan"].ReasonRef = "local-scope"
	q.Evidence["plan"].Evaluation.EvidenceRefs = append(q.Evidence["plan"].Evaluation.EvidenceRefs, "local-scope")
	q.Evidence["plan"].Evaluation.Predicates["inapplicable"] = "passed"
	checkPreparation(t, path, q, "plan")
	q = preparedRequest(t, p, true)
	q.Evidence["direction"].ReasonRef = ""
	checkPreparation(t, path, q, "direction")
	q.Evidence["direction"].ReasonRef = q.Evidence["direction"].EvaluationRef
	checkPreparation(t, path, q, "direction")
	stripped, _ := preparationFactory(t, true, true)
	checkPreparation(t, stripped, preparedRequest(t, p, false), "resource")
	// A forged managed descriptor invalidates adoption for the entire graph.
	q = preparedRequest(t, p, false)
	q.Node = "assess"
	q.OccurrenceID = "assess"
	q.Role = "discovery"
	q.Stage = "result"
	q.Checkpoint = ""
	checkPreparation(t, stripped, q, "resource")
	checkPreparation(t, path, q)
	passive, pp := preparationFactory(t, false, false)
	q = preparedRequest(t, pp, false)
	checkPreparation(t, passive, q, "checkpoint")
	q.Stage = "result"
	q.Checkpoint = ""
	checkPreparation(t, passive, q)
	delete(q.Evidence, "plan")
	checkPreparation(t, passive, q, "plan")
	q.Stage = "release"
	checkPreparation(t, passive, q)
}

func TestReadinessRebindAfterRename(t *testing.T) {
	path, p := preparationFactory(t, true, false)
	q := preparedRequest(t, p, false)
	lane := q.Evidence["code-impact"]
	lane.Evaluation.GraphDigest = q.CandidateDigest
	checkPreparation(t, path, q, "code-impact")
	lane.Disposition = "reuse"
	lane.ReasonRef = "owner-retention"
	lane.Evaluation.EvidenceRefs = append(lane.Evaluation.EvidenceRefs, lane.ReasonRef)
	lane.RetainedFor = p.Composition.GraphDigest
	checkPreparation(t, path, q, "code-impact")
	bindScopedTest(t, p, &q)
	checkPreparation(t, path, q)
	lane.ReasonRef = lane.ResultRef
	checkPreparation(t, path, q, "code-impact")
	lane.ReasonRef = "owner-retention"
	lane.Evaluation.InputDigest = q.CandidateDigest
	checkPreparation(t, path, q, "code-impact")
}

func TestReadinessPartialCatalogFailsClosed(t *testing.T) {
	_, p := preparationFactory(t, true, false)
	q := preparedRequest(t, p, false)
	policy, err := LoadFactoryPolicy(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := LoadCompositionCatalog(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for i := range catalog.Resources {
		if catalog.Resources[i].Contract.ID == "assess" {
			catalog.Resources[i].Contract.Obligations = nil
		}
	}
	if r := evaluateReadiness(p, q, policy, catalog); r.Ready || r.Gaps[0].Role != "resource" {
		t.Fatalf("partial catalog accepted %+v", r)
	}
}
