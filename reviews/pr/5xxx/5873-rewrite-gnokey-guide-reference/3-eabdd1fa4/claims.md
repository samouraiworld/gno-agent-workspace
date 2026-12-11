# Claims: gnolang/gno#5873 fix diff (review 6217103525) round 3, eabdd1fa4, claude-opus-5-5, light review

Round shape: single, one finder, 3 candidates, each judged with a run of its own by an agent that was not its finder, at the head and the merge base; 0 refuted.

Verdict: APPROVE. No Critical or Warning survives.

## Findings

| Line | # | Band | State | Merge base | Draft |
| --- | --- | --- | --- | --- | --- |
| [`README.md:154`](https://github.com/gnolang/gno/blob/eabdd1fa4/gno.land/cmd/gnokey/README.md#L154) | 2 | Nit | CONFIRMED | differs | posts |
| [`README.md:211`](https://github.com/gnolang/gno/blob/eabdd1fa4/gno.land/cmd/gnokey/README.md#L211) | 1 | Nit | CONFIRMED | differs | posts |
| [`README.md:227`](https://github.com/gnolang/gno/blob/eabdd1fa4/gno.land/cmd/gnokey/README.md#L227) | 3 | Nit | CONFIRMED | differs | posts |

### 2 · Nit · CONFIRMED · `gno.land/cmd/gnokey/README.md:154`

<chain-id> is defined only under `session create`, scoped to the session examples, yet the airgapped, verify and multisig text use it too

- Check: grep -n '<chain-id>' gno.land/cmd/gnokey/README.md: uses at 76, 95, 107, 154, 201, 226; definition only at 51-54, scoped to session examples
- Found by: claude-opus-5-5 at high on skills 11f6b5c
- Observed: how: grep; where: head and merge base; who: 1 of 1 judges; tried: present README.md:154, ships README.md is the operator guide per the description, shown wrong README.md:51-54 scopes the definition to the session examples, not handled grep shows uses at 76, 95, 107, 154, 201, 226 and no other definition; head: 54:`<chain-id>`. Its flags are: / 154: -tx-path deposit.tx -chainid "<chain-id>" \ / 201: -chainid "<chain-id>" ... / 226: add `-chainid <chain-id>`; base: no <chain-id> in the file, 151: -tx-path counter.tx -chainid "staging" \

### 1 · Nit · CONFIRMED · `gno.land/cmd/gnokey/README.md:211`

The multisig verify example pins -chainid dev and the multisig note's testnet instructions do not cover it, so a testnet member is told a valid signature is invalid

- Check: read README lines 224-228: the note names only `gnokey sign`, `gnokey query` and `gnokey broadcast`, not `gnokey verify`, and line 211 sits in the section whose other examples (193, 201) use the testnet; then sign a tx with -chainid onyx-1 -output-document sig.json and run `gnokey verify -tx-path tx.json -sig-path sig.json -chainid dev -account-number N -account-sequence S key`: expect an error for a valid signature
- Found by: claude-opus-5-5 at high on skills 11f6b5c
- Observed: how: end-to-end; where: head and merge base; who: 1 of 1 judges; tried: present README.md:211 -chainid dev, ships README.md:205-214 is the documented flow, shown wrong tests/judge-1-verify-chainid-dev.sh signs for test-chain-1 and verify -chainid dev rejects it, not handled README.md:226-228 lists sign, query and broadcast only; head: unable to verify signature: invalid signature exit=1, then with the signing chain ID Valid signature! exit=0; base: unable to verify signature: invalid signature exit=1, then Valid signature! exit=0 (gnokey behaves the same, but the base README signs and verifies the multisig with -chainid staging at 208 and 277, so its flow matched); fix: fixed, verify with the chain ID the patched text names prints Valid signature! exit=0
- Test: [`tests/judge-1-verify-chainid-dev.sh`](tests/judge-1-verify-chainid-dev.sh)

### 3 · Nit · CONFIRMED · `gno.land/cmd/gnokey/README.md:227`

The multisig note says the flow runs on a local chain and to add -remote to `gnokey query` for the testnet, but the only query the section uses already points at the testnet

- Check: grep -n 'gnokey query' gno.land/cmd/gnokey/README.md: the only query is line 130 with the testnet remote; the multisig section points to it
- Found by: claude-opus-5-5 at high on skills 11f6b5c
- Observed: how: grep; where: head and merge base; who: 1 of 1 judges; tried: present README.md:227-228, ships README.md:224-228 is the multisig set-up note, shown wrong README.md:130 carries the testnet -remote and README.md:281-282 sends multisig signers there, not handled grep 'gnokey query' finds only 84 and 130; head: 130:gnokey query auth/accounts/<your_address> -remote "https://rpc.latest.testnets.gno.land:443" / 228:`gnokey query` and `gnokey broadcast`.; base: no local-chain note, 127 query and 277 sign both on staging, so the base flow was one chain throughout

## Cleared by the finder

No verifier ran these: the finder's own read or run settled each.

| Line | Angle | Suspected | Cleared by |
| --- | --- | --- | --- |
| [`README.md:179`](https://github.com/gnolang/gno/blob/eabdd1fa4/gno.land/cmd/gnokey/README.md#L179) | claims | wugnot Deposit with -send 1000ugnot meets the realm's minimum | examples/gno.land/r/gnoland/wugnot/wugnot.gno:21 `ugnotMinDeposit int64 = 1000` and :40 require(amount >= ugnotMinDeposit) |
| [`README.md:293`](https://github.com/gnolang/gno/blob/eabdd1fa4/gno.land/cmd/gnokey/README.md#L293) | claims | a 2-of-3 takes exactly 2 signatures | tm2/pkg/crypto/keys/client/multisign.go:147-150 `The chain takes exactly K signatures ... pass exactly %d --signature files`; threshold_pubkey.go:217 'exactly k signatures'; added by 741bab0d1 (#6504) |
| [`README.md:225`](https://github.com/gnolang/gno/blob/eabdd1fa4/gno.land/cmd/gnokey/README.md#L225) | claims | gnokey defaults are the dev chain ID and 127.0.0.1:26657, matching gnodev | tm2/pkg/crypto/keys/client/sign.go:70 "dev", maketx.go:124 "dev", common.go:27 Remote "127.0.0.1:26657"; contribs/gnodev/command_local.go:30 chainId "dev", :36 nodeRPCListenerAddr "127.0.0.1:26657" |
| [`README.md:77`](https://github.com/gnolang/gno/blob/eabdd1fa4/gno.land/cmd/gnokey/README.md#L77) | claims | rpc.latest.testnets.gno.land is the current testnet RPC; linked Networks and gnodev pages exist | docs/resources/gnoland-networks.md:13 '`https://rpc.latest.testnets.gno.land:443` always points at the current testnet'; ls docs/resources/gnoland-networks.md docs/resources/gnodev.md both present |
| [`gnokey.md:247`](https://github.com/gnolang/gno/blob/eabdd1fa4/docs/resources/gnokey.md#L247) | claims | default_deposit is 100,000,000ugnot by default | gno.land/pkg/sdk/vm/params.go:40 `depositDefault = "100000000ugnot"` |
| [`gnokey.md:244`](https://github.com/gnolang/gno/blob/eabdd1fa4/docs/resources/gnokey.md#L244) | claims | whoever frees the data gets the deposit back unless ugnot is restricted | docs/resources/storage-deposit.md:19-22 and :48-52; gno.land/pkg/sdk/vm/keeper.go:2606 refundStorageDeposit(ctx, receiver, ...) with RefundWithheld: isRestricted at :2619 |
| [`gnokey.md:245`](https://github.com/gnolang/gno/blob/eabdd1fa4/docs/resources/gnokey.md#L245) | claims | -max-deposit exists on maketx run | gno.land/pkg/keyscli/run.go:53 "max-deposit" |
| [`gnokey.md:243`](https://github.com/gnolang/gno/blob/eabdd1fa4/docs/resources/gnokey.md#L243) | claims | storage-deposit link target exists | ls docs/resources/storage-deposit.md present |

## Record

<details><summary>One row per candidate, the table the round tools parse</summary>

| # | State | Band | file:line | Check | Tier | Mechanism |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | CONFIRMED | Nit | gno.land/cmd/gnokey/README.md:211 | read README lines 224-228: the note names only `gnokey sign`, `gnokey query` and `gnokey broadcast`, not `gnokey verify`, and line 211 sits in the section whose other examples (193, 201) use the testnet; then sign a tx with -chainid onyx-1 -output-document sig.json and run `gnokey verify -tx-path tx.json -sig-path sig.json -chainid dev -account-number N -account-sequence S key`: expect an error for a valid signature | hot | doc-chainid-mismatch-sign-verify |
| 2 | CONFIRMED | Nit | gno.land/cmd/gnokey/README.md:154 | grep -n '<chain-id>' gno.land/cmd/gnokey/README.md: uses at 76, 95, 107, 154, 201, 226; definition only at 51-54, scoped to session examples | hot |  |
| 3 | CONFIRMED | Nit | gno.land/cmd/gnokey/README.md:227 | grep -n 'gnokey query' gno.land/cmd/gnokey/README.md: the only query is line 130 with the testnet remote; the multisig section points to it | hot |  |

</details>

Hit rate per tier, from the record: hot 3/3 confirmed over 1 files, warm 0/0 confirmed over 0 files, cold 0/0 confirmed over 1 files.

## Completeness

Own pull request, so no draft. The round read the fix's own diff, the answer to review 6217103525, at eabdd1fa4 against acac48d36. Two leads, the testnet's version and its gas price, were settled live: onyx-1 runs v1.8.0-rc.1, serves session queries and takes 15000ugnot for 15000000 gas. A fresh newcomer read before the round raised the same three Nits, plus two it refuted against the reviewer's own wording.

## Applied

| Commit | Findings | What changed |
| --- | --- | --- |
| 2186f5bf5 | 1, 2, 3 | docs: point the gnokey README off staging, require exactly the multisig threshold, restore the Run deposit note |

## Retro

- Every stage exited 0, all on claude-opus-5-5 at high: one claims finder, a grouper and reflector, one judge batch. A diff with no code gets the claims finder alone; it raised 3, all confirmed Nits.
- Cost $2.71 over 4 stages and 7 minutes, against a projected $9 and 39 to 48 minutes: the projection prices a code finder at 38 turns whatever its lines, and this diff had none.
- Upgrade: price a finder over a diff with 0 changed lines of code at the claims finder alone, not the code baseline.
