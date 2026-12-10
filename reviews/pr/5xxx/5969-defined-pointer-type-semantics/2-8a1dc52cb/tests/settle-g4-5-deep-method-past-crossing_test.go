/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/pkg/gnolang/zz_settle_g4_5_test.go \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/settle-g4-5-deep-method-past-crossing_test.go
go test -v -run 'TestSettleG45DeepMethodPastCrossing$' ./gnovm/pkg/gnolang/
rm gnovm/pkg/gnolang/zz_settle_g4_5_test.go

Builds, by hand, the type graph an amino-decoded store would hand the VM
(FieldType.Embedded set directly, never through fillEmbeddedName):

	type E struct{}
	func (*E) Bar() string
	type D2 struct{ E }
	type D1 *D2
	type S struct{ D1 }   // rejected at head by fillEmbeddedName, and by go/types

and selects Bar on S. The defined-pointer crossing sits inside the level-1
entry D1, whose fieldsOnlyOut lookup discards, so E's pointer method wins at
level 2 unflagged and buildEmbeddedTrail reaches D1's DeclaredType default.
Controls: Bar declared on D2 itself (the crossing and the method share D1's
spine) and a field X on E reached through the same crossing.
*/
package gnolang

import (
	"fmt"
	rdebug "runtime/debug"
	"strings"
	"testing"
)

func settleG45Graph(methodOnD2 bool) (S *DeclaredType) {
	E := &DeclaredType{PkgPath: "main", Name: "E", Base: &StructType{PkgPath: "main", Fields: []FieldType{
		{Name: "X", Type: IntType},
	}}}
	D2 := &DeclaredType{PkgPath: "main", Name: "D2", Base: &StructType{PkgPath: "main", Fields: []FieldType{
		{Name: "E", Type: E, Embedded: true},
	}}}
	owner := E
	if methodOnD2 {
		owner = D2
	}
	mt := &FuncType{
		Params:  []FieldType{{Name: "r", Type: &PointerType{Elt: owner}}},
		Results: []FieldType{{Type: StringType}},
	}
	owner.Methods = []TypedValue{{T: mt, V: &FuncValue{Name: "Bar", Type: mt, PkgPath: "main"}}}
	D1 := &DeclaredType{PkgPath: "main", Name: "D1", Base: &PointerType{Elt: D2}}
	return &DeclaredType{PkgPath: "main", Name: "S", Base: &StructType{PkgPath: "main", Fields: []FieldType{
		{Name: "D1", Type: D1, Embedded: true},
	}}}
}

func TestSettleG45DeepMethodPastCrossing(t *testing.T) {
	shapes := []struct {
		label      string
		methodOnD2 bool
		ptrRoot    bool
		name       Name
	}{
		{"S{D1}.Bar method-on-E (deep)", false, false, "Bar"},
		{"*S{D1}.Bar method-on-E (deep)", false, true, "Bar"},
		{"S{D1}.Bar method-on-D2 (control)", true, false, "Bar"},
		{"S{D1}.X field-on-E (control)", false, false, "X"},
	}
	for _, s := range shapes {
		func() {
			defer func() {
				if r := recover(); r != nil {
					var at []string
					for _, l := range strings.Split(string(rdebug.Stack()), "\n") {
						if i := strings.Index(l, "gnolang/types.go:"); i >= 0 && len(at) < 3 {
							at = append(at, strings.Fields(l[i+len("gnolang/"):])[0])
						}
					}
					fmt.Printf("SHAPE %s PANIC: %v at %s\n", s.label, r, strings.Join(at, " via "))
				}
			}()
			var root Type = settleG45Graph(s.methodOnD2)
			if s.ptrRoot {
				root = &PointerType{Elt: root}
			}
			trail, _, _, _, status := findEmbeddedFieldType(nil, "main", root, s.name)
			fmt.Printf("SHAPE %s status=%v trail=%v\n", s.label, status, trail)
		}()
	}
}
