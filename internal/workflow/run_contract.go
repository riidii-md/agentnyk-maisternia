package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// RunContract is the exact draft preserved for owner review. Parsing it cannot
// establish source acceptance, eligibility, spend assurance or effect authority.
type RunContract struct {
	SchemaVersion          int                   `json:"schema_version"`
	Kind                   string                `json:"kind"`
	HomeID                 string                `json:"home_id"`
	TaskID                 string                `json:"task_id"`
	RootRunID              string                `json:"root_run_id"`
	OwnerContext           string                `json:"owner_context"`
	Intent                 string                `json:"intent"`
	UserIntent             string                `json:"user_intent"`
	Constraints            []string              `json:"constraints"`
	CompletionCriteria     []string              `json:"completion_criteria"`
	IdentityAssurance      string                `json:"identity_assurance"`
	MaxUses                int                   `json:"max_uses"`
	ExpiresAt              string                `json:"expires_at"`
	InitialGraphDigest     string                `json:"initial_graph_digest"`
	ControlPolicyDigest    string                `json:"control_policy_digest"`
	FactoryPolicyDigest    string                `json:"factory_policy_digest,omitempty"`
	EligibilityPolicy      *EligibilityPolicyRef `json:"eligibility_policy,omitempty"`
	QualificationScope     *QualificationScope   `json:"qualification_scope,omitempty"`
	ControlPolicy          ControlPolicy         `json:"control_policy"`
	AcceptancePolicyDigest string                `json:"acceptance_policy_digest"`
	ResourceDigests        []string              `json:"resource_digests"`
	RepositoryScope        *RepositoryScope      `json:"repository_scope,omitempty"`
	RequestedTargets       []ExecutionTarget     `json:"requested_targets"`
	Grants                 RunGrants             `json:"grants"`
	Limits                 RunLimits             `json:"limits"`
	Budget                 RunBudget             `json:"budget"`
}

type EligibilityPolicyRef struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
	Digest   string `json:"digest"`
}

type RepositoryScope struct {
	Repository  string `json:"repository"`
	BaseRef     string `json:"base_ref"`
	BaseCommit  string `json:"base_commit"`
	HeadRef     string `json:"head_ref"`
	HeadCommit  string `json:"head_commit"`
	PullRequest string `json:"pull_request,omitempty"`
}

type ExecutionTarget struct {
	OS  string `json:"os"`
	CPU string `json:"cpu"`
}

type RunGrants struct {
	Actions             []string `json:"actions"`
	RepairClasses       []string `json:"repair_classes"`
	PublicationClasses  []string `json:"publication_classes"`
	IntegrationProfiles []string `json:"integration_profiles"`
	ExecutionProfiles   []string `json:"execution_profiles"`
	ModelRoutes         []string `json:"model_routes"`
}

type RunLimits struct {
	MaxActivations           int `json:"max_activations"`
	MaxGraphRevisions        int `json:"max_graph_revisions"`
	MaxAttemptsPerOccurrence int `json:"max_attempts_per_occurrence"`
	MaxLoopIterations        int `json:"max_loop_iterations"`
	MaxConcurrency           int `json:"max_concurrency"`
}

type RunBudget struct {
	Assurance                      string `json:"assurance"`
	MaxModelMicroUSD               int64  `json:"max_model_micro_usd"`
	MaxInvocationMicroUSD          int64  `json:"max_invocation_micro_usd"`
	MaxConcurrentModelCalls        int    `json:"max_concurrent_model_calls"`
	MaxTurns                       int    `json:"max_turns"`
	MaxInvocationSeconds           int    `json:"max_invocation_seconds"`
	EstimatedOvershootAcknowledged bool   `json:"estimated_overshoot_acknowledged"`
}

func LoadRunContract(repoRoot, path string) (RunContract, error) {
	var value RunContract
	if err := loadCompositionValue(repoRoot, path, "run_contract", maxConfigurationSize, &value); err != nil {
		return RunContract{}, err
	}
	if err := value.validateScope(); err != nil {
		return RunContract{}, err
	}
	return value, nil
}

func (v RunContract) validateScope() error {
	digest, err := runControlDigest(v.ControlPolicy)
	if err != nil || digest != v.ControlPolicyDigest {
		return fmt.Errorf("run contract control policy digest mismatch")
	}
	rules := make(map[string]bool)
	for _, rule := range v.ControlPolicy.RepeatRules {
		if rules[rule.ID] {
			return fmt.Errorf("run contract repeats contain duplicate rules")
		}
		rules[rule.ID] = true
	}
	if _, err := time.Parse(time.RFC3339Nano, v.ExpiresAt); err != nil {
		return fmt.Errorf("run contract expiry is invalid")
	}
	if v.Limits.MaxAttemptsPerOccurrence > v.Limits.MaxActivations || v.Budget.MaxConcurrentModelCalls > v.Limits.MaxConcurrency || v.Budget.MaxInvocationMicroUSD > v.Budget.MaxModelMicroUSD {
		return fmt.Errorf("run contract exceeds lifetime envelope")
	}
	has := func(action string) bool { return slices.Contains(v.Grants.Actions, action) }
	if err := v.validateQualificationScope(); err != nil {
		return err
	}
	if has("model_call") && v.EligibilityPolicy == nil {
		return fmt.Errorf("run contract model eligibility policy binding is absent")
	}
	if v.Intent == "report_only" || v.Intent == "research" {
		if has("repair") || has("workspace_write") || has("publication") {
			return fmt.Errorf("run contract intent excludes mutation")
		}
	}
	if has("repair") && (v.RepositoryScope == nil || len(v.Grants.RepairClasses) == 0) || !has("repair") && len(v.Grants.RepairClasses) > 0 {
		return fmt.Errorf("run contract repair scope is inconsistent")
	}
	if has("publication") && (v.RepositoryScope == nil || len(v.Grants.PublicationClasses) == 0) || !has("publication") && len(v.Grants.PublicationClasses) > 0 {
		return fmt.Errorf("run contract publication scope is inconsistent")
	}
	if has("workspace_write") && v.RepositoryScope == nil {
		return fmt.Errorf("run contract workspace scope is absent")
	}
	if has("command_job") && len(v.Grants.ExecutionProfiles) == 0 || has("integration") && len(v.Grants.IntegrationProfiles) == 0 || has("model_call") && (len(v.Grants.ModelRoutes) == 0 || len(v.Grants.ExecutionProfiles) == 0 || v.Budget.MaxModelMicroUSD == 0 || v.Budget.MaxInvocationMicroUSD == 0) {
		return fmt.Errorf("run contract effect binding is absent")
	}
	return nil
}

func runControlDigest(policy ControlPolicy) (string, error) {
	data, err := json.Marshal(policy)
	if err != nil {
		return "", fmt.Errorf("invalid run control policy")
	}
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return "", fmt.Errorf("invalid run control policy")
	}
	data, err = json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("invalid run control policy")
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}
