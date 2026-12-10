/* Run: from a gno checkout at the PR head or merge base:
   cp <round>/tests/second-judge-2-embed-diff.gno gnovm/tests/files/
   go test -v -run 'TestFiles/second-judge-2-embed-diff.gno$' ./gnovm/pkg/gnolang/
   rm gnovm/tests/files/second-judge-2-embed-diff.gno
   Differential filetest: selector/method/interface lookups on roots whose
   spine has no defined pointer type (D2, *D2, W), plus field promotion
   through a defined pointer root (x.A, x.F) — output must be identical at
   the head and the merge base. */
package main

type E struct{}

func (E) Bar() string { return "bar" }

type Inner struct{ F int }

type D2 struct {
	E
	*Inner
	A int
}

func (D2) Foo() string { return "m" }

type D1 *D2 // defined pointer type: only fields promote through it
type W D2   // defined type with struct base: no pointer crossing

type I interface{ Bar() string }

func main() {
	d2 := D2{Inner: &Inner{F: 7}, A: 5}
	var x D1 = &d2
	println(x.A)        // field of D2 through the defined pointer root
	println(x.E.Bar())  // explicit field selector, then method
	println(x.F)        // field promoted from embedded *Inner inside D2, through D1
	var p *D2 = &d2
	println(p.Foo())    // method via plain pointer to D2
	println(p.Bar())    // promoted method from embedded value E via plain pointer
	w := W(d2)
	println(w.Bar())    // promoted method via defined struct type
	println(w.A)        // field via defined struct type
	var e interface{} = d2
	_, ok := e.(I)
	println(ok) // runtime assertion on an ordinary struct root
	switch e.(type) {
	case I:
		println("I")
	default:
		println("none")
	}
	println((*x).Foo()) // explicit deref method through D1
}

// Output:
// 5
// bar
// 7
// m
// bar
// bar
// 5
// true
// I
// m
