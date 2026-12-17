package presets

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/riidii-md/agentnyk-maisternia/internal/configurator"
)

// Rendered prompts are the policy consumed by harnesses. Exercise the actual
// install path, so a source-only clarification cannot leave old instructions live.
func TestCompositionControlInstalledWithWorkflowConsumers(t *testing.T) {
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
	standard, found := library.Get("standard-work")
	if !found {
		t.Fatal("missing standard-work")
	}
	for _, id := range []string{"composition-control", "composition-catalog", "composed-workflow-schema"} {
		if !slices.Contains(standard.Contents.Settings, id) {
			t.Fatalf("standard-work does not install %s", id)
		}
	}
	selected, err := SelectManifest(standard, manifest)
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "rendered")
	if err := configurator.Render(root, output, selected, "all"); err != nil {
		t.Fatal(err)
	}
	for _, provider := range []string{".codex", ".claude", ".config/agy", ".hermes"} {
		path := filepath.Join(output, filepath.FromSlash(provider), "maisternia", "composition-control.md")
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, requirement := range []string{"blocked_no_progress", "RepeatDecision", "current node", "next selected transition", "No Tatami", "no authority", "original provenance"} {
			if !strings.Contains(string(content), requirement) {
				t.Errorf("%s lacks %q", provider, requirement)
			}
		}
	}
	for _, phase := range []string{"work", "start", "start-pr-review", "analyze", "research", "verify", "brief", "plan", "plan-review", "direction", "review", "run", "decide", "ready", "change-review"} {
		content, err := os.ReadFile(filepath.Join(root, "config/workflow/phases", phase+".md"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(content)
		if !strings.Contains(text, "## Adopted Graph Control") || !strings.Contains(text, "composition-control") || !strings.Contains(text, "approved native Factory DAG") {
			t.Errorf("%s does not consume the selected graph", phase)
		}
	}
}
