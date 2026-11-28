> [!CAUTION]
> **Archived 2026-11-24 by Fred.** Stream 17 is complete: the typed walk is the decoder, steps 1 to 6 landed, defects 161 and 189 fixed. The README figure for
> struct decodes and the 0.53 vs 0.42 MiB retained-size question are in [stream 22](../22-open-issues.md). Do not update this document.

> [!NOTE]
> Last revision: 2026-11-24 sweep against master `6046ef22`. Step 6 is closed: 6.3's walked fields, `Validator`,
> `UseStringKeys` and `UseOrderedMap` are on master as `e367fe74`, `3fbdc4ed`, `62b69232` and `ec1c66ab`; 161, 189 and
> 190 are fixed and archived. Still open: the 0.53 vs 0.42 MiB retained-size question and the README figure (4.3).
> Previous: 2026-11-23 — all of it merged to local master (`569e0d67`, not pushed), branches rebased, so the SHAs quoted below predate the rebase; key on the commit titles. Before: `UseStringKeys`, `UseOrderedMap` and `Validator` walk, on `feat/walk-decode-options` (5 commits, stacked on `feat/walk-self-decoding-fields`, not merged); defect 190 fixed, 189 filed. Fred's rulings on the gates left: `NodeUnmarshaler`/`ast.Node`, `CustomUnmarshaler`, `UseJSONUnmarshaler` and `DecodeFromNode` stay on the tree; `Validator`, `UseStringKeys` and `UseOrderedMap` walk. Before: 2026-11-22 (6.3 mostly and 6.4 done on `feat/walk-self-decoding-fields`, not merged). Before: 2026-11-22 — steps 4, 5, 6.1, 6.2 and 7.1 done on master (`921490f2`, `6da57612`, `d4abb20d`, `91d0b260`, `441fc76b`), with defects 181-184 fixed on the way (`de40cf73`, `205289b8`). Step 2 was already done; its trajectory line said 🔥. Before: 2026-11-19 — step 6.8 and 6.9 done on `feat/typed-walk-tags` (10 commits on `afeee041`, not merged): conversions and field errors walk, tree decodes in place (Fred's ruling), 162 and 163 fixed, 161 filed. Before: **step 3 done**: 3.3 contract (`0370ebcb`), 5 commits on `afeee041`, not merged. Step 3.2 `?` and tagged keys walk (`2dfb5c80`); 160 filed (parser, open). Step 3.1 tags walk on `feat/typed-walk-tags` : 158 and 159 fixed, then `d2722434`. Before: step 2 and defects 148-157 merged to master at `afeee041` (17 commits, pushed). 154 fixed (`ac578034`), step 7 opened on Fred's ruling that the tree stays with a smaller
> span. Before: **step 2 done** on `feat/typed-walk-anchors` (13 commits on `25dfca81`, not merged); declared
> anchors walk (`caf886aa`); 150-153 fixed on the branch (`f204590c`, `1b0c8f52`, `4d41f1a0`, `a5a4cc89`), 154 filed and
> waiting on a ruling. Earlier: anchors walk (`522f1ffe`), aliases walk
> (`19ac8c0a`), a `%YAML`/`%TAG` document walks (`e15aaefb`), `<<` merges walk (`8a0a5982`); defects 148 and 149
> fixed in the tree (`aeef1432`, `facba1b6`), 150-152 filed (walk/tree disagreements found on the way, not fixed). Earlier the same day: step 1 closed and on master (`40baff5..25dfca8`, pushed), four commits: one paused walk serves every
> destination, and defect 147 is fixed there. Earlier the same day: Fred ruled on aliases: keep an `ast.Clone` per anchor; `ShareAliases` reuses the
> anchor's value wherever the tree decoder does, a pointer to it included.
> Earlier the same day: revised twice on Fred's reading. Anchors cost the typed walk its gain
> (0.69 → 19.5-20.1 MiB) because the typed builder refuses them, not because of the parser. The goal is peak memory,
> not streaming, and on a plain document it holds: the typed walk peaks at **0.68 MiB against v3's 11.33** on
> citm_catalog. Two walk drivers become one, which also fixes defect 147. Master at `40baff5`. Nothing built.

# Stream 17 — the typed walk becomes the decoder

## Summary

`Decoder.walkInto` fills a Go struct while the parser walks the document, and the parser forgets each node once the
builder has consumed it. Nodes pinned by an anchor are the exception. The spike landed on 2026-09-06 (`9035a26`) to cut
the peak memory of a decode. Streaming was never its driver: the source stays whole, and the big change there belongs
to the scanner. Fred, 2026-11-19: the spike becomes the target.

The target:

1. **One walk driver** for every destination, `any` or typed, so the logic exists once. `walkValues` goes, and with it
   the second way of handing documents out.
2. **Every document of a `[]byte` stream**, one per `Decode`, in order, then `io.EOF`. That is broken today on the
   typed path (defect 147).
3. **A decode falls back for a subtree, never for the whole document**, because a whole fallback costs 29x the walk's
   peak.

## Context

**Peak live heap, citm_catalog into its Go types** — 0.56 MiB of source, max of 5 runs, the `peakLive` instrument
from `internal/analysis` (`/gc/heap/live:bytes` with `SetGCPercent(1)`):

| decode | peak | result held after | peak / source |
|---|---|---|---|
| v3, into the struct | 11.33 MiB | 0.42 MiB | 20.2x |
| **ours, typed walk** | **0.68 MiB** | 0.53 MiB | **1.2x** |
| ours, tree (a fallback today) | 19.52 MiB | 0.42 MiB | 34.8x |
| v3, into `any` | 14.95 MiB | 4.55 MiB | 26.6x |
| ours, walk into `any` | 4.96 MiB | 5.08 MiB | 8.8x |

- The typed walk peaks 0.15 MiB above the value it builds, and 16.7x below v3.
- Our tree peaks 1.7x above v3, so a fallback lands on the worst row in the table.
- 🔍 (still open 2026-11-24: no commit names it; the arena moved to `codecutils` in `46026b52` unchanged)
  The walk's struct retains 0.53 MiB where the tree's and v3's retain 0.42. Probably slack in the `d.strs` arena
  that strings share. Worth a look, because the walk exists to save memory.
- Time is inside the noise, `BenchmarkTyped` 76 ms against the tree's 82 ms (± 11%, p=0.105). B/op falls 86.7%,
  but B/op counts allocation, not peak; the table above is the figure to quote.

The run was a throwaway test beside `citmCatalog` in `internal/benchmarks`, removed after. Action 4.1 makes it
permanent.

**Two drivers today.** `decodeInit` picks one of two walks:

- `walkValues` → `valueBuilder`, 857 lines in `walkvalue.go`. It serves anchors, aliases, tags and `<<`
  (`aliasValue`, `declaredValue`, `copyValue`, `merge`, `taggedWalkValue`), collects one `any` per document in
  `d.walked`, and `documentValues` + `handWalked` hand them out per `Decode`. It is right on streams.
- `walkInto` → `typedBuilder`, 693 lines in `walkstruct.go`. It already embeds a `valueBuilder` for an `any` field
  (`forwardEnter`, `closeAny`). It refuses every anchor, alias, tag and `?` key, walks the whole stream into one
  destination, and marks it done with `d.typedWalk`.

The duplication sits in the drivers and in the anchor handling: two document hand-outs, two "walk succeeded" flags,
and one builder serving aliases while the other gives up on them. The node-level `any` logic is not duplicated:
`typedBuilder` delegates it.

**Defect 147.** The typed driver fills one destination from every document of the stream, then the next `Decode` finds
the decoder uninitialised and walks the drained reader as an empty source. `Unmarshal("a: 1\n---\nb: 2\n")` gives
`{A:1 B:2}` where the tree gives `{A:1}`. A `Decode` loop over `"a: 1\n"` returns `{A:0}` with a nil error forever.
No test decodes a stream into a struct: every typed test, hand-written or generated, calls `Unmarshal` on one document.

**One anchor, peak live heap** — the same document with `&a` or `&s ... *s` written into it, early and late:

| citm_catalog | v3 struct | ours struct | ours `any` | ours `any`, `ShareAliases` |
|---|---|---|---|---|
| plain | 11.46 MiB | 0.69 | 4.95 | 5.04 |
| anchor at the start | 11.32 | **19.51** | 4.96 | 4.96 |
| anchor at the end | 11.32 | **20.04** | 4.95 | 4.97 |
| anchor + alias, early | 11.33 | **19.62** | 4.95 | 4.96 |
| anchor + alias, late | 11.33 | **20.07** | 4.95 | 4.97 |

The parser holds up: the `any` walk does not move. Only the typed builder's refusal costs memory.

**What changed since the spike.** `ErrKeepNode` (2026-09-17, stream 15, 3j) hands a visitor a subtree whole. A
collection under an anchor already arrives whole, because the parse keeps it to answer an alias.

## Trajectory

1. ✅ **One driver, every document** — `walkValues` and `walkInto` became one paused walk over the stream. Fixed 147;
   on master.
2. ✅ **Anchors and aliases without the tree** [⚡] — record the value an anchor built, as the `any` walk does.
3. ✅ **The other fallbacks by subtree** [⚡] — `TagNode`, `?` and tagged keys walk; every fallback left is documented.
4. ✅ [🏁] **Peak memory as a guarded number**, beside v3, for a plain document and an anchored one.
5. ✅ **Retire the spike labels** — `typedWalkEnabled`, three `SPIKE` comments, `BenchmarkTyped`'s doc, the note.
6. ✅ (2026-11-24 sweep: every sub-item is ✅ or ⛔ and on master)
   **Widen what walks** (6.1, 6.2 done; the rest to be challenged again) — options and destination types `canWalkTyped` and `walkableType` turn away.
7. ⛔ **Source windowing** — the scanner's change, parked with [reference/streaming-puzzle.md](../reference/streaming-puzzle.md).

## Actions

### 1. One driver, every document ✅

> Four commits, fast-forwarded onto master and pushed: `40baff5..25dfca8`.

1. ✅ **Reproducers**, in `codec/walkstream_test.go`, each held to the tree: a `Decode` loop over nine streams (empty
   documents, directives, a fallback mid-stream), the caller's defaults on each document, `Unmarshal` of a stream, a
   broken later document, a switch to a destination the walk cannot fill, and a dropped `Decoder`. All fail on master.
2. ✅ **The parser reports a document's end**: `parser.DocumentVisitor` with `LeaveDocument(doc, n)`, called once per
   entry of `File.Docs`. A walk visitor saw a document end only when the next root arrived, and never saw an empty
   one.
3. ✅ **One driver, paused per document** (Fred, 2026-11-19). `walkStream` runs one walk through `iter.Pull` and
   pauses in `LeaveDocument`; each `Decode` resumes it into the caller's own destination. Buffering into
   `reflect.New` was the plan and was wrong: it lost the fields a caller sets before `Decode`, which the tree keeps.
   `typedBuilder` no longer points at the `Decoder`, so a dropped `Decoder` is collected and `runtime.AddCleanup`
   stops the coroutine (50 dropped decoders left 52 goroutines without the cleanup, 2 with it).
4. ✅ **A broken document fails its own `Decode`** (Fred, 2026-11-19), as v3 and `encoding/json` do. `Unmarshal` runs
   the same walk without pausing and reads the rest of the stream for its verdict.
5. ✅ **`walkValues` is gone.** `walkState` picks the builder per document, `valueBuilder` for a bare `any`; `canWalk`
   merges the two gates. A first attempt routed `any` through `typedBuilder`'s forwarding and cost +4.0% on
   `BenchmarkWorkloads` (16 rounds); dispatching in `walkState` brings it to +0.81% (12 rounds, one of six workloads
   significant, canada_geometry +1.53%). Bytes and allocations unchanged. `TestWalkMatchesTheStream` counts the same
   10,716 / 0 / 8,075 as master.
6. ✅ [🏁] **A stream property**, `yamlgen.TestAStreamDecodesIntoAGoTypePerDocument` (`25dfca81`): one Decoder, a
   `TargetForDecodedAs` type per document plus a preset field no document writes, held to a tree Decoder over the
   same types. The `any` read is no yardstick since it shares `walkStream`. Some documents go under a plain key,
   since `Values` draws a nameable mapping in about one document in eleven: 91 of 230 destinations are structs in a
   default run, 15,432 at 20,000 checks, no failure. It catches a dropped preset and a walk that stops after one
   document, both tried as deliberate breaks. `StreamDecodeTyped` scopes ledger entries to it.
7. ✅ **Destination on error** — Fred, 2026-11-19: a `Decode` that fails may leave the destination written up to
   where the error was raised. The walk does; the tree happens not to. Nothing to change.
8. ✅ **A fallback still parses the whole stream** — Fred, 2026-11-19: a broken document in the middle is the caller's
   to handle, so a fallback that reports it early is acceptable. Step 2 removes most fallbacks anyway.

Peak live heap after the branch, citm_catalog into its Go types: `Unmarshal` 0.70 MiB, v3 11.37 MiB. A `Decoder` reads
1.30 MiB: `readAll` copies a `*bytes.Reader` (0.56 MiB here), which `Unmarshal`'s `bytes.Buffer` avoids.

### 2. Anchors and aliases without the tree ✅ [⚡]

> The parser is not the problem: it pins only the anchored token blocks and keeps recycling the tape. The `any` walk
> proves it (table above: 4.95 MiB with or without anchors). The typed builder refuses `AnchorNode` at `Enter`, and
> `decodeInit` reparses the whole source into a tree, which costs 0.69 → 19.5-20.1 MiB.

1. ✅ **Stop refusing `AnchorNode`** — `522f1ffe` on `feat/typed-walk-anchors`: a `typedAnchor` frame, and citm_catalog
   with one anchor peaks at 0.69 MiB where master took 19.5-20.0. It found defect 148 in the tree, fixed in
   `aeef1432` (`isNullNode`, seven null checks), and 149 beside it, a root null into a struct, fixed in `facba1b6`. Still to do
   in this item: An anchor is a property: decode its value like any other, and at the anchor's
   `Leave` keep an `ast.Clone` of its node, keyed by name and dropped at each document's end. The parse reuses the
   cells once `Leave` returns, so the clone is the only safe copy. It costs the anchored subtrees and nothing else.
   The anchor that closes under a tag records the tagged node, as `closeProperty` does for `named`.
2. ✅ **Under `ShareAliases`, an alias reuses the anchor's value** — `19ac8c0a`. `closeAnchor` records an `ast.Clone` and
   the value the walk wrote; `castToAssignableValue` became a function both decoders call.
   `TestASharedAliasPointsWhereTheTreeDoes` holds identity to the tree: a pointer alias to a struct field, two aliases
   of one anchor, and an anchor in a slice element all point where the tree points. The slice-growth trap does not
   show: the walk records the element it wrote, the tree records the same, and both agree.
3. ✅ **Every other alias decodes the clone again** through the same builder, `replayNode` with a `replayCursor`,
   counted against `aliasBudget`: a billion-laughs document stops at 9,153 values against 9,152 on both paths. An
   anchor inside the replayed node is not recorded again. citm_catalog with an anchor and an alias peaks at
   0.69-0.71 MiB, shared or not, where master took 19.6-20.1. Still on the tree: an alias as a key, one inside an
   `any` field, one to an anchor the walk did not record (both broken shapes give the tree's own error).
4. ✅ **`<<` under 1.1** — `8a0a5982`. Merging on the spot was wrong: an own key written after `<<` would decode
   on top of a nested struct the merge filled. So each frame holds its merge sources (alias → the anchor's clone;
   in-place mapping or sequence → `ErrKeepNode`, cloned at `Leave`) and `applyMerges` writes them at the mapping's
   close, own-first, skipping by `writtenFields` for a struct and by key for a map. The precedence copy is the
   tree's `rangeMapEntries`/`rangeMergedEntries` order, not `valueBuilder.merge` (which writes eagerly and is right
   only because an `any` has no nested default to keep). citm_catalog under `%YAML 1.1` with a merge in each of 243
   performances: walk 1.34 MiB, tree 20.4-20.6 MiB (probe harness: `codec.NewDecoder`, max of 5, citm baseline 1.29
   MiB there; the 0.69 figures above come from another harness, don't mix them). `BenchmarkTyped` flat, allocs
   identical. Still on the tree: a merge of a scalar/null/tagged/anchored node, a struct with a `,inline,alias`
   field, an anchor named again while a merge waits.
   - Found on the way: `typedBuilder` read a root `DirectiveNode` as a scalar and fell back, so **every** document
     with `%YAML`/`%TAG` built a tree (fixed, `e15aaefb`). That also means the typed property never walked a 1.1
     document before today; it now does and found 151 and 152 (both tree-only). `TestRoundtripAnchorAlias` went
     red once the directive walked, which is how the `,inline,alias` gate was found — `hasMergeProperty` needs
     `omitempty` too and does not catch it.
5. ✅ **Anchors from `WithAnchors`** — `caf886aa`. `typedBuilder.named` looks a name up among the document's anchors,
   then the declared ones, for aliases and `<<` sources alike; the declared node is whole and caller-owned, so it is
   replayed with no clone. Measured first: the tree never shares a declared anchor's value, `ShareAliases` or not, so
   neither does the walk (`TestADeclaredAnchorIsNeverShared`). citm under 1.1 with a declared anchor merged into 243
   performances: walk 1.37 MiB, tree 20.3. Still on the tree: a nil declaration (tree reports it), a tag inside the
   declared tree, an alias inside an `any`.

### 3. The other fallbacks by subtree ✅ [⚡]

1. ✅ `TagNode` (`d2722434` on `feat/typed-walk-tags`): kept whole through `ErrKeepNode` and decoded at its Leave by a
   tree decoder made from the same options (`nodeDecoder`, `createDecodedNewValue`); the rest walks. Under an `any` it
   goes to `valueBuilder`. citm_catalog with one `!!map`: walk 1.31 MiB, was 20.1 (the tree). Still on the tree: a
   tagged key (walks since 3.2), a tagged node holding an anchor or an alias, a tagged node the tree decoder refuses (so the error names
   the field and later fields decode). Found on the way: 158 (parser, `ErrKeepNode` leaked the key flag into the next
   sequence entry) and 159 (tree refused `!!null` into a struct), both fixed first on the branch.
2. ✅ `MappingKeyNode` (`?` keys) and tagged keys (`2dfb5c80` on `feat/typed-walk-tags`): kept whole through
   `ErrKeepNode` and named at their Leave through `ast.KeyName`, as the tree's `entryName` does; `? <<` still merges.
   Still on the tree: a key holding an anchor or an alias. A repeat under such a key is refused word for word as the
   tree refuses it, through the tree, as for plain keys today.
3. ✅ The contract (`0370ebcb`): `errNeedsTheTree`'s doc lists every document and destination that falls back, and the
   cost (the walk so far, then a tree decode of the whole source, which serves every later `Decode`). Its `SPIKE`
   label is gone; two are left for step 5. New pin `TestAScalarTheWalkCannotWriteGoesToTheTree`.
   (Superseded by 6.8 and 6.9: the contract's destination section is now one line.) Found: a scalar `setScalar` does not write fell back on a **valid** document, `name: 1` or `name: true` into a
   string, `i: 1.5` into an int. The tree converts each, and the whole source pays 20x. Real configs write
   `version: 1.0` into a string all the time, so this is the most likely fallback in the field. Moved to step 6.
   The merge fallbacks are all documents the tree refuses, so they cost only on an error.

### 4. Peak memory as a guarded number [🏁]

1. ✅ Move the peak table into `internal/analysis` (it holds v3 already), with the citm types or a copy of them.
2. ✅ Rows: v3, typed walk, tree, plus an anchored variant once 2.1 exists. A ratchet that fails if the walk's peak
   passes a recorded ratio to the result, not an absolute figure.
3. 📝 (still open 2026-11-24: the README's "Performances" table measures a decode into `any` only; no typed row) Quote
   the figure in the README only with its harness named. `TestTypedDecodePeakStaysNearTheResult` measures it: 0.69 MiB, 1.2x the decoded value, against v3's 11.4 MiB (20x), 2026-11-22. The README's table is Fred's to fill.

### 5. Retire the spike labels

1. ✅ Remove `typedWalkEnabled`. Tests reach the tree through one named helper instead of the
   `CustomUnmarshaler[chan int]` trick repeated in `agDecode` and `TestTypedWalkMatchesTheTree`.
2. ✅ [📚] Correct `BenchmarkTyped`'s doc. It says a struct decode builds the tree.
3. ✅ Delete `.claude/notes/typed-walk-spike.md`. This plan holds everything it says.

### 6. Widen what walks

> Each gate costs nothing at parse time: `canWalkTyped` decides on the type and the options before the parse. Widen
> where a caller is likely to hit it.

1. ✅ `DisallowUnknownField` (`d4abb20d`): each struct frame records its first unknown key, own or merged, and stops the document at its close unless a field of the struct failed, as `finishStruct` does. The tree now names the unknown field written first instead of a random one (`95244d57`).
2. ✅ `AllowDuplicateMapKey` (`91d0b260`): the gate alone. Both paths decode every entry in order, so a repeated collection merges into its field on both. The duplicate check: `Cursor.HoldsKey` answers it. Since `d09fd4a1` every reader
   decides from the parse's record (`ast.FirstRefused`, `byName` for a struct or a string map), so the walk needs no
   check of its own.
3. ✅ (2026-11-24 sweep: on master as `e367fe74` `perf(codec): walk a struct holding a time.Time, MapSlice or hook
   type`, with `25629d1a` for `Cursor.Schema` and `3fbdc4ed`/`fb098c7c` for `Validator`) Fields the tree reads by rules of its own (2026-11-22, `94ffc77e` on `feat/walk-self-decoding-fields`, stacked on
   `fix/unmarshal-hook-signature`, not merged). `walkableType` sent the whole decode to the tree for one `time.Time`
   field, even unset: citm_catalog's peak went 0.68 → 19.48 MiB. The walk now keeps such a field's node whole
   (`keepWhole`) and `decodeKept` passes it to the tree decoder, as for a tagged node: `time.Time`, `time.Duration`,
   `MapSlice`/`MapSliceSeq`/`MapItem`, a v3 `yaml.Node`, `Unmarshaler`, `GoYAMLUnmarshaler`, `TextUnmarshaler`, v3's
   node hook, `RegisterCustomUnmarshaler` types. Peak with the field: 0.67 MiB, now a capped row of
   `TestTypedDecodePeakStaysNearTheResult`. The node decoder reads under the document's schema through the new
   `parser.Cursor.Schema` (`3b26ac2b`). Left on the tree, with reasons in `errNeedsTheTree`'s doc:
   - ⛔ `NodeUnmarshaler` and `ast.Node` fields: they may keep the node, and the walk recycles nodes after Leave.
     Walking them needs a deep clone (nodes and tokens) of the kept node. Fred, 2026-11-23: stays on the tree, no deep copies.
   - ⛔ `RawMessage` (source span), a self-decoding `,inline` field (reads the whole mapping), a root `yaml.Node`.
   - ⛔ `CustomUnmarshaler` (also the tests' `treeOnly()` lever) and `UseJSONUnmarshaler`: Fred, 2026-11-23, they
     stay on the tree.
   - ✅ `Validator` (`f0e9ba2e`, `84ecaacd`). `closeStruct` runs it; each frame records copies of the tokens the tree
     reads (`framePlaces`), only with a validator set. The parser's walk passes no `:` token, so Fred ruled
     (2026-11-23) that both paths place a collection's error and a missing field's error at the key, not the `:`
     (`f0e9ba2e`, a behaviour change: `addr:` reports column 1, not 5). `BenchmarkTyped` flat (interleaved, p=0.12).
4. ✅ Non-string map keys, arrays, narrower interfaces, complex numbers (`3dd53e31`): kept whole the same way.
   Channels and functions stay refused. Found on the way, both tree panics on master: 187 (`[2]int` given three
   entries) and 188 (a string into `fmt.Stringer`); and the interface case's double decode (`acd370e2`).
5. ⛔ `CommentMap`, `ReferenceFiles`: they need the tree by definition. `UseOrderedMap` moved to 7.2.

   No 6.6 was filed. Items 7 to 9 keep their numbers, which the notes above quote ("6.8 and 6.9"); moved here from
   between 2 and 3 on 2026-11-27.

7. ✅ `UseStringKeys` (`ad24e397`). The gate in `canWalk` refused the option for every struct and for a root `any`.
   `valueBuilder` takes the option, names keys by text as `mapKeyNodeToValue` does, and rejects `1`/`"1"` by name.
8. ✅ Scalar conversions (`167ee1fa`): the walk asks the node decoder for the one scalar, so both paths convert by the
   tree's rules (Fred: "provided the conversion logic is common"). `setScalar` keeps only writes that convert nothing.
9. ✅ Field errors on the walk (`eb705a3c`), on Fred's ruling of 2026-11-19 — **decode in place, not copy**. First the
   tree (`2fab47a8`): `createDecodedNewValue` returns what decoded beside the error and every caller writes it, as
   `encoding/json` does; before, a nested struct lost what it read, a slice field came back empty and a map lost the
   caller's entry. Then the walk keeps the first error (named through `located.name`, outermost struct field, as the
   tree names it), writes in place, decodes on, and the document returns it. A collection of another kind than its
   field is kept whole for the node decoder. Found on the way: 162, 163 (fixed first), 161 (open;
   ✅ 2026-11-24 sweep: fixed and archived).
   Still stopping the walk: errors that are not a value's, such as a repeated key or the alias budget. The tree
   records a nested repeat as a field error and decodes the fields after it, so the value left after such an error
   can differ between the paths; the error matches. ✅ **Ruled 2026-11-20, by kind** (`427a8fb9`, `3b372c25`, on master, pushed): a value error goes on; a repeated
   key at any depth and the limits (alias budget, depth) stop that document only, what decoded before the stop stands,
   and the next `Decode` reads the next document. Align the tree (no field error for those) and the walk (skip to the
   document's end instead of a sticky stop, 165). Done: `stopsTheDocument` in the tree's five collectors and in
   `typedBuilder.fieldError`; `walkState.broken` skips the rest. Left: the parser records a mapping's repeats as it
   closes, so the walk writes every field of the root mapping before it finds a root repeat (tree: nothing). Catching
   it at the key is `Cursor.HoldsKey`, with 6.2. Not a defect under "a failed Decode may leave its destination partly
   written". `ErrUnknownField` stops the document at any depth too (Fred 2026-11-20: "the user explicitly wants to stop").
   `BenchmarkTyped` flat against master (p=0.94, p=0.18), B/op and allocs unchanged.

### 7. Shrink the tree's span [⚡]

> Fred, 2026-11-19: the tree stays. It will not retire entirely, but its span shrinks: each item below walks where it
> can, and falls back to the tree where it cannot or where walking costs too much. The walk-vs-tree comparison tests
> keep their oracle.

1. ✅ (`441fc76b`) **Root destinations other than a struct or a bare `any`**: a slice, a map, a scalar, a pointer to one.
   `typedBuilder` fills a slice and a string-keyed map already, one level down; the root is `canWalk`'s gate, not the
   builder's. A non-string-keyed map stays on the tree until 6.4.
2. ✅ (`89c8865b`) **`UseOrderedMap`**: `valueBuilder` builds a `MapSlice`, own entries first, merged after, as
   `EachEntryOwnFirst`. A `MapSlice` field still goes through `keepWhole` to the tree decoder. Found on the way: 189
   (`<<` of an `!!omap`, open;
   ✅ 2026-11-24 sweep: fixed and archived, `fix(codec): honour a tag written on the value of a merge key`),
   190 (an alias shared a `map[any]any`, fixed `0bc9fc15`). Was:: `valueBuilder` sees entries in order, so
   it can build one. `!!omap` and the merge rules (`setToOrderedMapValue`'s overwrite-in-place) are the parts to match.
3. ⛔ (Fred, 2026-11-23: stays on the tree; the caller holds the tree already) **`DecodeFromNode` / `NodeToValue`**: replay the node through the builders, as an alias replays its clone
   (`typedBuilder.replayNode`). Anchors in the node: the tree reads them through `AliasNode.Target`, so the replay must
   too.
4. ⛔ **`RawMessage`** stays on the tree: it is the source span of a subtree, which the tree has and the walk drops.

## Questions for Fred

1. **Number and name.** I took 17 and `17-typed-decoder.md`.

Settled 2026-11-19: the tree stays and its span shrinks (step 7); a `Decoder` keeps the error that stopped its
stream, as the walk did (154, `ac578034`). Also on Fred's reading: no iterator API, the `Decode` loop to `io.EOF` stays the way to read a stream;
a failed `Decode` may leave its destination partly written; a broken document mid-stream is the caller's to handle.
Earlier the same day: the driver is peak memory, not streaming; multi-document is from one `[]byte`,
with no `io.Reader`; one walk driver, and `walkValues` goes. An anchor keeps an `ast.Clone`, which is safe and limited
to anchors; under `ShareAliases` an alias reuses the anchor's value wherever the tree decoder's `castToAssignableValue` accepts
it, including a pointer to it; every other alias re-decodes from the clone.

## Achievements

### One driver, every document

- ✅ `845345ae` `feat(parser): add DocumentVisitor to report each document's end in Walk` ⭐⭐
- ✅ `c34e0a64` `fix(codec): decode one document per Decode call into a struct` — fixes 147 ⭐⭐
- ✅ `12c4b8e4` `refact(codec): decode an any through walkStream and remove walkValues` ⭐⭐
- ✅ `25dfca81` `test(yamlgen): decode a generated stream into a Go type per document` ⭐⭐
