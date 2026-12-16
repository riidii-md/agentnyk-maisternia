package presets

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/riidii-md/agentnyk-maisternia/internal/configurator"
)

func TestAutomatedRoutingPresetsInstallEligibilityPolicyAndSchema(t *testing.T) {
	root := repositoryRoot(t)
	manifest, err := configurator.LoadManifest(root, "config/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	library, err := LoadLibrary(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"adaptive-readability", "factories", "harness-improvement", "harness-profile",
		"idea-shaping", "multi-lens-review", "parallel-work", "scored-experiment",
		"session-audit", "standard-work", "workflow-routing",
	} {
		preset, found := library.Get(name)
		if !found {
			t.Fatal("missing preset")
		}
		for _, id := range []string{"provider-eligibility-policy", "provider-eligibility-schema"} {
			if !slices.Contains(preset.Contents.Settings, id) {
				t.Fatalf("%s does not install the policy required by automated routing", name)
			}
		}
		selected, err := SelectManifest(preset, manifest)
		if err != nil {
			t.Fatal(err)
		}
		output := t.TempDir()
		if err := configurator.Render(root, output, selected, "all"); err != nil {
			t.Fatal(err)
		}
		for _, resource := range selected.Resources {
			if resource.ID != "provider-eligibility-policy" && resource.ID != "provider-eligibility-schema" {
				continue
			}
			expected, err := os.ReadFile(filepath.Join(root, resource.Source))
			if err != nil {
				t.Fatal(err)
			}
			if len(resource.Targets) != 4 {
				t.Fatal("eligibility source is not available on every target")
			}
			for _, target := range resource.Targets {
				actual, err := os.ReadFile(filepath.Join(output, filepath.FromSlash(target.Path)))
				if err != nil || string(actual) != string(expected) {
					t.Fatalf("%s/%s does not contain the exact managed eligibility source", name, target.Agent)
				}
			}
		}
	}
}
