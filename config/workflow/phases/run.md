---
name: work-run
description: Execute an approved implementation contract in small verified steps and report only genuinely completed outcomes.
version: 0.6.0
---

# /work-run - Execute the Approved Plan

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

Implement an approved handoff in small, restartable steps.

Input:

`$ARGUMENTS`

## Honor Implementation Review Cadence

Generic continuation and status questions do not authorize review. In particular,
"continue" does not select AI review at a pending review-choice checkpoint, and
"why are we stuck reviewing?" requests a status explanation, not another review.
Bind every review to its user-selected target and next action. The default limit
is one repair batch and one focused recheck when repair is authorized. On closure
or a residual blocker, report the result. Follow `/work-review`'s exit contract
and return control to the human when the next action needs a new choice.

Read the agreed cadence from the plan and current conversation. Do not turn task
checks, wave barriers, or planned commits into automatic multi-lens reviews.
Run focused tests as work progresses; run implementation review at the agreed
boundaries. A final-only choice means review the complete integrated change
after implementation. Preserve repository-required gate order, including review
before verification when required, and finish review before any action that requires it.

If cadence is missing, recommend one final review and ask before launching review
workers. Continue authorized implementation and focused checks that do not depend
on the answer. Do not reopen an existing choice or rewrite an approved plan merely
because this template changed. Honor later explicit choices for future reviews;
ask separately whether to finish or stop a review already running.

Surface mandatory repository gates with the exact instruction and explain any
conflict before the affected review or commit. Do not reinterpret a per-commit
rule as a per-wave rule. One review may cover several later commits only when
the rule permits it and the reviewed evidence covers their actual contents.
Do not claim a final-only cadence satisfies a requirement for a fresh review of
each commit. Defer optional commits when needed to honor an agreed final review.
Do not create checkpoint commits merely to trigger review or bypass required
checks. Commit authority remains separate.

## Execute Each Task

For local and delegated work, identify the first usable result within the
approved milestone. For implementation, establish an early runnable vertical
slice through the normal entry point. Name the expected effect and how to
inspect it. For non-code tasks, use the requested answer or artifact and its
evidence. Keep the full acceptance criteria in force.

For each pass:

1. Check the approved plan or handoff and saved progress against the latest
   user direction and observed result. Within approved dependencies, choose
   the smallest step that advances that result or removes a demonstrated
   obstacle. When asked to finish or follow an already approved simpler
   direction, keep valid work and redirect the next action to the missing
   step now. Defer optional expansion.
2. Reconfirm the task against current code and repository rules.
3. Follow the approved test disposition and repository-required order, including
   tests before implementation when required. Reuse evidence or make no test
   changes when the approved rationale supports it; do not create tests by default.
4. Reuse existing capabilities. Introduce an abstraction only for a current
   requirement you can name. Implement only that task and its approved tests.
5. Run the task criteria and smallest relevant checks.
6. Report result, files, checks, attempt count, and next action to the
   coordinating session.
7. Repeat.

Update the affected documents as part of each approved implementation task.
Keep proposed behavior separate from implemented behavior and preserve useful
historical decisions. If a document conflict requires a new product or material
design decision, return to the existing decision path before changing it.

Maintain the plan's selected `progress.md` after each completed implementation
step and before pausing or a notified context compaction. Read the installed
`readable-output` skill's `references/task-context.md`. Record actual results,
current verification evidence, blockers, and the next action. The summary cannot
change the approved plan. Revalidate saved state against the repository and referenced decisions
before resuming in a new session. In guided work the coordinator owns writes;
standalone execution uses the coordinator named by the approved plan.

## Check delivery during execution

At step boundaries, on resume and before expanding scope, compare the actual
integration path with the last observation in `progress.md`. Run or inspect
the relevant part when safe and authorized. A prerequisite advances when
evidence shows which failure it removes or which required uncertainty it
resolves. Helper tests, worker activity and status updates alone do not
reset the gap.

For sustained delegation, give the first assignment that path or one such
prerequisite. Preserve a single worker when selected. Set the inspection
deadline at dispatch. Inspect at handback, before dispatching again, and
within the agreed time cap (default 30 minutes, sooner if the budget expires).
If the harness cannot bound or interrupt a sustained worker, use shorter
assignments with handbacks. The coordinator directly checks the path and records the
command or interaction, snapshot, observed result, remaining gap and limits.

At the first unchanged acceptance gap, name the missing step and act on it
locally or redirect the existing worker to it. After two consecutive
checkpoints with the same gap and no demonstrated prerequisite progress,
or when a budget is exceeded, pause further expansion. Change the approach
within scope or integrate what is safe.
Report the concrete observation and next bounded step. Continue when the
observable path or a named prerequisite advances within budget and scope.
Use the existing change gate only for material changes. Save this evidence and
remaining limits in the coordinator's progress summary before resuming work.

If capability, account access or authorization blocks the path, report the
observed limitation and exact missing prerequisite immediately. State what
would unblock the next action. Do not switch accounts, bypass safeguards or
build speculative infrastructure. Continue independent authorized work.

### User-directed ordinary Tatami child

Use this path only for an explicitly selected, authorized native task session
outside managed execution. It runs as the same OS user, without a factory spend
cap or isolation guarantee. Never use it as a factory fallback. Keep the
existing routing, disclosure and write permissions. A saved context alone
does not authorize delegation.

1. Check the selected Tatami executable's help for `actions choices` and
   `--detach` before opening a store. Never point a development build at a
   live Home. Use the handoff's exact executable, store and owner registry.
   Resolve the launching action with `work actions show --id` and its run
   with `work runs show --id`. Verify Home, task, owner and lineage. Reconcile
   any existing child before starting another.
2. Use `work actions choices --context` for the prepared child workspace.
   Verify its base and approved scope. Require a separate linked worktree for
   Git writes. Preserve the outcome, allowed files, checks, result location
   and stop conditions with `work roles preserve-instructions`. Use fresh task
   revision and Home generation plus a stable operation ID for each mutation.
3. Prepare one `start-agent` with `work actions prepare`. Bind the selected
   profile, harness, version, namespace, route, location, context and revision,
   task, `Runtime: tmux`, meaningful `SessionName`, launching run as `ParentRun`
   and preserved `Instructions` ID. Set `Writer` only for approved writes.
   Save the returned action and run IDs and a stable dispatch ID before
   `work actions dispatch --id <action> --dispatch <dispatch> --detach`.
   On an uncertain reply, inspect and use `work actions recover` with those
   same IDs. Do not issue a replacement launch.
4. Report the child name, run ID, task Sessions inspection target and next
   check in the launching session. Recheck the exact run and the requested
   output at handback or deadline. Report missing evidence and interrupted
   work explicitly. A dispatch receipt proves no task result.
5. For a patch, compare the full change set against the agreed base, including
   untracked files and protected tests. Independently apply the scoped patch
   in a separate clean checkout and run the agreed checks on those exact bytes.
   Report candidate identity, commands, results and remaining gaps separately
   from the child's claims. Keep any required independent reviewer or qualified
   verifier gate in force. A passing patch cannot complete an interrupted run.

Prefer non-login shell execution for routine commands so startup scripts do not
add unrelated output or latency.

## Prepare Routine Go Verification Once

When Go checks are required, perform `/work-verify`'s Go preflight once and reuse
it until the environment changes. Inspect only GOCACHE, GOMODCACHE, and the
required toolchain/module access. Verify cache access and effective native
approvals in the coordinator and worker worktrees. Run tests, vet, build, and
scoped formatting as direct commands; keep edits, scripts, environment setup,
and log redirection separate so native command allowances remain reusable.
Do not retry the same permission failure for each task. Resolve the bounded
cache or command permission once, or record the blocker and continue independent
work. Do not disable sandboxing or widen shell permissions to make checks run.

## Preserve The Approved Design Boundary

The approved plan owns material design. During execution, choose only permitted
executor discretion and equivalent local implementation details that do not alter
approved behavior or safeguards. Examples include private helper names, direct
local control flow, and test-fixture organization when no approved contract changes.

If current code or task results require a new or changed architecture boundary,
interface, dependency, schema, protocol, persistence model, state transition,
cross-component behavior, compatibility promise, or migration strategy, stop the
affected task and record the evidence. Do not silently redesign during execution.
Stop and return to `/work-plan`, produce the revised artifact, and ask the
explicit AI review choice again. Invoke `/work-plan-review plan-delta` only if
the human selects AI review, then obtain the required human decision before
resuming. Reconfirmation against current code does not authorize the executor
to fill a material gap in the approved plan.

Inexpensive cases within the approved envelope remain executor discretion, as
defined by the plan's Test Plan contract. Material assurance or cost changes
(including a new live harness, production seam, meaningful runtime increase,
weakened coverage or changed accepted residual risk) return to the same revised-plan
review-choice and human decision path before execution. Required repository and CI
checks remain mandatory even when no test changes are planned.

## Place Rationale Deliberately

Prefer code that explains itself through precise names, narrow responsibilities,
types, assertions, tests, and direct control flow. Before adding a comment,
check whether simpler structure or clearer code can remove the need. Many
comments are a reason to reconsider the design, but not proof that the design is
wrong.

Keep a local comment only when the code cannot express why the constraint exists
and what can break if it is ignored. Examples include non-obvious invariants or
trust boundaries, external protocol behavior, compatibility and safety
constraints, and deliberate limitations with a concrete upgrade trigger. Keep
the comment to the constraint and consequence. Do not add line-by-line narration,
restate syntax, leave commented-out code, or speculate about future features.

Place broader rationale where it remains useful:

- use durable Markdown or an ADR for cross-cutting design, alternatives, and
  tradeoffs, leaving a short local pointer when discovery at the code matters;
- use a ticket such as Jira for product context, acceptance scope, and business
  decisions, but do not make a mutable or access-restricted ticket the only source
  of a code-critical invariant;
- use a commit or pull-request message for why the change is being made now,
  reviewer context, and migration history, but not as the only source of
  rationale needed to modify the code safely.

Create or update documentation, tickets, commits, and pull requests only when
they are within the approved task and authority. Do not manufacture an external
artifact merely to avoid one useful local comment.

When the approved task asks to build or install an executable, completion also
requires an installation verification gate:

1. Run the repository's relevant tests and build command.
2. Resolve and report the exact installation destination before writing outside
   the workspace, and obtain any required approval once for that bounded target.
3. After installation, use `command -v` to confirm which executable will run.
4. Confirm its identity or version, then run the smallest safe smoke check.
5. Do not report the task complete until those checks pass or a concrete blocker
   is recorded.

Park a task after three failed verification attempts. Stop when three tasks are
parked, all remaining work is blocked, or the configured run cap is reached.

Do not commit, push, open a PR, weaken criteria, touch production data, or
perform destructive actions without explicit authorization.

Do not create or update a Maisternia runtime task. Use the progress artifact path
recorded in the approved plan; guided standard-work supplies it by default.
If a legacy plan lacks that path, the coordinator may maintain its existing
task-local summary under `/work-start` without changing scope or approval.
