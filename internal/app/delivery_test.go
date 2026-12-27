package app

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateDelivery(t *testing.T) {
	const patch = "diff --git a/a b/a\n--- a/a\n+++ b/a\n@@ -1 +1 @@\n-before\n+after\ndiff --git a/b b/b\nold mode 100644\nnew mode 100755\n"
	const report = "# Full diff\n\nAn explanation\n\n````diff\n" + patch + "````\n"
	hash := func(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
	frozen := fmt.Sprintf(`{"mode":"factory-report","fingerprint":"%s","reportSHA256":"%s","patchSHA256":"%s","paths":["a","b"]}`, hash("snapshot"), hash(report), hash(patch))
	evidence := fmt.Sprintf(`{"fingerprint":"%s",
 "receipt":{"document":{"id":"doc","revision":2}},
 "render":{"document":{"id":"doc","revision":2,"kind":"change-review","attention":"none"},
 "changeReview":{"schemaVersion":1,"warnings":[],"files":[
 {"path":"a","status":"modified","hunks":[{"id":"hunk-1","header":"@@ -1 +1 @@","oldStart":1,"oldLines":1,"newStart":1,"newLines":1,"lines":[
 {"kind":"deletion","oldLine":1,"newLine":null,"text":"before"},
 {"kind":"addition","oldLine":null,"newLine":1,"text":"after"}]}]},
 {"path":"b","status":"modified","hunks":[]}]}}}`, hash("snapshot"))
	check := func(t *testing.T, input, markdown, proof, want string) {
		t.Helper()
		args := []string{"workflow", "validate-delivery"}
		for i, data := range []string{input, markdown, proof} {
			if i == 2 && data == "" {
				break
			}
			p := filepath.Join(t.TempDir(), "input")
			if err := os.WriteFile(p, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			args = append(args, p)
		}
		var out, errs bytes.Buffer
		code := Run(args, &out, &errs)
		if want == "" {
			if code != 1 || out.Len() != 0 || strings.Contains(errs.String(), "before") {
				t.Fatalf("expected refusal, got %d %s %s", code, out.String(), errs.String())
			}
		} else if code != 0 || !strings.Contains(out.String(), want) {
			t.Fatalf("want %q, got %d %s %s", want, code, out.String(), errs.String())
		}
	}
	check(t, frozen, report, "", `"kind":"change-review","attention":"none"`)
	check(t, `{"mode":"progress"}`, report, "", `"kind":"progress"`)
	check(t, frozen, report, evidence, `"verified":true`)
	t.Run("shorter diff fence in Git context", func(t *testing.T) {
		nested := strings.Replace(patch, "@@ -1 +1 @@\n-before\n+after\n", "@@ -1,3 +1,3 @@\n ```diff\n-before\n+after\n ```\n", 1)
		markdown := strings.Replace(report, patch, nested, 1)
		manifest := strings.NewReplacer(hash(report), hash(markdown), hash(patch), hash(nested)).Replace(frozen)
		check(t, manifest, markdown, "", `"kind":"change-review"`)
	})
	t.Run("separate diff fence", func(t *testing.T) {
		two := report + "\n```diff\n" + patch + "```\n"
		check(t, strings.Replace(frozen, hash(report), hash(two), 1), two, "", "")
	})
	t.Run("conflicting mode", func(t *testing.T) {
		check(t, strings.Replace(frozen, `"factory-report"`, `"factory-report","Mode":"progress"`, 1), report, "", "")
	})
	t.Run("repair recheck with direct fallback", func(t *testing.T) {
		repaired := strings.Replace(report, "+after", "+fixed", 1)
		recheck := strings.NewReplacer(
			hash("snapshot"), hash("repair"),
			hash(report), hash(repaired),
			hash(patch), hash(strings.Replace(patch, "+after", "+fixed", 1)),
		).Replace(frozen)
		proof := strings.NewReplacer(hash("snapshot"), hash("repair"), "after", "fixed", `"revision":2`, `"revision":3`).Replace(evidence)
		check(t, recheck, repaired, "", `"kind":"change-review","attention":"none"`)
		check(t, recheck, repaired, proof, `"verified":true`)
		check(t, recheck, repaired, evidence, "")
		check(t, recheck, repaired, strings.Replace(proof, "change-review", "progress", 1), "")
	})
	for _, invalid := range []string{report + report, strings.TrimSuffix(report, "````\n"), strings.Replace(report, "diff\ndiff", "text\ndiff", 1)} {
		check(t, strings.Replace(frozen, hash(report), hash(invalid), 1), invalid, "", "")
	}
	for name, delta := range map[string][2]string{
		"conflicting render kind": {`"kind":"change-review"`, `"kind":"progress","Kind":"change-review"`},
		"progress fallback":       {"change-review", "progress"},
		"stale revision":          {`"revision":2`, `"revision":1`},
		"stale repair":            {hash("snapshot"), hash("previous")},
		"wrong file":              {`"path":"b"`, `"path":"c"`},
		"omitted lines":           {"after", "later"},
		"line numbering":          {`"newLine":1`, `"newLine":2`},
		"warning":                 {`"warnings":[]`, `"warnings":["limit"]`},
		"missing warnings":        {`"warnings":[],`, ""},
		"approval":                {"none", "approval"},
		"pending request":         {`"receipt":{`, `"receipt":{"reviewRequest":{},`},
	} {
		t.Run(name, func(t *testing.T) { check(t, frozen, report, strings.Replace(evidence, delta[0], delta[1], 1), "") })
	}
	check(t, frozen, report, `{"receipt":{"document":{"id":"doc","revision":2}}}`, "")
	check(t, strings.Replace(frozen, `"a","b"`, `"a"`, 1), report, "", "")
	check(t, strings.Replace(frozen, hash(patch), hash("old"), 1), report, "", "")
	check(t, frozen, report+"changed", "", "")
	for _, mode := range []string{"human-review", "implementation-approval"} {
		decision := strings.Replace(frozen, "factory-report", mode, 1)
		check(t, decision, report, "", `"expect":"change-decision"`)
		approval := strings.Replace(evidence, "none", "approval", 1)
		check(t, decision, report, approval, "")
		request := strings.Replace(approval, `"receipt":{`, `"receipt":{"reviewRequest":{"id":"r","documentId":"doc","documentRevision":2,"kind":"change-decision"},`, 1)
		check(t, decision, report, request, `"verified":true`)
		check(t, decision, report, strings.Replace(request, `"documentRevision":2`, `"documentRevision":1`, 1), "")
	}
}
