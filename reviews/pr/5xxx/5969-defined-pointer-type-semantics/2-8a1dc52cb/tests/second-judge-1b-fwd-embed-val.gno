/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/tests/files/second-judge-1b-fwd-embed-val.gno \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/second-judge-1b-fwd-embed-val.gno
go test -v -run 'TestFiles/second-judge-1b-fwd-embed-val.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/second-judge-1b-fwd-embed-val.gno
*/
package main

type T U
type U struct{ *V }
type V struct{ T }

func main() {
	var u U
	println(u.V == nil)
}

// Output:
// true
