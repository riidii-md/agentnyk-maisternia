package app

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"slices"
	"strings"

	"github.com/riidii-md/agentnyk-maisternia/internal/workflow"
)

const workflowUsage = `Usage:
  maisternia workflow check-readiness [--repo <dir>] <factory.json> <request.json>
  maisternia workflow validate-composition [--repo <dir>] <graph.json>
  maisternia workflow validate-delivery <frozen.json> <report.md> [evidence.json]
  maisternia workflow validate-factory [--repo <dir>] <factory.json>
  maisternia workflow preview-factory [--repo <dir>] [--retrospective run|ask|skip]
      [--cleanup run|ask|skip] [--improvement-target <tracker-id>] <factory.json>
  maisternia workflow validate-factory-policy [--repo <dir>] <policy.json>
  maisternia workflow catalog [--repo <dir>]
  maisternia workflow factory-policy [--repo <dir>]
  maisternia workflow provider-eligibility-policy [--repo <dir>]
  maisternia workflow validate-provider-eligibility-policy [--repo <dir>] <policy.json>

Validate a bounded composed-workflow proposal or report delivery offline.
Validation grants no execution authority and does not adopt or run the graph.
`

func runWorkflowCommand(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, workflowUsage)
		return 2
	}
	if isHelp(args[0]) {
		fmt.Fprint(stdout, workflowUsage)
		return 0
	}
	if args[0] == "check-readiness" {
		return runReadiness(args[1:], stdout, stderr)
	}
	if args[0] == "validate-delivery" {
		if len(args) != 3 && len(args) != 4 {
			fmt.Fprint(stderr, workflowUsage)
			return 2
		}
		var evidence string
		if len(args) == 4 {
			evidence = args[3]
			if evidence == "" {
				fmt.Fprint(stderr, workflowUsage)
				return 2
			}
		}
		result, err := workflow.ValidateDelivery(args[1], args[2], evidence)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		if err := json.NewEncoder(stdout).Encode(result); err != nil {
			fmt.Fprintln(stderr, "error: write delivery result")
			return 1
		}
		return 0
	}
	if args[0] == "catalog" || args[0] == "factory-policy" || args[0] == "provider-eligibility-policy" {
		options, positional, code := parseWorkflowOptions("workflow "+args[0], args[1:], true, false, stderr)
		if code != 0 {
			return code
		}
		if len(positional) != 0 {
			fmt.Fprintf(stderr, "error: %s accepts no positional arguments\n", args[0])
			return 2
		}
		var value any
		var err error
		if args[0] == "catalog" {
			value, err = workflow.LoadCompositionCatalog(options.repo)
		} else if args[0] == "provider-eligibility-policy" {
			var policy workflow.ProviderEligibilityPolicy
			policy, err = workflow.LoadProviderEligibilityPolicy(options.repo)
			value = struct {
				Policy workflow.ProviderEligibilityPolicy `json:"policy"`
				Digest string                             `json:"digest"`
			}{policy, policy.Digest}
		} else {
			var policy workflow.FactoryPolicy
			policy, err = workflow.LoadFactoryPolicy(options.repo)
			value = struct {
				Policy workflow.FactoryPolicy `json:"policy"`
				Digest string                 `json:"digest"`
			}{policy, policy.Digest}
		}
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(value); err != nil {
			fmt.Fprintln(stderr, "error: write composition catalog")
			return 1
		}
		return 0
	}
	validate := workflow.ValidateComposition
	name, noun := "composition", "graph"
	var factory workflow.FactoryProposal
	switch args[0] {
	case "validate-composition":
	case "validate-factory", "preview-factory":
		name, noun = "factory", "factory"
		validate = func(root, path string) error {
			var err error
			factory, err = workflow.LoadFactory(root, path)
			return err
		}
	case "validate-factory-policy":
		validate, name, noun = workflow.ValidateFactoryPolicy, "factory policy", "policy"
	case "validate-provider-eligibility-policy":
		validate, name, noun = workflow.ValidateProviderEligibilityPolicy, "provider eligibility policy", "policy"
	default:
		fmt.Fprint(stderr, workflowUsage)
		return 2
	}
	options, positional, code := parseWorkflowOptions("workflow "+args[0], args[1:], true, false, stderr)
	if code != 0 {
		return code
	}
	if len(positional) != 1 {
		fmt.Fprintf(stderr, "error: %s requires exactly one %s JSON path\n", args[0], noun)
		return 2
	}
	if err := validate(options.repo, positional[0]); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if args[0] == "preview-factory" {
		policy, err := workflow.LoadFactoryPolicy(options.repo)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if factory.Factory.PolicyRef.Digest != policy.Digest {
			fmt.Fprintln(stderr, "error: factory policy digest differs from the managed policy. Recompose against workflow factory-policy.")
			return 1
		}
		catalog, err := workflow.LoadCompositionCatalog(options.repo)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if err := workflow.CheckFactoryWork(factory, policy, catalog); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		closePlan := fmt.Sprintf("Session close · retrospective=%s · cleanup=%s", options.retrospective, options.cleanup)
		if options.improvementTarget != "" {
			closePlan += " · improvement tasks in " + options.improvementTarget
		} else if options.retrospective != "skip" {
			closePlan += " · draft findings only"
		}
		if _, err := fmt.Fprintln(stdout, factoryPreview(factory, catalog)+closePlan); err != nil {
			fmt.Fprintln(stderr, "error: write factory preview")
			return 1
		}
		return 0
	}
	fmt.Fprintf(stdout, "%s proposal valid (schema and graph integrity; no execution authority)\n", name)
	if factory.FactoryDigest != "" {
		fmt.Fprintf(stdout, "factory binding digest: %s\n", factory.FactoryDigest)
	}
	return 0
}

func previewList(ids []string) string {
	if len(ids) == 0 {
		return "none"
	}
	return strings.Join(ids, ", ")
}

// Visit shared definitions once. A fork permits independent scheduling.
// Only an explicit concurrency requirement rules out a serial executor.
func routeRequirements(c workflow.Composition) []string {
	required := map[string]bool{"scoped evidence v2": true}
	add := func(names []string) {
		for _, name := range names {
			required[name] = true
		}
	}
	add(c.Assessment.RequiredCapabilities)
	for _, unit := range c.Graph.Work.Units {
		add(unit.Effects)
	}
	resources := map[string]workflow.ResourceContract{}
	for _, r := range c.Resources {
		resources[r.ID] = r
	}
	var visit func(workflow.GraphBody)
	visit = func(body workflow.GraphBody) {
		for _, n := range body.Nodes {
			required[n.Kind] = true
			if n.Execution != nil {
				required[n.Execution.Kind] = true
			}
			if n.Loop != nil {
				visit(n.Loop.Body)
			}
			if r, ok := resources[n.Resource]; ok {
				delete(resources, n.Resource)
				add(r.Capabilities)
				add(r.Effects)
				if r.Body != nil {
					visit(*r.Body)
				}
			}
		}
	}
	visit(c.Graph.Body)
	return slices.Sorted(maps.Keys(required))
}

// Shared preparation alone says nothing about delivery boundaries. Offer
// advice only when all current units travel together through the whole DAG.
func sharedWorkflow(w *workflow.WorkDeclaration) bool {
	current := map[string]bool{}
	var first workflow.WorkUnit
	sameSet := func(a, b []string) bool {
		return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
	}
	for _, u := range w.Units {
		if u.Detail != "current" {
			continue
		}
		if len(current) == 0 {
			first = u
		}
		if len(u.DependsOn) != 0 || !sameSet(first.Exits, u.Exits) || !sameSet(first.Effects, u.Effects) {
			return false
		}
		current[u.ID] = true
	}
	if len(current) < 2 || len(w.Activities) == 0 {
		return false
	}
	all := func(ids []string) bool {
		return len(ids) == len(current) && !slices.ContainsFunc(ids, func(id string) bool { return !current[id] })
	}
	for _, a := range w.Activities {
		if !all(a.Units) {
			return false
		}
	}
	for _, d := range w.Decisions {
		if !all(d.Units) {
			return false
		}
	}
	return true
}

func previewWork(out *strings.Builder, c workflow.Composition) {
	w := c.Graph.Work
	if w == nil {
		return
	}
	fmt.Fprintf(out, "Route requirements (unverified) · %s\n", previewList(routeRequirements(c)))
	fmt.Fprintf(out, "Proposed work · units %d · findings %s\n", len(w.Units), previewList(w.Findings))
	if sharedWorkflow(w) {
		fmt.Fprintln(out, "Shared workflow · All current units share every activity and exit. Explain what the split simplifies or use one delivery with separate acceptance criteria.")
	}
	for _, criterion := range c.Assessment.CompletionCriteria {
		fmt.Fprintf(out, "  Completion criterion · %q\n", criterion)
	}
	for _, id := range slices.Sorted(maps.Keys(w.Exclusions)) {
		fmt.Fprintf(out, "  Exclude %s · %q\n", id, w.Exclusions[id])
	}
	for _, u := range w.Units {
		fmt.Fprintf(out, "  %s (%s) · %q · findings %s · depends on %s · exits %s · effects %s\n",
			u.ID, u.Detail, u.Scope, previewList(u.Findings), previewList(u.DependsOn), previewList(u.Exits), previewList(u.Effects))
	}
	address := func(path []string, node string) string {
		return strings.Join(slices.Concat(path, []string{node}), "/")
	}
	for _, a := range w.Activities {
		fmt.Fprintf(out, "  %s · %s for %s · inputs %s · exits %s\n", address(a.Path, a.Node), a.Role, previewList(a.Units), previewList(a.Inputs), previewList(a.Exits))
	}
	for _, d := range w.Decisions {
		fmt.Fprintf(out, "  Decision %s for %s · outputs %s\n", address(d.Path, d.Node), previewList(d.Units), previewList(d.Outputs))
	}
	fmt.Fprintln(out)
}

func factoryPreview(p workflow.FactoryProposal, catalog workflow.CompositionCatalog) string {
	c, f := p.Composition, p.Factory
	var out strings.Builder
	list := previewList
	fmt.Fprintf(&out, "Approval required · %s · revision %d\n%q\n", f.Entry, c.Graph.Revision, c.Assessment.Outcome)
	profile := f.PermissionProfile
	if profile == "" {
		profile = "supervised"
		if f.Backend.Kind != "plain" {
			profile = "isolated"
		}
	}
	fmt.Fprintf(&out, "Permissions · %s\n", profile)
	switch profile {
	case "local":
		fmt.Fprintln(&out, "Use the private run directory and writable caches. Qualify receipt transport before launch. Host permissions still apply.")
	case "isolated":
		if _, err := exec.LookPath(f.Backend.Kind); err != nil {
			fmt.Fprintf(&out, "%s unavailable on this host · verify the selected isolated runtime before dispatch · no host fallback\n", f.Backend.Kind)
		} else {
			fmt.Fprintln(&out, "Confirm the isolated runtime, workspace and mounts before dispatch · no host fallback")
		}
	case "supervised":
		fmt.Fprintln(&out, "Use the existing permission prompts and state directory.")
	}
	if f.Executor == "native" && f.WorkerMode == "session" {
		fmt.Fprintln(&out, "Executor: named Tatami sessions · same coordinator, workspace and provider · detached tmux")
	} else if f.Executor == "native" {
		fmt.Fprintln(&out, "Executor: current harness · native subagents · no Tatami recovery or enforced spend cap")
	} else {
		fmt.Fprintln(&out, "Executor: Tatami · requires composed-execution-v1 and factory-v1")
	}
	fmt.Fprintf(&out, "Workspace: %s %s/%s   Publication: %s   Stops: %s\n", f.Backend.Kind, f.Backend.Workspace.OS, f.Backend.Workspace.CPU, f.Publication.Kind, list(c.ControlPolicy.HumanCheckpoints))
	if path := f.RepairPath; path != nil {
		prior := path.Review
		for _, b := range path.Batches {
			fmt.Fprintf(&out, "Only on findings · %s → %s → %s · skip remaining repairs on pass\n", prior, b.Repair, b.Recheck)
			prior = b.Recheck
		}
	}
	if pr := f.PullRequest; pr != nil {
		fmt.Fprintf(&out, "PR: %q at %s\n", pr.Reference, pr.ExpectedHead)
	}
	fmt.Fprintf(&out, "Limits: %d activations, %d graph revisions, %d repair iterations\n\n", c.Graph.Limits.MaxActivations, c.Graph.Limits.MaxGraphRevisions, f.MaxRepairIterations)
	previewWork(&out, c)
	var body func(workflow.GraphBody, string)
	body = func(b workflow.GraphBody, indent string) {
		// The proposal is already acyclic. Display prerequisites first without
		// changing the source order bound by the graph digest.
		pending := make(map[string]workflow.GraphNode, len(b.Nodes))
		for _, n := range b.Nodes {
			pending[n.ID] = n
		}
		var show func(string)
		show = func(id string) {
			n, ok := pending[id]
			if !ok {
				return
			}
			delete(pending, id)
			for _, dep := range n.DependsOn {
				show(dep)
			}
			fmt.Fprint(&out, indent)
			if len(n.DependsOn) != 0 {
				fmt.Fprintf(&out, "%s -> ", list(n.DependsOn))
			}
			fmt.Fprintf(&out, "%s  ", n.ID)
			switch {
			case n.Execution != nil:
				fmt.Fprintf(&out, "%s %q [%s]\n", n.Execution.Kind, n.Execution.Name, n.Resource)
			case n.Loop != nil:
				fmt.Fprintf(&out, "loop up to %d times, %ds deadline\n", n.Loop.MaxIterations, n.Loop.DeadlineSeconds)
				body(n.Loop.Body, indent+"    ")
			case n.Branch != nil:
				fmt.Fprintf(&out, "branch on %s\n", n.Branch.Source)
				for _, route := range n.Branch.Cases {
					fmt.Fprintf(&out, "%s    %s -> %s\n", indent, list(route.Outcomes), list(route.Targets))
				}
			case n.Fork != nil:
				fmt.Fprintf(&out, "parallel %s -> %s\n", list(n.Fork.Targets), n.Fork.Join)
			case n.Join != nil:
				fmt.Fprintf(&out, "join %s (%s)\n", n.Join.Split, n.Join.Policy)
			case n.Kind == "checkpoint":
				fmt.Fprintf(&out, "stop for approval [%s]\n", n.Checkpoint)
			default:
				fmt.Fprintf(&out, "subflow [%s]\n", n.Resource)
			}
		}
		for _, n := range b.Nodes {
			show(n.ID)
		}
		fmt.Fprintf(&out, "%sFinish: %s\n", indent, list(b.CompletionTargets))
	}
	body(c.Graph.Body, "")
	// Print shared definitions once, even when several nodes invoke them.
	fmt.Fprintln(&out, "\nSkills and commands (pinned resources)")
	for _, r := range c.Resources {
		source := ""
		for _, entry := range catalog.Resources {
			if entry.Contract.ID == r.ID && entry.Contract.Digest == r.Digest {
				source = " → " + entry.SourceResource
				break
			}
		}
		fmt.Fprintf(&out, "\n%s%s (%s, %s)  effects: %s  checks: %s\n", r.ID, source, r.Kind, r.Role, list(r.Effects), list(r.Acceptance))
		if r.Body != nil {
			body(*r.Body, "    ")
		}
	}
	fmt.Fprintf(&out, "\nGraph:   %s\nBinding: %s\n", c.GraphDigest, p.FactoryDigest)
	fmt.Fprintln(&out, "Offline preview only. Runtime support and permissions are unverified. No work started.")
	return out.String()
}

// Both entry points take explicit bounded files. Neither interprets shell
// text, reads ambient provider events or executes the graph.
func runReadiness(args []string, stdout, stderr io.Writer) int {
	options, paths, code := parseWorkflowOptions("check-readiness", args, true, false, stderr)
	if code != 0 {
		return code
	}
	if len(paths) != 2 {
		fmt.Fprintln(stderr, "usage: check-readiness [--repo <dir>] <factory.json> <request.json>")
		return 2
	}
	result, err := workflow.CheckReadiness(options.repo, paths[0], paths[1])
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		result = workflow.ReadinessResult{SchemaVersion: 1, Gaps: []workflow.ReadinessGap{{
			Role: "input", Status: "unknown", Cause: "invalid or unavailable input", Next: "Validate the proposal, catalog and bounded readiness request",
		}}}
	}
	if err := json.NewEncoder(stdout).Encode(result); err != nil {
		fmt.Fprintln(stderr, "error: write readiness result")
		return 1
	}
	if !result.Ready {
		return 1
	}
	return 0
}
