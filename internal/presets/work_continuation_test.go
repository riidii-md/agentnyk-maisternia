package presets

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/riidii-md/agentnyk-maisternia/internal/configurator"
)

// The installed prompts are the production surface. This checks their contract
// on every standard-work target without simulating a provider following it.
func TestRenderedContinuationContract(t *testing.T) {
	t.Parallel()
	root := repositoryRoot(t)
	manifest, err := configurator.LoadManifest(root, "config/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	if err := configurator.Render(root, output, manifest, "all"); err != nil {
		t.Fatal(err)
	}

	contracts := map[string]struct {
		required  []string
		forbidden []string
	}{
		"readable-output-task-context": {
			required: []string{
				"review episode ID", "finding ledger", "remaining limits", "one named next action",
				"formatting-only", "material invalidation", "does not transfer approval",
			},
		},
		"readable-output-skill": {
			required: []string{
				"review show <review-id> --json", "finish the turn", "already consumed",
				"superseded", "review request ID", "content hash",
			},
			forbidden: []string{"mdmaid-desk review wait <review-id> --json", "publication command may include `--wait"},
		},
		"work-start": {
			required:  []string{"already declared next action", "surface required human stops"},
			forbidden: []string{"Return every changed direction or plan", "wait in the foreground"},
		},
		"work-plan": {
			required:  []string{"same review episode", "durable decision checkpoint"},
			forbidden: []string{"keep the current agent turn open"},
		},
		"work-plan-review": {
			required:  []string{"same review episode", "durable decision checkpoint"},
			forbidden: []string{"foreground waiter", "the explicit AI review choice"},
		},
		"work-run": {
			required: []string{
				"early runnable vertical slice", "two consecutive checkpoints", "single worker",
				"actual integration path", "redirect",
				"local and delegated work", "current requirement", "already approved simpler direction",
				"do not reset the gap", "exact missing prerequisite", "switch accounts",
				"ordinary Tatami child", "actions choices --context", "roles preserve-instructions",
				"ParentRun", "actions dispatch", "--detach", "actions recover", "runs show",
				"launching session", "separate clean checkout", "interrupted", "factory fallback",
			},
			forbidden: []string{"select the first unfinished unblocked task"},
		},
		"work-verify": {
			required: []string{
				"one absolute artifact directory", "explicit `-o`", "schema mismatch",
				"normal entry point", "inspectable result", "unchanged source, scope and environment",
			},
		},
	}

	for _, resource := range manifest.Resources {
		contract, ok := contracts[resource.ID]
		if !ok {
			continue
		}
		delete(contracts, resource.ID)
		for _, target := range resource.Targets {
			t.Run(resource.ID+"/"+target.Agent, func(t *testing.T) {
				rendered := documentContractText(t, output, filepath.FromSlash(target.Path))
				if issue := requiredFragmentsIssue(rendered, contract.required); issue != "" {
					t.Error(issue)
				}
				for _, fragment := range contract.forbidden {
					if strings.Contains(rendered, fragment) {
						t.Errorf("obsolete instruction %q", fragment)
					}
				}
			})
		}
	}
	if len(contracts) != 0 {
		t.Fatalf("missing rendered continuation resources: %v", contracts)
	}
}
