> [!CAUTION]
> **Archived 2026-11-24 by Fred.** Stream 16 met its goal: the suites live in `go-openapi/conformance-suites`, released as `v0.0.2`,
> and `internal/testintegration` imports them. Its 12 remaining items belong to that repository. Open item 5 (the corpus copy and the
> release it needs) is [stream 22](../22-open-issues.md) action 1.2. Do not update this document.

> [!NOTE]
> Last revision: 2026-11-24 — **sweep against the code**. The split is done: `yamlgen` lost its go-yaml imports
> (`b30499df`), the module left (`715e9a4f`), and go-yaml consumes conformance-suites v0.0.2 with no `replace` for it
> (`059a6dd1`). Trajectories 1, 2, 3 and 6 are closed; 4, 5 and 7 and the open items now belong to conformance-suites.
> ⚠️ go-yaml's corpus copy is `yamlcorpus/48` and v0.0.2 embeds an older one, so `TestTheCorpusCopyIsTheEmbeddedOne`
> and `TestTheCorpusDrawsEveryComplaint` fail on master.
>
> Previous: opened 2026-09-19, on Fred's five rulings of that day. Master at `f9b7d5f`. Nothing built yet: this
> records the measured coupling, the target shape and what has to be decided before anything moves.

# Stream 16 — the conformance suite moves out

## Objective

Split the conformance machinery out of this repository into `go-openapi/conformance-suites`, one suite per
grammar, released as downloadable artifacts. This repository keeps its own ledgers and consumes a corpus as a
file.

[Stream 4](4-test-suite-generator.md) built the machinery and has always called itself a temporary tenant.
This stream is the tenancy ending.

**Fred's rulings, 2026-09-19.** They settle the shape and are not open for re-argument:

1. **Not splitting yet.** First establish the clear-cut inside `go-yaml`: who owns what, and which way every
   dependency points. The move comes after.
2. **One module there imports `go-yaml`**, for consensus. Every other dependency on `go-yaml` is cut,
   tests included. The one permitted route to a test dependency is an independent `testintegration` module
   in that repository, testing the suite against our parser for the suite's own needs.
3. **This repository's tests consume the corpus as files** -- synced copies of released artifacts, with the
   syncing automated in CI later. Our *integration* module, being separate, may use the richer capabilities:
   property-based generation to drive tests and seed fuzzers, and comparison against consensus when we are
   testing an ambiguous feature or validating a stance.
4. **Compatibility with the official test suite means strictly more properties**, so that a jq filter builds
   the compatible form. The "view" may be no more than a documented filter.
5. **Ledger maintenance is ours.** `conformance-suites` ships no test harness and no ledger utilities. It may
   expose a corpus as a function over embedded assets, as a convenience alternative to downloading the
   gzipped artifact, and never as the mandatory route.

## Context -- what the cut costs, measured 2026-09-19

**Non-test code importing `go-yaml`, across the whole harness:**

| package | lines | imports the library |
|---|---|---|
| `suite` | 927 | no |
| `stance` | 946 | no |
| `grammar` | 4,578 | no |
| `jsonspike` | 2,670 | no |
| `yamlcorpus` | 9,790 | no |
| `yamlgen` | 16,129 | **`value.go` and `reading.go`** |
| `goyaml`, `libfyaml`, `perlref` | 730 | `goyaml` only, as an adapter should |

The two files import three type vocabularies and nothing else: `codec.Base64`, the
`codec.MapSliceSeq`/`MapItem`/`NewMapSliceSeq` trio, and the `token.Key*` constants. One real call in each,
`codec.NewMapSliceSeq`; every other mention is prose in a comment.

**Test code is where the coupling lives:** 29 files carrying about 163 test functions -- 17 in `yamlgen`,
12 in `yamlcorpus`. `yamlgen/fixed_test.go` alone holds 62 retired defect pins. `grammar`'s five coupled
test files import no library package: they read `internal/yamltestsuite`, the vendored copy of the official
suite.

**The artifact, today.** `suite` is already the grammar-independent on-disk form, and says so in its own doc:
gzipped JSONL, a header line then one case per line, `format: 3`, carrying the grammar, a `sha256` digest,
the generator version, the seed, the tier, the case count and the vocabulary. YAML ships 21,843 cases in
1.1 MiB, JSON 46 KB, and both are reachable as a function over a `go:embed` today --
`yamlcorpus.SmokeSuite()` and `jsonspike`'s equivalent at `build.go:222`.

**What the corpus can say**, over the 21,843 YAML cases:

| | |
|---|---|
| refused by the grammar | 6,404 |
| well-formed | 15,439 |
| carrying a stance tag | 5,733 (26.2%) |
| carrying a `meaning` | 2,818, all well-formed |
| carrying several readings | 115 |
| cyclic, so no JSON form | 4 |

**The vocabulary:** 54 YAML tags across `anchor/*`, `tag/*`, `merge/*`, `key/*`, `directive/*`, `schema/*`
and `separation/tab`, plus 4 shared `encoding/*`. JSON has 3.

## Trajectory

1. ✅ **Cut the last two non-test imports** [🏁] -- 2026-11-24 sweep: done in `b30499df` refact(yamlgen): replace
   codec and token types with yamlgen's own (three files by then, `target.go` too)
   > The measurable end state: `internal/testintegration` has no non-test dependency on `go-yaml`.

   `yamlgen`'s expected-reading model gets its own value vocabulary instead of ours. Do not re-home our
   types. The artifact already stores `Meaning` and `Meanings` as plain JSON, and `suite/format.go` states
   the rule: "the wire format stays plain strings, so nothing about consuming an artifact depends on having
   these packages". The generator should express an expected reading in the vocabulary it already writes to
   disk.

2. ✅ **Triage the 29 coupled test files** [🏁] -- 2026-11-24 sweep: done per test function in conformance-suites
   `.claude/plans/2-yaml-suite-move-triage.md` (234 tests: 126 stay, 84 move, 17 calibrate), applied in `059a6dd1`.
   Fred, 2026-11-23: the parser-needing tests went to a leaf module `yaml/calibrate`, not a `testintegration` one

   Three destinations, and the question for each file is what it measures:

   | measures | goes to |
   |---|---|
   | `go-yaml`'s behaviour against the corpus | here, in our slimmed integration module |
   | the generator or the corpus, needing *a* parser to do it | their `testintegration` module |
   | the generator or the corpus, needing no parser | moves with the package |

   Most are the first: `yamlcorpus/library_test.go`, `reading_library_test.go`, `typed_test.go`,
   `schema_test.go` and the whole of `yamlgen/fixed_test.go` score our parser.
   `yamlgen/roundtrip_test.go` and `invariance_test.go` are the second -- `TestEveryEmittedDocumentIsValidYAML`
   needs some parser to read what the emitter wrote.

3. ✅ **The module layout over there** -- scaffolded in this repository, 2026-09-19, `2616920` on
   `conformance/scaffold`

   2026-11-24 sweep: built in conformance-suites, with five modules in a tracked `go.work`: root (`suite`, `stance`,
   `json`, `yaml`), `yaml/yamlgen` (`yamlgen`, `yamlbuild`), `yaml/corpus` (`yamlembed`), `yaml/consensus` and
   `yaml/calibrate`. The engine went to `internal/grammar` (conformance-suites `8b4c63c`). `yaml/calibrate` replaced the planned
   `testintegration` module. The stance instances came home to `internal/testintegration/yamlcorpus/stance.go`.

   **One directory per grammar at the top level** -- Fred, 2026-09-19 -- with the grammar-neutral packages
   beside them. Package names stay grammar-prefixed, so a name in a report says which grammar it belongs to.

   | path | holds | imports `go-yaml` |
   |---|---|---|
   | `suite` | the on-disk format: reader, writer, header, case | never |
   | `stance` | the vocabulary machinery: `Tag`, `Stage`, `Stand`, `Table`, `Rules`, `Shape` | never |
   | `grammar` | the recognizer, compiled from a published grammar | never |
   | `json` | package `jsoncorpus`: RFC 8259, the generator, the corpus | never |
   | `yaml` | packages `yamlcorpus` and `yamlgen`, plus the 1.2 productions | never |
   | `internal/...` | shared code a consumer never calls | never |
   | `consensus` | the `goyaml`, `libfyaml`, `perlref` adapters | **yes**, plus `yaml/v3`, perl, python3 |
   | `testintegration` | the suite tested against a real parser | yes, as a test dependency |

   📌 **Expose data types, not code** -- Fred, 2026-09-19. `suite` and `stance` are public: a consumer reads
   an artifact and declares a table of its own positions. A consumer may also run an oracle over its own
   input, so it needs `Result` and `Coverage`, and it never compiles a grammar -- so the engine goes under
   `internal` and each grammar package re-exports what it hands out, `type Result = grammar.Result`.

   ⚠️ **Two constraints on when and where.** Go decides `internal` by path, so an engine under
   `grammar/internal` would serve `grammar` alone; the shared one belongs at the module's own `internal`.
   And `conformance-suites/internal/...` is unreachable from `go-yaml/internal/testintegration`, where
   `yamlcorpus` and `yamlgen` still call `grammar.NewRecognizer` 29 times. **So the engine moves internal
   only after the YAML side moves in.** Measured 2026-09-19: `json` uses five names from `grammar`
   (`MustCompile`, `Grammar`, `Result`, `Coverage`, `Recognizer`), and the YAML side uses `NewRecognizer`,
   `YAML`, `Stream`, `Recognizer` and `Reach` -- the first three being YAML-specific helpers that move to
   `yaml/` with the productions.

   📌 **The embedded artifact gets a module of its own**, `yaml/corpus` under the YAML directory. A package
   that embeds it makes every consumer of that package pay 1.1 MiB, so the embed cannot sit in `suite` or in
   `yaml` itself. A consumer that downloads the release and reads it with `suite.ReadAll` never imports it.
   The JSON artifact is 46 KB, which forces nothing yet.

   📌 **One module until something forces a split.** The scaffold is a single module,
   `github.com/go-openapi/conformance-suites`, holding `suite` and `stance` -- both standard library only.
   A second module appears when a dependency or an embed forces it: `rapid` for the generators, the 1.1 MiB
   artifact for a corpus accessor, `go-yaml` and perl and python3 for consensus. Creating seven go.mod files
   up front buys nothing and has to be maintained.

   📌 **`go.work` is tracked**, and CI runs `go test work ./...` through
   `go-openapi/ci-workflows/.github/workflows/go-test-monorepo.yml`. A new module is covered as soon as it is
   in the `use` block, and needs no workflow change.

   📌 **The boundary that needs care**: `stance.Table` is the type, `GoYAML` is an instance of it.
   The type stays there. The three instances in `yamlcorpus/stance.go` -- `GoYAML`, `GoYAML11`,
   `GoYAMLParser`, 344 lines with the `Departure` type and its currently empty register -- come home, with
   `yamlgen`'s `Ledger`, `Lax` and `Strict`. `stance.Rules.Contradicted(Table)` stays: it tests a declaration
   against the settled rules, not a parser against anything.

4. ⛔ **Wire the releasing, and document the jq view** -- moved to conformance-suites. 2026-11-24 sweep: releasing
   is wired (there `4f5c01c` ci: release every module of the monorepo; v0.0.2 tagged per module), but the README
   says no corpus is released yet. The jq view is an outline line in `docs/doc-site/getting-started/read-a-corpus.md`;
   Fred ruled on 2026-11-22 that it waits for the YAML corpus.

   The artifact is built and reproducible; nothing releases it. The field mapping to the official layout:

   | official | ours |
   |---|---|
   | `in.yaml` | `src`, through `@base64d` |
   | `error` | `wellFormed: false` |
   | `in.json` | `meaning.json` |
   | -- | `tags`, `features`, `verdictAt`, `meanings`, `opaque`, `origin` |

   ⚠️ **Two official files we do not produce**, so "strictly more" is not true yet: `out.yaml`, the
   round-trip emission, and `test.event`, the event stream. See the open items.

5. ⛔ **The two gaps found while reading** -- moved to conformance-suites. 2026-11-24 sweep: 5.1 still open there,
   only `json/build.go` calls `EncodingShapes`. 5.2 partly done: JSON now ships as a peer suite with four tags
   (there `ec324dc` adds `object/duplicate-name`) and a census against JSONTestSuite (`7c9968d`); number precision,
   control characters, trailing data and empty input have no tag.

   1. `stance.EncodingShapes` builds mark-placement shapes from `stance.Marks` -- a UTF-8 BOM, UTF-16,
      UTF-32, and bytes that are not UTF-8 at all. **`jsonspike/shapes.go:32` calls it; `yamlcorpus` does
      not.** The YAML side only labels an encoding property after the fact, in `yamlcorpus/build.go:295`,
      whose own comment says what Fred predicted: "for a generated one is usually nothing and for a mutant is
      occasionally a broken rune". Wire the YAML corpus to the shape generator that already exists.
   2. JSON's vocabulary is three tags -- `number/out-of-range`, `string/lone-surrogate`,
      `structure/deep-nesting` -- against YAML's 54. If JSON ships as a peer asset rather than a
      demonstration, that is the gap: duplicate members, number precision and big integers, control
      characters in strings, trailing data, empty input.

6. ✅ **The move itself.** By then a `git mv`, a set of `go.mod` files, and one constant changed here.
   2026-11-24 sweep: `715e9a4f` chore(conformance-suites): move the module to its own repository, then
   `059a6dd1` test(testintegration): use the YAML suite from conformance-suites. `internal/testintegration/go.mod`
   requires conformance-suites v0.0.2 with no `replace` for it.

7. ⛔ **The corpus becomes append-only** [🏁] -- Fred, 2026-09-20. Moved to conformance-suites; 2026-11-24 sweep:
   not started there. `yamlbuild/generate.go` still names cases `generated/<ordinal>`, and the corpus was regenerated
   to `yamlcorpus/48` on 2026-11-23 (here `a389413f`)
   > Once a first release ships, a document generated once stays. A change is an addition or a correction to
   > the tags and the metadata, so the corpus is strictly incremental in scope.

   **Why it is worth the work.** Every regeneration reshuffles every seed, so coverage is not monotonic: a
   shape drawn at generator 46 need not be drawn at 47, and defect 146 sat in `yamlgen.Ledger` from
   2026-09-08 until an unrelated draw shifted the byte stream twenty regenerations later. The reshuffle also
   moves every recorded count at once -- merging the conformance branch on 2026-09-20 moved three of them,
   `insertionCensus`, `descentCeiling` and the renderer's golden digest, none of them a regression. Telling a
   regression from a reshuffle then rests on re-measuring by hand, which absorbs anything.

   **The novelty test already exists.** `Build`'s keep decision (`yamlcorpus/build.go:189`) accepts a
   candidate when it enters a coverage bucket nothing entered, when its construct set is a combination
   nothing held, or when it states a meaning -- and drops it once `PerSignature` cases share its signature.
   It accumulates against the current run. **Point it at the released corpus instead and append-only falls
   out**: rebuild `seen`, `seenConstructs` and `kept[signature]` by re-scoring the stored cases, generate
   candidates, append what the rule accepts, drop nothing. Nothing new has to be stored, since coverage,
   construct sets and signatures all recompute from `src` in one pass -- the regenerate-and-diff guard
   already does it in about three seconds.

   **What the axes hold today**, measured 2026-09-20 over the stored corpus:

   | | |
   |---|---|
   | cases | 21,859 |
   | distinct coverage signatures | 5,891 |
   | distinct construct sets | 4,280 |
   | distinct (signature, construct set) pairs | 11,108 |
   | cases sharing a pair with another | 10,751 |
   | of those, stating no meaning at all | **8,217** |
   | of those, stating the *same* meaning | **895** |
   | pairs holding cases with differing meanings | 954 |
   | cases stating a meaning | 2,840 |

   So 9,112 cases -- 42% of the corpus -- are indistinguishable from another case on every axis the corpus
   records, and 8,217 of them carry no meaning at all. Those are the refusals and the mutants, and they are
   where a stronger reducer would pay. ⚠️ Sharing a route and a construct set does not prove two documents
   test one thing: the axes are what the corpus can see, not the truth.

   **What has to change with it.**

   1. **Names stop being draw ordinals.** `generated/1428` renumbers the moment anything is added. A short
      `sha256(src)` prefix is stable and dedups exact bytes for free.
   2. **The regenerate-and-diff guard changes meaning**, and for the better: re-score every stored case
      against the oracle and compare verdicts, then check that generation proposes nothing the rule would
      reject. The cache-versus-oracle check survives; the byte-identity requirement that forces the reshuffle
      does not.
   3. **Corrections get a record.** Tags and meanings may be rewritten in place, so something has to say when
      they moved -- the header's generator string covers the file, a per-case revision covers one.
   4. **The ratchets settle.** The population only grows, so a count that falls is a regression and a count
      that rises is explained by an enumerable list of added cases.

   **The shape Fred settled on, 2026-09-20.** Three parts, and the third is a boundary rather than a build:

   1. **Keep the 20,000 as they are.** The K curve showed that population is the minimum covering the bug
      history, so the generated tier is not re-cut. It stops being rewritten from the seed; a regeneration
      proposes additions and nothing else.
   2. **A separate sampling of the documents no reader agrees on.** A document the three readers split over
      reeks of a quirk, and a quirk is usually worth several bugs -- that is the whole reason to keep it.
      Finding them is expensive, so the tier **cumulates across runs and is reduced before a release**: once
      released, an entry stays like any other.
   3. **The fuzzer finds the bugs.** Beyond those two the corpus does not chase them; it remembers what was
      found. ⛔ **Mutants of a root are not derived and not kept** -- Fred: how to derive them is unclear and
      the value is unproven, so the families idea is dropped rather than parked.

   ⚠️ **Two subtractions before "no consensus" means anything**, measured on a 280-document sample,
   2026-09-20: raw, the three readers split on **56%** of the corpus -- 117 verdict splits and 41 value
   splits against 122 agreements. Of the 117, **46 hold a lone carriage return**, which perlref refuses (case
   1428 came back `+STR -STR` until the breaks became line feeds), and **18 more are perlref alone against
   the other two**. So each reader needs a declared abstention list, the reader-level twin of a stance, and a
   value difference the `representation/*` or `schema/*` vocabulary already names is a position rather than a
   split. What survives both subtractions is the sampling.

   ❓ **Fred is sleeping on one question, 2026-09-20.** (2026-11-24 sweep: no ruling recorded in either repo.)
   Does "keep those" freeze the 20,000 outright -- no
   seed regeneration ever rewriting that tier again, so `TestRegenerate` becomes a proposal rather than a
   rewrite? That is the reading that stops the ratchet churn: three recorded counts moved on 2026-09-20 with
   no regression behind any of them. Start here tomorrow.

   **The fuzzer feeds it**, as maintenance and not automation -- Fred, 2026-09-20. Every minimized failure
   from `go-yaml`'s fuzzers is injected as a new document: the command computes the name, the signature, the
   construct set and the oracle's verdict, and a person writes the tags. `Origin` gains the provenance, so a
   case found by a fuzzer is visible as one and its tags can be reviewed later.

   ⛔ **The reducer is not the problem, and my framing of it was wrong.** "Indistinguishable on the axes the
   corpus records" measures the *oracle's resolution*, not redundancy, and
   [archives/coverage-guided-corpus.md](coverage-guided-corpus.md) settled it on 2026-08-06:
   "minimizing on the oracle's view discards documents differing only in ways the oracle cannot see, which is
   exactly where parser bugs live". K=1 gives 118 JSON documents and loses the colon bug; K=16 gives 1,472
   and keeps it. Defect 146 is the same story in YAML -- `a: >-` and `&a a: >-` take one grammar route, and
   the parser treated them completely differently. `Smoke()` runs `PerSignature: 16`; `Full()` runs 0, no
   pruning at all.

## Actions

> 2026-11-24 sweep: 1 and 2 are done here; 3 to 8 moved to conformance-suites and none is done there.

1. ✅ **Give `yamlgen` its own expected-reading model** (trajectory 1). The gate is an import count of zero.
   Done in `b30499df`: `yamlgen.Base64`, `yamlgen.OrderedMap` and an unexported key class.
2. ✅ **Triage the 29 test files** (trajectory 2), which can start before 1 and is independent of it. Done, see
   trajectory 2.
3. ⛔ **Wire `stance.EncodingShapes` into `yamlcorpus`** (trajectory 5.1). The smallest item on the list and
   the only one that adds coverage rather than moving code. Moved; still open there.
4. ⛔ **Decide `out.yaml` and `test.event`** -- see open items. Blocks the release format, nothing else. Moved;
   still Fred's call.
5. ⛔ **Fill the JSON vocabulary** (trajectory 5.2), if JSON ships as a peer. Moved; partly done there, see 5.2.

6. ⛔ **Make the corpus append-only** (trajectory 7). Moved; not started there.
   The first release is the moment it has to be in place,
   since a released document may never move afterwards. Three steps in order: content-derived names, the keep
   decision accumulating from the release, then the regenerate-and-diff guard re-scoring instead of
   rebuilding.

7. ⛔ **Give each reader an abstention list**, so a refusal a reader's own limitation explains stops counting
   as a disagreement. perlref refuses a lone carriage return and abstains on a byte order mark; the others
   need reading. This gates the consensus sampling and nothing else depends on it. Moved to `yaml/consensus`;
   not started there. Its stream 3 lists four known perlref divergences in prose (Fred, 2026-11-23: consensus wins).

8. ⛔ **Sample the documents no reader agrees on** into a tier of their own, cumulating across runs and
   reduced before each release. Moved; not started. `yamlbuild` has `compact` and `full` tiers, and an
   uncommitted `extended` one.

## Open items

> 2026-11-24 sweep: 1, 2 and 4 moved to conformance-suites; 3 is settled; 5 needs one change here.

1. ⛔ **`out.yaml` and `test.event` -- Fred's call.** Moved; still undecided. conformance-suites' doc-site plan
   records that neither is produced. Producing `out.yaml` needs a canonical emitter, and
   using ours would put the library under test inside the corpus. Producing `test.event` is within reach --
   `perlref` already emits exactly that stream -- at the cost of tying corpus generation to perl, which today
   is a consensus-time dependency only. Without them the jq view fills `in.yaml`, `in.json` and `error` and
   no more.

2. ⛔ **How thin the official view is.** Moved; still open, no corpus release notes exist yet.
   Only 2,818 of the 15,439 well-formed cases carry a `meaning`, so
   12,621 would export as an `in.yaml` with no `in.json`. Legal in the official layout, weaker than a reader
   there expects. Worth stating the counts in the release notes.

3. ✅ **The vendored official suite.** 2026-11-24 sweep: settled as "each vendors it". go-yaml keeps
   `internal/yamltestsuite` (25 test files read it), and conformance-suites vendors its own under
   `internal/yamltestsuite`, credited in its README. `internal/yamltestsuite`, about 400 case directories, is read by ten
   root-module test files here *and* by `grammar`'s calibration tests. After the split both repositories need
   it: either each vendors it from upstream, or we sync it from a suite release as we will sync the corpus.

4. ⛔ **A YAML 1.1 oracle.** Moved; still open. conformance-suites' README lists it under known limitations:
   "Verdicts are YAML 1.2 only: there is no YAML 1.1 grammar."
   `grammar` is compiled from `yaml-spec-1.2.json` and has no 1.1 production set.
   The corpus already scores two *readings* -- `yaml-1.2-core` and `yaml-1.1`, with 115 cases denoting
   differently -- so schema resolution is answered and grammar is not. Settle what a 1.1 mode has to do
   before building a second recognizer: most of what bites a user under 1.1 is resolution, and our own
   `%YAML 1.1` support is a schema switch.

5. 📌 **Fuzz seeds already read by path.** `internal/fuzzseeds/seeds.go:120` reads the artifact through
   `../testintegration/yamlcorpus/testdata/yaml-smoke.jsonl.gz` and returns the suite seeds alone when the
   file is absent, with a comment on why the import cannot go the other way. After the split that constant
   points at the synced copy, and the tolerance for a missing file is already there.
   2026-11-24 sweep: the constant now reads `yaml-compact.jsonl.gz` (`83e3022b`), and Fred kept the copy for
   `internal/fuzzseeds` (option A, 2026-11-23). `TestTheCorpusCopyIsTheEmbeddedOne` (`6c84f4da`) compares it with
   `yamlembed.Bytes()`.
   ⚠️ It fails on master: the copy is 1,602,709 bytes (`yamlcorpus/48`, `a389413f`) and yamlembed v0.0.2 holds
   1,079,021. v0.0.2 predates the generator change behind 48 (there `5f8349b`). `TestTheCorpusDrawsEveryComplaint`
   also fails: three complaints are gone, among them `could not find merge key`, which go-yaml fixed on 2026-11-23.
   A conformance-suites release carrying `yamlcorpus/48`, then a re-baseline here, closes both.

## Achievements

**2026-09-20 -- the artifact renders a wide float as a number.** `0c61baf`: `yamlgen.MeaningJSON` runs
`NamedKeys` and then puts every `*big.Float` in the number position as a `json.Number`, so the corpus stops
publishing `"-9.948e-328"` as text for a document holding a number. 68 meanings change, no document does.
The three comparisons that score our library render their side through the same function, so one function
writes both sides of a disagreement. The same defect in the library itself is 145, fixed on
`fix/encode-big-numbers`.

**2026-09-20 -- the representation family, approved by Fred and built.** `a1505aa`: seven tags at the
construct stage -- `representation/binary`, `/timestamp`, `/ordered-map`, `/integer-wide`,
`/float-out-of-range`, `/float-non-finite` and `json/not-representable` -- with `representationTags` reading
the drawn value, `GoYAML` declaring Accepts on all seven, and the smoke corpus regenerated: 398 tags land,
no document changes. Before this the artifact published our decoder's Go representation as the language's
answer: `!!binary` meant the base64 text because `codec.Base64` is what we build.

⛔ **Two gaps left open, deliberately.** `representation/float-inexact` is defined nowhere, because nothing
draws a mantissa longer than a `float64` keeps -- `bigFloats` draws past the *range* and `Float64Range`
draws what fits, so the tag would ship with no case exhibiting it. It needs a generator axis first. And an
absent `Meaning` still has **two** causes and states one: 92 drawn cases now carry `json/not-representable`,
and **332 drawn cases say nothing** because `yamlgen` declined (`MeansUnclear`) -- multi-document streams
and `%TAG` directives, mostly. That is a property of our generator and not of the document, so it wants a
field on `suite.Case`, not a stance tag.

**2026-09-19 -- one directory per grammar.** `838c20d`: the JSON suite moved to `json/`, keeping the
package name `jsoncorpus`.

**2026-09-19 -- `jsonspike` is promoted to `jsoncorpus`, a supported suite.** Fred: it is no longer a
spike, it offers what the YAML side offers, and JSON's narrow grammar is why it needs fewer options.
`8330a2b`: renamed and moved beside `grammar`, the generator string bumped to `jsoncorpus/1`, the stored
corpus regenerated -- its 1,642 cases byte-identical, only the header's name changed, which is the
regenerate-and-diff guard doing its job. Package doc rewritten in a `doc.go`.

**2026-09-19 -- the recognizer moved.** `3c4ec27`: `grammar` into the module, with the YAML Test Suite
fixtures vendored beside it under `internal/yamltestsuite` (5.3 MB, 1,029 files). `go-yaml` keeps its own
copy, since ten of its root test files read it.

**2026-09-19 -- the module exists and holds its first two packages.** `2616920` on `conformance/scaffold`:
`github.com/go-openapi/conformance-suites` at `conformance-suites/`, with `suite` (the on-disk format) and
`stance` (the vocabulary) moved into it, 43 files re-importing, a README stating the rule, an entry in
`go.work` and a `replace` from `internal/testintegration`. The module path is the destination, so the
carve-out is a rename and a dropped `replace`. Whole workspace green, both modules lint clean.
