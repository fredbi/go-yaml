> [!NOTE]
> Archived 2026-11-28: the closed items of [stream 22](../22-open-issues.md), moved here verbatim with their section and
> number. The open, parked and won't-do items stay in the plan. The revision notes below are the plan's, up to 2026-11-27.
>
> 2026-11-27: housekeeping against master `321689b0`, even with origin. Closed what was done: 2.1 (pushed), 7.5, 7.9,
> 7.12 (merged, defect 219), 8.4 (superseded by 1.7), the "not merged" and "not pushed" notes of sections 1 and 8; the
> 7.10 question moved to 2.7; 7.5's stance leftover moved to section 5; 4's register-ABI comment unblocked (stream 18
> archived).
> 2026-11-27: 7.12 added: a document marker on the first line of a block scalar, found by a conformance-suites
> rapid property; to confirm.
> 2026-11-26: 7.11 added: a lone `?` before a flow indicator, from the conformance-suites ruling on `[?]`.
> 2026-11-26: stream 4 archived, its conformance-suites items moved to that repo's stream 2; section 5 gains the
> `metrics.yaml` emitter.
> 2026-11-26: merged to master `14f24d50` (not pushed): conformance-suites v0.0.3 (`4ad604b3`, `14f24d50`) closes 1.2
> and turns 1.4 green.
> 2026-11-26: stream 15 archived (section 6).
> 2026-11-25: `YAML_TIMINGS` retired (section 4), merged 2026-11-26.
> 2026-11-25: stream 2 swept; 2.6 re-checked and given the detail stream 2 held.
> 2026-11-25: section 4 rewritten from stream 10, archived the same day; its ledger items went to stream 24.
> 2026-11-25: 7.9 and 7.10 added, round-trip and value findings from the consensus report.
> Last revision: 2026-11-24 -- opened from the sweep of streams 0 to 17. Every item below is open on master `6046ef22` and points
> back to the stream that found it; the stream keeps the detail and the evidence. Close an item here and in its stream together.
> Same day, Fred: upstream issues dropped, comment model and `codec` API closed, streams 0, 3 and 6 archived, every benchmark to be
> re-measured (action 1.7); #659 re-measured and half fixed, then parked.
> Second sweep, same day, against master `a545f783` (15 commits more, `fix/extended-corpus` merged): 208 fixed by `934f32db` and
> archived; everything else below re-checked and still open. The root module passes; `internal/testintegration` fails only the two
> yamlcorpus tests of action 1.2.
> Third update, same day: section 7 opened from the conformance-suites consensus run (compact corpus `c0c7867`, runner `d2cf1d8`,
> go-yaml `569e0d67`). The corpus now tags byte mutants with their directive properties, and the runner leaves a composer's
> refusal of a parse-only case unscored, so the 385 untagged diffs of the first run are down to 46.
> Later the same day: 7.1 to 7.4 fixed and merged; 7.5 partly done (DEL in quoted scalars, merged),
> 505 and 607 set aside as corpus questions.
> 2026-11-25: 505 turned out to be ours and is fixed (`607d1411`, not merged); 7.8 settled in the corpus (conformance-suites
> `f108fca`, not merged); 607 waits on Fred's reread of the spec on tabs.
> Later on 2026-11-25: Fred read 607 as ours, against the libfyaml and v3 consensus. Fixed and merged: go-yaml `fix/single-cases`
> rebased on master's perf commits (505 is now `4588651e`, 607 `925f98fd`); conformance-suites master at `ad5cf6c` (7.8 + 607 tag).
> The report's settled-rules item (was 7.9) moved to conformance-suites `.claude/plans/4-consensus-runner.md`, action 6.
> 2026-11-25: section 8 (render, encode and FromJSON allocations) done and merged, `FromJSON` on core's lexer; items 1.7
> and 12 closed, 8.5 superseded; option B of the JSON packaging parked as stream 23. Master 160 commits ahead of origin at `776917bc`.

# Stream 22 -- closed items

### 1. Red or blind


1. ✅ **Defects 207, 209 and 210** ([stream 2](../2-correctness.md)) fixed 2026-11-24 (`002acbaa`, `275d75b5`, `4b1593e9`), merged to
   master `4b1593e9` and archived; 208 ✅ fixed by `fcf6beab`. 209 also emptied the generated-suite ledger and dropped the corpus readings'
   collection-key hold-out; 210 changed two seeds of the render golden, each losing a blank line the old render invented.
   - 207: `codec.Marshal(map[any]any{nil: 1})` panics.
   - ✅ 208: a verbatim tag on an empty key dropped the mapping. Fixed by `fcf6beab`, archived 2026-11-24.
   - 209: two bare `:` lines in a row are refused.
   - 210: a comment above a blank line adds a leading break on the first render.
2. ✅ (`14f24d50`, conformance-suites v0.0.3, corpus copy rewritten; merged) 🏁 **The two failing yamlcorpus tests**, `TestTheCorpusCopyIsTheEmbeddedOne` and `TestTheCorpusDrawsEveryComplaint`.
   - Cause: `internal/testintegration` pins conformance-suites `v0.0.2` (`336d300`), which predates `5f8349b` and its larger corpus.
   - Fix: tag a conformance-suites release, bump the pin, re-baseline. ([stream 16](16-conformance-split.md), open item 5)
   - The same release should fix its README, which still reads "No corpus is released yet".
3. ✅ (`140eb7d3`: 82 templates, 28 unreached, ceiling 28) 🏁 **`TestTheParserVocabularyGapIsMeasured` misses `parser/group/`**: `messageTemplates` uses a non-recursive `os.ReadDir`,
   so 9 `NewSyntax` literals go uncounted, among them `undefined anchor name` and `undefined alias name`. The 25 unreached is low.
   ([stream 8](8-parser-diagnostics.md))
4. ✅ (`ae1a593d` adds a `ledgers` job to `go-test.yml`; it was red on master, re-baselined in `71a1b1e4` with every entry at 0 and
   each commit's move recorded) 🛠️ **`stateLedger` runs in no CI job**: `internal/ledgers/scanner/state_test.go` needs `-tags yamlprobe`, and
   `.github/workflows/go-test.yml` passes no tags. Add a job. ([stream 15](15-second-round.md) appendix D)
   ❌ 2026-11-25: red again on master `e9e562bb`. Only the `Tested` counts moved, every `Failed` is 0. Followed in
   [stream 24](24-ledgers.md), action 2.
   ✅ 2026-11-26: `4ad604b3` re-baselines it for `925f98fd` and `b026af07`, the two bisected moves; `14f24d50` again for the
   v0.0.3 corpus. Merged 2026-11-26.
5. ✅ (`a12c2b8b`, `TestRenderAllocatesInProportionToTheSource`, ceiling 8x, reads 1.7x) 🏁 **No test guards the renderer bound** fixed in `afcd8843`. A depth-1280 document renders in 6.1 ms and allocates 1.7x its
   size; pin an allocation ceiling. ([stream 12](../12-ast-transform.md))
6. ✅ (`73c927b2`) 😇 `parser/group/tape.go` has no SPDX header. ([stream 3](3-performance.md))
7. ✅ ⚡ **Re-measure every benchmark** (Fred, 2026-11-24, on archiving stream 3) to check that the November row of fixes did not
   regress. Baseline: `b4b7bd2d`, the last commit that published figures (decode timings and peak memory per workload on the doc
   site). Run, interleaved against the baseline in a separate worktree:
   - `BenchmarkWorkloads` (the v3 yardstick), `BenchmarkParseBytes` and `BenchmarkParseBytesWithComments`, `BenchmarkToJSON`;
   - the decoder's peak-memory figures behind `docs/doc-site/about/performance.md` and the README table;
   - the `internal/analysis` module.
   Update the README, `about/performance.md` and `reference/parser-performance-log.md` with the new figures, or file a defect
   per regression. Judge a converter by peak heap, not allocations.
   - ✅ (superseded by the re-runs below) Measured 2026-11-24, `b4b7bd2d` against master `4b1593e9`, interleaved. Allocation counts identical everywhere; bytes per
     decode +0.01-0.04% (`SequenceNode.Commas`); a full parse of flow-heavy input +1.6% (citm) to +4.1% (canada_geometry) in bytes;
     peak memory unchanged. Time: the walk paths read slower (decode golang_source +8.9%, `ToJSON` azure +6.6%, citm +5.5%).
   - ✅ **The walk slowdown is code layout, not code.** Bisected to `2428e445`, which adds `emptyTaggedKeyName` -- never executed on
     golang_source, which holds no tag. It moves the hot scanner and parser functions by 0x260 bytes, 32 off their 64-byte
     alignment. `f18e4974` with an unused padding function that lands the hot code the same way measured +5.6% and +4.3%; a
     larger one measured no change. Built with `-pgo` from one profile, all five builds sit within 3% and none differs
     significantly. No defect filed.
   - ✅ 2026-11-25: every table re-run at `35bebf87` with a retaken profile and published (`2d7434b5`, `feeea6c2` on
     master, the README in `776917bc`), with a 2-thread table beside the 16-thread one.
   - ✅ Re-measured with PGO on master (`b630a5b4`, `4f661274`, pushed): `internal/benchmarks` gains `BenchmarkToJSON`,
     `BenchmarkFromJSON` and `BenchmarkEncode` against v3 and goccy; `internal/benchmarks/README.md` records all five paths and
     the peaks; the README and `about/performance.md` take their figures from the same run, built with `-pgo=default.pgo`.
     Found on the way: `FromJSON` is slower than v3's `json.Unmarshal` + `Marshal` on four of five workloads (up to 1.67x on
     golang_source) at a quarter of the bytes, and `Marshal` makes 2.5 to 4.3x v3's allocations.


- ✅ 🏁 `internal/analysis` `TestTypedDecodePeakStaysNearTheResult` flaky without a tag (1.2x, then 2.1x against 2.0x) and
  failing under `-tags yamlprobe`. Merged 2026-12-03 (`88ed523c`): the capped rows read `peakLiveMedian` (a run can read
  high, since a collection counts what is allocated during its mark as live); the test decodes once before measuring the
  value (0.57 MiB fresh, 0.49 later, 0.53 after the warm-up); it skips under `yamlprobe`, which keeps released arena
  chunks aside. Ten runs read 1.2x to 1.3x. ⭐⭐

- ✅ 😇 Two `unconvert` findings in `internal/analysis` (`bytespan_test.go:30`, `density_test.go:34`): merged 2026-12-03
  (`6b941a6e`). Every workspace module lints clean. ⭐

### 2. Fred's calls


1. ✅ Push master. Done: master is even with origin at `321689b0` (2026-11-27).

### 3. Small code items, by package


- **ast**
  - ✅ `ast.Visitor`'s comment at `ast/walk.go:10` still promises `Visit(nil)`. ([stream 1](1-library-api.md)) Fixed in
    `1fb6e512` (merged 2026-11-27) (2026-11-27): `Walk` makes no call after the children, and the comment says so.
  - ✅ `MapRange` and `ArrayRange` return pointers (`ast/mapping.go:180`, `ast/sequence.go:235`). ([stream 3](3-performance.md))
    Done 2026-11-27 (`31ebde4a`, merged 2026-11-27, Fred's design): `MapNode` is `MapRange` (`iter.Seq2`), `Entries`
    (`iter.Seq[*MappingValueNode]`) and `Len`; `SequenceNode` has `ArrayRange` and `Len`; `MapNodeIter`, `ArrayNodeIter`,
    `ArrayNode` and `TagNode.ArrayRange` removed. The codec and `ast`'s lookups range over a slice (`astutils.EntriesOf`,
    `ast.entriesOf`): through the interface an iterator body escapes, +14-22% allocations on the tree decode. Tree decode
    after: allocations and bytes equal, time -4% golang_source, -3% canada_geometry, the rest flat (interleaved, n=8).
  - ✅ `ErrMove`'s message does not name `ast.Clone` as the fix (`ast/verbatim.go:2256`, `:431`). ([stream 15](15-second-round.md) 4a.6)
    Done 2026-11-27 (`98b48e14`, merged 2026-11-27): the message ends "put an ast.Clone of it there instead", the
    godoc lists the cases and what a clone costs, and `TestVerbatimFileRefusesWhatItCannotWrite` checks the message.
  - ✅ `VerbatimFile` on a node from a second parse: `WithSource` checks nothing. ([stream 12](../12-ast-transform.md))
    Done 2026-11-27 as stream 2 defect 220 (`113edea1`, merged 2026-11-27): a token past the end of the source
    returns `ErrNotInSource` instead of panicking. Fred's ruling: bounds only, no document identity (it would not
    survive `io.Reader` input); a foreign node inside the source stays silently dropped, pinned.
  - ✅ (stream 2 defect 221, `868826bb`, merged 2026-11-27; a line comment in a flow collection stays refused)
    `ast.Clone` of a node that carries a line comment fails a verbatim render: `[1, 2] # far` cloned into
    `a: 1\nb: 2\n` returns `# far was added to a node this rendering does not reach`. Without the comment the clone
    renders. On master before 220. The `ErrMove` message and `WithSource` both name `Clone` as the remedy.
  - ✅ `"? []: x\n"` gives `MappingValueNode.Start` = `[`. ([stream 12](../12-ast-transform.md)) Fixed 2026-11-27
    (`87040d3d`, merged): every explicit entry with no ':' held its key content's first token
    (`? a` held `a`); it now holds the '?', as `Start` documents. The parse itself was right: `? []: x` is the key
    `{[]: x}` with an empty value, which the decoder refuses as a Go map key. Walk digest re-baselined (seven
    documents); verbatim renders unchanged.
  - ✅ 🎨 (2026-11-27, merged: `288078ea` keeps a stated indentation width, `652f0990` adds
    `DocumentNode.FootComment`; Fred: the trailing slot goes on the document, since only root nodes are affected. Every
    root node but a block mapping or sequence was affected: `x` over `# note` rendered `x # note`) **A block scalar's
    trailing comment moves on render.** Since `db2a94b2` a comment indented less than a block scalar's
    content ends the scalar (`l-trail-comments`), and the renderer then places it elsewhere: `|2-` over `#c` comes back as
    `|3- #c` (on the header line), `!foo >3` over ` #` as `#` over `!foo >3` (above the node), and `|2-` over `  a` over `#c`
    as `|3- #c` over `   a`. The comment count holds, so `TestRenderingKeepsTheCommentsItWasGiven` passes, and the value is
    unchanged. Decide whether a trailing comment should stay below the scalar, as written.
  - ✅ 🎨 (2026-11-27, merged: `4d3186dc` leaves the comment lines under a tag on the empty node to
    the next entry or the document, `d3e678da` gives an empty `!!null` the implicit null token, so nothing is written for
    it; unparked by Fred) Parked by Fred 2026-11-24. **An empty tagged value followed by a comment line renders as "null".** `? 'n'` over
    `: !!null # c2` over `  # c3` over `? 't'` comes back with `  null` written below the `# c3`, whatever the comment line's
    indentation. The value is unchanged; found while checking 7.4, on master before it.
  - ✅ **An empty node under `!!int`, `!!float`, `!!bool` or `!!timestamp` takes no default: reject it.** Parked by Fred
    2026-11-27 for a consensus check; checked 2026-12-03 in conformance-suites, against the consensus image (go-yaml
    v0.0.1) and the YAML 1.2.2 text. Unparked: the fix is go-yaml's. Filed as [defect 231](../2-correctness.md), merged to
    master 2026-12-03 (`1453e815`). The fix also rejects a written null under the four tags (`!!int null`,
    `!!int ~`), which `Resolve` read on the same path; under `WithLaxTags` the empty node reads `""`, as a key too.
    - **Today.** `parser/node.go`'s `newTagDefaultScalarValueNode` writes a synthetic `0` for `!!int` and `!!float`,
      `false` for `!!bool`, and `""` for `!!str`, `!!binary` and `!!timestamp`; `codec/decode.go`'s `taggedValue` reads `res.Empty` through
      `tagZero` (`0`, `0.0`, `false`), and the `!!timestamp` cast gives `time.Time{}`. The renderer writes the default
      back: `k: !!int` comes out as `k: !!int 0`.
    - **Consensus**, 52 documents (block value, sequence entry, flow mapping, root, explicit key), six sources.
      libfyaml, yaml.v3 and HsYAML reject an empty `!!int`, `!!float` and `!!bool` in every context; YAMLStar rejects
      `!!int` and gives `0` and `false` for the other two; go-yaml alone gives `0`, `0` and `false` everywhere.
      `!!timestamp`: libfyaml null, yaml.v3 error, HsYAML `""`, go-yaml `0001-01-01T00:00:00Z`, which no other
      parser gives. Every source answers `k: !!int` exactly as `k: !!int ''`.
    - **Spec.** §7.2: an empty node is a plain scalar with empty content (Example 7.2: `foo : !!str°` is `""`). The
      empty-to-null rule is a row of §10.3.2's table for `?`-tagged plain scalars only; an explicit tag is never
      resolved (§10.1.2, §10.2.2), so nothing supplies `0` or `false`. §3.3.3: content that does not satisfy the tag
      makes the node invalid, "only a partial representation may be composed", and §3.3 requires a complete one to
      construct a native value. `""` matches neither `!!int`'s canonical form nor any resolution regex. The spec
      does not say "must reject"; it rules out constructing a value.
    - **Fix.** An empty `!!int`, `!!float`, `!!bool` or `!!timestamp` returns an error, the same as `!!int ''`
      (category C, value mismatch, in `reference/tag-resolution-model.md`), from the decoder and `ToJSON`. Drop the
      synthetic `0` and `false` from `newTagDefaultScalarValueNode` so the renderer writes `k: !!int` as it was read. Row E1 of
      the reference ("the tag's default value") is superseded: update it with the fix. Defect pins for each tag in a
      block value, a flow mapping and an explicit key (`? !!int` today gives the key `"0"`).
    - **Unchanged, already the consensus**: `!!str`, `!` and a local tag give `""`; `!!null` gives null; `!!binary`
      gives `""` (libfyaml, yaml.v3, HsYAML agree).
    - 🔍 **Fred's call, not part of the fix**: an empty node under `!!map`, `!!seq`, `!!set` or `!!omap`. §7.2 makes
      the node a scalar, so the spec reads as a kind mismatch (invalid), but no parser rejects it: libfyaml and
      go-yaml give null, yaml.v3 and HsYAML `""`, YAMLStar does not know the tags. go-yaml's null stays until then.
    - Data: [`reference/empty-tag-consensus/`](../reference/empty-tag-consensus/): `table.md` (every answer), `docs.py`
      (the documents), `ans-<source>.jsonl` (raw answers from `consensus drive`), `table.py`.
  - ⛔ **Fred's call**: an empty node under `!!map`, `!!seq`, `!!set` or `!!omap`. §7.2 makes the node a scalar, so
    the spec reads as a kind mismatch (invalid), but no parser rejects it: libfyaml and go-yaml give null, yaml.v3 and
    HsYAML `""`, YAMLStar does not know the tags. Ruled by Fred 2026-12-03: keep the null; pinned by `codec_test.TestACollectionTagOnTheEmptyNodeIsNull` (`cf9df767`, merged to master 2026-12-03). Left over from defect 231 (merged
    2026-12-03, archived). Data: [`reference/empty-tag-consensus/`](../reference/empty-tag-consensus/).
- **codec**
  - ✅ The `Unmarshaler` godoc does not say whether `data` aliases the document. ([stream 3](3-performance.md))
    `beafcdb8`, merged: data is rendered from the node, a new slice per call, never the source; the
    godoc lists how it differs (layout, aliases, comments only under `CommentToMap`, the 1.1 prefix).
  - ✅ `FromJSON` allocates about 128 bytes per input byte. ([stream 1](1-library-api.md)) Now about 3.5: 12.5 MiB on
    golang_source, after section 8.
  - ✅ Struct-tag leftovers: the `json` layer now follows `encoding/json/v2` for `,string`, `omitempty` and key case;
    tag names stay unvalidated by Fred's call; godoc fixed. Master `b29dc757`. ([stream 9](9-json-tag-mode.md))
  - ✅ ⚡ `Unmarshal`, `ToJSON` and `ToJSONTokens` build a new `parser.Parser` on every call. Reuse one from a pool
    (added 2026-12-03, from the conformance-suites consensus driver).
    - **Merged** to master 2026-12-04 (`c490be65` to `8ffd5ecf`). **Done** on `perf/pool-parsers` (`c490be65`, 2026-12-03): `codec/parserpool.go`, `takeParser` and `putParser`.
      Put back only when the call returns no error, and only for a source up to 64 KiB (`maxPooledSource`): the
      cap is on the source, so the parser needs no retained-size accessor. `NewDecoder` streams and the tree path
      keep `parser.New`.
    - **Found**: the error hazard is real. With the put-back forced on error, a returned error's token read `"z49"`
      from a later call where it read `"notanint"`, and its column moved from 10 to 11.
      `TestAPooledParserLeavesWhatACallReturnedAlone` catches it.
    - **Measured**, interleaved n=10: `BenchmarkSmallDocument` (`a: 1\nb: [x, y]\n`) -26% to -40% time, -48% to
      -59% allocations, -52% to -93% bytes. `BenchmarkWorkloads` goopenapi with PGO: time not significant, bytes
      +0.02 to +0.03%, allocations unchanged. `TestJSONTokensAllocateNothingPerValue` now measures its baseline walk
      through the pool.
    - **transform and yamlpath** done on the same branch (2026-12-03): the pool moved to `internal/parserpool`
      (`cad714b5`; `Put` resets the parser, so a pooled one keeps no `WithTokens` closure of the caller's);
      `transform.Walk` (`8ea92ace`) -31% time, -55% allocations, -85% bytes on the two-line document;
      `Path.ReadNode` (`f7c58da5`) -38% time, -53% allocations, -95% bytes.
    - **Found** in yamlpath: `cloneWithPaths` shared the match's path steps with the parser's slabs. With the pool,
      an answer for `$.b` came back with `$.b.other49`, a later call's path. Copying every path with
      `PathNode.Literal` made golang_source `$.tree` 2.2x slower, so the copy runs only when
      `parserpool.Keeps(src)`; the large `BenchmarkReadNode` arms are flat. Pin
      `TestAReadNodeAnswerKeepsItsPathsAfterLaterReads`.
    - **`Decoder.ResetWithReader(r, opts...)`** (`8ffd5ecf`, Fred's design 2026-12-03: no plain `Reset()`, options
      replaced): keeps the walk parser and the string arena's free tail, drops the parser after an error or a panic,
      and cancels the stream's runtime cleanup. Two small documents per stream: -28% time, -39% allocations against
      `NewDecoder`. The arena cannot be truncated: its strings are the values already returned.
    - **Today**: `newWalkState` (`codec/walkstream.go:99`) and `JSONTokens.Tokens` (`codec/jsontoken.go:218`) call
      `parser.New`. `toJSON` goes through `Tokens`. `Parser.Reset` and `ResetWithOptions` (`parser/api.go:109`,
      `:118`) keep the token arena, the node arena, the reader and the path slabs, but `codec` gives a caller no way
      to use them.
    - **Measured** 2026-11-28 in conformance-suites, on `a: 1\nb: [x, y]\n`: `parser.ParseBytes` 15.5 µs and 36 KB, of
      which 16 KB is the first `pathSlab`; one parser reset between streams 6.2 µs and 361 B. `codec.Unmarshal` 20 µs
      and 34 KB, yaml.v3 8 µs and 8.5 KB. The consensus driver `goyaml-json` keeps its own parser for the verdict,
      which took the 28,279-case corpus from 0.78 s to about 0.5 s; its `ToJSON` and `Unmarshal` calls still pay for
      a new parser each, and the whole driver went only from 5.0 s to 4.6 s.
    - **Fix**: a `sync.Pool` of `*parser.Parser` in `codec`. Take one, `ResetWithOptions(opts...)` with the call's
      full option list, use it, and put it back when the call returns.
    - **Which paths may pool**: only those that hand nothing of the parser's memory to the caller.
      - The walk (`unmarshalWalking`) recycles its nodes after their `Leave`, and the decoded strings are copied into
        the decoder's `codecutils.Arena`. It may pool.
      - `ToJSON` copies every token into its output. It may pool.
      - `ToJSONTokens`: a `JSONToken.Value` is a slice of `src` or a string of its own (`string(c.buf)` in
        `internal/scanner/context.go:510`), never parser memory. Put the parser back after `Walk` returns, so a
        range that breaks early returns it too.
      - The tree path (`Decoder.parse`, `parser.ParseBytes`) must not pool: a `NodeUnmarshaler` or an `ast.Node`
        field may keep the nodes (`heldNodeTypes`, `codec/walkstruct.go:1621`). So `Unmarshal` pools on the walk
        only, and builds a new parser when it falls back with `errNeedsTheTree`.
      - `NewDecoder` streams (`newWalkStream`) hold the parser for the decoder's life, through `iter.Pull`. Leave
        them out, or add a `Decoder.Reset` later.
    - **Care**:
      - Never put back a parser after a panic: `goyaml-json` builds a new one after a recovered panic for the same
        reason.
      - A parser that read a large document keeps its arenas. Drop it instead of putting it back past a size cap,
        which needs the parser to expose its retained size. Without a cap, one 100 MB parse keeps its arenas in the
        pool until two GCs clear it.
      - Measure with `BenchmarkWorkloads` and the small-document case above before and after; the gain is for many
        small documents, and large ones should not move.
    - **Also**: `transform/walk.go:103` and `internal/yamlpath/walk.go:23` call `parser.New` per call too: pooled,
      see above. The other half of Fred's 2026-11-28 note, arenas that start small and grow,
      stays a separate question.
- **parser**
  - ✅ `parseFlowSequence` appends unsized (`parser/flow.go:557` at `a545f783`). ([stream 3](3-performance.md))
    Lab 2026-11-28 on `lab/flow-seq-sizing`: `470177e3` adds workload `citm_catalog_flow` (citm in flow style; the other
    six hold no flow collection with entries), `cbe0b9d0` gathers flow entries on the descent stacks (`MappingRun`,
    `fillSequence`), as block collections do. Tree parse (`parser.ParseBytes`), PGO, pinned, interleaved n=10:
    allocations -34% to -71% on flow input (citm_catalog_flow 42.9k -> 12.6k, the JSON forms likewise), block YAML
    unchanged; bytes -1.3% to -3.1%; time not significant on any flow input (citm_catalog_flow -2.4%, p=0.14). Retained
    tree -0.02 to -0.11 MiB (under 1.1%). Walk path untouched (allocations equal). Merged 2026-11-28 (Fred): it
    removes code, so the box-slab rule (complexity for no time) does not apply.
  - ✅ `parser.Walk` records node paths by default; every in-tree caller passes `WithOmitNodePaths`. ([stream 3](3-performance.md))
    Fred 2026-11-28: flip it. `aa1cbe52`, merged 2026-11-28: `Walk` records no path unless `WithNodePaths` (new);
    `Parse` unchanged; `WithOmitNodePaths` wins. Paths held 3.5 MiB on golang_source against 0.5 MiB for the walk.
    Opted in: `expressions.Path.ReadNode` (`internal/yamlpath/walk.go`, which copies paths onto its clone) and
    `transform.WithNodePaths` (it turned paths on by leaving out `WithOmitNodePaths`). `JSONTokens.Path` (the
    yaml-lexer's use) reads no node path. Open: `ReadNode` still pays a step per key of the whole stream.
  - ✅ Nothing ties a refused document to its message: `parserComplaints` is checked as a set. ([stream 6](6-parser-promotion.md))
    Fred 2026-11-28: option (a), counts in the existing record, no per-document ledger (a record of today's answers
    guards against change, not wrongness: defect 222's 10 mutants carried the wrong message all along). `b90f0a0b`, merged
    2026-11-28: `parserComplaints` maps each signature to its document count (80, 9,416 of 28,279
    refused); a failure lists gone/added/moved. Undoing the 222 fix fails it with +10 / -10.
  - ✅ Diagnostics triage, deletion and rewording, groups A to C (master `fd6a49c2`). ([stream 8](8-parser-diagnostics.md))
- **scanner and token**
  - ✅ `DetectLineBreakCharacter` returns `"\r\n"` for a text with no line break; `SpaceType` has no constructor.
    ([stream 10](10-quality-rounds.md))
    Merged 2026-11-28: `07d73f21` returns `"\n"` for no break (no output was wrong; `ast/render.go`'s
    `lineBreakOf` workaround removed); `fbe9ecf2` removes `SpaceType` and `CharacterTypeWhiteSpace` (Fred 2026-11-28:
    remove, no deprecation; nothing wrote the type; later `Type` values renumber).


### 4. Quality round leftovers ([stream 10](10-quality-rounds.md), archived 2026-11-25)
Re-checked against master `e9e562bb` when stream 10 was archived. The ledger items moved to [stream 24](24-ledgers.md).

- ✅ `parser` redundant-work leftovers (2026-11-27, `f7fd1ce3` (merged 2026-11-27)):
  - ✅ `parseTagValue` switches on `tag` once; each collection case asks `collectionTagEndsItsEntry`.
  - ✅ `parseUnresolvedTagValue` takes the scalar `taggedScalar` found, so `anchoredScalar` runs once.
  - ✅ `parseScalarTagValue` reads a collection with `parseToken`, skipping the three checks `parseTaggedOtherKind` repeated.
  - ⛔ `parseMapKey` and `explicitKeyValue` both test `MappingKeyType`: one field compare per explicit key; dropping it
    needs a bool out of `parseMapKey` or a type assertion on the key. Left as is.
- ✅ `YAML_TIMINGS` is gone (2026-11-25, 4 commits, merged 2026-11-26). No guard reads the clock:
  - `8aeadd7f`: `TestParseScalesLinearlyInWidth` covers flow mappings and sequences. It fails at 12.6x with the per-','
    copy of `27496d07` put back, which the block-only version let through.
  - `c83bf6fb`: `TestNestingCostStaysLinear` counts allocation per level (0.93x to 1.08x, ceiling 2) and runs every time.
    Behind the gate it had been failing on the 10,000-level cap (`f19abc81`) before measuring anything.
  - `b2cee853`: the `ledgers` CI job runs `-tags yamlprobe ./...`, so `TestWindowShiftStaysLinear` (the grouper's
    work counter, `50a2da5d`) and the other probe tests run in CI. `TestStateLedger` is green since `55387ed8`, which compares the defect count only ([stream 24](24-ledgers.md)).
  - `6e880f74`: the four `internal/analysis` timing tests become `BenchmarkFlatMapWidth` (ns/key, scanner, parser,
    yaml.v3).

- ✅ Scanner TODOs: `string.go` `width` as `int32`; `printable.go` `validateStream` could take the caller's `[]byte`.
  Merged 2026-11-28: the `width` TODO went with `e40eaa1b` (2026-11-27); `ebec0991` drops the other, since the
  `unsafe.Slice` view copies nothing and threading `[]byte` through five functions gains no time.
- ✅ The `TestTokenFitsTheRegisterABI` comment is not scrubbed. Merged 2026-11-28: `426df8dd` rewrites it as the
  layout stands (eight registers by field, five facts in `spans`); `ca5d7715` renames the EndLine test that named
  `Origin` and drops the history from both EndLine comments.

- ✅ `swar.DoubleQuoteStopMask` and `SingleQuoteStopMask` are called only from tests, and SWAR is closed (Fred,
  2026-11-25): delete them? Fred 2026-11-28: yes, with `swar.LanesBelow` and `swar.MaskEqual`, also test-only.
  `688578b2`, merged 2026-11-28.

- ✅ `isNotMapKeyType` cannot fire where `keyBefore` calls it (`parser/internal/group/token_group.go`); no test names it.
  Dead guard, or wrong condition? Re-analyzed 2026-11-28: dead. `hasNoKey` returns at once for the eight
  `precedesAbsentKey` types and the `closesFlowCollection` branch returns on every path for ']' and '}', which is the
  whole of `isNotMapKeyType`'s set; a panic in the guard went unhit over root, `yamlprobe` and testintegration (the
  corpus's 3 "where a mapping key is expected" come from `parser/mapping.go`). Both arrived in `08a752f9`. Fred: remove.
  `dc494a45`, merged 2026-11-28.

- ✅ **Reset convention.** `Parser.Reset(opts...)`, `ast.Arena.Reset(n)`, `tokenarena.Reset()` (freed where `Recycle()`
  kept) and `arena.Run` (only `Recycle(poison)`) were off the plain `Reset()` convention. Fred's call: keep the variants
  that take an argument under a longer name and add a plain `Reset()` that starts from the defaults.
  `Parser.ResetWithOptions`, `Arena.ResetWithSize`, `Run.ResetWithPoison`; `TokenArena.Recycle` became `Reset`, the old
  `Reset` became `Discard` (`Release(from, to)` was taken by `Save`'s inverse). `74444267`..`67b6462a`, merged 2026-11-28.

- ✅ **`parser/README.md`.** Fred: the README holds the rationale, code comments stay lean. Written from the passages
  `3d0caa48` and `5cef7a7e` deleted, each checked against HEAD (stale ones dropped), September figures dated; three
  comments lost their failure history. `5dbceca8`, `db4fdde5`, merged 2026-11-28.

- ✅ **Value cases for `blanks.go`, `indent.go`, `tagtext.go`.** Each pins its messages beside the documents it reads:
  `tagtext_test.go` (the empty verbatim tag `!<>` was refused by no test), `indent_test.go`, `blanks_test.go`.
  `cursor.go` gets none: it emits no token, and every case's `Origin` checks it. Writing `indent_test.go` found
  defect 223 (a tab before the spaces of a flow continuation line), fixed in `7d9cfd77`; the hand-derived cases went to
  conformance-suites plan 10. `08dd3acf`, `7d9cfd77`, merged 2026-11-28.

### 5. Test coverage leftovers ([stream 4](4-test-suite-generator.md), [stream 15](15-second-round.md))

- ✅ 🏁 An oracle test at the 1024-character key bound. ([stream 15](15-second-round.md) trajectory 1) Merged
  2026-11-28 (`4e3008b9`). Fred kept the 2026-09-15 ruling (scalar keys unbounded);
  `TestAScalarKeyPast1024CharactersIsRead` pins the departure: the recognizer refuses `k×1025: v`, the library
  reads it, as perlref and libfyaml do (yaml.v3 refuses). The three cases are in conformance-suites plan 10. ⭐⭐

- ✅ 🏁 Declare `yamlbuild.TagTabOpensContent` as `stance.Accepts` in `internal/testintegration/yamlcorpus/stance.go`
  (from 7.5, `generated/607`). Merged 2026-11-28 (`68492631`). The library reads all five `IndentationShapes` with
  their stated value; the four compact cases carrying the tag went from unscored to accept. ⭐

- ✅ 🏁 Fuzz targets: `FuzzParserWalkAgreesWithParseBytes` (`df29defd`) and `FuzzToJSON` (`b4762e48`), merged
  2026-11-28. Decode was already covered by `FuzzUnmarshalToMap`. The walk target holds `(*Parser).Walk` to
  `ParseBytes` (outcome, error text, document count), Enter/Leave balance and `ErrStopWalk`; the ToJSON target holds
  valid JSON, no conversion of a refused document, and JSON converting to itself. 60 s each, no finding. The
  `testdata/fuzz` move was dropped: `fuzzseeds` reads the suite and the corpus at run time. ⭐⭐

- ✅ 🏁 Score every shape family against the `GoYAML` stance; `library_test.go` ran `Patterns()` only. Merged
  2026-11-28 (`0215746f`, `0e16e10a`). Twelve undeclared tags go `Accepts` (`key/not-a-string`, `key/integral-float`,
  `separation/tab`, nine `schema/*`), which scores 34 shapes left unscored. `TestEveryShapeMatchesTheDeclaredStance`
  covers 119 shapes in nine families; `shapeFamilies` feeds three lists, and the typed floor goes 160 -> 184. Found:
  four yamlbuild v0.0.4 shapes use a mapping as a key without `key/not-a-scalar` (three key shapes,
  `reach/an explicit entry in a flow mapping used as a key`); held in `mislabelledShapes`, reported to Fred for
  conformance-suites. ⭐⭐

- ✅ 🏁 A visitor property drawing from `yamlgen` against `parser.Walk`. Merged 2026-11-28: `b394e159`
  `TestTheWalkHandsOverTheTreeInOrder` matches every handover against the `ParseBytes` tree, skip/keep drawn per node,
  renderings compared with comments; it catches the reverted `handKey` fix in 2 of 3 runs at 10,000 draws. It found
  224 (`828a9eb1`, flow key alone) and 225 (`111dffcd`, comments before Leave); running 225's kept-node test with
  comments found 226 (`a025c2b3`, `SequenceNode.Clone` 2^depth, which crashed the session at 11 GB). Left, in the
  `Visitor` doc: a comment after the ',' that follows a flow collection or a node with properties arrives after
  that node's Leave. ⭐⭐

- ✅ 🏁 A JSON-renderability property. Merged 2026-11-28: `19df39f7` `TestToJSONWritesWhatTheDocumentMeans` compares
  `codec.ToJSON` with `yamlgen.MeaningJSON` by value, MeaningJSON setting the ErrNotJSON boundary; it catches four ToJSON
  mutants (float digits, binary text, bool key name, an infinity written as null). It found 227 (`c64a1de9`, a tag below
  an empty entry refused), 228 (`77fc184d`, tagged -0.0 key), 230 (`7e3749d3`, nested merge through an alias); probing
  228 found 229 (`86a61868`, `!!float 0x10` named by its text). 100,000 draws clean after the fixes. For conformance-suites,
  reported to Fred: `yamlgen.NamedKeys` names a `yamlgen.Inexact` key with `%v`; the property leaves such meanings out. ⭐⭐

### 6. Plan housekeeping


- ✅ Stream 18 archived 2026-11-27 by Fred: 1 TiB cap and code scanning at zero; one known gap (no scan past 2^31).
- ✅ Stream 15 archived 2026-11-26 by Fred; section 5 carries its oracle test at the 1024-character key bound.
- ✅ Streams 7, 11, 13 and 17 archived 2026-11-24 by Fred (their leftovers are listed above).
- ✅ Stream 16 archived 2026-11-24 by Fred; action 1.2 carries its open item 5.
- ✅ Stream 4 archived 2026-11-26 by Fred. Its artifact, generator and grammar items moved to conformance-suites
  `.claude/plans/2-yaml-suite-move.md`; its harness items are section 5 here.
- ✅ (2026-11-27) Stream 1 achievement 4 now notes the move to `internal/scanner`. Stream 15's banner already said its body
  keeps the pre-`af939595` sentinel names. Stream 17's step 6 is back in order (7 to 9 after 5, the missing 6.6 noted);
  its banner already says the quoted SHAs predate the rebase.
- ✅ Streams 3 and 6 archived 2026-11-24 by Fred; the stale `lab.ToJSONWalk` figures stay in the archived stream 3, and action
  1.7 replaces them.
- ✅ 📚 Document the PGO gain: `about/performance.md` and `internal/benchmarks/README.md` on master, with
  `internal/benchmarks/default.pgo`. ([stream 15](15-second-round.md) action 4)

- ✅ 📚 **README figure for struct decodes** ([stream 17](17-typed-decoder.md) 4.3). One paragraph in the root README:
  citm_catalog into its Go types, 81 ms against v3's 64 and goccy's 134, peak 0.68 MiB against 11.31 and 34.95. No new
  benchmark: `BenchmarkTyped` and `TestTypedDecodePeakStaysNearTheResult` had the figures. `69ef33eb`, merged 2026-11-28.

### 7. Consensus diffs (conformance-suites `yaml/consensus`)
Read from `consensus report` on the compact corpus: go-yaml has 18,936 ok, 46 untagged diffs, 519 tagged diffs, 142 unscored
(an alias naming no anchor, in a mutant), 14 accepted wrongly. Columns below: p = perlref, l = libfyaml, y = YAMLStar, v = yaml.v3;
a letter means that source reads the document.

1. ✅ (`33c0319a`, merged to master: go-yaml reads 31 more well-formed cases and refuses none it read before; accepted wrongly
   stays at 14) **A reserved directive whose name starts with an indicator is refused.** `%%YAML 1.2\n---\na\n` gives `a plain scalar cannot
   begin with '%'`; `%'YAML 1.2\r---\r...` gives `found unexpected document separator`. 6.8: `ns-directive-name` is `ns-char+`, and
   a reserved directive is ignored with a warning. 30 cases tagged `directive/reserved` only; 25 read `ply.`, so libfyaml and the
   reference parsers agree and v3 refuses. Another 135 carry `tag/undeclared-handle` as well and are refused for that.
2. ✅ (`db2a94b2`, merged to master: 8 more well-formed cases read, all `p.yy`, none newly refused; the keyed shape
   `k: |3-` over `  # c` is read by v3 too, libfyaml refuses the family) **Block scalar: a comment line indented less than an
   explicit indicator.** `---\n|2-\n#_##l\n` gives `the content of a block
   scalar is indented less than the indicator`. 7 cases, all `p.yy`: the reference parsers and v3 read an empty scalar and a
   comment; libfyaml refuses. Likely a defect -- a comment line is not content.
3. ✅ (`22b02795`, `cf2a97d1`, merged to master: 6 more well-formed cases read, none newly refused, no value changed)
   **Flow pair after an alias, and the key `<<:`.** Two defects, not the `$` the first reading suggested. An alias closed by a
   flow indicator left `isAlias` set, so `[*m,b: c]` read the `:` after `b` as a name character (`[*m, b: c]` was fine); the
   flow scans now call `endsProperty`. `cursor.isMergeKey` read past a first `:` with no blank after it, so `[<<:: y]` cut a
   merge key; it now asks the first `:` only and reads the key `<<:`. One of the six was a 7.5 case (`value is not allowed in
   this context`).
4. ✅ (`8ccdf177`, merged to master: the 3 cases read, none newly refused, no value changed) **Tab before a comment.**
   `scanTab` took a tab opening a line for indentation unless the line was blank; it now also takes it when the whitespace
   runs to a `#` (`l-comment` is `s-separate-in-line`, a tab included), and counts it in `indentNum` -- the state ledger caught
   the first version, which did not. A tab indenting content, or in front of a block scalar's trailing comment, is refused.
5. ✅ **Six single cases**, one message each. One went with 7.3; of the other five:
   - ✅ (`9508e99d`, `39c54016`, merged to master) **A raw DEL inside a quoted
     scalar** (`generated/1310`, `ply.`). 5.1 has processors "allow all non-C0 characters inside quoted scalars" (`nb-json`);
     `validateStream` refused DEL, C1 but NEL, U+FFFE and U+FFFF everywhere. It now records their offsets, the quote scans claim
     theirs, and one left outside a quoted scalar is refused with the same error. v3 is wrong here too. The encoder and the AST
     render already escape them in double quotes; single quotes keep them raw, which reads back the same (Fred: tolerate raw on
     output, 5.1 makes escaping optional). 1310 now parses and the loader refuses its `!!timestamp`, which the report scores ok;
     no other verdict moved, accepted wrongly stays at 13. A BOM inside quotes (5.2) was already read.
     Found on the way, own commit: `streamPosition` counted only `\n`, so in a CR stream every such refusal sat on line 1
     (`[1:109]` for `[4:46]`); 490 seed refusals moved to the right place.
   - ✅ (`4588651e`, merged) **A tagged block sequence as an explicit key** (`generated/505`). Not
     the tab: go-yaml already reads `-\t|`. `opensZeroIndentedSeq` let a sequence at the `?`'s column be the key only while
     the body was empty, and a tag or anchor in front of it filled the body, so `?` over ` !!seq` over `- a` gave `non-map
     value is specified`. It now steps over the properties (`s-l+block-collection` opens with them). libfyaml and v3 parse
     these and refuse the sequence key at the loader; go-yaml now does the same. 3 well-formed cases read (505, two of
     `generated/2778`), no other verdict moved, accepted wrongly unchanged (14 counting loader refusals, 13 without).
   - ✅ (`925f98fd`, merged; conformance-suites `ad5cf6c`, merged) **`generated/607`,
     a root block scalar whose content opens with a tab** (`>-` over `\t.5`). Fred, after reading the spec: ours, and the
     consensus is wrong. The grammar reads `"\t.5"`: n = -1, content at column 0 (FP8R, DK3J), the tab after an indentation of
     nothing is content. perlref reads it; libfyaml refuses `|` over `\tx` and reads `--- |` over `\tx`; v3 refuses both.
     - go-yaml: `MultiLineState` records the parent's column (`parentColumn`), and a tab past it on the first content line
       settles the content column itself. The same mechanism was wrong under a key: `k: |` over ` \tx` over ` \ty` was
       refused, and over `  y` read `"\tx\ny\n"` for `"\tx\n y\n"`; perlref and libfyaml agree with the new values. Two
       end-of-stream faults on the way: a tab opening the buffer was dropped, and a folded last line opening with a tab folded.
       Only seed 6888 (607 itself) moves. `parser/blocktab_test.go`.
     - Corpus: `indentation/tab-opens-content`, parse stage, no settled rule, so a refusal is a declared stance and shows as
       "diff, tagged". `TextTags` finds it (only for a well-formed root header), tags `generated/607`; 3 shapes + 2 controls.
     - Next: declare the tag `Accepts` in `yamlcorpus/stance.go`. v0.0.4 carries it; moved to section 5 (2026-11-27).
   - ✅ The last single cases (`generated/2481`, `2686`, `2794`: `value is not allowed in this context` and `found
     unexpected document separator` in the 2026-11-24 run) read on master `f2f80028`; earlier fixes covered them.
   - ✅ (`8015b992`, merged) **An aliased float key keeps its digits**
     in `ToJSON`: `*a : x` after `a: &a 1.0e+00` was named `"1.0e+00"` where `1.0e+00: x` is `"1.0"` (`generated/983`,
     `2811`, go-yaml's 2 untagged value diffs). `wrappedKeyName` now uses `astutils.KeyText`, as a bare key and the decoder
     do; the comment had it down as a known defect. libfyaml agrees.
   - Consensus run 2026-11-25 (go-yaml `fix/accepted-wrongly`, corpus `798bfa3`): go-yaml's only untagged verdict diffs are
     the 23 `could not find merge key` (item 7, intended); accepted wrongly 0; untagged value diffs 2, the aliased float keys.
6. ✅ **14 accepted wrongly → 0** (2026-11-25; merged: go-yaml `5929ac4d`..`f2f80028`, conformance-suites `798bfa3`). Consensus run on go-yaml `fix/accepted-wrongly` and
   conformance-suites `fix/grammar-json-key-first`: 0 accepted wrongly, and no well-formed case newly refused by the parser.
   - ✅ 9 were the grammar's (conformance-suites `798bfa3`): `patchFlowYAMLNode` lets `! "a"` be a YAML key, [144] tried the
     YAML key entry first, and its separated value refuses `:b`. `patchFlowMapJSONKeyFirst` tries [148] first, as
     `ns-s-block-map-implicit-key` does. The 9 mutants become well formed; 7 new well-formed mutants are drawn.
     libfyaml and v3 read them, perlref and yamlstar refuse them.
   - ✅ 5 were ours, 4 commits, rebased on master `776917bc`:
     - `5929ac4d` `{,}`: a ',' before the first flow mapping entry.
     - `b026af07` `?\t'c1' : x`, `-\t"a": 1`, `?\t[a] : x`: a tab in front of a quoted or flow key (`Context.ledByATab`).
     - `d7d10d95` `!!str a:` over `b`, `? a` over `:` over `~`: the value check now measures every key.
     - `f2f80028` `- !!int` over `1`: "value is not indented past its '-'".
     16 seeds change message (all grammar-refused); `refusals_test.go` gains two messages. The two yamlcorpus tests of
     action 1.2 still fail, as on master (corpus pin v0.0.2).
8. ✅ (conformance-suites `f108fca`, merged) **Escape past U+10FFFF**: `"\U0B000023"`,
   3 cases, `p.y.`. Not ours: the grammar's `ns-esc-32-bit` takes any 8 hex digits, but 5.7 makes `\U` a Unicode
   character and none lies past U+10FFFF. The corpus now tags it `escape/past-unicode`, settled reject at composing (Fred),
   found in the text by `TextTags` (was `DirectiveTags`); 2 new shapes, 3 mutants tagged. go-yaml picked it up with the
   v0.0.4 bump; a settled reject needs no stance.

9. ✅ **Round trip, found by the consensus report** (conformance-suites `fix/consensus-report`, uncommitted, 2026-11-25).
   goyaml-json now checks `codec.Unmarshal(codec.Marshal(v))` against `v`, for `v` from `codec.NewDecoder` into `any`,
   on every accepted document of the compact corpus at `798bfa3`, go-yaml at `8015b992`: 14,843 same, 780 not.
   1. ✅ **667 could not be read back** (`bdf864c3`, merged): `encodeOrderedMapSeq` wrote a
      flow `!!omap [{...}]` and each entry's value in block style, `!!omap [{a:   x: 1}]`. It encodes the entries with
      a flow copy of the encoder now, as a `flow` struct field does: `!!omap [{a: {x: 1}}]`.
   2. ✅ **110 came back as strings** (`0298799f`, merged): `encodeTree` and `encodeStream` took the root with
      `reflect.ValueOf(v)`, so a `time.Time` handed to `Marshal` missed the interface-slot rule and was written plain.
      The root is v's interface slot now, and gets `!!timestamp`.
   3. ⛔ **Not go-yaml: 2 keys too wide for an int64** (`89156680234109371544:`, `2.0e+717:`). go-yaml decodes them
      as `*big.Int` and `*big.Float` and they round-trip; the runner's `SameValue` looked map keys up by pointer.
      Fixed in conformance-suites (uncommitted): big numbers compare by value, missed keys match by value.
   4. ✅ **1 more could not be read back** (`bd52a0be`, merged): `isNeedQuoted` under flow style quoted `]`, `}` and `,` but
      not `[` or `{`, so the key `<[<` was written plain inside `{...}`. Found once 9.1 sent omap entries through flow.
   5. ✅ **1 `!!binary` differed only in blanks** (Fred, 2026-11-25: `!!binary` strips the blanks base64 tolerates,
      so a difference of spaces and line breaks alone is the same value). `!!binary "Iwc=\r"` decodes as
      `codec.Base64("Iwc= ")` and comes back `Iwc=`. Settled in conformance-suites: `SameValue` compares a type with a
      `Canonical()` method by its canonical text (uncommitted on `fix/consensus-report`).
      - ⛔ Not a bug: a nested `!!binary` decodes into any as `codec.Base64` too, on both decoders (checked in a
        mapping, a sequence, a flow mapping, a block scalar, through an alias and as a key, 2026-11-25). The note
        came from a `%#v` printout, which shows a `Base64` as a plain string.
   - Consensus, compact corpus, go-yaml master `bdf864c3`: round trip 15,435 same, 0 different, 0 unreadable
     (was 14,656, 110, 668).
11. ✅ (`1aed2457`, master, 2026-11-26) **A lone `?` before a flow indicator is read as a plain scalar** (Fred, 2026-11-26: follow the letter). go-yaml
    reads `[?]` as `["?"]`, `{?}` as `{"?": null}`, `[?, a]` and `{a: ?}` likewise. YAML 1.2.2 gives that `?` no reading:
    [126] `ns-plain-first` lets `?` open a plain scalar only before an `ns-plain-safe` character, which excludes flow
    indicators ([129]), and [142] and [150] want a separation after the `?` indicator; 7.3.3 says the same in prose.
    `[? ]`, `[?\n]` and `[:]` stay valid empty pairs, and go-yaml reads them right. conformance-suites drops
    `patchPlainQuestionMark` (uncommitted, 2026-11-26), so the corpus case `shape/reach/a flow pair opened by a
    question mark and a break` (`[?]: b`) turns invalid. The report scores go-yaml right on that one by luck: its
    loader refuses the sequence as a JSON key ("a sequence cannot be a JSON key"). A new reach shape, `shape/reach/an
    explicit key indicator against a closing brace` (`{?}`), shows the defect: go-yaml's one accepted wrongly on the
    compact corpus.
    libfyaml reads it as go-yaml does; perlref and YAMLStar reject it; yaml.v3 rejects `[?]` but also the valid `[? ]`.
    Refuse a `?` followed by `]`, `}` or `,` in flow context, as `-` already is.
    - Done: `scanFlowQuestion`, the twin of `scanFlowDash`, refuses a `?` before `,`, `[`, `]`, `{` or `}` inside a flow
      collection: "'?' is not a scalar, and an explicit key needs a space after it". perlref agrees on 13 shapes, the
      valid `[? ]`, `[?` over `]`, `[:]`, `{? : a}`, `[?x]`, `{a: ?x}` and `[&? x, *?]` included. The corpus refuses one
      more case (the `{?}` reach shape): `withoutCommentsDocuments` 16591 -> 16590, one signature added to
      `parserComplaints`; the walk digest and `stateLedger` do not move.
12. ✅ **A document marker on the first line of a top-level block scalar is read as content** (2026-11-27, found in
    conformance-suites; confirmed, filed as stream 2 defect 219, fixed in `73e941ad`, merged and pushed 2026-11-27). Tested on go-yaml master `1116043887a3`:
    - `"|\n---\n"` reads as `"---\n"`;
    - `">-\n---\n , a\n"` is accepted as `"---\n , a"`;
    - `">\n---\nx\n"` reads as `"--- x\n"`.

    libfyaml and the conformance-suites grammar oracle (`yamlcorpus.Stream`) end the scalar at the marker: an empty
    block scalar, then a second document (fy-tool: `=VAL | -DOC +DOC ---`). YAML 1.2.2 forbids a `---` at column 0
    inside any content (`c-forbidden`). yaml.v3 reads `""` for every input of this shape, even
    `"|\nab\n---\n"`, so it is no witness. With content before the marker (`"|\nab\n---\n"`), go-yaml ends the
    scalar right, so the defect looks like the scanner's check for `c-forbidden` being skipped on the scalar's first
    line, perhaps while it detects the indentation.
    Found by a rapid property (`yamlgen.Mutate`, mutation `a-document-marker-inside`, after 3,596 draws): the mutant
    is rejected by the oracle and accepted by go-yaml. The compact corpus has no case of this shape.
    - Done: confirmed on `bc76a2c4`, `"|\n...\n"` read as `"...\n"` too. `scanMultiLineHeader` stepped over the header's
      line break without the `foundDocumentSeparatorMarker` check `readMultiLineBreak` makes after each content line.
      It now ends the block empty at the marker. Pins: `scanner_test.TestAMarkerEndsABlockScalarOnItsFirstLine` (8
      token cases, `|1`, CRLF and the indented `---` and `---x` content cases among them) and
      `codec_test.TestFixedAMarkerEndsABlockScalarOnItsFirstLine` (values, and the `, a` refusal). Corpus, ledgers and
      `stateLedger` unmoved. A render round trip keeps both documents; `|+` over `---` renders as `|`, the same `""`.


### 8. ⚡ Render and encode allocations (`perf/render-allocs`, merged to master `470992ee` 2026-11-24, pushed)
Profiled 2026-11-24 on golang_source with `-pgo` and `-memprofilerate 1`. `FromJSON` and `Marshal` both build an `ast` tree and
render it; the renderer held about 75% of `FromJSON`'s bytes. Items 1 and 2 change no output: the render golden checks that.

Interleaved benchstat, master `4f661274` against `0ff2701b`, `-pgo=default.pgo`, `taskset -c 6,7`, n=10:

| | allocs | bytes | time |
|---|---|---|---|
| `FromJSON`, five mapping workloads | -22 to -24% | -29 to -34% | -3 to -4% on two, the rest not significant |
| `Marshal`, five mapping workloads | -24 to -35% | -23 to -28% | -13 to -23% |
| canada_geometry (arrays only), both | -0.03% | -0.05 / -11% | not significant |

`470992ee` (56-byte `rendered`) takes a further 4-5% of bytes: `FromJSON` golang_source 62.1 -> 59.3 MiB. `FromJSON` time hardly
moves, so its cost is the parse and the tree build, not the renderer's allocations.

1. ✅ `rendered.string` returns a leaf's text without a `strings.Builder` (`3a90c78d`): -179k allocations on both paths.
2. ✅ `join` copies only the parts that write into a sized slice, and its variadic stays on the stack; `joinAll` takes an owned
   slice (`8320da4e`): `FromJSON` 88 -> 65 MB, `Marshal` 115 -> 91 MB. `470992ee` reorders `rendered`'s fields, 64 -> 56 B.
3. ✅ `encodeMap` copies entries once through `MapRange`, prints each key once, reads a plain string key with `Value.String`,
   presizes `node.Values` (`0ff2701b`): `Marshal` 1.19M -> 925k allocations. Fixes defect 211 on the
   way (map values were not addressable); archived.
4. ✅ Interleaved, pinned benchstat (above). ✅ Superseded (2026-11-27): `40cb9eea` never reached master, and 1.7 re-ran and
   published every table at `35bebf87`. Kept for the record: published figures re-run at `470992ee` (all five paths, count 6, PGO, load
   under 2): `40cb9eea` (was `1a80eb28`, rebased) on `perf/render-allocs` updates the `FromJSON` and `Encode` tables and `about/performance.md`; the root
   README quotes neither. Decode and `ToJSON` allocate the same, so their tables stay at `4b1593e9`. v3's citm Encode moved
   58 -> 85 ms with v3 unchanged, noted in the README. Peaks re-run too: ours within 0.15 MiB of the published ones, v3 and goccy within 0.4 MiB; not republished.
6. ✅ `canEncodeByMarshaler` decides from the type (`marshalerKindOf`, cached in a `sync.Map`) instead of boxing every value
   (`a06549a2`): `Marshal` golang_source 925k -> 835k.
7. ✅ `rendered.shifted` sets the indent on a piece that has none instead of wrapping it (`4b059abb`): canada_geometry
   `Marshal` 126k -> 104k, `FromJSON` 57k -> 43k.
8. ✅ `rendered.pre` carries the space after a key's ':' (`afterSpace`), so `Renderer.value` makes no join (`556ec875`):
   golang_source `FromJSON` 614k -> 525k, `Marshal` 822k -> 734k.
9. ✅ Interleaved benchstat against master `33c0319a`: allocs -11 to -25%, bytes -11 to -18%, time -4 to -8% where significant;
   canada_geometry `Marshal` read +3.8%; after a `NumMethod` shortcut in `marshalerKindOf` it reads +2.7%, p=0.35. Merged to master `556ec875`.
10. ✅ ⚡ Per-scalar allocations on the stream path (rewritten 2026-11-24 after the streamed encode). On master `12dabb62`
    `Marshal` allocates 652k objects on golang_source against v3's 532k; `token.New` 24%, `ast.String` 15%,
    `ast.MappingValue` 13% and `ast.join` 13% of them. The nodes no longer live long (peak 7.6 MiB), so slabs are the
    wrong tool on this path:
    - `Stream.Value` wraps each scalar entry in a `MappingValue` and renders it through `mappingValue`, which joins the
      pieces. A scalar fast path writes key, colon and value directly when neither carries a comment and the value fits
      on one line; it removes the `MappingValue` and most of the `join` shares, for `Marshal` and `FromJSON` alike. The
      stream property guards it. ✅ `58c0ce0d` on `perf/stream-scalars`, merged: `Marshal` -12.5 to -19% time,
      -17 to -29% allocations (golang_source 652k -> 499k, under v3's 532k), `FromJSON` -6.8% on three workloads;
      canada_geometry (no mapping entries, same allocations) +5 to +7.5%, unexplained.
    - ✅ Scratch tokens and nodes on the stream path. Fred 2026-11-24 picked option C, named `Fill` (`Reset` stays
      argument-free): `b73ed3ab` adds `Fill` to the seven scalar nodes, the constructors call it, and the `Stream` doc
      states how long it keeps a node. `4860e8a9` makes the scalar encoders refill a scratch set on the stream path
      (one for values, one per depth for keys): `Marshal` -4 to -12% time, -47 to -70% allocations (golang_source 499k
      -> 166k, v3 532k), canada_geometry back to -9.5%. `956823d0` does the same in `FromJSON`: -4.7 to -9.7% time on
      four workloads, -66 to -90% allocations (golang_source 371k -> 38k, v3's route 790k). All on
      `perf/stream-scalars`, merged to master (checked 2026-11-27).
    - The tree path (`EncodeToNode`, and `Encode` under the options that build a tree) keeps every node; slabs like
      `ast.Arena` stay the option there, not started.
12. ✅ 🧪 `FromJSON` reads its JSON through the YAML parser, about half its time. Fred 2026-11-24: no dedicated reader in
    go-yaml, but a lab on go-openapi/core's JSON lexer. Lab on `lab/fromjson-core` (`e5c28f3e` adds `codec.FromJSONTokens`,
    `210dde21` the module `internal/lab/corejson`, requiring core/json v0.0.3), not merged. JSONTestSuite: the readers
    agreed on 316 of 318 files; the two `y_object_duplicated_key*` files passed the lexer and wrote YAML that does not
    read back. `fe94f54d` makes `FromJSONTokens` reject a key repeated in one object (`ErrDuplicateKey`, one set per
    depth, no measurable cost); now 318 of 318 agree, 105 accepted and 213 rejected by both. Workloads: the lexer route takes 0.42-0.53 of FromJSON's time and 0.27-0.66 of
    v3's route, in 20-30% more allocations (the adapter copies every value). Rematch 2026-11-25 after item 10, lab rebased
    on master `956823d0` (now `7bf65b87`..`a9de98ff`): with scratch nodes the parser route fell to 38k allocations on
    golang_source and the copying adapter stood at 192k; `a9de98ff` uses the lexer's windows into the input and copies
    only decoded values (0 on golang_source, 322 on twitter_status). Lexer route now: 75 ms against 239 ms (parser
    route) and 233 ms (v3's route), 37.8k allocations against 38.0k and 790k. Fred 2026-11-25: ship option A first, the
    root module requiring core/json: merged to master 2026-11-25 (`786f570d`, `84a98da2`, `3ff32394`), with the figures
    retaken at `35bebf87` (`2d7434b5`, `feeea6c2`), pushed. Option B,
    a `go-yaml/json` module over an internal pivot, is parked as [stream 23](../23-json-module.md).

## Achievements, up to 2026-11-27

- Section 1 closed: defects 207 to 210 fixed, both yamlcorpus tests green on conformance-suites v0.0.3, the vocabulary
  gap counts `parser/group/`, `stateLedger` and the probe tests run in CI, the renderer bound pinned, every benchmark
  re-measured with PGO and published.
- Section 7: the consensus diffs fixed or settled. Accepted wrongly 14 -> 0; round trip 780 different or unreadable -> 0
  (4 go-yaml fixes, 2 keys and 1 `!!binary` settled in the conformance-suites comparator); value diffs 23 -> 0, all
  from the harness (7.10); defect 219 from a conformance-suites property.
- Section 8: render, encode and `FromJSON` allocations cut; `Marshal` golang_source 1.19M -> 166k allocations (v3 532k),
  `FromJSON` on core's JSON lexer.
