package gnolang

// Second-judge differential gas check for PR 5969 (candidate #7):
// the lookup rewrite in types.go (5-value resolveEmbedNode returns, the
// fieldsOnly flag threaded through lookup) adds per-node work but no new
// chargeCPUGas calls, so charged gas for identical embedding-heavy
// programs should be byte-identical between merge base and head.
// Run in both trees with:
//   go test -run 'TestSecondJudge7GasDiff$' -v ./gnovm/pkg/gnolang/
// and diff the GASDIFF lines.

import (
	"fmt"
	"strings"
	"testing"
)

func TestSecondJudge7GasDiff(t *testing.T) {
	// 1. Preprocess-time satisfaction checks over a wide embedding graph
	// (64 embedded types, only the last provides M; 20 assignment checks).
	var tail strings.Builder
	for i := range 20 {
		fmt.Fprintf(&tail, "var x%d I = S{}\n", i)
	}
	tail.WriteString("func main() {}\n")
	p1, v1, g1 := runPkgSource(t, "gasdiffpre", 1_000_000_000, buildWideEmbedPkg("gasdiffpre", 64, tail.String()))
	fmt.Printf("GASDIFF preprocess-wide64x20 panicked=%v val=%v gas=%d\n", p1, v1, g1)

	// 2. Runtime two-value type assertions, 48-method interface over a
	// 48-type embedding graph, 100 assertions.
	p2, v2, g2 := runRuntimeAssertPkg(t, "gasdiffrt", 1_000_000_000, 48, 100, false)
	fmt.Printf("GASDIFF runtime-assert48x100 panicked=%v val=%v gas=%d\n", p2, v2, g2)

	// 3. Runtime type switch, same shape.
	p3, v3, g3 := runRuntimeAssertPkg(t, "gasdiffsw", 1_000_000_000, 48, 100, true)
	fmt.Printf("GASDIFF runtime-switch48x100 panicked=%v val=%v gas=%d\n", p3, v3, g3)

	// 4. Runtime assertions over a smaller graph, 8 types, 8 assertions.
	p4, v4, g4 := runRuntimeAssertPkg(t, "gasdiffsmall", 1_000_000_000, 8, 8, false)
	fmt.Printf("GASDIFF runtime-assert8x8 panicked=%v val=%v gas=%d\n", p4, v4, g4)

	// 5. Fprint-style Stringer/error probes on primitive and pointer roots
	// (the hot, allocation-free path), repeated to make any walk charge
	// visible: each probe runs checkImplementedBy on the root type.
	p5, v5, g5 := runPkgSource(t, "gasdiffprobe", 1_000_000_000,
		"package gasdiffprobe\n\n"+
			"type I interface{ String() string }\n\n"+
			"func main() {\n"+
			"\tvar e interface{} = 42\n"+
			"\tfor i := 0; i < 100; i++ {\n"+
			"\t\t_, ok := e.(I)\n"+
			"\t\t_ = ok\n"+
			"\t}\n"+
			"\tprintln(\"done\")\n"+
			"}\n")
	fmt.Printf("GASDIFF runtime-probe-int-rootx100 panicked=%v val=%v gas=%d\n", p5, v5, g5)
}
