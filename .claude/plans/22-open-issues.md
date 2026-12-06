> [!NOTE]
> 2026-12-06: two parked items moved in from stream 1, archived the same day: building a document in code (3, ast)
> and a chunked block-scalar token (3, scanner).
> 2026-12-06: sweep against master `c41a7d8d`. Nothing new to archive: the two 2026-12-03 items below (the codec parser
> pool, `c490be65`; the empty tagged node, defect 231, `1453e815`) were already in the archive. Every open item re-checked
> and still open: `File.String` still calls `defaultRenderer.File`, `-0x1F` is still pinned at `token/schema_test.go:99`,
> `ReadNode` still parses with `parser.WithNodePaths()` (`internal/yamlpath/walk.go:26`), `metrics.yaml` is still hand-kept,
> and `Marshal` step 4 is still open. Stream 2's open table is empty again (218 to 237 archived the same day).
> 2026-12-03: item 3 (codec) added: `codec.Unmarshal`, `ToJSON` and `ToJSONTokens` take their parser from a pool,
> reset with `ResetWithOptions`. Seen on the conformance-suites consensus driver.
> 2026-12-03: item 3 (ast), the default of an empty tagged node, unparked: consensus and spec checked in conformance-suites;
> the fix is to reject an empty `!!int`, `!!float`, `!!bool` and `!!timestamp`.
> Last revision: 2026-11-28 -- closed items archived to [archives/22-open-issues-closed.md](archives/22-open-issues-closed.md),
> with the revision notes up to 2026-11-27. This plan keeps what is open (📝 🔍 ⏳), parked (⏸️) and won't do (⛔, with the
> reason). Item numbers are kept so references from other plans still resolve; a gap is an archived item.
> Two items marked ⛔ were parked by Fred and are now ⏸️ (3, ast). One open item added: `ReadNode`'s path cost (3, parser).

# Stream 22 -- Follow-up of open issues

## Summary

The 2026-11-24 sweep left open items scattered over 15 plan documents, most of them small. This stream lists them in one place,
ranked, so a consolidation round can pick them off without reading every plan. It owns no design: an item that needs one goes back
to its stream or to a new one.

## Context

- Each item points back to the stream that found it; the stream keeps the detail and the evidence. Close an item here and in its
  stream together, and move it to the archive once its fix is on master.
- The defect ledger stays [stream 2](2-correctness.md). Defects are listed here by number only.
- Status marks: 📝 planned, 🔍 needs investigation or a call, ⏳ in progress, ⏸️ parked (by Fred, with the date), ⛔ won't do (with
  the reason). In each section: open first, then parked, then won't do.

## Trajectory

1. ✅ **Red or blind first**: nothing open (archived).
2. 🔍 **Fred's calls**: decisions that block items, collected so they can be taken in one sitting.
3. 📝 **Small code items**: one commit each, grouped by package.
4. 📝 😇 **Quality round leftovers**: the stream 10 list.
5. 📝 🏁 **Test coverage leftovers**: fuzz targets and properties.
6. 📝 📚 **Plan housekeeping**.
7. ✅ **Consensus diffs**: nothing open; three won't-do items kept for the record.
8. ⏳ ⚡ **Render and encode allocations**: the `Marshal` design's last step.

## Actions

### 1. Red or blind

Defects 207 to 210, the yamlcorpus tests, the vocabulary gap, `stateLedger` in CI, the renderer bound, the SPDX
header and the re-measure of every benchmark are in the archive.

### 2. Fred's calls

3. 🔍 Verbatim as the default for `File.String` (it still calls `defaultRenderer.File`). ([stream 12](12-ast-transform.md))
4. 🔍 `-0x1F`: pinned as a string under 1.2 and a hex integer under 1.1 (`token/schema_test.go:99`), never ruled.
   ([stream 3](archives/3-performance.md))
5. 🔍 Defaults from [stream 5](5-adoption.md): `json` tags ignored by default; `Marshal` writes a plain `<<`; `Strict()` is an
   alias; `Indent` and `IndentSequence` are two options.
6. 🔍 The parked repeat-unwinding question: should errors other than a repeat keep partial values in an `any`?
   ([stream 2](2-correctness.md), whose open list is otherwise empty since the 2026-11-25 sweep.) Re-checked on master
   `e9e562bb`: `a: 1` / `b: !!int x` / `c: 3` decodes to `nil` with the `!!int` error, and a repeated key keeps the map.
   `valueBuilder` (`codec/walkvalue.go:903`) and the tree decoder unwind on `ErrDuplicateKey` only. Unwinding on every
   error moved 18 walk-versus-tree cases, some to dubious values (`{[a]: 1, [ a ]: 2}` gave `{nil: "x"}`), so each
   error kind wants its own ruling.
7. 🔍 The directive-only `DocumentNode` (moved here from 7.10): go-yaml's AST holds the directives in front of a document in
   a `DocumentNode` of their own (`*ast.DirectiveNode` body), so `len(file.Docs)` counts `%YAML 1.1\n---\nx` as two
   documents for any consumer. Change it, or document it?
2. ⛔ `jsonTokener.step` runs on every token for `Path` and `Depth` that `ToJSON` never reads. Won't do: stream 14 archived
   2026-11-24 by Fred as finished; action 1.7 catches a regression.

### 3. Small code items, by package

- **parser**
  - 📝 🔍 ⚡ `expressions.Path.ReadNode` records a path step for every key of the stream (found 2026-11-28 with `aa1cbe52`).
    It walks with `WithNodePaths` so `cloneWithPaths` can copy the match's paths, and the descent parses every branch,
    skipped ones included: 3.5 MiB of steps on golang_source. Its godoc says it "holds the node it returns and not the
    document", which overstated it: corrected 2026-11-28 (`b8230dc6`, it holds the text and the path steps up to the
    match). Open: recording paths only inside the kept subtree; measure first.
- **ast**
  - ⏸️ Parked by Fred 2026-11-24: to investigate later whether `ReadNode` should be expected to drop comments. Upstream #659,
    half fixed: `Path.ReadNode` drops comments (`$.b` gives `"d: 1"`), while `FilterFile` on a `WithComments` parse keeps
    them (`"#l: 1\nd: 1"`). Decide first whether dropping them is the intended contract. ([stream 1](archives/1-library-api.md))
    ([stream 12](12-ast-transform.md))
  - ⏸️ Parked by Fred 2026-12-06 (from [stream 1](archives/1-library-api.md), deprioritized since 2026-09-06): whether
    `ast` is a workable API for building a document in code. Upstream seemed to intend one; Fred's reading is that it was
    never practical. Named so that a change to the node types does not close the door by accident.
  - ⛔ `transform/walk.go` reaches into five node types. ([stream 12](12-ast-transform.md)) Closed by Fred 2026-11-27:
    `walker.labelParts` (`transform/walk.go:253`) labels the parts `parser.Walk` never hands over on their own (an
    anchor's and an alias's name, a literal's body, a tagged scalar, a directive's words) by reading them from the
    parent. Making `parser.Walk` hand them over would change what every visitor receives; `labelParts` stays as is.
- **scanner**
  - ⏸️ Parked by Fred 2026-12-06 (from [stream 1](archives/1-library-api.md), recorded 2026-08-27, never proposed): a
    chunked block-scalar token. The 1024-code-point lookahead bounds key detection, not token length, and a block scalar is
    one token: a 580 KB document written as one block scalar scans to 4 tokens, the largest 540,000 bytes. So the
    scanner's horizon is the largest scalar, which a block scalar can make document-sized. Splitting it changes the token
    model; reopen only if a long block scalar shows up as a memory cost.
- **codec**
  - ⛔ No size hints for the maps and slices `codec/walkvalue.go` builds. ([stream 3](archives/3-performance.md)) Cannot
    be done (2026-11-27): `parser.Walk` hands a collection over entry by entry, so its size is unknown at Enter, where
    `valueBuilder` opens the frame (`map[string]any{}` and `[]any{}`, `walkvalue.go:196`, `:202`). Every copy whose size
    is known is sized (`walkvalue.go:514-556`, `693`, `717`).
  - ⛔ `codecutils.Arena.Box` boxes strings only; `token.ParseInteger` returns `any`. ([stream 3](archives/3-performance.md))
    Lab 2026-11-27 on `lab/box-slabs` (`4451074d` integers and floats, `0647358b` sequences): a generic slab behind
    `Arena.Box`, `BoxInteger` (via `token.ParseWholeNumber`, 0-255 left to the runtime), `BoxFloat`, `BoxSeq`.
    `BenchmarkWorkloads` goopenapi, PGO, interleaved n=10: allocations -5% to -69% (golang_source 92.6k -> 28.9k,
    citm 54.4k -> 29.7k, canada 38.0k -> 16.1k), bytes +0.2 to +1.1%, time flat (canada -3.1%, commented_swagger
    +1.4%, the rest not significant). `TestWorkloadPeaks`: go-openapi peaks within 0.1 MiB of master.
    Won't do (Fred 2026-11-28): the slabs were meant to speed up integer-heavy workloads (citm, golang_source), and no
    end-to-end measure moved. The runtime allocations they remove are cheap (go1.27), so they do not pay for about 80
    more lines of `unsafe` boxing. Keep `lab/box-slabs` unmerged, in case a reason to cut allocations turns up (GC
    pressure in a long-running service, say); reopen only on a measure that moves, not on the allocation count.

### 4. Quality round leftovers ([stream 10](archives/10-quality-rounds.md), archived 2026-11-25)

Re-checked against master `e9e562bb` when stream 10 was archived. The ledger items moved to [stream 24](archives/24-ledgers.md).

- ⏸️ Parked by Fred 2026-11-28 (too complex for the gain). **A plain string is scanned up to four times on its way out.**
  Profiled 2026-11-28 on `BenchmarkEncode` and `BenchmarkFromJSON` (goopenapi, PGO, master `fbe9ecf2`):
  - the encoder's `token.IsNeedQuoted` runs `NeedsQuotedSpelling` (pass 1, every byte, for characters no plain scalar
    holds) and then its own loop (pass 2, every rune, for `#`, `\`, `- `, `: `, `:\t`); both run to the end on a value
    that needs no quotes, which is most values;
  - the renderer, `ast.(*StringNode).stringWithoutComment` (`ast/scalar.go`), calls `token.LiteralBlockHeader`, whose
    first line is `NeedsQuotedSpelling` (pass 3), then calls `NeedsQuotedSpelling` itself in the `else if` (pass 4);
  - `NeedsQuotedSpelling` is 5.3% of the profile: 58% of it from `LiteralBlockHeader`, 21% from
    `stringWithoutComment`, 21% from `IsNeedQuoted`; the `reservedEncKeywordTypes[value]` map lookup is 25% of
    `IsNeedQuoted`; all quoting checks together about 11% of the CPU of the two paths.
  - If reopened, one change at a time, measured interleaved and pinned: (1) the renderer asks once, through an internal
    `LiteralBlockHeader` that takes the answer; (2) `IsNeedQuoted` folds its two loops into one, `NeedsQuotedSpelling`
    staying exported; (3) the keyword map becomes a `switch`. Out of scope even then: handing the encoder's verdict to
    the renderer, which couples `codec` to `ast`'s rendering.
- ⛔ The 14 copies of `scanned, err := s.scanX(ctx)` / `if err != nil { return err }` / `if scanned { continue }` in the
  scanner's main switch (`internal/scanner/scanner.go`). Won't do (Fred 2026-11-28): a helper cannot `continue` the
  caller's loop and adds a call per token; one return with a sentinel error puts an error compare on the hot path; a
  table of scan functions makes every token an indirect call and stops the steps inlining (the switch beat a table
  twice). The copies differ too: `}` and `]` fall through to `scanPlainFirst`. The hot loop's layout moves the walk's
  timings by up to 5%, so a fold that saves lines and costs code generation is not worth it.
- ⛔ `parseMapKey` and `explicitKeyValue` both test `MappingKeyType`: one field compare per explicit key; dropping it
  needs a bool out of `parseMapKey` or a type assertion on the key. Left as is.

### 5. Test coverage leftovers ([stream 4](archives/4-test-suite-generator.md), [stream 15](archives/15-second-round.md))

- 📝 🛠️ The conformance harness writes `hack/doc-site/hugo/metrics.yaml`, which is hand-maintained today.
  ([stream 5](5-adoption.md), was [stream 4](archives/4-test-suite-generator.md)'s)
- 📝 ⚡ The `BenchmarkWorkloads` before/after for key identity was never recorded. ([stream 13](archives/13-key-identity.md) step 8)
- ⏸️ ⚡ 🛠️ CI cost of the fuzz targets. `ci-workflows` `fuzz-test.yml` lists every `Fuzz*` with `go test work -list Fuzz`
  and runs one matrix job per target: seven targets since 2026-11-28. On a local run, about 51 s of
  60 s went on the 25,589 `fuzzseeds` seeds before fuzzing began. Fred, 2026-11-28: we may run some targets less
  often if GitHub CI is overloaded; decide after observing a CI run.

### 6. Plan housekeeping

- ⛔ Won't do (Fred, 2026-11-28): the 0.53 vs 0.42 MiB retained-size question ([stream 17](archives/17-typed-decoder.md)).
  After a citm_catalog decode into its structs, the typed walk's result held 0.53 MiB where v3's and our tree's held
  0.42 (September figures). 0.11 MiB on one document, against a peak of 0.68 MiB where v3 takes 11.33; the likely
  cause, slab slack in `codecutils.Arena`, is the known cost of fewer allocations. Not re-measured.
- ⛔ Stream 0's Objective says "Licensing is unchanged: MIT"; the licence is Apache-2.0. Left as is: stream 0 is archived
  (2026-11-24) and its banner records the error.

### 7. Consensus diffs (conformance-suites `yaml/consensus`)

Nothing open. Kept for the record:

7. ⛔ **`could not find merge key`**, 23 cases: the `!!merge` ruling, intended.
9. ⛔ (9.3, inside the archived round-trip item) **Not go-yaml: 2 keys too wide for an int64** (`89156680234109371544:`,
   `2.0e+717:`). go-yaml decodes them as `*big.Int` and `*big.Float` and they round-trip; the runner's `SameValue` looked map
   keys up by pointer. Fixed in conformance-suites.
10. ⛔ **Not go-yaml: out-of-range floats as strings** (2026-11-25). `ToJSON` writes the exact digits in every case.
    goyaml-json counted `len(file.Docs)`, and go-yaml's AST holds the directives in front of a document in a
    `DocumentNode` of their own (`*ast.DirectiveNode` body), so `%YAML 1.1\n---\n4.7e+495` counted as two documents
    and went through `codec.NewDecoder` and `encoding/json`, which writes a `*big.Float` as a string. Fixed in
    conformance-suites: goyaml-json skips directive-only documents and writes a `*big.Float` as a number. go-yaml value
    diffs: 23 → 0. The directive-only `DocumentNode` question moved to 2.7 (2026-11-27).

### 8. ⚡ Render and encode allocations

11. ⏳ 📚 `Marshal` design drafted 2026-11-24, steps 1 and 3 done and merged, step 2 in part, step 4 (slabs on the tree
    path: `EncodeToNode`, and `Encode` under the options that build a tree) open:
    [reference/marshal-design.md](reference/marshal-design.md) -- cached type plans, then a streamed encode through
    `ast.Stream`, then slabs for what is still built.
5. ⛔ Superseded: `FromJSON` builds no tree (it streams), and item 12 replaced its reader with core's lexer.

## Not here

- **Adoption** stays in [stream 5](5-adoption.md): core's yaml-lexer is the first consumer, through `codec.ToJSONTokens`;
  swag, codescan and runtime use yaml/v3, and there is no release.
- **Design work** stays in its stream: the `ast` and `codec` surveys, the comment model, building a document programmatically, the
  chunked block-scalar token (stream 1).
- **Parked** stays parked: stream 15 trajectory 5, the 13 scanner and parser speed items under the PGO ruling (in the
  archived stream 3).
- **Upstream issues** are no longer tracked (Fred, 2026-11-24, stream 0).

## Achievements

Up to 2026-11-27 in [the archive](archives/22-open-issues-closed.md#achievements-up-to-2026-11-27). Since:

- 2026-11-27 to 2026-11-28, section 3 cleared but for three won't-do items and two parked ones: `ast` iterators
  (`iter.Seq`), `ErrMove` and `ErrNotInSource`, clones' comments in a verbatim render, a block scalar's stated indentation,
  `DocumentNode.FootComment`, the `Unmarshaler` godoc, flow collections sized once, `parser.Walk` without node paths by
  default, `parserComplaints` counting documents, and the `token` leftovers (`DetectLineBreakCharacter`, `SpaceType` removed).
  ⭐⭐
- A flow-style workload (`citm_catalog_flow`) and the benchmark README re-measured, with the garbage collector's share
  measured (`GOGC=off` table). ⭐⭐
