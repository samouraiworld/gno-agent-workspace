package auth

// Judge artifact for candidate #1 of gnolang/gno#6602: the CheckTx work a
// refused transaction gets for free, as it grows with the number of signers
// that pass before the one that fails, and with the multisig key bounds.
//
// Each passing signer is an account keyed by w 1-of-1 wrappers over a 1-of-m
// threshold key holding one real secp256k1 leaf and m-1 threshold keys with no
// constituents (distinct K). std.CountSubKeys counts it as 1, so N of them fit
// a TxSigLimit of N+1. Each signs the legacy payload, so the ante handler calls
// VerifyBytes twice for it. A last signer with a garbage signature makes the
// ante handler refuse the transaction, committing nothing.
//
// Shapes: "bare" (the leaf alone), "chain" (w+1 levels of 1-of-1 over the
// leaf, no padding), "w4m9" (14 keys, depth 5, the base's MaxTotalKeys) and
// "w6m25" (32 keys, depth 7, the head's MaxTotalKeys). padded-minus-chain
// isolates the duplicate scan that validate reruns at every level.
//
// Run from a plain clone, at the head and at the merge base:
//   cp judge-1-padded-signers_test.go tm2/pkg/sdk/auth/
//   go test ./tm2/pkg/sdk/auth/ -run '^$' -bench BenchmarkJudge1PaddedSigners -benchtime 300x

import (
	"crypto/rand"
	"fmt"
	"strings"
	"testing"

	"github.com/gnolang/gno/tm2/pkg/crypto"
	"github.com/gnolang/gno/tm2/pkg/crypto/multisig"
	tu "github.com/gnolang/gno/tm2/pkg/sdk/testutils"
	"github.com/gnolang/gno/tm2/pkg/std"
)

type judge1Shape struct {
	name     string
	bare     bool
	wrappers int
	m        int // width of the bottom key; 1 means no padding
}

func judge1Key(leaf crypto.PubKey, s judge1Shape) crypto.PubKey {
	if s.bare {
		return leaf
	}
	keys := []crypto.PubKey{leaf}
	for k := 1; k < s.m; k++ {
		keys = append(keys, multisig.PubKeyMultisigThreshold{K: uint(k)})
	}
	var pub crypto.PubKey = multisig.PubKeyMultisigThreshold{K: 1, PubKeys: keys}
	for range s.wrappers {
		pub = multisig.PubKeyMultisigThreshold{K: 1, PubKeys: []crypto.PubKey{pub}}
	}
	return pub
}

func judge1Sig(sig []byte, s judge1Shape) []byte {
	if s.bare {
		return sig
	}
	ms := multisig.NewMultisig(s.m)
	ms.AddSignature(sig, 0)
	out := ms.Marshal()
	for range s.wrappers {
		o := multisig.NewMultisig(1)
		o.AddSignature(out, 0)
		out = o.Marshal()
	}
	return out
}

// judge1Tx builds the transaction; withBad adds the failing last signer.
func judge1Tx(b *testing.B, env testEnv, s judge1Shape, n int, withBad bool) std.Tx {
	b.Helper()
	fee := tu.NewTestFee()
	fee.GasWanted = 9_000_000
	type signer struct {
		priv crypto.PrivKey
		pub  crypto.PubKey
		acc  std.Account
	}
	var signers []signer
	total := n
	if withBad {
		total++
	}
	addrs := make([]crypto.Address, total)
	for i := range total {
		priv, leaf, _ := tu.KeyTestPubAddr()
		pub := leaf
		if i < n {
			pub = judge1Key(leaf, s)
		}
		acc := env.acck.NewAccountWithAddress(env.ctx, pub.Address())
		if err := acc.SetCoins(std.Coins{fee.GasFee}); err != nil {
			b.Fatal(err)
		}
		env.acck.SetAccount(env.ctx, acc)
		addrs[i] = acc.GetAddress()
		signers = append(signers, signer{priv, pub, acc})
	}
	tx := std.Tx{Msgs: []std.Msg{tu.NewTestMsg(addrs...)}, Fee: fee}
	for i, sg := range signers {
		legacy, err := tx.GetSignBytesLegacy(env.ctx.ChainID(), sg.acc.GetAccountNumber(), sg.acc.GetSequence())
		if err != nil {
			b.Fatal(err)
		}
		var sig []byte
		if i < n {
			raw, err := sg.priv.Sign(legacy)
			if err != nil {
				b.Fatal(err)
			}
			sig = judge1Sig(raw, s)
		} else {
			sig = make([]byte, 64)
			rand.Read(sig)
		}
		tx.Signatures = append(tx.Signatures, std.Signature{PubKey: sg.pub, Signature: sig})
	}
	return tx
}

// BenchmarkJudge1VerifyBytes is one VerifyBytes call on one passing signer's
// key, padded and unpadded: the difference is validate's duplicate scan rerun
// at every level, the cost the candidate says the ADR prices per call only.
func BenchmarkJudge1VerifyBytes(b *testing.B) {
	msg := []byte("judge-1 payload")
	for _, s := range []judge1Shape{
		{name: "chain-w4", wrappers: 4, m: 1},
		{name: "w4m9", wrappers: 4, m: 9},
		{name: "chain-w6", wrappers: 6, m: 1},
		{name: "w6m25", wrappers: 6, m: 25},
	} {
		b.Run(s.name, func(b *testing.B) {
			priv, leaf, _ := tu.KeyTestPubAddr()
			pub := judge1Key(leaf, s)
			raw, err := priv.Sign(msg)
			if err != nil {
				b.Fatal(err)
			}
			sig := judge1Sig(raw, s)
			if !pub.VerifyBytes(msg, sig) {
				b.Skip("refused by this tree's bounds")
			}
			b.ResetTimer()
			for range b.N {
				pub.VerifyBytes(msg, sig)
			}
		})
	}
}

func BenchmarkJudge1PaddedSigners(b *testing.B) {
	shapes := []judge1Shape{
		{name: "bare", bare: true},
		{name: "chain-w4", wrappers: 4, m: 1},
		{name: "w4m9", wrappers: 4, m: 9},
		{name: "chain-w6", wrappers: 6, m: 1},
		{name: "w6m25", wrappers: 6, m: 25},
	}
	for _, s := range shapes {
		for _, n := range []int{1, 6, 15} {
			b.Run(fmt.Sprintf("%s/N=%d", s.name, n), func(b *testing.B) {
				env := setupTestEnv()
				params := DefaultParams()
				params.TxSigLimit = int64(n + 1)
				cp := *env.ctx.ConsensusParams()
				blk := *cp.Block
				blk.MaxTxBytes = 1 << 20
				cp.Block = &blk
				ctx := env.ctx.WithValue(AuthParamsContextKey{}, params).WithConsensusParams(&cp)
				env.ctx = ctx
				ante := NewAnteHandler(env.acck, env.bankk, DefaultSigVerificationGasConsumer, defaultAnteOptions())

				// Precondition: without the bad signer the same signers pass,
				// so the work measured below is the passing path.
				good := judge1Tx(b, env, s, n, false)
				_, res, abort := ante(ctx.WithMultiStore(ctx.MultiStore().MultiCacheWrap()), good, false)
				if abort || !res.IsOK() {
					b.Skipf("shape refused when every signer is good: %s", res.Log)
				}

				bad := judge1Tx(b, env, s, n, true)
				_, res, abort = ante(ctx.WithMultiStore(ctx.MultiStore().MultiCacheWrap()), bad, false)
				if !abort {
					b.Fatal("bad tx accepted")
				}
				if !strings.Contains(res.Log, "signature verification failed") {
					b.Fatalf("bad tx refused for another reason: %s", res.Log)
				}
				b.ResetTimer()
				for range b.N {
					ante(ctx.WithMultiStore(ctx.MultiStore().MultiCacheWrap()), bad, false)
				}
			})
		}
	}
}
