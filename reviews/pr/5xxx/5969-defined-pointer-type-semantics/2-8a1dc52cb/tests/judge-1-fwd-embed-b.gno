/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/tests/files/judge-1-fwd-embed-b.gno \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/judge-1-fwd-embed-b.gno
go test -v -run 'TestFiles/judge-1-fwd-embed-b.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/judge-1-fwd-embed-b.gno
*/
package main

// Valid Go: go run prints "true".
type T U
type U struct{ *V }
type V struct{ T }

func main() {
	var t T
	println(t.V == nil)
}

// Output:
// true
