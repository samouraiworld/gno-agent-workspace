# Review: [#6602](https://github.com/gnolang/gno/pull/6602)
Status: not to be posted; round 1's review stands at https://github.com/gnolang/gno/pull/6602#pullrequestreview-6285478542, and every section here is SKIP.
Event: APPROVE
Verdict: APPROVE, round 2 at the same head finds nothing beyond what round 1 posted and the thread already carries.
Model: claude-opus-5-5, standard review: finder at high, reflector and judge at medium
Commit: 1beb82328 (latest)
Overview: [overview](../overview.md)
Open the code: `git -C gno worktree add ../.worktrees/gno-review-6602 1beb82328`
Round: 2. Same head as round 1, rerun with the finder's inputs readable; one finder, one reflector, 4 candidates judged, none refuted; every thin cell of both rounds settled in its thin.json.

## Body

This can go in as it is; round 2 adds no comment to the review already posted.

## SKIP tm2/adr/pr6504_multisig_unique_leaf_keys.md:18 [gh](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/adr/pr6504_multisig_unique_leaf_keys.md?plain=1#L18) · Nit

Nit: This ADR still names `MaxNestingDepth` (6) and `MaxTotalKeys` (14), with no note pointing at the new values.

Not posted: the sentence describes the attack within the limits of its day and stays true under the wider ones, so the author has nothing to act on.

## SKIP tm2/pkg/crypto/multisig/threshold_pubkey.go:68 [gh](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/crypto/multisig/threshold_pubkey.go#L68) · Nit

Already raised: https://github.com/gnolang/gno/pull/6602#issuecomment-7559139133

Nit: The new limits apply at every height, and the replay covers gnoland-1 only up to 2,158,759.

Not posted: PLAUSIBLE, and aeddi commits to replaying the release candidate up to the halt.

## SKIP tm2/pkg/crypto/multisig/threshold_pubkey.go:226 [gh](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/crypto/multisig/threshold_pubkey.go#L226) · Suggestion

Already raised: https://github.com/gnolang/gno/pull/6602#discussion_r4876884656

Suggestion: Unpaid checking on a refused transaction with padded keys rises from about 0.24 ms to about 0.71 ms at a limit of 16.

Not posted: round 1's posted comment on the ADR cost table carries it.

## SKIP tm2/pkg/sdk/auth/params.go:119 [gh](https://github.com/gnolang/gno/blob/1beb82328deef2ac92073bc856fa3616885d9c0e/tm2/pkg/sdk/auth/params.go#L119) · Suggestion

Already raised: https://github.com/gnolang/gno/pull/6602#issuecomment-7559139133

Suggestion: The cap admits a `tx_sig_limit` of 9 to 16, where a 9-leaf ladder key fails the depth limit.

Not posted: the ADR records the gap as intended, and moul's comment asked for the smaller raise that avoids it.
