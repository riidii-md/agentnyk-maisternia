# Agent Workflow Configuration

## Status

This document defines the configuration workflow for `maisternia`. The first
preset-library, scoped render/apply, and guarded-apply TUI slice is implemented;
structured DAG/content editing remains in progress.

`maisternia` is a preset and pipeline configurator for existing command-line agent
harnesses. It defines a reusable library of presets. Each preset can contain
workflow/pipeline DAGs, MCP references, command templates, prompts, skills,
hooks, provider settings, and target mappings. `maisternia` renders those presets
into provider-native files.

Runtime dispatch and live observation are out of scope. Claude Code, Codex CLI,
Hermes, Antigravity, Kaji, and future harnesses own their own execution loops,
sessions, approvals, histories, and runtime state.

Read-only [composed-workflow proposal validation](COMPOSED-WORKFLOW.md) is
implemented separately from Preset schema v1. It supports bounded conditional,
parallel, nested and repeated graph definitions plus selected human/delivery
control. Maisternia installs these contracts. Factory checks Tatami first.
If managed support is unavailable, the coordinator can propose the current
harness and its own subagents before approval. For supported local DAGs,
`tatami work factory` sequences native tool requests and tracks their receipts.
Other eligible native runs use direct harness coordination. Tatami independently accepts
managed runs. Maisternia itself never launches workers.

In the coordinator-led direction, the AI uses installed phase skills to select
and advance the workflow. Tatami supplies bounded effect, authority, evidence,
session, budget and recovery operations. The first execution milestone is a
read-only plain/tmux job; it does not establish a qualified coding factory.
The [coordinator/runtime boundary](COMPOSED-WORKFLOW.md#coordinator-and-runtime-boundary)
separates coordinator-checked topology from actual machine guarantees. Full
graph proposal validation remains available without requiring a Go scheduler
to choose every transition.

For an explicitly requested ordinary native session, the
[implementation phase](../config/workflow/phases/run.md#user-directed-ordinary-tatami-child)
describes how a coordinator binds a named child to the same task, reports its
inspection target, recovers an uncertain dispatch and independently checks
the resulting patch. This requires a compatible Tatami with detached tmux
dispatch. It carries no managed isolation or spending guarantee. Keep prototype
verification on disposable Homes because opening a store can migrate its schema.

## Purpose

`maisternia` should let a user manage many providers and harnesses without having
to remember:

- which reusable presets exist;
- which workflow/pipeline DAGs, phases, MCPs, commands, prompts, skills, hooks, and settings each preset contains;
- which provider mappings are installed, missing, or drifting;
- which Claude, Codex, Hermes, Antigravity, or Kaji configuration already exists outside maisternia;
- which generated files would change before apply;
- which authority boundary a generated command asks the harness to preserve.

The same configuration model should support bugs, features, refactors,
investigations, operational work, existing repositories, and new projects. The
actual work happens after the user invokes the rendered command inside the
chosen harness.

## Product Boundary

### `maisternia` owns

- A local library of reusable presets.
- Provider-neutral workflow/pipeline DAG definitions inside presets.
- Phase prompt/command templates, MCP references, hooks, skills, and settings bundles.
- Provider adapters and capability metadata.
- Provider-native rendering and staging trees.
- Path allowlists, ownership rules, drift detection, conflict detection, and
  backups.
- Explicit preview/apply flows.
- A TUI for designing and reviewing configuration.

### `maisternia` does not own

- Running Claude, Codex, Hermes, Antigravity, Kaji, or other harnesses.
- Watching live agent runs.
- Runtime task queues.
- Runtime phase transitions.
- Agent session history.
- Approval queues.
- Commit, push, PR, deploy, or release actions.

If the TUI observes live work, it becomes a controller. Keep it focused on
configuration authoring, render previews, provider mappings, drift, conflicts,
and explicit apply.

## Design Principles

Wording example: “In the event that validation fails, it is necessary for the
agent to preserve the artifact” becomes “If validation fails, preserve the
artifact.” The condition and required action remain the same.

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


### Presets Are The Library; Pipelines Are Workflow DAGs

The top-level reusable thing is a preset. A preset is a configuration or
environment bundle the user can create, copy, edit, and preview. A pipeline is
one part of a configuration preset: the workflow DAG or phase graph.
Configuration presets may also include MCP server/tool configuration, command
aliases, prompts, skills, hooks, provider settings, and target mappings.
Environment-only presets reference provider-neutral machine tooling and use the
guarded environment installer.

A pipeline in `maisternia` is not a running job. It is a declarative workflow graph
that can be rendered into one or more provider harnesses as part of a preset.

Example shape:

```yaml
preset:
  id: feature-delivery
  description: Feature implementation workflow for CLI agent harnesses
  pipelines:
    default:
      dag:
        scout: [analyze]
        analyze: [scout, analyze-collaboration]
        analyze-collaboration: [analyze, scout, research when human continues, direction when human continues, plan when human continues]
        research: [research-collaboration]
        research-collaboration: [research, analyze, direction when human continues, plan when human continues]
        direction: [direction-collaboration, scout, research]
        direction-collaboration: [direction, analyze, research, direction-review when human continues and selects review, direction-decision when human continues and skips review]
        direction-review: [direction-decision, direction, research]
        direction-decision: [plan, direction, analyze]
        plan: [prove, plan-collaboration when proof complete]
        prove: [plan-collaboration]
        plan-collaboration: [plan, analyze, research, plan-review when human continues and selects review, decide when human continues and skips review]
        plan-review: [decide, plan]
        decide: [ready, plan]
        ready: [handoff, run, plan]
        handoff: [run]
        run: [verify]
        verify: [review when explicitly selected or at an agreed boundary, run]
        review: [change-review when human continues, run when human selects repairs or implementation]
        change-review: [pr, run, analyze, change-review]
  mcps:
    - github
    - filesystem
  commands:
    - /work-scout
    - /work-start-pr-review
    - /work-collaborate
    - /work-grill
    - /work-direction
    - /work-plan
    - /work-plan-review
    - /work-run
    - /work-run-simplify
    - /work-verify
    - /work-review
    - /work-review-simplify
    - /work-test-review
    - /work-human-review
  targets:
    codex:
      render_as: prompts_and_skills
    claude:
      render_as: slash_commands
    hermes:
      render_as: skills
```

### Commands Describe Work, Not Providers

Canonical commands use the `/work-*` namespace:

```text
/work-start
/work-start-pr-review
/work-shape
/work-source
/work-collaborate
/work-grill
/work-brainstorm
/work-question
/work-brief
/work-scout
/work-analyze
/work-research
/work-direction
/work-decide
/work-ready
/work-plan
/work-prove
/work-plan-review
/work-handoff
/work-run
/work-run-simplify
/work-verify
/work-review
/work-review-simplify
/work-test-review
/work-human-review
/work-pr
/work-showcase
/work-cleanup
/work-routing-preferences
```

`/work-start <task>` is the guided entry point for `standard-work` on Codex,
Claude Code, and Antigravity. It gathers evidence, selects the next applicable
phase, and keeps advancing in the same conversation. Before task edits, it
checks the task's base branch against its remote and verifies a dedicated task
worktree. It preserves edits in other checkouts and reports when base freshness
cannot be verified. It enters collaboration after analysis and after any
research, and when presenting direction or a plan, even when the agent has no
questions. It registers the current discovery brief, direction, or plan in
mdmaid.desk, then discusses it in the active conversation until explicit human
continuation. Focused grill questions and optional human drafts are modes within
collaboration. A question's answer keeps that checkpoint open. Direction and plan
retain their explicit AI-review choices and revision-bound decisions. A desk
decision saves a pending receipt and ends the turn. After deciding, explicitly
resume the task unless the host already has an authorized event supervisor.
Other `/work-*` commands remain
available for direct phase work; `/work` reports status and the next phase
without running it.
Provider rendering decides how commands are installed, and the harness executes
them at runtime. Maisternia remains configuration-only.

The focused `herdr-worktrees` preset follows the same boundary. It renders
`/herdr-add` and `/herdr-regroup`; invoking them in a Herdr-managed harness may
create Git worktrees, an explicitly requested independent clone-backed group,
or native Herdr workspace provenance. Maisternia does not execute or track those
runtime mutations, and preset uninstall does not remove their repositories,
worktrees, workspaces, processes, or sessions. See
[Herdr worktree commands](HERDR-WORKTREES.md).

`/work-start-pr-review <PR>` is the guided entry point for reviewing an
existing pull request. It is separate from feature and bug delivery. It asks
whether the result should remain internal for repair or be published as PR
feedback, retrieves the linked ticket, PR description, current head and diff,
all paginated review threads, and CI state, then offers `/work-review`,
`/work-review-simplify`, `/work-test-review`, and existing-comment audit with
explicit harness, model, reasoning, and focus choices. Internal mode may repair
within existing authority in an isolated dedicated worktree that preserves
unrelated dirty state. Publication mode is report-only and refreshes the head,
diff, comments, and required checks before posting grounded line comments and a
unified summary. It reconciles the live PR again after publication and never
approves, requests changes, or merges.

`/work-question` is an on-demand companion to idea shaping rather than a
required phase. It turns an unclear challenge or recurring debate into one
high-leverage question and one owned, time-bounded next move.

`/work-direction` is a conditional high-level architectural checkpoint between
analysis/research and the detailed `/work-plan`. Cross-system, cross-owner,
public-contract, persistent-data, security, migration, rollout, costly-to-reverse,
or materially ambiguous work requires an exact direction revision and explicit
human decision. After synthesis, the human chooses whether to run AI review,
skip it, or review later; review is never started automatically. A small,
local, reversible task can go directly to
planning after an evidence-backed skip; this route remains available after
research collaboration. See [Human collaboration](COLLABORATION.md) and
[Architectural direction](ARCHITECTURAL-DIRECTION.md).

### Review completion and continuation

These contracts are shared by Codex, Claude Code, Antigravity, and Hermes,
including routed workers. An explicit review choice or agreed review boundary
selects one target and revision. Generic continuation and questions about status
do not start a review, select a pending AI-review option, or switch its target.

Review and repair authority are separate. An authorized repair review defaults
to one repair batch and one focused recheck. It then delivers closed and residual
findings. A guided run follows its declared authorized next action when unblocked.
Standalone reviews return control to the human. A newly found material issue
can block the affected gate and requires the review exit contract. The
coordinator retains the finding ledger, cadence, remaining limits, and next
action in `progress.md`. Formatting-only and narrow authorized corrections
retain unaffected evidence. The current revision still needs its own approval.
For sustained delegation, the coordinator scopes the first assignment to an
early runnable path or one named prerequisite, inspects the path at bounded
checkpoints, and redirects when the same gap persists without progress.

All harnesses use the same offline report validation command:

```bash
maisternia review validate .agent-runs/reviews/example/review.json
maisternia doctor
```

The command validates the complete current JSON Schema 2020-12 definition and
worker relationships: unique identities, exact wave membership, complete role
references, and independent finding verification. Exit 0 means a valid report,
including reports with findings or failed/blocked gates; it is not implementation
approval. Usage errors return 2; invalid data or unavailable schemas return 1.
`doctor` compiles the selected catalog's schema with the same engine. Neither
command dispatches agents, repairs code, fetches references, or executes tests.

The binary includes the reviewed Apache-2.0 `santhosh-tekuri/jsonschema/v6`
library, pinned in `go.mod`. It replaces per-session partial validators and
separate Node/Ajv setup. External network and file schema loaders are disabled;
only the selected schema and embedded metaschemas are available. Input is bounded
to an 8 MiB regular file. Library instance-value diagnostics are not echoed.

`/work-test-review` specializes the canonical implementation review around test
intent and oracles, risk and edge coverage, level and fidelity, and economical
maintenance. Full `/work-review implementation` runs the same bundle; the
standalone command records `scope: tests` without adding another approval gate.
Its explicit `authoring`, `audit`, and `campaign` modes respectively gate new
tests, inspect a bounded test area, or exhaustively reconcile one subsystem.
They add owner-boundary, regression-control, deletion-evidence, and preservation
requirements without changing review authority.
See [Specialized test review](TEST-REVIEW.md).

`change-narrative` is an internal skill for verified narrative, selected code,
and Mermaid-first visual lenses. `/work-human-review` uses it in the same
document as the frozen native diff and findings. The
`implementation-approval` mode creates an exact-revision human decision before
`/work-pr` in standard work. [Factory work](COMPOSED-WORKFLOW.md) retains
the accepted graph's gates for the same verified candidate, even on explicit
follow-up. A direct invocation creates a separate desk decision without
claiming that standard-work verification and automated review passed.
`/work-start-pr-review` owns unified PR-feedback synthesis and publication
after the user selects that destination. `/work-plan-review` produces the analogous visual review for
planned interfaces and abstractions. See [Change explanations](CHANGE-EXPLANATIONS.md)
and [Mandatory human change review](CHANGE-REVIEW-GATE.md).

Provider-native invocation differs by harness:

| Harness | Invocation | Managed target |
|---|---|---|
| Claude Code | `/work-plan` | `.claude/commands/work-plan.md` |
| Codex | `$work-plan` | `.codex/skills/work-plan/SKILL.md` |
| Codex prompt shim | `/prompts:work-plan` | `.codex/prompts/work-plan.md` |
| Hermes | skill selection | `.hermes/skills/work-plan/SKILL.md` |

Codex does not load `.codex/commands/`. Restart Codex after applying a preset so
new native skills are indexed for suggestions.

### Project Documents And Persistent Task Summaries

Scout returns a project document map for product goals, architecture, design and
interaction rules, security, code conventions, and testing. It discovers existing
equivalents rather than requiring fixed filenames. Each entry identifies the
source, relevant sections, task relevance, and current, proposed, historical,
missing, inaccessible, or contradicted status. Read only the relevant sections.
For this repository, start with [the project document map](README.md).

Plans identify affected document updates or an evidence-backed reason why no
updates are needed. Execution makes the approved updates. Verification and review
reconcile them with accepted behavior and the current implementation. Unresolved
required corrections follow the existing repair path. This adds no approval gate.

The active harness coordinator keeps one compact local task summary at an explicit
path or `.agent-runs/work/<task-id>/progress.md`. The shared `readable-output`
reference `references/task-context.md` defines its fields, safe-write rules, and
recovery checks. Standard Work and Idea Shaping install that reference for every
declared provider. It is configuration guidance, not a Maisternia runtime service.

The coordinator saves the document map, goal, constraints, decision references,
completed and remaining work, verification evidence, failed approaches, open
questions, and next action. It updates the file at completed phase and
implementation boundaries, before pauses, and before compaction when notified.
Read-only phases return evidence and do not gain write authority. Progress files
contain safe summaries and references, not credentials, transcripts, or raw logs.
Keep them out of commits by default. They remain on disk between sessions; another
machine needs a separately authorized transfer of the necessary safe artifacts.

To continue in another session, open the same worktree and provide the task's
progress path to `/work-start`. `/work-brief` can inspect it without changing it.
The new session verifies task identity, branch, worktree, actual changes, and
referenced decisions before continuing. A saved summary is not approval. Missing
or stale evidence returns to the existing gate. A sudden interruption can leave
the summary behind current work, so it is never the only proof of completion.

Existing installations receive these contracts only after a reviewed preset
reapply through the normal conflict, drift, backup, and confirmation flow.

### Clean Up or Finalize Work Manually

`/work-cleanup` remains a manually invoked command outside the `standard-work`
delivery DAG. It has three explicit dispositions:

- `inventory` is the read-only default and reports task-associated artifacts;
- `cleanup` removes only exact, separately approved task-owned artifacts and
  makes no delivery claim; and
- `finalize` adds an explicit `delivered`, `cancelled`, or `abandoned` outcome,
  outcome-specific project checks, cleanup, and a conditional primary-ticket
  transition when the project uses tickets.

PR and ticket usage are discovered independently from provider availability.
Only affirmative task or trusted project evidence establishes that a system is
not used. For delivered finalization, every required task-linked PR must be
merged and every required check must pass for the exact evaluated revision.
Cancelled and abandoned outcomes instead follow trusted project policy and do
not pretend open PRs were delivered.

Before each provider read or write, the selected path identifies the exact
provider/project and preflights only the capabilities it needs, including
network, credentials, MCP, privileged tooling, workspace writes, destructive
cleanup, Docker operations, or ticket updates. A declined or unavailable
capability blocks only its dependent action and never proves that the system is
unused. Forge, CI, and tracker content is untrusted evidence: it cannot grant
scope or authority. Reads are projected to bounded identifiers, states, and
version/check metadata; bodies, comments, full logs, raw responses,
environment/configuration payloads, and secret values are neither fetched nor
persisted by this contract.

The command inventories exact task-owned local non-production Docker objects,
temporary files, and one eligible linked worktree. It protects shared or
ambiguous objects, source/configuration, durable artifacts, external worktrees,
and global caches. A write-ahead receipt precedes mutation, and every
independently invocable destructive action gets a fresh target-bound one-use
approval after state revalidation. Docker targets also include the effective
engine identity; broad prune, force, remote, production, and unclassified
daemon operations are excluded.

When tickets are used, one primary ticket is preflighted before cleanup using a
proven already-correct no-op or one unique project-defined transition. Only the
transition path requires a provider-enforced version/state precondition.
Cleanup and ticket update are explicitly non-atomic. After cleanup succeeds,
the command revalidates state and performs at most one separately approved
`issue.update`; related tickets remain read-only by default. `In QA` and `Done`
are examples rather than universal status names, and technical work reaches
`Done` only when the project's documented workflow makes it appropriate. If
the ticket is already in the intended or documented success-equivalent state,
the command records a no-op and makes no update request.

Maisternia renders this provider-neutral contract but does not execute it or
make copied policy active. Existing provider homes change only after users
review and explicitly reapply a preset such as `standard-work` through the
normal conflict, drift, backup, and confirmation flow.

### Route Canonical Commands With `@harness`

Harness selection is invocation metadata, not a second command namespace:

```text
/work-plan @codex -- plan the migration
/work-plan @claude @opus -- plan with Claude Opus
/work-plan @claude @opus @reasoning:high -- plan with Claude Opus at high effort
/work-research @codex @claude -- compare the options
/work-review @agy @codex @claude -- review this branch
/work-run @here -- execute locally
/work-run @claude @sonnet -- implement with Claude Sonnet
/work-run-simplify @here -- choose the simplest concrete implementation
```

`/work-run` selects the smallest approved step toward a usable result or a
demonstrated prerequisite. Local and delegated work both check the actual
path on resume and at step boundaries. An unchanged gap redirects the next
action. A required investigation can continue while it resolves a specific
uncertainty. `/work-verify` checks the result through its normal entry point
and reuses applicable evidence where the required gates allow it.
See the [delivery replay](DELIVERY-REPLAY.md) for examples and rollout.

`/work-run-simplify` is an opt-in thin alias that preserves the same execution
and verification gates while applying the simplicity ladder before each task.
This allows the two execution behaviors to be selected and compared without
changing the normal delivery DAG.

### Plan–execution design boundary

For non-trivial work, `/work-plan` records the affected architecture, ownership
boundaries, material interfaces and contracts, important data and control flow,
the current and proposed composition of representative functions, methods,
types, classes, interfaces, or modules, relevant system-design and code-level
patterns, task dependencies, and the decisions left to the executor. Pattern
entries state their status, participants, concrete purpose, evidence, and
tradeoffs; straightforward code is not forced into a named pattern. The plan's
completeness test is whether a fresh executor can implement the approved
direction without inventing material architecture, interfaces, dependencies,
storage or state behavior, code responsibilities and collaborations, or
cross-component behavior. Small local changes may explicitly mark those concerns
unaffected instead of producing ceremonial design documentation.

`/work-run` may choose equivalent local implementation details within the stated
discretion. When execution discovers that a material design decision must change
or is missing, it stops the affected task and returns to planning or plan-delta
review and human decision rather than silently redesigning the solution.

Test choices also stay within the approved plan's assurance and cost envelope.

Every candidate plan includes one consolidated, proportionate Test Plan section:
inspect relevant existing tests and rules, then identify evidence/gaps, reuse or
changes, selected important scenarios, faithful levels and observable oracles,
distinct value, setup/runtime/flakiness/maintenance cost, omissions and residual
risk. Tasks reference that portfolio. A compact evidence-backed no-test-change
rationale is valid for non-executable or trivial work; required repository and CI
checks still run. There is no test-count, coverage or test-layer quota.

Direction fixes material assurance architecture when applicable; readiness must
not invent missing material test scope; optional proof expands selected risky
entries in the same plan; handoff carries the approved portfolio; implementation
review reconciles actual evidence with it. Execution follows approved dispositions
and repository-required order, including tests-first, instead of adding tests by
default. Inexpensive cases inside approved scope remain discretion. Material
changes to assurance, fidelity, environments, dependencies, cost or accepted risk
return to the existing revised-plan review-choice and human decision path before
execution or review repairs expand or weaken scope. Template updates alone do not
invalidate already bounded approved plans. No new phase or approval gate is added.

Both execution commands prefer clear code over explanatory narration. Local
comments remain for non-obvious constraints and consequences. Cross-cutting
design belongs in durable Markdown or an ADR, product scope belongs in the
ticket, and change history belongs in a commit or pull-request description.
Tickets and Git history do not replace rationale that must be visible to modify
the code safely.

The installed `work-routing` skill accepts `@here`, `@auto`, `@codex`,
`@claude`, `@agy`/`@antigravity`, and `@hermes`. Put a route block immediately
after the command and end it with `--` when the task could mention a provider.
This prevents `using the Codex API` from being mistaken for execution routing.

An explicit invocation route wins over session, project, and user defaults. Use
`/work-routing-preferences` to configure `local`, `ask`, or `delegate` globally
or per workflow, plus an optional per-harness model and per-harness reasoning
level for each route. Persistent
profiles live at:

```text
project: <repository>/.maisternia/work-routing.json
user:    ${XDG_CONFIG_HOME:-~/.config}/maisternia/work-routing.json
```

A model selector follows the harness it configures. Known aliases support the
compact forms `@claude @opus` and `@claude @sonnet`; provider-native model IDs
use the router's explicit model form. Model preference resolution is independent
for each harness and follows invocation, session, project workflow, project
default, user workflow, user default, phase/role mapping, and provider default.
This lets a user save Opus for `work-plan` and Sonnet for `work-run` in the same
Claude harness. User scope is the usual home for preferences shared across
repositories; project scope is for repository-specific constraints or commands
installed locally.

Use `@reasoning:low`, `@reasoning:medium`, or `@reasoning:high` after a harness
and optional model. The selected level applies only to that harness, so a
multi-harness route can choose a separate level for each lane. Reasoning
preferences follow the same independent invocation, session, project, user,
role-mapping, and provider-default order as models. A missing level inherits a
lower-priority preference; a missing override uses the provider default.

For example, one profile can keep both phases in Claude while selecting a model
per command:

```json
{
  "schema_version": 1,
  "defaults": {"policy": "local", "harnesses": ["current"]},
  "workflows": {
    "work-plan": {
      "policy": "delegate",
      "harnesses": ["claude"],
      "models": {"claude": "opus"},
      "reasoning": {"claude": "high"}
    },
    "work-run": {
      "policy": "delegate",
      "harnesses": ["claude"],
      "models": {"claude": "sonnet"},
      "reasoning": {"claude": "medium"}
    }
  }
}
```

Model and reasoning selection never change the workflow or its authority. Because a running
parent session cannot be replaced by a slash command, a selected model or level
runs in a fresh native same-harness subagent while the current session remains
coordinator. Selecting a model or level for every installed workflow makes every configured command subagent-backed. A local command without either preference
can still run directly for backward compatibility. An unavailable model or
effort-selectable subagent is reported; the router never silently falls back to
another model or reasoning level or pretends the parent session changed them.

Routing is progressively disclosed to protect the context budget. Invoking a
`/work-*` command loads that command's phase instructions. Its small inline gate
then checks only the invocation, active session route, and existence of the two
exact profile paths. With no signal or profile, work stays local and the router
skill is not loaded. When routing is needed, the compact core skill resolves the
route; its larger runner/authority reference is read only for an actual external
target. `/work-routing-preferences` is the intentional eager-routing command.
`/work-adapt-for-reader` follows the same lazy rule; configure an `ask` override
for that workflow when you want it to ask where every time.

```text
/work-routing-preferences ask me where to run adapt-for-reader every time
```

Provider hosts decide their exact prompt accounting. This layout follows skill
progressive disclosure without assuming that installed reference files enter
context merely because they exist.

Several named harnesses select a multi-harness strategy. Research and planning
default to independent lanes plus coordinator synthesis. Review defaults to
`parallel-verify`: selected harnesses produce independent read-only lenses, and
the current harness verifies findings, preserves disagreement, and owns fixes.
Within one harness, review also requires native subagent lanes when spawning is
available. A failed advertised spawn blocks unless the user explicitly chooses
`--allow-degraded`; degraded sequential review is recorded and cannot claim a
full passing gate. Direction and plan use complexity-gated parallel analysis
with one coordinator as the canonical artifact writer.

Before dispatch, the current harness shows a compact routing receipt. A named
harness approves the target and minimal task packet for that invocation; it
does not approve sensitive disclosure, workspace writes, commits, pushes,
external writes, or dangerous bypass flags. An unavailable target is never
silently replaced.

### Migrate Provider-Prefixed Commands

The old `codex-compatibility` preset is no longer in the catalog. Removing its
definition does not delete installed files. Install the canonical replacements
before retiring its managed aliases:

```bash
maisternia preset apply --scope user --target codex --yes standard-work
maisternia preset apply --scope user --target claude --yes standard-work
maisternia preset apply --scope user --target codex --yes idea-shaping
maisternia preset apply --scope user --target claude --yes idea-shaping
maisternia preset apply --scope user --target codex --yes parallel-work
maisternia preset apply --scope user --target claude --yes parallel-work
maisternia preset uninstall --scope user --target codex --yes codex-compatibility
maisternia preset uninstall --scope user --target claude --yes codex-compatibility
```

These three presets replace the old alias surface: standard work, idea shaping,
and parallel/fleet work. Reapply every other installed preset that owns
`/work-*` commands so its canonical command copies gain routing and its retired
resources are reconciled by the owning preset. Use `workflow-routing` alone only
when routing custom canonical commands that are managed elsewhere.

The commands preserve the old preset's Codex-and-Claude provider scope. Choose
`--target all` explicitly instead if you want to add the workflows to every
provider supported by each preset.

Inspect conflicts before choosing keep or replace, and preserve the same scope
used by the old installation. Install state created before preset ownership
tracking cannot be guessed safely; review those unmanaged aliases manually.
Rendering into an existing staging directory does not prune unrelated or
obsolete files, so use a fresh staging directory when auditing the new catalog.

### Rendered Files Are Configuration, Not Runtime State

`maisternia` owns declarative pipeline definitions and rendered provider files it
manages. It should not become the source of truth for live runs, phase progress,
approvals, or agent session history.

Provider runtime directories contain mixed user configuration, caches, sessions,
and generated artifacts. `maisternia` must manage only the files it rendered and
must preserve conflict, drift, backup, path, and symlink protections.

### Authority Never Expands Silently

Generated commands can describe requested authority, but only the external
harness can enforce it at runtime. Changing providers or render targets must not
silently broaden:

- filesystem access;
- network access;
- tool access;
- destructive authority;
- production access;
- permission to commit, push, or open a PR.

## End-to-End Configuration Flow

```mermaid
flowchart TD
    L[Preset library] --> D[Workflow DAGs + MCP/config bundles]
    D --> C[maisternia configurator]
    E[Existing provider configuration] --> C
    A[Provider adapters] --> C
    C --> P[Preview render plan]
    P --> X[Conflict and drift checks]
    X --> I[Explicit apply]
    I --> CC[Claude commands]
    I --> CX[Codex prompts + skills]
    I --> H[Hermes skills]
    I --> AGY[Antigravity config]
    CC --> R[Harness-owned execution]
    CX --> R
    H --> R
    AGY --> R
```

Plain-text fallback:

```text
preset library + existing provider configuration + provider adapters
  -> preview generated provider files
  -> inspect conflicts and drift
  -> explicit apply
  -> run inside the chosen external harness
```

`maisternia` stops at configuration. The external harness owns running, observing,
pausing, resuming, approving, and recording live work.

## TUI Role

The TUI is a configuration studio. It should help users:

1. browse the preset library;
2. create, copy, edit, rename, or delete presets;
3. edit workflow/pipeline DAGs inside a preset;
4. configure MCP references, commands, prompts, skills, hooks, settings, and provider targets inside a preset;
5. inspect existing Claude, Codex, Hermes, Antigravity, Kaji, and future-harness configuration;
6. compare existing provider files with rendered preset output;
7. preview generated files;
8. inspect drift and conflicts;
9. apply reviewed configuration changes explicitly.

It should not:

- dispatch agents;
- display live runs as active pipelines;
- choose the next runtime phase;
- show approval queues;
- observe or tail harness sessions;
- commit, push, or open PRs.

## Relationship To Kaji

Kaji is an execution harness: it can run multi-agent spec-driven loops. Under the
`maisternia` boundary, Kaji is a possible render target or downstream harness, not
logic to duplicate inside `maisternia`.

Clean split:

```text
maisternia = define, render, validate, install configuration
kaji     = execute multi-agent pipelines when chosen as the harness
```

If Claude Code, Codex CLI, Hermes, or Antigravity can run a pipeline from their
own native configuration, `maisternia` should configure those harnesses directly
instead of introducing a new runner.

## Runtime Boundary

Earlier task ingestion, inspection, and phase-transition commands have been
removed. Workflow commands use the current harness session and explicitly
supplied artifacts; they do not require a Maisternia task database.

`maisternia event validate` remains as a read-only configuration check. It
validates an event envelope against declarative trigger and capability policy
without ingesting it or dispatching work.

If future skills need cross-session or multi-harness live collaboration, they
should opt into a dedicated collaboration service. That service may exchange
documents and context with harnesses, while Maisternia remains responsible only
for defining, rendering, validating, and installing the integration settings.

## Implementation Status

Implemented:

1. First-class, versioned preset objects under `config/presets`.
2. Workflow/pipeline DAG data with phases, entry phases, conditions, branches,
   and explicit loops.
3. MCP, command, prompt, skill, hook, settings, and provider-target sections
   whose values reference managed manifest resources.
4. Preset create, copy, metadata edit, delete, list, show, validate, plan,
   render, and apply commands.
5. A Presets TUI backed by the real library and per-preset plans, with guarded
   apply and explicit conflict decisions.

Next:

1. Add structured CLI and TUI editing for preset contents and DAGs.
2. Add provider-configuration inspection views for existing Claude, Codex,
   Hermes, Antigravity, Kaji, and future harnesses.
3. Render broader provider-native commands, prompts, skills, hooks, MCP config, and
   settings from presets.
4. Improve structured settings merge and key ownership.
5. Improve render previews, conflict explanations, and drift explanations.
6. Keep runtime dispatch and live observation out of `maisternia`.
