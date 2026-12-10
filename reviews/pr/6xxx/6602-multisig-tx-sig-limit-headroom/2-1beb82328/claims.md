# Claims: gnolang/gno#6602 round 2, 1beb82328, claude-opus-5-5, standard review

Round shape: single, one finder, 4 candidates, each judged with a run of its own by an agent that was not its finder, at the head and the merge base; 0 refuted. 3 cells left thin for the next round.

Verdict: APPROVE. No Critical or Warning survives.

## Findings

| Line | # | Band | State | Merge base | Draft |
| --- | --- | --- | --- | --- | --- |
| [`pr6504_multisig_unique_leaf_keys.md:18`](https://github.com/gnolang/gno/blob/1beb82328/tm2/adr/pr6504_multisig_unique_leaf_keys.md#L18) | 4 | Nit | CONFIRMED | differs | posts |
| [`threshold_pubkey.go:68`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/multisig/threshold_pubkey.go#L68) | 1 | Nit | PLAUSIBLE | differs | SKIP |
| [`threshold_pubkey.go:226`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/multisig/threshold_pubkey.go#L226) | 2 | Suggestion | CONFIRMED | differs | posts |
| [`params.go:119`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/sdk/auth/params.go#L119) | 3 | Suggestion | CONFIRMED | differs | posts |

### 4 · Nit · CONFIRMED · `tm2/adr/pr6504_multisig_unique_leaf_keys.md:18`

The pr6504 ADR still names MaxNestingDepth (6) and MaxTotalKeys (14), and has no superseded note like the one acd01fa29 got

- Check: grep -n 'MaxNestingDepth\` (6)\\|MaxTotalKeys\` (14)' tm2/adr/*.md at head
- Found by: claude-opus-5-5 at high on skills c4303c3
- Observed: how: grep; where: head only; who: 1 of 1 judges; tried: present pr6504_multisig_unique_leaf_keys.md:18 · ships tm2/adr docs · shown wrong threshold_pubkey.go:45 and :68 · not handled acd01fa29_multisig_key_structure_bounds.md:3 is the only banner; head: pr6504_multisig_unique_leaf_keys.md:18: to one or two signers while staying within `MaxNestingDepth` (6) and / :19: `MaxTotalKeys` (14).

### 1 · Nit · PLAUSIBLE · `tm2/pkg/crypto/multisig/threshold_pubkey.go:68`

The new bounds have no height gate, and the replay covers gnoland-1 only up to 2,158,759, so whether a later block changes result is unchecked

- Check: Replay gnoland-1 heights 2,158,760 to tip with the head binary (gnoreplay) and compare every app hash. Or scan the DeliverTx results in that range for ante refusals whose log reads 'more than 14 keys in total' or 'nested more than 6 levels deep'. Zero hits refutes it.
- Found by: claude-opus-5-5 at high on skills c4303c3
- Observed: how: read; where: head and merge base; who: 1 of 1 judges; tried: present threshold_pubkey.go:161-162 · ships ante.go:467 and threshold_pubkey.go:226 · shown wrong not shown since the tx-index scan was denied network and no gnoreplay is on the path · not handled ADR pr6602:59 says blocks after 2,158,759 are not covered · earlier check re-run as BenchmarkJudgeG1PaddedChain which measures cost and does not bear on the height-gate claim; head: earlier round's cost check re-run (padded chain 32/7): limit=7/sigs=7 ~362000 ns/op · limit=16/sigs=16 ~708000 ns/op; base: same harness at 14/6: limit=7/sigs=7 ~240000 ns/op
- Test: [`tests/judge_g1_multisig_bounds_test.go`](tests/judge_g1_multisig_bounds_test.go)

### 2 · Suggestion · CONFIRMED · `tm2/pkg/crypto/multisig/threshold_pubkey.go:226`

Unpriced CheckTx work on a refused padded-multisig tx rises about 1.5x at limit 7 and about 3x at limit 16, from ~0.24 ms to ~0.71 ms, which stays within the trade-off the ADR names

- Check: Benchmark the ante handler (CheckTx, not simulate) at merge base (14/6) and head (32/7). Inputs: one tx carrying TxSigLimit signatures of the max-comparison shape above, each with one real verifying leaf, plus a final failing one; also one 1-of-1 chain carrying a ~900 KB signature. Run at TxSigLimit 7 and 16 and report ns/op per tx and its ratio to the base.
- Found by: claude-opus-5-5 at high on skills c4303c3
- Observed: how: unit test; where: head and merge base; who: 1 of 1 judges; tried: present threshold_pubkey.go:226 and :128-131 · ships ante.go:467 then VerifyBytes in CheckTx · shown wrong BenchmarkJudgeG1PaddedChain growth head over base · not handled a refused tx pays no gas, within the stated trade-off of ADR pr6602:19; head: limit=7/sigs=7-16 355850 and 369481 ns/op · limit=16/sigs=16-16 709804 and 706532 ns/op · refused: signature verification failed; base: limit=7/sigs=7-16 236831 and 242212 ns/op · (limit=16 is refused by base Params.Validate) refused: signature verification failed
- Test: [`tests/judge_g1_multisig_bounds_test.go`](tests/judge_g1_multisig_bounds_test.go)

### 3 · Suggestion · CONFIRMED · `tm2/pkg/sdk/auth/params.go:119`

Params.Validate accepts TxSigLimit 9-16, where a 9-leaf caterpillar key is refused for its depth. This is the desync the guard targets, but the PR documents it as intended

- Check: Set params.TxSigLimit=9 and check that Validate() returns nil. Then build caterpillar(8) (9 leaves, depth 8): CountSubKeys == 9, and ValidateStructure() returns the depth error. A cap of min((MaxTotalKeys+1)/2, MaxNestingDepth+1) would refuse the 9.
- Found by: claude-opus-5-5 at high on skills c4303c3
- Observed: how: unit test; where: head and merge base; who: 1 of 1 judges; tried: present params.go:119 · ships Params.Validate on parameter writes · shown wrong TestJudgeG1LimitAdmitsDepthRefusedKey · not handled it is stated intended at params.go:120-123 · earlier round's tx-index and gnoreplay check not re-run because network was denied and no gnoreplay is on the path; head: TxSigLimit=9 Validate: <nil> · caterpillar: CountSubKeys=9 ValidateStructure: threshold k of n multisignature: nested more than 7 levels deep; base: TxSigLimit=8 Validate: invalid tx signature limit: 8 exceeds 7, the most leaves multisig.MaxTotalKeys (14) admits
- Test: [`tests/judge_g1_multisig_bounds_test.go`](tests/judge_g1_multisig_bounds_test.go)

## Cleared by the finder

No verifier ran these: the finder's own read or run settled each.

| Line | Angle | Suspected | Cleared by |
| --- | --- | --- | --- |
| [`threshold_pubkey.go:185`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/multisig/threshold_pubkey.go#L185) | B | Error text 'more than %d keys' changes 14->32 and could alter the DeliverTx results hash on replay | tm2/pkg/bft/types/results.go:14 ABCIResult hashes Error/Data/Events only; sdk/helpers.go:170-171 puts the error type in Error and the formatted text in Log, which is not hashed |
| [`ante.go:419`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/sdk/auth/ante.go#L419) | bound | Zero-count (empty-threshold) constituents let many signatures pass ValidateSigCount at count 0 and multiply VerifyBytes work | multisignature.go:126 requires exactly K set bits with K>=1 (validate at threshold_pubkey.go:112), and an empty-threshold constituent fails its own validate in VerifyBytes. A verifying signature therefore needs a real leaf counting 1, and the first failing one aborts the ante loop at ante.go:379-380. |
| [`broadcast.go:229`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/keys/client/broadcast.go#L229) | bound | blankSignature budget out of step with validateStructure depth semantics | broadcast.go:233 stops at remainingLevels==0, starting from MaxNestingDepth. validateStructure (threshold_pubkey.go:196) refuses a threshold key at levels<=0 starting from the same constant, so both walk 7 threshold levels and the 8th is blanked or refused alike. |

## Record

<details><summary>One row per candidate, the table the round tools parse</summary>

| # | State | Band | file:line | Check | Tier | Mechanism |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | PLAUSIBLE | Nit | tm2/pkg/crypto/multisig/threshold_pubkey.go:68 | Replay gnoland-1 heights 2,158,760 to tip with the head binary (gnoreplay) and compare every app hash. Or scan the DeliverTx results in that range for ante refusals whose log reads 'more than 14 keys in total' or 'nested more than 6 levels deep'. Zero hits refutes it. | hot | consensus-rule-change-without-height-gate |
| 2 | CONFIRMED | Suggestion | tm2/pkg/crypto/multisig/threshold_pubkey.go:226 | Benchmark the ante handler (CheckTx, not simulate) at merge base (14/6) and head (32/7). Inputs: one tx carrying TxSigLimit signatures of the max-comparison shape above, each with one real verifying leaf, plus a final failing one; also one 1-of-1 chain carrying a ~900 KB signature. Run at TxSigLimit 7 and 16 and report ns/op per tx and its ratio to the base. | hot | unpriced-repeated-validate-per-level |
| 3 | CONFIRMED | Suggestion | tm2/pkg/sdk/auth/params.go:119 | Set params.TxSigLimit=9 and check that Validate() returns nil. Then build caterpillar(8) (9 leaves, depth 8): CountSubKeys == 9, and ValidateStructure() returns the depth error. A cap of min((MaxTotalKeys+1)/2, MaxNestingDepth+1) would refuse the 9. | hot |  |
| 4 | CONFIRMED | Nit | tm2/adr/pr6504_multisig_unique_leaf_keys.md:18 | grep -n 'MaxNestingDepth\` (6)\\|MaxTotalKeys\` (14)' tm2/adr/*.md at head |  |  |

</details>

Hit rate per tier, from the record: hot 2/3 confirmed over 3 files, warm 0/0 confirmed over 0 files, cold 0/0 confirmed over 4 files.

## Completeness

- Round 2 reruns round 1's head with the finder's inputs readable; its finder walked all 7 changed files and left only the mutation checks unfinished.
- Every thin cell of both rounds is settled in its `thin.json`, each with the line or output that answered it. The master settled them by hand: the reflector of both rounds returned `"other_bugs": []` with no line per lead.
- The mutation checks ran in a separate worktree at the head: `MaxTotalKeys` 31 and 33 turn `TestTotalKeys` red, `MaxNestingDepth` 6 and 8 turn `TestBranchingKeyDepth` red.
- One cell stays open in part: a multisig of 15-32 keys or exactly 7 levels in a gnoland-1 block after 2,158,759 needs a tx index or a replay. aeddi commits to replaying the release candidate up to the halt: https://github.com/gnolang/gno/pull/6602#issuecomment-7563258329
- All four findings ship `SKIP`: the pr6504 ADR line stays true under the wider limits, and the other three are already on the pull request. Nothing is posted.

## Retro

- Worked: the three stages exited 0; the finder read its slice pack and blanked diff, which round 1's finders could not.
- Failed: the reflector turned no lead into a candidate and recorded no reason per lead, in both rounds, so no stage settles a lead; the master did it by hand.
- Who found what: the single finder raised 4, on the bound angle, 2 of them as leads, per `review-tally.py`.
- Cost: $3.49 measured, the three `cost` fields of `models.json`, against the $9 ceiling projected; 10 minutes, 18:42:22 to 18:52:06 in `run-local.log`.
- `_unmeasured`: a one-bundle round at the same head says nothing new; keep every value.
- Hit rate per tier: hot 2/3 over 3 files, cold 0/0 over 4 files.
- Upgrade: the reflector writes, per lead and per unfinished cell, either a candidate or the `file:line` that clears it, and that line becomes the cell's `settled`. Estimate: one more short reflector turn; it removes the master's by-hand settling and the cells a round now leaves open. Not applied.
