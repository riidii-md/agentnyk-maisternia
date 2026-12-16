# Provider account and automation eligibility

Maisternia T49 owns the versioned declarative
[policy](../config/policy/provider-eligibility.json) and
[schema](../config/schema/provider-eligibility.schema.json). Tatami T50 owns
trusted fact collection, deterministic evaluation, retained receipts and managed
dispatch enforcement. Installing or validating these files grants no model use.

```sh
maisternia workflow provider-eligibility-policy
maisternia workflow validate-provider-eligibility-policy policy.json
```

The first command returns the policy and its canonical SHA256. The second checks
bounded JSON, schema, dated evidence references, required observed facts and
rule integrity offline. Neither command reads accounts or credentials, logs in,
starts a model, changes billing or evaluates a runtime source receipt.

## Current source matrix

Each source carries its own `reviewed_at` timestamp. Rules expire;
expired evidence requires review, not an assumed permission.

| Provider | Documented native integration | Conditions or unresolved cases |
|---|---|---|
| Antigravity | Unmodified CLI headless/subagent use and supported ACP frontends are documented. | Credential replay outside its runtime, raw harness proxying and individual entitlement sharing are restricted. [FAQ](https://antigravity.google/docs/faq/), [authentication](https://antigravity.google/docs/install/). |
| Claude Code | End users can sign in to the unmodified binary with their own supported credentials. | Product/hosted use has commercial-agreement and no-intermediation conditions. SDK product routes use supported API/cloud authentication. [Legal and compliance](https://code.claude.com/docs/en/legal-and-compliance). |
| Codex | Native clients, SDK automation and local/open-source app-server frontends are documented. | App-server authentication excludes commercial/hosted services. Its hosted subscription route is restricted; other nonlocal app-server cases stay unresolved because this tuple does not establish a commercial exception. Programmatic API-key and enterprise-token guidance is separate. A ChatGPT-subscription external-worker tuple also remains unresolved where its scope is not established. [Authentication](https://learn.chatgpt.com/docs/auth), [SDK](https://learn.chatgpt.com/docs/codex-sdk), [app server](https://learn.chatgpt.com/docs/app-server). |

Do not turn `safe_headless`, a model name, a CLI flag, visibility, DAG approval,
tmux or isolation into evidence of account permission. Provider metadata retains
technical headless safety and separately names the required eligibility policy.
Do not infer a blanket API-only rule or a blanket subscription ban.

## Runtime contract

The selection binds provider/product, native interface/version, authentication
method, opaque account scope, intended use, deployment context, route/profile
digests and model. T50 must resolve that exact selection through trusted owner
sources. An unsupported metadata interface remains unresolved. Collect only
necessary supported metadata; never extract tokens or copy provider homes.

Owner facts retain `observed`, `declared` or `unknown` provenance. Technical facts
require observed provenance. Account authorization and an applicable agreement
can preserve declarations only where the policy permits them. Declarations do
not override a documented restriction or establish a provider exception.

Matching restricted rows take precedence; eligible rows require every declared
condition and the six mandatory baseline facts. Missing/unknown, conflicting,
stale/future or mismatched source produces unresolved. Rule order does not grant
precedence to an allow. Changing transport cannot alter the evaluated use case.

T50 retains a bounded immutable receipt binding the selection, policy ID/revision/
digest, owner and fact-source reference/digest, decision, conditions, dated source
IDs and expiry. A caller's JSON `eligible` result is not source proof. Managed
admission rechecks the original source at prepare, claim/dispatch and relevant
resume or binding changes. A changed account, model, version, use, policy or
profile invalidates the old binding. Existing effects retain reconciliation.

Use the schema's `selection`, `fact_snapshot`, `policy_ref` and `receipt`
definitions for the shared wire. Native subagents remain under their provider's
supported native session; that does not supply a standalone factory receipt.
Model-enabled run contracts must pin `eligibility_policy` with the policy ID,
revision and digest. Parsing that reference proves no runtime eligibility.
Unresolved external automation stops with its missing condition. It cannot
silently switch provider/account/model, start API billing or bypass the gate.

The separate qualification-only draft in the
[composed run contract](COMPOSED-WORKFLOW.md) measures unknown model access and
accounting through one fixed synthetic native canary. It does not add an
`eligible` policy outcome. Its runtime permit must bind the genuine exact owner
decision, current policy and exact verified source. Known restrictions still
take precedence. Native integrity, fresh provider-owned authentication and the
fixed safe launch boundary are prerequisites; account authorization remains an
explicit permitted owner declaration. Unknown technical facts stay unknown.
Neither canary success nor acknowledged accounting uncertainty promotes a normal
factory tuple. Tatami must retain the evidence and evaluate that tuple again.
This shared scope is implemented as draft validation; live permit issuance and
qualification remain separate runtime work.

The qualification draft must also pin `auth_source_digest`: SHA256 of the
observed `provider_owned_auth.source_ref` captured before its owner decision.
A configured account-scope label is insufficient. A fresh receipt for a changed
native login cannot reuse the old qualification decision even if its label,
namespace, model and profile are unchanged.

The runtime gate covers Tatami-managed operations. Spend assurance, effect
authority, isolation, MCP scope and arbitrary shell calls have separate owners.
The policy is a bounded admission contract, not a general compliance guarantee.
