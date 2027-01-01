package workflow

import (
	"slices"
	"strings"
	"testing"
)

func decisionRequest(q ReadinessRequest) ReadinessRequest {
	out := q
	out.Stage = "checkpoint"
	out.Node = q.Checkpoint
	out.OccurrenceID = q.Checkpoint
	out.Checkpoint = ""
	out.Role = ""
	out.Evidence = map[string]*PhaseEvidence{}
	out.Current = map[string]PhaseDocument{}
	q.Checkpoint = ""
	q.Stage = "result"
	out.Bundles = []ReadinessRequest{q}
	return out
}

func bindScopedTest(t *testing.T, p FactoryProposal, q *ReadinessRequest) {
	t.Helper()
	for role, e := range q.Evidence {
		v := e.Evaluation
		v.EvidenceRefs = slices.DeleteFunc(v.EvidenceRefs, func(s string) bool { return strings.HasPrefix(s, scopedPrefix) })
		for _, r := range p.Composition.Resources {
			if r.Digest != v.CheckRecipeDigest {
				continue
			}
			e.Node = r.ID
			if r.ID == "plan" {
				e.Node = q.Node
			}
			v.OccurrenceID = e.Node
			if e.Release == nil {
				e.Release = &PhaseRelease{At: e.CreatedAt - 1, Inputs: map[string]string{}}
			}
			depth := ""
			if role == "brief" {
				depth = "brief"
			} else if role == r.Obligations.Output {
				depth = r.Obligations.Depth
			}
			e.Release.Snapshot = releaseDigest(p, *q, e.Path, e.Node, role, depth, e.Release.Inputs, r)
			if e.Document != nil && (role == "direction" || role == "plan") && e.Sections == nil {
				e.Sections = map[string]string{}
				for _, key := range []string{"cause", "current", "proposal", "reason", "tradeoffs", "risks", "tests", "visual"} {
					e.Sections[key] = "section-" + key
					v.Predicates[key] = "passed"
					v.EvidenceRefs = append(v.EvidenceRefs, e.Sections[key])
				}
			}
			v.EvidenceRefs = append(v.EvidenceRefs, evaluationBinding(e))
		}
	}
}

func TestScopedDecision(t *testing.T) {
	path, p := preparationFactory(t, true, false)
	q := preparedRequest(t, p, false)
	checkPreparation(t, path, q)
	for _, role := range []string{"plan", "code-impact", "plan-synthesis"} {
		t.Run(role, func(t *testing.T) {
			x := preparedRequest(t, p, false)
			x.Evidence[role].Evaluation.OccurrenceID = "other"
			checkPreparation(t, path, x, role)
		})
	}
	delete(q.Evidence["plan"].Sections, "risks")
	checkPreparation(t, path, q, "plan")
	q = preparedRequest(t, p, false)
	q.Stage = "release"
	q.Checkpoint = ""
	delete(q.Evidence, "plan")
	delete(q.Current, "plan")
	checkPreparation(t, path, q)
	q.SchemaVersion = 1
	checkPreparation(t, path, q, "policy")
}

func TestCheckpointCoverage(t *testing.T) {
	_, p := preparationFactory(t, true, false)
	g := &p.Composition.Graph
	w := g.Work
	b := g.Body.Nodes[2]
	b.ID = "second"
	g.Body.Nodes = append(g.Body.Nodes, b)
	g.Body.Nodes[3].DependsOn = append(g.Body.Nodes[3].DependsOn, b.ID)
	w.Decisions[0].Outputs = []string{"roadmap", "second"}
	w.Decisions[0].Units = []string{"a", "b"}
	u := w.Units[0]
	u.ID = "b"
	w.Units = append(w.Units, u)
	for i := 0; i < 2; i++ {
		w.Activities[i].Units = []string{"a", "b"}
	}
	act := w.Activities[2]
	act.Node = b.ID
	act.Units = []string{"b"}
	w.Activities = append(w.Activities, act)
	policy, err := LoadFactoryPolicy(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := LoadCompositionCatalog(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	a := preparedRequest(t, p, false)
	a.Stage = "result"
	a.Checkpoint = ""
	second := preparedRequest(t, p, false)
	second.Stage = "result"
	second.Checkpoint = ""
	second.Node = b.ID
	second.OccurrenceID = b.ID
	second.Units = []string{"b"}
	for _, e := range second.Evidence {
		e.ResultRef += "b"
		e.EvaluationRef += "b"
		e.Evaluation.EvidenceRefs[0] = e.ResultRef
		e.Evaluation.EvidenceRefs[1] = e.EvaluationRef
		for k := range e.Release.Inputs {
			e.Release.Inputs[k] += "b"
		}
	}
	bindScopedTest(t, p, &second)
	q := decisionRequest(a)
	q.Node = "accept-plan"
	q.OccurrenceID = q.Node
	q.Units = []string{"a", "b"}
	check := func(want bool, rows ...ReadinessRequest) {
		t.Helper()
		q.Bundles = rows
		r := evaluateReadiness(p, q, policy, catalog)
		if r.Ready != want || want && r.DecisionDigest == "" {
			t.Fatalf("decision %+v", r)
		}
	}
	check(true, a, second)
	originalPlan := second.Evidence["plan"]
	duplicate := *originalPlan
	copyEvaluation := *duplicate.Evaluation
	copyEvaluation.EvidenceRefs = slices.Clone(copyEvaluation.EvidenceRefs)
	duplicate.Evaluation = &copyEvaluation
	duplicate.ResultRef = a.Evidence["plan"].ResultRef
	copyEvaluation.EvidenceRefs[0] = duplicate.ResultRef
	copyEvaluation.EvidenceRefs[len(copyEvaluation.EvidenceRefs)-1] = evaluationBinding(&duplicate)
	second.Evidence["plan"] = &duplicate
	check(false, a, second)
	second.Evidence["plan"] = originalPlan
	for _, role := range []string{"plan", "code-impact", "plan-synthesis"} {
		original := second.Evidence[role]
		copied := *a.Evidence[role]
		v := *copied.Evaluation
		copied.Node = b.ID
		v.OccurrenceID = b.ID
		copied.Evaluation = &v
		second.Evidence[role] = &copied
		check(false, a, second)
		second.Evidence[role] = original
	}
	check(true, a, second)
	check(false, a, a)
	check(false, a)
	check(false, a, second, second)
	stale := second
	stale.Evidence["plan"] = a.Evidence["plan"]
	check(false, a, stale)
	check(false, a)
}

func TestDeliveryRelease(t *testing.T) {
	p := FactoryProposal{Composition: workExample()}
	q := ReadinessRequest{SchemaVersion: 2, Stage: "release", Node: "inspect", Role: "recommendation", OccurrenceID: "inspect", Units: []string{"b"}, Access: map[string]string{}}
	for _, key := range []string{"task", "run", "workspace", "reports", "journal", "cache", "display", "transport"} {
		q.Access[key] = "confirmed"
	}
	check := func(want bool) {
		t.Helper()
		r := checkOutput(p, q, FactoryPolicy{}, CompositionCatalog{}, ReadinessResult{SchemaVersion: 2})
		if r.Ready != want || want && len(r.Snapshot) != 64 {
			t.Fatalf("release %+v", r)
		}
	}
	check(false)
	for node, role := range map[string]string{"fix": "implement", "check": "verify"} {
		q.Exits = append(q.Exits, ExitEvidence{Node: node, Unit: "a", Role: role, OccurrenceID: node, ResultRef: "result-" + role, EvaluationRef: "review-" + role, Outcome: "accepted", AcceptedAt: 3})
	}
	check(true)
	q.Exits[1].OccurrenceID = "fix2"
	check(false)
	q.Node = "check"
	q.OccurrenceID = q.Node
	q.Role = "verify"
	q.Units = []string{"a"}
	q.Exits = nil
	check(false)
	q.Exits = []ExitEvidence{{Node: "fix", Unit: "a", Role: "implement", OccurrenceID: "fix", ResultRef: "edit", EvaluationRef: "confirmed", Outcome: "accepted", AcceptedAt: 1}}
	check(true)
}

func TestManagedRoleAlias(t *testing.T) {
	_, p := preparationFactory(t, true, false)
	policy, _ := LoadFactoryPolicy(repositoryRoot(t))
	catalog, _ := LoadCompositionCatalog(repositoryRoot(t))
	p.Composition.Resources[2].ID = "fake"
	p.Composition.Resources[2].Obligations = nil
	p.Composition.Graph.Body.Nodes[2].Resource = "fake"
	if CheckFactoryWork(p, policy, catalog) == nil {
		t.Fatal("custom plan bypassed managed obligations")
	}
}

func TestDeliveryProducer(t *testing.T) {
	n := GraphNode{Execution: &NodeExecution{Kind: "agent"}}
	v := NodeEvaluation{ProducerRunID: "reviewer", ProducerKind: "inline"}
	if deliveryProducer(n, &v, "author") {
		t.Fatal("inline agent accepted")
	}
	v.ProducerKind = "agent"
	if !deliveryProducer(n, &v, "author") {
		t.Fatal("agent rejected")
	}
}

func TestSelectedRoute(t *testing.T) {
	p := FactoryProposal{Composition: workExample()}
	g := &p.Composition.Graph
	g.Body.Nodes[1].DependsOn = []string{"choose"}
	g.Body.Nodes = append(g.Body.Nodes, GraphNode{ID: "choose", Kind: "branch", DependsOn: []string{"fix"}, Branch: &GraphBranch{Source: "fix", Cases: []BranchCase{{Outcomes: []string{"accepted"}, Targets: []string{"check"}}, {Outcomes: []string{"failed"}, Targets: []string{"fallback"}}}}}, GraphNode{ID: "fallback", Kind: "phase", Resource: "verify", DependsOn: []string{"choose"}})
	other := g.Work.Activities[1]
	other.Node = "fallback"
	g.Work.Activities = append(g.Work.Activities, other)
	q := ReadinessRequest{Node: "inspect", Units: []string{"b"}}
	for _, a := range g.Work.Activities[:2] {
		q.Exits = append(q.Exits, ExitEvidence{Unit: "a", Role: a.Role, Node: a.Node, OccurrenceID: a.Node, ResultRef: a.Node, EvaluationRef: "review-" + a.Node, Outcome: "accepted", AcceptedAt: 1})
	}
	check := func(want bool) {
		t.Helper()
		r := ReadinessResult{}
		checkDependencies(p, q, &r)
		if (len(r.Gaps) == 0) != want {
			t.Fatal(r.Gaps)
		}
	}
	check(false)
	q.Routes = []RouteEvidence{{Node: "choose", OccurrenceID: "choose", Outcome: "accepted", ResultRef: "choice"}}
	check(true)
	q.Routes[0].Outcome = "failed"
	check(false)
	q.Routes = nil
	q.Exits = append(q.Exits, ExitEvidence{Unit: "a", Role: "verify", Node: "fallback", OccurrenceID: "fallback", ResultRef: "extra", EvaluationRef: "other", Outcome: "accepted", AcceptedAt: 1})
	check(false)
}

func TestMixedExitIterations(t *testing.T) {
	p := FactoryProposal{Composition: workExample()}
	g := &p.Composition.Graph
	loop := GraphNode{ID: "repair", Kind: "loop", Loop: &GraphLoop{MaxIterations: 2, Body: GraphBody{Nodes: g.Body.Nodes[:2]}}}
	g.Body.Nodes = []GraphNode{loop, g.Body.Nodes[2]}
	q := ReadinessRequest{Node: "inspect", Units: []string{"b"}}
	for _, a := range g.Work.Activities[:2] {
		path := []string{"repair", "iteration-1"}
		_, id, _, _ := resolveWork(p.Composition, path, a.Node)
		q.Exits = append(q.Exits, ExitEvidence{Unit: "a", Role: a.Role, Node: a.Node, OccurrenceID: id, Path: path, ResultRef: a.Node, EvaluationRef: "review-" + a.Node, Outcome: "accepted", AcceptedAt: 1})
	}
	for i := range 2 {
		g.Work.Activities[i].Path = []string{"repair"}
	}
	var r ReadinessResult
	checkDependencies(p, q, &r)
	if len(r.Gaps) > 0 {
		t.Fatal(r.Gaps)
	}
	q.Exits[1].Path[1] = "iteration-2"
	_, q.Exits[1].OccurrenceID, _, _ = resolveWork(p.Composition, q.Exits[1].Path, "check")
	checkDependencies(p, q, &r)
	if len(r.Gaps) == 0 {
		t.Fatal("mixed iterations accepted")
	}
}

func TestDependencyReceipts(t *testing.T) {
	_, p := preparationFactory(t, true, false)
	w := p.Composition.Graph.Work
	w.Units[0].DependsOn = []string{"base"}
	w.Units = append(w.Units, WorkUnit{ID: "base", Exits: []string{"verify"}})
	w.Activities[0].Units = []string{"base"}
	w.Activities[0].Exits = []string{"verify"}
	q := ReadinessRequest{CandidateDigest: strings.Repeat("c", 64), Units: []string{"a"}}
	check := func(want bool) {
		t.Helper()
		r := ReadinessResult{}
		checkDependencies(p, q, &r)
		if (len(r.Gaps) == 0) != want {
			t.Fatalf("%+v", r)
		}
	}
	check(false)
	exit := ExitEvidence{Unit: "base", Role: "verify", Node: "assess", OccurrenceID: "assess", CandidateDigest: q.CandidateDigest, GraphDigest: p.Composition.GraphDigest, ResultRef: "verified", EvaluationRef: "accepted", Outcome: "accepted", AcceptedAt: 2}
	q.Exits = []ExitEvidence{exit}
	check(true)
	other := w.Activities[0]
	other.Node = "direction"
	w.Activities = append(w.Activities, other)
	check(false)
	w.Activities = w.Activities[:len(w.Activities)-1]
	w.Units[1].Exits = append(w.Units[1].Exits, "commit")
	w.Units[1].Effects = []string{"workspace_write", "commit"}
	w.Activities[0].Exits = slices.Clone(w.Units[1].Exits)
	check(false)
	exit.Role = "commit"
	exit.Commit = strings.Repeat("a", 40)
	exit.Receipt = "other"
	q.Exits = append(q.Exits, exit)
	check(false)
	q.Exits[1].Receipt = exit.receiptBinding()
	check(true)
	q.Exits[1].CandidateDigest = strings.Repeat("d", 64)
	check(false)
}
