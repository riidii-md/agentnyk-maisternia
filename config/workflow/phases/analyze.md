---
name: work-analyze
description: Define the accepted task, constraints, risks, unknowns, and acceptance criteria before solution work begins.
version: 0.3.0
---

# /work-analyze - Define the Task

## Adopted Graph Control

For Factory, apply the preparation obligations in `composition-control`.
Map every source finding to the work it motivates or justify its exclusion.
Record dependencies, promised outcomes, allowed effects and complexity per
unit. Explain where units share a source and where they need separate proof.
Evaluate the current task as a possible brief. Record its exact source,
scope, constraints, success criteria, gaps and complexity rationale before
discovery. Preserve evidence for reuse and any justified skip.

In a verified Tatami run or an approved native Factory DAG, read the installed
`composition-control` contract first. Consume the approved graph, current/next
node and accepted checkpoint/delivery/repeat policy. Those controls govern this
invocation instead of the standalone choreography below. Return phase results
to the coordinator; do not reopen optional review menus or desk checkpoints.
Missing source/authority/capability blocks affected execution. Ordinary tool
guards and mandatory repository requirements remain in force.

When this invocation authors or revises document prose, read the installed
`readable-output` skill's `references/document-wording.md` and apply it before finalization.
Before requesting a human response to an actual document, use that skill's
**Document-bound human checkpoints** contract. Ordinary clarification does not
require a document, structural adaptation, or publication.

Routing gate (lazy): load `work-routing` only when `$ARGUMENTS` has a plausible explicit route, an active session route exists, or the exact `.maisternia/work-routing.json` or `${XDG_CONFIG_HOME:-~/.config}/maisternia/work-routing.json` exists. Otherwise continue locally without loading it. After loading, continue only with its cleaned task.

Turn gathered facts into a clear bug, feature, refactor, investigation, or
operations definition.

Input:

`$ARGUMENTS`

Separate facts, assumptions, inferences, and unknowns. Define observed and
expected behavior for bugs. Define user goal, desired behavior, constraints,
scope exclusions, and draft acceptance criteria for features.

Do not edit files or choose a solution prematurely.

Classify whether a separate architectural direction is required. Require it
for cross-system or cross-owner changes, public contracts, persistent data,
security or trust boundaries, migrations, compatibility or rollout changes,
costly-to-reverse choices, materially different designs, or an explicit human
request. For a small, local, reversible task with one evident approach, record
why the direction gate is not required. Unknown impact calls for more scout or
research, never an assumed skip.

Return:

- Concise task statement
- Evidence summary
- Scope and exclusions
- Acceptance criteria draft
- Constraints and risks
- Questions needing user decisions
- Direction-gate result: required, not required, or unknown, with evidence
- Recommended next phase

In guided standard work or idea shaping, return these findings to the coordinator
for `/work-collaborate analyze` before research, direction, or planning. This
checkpoint applies even when no human fact is missing. The coordinator writes
and presents the discovery brief; this phase remains read-only.
