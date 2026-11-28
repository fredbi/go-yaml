> [!NOTE]
> Last revision: 2026-11-24 -- first draft, from the profiles of master `556ec875`. Same day: the benchmarks and the stream
> property of actions 1 and 2 are on `test/marshal-bench` (`b7029b7d`, `da646be0`, `7d14be56`), not merged. Step 2 in part on
> `perf/encode-plans` on top of it (`2183dabc`, `9e765544`), not merged. Step 3 done on the same branch (`8e6e720e`,
> `65ff4631`, `916665d8`), not merged; the dispatch plan of step 2 skipped by Fred.
> Linked from [stream 22](../22-open-issues.md) section 8.

# Marshal: type plans, then a streamed encode

## Summary

`Marshal` builds a whole `ast` tree by reflection, then renders it. Two costs remain after the two allocation rounds of
2026-11-24:

- the encoder decides everything about a value from scratch on every value, and a struct reads its fields by name;
- the tree holds a token and a node per scalar, and stays live until the render, so allocation and GC take about a
  fifth of `Marshal`'s time.

The decoder fixed the same two costs in two steps: it cached what it learns about a type (`structfields.Of`,
`walkableTypes`), then stopped building a tree (the typed walk). This note proposes the same two steps for the encoder:
a cached **type plan** per Go type, then a **streamed encode** that hands the plan's output to `ast.Stream` and falls
back to a built subtree where the stream cannot express it.

## Context

### What a value costs today

`encodeValue` (`codec/encode.go:427`) runs, on every value, in this order: `isInvalidValue`; `heldTime` for an
interface; `heldNode` (a `TypeAssert` to `ast.Node`); `v3NodeValue` (a `sync.Map` lookup in `v3NodeLayoutOf`);
`canEncodeByMarshaler` (the custom-marshaler map, then `marshalerKindOf`); a `Base64` type comparison; the kind
switch; and, for a struct, four `TypeAssert` calls (`MapSlice`, `MapSliceSeq`, `MapItem`, `time.Time`). All of it
depends on the type alone, except `isInvalidValue`, the anchor lookups and the interface's dynamic type.

`encodeStruct` (`:1133`) then, per field and per value:

- calls `structType.Field(i)` and `structfields.Ignored`, which reads the tag again (`reflect.StructTag.Lookup`);
- reads the field with `value.FieldByName(field.Name)`, a search by name, so an n-field struct costs O(n^2);
- looks up `fields.ByGoName[field.Name]`;
- copies the whole `Encoder` for a `,flow` field;
- builds the key with `encodeString(sf.RenderName)`, which decides quoting again (`isNeedQuoted`) and allocates a
  token and a node for a name that never changes.

### Measured

citm_catalog decoded into its Go types (the `BenchmarkTyped` value) and marshaled, `-pgo`, on `556ec875`, from a
scratch benchmark not committed (`scratchpad/prof4/zz_scratch_structenc_test.go`):

| | go-openapi | v3 |
|---|---:|---:|
| allocations | 251k | 145k |
| bytes | 22.9 MiB | 128.2 MiB |
| time, unpinned, 3 runs | 46-63 ms | 64-71 ms |

CPU of that `Marshal`: rendering 56%, building the tree 44%. Inside the build, the per-type work above is about 15% of
`Marshal`: `Ignored` and the tag lookup 2.6%, `Field`, `FieldByName` and `Name` about 6%, `v3NodeValue` 1.9%,
`canEncodeByMarshaler`, `heldNode` and the `TypeAssert` calls about 3.5%. Key names through `encodeString` and
`isNeedQuoted` add 7%. Reflection allocates almost nothing; the allocations are tokens (25%), `join` (15%), and
`ast.String`, `ast.MappingValue`, `ast.Integer` (26% together).

`BenchmarkEncode` (an `any` decoded from each workload) holds no struct, so it sees only the dispatch part of this.
On golang_source `Marshal` spends about 21% in allocation and GC, 26% in `ast`, 12% in `token`.

`TestEncodePeaks` (`internal/analysis/encodepeak_test.go`) measures the peak live heap of a `Marshal`, with the
value built beforehand, `-pgo`:

| value | output | go-openapi | v3 | goccy |
|---|---:|---:|---:|---:|
| golang_source, `any` | 3.61 MiB | 59.1 MiB | 123.8 MiB | 83.0 MiB |
| citm_catalog, `any` | 0.56 MiB | 21.0 MiB | 47.1 MiB | 22.3 MiB |
| citm_catalog, typed | 0.56 MiB | 21.5 MiB | 47.1 MiB | 21.2 MiB |

The decode of golang_source peaks at 8.3 MiB, so `Marshal` holds seven times what the decoder holds for the same
document. The tree is the likely holder; a streamed encode would show whether it is.

## Trajectory

1. ✅ **Benchmarks first.** Commit a struct encode (citm into its types, against v3 and goccy) beside `BenchmarkEncode`,
   and a peak-memory probe for `Marshal` beside `TestWorkloadPeaks`. Without them the plan has nothing to show.
2. ⏳ **Type plans.** A cached `encodePlan` per type and option set, built once, that the encoder calls instead of
   re-deciding. No output change: the render golden and the encode tests check it.
3. ✅ **Streamed encode.** `Marshal` and `Encoder.Encode` write through `ast.Stream` from the plans, keeping nothing
   behind what is written; `EncodeToNode` keeps building the tree. Gate it like the decoder's walk.
4. 🔍 **Slabs for what is still built** (stream 22 item 10): tokens and nodes for the subtrees the stream hands over
   whole, and for `EncodeToNode`. Re-measure after step 3: the stream may leave too little to matter.

## Design

### Step 2: type plans

The model is `encoding/json`'s encoder cache: one function per type, found once, then called.

- `encodePlan` holds a `kind` (what `encodeValue` decided from the type: node, v3 node, marshaler, Base64, the four
  special structs, time, scalar kinds, pointer, interface, slice, array, struct, map) and, for a struct, a
  `[]fieldPlan`.
- `fieldPlan` holds the field's index path (for `value.Field(i)`, never `FieldByName`), its `structfields.Info`, its
  omit flags, `IsFlow`, and the key's final text, quoted or not, computed once from `RenderName`. The key node is still
  built per value (a node belongs to one tree), but from text decided once.
- Plans live in a `structfields.Cache[*encodePlan]`, one per `structfields.Mode`, like `structFieldMaps`. Options
  outside the mode that change a plan (`UseJSONMarshaler`, `UseSingleQuote` for the key text, the custom marshaler
  map) either go into the cache key or stay out of the plan and are read at the call. Default: keep them out of the
  plan, read them at the call, so one plan serves every `Encoder`. A custom marshaler registered on an `Encoder` is
  checked before the plan, as today.
- An interface value looks up the plan of its dynamic type, as `canEncodeByMarshaler` now does.
- A recursive type gets its plan through a placeholder stored before its fields are planned, as `encoding/json` does
  with its `indirect` wrapper.
- The `,flow` copy of the `Encoder` goes away: the flow flag becomes an argument of the plan's call.

Expected effect: the 15% of struct `Marshal` above, most of the 7% spent on key quoting, and part of the dispatch on
`any` documents. No change in allocations worth stating, since reflection allocates little.

### Step 3: streamed encode

`ast.Stream` already writes what `Renderer.Render` writes for the same tree, one entry at a time; `FromJSON` uses it.
Its doc promises a scalar per `Stream.Value`, but `Value` renders any node through the full renderer, as the value of
`MappingValue(nil, key, n)` or after a `"- "`. If that holds for any node -- to be proven by a property, not assumed --
the encoder can stream the collections it walks and hand over a built subtree wherever the stream cannot express one:
a tag (`!!binary`, a tagged time key), an anchor or an alias, a flow collection, an inline `<<` merge, a marshaler's
document.

The tree stays the only path for:

- `EncodeToNode`, which returns the tree;
- `WithComment` (the comment map filters the tree by path);
- `WithSmartAnchor`, which encodes twice: the first pass maps alias addresses to names. A plan-driven dry pass could replace
  it later;
- `MarshalAnchor` callbacks, which receive the anchor node.

The gate is per call, from the options, as the decoder's walk is gated; within a streamed call, the fallback is per
subtree.

Expected effect: allocations and GC fall with the tree, and peak memory falls to roughly the largest subtree handed
over. Time: the 21% in allocation and GC on golang_source is the ceiling of the GC part.

### Step 3 in detail (2026-11-24, before coding)

Fred skipped the dispatch plan of step 2 and asked for step 3.

- **Gate, per call.** `Encode` streams unless one of these is set: `WithComment` (the comment map filters a tree),
  `WithSmartAnchor` (two passes), `MarshalAnchor` (conservative: the callback receives anchor nodes), `Flow` or `JSON`
  (`isFlowStyle` at the top). `EncodeToNode` and `ValueToNode` keep building the tree.
- **Buffered.** `Encode` streams into its own buffer and writes it to the `io.Writer` on success, so an encode error
  writes nothing, as today. The peak then holds the output, not the tree. This answers risk 3 without changing the
  contract.
- **One walk, three collection streamers.** `streamValue` runs the early checks of `encodeValue` in the same order
  (invalid, `heldTime`, `heldNode`, `v3NodeValue`, `canEncodeByMarshaler`, `Base64`, an anchored pointer, slice or map
  that `encodePtrAnchor` turns into an alias, `MapSlice`, `MapSliceSeq`, `MapItem`, `time.Time`), unwraps pointers and
  interfaces, and streams a plain map, slice, array or struct. Anything else goes to `encodeValue` and `Stream.Value`.
- **Shared entry logic.** `encodeMap`'s sort, duplicate check and key building, and `encodeStruct`'s omit checks, move
  into functions both paths call, so the stream cannot drift from the tree on which entries it writes.
- **Per entry**, the value streams only when its key is a plain scalar and the entry needs no look at the encoded
  value. A struct field with `AliasName`, `AnchorName`, `IsAutoAnchor`, `IsInline` or a `,flow` flag runs the tree's
  field logic and hands each resulting entry over with `Stream.Key` and `Stream.Value`. A map whose keys include a
  collection is built whole, since `Stream.Key` takes no collection. A struct type with an inline auto-anchor field
  is built whole, since the anchor wraps the whole struct.
- **Order.** The tree encodes a value before its key; the stream must build the key first. Only a pointer shared by
  a key and a value could tell the two orders apart.

Commits:

1. ✅ `8e6e720e` `test(ast)`: the stream property takes anchor, alias, tag and merge keys, value handed whole; 20,802 to
   21,017 documents per cut, all equal.
2. ✅ `65ff4631` `refact(codec)`: `mapEntries`, `mapKeyNode`, `omitsField`, `fieldKey`, `structField`. Output and
   allocations unchanged; a first cut returned a struct and cost 20k allocations on citm (escape analysis treats a
   struct as one value), fixed by separate return values and `slices.SortFunc`.
3. ✅ `916665d8` `perf(codec)`: `Encode` streams (`codec/encodestream.go`). Found on the way: a caller's `ast.Node`
   carries comments and blank lines the stream drops, so it falls back to the tree (`TestEncodeFallsBackForAHeldNode`);
   `encodeKind` split from `encodeValue` so a checked scalar is not checked twice (+10% -> +3% on golang_source).
   Equivalence: `TestAStreamedEncodeWritesWhatTheTreeWrites` (12,683 decoded values per option set, 7 sets, all
   streamed, all equal) and `TestAStreamedEncodeTakesEveryFieldShape` (20 shapes, 7 sets; the collection key falls
   back). The equivalence test is internal (`treeOnly`), there was no `export_test.go`.

Results against `65ff4631`, interleaved and pinned, n=10, load under 2:

| | allocs | bytes | time |
|---|---|---|---|
| canada_geometry | -45% | -51% | -24% |
| citm_catalog | -27% | -30% | -5.4% |
| citm_catalog typed | -36% | -33% | -12.6% |
| azure / commented swagger | -23% | -23% | not significant |
| golang_source | -11% | -13% | +3.0% |
| twitter_status | -9% | -11% | +7.5% |

Peak live heap (`TestEncodePeaks`): golang_source 59.1 -> 7.7 MiB, citm_catalog 21.0 -> 1.75 MiB, typed 21.5 -> 1.93 MiB,
canada_geometry 7.6 -> 0.92 MiB; v3 peaks at 117, 46, 47 and 15 MiB.

Still open: the two slower rows hold many scalar entries, and `Stream.Value` renders each one on its own
(`MappingValue(nil, key, n)` through the full renderer, then `withoutLead`), 32% of the streamed profile. A scalar fast
path in `Stream.Value` is an `ast` change; the stream property guards it.

## Risks and open questions

1. ✅ `Stream.Value` with a non-scalar node: `TestAStreamWritesAHandedOverSubtreeAsTheRendererDoes` (`b7029b7d`) streams
   every YAML Test Suite document and fuzz seed, hands each anchor, alias and tag whole, and each collection from a cut
   depth down in its own style. Four render settings, five cuts: byte for byte equal to `Renderer.Render` on 18,492 to
   23,306 documents per run, 1,898 to 3,103 with a subtree handed over inside a streamed collection. The `Stream.Value`
   doc now promises a subtree. Not covered: keys other than scalars (the stream takes none), comments, blank lines.
2. 🔍 Blank lines and comments: the stream writes none, and neither does `Marshal` without `WithComment`. Confirm on the
   encode tests that no option other than `WithComment` adds either.
3. 🔍 Errors mid-stream: the tree path returns an error and writes nothing; the stream may have written part of the
   document to the `io.Writer`. `Marshal` writes into its own buffer and can drop it. `Encoder.Encode` cannot. Decide
   whether `Encode` buffers, or documents the partial write.
4. 🔍 Plan invalidation: `RegisterCustomMarshaler` adds to a package map at run time. The plan must not cache the
   absence of a custom marshaler, or a plan built before the registration hides it.
5. 🔍 Two paths that must agree: two paths that share a model agree wrongly, as the decoder's walk and tree did (defect 69). The stream and the tree
   share the renderer, so their agreement checks the encoder's walk, not the rendering.

## Actions

1. ✅ 🏁 `BenchmarkTypedEncode` (`da646be0`) and `TestEncodePeaks` (`7d14be56`).
2. ✅ 🏁 The stream property (`b7029b7d`); risk 1 closed.
3. ⏳ Step 2 on `perf/encode-plans`, each commit measured interleaved and pinned against its parent:
   - ✅ `2183dabc`: `planOf` caches a `structPlan` per type and mode (field index, Info, `plainKey`). `BenchmarkTypedEncode`
     39.4 -> 34.1 ms (-13.5%); allocations unchanged. `TestAPlainKeyNeedsNoQuotesUnderAnyOption` pins `plainKey` against
     `encodeString` under the 16 option combinations.
   - ✅ `9e765544`: `EncodeToNode` records once per call that no custom marshaler exists (`noCustomMarshalers`), and the
     two lookups return at once. `BenchmarkEncode` -2.6 to -8.9% on five of six workloads; the run ended at load 2.48.
     Risk 4 handled: read per call, and `TestMarshalUsesAMarshalerRegisteredBetweenTwoCalls` pins it.
   - 🔍 Not done: a per-type dispatch plan in `encodeValue`. What is left of the dispatch (`canEncodeByMarshaler`,
     `TypeAssert`, `heldNode`, `v3NodeValue`, `planOf`'s lookup, `Name`) is about 8% of struct `Marshal`'s samples, where
     `token.New` and `mallocgc` take 15%. Step 3 goes after the larger share.
4. 🔍 Decide risk 3 (Fred's call) before step 3 starts.

## Achievements

None yet.
