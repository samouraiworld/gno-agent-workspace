package gnolang

// Run: from a gno checkout, at the head and at the merge base:
//   cp judge7_gas_test.go gnovm/pkg/gnolang/
//   go test -v -count=1 -run 'TestJudge7GasNeutral$' ./gnovm/pkg/gnolang/
//   rm gnovm/pkg/gnolang/judge7_gas_test.go
// Prints the gas each valid embedding-heavy program consumes (preprocess +
// runtime on one meter); identical lines at head and base mean the lookup
// rewrite is gas-neutral on these inputs.

import (
	"fmt"
	"strings"
	"testing"
)

func judge7DeepChain(n int) string {
	var b strings.Builder
	b.WriteString("package p\n\ntype I interface{ M(); N() }\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "type C%d struct{ C%d; F%d int }\n", i, i+1, i)
	}
	fmt.Fprintf(&b, "type C%d struct{ X int }\nfunc (C%d) M() {}\nfunc (*C%d) N() {}\n", n, n, n)
	b.WriteString("var e any = &C0{}\nvar sink bool\nvar v int\n")
	b.WriteString("func init() {\n\tfor i := 0; i < 20; i++ {\n\t\t_, ok := e.(I)\n\t\tsink = ok\n\t\tswitch e.(type) {\n\t\tcase I:\n\t\t\tsink = true\n\t\t}\n\t}\n")
	b.WriteString("\tc := &C0{}\n\tc.M()\n\tc.N()\n\tv = c.X\n\tf := c.M\n\tf()\n}\nfunc main() {}\n")
	return b.String()
}

func judge7Diamond() string {
	return `package p

type I interface{ A(); B(); C() }
type L struct{ X int }
func (L) A() {}
type R struct{ Y int }
func (*R) B() {}
type M1 struct{ L; *R }
type M2 struct{ L }
type Top struct{ M1; M2; Z int }
func (Top) C() {}
type P *Top
type Q *M1

var e any = &Top{M1: M1{R: &R{}}}
var sink bool
var v int

func init() {
	for i := 0; i < 30; i++ {
		_, ok := e.(I)
		sink = ok
	}
	var p P = &Top{M1: M1{R: &R{}}}
	v = p.Z + p.Y
	var q Q = &M1{R: &R{}}
	v = q.X + q.Y
	t := Top{M1: M1{R: &R{}}}
	t.M1.A()
	t.B()
	t.C()
}
func main() {}
`
}

func TestJudge7GasNeutral(t *testing.T) {
	cases := []struct{ name, src string }{
		{"wide8", buildWideEmbedPkg("p", 8, "var e any = S{}\nvar sink bool\nfunc init() { for i := 0; i < 50; i++ { _, ok := e.(I); sink = ok } }\nfunc main() {}\n")},
		{"wide64", buildWideEmbedPkg("p", 64, "var x I = S{}\nfunc main() { x.M() }\n")},
		{"rtassert16", buildRuntimeAssertPkg("p", 16, 40, false)},
		{"rtswitch16", buildRuntimeAssertPkg("p", 16, 40, true)},
		{"deep7", judge7DeepChain(7)},
		{"diamond", judge7Diamond()},
	}
	for _, c := range cases {
		panicked, val, gas := runPkgSource(t, "p", 1_000_000_000, c.src)
		fmt.Printf("JUDGE7 %s panicked=%v val=%v gas=%d\n", c.name, panicked, val, gas)
	}
}
