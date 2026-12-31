package workflow

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// CheckFactoryWork runs after structural validation, when both managed
// sources are available. Historical proposals remain inspectable.
func CheckFactoryWork(p FactoryProposal, policy FactoryPolicy, catalog CompositionCatalog) error {
	if p.Factory.PolicyRef.Digest != policy.Digest {
		return fmt.Errorf("factory policy pin changed")
	}
	if policy.Revision < 3 {
		return nil
	}
	w := p.Composition.Graph.Work
	if w == nil {
		return fmt.Errorf("missing graph work declaration")
	}
	owners := map[string]string{}
	for _, entry := range catalog.Resources {
		if o := entry.Contract.Obligations; o != nil {
			owners[o.Output] = entry.Contract.ID
		}
	}
	for _, a := range w.Activities {
		addr, err := walkWork(p.Composition, a.Path, a.Node, false)
		if err != nil {
			return err
		}
		if owner := owners[a.Role]; owner != "" && addr.node.Resource != owner {
			return fmt.Errorf("activity %s requires managed %s for %s", addr.key, owner, a.Role)
		}
	}
	for _, r := range p.Composition.Resources {
		pin, managed := policy.PhaseBindings[r.ID]
		if !managed && r.Obligations == nil {
			continue
		}
		if !managed || pin.Digest != r.Digest || !slices.ContainsFunc(catalog.Resources, func(entry CatalogResource) bool { return reflect.DeepEqual(entry.Contract, r) }) {
			return fmt.Errorf("unresolved managed descriptor %s", r.ID)
		}
	}
	return nil
}

func sortedUnits(units []string) []string { out := slices.Clone(units); slices.Sort(out); return out }
func addressKey(path []string, node string) string {
	return strings.Join(append(slices.Clone(path), node), "/")
}
func activityAt(p Composition, path []string, node string) *WorkActivity {
	key, err := staticWorkPath(p, path, node)
	if err != nil || p.Graph.Work == nil {
		return nil
	}
	for i, a := range p.Graph.Work.Activities {
		if addressKey(a.Path, a.Node) == key {
			return &p.Graph.Work.Activities[i]
		}
	}
	return nil
}

const scopedPrefix = "readiness-v2:"

// Only concrete JSON primitives, maps and records are accepted here.
func scopeDigest(values ...any) string {
	d, err := compositionDigest(values)
	if err != nil {
		return ""
	}
	return d
}
func releaseDigest(p FactoryProposal, q ReadinessRequest, path []string, node, role, depth string, inputs map[string]string, r ResourceContract) string {
	a := activityAt(p.Composition, path, node)
	_, occ, bindings, err := resolveWork(p.Composition, path, node)
	if a == nil || err != nil {
		return ""
	}
	values := []any{"release-v2", p.Composition.GraphDigest, p.Factory.PolicyRef.Digest, p.Factory.Backend.ProfileDigest, r.Digest, occ, bindings, sortedUnits(a.Units), role, depth, q.Subject, q.Complexity, q.InputDigest, q.CandidateDigest, inputs, q.Exits}
	if len(q.Routes) > 0 {
		values = append(values, q.Routes)
	}
	return scopeDigest(values...)
}

func evaluationBinding(e *PhaseEvidence) string {
	return scopedPrefix + scopeDigest("evaluation-v2", e.Release, e.Document, e.Sections, e.ResultRef, e.EvaluationRef, e.Disposition, e.ReasonRef, e.RetainedFor, e.CreatedAt, e.AcceptedAt, e.Evaluation.Attempt, e.Evaluation.ProducerRunID)
}

// Two descendants of the same loop must agree on every shared iteration.
func compatiblePaths(p Composition, left, right []string) bool {
	for i := 0; i < min(len(left), len(right)); i++ {
		if left[i] != right[i] {
			if i == 0 {
				return true
			}
			n, _, _, err := resolveWork(p, left[:i-1], left[i-1])
			return err != nil || n.Kind != "loop"
		}
	}
	return true
}

func covers(have, want []string) bool {
	for _, u := range want {
		if !slices.Contains(have, u) {
			return false
		}
	}
	return true
}

func deliveryProducer(n GraphNode, v *NodeEvaluation, coordinator string) bool {
	return n.Execution != nil && n.Execution.Kind == v.ProducerKind && (v.ProducerKind == "inline") == (v.ProducerRunID == coordinator)
}

func (c preparationCheck) scopedEvidence(e *PhaseEvidence, r ResourceContract, role, depth string, inputs []string) bool {
	p, q := c.proposal, c.request
	n, occ, _, err := resolveWork(p.Composition, e.Path, e.Node)
	if err != nil || n.Resource != r.ID || occ != e.Evaluation.OccurrenceID || !compatiblePaths(p.Composition, e.Path, q.Path) {
		return false
	}
	src := activityAt(p.Composition, e.Path, e.Node)
	if r.Obligations == nil && !deliveryProducer(n, e.Evaluation, q.Coordinator) {
		return false
	}
	dst := activityAt(p.Composition, q.Path, q.Node)
	if src == nil || dst == nil || !covers(src.Units, q.Units) {
		return false
	}
	if r.Obligations == nil || r.Obligations.Output == q.Role {
		if occ != q.OccurrenceID {
			return false
		}
	} else if !slices.Contains(dst.Inputs, addressKey(src.Path, src.Node)) {
		return false
	}
	if e.Disposition == "skip" {
		if r.Obligations == nil {
			return false
		}
		inputs = nil
		if !slices.Equal(sortedUnits(src.Units), q.Units) {
			return false
		}
	}
	if occ == q.OccurrenceID && e.Release != nil {
		for _, exit := range q.Exits {
			if exit.AcceptedAt >= e.Release.At {
				return false
			}
		}
	}
	if e.Release == nil || !c.validRelease(e, inputs) || e.Release.Snapshot != releaseDigest(p, q, e.Path, e.Node, role, depth, e.Release.Inputs, r) {
		return false
	}
	count := 0
	for _, ref := range e.Evaluation.EvidenceRefs {
		if strings.HasPrefix(ref, readinessPrefix) {
			return false
		}
		if strings.HasPrefix(ref, scopedPrefix) {
			count++
			if ref != evaluationBinding(e) {
				return false
			}
		}
	}
	if count != 1 {
		return false
	}
	if e.Document != nil && (role == "plan" || role == "direction") {
		for _, key := range []string{"cause", "current", "proposal", "reason", "tradeoffs", "risks", "tests", "visual"} {
			ref := e.Sections[key]
			if key == "visual" && ref == "" {
				ref = e.Sections["visual-omission"]
			}
			if !q.distinctReason(ref) || !slices.Contains(e.Evaluation.EvidenceRefs, ref) || e.Evaluation.Predicates[key] != "passed" {
				return false
			}
		}
	}
	return true
}

func checkHostAccess(q ReadinessRequest, result *ReadinessResult) {
	for _, access := range []string{"task", "run", "workspace", "reports", "cache", "journal", "transport"} {
		if q.Access[access] != "confirmed" {
			result.gap(access, "unknown", "host access unconfirmed", "Verify access for this operation before release")
		}
	}
	if q.Access["display"] != "confirmed" && q.Access["display"] != "deferred" {
		result.gap("display", "unknown", "display route unresolved", "Qualify the display or record deferred sync")
	}
}

// Delivery resources carry their own predicates and producer roles, without
// inheriting the preparation phases' document and lane requirements.
func deliveryReadiness(p FactoryProposal, q ReadinessRequest, r ResourceContract, out ReadinessResult) ReadinessResult {
	if q.Stage == "release" {
		checkHostAccess(q, &out)
		if len(out.Gaps) == 0 {
			out.Snapshot = releaseDigest(p, q, q.Path, q.Node, q.Role, "", map[string]string{}, r)
		}
	} else {
		check := preparationCheck{p, q, &out, map[string]bool{}, q.Role}
		check.require(q.Role, r, "", nil, false)
	}
	out.Ready = len(out.Gaps) == 0
	return out
}

func checkDecision(p FactoryProposal, q ReadinessRequest, policy FactoryPolicy, catalog CompositionCatalog) ReadinessResult {
	out := ReadinessResult{SchemaVersion: 2, Gaps: []ReadinessGap{}}
	fail := func(msg string) {
		out.gap("checkpoint", "unknown", msg, "Supply each declared output exactly once for "+q.OccurrenceID)
	}
	n, occ, _, err := resolveWork(p.Composition, q.Path, q.Node)
	key, _ := staticWorkPath(p.Composition, q.Path, q.Node)
	decisions := p.Composition.Graph.Work.Decisions
	i := slices.IndexFunc(decisions, func(d WorkDecision) bool { return addressKey(d.Path, d.Node) == key })
	if err != nil || n.Kind != "checkpoint" || occ != q.OccurrenceID || i < 0 || !slices.Contains(p.Composition.ControlPolicy.HumanCheckpoints, n.Checkpoint) || q.Checkpoint != "" || len(q.Current)+len(q.Evidence)+len(q.Exits) > 0 || !slices.Equal(sortedUnits(decisions[i].Units), q.Units) {
		fail("wrong decision scope")
		return out
	}
	expected := decisions[i].Outputs
	if len(q.Routes) > 0 || !consistentIterations(p.Composition, q) {
		fail("conflicting source scopes")
		return out
	}
	bound := map[string]string{}
	refs := map[string]bool{}
	var paths [][]string
	for _, b := range q.Bundles {
		source, err := staticWorkPath(p.Composition, b.Path, b.Node)
		if err != nil || !slices.Contains(expected, source) || bound[source] != "" || !compatiblePaths(p.Composition, q.Path, b.Path) || b.SchemaVersion != 2 || b.Stage != "result" || b.Checkpoint != "" || b.Bundles != nil || b.Coordinator != q.Coordinator || b.CandidateDigest != q.CandidateDigest {
			fail("unexpected or duplicate output " + source)
			continue
		}
		r := checkOutput(p, b, policy, catalog, ReadinessResult{SchemaVersion: 2})
		for _, gap := range r.Gaps {
			gap.Cause = source + ": " + gap.Cause
			out.Gaps = append(out.Gaps, gap)
		}
		if r.Ready {
			e := b.Evidence[b.Role]
			if refs[e.ResultRef] || refs[e.EvaluationRef] || slices.ContainsFunc(paths, func(path []string) bool { return !compatiblePaths(p.Composition, path, b.Path) }) {
				fail("conflicting output evidence " + source)
				continue
			}
			paths = append(paths, b.Path)
			refs[e.ResultRef], refs[e.EvaluationRef] = true, true
			bound[source] = evaluationBinding(e)
		}
	}
	for _, source := range expected {
		if bound[source] == "" {
			fail("missing qualified output " + source)
		}
	}
	out.Ready = len(out.Gaps) == 0
	if out.Ready {
		out.DecisionDigest = scopeDigest("decision-v2", p.Composition.GraphDigest, occ, q.Units, bound)
	}
	return out
}
