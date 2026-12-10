/* Run: from a gno checkout at this PR's head:
git checkout 8a1dc52cb3781a0c1043346e7fb43811aab8b2e4
cp <this file> gnovm/tests/files/zzsj1ptr.gno
go test -v -run 'TestFiles/zzsj1ptr.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/zzsj1ptr.gno
At the merge base b58faede2f6164f75146addc34eeb30856488e2e the same run passes.
*/
package main

type T U
type U struct{ *T }

func main() {
	var t T
	println(t.T == nil)
}

// Output:
// true
