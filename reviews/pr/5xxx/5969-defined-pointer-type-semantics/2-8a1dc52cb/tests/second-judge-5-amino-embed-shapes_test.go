package gnolang

import (
	"fmt"
	"testing"
)

func zzsjFuncType() *FuncType {
	return &FuncType{
		Results: []FieldType{{Type: StringType}},
	}
}

// TestZZSecondJudgeShapes probes findEmbeddedFieldType over type graphs
// shaped like amino-decoded ones (FieldType.Embedded set directly, bypassing
// fillEmbeddedName) plus defined-pointer selector roots. It reports, never
// asserts, so every shape's outcome (status or panic) stays visible.
func TestZZSecondJudgeShapes(t *testing.T) {
	ft := zzsjFuncType()
	fooV := &FuncValue{Name: "Foo", Type: ft, PkgPath: "main"}
	D2 := &DeclaredType{
		PkgPath: "main", Name: "D2",
		Base: &StructType{PkgPath: "main", Fields: []FieldType{
			{Name: "A", Type: StringType},
		}},
		Methods: []TypedValue{{T: ft, V: fooV}},
	}
	D1 := &DeclaredType{PkgPath: "main", Name: "D1", Base: &PointerType{Elt: D2}}
	mft := zzsjFuncType()
	I := &DeclaredType{
		PkgPath: "main", Name: "I",
		Base: &InterfaceType{PkgPath: "main", Methods: []FieldType{
			{Name: "M", Type: mft},
		}},
	}
	pI := &PointerType{Elt: I}

	aminoEmbD1 := &StructType{PkgPath: "main", Fields: []FieldType{
		{Name: "D1", Type: D1, Embedded: true},
	}}
	aminoEmbPtrD1 := &StructType{PkgPath: "main", Fields: []FieldType{
		{Name: "D1", Type: &PointerType{Elt: D1}, Embedded: true},
	}}
	aminoEmbPtrI := &StructType{PkgPath: "main", Fields: []FieldType{
		{Name: "I", Type: pI, Embedded: true},
	}}

	shapes := []struct {
		label string
		root  Type
		name  Name
	}{
		{"amino-struct-emb-D1-method", aminoEmbD1, "Foo"},
		{"amino-struct-emb-D1-field", aminoEmbD1, "A"},
		{"amino-struct-emb-ptrD1-field", aminoEmbPtrD1, "A"},
		{"amino-struct-emb-ptrD1-method", aminoEmbPtrD1, "Foo"},
		{"amino-struct-emb-ptrI-method", aminoEmbPtrI, "M"},
		{"root-ptr-to-declared-iface", pI, "M"},
		{"root-D1-method", D1, "Foo"},
		{"root-D1-field", D1, "A"},
		{"root-ptr-D1-field", &PointerType{Elt: D1}, "A"},
		{"root-ptr-D1-method", &PointerType{Elt: D1}, "Foo"},
	}
	for _, s := range shapes {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("SHAPE %s name=%s PANIC: %v\n", s.label, s.name, r)
				}
			}()
			trail, _, _, _, status := findEmbeddedFieldType(nil, "main", s.root, s.name)
			fmt.Printf("SHAPE %s name=%s status=%v trail=%v\n", s.label, s.name, status, trail)
		}()
	}
}
