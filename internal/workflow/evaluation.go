package workflow

import "fmt"

type RemainingAllowance struct {
	Activations    int   `json:"activations"`
	GraphRevisions int   `json:"graph_revisions"`
	ModelMicroUSD  int64 `json:"model_micro_usd"`
}

// RepeatDecision describes proposed corrective work. The owner must resolve its
// trigger evidence, invalidation closure, progress and remaining root ledger.
type RepeatDecision struct {
	OccurrenceID        string             `json:"occurrence_id"`
	Trigger             string             `json:"trigger"`
	TriggerEvidence     string             `json:"trigger_evidence"`
	FailedPredicate     string             `json:"failed_predicate,omitempty"`
	ChangedBinding      string             `json:"changed_binding,omitempty"`
	AffectedNodes       []string           `json:"affected_nodes"`
	RetainedEvidence    []string           `json:"retained_evidence"`
	CorrectiveAction    string             `json:"corrective_action"`
	Convergence         OutcomePredicate   `json:"convergence"`
	Iteration           int                `json:"iteration"`
	InputFingerprint    string             `json:"input_fingerprint"`
	FindingFingerprint  string             `json:"finding_fingerprint"`
	ProgressFingerprint string             `json:"progress_fingerprint"`
	RemainingAllowance  RemainingAllowance `json:"remaining_allowance"`
}

// LoadNodeEvaluation checks the wire proposal, not producer source or acceptance.
func LoadNodeEvaluation(repoRoot, path string) (NodeEvaluation, error) {
	var result NodeEvaluation
	if err := loadCompositionValue(repoRoot, path, "node_evaluation", 256<<10, &result); err != nil {
		return NodeEvaluation{}, err
	}
	failed, unknown := false, false
	for _, predicate := range result.Predicates {
		failed = failed || predicate == "failed"
		unknown = unknown || predicate == "unknown"
	}
	if result.Outcome == "accepted" && (failed || unknown) || result.Outcome == "needs_repair" && !failed {
		return NodeEvaluation{}, fmt.Errorf("evaluation outcome contradicts predicates")
	}
	return result, nil
}

func LoadRepeatDecision(repoRoot, path string) (RepeatDecision, error) {
	var result RepeatDecision
	if err := loadCompositionValue(repoRoot, path, "repeat_decision", maxConfigurationSize, &result); err != nil {
		return RepeatDecision{}, err
	}
	return result, nil
}

func loadCompositionValue(repoRoot, path, definition string, limit int64, dst any) error {
	document, data, err := loadCompositionDocument(path, limit)
	if err != nil {
		return err
	}
	schema, err := compileCompositionSchema(repoRoot, "#/$defs/"+definition)
	if err != nil {
		return err
	}
	if err := schema.Validate(document); err != nil {
		return fmt.Errorf("composition value schema validation failed")
	}
	if err := decodeStrictJSON(data, dst); err != nil {
		return fmt.Errorf("invalid composition value fields")
	}
	return nil
}
