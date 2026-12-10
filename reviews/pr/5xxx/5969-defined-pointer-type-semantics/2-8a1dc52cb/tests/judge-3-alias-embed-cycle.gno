/* Run: from a gno checkout:
gh pr checkout 5969 -R gnolang/gno && git checkout 8a1dc52cb
curl -fsSL -o gnovm/tests/files/judge-3-alias-embed-cycle.gno \
  https://raw.githubusercontent.com/samouraiworld/gno-agent-workspace/main/reviews/pr/5xxx/5969-defined-pointer-type-semantics/2-8a1dc52cb/tests/judge-3-alias-embed-cycle.gno
go test -v -run 'TestFiles/judge-3-alias-embed-cycle.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/judge-3-alias-embed-cycle.gno
*/
package main

// Valid Go (gotypesalias=1): go run prints "true".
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
