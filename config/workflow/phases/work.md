---
name: work
description: Conduct provider-neutral work through the smallest useful discovery, decision, execution, verification, and review phases.
version: 0.7.0
---

# /work - Provider-Neutral Work Conductor

## Adopted Graph Control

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

Coordinate the current task without assuming a specific agent provider.

Input:

`$ARGUMENTS`

## Assess and propose the workflow

For new described work, assess the desired outcome, constraints, evidence,
uncertainties, dependencies/capabilities, completion criteria and requested human
involvement. Infer routine details from available context; ask only for material
missing choices. Select existing phases, skills and pinned subflows instead of
assuming every task needs the same sequence. Explain selected/omitted stages.

Try the verified Tatami handoff or selected owner connection first. Resume the
matching task; register new work through normal Tatami task registration. Ask
for task selection when identity is ambiguous. Keep the coordinator and actual
named worker sessions under that same task with parent/child lineage. A title,
branch or directory alone does not prove ownership. Missing capability permits
assessment/proposal only, with explicit setup guidance and no claimed adoption.

Show the proposed graph and its control policy before execution. Include human
checkpoints and document delivery, conditional paths, parallel joins, nested
subflows, useful repeat paths, termination/budgets and the named next action.
Use a short inline graph for small work; no extra document is required just to
show a graph. Supervised adoption uses the selected exact human decision;
autonomous adoption uses an already accepted finite delegated envelope. Read
`composition-control` before composing/adapting a verified run. Do not invent an
in-run human stop for an autonomous policy or treat proposal validation as a
registered/adopted run. Tatami owns effect enforcement and recovery. The AI
coordinator owns workflow composition and continuation; a Go scheduler does not
choose which skills to invoke.

## Execute the selected workflow

Apply `composition-control`'s coordinator-led procedure for each action. Read the
saved continuation and verified prerequisites, choose a useful ready phase, and
invoke its skill or request its named same-task worker through supported owner
operations. Keep branch decisions, selected parallel members and join results
explicit. Save the evidence and next named action before advancing or yielding.
Use the existing task summary and owner records; do not create another runtime
task store or a fixed phase queue.

Adapt only the remaining work when findings change. Retain valid original
evidence and the current authority/allowance; changed topology grants no new
effects or budget. Repeat an affected check only with its saved failure/change,
corrective action and convergence condition. Stop unchanged failure as
`blocked_no_progress`. Follow the selected human or autonomous run contract;
completed review does not select another review or restart planning.

Report which guarantees are coordinator-checked and which the actual owner
enforces. Missing effect authority, required machine topology enforcement,
eligibility or spend assurance blocks affected execution. A read-only native
job primitive cannot establish a qualified factory or metered agent route.

## Standalone compatibility behavior

1. Discover the active task from explicit arguments, the current conversation,
   ticket, branch, worktree, repository, PR, or user-supplied artifact.
2. Infer completed and pending work from evidence available in the current
   session and the selected task's `progress.md`. Reuse the standard-work
   summary instead of creating additional bookkeeping. Saved context is not
   approval; revalidate referenced decisions and current repository evidence.
3. Report the current phase, status, blockers, approvals, and next action.
4. Validate that required artifacts for the next phase exist.
5. Recommend exactly one next phase. Treat research, the conditional direction
   gate, expanded proof, handoff, and PR preparation as conditional work
   selected by evidence, risk, executor continuity, and publication intent.
   Direction and plan AI review are selected only by the human at the explicit
   review-choice checkpoint, never by inferred risk.
   After analysis and any research, recommend `/work-collaborate` until explicit
   human continuation is recorded for the current evidence. Direction and plan
   presentation also include collaboration; grill and human-draft are its modes.
6. Require an architectural direction and explicit direction decision
   before the detailed implementation plan for cross-system, cross-owner,
   trust-boundary, public-contract, persistent-data, migration, rollout,
   costly-to-reverse, or materially ambiguous work, or when the human requests
   it. Record an evidence-backed skip for a small, local, reversible task.
7. After direction and plan artifacts are produced, require an explicit choice
   to run AI review now, skip AI review, or review later. Do not automatically
   invoke plan review. Before implementation, require the exact plan revision to
   be presented for human attention, record the explicit decision against its
   content hash, and pass the implementation-readiness gate.
8. After verification and independent implementation review pass, require
   `/work-human-review implementation-approval` and a durable `approved`
   decision for the exact implementation snapshot before `/work-pr`,
   publication, or completion.
9. Ask before implementation, permission escalation, commit, push, PR, or a
   destructive operation when approval is not already recorded.
10. Dispatch through the configured runner policy or honor an explicit runner.
11. Report the phase result and next action to the coordinating session.

Do not silently run or skip optional AI direction or plan review. Do not
silently skip required readiness, acceptance evidence, approval, implementation
verification, or implementation review gates. Do not manufacture separate
artifacts when the approved plan already contains sufficient evidence, and do
not require a handoff when the same agent continues in the same session.

Follow `/work-run`'s agreed implementation review cadence. Do not add intermediate
review cycles without agreement. When cadence is absent, recommend one final
review and ask before launching implementation review workers. Surface any
conflicting mandatory repository gate with its exact instruction before the
affected review or commit; do not silently waive it or choose new boundaries.

The decision sequence is analysis and collaboration, optional research and
collaboration with an optional human draft, conditional direction and
collaboration, explicit optional-review choice and direction decision, detailed
implementation plan and collaboration, explicit optional-review choice and
plan decision, then execution.

## Output

- Task
- Current phase and status
- What happened most recently
- Blocking issues
- Recommended next phase
- Approval required
- Selected runner and reason

Maisternia may configure this command and its routing policy, but it is not the
runtime task store or phase controller.
