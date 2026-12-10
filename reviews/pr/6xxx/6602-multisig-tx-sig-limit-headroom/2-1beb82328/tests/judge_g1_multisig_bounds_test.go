package auth

/* Run: from a gno checkout, at the PR head (1beb82328) and at its merge base (a9d308e52):
gh pr checkout 6602 -R gnolang/gno && git checkout 1beb82328
cp judge_g1_multisig_bounds_test.go tm2/pkg/sdk/auth/
go test -run '^$' -bench 'BenchmarkJudgeG1PaddedChain' -benchtime 200x ./tm2/pkg/sdk/auth/
go test -v -run 'TestJudgeG1' ./tm2/pkg/sdk/auth/
rm tm2/pkg/sdk/auth/judge_g1_multisig_bounds_test.go

The file only uses multisig.MaxTotalKeys and multisig.MaxNestingDepth, so it
runs unchanged on both trees and measures each at its own bounds.
*/

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gnolang/gno/tm2/pkg/crypto"
	"github.com/gnolang/gno/tm2/pkg/crypto/ed25519"
	"github.com/gnolang/gno/tm2/pkg/crypto/multisig"
	tu "github.com/gnolang/gno/tm2/pkg/sdk/testutils"
	"github.com/gnolang/gno/tm2/pkg/std"
)

// judgeG1PaddedChain is the costliest shape the bounds admit that counts one
// leaf against TxSigLimit: MaxNestingDepth threshold keys in a chain, 1 of 1 at
// every level but the bottom, which holds the one real leaf and every key the
// budget has left as empty threshold keys, which CountSubKeys counts as zero.
// Every level's VerifyBytes re-runs validate over the whole subtree below it,
// each a pairwise scan of all the bottom's leaves.
func judgeG1PaddedChain(priv crypto.PrivKey) (crypto.PubKey, int, func(signBytes []byte, good bool) []byte) {
	depth := multisig.MaxNestingDepth
	pads := multisig.MaxTotalKeys - depth - 1
	bottom := []crypto.PubKey{priv.PubKey()}
	for i := range pads {
		bottom = append(bottom, multisig.PubKeyMultisigThreshold{K: uint(i + 1)})
	}
	var pub crypto.PubKey = multisig.PubKeyMultisigThreshold{K: 1, PubKeys: bottom}
	for range depth - 1 {
		pub = multisig.PubKeyMultisigThreshold{K: 1, PubKeys: []crypto.PubKey{pub}}
	}
	sign := func(signBytes []byte, good bool) []byte {
		msg := signBytes
		if !good {
			msg = append([]byte("not the sign bytes"), signBytes...)
		}
		sig, err := priv.Sign(msg)
		if err != nil {
			panic(err)
		}
		m := multisig.NewMultisig(len(bottom))
		if err := m.AddSignature(sig, 0); err != nil {
			panic(err)
		}
		out := m.Marshal()
		for range depth - 1 {
			level := multisig.NewMultisig(1)
			if err := level.AddSignature(out, 0); err != nil {
				panic(err)
			}
			out = level.Marshal()
		}
		return out
	}
	return pub, len(bottom), sign
}

// judgeG1Tx builds a tx signed by n accounts each keyed by the padded chain,
// every signature valid but the last.
func judgeG1Tx(tb testing.TB, env testEnv, n int) std.Tx {
	tb.Helper()
	pubs := make([]crypto.PubKey, n)
	signs := make([]func([]byte, bool) []byte, n)
	addrs := make([]crypto.Address, n)
	accs := make([]std.Account, n)
	for i := range n {
		pubs[i], _, signs[i] = judgeG1PaddedChain(ed25519.GenPrivKey())
		addrs[i] = pubs[i].Address()
		acc := env.acck.NewAccountWithAddress(env.ctx, addrs[i])
		require.NoError(tb, acc.SetCoins(std.Coins{tu.NewTestFee().GasFee}))
		env.acck.SetAccount(env.ctx, acc)
		accs[i] = acc
	}
	tx := std.Tx{Msgs: []std.Msg{tu.NewTestMsg(addrs...)}, Fee: tu.NewTestFee()}
	sigs := make([]std.Signature, n)
	for i := range n {
		signBytes, err := tx.GetSignBytes(env.ctx.ChainID(), accs[i].GetAccountNumber(), accs[i].GetSequence())
		require.NoError(tb, err)
		sigs[i] = std.Signature{PubKey: pubs[i], Signature: signs[i](signBytes, i != n-1)}
	}
	tx.Signatures = sigs
	return tx
}

func BenchmarkJudgeG1PaddedChain(b *testing.B) {
	_, leaves, _ := judgeG1PaddedChain(ed25519.GenPrivKey())
	b.Logf("bounds: MaxTotalKeys=%d MaxNestingDepth=%d, bottom leaves=%d, pairwise compares per validate=%d, per signature=%d",
		multisig.MaxTotalKeys, multisig.MaxNestingDepth, leaves,
		leaves*(leaves-1)/2, multisig.MaxNestingDepth*leaves*(leaves-1)/2)
	for _, n := range []int{1, 2, 4, 7, 8, 16} {
		for _, limit := range []int64{7, 16} {
			if int64(n) > limit {
				continue
			}
			b.Run(fmt.Sprintf("limit=%d/sigs=%d", limit, n), func(b *testing.B) {
				env := setupTestEnv()
				anteHandler := NewAnteHandler(env.acck, env.bankk, DefaultSigVerificationGasConsumer, defaultAnteOptions())
				params := DefaultParams()
				params.TxSigLimit = limit
				ctx := env.ctx.WithValue(AuthParamsContextKey{}, params)
				tx := judgeG1Tx(b, env, n)
				_, res, abort := anteHandler(ctx, tx, false)
				require.True(b, abort)
				b.Logf("refused: %T %s", res.Error, res.Log)
				b.ResetTimer()
				for range b.N {
					anteHandler(ctx, tx, false)
				}
			})
		}
	}
}

// Candidate 3: Params.Validate admits a limit at which a key branching at every
// level, counting exactly that many leaves, is refused for its depth.
func TestJudgeG1LimitAdmitsDepthRefusedKey(t *testing.T) {
	limit := multisig.MaxNestingDepth + 2 // 9 at head
	params := DefaultParams()
	params.TxSigLimit = int64(limit)
	t.Logf("TxSigLimit=%d Validate: %v", limit, params.Validate())

	// caterpillar: limit leaves, each level holding one leaf and one subkey.
	keys := make([]crypto.PubKey, limit)
	for i := range keys {
		keys[i] = ed25519.GenPrivKey().PubKey()
	}
	var pub crypto.PubKey = multisig.PubKeyMultisigThreshold{K: 1, PubKeys: keys[:2]}
	for _, leaf := range keys[2:] {
		pub = multisig.PubKeyMultisigThreshold{K: 1, PubKeys: []crypto.PubKey{leaf, pub}}
	}
	t.Logf("caterpillar: CountSubKeys=%d ValidateStructure: %v",
		std.CountSubKeys(pub), pub.(multisig.PubKeyMultisigThreshold).ValidateStructure())
}
