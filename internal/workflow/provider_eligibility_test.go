package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestManagedProviderEligibilityPolicyPinsDatedEvidenceAndConditions(t *testing.T) {
	policy, err := LoadProviderEligibilityPolicy(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if policy.ID != "provider-eligibility-v1" || policy.Revision != 1 || policy.DefaultDecision != "unresolved" || len(policy.Digest) != 64 || len(policy.Rules) < 6 {
		t.Fatal("missing versioned fail-closed eligibility contract")
	}
	seen := map[string]bool{}
	for _, rule := range policy.Rules {
		seen[rule.Provider] = true
		if len(rule.Evidence) == 0 {
			t.Fatal("provider rule has no dated primary evidence")
		}
	}
	for _, provider := range []string{"antigravity", "claude", "codex"} {
		if !seen[provider] {
			t.Fatal("missing provider policy")
		}
	}
}

func TestAppServerPolicyKeepsLocalAndHostedAuthDistinct(t *testing.T) {
	policy, err := LoadProviderEligibilityPolicy(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	hostedLoginRestricted := false
	for _, rule := range policy.Rules {
		if rule.Provider != "codex" || !slices.Contains(rule.Interfaces, "app_server") {
			continue
		}
		if rule.Decision == "eligible" && (len(rule.Deployments) != 1 || rule.Deployments[0] != "personal_local") {
			t.Fatal("app-server eligibility extends beyond the documented local scope")
		}
		if rule.Decision == "restricted" && slices.Contains(rule.Deployments, "hosted") && slices.Contains(rule.AuthMethods, "provider_login") {
			hostedLoginRestricted = true
		}
	}
	if !hostedLoginRestricted {
		t.Fatal("hosted app-server subscription authentication restriction is absent")
	}
}

func TestProviderEligibilityPolicyRejectsUnprovenOrUnsafeDefinitions(t *testing.T) {
	root := repositoryRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, providerEligibilityPolicyPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"unknown", "duplicate_json", "duplicate_rule", "missing_source", "http_source", "reversed_dates", "permissive_default", "missing_observed_guard", "declared_technical_guard"} {
		t.Run(name, func(t *testing.T) {
			var doc map[string]any
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			rules := doc["rules"].([]any)
			switch name {
			case "unknown":
				doc["secret"] = "fixture-secret-canary"
			case "duplicate_rule":
				doc["rules"] = append(rules, rules[0])
			case "missing_source":
				compositionMap(rules[0])["evidence"] = []string{"not-resolved"}
			case "http_source":
				compositionMap(doc["evidence"].([]any)[0])["url"] = "http://example.invalid/policy"
			case "reversed_dates":
				doc["valid_until"] = doc["reviewed_at"]
			case "permissive_default":
				doc["default_decision"] = "eligible"
			case "missing_observed_guard":
				for _, value := range rules {
					rule := compositionMap(value)
					if rule["decision"] == "eligible" {
						rule["required_facts"] = []string{"authorized_account"}
						break
					}
				}
			case "declared_technical_guard":
				compositionMap(compositionMap(doc["fact_requirements"])["unmodified_runtime"])["provenances"] = []string{"declared"}
			}
			data := mustJSON(t, doc)
			if name == "duplicate_json" {
				data = append([]byte(`{"schema_version":1,`), data[1:]...)
			}
			_, err := ParseProviderEligibilityPolicy(root, data)
			if err == nil {
				t.Fatal("unsafe eligibility policy accepted")
			}
			if strings.Contains(err.Error(), "fixture-secret-canary") {
				t.Fatal("policy diagnostic disclosed an instance value")
			}
		})
	}
}

func TestProviderEligibilityPolicyDoesNotFollowSymlinkSource(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "config/policy"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(repositoryRoot(t), providerEligibilityPolicyPath), filepath.Join(root, providerEligibilityPolicyPath)); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadProviderEligibilityPolicy(root); err == nil {
		t.Fatal("symlink policy source accepted")
	}
}

func TestSharedProviderEligibilityCasesUseTheExactFactWire(t *testing.T) {
	root := repositoryRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "internal/workflow/testdata/provider-eligibility-cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name     string `json:"name"`
			Snapshot any    `json:"snapshot"`
			Expected string `json:"expected"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil || len(fixture.Cases) < 10 {
		t.Fatal("missing shared provider-policy cases", err)
	}
	schema, err := compileWorkflowSchema(root, providerEligibilitySchemaPath, "provider facts", "#/$defs/fact_snapshot")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range fixture.Cases {
		t.Run(item.Name, func(t *testing.T) {
			if err := schema.Validate(item.Snapshot); err != nil {
				t.Fatal("shared owner-fact fixture violates the wire schema")
			}
			if item.Expected != "eligible" && item.Expected != "restricted" && item.Expected != "unresolved" {
				t.Fatal("unknown expected policy result")
			}
		})
	}
}
