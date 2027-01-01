package workflow

import (
	"fmt"
	"slices"
	"strings"
)

// workOrder indexes the already bounded static expansion. A child result
// reaches the parent through its call's completion targets, whose closure
// compositionValidator.body has checked. Iterations are never unrolled.
type workOrder struct {
	nodes  map[string]GraphNode
	before map[string]map[string]bool
}

func (o workOrder) index(body GraphBody, prefix string, resources map[string]ResourceContract) {
	for _, n := range body.Nodes {
		key := prefix + n.ID
		o.nodes[key] = n
		switch n.Kind {
		case "subflow":
			o.index(*resources[n.Resource].Body, key+"/", resources)
		case "loop":
			o.index(n.Loop.Body, key+"/", resources)
		}
	}
}

// Two leaves are ordered exactly when their first distinct enclosing
// invocations are ordered in the nearest common body.
func (o workOrder) precedes(from, to string) bool {
	start := 0
	for start < len(from) && start < len(to) {
		a, _, _ := strings.Cut(from[start:], "/")
		b, _, _ := strings.Cut(to[start:], "/")
		if a == b {
			start += len(a) + 1
			continue
		}
		prefix := to[:start]
		key := prefix + b
		if o.before[key] == nil {
			ancestors := map[string]bool{}
			var visit func(string)
			visit = func(id string) {
				for _, dep := range o.nodes[prefix+id].DependsOn {
					if !ancestors[dep] {
						ancestors[dep] = true
						visit(dep)
					}
				}
			}
			visit(b)
			o.before[key] = ancestors
		}
		return o.before[key][a]
	}
	return false
}

func (o workOrder) allCases(split string, sources []string) bool {
	n := o.nodes[split]
	prefix := strings.TrimSuffix(split, n.ID)
	reaches := func(target string) bool {
		at := prefix + target
		for _, key := range sources {
			if key == at || strings.HasPrefix(key, at+"/") || o.precedes(at, key) {
				return true
			}
		}
		return false
	}
	for _, choice := range n.Branch.Cases {
		if !slices.ContainsFunc(choice.Targets, reaches) {
			return false
		}
	}
	return n.Branch.Unknown != "recovery" || slices.ContainsFunc(n.Branch.RecoveryTargets, reaches)
}

// Fold a complete set of alternatives into its controlling split. Only
// fold the innermost condition, so unrelated partial routes cannot jointly
// establish an unconditional result. The graph is acyclic and bounded.
func (o workOrder) coversRoutes(sources []string) bool {
	for len(sources) > 0 {
		alternatives := map[string][]string{}
		for _, key := range sources {
			inner := ""
			var conditions []string
			for split, n := range o.nodes {
				if n.Branch == nil || !o.precedes(split, key) || o.allCases(split, []string{key}) {
					continue
				}
				conditions = append(conditions, split)
				if inner == "" || o.precedes(inner, split) {
					inner = split
				}
			}
			if inner == "" {
				return true
			}
			// A partial result from intersecting unrelated branches is
			// insufficient to prove coverage of either branch.
			if !slices.ContainsFunc(conditions, func(id string) bool { return id != inner && !o.precedes(id, inner) }) {
				alternatives[inner] = append(alternatives[inner], key)
			}
		}
		sources = nil
		for split, keys := range alternatives {
			if o.allCases(split, keys) {
				sources = append(sources, split)
			}
		}
	}
	return false
}

func workUnits(w *WorkDeclaration) (map[string]WorkUnit, error) {
	units := map[string]WorkUnit{}
	covered := map[string]bool{}
	for id, reason := range w.Exclusions {
		if !slices.Contains(w.Findings, id) || strings.TrimSpace(reason) == "" {
			return nil, fmt.Errorf("invalid exclusion for finding %s", id)
		}
		covered[id] = true
	}
	for _, u := range w.Units {
		if _, exists := units[u.ID]; exists || strings.TrimSpace(u.Scope) == "" {
			return nil, fmt.Errorf("duplicate or empty work unit %s", u.ID)
		}
		units[u.ID] = u
		for _, id := range u.Findings {
			if !slices.Contains(w.Findings, id) || covered[id] {
				return nil, fmt.Errorf("unit %s has unknown or ambiguous finding %s", u.ID, id)
			}
			covered[id] = true
		}
		if u.Detail == "deferred" {
			if len(u.Exits)+len(u.Effects) > 0 {
				return nil, fmt.Errorf("deferred unit %s promises current work", u.ID)
			}
		} else if len(u.Exits) == 0 {
			return nil, fmt.Errorf("unit %s has no promised exit", u.ID)
		}
		for _, effect := range u.Effects {
			switch effect {
			case "publication", "integration", "qualification_canary", "artifact_write", "model_call":
			case "workspace_write":
				if !slices.Contains(u.Exits, "implement") && !slices.Contains(u.Exits, "commit") {
					return nil, fmt.Errorf("unit %s grants an unrequested workspace write", u.ID)
				}
			case "commit":
				if !slices.Contains(u.Exits, "commit") {
					return nil, fmt.Errorf("unit %s grants an unrequested commit", u.ID)
				}
			default:
				return nil, fmt.Errorf("unit %s has unknown effect %s", u.ID, effect)
			}
		}
	}
	for _, id := range w.Findings {
		if !covered[id] {
			return nil, fmt.Errorf("uncovered finding %s", id)
		}
	}
	visiting, done := map[string]bool{}, map[string]bool{}
	var check func(string) error
	check = func(id string) error {
		if done[id] {
			return nil
		}
		if visiting[id] {
			return fmt.Errorf("cyclic work dependency at unit %s", id)
		}
		visiting[id] = true
		for _, dep := range units[id].DependsOn {
			predecessor, ok := units[dep]
			if !ok || units[id].Detail == "current" && predecessor.Detail == "deferred" {
				return fmt.Errorf("unit %s has unavailable dependency %s", id, dep)
			}
			if err := check(dep); err != nil {
				return err
			}
		}
		done[id] = true
		return nil
	}
	for _, u := range w.Units {
		if err := check(u.ID); err != nil {
			return nil, err
		}
	}
	return units, nil
}

func supportsWorkExit(r ResourceContract, role, exit string) bool {
	switch exit {
	case "implement":
		return r.Role == "worker" && slices.Contains(r.Effects, "workspace_write")
	case "verify":
		return r.Role == "verifier" && r.Independence == "candidate_author"
	case "review":
		return r.Role == "reviewer" && r.Independence == "candidate_author"
	case "commit":
		return slices.Contains(r.Effects, "workspace_write")
	default:
		return role == exit
	}
}

func validateWork(p Composition) error {
	w := p.Graph.Work
	units, err := workUnits(w)
	if err != nil {
		return err
	}
	if len(units) == 0 || len(w.Activities) == 0 {
		return fmt.Errorf("work declaration requires units and activities")
	}
	resources := map[string]ResourceContract{}
	for _, r := range p.Resources {
		resources[r.ID] = r
	}
	order := workOrder{nodes: map[string]GraphNode{}, before: map[string]map[string]bool{}}
	order.index(p.Graph.Body, "", resources)
	activities := map[string]WorkActivity{}
	exits := map[string]map[string][]string{}
	writes := map[string][]string{}
	for _, u := range w.Units {
		exits[u.ID] = map[string][]string{}
	}
	for _, a := range w.Activities {
		addr, err := walkWork(p, a.Path, a.Node, false)
		if err != nil {
			return err
		}
		key := addr.key
		if _, ok := activities[key]; ok || addr.node.Kind != "phase" || len(a.Units) == 0 {
			return fmt.Errorf("invalid or duplicate work activity %s", key)
		}
		activities[key] = a
		r := resources[addr.node.Resource]
		if r.Obligations != nil && r.Obligations.Output != a.Role {
			return fmt.Errorf("activity %s requires role %s", key, r.Obligations.Output)
		}
		for _, id := range a.Units {
			u, ok := units[id]
			if !ok || u.Detail != "current" {
				return fmt.Errorf("activity %s has unavailable unit %s", key, id)
			}
			for _, effect := range r.Effects {
				if effect != "model_call" && effect != "artifact_write" && !slices.Contains(u.Effects, effect) {
					return fmt.Errorf("unit %s must authorize %s at %s", id, effect, key)
				}
			}
			if slices.Contains(r.Effects, "workspace_write") && r.Role == "worker" {
				writes[id] = append(writes[id], key)
			}
			for _, exit := range a.Exits {
				if !slices.Contains(u.Exits, exit) || !supportsWorkExit(r, a.Role, exit) || exit == "commit" && !slices.Contains(u.Effects, "commit") {
					return fmt.Errorf("unit %s has unsupported exit %s at %s", id, exit, key)
				}
				exits[id][exit] = append(exits[id][exit], key)
			}
		}
	}
	for _, u := range w.Units {
		for _, exit := range u.Exits {
			sources := exits[u.ID][exit]
			if !order.coversRoutes(sources) {
				return fmt.Errorf("unit %s needs reachable %s evidence on every route", u.ID, exit)
			}
			if exit == "verify" {
				for _, write := range writes[u.ID] {
					var checks []string
					for _, check := range sources {
						if order.precedes(write, check) {
							checks = append(checks, check)
						}
					}
					if !order.coversRoutes(checks) {
						return fmt.Errorf("unit %s requires verification after %s", u.ID, write)
					}
				}
			}
		}
	}
	for key, a := range activities {
		for _, input := range a.Inputs {
			if _, ok := activities[input]; !ok || !order.precedes(input, key) {
				return fmt.Errorf("activity %s needs prior input %s", key, input)
			}
		}
		for _, id := range a.Units {
			for _, dep := range units[id].DependsOn {
				for exit, sources := range exits[dep] {
					for _, source := range sources {
						if !order.precedes(source, key) {
							return fmt.Errorf("unit %s at %s must follow %s exit %s at %s", id, key, dep, exit, source)
						}
					}
				}
			}
		}
	}
	return order.validateDecisions(p, activities)
}

func (o workOrder) validateDecisions(p Composition, activities map[string]WorkActivity) error {
	decisions := map[string]bool{}
	for _, d := range p.Graph.Work.Decisions {
		addr, err := walkWork(p, d.Path, d.Node, false)
		if err != nil {
			return err
		}
		key := addr.key
		if addr.node.Kind != "checkpoint" || decisions[key] || len(d.Outputs) == 0 || len(d.Outputs) > 64 {
			return fmt.Errorf("invalid or duplicate work decision %s", key)
		}
		decisions[key] = true
		covered := map[string]bool{}
		for _, output := range d.Outputs {
			a, ok := activities[output]
			if !ok || !o.precedes(output, key) || !o.coversRoutes([]string{output}) {
				return fmt.Errorf("decision %s needs prior output %s", key, output)
			}
			for _, id := range a.Units {
				if !slices.Contains(d.Units, id) {
					return fmt.Errorf("decision %s omits unit %s", key, id)
				}
				covered[id] = true
			}
		}
		if len(covered) != len(d.Units) {
			return fmt.Errorf("decision %s covers undeclared outputs", key)
		}
	}
	for key, n := range o.nodes {
		if n.Kind == "phase" && activities[key].Node == "" || n.Kind == "checkpoint" && !decisions[key] {
			return fmt.Errorf("missing work binding for %s", key)
		}
	}
	return nil
}
