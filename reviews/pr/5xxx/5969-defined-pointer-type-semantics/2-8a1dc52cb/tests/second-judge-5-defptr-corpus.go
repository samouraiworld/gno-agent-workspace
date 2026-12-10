/* Run: from a gno checkout, place this file at gnovm/pkg/gnolang/zz_secondjudge5_corpus_test.go and run
     review-sandbox <tree> -- go test ./gnovm/pkg/gnolang/ -run 'TestZZSecondJudge5DefPtrCorpus' -v -count=1
   At head 8a1dc52cb3781a0c1043346e7fb43811aab8b2e4: PASS, 25 shapes, 0 "should not happen" panics.
   At merge base b58faede2f6164f75146addc34eeb30856488e2e: FAIL, 12 of 25 shapes panic "should not happen".
   rm gnovm/pkg/gnolang/zz_secondjudge5_corpus_test.go */
package gnolang_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	gno "github.com/gnolang/gno/gnovm/pkg/gnolang"
)

// Second-judge corpus for PR #5969 candidate 5 (types.go buildEmbeddedTrail
// "should not happen" default branch): a spread of defined-pointer selector
// shapes. Fails if any shape panics "should not happen"; every other outcome
// (clean preprocess error, runtime error, success) is only logged.
func TestZZSecondJudge5DefPtrCorpus(t *testing.T) {
	corpus := map[string]string{
		"m47_method_direct": `package main
type D2 struct{}
func (D2) Foo() string { return "m" }
type D1 *D2
func main() {
	var x D1
	_ = x.Foo
}
`,
		"m47_method_value": `package main
type D2 struct{}
func (D2) Foo() string { return "m" }
type D1 *D2
func main() {
	var x D1
	f := x.Foo
	_ = f
}
`,
		"m48_method_via_embedded_struct": `package main
type E struct{}
func (E) Bar() string { return "bar" }
type D2 struct{ E }
type D1 *D2
func main() {
	var x D1
	_ = x.Bar
}
`,
		"m49_method_via_embedded_iface": `package main
type I interface{ Baz() string }
type D2 struct{ I }
type D1 *D2
func main() {
	var x D1
	_ = x.Baz
}
`,
		"m50_fields_promote": `package main
type E struct{}
func (E) Bar() string { return "bar" }
type D2 struct {
	E
	A int
}
func (D2) Foo() string { return "m" }
type D1 *D2
func main() {
	d2 := D2{A: 5}
	var x D1 = &d2
	println(x.A)
	println(x.E.Bar())
	println((*x).Foo())
}
`,
		"p12_double_crossing_field": `package main
type C struct{ F int }
type B *C
type A *B
func main() {
	var x A
	_ = x.F
}
`,
		"p24_double_crossing_method": `package main
type D2 struct{}
func (D2) Foo() string { return "m" }
type D3 *D2
type D1 *D3
func main() {
	var x D1
	_ = x.Foo
}
`,
		"p13_ptr_to_defined_iface": `package main
type B interface{ M() string }
type A *B
func main() {
	var x A
	_ = x.M
}
`,
		"p14_star_D1_root_field": `package main
type D2 struct{ A int }
type D1 *D2
func main() {
	var p *D1
	_ = p.A
}
`,
		"p14b_star_D1_root_method": `package main
type D2 struct{}
func (D2) Foo() string { return "m" }
type D1 *D2
func main() {
	var p *D1
	_ = p.Foo
}
`,
		"p23_double_ptr_root": `package main
type D2 struct{ A int }
type D1 *D2
func main() {
	var pp **D1
	_ = pp.A
}
`,
		"p15_iface_sat": `package main
type D2 struct{}
func (D2) Foo() string { return "m" }
type D1 *D2
type I interface{ Foo() string }
func main() {
	var x D1
	var _ I = x
}
`,
		"p22_iface_methodset_anon": `package main
type D2 struct{}
func (D2) String() string { return "S" }
type D1 *D2
func main() {
	var x D1
	var _ interface{ String() string } = x
}
`,
		"p16_ambiguous": `package main
type M struct{}
func (M) F() string { return "foo" }
type V struct{ F int }
type D2 struct {
	M
	V
}
type D1 *D2
func main() {
	d2 := D2{V: V{F: 7}}
	var x D1 = &d2
	println(x.F)
}
`,
		"p17_shadowed": `package main
type M struct{}
func (M) F() string { return "foo" }
type Inner struct{ F int }
type W struct{ Inner }
type D2 struct {
	M
	W
}
type D1 *D2
func main() {
	var x D1
	_ = x.F
}
`,
		"s64_embed_D1": `package main
type D2 struct{}
func (D2) Foo() string { return "m" }
type D1 *D2
type S struct{ D1 }
func main() {
	var s S
	_ = s.Foo
}
`,
		"s64b_embed_star_D1": `package main
type D2 struct{}
func (D2) Foo() string { return "m" }
type D1 *D2
type S struct{ *D1 }
func main() {
	var s S
	_ = s.Foo
}
`,
		"s64c_embed_alias_ptr": `package main
type D2 struct{ A int }
type P = *D2
type S struct{ P }
func main() {
	var s S
	s.P = &D2{A: 3}
	println(s.A)
}
`,
		"s66_embed_alias_of_defined_ptr": `package main
type D2 struct{}
type D1 *D2
type P = D1
type S struct{ P }
func main() {
	var s S
	_ = s
}
`,
		"s65_embed_star_iface": `package main
type I interface{ M() string }
type S struct{ *I }
func main() {
	var s S
	_ = s.M
}
`,
		"x_field_depth2_crossing": `package main
type Inner struct{ F int }
type W struct{ Inner }
type D2 struct {
	W
	A int
}
type D1 *D2
func main() {
	d2 := D2{W: W{Inner: Inner{F: 9}}}
	var x D1 = &d2
	println(x.F)
	println(x.A)
}
`,
		"x_method_via_embedded_ptr_field": `package main
type E struct{}
func (E) Bar() string { return "bar" }
type D2 struct{ *E }
type D1 *D2
func main() {
	var x D1
	_ = x.Bar
}
`,
		"x_field_via_embedded_ptr_field": `package main
type E struct{ A int }
type D2 struct{ *E }
type D1 *D2
func main() {
	e := E{A: 4}
	d2 := D2{E: &e}
	var x D1 = &d2
	println(x.A)
}
`,
		"x_field_depth0_crossing": `package main
type D2 struct{ A int }
type D1 *D2
func main() {
	d2 := D2{A: 2}
	var x D1 = &d2
	println(x.A)
}
`,
		"x_field_with_iface_embed": `package main
type BI interface{ M() string }
type D2 struct {
	BI
	A int
}
type D1 *D2
func main() {
	d2 := D2{A: 6}
	var x D1 = &d2
	println(x.A)
}
`,
	}
	bad := 0
	for _, name := range slices.Sorted(maps.Keys(corpus)) {
		src := corpus[name]
		panicked := ""
		func() {
			defer func() {
				if r := recover(); r != nil {
					panicked = fmt.Sprint(r)
				}
			}()
			m := gno.NewMachine("main", nil)
			n := m.MustParseFile("main.gno", src)
			m.RunFiles(n)
		}()
		if strings.Contains(panicked, "should not happen") {
			bad++
			t.Errorf("case %s: PANIC should-not-happen: %.300s", name, panicked)
		} else {
			t.Logf("case %s: outcome=%.200s", name, panicked)
		}
	}
	t.Logf("corpus size %d, should-not-happen panics: %d", len(corpus), bad)
	if bad > 0 {
		t.Fatalf("%d/%d shapes panicked \"should not happen\"", bad, len(corpus))
	}
}
