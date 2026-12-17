package workflow

import (
	"encoding/json"
	"fmt"
	"slices"
)

// FactoryProposal adds execution/delivery choices to the shared proposal. Its
// binding digest identifies these choices separately from the managed policy.
type FactoryProposal struct {
	SchemaVersion int            `json:"schema_version"`
	Composition   Composition    `json:"composition"`
	Factory       FactoryBinding `json:"factory"`
	FactoryDigest string         `json:"-"`
}

type FactoryBinding struct {
	PermissionProfile string             `json:"permission_profile,omitempty"`
	WorkerMode        string             `json:"worker_mode,omitempty"`
	RepairPath        *FactoryRepairPath `json:"repair_path,omitempty"`

	Entry               string              `json:"entry"`
	Executor            string              `json:"executor,omitempty"`
	PolicyRef           PinnedReference     `json:"policy_ref"`
	Backend             FactoryBackend      `json:"backend"`
	RepairRuleIDs       []string            `json:"repair_rule_ids"`
	MaxRepairIterations int                 `json:"max_repair_iterations"`
	Integrations        []PinnedReference   `json:"integrations"`
	VerificationTargets []ExecutionTarget   `json:"verification_targets"`
	Publication         FactoryPublication  `json:"publication"`
	PullRequest         *FactoryPullRequest `json:"pull_request,omitempty"`
}

type FactoryBackend struct {
	Kind          string          `json:"kind"`
	ProfileDigest string          `json:"profile_digest"`
	Host          ExecutionTarget `json:"host"`
	Workspace     ExecutionTarget `json:"workspace"`
}
type PinnedReference struct {
	ID     string `json:"id"`
	Digest string `json:"digest"`
}
type FactoryPublication struct {
	Kind          string `json:"kind"`
	ProfileDigest string `json:"profile_digest,omitempty"`
	MergePolicy   string `json:"merge_policy,omitempty"`
}
type FactoryPullRequest struct {
	Reference    string `json:"reference"`
	ExpectedHead string `json:"expected_head"`
}

func ValidateFactory(repoRoot, path string) error { _, err := LoadFactory(repoRoot, path); return err }

func LoadFactory(repoRoot, path string) (FactoryProposal, error) {
	document, data, err := loadCompositionDocument(path, maxConfigurationSize)
	if err != nil {
		return FactoryProposal{}, err
	}
	object, ok := document.(map[string]any)
	if !ok {
		return FactoryProposal{}, fmt.Errorf("factory proposal must be an object")
	}
	schema, err := compileCompositionSchema(repoRoot, "#/$defs/factory_proposal")
	if err != nil {
		return FactoryProposal{}, err
	}
	if err := schema.Validate(document); err != nil {
		return FactoryProposal{}, fmt.Errorf("factory proposal schema validation failed")
	}
	var proposal FactoryProposal
	if err := decodeStrictJSON(data, &proposal); err != nil {
		return FactoryProposal{}, fmt.Errorf("invalid factory proposal fields")
	}
	compositionValue := object["composition"]
	compositionData, err := json.Marshal(compositionValue)
	if err != nil {
		return FactoryProposal{}, fmt.Errorf("cannot canonicalize factory composition")
	}
	proposal.Composition, err = loadCompositionDocumentValue(repoRoot, compositionValue, compositionData)
	if err != nil {
		return FactoryProposal{}, err
	}
	if err := proposal.validateBinding(); err != nil {
		return FactoryProposal{}, err
	}
	proposal.FactoryDigest, err = compositionDigest(object["factory"])
	return proposal, err
}

func (p FactoryProposal) validateBinding() error {
	f, c := p.Factory, p.Composition
	bad := func(message string) error { return fmt.Errorf("factory policy: %s", message) }
	if f.PolicyRef.ID != "factory-v1" {
		return bad("a managed factory-v1 policy reference is required")
	}
	if f.PermissionProfile != "" && (f.PermissionProfile == "isolated") != (f.Backend.Kind != "plain") {
		return bad("permission profile and workspace backend disagree")
	}
	if f.WorkerMode != "" && f.Executor != "native" || f.WorkerMode == "session" && f.Backend.Kind != "plain" {
		return bad("named Tatami sessions require native host execution")
	}
	if f.RepairPath != nil && (f.Executor != "native" || !f.RepairPath.valid(c, f.RepairRuleIDs)) {
		return bad("invalid conditional repair and independent recheck path")
	}
	caps := c.Assessment.RequiredCapabilities
	switch f.Executor {
	case "", "tatami": // Existing proposals keep their original executor and digest.
		if !slices.Contains(caps, "composed-execution-v1") || !slices.Contains(caps, "factory-v1") {
			return bad("required Tatami capabilities must be declared")
		}
	case "native":
		needsTatami := func(required []string) bool {
			return slices.Contains(required, "composed-execution-v1") || slices.Contains(required, "factory-v1")
		}
		if c.ContractRef != nil || needsTatami(caps) {
			return bad("native execution cannot inherit a Tatami contract or require its runtime")
		}
		for _, r := range c.Resources {
			if needsTatami(r.Capabilities) || slices.Contains(r.Effects, "qualification_canary") {
				return bad("native execution cannot use a Tatami-only resource")
			}
		}
	default:
		return bad("unknown executor")
	}
	if c.ControlPolicy.GraphAdoption != "human" || c.ControlPolicy.HumanInvolvement != "supervised" {
		return bad("factory execution requires human approval of the proposed DAG")
	}
	if f.Backend.Kind == "plain" && f.Backend.Host != f.Backend.Workspace {
		return bad("plain workspaces require the native host OS and CPU")
	}
	if f.Backend.Kind != "plain" && f.Backend.Workspace.OS != "linux" {
		return bad("this isolated backend requires a Linux workspace")
	}
	if f.Entry == "pr_review" && (f.PullRequest == nil || !slices.Contains(c.Assessment.EvidenceRefs, f.PullRequest.Reference)) {
		return bad("PR review needs its existing reference and exact head in the assessment evidence")
	}
	if f.Entry == "new_work" && f.PullRequest != nil {
		return bad("new-work input cannot substitute an existing PR-review target")
	}
	if c.ControlPolicy.ReviewCadence.RepairBatches > f.MaxRepairIterations {
		return bad("review repair cadence exceeds the factory allowance")
	}
	rules := make(map[string]RepeatRule, len(c.ControlPolicy.RepeatRules))
	for _, rule := range c.ControlPolicy.RepeatRules {
		rules[rule.ID] = rule
		if rule.Trigger == "failed_predicate" && !slices.Contains(f.RepairRuleIDs, rule.ID) {
			return bad("failed-predicate repair rules need explicit factory classification")
		}
	}
	for _, id := range f.RepairRuleIDs {
		rule, ok := rules[id]
		if !ok || rule.MaxIterations > f.MaxRepairIterations {
			return bad("repair rule is missing or exceeds the factory allowance")
		}
	}
	seen := map[string]bool{}
	for _, ref := range f.Integrations {
		if seen[ref.ID] {
			return bad("integration references must be unique")
		}
		seen[ref.ID] = true
	}
	for _, resource := range c.Resources {
		if f.Publication.Kind == "none" && slices.Contains(resource.Effects, "publication") {
			return bad("publication effect is outside the selected delivery")
		}
		if (c.Assessment.TaskType == "research" || c.Assessment.TaskType == "report_only") && (slices.Contains(resource.Effects, "workspace_write") || slices.Contains(resource.Effects, "publication")) {
			return bad("report/research resources cannot edit or publish code")
		}
	}
	return nil
}

// FactoryRepairPath names predeclared, conditional phases. Every batch is
// in the approved DAG and consumes the ordinary activation budget.
type FactoryRepairPath struct {
	Rule    string               `json:"rule"`
	Review  string               `json:"review"`
	Batches []FactoryRepairBatch `json:"batches"`
}
type FactoryRepairBatch struct {
	Repair  string `json:"repair"`
	Recheck string `json:"recheck"`
}

func (path *FactoryRepairPath) valid(c Composition, rules []string) bool {
	if path == nil {
		return true
	}
	policy := c.ControlPolicy
	count := len(path.Batches)
	if count == 0 || count > policy.ReviewCadence.RepairBatches || policy.ReviewCadence.Recheck != "focused" ||
		!slices.Contains(policy.AdaptationTriggers, "failed_predicate") || !slices.Contains(rules, path.Rule) ||
		!slices.ContainsFunc(policy.RepeatRules, func(r RepeatRule) bool {
			return r.ID == path.Rule && r.Trigger == "failed_predicate" && r.Scope == "affected_closure" && r.MaxIterations >= count
		}) {
		return false
	}
	body := c.Graph.Body
	nodes := map[string]GraphNode{}
	resources := map[string]ResourceContract{}
	for _, n := range body.Nodes {
		nodes[n.ID] = n
	}
	for _, r := range c.Resources {
		resources[r.ID] = r
	}
	agent := func(n GraphNode) bool { return n.Kind == "phase" && n.Execution != nil && n.Execution.Kind == "agent" }
	permitted := func(r ResourceContract, write bool) bool {
		if slices.Contains(r.Effects, "workspace_write") != write {
			return false
		}
		for _, effect := range r.Effects {
			if effect != "artifact_write" && effect != "model_call" && effect != "workspace_write" {
				return false
			}
		}
		return true
	}
	review := nodes[path.Review]
	check := resources[review.Resource]
	if !agent(review) || check.Independence != "candidate_author" || (check.Role != "verifier" && check.Role != "reviewer") || !permitted(check, false) {
		return false
	}
	// No checkpoint, alternate consumer or completion target may depend on
	// an intermediate result. Only the last recheck releases downstream work.
	next := map[string]string{}
	previous := path.Review
	for _, b := range path.Batches {
		w, v := nodes[b.Repair], nodes[b.Recheck]
		writer := resources[w.Resource]
		if !agent(w) || !agent(v) || v.Resource != review.Resource || writer.Role != "worker" ||
			!permitted(writer, true) ||
			!slices.Equal(w.DependsOn, []string{previous}) || !slices.Equal(v.DependsOn, []string{b.Repair}) {
			return false
		}
		next[previous], next[b.Repair] = b.Repair, b.Recheck
		previous = b.Recheck
	}
	for _, n := range body.Nodes {
		if next[n.ID] != "" && slices.Contains(body.CompletionTargets, n.ID) {
			return false
		}
		for _, id := range n.DependsOn {
			if next[id] != "" && next[id] != n.ID {
				return false
			}
		}
	}
	return true
}
