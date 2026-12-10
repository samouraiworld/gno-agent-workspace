package main

type Inner struct{ F int }

type E struct{}

func (E) Bar() string { return "bar" }

type D2 struct {
	*Inner
	E
	A int
}

func (D2) Foo() string { return "m" }

type D1 *D2

func main() {
	d2 := D2{Inner: &Inner{F: 7}, A: 5}
	var x D1 = &d2
	println(x.A)        // field promoted through the defined pointer: 5
	println(x.E.Bar())  // field selector, then method on E: bar
	println(x.F)        // field of *Inner embedded inside D2: 7
	var p *D2 = &d2
	println(p.Foo())    // value method promoted through *D2: m
	println((*x).Foo()) // explicit deref: m
}

// Output:
// 5
// bar
// 7
// m
// m
