/* Run: from a gno checkout at this PR's head:
git checkout 8a1dc52cb3781a0c1043346e7fb43811aab8b2e4
cp <this file> gnovm/tests/files/zzsj1val.gno
go test -v -run 'TestFiles/zzsj1val.gno$' ./gnovm/pkg/gnolang/
rm gnovm/tests/files/zzsj1val.gno
At the merge base b58faede2f6164f75146addc34eeb30856488e2e the same run passes.
*/
package main

type T U
type U struct{ *V }
type V struct{ T }

func main() {
	var v V
	println(v.T == v.T)
}

// Output:
// true
