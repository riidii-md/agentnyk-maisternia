# Scoped readiness

Use [the Factory declaration](COMPOSED-WORKFLOW.md#phase-readiness)
and the [closed JSON definitions](../config/schema/composed-workflow.schema.json).
The [proposal](../internal/workflow/testdata/readiness-scoped-factory.json)
and [release request](../internal/workflow/testdata/readiness-scoped-release.json)
form a synthetic interoperability example. The expected assessment snapshot is
`092360789b5d08060304e165fbd1f4f5af50aa0d4bfb2bddc989f2821c92c2c5`.

## Identify the source

For version 2 use `node` for the local leaf, `path` for enclosing call sites,
`units` for the sorted full set from its activity and `role` for that activity's
output. Omit the path for a root node. In a loop insert `iteration-1` through
the declared limit immediately after the loop ID. Never add iteration labels
to declarations. For a root node the occurrence is the node ID. For a nested
node concatenate `scope-v1:` and the digest of this array.

~~~json
["invocation-v1","home","task","root","first/inner","check"]
~~~

This example gives
`scope-v1:f86f4fedff9dcaeb8973d6098fdc1cdfcfc9f704b92b22b2fb8f676351a5a42c`.
The owner authenticates the active iteration and attempt.

Each phase evidence entry has its own node and path. A brief uses the
assessment occurrence. Analysis lanes and synthesis use their owning phase
occurrence and separate role, result and evaluation references. Declare
earlier phase outputs in the receiving activity's `inputs` by static address.
A shared source must cover all receiving units. For retained results include
the retention reason, the receiving graph digest in `retained_for`, and a
fresh evaluation binding. Decisions never transfer.

## Release and evaluation

Use SHA-256 in lowercase hexadecimal over compact Go JSON with sorted map
keys. Encode records in the field order of the Go wire types in
[readiness.go](../internal/workflow/readiness.go) and
[work_exits.go](../internal/workflow/work_exits.go). Omit optional empty
record fields. The arrays below use positional arguments.

1. Before producing each result, freeze the accepted input result IDs in
   `release.inputs` and the owner position in `release.at`. Use an empty
   object when no role inputs apply. Store the following digest as
   `release.snapshot`. The release command returns it for the phase output.
   Use the same construction for each prerequisite with its own role,
   resource, expected depth and occurrence.
2. After production, add the document with its ID, revision, digest and depth
   to both the result and `current`. For a lane or synthesis use empty depth
   and a null document. For an evaluated exclusion retain the expected
   depth, empty inputs and the reason. Bind the completed evaluation by
   including exactly one `readiness-v2:` reference followed by the second digest.
3. For plans and directions set `sections` to evidence references for
   `cause`, `current`, `proposal`, `reason`, `tradeoffs`, `risks`, `tests` and
   `visual`. Use `visual-omission` for a reviewed omission rationale. Include
   the references in the evaluation and pass each corresponding predicate.
   Both visual dispositions use the `visual` predicate.

~~~text
["release-v2", graphDigest, policyDigest, profileDigest, resourceDigest,
 occurrenceID, orderedBindingMaps, sortedSourceUnits, role, expectedDepth,
 subject, complexity, inputDigest, candidateDigest, inputResultMap, exits]

["evaluation-v2", release, document, sections, resultRef, evaluationRef,
 disposition, reasonRef, retainedFor, createdAt, acceptedAt, attempt, producerRunID]
~~~

Append the routes array to the release tuple when nonempty. Binding maps
include each enclosing call and the leaf. An absent map, document, sections
or exits value is JSON null. Keep the frozen order of supplied exit records.
Absent reason and retention strings are empty.

## Dependent work

For each applicable predecessor exit include an accepted result in `exits`
with the source path, node, unit, role, occurrence, graph and candidate digests,
distinct result and evaluation references and acceptance position. For delivery
activities also supply each explicit input there under the source activity role.
These records enter the snapshot separately from preparation inputs. Independent
checks with the same role each need their own result. To exclude an inactive
alternative supply the branch path, node, occurrence, outcome and owner result
reference in `routes`. Unresolved choices cannot excuse missing evidence.

Only a separately authorized commit exit includes `commit` and `receipt`.
The receipt reference is `commit-v1:` followed by the digest of
`[graphDigest, unit, occurrenceID, candidateDigest, resultRef, evaluationRef, commit]`.
The owner must resolve that reference to an actual commit receipt and verify
the effect, source, permissions, branch selection and remaining allowance.

## Shared decisions

For a checkpoint use the checkpoint node, occurrence, path and sorted units.
Set `stage` to `checkpoint`. Keep the common request fields, empty `current`
and `evidence` objects and omit the legacy `checkpoint` field. Supply one
complete version 2 result request in `bundles` per declared output, with the
same candidate and coordinator. A shared document produced once has one
bundle. The combined request is limited to 64 bundles and 256 KiB.

On success `decision_digest` binds
`["decision-v2", graphDigest, checkpointOccurrenceID, sortedUnits, bindings]`.
The bindings map associates each static output address with its full evaluation
reference starting with `readiness-v2:`. A failed check leaves other accepted
outputs in the owner's journal. Only the selected decision channel can grant
approval. Offline validation neither dispatches work nor records a decision.
