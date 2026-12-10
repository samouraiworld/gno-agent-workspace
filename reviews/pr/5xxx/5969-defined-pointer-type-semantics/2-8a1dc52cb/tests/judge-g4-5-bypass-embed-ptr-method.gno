/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/tests/files/judge-g4-5-bypass-embed-ptr-method.gno \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/judge-g4-5-bypass-embed-ptr-method.gno
go test -v -run 'TestFiles/judge-g4-5-bypass-embed-ptr-method.gno$' ./gnovm/pkg/gnolang/
# As written, head rejects the declaration (the Error below; passes).
# To model a struct type that never went through fillEmbeddedName (a
# type persisted by a pre-change binary and decoded by pb3), disable the
# new check in gnovm/pkg/gnolang/types.go fillEmbeddedName:
#   if unwrapPointerType(ft.Type).Kind() == PointerKind {
# ->if false && unwrapPointerType(ft.Type).Kind() == PointerKind {
# and rerun: the selector panics "should not happen" at the
# buildEmbeddedTrail DeclaredType default branch (types.go:3319), because
# the crossing inside the level-1 entry D1 does not set fieldsOnly for
# level 2, so E's pointer method wins and its [VPSubrefField, ...] trail
# reaches D1's wrapper. Base b58faede2 panics the same way unmodified.
rm gnovm/tests/files/judge-g4-5-bypass-embed-ptr-method.gno
*/
package main

type E struct{}

func (*E) Bar() string { return "bar" }

type D2 struct{ E }

type D1 *D2

type S struct{ D1 }

func main() {
	var s S
	_ = s.Bar
}

// Error:
// main/judge-g4-5-bypass-embed-ptr-method.gno:29:8-20: embedded field type cannot be a pointer: main.D1

// TypeCheckError:
// main/judge-g4-5-bypass-embed-ptr-method.gno:29:16: embedded field type cannot be a pointer; main/judge-g4-5-bypass-embed-ptr-method.gno:33:8: s.Bar undefined (type S has no field or method Bar)
