package workflow

import (
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const providerEligibilityPolicyPath = "config/policy/provider-eligibility.json"
const providerEligibilitySchemaPath = "config/schema/provider-eligibility.schema.json"
const maxProviderEligibilityBytes = 256 << 10

func ProviderEligibilityPolicyPresent(root string) (bool, error) {
	var count int
	for _, relative := range []string{providerEligibilityPolicyPath, providerEligibilitySchemaPath} {
		path := filepath.Join(root, filepath.FromSlash(relative))
		if link, err := firstSymlink(root, path); err != nil || link != "" {
			return false, fmt.Errorf("provider eligibility sources must not traverse symlinks")
		}
		present, err := regularFileExists(path)
		if err != nil {
			return false, err
		}
		if present {
			count++
		}
	}
	if count == 1 {
		return false, fmt.Errorf("provider eligibility policy and schema must be present together")
	}
	return count == 2, nil
}

type ProviderEligibilityPolicy struct {
	SchemaVersion     int                                `json:"schema_version"`
	ID                string                             `json:"id"`
	Revision          int                                `json:"revision"`
	ReviewedAt        string                             `json:"reviewed_at"`
	ValidUntil        string                             `json:"valid_until"`
	MaxFactAgeSeconds int                                `json:"max_fact_age_seconds"`
	DefaultDecision   string                             `json:"default_decision"`
	FactRequirements  map[string]ProviderFactRequirement `json:"fact_requirements"`
	Evidence          []ProviderEligibilityEvidence      `json:"evidence"`
	Rules             []ProviderEligibilityRule          `json:"rules"`
	Digest            string                             `json:"-"`
}

type ProviderFactRequirement struct {
	Value       bool     `json:"value"`
	Provenances []string `json:"provenances"`
}

type ProviderEligibilityEvidence struct {
	ID         string `json:"id"`
	URL        string `json:"url"`
	ReviewedAt string `json:"reviewed_at"`
}

type ProviderEligibilityRule struct {
	ID            string          `json:"id"`
	Provider      string          `json:"provider"`
	Product       string          `json:"product"`
	Interfaces    []string        `json:"interfaces"`
	AuthMethods   []string        `json:"auth_methods"`
	Uses          []string        `json:"uses"`
	Deployments   []string        `json:"deployments"`
	Decision      string          `json:"decision"`
	RequiredFacts []string        `json:"required_facts"`
	When          map[string]bool `json:"when"`
	Evidence      []string        `json:"evidence"`
	ReasonCode    string          `json:"reason_code"`
}

func LoadProviderEligibilityPolicy(repoRoot string) (ProviderEligibilityPolicy, error) {
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		return ProviderEligibilityPolicy{}, fmt.Errorf("invalid provider-policy root")
	}
	path := filepath.Join(root, filepath.FromSlash(providerEligibilityPolicyPath))
	if link, err := firstSymlink(root, path); err != nil || link != "" {
		return ProviderEligibilityPolicy{}, fmt.Errorf("provider-policy source must not traverse symlinks")
	}
	data, err := readBoundedRegularFile(path, maxProviderEligibilityBytes)
	if err != nil {
		return ProviderEligibilityPolicy{}, fmt.Errorf("provider-policy source is unavailable")
	}
	return ParseProviderEligibilityPolicy(root, data)
}

// Parsing validates a declarative contract. T50 independently resolves actual
// owner facts and verifies its receipt before a managed model effect.
func ParseProviderEligibilityPolicy(repoRoot string, data []byte) (ProviderEligibilityPolicy, error) {
	bad := func() (ProviderEligibilityPolicy, error) {
		return ProviderEligibilityPolicy{}, fmt.Errorf("invalid provider eligibility policy")
	}
	document, canonical, err := parseCompositionDocument(data, maxProviderEligibilityBytes)
	if err != nil {
		return bad()
	}
	schema, err := compileWorkflowSchema(repoRoot, providerEligibilitySchemaPath, "provider eligibility", "")
	if err != nil {
		return ProviderEligibilityPolicy{}, err
	}
	if err := schema.Validate(document); err != nil {
		return bad()
	}
	var policy ProviderEligibilityPolicy
	if decodeStrictJSON(canonical, &policy) != nil || policy.ID != "provider-eligibility-v1" || policy.DefaultDecision != "unresolved" {
		return bad()
	}
	reviewed, e1 := time.Parse(time.RFC3339Nano, policy.ReviewedAt)
	expires, e2 := time.Parse(time.RFC3339Nano, policy.ValidUntil)
	if e1 != nil || e2 != nil || !expires.After(reviewed) || expires.Sub(reviewed) > 90*24*time.Hour {
		return bad()
	}
	sources := map[string]bool{}
	for _, source := range policy.Evidence {
		address, err := url.Parse(source.URL)
		checked, timeErr := time.Parse(time.RFC3339Nano, source.ReviewedAt)
		if err != nil || timeErr != nil || address.Scheme != "https" || address.User != nil || address.RawQuery != "" || address.Host == "" || checked.After(reviewed) || expires.Sub(checked) > 90*24*time.Hour || sources[source.ID] {
			return bad()
		}
		sources[source.ID] = true
	}
	common := []string{"unmodified_runtime", "provider_owned_auth", "authorized_account", "credential_isolation", "entitlement_isolation", "model_access"}
	for name, requirement := range policy.FactRequirements {
		if !requirement.Value || len(requirement.Provenances) == 0 {
			return bad()
		}
		if name != "authorized_account" && name != "commercial_terms" && (len(requirement.Provenances) != 1 || requirement.Provenances[0] != "observed") {
			return bad()
		}
	}
	seen := map[string]bool{}
	for _, rule := range policy.Rules {
		if seen[rule.ID] {
			return bad()
		}
		seen[rule.ID] = true
		for _, source := range rule.Evidence {
			if !sources[source] {
				return bad()
			}
		}
		for _, name := range rule.RequiredFacts {
			if _, found := policy.FactRequirements[name]; !found {
				return bad()
			}
		}
		for name := range rule.When {
			if _, found := policy.FactRequirements[name]; !found {
				return bad()
			}
		}
		if rule.Decision == "eligible" {
			if len(rule.When) != 0 {
				return bad()
			}
			for _, name := range common {
				if !slices.Contains(rule.RequiredFacts, name) {
					return bad()
				}
			}
		}
	}
	policy.Digest, err = compositionDigest(document)
	if err != nil || strings.TrimSpace(policy.Digest) == "" {
		return bad()
	}
	return policy, nil
}

func ValidateProviderEligibilityPolicy(repoRoot, path string) error {
	data, err := readBoundedRegularFile(path, maxProviderEligibilityBytes)
	if err != nil {
		return fmt.Errorf("provider-policy input is unavailable")
	}
	_, err = ParseProviderEligibilityPolicy(repoRoot, data)
	return err
}
