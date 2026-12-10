/* Run: from a gno checkout, place this file at gnovm/pkg/gnolang/zz_secondjudge5_amino_test.go and run
     review-sandbox <tree> -- go test ./gnovm/pkg/gnolang/ -run 'TestZZSecondJudge5AminoSmuggledDefinedPtrEmbed' -v -count=1
   Simulates the pb3_gen.go:14423 amino-decode bypass (Embedded set directly on a pointer-kind field).
   At head 8a1dc52cb3781a0c1043346e7fb43811aab8b2e4: PASS, 20 lookups, 0 "should not happen" panics.
   At merge base b58faede2f6164f75146addc34eeb30856488e2e: FAIL, 5 lookups panic "should not happen".
   rm gnovm/pkg/gnolang/zz_secondjudge5_amino_test.go */
package gnolang

import (
	"fmt"
	"strings"
	"testing"
)

// Second judge, PR #5969 candidate 5: pb3_gen.go's amino Unmarshal sets
// FieldType.Embedded directly (pb3_gen.go:14423), bypassing fillEmbeddedName's
// pointer-kind rejection. Simulate that decoded graph by hand: struct S
// embedding a defined pointer type D1 (base *D2), where D2 carries method Foo
// and field B, and D1 itself carries a method M (impossible via preprocess,
// which rejects pointer-base receivers, but encodable in store bytes).
// Fails if any lookup panics "should not happen" (buildEmbeddedTrail default).
func TestZZSecondJudge5AminoSmuggledDefinedPtrEmbed(t *testing.T) {
	d2 := &DeclaredType{PkgPath: "main", Name: "D2",
		Base: &StructType{PkgPath: "main", Fields: []FieldType{{Name: "B", Type: IntType}}}}
	fnFoo := &FuncType{Params: []FieldType{{Name: "d2", Type: d2}}, Results: []FieldType{{Type: StringType}}}
	d2.Methods = []TypedValue{{T: fnFoo, V: &FuncValue{Name: "Foo", Type: fnFoo, PkgPath: "main"}}}

	d1 := &DeclaredType{PkgPath: "main", Name: "D1", Base: &PointerType{Elt: d2}}
	fnM := &FuncType{Params: []FieldType{{Name: "d1", Type: d1}}, Results: []FieldType{{Type: StringType}}}
	d1.Methods = []TypedValue{{T: fnM, V: &FuncValue{Name: "M", Type: fnM, PkgPath: "main"}}}

	s := &DeclaredType{PkgPath: "main", Name: "S", Base: &StructType{PkgPath: "main", Fields: []FieldType{
		{Name: "A", Type: IntType},
		{Name: "D1", Type: d1, Embedded: true}, // smuggled: set by decode, not fillEmbeddedName
	}}}

	roots := map[string]Type{
		"S":  s,
		"*S": &PointerType{Elt: s},
		"D1": d1,
		"*D1": &PointerType{Elt: d1},
	}
	names := []Name{"Foo", "B", "M", "A", "D1"}
	bad := 0
	for rn, root := range roots {
		for _, n := range names {
			panicked := ""
			status, trail := -1, ""
			func() {
				defer func() {
					if r := recover(); r != nil {
						panicked = fmt.Sprint(r)
					}
				}()
				tr, _, _, _, st := findEmbeddedFieldType(nil, "main", root, n)
				status = int(st)
				trail = fmt.Sprint(tr)
			}()
			if strings.Contains(panicked, "should not happen") {
				bad++
				t.Errorf("root %s name %q: PANIC should-not-happen: %.200s", rn, n, panicked)
			} else {
				t.Logf("root %s name %q: status=%d trail=%.120s panic=%.80s", rn, n, status, trail, panicked)
			}
		}
	}
	t.Logf("smuggled-graph lookups: %d, should-not-happen panics: %d", len(roots)*len(names), bad)
	if bad > 0 {
		t.Fatalf("%d lookups panicked \"should not happen\"", bad)
	}
}
