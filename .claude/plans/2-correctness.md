> [!NOTE]
> Last revision: 2026-11-25 -- **sweep** against master `e9e562bb` (Fred: "the reported issues are mostly obsolete"). Every figure re-measured;
> the 2026-09-15 status section and the filing narrative from 138 to 212 moved word for word to
> [`archives/correctness-closed.md`](archives/correctness-closed.md). The open list held two closed items and the parked
> repeat-unwinding question, which stream 22 already follows (action 2.6). Nothing pending is left here.
>
> Previous: 2026-11-24 -- sweep of the open items. Before: 2026-09-15 -- 109 closed and none open; everything closed
> moved to the archive.

# Stream 2 — 100% correctness

> **How to read this.** [Objective](#objective) says what the stream is for and how a quirk of the grammar
> gets settled. **[Where correctness stands](#-where-correctness-stands-2026-11-25)** carries the numbers and the
> defect table, which is empty. [What is still open](#what-is-still-open) is empty too: the one pending question is
> in [stream 22](22-open-issues.md). Everything closed is in [`archives/correctness-closed.md`](archives/correctness-closed.md).

## Objective

`go-yaml` is a **strict YAML 1.2 parser**, with an option to tolerate YAML 1.1 syntax.

What "correct" commits us to:

- **Pass 100% of the official YAML Test Suite.** ✅ Re-measured 2026-11-25: 393 of 393 through the parser, 371 of
  371 scoreable through the decoder, and through `ToJSON` and `ToJSONTokens` 272 of 274 agree with the fixture and the
  other 2 are answered on purpose. Those two, `construct-binary` and `spec-example-2-26-ordered-mappings`, are
  **settled** (Fred, 2026-11-25): a tag the fixture ignores, `!!binary` or `!!omap`. See
  [Settled](archives/correctness-closed.md#settled-recorded-so-nobody-fixes-them). Not a gap: do not re-open.
- **Pass 100% of our own generated suite.** ✅ No `TestDefect*` pin is left in `internal/testintegration/yamlgen`: the
  three of 2026-11-24 were filed as 208 to 210 and fixed. The generator now lives in conformance-suites. ⚠️ Two corpus
  pins fail on master, `TestTheCorpusCopyIsTheEmbeddedOne` and `TestTheCorpusDrawsEveryComplaint`: the testdata copy is
  `yamlcorpus/48` and conformance-suites v0.0.2 embeds `yamlcorpus/47`. They wait on a conformance-suites release,
  [stream 22](22-open-issues.md) action 1.2.
- **No number conversion at the parsing level.** The parser takes no side on how a number should be
  represented. That is the caller's decision, or the decoder's.
- **String escaping rules are applied.** A consumer may read strings as UTF-8 without further work.
- **An option to restrict to JSON-representable YAML only.** ✅ `parser.WithJSONCompatible` (Trajectory 8). Its driver
  is [stream 5](5-adoption.md): JSON-representable YAML is the OpenAPI use case.

### How a quirk of the grammar gets settled

Parts of the specification are not formal: expressed as prose, or left optional and implementation-defined.
We reason by consensus, and the yardsticks are ranked:

| implementation | weight |
|---|---|
| **libfyaml** (C) | primary yardstick |
| **the reference parser** shipped with the YAML Test Suite | primary yardstick |
| `go.yaml.in/yaml/v3` | good for a basic comparison |
| PyYAML | **surface checks only** — tolerant and lenient, and it settles nothing |

The two primaries may disagree with each other on a quirk. When they do, the disagreement is the finding:
record it and decide deliberately rather than picking whichever is convenient.

> 📌 **Ask each yardstick at its own layer** (Fred, 2026-09-10). The reference parser says whether the
> bytes are a document and resolves nothing; libfyaml and `yaml.v3` build a value. So **compare the parser
> against the reference parser**, and the decoder or `ToJSON` against the value-building ones. Measured
> apart they stop disagreeing: `? ? a` / `  : 1` / `: 2` is accepted by the reference parser and refused
> by libfyaml, and both are right — the syntax is legal and no value model holds it. What looks like a
> split between primaries is usually a question asked at the wrong layer.

> 📌 **The decoder and `ToJSON` each answer within their own target** (Fred, 2026-09-11). `ToJSON` writes
> what JSON can say and the decoder builds what Go's types can hold, so a difference that follows from the
> target is expected and is not filed as a defect. It cuts both ways. `a: 1e1001` reads `+Inf` on the
> decoder, and `ToJSON` writes `{"a":1e1001}`, a JSON number with no bound. `1: a` beside `"1": b` reads as
> two keys on the decoder, `uint64(1)` and `"1"`, and `ToJSON`, naming every key by a string, rejects it
> with *two keys write the JSON member "1"*; so does an `!!omap` holding both. A difference JSON or Go
> could have avoided stays a defect: 85 refuses `k: !!str .inf`, a string JSON can write.
>
> 📌 **`ToJSON` and `ToJSONTokens` must never diverge** (Fred, 2026-09-11). They answer to one target, so a
> difference between them is a defect, and its deeper cause is duplicate logic. The decoder and `ToJSON` may
> diverge; the two converters may not. See 73 and [stream 11](archives/11-json-tokens.md) Action 3.

> Learned the hard way (2026-08-25): an argument was once built on PyYAML agreeing with us about the integer
> resolver. That is not evidence — and when the resolver was finally read against the specification
> (2026-09-04) it turned out to match no schema at all, PyYAML's included.

## Trajectory

All nine steps are closed. They are kept in full in
[`archives/correctness-closed.md`](archives/correctness-closed.md), with the defect numbers each one
carried.

1. ✅ Capture every divergence as a ledger entry before fixing anything
2. ✅ The parser against the YAML Test Suite — 88.3% → 100% of scored cases
3. ✅ Round trip — 90.4% → 100% of accepted documents
4. ✅ The decoder — 88.6% → 100% of scoreable cases
5. ✅ Everything the Test Suite cannot see — the generated suite found these; see [stream 4](archives/4-test-suite-generator.md)
6. ✅ Empty and complex keys — the largest cluster, closed with 6, 23, 46 and 47
7. ✅ The YAML 1.1 tolerance option — `parser.WithYAMLVersion` and a `%YAML` directive per document
8. ✅ The JSON-representable restriction option — `parser.WithJSONCompatible`
9. ✅ The integer resolver — strict 1.2 by default, 1.1 by directive or option

## 📊 Where correctness stands (2026-11-25)

Re-measured on master `e9e562bb` with `go test -count=1 -v ./internal/conformance/`, and the corpus line in
`internal/testintegration`.

| measured against | result |
|---|---|
| YAML Test Suite, through the parser | **393 of 393 scored, 100.0%** (402 total, 9 state no expectation) |
| YAML Test Suite, through the decoder | **371 of 371 scoreable, 100.0%** (31 the harness cannot score) |
| YAML Test Suite, through `ToJSON` | **274 of 274**: 272 agree, 2 answered on purpose (settled), 0 unexplained; 94 invalid documents refused |
| YAML Test Suite, through `ToJSONTokens` | **274 of 274**, the same 272 and the same 2 |
| the suite, read back after rendering | 308 of 308, and 308 of 308 through `ast.Renderer` |
| the generated corpus (`yamlcorpus/47`, embedded) | 6,901 of 21,579 cases refused, 76 distinct complaints |

The two answered on purpose are `construct-binary` (canonical base64 for a `!!binary` block) and
`spec-example-2-26-ordered-mappings` (an ordered object for an `!!omap`). Both are settled, not divergences: the
harnesses log them as "answered on purpose" since `a8bf7788`, and the ledgers still
fail if the answer changes. `trailing-line-of-spaces/01`, a third on 2026-09-15, now agrees. The grammar oracle left with the generator for conformance-suites ([stream 16](archives/16-conformance-split.md)).

⚠️ The scoreable count moves as fixtures leave the set the harness can decide, not as the decoder changes: 370 on
2026-09-15, 371 today. Read the reason constants in `internal/conformance/decode_test.go` before reading a fall as a
regression.

The ledgers themselves, `stateLedger` included (red on master on 2026-11-25), are [stream 24](archives/24-ledgers.md).

| # | layer | defect | reproducer | register |
|---|---|---|---|---|
| 218 | codec | A float decodes into a Go integer with a wrong value and no error. The bound checks in `decodeValue` compare a float64 against `math.MaxInt64` and `math.MaxUint64`, which round up to 2^63 and 2^64, so the edge passes and the conversion wraps on amd64. The signed `float64` case has no lower bound. A fraction is truncated (`1.5` → `1`). Ruling (Fred, 2026-11-27): a fraction into an integer is an error. Found 2026-11-27 by CodeQL alerts #59 and #70. | `v: 9223372036854775808.0` into `int64` → `-9223372036854775808`; `v: 18446744073709551616.0` into `uint64` → `9223372036854775808`; `v: 1.5` into `int64` → `1` | ✅ merged to master 2026-11-27 (`bc76a2c4`), pin `codec_test.TestFixedAFloatIntoAnIntegerIsExactOrRefused`; `1e-3` into an int is now refused too. Out of scope: `reflect.Uintptr` still decodes through `reflect.Value.Convert`, which truncates. |
| 219 | scanner | A `---` or `...` at column 1 on the first line of a root block scalar is read as content. `scanMultiLineHeader` skipped the marker check `readMultiLineBreak` makes after each content line. Found 2026-11-27 by a conformance-suites property (stream 22 item 12). | `"\|\n---\n"` → `"---\n"` in one document; `">-\n---\n , a\n"` accepted; `"\|\n...\n"` → `"...\n"` | ✅ merged to master 2026-11-27 (`73e941ad`), pins `scanner_test.TestAMarkerEndsABlockScalarOnItsFirstLine`, `codec_test.TestFixedAMarkerEndsABlockScalarOnItsFirstLine` |
| 220 | ast | `Renderer.Verbatim` and `VerbatimFile` panic (`index out of range`, in `holdsNodeText`) when a token marked `FromSource` lies past the end of the source `WithSource` gave: a node grafted from a second parse, or the wrong source passed. A token records that a scanner cut it, not from which document. Ruling (Fred, 2026-11-27): bounds only; return an error instead of panicking, and accept that a foreign node whose offsets fall inside the source is dropped silently (no per-token or per-file identity: it would not survive `io.Reader` streaming). Found 2026-11-27 probing stream 22's "a node from a second parse". | `a: 1\nb: 2\n` with `a`'s value replaced by `[1, 2]` from a parse of `x: hello\ny: [1, 2]\n` → panic; the second file rendered with the first file's source → panic; `a: 1\nb: 2\n` rendered with source `a:` → `"a:"`, nil error | ✅ merged to master 2026-11-27 (`113edea1`): `ErrNotInSource` before anything is written; pins `ast_test.TestFixedATokenPastTheSourceIsAnError`, and `TestANodeFromAnotherParseInsideTheSourceIsLost` for the accepted in-range case (the replaced value can be lost too: `b: 2` came back `b: `) |
| 221 | ast | A verbatim render of a tree holding a `Clone` with a comment writes the comment and then fails: `# far was added to a node this rendering does not reach`. `collectEdits` books a clone's comments as added ones for the descent, the depth renderer writes the cloned subtree whole, and the descent never clears them. Inside a flow collection the depth renderer writes a line comment inline, `[a, c # cc, b]`, which ends the line on the rest of the collection: the error is kept there. Found 2026-11-27 while fixing 220. | `[1, 2] # far` cloned as the value of `a` in `a: 1\nb: 2\n`; `# head` over `z: 3 # tail` cloned as an entry; `- c # cc` cloned into `- a\n- b\n` | ✅ merged to master 2026-11-27 (`868826bb`), pin `ast_test.TestFixedACloneKeepsItsCommentsInAVerbatimRender` |
| 222 | parser | A flow mapping under a block key, closed by a `}` at column 0, is rejected with the wrong message at the wrong place: `a flow mapping entry must be followed by ':', ',' or '}'`, pointing at the first ',' on line 2. The document is invalid (YAML 1.2 `flow-in-block` wants every continuation line indented past the block, and the reference parser rejects it), so only the diagnosis is wrong. The flow sequence of the same shape gets the right message, `a flow collection continues on a line that is not indented past the one it started on`, at the `]`. yaml.v3 and goccy/go-yaml accept both shapes. Found 2026-11-28 while writing the flow-style workload. | `a: {\n  b: x,\n  c: z\n}\n` → `[2:7]` on the ','; `a: [\n  x,\n  z\n]\n` → `[4:1]`, right message; `a: {\n  b: x,\n  c: z\n }\n` and `{\n  b: x,\n  c: z\n}\n` are valid and parse | ✅ merged to master 2026-11-28 (`118ebbfa`): `parseFlowMap` stops when the tokens end after a ',', as `parseFlowSequence` does, so `unclosed` returns the scanner's error (`[4:1]`, right message). Also changes `{a: 1,` from the same wrong message at the ',' to `[1:1] a flow mapping is not closed by '}'` (`TestSyntaxError` re-pinned). Pin `parser_test.TestFixedAFlowMappingCutAfterACommaNamesTheReason` |
| 223 | scanner | A tab opening a continuation line of a flow collection inside a block collection is not caught when spaces follow it. `checkFlowIndent` measures the line with `lineIndent`, which skips a tab wherever it stands and counts the spaces after it, so `\t ` reads as indentation 1. `s-flow-line-prefix(n)` is `s-indent(n)`, spaces only, then any white space: the tab ends the indentation. A tab alone (`\tb`) is refused, and a tab after the spaces (` \tb`) is valid and read. Quoted scalars already refuse the shape (`a tab cannot stand for the indentation of a line in a double-quoted scalar`). perlref rejects all four reproducers. Found 2026-11-28 writing value cases for `indent.go`. | `key: [a,\n\t b]\n`, `- [a,\n\t b]\n`, `key: {a: 1,\n\t b: 2}\n`, `key:\n  [a,\n\t   b]\n` all accepted; `[a,\n\tb]\n` at the root is valid (n is 0) | ✅ merged to master 2026-11-28 (`7d9cfd77`): `lineIndent` stops counting at the first tab. Pin `scanner_test.TestAContinuationLineIsIndentedPastItsStart`. Grammar derivation: `s-l+flow-in-block(0)` puts the content at n=1, and `s-flow-line-prefix(1)` needs one space first. libfyaml agrees on all six shapes probed; yaml.v3 accepts all six. |
| 224 | parser | A flow mapping key written without ':' and carrying an anchor or a tag is handed over to a walk without what it encloses. `parseFlowMapBareKey` read the key quietly and handed it over once built: `{&a x}` gave the anchor without the `x`, against the `Cursor.IsKey` doc, and `{!!str &a1 x}` gave the tag whole, so a visitor that records anchors on Enter never saw `&a1`. With a value, `{&a x: 1}`, the walk enters each property. Values agreed on every reader. Found 2026-11-28 by the visitor property (`TestTheWalkHandsOverTheTreeInOrder`). | `{&a x}`, `{!!str &a x}`, `{&a !t x}`, `{!t &a x}` walked against the same key with `: null` | ✅ merged to master 2026-11-28 (`828a9eb1`): the key is read aloud and `markKey` marks its outermost node. Pin `parser_test.TestAFlowKeyAloneIsHandedOverAsAKeyWithAValue` |
| 225 | parser | Under `WithComments` a walked node reaches its Leave without comments the tree gives it: the parse attaches them once the node or its entry is built, after the walk handed it over. A kept mapping lost the comment above it (`# c\na: 1` → `a: 1`), a key the comment closing its ':' line, the null of `a: # c` its comment, the key under `? # c` the comment moved onto it, a flow key `{ "foo" # c` its comment, and a flow scalar its comment after the ','. 682 of 5,000 drawn streams differed. Found 2026-11-28 by the visitor property. | `# c\na: 1` kept at the root; `a: # c\n  b: 1`; `'1:30': # c`; `? # c\n - x`; YAML Test Suite "Leading comment line spaces" | ✅ merged to master 2026-11-28 (`111dffcd`): the parse pends the comment in `walkState` and the walk attaches it before the Leave. Still after the Leave: a comment after the ',' that follows a flow collection or a node with properties (`Visitor` doc). `TestAKeptNodeMatchesTheParsedTree` runs with comments (382,547 kept nodes, 26,006 sources); the property compares with comments |
| 226 | ast | `SequenceNode.Clone` cloned each value twice: `Values[i]` and `Entries[i].Value` hold one node in a sequence parsed `WithComments`, so each nesting level doubled the work, and the copy held two nodes for one value. A block sequence 20 deep took 16,777,216 allocations where 10 deep took 16,378; keeping the root of the 3.8 MB golang_source workload under `WithComments` ran past 11 GB and crashed the session. Present on master before the fix (`717d0e69`). Found 2026-11-28 while running 225's kept-node test with comments. | `ast.Clone` of `-\n  -\n    ...- leaf` 20 deep, parsed `WithComments` | ✅ merged to master 2026-11-28 (`a025c2b3`): the cloned entry holds the cloned value. Pin `ast_test.TestFixedACloneOfANestedSequenceSharesEachEntrysValue` |

Filed 2026-11-27: 218, 219, 220, 221. Filed 2026-11-28: 222, 223, 224, 225, 226. The last filings before it, 207 to 217, were fixed and archived. The filing
narrative from 138 to 212 moved to the archive with the old status section.

Count them with

    grep -cE '^\| [0-9]+ \|' 2-correctness.md            # 9
    grep -cE '^\| [0-9]+ \|' archives/correctness-closed.md   # 188

The two tables share no id.

⚠️ **29 numbers below 110 are in neither table**: 1, 2, 8, 9, 10, 11, 13, 14, 19, 20, 22, 25, 28, 36, 40, 41, 42, 58,
59, 65, 66, 67, 75, 82, 84, 87, 88, 89, 92. The tables do not record whether those were withdrawn, folded into a
neighbouring row, or never issued. **Read both tables before taking the next id**, which is 227.

## What is still open

Nothing here. The 2026-11-25 sweep re-checked the three items this section held:

- The `Value`-departure question: closed 2026-11-24 (`c77bee53`, `TestEveryValueDepartureStillDeparts`).
- `codec.Marshal(map[any]any{nil: 1})` panicking: closed as 207 (`002acbaa`).
- ⏸️ Should an error other than a repeat keep what decoded before it in an `any`? Still parked, and still true on
  master: `a: 1` / `b: !!int x` / `c: 3` decodes to `nil`, while a repeated key keeps the map. `valueBuilder`
  (`codec/walkvalue.go:903`) and the tree decoder unwind on `ErrDuplicateKey` only. Followed in
  [stream 22](22-open-issues.md) action 2.6, Fred's call.

### Moved elsewhere

- ⚡ **What `ToJSON` pays for one reading** is a performance question, not a correctness one. Fred,
  2026-09-15. It has its own plan: [stream 14](archives/14-json-token-cost.md).

## Reference

- [`reference/decoder-quirks.md`](reference/decoder-quirks.md) — the decoder ledger measured case by case,
  with reproductions.
- [`reference/yaml-corpus-log.md`](reference/yaml-corpus-log.md) — the corpus findings and the libfyaml
  triage that overturned most of an earlier one.
- [`reference/upstream-issues.md`](reference/upstream-issues.md) — the 142 upstream issues, measured.
- [`reference/parser-performance-log.md`](reference/parser-performance-log.md) — the defect wrap-up of
  2026-08-25 in full.
