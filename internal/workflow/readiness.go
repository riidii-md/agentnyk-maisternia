package workflow

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// PhaseObligations is part of the pinned resource descriptor. The existing
// acceptance predicates apply to its output. Historical descriptors omit it.
type PhaseObligations struct {
	Version        int      `json:"version"`
	Subject        string   `json:"subject"`
	SemanticInputs []string `json:"semantic_inputs"`
	Prerequisites  []string `json:"prerequisites"`
	Lanes          []string `json:"lanes"`
	Output         string   `json:"output"`
	Depth          string   `json:"depth"`
}

type ReadinessRequest struct {
	Path            []string                  `json:"path,omitempty"`
	Units           []string                  `json:"units,omitempty"`
	Role            string                    `json:"role,omitempty"`
	Bundles         []ReadinessRequest        `json:"bundles,omitempty"`
	Exits           []ExitEvidence            `json:"exits,omitempty"`
	Routes          []RouteEvidence           `json:"routes,omitempty"`
	SchemaVersion   int                       `json:"schema_version"`
	Node            string                    `json:"node"`
	Stage           string                    `json:"stage"`
	Checkpoint      string                    `json:"checkpoint,omitempty"`
	OccurrenceID    string                    `json:"occurrence_id"`
	Coordinator     string                    `json:"coordinator"`
	Subject         string                    `json:"subject"`
	Complexity      string                    `json:"complexity"`
	InputDigest     string                    `json:"input_digest"`
	CandidateDigest string                    `json:"candidate_digest"`
	Access          map[string]string         `json:"access,omitempty"`
	Current         map[string]PhaseDocument  `json:"current"`
	Evidence        map[string]*PhaseEvidence `json:"evidence"`
}

type PhaseDocument struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest"`
	Depth    string `json:"depth"`
}

// All positions refer to a single owner-ordered history, never file times.
type PhaseRelease struct {
	Snapshot string            `json:"snapshot,omitempty"`
	At       int64             `json:"at"`
	Inputs   map[string]string `json:"inputs"`
}

type PhaseEvidence struct {
	Node          string            `json:"node,omitempty"`
	Path          []string          `json:"path,omitempty"`
	Sections      map[string]string `json:"sections,omitempty"`
	Subject       string            `json:"subject,omitempty"`
	ResultRef     string            `json:"result_ref,omitempty"`
	EvaluationRef string            `json:"evaluation_ref,omitempty"`
	Disposition   string            `json:"disposition,omitempty"`
	ReasonRef     string            `json:"reason_ref,omitempty"`
	RetainedFor   string            `json:"retained_for,omitempty"`
	CreatedAt     int64             `json:"created_at,omitempty"`
	AcceptedAt    int64             `json:"accepted_at,omitempty"`
	Document      *PhaseDocument    `json:"document,omitempty"`
	Release       *PhaseRelease     `json:"release,omitempty"`
	Evaluation    *NodeEvaluation   `json:"evaluation,omitempty"`
}

type ReadinessResult struct {
	Snapshot       string            `json:"snapshot,omitempty"`
	DecisionDigest string            `json:"decision_digest,omitempty"`
	SchemaVersion  int               `json:"schema_version"`
	Ready          bool              `json:"ready"`
	Gaps           []ReadinessGap    `json:"gaps"`
	Inputs         map[string]string `json:"inputs,omitempty"`
}

type ReadinessGap struct {
	Role   string `json:"role"`
	Status string `json:"status"`
	Cause  string `json:"cause"`
	Next   string `json:"next"`
}

// CheckReadiness checks supplied facts offline. The owner still authenticates
// sources, accepts evaluations and records releases in the existing journal.
func CheckReadiness(root, factoryPath, requestPath string) (ReadinessResult, error) {
	p, err := LoadFactory(root, factoryPath)
	if err != nil {
		return ReadinessResult{}, err
	}
	value, data, err := loadCompositionDocument(requestPath, 256<<10)
	if err != nil {
		return ReadinessResult{}, err
	}
	schema, err := compileCompositionSchema(root, "#/$defs/readiness_request")
	if err != nil {
		return ReadinessResult{}, err
	}
	var q ReadinessRequest
	if schema.Validate(value) != nil || decodeStrictJSON(data, &q) != nil {
		return ReadinessResult{}, fmt.Errorf("invalid phase readiness request")
	}
	policy, err := LoadFactoryPolicy(root)
	if err != nil {
		return ReadinessResult{}, err
	}
	catalog, err := LoadCompositionCatalog(root)
	if err != nil {
		return ReadinessResult{}, err
	}
	return evaluateReadiness(p, q, policy, catalog), nil
}

func (r *ReadinessResult) gap(role, status, cause, next string) {
	r.Gaps = append(r.Gaps, ReadinessGap{role, status, cause, next})
}

func evaluateReadiness(p FactoryProposal, q ReadinessRequest, policy FactoryPolicy, catalog CompositionCatalog) ReadinessResult {
	result := ReadinessResult{SchemaVersion: 1, Gaps: []ReadinessGap{}}
	if p.Factory.PolicyRef.Digest != policy.Digest || policy.Revision < 2 {
		result.gap("policy", "stale", "different or legacy policy", "Resolve the saved pins and journal before continuing")
		return result
	}
	if policy.Revision >= 3 {
		result.SchemaVersion = 2
		if q.SchemaVersion != 2 {
			result.gap("policy", "stale", "scoped evidence required", "Use a version 2 request with the current work declaration")
			return result
		}
		if err := CheckFactoryWork(p, policy, catalog); err != nil {
			result.gap("resource", "unknown", err.Error(), "Resolve the managed contracts and work declaration")
			return result
		}
		if q.Stage == "checkpoint" {
			return checkDecision(p, q, policy, catalog)
		}
		if q.Bundles != nil || q.Checkpoint != "" {
			result.gap("checkpoint", "unknown", "unexpected decision fields", "Submit a separate checkpoint request")
			return result
		}
	} else if q.SchemaVersion != 1 {
		result.gap("policy", "stale", "incompatible evidence version", "Resolve the matching policy")
		return result
	}
	return checkOutput(p, q, policy, catalog, result)
}

func checkOutput(p FactoryProposal, q ReadinessRequest, policy FactoryPolicy, catalog CompositionCatalog, result ReadinessResult) ReadinessResult {
	nodes := map[string]GraphNode{}
	for _, n := range p.Composition.Graph.Body.Nodes {
		nodes[n.ID] = n
	}
	node := nodes[q.Node]
	if q.SchemaVersion == 2 {
		n, occ, _, err := resolveWork(p.Composition, q.Path, q.Node)
		a := activityAt(p.Composition, q.Path, q.Node)
		if err != nil || occ != q.OccurrenceID || a == nil || a.Role != q.Role || !slices.Equal(sortedUnits(a.Units), q.Units) {
			result.gap(q.Role, "unknown", "wrong occurrence or unit coverage", "Resolve the exact activity and sorted units")
			return result
		}
		node = n
		checkDependencies(p, q, &result)
		for _, r := range p.Composition.Resources {
			if r.ID == node.Resource && r.Obligations == nil {
				return deliveryReadiness(p, q, r, result)
			}
		}
	}
	managed := map[string]ResourceContract{}
	for _, entry := range catalog.Resources {
		r := entry.Contract
		if r.Obligations != nil && policy.PhaseBindings[r.ID].Digest == r.Digest {
			managed[r.ID] = r
		}
	}
	target, ok := managed[node.Resource]
	if !ok || node.Kind != "phase" {
		result.gap("resource", "unknown", "unresolved preparation phase", "Resolve the exact managed phase and occurrence")
		return result
	}
	for _, declared := range p.Composition.Resources {
		trusted, found := managed[declared.ID]
		if !found {
			continue
		}
		if trusted.ID != target.ID && !slices.Contains(target.Obligations.Prerequisites, trusted.Obligations.Output) {
			continue
		}
		if !reflect.DeepEqual(trusted, declared) {
			result.gap("resource", "stale", "descriptor differs from managed "+declared.ID, "Restore the exact pinned contract")
			return result
		}
	}
	if q.Stage == "checkpoint" {
		checkpoint := nodes[q.Checkpoint]
		if checkpoint.Kind != "checkpoint" || !slices.Contains(p.Composition.ControlPolicy.HumanCheckpoints, checkpoint.Checkpoint) || !slices.Contains(checkpoint.DependsOn, node.ID) {
			result.gap("checkpoint", "unknown", "no selected dependent checkpoint", "Use the accepted graph and exact decision channel")
		}
	} else if q.Checkpoint != "" {
		result.gap("checkpoint", "unknown", "unexpected decision request", "Keep release and result checks separate from decisions")
	}
	if q.Stage == "release" {
		checkHostAccess(q, &result)
	}
	check := preparationCheck{p, q, &result, map[string]bool{}, target.Obligations.Output}
	// Obligations declare the complete prerequisite role set. A retained
	// result may satisfy a role without a corresponding graph node.
	outputs := map[string]ResourceContract{}
	for _, r := range managed {
		output := r.Obligations.Output
		if _, duplicate := outputs[output]; duplicate {
			result.gap("resource", "unknown", "ambiguous output role", "Resolve the managed catalog")
			return result
		}
		outputs[output] = r
	}
	for _, role := range target.Obligations.Prerequisites {
		if role == "brief" {
			if r, found := managed["assess"]; found {
				check.require(role, r, "brief", nil, false)
			} else {
				result.gap("resource", "unknown", "missing brief contract", "Resolve the managed catalog")
			}
			continue
		}
		r, found := outputs[role]
		if !found {
			result.gap("resource", "unknown", "missing "+role+" contract", "Resolve the managed catalog")
			continue
		}
		check.phase(r, false)
	}
	check.phase(target, q.Stage == "release")
	result.Ready = len(result.Gaps) == 0
	return result
}

type preparationCheck struct {
	proposal     FactoryProposal
	request      ReadinessRequest
	result       *ReadinessResult
	seen         map[string]bool
	targetOutput string
}

func (c preparationCheck) phase(r ResourceContract, release bool) {
	o := r.Obligations
	inputs := slices.Clone(o.Prerequisites)
	if len(o.Lanes) > 0 {
		for _, lane := range o.Lanes {
			c.require(lane, r, "", o.Prerequisites, true)
		}
		inputs = append(inputs, o.Lanes...)
		synthesis := r.ID + "-synthesis"
		c.require(synthesis, r, "", inputs, false)
		inputs = append(inputs, synthesis)
	}
	if !release {
		c.require(o.Output, r, o.Depth, inputs, false)
		return
	}
	if len(c.result.Gaps) > 0 {
		return
	}
	snapshot := map[string]string{}
	for _, role := range inputs {
		source := c.request.Evidence[role]
		if source == nil || !c.seen[source.ResultRef] {
			c.result.gap(role, "unknown", "unresolved prerequisite", "Resolve the declared input role")
			return
		}
		snapshot[role] = source.ResultRef
	}
	c.result.Inputs = snapshot
	if c.request.SchemaVersion == 2 {
		q := c.request
		c.result.Snapshot = releaseDigest(c.proposal, q, q.Path, q.Node, o.Output, o.Depth, snapshot, r)
	}
}

const readinessPrefix = "readiness-v1:"

// The evaluation must identify exactly one reviewed version, even when
// the caller replaces both the current document and the evidence copy.
func (e PhaseEvidence) bindsReview(complexity string) bool {
	digest, err := compositionDigest([]any{complexity, e.Document})
	if err != nil {
		return false
	}
	found := false
	for _, ref := range e.Evaluation.EvidenceRefs {
		if strings.HasPrefix(ref, readinessPrefix) {
			if found || ref != readinessPrefix+digest || ref == e.ResultRef || ref == e.EvaluationRef || e.Document != nil && ref == e.Document.ID {
				return false
			}
			found = true
		}
	}
	return found
}

func (q ReadinessRequest) distinctReason(ref string) bool {
	if ref == "" || strings.HasPrefix(ref, readinessPrefix) || strings.HasPrefix(ref, scopedPrefix) {
		return false
	}
	for _, e := range q.Evidence {
		if e != nil && (ref == e.ResultRef || ref == e.EvaluationRef || e.Document != nil && ref == e.Document.ID) {
			return false
		}
	}
	return true
}

func (c preparationCheck) require(role string, r ResourceContract, depth string, inputs []string, lane bool) {
	q := c.request
	e := q.Evidence[role]
	if e == nil || e.Evaluation == nil || e.ResultRef == "" || e.EvaluationRef == "" {
		c.result.gap(role, "missing", "result or evaluation absent", "Collect and evaluate "+role+" evidence")
		return
	}
	v := e.Evaluation
	if c.seen[e.ResultRef] || e.ResultRef == e.EvaluationRef || !slices.Contains(v.EvidenceRefs, e.ResultRef) || !slices.Contains(v.EvidenceRefs, e.EvaluationRef) {
		c.result.gap(role, "unknown", "unbound or duplicate result", "Resolve the distinct source result and evaluation")
		return
	}
	c.seen[e.ResultRef] = true
	if q.SchemaVersion == 2 {
		if c.seen[e.EvaluationRef] {
			c.result.gap(role, "unknown", "duplicate evaluation", "Resolve distinct result and evaluation references")
			return
		}
		c.seen[e.EvaluationRef] = true
	}
	p := c.proposal
	g := p.Composition.Graph
	if v.HomeID != g.HomeID || v.TaskID != g.TaskID || v.RootRunID != g.RootRunID || v.Generation != g.CoordinatorGeneration ||
		v.PolicyDigest != p.Factory.PolicyRef.Digest || v.ProfileDigest != p.Factory.Backend.ProfileDigest || v.CheckRecipeDigest != r.Digest ||
		e.Subject != q.Subject || v.InputDigest != q.InputDigest || v.CandidateDigest != q.CandidateDigest {
		c.result.gap(role, "stale", "source or semantic binding changed", "Reconcile this evidence against the current task and inputs")
		return
	}
	if v.Outcome != "accepted" || v.Predicates[role] != "passed" || e.CreatedAt == 0 || e.AcceptedAt <= e.CreatedAt {
		c.result.gap(role, "unknown", "acceptance unproven", "Record a qualified evaluation after the result")
		return
	}
	if q.SchemaVersion == 2 {
		if !c.scopedEvidence(e, r, role, depth, inputs) {
			c.result.gap(role, "stale", "unbound scope, release or evaluation for "+q.OccurrenceID, "Resolve the source path, accepted inputs and exact document for "+strings.Join(q.Units, ","))
			return
		}
	} else if !e.bindsReview(q.Complexity) {
		c.result.gap(role, "stale", "evaluation binding missing or changed", "Evaluate the exact document and complexity together")
		return
	}
	if e.Disposition == "" || e.Disposition != "produced" && (!q.distinctReason(e.ReasonRef) || !slices.Contains(v.EvidenceRefs, e.ReasonRef)) {
		c.result.gap(role, "missing", "disposition or distinct reason absent", "Bind a production, reuse or justified skip decision")
		return
	}
	if v.GraphDigest != p.Composition.GraphDigest && (e.Disposition != "reuse" || e.RetainedFor != p.Composition.GraphDigest) {
		c.result.gap(role, "stale", "graph changed without retained evidence", "Resolve the owner retention decision for this graph")
		return
	}
	if e.Disposition == "skip" {
		skippable := lane || role == "direction" || role == "direction-synthesis" || role == "plan-synthesis"
		if q.Complexity != "small" || !skippable || role == c.targetOutput || v.ProducerKind != "inline" || v.Predicates["inapplicable"] != "passed" || v.Role != "coordinator" || v.ProducerRunID != q.Coordinator {
			c.result.gap(role, "unknown", "unjustified skip", "Supply applicable evidence or an evaluated small-work exclusion")
		}
		return
	}
	if r.Obligations == nil {
		if v.Role != r.Role || r.Independence == "candidate_author" && v.ProducerRunID == q.Coordinator {
			c.result.gap(role, "unknown", "unqualified activity result", "Resolve the declared producer and independence")
		}
	} else if lane {
		if v.Role != "worker" || v.ProducerKind != "agent" || v.ProducerRunID == q.Coordinator {
			c.result.gap(role, "unknown", "worker result unproven", "Collect the actual analysis worker result")
		}
	} else if v.Role != "coordinator" || v.ProducerKind != "inline" || v.ProducerRunID != q.Coordinator {
		c.result.gap(role, "unknown", "coordinator evaluation absent", "Bind coordinator synthesis to the evaluated results")
	}
	if depth != "" {
		if e.Document == nil || e.Document.Depth != depth || !slices.Contains(v.EvidenceRefs, e.Document.ID) || v.Predicates["readable"] != "passed" {
			c.result.gap(role, "missing", "readable "+depth+" artifact unproven", "Evaluate the complete document at the required depth")
		} else if *e.Document != q.Current[role] {
			c.result.gap(role, "stale", "document revision or digest changed", "Evaluate the current document revision")
		}
	}
	if r.Obligations == nil || role != "brief" && role == r.Obligations.Output {
		for _, predicate := range r.Acceptance {
			if v.Predicates[predicate] != "passed" {
				c.result.gap(role, "unknown", "unproven "+predicate, "Evaluate the required acceptance predicate")
			}
		}
		if role == c.targetOutput && v.OccurrenceID != q.OccurrenceID {
			c.result.gap(role, "stale", "wrong phase occurrence", "Resolve the current occurrence")
		}
	}
	if len(inputs) > 0 && !c.validRelease(e, inputs) {
		c.result.gap(role, "stale", "release did not bind accepted inputs before production", "Retain valid evidence and create a new "+role+" revision after release")
	}
}

func (c preparationCheck) validRelease(e *PhaseEvidence, roles []string) bool {
	release := e.Release
	if release == nil || release.At >= e.CreatedAt || len(release.Inputs) != len(roles) {
		return false
	}
	for _, role := range roles {
		source := c.request.Evidence[role]
		if source == nil || source.AcceptedAt == 0 || source.AcceptedAt >= release.At || release.Inputs[role] != source.ResultRef {
			return false
		}
	}
	return true
}
