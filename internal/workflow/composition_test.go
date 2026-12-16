package workflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Documents contain synthetic identities only. Validation is not run admission.
func compositionDocument(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repositoryRoot(t), "internal/workflow/testdata/composition-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func compositionMap(value any) map[string]any            { return value.(map[string]any) }
func compositionGraph(doc map[string]any) map[string]any { return compositionMap(doc["graph"]) }
func compositionBody(doc map[string]any) map[string]any {
	return compositionMap(compositionGraph(doc)["body"])
}
func compositionLoop(doc map[string]any) map[string]any {
	nodes := compositionBody(doc)["nodes"].([]any)
	return compositionMap(compositionMap(nodes[0])["loop"])
}

func compositionFile(t *testing.T, doc map[string]any) string {
	t.Helper()
	// Subflows pin canonical definition bytes; bind bottom-up synthetic bodies.
	pins := make(map[string]string)
	var bindBody func(map[string]any)
	bindBody = func(body map[string]any) {
		for _, value := range body["nodes"].([]any) {
			node := compositionMap(value)
			if node["kind"] == "subflow" {
				if digest, ok := pins[node["resource"].(string)]; ok {
					node["resource_digest"] = digest
				}
			}
			if loop, ok := node["loop"]; ok {
				bindBody(compositionMap(compositionMap(loop)["body"]))
			}
		}
	}
	for _, value := range doc["resources"].([]any) {
		resource := compositionMap(value)
		if resource["kind"] != "subflow" {
			continue
		}
		body := compositionMap(resource["body"])
		bindBody(body)
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(data)
		pin := hex.EncodeToString(digest[:])
		resource["digest"] = pin
		pins[resource["id"].(string)] = pin
	}
	bindBody(compositionBody(doc))
	policy, err := json.Marshal(doc["control_policy"])
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(policy)
	compositionGraph(doc)["control_policy_digest"] = hex.EncodeToString(digest[:])
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "proposal.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCompositionRejectsChangedPinnedSubflow(t *testing.T) {
	t.Parallel()
	d := compositionDocument(t)
	leaf := map[string]any{"id": "check", "kind": "phase", "depends_on": []string{}, "resource": "verify", "resource_digest": strings.Repeat("a", 64), "execution": map[string]any{"kind": "inline"}}
	body := map[string]any{"nodes": []any{leaf}, "completion_targets": []string{"check"}}
	resource := map[string]any{}
	for key, value := range compositionMap(d["resources"].([]any)[0]) {
		resource[key] = value
	}
	resource["id"], resource["kind"], resource["digest"], resource["body"] = "checks", "subflow", strings.Repeat("c", 64), body
	d["resources"] = append(d["resources"].([]any), resource)
	compositionMap(d["control_policy"])["delivery"] = map[string]any{}
	compositionGraph(d)["body"] = map[string]any{"nodes": []any{map[string]any{"id": "invoke", "kind": "subflow", "depends_on": []string{}, "resource": "checks", "resource_digest": strings.Repeat("c", 64)}}, "completion_targets": []string{"invoke"}}
	path := compositionFile(t, d)
	compositionMap(leaf["execution"])["kind"] = "job"
	compositionMap(leaf["execution"])["name"] = "Changed check invocation"
	data, _ := json.Marshal(d)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateComposition(repositoryRoot(t), path); err == nil {
		t.Fatal("changed body retained its old pin")
	}
}

func TestCompositionBoundedRepairLoop(t *testing.T) {
	t.Parallel()
	path := compositionFile(t, compositionDocument(t))
	if err := ValidateComposition(repositoryRoot(t), path); err != nil {
		t.Fatal(err)
	}
	if err := ValidateComposition(repositoryRoot(t), filepath.Join(repositoryRoot(t), "internal/workflow/testdata/composition-v1.json")); err != nil {
		t.Fatalf("shared fixture: %v", err)
	}
}

func TestCompositionAcceptsExistingOpaqueIdentitySyntax(t *testing.T) {
	t.Parallel()
	d := compositionDocument(t)
	compositionGraph(d)["home_id"] = "synthetic:home"
	compositionMap(d["assessment"])["evidence_refs"] = []string{"ARTIFACT_ABC:ONE"}
	compositionMap(d["assessment"])["dependencies"] = []string{"TASK_ABC:ONE"}
	if err := ValidateComposition(repositoryRoot(t), compositionFile(t, d)); err != nil {
		t.Fatal(err)
	}
}

func TestCompositionCompatibilityCorpus(t *testing.T) {
	t.Parallel()
	base := filepath.Join(repositoryRoot(t), "internal/workflow/testdata")
	data, err := os.ReadFile(filepath.Join(base, "composition-v1-cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		File  string `json:"file"`
		Valid bool   `json:"valid"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.File, func(t *testing.T) {
			if filepath.Base(tc.File) != tc.File {
				t.Fatal("unsafe fixture path")
			}
			if err := ValidateComposition(repositoryRoot(t), filepath.Join(base, tc.File)); (err == nil) != tc.Valid {
				t.Fatalf("valid=%v error=%v", tc.Valid, err)
			}
		})
	}
}

func TestCompositionReferenceBindingsAndPolicyDigest(t *testing.T) {
	t.Parallel()
	for _, mismatch := range []string{"", "root", "graph", "policy"} {
		t.Run("binding-"+mismatch, func(t *testing.T) {
			d := compositionDocument(t)
			path := compositionFile(t, d)
			graphBytes, _ := json.Marshal(d["graph"])
			graphSum := sha256.Sum256(graphBytes)
			ref := map[string]any{"home_id": "synthetic-home", "task_id": "synthetic-task", "root_run_id": "synthetic-root", "decision_id": "synthetic-decision", "artifact_id": "synthetic-artifact", "artifact_revision": 1, "artifact_digest": strings.Repeat("d", 64), "initial_graph_digest": hex.EncodeToString(graphSum[:]), "control_policy_digest": compositionGraph(d)["control_policy_digest"]}
			d["contract_ref"] = ref
			switch mismatch {
			case "root":
				ref["root_run_id"] = "another-root"
			case "graph":
				ref["initial_graph_digest"] = strings.Repeat("e", 64)
			case "policy":
				ref["control_policy_digest"] = strings.Repeat("e", 64)
			}
			path = compositionFile(t, d)
			if err := ValidateComposition(repositoryRoot(t), path); (err != nil) != (mismatch != "") {
				t.Fatalf("mismatch=%s error=%v", mismatch, err)
			}
		})
	}
	d := compositionDocument(t)
	path := compositionFile(t, d)
	compositionGraph(d)["control_policy_digest"] = strings.Repeat("f", 64)
	data, _ := json.Marshal(d)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateComposition(repositoryRoot(t), path); err == nil {
		t.Fatal("accepted wrong policy digest")
	}
}

func TestCompositionRejectsInvalidControlsAndGraphs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"unknown field", func(d map[string]any) { d["approved"] = true }},
		{"untyped resource input", func(d map[string]any) { compositionMap(d["resources"].([]any)[0])["inputs"] = []any{"candidate"} }},
		{"kind field smuggling", func(d map[string]any) { compositionMap(compositionBody(d)["nodes"].([]any)[0])["resource"] = "repair" }},
		{"unknown version", func(d map[string]any) { d["schema_version"] = 2 }},
		{"unbounded root", func(d map[string]any) { compositionMap(compositionGraph(d)["limits"])["max_activations"] = 4097 }},
		{"revision budget", func(d map[string]any) { compositionMap(compositionGraph(d)["limits"])["max_graph_revisions"] = 65 }},
		{"unbounded loop", func(d map[string]any) { compositionLoop(d)["max_iterations"] = 21 }},
		{"missing convergence", func(d map[string]any) { delete(compositionLoop(d), "converged_when") }},
		{"undeclared repetition", func(d map[string]any) { compositionLoop(d)["repeat_rule"] = "invented-rule" }},
		{"loop exceeds policy", func(d map[string]any) { compositionLoop(d)["max_iterations"] = 3 }},
		{"same continue and convergence", func(d map[string]any) { compositionLoop(d)["continue_when"] = compositionLoop(d)["converged_when"] }},
		{"unknown result source", func(d map[string]any) { compositionMap(compositionLoop(d)["continue_when"])["node"] = "missing" }},
		{"autonomous human adoption", func(d map[string]any) { compositionMap(d["control_policy"])["graph_adoption"] = "human" }},
		{"autonomous human stop", func(d map[string]any) {
			compositionMap(d["control_policy"])["human_checkpoints"] = []any{"approve-plan"}
		}},
		{"autonomous desk call", func(d map[string]any) {
			compositionMap(compositionMap(d["control_policy"])["delivery"])["repair-cycle"] = "desk"
		}},
		{"undeclared delivery stage", func(d map[string]any) {
			compositionMap(compositionMap(d["control_policy"])["delivery"])["missing"] = "chat"
		}},
		{"implicit new loop on exhaustion", func(d map[string]any) { compositionMap(d["control_policy"])["exhaustion"] = "restart" }},
		{"revision as repeat trigger", func(d map[string]any) {
			compositionMap(d["control_policy"])["adaptation_triggers"] = []any{"new_document_revision"}
		}},
		{"arbitrary predicate", func(d map[string]any) { compositionMap(compositionLoop(d)["continue_when"])["expression"] = "exit(0)" }},
		{"unresolved resource pin", func(d map[string]any) {
			body := compositionMap(compositionLoop(d)["body"])
			compositionMap(body["nodes"].([]any)[0])["resource_digest"] = strings.Repeat("c", 64)
		}},
		{"cycle outside loop", func(d map[string]any) {
			body := compositionMap(compositionLoop(d)["body"])
			compositionMap(body["nodes"].([]any)[0])["depends_on"] = []any{"verify"}
		}},
		{"uninspectable worker", func(d map[string]any) {
			body := compositionMap(compositionLoop(d)["body"])
			delete(compositionMap(compositionMap(body["nodes"].([]any)[0])["execution"]), "name")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := compositionDocument(t)
			tc.mutate(doc)
			if err := ValidateComposition(repositoryRoot(t), compositionFile(t, doc)); err == nil {
				t.Fatal("accepted invalid proposal")
			}
		})
	}
}

func TestCompositionForkJoinAndBranch(t *testing.T) {
	t.Parallel()
	phase := func(id string, deps ...string) map[string]any {
		if deps == nil {
			deps = []string{}
		}
		return map[string]any{"id": id, "kind": "phase", "depends_on": deps, "resource": "verify", "resource_digest": strings.Repeat("a", 64), "execution": map[string]any{"kind": "inline"}}
	}
	for _, tc := range []struct {
		name    string
		invalid bool
		mutate  func(map[string]any)
	}{
		{"all required", false, func(map[string]any) {}},
		{"omitted member", true, func(d map[string]any) {
			compositionMap(compositionBody(d)["nodes"].([]any)[3])["depends_on"] = []string{"left"}
		}},
		{"quorum downgrade", true, func(d map[string]any) {
			compositionMap(compositionMap(compositionBody(d)["nodes"].([]any)[3])["join"])["policy"] = "any"
		}},
		{"wrong split", true, func(d map[string]any) {
			compositionMap(compositionMap(compositionBody(d)["nodes"].([]any)[3])["join"])["split"] = "left"
		}},
		{"undeclared split edge", true, func(d map[string]any) {
			body := compositionBody(d)
			body["nodes"] = append(body["nodes"].([]any), phase("rogue", "split"))
			body["completion_targets"] = []string{"joined", "rogue"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := compositionDocument(t)
			compositionMap(d["control_policy"])["delivery"] = map[string]any{}
			compositionGraph(d)["body"] = map[string]any{"nodes": []any{
				map[string]any{"id": "split", "kind": "fork", "depends_on": []string{}, "fork": map[string]any{"targets": []string{"left", "right"}, "join": "joined"}},
				phase("left", "split"), phase("right", "split"),
				map[string]any{"id": "joined", "kind": "join", "depends_on": []string{"left", "right"}, "join": map[string]any{"split": "split", "policy": "all_required_activated"}},
			}, "completion_targets": []string{"joined"}}
			tc.mutate(d)
			if err := ValidateComposition(repositoryRoot(t), compositionFile(t, d)); (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v error=%v", tc.invalid, err)
			}
		})
	}
	for _, duplicate := range []bool{false, true} {
		d := compositionDocument(t)
		compositionMap(d["control_policy"])["delivery"] = map[string]any{}
		cases := []any{map[string]any{"outcomes": []string{"accepted"}, "targets": []string{"accepted-path"}}, map[string]any{"outcomes": []string{"failed"}, "targets": []string{"failed-path"}}}
		if duplicate {
			compositionMap(cases[1])["outcomes"] = []string{"accepted"}
		}
		compositionGraph(d)["body"] = map[string]any{"nodes": []any{
			phase("source"),
			map[string]any{"id": "choose", "kind": "branch", "depends_on": []string{"source"}, "branch": map[string]any{"source": "source", "cases": cases, "unknown": "block"}},
			phase("accepted-path", "choose"), phase("failed-path", "choose"),
		}, "completion_targets": []string{"accepted-path", "failed-path"}}
		if err := ValidateComposition(repositoryRoot(t), compositionFile(t, d)); (err != nil) != duplicate {
			t.Fatalf("duplicate=%v error=%v", duplicate, err)
		}
	}
}

func TestCompositionSubflowsAndBounds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                string
		levels, invocations int
		recursive, invalid  bool
	}{
		{"nested pinned", 2, 1, false, false},
		{"depth eight", 7, 1, false, false},
		{"depth nine", 8, 1, false, true},
		{"recursive", 2, 1, true, true},
		{"expanded limit", 6, 2, false, false},
		{"over expanded limit", 7, 3, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := compositionDocument(t)
			compositionMap(d["control_policy"])["delivery"] = map[string]any{}
			resource := compositionMap(d["resources"].([]any)[0])
			var previous string
			for level := 0; level < tc.levels; level++ {
				id := "flow-" + string(rune('a'+level))
				nodes := []any{}
				targets := []string{}
				for index := 0; index < tc.invocations; index++ {
					nid := "step-" + string(rune('a'+index))
					targets = append(targets, nid)
					if previous == "" {
						nodes = append(nodes, map[string]any{"id": nid, "kind": "phase", "depends_on": []string{}, "resource": "verify", "resource_digest": strings.Repeat("a", 64), "execution": map[string]any{"kind": "inline"}})
					} else {
						nodes = append(nodes, map[string]any{"id": nid, "kind": "subflow", "depends_on": []string{}, "resource": previous, "resource_digest": strings.Repeat("c", 64)})
					}
				}
				copyResource := map[string]any{}
				for key, value := range resource {
					copyResource[key] = value
				}
				copyResource["id"], copyResource["kind"], copyResource["digest"] = id, "subflow", strings.Repeat("c", 64)
				copyResource["body"] = map[string]any{"nodes": nodes, "completion_targets": targets}
				d["resources"] = append(d["resources"].([]any), copyResource)
				previous = id
			}
			if tc.recursive {
				first := compositionMap(d["resources"].([]any)[2])
				first["body"] = map[string]any{"nodes": []any{map[string]any{"id": "recurse", "kind": "subflow", "depends_on": []string{}, "resource": previous, "resource_digest": strings.Repeat("c", 64)}}, "completion_targets": []string{"recurse"}}
			}
			compositionGraph(d)["body"] = map[string]any{"nodes": []any{map[string]any{"id": "invoke", "kind": "subflow", "depends_on": []string{}, "resource": previous, "resource_digest": strings.Repeat("c", 64)}}, "completion_targets": []string{"invoke"}}
			if err := ValidateComposition(repositoryRoot(t), compositionFile(t, d)); (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v error=%v", tc.invalid, err)
			}
		})
	}
}

func TestCompositionDefensiveLoading(t *testing.T) {
	t.Parallel()
	valid := compositionFile(t, compositionDocument(t))
	data, err := os.ReadFile(valid)
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{
		"invalid UTF-8":     bytes.Replace(data, []byte("Initial proposal"), []byte{'x', 0xff}, 1),
		"duplicate key":     append([]byte(`{"schema_version":2,`), data[1:]...),
		"trailing document": append(append([]byte{}, data...), []byte(` {}`)...),
		"oversized":         []byte(strings.Repeat(" ", (1<<20)+1)),
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid.json")
			if err := os.WriteFile(path, content, 0600); err != nil {
				t.Fatal(err)
			}
			if err := ValidateComposition(repositoryRoot(t), path); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
	link := filepath.Join(t.TempDir(), "linked.json")
	if err := os.Symlink(valid, link); err != nil {
		t.Fatal(err)
	}
	if err := ValidateComposition(repositoryRoot(t), link); err == nil {
		t.Fatal("followed symlink")
	}
}

func TestCompositionBoundsCanonicalRepresentation(t *testing.T) {
	t.Parallel()
	d := compositionDocument(t)
	for _, field := range []string{"constraints", "uncertainties", "completion_criteria"} {
		values := []string{}
		for i := 0; i < 64; i++ {
			values = append(values, strings.Repeat("<", 4000)+string(rune('a'+i)))
		}
		compositionMap(d["assessment"])[field] = values
	}
	var raw bytes.Buffer
	encoder := json.NewEncoder(&raw)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(d); err != nil {
		t.Fatal(err)
	}
	if raw.Len() > 1<<20 {
		t.Fatal("fixture is not within the wire limit")
	}
	path := filepath.Join(t.TempDir(), "expanded.json")
	if err := os.WriteFile(path, raw.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateComposition(repositoryRoot(t), path); err == nil {
		t.Fatal("canonical JSON exceeds adopted representation bound")
	}
}
