# Composed workflow contract

Maisternia validates and installs `composed-workflow-v1` proposals and the skills
that an AI coordinator uses to carry them out. The coordinator chooses the
workflow and its next useful action. Factory prefers Tatami and can run in
the current interactive harness when managed execution is unavailable.
Proposal validation grants no permission to run work.

## Read-only validation

```sh
maisternia workflow validate-composition proposal.json
maisternia workflow validate-composition --repo /path/to/catalog proposal.json
maisternia workflow validate-factory factory.json
maisternia workflow preview-factory factory.json
maisternia workflow catalog
maisternia workflow factory-policy
maisternia workflow validate-factory-policy policy.json
```

Exit status is 0 for a structurally valid proposal, 1 for an invalid document or
catalog, and 2 for invalid command usage. The installed/embedded catalog is the
default. `doctor` compiles the schema offline when present. No command in this
group adopts a graph, creates a task, launches an agent or modifies a Home.

Use `preview-factory` to show the user the proposed DAG before approval.
The command validates the proposal against the selected catalog and checks
the managed policy digest. It shows the named workers, dependency edges,
approval stops, allowed effects, checks and publication scope. The graph
digest identifies the DAG and its pinned control policy. The binding digest
identifies the executor, environment and delivery choices. A change to the DAG can
leave the binding digest unchanged. Compare both when reviewing a revision.

The preview runs offline, so it cannot verify installed skill bytes on the
execution host, confirm a qualified agent route or record consent. Show the
selected executor, scope and limits with the preview. For managed execution,
also show the exact run contract. Tatami verifies it before launch.

## Composing work from reusable graphs

Factory policy revision 3 requires a version 1 `work` declaration inside
`composition.graph`. Its contents contribute to the graph digest. The
coordinator compares that declaration with the request before adoption.
Structural validation cannot detect a finding left out of the source list.

| Field | What to declare |
|---|---|
| `findings`, `exclusions` | List source IDs. Cover each with a unit or explain why the run excludes it. |
| `units` | Give each unit a stable ID, scope, findings, dependencies, current or deferred detail, promised exits and allowed effects. |
| `activities` | Identify the leaf node and its enclosing call sites in order. List covered units, role, input addresses and exits. |
| `decisions` | Bind the selected checkpoint to covered units and exact output addresses. Leave the list empty for a run without stops. |

Compare one delivery with smaller units. A recovery feature might have
four acceptance criteria covering identity, shell, agent and workspace.
If every step implements or checks the same combined feature, keep one
delivery and list those criteria. The preview shows the assessment's
completion criteria and flags current units that share all activities,
decisions, effects and exits without unit dependencies. This advice never
changes the graph, rejects a proposal or adds an approval.

Split work when smaller steps clarify dependencies, reduce complexity,
isolate risk or let someone verify or accept a result independently.
For example, verify a data migration before releasing a dependent reader.
Keep the requested planning depth and incremental delivery boundaries
even when a shared roadmap covers many findings.

Two independent calls to the same subflow can produce
`a/plan` and `b/plan`. The activity for the first uses `path: ["a"]` and
`node: "plan"`. One selected checkpoint can cover both. A shared roadmap
can instead have one output covering both units. Static paths name the loop
once. Evidence for a specific iteration adds its one-based iteration label.
These addresses identify graph invocations and have no filesystem meaning.

The preview shows proposed exits, shared activities and route requirements.
Check each requirement against the actual executor before promising it.
A fork allows independent work. If simultaneous execution is essential,
declare that capability separately. Report any gap by unit and path.
Keep a planned outcome separate from a completed one. For example, if a
dependent fix requires a verified predecessor, hold it until verification
evidence matches that candidate. Require a commit receipt only when the
user separately authorized that exit.

## Phase readiness

`workflow check-readiness [--repo <dir>] <factory.json> <request.json>`
compares supplied evidence with the managed preparation resource. The
[schema](../config/schema/composed-workflow.schema.json) defines
`phase_obligations`, `readiness_request`, `phase_evidence` and `node_evaluation`.
The command validates the graph and checks the managed policy and catalog
before evaluating a request. Both entry points are read-only. Try them with
the synthetic cases from the repository root.

```sh
cases=internal/workflow/testdata
go run ./cmd/maisternia workflow check-readiness --repo . "$cases/readiness-scoped-factory.json" "$cases/readiness-scoped-release.json"
go run ./cmd/maisternia hook check-readiness --repo . "$cases/readiness-scoped-factory.json" "$cases/readiness-release.json"
```

The first request returns the release snapshot. The second tries an older
request on the current policy and exits 1 with a policy gap.
Exit 0 means the supplied evidence satisfies the check. Exit 1 also covers
invalid inputs. Exit 2 indicates usage. JSON results include `schema_version`,
`ready`, `gaps` and optional `inputs`. Each gap identifies a `role`, a
`status` of missing, stale or unknown, the `cause` and the corrective `next`
action. Limit the request to 256 KiB and 64 evidence roles. Use opaque local
references and synthetic data in tests.

### Build the request

Use [scoped readiness](SCOPED-READINESS.md) for version 2 request fields
and digest construction.

1. Select the preparation node, call path, occurrence, units and role. Use the current task
   subject, complexity, semantic input digest and candidate digest. Include
   the evaluated complexity rationale in the semantic inputs. The coordinator
   resolves the accepted sources. The offline command cannot authenticate them.
2. For `release`, qualify task, run, workspace, reports, cache, journal and
   transport access. Record confirmed display access or deferred sync.
   Supply the brief, required predecessor roles and applicable analysis
   results. Discovery uses the assess contract. Direction and plan each use
   their own contract for lanes, coordinator synthesis (`<id>-synthesis`)
   and output. A single source can satisfy several evaluated roles.
3. For each role bind a distinct immutable result and evaluation reference in
   `evidence_refs`. Use the managed policy digest, backend profile digest,
   resource digest as `check_recipe_digest`, current task, root, generation,
   graph, subject, semantic inputs and candidate. Require an accepted evaluation
   with a passed predicate named for the role. Workers supply agent and
   conversation identities. The coordinator supplies inline assessments,
   synthesis and outputs. Attach an evaluated reason reference for reuse or
   skip. Keep the reason separate from results, evaluations, document IDs
   and readiness bindings. Small tasks can exclude direction and inapplicable analysis with
   `inapplicable` passed. A selected output still requires the document.
   Identify each source by its own node and call path. The owner authenticates
   the evaluation against the original source.
4. Before writing, freeze the release snapshot and exact role-to-result map. Use owner
   history positions for `accepted_at`, release `at` and `created_at`. Each
   input must have been accepted before release. The result must follow
   release and precede its own acceptance. Lanes bind the phase prerequisites,
   synthesis also binds the lanes, and the document also binds synthesis.
   Late reports cannot repair a premature output. Preserve accepted inputs
   and prepare the affected revision under the original allowance.
5. For `result`, include the output, its resource acceptance predicates and
   the original release. Bind each document ID in the evaluation and compare
   its revision, digest and depth with the current source in `current`.
   A qualified evaluator must inspect the content and record `readable` passed.
   The offline check cannot infer substance from headings or a digest.
   Check cited sections for cause, current and proposed behavior, rationale,
   tradeoffs, risks, tests and a visual or its omission rationale.
6. For `checkpoint`, supply the selected checkpoint and one result bundle per
   declared output, up to 64 within the same 256 KiB request. A missing,
   duplicated or stale output blocks the shared decision. Preserve other valid
   outputs and repair the gap. Bind approval to the exact decision digest.
   Only its original decision mechanism can grant approval. With no stop,
   deliver passively after the result check.

### Compatibility and enforcement

Policy revision 3 pins preparation descriptors and skill bytes together.
It requires scoped version 2 evidence on both entry points. Use
`validate-factory` for historical structure. Replacing the policy digest
alone cannot upgrade an old proposal.
Existing v1 proposals remain structurally inspectable. Resume each saved run
on its original policy and journal. If pins are unavailable, block affected
effects for reconciliation. A same-root rename may use evaluated reuse with
the owner's retention reference and the new graph digest in `retained_for`.
It cannot transfer a human decision or reset limits. Activate new owner
enforcement only after Tatami verifies the same synthetic cases at adoption,
release, acceptance, direct submission and checkpoint exposure. Owner-side
source verification remains separate. Roll back catalog and policy together.

## Choosing a Factory executor

Both Factory entries use the same selection procedure. The coordinator
checks Tatami before launching any work. If the owner cannot support the
requested workflow, the coordinator offers the same DAG on the current
harness when its built-in tools can satisfy the task. The user approves the
route and DAG together. The offline CLI displays the choice made by the
coordinator and never probes the user's Home.

| Proposal | Requirements and behavior |
|---|---|
| `factory.executor` omitted or `"tatami"` | Require `composed-execution-v1` and `factory-v1` in the assessment and on the owner. Preserve the original managed approval and recovery rules. |
| `factory.executor: "native"` | Declare the actual harness needs, such as `native-subagents`, instead of the two Tatami runtime capabilities. Pin the current harness profile. Record the user's verified decision in the session and use built-in subagents or verified same-provider Tatami children. No managed contract reference, qualification canary or Tatami-only resource is valid here. |

Show the initial DAG in the launching chat. Ask the user to approve the
displayed workflow and scope. Name the pinned skills, actual commands,
worker assignments, reasons, parallelism and repair limits. The offline
preview maps resource IDs to catalog names only when their digests match.
The coordinator supplies any additional harness-specific command details.

For example, to propose automatic retrospective analysis and leave the
worktree in place, use a verified tracker ID in the offline preview.

```sh
maisternia workflow preview-factory --retrospective run --cleanup skip \
  --improvement-target tatami:maisternia proposal.json
```

The tracker ID is a label for a destination resolved by the coordinator.
Omitting it keeps findings as drafts. Preview flags describe the proposed
session behavior. They do not change the Tatami digest or grant write access.

Resolve retrospective and cleanup separately before approval. Prefer explicit
task instructions, then saved preferences. Both preview flags default to
`skip`. Only an explicit `ask` leaves a question at session close. Combine
unresolved choices once, save the answer before effects and honor
`keepEverything=true`. On resume, reconcile existing receipts and finish
missing bookkeeping without repeating a settled question or effect. A
cleanup choice alone grants no destructive authority. When authorized,
file deduplicated actionable findings in the agreed tracker, normally the
Maisternia project for skill improvements. Keep a draft if filing fails.
Inventory last and retain anything unfinished or outside explicit authority. Keep the exact digest with the coordinator.
A Desk document is only needed for initial approval when explicitly requested
or required. An existing pending decision keeps its original channel.

Carry the approved graph, checkpoint list, completion and publication scope,
candidate and decision evidence through every phase and handoff. An empty
checkpoint list leaves independent AI checks and repairs in place. It does
not open optional human review menus. A selected stop still requires the
exact revision. Report host permissions, scope changes, close choices and
execution blockers separately from review stops.

After a completed result, an explicit `/work-pr` request may reuse the
same candidate's verified Factory implementation authority. Verify required
decisions and checks. Keep `publication:none` intact and obtain separate
authority for external changes. Standalone work retains its implementation
approval gate. See [change review](CHANGE-REVIEW-GATE.md).

For a replacement or repair that requires fresh approval, default to a
readable mdmaid.desk plan decision. Explain the failed checks, proposed fixes,
remaining limits and verification. Verify the exact revision and proposal on
resume. This adds no stops to an approved DAG.

For a native proposal, the coordinator first checks `tatami work factory inspect`
in the target workspace. On supported plain DAGs, Tatami orders one ready
action at a time and journals its claim before handing it to the harness.
The harness launches the subagent, checks its evidence and feeds back receipts.
Before approval, check per-action producer requirements and the host's real
permissions. Prefer scoped result submission where Tatami advertises it and
the harness supports the claim-bound operation. For older versions use a
private `--stream` process only if the host permits repeated writes without
routine input prompts. Otherwise qualify `advance --receipt` with a writable
local journal and deferred sync. Stop before launch if no permitted route
qualifies. Aggregate read tools confer no result submission authority.

For a qualified stream, keep one process open between checkpoints.
Use repeatable `--report node=/absolute/path` arguments to preserve the selected
reports as their receipts pass. Use `--desk-workspace` for passive Desk
imports of every shareable output with a verified link and local text.
A report carries no approval request. The host still controls tool permissions.
A checkpoint or interruption still requires the normal
decision or recovery procedure.
An older binary or unsupported topology can use direct harness coordination
when permitted. Identify the selected method before approval. Keep that
method for the run. The [coordinator instructions](../config/workflow/factory-control.md)
describe the receipt fields and interruption rules.

### Display in the launching task

Invoking Factory starts local DAG preparation immediately. Show the proposal
in chat and obtain approval before dispatch. Use optional Tatami display
only with existing access. If saving would require a permission prompt,
defer the copy and keep the private journal. This also applies to progress
updates. Required execution permissions and approval checks still apply.

Check the installed Factory help and capabilities. A valid launching
handoff can support display when inspection rejects native execution for
an unsupported topology. Before approval, use the exact proposal and
handoff with `tatami work factory preview`. Verify the saved Home, task and
root and launching `Producer.Run` with `tatami work factory show --run <root> --json`.
Check the receipt even on exit 0. An unavailable context can mean that
another session owns the root. After a failed draft, reuse content only
with the requested fresh root and revalidate before approval. Preserve
the original binding on resume. Never transfer decisions between runs.

| Route | Expected receipt and follow-up |
|---|---|
| Executable preview | Require saved context and the exact inspection digest. Obtain approval before starting. Use sync for missed display updates. |
| Display only | Require saved context, `display_only=true`, no approval digest and no action. Keep the external coordinator's actual journal and approval channel. |
| Older client | Keep supported preview. If observe is absent, disclose deferred external updates. Never start a run to populate the display. |

For explicitly external coordination, use the supported observe command
without a snapshot to request a passive preview when an ordinary preview
would bind a native run. After real changes, send cumulative snapshots.

```sh
tatami work factory observe --input proposal.json --handoff "$handoff" \
  --observation progress.json --node implement --document "$report" --json
```

For example, this second event retains the first worker's result when
review begins.

```json
{"event":2,"state":"pending","nodes":[
  {"id":"implement","state":"passed","handle":"worker1","evidence":"report1"},
  {"id":"review","state":"current"}
]}
```

Check that the event and document were saved. Open the copied report from
the task. On resume, reconcile the last event with the coordinator's journal.
Retry identical data at the same event and advance the number only for new
facts. Display copies grant no authority or accepted evidence. Never replay
dispatch for a failed copy.

For Tatami-coordinated work, named workers appear beneath their parent
in Sessions. Link selected Desk documents with `--desk-url` and
`--title` on preview or sync. Passing a selected phase document copies its contents
into Links / Documents so a temporary source path can disappear. The journal
can live separately from the task Home. Outside Tatami these views are
optional. A failed copy leaves the approved execution and receipts intact.
Use `tatami work factory sync` to catch up without starting a worker.

For a paired journey test, use a disposable Home, synthetic launching
handoff and fresh root. Record the exact builds. Open the task before
approval and check one proposed workflow, its goals and the optional
repairs under review. Return to the tree after opening a goal. Confirm
there is no claim. Send external progress with a screened report, open
the saved copy after removing the disposable original and return to the
same task. Resume from the saved event and retry the identical snapshot.
Check that the revision and report count stay unchanged, then advance
with the next cumulative event. Repeat capability discovery with a client
that lacks observe. Record unsupported interactions separately.

The default change recipe includes `work-human-review factory-report`
between verification and the closing brief. It explains behavior, fixes,
remaining risks and evidence, then includes the complete screened native
diff. A passive report uses Desk's `change-review` viewer without a decision.
An explicit change checkpoint uses a single decision document instead.
Independent technical review remains a separate optional phase.
Coordinators group related checks and reuse the qualified transport for task updates.
Host permissions still apply to the coordinator and its workers.

The optional `factory.permission_profile` selects supervised host prompts,
a local journal in a private directory, or an isolated sbx/devcontainer
workspace. Existing plain proposals retain supervised behavior. The preview
checks CLI availability without starting a container. The coordinator must
verify the actual environment and permissions. The native Tatami protocol
accepts only the plain profiles.

For native execution, `factory.worker_mode` defaults to `subagent`. Use
`session` for ordinary, authorized named Tatami tmux children on the same
task and workspace. Native subagents remain accessible in their provider's
parent session. A verified Tatami child opens directly from the tree.

The optional `factory.repair_path` identifies an independent review and an
ordered list of conditional write/recheck pairs already present in the DAG.
The preview shows each trigger. A clean review skips unused pairs, and an
unchanged or repeated failed candidate stops the run. See the
[repair binding and limits](../config/workflow/factory-control.md#automatic-repair-on-the-serial-tatami-route).

For example, a coordinator can propose a native repair agent, a selected
checkpoint and an independent verification job. After approval it spawns the
agent, records the handle, checks the result, pauses at the checkpoint and
then runs the agreed checks on the same patch. It retains progress in the
session. Native execution has no Tatami recovery or enforced spend cap.
Required isolation, permissions, mandatory reviews and publication restrictions
still apply. External automated model calls retain their own eligibility rules.

Keep existing runs on the approved executor. An ambiguous launch needs
reconciliation on its original route. Only a confirmed pre-dispatch
availability failure can lead to a replacement preview, and the changed
binding requires fresh approval. A denied action or exhausted budget cannot
trigger fallback.

The [schema](../config/schema/composed-workflow.schema.json) defines a strict
proposal with assessment, pinned resources, control policy and graph. An optional
contract reference identifies a decision/artifact to resolve at admission; it
cannot prove acceptance. `$defs/run_contract` defines its exact preserved draft:
one root/use, initial graph, embedded control policy and matching digest, pinned
resources/acceptance policy, scope/profile grants, expiry and finite lifetime
and model-spend limits. Estimated stopping requires explicit overshoot
acknowledgement; a parsed draft cannot establish eligibility or spend assurance.
The exact draft also pins the user's intent, constraints and completion criteria;
mutable task text cannot silently widen that scope.

The optional `qualification_scope` defines a separate synthetic canary draft.
It requires `intent: qualification`, the `qualification_canary` action and
`qualification_candidate` accounting. It pins the exact T49 selection, fixed
prompt digest and launch recipe. The envelope permits one call and one turn,
with no retry, graph revision, project scope, repair, publication or integration.
The total and invocation target must match and be at most 1,000,000 microUSD;
the deadline must be at most 120 seconds. These are validation ceilings, not a
spending grant or a guaranteed bill cap. The actual target still needs exact
human acceptance with acknowledged estimated overshoot and unproven accounting.
The control policy requires human graph adoption and no repeat or adaptation.

Before approval, capture the observed `provider_owned_auth` fact through the
owner source. Set `auth_source_digest` to SHA256 of that fact's UTF-8 `source_ref`.
This pins the observed native login, not a configured account label. Every later
capture and permit check must match this pin. Fresh evidence with the same login
can refresh its observation time; a changed authentication source needs a new
exact owner decision. The pin retains no raw account details or credentials.

This draft cannot establish a runtime qualification permit. Tatami must derive
that permit from the genuine current owner decision, verified native integrity,
fresh provider-owned authentication and the exact fixed launch boundary. A known
restricted tuple remains forbidden. The permit cannot authorize ordinary factory
workers. Qualification accounting retains any observed estimate but holds the
full reservation while accounting or process closure remains unproven. A reply
does not qualify whole-tree spending or every isolation condition. Normal factory
eligibility requires a separate source-based recomputation after evidence exists.
The shared validator supports this draft; the runtime qualification path remains
implementation work.

`$defs/node_evaluation` and `$defs/repeat_decision`
define separate captured-result and corrective-work proposals. Runtime consumers
must independently check source, ownership, binding, freshness, independence,
authority and available lifetime allowance before any effect.
Evaluations identify their producer as an agent, job or inline operation. Only
agent producers carry a conversation identity; command jobs and inline work
cannot invent one. The runtime must verify this producer binding at acceptance.

The [synthetic fixture](../internal/workflow/testdata/composition-v1.json)
illustrates a bounded repair/verification loop. Its resource digests and
identities are synthetic. It cannot resolve real resources or an accepted grant.

## Coordinator and runtime boundary

The implementation direction is coordinator-led. Branches, parallel paths,
joins, reusable subflows and repair loops remain useful ways to describe the
work. The coordinator selects and advances them through existing skills, under
the selected human or autonomous run contract. A general Go workflow scheduler
is not a prerequisite for the first usable execution route.

Tatami must still check authority, scope, current revision/generation, source
identity, effect claims, finite allowances and recovery for each supported
operation. A proposed prerequisite list or coordinator-authored artifact cannot
provide its own acceptance or independent verification. After loss, reconcile
unresolved effects before another dispatch; preserve the original evidence and
allowances. The installed [coordinator procedure](../config/workflow/composition-control.md)
defines continuation and evidence-driven repetition in one place.

The thinner route does not claim deterministic enforcement of the complete
workflow's branch membership, joins, nested loops or delegated step order.
Those relationships are coordinator-checked unless the selected owner explicitly
supports the corresponding machine checks. A run requiring an unavailable check
is unsupported. Preserve this distinction in graph previews and results; plain
execution and an effect ledger do not establish complete workflow compliance.

The existing graph schema, offline validators and experimental runtime code
remain preserved. Further graph-engine expansion, timed driver leases and a new
candidate storage system are deferred while the first production route is proved.
The Tatami development route now exposes a trusted, bounded, read-only plain/tmux
command job with a named same-task child. It is an execution primitive; coding
agents, model-spend assurance, candidate verification, isolated backends and PR
delivery require their own subsequent qualification.

### Bounded native primitive

In a Tatami build that supplies these commands, use
`tatami work composed plain-profile --json` to discover its compiled checkout
inspection recipe and exact profile pin. Discovery creates no Home or grant.
`accept-contract` and `adopt-graph` consume preserved references and an existing
genuine owner decision; request JSON cannot supply approval. `plain-step`
executes one explicitly selected flat job through the normal prepare/claim/native
journal. `plain-reconcile`, `plain-inspect` and `plain-stop` use the same scoped
owner and original target. Inspect the build's `work composed --help` for exact
input and revision/generation requirements. No arbitrary command, Go inline
phase, coding catalog, model or forge operation is enabled by this route.

The temporary-Home native source test passes dispatch, retained completion,
inspection of the same pane from a new process and replay without another child
or task completion. Its human response is simulated; it does not qualify a
genuine foreground approval journey. Its stop check replays an already-ended
result, so live CLI cancellation remains a separate proof obligation. This route
does not advertise full `composed-execution-v1` or `factory-v1` capability.

## Graph integrity

Node kinds are phase, branch, fork, join, subflow, loop and checkpoint. Sibling
dependencies form a DAG; repetition belongs in a structured loop body. Every
definition must contribute to a declared completion target. Branches inspect a
specified typed result and declare outcome routes; unknown results block or
use a declared recovery route. Unselected paths are skipped, not accepted.
The schema's join is `all_required_activated`, paired with a fork. A route that
claims machine-enforced joins must freeze actual occurrence membership,
including invocation and iteration paths. The thinner route must disclose that
the coordinator checks this relationship. Static reachability is not a runtime
success receipt.

Resources pin existing phases/skills or embedded subflows. Inputs and outputs
declare names and types; resolving a resource grants no capabilities/effects.
Subflow content digests bind the canonical body. Invocations remain under the
same task/root; recursive definitions are rejected. Actual agent/job phases
require a meaningful name. Inline phases create no additional process.

Loops declare purpose, evidence/result predicates for continuation and
convergence, selected repeat rule, deadline, maximum iterations and blocked or
failed exhaustion. Their predicates must refer to completion evidence. The
runtime must still require a verified RepeatDecision and reject repetition
without progress; static validation cannot establish that work made progress.

Limits are 1 MiB per proposal, 256 node definitions, 1,024 statically expanded
nodes, nesting depth 8, 64 fork arms, 20 iterations per loop, 4,096 lifetime
activations including attempts and 64 adopted graph revisions. Evaluation
proposals are at most 256 KiB with 64 evidence references. Effective runtime
limits are the intersection of contract, resource and runtime limits. Restart,
graph edits and retries never replenish lifetime allowances.

JSON is one value with no duplicate object members or unknown fields. Loading
requires valid UTF-8, enforces the size bound on both raw and canonical bytes,
and rejects nonregular/symlink files and oversize data. Schema loading uses guarded
catalog paths and cannot fetch external URL/file references. Diagnostics do not
print proposal instance values. Identifiers are references, not executable
expressions, filesystem includes or shell commands.

## Digests and authority

V1 canonical bytes are Go `encoding/json.Marshal` over a decoded JSON value:
sorted object keys, compact separators, JSON/HTML string escaping, no trailing
newline. Numbers are integral and restricted to the exact JSON integer range
where used for revisions/allowances. SHA256 is lowercase hexadecimal. Consumers
must reproduce these bytes; this is not a claim of RFC 8785 compliance.

The graph binds the control-policy digest. Revision 1 has no predecessor;
subsequent revisions require one. If an initial contract reference is supplied,
its Home/task/root, policy and initial graph digest must match. Source acceptance
and CAS adoption still belong to Tatami; a well-formed invented reference remains
an untrusted proposal.

## Human involvement and continuation

The [installed control contract](../config/workflow/composition-control.md)
defines graph preview/adoption, selected human checkpoints, stage delivery,
evidence reuse, finite repetition and visible current/next-node continuation.
Autonomous policies cannot hide a human adoption step, human checkpoint or desk
delivery. A revised filename or document alone does not restart review.

`standard-work` installs this contract and the schema for every target without
changing Preset schema v1. Phase wrappers use it only in a verified composed run;
their standalone workflows retain explicit decisions and ordinary guards.
Missing required Tatami capabilities block the managed route. No installer
apply, runtime installation or provider configuration change follows validation.

## Factory choices and resource catalog

`$defs/factory_proposal` wraps the shared composition with entry intent,
execution profiles, targets, integration pins, repair rules and delivery scope.
Both entries require human approval of the exact DAG before execution. Set
`human_involvement` to `supervised` and `graph_adoption` to `human`. Use an empty
`human_checkpoints` list for uninterrupted execution after approval, or add the
specific checkpoint nodes needed for this task. An explicit instruction to
skip optional review leaves repository requirements and exact candidate checks
in force. Earlier draft `mode` and `mode_bindings` fields are rejected. Rebuild
old proposals from their intended stops and get approval for the resulting DAG.
Backend choice is independent. Plain describes the
native host; the current isolated choices describe Linux workspaces. Validation
can represent Intel Macs and Windows ARM64 without claiming a qualified runtime.
PR review additionally pins an evidence reference and exact expected head.

The loader derives a hash of the factory metadata; `validate-factory` prints
that binding digest without reloading the input. Keep that digest with the
proposal. Tatami resolves `factory_policy_digest` against the managed policy
returned by `workflow factory-policy`, also referenced by `policy_ref`. The two
hashes cover different inputs. Structural validation alone does not establish
that a selected backend or delivery scope is available or authorized.
The installed [factory control](../config/workflow/factory-control.md) applies
the [executor rules](#choosing-a-factory-executor) to both
`/work-factory-start` and `/work-factory-pr-review`. Both stay read-only
when neither executor can meet the requirements.

`workflow catalog` resolves the managed
[resource descriptors and default compositions](../config/workflow/composition-catalog.json).
Each source is a manifest resource, read through the guarded catalog paths.
The output includes its SHA256 source hash and a resource hash over canonical
`{"contract": <unresolved descriptor>, "source_digest": <source hash>}`.
The unresolved descriptor omits `digest`. Changing source bytes or descriptor
semantics changes that pin. Catalog resolution is offline and cannot confer
effect authority. Runtime admission must compare the resolved full descriptor
against its trusted catalog and accepted grants.

The coordinator can consider other skills and commands exposed by the active
harness. The CLI catalog lists managed resources only. Offline validation can
check a supplied skill descriptor and its references, but cannot authenticate
a local installation or establish permission to invoke it. Execution requires
a trusted source for the selected bytes and effects.

The managed `implement` resource emits a typed `candidate`; `verify` consumes
that candidate through an explicit producer-node/output binding. Verification is
a non-model job independent of the candidate author. The runtime must resolve
the retained candidate bytes and evaluation, distinct verification target and
qualified recipe before execution. Compatible descriptors alone do not enable
a model producer or qualify a check.

Defaults are optional starting sequences for change, PR report and research
assessment. They are not executable graphs, fixed phase gates or approval
policies. The coordinator selects, omits and expands them for the actual task,
binds semantic inputs and qualified execution/evaluation profiles, and previews
the resulting graph and finite control policy. Publication and corrective loops
must be selected explicitly; a default does not authorize either.

The managed [factory policy](../config/workflow/factory-policy.json) has its own
strict [schema](../config/schema/factory-policy.schema.json). It pins catalog
phases, entry defaults, evidence requirements
and finite ceilings. The default repair allowance remains two. Protocol money
ceilings are not default spend allocations. Every managed run needs a separately
accepted finite amount. Strict assurance is the managed default. Estimated stopping
requires the exact run's overshoot acknowledgement. Effective limits are the
intersection of policy, accepted run contract and qualified runtime. The
policy's owner capabilities and monetary assurances are specific to Tatami.
The native route retains the resource pins, checks and finite work limits.

`factory-policy` returns the validated policy plus its canonical digest for a
proposal's `policy_ref`. `validate-factory-policy` checks a selected document and
its shared catalog references; `doctor` checks the managed pair when present.
Unknown fields, changed pins, obsolete mode fields and unbounded values fail.
The policy is also independently parsed by Tatami's standard-library decoder;
successful parsing never provides its source acceptance or eligibility proof.
The opt-in `factories` preset installs these entries, shared phases and controls
for all four targets. Preset schema v1 and opt-in `apply` remain unchanged.
