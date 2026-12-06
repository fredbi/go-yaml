> [!NOTE]
> Last revision: 2026-12-06: two consumers switched, on go-yaml `v0.0.3`. core's `json/lexers/yaml-lexer` (core
> `v0.0.5`) and codescan (`v0.36.8`, its root module and both `cmd/genspec` modules) require
> `github.com/go-openapi/go-yaml v0.0.3`. Fred names the next candidates: `swag/yamlutils`, then perhaps go-swagger.
> runtime is not on his list. Not switched (checked 2026-12-06 on each default branch): swag's `yamlutils`, runtime and
> go-swagger all require `go.yaml.in/yaml/v3 v3.0.6`, and go-swagger also requires `gopkg.in/yaml.v2 v2.4.0`.
> Previous: 2026-11-24 (sweep against master `6046ef22`): the doc site is on master with all six phases done, verbatim
> rendering exists, `printer` is gone, and most of the 2026-09-08 page findings are fixed. No consumer has switched: core's
> yaml-lexer port sits unmerged on `feat/yaml-lexer-go-yaml`, swag, runtime and codescan still use `go.yaml.in/yaml/v3`,
> and there is no release.
> Previous: 2026-11-23 (gap-filling pass done on `doc-site`: walk, transform, getting started, conformance). Before: 2026-11-22 (the doc site's discovery pass is done on `doc-site`, five commits, not merged). Before that: 2026-09-08 (the doc site opens on `doc-site` — scaffolding repaired, five sections and
> twenty-six outlined pages; the outlines are an API review and each one carries what it found). Previous:
> 2026-09-06 (yaml-lexer's route named: reuse ToJSON through a token iterator; no release gate — free rein
> on the API)

# Stream 5 — Adoption by the go-openapi ecosystem

## Objective

Four consumers move onto this library, each for a reason it cannot get from what it uses today. Beyond them,
`go-openapi/core` needs full YAML eventually, and the conformance target has a purpose behind it:
**go-openapi's mission is to be the home of well-implemented standards** — JSON, YAML, JSON Schema, URIs,
OpenAPI. That is the compass for [stream 2](2-correctness.md)'s 100% objective, and the reason it is not
negotiable down to "good enough for our documents".

Our own primary use case is narrower: **JSON-representable YAML**, for OpenAPI documents. The two do not
conflict — the narrow case is what we ship against, the broad one is what we are held to.

## Trajectory

1. ✅ **`core/json/lexers/yaml-lexer`** — the driving consumer; switch it off `goccy/go-yaml`. Opened as [stream 11](archives/11-json-tokens.md), 2026-09-08
   - Done (checked 2026-12-06): core `master` (`40cd85a`, release v0.0.5) `json/lexers/yaml-lexer/go.mod` requires
     `github.com/go-openapi/go-yaml v0.0.3`; `goccy/go-yaml` is gone.
2. ✅ **`go-openapi/codescan`** — not in the original four (checked 2026-12-06). codescan `master` (`09d7c92`, release
   v0.36.8) requires `github.com/go-openapi/go-yaml v0.0.3` in its root `go.mod`, `cmd/genspec` and `cmd/genspec-tui`.
3. 📝 **`swag/yamlutils`** — next candidate (Fred, 2026-12-06). Move it off `go.yaml.in/yaml/v3`, and probably retire it.
   Still on `go.yaml.in/yaml/v3 v3.0.6` (2026-12-06), imported by `yamlutils/yaml.go`, `ordered_map.go`, `doc.go` and the
   root `doc.go`. In swag, `loading/yaml.go` and `jsonutils_iface.go` use `yamlutils`, so the switch reaches them too.
4. 🔍 **go-swagger** — a possible candidate (Fred, 2026-12-06: "perhaps"). Its `go.mod` requires `go.yaml.in/yaml/v3
   v3.0.6` and `gopkg.in/yaml.v2 v2.4.0`. Three non-test packages import a YAML library directly:
   `cmd/swagger/commands/generate`, `cmd/swagger/commands/initcmd` and `generator/internal/specs`.
   - 📝 **Its `x-order` rewriting**: replace it with an on-the-fly transformer. `generator/internal/specs/analyzer.go`
     (`PropertiesSpecOrder`) still adds `x-order` to a temporary copy of the spec. The library side exists:
     `transform.Walk`, shown by the recipe `examples/documents/x-order.md`.
5. 📝 **`runtime/yamlpc`** — optional YAML runtime serializers (still open 2026-12-06: runtime's `go.mod` requires
   `go.yaml.in/yaml/v3 v3.0.6` and no runtime `go.mod` names go-yaml; Fred did not list it 2026-12-06)
6. 🔍 **`core/json.Document` for YAML** — full support, including `VerbatimDocument` (a prospect,
   unscheduled; it constrains the token design today; unchanged 2026-11-24)
7. ✅ **A release.** Done: go-yaml is tagged `v0.0.3` on origin (with `v0.0.2` before it), and core and codescan depend
   on it. Until then, the newest version tag was upstream's `v1.19.2`.
8. ✅ **A documentation site.** Opened 2026-09-08 on `doc-site`. (2026-11-24 sweep: merged; 55 commits on master touch
   `docs/doc-site` or `docs/examples`, every outlined page has content, and `docs/examples` holds the 16 recipes.) An adopter reads a site before it reads
   godoc, and writing the pages is the cheapest API review available — see Actions.

## Actions

### 0. The documentation site — on the plate now

Published from `docs/doc-site/` to https://go-openapi.github.io/go-yaml/ by `.github/workflows/update-doc.yml`.
The branch is `doc-site`; the worktree is `.worktrees/doc/doc-site`, reopened 2026-11-22 from `origin/master`.
(2026-11-24 sweep: the work is on master, e.g. `0d623b9a doc(doc-site): add a recipe that edits one value with VerbatimFile`.)

**The rule that governs the site: a page states only what is true of committed code on `master`.** A page may
say a thing is not built — `about/status.md` is the one page that lists what is missing — but no page
describes an unbuilt design. Plans stay here.

| phase | what |
|---|---|
| ✅ 1. Repair base camp | done 2026-09-08 — the scaffolding was testify's and the workflow runtime's |
| ✅ 2. Skeleton | done 2026-09-08 — five sections, twenty-six pages, each with its questions and its symbols |
| ✅ 3. Harvest what is already true | done 2026-09-08 — the synopsis is on the pages, and the sections are `documents/` (20) then `values/` (30), not codec-first |
| ✅ 4. The discovery pass | done 2026-11-22 on `doc-site` — the last five outlines written (`about/performance.md`, `about/fork.md`, `about/status.md`, `getting-started/migrating.md`, `project/README.md`), and the pages written in September checked against master: `parser.ParseFile`, the decode option count, `SkipDuplicateMapKey` and verbatim rendering had drifted |
| ✅ 5. Fill the gaps | done 2026-11-23 on `doc-site` (nine commits from master `2552dad7`, not merged). Found on the way: `parser.md` had `WithYAMLVersion` overriding a `%YAML` line and `parser.New` reusable; `ast.md` still called `Verbatim` provisional; `metrics.yaml` labelled the acceptance count an oracle and carried September corpus figures nothing here can re-run, now dropped; defect 198, a flow sequence's `,` reaching the `WithTransform` hook with no token. Planned: (a) `documents/parser.md` misses `WithJSONSyntax`, `WithTokens`, `Reset` and `DeclaredAnchors`, and its `WithOnComplete` notice still calls streaming unbuilt; (b) a new `documents/walk.md` for `Parser.Walk`, `Visitor`, `Cursor`, `Closing`, `DocumentVisitor`, `ErrKeepNode` and `ErrStopWalk`, which no page mentions; (c) a new `documents/transform.md` for `transform.Walk`, `Piece`, `Role` and `colorize`, which no page mentions either; (d) the two TODOs on `getting-started/_index.md`; (e) `about/conformance.md`, still an outline. Every output copied from a run |
| ✅ 6. Commented recipes | done 2026-11-23, 16 recipes in four topics; opened 2026-11-23 on `doc-site`, on Fred's three rulings: Example functions with `// Output:` so `go test` checks every page; a new `examples/` section; the package examples in `parser` and `transform` stay. Built after runtime's doc site — see *Recipes* below |

### Recipes — phase 6

Modelled on `go-openapi/runtime`'s `usage/examples/`: one page per scenario, walked through a snippet at a time,
each snippet lifted from code that builds. Ours goes one step further, because our outputs are deterministic:
the snippets are `Example` functions, so `go test` checks the output the page shows.

**Mechanism.**

1. ✅ `docs/examples`, a module of its own (`github.com/go-openapi/go-yaml/docs/examples`, `replace => ../..`),
   listed in `go.work` so the monorepo CI tests and lints it. One package per recipe, `example_test.go` in each.
2. ✅ Hugo mounts it as `assets/examples` (`*.go` only).
3. ✅ `layouts/shortcodes/code.html`, runtime's shortcode with two changes: the source link defaults to go-yaml,
   and an `output="ExampleName"` parameter lifts that function's `// Output:` block with the `// ` stripped.
   A region marker cannot close an output block — a comment after `// Output:` becomes part of the expected
   output — so the shortcode finds the block by the function's name.
4. ✅ `examples/_index.md` at weight 40, after the two reference sections it links to, with four topic subsections.

**The recipes**, in five topics. Each names the features it shows:

| topic | recipe | shows |
|---|---|---|
| decoding | a config with `json` tags | `UseJSONTags`, the default that ignores them |
| decoding | reject unknown fields, with the line | `DisallowUnknownField`, `errors.FormatError` |
| decoding | validate on decode | `Validator`, `errors.ErrValidation` |
| decoding | a stream of documents | `NewDecoder`, a broken document failing its own `Decode` |
| decoding | anchors and merge keys | `parser.WithMergeKeys`, `ShareAliases` |
| decoding | keep key order | `UseOrderedMap`, `MapSlice` |
| decoding | a type that decodes itself | `Unmarshaler`, `RegisterCustomUnmarshaler` |
| encoding | the output style | `Indent`, `IndentSequence`, `Flow`, `UseLiteralStyleIfMultiline` |
| encoding | keep comments through a round trip | `CommentToMap`, `WithComment` |
| documents | change one value, keep the file | `expressions.PathString`, `ReplaceWithNode`, `VerbatimFile` |
| documents | report a key's line and column | `Path.FilterNode`, `token.Position` |
| documents | read one subtree of a large file | `Parser.Walk`, `ErrKeepNode`, `ErrStopWalk` |
| documents | add `x-order` to every property | `transform.Walk` — go-swagger's case, consumer 3 above |
| documents | color a document for a terminal | `colorize`, `VerbatimFile` |
| conversion | YAML to JSON and back, JSON read strictly | `ToJSON`, `FromJSON`, `parser.WithJSONSyntax` |
| conversion | JSON tokens as they arrive | `ToJSONTokens`, breaking the range |

**Order.** ✅ The mechanism and two recipes first, by me, to fix the pattern (`009a7640`, `334cb401`, `7a3ba8db`). ✅ The other 14 by three forks, one per topic, reviewed and committed per topic (`1a23d73b`, `2626ffdf`, `327ee276`, `a32e4573`). Their runs corrected two pages (`WithJSONCompatible` on a parse, `MapSlice` as a struct) and turned up six godoc or design points for Fred — see the 2026-11-23 report. Then the rest by subagents, one topic
each, each recipe checked against godoc and its output read back before it lands.


**Why the order.** Phase 3 moves prose that already exists and cannot be wrong. Phase 4 is where the value
is: twenty-two `DecodeOption`s, fifteen `EncodeOption`s and nine marshaler interfaces have to be explained
to a stranger in one page each, and an option that cannot be explained without explaining our internals is
an option in the wrong place. Every outlined page carries an **Open questions for the API** section holding
what its outline already turned up.

The conformance scores live in `hack/doc-site/hugo/metrics.yaml` and reach a page through the Relearn
`siteparam` shortcode, so no page holds a number of its own. The file is hand-maintained; the conformance
harness should emit it: [stream 22](22-open-issues.md) section 5 since 2026-11-26 (it was [stream 4](archives/4-test-suite-generator.md)'s).

Deliberately **not** doing: a generated API reference. pkg.go.dev renders the godoc and stream 1's own test
is reading it. Worth reconsidering for `ast` alone once its 304 entries are surveyed — Fred, 2026-09-08.

### The four consumers

This part of the stream opens once [stream 1](archives/1-library-api.md)'s streaming API and
[stream 3](archives/3-performance.md)'s tokenizer have settled — an adopter that has to be migrated twice is an
adopter lost. What follows is what each consumer needs, recorded now so those two streams are designed
against real requirements rather than guesses.

### 1. `core/json/lexers/yaml-lexer` — the driving consumer

Builds `core/json.Document`, a hierarchical document, from a YAML source. It uses `goccy/go-yaml` today and
switches to this fork, which fits its needs more closely: a token and AST surface with accurate positions,
rather than a `Marshal` facade.

✅ **Ported and measured, 2026-09-08.** `core`'s `feat/yaml-lexer-go-yaml`: `walk.go` and `number.go` gone,
1,054 lines deleted against 211 added, green with `-race` and 2.3M fuzz executions. Against goccy v1.19.2 on
block-style YAML, `-count=5`, every row p=0.008: **sec/op -38.4%, B/op -72.0%, allocs/op -91.7%**. The
minified `citm_catalog` takes goccy 16.0 s and this library 69 ms.

**Indirect consumer:** `codescan` (genspec-tui) goes through `yaml-lexer` for a **fast scan that locates
nodes by JSON pointer**. That is the use case [stream 1](archives/1-library-api.md)'s streaming API has to serve —
scan cheaply, find the positions, do not build the whole tree.

In the progressively revealed design, `yaml-lexer` is the caller that **walks the short-memory stream,
simplifies each token and re-emits it**, and never asks for an `ast.File`. It is the reason the full tree
build becomes a client of the API rather than the parser itself.

✅ **Measured end to end on the Kubernetes OpenAPI specification, 2026-09-08** — `codescan`'s
`perf/yaml-lexer-go-yaml`, `d9eaa37`. `index.BuildYAMLIndex` over the 920 KB spec: **sec/op -22.0%,
B/op -54.9%, allocs/op -66.5%**, all p=0.008, with `BuildJSONIndex` unchanged on every axis as a control.
Indexing the YAML view cost 2.40x what indexing the JSON view cost and now costs 1.08x; in allocated objects
it has gone from 2.08x to 0.70x, so the YAML path now allocates fewer of them than the JSON path.

📝 **Still on `go.yaml.in/yaml/v3` there** (still open 2026-11-24: codescan's `go.mod` requires `go.yaml.in/yaml/v3
v3.0.5`): `scan.RenderYAML` reparses the JSON into a `map[string]any` and
runs that encoder, and `yaml-lexer` never touches it. Fred, 2026-09-08: he wants the dependency gone and it
waits on **our encoder being right first** — the rendering arc in [stream 1](archives/1-library-api.md)'s open items,
where the encoder, the printer and the colorizer are one design question.

It also stops re-implementing the decoder's anchor dance: the parser will own the anchor table and refuse an
alias whose anchor is not yet resolved, so every consumer gets that check for free. See
[stream 1](archives/1-library-api.md).

✅ **And Fred's route to it, 2026-09-06: reuse `codec.ToJSON` rather than re-derive it.** (2026-11-24 sweep: `6e3da551
feat(codec): add ToJSONTokens for JSON tokens out of a YAML walk`; core's port calls it.) `ToJSON` is
already a `parser.Visitor` that writes JSON as the walk reaches each node, holding only the output and the
anchors named so far. Handing over small JSON tokens instead of one buffer -- `ToJSONTokens`, action 4 of
[stream 1](archives/1-library-api.md) -- leaves `yaml-lexer` a token-type conversion and an error report. What it
stops carrying is the second reading of merge keys, aliases, tag resolution and the number spellings, which
is where a projection layer drifts from the library it projects.

The consumer-side conformance ledger lives at `go-openapi/core/json/lexers/yaml-lexer/CONFORMANCE.md`. It has
**not been re-run against this fork** since the parser reached 100% acceptance, so nobody knows what the
projection layer still works around. Still true 2026-11-24: core's `CONFORMANCE.md` was last changed 2026-07-31.

### 2. `swag/yamlutils`

Moves from `go.yaml.in/yaml/v3` to this library. The functionality overlaps enough that the transition may be
little more than aliases and wrappers — and **`yamlutils` may then disappear entirely** in swag v2.

### 3. `go-swagger` — `x-order` extensions

Uses `gopkg.in/yaml.v2` to rewrite YAML nodes and add `x-order` extensions to a specification, so that key
order survives. The approach is full of limitations: **no JSON support, and it does not follow `$ref`s.**

The replacement is an **on-the-fly transformer that a spec loader wraps**, which is a direct requirement on
[stream 1](archives/1-library-api.md)'s streaming API: transform nodes as they arrive, without materializing and
rewriting the document.

### 4. `runtime/yamlpc`

Optional YAML runtime serializers. The smallest of the four and the least demanding of the API.

## Future use cases

- 🔍 **`go-openapi/core` will need full YAML.** It is pursuing other priorities today — JSON, and the OpenAPI
  document model — but not for ever. Unchanged 2026-11-24.
- 🔍 **`VerbatimDocument`.** `core/json.Document` can be decoded and reconstructed **as-is**. The intent is
  that go-yaml's AST lets YAML do the same, which is what future linting, TUI and LSP tooling needs.
  **Decided 2026-08-27: no longer out of scope, and a future prospect rather than scheduled work.**
  See Open items for what it constrains today. 2026-11-24: go-yaml's half exists (`ast.Renderer.Verbatim`); core's
  has not started.

## Open items

- ✅ **Verbatim YAML is no longer out of scope — decided 2026-08-27.** (2026-11-24 sweep: built. `ast.Renderer.Verbatim`
  and `VerbatimFile`, provisional notice dropped in `2552dad7`; the recipe `examples/documents/edit-one-value.md` uses it.)

  It was ruled out on 2026-08-02 on two premises, and neither holds now. It was scoped against
  `core/json/lexers/yaml-lexer`, whose needs did not include it; and it was taken **before the decision to
  fork**, when the AST was upstream's. The accuracy the AST has since gained makes reconstruction a
  realistic prospect.

  **A future prospect, not scheduled work.** Nothing is planned against it and no renderer changes are
  proposed. What it does is stop present decisions from foreclosing it — see below.

  What the old decision got right and still stands: the reconstruction belongs to the **consumer**, holding
  the source and addressing it through our positions. YAML has too many ways to write the same thing for a
  renderer to remember them all, and a token stream with exact positions is a better tool for the job.

- ✅ **Two present decisions must stop foreclosing it.** (2026-11-24 sweep: both held. `token.Token` keeps its origin as
  an extent, 56 bytes, read with `token.MeasureOrigin`; `offsetMissLedger` holds no miss since `06f72a07 fix(scanner):
  put a refused block header's offset on its indicator`.) Both sit in other streams and both were priced as
  though nobody wanted verbatim reconstruction:
  1. **Do not drop `Origin`** without settling this first. [Stream 3](archives/3-performance.md) prices removing it
     at 56 → 40 bytes per token. Under a verbatim prospect those 16 bytes buy a lost capability.
  2. **The 101 remaining offset misses are on the path**, not beside it. 12 of them have an `Origin` that is
     not a slice of the source *for any offset to address*, so reconstruction cannot reach those tokens at
     all. See [stream 2](2-correctness.md).

  ✅ **The good news: the cheapest memory win and the verbatim requirement are the same change.**
  [Stream 3](archives/3-performance.md)'s action 2 — `Value` and `Origin` as slices of the source — is both the half
  that makes a token free and the thing that makes `Origin` *be* the original bytes. The two goals agree.

- ✅ **Free rein until further notice — Fred, 2026-09-06.** No release gate, and none wanted yet: the API is
  taking shape slowly, many options remain challengeable, the AST remains challengeable, and `printer` and
  the colorizer are to be **rewritten from the ground up**. Nothing downstream is waiting on a tag, so
  breaking changes cost nothing today and the streams should take them freely rather than design around a
  version that does not exist. Revisit when a consumer switches for real.

- 🔍 **The API is unreleased and changing weekly.** (Still open 2026-11-24; `about/status.md` says the same.)
  "When do we cut v0.1" is a real question rather than a
  formality: nothing above can start against a moving target.
- ✅ **No runtime dependencies, and it has to stay that way.** (2026-11-24 sweep: holds; `go.mod` requires
  `go-openapi/testify/v2 v2.8.1` alone.) `go-openapi/core` already depends on this
  module, so anything added here propagates. The only `go.mod` entry is `go-openapi/testify/v2`, itself
  dependency-free, and it never reaches a consumer's binary.
- 📝 **Encode/decode is deprioritized but not abandoned.** (Still a standing rule 2026-11-24.)
  `swag/yamlutils` and `runtime/yamlpc` are both
  encode/decode consumers, so the eventual bridge to superseding `yaml.v3` runs through them. Every decision
  taken while encode/decode is off the critical path should be checked against that.
- 🔍 **`x-order` may not be needed at all** (still open 2026-11-24, unchecked)
  once a transformer preserves key order natively. Worth checking
  before porting the extension rather than after.
- ✅ **The licence is settled — Fred, 2026-09-08: Apache-2.0 for the go-swagger maintainers' work, with
  goccy's MIT notice retained in `NOTICE`.** The repository had been saying both. `README.md` claimed MIT in
  three places; `NOTICE`, under its own Apache-2.0 header, said the repository "is distributed under that
  project's MIT License, reproduced in full in the LICENSE file" — which holds Apache-2.0 — and that "the
  fork carries no separate copyright claim", against 349 files claiming one. Landed on `doc/fork-posture`:
  `NOTICE` corrected, the badge changed, and the 63 files with no SPDX header given one (`codec/stdlib_quote.go`
  excepted, BSD-3-Clause). `docs/doc-site/project/README.md` is still held, now only until the README's
  synopsis moves onto usage pages.
- ⚠️ **Three silent traps, found 2026-09-08 by writing the pages and verified by running them.** (2026-11-24 sweep: 2 and
  3 closed; 1 and the encoder half of 2 still open.) Each returns
  no error and the wrong answer, and the README asserted the opposite of two of them:

  1. **A `json` tag alone names nothing.** The default is v3's model exactly, so `json:"foo"` against
     `foo: 1` leaves the field zero and `Unmarshal` returns `nil`. `UseJSONTags(true)` turns it on. The
     README's synopsis said "the `json` tag is also accepted"; that half is now corrected on
     `values/struct-tags.md`. Fred's call whether the default should stay silent. Still open 2026-11-24: the default
     reads no `json` tag, and the recipe `examples/decoding/json-tags.md` shows it.
  2. **A plain `<<` does nothing under YAML 1.2 — and that is the ruling, not a defect.** `<<` is a
     plain scalar resolved to the merge type by shape, and shape resolution is version-gated, so under
     1.2 it is an ordinary key and the merge is silent. `!!merge <<: *d` is a *written* tag and merges at
     every version; `!!merge` on any other key is refused with "could not find merge key". Measured
     2026-09-08, and it matches [[tags-apply-resolution-does-not]] exactly — the memory's "we resolve
     `!!merge` unconditionally" means the written tag, and reading it as the shorthand is what sent this
     round chasing a defect that is not there.

     ✅ **Closed by `parser.WithMergeKeys`, on master by 2026-09-08.** It folds a bare `<<` at any
     version and changes nothing else — measured on one document: the default reads no merge and leaves
     `yes` a string and `0100` as 100; `WithMergeKeys` merges and leaves both alone; `WithYAMLVersion(YAML11)`
     merges and also makes `yes` true and `0100` 64. The doc pages had recommended that last one, which
     was the worst of the three, and now lead on the option.

     ⚠️ **The encoder still writes the plain `<<`,** so `Marshal` produces a document `Unmarshal` will
     not fold unless the reading side passes the option. Writing `!!merge <<:` from the encoder would
     close the round trip; Fred's call whether that is worth the noise in the output. Still open 2026-11-24:
     `codec.Marshal(map[string]any{"<<": ...})` writes a plain `<<:`.

  3. ✅ **`expressions.Path` hides most of itself from its own godoc.** (2026-11-24 sweep: `7058c856 refact(expressions):
     forward the engine methods from Path with godoc`.) It embeds `*yamlpath.Path`, an
     unexported type in an internal package, so `go doc` and pkg.go.dev render `PathString`, `Read` and
     `Filter` and nothing else. `AnnotateSource`, `String`, `FilterNode`, `ReadNode` and the merge and
     replace methods are promoted and callable — the README documents `AnnotateSource` as public API —
     and the type's doc comment links to `[Path.AnnotateSource]`, which resolves to nothing on pkgsite.
     This is [[fred-judges-an-api-by-its-godoc]] with a worked case: the page had to list the method set
     because the godoc will not. Belongs to [stream 1](archives/1-library-api.md).

- 🔍 **Five more from writing the pages, 2026-09-08.** (2026-11-24 sweep: 3, 4 and 5 closed; 1 and 2 open.)
  Smaller than the three above, all measured:
  1. **`Strict()` enables `DisallowUnknownField` and nothing else.** Its own godoc says so in five words.
     The name promises a mode and delivers an alias. Rename, widen, or document — the page documents.
     Still open 2026-11-24: godoc reads "Strict is DisallowUnknownField." 
  2. **`Indent(n)` does not move sequence entries.** They stay at their key's column until
     `IndentSequence(true)` joins it, so `Indent(4)` alone changes nothing in a document whose only
     nesting is a sequence. Two options for one idea. Still open 2026-11-24; `IndentSequence`'s godoc now
     describes the default.
  3. ✅ **A plain `2001-12-14` is a string under 1.1 as well as 1.2** (2026-11-24 sweep: defect 63 closed by `51b55d33
     feat(parser): resolve a plain timestamp under YAML 1.1`) — measured, so defect 63 is still
     open. `!!timestamp` is the only route to a `time.Time`. The page states that rather than the intent.
  4. ✅ **An edit through the tree reformats the whole document.** (2026-11-24 sweep: `VerbatimFile` keeps the file; the
     recipe `examples/documents/edit-one-value.md` came in `0d623b9a`.) Replacing `$.version` in a six-line file
     also unindented the sequence under `ports:`, collapsed the spaces before a trailing comment, and
     dropped the comment on the replaced node. All of it follows from indentation coming from tree depth,
     and all of it is worth a caller knowing before they choose the approach. Written up on
     `documents/ast.md` with the before and after.
  5. ✅ **`CommentMap` does not collide, against what the outline assumed.** Each entry is a slice and
     each `*codec.Comment` carries its own `CommentPosition`, so `$.name` holds a Head and a Line entry
     and the re-encode writes both. Worth recording because the outline had it filed as a defect.

- ✅ (2026-11-24 sweep: done. `a93748fc refact: remove the printer package, keep its error excerpt internal`; `transform`
  and `transform/colorize` exist, `documents/printer.md` is gone and `documents/transform.md` describes the transformer.)
  **`printer` and the colorizer are being replaced by a general-purpose tree transformer — Fred,
  2026-09-08, WIP on `ast-transform`.** Colouring a document and drawing a line under an error both
  become instances of a transformer over `ast.Walk`, so the behaviour stays and the package goes.
  `docs/doc-site/documents/printer.md` is cut to a warning and a pointer at `errors.FormatError`;
  nothing on the site describes the transformer, because the branch carries no commits yet. Revisit
  that page when it lands, and revisit `documents/ast.md`, whose walking section is the transformer's
  neighbour.

- ✅ **Two more from the token page, 2026-09-08.** (2026-11-24 sweep: both fixed.
  `9f0e4a6a feat(parser): add WithTokens to hand every scanned token to a caller`, and `token` keeps only the `Make*`
  value constructors; `IsNeedQuoted` and `NeedsQuotedSpelling` now each have a doc comment that says which question it
  asks.) Neither is a defect; both are surface that documents itself badly:
  1. **`token` exports a full type system and no way to obtain a token stream.** The scanner is
     `internal/scanner`, so a caller reaches a token only through `ast.Node.GetToken` — and then meets
     about twenty pairs of constructors (`token.Alias` returning a pointer, `token.MakeAlias[T]`
     returning a value) whose difference is where the token is allocated. The page had to say that
     outright, which is the sign the pair should not both be exported.
  2. **`IsNeedQuoted` and `NeedsQuotedSpelling` ask different questions and the names do not say which.**
     The first asks whether a plain scalar would read back as something else (`"yes"`, `"1.0"`, `"a: b"`
     all true); the second asks whether a character needs double quotes specifically, and only a
     carriage return and U+FEFF do. `IsNeedQuoted` also has no doc comment beyond restating its name.

- 🔍 **The site's open questions are an API backlog.** (2026-11-24 sweep: `Marshal` takes `any`, `errors` exports three
  functions, `token` has one constructor per type, and `RecursiveDir`'s godoc names `ReferenceDirs`. Still open:
  `Strict()`, `expressions` named for paths, `ShareAliases` opt-in, and `getting-started/migrating.md`'s question
  about a small node type.) Each outlined page ends with **Open questions for the
  API**, and the substantial ones move to [stream 1](archives/1-library-api.md) as phase 4 writes the page. The ones
  worth naming here: `Marshal(v interface{})` rather than `any`; `Strict()` as an undocumented bundle;
  `RecursiveDir(bool)` meaning nothing without `ReferenceDirs`; the `errors` package exporting eleven
  constructors no caller calls; `token` carrying two constructors for every token type; `expressions` named
  for expressions and holding only paths; and the default decode losing the alias sharing a document
  declared, because `ShareAliases` is opt-in while the encoder finds anchors by pointer address.

## Achievements

- ✅ **2026-09-08 — the doc site builds and deploys as go-yaml.** The Hugo scaffolding had been copied from
  testify and the Pages workflow from runtime, and neither was retargeted: `update-doc.yml` filled
  `runtime.yaml.template`, which does not exist here, so the build failed before Hugo ran; `hugo.yaml`
  mounted asset directories under names nothing on disk carried, so the site published no favicon and no
  logo; `go-yaml.yaml.template` emitted `params.testify`, leaving every version parameter unset; and
  `metrics.yaml` held testify's assertion counts. *Qualitatively: the site had never been built. Worth
  knowing for the next repository that inherits this scaffolding.*
- ✅ **2026-09-08 — the site leads on document work, and the synopsis is written.** `advanced/` became
  `documents/` at weight 20 and `usage/` became `values/` at weight 30, because a section called
  "Advanced" holding the parser and the tree says the opposite of what the library is for.
  `documents/_index.md` makes the argument on one document: into `map[string]any` it does not decode at
  all (a sequence key is unhashable in Go), into `any` it loses the comments, the key order, every
  position and the sequence key, and parsed as a document all four survive. *Qualitatively: every output
  on that page was copied from a run. Three traps fell out of writing five pages — see Open items.*
- ✅ **2026-09-08 — the README rewritten and the licence settled**, on `doc/fork-posture`. Four claims in
  Fred's draft were not true of the code and the outlines had already flagged three of them: verbatim
  reconstruction listed as supported, where `internal/format` renders in its own layout and its doc comment
  says byte-for-byte is a separate feature; "30 to 50% faster than yaml.v3", where `BenchmarkWorkloads`
  measures 1.29x and geomean -22.3%; "100% of the official YAML test suite", true of the decoder and not of
  `ToJSON` at 271/274; and an option to let an alias name an anchor from an earlier document, which does not
  exist — `TestAnchorScopeIsOneDocument` holds the refusal. *Qualitatively: the wrong claims were the
  favourable ones, every time. Worth remembering the next time a number goes into public prose.*
- ✅ **2026-09-08 — the section skeleton.** Five sections and twenty-six pages, each carrying the questions
  it must answer and the symbols it covers. `metrics.yaml` now holds the conformance scores and
  `about/conformance.md` reads all six through `siteparam`. *Qualitatively: the outlines already found more
  API questions than the last two surveys, which is the argument for doing phase 4 before the API settles
  rather than after.*
