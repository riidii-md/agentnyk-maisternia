package workflow

import (
	"slices"
	"strings"
)

type RouteEvidence struct {
	Path         []string `json:"path,omitempty"`
	Node         string   `json:"node"`
	OccurrenceID string   `json:"occurrence_id"`
	Outcome      string   `json:"outcome"`
	ResultRef    string   `json:"result_ref"`
}

// Only explicit, resolved selections can remove an alternative from the
// required source set. The owner authenticates the selected result.
func inactiveSources(p Composition, q ReadinessRequest, r *ReadinessResult) map[string]bool {
	inactive := map[string]bool{}
	resources := map[string]ResourceContract{}
	for _, res := range p.Resources {
		resources[res.ID] = res
	}
	order := workOrder{nodes: map[string]GraphNode{}, before: map[string]map[string]bool{}}
	order.index(p.Graph.Body, "", resources)
	seen := map[string]bool{}
	for _, route := range q.Routes {
		n, occ, _, err := resolveWork(p, route.Path, route.Node)
		split, _ := staticWorkPath(p, route.Path, route.Node)
		if err != nil || n.Branch == nil || occ != route.OccurrenceID || seen[split] || !compatiblePaths(p, route.Path, q.Path) {
			r.gap("branch", "unknown", "invalid branch "+route.Node, "Resolve the selected branch occurrence")
			continue
		}
		seen[split] = true
		var targets []string
		for _, choice := range n.Branch.Cases {
			if slices.Contains(choice.Outcomes, route.Outcome) {
				targets = choice.Targets
			}
		}
		if len(targets) == 0 && n.Branch.Unknown == "recovery" {
			targets = n.Branch.RecoveryTargets
		}
		if len(targets) == 0 {
			r.gap("branch", "unknown", "unresolved branch "+split, "Resolve the selected outcome")
			continue
		}
		prefix := strings.TrimSuffix(split, n.ID)
		for _, a := range p.Graph.Work.Activities {
			key := addressKey(a.Path, a.Node)
			if order.precedes(split, key) && !slices.ContainsFunc(targets, func(t string) bool {
				at := prefix + t
				return key == at || strings.HasPrefix(key, at+"/") || order.precedes(at, key)
			}) {
				inactive[key] = true
			}
		}
	}
	keys := map[string]bool{}
	add := func(path []string, node string) {
		if key, err := staticWorkPath(p, path, node); err == nil {
			keys[key] = true
		}
	}
	add(q.Path, q.Node)
	for _, e := range q.Exits {
		add(e.Path, e.Node)
	}
	for _, e := range q.Evidence {
		if e != nil {
			add(e.Path, e.Node)
		}
	}
	for _, route := range q.Routes {
		add(route.Path, route.Node)
	}
	for key := range keys {
		if inactive[key] {
			r.gap("branch", "unknown", "inactive source "+key, "Use only the selected route")
		}
		for split, n := range order.nodes {
			if n.Branch != nil && !seen[split] && order.precedes(split, key) && !order.allCases(split, []string{key}) {
				r.gap("branch", "missing", "unresolved branch "+split+" for "+key, "Supply the selected outcome and source result")
			}
		}
	}
	return inactive
}

// Index iteration labels by their enclosing invocation. A root consumer
// may observe many branches but only one iteration of a given loop.
func consistentIterations(p Composition, q ReadinessRequest) bool {
	seen := map[string]string{}
	routes := map[string]RouteEvidence{}
	add := func(path []string) bool {
		for i := 0; i+1 < len(path); i++ {
			n, _, _, err := resolveWork(p, path[:i], path[i])
			if err != nil || n.Kind != "loop" {
				continue
			}
			key := strings.Join(path[:i+1], "/")
			if prior := seen[key]; prior != "" && prior != path[i+1] {
				return false
			}
			seen[key] = path[i+1]
			i++
		}
		return true
	}
	for _, b := range append(slices.Clone(q.Bundles), q) {
		if !add(b.Path) {
			return false
		}
		for _, e := range b.Exits {
			if !add(e.Path) {
				return false
			}
		}
		for _, e := range b.Evidence {
			if e != nil && !add(e.Path) {
				return false
			}
		}
		for _, e := range b.Routes {
			if !add(e.Path) {
				return false
			}
			if prev, ok := routes[e.OccurrenceID]; ok && (prev.Outcome != e.Outcome || prev.ResultRef != e.ResultRef) {
				return false
			}
			routes[e.OccurrenceID] = e
		}
	}
	return true
}

// ExitEvidence is an offline reference to an owner-qualified result. A
// matching receipt digest establishes consistency only, never authority.
type ExitEvidence struct {
	Path            []string `json:"path,omitempty"`
	Node            string   `json:"node"`
	Unit            string   `json:"unit"`
	Role            string   `json:"role"`
	OccurrenceID    string   `json:"occurrence_id"`
	CandidateDigest string   `json:"candidate_digest"`
	GraphDigest     string   `json:"graph_digest"`
	ResultRef       string   `json:"result_ref"`
	EvaluationRef   string   `json:"evaluation_ref"`
	Outcome         string   `json:"outcome"`
	AcceptedAt      int64    `json:"accepted_at"`
	Commit          string   `json:"commit,omitempty"`
	Receipt         string   `json:"receipt,omitempty"`
}

func (e ExitEvidence) receiptBinding() string {
	return "commit-v1:" + scopeDigest(e.GraphDigest, e.Unit, e.OccurrenceID, e.CandidateDigest, e.ResultRef, e.EvaluationRef, e.Commit)
}

func checkDependencies(p FactoryProposal, q ReadinessRequest, r *ReadinessResult) {
	if !consistentIterations(p.Composition, q) {
		r.gap("scope", "stale", "incompatible loop iterations", "Use one qualified iteration per loop invocation")
		return
	}
	w := p.Composition.Graph.Work
	inactive := inactiveSources(p.Composition, q, r)
	units := map[string]WorkUnit{}
	for _, u := range w.Units {
		units[u.ID] = u
	}
	required := map[string]bool{}
	for _, id := range q.Units {
		for _, dep := range units[id].DependsOn {
			required[dep] = true
		}
	}

	// Delivery inputs and unit exits use the same owner evidence. Preparation
	// inputs instead use the managed role-specific checks.
	inputs := map[string]bool{}
	if target := activityAt(p.Composition, q.Path, q.Node); target != nil {
		n, _, _, _ := resolveWork(p.Composition, q.Path, q.Node)
		for _, r := range p.Composition.Resources {
			if r.ID == n.Resource && r.Obligations == nil {
				for _, key := range target.Inputs {
					inputs[key] = true
				}
			}
		}
	}
	type source struct{ unit, role, key string }
	seen := map[source]bool{}
	qualified := map[[2]string]bool{}
	refs := map[string]string{}
	for _, e := range q.Exits {
		a := activityAt(p.Composition, e.Path, e.Node)
		_, occ, _, err := resolveWork(p.Composition, e.Path, e.Node)
		if err != nil || a == nil {
			r.gap(e.Role, "unknown", "invalid source path", "Resolve the exact occurrence")
			continue
		}
		key := addressKey(a.Path, a.Node)
		s := source{e.Unit, e.Role, key}
		exit := required[e.Unit] && slices.Contains(a.Exits, e.Role)
		input := inputs[key] && a.Role == e.Role
		valid := occ == e.OccurrenceID && compatiblePaths(p.Composition, q.Path, e.Path) && slices.Contains(a.Units, e.Unit) &&
			(exit || input) && !seen[s] && e.GraphDigest == p.Composition.GraphDigest && e.CandidateDigest == q.CandidateDigest && e.Outcome == "accepted" && e.AcceptedAt > 0 && e.ResultRef != "" && e.EvaluationRef != "" && e.ResultRef != e.EvaluationRef
		for _, ref := range []string{e.ResultRef, e.EvaluationRef} {
			if prior := refs[ref]; prior != "" && prior != occ {
				valid = false
			}
			refs[ref] = occ
		}
		if e.Role == "commit" {
			valid = valid && slices.Contains(units[e.Unit].Effects, "commit") && e.Commit != "" && e.Receipt == e.receiptBinding()
		} else {
			valid = valid && e.Commit == "" && e.Receipt == ""
		}
		if !valid || inactive[key] {
			r.gap(e.Role, "stale", "invalid exit for "+e.Unit+" at "+e.OccurrenceID, "Resolve the qualified source and candidate")
			continue
		}
		if input {
			delete(inputs, key)
		}
		seen[s] = true
		if exit {
			qualified[[2]string{e.Unit, e.Role}] = true
		}
	}
	for _, u := range w.Units {
		if required[u.ID] {
			for _, role := range u.Exits {
				if !qualified[[2]string{u.ID, role}] {
					r.gap(role, "missing", "no active exit for "+u.ID, "Resolve an accepted source on the selected route")
				}
			}
		}
	}
	for _, a := range w.Activities {
		key := addressKey(a.Path, a.Node)
		if inputs[key] {
			r.gap(a.Role, "missing", "missing input "+key+" for "+q.OccurrenceID, "Supply the accepted source result")
		}
		if inactive[key] {
			continue
		}
		for _, id := range a.Units {
			if !required[id] {
				continue
			}
			for _, role := range a.Exits {
				if !seen[source{id, role, key}] {
					r.gap(role, "missing", "incomplete predecessor "+id+" at "+key+" for "+q.OccurrenceID, "Resolve the accepted "+role+" result for "+id)
				}
			}
		}
	}
}
