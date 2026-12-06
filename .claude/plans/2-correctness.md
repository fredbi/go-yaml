> [!NOTE]
> Last revision: 2026-12-06 -- **sweep**: 218 to 237, all merged to master (last `c41a7d8d`), moved to
> [`archives/correctness-closed.md`](archives/correctness-closed.md), each with its fix commits' titles read from git,
> its pins, and its defect, reproducer and register text whole. The open table is empty; the next id is 238.
>
> Previous: 2026-11-25 -- **sweep** against master `e9e562bb` (Fred: "the reported issues are mostly obsolete"). Every figure re-measured;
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

No row is open. 218 to 237, filed 2026-11-27 to 2026-12-05, were all fixed on master and moved to the archive on
2026-12-06; 207 to 217 went before them. The filing narrative from 138 to 212 moved to the archive with the old status
section.

Count them with

    grep -cE '^\| [0-9]+ \|' 2-correctness.md            # 0
    grep -cE '^\| [0-9]+ \|' archives/correctness-closed.md   # 208

The two tables share no id.

⚠️ **29 numbers below 110 are in neither table**: 1, 2, 8, 9, 10, 11, 13, 14, 19, 20, 22, 25, 28, 36, 40, 41, 42, 58,
59, 65, 66, 67, 75, 82, 84, 87, 88, 89, 92. The tables do not record whether those were withdrawn, folded into a
neighbouring row, or never issued. **Read both tables before taking the next id**, which is 238.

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
