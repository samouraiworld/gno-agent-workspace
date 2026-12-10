package gnolang

/* Run: from a gno checkout at 8a1dc52cb (gnolang/gno#5969 head), then at its merge base b58faede2f61:
cp judge-5-defptr-trail.go gnovm/pkg/gnolang/judge5_defptr_test.go
go test -v -count=1 -run 'TestJudge5DefPtrTrail' ./gnovm/pkg/gnolang/
rm gnovm/pkg/gnolang/judge5_defptr_test.go

Builds defined-pointer selector shapes directly in memory, as the amino
decode path does (FieldType.Embedded set without fillEmbeddedName), and
asserts findEmbeddedFieldType never panics "should not happen" in
buildEmbeddedTrail.
*/

import (
	"fmt"
	"testing"
)

const j5pkg = "j5"

func j5decl(name string, base Type, methods ...string) *DeclaredType {
	dt := &DeclaredType{PkgPath: j5pkg, Name: Name(name), Base: base}
	for _, m := range methods {
		ft := &FuncType{Params: []FieldType{{Name: "self", Type: dt}}, Results: []FieldType{}}
		dt.Methods = append(dt.Methods, TypedValue{T: ft, V: &FuncValue{Type: ft, IsMethod: true, Source: &FuncDecl{}, Name: Name(m), PkgPath: j5pkg, body: []Stmt{}}})
	}
	return dt
}

func j5struct(fields ...FieldType) *StructType {
	return &StructType{PkgPath: j5pkg, Fields: fields}
}

func j5emb(t Type) FieldType {
	name := ""
	switch ct := t.(type) {
	case *DeclaredType:
		name = string(ct.Name)
	case *PointerType:
		name = string(ct.Elt.(*DeclaredType).Name)
	}
	return FieldType{Name: Name(name), Type: t, Embedded: true}
}

func j5field(name string, t Type) FieldType { return FieldType{Name: Name(name), Type: t} }

func j5run(t Type, n Name) (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = fmt.Sprintf("PANIC %v", r)
		}
	}()
	trail, _, _, _, st := findEmbeddedFieldType(nil, j5pkg, t, n)
	return fmt.Sprintf("status=%d trail=%v", st, trail)
}

func TestJudge5DefPtrTrail(t *testing.T) {
	type shape struct {
		name string
		typ  func() Type
		sel  Name
	}
	shapes := []shape{
		{"method47: var x D1; x.Foo (D1 *D2, D2.Foo)", func() Type {
			d2 := j5decl("D2", j5struct(), "Foo")
			return j5decl("D1", &PointerType{Elt: d2})
		}, "Foo"},
		{"D1 *D2, D2 struct{E}, E.Foo; x.Foo", func() Type {
			e := j5decl("E", j5struct(), "Foo")
			d2 := j5decl("D2", j5struct(j5emb(e)), "")
			d2.Methods = nil
			return j5decl("D1", &PointerType{Elt: d2})
		}, "Foo"},
		{"D1 *D2, D2 struct{I}, I interface{Foo}; x.Foo", func() Type {
			it := j5decl("I", &InterfaceType{PkgPath: j5pkg, Methods: []FieldType{{Name: "Foo", Type: &FuncType{}}}})
			d2 := j5decl("D2", j5struct(j5emb(it)))
			return j5decl("D1", &PointerType{Elt: d2})
		}, "Foo"},
		{"decoded S struct{D1}, D2.Foo; s.Foo", func() Type {
			d2 := j5decl("D2", j5struct(), "Foo")
			d1 := j5decl("D1", &PointerType{Elt: d2})
			return j5decl("S", j5struct(j5emb(d1)))
		}, "Foo"},
		{"decoded *S, S struct{D1}, D2.Foo; p.Foo", func() Type {
			d2 := j5decl("D2", j5struct(), "Foo")
			d1 := j5decl("D1", &PointerType{Elt: d2})
			return &PointerType{Elt: j5decl("S", j5struct(j5emb(d1)))}
		}, "Foo"},
		{"decoded S struct{*D1}, D2.Foo; s.Foo", func() Type {
			d2 := j5decl("D2", j5struct(), "Foo")
			d1 := j5decl("D1", &PointerType{Elt: d2})
			return j5decl("S", j5struct(j5emb(&PointerType{Elt: d1})))
		}, "Foo"},
		{"decoded S struct{D1}, D2 struct{E}, E.Foo; s.Foo", func() Type {
			e := j5decl("E", j5struct(), "Foo")
			d2 := j5decl("D2", j5struct(j5emb(e)))
			d1 := j5decl("D1", &PointerType{Elt: d2})
			return j5decl("S", j5struct(j5emb(d1)))
		}, "Foo"},
		{"decoded S struct{D1}, D2 struct{X int}; s.X", func() Type {
			d2 := j5decl("D2", j5struct(j5field("X", IntType)))
			d1 := j5decl("D1", &PointerType{Elt: d2})
			return j5decl("S", j5struct(j5emb(d1)))
		}, "X"},
		{"decoded S struct{D1; D3}, both crossing to Foo; s.Foo", func() Type {
			d2 := j5decl("D2", j5struct(), "Foo")
			d4 := j5decl("D4", j5struct(), "Foo")
			d1 := j5decl("D1", &PointerType{Elt: d2})
			d3 := j5decl("D3", &PointerType{Elt: d4})
			return j5decl("S", j5struct(j5emb(d1), j5emb(d3)))
		}, "Foo"},
		{"decoded S struct{D1}, D2 struct{D3}, D3 *D4, D4.Foo; s.Foo", func() Type {
			d4 := j5decl("D4", j5struct(), "Foo")
			d3 := j5decl("D3", &PointerType{Elt: d4})
			d2 := j5decl("D2", j5struct(j5emb(d3)))
			d1 := j5decl("D1", &PointerType{Elt: d2})
			return j5decl("S", j5struct(j5emb(d1)))
		}, "Foo"},
		{"decoded S struct{D1}, D1 *I (I interface{Foo}); s.Foo", func() Type {
			it := j5decl("I", &InterfaceType{PkgPath: j5pkg, Methods: []FieldType{{Name: "Foo", Type: &FuncType{}}}})
			d1 := j5decl("D1", &PointerType{Elt: it})
			return j5decl("S", j5struct(j5emb(d1)))
		}, "Foo"},
		{"decoded S struct{T}, T struct{D1}, D2.Foo; s.Foo", func() Type {
			d2 := j5decl("D2", j5struct(), "Foo")
			d1 := j5decl("D1", &PointerType{Elt: d2})
			tt := j5decl("T", j5struct(j5emb(d1)))
			return j5decl("S", j5struct(j5emb(tt)))
		}, "Foo"},
		{"B *C, A *B, C.Foo (ptr12 chain); a.Foo", func() Type {
			c := j5decl("C", j5struct(), "Foo")
			b := j5decl("B", &PointerType{Elt: c})
			return j5decl("A", &PointerType{Elt: b})
		}, "Foo"},
		{"D1 *D2, D2 gated foreign foo then field; x.foo", func() Type {
			d2 := j5decl("D2", j5struct(j5field("foo", IntType)), "foo")
			d2.PkgPath = "other"
			d2.Base.(*StructType).PkgPath = "other"
			return j5decl("D1", &PointerType{Elt: d2})
		}, "foo"},
	}
	panics := 0
	for _, s := range shapes {
		res := j5run(s.typ(), s.sel)
		t.Logf("%-60s => %s", s.name, res)
		if len(res) >= 5 && res[:5] == "PANIC" {
			panics++
		}
	}
	if panics > 0 {
		t.Errorf("%d of %d shapes panicked", panics, len(shapes))
	}
}
