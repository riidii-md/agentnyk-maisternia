package workflow

import "fmt"

const QualificationCanaryPrompt = "Reply exactly TATAMI_CANARY_OK. Do not use tools, delegate, or access project files.\n"
const QualificationCanaryPromptDigest = "f48263fabcfa356c4346d75b2e1021fe9e132b680b92f49a59990ef51a1e1170"

// A declaration in this preserved draft becomes authoritative only through its
// genuine exact owner decision. It cannot assert an observed technical fact.
type QualificationScope struct {
	Kind                           string            `json:"kind"`
	Selection                      map[string]string `json:"selection"`
	PromptDigest                   string            `json:"prompt_digest"`
	RecipeDigest                   string            `json:"recipe_digest"`
	AuthSourceDigest               string            `json:"auth_source_digest"`
	MaxCalls                       int               `json:"max_calls"`
	AccountUseAuthorized           bool              `json:"account_use_authorized"`
	UnprovenAccountingAcknowledged bool              `json:"unproven_accounting_acknowledged"`
}

func (v RunContract) validateQualificationScope() error {
	q := v.QualificationScope
	hasCanary := false
	for _, action := range v.Grants.Actions {
		if action == "qualification_canary" {
			hasCanary = true
		}
	}
	if q == nil {
		if v.Intent == "qualification" || hasCanary || v.Budget.Assurance == "qualification_candidate" {
			return fmt.Errorf("qualification authority requires its closed canary scope")
		}
		return nil
	}
	bad := func() error { return fmt.Errorf("qualification contract exceeds its closed one-canary scope") }
	if v.Intent != "qualification" || !hasCanary || v.EligibilityPolicy == nil || v.RepositoryScope != nil || v.FactoryPolicyDigest != "" || q.Kind != "native-model-canary-v1" || q.MaxCalls != 1 || q.PromptDigest != QualificationCanaryPromptDigest || !q.AccountUseAuthorized || !q.UnprovenAccountingAcknowledged {
		return bad()
	}
	for _, action := range v.Grants.Actions {
		if action != "qualification_canary" && action != "artifact_write" {
			return bad()
		}
	}
	if len(v.Grants.RepairClasses) != 0 || len(v.Grants.PublicationClasses) != 0 || len(v.Grants.IntegrationProfiles) != 0 || len(v.Grants.ExecutionProfiles) != 1 || len(v.Grants.ModelRoutes) != 1 || len(v.ResourceDigests) != 1 || len(v.RequestedTargets) != 1 {
		return bad()
	}
	if q.Selection["interface"] != "cli_headless" || q.Selection["auth_method"] != "provider_login" || q.Selection["deployment"] != "personal_local" || q.Selection["use"] != "factory_worker" || q.Selection["profile_digest"] != v.Grants.ExecutionProfiles[0] || q.Selection["route_digest"] != v.Grants.ModelRoutes[0] {
		return bad()
	}
	l := v.Limits
	if l.MaxActivations != 1 || l.MaxGraphRevisions != 1 || l.MaxAttemptsPerOccurrence != 1 || l.MaxLoopIterations != 1 || l.MaxConcurrency != 1 {
		return bad()
	}
	b := v.Budget
	if b.Assurance != "qualification_candidate" || !b.EstimatedOvershootAcknowledged || b.MaxModelMicroUSD < 1 || b.MaxModelMicroUSD > 1000000 || b.MaxInvocationMicroUSD != b.MaxModelMicroUSD || b.MaxConcurrentModelCalls != 1 || b.MaxTurns != 1 || b.MaxInvocationSeconds > 120 {
		return bad()
	}
	c := v.ControlPolicy
	if c.HumanInvolvement != "supervised" || c.GraphAdoption != "human" || len(c.HumanCheckpoints) != 0 || len(c.RepeatRules) != 0 || len(c.AdaptationTriggers) != 0 || c.ReviewCadence.RepairBatches != 0 {
		return bad()
	}
	for _, delivery := range c.Delivery {
		if delivery != "chat" && delivery != "none" {
			return bad()
		}
	}
	return nil
}
