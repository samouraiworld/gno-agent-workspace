# PR [#5969](https://github.com/gnolang/gno/pull/5969): fix(gnovm): match Go semantics for defined pointer types (selectors, embedding)
Event: REQUEST_CHANGES
Verdict: REQUEST CHANGES, the new embedding checks crash preprocess on recursive declarations Go accepts.
Model: claude-opus-5-5, finders at xhigh and judges at high, with mistral-large-4-0 as the cross-family finder and second judge, standard review
Commit: 8a1dc52cb (latest)
Overview: [overview](../overview.md)
Open the code: [github.dev](https://github.dev/Romainua/gno/blob/8a1dc52cb3781a0c1043346e7fb43811aab8b2e4/gnovm/pkg/gnolang/types.go) · [vscode.dev](https://vscode.dev/github/Romainua/gno/blob/8a1dc52cb3781a0c1043346e7fb43811aab8b2e4/gnovm/pkg/gnolang/types.go)
Local worktree: `git -C gno worktree add ../.worktrees/gno-review-5969 8a1dc52cb`
Round: 2. The head moved from 7e0728bd5 to 8a1dc52cb through two review commits and a merge of master. The four round-1 comments are fixed: `struct{ *I }` is rejected, `p.A` through `*D1` reports a missing field, and the interface and alias-embedding tests are added.

<!-- prose-check: ## gnovm/pkg/gnolang/types.go:2511-2514 [gh](https://github.com/gnolang/gno/blob/8a1dc52cb3 -->
<!-- prose-check: - In `type T U; type U struct{ *V }; type V struct{ T }`, the second check does the same. -->
<!-- prose-check: - In `type P = *T; type T struct{ next *S2 }; type S2 struct{ P }`, the first check reads the alias `P` while -->

## Body
Three recursive declarations that Go accepts now crash preprocess, so this can't go in yet. The nil-dereference comment is the blocker.


## gnovm/pkg/gnolang/types.go:2511-2514 [gh](https://github.com/gnolang/gno/blob/8a1dc52cb3781a0c1043346e7fb43811aab8b2e4/gnovm/pkg/gnolang/types.go#L2511-L2514) · [↗](../../../../../.worktrees/gno-review-5969/gnovm/pkg/gnolang/types.go#L2511) · Warning
Both checks call `Kind()` on an embedded type that predefine has not filled in yet. Preprocess then panics with a nil dereference on these declarations, which Go accepts and master runs:

- In `type T U; type U struct{ *T }`, the first check reads the missing base of `T` through [`DeclaredType.Kind`](https://github.com/gnolang/gno/blob/8a1dc52cb3781a0c1043346e7fb43811aab8b2e4/gnovm/pkg/gnolang/types.go#L1560).
- In `type T U; type U struct{ *V }; type V struct{ T }`, the second check does the same.
- In `type P = *T; type T struct{ next *S2 }; type S2 struct{ P }`, the first check reads the alias `P` while it is a pointer with no element.

**Proposed fix:** read the kind through a helper that answers `InvalidKind` while the type is unfilled, which keeps `type S struct{ D1 }` declared before `type D1 *D2` rejected.

<details><summary>repro</summary>

```bash
# from a local clone of gnolang/gno:
gh pr checkout 5969 -R gnolang/gno
cat > gnovm/tests/files/fwdembed_a.gno <<'EOF'
package main

type T U

type U struct{ *T }

func main() {
	var t T
	println(t.T == nil)
}

// Output:
// true
EOF
cat > gnovm/tests/files/fwdembed_b.gno <<'EOF'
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
EOF
cat > gnovm/tests/files/fwdembed_c.gno <<'EOF'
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
EOF
go test -count=1 -v -run 'TestFiles/fwdembed_' ./gnovm/pkg/gnolang/ 2>&1 | grep -E -- '--- (PASS|FAIL): TestFiles/|unexpected panic'
rm gnovm/tests/files/fwdembed_*.gno
```

At 8a1dc52cb all three fail; at the merge base b58faede2 all three pass, and `go run` prints `true` for each:

```
    files_test.go:146: unexpected panic: runtime error: invalid memory address or nil pointer dereference
    files_test.go:146: unexpected panic: runtime error: invalid memory address or nil pointer dereference
    files_test.go:146: unexpected panic: runtime error: invalid memory address or nil pointer dereference
    --- FAIL: TestFiles/fwdembed_a.gno (0.00s)
    --- FAIL: TestFiles/fwdembed_c.gno (0.00s)
    --- FAIL: TestFiles/fwdembed_b.gno (0.00s)
```

The fix, with which all three pass along with `ptr12`-`ptr17`, `method47`-`method50`, `struct64`, `struct64b`, `struct64c` and `struct65`:

```go
// knownKind is t's kind, or InvalidKind while predefine has not filled t in.
func knownKind(t Type) Kind {
	if dt, ok := t.(*DeclaredType); t == nil || ok && dt.Base == nil {
		return InvalidKind
	}
	return t.Kind()
}
```

```diff
-	if pt, isPtr := ft.Type.(*PointerType); isPtr && pt.Elt.Kind() == InterfaceKind {
+	if pt, isPtr := ft.Type.(*PointerType); isPtr && knownKind(pt.Elt) == InterfaceKind {
-	if unwrapPointerType(ft.Type).Kind() == PointerKind {
+	if knownKind(unwrapPointerType(ft.Type)) == PointerKind {
```
</details>

## SKIP gnovm/pkg/gnolang/types.go:3319 [gh](https://github.com/gnolang/gno/blob/8a1dc52cb3781a0c1043346e7fb43811aab8b2e4/gnovm/pkg/gnolang/types.go#L3319) · [↗](../../../../../.worktrees/gno-review-5969/gnovm/pkg/gnolang/types.go#L3319) · Suggestion
Suggestion: this `default:` branch still panics for a struct that embeds a defined pointer type without passing `fillEmbeddedName`. No type the head can build reaches it.

Not posted: PLAUSIBLE, and the two judges split, the second finding no shape that reaches it.

## SKIP PR description · Nit
Nit: the description's Root cause, Changes and Tests sections describe `DeclaredType.FindEmbeddedFieldType` and `PointerType.FindEmbeddedFieldType`, which do not exist at the head, and list `method40`-`method43` instead of the tests the diff adds.

Not posted: a mistake in the pull request's own description stays out of the review.
