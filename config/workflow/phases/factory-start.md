---
name: work-factory-start
description: Run an approved Factory DAG through Tatami or the current harness with user-selected stops.
version: 0.6.0
---

# /work-factory-start

Input: `$ARGUMENTS`

Prepare the DAG immediately using existing access. The invocation authorizes
preparation. Show the proposal in chat without requesting display access.
Require approval before dispatch of the proposed work.

Before adoption, compare the graph's work declaration with the user's
request. Explain which findings belong together, alternatives, dependencies,
shared outputs and the evidence that finishes each unit. Resolve material
ambiguity with the user if available evidence cannot settle it. Distinguish
current work from deferred detail. Keep only the selected approval stops.

Compare one coherent delivery with a split. For a simple feature, keep
distinct goals as acceptance criteria in one workflow. Split difficult work
when smaller steps reduce complexity, clarify dependencies, isolate risk or
allow separate implementation, verification or acceptance. Preserve requested
incremental delivery and review depth. Explain any split where all activities
and exits coincide. Keep shared preparation when useful.

When this invocation authors or revises document prose, read the installed
`readable-output` skill's `references/document-wording.md` before finalization.
A selected checkpoint on an actual document uses its Document-bound human checkpoints
contract. This instruction adds no checkpoint or desk delivery to the graph.
Ordinary clarification does not require a document or publication.

Routing gate (lazy): load `work-routing` only for a plausible explicit route in
`$ARGUMENTS`, an active session route, or the exact `.maisternia/work-routing.json`
or `${XDG_CONFIG_HOME:-~/.config}/maisternia/work-routing.json`. Otherwise keep
routing local. Respect explicit routing, eligibility and spend requirements.

Read the installed `factory-control` and `composition-control` contracts.
For new work check Tatami first, then propose the current harness's native
subagents if Tatami is unavailable and the task permits it. Stay read-only
if neither route qualifies. Show the DAG, selected executor, scope and limits
for approval before dispatch. On approval execute through that route. Resume
an existing run on its approved executor with its original stops.

Check display support separately. With a valid launching handoff and existing
access, try the supported task preview even if Tatami cannot execute this
topology. If saving would prompt or fails, defer display sync and continue
in chat. Follow factory-control for display-only receipts, progress and safe retries.

Keep the initial DAG and approval in chat. Show the permission profile,
worker access and any automatic repair batches before dispatch. Include each worker's skills and
commands, the two session close choices and the improvement destination.
For code changes include `work-human-review factory-report` after verification
and before the closing brief, even with no human stops. Use the agreed
decision mode instead when a change decision is required. Show this delivery
and the verification commands in the proposal. Pass the permission plan to
every worker and group related checks.
Qualify receipt transport and producer fields before approval. Carry the
accepted checkpoints, completion and publication scope and close choices
through every handoff. Follow factory-control for passive Desk reports, Tatami preview
and recovery. Apply the saved retrospective and cleanup choices once when
the session ends. A checkpoint or worker exit does not end the session.

Use factory entry `new_work`. Preserve the user's outcome, constraints and chosen
completion target. Follow `factory-control` for preparation and readiness checks
even with no human stops or native hook support.
Compose from discovered and pinned resources, reuse
valid evidence, and follow the adopted current/next transition. Do not restart
the standalone delivery pipeline or reopen optional review/desk checkpoints.
Report the current node, actual result, blockers and next named action.

The coordinator invokes skills and chooses each transition. Use the selected
executor for effects and evidence. State which ordering guarantees
the route enforces. Do not start another planning or review cycle after a
completed phase without its selected repeat cause and remaining allowance.
