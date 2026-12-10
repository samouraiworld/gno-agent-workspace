package gnolang

/* Run: from a gno checkout, at the PR head and at its merge base, then diff the GAS lines:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/pkg/gnolang/judge7_gas_diff_test.go \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/judge-7-gas-diff_test.go
go test -count=1 -v -run 'TestJudge7GasDiff$' ./gnovm/pkg/gnolang/ | grep GAS
git checkout b58faede2f61 && go test -count=1 -v -run 'TestJudge7GasDiff$' ./gnovm/pkg/gnolang/ | grep GAS
rm gnovm/pkg/gnolang/judge7_gas_diff_test.go
*/

import (
	"fmt"
	"strings"
	"testing"
)

// deepChainPkg: S0 embeds S1 ... embeds S<n-1>, whose pointer method M
// satisfies I; nAssert runtime assertions of &S0{} to I.
func deepChainPkg(name string, n, nAssert int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\ntype I interface{ M() }\n\n", name)
	for i := 0; i < n-1; i++ {
		fmt.Fprintf(&b, "type S%d struct{ S%d }\n", i, i+1)
	}
	fmt.Fprintf(&b, "type S%d struct{ x int }\nfunc (*S%d) M() {}\n\n", n-1, n-1)
	b.WriteString("var e any = &S0{}\nvar sink bool\n\nfunc init() {\n")
	fmt.Fprintf(&b, "\tfor i := 0; i < %d; i++ {\n\t\t_, ok := e.(I)\n\t\tsink = ok\n\t}\n}\n\nfunc main() {}\n", nAssert)
	return b.String()
}

// TestJudge7GasDiff logs the gas each embedding-heavy fixture consumes,
// for a byte-for-byte comparison between two trees.
func TestJudge7GasDiff(t *testing.T) {
	const budget = 1 << 40
	cases := []struct{ name, src string }{
		{"wideassert", buildRuntimeAssertPkg("wideassert", 32, 40, false)},
		{"wideswitch", buildRuntimeAssertPkg("wideswitch", 32, 40, true)},
		{"widepre", buildWideEmbedPkg("widepre", 64, "var x I = S{}\nvar y I = &S{}\nfunc main() {}\n")},
		{"deepchain", deepChainPkg("deepchain", 8, 30)},
		{"miss", buildWideEmbedPkg("miss", 48, "type J interface{ Z() }\nvar e any = S{}\nvar sink bool\nfunc init() { for i := 0; i < 30; i++ { _, sink = e.(J) } }\nfunc main() {}\n")},
		{"dptrfield", "package dptrfield\n\ntype D2 struct{ A int }\ntype D1 *D2\n\nvar sink int\n\nfunc init() {\n\tvar d D1 = &D2{A: 1}\n\tfor i := 0; i < 30; i++ { sink += d.A }\n}\n\nfunc main() {}\n"},
	}
	for _, c := range cases {
		panicked, val, gas := runPkgSource(t, c.name, budget, c.src)
		t.Logf("GAS %s gas=%d panicked=%v val=%v", c.name, gas, panicked, val)
	}
}
