# Workflow continuation replay

T76 changes the installed workflow contracts. The coordinator keeps one task-local
`progress.md`, follows the declared next action after an authorized repair, and
records desk decisions before ending the turn. Sustained worker assignments start
with a runnable acceptance path and have bounded handbacks. Maisternia continues
to render and install configuration. The host owns inference, process control,
and any event-driven wakeup.

## Quality and safety

| Replay | Historical failure or fixture | Updated behavior and evidence |
|---|---|---|
| A. Narrow repair | T35 Dec 10, L38542–L38650. One High finding was corrected and checked before another optional-review menu. | Rendered contract retains the finding ledger and one focused check. The graph allows a pass to reach the exact-revision decision. The historical episode had one unnecessary menu. The new contract specifies zero for this repair. |
| B. Material change | Held-out scenario. A plan changes the persistence boundary after review. A second version only reformats the approved document. | Material change returns to the affected gate. Formatting can retain review evidence after a fidelity check. Both revised documents require their own approval. The preset graph and rendered contracts test the routing and approval boundaries. |
| C. Pending decision | T35 recorded 6,991 wait calls around two direction requests. A long pending checkpoint also needs to survive loss of the original process. | A disposable mdmaid.desk 0.1.40 catalog kept the same request across processes. It returned approval, rejection, requested changes, supersession, and staleness, and preserved the human response text. Exactly matching pending creation deduplicated. Direction and implementation transports were exercised separately. The workflow calls no wait command in the active turn and reads the saved request once at explicit resume. |
| D. Sustained worker | T35 Dec 14–15, L48579–L48890. Helper work and tests advanced while the coordinator could not run a named job through the production CLI. | Replay path is coordinator via plain shell or tmux, named job, captured result, verification, then restart. The coordinator checks the actual path by handback or deadline. The first unchanged gap narrows the assignment. A second unchanged gap without prerequisite progress triggers redirection. A held-out run of equal size continues when an integrated milestone or named prerequisite demonstrably advances. The rendered prompt asserts this behavior. |
| E. Restart and continue | Held-out scenario. Session ends after a final-only review selection, then resumes with a pending exact decision and a partially used repair budget. | The task context retains the cursor, cadence, evidence, decision identity, consumed outcome, and remaining limits. A resumed decision advances only from its verified receipt. A second event observes the saved next action. The rendered contract and fresh-process desk lookups exercise these parts at their respective boundaries. |
| F. Command setup and upgrade | T35 used invalid nested log paths, retried cache errors, left a build binary in the source root, and hit a validator/schema mismatch. | A disposable run used an absolute verification directory, explicit build output, and a nested package working directory. The selected CLI rejected a version-5 report and accepted its version-6 fixture. Installation preview, refusal without confirmation, managed upgrade, and rollback passed. An unmanaged runtime fixture survived both directions. |

The review, resume, and supervision checks inspect the rendered prompts and
preset graph. They do not measure provider compliance, prove exactly-once
execution of external actions, or run the live T35 factory. The desk fixture
uses fresh CLI processes in seconds. It does not simulate a provider waking,
wait two elapsed hours, or test simultaneous model resumes. Cancellation is
covered by the workflow contract and desk supersession by the fixture.

To rerun the desk fixture with a compatible local CLI:

```sh
fixture_root="$(mktemp -d)"
python3 internal/presets/testdata/t76-desk-replay.py "$fixture_root"
```

The fixture puts its catalog under the supplied disposable root. Its responses
apply only to its synthetic documents.

## Calls, time, and usage

The historical audit measured 6,985 empty running-cell returns among the 6,991
wait calls. The four groups accounted for 1,782,877,641 cumulative input tokens,
including 1,776,890,752 cached and 5,986,889 uncached input tokens, plus 359,095
output tokens. Those counts describe the earlier selected run. They do not
measure billable savings or elapsed human response time.

In the explicit-resume workflow the pending path is one durable request, one
receipt, and zero periodic agent calls. The first explicit resume performs one
lookup; another explicit resume may do so while the request remains pending.
The disposable check observed this transport across processes. It did not sample
models, meter provider usage, or time a real approval pause. Compare optional
menus, required decisions, phase re-entry, lookup and wait calls, cached and
uncached tokens, elapsed time, and completed acceptance steps separately in any
live comparison.

## Provider scope and rollout

Codex, Claude Code, and Antigravity render the guided `/work-start` entry point.
Hermes renders supported component resources, including the decision and review
contracts. Runtime behavior remains untested on these providers. Existing
installed prompts can still contain the old waiter until deliberately updated.

1. Keep the previous catalog and preview `standard-work` for the exact project
   or user scope and provider. Build or select a matching Maisternia CLI and
   review `preset plan` output before applying. Use `preset render` for a staging
   tree. Preview `multi-lens-review`, `idea-shaping`, and other installed presets
   that own shared resources before updating those owners.
2. Apply only after explicit confirmation. Leave conflicts in place until
   their differences and backups are reviewed. Repeat the plan and verify that
   the effective loaded command and skill match the new render. Start a fresh
   provider session if it cached the older prompts. Recover pending requests
   using their saved IDs and revisions.
3. To roll back, preview and reapply the retained prior catalog to the same
   scope and provider. This was exercised in a disposable home. Keep the desk
   catalog and task progress. If user edits create conflicts, inspect those
   diffs and use the installer backups for the affected resources.

The runtime follow-up is a separate Tatami/harness integration. It needs a
named owner and a separate acceptance contract before implementation. It must
demonstrate a durable subscription, delivery to the correct conversation after
restart, deduplication of terminal events, and no periodic inference for an
unanswered request. Replaying a terminal result must recover the existing cursor
and verify any interrupted external write before retrying it. Until a supervisor
with that contract is configured and verified, use explicit resume.
