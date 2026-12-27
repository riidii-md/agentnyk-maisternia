---
name: work-retrospective
description: Run the controlled post-task profile, audit, and harness-improvement workflow and produce a human review package.
version: 0.2.0
---

# /work-retrospective - Post-Run Improvement Workflow

When this invocation authors or revises document prose, read the installed
`readable-output` skill's `references/document-wording.md` and apply it before finalization.
Before requesting a human response to an actual document, use that skill's
**Document-bound human checkpoints** contract. Ordinary clarification does not
require a document, structural adaptation, or publication.

Routing gate (lazy): load `work-routing` only when `$ARGUMENTS` has a plausible explicit route, an active session route exists, or the exact `.maisternia/work-routing.json` or `${XDG_CONFIG_HOME:-~/.config}/maisternia/work-routing.json` exists. Otherwise continue locally without loading it. After loading, continue only with its cleaned task.

Run a controlled retrospective after a completed task. `maisternia` configures
this workflow; the current Codex, Claude, Antigravity, or Hermes harness executes
it.

Input:

`$ARGUMENTS`

## Workflow

For Factory close, follow `factory-control`. Read the saved decision and
receipts first. On skip return without analysis or another question. On run
reuse completed steps. Pass the accepted close scope to every nested skill.
Return proposals and evidence to the coordinator without applying changes
or requesting an unselected decision. Report genuine blockers separately.

1. Create a run ID, `.agent-runs/retrospectives/<run-id>/`, and a `record.json`
   that conforms to the installed retrospective record schema.
2. Run the `/work-profile` procedure against the active harness configuration.
3. Run `/work-session-analysis` against the explicitly selected completed run;
   use `/work-audit` for its correctness, trajectory, process/safety, and cost
   evidence contract.
4. Compare the result with earlier accepted and dismissed findings when they
   are available.
5. Run the `/work-improve` procedure only for evidence-backed repeated patterns
   or a high-severity escaped defect. For Factory close,
   pass proposal-only mode to `/work-improve`.
6. Produce one review index linking the profile, audit, evidence, and any
   proposal.
7. Use the installed `session-retrospective` skill's
   `Centralize Completed Packages` procedure to refresh the curated central
   package and report its path and record status.
8. Standalone only — stop at the human decision gate.

The four report lanes remain separate:

```text
CORRECTNESS
OBSERVABLE-TRAJECTORY EFFICIENCY
PROCESS AND SAFETY
COST
```

## Boundaries

- Do not crawl unrelated provider session history.
- Do not expose secrets or private transcript content to an unapproved model.
- Do not infer precise token or monetary cost from text length.
- Do not claim access to hidden reasoning.
- Do not turn model agreement into ground truth.
- Do not automatically edit durable prompts, skills, MCP configuration, hooks,
  settings, provider routing, or global instructions.
- Do not run an endless self-review loop.

Complete Factory close by returning the readable package to the coordinator.
For standalone work also identify the next human decision. Configuration
installation is a separate approved action.
