---
name: work-ready
description: Derive whether the decision-ready and explicitly approved plan is safe to execute without inventing missing decisions.
version: 0.7.0
---

# /work-ready - Implementation Readiness Gate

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

Evaluate implementation readiness after the human decision. This is a derived
gate over existing evidence, not a phase that creates or approves missing work.

Input:

`$ARGUMENTS`

Check:

- an approved direction artifact and matching content hash exist when the
  conditional direction gate applied, or analysis records why it did not;
- the final decision-ready plan exists;
- its scope, exclusions, tasks, and acceptance criteria are complete;
- its affected-system design, current and proposed implementation composition,
  pattern decisions, and task decomposition are sufficient for a fresh executor
  to proceed without inventing material architecture, interfaces, dependencies,
  code responsibilities or collaborations, or cross-component behavior;
- fixed decisions, open decisions, and permitted executor discretion are explicit;
- an approved bounded test plan covers material behavior/risk, existing evidence
  and gaps, selected dispositions, faithful oracles, value, cost and residual
  risk, or contains an evidence-backed no-test-change rationale;
- the selected AI plan review passed, or an explicit AI review skip is recorded;
- the approved plan content hash matches the current plan;
- expanded proof exists when risk requires it;
- repository rules are known or explicitly unknown;
- important risks are resolved or explicitly accepted;
- execution authority and approval boundaries are known;
- no critical blocker remains.

Return pass, conditional pass, or fail with exact missing inputs and the next
phase. A passing result routes directly to `run` in a continuous session or to
`handoff` for a fresh executor. Do not use readiness to approve a plan, fill in
a missing direction or plan decision, or proceed past unresolved critical ambiguity.
An AI review skip waives only the optional AI review; it never waives plan
completeness, exact-revision human approval, acceptance evidence, or repository
verification after implementation.

Do not invent missing material test scope during readiness. Return it to planning
and the existing decision path. Apply the plan's materiality boundary, not a
checklist requiring exhaustive cases or new test layers; template updates alone
do not invalidate an already bounded approved plan.
