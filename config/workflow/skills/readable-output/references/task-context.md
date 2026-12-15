# Task Context

Load this reference when saving or resuming task progress. It defines a compact
local summary and its safeguards. It does not grant workspace-write authority,
change approval gates, or require automatic publication in mdmaid.desk. Direct
read-only phases return evidence to a writer with existing artifact authority.

## Persistent task summary

The coordinator maintains one task-local Markdown file so work can continue in
another session. Use an explicit progress artifact path when supplied. Otherwise
use `.agent-runs/work/<task-id>/progress.md` in the dedicated task workspace.
Choose a stable task ID from the ticket or task branch. Use only letters,
digits, hyphens, and underscores in the directory name. Verify the file's task
identity before reuse and confirm that it belongs to the same task. If the
identity differs or is ambiguous, preserve the existing file and select a distinct
task path; ask only if task selection is
unresolved. Report the chosen path so the human can supply it in a new session.

After Git preflight, create or refresh the file from observed evidence. Update
it after each completed phase, after each completed implementation step, before
pausing, and before context compaction when the harness gives advance notice.
Keep the latest complete summary rather than an appended transcript. A sudden
interruption may leave it behind current work; recovery must inspect the actual
repository. The coordinator writes summaries of read-only phase results outside
those phases. `/work-brief` and `/work-scout` retain read-only authority.

Keep this compact field set; use links instead of copying plans or source bodies:

```text
Task identity: task ID, repository, base, branch, worktree, updated UTC time
Goal and scope: requested outcome and exclusions
Current phase: status and why
Next action: one named next action, its authority, prerequisites, and required human stops ahead
Active review: review episode ID, target and revision, selected cadence/disposition, finding ledger or report reference, repair authority, remaining limits
Pending decision: semantic mode, document and request IDs, revision, artifact hash, status, and consumed outcome if any
Delegated delivery: runnable acceptance path, latest evidence and remaining gap, next inspect-by checkpoint and remaining limits
Project document map: relevant sources, sections, status, and unresolved conflicts
Decision references: artifact paths, revisions, content hashes, and decision receipts when available
Constraints: safety rules and permitted executor discretion
Completed work: observed results and changed files
Remaining work: unfinished steps and blockers
Verification evidence: commands, results, evaluated revision or working snapshot, and safe log paths
Failed approaches: concise causes worth avoiding
Open questions: unresolved facts and human decisions
```

Record unavailable evidence as `unknown`. A summary is not approval or a new
execution contract. Preserve references to the approved plan, any required
direction, and exact-revision decisions. Do not invent receipts or reproduce
credentials, tokens, personal data, private configuration, raw logs, transcripts,
or sensitive source bodies. Screen and redact before writing. Keep the file out
of commits by default; use the repository's local ignore mechanism within the
available write authority. Do not commit it or publish it automatically.
Maisternia project-scoped configuration apply installs a project ignore rule
for `.agent-runs/`. User-scoped installations do not cover project ignore rules;
check the selected repository before saving. Git ignore rules do not untrack
previously committed files.

Validate the destination within the permitted task workspace. Reject path
traversal, symlink destinations or ancestors, and unrelated task files. Use a
same-directory temporary file and atomic replacement for updates. Recheck the
existing file before replacing it and stop on concurrent changes; atomic writing
alone does not prevent lost updates. One coordinator owns the file. Workers
return evidence to that coordinator instead of writing competing summaries.
If writing fails, preserve the previous file and report that saved progress is
outdated; do not claim a successful checkpoint. This file is a harness-authored
task artifact, not a Maisternia runtime database or approval queue.

On resume, read the selected summary and revalidate task identity, worktree,
branch, current files, repository instructions, relevant documents, verification
evidence, and referenced artifacts and decisions. Follow the existing Git
preflight and readiness rules. If evidence is missing or stale, inspect the
affected work or return to the unmet gate. Do not infer approval or completed
work from the summary. Check the actual work and any external receipts before
retrying an interrupted action. Continue from the recorded next action once
its prerequisites still hold. Preserve unrelated edits and completed evidence.
Do not replay an external write from a recorded command alone.
For an older summary, reconstruct only what the original evidence supports.
Leave an unproven choice or decision pending.

## Continuation after a revision

Keep the selected review episode and its finding ledger after an authorized
narrow correction. Record the revised target and run the affected consistency,
acceptance, or regression check within the episode's remaining limits. If it
passes, proceed to the declared next action. A residual finding blocks the
affected gate when required and follows the review exit contract.

For formatting-only changes, check semantic fidelity and retain unaffected
review evidence. A changed revision requires its own exact-revision decision
where required. Reusing review evidence does not transfer approval. A stale
decision request alone says nothing about the validity of the review.

For material invalidation of scope, evidence, obligations, or accepted risk,
identify the affected phase, retain unaffected work, and return to the closest
gate that can resolve the change. Present a new optional-review choice only
when the prior selection no longer covers the changed target or the human
explicitly chooses a new pass. If materiality cannot be established, resolve
the affected evidence before treating the previous review as sufficient.
