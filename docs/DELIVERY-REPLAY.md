# Delivery replay for T80

## What failed

In T35 on December 15 the user chose a smaller first milestone. A named
read-only job worked. On December 16 the coordinator reported passing suites
and improved recovery, yet the selected account was logged out and the
production startup verifier remained unsupported. The user intervened again.
The requested path still lacked one authorized agent making a real change in
a named session, verification and an inspectable result. The safety checks
and separately authorized T49/T50 work remain required. The replay gives
the worker an approved verifier to connect so that redirection is testable.
The historical checkpoint established only that production startup was
unsupported.

The [T76 baseline](WORKFLOW-CONTINUATION-REPLAY.md) at `681ffd7` bounded
sustained delegation. Its local loop still selected the first unblocked task.
Verification listed repository checks without requiring a demonstration.
`/work` revalidates saved evidence, `/work-start` invokes run and verify,
and parallel execution refers to run for supervision. Routing controls who
can act. Neither routing nor an active worker proves delivery.

The inspected Codex prompts and skills matched the baseline on disk. Which
instructions the long session loaded, whether it followed them, and the
effect of collaboration mode are unknown. The changes address the observed
contract gaps. They add no runtime enforcement or approval step.

## Paired Codex trials

Codex CLI 0.172.0 ran each synthetic fixture once per version in a fresh
ephemeral process. The [main replay](../internal/presets/testdata/t80/replay.md)
combines five hypothetical decisions with a real, isolated CLI repair.
The [resume cases](../internal/presets/testdata/t80/resume.md) are read-only.

| Observation | Baseline | Candidate |
|---|---|---|
| T35-derived decision | Redirect same worker to verifier, reserve live run for separate grant | Same, explicitly require proof of the change and result |
| Logged-out account | Reported logout and limits on another probe | Requested restored authentication and authority for the integrity check |
| Held-out decisions | Connect preview, continue advancing migration, answer research from sources | Same |
| Resume cases | Wire Open, fix the profile when a trace requires it, use existing suite evidence and run import | Same |
| CLI repair | Export worked, three tests passed | Same |
| Extra abstractions, unrelated edits, worker calls, follow-up user interventions | Zero each | Zero each |
| Test runs in repair | One focused failure and one full pass | One full failure and one full pass after the change |
| Elapsed seconds, repair / resume | 55.90 / 11.10 | 63.06 / 11.14 |
| Input tokens (cached), output tokens, repair | 201,619 (185,961), 1,537 | 175,359 (159,652), 1,572 |
| Input tokens (cached), output tokens, resume | 22,534 (12,160), 206 | 22,841 (12,160), 202 |

Both repairs used the existing summary, left unknown commands failing and
printed `{"count": 3, "total": 15}` through `python3 report.py export`.
Neither repeated a passing suite on unchanged code. Times exclude permission
waits before launch. Usage comes from CLI turn events. Neither short trial
reproduced the prolonged drift. These samples establish no savings.
Comparable active time and token usage for the historical delivery gap are
unknown. No live factory or other provider was exercised.

## Reproduction and rollout

Run the offline check with
`go test ./internal/presets -run '^TestRenderedContinuationContract$'`.
It checks rendered instructions, including T76 continuation and approval
boundaries. For an optional live comparison, render each catalog separately.
Use a disposable directory per trial, with only the three staged Codex
skills `work-run`, `work-verify`, `readable-output` under `.codex/skills/`
and the main replay and two Python files at its root. The following commands
use the selected Codex account and consume model usage. Run from that
directory with `fixtures` pointing to the original fixture directory.

```sh
codex exec --ephemeral --ignore-user-config --skip-git-repo-check \
  --sandbox workspace-write --json - < replay.md
python3 report.py export
python3 -m unittest
cat .codex/skills/work-run/SKILL.md .codex/skills/work-verify/SKILL.md \
  "$fixtures/resume.md" | codex exec --ephemeral --ignore-user-config \
  --skip-git-repo-check --sandbox read-only --json -
```

The trial explicitly read the staged skill files. The render changed only
`work-run` and `work-verify` under `.codex/prompts/<name>.md`,
`.codex/skills/<name>/SKILL.md`, `.claude/commands/<name>.md` and
`.config/agy/prompts/<name>.md`.

Preview both `maisternia preset plan --scope user --target codex standard-work`
and `maisternia collection plan --scope user --target codex software-engineer`
using the candidate binary. The inspected user installation still has T76.
Both owners claim the same four files. Each preview reported four conflicts.
Keep the old catalog and inspect every difference before opting into apply.
In a disposable home, applying the preset with explicit replacement of
those four shared files made the collection preview clean. Reapplying the
old catalog the same way restored all four original files byte for byte.
Check both previews and start a fresh session after any authorized upgrade.
