/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/tests/files/judge3_alias_embed_cycle.gno \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/judge3_alias_embed_cycle.gno
go test -v -run 'TestFiles/judge3_alias_embed_cycle.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/judge3_alias_embed_cycle.gno

IS (8a1dc52cb): unexpected panic: runtime error: invalid memory address or nil pointer dereference
  at fillEmbeddedName types.go:2511 (pt.Elt is the nil Elt of the alias placeholder &PointerType{})
SHOULD (merge base b58faede2, and `go run`): prints true
*/

package main

type P = *T
type T struct{ next *S2 }
type S2 struct{ P }

func main() {
	var s S2
	s.P = &T{}
	println(s.next == nil)
}

// Output:
// true
