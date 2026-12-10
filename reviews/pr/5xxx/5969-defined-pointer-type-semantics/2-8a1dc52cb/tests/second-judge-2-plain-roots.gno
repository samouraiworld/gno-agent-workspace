package main

import "fmt"

type E struct{}

func (E) Bar() string    { return "bar" }
func (E) String() string { return "E!" }

type Inner2 struct{ F int }

type S struct {
	E
	*Inner2
	A int
}

type I interface{ Bar() string }

func main() {
	s := S{E: E{}, Inner2: &Inner2{F: 9}, A: 3}
	println(s.A)   // 3
	println(s.Bar()) // promoted value method: bar
	println(s.F)   // field via embedded pointer: 9
	f := s.Bar     // method value
	println(f())   // bar
	var i I = s    // static interface satisfaction
	println(i.Bar()) // bar
	var e any = s
	_, ok := e.(I) // runtime assertion on a plain struct root
	println(ok)    // true
	switch e.(type) {
	case I:
		println("I")
	default:
		println("none")
	}
	var pe any = &s
	_, ok2 := pe.(I) // runtime assertion on a pointer root
	println(ok2)     // true
	fmt.Println(s)   // runtime Stringer probe: E!
}

// Output:
// 3
// bar
// 9
// bar
// bar
// true
// I
// true
// E!
