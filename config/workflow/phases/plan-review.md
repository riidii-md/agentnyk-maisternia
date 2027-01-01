---
name: work-plan-review
description: Adversarially review a full plan or targeted plan delta against the actual repository, verify every candidate finding, and apply confirmed corrections to the plan artifact.
version: 0.8.0
---

# /work-plan-review - Review A Plan Before Implementation

## Adopted Graph Control

For Factory, check each covered unit against its promised outcomes. Inspect
the cited sections for the cause, current and proposed behavior, rationale,
tradeoffs, risks and tests. Evaluate the diagram or its omission rationale.
Record missing coverage against the affected unit and exact output revision.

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

Review an architectural direction, an implementation plan, or a targeted plan
change before handoff. Do not implement product code.

Input:

`$ARGUMENTS`

Accepted forms:

```text
/work-plan-review direction <direction artifact and optional focus>
/work-plan-review plan <plan or design path and optional focus>
/work-plan-review plan-delta <changed decision, section, or task>
/work-plan-review plan --allow-degraded <plan or design path>
```

An explicit plan artifact or conversation handoff is sufficient. Never refuse
only because the repository has no implementation diff.

## Resolve And Ground The Target

Generic continuation and status questions do not authorize review. Use the
explicit direction/plan review choice for a fresh review. Follow `/work-review`'s
review exit contract. The default is one repair batch and one focused recheck.
Report closed and residual findings. Follow the authorized next action or
return control to the human when a new choice is needed. Do not silently change
the target, start another pass, or treat a question about review
progress as permission to review implementation. Preserve the required exact-plan
decision; a completed review is not implementation approval.

Read repository instructions, the complete direction, plan, or design, relevant source
code, tests, schemas, dependencies, migrations, CI, and accepted decisions. For
`plan-delta`, identify exactly which tasks, interfaces, assumptions, acceptance
criteria, and verification steps the delta can affect. Escalate to a full plan
review only when the delta invalidates broader dependencies or scope.

For `direction`, review at architectural altitude: system boundaries,
ownership, interfaces, data or control flows, trust boundaries, rejected
alternatives, migration and operational implications, and constraints handed
to implementation planning. Verify that its representative implementation shape
and pattern decisions are supported by repository evidence, identify concrete
participants and consequences, and remain detailed enough to constrain planning
without prematurely fixing incidental symbols. Do not demand file-by-file tasks
or detailed test commands from a direction. The fresh-executor criterion below
applies to implementation plans, not architectural directions.

For directions, assess material assurance constraints without demanding routine
test cases or commands. For plans, assess portfolio grounding, gaps, economy, and
authority against the consolidated Test Plan contract in `/work-plan`: existing
evidence, selected scenarios and faithful oracles, distinct value, justified cost
and omissions, accepted residual risk, and materiality versus local discretion.
Do not demand new tests or layers when existing evidence or a no-test-change
rationale is sufficient; repository-required checks remain mandatory.

Apply the fresh-executor criterion at risk-appropriate depth: a fresh executor
must be able to implement the plan without inventing material architecture,
interfaces, dependencies, storage or state behavior, current and proposed
implementation composition, material pattern decisions, or cross-component
behavior. Verify that the pattern register names only evidence-backed or
intentional patterns and records their participants, purpose, status, and
tradeoffs. A small local change may explicitly state that these concerns are
unaffected. For non-trivial work, missing material design, ownership boundaries,
contracts, composition, pattern decisions, data or control flow, task
dependencies, or design-changing open decisions is High and blocking.
Do not invent the missing design during review; return it to planning and human
decision.

## Resolve The Execution Graph

Read the installed `review-policy`. Use at least three independent read-only
reviewer workers for a full plan or direction review when native subagents are
available, scheduled in bounded parallel waves. The coordinator owns grounding,
synthesis, report artifacts, and any confirmed plan correction; it must not own
a review lane or verify its own candidates.

For implementation plans, keep at least these independent subjects:

- repository correctness and affected-code assumptions;
- architecture, internal consistency, and simplicity;
- completeness, edge cases, acceptance evidence, and testability.

For directions, keep independent boundary/trust, operational/migration, and
alternatives/tradeoff subjects at architectural altitude. Assign every base
lens exactly once and add domain lanes only when warranted.

Do not silently collapse the graph. If native spawning is advertised or exposed
but fails, record `multi-agent-incomplete` and block the review. A sequential
run requires the user's explicit `--allow-degraded` flag, must record
`degraded-sequential`, and never finishes with `pass`. Use `degraded` only when
the underlying review otherwise completes; preserve `fail` for invalid checks
or evidence and `blocked` when required evidence cannot be obtained.

## Run Independent Lenses

Assign each base lens to one of the independent subject workers:

- `correctness-vs-code`: proposed behavior, paths, symbols, APIs, and assumptions
  match the current repository;
- `internal-consistency`: tasks, dependencies, decisions, terminology, and
  acceptance criteria do not contradict each other;
- `completeness-edge-cases`: required behavior, failure paths, rollout,
  rollback, and verification are covered;
- `architecture-simplicity`: the design fits existing boundaries without
  accidental coupling or unnecessary abstraction;
- `best-practices`: repository and domain practices are followed without
  cargo-cult additions;
- `acceptance-testability`: every important claim has observable proof.

The `architecture-simplicity` reviewer must challenge every proposed feature,
dependency, configuration surface, layer, abstraction, and group of new files.
It checks whether the plan can apply YAGNI or reuse existing repository code.
It then considers the standard library, a native platform capability, an
already-installed dependency, and direct control flow. A new abstraction is
justified only by proven repeated knowledge, clear ownership, or materially
lower coupling. A simpler candidate must identify the accepted behavior and
safeguards it preserves, the plan tasks it replaces or shrinks, and the
evidence that the simpler direction fits the current repository. If it changes
an accepted requirement or decision, leave it for the user instead of applying
it silently.

Add domain lenses when warranted: accessibility, privacy/PII/SOC 2 evidence,
performance/scalability, migration safety, API compatibility, or data integrity.
Do not claim compliance without repository requirements and evidence.

Every reviewer reads the actual code and returns zero or more candidates with
severity, claim, impact, proposed fix, and concrete `file:line`, short verbatim
quote, command/test, or authoritative-document grounding.

## Refute Every Candidate

Spawn a separate verifier worker per candidate. It must be different from the
candidate's originating worker, and its first objective is to disprove the
claim against the plan, code, tests, and repository rules. It must return:

```text
is_real: true|false
grounded: true|false
rationale
supporting or refuting evidence
corrected severity
```

Keep only `is_real && grounded`. Record refuted findings and why. Deduplicate
confirmed findings and rank them Critical, High, Medium, then Low.

## Report And Apply

Write the report before mutation. A review request alone does not select the
next action. Apply plan corrections only when explicit correction intent or
the accepted review contract authorizes that one repair batch. Otherwise,
deliver the findings and return control for the correction decision; preserve
the source plan and mark its approval path blocked. When authorized, the
coordinator, not a reviewer, edits the plan or design document. Do not
silently resolve product decisions or accepted risk; mark those fixes blocked
and ask the user. Critical and High findings are blocking.

Re-read the edited plan, rerun affected consistency and acceptance checks, and,
for a direction review, complete the reader finalization below before assigning
the final gate. Then set the gate to `pass`, `fail`, or `blocked`. Write
`review.md` and schema-valid `review.json` under
`.agent-runs/reviews/<run-id>/`, including confirmed,
refuted, applied, and blocked findings. A user-authorized sequential fallback
uses `degraded` only for an otherwise-successful review and preserves `fail` or
`blocked` when appropriate. Before assigning the gate, enforce the policy's
semantic integrity rules: unique worker IDs, exact wave membership, resolved
complete-role references, and a verifier distinct from the originating
reviewer. If no distinct verifier is available, record the candidate as
`unverified`, apply no correction from it, and block. The version 6 report also records coordinator, workers,
assignments, waves, runtimes, scoped-minimum status, and fallback reason.

Check the selected executable and its report schema with `maisternia doctor`
before dependent review commands. Reuse the check while the environment and
requirements match. Run
`maisternia review validate <review.json>` once before delivery to validate the
report and worker relationships offline.

## Finalize The Reviewed Direction For Its Reader

For a direction target, after findings and decisions are stable, the coordinator
must adapt the same canonical direction in place before computing its content hash
or assigning `pass`. Do not create a separate adaptation artifact; the later
standalone review package remains the delivery wrapper for this exact revision.
Give the reader a concise orientation to the selected direction,
principal tradeoffs, material interfaces, constraints, risks, and open questions,
then organize the supporting detail for progressive inspection.

Evaluate an architecture view and a high-level `sequenceDiagram` as
strongly weighted defaults for a non-trivial direction. Select them only when
supported by evidence and when they clarify materially different structural or
ordered relationships. A comparison, contract table or structured prose remains
valid when it is simpler and equally complete. Record why a weighted view was
omitted. This is not a diagram-count target, and no visual may become the only
carrier of essential information.

Optimize decision readiness, completeness, and reading effort rather than word
count. Reconcile the adapted revision against the pre-adaptation semantic
inventory: facts, decisions, evidence, uncertainty, constraints, alternatives,
risks, interfaces, and open questions. Re-run affected consistency and
acceptance checks. A meaning-changing edit requires scoped revalidation under
the task-context continuation rules before requesting a decision.

## Build The Visual Plan Review

For a plan review that passes, build a standalone approval artifact at:

```text
.agent-runs/plan-reviews/<run-id>/plan-review.md
```

It must contain the complete reviewed plan—the final reviewed plan revision—not
a summary that requires the reader to open another file, plus:

- a 60-second summary, scope, decisions, tradeoffs, and open questions;
- the complete consolidated test portfolio, including existing evidence,
  dispositions, value, cost, omissions and residual risk; do not replace it with
  a testing summary that hides material choices;
- current repository evidence separated from proposed rather than verified
  architecture and behavior;
- planned interface, type, schema, ownership, dependency, state, and interaction
  inventories at the abstraction level needed by a fresh executor;
- the current and proposed implementation composition, distinguishing verified repository evidence from reviewed proposals;
- the pattern register, including material participants, evidence, and tradeoffs;
- confirmed, refuted, applied, blocked, and residual review findings;
- a visual lens selection table recording evidence and why omitted lenses are
  not applicable;
- the smallest evidence-complete Mermaid portfolio.

Use the installed `change-narrative` skill in plan evidence mode. Evaluate
`flowchart`, `classDiagram`, `erDiagram`, `stateDiagram-v2`,
`sequenceDiagram`, and `requirementDiagram`. Do not force every visual lens,
invent interfaces, or present planned relationships as implemented. Retain each
`.mmd` source under the same run directory, verify it with
`mdmaid render-mermaid`, and embed it once beside the plan section it explains.
When `requirementDiagram` is not supported by the terminal backend, preserve it
for compatible web readers and add an equivalent traceability `flowchart`.

Preserve the source plan path and content hash in `plan-review.md`. Then invoke
`readable-output` to validate and deliver that exact standalone artifact through
mdmaid.desk as `kind=plan` in explicit `plan-decision` mode. Record its path,
content hash, document revision, and review request ID. Apply the installed
`readable-output` durable decision checkpoint. On resume, preserve the outcome
and human response text and route through `/work-decide`. Keep authorized
narrow repairs and affected rechecks within the same review episode.
Registration is not approval: do not infer a decision from the
document being registered, opened, marked done, or closed, and do not begin
implementation until the human decision is recorded.

For a passing `direction` review, preserve the complete reviewed direction
revision in a standalone direction review artifact, with a concise evidence
summary, confirmed/refuted/applied/blocked findings, and the exact source path
and content hash. Preserve the representation-selection record from the reader
finalization above; do not run the implementation-plan visual inventory or call
the direction implementation-ready. Invoke `readable-output` to validate and
deliver the exact reviewed direction through mdmaid.desk with an unambiguous
direction title and request message. Use the currently supported authenticated
`plan-decision` transport with `kind=decision`, record semantic decision mode `direction` with
document ID, revision, review request ID, path, and content hash. Apply the same
durable decision checkpoint and route through `/work-decide direction`.
Registration, opening, or closing is never direction approval.
