# `multisig.MaxTotalKeys` 14 → 32 and `multisig.MaxNestingDepth` 6 → 7
Written by claude-opus-5-5.
PR: [gnolang/gno#6602](https://github.com/gnolang/gno/pull/6602)

## TLDR

The gno.land treasuries are shared accounts that need 4 of 8 signatures, and none of them can send anything today: the chain counts all 8 possible signers against a limit of 7. Governance cannot raise that limit either, because a check ties its highest value to a size limit on shared-account keys. The change raises those key size limits, so a governance vote can set the signer limit as high as 16. Nothing changes until such a vote passes, and every key that works today keeps working.

## Leaves and keys

A multisig key is a tree. Its leaves are ordinary single-person keys. Every node above them is a threshold key, "k of n": it has n children and is satisfied once k of them sign. A 4-of-8 over eight people is one threshold key with eight leaves, so it holds 9 keys and 8 leaves. A threshold key can also sit inside another one.

The chain measures a multisig key three ways, and each measure has its own limit:

| Count | What it counts | Limit | Where |
| --- | --- | --- | --- |
| Leaves | the single-person keys at the bottom, whoever actually signed | `auth:p:tx_sig_limit`, default 7 | [`ValidateSigCount`](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/sdk/auth/ante.go#L418-L419) |
| Keys | every node of the tree, the root included | `MaxTotalKeys` | [`validateStructure`](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/crypto/multisig/threshold_pubkey.go#L183) |
| Levels | how deep threshold keys nest | `MaxNestingDepth` | [`validateStructure`](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/crypto/multisig/threshold_pubkey.go#L196) |

The leaf count is a chain parameter that a GovDAO vote can change. The key and level limits are constants compiled into the binary, so only a new release moves them.

## Why governance could not raise the limit

The signer limit must never allow a key that the key-count limit refuses, or the chain would accept a parameter its own verifier then contradicts. The [shape of the tree](https://github.com/gnolang/gno/pull/6602/files#diff-6a71d851123e7b2c493323e9ff35e6d31a64708dde1dad04f18955ae8e1ee911R9) sets the ratio. Picture a key with L leaves where every threshold key has at least two children. The L leaves start as L separate pieces, and each threshold key joins at least two pieces into one, so at most L−1 joins bring them down to a single root. The whole key therefore holds at most L leaves plus L−1 threshold keys, 2L−1 keys.

`Params.Validate` applies that ratio on every write to an `auth` parameter: it refuses a `tx_sig_limit` above `(MaxTotalKeys+1)/2`. With `MaxTotalKeys` at 14 the cap is 7. A GovDAO proposal that writes a refused value panics as it executes, so a proposal setting 8 fails.

After the change, `(32+1)/2` makes the cap 16 ([`params.go`](https://github.com/gnolang/gno/pull/6602/files#diff-7ab6a1ef4795cb3b416fc6518655102448dd8c32229e917b332ef6b1408ecf61R115-R119)):

```go
// after
if maxLeaves := int64((multisig.MaxTotalKeys + 1) / 2); p.TxSigLimit > maxLeaves {
	return fmt.Errorf(
		"invalid tx signature limit: %d exceeds %d, the most leaves multisig.MaxTotalKeys (%d) admits",
		p.TxSigLimit, maxLeaves, multisig.MaxTotalKeys)
}
```

## Why the two constants move by different amounts

Both limits bound how much checking the node does on a signature before it charges any fee. A transaction refused in `CheckTx` commits nothing, its fee included, so a sender can make every node repeat that checking at no cost. The costs below come from the ADR, the design record the change adds under `tm2/adr/`.

- **Width is cheap.** `MaxTotalKeys` bounds the check that no leaf appears twice in a key, which compares every pair of leaves. At 32 keys the ADR measures it at [about 20 µs](https://github.com/gnolang/gno/pull/6602/files#diff-6a71d851123e7b2c493323e9ff35e6d31a64708dde1dad04f18955ae8e1ee911R29) per signature check, so widening it costs little, and 32 keys put the signer cap at 16.
- **Depth is not.** A signature for a nested key is itself nested, and every level means decoding one more layer of it before any gas is charged. The ADR measures a refused transaction at [4.5 to 4.7 ms at depth 7](https://github.com/gnolang/gno/pull/6602/files#diff-6a71d851123e7b2c493323e9ff35e6d31a64708dde1dad04f18955ae8e1ee911R30) against [10 to 13 ms at depth 15](https://github.com/gnolang/gno/pull/6602/files#diff-6a71d851123e7b2c493323e9ff35e6d31a64708dde1dad04f18955ae8e1ee911R39), so the change gives depth only what a limit of 8 needs.

Call a key branching when every threshold key in it has at least two children, so no level merely wraps a single child. The deepest branching key is a ladder: each level holds one leaf and one threshold key, and the bottom level holds two leaves. d levels then hold d+1 leaves, so 8 leaves reach depth 7. A limit of 8 therefore needs depth 7, and nothing more.

## Before and after

**Before:** the 4-of-8 treasury signature is refused with `signatures: 8, limit: 7`, and a proposal setting the limit to 8 panics in `Params.Validate`.

**After:** the same signature is still refused while the limit is 7. Once a GovDAO proposal sets `auth:p:tx_sig_limit` to 8, the transaction already signed goes through unchanged, since the refused attempts [never moved the account's sequence](https://github.com/gnolang/gno/pull/6602/files#diff-82ffac2b97dcd6214fbbc1cf9f442daefd71e24d52427273e5a2532bc3a2eb13R44-R49), the per-account counter every signature commits to.

## Not fixed

- Above a limit of 8, a key of 9 to 16 leaves can still be refused. A ladder of 9 or more leaves nests deeper than 7 levels and fails `MaxNestingDepth`, even though the signer limit allows its leaves. A flat key, every leaf under one threshold key, fits, and so does a balanced one, which halves at each level so 16 leaves need 4 levels. Only a release raising `MaxNestingDepth` lets the deep ladders through.
- Every node must reach the same result on every transaction, and old and new nodes would not. A node on the old binary refuses a key holding 15 to 32 keys or nested exactly 7 levels, and panics on a signer limit write of 8 to 16. So the change ships only in a halt release, where the chain stops at a height set in advance and every validator restarts on the new binary.

## Words used here

| Name | What it is |
| --- | --- |
| `auth:p:tx_sig_limit` | Chain parameter: the most leaves all of a transaction's signer keys may hold together; default [7](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/sdk/auth/params.go#L20). |
| `MaxTotalKeys` | Compile-time limit on the nodes of one multisig key, root included; 32 after the change. |
| `MaxNestingDepth` | Compile-time limit on how many threshold levels one multisig key may nest; 7 after the change. |
| `ValidateStructure` | The check that refuses a key past either limit, run on every multisig signer in the [ante handler](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/sdk/auth/ante.go#L467). |
| `CheckTx` | The node's admission check for a transaction entering its mempool; a refusal there commits nothing. |
| GovDAO proposal | An on-chain vote whose execution can write chain parameters through `r/sys/params`. |

<details><summary>Read the code in this order</summary>

`hot` is the risky code to read closely, `warm` other code, `cold` a test or a generated file.

### 1. `hot` · The two bounds, [`tm2/pkg/crypto/multisig/threshold_pubkey.go`](https://github.com/gnolang/gno/pull/6602/files#diff-b4fa53c6bd84b68f0d1e03dc0752f854230323d2486115a2b235eb73b1ab65c7R45)
Decides which multisig keys every node accepts, at every height.
**If wrong:** nodes on the same release disagree on a key, or a key that worked before stops working.
```go
const MaxNestingDepth = 7
// ...
const MaxTotalKeys = 32
```

### 2. `hot` · The parameter cap, [`tm2/pkg/sdk/auth/params.go`](https://github.com/gnolang/gno/pull/6602/files#diff-7ab6a1ef4795cb3b416fc6518655102448dd8c32229e917b332ef6b1408ecf61R115-R119)
Decides the highest `tx_sig_limit` a governance vote may set, derived from `MaxTotalKeys`.
**If wrong:** a vote sets a limit the verifier cannot honour, or the 4-of-8 treasury accounts stay unable to send.

### 3. `hot` · The cost table, [`tm2/adr/pr6602_multisig_tx_sig_limit_headroom.md`](https://github.com/gnolang/gno/pull/6602/files#diff-6a71d851123e7b2c493323e9ff35e6d31a64708dde1dad04f18955ae8e1ee911R23-R35)
Lists everything that relies on the two bounds and what each costs a refused transaction.
**If wrong:** the free work per refused transaction is larger than the release assumes.

### 4. `cold` · The treasury case, [`tm2/pkg/sdk/auth/ante_multisig_test.go`](https://github.com/gnolang/gno/pull/6602/files#diff-5b4154a56d25ba8a9587ecf4dca7636576b9430ac6587aa953014d1039793572R471)
A 4-of-8 is refused at 7 with nothing charged, then accepted unchanged at 8; the test after it checks the widest and deepest keys at a limit of 16.
**If wrong:** the release unlocks nothing, or unlocks shapes nobody tested.

### 5. `cold` · The vote end to end, [`gno.land/pkg/integration/testdata/gnokey_multisig_tx_sig_limit.txtar`](https://github.com/gnolang/gno/pull/6602/files#diff-82ffac2b97dcd6214fbbc1cf9f442daefd71e24d52427273e5a2532bc3a2eb13R55)
Signs with `gnokey sign` and `multisign`, raises the limit with the GovDAO proposal a vote on gnoland-1, the gno.land mainnet, would run, and broadcasts the same signed transaction.
**If wrong:** the mainnet proposal meant to let the treasury accounts send fails when executed.

</details>
