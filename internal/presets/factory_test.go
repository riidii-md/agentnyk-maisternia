package presets

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/riidii-md/agentnyk-maisternia/internal/configurator"
)

func TestFactoryEntriesInstallExplicitRuntimeAndControlBindings(t *testing.T) {
	t.Parallel()
	root := repositoryRoot(t)
	manifest, err := configurator.LoadManifest(root, "config/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	library, err := LoadLibrary(root)
	if err != nil {
		t.Fatal(err)
	}
	preset, ok := library.Get("standard-work")
	if !ok {
		t.Fatal("missing standard-work")
	}
	for _, id := range []string{"work-factory-start", "work-factory-pr-review"} {
		if !slices.Contains(preset.Contents.Commands, id) {
			t.Fatalf("missing entry %s", id)
		}
	}
	if !slices.Contains(preset.Contents.Settings, "factory-control") {
		t.Fatal("missing factory control")
	}
	for _, id := range []string{"factory-policy", "factory-policy-schema"} {
		if !slices.Contains(preset.Contents.Settings, id) {
			t.Fatalf("missing factory policy resource %s", id)
		}
	}
	factory, ok := library.Get("factories")
	if !ok {
		t.Fatal("missing opt-in factory preset")
	}
	for _, id := range []string{"work-factory-start", "work-factory-pr-review", "work-native-qualification", "work-analyze", "work-plan", "work-run", "work-verify", "work-review"} {
		if !slices.Contains(factory.Contents.Commands, id) {
			t.Fatalf("factory preset lacks shared phase %s", id)
		}
	}
	for _, p := range []struct {
		name               string
		commands, settings []string
	}{{"factories", factory.Contents.Commands, factory.Contents.Settings}, {"standard-work", preset.Contents.Commands, preset.Contents.Settings}} {
		for _, name := range []string{"work-human-review", "work-retrospective", "work-cleanup", "work-profile", "work-audit", "work-improve", "work-session-analysis"} {
			if !slices.Contains(p.commands, name) {
				t.Errorf("%s missing %s", p.name, name)
			}
		}
		for _, name := range []string{"retrospective-policy", "retrospective-record-schema", "retrospective-source-schema"} {
			if !slices.Contains(p.settings, name) {
				t.Errorf("%s missing %s", p.name, name)
			}
		}
	}
	factoryManifest, err := SelectManifest(factory, manifest)
	if err != nil {
		t.Fatal(err)
	}
	factoryOutput := filepath.Join(t.TempDir(), "factory-rendered")
	if err := configurator.Render(root, factoryOutput, factoryManifest, "all"); err != nil {
		t.Fatal(err)
	}
	for _, provider := range []string{".codex", ".claude", ".config/agy", ".hermes"} {
		for _, name := range []string{"factory-policy.json", "factory-policy.schema.json", "composition-catalog.json"} {
			if _, err := os.ReadFile(filepath.Join(factoryOutput, filepath.FromSlash(provider), "maisternia", name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	selected, err := SelectManifest(preset, manifest)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "rendered")
	if err := configurator.Render(root, dest, selected, "all"); err != nil {
		t.Fatal(err)
	}
	for _, provider := range []string{".codex", ".claude", ".config/agy", ".hermes"} {
		data, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(provider), "maisternia/factory-control.md"))
		if err != nil {
			t.Fatal(err)
		}
		// T19: preview exited successfully with context=unavailable. The old
		// instruction triggered a host permission prompt before showing the DAG.
		body := strings.Join(strings.Fields(string(data)), " ")
		if strings.Contains(body, "request only the necessary display access") {
			t.Errorf("%s still asks for optional display access", provider)
		}
		for _, rule := range []string{
			"--handoff", "--document", "tatami work factory sync", "continue the approved DAG",
			"every start and advance", "Without a handoff", "Do not replay", "single-step",
			"mdmaid.desk", "plan-decision", "repair proposal", "candidate", "approval digest",
			"initial DAG directly in chat", "tatami work factory preview", "--desk-url", "before asking for approval", "link=saved",
			"Never request elevated access for optional display", "context=unavailable", "Producer.Run", "display=deferred", "Require DAG approval before execution",
			"permission_profile", "worker_mode", "spawn_session", "repair_path", "findings", "affected_closure", "repair_exhausted",
			"Codex", "/subagents", "Claude Code", "/tasks", "Antigravity", "/agents", "same provider", "GOCACHE",
			"work-human-review factory-report", "complete native diff", "one verification batch", "tatami work factory --help", "never infer a decision",
			"skills and commands", "--desk-workspace", "every shareable", "--attention none",
			"retrospective=skip", "cleanup=skip", "run, ask or skip", "work-retrospective", "work-cleanup", "tatami work tasks create", "stable operation ID", "draft", "unfinished", "no second prompt",
			"--stream", "--report", "one Tatami process", "Never request elevated access per receipt",
			"Do not add checkpoints", "explicit chat-only", "review show",
			"tatami work factory inspect", "tatami work factory start", "tatami work factory advance", "tatami work factory status", "Check Tatami first", "factory.executor", "native subagents", "before any dispatch", "Never retry an uncertain launch", "fresh approval", "same harness", "no Tatami recovery or enforced spend cap",
		} {
			if !strings.Contains(string(data), rule) {
				t.Errorf("%s missing Factory route rule %q", provider, rule)
			}
		}
		for _, want := range []string{"composed-execution-v1", "factory-v1", "LocalInteractiveOwner", "factory_policy_digest", "same task", "blocked_no_progress", "user-installed", "manual merge", "installed skills and commands", "human_checkpoints", "DAG approval", "T50", "unsupported"} {
			if !strings.Contains(string(data), want) {
				t.Errorf("%s missing %q", provider, want)
			}
		}
	}
	// Check the delivered instructions on each supported surface, including prompt shims.
	for _, tc := range []struct {
		scenario, id string
		rules        []string
	}{
		{"T43 chat adoption", "factory-control", []string{"Do not repeat chat approval in Desk", "pending request on resume"}},
		{"T19 delivery boundaries", "work-factory-start", []string{"one coherent delivery", "acceptance criteria", "isolate risk", "incremental delivery", "display-only"}},
		{"T19 display without execution", "factory-control", []string{"every activity and exit", "tatami work factory capabilities --json", "display_only=true", "tatami work factory show --run", "tatami work factory observe", "--observation", "cumulative", "identical snapshot", "without observe", "never accepted evidence"}},
		{"T91 completed result", "work-pr", []string{"composition-control", "completed Factory", "same verified candidate", "publication:none", "do not request implementation approval again", "require the durable `approved` `change-decision`", "publication checkpoint"}},
		{"T95 interrupted close", "factory-control", []string{"keepEverything=true", "resume only unfinished bookkeeping", "explicitly selected ask", "Never re-ask a settled choice"}},
		{"T95 cleanup", "work-cleanup", []string{"keepEverything=true", "skip", "cleanup.destructive"}},
		{"T95 retrospective", "work-retrospective", []string{"skip", "factory-control", "pass proposal-only mode to `/work-improve`", "Standalone only"}},
		{"Factory nested proposal", "work-improve", []string{"Factory close", "proposal-only", "without requesting a decision", "Do not apply", "Standalone decision", "Finish with one decision request"}},
		{"transport before launch", "factory-control", []string{"scoped result submission", "before dispatch", "host input tool", "If no route qualifies, stay read-only", "producer handle", "same journal"}},
		{"continuation", "composition-control", []string{"human_checkpoints=[]", "exact revision", "completion_targets", "publication", "host permission", "close preference", "scope change", "blocker"}},
		{"handoff", "work-handoff", []string{"composition-control", "human_checkpoints", "close choices"}},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			checked := 0
			for _, resource := range selected.Resources {
				if resource.ID != tc.id {
					continue
				}
				for _, target := range resource.Targets {
					body := documentContractText(t, dest, target.Path)
					for _, rule := range tc.rules {
						if !strings.Contains(body, rule) {
							t.Errorf("%s missing %q", target.Path, rule)
						}
					}
					checked++
				}
			}
			if checked == 0 {
				t.Fatalf("missing rendered %s", tc.id)
			}
		})
	}
	for _, resource := range selected.Resources {
		if resource.ID != "work-factory-start" && resource.ID != "work-factory-pr-review" {
			continue
		}
		for _, target := range resource.Targets {
			data, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(target.Path)))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "Tatami first") || !strings.Contains(string(data), "current harness") {
				t.Errorf("%s omits Tatami-first selection or native fallback", target.Path)
			}
			for _, want := range []string{"composition-control", "factory-control", "DAG", "approval", "read-only", "Qualify receipt transport and producer fields before approval", "Prepare the DAG immediately", "without requesting display access", "approval before dispatch"} {
				if !strings.Contains(string(data), want) {
					t.Errorf("%s missing %q", target.Path, want)
				}
			}
		}
	}
}

func TestFactoryReviewPreservesNativeDiffWithoutDecision(t *testing.T) {
	for _, path := range []string{"factory-control.md", "phases/change-review.md", "skills/readable-output/SKILL.md"} {
		body := documentContractText(t, repositoryRoot(t), "config/workflow/"+path)
		for _, rule := range []string{"workflow validate-delivery", "change-review", "progress", "repair/recheck"} {
			if !strings.Contains(body, rule) {
				t.Errorf("%s missing %q", path, rule)
			}
		}
	}
	text := documentContractText(t, repositoryRoot(t), "config/workflow/phases/change-review.md")
	for _, want := range []string{"/work-human-review factory-report", "--kind change-review --attention none", "Do not create a review request", "same full narrative", "exactly one fenced"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing passive report rule %q", want)
		}
	}
}
