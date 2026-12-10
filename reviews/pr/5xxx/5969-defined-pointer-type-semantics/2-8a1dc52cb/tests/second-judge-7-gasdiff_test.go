package gnolang

// Second-judge artifact for PR 5969 candidate #7 (gas neutrality of the
// embedWalk lookup rewrite at gnovm/pkg/gnolang/types.go:3058).
//
// Prints exact GasConsumed for seven fixed embedding-heavy fixtures so the
// head and the merge base can be diffed line by line. Copy this file into
// gnovm/pkg/gnolang/ of a checkout of the tree under test, then:
//
//   # from a gno clone at the head 8a1dc52cb:
//   cp <this file> gnovm/pkg/gnolang/judge_g3_gasdiff_test.go
//   go test ./gnovm/pkg/gnolang/ -run 'TestJudgeG3GasDiff$' -v -count=1 | grep GASDIFF
//   # repeat at the merge base b58faede2f61, diff the GASDIFF lines.
//
// Expected: the GASDIFF lines are byte-identical between base and head
// (706630, 881630, 9295196, 9318714, 8595366, 8160767, 90253), which
// refutes any gas divergence from the rewrite. Uses the fixtures of
// iface_impl_walk_gas_test.go (same package), unchanged.

import (
	"fmt"
	"strings"
	"testing"
)

func TestJudgeG3GasDiff(t *testing.T) {
	const budget = int64(5_000_000_000)

	// 1. preprocess: 20 interface assignments over a 64-wide embedding
	var tail strings.Builder
	for i := range 20 {
		fmt.Fprintf(&tail, "var x%d I = S{}\n", i)
	}
	tail.WriteString("func main() {}\n")
	p, v, g := runPkgSource(t, "g3a", budget, buildWideEmbedPkg("g3a", 64, tail.String()))
	fmt.Printf("GASDIFF preprocess_wide64_assign20 panicked=%v val=%v gas=%d\n", p, v, g)

	// 2. preprocess: 20 explicit conversions I(S{})
	tail.Reset()
	for i := range 20 {
		fmt.Fprintf(&tail, "var y%d = I(S{})\n", i)
	}
	tail.WriteString("func main() {}\n")
	p, v, g = runPkgSource(t, "g3b", budget, buildWideEmbedPkg("g3b", 64, tail.String()))
	fmt.Printf("GASDIFF preprocess_wide64_convert20 panicked=%v val=%v gas=%d\n", p, v, g)

	// 3. runtime: 100 two-value assertions over a 48x48 wide embedding
	p, v, g = runRuntimeAssertPkg(t, "g3c", budget, 48, 100, false)
	fmt.Printf("GASDIFF runtime_assert48x100 panicked=%v val=%v gas=%d\n", p, v, g)

	// 4. runtime: 100 type-switch case I over the same shape
	p, v, g = runRuntimeAssertPkg(t, "g3d", budget, 48, 100, true)
	fmt.Printf("GASDIFF runtime_switch48x100 panicked=%v val=%v gas=%d\n", p, v, g)

	// 5. runtime: 500 lazy-bound interface method calls over 64-wide embedding
	p, v, g = runPkgSource(t, "g3e", budget, buildWideEmbedPkg("g3e", 64, lazyBoundTail(500)))
	fmt.Printf("GASDIFF runtime_lazybound64x500 panicked=%v val=%v gas=%d\n", p, v, g)

	// 6. runtime: 500 interface method-value formations over 64-wide embedding
	p, v, g = runPkgSource(t, "g3f", budget, buildWideEmbedPkg("g3f", 64, methodValueBindTail(500)))
	fmt.Printf("GASDIFF runtime_mvbind64x500 panicked=%v val=%v gas=%d\n", p, v, g)

	// 7. small shape: 8 embeds, 8 assertions
	p, v, g = runRuntimeAssertPkg(t, "g3g", budget, 8, 8, false)
	fmt.Printf("GASDIFF runtime_assert8x8 panicked=%v val=%v gas=%d\n", p, v, g)
}
