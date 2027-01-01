package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/riidii-md/agentnyk-maisternia/internal/workflow"
)

func TestReadinessHookMatchesWorkflow(t *testing.T) {
	root := appRepositoryRoot(t)
	path := filepath.Join(root, "internal/workflow/testdata")
	malformed := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(malformed, []byte(`{"schema_version":1,"schema_version":2}`), 0600); err != nil {
		t.Fatal(err)
	}
	factory := filepath.Join(path, "readiness-scoped-factory.json")
	release, err := os.ReadFile(filepath.Join(path, "readiness-scoped-release.json"))
	if err != nil {
		t.Fatal(err)
	}
	changed := func(from, to string) []string {
		t.Helper()
		data := bytes.ReplaceAll(release, []byte(from), []byte(to))
		if bytes.Equal(data, release) {
			t.Fatalf("expected fixture to contain %s", from)
		}
		file := filepath.Join(t.TempDir(), "changed.json")
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
		return []string{factory, file}
	}
	for _, tc := range []struct {
		args []string
		code int
		role string
	}{
		{nil, 2, ""},
		{[]string{filepath.Join(path, "factory-v1.json"), malformed}, 1, "input"},
		{[]string{filepath.Join(path, "factory-v1.json"), filepath.Join(path, "readiness-t114.json")}, 1, "policy"},
		{[]string{factory, filepath.Join(path, "readiness-t114.json")}, 1, "policy"},
		{[]string{filepath.Join(path, "readiness-factory.json"), filepath.Join(path, "readiness-release.json")}, 1, "policy"},
		{[]string{factory, filepath.Join(path, "readiness-scoped-release.json")}, 0, ""},
		{changed(`"occurrence_id": "assess"`, `"occurrence_id": "other"`), 1, "discovery"},
		{changed(`"schema_version": 2`, `"schema_version": 1`), 1, "policy"},
		{changed(`"revision": 1`, `"revision": 2`), 1, "brief"},
		{changed("nontrivial", "small"), 1, "brief"},
		{changed(`"reason_ref": "scope-confirmed"`, `"reason_ref": "brief-result"`), 1, "brief"},
	} {
		var previous string
		for _, command := range []string{"workflow", "hook"} {
			var out, errs bytes.Buffer
			code := Run(append([]string{command, "check-readiness", "--repo", root}, tc.args...), &out, &errs)
			if code != tc.code {
				t.Fatalf("%s: %d %s %s", command, code, out.String(), errs.String())
			}
			if code != 2 {
				var result workflow.ReadinessResult
				if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.SchemaVersion != 1 && result.SchemaVersion != 2 || result.Ready != (code == 0) {
					t.Fatal(out.String())
				}
				if code == 1 && !slices.ContainsFunc(result.Gaps, func(g workflow.ReadinessGap) bool { return g.Role == tc.role }) {
					t.Fatal(out.String())
				}
				if code == 0 && (result.Inputs["brief"] != "brief-result" || len(result.Snapshot) != 64 || result.SchemaVersion != 2) {
					t.Fatal(out.String())
				}
			}
			if command == "hook" && out.String() != previous {
				t.Fatal("different diagnostics")
			}
			previous = out.String()
		}
	}
}
