# Review: [#6602](https://github.com/gnolang/gno/pull/6602)
Posted: https://github.com/gnolang/gno/pull/6602#pullrequestreview-6285478542
Status: posted as COMMENT behind the AI marker at 1beb82328; the PR is open.
Event: APPROVE
Verdict: APPROVE, the two bounds and the `tx_sig_limit` cap only widen, and the one open point is a missing line in the ADR's cost table.
Model: claude-opus-5-5, standard review: finders at xhigh, reflector and judge at high
Commit: 1beb82328 (latest)
Overview: [overview](../overview.md)
Open the code: `git -C gno worktree add ../.worktrees/gno-review-6602 1beb82328`
Round: 1. Two finders on one critical bundle, one reflector, 2 candidates, each judged with a run of its own at the head and the merge base by a judge that was not its finder; the cross-family finder and judge did not run.

## Body

This can go in as it is: it only raises the multisig [depth](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/crypto/multisig/threshold_pubkey.go#L45) and [key-count](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/crypto/multisig/threshold_pubkey.go#L68) limits, so every multisig key valid today [still validates](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/crypto/multisig/threshold_pubkey.go#L183). The comment on the cost table of the new ADR is optional.

## tm2/adr/pr6602_multisig_tx_sig_limit_headroom.md:29 [gh](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/adr/pr6602_multisig_tx_sig_limit_headroom.md?plain=1#L29) · [↗](../../../../../.worktrees/gno-review-6602/tm2/adr/pr6602_multisig_tx_sig_limit_headroom.md#L29) · Nit [posted](https://github.com/gnolang/gno/pull/6602#discussion_r4876884656)

Nit: This duplicate-leaf scan [runs up to 30 times](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/sdk/auth/ante.go#L363-L379) in one refused transaction at a `tx_sig_limit` of 16. That is about 0.6 ms of work [no fee pays for](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/adr/pr6602_multisig_tx_sig_limit_headroom.md?plain=1#L25), and no total in the table includes it.

<details><summary>repro</summary>

```bash
# from a local clone of gnolang/gno:
gh pr checkout 6602 -R gnolang/gno
curl -fsSL https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/6xxx/6602-multisig-tx-sig-limit-headroom/1-1beb82328/tests/judge-1-padded-signers_test.go -o tm2/pkg/sdk/auth/judge1_test.go
go test ./tm2/pkg/sdk/auth/ -run '^$' -bench 'BenchmarkJudge1VerifyBytes/(chain-w6|w6m25)$' -count 3
rm tm2/pkg/sdk/auth/judge1_test.go
```

The signer here is a 32-key multisig: six 1-of-1 levels over a 1-of-25 key holding one real leaf and 24 empty keys. Each `VerifyBytes` call on it costs more than on the same six levels without the 24 empty keys:

```text
BenchmarkJudge1VerifyBytes/chain-w6-16         	    9328	    125850 ns/op
BenchmarkJudge1VerifyBytes/chain-w6-16         	    8790	    125120 ns/op
BenchmarkJudge1VerifyBytes/chain-w6-16         	    9709	    122743 ns/op
BenchmarkJudge1VerifyBytes/w6m25-16            	    8650	    140676 ns/op
BenchmarkJudge1VerifyBytes/w6m25-16            	    8103	    144111 ns/op
BenchmarkJudge1VerifyBytes/w6m25-16            	    8811	    139817 ns/op
ok  	github.com/gnolang/gno/tm2/pkg/sdk/auth	7.197s
```

[`ValidateSigCount`](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/sdk/auth/ante.go#L418-L419) counts such a signer as one leaf against `tx_sig_limit`, so at 16 up to 15 of them pass before a 16th fails the transaction. A signer whose signature matches only the legacy sign payload, the older encoding the ante handler still accepts, goes through `VerifyBytes` twice, so 15 signers × 2 calls × the ADR's [20 µs per call](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/adr/pr6602_multisig_tx_sig_limit_headroom.md?plain=1#L29) is 0.6 ms.
</details>

## SKIP tm2/pkg/sdk/auth/params.go:119 [gh](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/sdk/auth/params.go#L119) · [↗](../../../../../.worktrees/gno-review-6602/tm2/pkg/sdk/auth/params.go#L119) · Suggestion

Already raised: https://github.com/gnolang/gno/pull/6602#issuecomment-7559139133

Suggestion: The cap reads a compile-time constant and never the block height, so a `tx_sig_limit` write of 8 to 16 recorded after height 2,158,759 would replay differently on this binary.

Not posted: PLAUSIBLE, since no such transaction was found, and the thread already settles the release-candidate replay that covers those blocks.
