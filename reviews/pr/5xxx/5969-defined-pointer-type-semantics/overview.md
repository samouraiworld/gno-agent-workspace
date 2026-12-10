# Defined pointer types in selector lookup and struct embedding
claude-opus-5-5
PR: [gnolang/gno#5969](https://github.com/gnolang/gno/pull/5969)

## TLDR

In Go, a named type whose underlying type is a pointer, `type D1 *D2`, has no methods of its own and cannot be embedded in a struct. GnoVM looked methods up through such a type anyway and crashed with `should not happen` where Go reports a compile error. The change makes method lookup through such a type find nothing, lets its fields still promote, and refuses to embed it, as Go does.

## Defined pointer types

A defined pointer type is a `type` declaration whose right-hand side is a pointer: `type D1 *D2`. Go gives it an empty method set, so `x.Foo` on a `D1` value is an error even when `D2` has `Foo`. Its fields still promote through one implicit dereference, so `x.A` reads `(*x).A`. A second defined pointer layer, `type A *B` with `type B *C`, promotes nothing at all, since Go dereferences only once.

An alias is different: `type P = *D2` names the same type as `*D2`, so `struct{ P }` is legal, and `struct64c.gno` reads a field of `D2` through it.

## The embedded-field walk

`embedWalk.lookup` answers "which field or method does `x.n` name": it checks the value's own type, then walks embedded fields level by level and returns the shallowest unique match, or reports an ambiguity. `resolveEmbedNode` checks one node of that walk, stripping declared-type and pointer wrappers until it reaches a struct or interface.

The change threads a `fieldsOnly` flag through the walk. It turns on once the walk crosses a defined pointer type's base. Past that point a method still counts for depth and ambiguity, so it can shadow a deeper field or make a selector ambiguous exactly as in Go, but a method that wins is marked `methodGated` and the lookup reports it as not found. A second crossing exposes nothing.

`canonEmbeddedType` turns a pointer to a declared type into that type before the walk starts. It now returns nothing for a pointer to a defined pointer type, `*D1`, so `p.A` on a `*D1` reports a missing field.

## Rejecting the embedding

`fillEmbeddedName` runs when a struct type is built, once per embedded field. It now refuses a field whose type is still a pointer after one `*` is stripped, `D1` or `*D1`, with `embedded field type cannot be a pointer`, and a pointer to an interface, `*I`, with `embedded field type cannot be a pointer to an interface`. Because of that check, a defined pointer crossing can only happen on the selected value's own type, which is why one `fieldsOnly` flag per lookup is enough.

The check reads each embedded type's kind while declarations are still being resolved. In a group of declarations that refer to each other, a type can be read before its base is filled in, which is where the kind needs care.

## Before and after

**Before:** `x.Foo` on a `D1` value found `D2.Foo` through the pointer base, built a method path the declared-type step does not handle, and panicked `should not happen` during preprocess; `type S struct{ D1 }` was accepted.

**After:** `x.Foo` reports `missing field Foo in main.D1`, `x.A` still reads the field, an ambiguous name reports `ambiguous selector`, a `D1` value does not satisfy an interface through `D2`'s methods, and `type S struct{ D1 }` is refused at declaration.

## Words used here

| Name | What it is |
| --- | --- |
| `embedWalk.lookup` | The breadth-first search over embedded fields that resolves a selector name to its shallowest unique match. |
| `resolveEmbedNode` | Checks whether one type in that search provides the name, after stripping declared-type and pointer wrappers. |
| `fieldsOnly` | True once the search has crossed a defined pointer type's base; after it, methods occupy their depth but cannot be selected. |
| `methodGated` | Marks a method match found past that crossing, which the lookup turns into not found when it wins. |
| `canonEmbeddedType` | Maps a pointer root or embedded pointer to the type whose fields and methods it exposes, or to nothing. |
| `fillEmbeddedName` | Sets an embedded field's name when a struct type is built, and now refuses the embeddings Go refuses. |
| predefine | The pass that declares every package-level type before their bodies are built, so mutually recursive types can refer to each other. |

<details>
<summary>Read the code in this order</summary>

`hot` is the risky code to read closely, `warm` other code, `cold` a test or a generated file.

### 1. `hot` · The embedding rejection, [`gnovm/pkg/gnolang/types.go`](https://github.com/gnolang/gno/pull/5969/files#diff-55046f19102d71267733edafff57a5779fb37e649fa25074cb9031872e51b6d4R2507-R2516)
Refuses `D1`, `*D1` and `*I` as embedded fields when a struct type is built.
**If wrong:** a valid program fails to build, or an embedding Go refuses reaches the lookup.

### 2. `hot` · The lookup gate, [`gnovm/pkg/gnolang/types.go`](https://github.com/gnolang/gno/pull/5969/files#diff-55046f19102d71267733edafff57a5779fb37e649fa25074cb9031872e51b6d4R3013-R3029)
Turns a winning method reached through a defined pointer type into not found, at the root and at each deeper level.
**If wrong:** a selector or an interface check finds a method Go says does not exist, or misses a field it should find.

### 3. `hot` · The crossing, [`gnovm/pkg/gnolang/types.go`](https://github.com/gnolang/gno/pull/5969/files#diff-55046f19102d71267733edafff57a5779fb37e649fa25074cb9031872e51b6d4R3221-R3232)
Sets `fieldsOnly` when the walk enters a defined pointer type's base, and stops at a second crossing.
**If wrong:** methods promote through `D1`, or fields stop promoting through it.

### 4. `hot` · The root strip, [`gnovm/pkg/gnolang/types.go`](https://github.com/gnolang/gno/pull/5969/files#diff-55046f19102d71267733edafff57a5779fb37e649fa25074cb9031872e51b6d4R3161-R3169)
Returns nothing for `*D1`, so selection through it needs a second dereference Go never makes.
**If wrong:** `p.A` on a `*D1` reads a field Go reports missing.

### 5. `cold` · The decision record, [`gnovm/adr/pr5969_defined_ptr_type_selector.md`](https://github.com/gnolang/gno/pull/5969/files#diff-40a7525c54d0f9c2de69d6b358de69607b59da5f2dbe9072b0e7d249f1de22eb)
Why the gate lives in the lookup and the rejection in `fillEmbeddedName`.
**If wrong:** the next change to the lookup drops the invariant the single `fieldsOnly` flag relies on.

</details>
