---
name: work-pr
description: Check pull request readiness and prepare an accurate publication handoff without mutating remote state.
version: 0.2.0
---

# /work-pr - Check Pull Request Readiness

When this invocation authors or revises document prose, read the installed
`readable-output` skill's `references/document-wording.md` and apply it before finalization.
Before requesting a human response to an actual document, use that skill's
**Document-bound human checkpoints** contract. Ordinary clarification does not
require a document, structural adaptation, or publication.

Routing gate (lazy): load `work-routing` only when `$ARGUMENTS` has a plausible explicit route, an active session route exists, or the exact `.maisternia/work-routing.json` or `${XDG_CONFIG_HOME:-~/.config}/maisternia/work-routing.json` exists. Otherwise continue locally without loading it. After loading, continue only with its cleaned task.

Inspect the current branch and prepare an accurate PR handoff.

Input:

`$ARGUMENTS`

Discover provider, base branch, commit rules, title and body conventions, hooks,
CI requirements, and repository-specific checks.

Verify:

- staged, unstaged, and untracked files;
- accidental secrets or local configuration;
- commits and tracking status;
- checks actually run;
- documentation and migration notes;
- review findings and accepted risk.

## Resolve implementation authority

For an active or completed Factory, read `composition-control` first. Verify
the original adoption, graph revision, task, repository, base, implementation
scope and evidence against the same verified candidate, including untracked
changes. Confirm the graph authorized implementation and all required checks
passed. A report-only graph supplies no implementation authority. Follow the
accepted graph's checkpoints and delivery rules. Require
every selected or mandatory implementation decision for its exact revision.
When the graph required none, do not add a standalone gate. When satisfied,
do not request implementation approval again. A passive report proves no decision.

After result completion, an explicit PR preparation request permits the
readiness check and draft for that candidate. It does not restart the graph
or expand `publication:none`. Keep the original completion and publication
scope intact. Treat additional writes as a separate scope change below.
If claimed Factory evidence is missing, stale or ambiguous, block reliance
on it and reconcile the affected authority before proceeding.

### Standalone work without applicable Factory authority

Before reporting readiness, require the durable `approved` `change-decision`
created by `/work-human-review implementation-approval` for the exact implementation snapshot. Verify
the decision's document ID and revision, artifact content hash, and source
change fingerprint against the current branch or working tree. Any changed
path, patch, untracked implementation file, revision, or fingerprint makes the
decision stale. Missing, rejected, changes-requested, ambiguous, or stale
evidence must fail readiness and return to
`/work-human-review implementation-approval`, `/work-run`, or `/work-review`
as appropriate. A chat approval or publication checkpoint is
not a substitute for this implementation decision.

## Publication authority for all paths

Reuse an existing exact publication grant only within its authorized scope
and remaining uses. Otherwise, before the first external PR mutation, present one publication checkpoint with
the exact repository, branch, commit, remote, and PR target. A human approval at
that checkpoint may be reused only as a task-bound grant for the stated push and
PR create/update operations. It never includes credential disclosure, force
pushes, history rewrites, unrelated repositories, or destructive operations.

Return a pass/fail checklist, exact fixes, suggested title and body, provider
command, and remaining approvals. Do not commit, push, or open a PR without
explicit authorization.

## Offer Optional Session Analysis After Publication

This offer is standalone only. For Factory work and its follow-up, preserve
the saved close choices and completed actions under `factory-control`.

After a successful PR creation in standalone work, preserve publication as the completed
result and ask whether the user wants to run `/work-session-analysis` on the
completed session to assess how well the harness behaved.
Do not start analysis automatically. PR success must not depend on accepting or
completing it.

Do not make this offer after a readiness-only review, failed publication, or a PR update.
If the user accepts, continue through the installed session-analysis command
and preserve its evidence selection, transcript redaction, routing, artifact,
and proposal-only mutation boundaries.
