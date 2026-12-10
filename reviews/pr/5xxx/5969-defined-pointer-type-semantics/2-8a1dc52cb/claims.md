# Claims: gnolang/gno#5969 round 2, 8a1dc52cb, claude-opus-5-5, standard review

Round shape: pair, 3 finders taken from a past run's saved results, none started, each candidate judged with a run of its own by an agent that was not its finder, at the head and the merge base. Cells left thin for the next round are listed in thin.json.

Verdict: REQUEST CHANGES. Blocking: row 1, Warning at `gnovm/pkg/gnolang/types.go:2511`, the merge base behaves differently, so the branch introduces it; row 3, Warning at `gnovm/pkg/gnolang/types.go:2511`, the merge base behaves differently, so the branch introduces it.

## Findings

| Line | # | Band | State | Merge base | Draft |
| --- | --- | --- | --- | --- | --- |
| [`types.go:2511`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L2511) | 1 | Warning | CONFIRMED | differs | posts |
| [`types.go:2511`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L2511) | 3 | Warning | CONFIRMED | differs | with row 1 |
| [`PR description:26`](https://github.com/gnolang/gno/blob/8a1dc52cb/PR description#L26) | 10 | Nit | CONFIRMED | differs | posts |
| [`types.go:3319`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L3319) | 5 | Suggestion | PLAUSIBLE | same | SKIP |
| [`types.go:3021`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L3021) | 2 | Warning | REFUTED |  |  |
| [`types.go:3058`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L3058) | 7 | Warning | REFUTED |  |  |

### 1 · Warning · CONFIRMED · `gnovm/pkg/gnolang/types.go:2511`

Embedding a forward-declared `type T U` whose Base is still nil now crashes preprocess with a nil dereference, where the merge base ran it

- Check: Add gnovm/tests/files/find1_fwd_embed.gno containing `package main; type T U; type U struct{ *T }; func main(){ var t T; println(t.T == nil) }` with `// Output:\n// true`, then run `go test ./gnovm/pkg/gnolang -run 'TestFiles/find1_fwd_embed'` at head (expect a nil pointer dereference panic in preprocess) and at the merge base b58faede2 (expect pass). Repeat with the by-value sibling `type T U; type U struct{ *V }; type V struct{ T }` and check that `go run` of both programs under Go prints true. Falsified if the head passes both.
- Found by: claude-opus-5-5 at xhigh on skills 2b02177
- Observed: how: unit test; where: head and merge base; who: 2 of 2 judges; tried: present types.go:2511 types.go:2514 types.go:1560, ships preprocess.go:4483 buildFieldTypesAST, shown wrong judge-1-fwd-embed.gno and judge-1-fwd-embed-b.gno filetests, go run prints true for both, not handled types.go:2479-2518 has no nil-Base guard; head: files_test.go:146: unexpected panic: runtime error: invalid memory address or nil pointer dereference (types.go:1560 <- types.go:2511, and <- types.go:2514 for the -b variant); base: ok github.com/gnolang/gno/gnovm/pkg/gnolang (both filetests pass); fix: fixed, with kindIfKnown guarding both checks judge-1-fwd-embed and judge-1-fwd-embed-b report ok, and struct64, struct64b, method40 and ptr13 still pass
- Test: [`tests/judge-1-fwd-embed.gno`](tests/judge-1-fwd-embed.gno)

### 3 · Warning · CONFIRMED · `gnovm/pkg/gnolang/types.go:2511`

`pt.Elt.Kind()` on an alias-to-pointer placeholder whose Elt is still nil crashes preprocess on a recursive declaration that Go accepts

- Check: Add filetest gnovm/tests/files/alias_embed_cycle.gno holding `package main; type P = *T; type T struct{ next *S2 }; type S2 struct{ P }; func main() { var s S2; s.P = &T{}; println(s.next == nil) }` with `// Output:\n// true`. Run `go test ./gnovm/pkg/gnolang -run 'TestFiles/alias_embed_cycle'` at head 8a1dc52cb (expect the nil-deref preprocess error) and at merge base b58faede (expect pass). Confirm Go accepts the same program with `go vet` on it as a .go file (go.mod is go 1.25.9, so gotypesalias=1). Also try the decls split across two files.
- Observed: how: unit test; where: head and merge base; who: 2 of 2 judges; tried: present types.go:2511, ships preprocess.go:4483 buildFieldTypesAST, shown wrong judge-3-alias-embed-cycle.gno filetest, go run prints true, not handled types.go:2479-2518 has no nil-Elt guard; head: files_test.go:146: unexpected panic: runtime error: invalid memory address or nil pointer dereference (types.go:2511 <- preprocess.go:4483); base: --- PASS: TestFiles/judge-3-alias-embed-cycle.gno (0.00s); fix: fixed, with kindIfKnown(pt.Elt) judge-3-alias-embed-cycle reports ok, and struct64, struct64b, method40 and ptr13 still pass
- Test: [`tests/judge-3-alias-embed-cycle.gno`](tests/judge-3-alias-embed-cycle.gno)

### 10 · Nit · CONFIRMED · `PR description:26`

The PR body describes the old recursive-lookup fix and the wrong tests, not the diff

- Check: Read the description's Changes and Tests sections next to the diff. `git -C <head> grep -n 'func (dt \*DeclaredType) FindEmbeddedFieldType\\|func (pt \*PointerType) FindEmbeddedFieldType' gnovm/pkg/gnolang/types.go` returns nothing, and gnovm/tests/files/method40.gno-method43.gno are not in the diff.
- Observed: how: grep; where: head and merge base; who: 2 of 2 judges; tried: present description.md:26 and :32-42, ships as the PR body and squash message, shown wrong by git grep of types.go at head (types.go:2479 and :3158 and :3195 only) and method40.gno at head being the bug485 test, not handled since ADR :157 notes renumbering but the body does not; head: git grep 'func (dt *DeclaredType) FindEmbeddedFieldType\|func (pt *PointerType) FindEmbeddedFieldType' at 8a1dc52cb prints nothing, and method40.gno reads 'Program taken verbatim from go/test/fixedbugs/bug485.go'. The diff adds method47-50, ptr12-17, struct64, struct64b, struct64c and struct65; base: method40.gno-method43.gno are already at b58faede from d623488 (gnolang/gno#5721), and the base has only InterfaceType.FindEmbeddedFieldType at types.go:974

### 5 · Suggestion · PLAUSIBLE · `gnovm/pkg/gnolang/types.go:3319`

A struct embedding a defined pointer type, if it ever reaches the VM without fillEmbeddedName, still panics at the DeclaredType default branch, but no valid shape reaches it

- Check: At head 8a1dc52cb run `go test ./gnovm/pkg/gnolang/ -run Files -test.short` (must be green including ptr12-17, struct64-65, method47-50) plus a generated corpus of defined-pointer selector shapes asserting 'missing field'/'ambiguous selector' panics and never 'should not happen'; at merge base b58faede2f61 the same corpus panics 'should not happen' (e.g. method47's shape).
- Found by: mistral-large-4-0 at xhigh on skills 2b02177
- Observed: how: unit test; where: head and merge base; who: 2 of 3 judges; tried: present types.go:3318-3319 with the root-only fieldsOnly at types.go:3068, ships pb3_gen.go:14423 decode bypasses fillEmbeddedName but no legacy stored type was run, shown wrong only on a head copy with the construction check disabled, not handled types.go:2515 guards construction only, valid-graph corpus clean; head: check disabled: +main/judge5f.gno:18:6-11: should not happen at types.go:3319 via 3336 and 3303, unmodified head: embedded field type cannot be a pointer: main.D1, valid corpus judge5a/b/d: missing field Bar in main.D1, judge5e: main.D1 does not implement main.I (missing method Bar); base: +main/judge5f.gno:18:6-11: should not happen at types.go:3256, judge5a and judge5d also should not happen
- Test: [`tests/judge-g4-5-bypass-embed-ptr-method.gno`](tests/judge-g4-5-bypass-embed-ptr-method.gno)

### 2 · Warning · REFUTED · `gnovm/pkg/gnolang/types.go:3021`

Head and base give the same results for roots with no defined pointer type and for field promotion through one, by differential run and an identical TestFiles pass set

- Check: Run `go test ./gnovm/pkg/gnolang/ -run 'TestFiles\|TestStdlibs'` and `go test ./examples/...` (or `gno test ./examples/...`) at the head and at the merge base b58faede2, and diff the pass sets. Also run differential filetests at both revisions for field paths through `type D1 *D2`: `x.A`, `x.E.Bar()`, a field promoted from an embedded `*Inner` inside D2 (`x.F`), and `var p *D2; p.Foo()` with an embedded value-method type. Expect identical output on every case the base did not panic on.
- Found by: claude-opus-5-5 at xhigh on skills 2b02177
- Refuted by: gno run at head and base of tests/judge-2-g2-plain-roots.gno and tests/judge-2-g2-defptr-fields.gno: `diff head base` empty for both, and TestFiles: head `ok github.com/gnolang/gno/gnovm/pkg/gnolang 55.908s`, base `ok ... 56.756s`, pass sets equal but for the PR's 14 new filetests. TestStdlibs and examples/ were not run (module sweep).
- Test: [`tests/judge-2-g2-plain-roots.gno`](tests/judge-2-g2-plain-roots.gno)

### 7 · Warning · REFUTED · `gnovm/pkg/gnolang/types.go:3058`

The lookup rewrite is gas-neutral: six embedding-heavy programs consume byte-identical gas at head and merge base

- Check: Run the package gas tests (gnovm/pkg/gnolang/iface_impl_walk_gas_test.go) and `go test ./gno.land/pkg/sdk/vm/ -run Gas` plus `go test ./gnovm/pkg/gnolang/ -run Files -test.short` at merge base b58faede2f61 and at head 8a1dc52cb with identical inputs, and diff the reported gas numbers; per AGENTS.md, same-work verification required before claiming any difference or equality.
- Found by: mistral-large-4-0 at xhigh on skills 2b02177
- Refuted by: head and base both print: GAS wideassert gas=2018793 / GAS wideswitch gas=2028151 / GAS widepre gas=92516 / GAS deepchain gas=149683 / GAS miss gas=418988 / GAS dptrfield gas=41277
- Test: [`tests/judge-7-gas-diff_test.go`](tests/judge-7-gas-diff_test.go)

## Cleared by the finder

No verifier ran these: the finder's own read or run settled each.

| Line | Angle | Suspected | Cleared by |
| --- | --- | --- | --- |
| [`types.go:3223`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L3223) | A | the second-crossing branch `if fieldsOnly { return ... }` in resolveEmbedNode cannot run on any type graph that construction accepts: canonEmbeddedType (3162) maps *D(pointer kind) to nil before a second PointerType node is reached, and expand only adds canonEmbeddedType children, whose spines hold no pointer once fillEmbeddedName rejects embedded defined pointers. It is dead defensive code that costs a user nothing, so it ranks below Warning. | read types.go:3158-3170 (canonEmbeddedType returns nil for `elt.Kind() == PointerKind`) and 3118 (`child := canonEmbeddedType(sf.Type)`); the only remaining path is a persisted pre-fix graph that embeds a defined pointer type (see leads) |
| [`pr5969_defined_ptr_type_selector.md:82`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/adr/pr5969_defined_ptr_type_selector.md#L82) | A | the ADR names `lookupShallowestEmbedded` (lines 82, 137), a function that does not exist: the code is `(*embedWalk).lookup`. This is a stale doc name, below Warning, and the claims finder's domain. | grep -rn 'lookupShallowestEmbedded' gnovm/pkg/gnolang/*.go returned no match; only the ADR carries it |
| [`types.go:2514`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L2514) | B: persisted state, boot re-preprocess | a stored package that embeds D1 or *I, selects x.Foo on D1, p.A on *D1, or assigns D1 to I would now fail PreprocessAllFilesAndSaveBlockNodes at boot | grep -n TypeCheckMemPackage gno.land/pkg/sdk/vm/keeper.go -> `1219: _, err = gno.TypeCheckMemPackage(memPkg, opts)`, with `1215: opts.Mode = gno.TCGenesisStrict` (strict at genesis too). go/types rejects every one of these static shapes at deploy, so no stored package holds one. The alias-cycle shapes, which go/types accepts, are the candidates. |
| [`types.go:2512`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L2512) | B: bound, catalog line 1 (type string growth in the new panic messages) | the new panics stringify an author-controlled type; an alias chain of anonymous structs could grow fields^depth | grep -n 'func typeString' gnovm/pkg/gnolang -> values_string.go:368 `return BoundedTypeText(t, maxTypeTextBytes)`, and PointerType.String (types.go:673) returns typeString(pt), so the text is capped |
| [`types.go:3223`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L3223) | B: impossible guard | the second-crossing guard cannot fire in a valid type graph. canonEmbeddedType (3162) returns nil for a pointer-kind DeclaredType element before a second PointerType can come up on the root spine, and fillEmbeddedName (2514) keeps pointer-kind types out of deeper levels. It is defensive dead code with no user loss, so below Warning. | read types.go:3158-3172 and 3219-3231. A PointerType node is reached only through DeclaredType.Base, and canonEmbeddedType never returns a PointerType. |
| [`pr5969_defined_ptr_type_selector.md:82`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/adr/pr5969_defined_ptr_type_selector.md#L82) | B: doc names | the ADR names lookupShallowestEmbedded, VerifyImplementedBy, DeclaredType.FindEmbeddedFieldType and PointerType.FindEmbeddedFieldType, none of which exists at the head (they are checkImplementedBy and embedWalk.lookup). Doc-only, below Warning; the claims finder's subject. | grep -rn 'lookupShallowestEmbedded\\|VerifyImplementedBy' gnovm/pkg/gnolang/*.go returned no lines. The only FindEmbeddedFieldType method is InterfaceType's (types.go:974). |
| [`types.go:2514`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L2514) | A | The new declaration-time rejections in fillEmbeddedName break no existing on-chain package: no .gno file in examples/, gnovm/stdlibs, gno.land or contribs declares a defined pointer type (`type X *Y`), so no embedded field can be of pointer kind. | grep -rn --include='*.gno' -E 'type [A-Za-z0-9_]+ +[*] *[A-Za-z_]' over examples gnovm/stdlibs gno.land contribs in the head copy -> no matches; embedded pointer fields do exist (e.g. examples/gno.land/p/nt/grc20/v0/types.gno:161 '*Token', examples/gno.land/r/gov/dao/types.gno:131 '*bptree.BPTree') but every pointed-to type is a declared non-pointer type, which unwrapPointerType(...).Kind() != PointerKind leaves legal. |
| [`method47.gno:12`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/tests/files/method47.gno#L12) | A | Every one of the 15 new test shapes pins behavior that Go itself rejects or accepts exactly as the change implements: go/types verdicts match the ADR's claims for method47-50, ptr12-17, struct64-65. | Local go/types checker (scratch sandbox-find-3/gocheck, go1.25.9) over all 15 shapes plus 9 extra shapes: method47/48/49 REJECT 'x.Foo/Bar/Baz undefined (type D1 has no field or method ...)'; method50, x_field_promotes, x_field_via_embedded_struct, plain_struct_embed_ptr_method, ptr_to_struct_embed_ptr_method, x_method_on_base_struct, embed_star_int, struct64c COMPILE; ptr12 REJECT 'x.F undefined (type A has no field or method F)'; ptr13 REJECT 'type A is pointer to interface'; ptr14 REJECT 'p.A undefined (type *D1 has no field or method A)'; ptr15 REJECT 'D1 does not implement I'; ptr16 REJECT 'ambiguous selector x.F'; ptr17 REJECT 'x.F undefined'; struct64/64b REJECT 'embedded field type cannot be a pointer'; struct65 REJECT 'embedded field type cannot be a pointer to an interface'; embed_alias_of_defined_ptr REJECT; embed_ptr_to_aliased_iface REJECT; defined_ptr_iface_sat_ptr REJECT '*D1 does not implement I'; x_embed_ptr_method REJECT 'x.M undefined'. |
| [`types.go:2512`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L2512) | A | The new fillEmbeddedName panics surface as ordinary VM errors, not node crashes: the machine recovers panics (machine.go:1877), the same mechanism as the pre-existing 'cannot derive embedded name' panic in the same function. | grep -n 'recover()' gnovm/pkg/gnolang/machine.go -> machine.go:1877 r := recover(); the pre-existing panic at types.go:2508 uses the identical panic(fmt.Sprintf(...)) mechanism on the same call paths (op_types.go:121 doOpStructType, preprocess.go:4483 buildFieldTypesAST). |
| [`types.go:3162`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L3162) | A | The removed guarantee (base canonEmbeddedType(*D1) == D1) had exactly four consumers, all audited: newEmbedWalk root (2998), expand child (3118), resolveEmbedNode spine (3229), buildEmbeddedTrail PointerType (3268); each now behaves correctly for the nil return, and no other code switches on pt.Elt.(type) with a DeclaredType/StructType pair. | grep -n 'Elt.(type)' and canonEmbeddedType call sites in head-nocomments/gnovm/pkg/gnolang/types.go -> the only Elt.(type) switch is at 3160 (the changed one) plus the new check at 2511; canonEmbeddedType callers are exactly 2998, 3118, 3229, 3268. |
| [`types.go:3228`](https://github.com/gnolang/gno/blob/8a1dc52cb/gnovm/pkg/gnolang/types.go#L3228) | A | The root-level fieldsOnly flag threaded into BFS levels is consistent per walk: a defined pointer type can never carry its own methods (preprocess.go:6204 'invalid receiver type %v (base type is pointer type)'), so the root spine crossing point is independent of the name being looked up and the shared levels cannot be gated inconsistently between lookups. | grep of preprocess.go receiver checks -> preprocess.go:6204-6207 reject pointer-base and interface-base receivers; spine argument: after a successful canonEmbeddedType crossing the next node is a non-pointer-kind DeclaredType or a StructType, whose Base can only be a *PointerType if its Kind() is PointerKind, which canonEmbeddedType already nil'd out. |

## Record

<details><summary>One row per candidate, the table the round tools parse</summary>

| # | State | Band | file:line | Check | Tier | Mechanism |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | CONFIRMED | Warning | gnovm/pkg/gnolang/types.go:2511 | Add gnovm/tests/files/find1_fwd_embed.gno containing `package main; type T U; type U struct{ *T }; func main(){ var t T; println(t.T == nil) }` with `// Output:\n// true`, then run `go test ./gnovm/pkg/gnolang -run 'TestFiles/find1_fwd_embed'` at head (expect a nil pointer dereference panic in preprocess) and at the merge base b58faede2 (expect pass). Repeat with the by-value sibling `type T U; type U struct{ *V }; type V struct{ T }` and check that `go run` of both programs under Go prints true. Falsified if the head passes both. | hot | kind-on-incomplete-predefine-type |
| 3 | CONFIRMED | Warning | gnovm/pkg/gnolang/types.go:2511 | Add filetest gnovm/tests/files/alias_embed_cycle.gno holding `package main; type P = *T; type T struct{ next *S2 }; type S2 struct{ P }; func main() { var s S2; s.P = &T{}; println(s.next == nil) }` with `// Output:\n// true`. Run `go test ./gnovm/pkg/gnolang -run 'TestFiles/alias_embed_cycle'` at head 8a1dc52cb (expect the nil-deref preprocess error) and at merge base b58faede (expect pass). Confirm Go accepts the same program with `go vet` on it as a .go file (go.mod is go 1.25.9, so gotypesalias=1). Also try the decls split across two files. | hot | kind-on-nil-alias-placeholder-elt |
| 5 | PLAUSIBLE | Suggestion | gnovm/pkg/gnolang/types.go:3319 | At head 8a1dc52cb run `go test ./gnovm/pkg/gnolang/ -run Files -test.short` (must be green including ptr12-17, struct64-65, method47-50) plus a generated corpus of defined-pointer selector shapes asserting 'missing field'/'ambiguous selector' panics and never 'should not happen'; at merge base b58faede2f61 the same corpus panics 'should not happen' (e.g. method47's shape). | hot | crossing-flag-root-only |
| 10 | CONFIRMED | Nit | PR description:26 | Read the description's Changes and Tests sections next to the diff. `git -C <head> grep -n 'func (dt \*DeclaredType) FindEmbeddedFieldType\\|func (pt \*PointerType) FindEmbeddedFieldType' gnovm/pkg/gnolang/types.go` returns nothing, and gnovm/tests/files/method40.gno-method43.gno are not in the diff. |  |  |
| 2 | REFUTED | Warning | gnovm/pkg/gnolang/types.go:3021 | Run `go test ./gnovm/pkg/gnolang/ -run 'TestFiles\|TestStdlibs'` and `go test ./examples/...` (or `gno test ./examples/...`) at the head and at the merge base b58faede2, and diff the pass sets. Also run differential filetests at both revisions for field paths through `type D1 *D2`: `x.A`, `x.E.Bar()`, a field promoted from an embedded `*Inner` inside D2 (`x.F`), and `var p *D2; p.Foo()` with an embedded value-method type. Expect identical output on every case the base did not panic on. | hot | lookup-equivalence-unshown |
| 7 | REFUTED | Warning | gnovm/pkg/gnolang/types.go:3058 | Run the package gas tests (gnovm/pkg/gnolang/iface_impl_walk_gas_test.go) and `go test ./gno.land/pkg/sdk/vm/ -run Gas` plus `go test ./gnovm/pkg/gnolang/ -run Files -test.short` at merge base b58faede2f61 and at head 8a1dc52cb with identical inputs, and diff the reported gas numbers; per AGENTS.md, same-work verification required before claiming any difference or equality. | hot | gas-divergence-from-lookup-rewrite |

</details>

Hit rate per tier, from the record: hot 2/5 confirmed over 1 files, warm 0/0 confirmed over 0 files, cold 0/0 confirmed over 15 files.

## Completeness

- Design: sound. The gate sits in `embedWalk.lookup`, which every selector and interface check goes through, and the rejection sits where a struct type is built.
- Scope: the whole diff against the merge base b58faede2, so the conflict resolution of the master merge in `lookup` is covered, not only the two review commits since 7e0728bd5.
- Danger pass, first-time contributor: the diff touches only `types.go`, filetests and the ADR; no bidirectional or zero-width characters; no exec, network or environment calls.
- Rows 1 and 3, rerun by the writer at 8a1dc52cb and b58faede2: all three programs in the draft's repro panic at the head and pass at the base, and `go run` prints `true` for each. The proposed `knownKind` helper makes all three pass with `ptr12`-`ptr17`, `method47`-`method50`, `struct64`, `struct64b`, `struct64c` and `struct65`, and still refuses `type S struct{ D1 }` declared before `type D1 *D2`.
- Not covered: the cells in `thin.json`.

## Retro

- The first run stopped mid-judging when its session ended, with no cache. The re-run took the three finders' saved results through `judge_from` and ran the reflector and every judge again under `--cache`.
- Found: both CONFIRMED Warnings came from the Opus finders, one on each framing; the Mistral finder raised the PLAUSIBLE Suggestion and the gas candidate the judges refuted.
- Cost: the re-run's stages sum to $9.60 in its `models.json`; the stopped run's spend was not recorded. Setup projected about $22 for one full round.
- Upgrade: launch every round with `--cache`, so a run cut short resumes without paying again for the stages that finished.
