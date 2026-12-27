---
name: work-handoff
description: Compile an approved plan for a fresh executor only when execution context will change.
version: 0.8.0
---

# /work-handoff - Compile a Self-Contained Execution Contract

When this invocation authors or revises document prose, read the installed
`readable-output` skill's `references/document-wording.md` and apply it before finalization.
Before requesting a human response to an actual document, use that skill's
**Document-bound human checkpoints** contract. Ordinary clarification does not
require a document, structural adaptation, or publication.

Routing gate (lazy): load `work-routing` only when `$ARGUMENTS` has a plausible explicit route, an active session route exists, or the exact `.maisternia/work-routing.json` or `${XDG_CONFIG_HOME:-~/.config}/maisternia/work-routing.json` exists. Otherwise continue locally without loading it. After loading, continue only with its cleaned task.

Prepare a fresh executor to run the approved task without relying on chat
history. A fresh executor may be a different agent, provider, worktree, or later
session. When the same agent continues in the same session, the approved plan
is already the execution contract; do not require a handoff.

Input:

`$ARGUMENTS`

For Factory handoffs, use `composition-control`. Carry the accepted graph,
`human_checkpoints`, exact decision references, completion and publication
scope, current and next actions, transport and saved close choices. Revalidate
their sources on resume. Do not introduce a standalone plan approval or
change the executor. The accepted graph controls the gates below.

For standalone work require an accepted definition, approved direction when its conditional gate
applied, human plan decision, approved plan, and sufficient acceptance contract.

Compile:

- goal and scope;
- repository rules;
- affected-system design, ownership boundaries, and responsibilities;
- current and proposed implementation composition, including representative code
  responsibilities and relationships required by the executor;
- material pattern decisions, including established or proposed status,
  participants, purpose, constraints, and tradeoffs;
- material interfaces and cross-component contracts, including important data
  and control flow;
- ordered tasks;
- acceptance contract;
- approved test portfolio, existing evidence, dispositions, value, cost and
  residual risk, with materiality and discretion boundaries from the plan;
- verification commands;
- guardrails and approval boundaries;
- fixed decisions, open decisions, and permitted executor discretion;
- retry, parking, and stop behavior;
- worktree and branch;
- progress and event locations.

Include the selected progress artifact path, the project document map, affected
document updates, and the current completed and remaining work. Link to the
latest summary rather than copying a second mutable progress record. Saved
context is not approval. Apply the installed `readable-output` skill's
`references/task-context.md`. Require the fresh executor to revalidate task identity,
repository state, verification evidence, and exact-revision decision references
before selecting the first unfinished task. A stale or missing reference returns
to the existing evidence or approval gate. Refreshing the summary does not
change this handoff's immutable execution contract.

The handoff may summarize but must not expand scope, weaken evidence, or alter
the approved plan. A material change invalidates approval and returns to plan
review and human decision. Otherwise the handoff is immutable during a run. If
a criterion is wrong or impossible, park the task and report the issue instead
of weakening the contract.
