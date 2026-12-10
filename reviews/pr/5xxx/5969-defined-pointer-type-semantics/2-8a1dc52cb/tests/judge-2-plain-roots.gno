/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/tests/files/judge-2-plain-roots.gno \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/judge-2-plain-roots.gno
go test -v -run 'TestFiles/judge-2-plain-roots.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/judge-2-plain-roots.gno
*/
// Roots with no defined pointer type in their spine: shadowing, deep
// promotion through value and pointer embeds, interface embeds, and a
// defined struct type whose base is a defined struct.
package main

type L3 struct{ Z int }

func (L3) Deep() string { return "deep" }

type L2 struct{ *L3 }

func (*L2) Mid() string { return "mid" }

type L1 struct {
	L2
	Z int
}

type Named L1

type Greeter interface{ Greet() string }

type G struct{}

func (G) Greet() string { return "hi" }

type WithI struct{ Greeter }

type Shadow struct {
	L1
	Deep string
}

type DeepI interface{ Deep() string }

type MidI interface{ Mid() string }

func main() {
	l1 := L1{L2: L2{L3: &L3{Z: 3}}, Z: 1}
	println(l1.Z, l1.L3.Z, l1.Deep(), l1.Mid())
	n := Named(l1)
	println(n.Z, n.L3.Z, n.Deep())
	w := WithI{Greeter: G{}}
	println(w.Greet())
	s := Shadow{L1: l1, Deep: "field"}
	println(s.Deep)

	var a any = l1
	_, d := a.(DeepI)
	_, m := a.(MidI)
	var b any = &l1
	_, m2 := b.(MidI)
	var c any = n
	_, d3 := c.(DeepI)
	var e any = s
	_, d4 := e.(DeepI)
	var f any = w
	_, g := f.(Greeter)
	println(d, m, m2, d3, d4, g)
}

// Output:
// 1 3 deep mid
// 1 3 deep
// hi
// field
// true false true true false true
