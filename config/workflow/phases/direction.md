---
name: work-direction
description: Synthesize reviewed evidence and human input into a high-level architectural direction before detailed implementation planning.
version: 0.5.0
---

# /work-direction - Define The Architectural Direction

## Adopted Graph Control

For Factory, apply the preparation obligations in `composition-control`.
Explain the cause, current behavior and proposed change for each material
decision. Show why it works, rejected alternatives, risks and tests. Trace
shared sections to each affected unit. Illustrate relationships where useful
or record why prose alone suffices.
Evaluate discovery and each applicable design result. Record the coordinator
synthesis and check the release snapshot before writing the direction.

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

Create a high-level architectural direction from the accepted task definition,
repository and bounded cross-system evidence, research, material grill answers,
and any user-authored sketch. This is the bridge from solution shaping to a
detailed implementation plan.

Use this conditional gate when a task crosses systems, owners, trust boundaries,
public contracts, persistent data, migration or rollout models; is costly to
reverse; has several materially different viable designs; or the human asks for
an architectural decision. For a small, local, reversible change with one
evident approach, record an evidence-backed skip in `/work-analyze` and proceed
to `/work-plan`.

Input:

`$ARGUMENTS`

## Run The Complexity-Gated Agent Graph

Read the installed `design-graph-policy`. When the direction gate applies, use
its complexity-gated agent graph. If the current harness exposes native
subagents, they are required for lanes assigned to that harness. Routed external
workers count toward the same graph. Dispatch one independent read-only worker
for each bounded lane, in parallel up to the available capacity:

- `boundaries-interfaces-trust`: system ownership, interfaces, sources of truth,
  data or control flow, and trust boundaries;
- `constraints-migration-operations`: compatibility, migration, rollout,
  observability, recovery, and operational constraints;
- `alternatives-tradeoffs`: materially different approaches, reversibility,
  cost, risks, and rejected alternatives.

Give each worker the accepted task, attributed human input, and the minimum
evidence needed for its lane. Workers inspect evidence and return proposals;
they do not edit the direction artifact. The coordinator is the single
canonical writer. It reconciles disagreements and records unsupported
assumptions instead of deciding by vote.

Do not silently collapse an advertised multi-agent graph into coordinator-only
work. If spawning is unexpectedly unavailable or fails, ask before sequential
fallback. A provider that does not expose subagents may run the same
lanes sequentially only after disclosing that limitation. For a small local
task where `/work-analyze` recorded that no direction gate is needed, skip this
graph and continue to `/work-plan`.

## Direction Contract

Ground decisions in evidence. Preserve a user-authored sketch as attributed
input, not automatic approval. Resolve discoverable facts before asking the
human. Return to scout, research, or grill when a missing fact or preference
could change the architecture.

The durable Markdown architectural direction must contain:

- problem, outcomes, scope, and exclusions;
- system boundaries, ownership, and sources of truth;
- main components and data or control flows;
- interfaces, contracts, trust boundaries, and cross-system effects;
- the affected implementation shape: the current and proposed responsibilities
  of representative functions, methods, types, classes, interfaces, or modules,
  and enough of their composition and collaboration to make the direction
  concrete without prematurely fixing incidental code details;
- pattern decisions across system design and code design: patterns already
  established in the affected code, patterns to reuse or introduce, and material
  patterns considered but rejected; identify the problem each pattern solves, its
  participants, evidence, and consequences or constraints;
- selected approach, rationale, key decisions, and implementation constraints;
- rejected alternatives and material tradeoffs;
- migration, rollout, compatibility, observability, and recovery implications
  when relevant;
- risks, assumptions, unresolved questions, and acceptance signals;
- material assurance choices: behavior/risk classes, public observables and
  testability boundaries, faithful evidence levels and environments, costly
  evidence dependencies, and residual risk requiring human acceptance;
- evidence and attributed human input supporting the decisions.

Keep assurance at architectural altitude: routine test cases and commands belong
to plan. Explain only choices that constrain the detailed test plan; do not
mandate additional test layers or harnesses without distinct value and justified cost.

## Select The Simplest Complete Representation

After the direction's facts and decisions are stable, choose how the reader can
inspect each material relationship with the least effort and without losing
meaning. For a non-trivial direction:

- treat an architecture view as a strongly weighted default when components,
  boundaries, ownership, interfaces, dependencies, sources of truth, or trust
  relationships materially affect the choice;
- treat a high-level `sequenceDiagram` as a strongly weighted default when
  ordered calls, messages, asynchronous work, retries, failures, or lifecycle
  transitions materially affect the choice; and
- use a compact comparison or contract table or structured prose when it makes
  the same information simpler to inspect and equally complete.

This is not a diagram quota. Include only evidence-supported relationships and
record why a strongly weighted view was omitted when it would not improve the
reader's understanding. Do not manufacture architecture for small local work or
create every visual form ceremonially. Use one nearby representation in which
material interfaces are directly inspectable when possible, including their
owner, contract or protocol, authority or identity carrier, source of truth, and
trust boundary. A diagram must not be the only carrier of essential information.

Keep the direction at architectural altitude. Representative code elements may
explain implementation shape and pattern decisions. Do not produce implementation tasks
or an exhaustive test-command list. Avoid file-by-file edits, an exhaustive symbol
inventory, and final private-helper names or signatures; those belong to
`/work-plan`. Do not force pattern names onto ordinary decomposition:
name a pattern only when repository evidence or the proposed design gives it
specific participants, behavior, and consequences.

## Check Decision Readability

Before recording the final revision, check whether the reader can locate the
selected direction, principal tradeoffs, material interfaces, constraints,
risks, and open questions on a first scan. Improve decision readiness,
completeness, and reading effort through hierarchy, tables, visuals, or clearer
prose as appropriate. Word-count reduction is secondary and may be inappropriate
when a small addition removes ambiguity.

Verify that restructuring preserved facts, decisions, evidence and uncertainty,
constraints, alternatives, risks, interfaces, acceptance signals, and open
questions. If the pass changes meaning or exposes missing evidence, return to
the relevant evidence or decision step rather than presenting the artifact.

Write one durable Markdown direction artifact at an explicit task artifact path
when provided, otherwise under `.agent-runs/readable-output/`. Reuse its stable
task-and-role path for revisions, validate it, and record its content hash.

Enter `/work-collaborate direction` with the exact candidate. Invite questions,
tradeoffs, and corrections, and keep discussion open until explicit human
continuation. Use the existing AI-review choice when due. A selected review or
explicit skip may also express continuation. Apply the task-context continuation
rules to revised directions before reopening a checkpoint. Keep human drafts
attributed to their authors.

When a candidate choice is due:

Register the exact candidate direction through readable-output passively
with `--attention review` before presenting the AI-review question. Do not add
`--expect` for that choice. Present the exact candidate direction and ask one
explicit workflow question.
AI review is optional. Offer `run AI review now`, `skip AI review` so the human
can inspect and decide on this revision directly, or `review later` and stop.
Do not automatically invoke `/work-plan-review`.
Invoke `/work-plan-review direction` only after the human selects AI review.
Do not invoke `/work-verify` from this phase, and do not start review lenses or
candidate-refutation workers.

If the human skips AI review, record that choice, use `readable-output` to
deliver this exact direction through the durable decision checkpoint, and continue to
`/work-decide direction` only from the explicit response. Skipping review is
not approval. An agent-produced direction is never self-approved, and detailed
planning still requires an explicit human direction decision bound to the
artifact's content hash.
