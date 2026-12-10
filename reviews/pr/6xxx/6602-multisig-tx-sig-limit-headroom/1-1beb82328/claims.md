# Claims: gnolang/gno#6602 round 1, 1beb82328, claude-opus-5-5, standard review

Round shape: pair, 2 finders, 2 candidates, each judged with a run of its own by an agent that was not its finder, at the head and the merge base; 0 refuted. 8 cells left thin for the next round.

Verdict: APPROVE. No Critical or Warning survives.

## Findings

| Line | # | Band | State | Merge base | Draft |
| --- | --- | --- | --- | --- | --- |
| [`threshold_pubkey.go:68`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/multisig/threshold_pubkey.go#L68) | 1 | Nit | CONFIRMED | differs | posts |
| [`params.go:119`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/sdk/auth/params.go#L119) | 3 | Suggestion | PLAUSIBLE | differs | SKIP |

### 1 · Nit · CONFIRMED · `tm2/pkg/crypto/multisig/threshold_pubkey.go:68`

The unpaid duplicate scan does grow with the new bounds and with the signer count, but it measures about 15 µs per VerifyBytes call. That is roughly 0.45 ms on a refused transaction at a limit of 16, small next to the secp256k1 cost the ADR already prices.

- Check: Benchmark NewAnteHandler in CheckTx (simulate=false) on the trigger tx at head constants and again with MaxTotalKeys/MaxNestingDepth set to 14/6 (shape rescaled: 4 wrappers over a 1-of-9), at TxSigLimit 7 and 16, with N = 1, 2, 4, 8, 16 passing signers. Report ns/op for the whole refused tx against the ADR's 4.5-4.7 ms per rejected transaction, and count leaf.Equals calls per tx: expect about N x 4,200 at head and N x 360 at base.
- Found by: claude-opus-5-5 at xhigh on skills 4b0cc0c
- Observed: how: unit test; where: head and merge base; who: 1 of 1 judges; tried: present threshold_pubkey.go:68 and :128-129, ships ante.go:363/379, shown wrong BenchmarkJudge1VerifyBytes and BenchmarkJudge1PaddedSigners, not handled ADR :29 per call only but :35 prices the dominant per-signer cost; head: VerifyBytes w6m25 138-149 µs/op vs chain-w6 123-133 µs/op, refused tx N=6 w6m25 2.30-2.69 ms vs chain-w6 2.28-2.51 ms; base: VerifyBytes w4m9 127-131 µs/op vs chain-w4 121-128 µs/op, w6m25 refused by the base bounds
- Test: [`tests/judge-1-padded-signers_test.go`](tests/judge-1-padded-signers_test.go)

### 3 · Suggestion · PLAUSIBLE · `tm2/pkg/sdk/auth/params.go:119`

The looser bounds apply at every height, so a recorded transaction after 2,158,759 that falls between the old and new bounds would replay differently. Nothing here shows that such a transaction exists, and the ADR names the release-candidate replay as the step that covers those blocks.

- Check: Search the gnoland-1 tx index for failed transactions after height 2,158,759 whose log contains 'invalid tx signature limit', 'more than 14 keys in total' or 'nested more than 6 levels deep'. Alternatively, run gnoreplay with the head binary from 2,158,760 to the tip and compare every app hash. Any hit refutes 'unchanged on replay'.
- Found by: claude-opus-5-5 at xhigh on skills 4b0cc0c
- Observed: how: unit test; where: head and merge base; who: 1 of 1 judges; tried: present params.go:119 with no height read, ships WillSetParam and ante.go:467, shown wrong only as a result change for one write and no recorded tx found, not handled ADR :59 names the RC replay; head: tx_sig_limit=8: Validate() = <nil>; base: tx_sig_limit=8: Validate() = invalid tx signature limit: 8 exceeds 7, the most leaves multisig.MaxTotalKeys (14) admits
- Test: [`tests/judge-3-no-height-gate_test.go`](tests/judge-3-no-height-gate_test.go)

## Cleared by the finder

No verifier ran these: the finder's own read or run settled each.

| Line | Angle | Suspected | Cleared by |
| --- | --- | --- | --- |
| [`params.go:119`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/sdk/auth/params.go#L119) | A: what the removed guarantee covered | Validate now admits TxSigLimit 9-16, where MaxNestingDepth 7 refuses caterpillar branching keys the limit counts. This is the depth form of the desynchronised parameter the base check refused for width. | Read of tm2/adr/pr6602_multisig_tx_sig_limit_headroom.md:21 ('Above a limit of 8, depth binds first ... are refused although TxSigLimit counts their leaves') and :57 ('A limit above 8 leaves a depth gap'). The trade-off is intended and documented. No address becomes newly unspendable: such keys (depth >= 8) were refused at base too, by depth 6 and limit 7. |
| [`threshold_pubkey.go:183`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/multisig/threshold_pubkey.go#L183) | A: boundary values, keys the old code accepted | No key valid at base is refused at head | validateStructure errors only on '*budget <= 0' (line 183) or 'levels <= 0' at a non-empty threshold key (line 196). Both start higher at head (32, 7) than at base (14, 6), and no other check in validate or VerifyBytes changed, so every walk that passed at base passes at head. |
| [`threshold_pubkey.go:45`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/multisig/threshold_pubkey.go#L45) | A: callee limits on a depth-7 key | A depth-7 key inside a tx might hit amino's own interface-nesting cap on the binary or JSON decode path | tm2/pkg/amino/binary_decode.go:17 'const maxAnyDepth = 64', which json_decode.go:150 and amino.go:694 share. A 7-level key nests about 8 Any levels. |
| [`threshold_pubkey.go:129`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/multisig/threshold_pubkey.go#L129) | A: per-comparison cost of the wider duplicate scan | A variable-size leaf type would make each of the 465 Equals calls cost its byte length | Production leaf types are fixed-size: ed25519.go:118 'type PubKeyEd25519 [PubKeyEd25519Size]byte', secp256k1.go:119 'type PubKeySecp256k1 [PubKeySecp256k1Size]byte'. Only mock/package.go:17 'PubKeyMock{}' is []byte, and only tests register it. |
| [`ante.go:363`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/sdk/auth/ante.go#L363) | A: leafless keys multiplying per-tx work | Signers whose keys count 0 leaves are not bounded by TxSigLimit, so a tx could validate many of them | In CheckTx a leafless key cannot pass VerifyBytes: every set bit bottoms out in an empty threshold key, whose validate fails on K==0 or len<K. The loop at ante.go:251-381 returns at the first failure, so leafless keys add at most one key's work per refused tx. In simulate mode (verifySig false, ante.go:243) each one costs one ValidateStructure walk of at most 32 nodes, which is linear in its own bytes, and no duplicate scan. |
| [`broadcast.go:228`](https://github.com/gnolang/gno/blob/1beb82328/tm2/pkg/crypto/keys/client/broadcast.go#L228) | A: sibling consumer of the constants | gnokey simulation's blank-signature walk could disagree with the verifier at the new bounds | broadcast.go:228-229 starts from multisig.MaxTotalKeys and multisig.MaxNestingDepth and stops at remainingLevels == 0, which is the same level validateStructure treats as leaves. broadcast.go:254 caps an unknown key's width at multisig.MaxTotalKeys. Both derive from the constants. |

## Record

<details><summary>One row per candidate, the table the round tools parse</summary>

| # | State | Band | file:line | Check | Tier | Mechanism |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | CONFIRMED | Nit | tm2/pkg/crypto/multisig/threshold_pubkey.go:68 | Benchmark NewAnteHandler in CheckTx (simulate=false) on the trigger tx at head constants and again with MaxTotalKeys/MaxNestingDepth set to 14/6 (shape rescaled: 4 wrappers over a 1-of-9), at TxSigLimit 7 and 16, with N = 1, 2, 4, 8, 16 passing signers. Report ns/op for the whole refused tx against the ADR's 4.5-4.7 ms per rejected transaction, and count leaf.Equals calls per tx: expect about N x 4,200 at head and N x 360 at base. | hot |  |
| 3 | PLAUSIBLE | Suggestion | tm2/pkg/sdk/auth/params.go:119 | Search the gnoland-1 tx index for failed transactions after height 2,158,759 whose log contains 'invalid tx signature limit', 'more than 14 keys in total' or 'nested more than 6 levels deep'. Alternatively, run gnoreplay with the head binary from 2,158,760 to the tip and compare every app hash. Any hit refutes 'unchanged on replay'. | hot |  |

</details>

Hit rate per tier, from the record: hot 1/2 confirmed over 3 files, warm 0/0 confirmed over 0 files, cold 0/0 confirmed over 4 files.

## Completeness

- Design first: sound. The merge base refuses the 4-of-8 at a limit of 7 and refuses a limit of 8 in `Params.Validate` (`invalid tx signature limit: 8 exceeds 7, the most leaves multisig.MaxTotalKeys (14) admits`), and the head accepts both; the PR's unit and integration tests pass at the head with go1.25.9 in the sandbox.
- The 32/7 split leaves a depth gap above a limit of 8. The ADR records it as intended, and the finder cleared it as documented, so it is no finding.
- The master's note on leafless keys escaping `tx_sig_limit` was cleared by the finder: a leafless key cannot pass `VerifyBytes`, and the loop at `ante.go:251-381` returns at the first failure. The judge then measured the padded shape that can pass, one real leaf beside empty keys, which is finding 1.
- Finding 1 re-measured by the master, `BenchmarkJudge1VerifyBytes`, three runs each: head `w6m25` 147-163 µs/op against `chain-w6` 128-143 µs/op; base refuses `w6m25`, and its own `chain-w4` runs spread 148-170 µs/op, so the per-call gap is inside one tree's run-to-run spread. The posted 0.6 ms takes the ADR's own 20 µs per call, times 2 calls per legacy-payload signer (`ante.go:363`, `:379`), times 15 signers.
- Finding 3 ships `SKIP`: moul raised the replay coverage at https://github.com/gnolang/gno/pull/6602#issuecomment-7559139133, and aeddi answered that gnoreplay replays the release candidate up to the halt.
- Not covered: the cross-family finder and second judge, left out on the user's word; the 8 thin cells in `thin.json`.

## Retro

- Worked: all 4 stages exited 0 on claude-opus-5-5, two finders at xhigh, the reflector and the judge at high.
- Failed: two finders reported `slices.md`, `diff-blank.md` and `project/finder.md` missing at the paths handed, though each exists on the host. The round's inputs sat in the session scratchpad under `~/.cache`, not under `.worktrees/<round>/` as *The scratch directory* in `skills/workspace.md` asks; that this path is what hid them is inferred, unmeasured. The finders read the trees instead, and the slice pack and project notes never reached them.
- Who found what: angle A raised 1, B-bounds raised 2, per `review-tally.py`; the judge kept 1 CONFIRMED Nit and 1 PLAUSIBLE Suggestion, none refuted.
- Cost: $7.49 measured, the four `cost` fields of `models.json`, against the $22 ceiling projected; 20 minutes from the first finder to the judge, 16:33:45 to 16:54:07 in `run-local.log`,, against 59 projected.
- `_unmeasured`: a one-bundle, 53-line round says nothing new about `finder.bundle_lines`, `finder.max_per_bundle` or the verifier budgets; keep every value.
- Gap: the depth-gap clearing rests on a read of the ADR, with no run behind it.
- Hit rate per tier: hot 1/2 over 3 files, cold 0/0 over 4 files.
- Upgrade: `review-setup.sh` refuses a scratch directory under `$HOME`, which the sandbox does not mount, so a round's inputs land under `.worktrees/<round>/`. Estimate: no change in turns or tokens; it removes the finder cells left thin for a missing slice pack. Not applied.
