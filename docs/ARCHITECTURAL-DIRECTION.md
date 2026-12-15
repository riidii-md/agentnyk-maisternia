# Architectural Direction Gate

`/work-direction` creates a high-level decision contract between problem
analysis and a detailed implementation plan. It aggregates repository and
bounded cross-system scouting, research, focused human answers, and an optional
user-authored sketch. It decides what shape the solution should have;
`/work-plan` specifies how to implement that accepted shape.

## When It Applies

Require the direction gate for changes spanning systems, owners, trust
boundaries, public contracts, persistent data, migrations, rollout models, or
materially different viable designs; for costly-to-reverse decisions; or when
the human requests architectural review. A small, local, reversible change
with one evident approach can bypass it if `/work-analyze` records why.
Unknown impact calls for more scouting or research, not an assumed bypass.

```text
SCOUT -> ANALYZE -> COLLABORATE -> [RESEARCH -> COLLABORATE] -> DIRECTION
                                            -> COLLABORATE + AI REVIEW CHOICE
                                               -> [DIRECTION REVIEW]
                                            -> HUMAN DIRECTION DECISION
                                            -> DETAILED WORK PLAN
```

Research is conditional. Collaboration follows analysis and any research even
when the agent has no questions. Its optional human-draft mode invites the human
to describe desired behavior, architecture, boundaries, non-negotiables,
tradeoffs, and concerns. `/work-grill sketch` remains available within that
interaction. The response is attributed input, not approval. Direction
presentation includes collaboration and the existing explicit AI-review choice
before the exact-revision decision. See [Human collaboration](COLLABORATION.md).

If drafting the direction exposes a boundary, evidence, or human-constraint
gap, return directly to scout, research, or collaboration before presenting the review
choice.

## Parallel Analysis, Single Authorship

When the direction gate applies and native subagents are available,
`/work-direction` runs three independent read-only analysis lanes in parallel:
boundaries/interfaces/trust, constraints/migration/operations, and
alternatives/tradeoffs. The coordinator alone writes the canonical direction
and preserves material disagreement instead of deciding by vote.
Routed external workers and native same-harness workers fill the same graph,
without duplicating every lane at each provider.

`/work-plan` uses the same pattern for non-trivial work: code impact,
verification evidence, and delivery risk/sequencing run as independent lanes,
then one coordinator writes the dependency-ordered plan. Small local work may
skip this graph with a recorded reason. If advertised subagent spawning fails,
the workflow asks before sequential fallback rather than silently reducing
independence. The installed `design-graph-policy.json` carries this shared
provider-neutral contract.

## Direction Artifact

The artifact records outcomes and exclusions; system boundaries, ownership,
and sources of truth; components and data/control flows; interfaces and trust
boundaries; the implementation shape of representative functions, methods,
types, classes, interfaces, or modules; and the system-design and code-level
patterns that are established, proposed, adapted, or rejected. Pattern decisions
identify their participants, the concrete problem they solve, and their
consequences rather than applying labels ceremonially. The artifact also records
the selected approach and rationale; rejected alternatives and tradeoffs;
implementation constraints; rollout, compatibility, observability, and recovery
implications; risks, assumptions, unresolved questions, and acceptance signals.
It cites its evidence and attributed human input.

Direction also records material assurance architecture: behavior/risk classes,
public observables and testability boundaries, faithful evidence levels and
environments, costly dependencies, and accepted residual risk. These constrain
planning without dictating routine cases, test names or commands. Extra test
layers and live harnesses need distinct value and justified cost. The detailed
portfolio belongs to the existing plan, not a new testing workflow.

It intentionally excludes file-by-file edits, exhaustive symbol inventories,
final private-helper details, ordered coding tasks, and exhaustive test commands.
Those belong to the detailed implementation plan, which must be executable by a
fresh agent without inventing material design.

## Representation And Decision Readability

For a non-trivial direction, architecture and sequence views are strongly weighted
candidates rather than mandatory deliverables. Architecture is evaluated when
components, boundaries, ownership, interfaces, dependencies, sources of truth,
or trust matter. A sequence is evaluated when ordered calls, messages,
asynchronous work, retries, failures, or lifecycle behavior matter.
A table or structured prose is preferred when it presents the same evidence more simply
and completely. The artifact records why a weighted view was omitted, and no
diagram may be the only carrier of essential information.

After review findings are resolved, the coordinator performs a final in-place
reader pass before the exact revision is hashed. It optimizes decision readiness,
completeness, and reading effort rather than word count. The pass may restructure
prose or add a useful table or visual, but it must preserve facts, decisions,
evidence status, uncertainty, constraints, alternatives, risks, interfaces, and
open questions. Meaning-changing edits require revalidation of the affected
direction and review evidence.

## Review And Decision

Workflow-authored English documents use STE-inspired wording by default.
Keep headings, section order, lists, tables, diagrams, required fields, and
technical meaning during the wording pass. Preserve commands, paths, links,
quotations, patch blocks, evidence, and the force of `must`, `should`, and
`may`. The current request and reader language take precedence. A wording-only
request bypasses structural adaptation, including `always-ask`; separately
requested structural changes retain their existing gates. This default does
not claim full ASD-STE100 compliance.

Before asking for a response to an actual document or reporting it as waiting,
successfully register its exact current revision in mdmaid.desk and retain
its validated receipt and local hash. Candidate AI-review choices use passive
delivery; exact decisions retain authenticated revision binding. Failed delivery
is **delivery blocked**, not waiting. An unavailable safe link after successful
registration has its separate recovery path. Ordinary questions require no
document.


After producing the exact direction revision, the workflow asks whether to run
AI review now, skip AI review, or review later. It does not automatically invoke
`/work-plan-review` or `/work-verify`. Only the first choice runs
`/work-plan-review direction`, which checks the artifact against repository and
adjacent-system evidence at architectural altitude. Confirmed corrections are
applied within scope; product decisions return to the human. A selected review
result, or an explicit AI review skip, is recorded before the exact revision is
delivered through mdmaid.desk. The currently supported authenticated transport
is `plan-decision` with
`kind=decision`; its title, request
message, and local receipt identify semantic mode `direction`.

`/work-decide direction` records the explicit human response against document
revision and content hash. Approval lets detailed planning start. A narrow
authorized repair retains the existing review and receives a focused check.
Material changes return to the affected direction gates. Rejection stops or
reshapes the task. A stale decision requires revalidating the current revision
before a new request. See [Review workflow](REVIEW-WORKFLOW.md).

## Fewer, Stable Documents

Prefer one evolving discovery brief when a durable checkpoint is useful, one
architectural direction, one detailed plan, and one exact implementation change
review. Reuse a stable task-and-role path for revisions rather than registering
one new document per phase. Within a live session, reuse a successful
mdmaid.desk version/capability and workspace preflight while executable and
repository root are unchanged; retry the same operation after any failure.
This reduces repeated setup, not validation or human-decision checks.

`/work-scout` follows concrete task references into adjacent repositories,
services, interfaces, data stores, deployment paths, and trust boundaries.
It records evidence-backed affected, unaffected, or unknown status. It does
not scan unrelated repositories or treat unavailable evidence as proof of no
impact.
