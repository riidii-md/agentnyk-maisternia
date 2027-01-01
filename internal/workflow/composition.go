package workflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const compositionSchemaPath = "config/schema/composed-workflow.schema.json"

// Composition is a proposal. Neither its contract reference nor successful
// validation proves owner acceptance, graph adoption or permission to execute.
type Composition struct {
	GraphDigest   string                  `json:"-"`
	SchemaVersion int                     `json:"schema_version"`
	Assessment    Assessment              `json:"assessment"`
	Resources     []ResourceContract      `json:"resources"`
	ControlPolicy ControlPolicy           `json:"control_policy"`
	Graph         ComposedGraphRevision   `json:"graph"`
	ContractRef   *AcceptedRunContractRef `json:"contract_ref,omitempty"`
}

type Assessment struct {
	Outcome              string   `json:"outcome"`
	TaskType             string   `json:"task_type"`
	Constraints          []string `json:"constraints"`
	EvidenceRefs         []string `json:"evidence_refs"`
	Uncertainties        []string `json:"uncertainties"`
	RequiredCapabilities []string `json:"required_capabilities"`
	CompletionCriteria   []string `json:"completion_criteria"`
	Dependencies         []string `json:"dependencies,omitempty"`
	Risks                []string `json:"risks,omitempty"`
}

type ResourceContract struct {
	ID           string            `json:"id"`
	Kind         string            `json:"kind"`
	Digest       string            `json:"digest"`
	Role         string            `json:"role"`
	Independence string            `json:"independence"`
	Inputs       []ResourcePort    `json:"inputs"`
	Outputs      []ResourcePort    `json:"outputs"`
	Acceptance   []string          `json:"acceptance"`
	Capabilities []string          `json:"capabilities"`
	Effects      []string          `json:"effects"`
	Obligations  *PhaseObligations `json:"obligations,omitempty"`
	Body         *GraphBody        `json:"body,omitempty"`
}

type ResourcePort struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type ControlPolicy struct {
	HumanInvolvement   string            `json:"human_involvement"`
	GraphAdoption      string            `json:"graph_adoption"`
	HumanCheckpoints   []string          `json:"human_checkpoints"`
	Delivery           map[string]string `json:"delivery"`
	AdaptationTriggers []string          `json:"adaptation_triggers"`
	AdaptationScope    string            `json:"adaptation_scope"`
	RepeatRules        []RepeatRule      `json:"repeat_rules"`
	ReviewCadence      ReviewCadence     `json:"review_cadence"`
	NoProgress         string            `json:"no_progress"`
	Exhaustion         string            `json:"exhaustion"`
}

type RepeatRule struct {
	ID            string `json:"id"`
	Trigger       string `json:"trigger"`
	Scope         string `json:"scope"`
	MaxIterations int    `json:"max_iterations"`
}

type ReviewCadence struct {
	RepairBatches int    `json:"repair_batches"`
	Recheck       string `json:"recheck"`
}

type GraphLimits struct {
	MaxActivations    int `json:"max_activations"`
	MaxGraphRevisions int `json:"max_graph_revisions"`
}

type ComposedGraphRevision struct {
	Work                      *WorkDeclaration `json:"work,omitempty"`
	HomeID                    string           `json:"home_id"`
	TaskID                    string           `json:"task_id"`
	RootRunID                 string           `json:"root_run_id"`
	Revision                  int              `json:"revision"`
	PredecessorDigest         string           `json:"predecessor_digest,omitempty"`
	ExpectedExecutionRevision uint64           `json:"expected_execution_revision"`
	CoordinatorGeneration     uint64           `json:"coordinator_generation"`
	Reason                    string           `json:"reason"`
	ControlPolicyDigest       string           `json:"control_policy_digest"`
	Limits                    GraphLimits      `json:"limits"`
	Body                      GraphBody        `json:"body"`
}

type GraphBody struct {
	Nodes             []GraphNode `json:"nodes"`
	CompletionTargets []string    `json:"completion_targets"`
}

type GraphNode struct {
	ID               string            `json:"id"`
	Kind             string            `json:"kind"`
	DependsOn        []string          `json:"depends_on"`
	Resource         string            `json:"resource,omitempty"`
	ResourceDigest   string            `json:"resource_digest,omitempty"`
	InputBindings    map[string]string `json:"input_bindings,omitempty"`
	EvidenceBindings []string          `json:"evidence_bindings,omitempty"`
	Execution        *NodeExecution    `json:"execution,omitempty"`
	Branch           *GraphBranch      `json:"branch,omitempty"`
	Fork             *GraphFork        `json:"fork,omitempty"`
	Join             *GraphJoin        `json:"join,omitempty"`
	Loop             *GraphLoop        `json:"loop,omitempty"`
	Checkpoint       string            `json:"checkpoint,omitempty"`
}

type NodeExecution struct {
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`
}

type OutcomePredicate struct {
	Node     string   `json:"node"`
	Outcomes []string `json:"outcomes"`
}

type BranchCase struct {
	Outcomes []string `json:"outcomes"`
	Targets  []string `json:"targets"`
}

type GraphBranch struct {
	Source          string       `json:"source"`
	Cases           []BranchCase `json:"cases"`
	Unknown         string       `json:"unknown"`
	RecoveryTargets []string     `json:"recovery_targets,omitempty"`
}

type GraphFork struct {
	Targets []string `json:"targets"`
	Join    string   `json:"join"`
}

type GraphJoin struct {
	Split  string `json:"split"`
	Policy string `json:"policy"`
}

type GraphLoop struct {
	Purpose         string           `json:"purpose"`
	RepeatRule      string           `json:"repeat_rule"`
	MaxIterations   int              `json:"max_iterations"`
	DeadlineSeconds int              `json:"deadline_seconds"`
	Exhausted       string           `json:"exhausted"`
	ContinueWhen    OutcomePredicate `json:"continue_when"`
	ConvergedWhen   OutcomePredicate `json:"converged_when"`
	Body            GraphBody        `json:"body"`
}

type AcceptedRunContractRef struct {
	HomeID              string `json:"home_id"`
	TaskID              string `json:"task_id"`
	RootRunID           string `json:"root_run_id"`
	DecisionID          string `json:"decision_id"`
	ArtifactID          string `json:"artifact_id"`
	ArtifactRevision    uint64 `json:"artifact_revision"`
	ArtifactDigest      string `json:"artifact_digest"`
	InitialGraphDigest  string `json:"initial_graph_digest"`
	ControlPolicyDigest string `json:"control_policy_digest"`
}

// NodeEvaluation is a bounded proposal from a source-captured producer. Tatami
// must verify the source, bindings, authority and predicate/independence rules.
type NodeEvaluation struct {
	ProducerKind      string            `json:"producer_kind"`
	HomeID            string            `json:"home_id"`
	TaskID            string            `json:"task_id"`
	RootRunID         string            `json:"root_run_id"`
	GraphDigest       string            `json:"graph_digest"`
	OccurrenceID      string            `json:"occurrence_id"`
	Attempt           int               `json:"attempt"`
	ProducerRunID     string            `json:"producer_run_id"`
	ConversationID    string            `json:"conversation_id,omitempty"`
	Role              string            `json:"role"`
	Generation        uint64            `json:"generation"`
	InputDigest       string            `json:"input_digest"`
	PolicyDigest      string            `json:"policy_digest"`
	CandidateDigest   string            `json:"candidate_digest"`
	ProfileDigest     string            `json:"profile_digest"`
	CheckRecipeDigest string            `json:"check_recipe_digest"`
	Outcome           string            `json:"outcome"`
	Predicates        map[string]string `json:"predicates"`
	EvidenceRefs      []string          `json:"evidence_refs"`
}

func CompositionSchemaPresent(repoRoot string) (bool, error) {
	path := filepath.Join(repoRoot, filepath.FromSlash(compositionSchemaPath))
	if link, err := firstSymlink(repoRoot, path); err != nil {
		return false, err
	} else if link != "" {
		return false, fmt.Errorf("composition schema path traverses a symlink")
	}
	return regularFileExists(path)
}

func CheckCompositionSchema(repoRoot string) error {
	_, err := compileCompositionSchema(repoRoot, "")
	return err
}

func compileCompositionSchema(repoRoot, definition string) (*jsonschema.Schema, error) {
	return compileWorkflowSchema(repoRoot, compositionSchemaPath, "composition", definition)
}

func compileWorkflowSchema(repoRoot, schemaPath, label, definition string) (*jsonschema.Schema, error) {
	var document any
	if err := decodeRepositoryJSON(repoRoot, schemaPath, &document); err != nil {
		return nil, fmt.Errorf("read %s schema: %w", label, err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.AssertFormat()
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	resource := "https://maisternia.invalid/" + filepath.Base(schemaPath)
	if err := compiler.AddResource(resource, document); err != nil {
		return nil, fmt.Errorf("register %s schema: %w", label, err)
	}
	schema, err := compiler.Compile(resource + definition)
	if err != nil {
		return nil, fmt.Errorf("compile %s schema: %w", label, err)
	}
	return schema, nil
}

// ValidateComposition validates a read-only proposal, including graph integrity.
func ValidateComposition(repoRoot, path string) error {
	_, err := LoadComposition(repoRoot, path)
	return err
}

func LoadComposition(repoRoot, path string) (Composition, error) {
	document, data, err := loadCompositionDocument(path, maxConfigurationSize)
	if err != nil {
		return Composition{}, err
	}
	return loadCompositionDocumentValue(repoRoot, document, data)
}

func loadCompositionDocumentValue(repoRoot string, document any, data []byte) (Composition, error) {
	object, ok := document.(map[string]any)
	if !ok {
		return Composition{}, fmt.Errorf("composition must be an object")
	}
	resources, ok := object["resources"].([]any)
	if !ok {
		return Composition{}, fmt.Errorf("composition resources must be an array")
	}
	schema, err := compileCompositionSchema(repoRoot, "")
	if err != nil {
		return Composition{}, err
	}
	if err := schema.Validate(document); err != nil {
		return Composition{}, fmt.Errorf("composition schema validation failed")
	}
	var proposal Composition
	if err := decodeStrictJSON(data, &proposal); err != nil {
		return Composition{}, fmt.Errorf("invalid composition fields")
	}
	policyDigest, err := compositionDigest(object["control_policy"])
	if err != nil {
		return Composition{}, err
	}
	graphDigest, err := compositionDigest(object["graph"])
	if err != nil {
		return Composition{}, err
	}
	if err := proposal.validate(policyDigest, graphDigest); err != nil {
		return Composition{}, err
	}
	proposal.GraphDigest = graphDigest
	for _, value := range resources {
		resource, ok := value.(map[string]any)
		if !ok {
			return Composition{}, fmt.Errorf("composition resource must be an object")
		}
		if resource["kind"] != "subflow" {
			continue
		}
		digest, err := compositionDigest(resource["body"])
		if err != nil {
			return Composition{}, err
		}
		if resource["digest"] != digest {
			return Composition{}, fmt.Errorf("composition subflow definition digest mismatch")
		}
	}
	return proposal, nil
}

func compositionDigest(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("cannot canonicalize composition value")
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

func loadCompositionDocument(path string, limit int64) (any, []byte, error) {
	data, err := readBoundedRegularFile(path, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("read composition document: %w", err)
	}
	return parseCompositionDocument(data, limit)
}

func parseCompositionDocument(data []byte, limit int64) (any, []byte, error) {
	if int64(len(data)) > limit {
		return nil, nil, fmt.Errorf("composition JSON exceeds its size limit")
	}
	if !utf8.Valid(data) {
		return nil, nil, fmt.Errorf("composition JSON must be valid UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := uniqueJSONValue(decoder, 0, false); err != nil {
		return nil, nil, fmt.Errorf("invalid composition JSON: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, nil, fmt.Errorf("composition JSON must contain one value")
	}
	var document any
	if err := decodeStrictJSON(data, &document); err != nil {
		return nil, nil, fmt.Errorf("invalid composition JSON")
	}
	canonical, err := json.Marshal(document)
	if err != nil || int64(len(canonical)) > limit {
		return nil, nil, fmt.Errorf("canonical composition JSON exceeds its size limit")
	}
	return document, data, nil
}

// Reject ambiguous duplicate members before either schema or typed decoding.
// The JSON nesting cap is separate from the stricter graph nesting cap.
func uniqueJSONValue(decoder *json.Decoder, depth int, foldStructKeys bool) error {
	if depth > 64 {
		return fmt.Errorf("JSON nesting exceeds limit")
	}
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("malformed value")
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	if delim != '{' && delim != '[' {
		return fmt.Errorf("unexpected delimiter")
	}
	keys := make(map[string]bool)
	for decoder.More() {
		if delim == '{' {
			key, err := decoder.Token()
			if err != nil {
				return fmt.Errorf("malformed member")
			}
			name, ok := key.(string)
			if foldStructKeys {
				// Delivery structs have ASCII field names. Reject Unicode aliases
				// and match encoding/json's case-insensitive field lookup.
				if len(name) != utf8.RuneCountInString(name) {
					return fmt.Errorf("invalid member")
				}
				name = strings.ToLower(name)
			}
			if !ok || keys[name] {
				return fmt.Errorf("duplicate or invalid member")
			}
			keys[name] = true
		}
		if err := uniqueJSONValue(decoder, depth+1, foldStructKeys); err != nil {
			return err
		}
	}
	closing, err := decoder.Token()
	if err != nil || (delim == '{' && closing != json.Delim('}')) || (delim == '[' && closing != json.Delim(']')) {
		return fmt.Errorf("malformed container")
	}
	return nil
}

type compositionValidator struct {
	resources   map[string]ResourceContract
	rules       map[string]RepeatRule
	policy      ControlPolicy
	stages      map[string]bool
	checkpoints map[string]bool
	definitions int
	expanded    int
}

func (p Composition) validate(policyDigest, graphDigest string) error {
	if p.Graph.ControlPolicyDigest != policyDigest {
		return fmt.Errorf("composition control policy digest mismatch")
	}
	if (p.Graph.Revision == 1) != (p.Graph.PredecessorDigest == "") {
		return fmt.Errorf("composition predecessor does not match revision")
	}
	if p.Graph.Revision > p.Graph.Limits.MaxGraphRevisions {
		return fmt.Errorf("composition revision allowance exhausted")
	}
	if ref := p.ContractRef; ref != nil {
		if ref.HomeID != p.Graph.HomeID || ref.TaskID != p.Graph.TaskID || ref.RootRunID != p.Graph.RootRunID || ref.ControlPolicyDigest != policyDigest {
			return fmt.Errorf("composition contract reference binding mismatch")
		}
		if p.Graph.Revision == 1 && ref.InitialGraphDigest != graphDigest {
			return fmt.Errorf("composition initial graph reference mismatch")
		}
	}
	v := compositionValidator{resources: make(map[string]ResourceContract), rules: make(map[string]RepeatRule), policy: p.ControlPolicy, stages: make(map[string]bool), checkpoints: make(map[string]bool)}
	for _, resource := range p.Resources {
		if _, exists := v.resources[resource.ID]; exists {
			return fmt.Errorf("composition duplicate resource")
		}
		v.resources[resource.ID] = resource
		for _, ports := range [][]ResourcePort{resource.Inputs, resource.Outputs} {
			seen := make(map[string]bool)
			for _, port := range ports {
				if seen[port.Name] {
					return fmt.Errorf("composition duplicate resource port")
				}
				seen[port.Name] = true
			}
		}
	}
	for _, rule := range p.ControlPolicy.RepeatRules {
		if _, exists := v.rules[rule.ID]; exists {
			return fmt.Errorf("composition duplicate repeat rule")
		}
		v.rules[rule.ID] = rule
	}
	// Count all declared definitions, even unused subflows. Count expansion per
	// invocation separately, without expanding loop iterations into memory.
	if err := v.countDefinitions(p.Graph.Body); err != nil {
		return err
	}
	for _, resource := range p.Resources {
		if resource.Body != nil {
			if err := v.countDefinitions(*resource.Body); err != nil {
				return err
			}
		}
	}
	if err := v.body(p.Graph.Body, 1, nil); err != nil {
		return err
	}
	// Validate unused subflows too, but do not charge them as adopted invocations.
	for _, resource := range p.Resources {
		if resource.Body == nil {
			continue
		}
		probe := v
		probe.expanded = 0
		probe.stages, probe.checkpoints = make(map[string]bool), make(map[string]bool)
		if err := probe.body(*resource.Body, 1, []string{resource.ID}); err != nil {
			return err
		}
	}
	for _, id := range p.ControlPolicy.HumanCheckpoints {
		if !v.checkpoints[id] {
			return fmt.Errorf("composition selected checkpoint is absent")
		}
	}
	for id := range p.ControlPolicy.Delivery {
		if !v.stages[id] {
			return fmt.Errorf("composition delivery stage is absent")
		}
	}
	if p.Graph.Work != nil {
		return validateWork(p)
	}
	return nil
}

func (v *compositionValidator) countDefinitions(body GraphBody) error {
	v.definitions += len(body.Nodes)
	if v.definitions > 256 {
		return fmt.Errorf("composition exceeds 256 definitions")
	}
	for _, node := range body.Nodes {
		if node.Loop != nil {
			if err := v.countDefinitions(node.Loop.Body); err != nil {
				return err
			}
		}
	}
	return nil
}

func (v *compositionValidator) body(body GraphBody, depth int, stack []string) error {
	if depth > 8 {
		return fmt.Errorf("composition exceeds nesting depth 8")
	}
	v.expanded += len(body.Nodes)
	if v.expanded > 1024 {
		return fmt.Errorf("composition exceeds 1024 expanded nodes")
	}
	nodes := make(map[string]GraphNode, len(body.Nodes))
	for _, node := range body.Nodes {
		if _, exists := nodes[node.ID]; exists {
			return fmt.Errorf("composition duplicate node")
		}
		nodes[node.ID] = node
		v.stages[node.ID] = true
		if err := validateNodeShape(node); err != nil {
			return err
		}
	}
	for _, node := range body.Nodes {
		for _, dep := range node.DependsOn {
			if _, exists := nodes[dep]; !exists || dep == node.ID {
				return fmt.Errorf("composition invalid dependency")
			}
		}
	}
	// A loop body is a DAG. Repetition is represented only by the enclosing
	// structured loop, never an arbitrary backedge hidden among dependencies.
	visiting, done := make(map[string]bool), make(map[string]bool)
	var visit func(string) error
	visit = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("composition contains an undeclared cycle")
		}
		if done[id] {
			return nil
		}
		visiting[id] = true
		for _, dep := range nodes[id].DependsOn {
			if err := visit(dep); err != nil {
				return err
			}
		}
		visiting[id], done[id] = false, true
		return nil
	}
	for _, node := range body.Nodes {
		if err := visit(node.ID); err != nil {
			return err
		}
	}
	covered := make(map[string]bool)
	var cover func(string)
	cover = func(id string) {
		if covered[id] {
			return
		}
		covered[id] = true
		for _, dep := range nodes[id].DependsOn {
			cover(dep)
		}
	}
	for _, id := range body.CompletionTargets {
		if _, exists := nodes[id]; !exists {
			return fmt.Errorf("composition completion target is absent")
		}
		cover(id)
	}
	if len(covered) != len(nodes) {
		return fmt.Errorf("composition contains work outside its completion closure")
	}
	for _, node := range body.Nodes {
		switch node.Kind {
		case "phase", "subflow":
			resource, exists := v.resources[node.Resource]
			if !exists || resource.Digest != node.ResourceDigest || (node.Kind == "subflow") != (resource.Kind == "subflow") {
				return fmt.Errorf("composition unresolved resource pin")
			}
			for input := range node.InputBindings {
				if !slices.ContainsFunc(resource.Inputs, func(port ResourcePort) bool { return port.Name == input }) {
					return fmt.Errorf("composition undeclared input binding")
				}
			}
			if node.Kind == "subflow" {
				if slices.Contains(stack, resource.ID) {
					return fmt.Errorf("composition recursive subflow")
				}
				if err := v.body(*resource.Body, depth+1, append(slices.Clone(stack), resource.ID)); err != nil {
					return err
				}
			}
		case "checkpoint":
			if !slices.Contains(v.policy.HumanCheckpoints, node.Checkpoint) {
				return fmt.Errorf("composition undeclared human checkpoint")
			}
			v.checkpoints[node.Checkpoint] = true
		case "loop":
			loop := node.Loop
			rule, exists := v.rules[loop.RepeatRule]
			if !exists || loop.MaxIterations > rule.MaxIterations || loop.Exhausted != v.policy.Exhaustion {
				return fmt.Errorf("composition loop exceeds selected repeat policy")
			}
			if err := validateLoopPredicates(*loop); err != nil {
				return err
			}
			if err := v.body(loop.Body, depth+1, stack); err != nil {
				return err
			}
		case "branch":
			if err := validateBranch(node, nodes); err != nil {
				return err
			}
		case "fork":
			if err := validateFork(node, nodes); err != nil {
				return err
			}
		case "join":
			split, exists := nodes[node.Join.Split]
			if !exists || split.Fork == nil || split.Fork.Join != node.ID {
				return fmt.Errorf("composition join has no matching split")
			}
		}
	}
	return nil
}

func validateNodeShape(node GraphNode) error {
	resourceNode := node.Kind == "phase" || node.Kind == "subflow"
	if !resourceNode && (node.Resource != "" || node.ResourceDigest != "" || node.InputBindings != nil || node.EvidenceBindings != nil) {
		return fmt.Errorf("composition control node contains resource fields")
	}
	if (node.Kind == "phase" || node.Kind == "subflow") != (node.Resource != "" && node.ResourceDigest != "") ||
		(node.Kind == "phase") != (node.Execution != nil) ||
		(node.Kind == "branch") != (node.Branch != nil) ||
		(node.Kind == "fork") != (node.Fork != nil) ||
		(node.Kind == "join") != (node.Join != nil) ||
		(node.Kind == "loop") != (node.Loop != nil) ||
		(node.Kind == "checkpoint") != (node.Checkpoint != "") {
		return fmt.Errorf("composition node has incompatible kind fields")
	}
	return nil
}

func validateLoopPredicates(loop GraphLoop) error {
	results := make(map[string]bool)
	for _, node := range loop.Body.Nodes {
		results[node.ID] = node.Kind == "phase" || node.Kind == "subflow" || node.Kind == "loop"
	}
	if !results[loop.ContinueWhen.Node] || !results[loop.ConvergedWhen.Node] {
		return fmt.Errorf("composition loop predicate has no typed result source")
	}
	if !slices.Contains(loop.Body.CompletionTargets, loop.ContinueWhen.Node) || !slices.Contains(loop.Body.CompletionTargets, loop.ConvergedWhen.Node) {
		return fmt.Errorf("composition loop predicates must bind completion evidence")
	}
	if loop.ContinueWhen.Node == loop.ConvergedWhen.Node {
		for _, outcome := range loop.ContinueWhen.Outcomes {
			if slices.Contains(loop.ConvergedWhen.Outcomes, outcome) {
				return fmt.Errorf("composition loop predicates overlap")
			}
		}
	}
	return nil
}

func validateBranch(node GraphNode, nodes map[string]GraphNode) error {
	branch := node.Branch
	source, exists := nodes[branch.Source]
	if !exists || !slices.Contains(node.DependsOn, branch.Source) || (source.Kind != "phase" && source.Kind != "subflow" && source.Kind != "loop") {
		return fmt.Errorf("composition branch has no accepted typed source")
	}
	seen := make(map[string]bool)
	targets := make(map[string]bool)
	for _, choice := range branch.Cases {
		for _, id := range choice.Targets {
			targets[id] = true
		}
		for _, outcome := range choice.Outcomes {
			if seen[outcome] {
				return fmt.Errorf("composition branch outcomes overlap")
			}
			seen[outcome] = true
		}
		if err := validateSplitTargets(node.ID, choice.Targets, nodes); err != nil {
			return err
		}
	}
	if branch.Unknown == "recovery" && len(branch.RecoveryTargets) == 0 || branch.Unknown == "block" && len(branch.RecoveryTargets) != 0 {
		return fmt.Errorf("composition branch unknown route is inconsistent")
	}
	for _, id := range branch.RecoveryTargets {
		targets[id] = true
	}
	if len(targets) > 64 {
		return fmt.Errorf("composition exceeds 64 split branches")
	}
	if err := validateSplitTargets(node.ID, branch.RecoveryTargets, nodes); err != nil {
		return err
	}
	return validateDeclaredSplitEdges(node.ID, targets, nodes)
}

func validateDeclaredSplitEdges(split string, targets map[string]bool, nodes map[string]GraphNode) error {
	for _, node := range nodes {
		if slices.Contains(node.DependsOn, split) && !targets[node.ID] {
			return fmt.Errorf("composition split has an undeclared outgoing edge")
		}
	}
	return nil
}

func validateSplitTargets(split string, targets []string, nodes map[string]GraphNode) error {
	for _, id := range targets {
		node, exists := nodes[id]
		if !exists || id == split || len(node.DependsOn) != 1 || node.DependsOn[0] != split {
			return fmt.Errorf("composition split target must depend on its split alone")
		}
	}
	return nil
}

func validateFork(node GraphNode, nodes map[string]GraphNode) error {
	if err := validateSplitTargets(node.ID, node.Fork.Targets, nodes); err != nil {
		return err
	}
	targets := make(map[string]bool, len(node.Fork.Targets))
	for _, id := range node.Fork.Targets {
		targets[id] = true
	}
	if err := validateDeclaredSplitEdges(node.ID, targets, nodes); err != nil {
		return err
	}
	join, exists := nodes[node.Fork.Join]
	if !exists || join.Join == nil || join.Join.Split != node.ID {
		return fmt.Errorf("composition split has no matching join")
	}
	// Every fork arm must feed the all-required join. Freeze actual occurrence
	// membership at runtime; this check only establishes a closed static region.
	for _, target := range node.Fork.Targets {
		if !dependsTransitively(join.ID, target, nodes, make(map[string]bool)) {
			return fmt.Errorf("composition join omits a split arm")
		}
	}
	for _, dep := range join.DependsOn {
		member := false
		for _, target := range node.Fork.Targets {
			if dep == target || dependsTransitively(dep, target, nodes, make(map[string]bool)) {
				member = true
				break
			}
		}
		if !member {
			return fmt.Errorf("composition join imports a different split occurrence")
		}
	}
	return nil
}

func dependsTransitively(id, ancestor string, nodes map[string]GraphNode, visited map[string]bool) bool {
	if visited[id] {
		return false
	}
	visited[id] = true
	for _, dep := range nodes[id].DependsOn {
		if dep == ancestor || dependsTransitively(dep, ancestor, nodes, visited) {
			return true
		}
	}
	return false
}
