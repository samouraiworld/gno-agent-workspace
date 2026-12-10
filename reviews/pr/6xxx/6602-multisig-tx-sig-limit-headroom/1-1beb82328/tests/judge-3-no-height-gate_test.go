package auth

// Judge artifact for candidate #3 of gnolang/gno#6602: the same tx_sig_limit
// write gets a different result on the head binary than on the merge base, and
// nothing in Params.Validate or WillSetParam reads the block height, so a
// replayed block holding such a write would change result. It shows the rule
// moves without a gate; whether gnoland-1 recorded such a write after height
// 2,158,759 needs the chain's tx index.
//
// Run from a plain clone, at the head and at the merge base:
//   cp judge-3-no-height-gate_test.go tm2/pkg/sdk/auth/
//   go test ./tm2/pkg/sdk/auth/ -run TestJudge3NoHeightGate -v

import "testing"

func TestJudge3NoHeightGate(t *testing.T) {
	for _, limit := range []int64{8, 16} {
		p := DefaultParams()
		p.TxSigLimit = limit
		t.Logf("tx_sig_limit=%d: Validate() = %v", limit, p.Validate())
	}
}
