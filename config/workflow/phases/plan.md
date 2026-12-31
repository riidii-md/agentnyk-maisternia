---
name: work-plan
description: Create a reviewable implementation proposal with ordered changes, decisions, acceptance evidence, risks, and verification gates.
version: 0.10.0
---

# /work-plan - Create the Implementation Plan

## Adopted Graph Control

For Factory, apply the preparation obligations in `composition-control`.
Map changes and evidence to the declared units and promised exits. Explain
how dependencies affect the order and which steps can run independently.
Distinguish a shared roadmap from a detailed plan for work authorized now.
Link each material decision to the sections required by the shared control.
Check the current brief, discovery and direction before planning analysis.
Evaluate applicable worker results and record the coordinator synthesis.
Check release before authoring the plan and result before delivery.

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

Produce an actionable implementation proposal. When the direction gate applied,
the exact approved direction constrains it. The implementation
proposal itself is not approved until the human reviews the final revision and
makes an explicit decision.

When `work-routing` resolves several harnesses, assign them across the planning
graph and let the current coordinating harness synthesize one plan while
preserving material disagreements and unsupported assumptions. Request complete
independent candidate plans only when their additional end-to-end perspective
is material; do not duplicate every lane locally and externally.

Input:

`$ARGUMENTS`

Discover repository rules before assuming paths, base branches, ticket formats,
tools, tests, or PR conventions.

Inspect the affected code and, when direction was required, locate the accepted direction
artifact, decision, revision, and content hash. Treat its architecture,
boundaries, constraints, and accepted risks as inputs rather than silently
redesigning them. If a required direction is missing, stale, or materially
contradicted by code, return to the affected direction gate under the
task-context continuation rules.

When analysis records that direction was not required, include the evidence for
that skip and propose the simplest viable direction satisfying accepted scope
and safeguards. Prefer omitting speculative work and reusing existing
repository code. Use the standard library, a native platform capability, an
already-installed dependency, or direct local code before introducing a new
abstraction. Explain the evidence and complexity avoided.

Simplicity does not authorize narrowing requested behavior or weakening
correctness, validation, security, accessibility, compatibility, data-loss
prevention, or verification. When a simpler direction materially changes behavior
or an accepted constraint, risk, user experience, compatibility, or
long-term ownership, present the concrete alternatives and ask the user before
finalizing the plan. Choose between equivalent implementation details without
asking.

## Agree Implementation Review Cadence

Make implementation review timing visible in the proposal. Recommend one final
implementation review of the integrated change unless repository-required review
gates or concrete risk justify named intermediate boundaries. Separate focused
task tests and integration checks from multi-lens review cycles. State the gates,
review scope, expected time and token cost, and effects on commit sequencing.
Preserve repository-required gate order, including review before verification
when required.

Carry forward an explicit cadence choice from the current session. Otherwise
ask the human to choose one final review or reviews at the proposed named
boundaries before launching implementation review workers. An explicit approval
of a plan that clearly includes this cadence also records agreement. Do not infer
agreement from approval of implementation tasks or a commit list that omits it.
This choice is separate from the optional AI review of the plan itself.

Cite the exact repository instruction for mandatory review timing. If it conflicts
with the requested cadence, resolve the conflict before the affected review or
commit. Do not silently waive a gate or invent an interpretation that permits
batching. Ordinary test and CI checks remain required. Record the agreed cadence
in the plan or existing session evidence; no separate artifact is required.

## Run The Complexity-Gated Agent Graph

Read the installed `design-graph-policy`. For non-trivial work, use its
complexity-gated agent graph before drafting the canonical plan. If the current
harness exposes native subagents, they are required for lanes assigned to that
harness. Routed external workers count toward the same graph. Dispatch one
independent read-only worker for each bounded lane, in parallel up to available
capacity:

- `code-impact`: affected ownership boundaries, code paths, contracts,
  dependencies, and reuse opportunities;
- `verification-evidence`: acceptance signals, faithful test levels, repository
  checks, and evidence gaps;
- `delivery-risk-sequencing`: task dependencies, thin slices, migration,
  rollout, rollback, compatibility, and stop conditions.

Workers return evidence and proposals without editing the plan artifact. The
coordinator is the single canonical writer and synthesizes one
dependency-ordered plan within the approved direction, preserving material
disagreements and unknowns. Several workers must never concurrently edit
competing canonical plans.

Do not silently collapse an advertised multi-agent graph into coordinator-only
work. If spawning is unexpectedly unavailable or fails, ask before sequential
fallback. A provider that does not expose subagents may run the same
lanes sequentially after disclosing the limitation. A small local change may
skip this graph when the plan records why parallel analysis would not add a
materially independent perspective.

## Define The Implementation Design

For non-trivial work, make the affected-system design explicit before listing
tasks. The plan is sufficiently detailed when a fresh executor can implement it
without inventing material architecture, interfaces, dependencies, storage or
state behavior, or cross-component behavior. Cover only the architecture affected
by the task; do not manufacture a whole-application design or speculative
exhaustive class-by-class inventory.

Describe, at risk-appropriate depth:

- the relevant current architecture, established patterns, and ownership boundaries;
- proposed components, their responsibilities, and where changed behavior belongs;
- material interfaces, schemas, protocols, and state transitions, including error
  semantics and compatibility expectations;
- the important data and control flow across boundaries;
- dependency, configuration, persistence, migration, rollout, and rollback effects;
- decisions fixed by the plan, open decisions requiring human judgment, and
  permitted executor discretion.

### Explain Code Composition

Show how the affected behavior is composed, at the level needed to implement it:

- describe the current implementation composition from repository evidence,
  including the relevant entry points, call path, responsibilities, and
  relationships among functions, methods, types, classes, interfaces, or modules;
- describe the proposed implementation composition, identifying which code
  elements are added, changed, reused, or removed; their responsibilities; how
  they call, own, implement, contain, or depend on one another; and where state,
  lifecycle, validation, and error handling live;
- include material signatures or pseudocode when they clarify a contract, while
  leaving private helper names and equivalent local control flow to the executor;
- distinguish verified current symbols and relationships from proposed ones and
  cite the relevant repository locations for the verified composition.

Prefer a compact call tree, responsibility table, `classDiagram`, or
`sequenceDiagram` when it makes the composition easier to understand. Do not add
a ceremonial symbol catalog or speculate about unaffected code.

### Pattern Register

Identify relevant system-design, architectural, integration, data, domain, and
code-level design patterns. For every material pattern, record whether it is
established and reused, newly proposed, deliberately adapted, or rejected; its
repository evidence or proposed location; its participants and collaborations;
the problem it solves here; and the resulting benefits, constraints, and tradeoffs.
Call out intentional departures from an established local pattern.

Do not force pattern names onto straightforward code or recommend a pattern only
because it is familiar. If direct composition is the clearest design, say so and
explain the local convention being followed.

For a small local change, explicitly state which of these concerns are unaffected
instead of adding ceremonial design sections. Private helper names, equivalent
local control flow, and test-fixture organization may remain executor choices when
they do not alter an approved contract.

For non-trivial plans, add a compact visual lens selection table and embed the
smallest useful Mermaid portfolio. Select only evidence-supported lenses:
`flowchart` for architecture, dependencies, or data flow; `classDiagram` for
interfaces and type relationships; `erDiagram` for planned persisted entities;
`stateDiagram-v2` for lifecycle transitions; `sequenceDiagram` for ordered
cross-boundary behavior; and `requirementDiagram` for requirement-to-component
and requirement-to-verification traceability. Label every planned element and
relationship as proposed rather than verified implementation. Record why an
inapplicable lens was omitted; do not generate all diagram forms ceremonially.

Plan in dependency order. Each task should describe observable behavior, fit one
focused implementation loop, and keep the repository runnable. Identify a thin
end-to-end slice first when appropriate. For each task, identify dependencies and
prerequisite tasks, affected files or components, contract changes or an
explicit statement that there are none, expected behavior, failure and edge cases,
focused tests, and observable completion evidence. Avoid broad tasks such as
"implement the backend" that require the executor to perform hidden decomposition.

## Document maintenance

Use scout's project document map to identify affected documents when behavior,
interfaces, architecture, design and interaction rules, security assumptions,
code conventions, testing, or commands change. Discover existing equivalents
when no map is available. Include their updates in the ordered tasks and
acceptance evidence. For each affected topic, name the source, planned change,
and consistency check. An evidence-backed no-document-change rationale is valid
when existing documents remain accurate. Do not create a fixed set of documents
or rewrite unrelated material. Keep proposed, implemented, and historical
descriptions distinct; unresolved product decisions remain human decisions.

Record the progress artifact path and its coordinator in the plan. Reuse the
path selected by `/work-start`; otherwise default to
`.agent-runs/work/<task-id>/progress.md` in the task workspace. This authorizes
the executor to maintain the compact summary within the approved task. Apply
the installed `readable-output` skill's `references/task-context.md` for fields,
safe writes, privacy, and recovery. The summary cannot amend the approved plan
or grant approval. Planning alone does not start an implementation run.

Before the AI-review choice, use `/work-collaborate plan` to discuss the exact
candidate and its test plan. Keep the checkpoint open until explicit human
continuation. A selected AI review or explicit skip may also express
continuation. On a request for changes, apply the task-context continuation
rules to identify the affected planning and review gates. Continuation never
substitutes for the plan decision.

## Test Plan

Every candidate plan owns one consolidated, proportionate test plan before human
decision. Inspect relevant existing tests and repository rules first. Separate
observed evidence from unknown coverage; do not assume a test name proves behavior.
Carry material assurance constraints from the approved direction when it applies.

For each material behavior or risk, record compactly:

- relevant existing evidence, its fidelity and gaps;
- disposition: reuse, change, add, remove, or no test changes;
- selected normal, edge, failure or recovery scenarios where they matter, the
  cheapest faithful level/environment, and the observable oracle;
- how the evidence adds distinct confidence or diagnostic value; repeated
  evidence at another level needs a distinct risk it detects;
- cost: setup, dependencies, runtime, flakiness and maintenance where relevant;
- intentional omissions and residual risk, including who must accept it.

Use a compact table or prose, not a mandatory taxonomy or test-count/coverage
quota. For trivial or non-executable work, a short no-test-change rationale is
sufficient when it identifies relevant evidence, explains why test changes add
no useful confidence, and states residual risk. Missing evidence stays unknown;
inconvenience or smallness alone does not justify omission. Removal needs surviving
proof and the established review authority. Required repository and CI checks still run.
Tasks reference this section rather than create competing portfolios.

The human decision fixes material behavior/risk coverage, fidelity, environments,
dependencies, cost tradeoffs and accepted residual risk. Exact names, helper
organization and equivalent assertions remain executor discretion. Inexpensive
cases within that approved envelope do not need another decision. A new live
harness, production seam, material runtime increase, weakened assurance or changed
accepted risk returns to the existing revised-plan review-choice and decision
path before execution. Do not rewrite existing approved plans merely because
templates changed; return only when active material assurance is unbounded or
new evidence changes the approved scope.

Return:

- Discovered repository rules
- Scope and exclusions
- Accepted direction artifact, decision, revision, and content hash, or the
  evidence-backed reason direction was not required
- Approved direction summary when its gate applied, or the evidence-backed skip
- Implementation approach within the accepted direction; do not choose a second
  architecture
- Simplest viable direction, evidence, and complexity avoided only when the
  direction gate was skipped
- Affected-system design, ownership boundaries, and responsibilities
- Current and proposed implementation composition, with verified evidence and
  representative code relationships
- Pattern register covering established, proposed, adapted, and rejected patterns
- Material interfaces and cross-component contracts
- Planned data and control flow
- Visual lens selection and evidence-grounded Mermaid diagrams when applicable
- Fixed decisions and permitted executor discretion
- Material alternatives and tradeoffs
- Files and patterns to change or reuse, with inspect-only unknowns explicit
- Affected documents, planned updates and consistency checks, or a no-document-change rationale
- Progress artifact path and coordinator
- Ordered implementation tasks
- Implementation review cadence, required gates, scope, cost, and human agreement
- Risk and blast-radius checks
- Migration or rollout concerns
- Acceptance contract with observable evidence and expected verification
- Consolidated test plan, including existing evidence, dispositions, value, cost
  and residual risk
- Stop conditions
- Open decisions requiring human judgment
- Whether `/work-prove` is needed as an optional expansion

Write the complete plan as durable Markdown at the explicit task artifact path
when one exists, otherwise under `.agent-runs/readable-output/`. Validate it and
record its exact content hash. When expanded proof is required, complete
`/work-prove` before presenting the review choice. Once proof is included or
not needed, proceed to candidate delivery.
For an existing plan, apply the task-context continuation rules before
presenting a candidate choice. After an authorized narrow repair, keep the same
review episode, check the affected obligations, and follow its recorded next
action. A revised plan still needs its own exact-revision decision.

When a candidate choice is due:

Register the exact candidate through readable-output passively
with `--attention review` before presenting the question. Do not add `--expect`
for the AI-review choice. Then present the candidate plan and ask one explicit
workflow question.
AI review is optional. Offer `run AI review now`,
`skip AI review` so the human can inspect and decide on this revision directly,
or `review later` and stop. Do not automatically invoke `/work-plan-review`.
Invoke `/work-plan-review plan` only after the human selects AI review.
Do not invoke `/work-verify` from this phase, and do not start review lenses or
candidate-refutation workers.

If the human skips AI review, record the AI review skip and use
`readable-output` to deliver this exact plan through mdmaid.desk in explicit
`plan-decision` mode. Include a useful request message, record the request ID
and exact revision, and apply the installed `readable-output` durable decision checkpoint.
On resume, preserve the human response text and route through
`/work-decide`.

Registration or presentation is not approval. Do not implement code, mark a
direction or plan accepted, or claim implementation readiness.
