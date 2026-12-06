> [!NOTE]
> 2026-12-05: stream 25 drafted after v0.0.2: rendering options, KYAML first. Four calls for Fred.
> 2026-12-06: stream 25 archived by Fred, complete.
> 2026-12-06: stream 1 archived by Fred after his review of the `ast` API; its leftovers are fixed or live in streams 19 and 22.
> 2026-12-04: stream 20 archived by Fred, complete; the playground is live on the doc site.
> 2026-11-27: stream 18 closed and archived by Fred: 1 TiB cap merged, code scanning at zero; one known gap (no scan past 2^31).
> 2026-11-26: stream 24 archived by Fred, all done.
> 2026-11-26: stream 4 archived by Fred; its open work moved to conformance-suites stream 2 and stream 22 section 5.
> 2026-11-26: stream 21 archived by Fred; its "try it" links moved to stream 20.
> 2026-11-26: stream 15 archived by Fred; its 1024-key oracle test is in stream 22 section 5.
> 2026-11-25: stream 2 swept, nothing pending left in it. Stream 10 archived by Fred; its ledger work opens stream 24, its other leftovers join stream 22 section 4.
> Last revision: 2026-11-24 -- **sweep of every stream against master `6046ef22`.** Each plan now carries a dated note on
> every item that was open: closed with its commit, moved to `go-openapi/conformance-suites`, or still open with the evidence.
> Four new streams (18 to 21) are drafted from Fred's next list. Re-swept the same day against `a545f783`, after
> `fix/extended-corpus` merged: 208 fixed, nothing else moved. Master is 109 commits ahead of origin, not pushed.
> Previous: 2026-09-18 -- Fred accepted the five AST examples, closing the fourth of stream 15's six areas.

> ✅ **The 1757x renderer amplification is fixed**, since `afcd8843` (2026-09-09). Re-timed 2026-11-24: 1.6 MB nested 1280 deep
> renders in 6.1 ms and allocates 2.8 MB (1.7x its size). No test guards the bound.

> ⚠️ **Two `internal/testintegration/yamlcorpus` tests fail on master**: `TestTheCorpusCopyIsTheEmbeddedOne` and
> `TestTheCorpusDrawsEveryComplaint`. `internal/testintegration` pins conformance-suites `v0.0.2`, tagged at `336d300` before
> `5f8349b` grew the corpus (1,079,021 bytes there against our 1,602,709). Fix: a conformance-suites release, then a re-baseline.

> ⚠️ **Filed 2026-11-24 from the sweep: defects 207 to 210, 208 fixed the same day by `934f32db`** ([stream 2](2-correctness.md)) -- the `codec.Marshal` panic on a
> `nil` key in a `map[any]any`, and the three `TestDefect*` pins that carried no number. Every open item the sweep left is
> collected and ranked in [stream 22](22-open-issues.md).

> 📌 **Next, in Fred's order:** [19](19-reader-input.md)
> `io.Reader` input, [20](archives/20-playground.md) a browser playground, [21](archives/21-yaml-background-docs.md) YAML background and a bestiary.
> Each opens on one call for Fred.

# go-yaml -- the plans

Twenty-six streams (0 to 25), twenty of them (0, 1, 3, 4, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 20, 21, 24 and 25) archived. Each has one plan document, and each of those carries its own progress and its own list of what is known but
not addressed. Durable how-it-works material and measurement records live in [`reference/`](reference/), superseded plans in
[`archives/`](archives/).

| stream | document | where it stands (2026-11-24) |
|---|---|---|
| 0. Fork posture | [`archives/0-fork-posture.md`](archives/0-fork-posture.md) | 📦 archived 2026-11-24 by Fred -- hard fork, upstream issues no longer tracked |
| 1. A low-level YAML library | [`archives/1-library-api.md`](archives/1-library-api.md) | 📦 archived 2026-12-06 by Fred after his review of `ast` (338 entries, large but not compressible much). Visitor comment fixed (`1fb6e512`); `FromJSON` allocation superseded by core's lexer; `io.Reader` is stream 19, #659 stream 22. Parked in stream 22: building a document in code, a chunked block-scalar token |
| 2. 100% correctness | [`2-correctness.md`](2-correctness.md) | ✅ swept 2026-11-25: table and open list empty, figures re-measured (393/393 parser, 371/371 decoder, `ToJSON` 272 agree + 2 settled on purpose); the old status and filing narrative archived; the parked repeat-unwinding question lives in stream 22 (2.6). 218 to 237 filed and fixed 2026-11-27 to 2026-12-05, swept to the archive 2026-12-06: table empty again. Next id 238 |
| 3. Performance, memory, streaming | [`archives/3-performance.md`](archives/3-performance.md) | 📦 archived 2026-11-24 by Fred. Small open items in stream 22; a full benchmark re-measure against `b4b7bd2d` is stream 22 action 1.7 |
| 4. Test suite generator & oracle | [`archives/4-test-suite-generator.md`](archives/4-test-suite-generator.md) | 📦 archived 2026-11-26 by Fred. Its artifact, generator and grammar items moved to conformance-suites `.claude/plans/2-yaml-suite-move.md`; its harness items (fuzz targets, visitor and JSON properties, `fuzzseeds`, `metrics.yaml`) are stream 22 section 5 |
| 5. Ecosystem adoption | [`5-adoption.md`](5-adoption.md) | ⏳ 2026-12-06: core's `yaml-lexer` (core v0.0.5) and codescan (v0.36.8) require go-yaml `v0.0.3`. Next: `swag/yamlutils`, then perhaps go-swagger (and its `x-order` rewriting). runtime is still on yaml/v3. Doc site on master, 16 recipes. Fred's calls open: `json` tags ignored by default, plain `<<` from `Marshal`, `Strict()` an alias |
| 6. Promoting the lab parser | [`archives/6-parser-promotion.md`](archives/6-parser-promotion.md) | 📦 archived 2026-11-24 by Fred, complete |
| 7. Grouper as a state machine | [`archives/7-grouper-state-machine.md`](archives/7-grouper-state-machine.md) | 📦 archived 2026-11-24 by Fred, complete |
| 8. Parser diagnostics | [`archives/8-parser-diagnostics.md`](archives/8-parser-diagnostics.md) | 📦 archived 2026-11-26 by Fred, complete: 70 templates, 9 unreached (ceiling 9, five left unreached by Fred's call), every message reworded and reviewed ([wording appendix](archives/8-parser-diagnostics-wording.md)), nine defects fixed on the way, conformance-suites v0.0.4 (`fd6a49c2`) |
| 9. What a struct tag means | [`archives/9-json-tag-mode.md`](archives/9-json-tag-mode.md) | 📦 archived 2026-11-26 by Fred, complete: the `yaml` layer is go.yaml.in/yaml/v3, the `json` layer encoding/json/v2 (`,string`, `omitempty`, exact key match, `OmitEmpty()` following the tag), master `b29dc757` |
| 10. Quality rounds | [`archives/10-quality-rounds.md`](archives/10-quality-rounds.md) | 📦 archived 2026-11-25 by Fred, mostly done: scanner, `token`, `expressions`, `transform`, `yamlpath`, `ast` rounds, `parser/internal`, the redundant-work pass (a quadratic flow-mapping copy fixed), SWAR closed. Ledgers moved to stream 24; the other leftovers to stream 22 section 4 |
| 11. JSON tokens | [`archives/11-json-tokens.md`](archives/11-json-tokens.md) | 📦 archived 2026-11-24 by Fred, complete; leftovers in stream 22 |
| 12. Rendering a document as it was written | [`12-ast-transform.md`](12-ast-transform.md) | ⏳ built: `VerbatimFile`, `transform`, `colorize`, the flow `,` (`6046ef22`). Open: verbatim as the default for `File.String`. Closed 2026-11-27: a foreign token returns `ErrNotInSource` (defect 220), `? []: x` holds its `?` (`87040d3d`), `transform`'s `labelParts` kept as is |
| 13. Key identity | [`archives/13-key-identity.md`](archives/13-key-identity.md) | 📦 archived 2026-11-24 by Fred, complete; leftovers in stream 22 |
| 14. What one reading costs `ToJSON` | [`archives/14-json-token-cost.md`](archives/14-json-token-cost.md) | 📦 archived 2026-11-24 by Fred -- finished: +9.46% against `25554c9` stands, still 1.57x faster than the yaml/v3 route; every open idea ⛔ |
| 15. The second round | [`archives/15-second-round.md`](archives/15-second-round.md) | 📦 archived 2026-11-26 by Fred, all six areas closed. Its oracle test at the 1024-character key bound moved to stream 22 section 5 |
| 16. The conformance suite moves out | [`archives/16-conformance-split.md`](archives/16-conformance-split.md) | 📦 archived 2026-11-24 by Fred -- goal met; its items belong to conformance-suites, the corpus release is stream 22 action 1.2 |
| 17. The typed walk becomes the decoder | [`archives/17-typed-decoder.md`](archives/17-typed-decoder.md) | 📦 archived 2026-11-24 by Fred, complete; leftovers in stream 22 |
| 18. The 2 GiB cap and CodeQL conversions | [`archives/18-offset-width.md`](archives/18-offset-width.md) | 📦 archived 2026-11-27 by Fred: 1 TiB cap (packed 40/24 bits, 56 B a token), no time cost (PGO-checked), +1.2% B/op on parse, accepted. Code scanning at zero; one alert pair was a real bug, fixed as stream 2 defect 218. Known gap: no scan past 2^31 |
| 19. Reading from an `io.Reader` | [`19-reader-input.md`](19-reader-input.md) | 📝 drafted. Call: bounded memory on one large document, or one document at a time from a long stream (cheaper, first) |
| 20. A playground on the doc site | [`archives/20-playground.md`](archives/20-playground.md) | 📦 archived 2026-12-04 by Fred, complete: ixgo in WASM, Go editing with go-yaml and 23 standard packages; Tokens, AST, JSON and Colorized tabs; 16 recipes and 88 tutorial sections in the menu; "Try it" links on 21 pages; light/dark from the site. Live on Pages |
| 21. YAML background and a bestiary | [`archives/21-yaml-background-docs.md`](archives/21-yaml-background-docs.md) | 📦 archived 2026-11-26 by Fred, complete: tutorial (5 pages), bestiary (42 entries), posture page, yaml-versions on tested Examples. Its "try it" links moved to stream 20 |
| 22. Follow-up of open issues | [`22-open-issues.md`](22-open-issues.md) | 📝 opened 2026-11-24; trimmed 2026-11-28 to what is open, parked (⏸️) or won't do (⛔): Fred's calls, small items, quality and test leftovers, the `Marshal` design's last step. Closed items in [`archives/22-open-issues-closed.md`](archives/22-open-issues-closed.md). Re-checked 2026-12-06: nothing new to archive |
| 23. A json module, with an internal pivot | [`23-json-module.md`](23-json-module.md) | ⛔ parked 2026-11-25 -- option B: move the JSON features to `go-yaml/json` so the root module drops core/json; Fred chose option A first |
| 24. The ledgers | [`archives/24-ledgers.md`](archives/24-ledgers.md) | 📦 archived 2026-11-26 by Fred (master `695efbfb`): 11 ledgers on `Compare` or `CompareNames`, all under `internal/ledgers` but `walkStreamHoldOuts`; only the defect count fails a ledger; 2,192 corpus seeds unskipped in two `codec` tests. The `yamlgen` registers stay as they are |
| 25. Rendering options, KYAML first | [`archives/25-rendering-options.md`](archives/25-rendering-options.md) | 📦 archived 2026-12-06 by Fred, complete: KYAML, `ExpandAliases`/`FoldMerges`/`SortKeys`, `transform.Normalize`, `LayoutBlock`, docs; last fix `46d2f6b2` (a number key past Go range quoted under KYAML) |

## How these documents are meant to work

Each stream document has the same five sections, and information of one kind goes in one of them:

- **Objective** — what the stream is for. Changes rarely, and only with Fred.
- **Trajectory** — the numbered steps, with status icons.
- **Actions** — what is on the plate now, ranked.
- **Open items** — everything known and not addressed: quirks, deferred decisions, things found in
  passing. An item leaves this list by being done, or by becoming a ⛔ with the reason written down.
- **Achievements** — what landed, dated, with a qualitative mark.

What does *not* go in a stream document: long measurement tables, retrospectives, how a tool works
internally, reproduction recipes. Those go to `reference/` and get linked.

## Reference

| document | what it holds |
|---|---|
| [`reference/streaming-puzzle.md`](reference/streaming-puzzle.md) | **where the streaming work got to on 2026-08-27, and the measurements behind it — read this first** |
| [`reference/parser-performance-log.md`](reference/parser-performance-log.md) | every measured pass of the allocation work, the tokenizer redesign, the defect wrap-up |
| [`reference/yaml-corpus-log.md`](reference/yaml-corpus-log.md) | the corpus findings, the libfyaml triage, the parser defects it turned up |
| [`reference/conformance-toolkit.md`](reference/conformance-toolkit.md) | how `yamlgen`, `grammar` and the ledgers work, and their standing cautions |
| [`reference/conformance-lessons.md`](reference/conformance-lessons.md) | what the grammar work taught, including what we got wrong |
| [`reference/decoder-quirks.md`](reference/decoder-quirks.md) | the decoder ledger measured case by case, with reproductions |
| [`reference/upstream-issues.md`](reference/upstream-issues.md) | the 142 upstream issues at the fork point, and which this fork closed |
| [`reference/comment-model.md`](reference/comment-model.md) | the parked AST comment-model design |
| [`reference/json-token-consumer.md`](reference/json-token-consumer.md) | **what `yaml-lexer` needs from a JSON token** — its contract, the goccy workarounds that go, and the three traps in the walk |
| [`reference/tag-resolution-model.md`](reference/tag-resolution-model.md) | **what a tag does when the node does not match it — the measured matrix, the mismatch table, and four calls open for Fred** |

Repository-level documents, outside this directory:

- [`ANALYSIS-go-openapi.md`](../../ANALYSIS-go-openapi.md) — findings A–G against upstream v1.19.2, measured,
  with reproduction steps. Still the evidence base for streams 0 and 3.
- `internal/analysis/` — the benchmark module those measurements are reproduced from.
- `gh-issues-list.json` — the 142 open upstream issues at the fork point.

## Archives

Superseded plans, kept because their reasoning is sometimes still worth reading:
[`go-yaml-fork-roadmap.md`](archives/go-yaml-fork-roadmap.md) (the master plan these streams replace),
[`api-surface.md`](archives/api-surface.md), [`coverage-guided-corpus.md`](archives/coverage-guided-corpus.md),
[`json-grammar-spike.md`](archives/json-grammar-spike.md),
[`merge-grammar-branch.md`](archives/merge-grammar-branch.md).

[`0-fork-posture.md`](archives/0-fork-posture.md), [`3-performance.md`](archives/3-performance.md),
[`6-parser-promotion.md`](archives/6-parser-promotion.md) [`7-grouper-state-machine.md`](archives/7-grouper-state-machine.md),
[`11-json-tokens.md`](archives/11-json-tokens.md), [`13-key-identity.md`](archives/13-key-identity.md), [`14-json-token-cost.md`](archives/14-json-token-cost.md),
[`16-conformance-split.md`](archives/16-conformance-split.md) and [`17-typed-decoder.md`](archives/17-typed-decoder.md) were archived
2026-11-24 as finished streams.

[`correctness-closed.md`](archives/correctness-closed.md) is not a superseded plan but the closed half of
stream 2, split out on 2026-09-10 when the stream document reached 200 KB and emptied into on 2026-09-15
when the last defect closed: 108 closed defects with the commit and pin for each, the three clusters, the
nine trajectory steps, the eight actions, the rulings, the status narrative, the decoder sweep, the settled
list, the achievements, and the stream's revision history.
