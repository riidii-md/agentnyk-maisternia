package workflow

import (
	"fmt"
	"strings"
	"testing"
)

func TestWorkAddress(t *testing.T) {
	leaf := GraphNode{ID: "check", Kind: "phase", Resource: "verify", InputBindings: map[string]string{"candidate": "change"}}
	inner := GraphNode{ID: "inner", Kind: "subflow", Resource: "checks", InputBindings: map[string]string{"source": "before"}}
	first := GraphNode{ID: "first", Kind: "subflow", Resource: "outer"}
	second := first
	second.ID = "second"
	loop := GraphNode{ID: "repair", Kind: "loop", Loop: &GraphLoop{MaxIterations: 2, Body: GraphBody{Nodes: []GraphNode{first}}}}
	p := Composition{Graph: ComposedGraphRevision{HomeID: "home", TaskID: "task", RootRunID: "root", Body: GraphBody{Nodes: []GraphNode{first, second, loop, leaf}}}, Resources: []ResourceContract{
		{ID: "outer", Kind: "subflow", Body: &GraphBody{Nodes: []GraphNode{inner}}},
		{ID: "checks", Kind: "subflow", Inputs: []ResourcePort{{Name: "source"}}, Body: &GraphBody{Nodes: []GraphNode{leaf}}},
		{ID: "verify", Kind: "phase", Inputs: []ResourcePort{{Name: "candidate"}}},
	}}
	_, id, bindings, err := resolveWork(p, []string{"first", "inner"}, "check")
	if err != nil || id != "scope-v1:f86f4fedff9dcaeb8973d6098fdc1cdfcfc9f704b92b22b2fb8f676351a5a42c" || len(bindings) != 3 || bindings[1]["source"] != "before" || bindings[2]["candidate"] != "change" {
		t.Fatalf("%v %v %v", id, bindings, err)
	}
	seen := map[string]bool{id: true}
	for _, path := range [][]string{nil, {"second", "inner"}, {"repair", "iteration-1", "first", "inner"}, {"repair", "iteration-2", "first", "inner"}} {
		_, other, _, err := resolveWork(p, path, "check")
		if err != nil || seen[other] || path == nil && other != "check" {
			t.Fatalf("%v: %v %v", path, other, err)
		}
		seen[other] = true
		if len(path) == 4 {
			if key, err := staticWorkPath(p, path, "check"); err != nil || key != "repair/first/inner/check" {
				t.Fatal(key, err)
			}
		}
	}
	for _, path := range [][]string{{"unknown"}, {"check"}, {"first"}, {"repair", "first", "inner"}, {"repair", "iteration-0", "first", "inner"}, {"repair", "iteration-03", "first", "inner"}, {"repair", "iteration-3", "first", "inner"}} {
		if _, _, _, err := resolveWork(p, path, "check"); err == nil {
			t.Fatalf("accepted %v", path)
		}
	}
}

func workExample() Composition {
	return Composition{Resources: []ResourceContract{
		{ID: "implement", Kind: "phase", Role: "worker", Effects: []string{"workspace_write"}},
		{ID: "verify", Kind: "phase", Role: "verifier", Independence: "candidate_author"},
		{ID: "analysis", Kind: "phase", Role: "worker"},
	}, Graph: ComposedGraphRevision{Body: GraphBody{Nodes: []GraphNode{
		{ID: "fix", Kind: "phase", Resource: "implement"},
		{ID: "check", Kind: "phase", Resource: "verify", DependsOn: []string{"fix"}},
		{ID: "inspect", Kind: "phase", Resource: "analysis", DependsOn: []string{"check"}},
	}, CompletionTargets: []string{"inspect"}}, Work: &WorkDeclaration{
		Version: 1, Findings: []string{"one", "two", "later"}, Exclusions: map[string]string{"later": "Outside this iteration"},
		Units: []WorkUnit{
			{ID: "a", Scope: "Repair", Detail: "current", Findings: []string{"one"}, Effects: []string{"workspace_write"}, Exits: []string{"implement", "verify"}},
			{ID: "b", Scope: "Investigate", Detail: "current", Findings: []string{"two"}, DependsOn: []string{"a"}, Exits: []string{"recommendation"}},
		},
		Activities: []WorkActivity{
			{Node: "fix", Role: "implement", Units: []string{"a"}, Exits: []string{"implement"}},
			{Node: "check", Role: "verify", Units: []string{"a"}, Exits: []string{"verify"}, Inputs: []string{"fix"}},
			{Node: "inspect", Role: "recommendation", Units: []string{"b"}, Exits: []string{"recommendation"}},
		},
	}}}
}

func TestWorkPromises(t *testing.T) {
	p := workExample()
	if err := validateWork(p); err != nil {
		t.Fatal(err)
	}
	w := p.Graph.Work
	w.Units[0].Exits = append(w.Units[0].Exits, "commit")
	w.Activities[0].Exits = append(w.Activities[0].Exits, "commit")
	if validateWork(p) == nil {
		t.Fatal("inferred commit authority")
	}
	w.Units[0].Effects = append(w.Units[0].Effects, "commit")
	if err := validateWork(p); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*WorkDeclaration){
		"cycle":               func(w *WorkDeclaration) { w.Units[0].DependsOn = []string{"b"} },
		"missing predecessor": func(w *WorkDeclaration) { w.Units[1].DependsOn = []string{"missing"} },
		"missing exit":        func(w *WorkDeclaration) { w.Activities[1].Exits = nil },
		"unknown unit":        func(w *WorkDeclaration) { w.Activities[1].Units = []string{"x"} },
		"unauthorized write":  func(w *WorkDeclaration) { w.Units[0].Effects = nil },
		"uncovered":           func(w *WorkDeclaration) { w.Exclusions = nil },
		"double counted":      func(w *WorkDeclaration) { w.Exclusions["one"] = "skip" },
		"forward input":       func(w *WorkDeclaration) { w.Activities[0].Inputs = []string{"inspect"} },
		"ambiguous":           func(w *WorkDeclaration) { w.Activities = append(w.Activities, w.Activities[0]) },
		"deferred delivery":   func(w *WorkDeclaration) { w.Units[0].Detail = "deferred" },
	} {
		p := workExample()
		mutate(p.Graph.Work)
		if validateWork(p) == nil {
			t.Error(name)
		}
	}
	p = workExample()
	p.Graph.Body.Nodes[2].DependsOn = []string{"fix"}
	if validateWork(p) == nil {
		t.Fatal("dependent started before verification")
	}
}

func TestWorkPlanningDoesNotDeliver(t *testing.T) {
	for _, count := range []int{11, 110} {
		p := workExample()
		w := &WorkDeclaration{Version: 1, Units: []WorkUnit{{ID: "roadmap", Scope: "Plan only", Detail: "current", Exits: []string{"plan"}}}}
		p.Graph.Work = w
		p.Graph.Body = GraphBody{}
		for i := range count {
			id := fmt.Sprintf("step-%d", i)
			role := "research"
			var exits []string
			if i == count-1 {
				role = "plan"
				exits = []string{"plan"}
			}
			p.Graph.Body.Nodes = append(p.Graph.Body.Nodes, GraphNode{ID: id, Kind: "phase", Resource: "analysis", DependsOn: p.Graph.Body.CompletionTargets})
			p.Graph.Body.CompletionTargets = []string{id}
			w.Activities = append(w.Activities, WorkActivity{Node: id, Role: role, Units: []string{"roadmap"}, Exits: exits})
		}
		if err := validateWork(p); err != nil {
			t.Fatal(err)
		}
		w.Units[0].Exits = append(w.Units[0].Exits, "implement", "verify")
		if err := validateWork(p); err == nil || !strings.Contains(err.Error(), "implement") {
			t.Fatalf("%d: %v", count, err)
		}
	}
}

func TestWorkParentDecision(t *testing.T) {
	p := workExample()
	child := p.Graph.Body
	p.Resources = append(p.Resources, ResourceContract{ID: "child", Kind: "subflow", Body: &child})
	p.Graph.Body = GraphBody{Nodes: []GraphNode{
		{ID: "call", Kind: "subflow", Resource: "child"},
		{ID: "approve", Kind: "checkpoint", DependsOn: []string{"call"}, Checkpoint: "approve"},
	}, CompletionTargets: []string{"approve"}}
	w := p.Graph.Work
	for i := range w.Activities {
		w.Activities[i].Path = []string{"call"}
	}
	w.Activities[1].Inputs = []string{"call/fix"}
	w.Decisions = []WorkDecision{{Node: "approve", Units: []string{"a", "b"}, Outputs: []string{"call/check", "call/inspect"}}}
	if err := validateWork(p); err != nil {
		t.Fatal(err)
	}
	w.Decisions[0].Outputs = []string{"call/check"}
	if validateWork(p) == nil {
		t.Fatal("decision lacked output for b")
	}
	w.Decisions[0].Units = []string{"a"}
	p.Graph.Body.Nodes[1].DependsOn = nil
	if validateWork(p) == nil {
		t.Fatal("decision did not depend on call")
	}
}

func TestWorkConditionalEvidence(t *testing.T) {
	p := workExample()
	w := p.Graph.Work
	body := &p.Graph.Body
	body.Nodes[2].DependsOn = []string{"choose"}
	body.Nodes = append(body.Nodes,
		GraphNode{ID: "choose", Kind: "branch", DependsOn: []string{"check"}, Branch: &GraphBranch{Source: "check", Cases: []BranchCase{{Targets: []string{"inspect"}}, {Targets: []string{"other"}}}, Unknown: "block"}},
		GraphNode{ID: "other", Kind: "phase", Resource: "analysis", DependsOn: []string{"choose"}})
	body.CompletionTargets = []string{"inspect", "other"}
	w.Activities = append(w.Activities, WorkActivity{Node: "other", Role: "recommendation", Units: []string{"b"}})
	if validateWork(p) == nil {
		t.Fatal("optional-only recommendation")
	}
	w.Activities[3].Exits = []string{"recommendation"}
	if err := validateWork(p); err != nil {
		t.Fatal(err)
	}
}

func TestWorkCannotHideLaterWrite(t *testing.T) {
	p := workExample()
	p.Graph.Work.Units[1].Effects = []string{"workspace_write"}
	if validateWork(p) == nil {
		t.Fatal("report-only unit granted workspace write")
	}
	p.Graph.Work.Units[1].Effects = nil
	p.Graph.Body.Nodes = append(p.Graph.Body.Nodes, GraphNode{ID: "again", Kind: "phase", Resource: "implement", DependsOn: []string{"check"}})
	p.Graph.Body.CompletionTargets = append(p.Graph.Body.CompletionTargets, "again")
	w := p.Graph.Work
	w.Activities = append(w.Activities, WorkActivity{Node: "again", Role: "repair", Units: []string{"a"}})
	if validateWork(p) == nil {
		t.Fatal("unchecked changes after verification")
	}
}
