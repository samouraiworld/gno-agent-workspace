/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/tests/files/judge1_fwd_embed_val.gno \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/judge1_fwd_embed_val.gno
go test -v -run 'TestFiles/judge1_fwd_embed_val.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/judge1_fwd_embed_val.gno

IS (8a1dc52cb): unexpected panic: runtime error: invalid memory address or nil pointer dereference
  at types.go:1560 (DeclaredType.Kind, Base nil) from fillEmbeddedName types.go:2514
SHOULD (merge base b58faede2, and `go run`): prints true
*/

package main

type T U
type U struct{ *V }
type V struct{ T }

func main() {
	var t T
	println(t.V == nil)
}

// Output:
// true
