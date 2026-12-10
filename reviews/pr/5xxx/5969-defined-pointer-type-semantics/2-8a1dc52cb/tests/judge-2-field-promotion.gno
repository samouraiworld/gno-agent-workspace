/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/tests/files/judge-2-field-promotion.gno \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/judge-2-field-promotion.gno
go test -v -run 'TestFiles/judge-2-field-promotion.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/judge-2-field-promotion.gno
*/
// Field promotion through a defined pointer type, and *D2 method sets.
package main

type E struct{}

func (E) Bar() string { return "bar" }

type Inner struct{ F int }

func (Inner) In() string { return "in" }

type V struct{}

func (V) Val() string { return "val" }

func (*V) Ptr() string { return "ptr" }

type D2 struct {
	E
	*Inner
	V
	A int
}

func (D2) Foo() string { return "foo" }

type D1 *D2

type BarI interface{ Bar() string }

type PtrI interface{ Ptr() string }

func main() {
	d2 := D2{A: 5, Inner: &Inner{F: 9}}
	var x D1 = &d2
	println(x.A)
	println(x.E.Bar())
	println(x.F)
	println(x.Inner.In())
	println((*x).Foo())
	println((*x).In())
	x.A = 6
	println(d2.A)

	var p *D2 = &d2
	println(p.Foo())
	println(p.Bar())
	println(p.In())
	println(p.Val())
	println(p.Ptr())
	println(p.F)

	var e any = p
	_, ok1 := e.(BarI)
	_, ok2 := e.(PtrI)
	var e2 any = d2
	_, ok3 := e2.(PtrI)
	_, ok4 := e2.(BarI)
	println(ok1, ok2, ok3, ok4)
}

// Output:
// 5
// bar
// 9
// in
// foo
// in
// 6
// foo
// bar
// in
// val
// ptr
// 9
// true true false true
