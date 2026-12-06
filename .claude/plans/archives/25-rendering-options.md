> [!NOTE]
> 2026-12-06: archived by Fred, complete. The last fix, a number key past Go range quoted under KYAML, merged as `46d2f6b2`.
> Last revision: 2026-12-06 -- Fred: KYAML is done. KYAML was never designed for strictness, and the reference's own
> tests skip most of the corner cases go-yaml explores, so support is good enough as it stands. The fixture import (action 1)
> and the KEP-vs-encoder note are won't do. The open items settled by the code are marked. Every trajectory step is done.
> Previous: 2026-12-05 (late) -- `SortKeys` merged (`ff2b6ccd`); fixing 235/236; 233/234
> merged first. Earlier: tree edits merged (`ce2a0ab5`); fix pass merged (232 `2d9085d5`, block-in-flow `4610ebe6`). Before: Defect 232 filed (ToJSON, in-place nested merge). Renderer gap noted (appendix).
>
> Earlier: 2026-12-05 -- **KYAML merged to master** (`81c9e895`, `90588efd`), after the `[]byte` fix (`fcbfe2db`); not
> pushed. Next: tree edits (sorted keys, aliases expanded), then token rewrites. Before the merge, KYAML: layout, comments, merges, `codec.KYAML()` and
> `codec.KYAMLCompact()`; byte-identical to the reference on 24 documents and 8 Go values. Earlier the same day, spike: `ast.WithLayout(LayoutKYAML|LayoutKYAMLCompact)` and
> `Renderer.RenderFile` match `sigs.k8s.io/yaml` v1.6.0 byte for byte on 22 documents, both layouts. Earlier: every call settled. Calls 2 (merge keys) and 6 (three-way split) settled by Fred. Earlier: canonical scalars (call 7). Earlier the same day: Fred's calls in (byte-identical to the reference, oracle in `internal/testintegration`, `Compact` now,
> six normalizations wanted). Open: merge keys, and the transform split below. Nothing built.
> Previous: 2026-12-05 -- drafted after v0.0.2 (`a8660b7f`).

# Stream 25 — Rendering options: KYAML first

## Objective

Give the next release rendering options that rewrite the output into a stricter or normalized shape. KYAML comes first:
the Kubernetes subset of YAML ([KEP-5295](https://github.com/kubernetes/enhancements/tree/master/keps/sig-cli/5295-kyaml)),
which `kubectl -o kyaml` writes. Each option is a layout of `ast.Renderer`, so two routes get it from the same code:

1. **Marshal** a Go value: `codec.Marshal(v, codec.KYAML())`, next to `codec.JSON()` and `codec.Flow()`.
2. **Reformat** a parsed document: parse, then render the `ast.File` with the KYAML layout. This matches
   `kyaml.Encoder.FromYAML` in `sigs.k8s.io/yaml/kyaml`.

KYAML stays valid YAML, so every reader, ours included, reads the output unchanged.

## Context

### What KYAML is

Two sources, and they disagree in places: the KEP (a design document; "a proper specification" is still a GA item) and the
reference encoder `sigs.k8s.io/yaml/kyaml` (`kyaml.go`, Apache-2.0, one option: `Compact`). Where they differ, the encoder
is what kubectl prints. The rules, as the encoder applies them:

- **Documents.** `---` before every document, so a KYAML file does not open like JSON with `{`.
- **Collections.** Flow style always. Mappings and sequences one entry per line, two-space indent, a comma after every entry,
  the last one included. Empty ones are `{}` and `[]`. No single-line short form (except under `Compact`).
- **Cuddling.** A sequence whose items are all collections, none with a comment, opens `[{` and joins items with `}, {`.
  Any other sequence opens `[` on its own line.
- **Values.** Strings are always double-quoted. Integers, floats, booleans and `null` are plain. A timestamp is a string,
  so it is quoted.
- **Keys.** Bare when every rune is a letter, a digit or `_`, or an interior `-`, `.` or `/`, and the key is not
  "type-ambiguous". Otherwise double-quoted. Ambiguous means: null or `~`, anything Go's `strconv.ParseBool` takes
  (so `t`, `f`, `1` and `0`), the YAML 1.1 booleans (`y`, `yes`, `on`, `off`, ...), a Go int or float (base prefixes,
  `_` stripped), sexagesimal, `.inf` and `.nan`, a timestamp. This is why the KEP example quotes `"f": 1`.
- **Multi-line strings.** No block scalars. The string opens `"\`, each line ends `\n\`, continuation lines are indented to
  the value plus one space, and a leading blank is written `\ `.
- **Escapes.** `\0 \a \b \e \f \n \r \t \v \N \_ \L \P`, `\xHH` for other controls, `\u`/`\U` for non-printables.
- **Comments.** Kept. A head comment goes before the entry, a line comment after its comma. A key and its value both
  carrying a line comment is an error.
- **Anchors, aliases, tags.** Anchors are dropped and aliases expanded. Tags on collections are dropped. A scalar with a tag
  other than the core ones (`!!binary`, a custom tag) is an error. The encoder treats `<<` as an ordinary key and quotes it,
  so a merge is lost. That looks like a bug in the reference.
- **Keys must be strings.** A key that is a collection cannot be written.

### What we have

- The encoder builds an `ast` tree (or streams through `ast.Stream`) and writes it with `ast.NewRenderer(WithIndent, ...)`
  (`codec/encode.go:103`). `Flow()` and `JSON()` already change the layout, but they write `{a: [1, "no"], e: {}}` on one
  line.
- `token.IsNeedQuoted` already quotes a key that either schema would read as something else. The KYAML key rule is
  stricter: its character whitelist quotes `a b`, `a:b`, `-a`, and `strconv` adds `t`, `f`, `1`, `0`.
- 2026-12-05 probe: our parser reads a hand-written KYAML document (cuddled list, trailing commas, a folded `"\` string with
  `\ ` and a line comment) and `ToJSON` returns the expected JSON.

## Calls for Fred

1. ✅ **Compatibility target** (Fred 2026-12-05): byte-identical to `sigs.k8s.io/yaml/kyaml`. "Let's try it."
2. ✅ **Merge keys** (Fred 2026-12-05): KYAML expands a bare `<<` only under `WithMergeKeys`. Without the option a bare
   `<<` is an ordinary string key, written `"<<"`, which matches the reference byte for byte. The KEP never mentions `<<`;
   its one rule on such input (section Tooling) allows simplifying anchors, aliases and tags "as long as the resulting
   unmarshaled object would be identical", and expanding under the option keeps that.
   - ✅ An explicit `!!merge <<` is expanded in KYAML even without the option (Fred 2026-12-05): it merges under 1.2,
     and KYAML cannot write the tag.
3. ✅ **Test oracle** (Fred 2026-12-05): `sigs.k8s.io/yaml` in `internal/testintegration` only.
4. ✅ **`Compact`** (Fred 2026-12-05): ships with KYAML.
5. ✅ **Normalizations** (Fred 2026-12-05), all wanted: sorted keys, one quote style, canonical scalars with redundant
   tags stripped, block style everywhere, comments stripped, aliases expanded.
6. ✅ **Public operations, not renderer internals** (Fred 2026-12-05, accepted). Three kinds, by what each needs to see.
   - **Token rewrites, in `transform`**: comments stripped, one quote style, canonical scalars, redundant tags stripped.
     Each decides on one token, or a tag plus the scalar after it, so the streaming `Walk` does it and everything else
     stays byte for byte. Best for a hand-written file: the smallest diff.
   - **Tree edits, in `ast`**: sorted keys and aliases expanded (merges with them). Both need what `Walk` cannot see: a
     whole mapping, an alias's target. Expansion runs under the alias budget.
   - **Layouts, in `ast.Renderer`**: block, flow, JSON, KYAML. These rewrite the punctuation and indentation of every
     node, so they render from the tree.
   - KYAML is the composition: expand aliases and merges, drop anchors and tags, then the KYAML layout. Its quoting is
     part of the layout, because the reference's key rule is not one of the general quote styles.

7. ✅ **Canonical scalars remove the 1.1/1.2 difference** (Fred 2026-12-05). The output reads the same under either version:
   the operation resolves each plain scalar under the document's version (its `%YAML` directive, else the option), then
   writes the spelling both versions resolve alike.
   - A 1.1 `on` (`yes`, `y`, `off`, ...) becomes `true` or `false`. A 1.2 `on` is a string, and becomes `"on"` (or `'on'`
     under the single-quote style).
   - Integers become decimal: `0x1F` becomes `31`. Under 1.1, `017` becomes `15` and `1_000` becomes `1000`; under 1.2
     `017` becomes `17`.
   - A 1.1 sexagesimal is replaced by its value: `190:20:30` becomes `685230`, `20:30.15` becomes `1230.15`. Under 1.2 the
     same text is a string, so it is quoted.
   - A 1.1 timestamp gets the tag 1.2 needs: `2001-12-14` becomes `!!timestamp 2001-12-14`. Under 1.2 it is a string, so
     it is quoted, and a 1.1 reader no longer takes it for a timestamp.
   - A 1.1 bare `<<` key becomes `!!merge <<`, the form our 1.2 reads as a merge. Under 1.2 a bare `<<` is a merge only
     with `WithMergeKeys`; without it the key is a string and is quoted.
   - Redundant tags go (`!!int 31`, `!!str a`, `!!map`); `!!timestamp` and `!!merge` stay, because 1.2 needs them.

## Trajectory

1. ✅ **KYAML** (merged 2026-12-05).
   1. A KYAML layout in `ast.Renderer`, with `Compact`: multi-line flow, trailing commas, cuddling, the reference's
      quoting, folded strings, comment placement. `Stream` takes it or falls back to the tree.
   2. `codec.KYAML()` and `codec.KYAMLCompact()` (names to settle): set the layout and the `---` header, force indent 2,
      return an error alongside `Indent`, `Flow`, `UseSingleQuote`, `UseLiteralStyleIfMultiline`.
   3. Reformat a parsed `ast.File`: alias expansion and merge handling (call 2), anchors and tags dropped.
   4. 🏁 Byte comparison against the reference (Go values and the conformance corpus), a round-trip property
      (output reads back to the same `ToJSON`), a fuzz target on the reformat route.
2. ✅ **Tree edits in `ast`** (API agreed with Fred 2026-12-05), in place, as `SequenceNode.Replace`; `Clone` first to keep
   the original:
   1. ✅ `ExpandAliases(n Node) error` (`feat/ast-tree-edits` `7b64abbe`): copies via `Clone`, anchors removed, `ErrAliasCycle`,
      `ErrAliasBudget` (1024 + 32/node). Copies fit where they land: flow style in flow, implicit null spelled `null` in
      flow, explicit `?` for a block key. Comments: the alias's at the copy's root, an anchor's to the entry key.
      KYAML got the same budget (`a64e2f3b`): it had none. Corpus check: 3,601 alias documents keep their ToJSON value;
      8 held out for defect 232 (ToJSON), checked through the decoder, and the hold-out fails once 232 closes.
   2. ✅ `FoldMerges(n Node) error` (`ce2a0ab5`): KYAML's `expandMerges` became `mergedEntries`, shared; merged entries
      are comment-free clones; `ErrMergeRefused`. An anchor on an in-place source (`<<: &m {...}`) is removed by the
      fold, so its aliases become copies (found by the corpus: 452 documents broke). 3,378 merge documents keep their
      value.
   3. ✅ `SortKeys(n Node)`: every mapping, stable, by key text as the encoder orders map keys; comments move with their
      entry, the mapping's foot stays last. `Verbatim` returns `ErrMove` (block) or `ErrRemove` (flow). An alias sorted
      above its anchor swaps places with the anchored node, at any depth (Fred's pick over expanding); a twice-declared
      name is renamed `x-2` only where binding would change. Corpus: 1,024 of 14,186 broke before the swap, 0 of 15,239
      after. Found 233/234 (merged) and 235/236 (cosmetic, open). Merged `ff2b6ccd`.
3. ✅ **Token rewrites in `transform`**: comments stripped, one quote style, canonical scalars with redundant tags
   stripped. Draft 2026-12-05, calls below (T1-T4) before code; branch `feat/transform-rewrites` open, empty.
   - What the walk hands over (probe 2026-12-05): a comment piece carries its own closing break (`"# line\n"`); the
     value before a line comment ends in the spaces before `#` (`"1 "`); a tag piece (`"!!int "`) comes just before its
     scalar; `Piece.Node.Type()` is resolved under the document's version (`yes` is `Bool` under `%YAML 1.1`); a block
     scalar's body is one `RoleText` piece, so a `#` line inside it is never a comment piece.
   - Mechanism: every rewrite holds back one piece. Stripping a line comment trims the spaces the held value ends in;
     a held tag is dropped or kept once its scalar arrives.
   - Strip comments: a comment on its own line goes with its line break and its indentation; a line comment goes with
     the spaces before it, its line break stays. Blank lines stay as written.
   - One quote style: only quoted scalars change, plain stays plain. A double-quoted scalar that single quotes cannot
     hold (a non-printable character, an escape with no literal form) stays double.
   - Canonical scalars (call 7): each plain scalar resolved under the document's version, written in a spelling both
     versions resolve alike: `true`/`false`, `null`, decimal integers, a quoted string where either version would read
     something else, `!!timestamp` on a 1.1 timestamp, `!!merge <<` for a 1.1 bare merge. Redundant tags go.
   - Calls for Fred, all settled 2026-12-05:
     - ✅ T1 API: one transformer with options, one pass: `transform.Normalize(StripComments(), QuoteStyle(DoubleQuote),
       CanonicalScalars())`. The rewrites share the held piece and agree on quoting.
     - ✅ T2 A quoted scalar over several lines: Fred wants a block form, one line only as the fallback. `>-` keeps the
       value (`"long\n  folded"` reads `"long folded"`; `|-` would read `"long\nfolded"`). Fallback to one line where a
       block cannot stand or hold it: flow context, a key, spaces at a line's edge, escapes with no literal form.
     - ✅ T3 Floats: keep the text when both versions read the same float. A rewritten float takes the JSON-compatible
       form: no `+` in the exponent, no zero padding in it, no trailing zeros in the fraction, a digit before `.`
       (Fred: "no '+' sign and non-leading extraneous 0"; my reading, confirm on the first diff).
     - ✅ T4 `!!str 123` loses the tag and is quoted in the chosen style; `!!str abc` loses the tag.
   - Commits: (1) `Normalize` + `StripComments`, (2) `QuoteStyle`, (3) `CanonicalScalars`. All three on the branch
     2026-12-05, rebased on v0.0.3 (`c2dc1dc8`, `1f8cfb3e`, `4437ed19`), merged to master 2026-12-05 (`a5914d9b`).
     - ✅ (settled below) T3 conflict: YAML 1.1 reads `1.0e21` as a string and needs `1.0e+21`, so a rewritten exponent keeps its `+`.
       Floats are rewritten from their text (`spellDecimal`), not float64, so no digit is lost.
     - Tag findings: a tag on a key comes as a `RoleKey` piece; `TagNode.Value` is set only when the next piece is
       the tag's own scalar; a tag above a line break stands on the mapping. A tag written before its anchor stays.
     - ✅ Fred 2026-12-05: `+` accepted; the tag-before-anchor case stays a missed drop.
     - ✅ Exports regenerated (`492e13d5`, also caught up `SortKeys` and the other ast edits); recipe
       `docs/examples/documents/normalize` with its page (`a5914d9b`), run by the playground's ixgo test.
4. ✅ **Block layout**: block style everywhere, the inverse of `Flow`. Merged to master 2026-12-05 (`adec4599`). `ast.WithLayout(ast.LayoutBlock)`: a `forceBlock` reading of `flowsInline`; empty collections and implicit
   collection keys stay flow (`implicitKey` now renders through `flowing()`; it wrote `- a - b:` before). The block
   branches write `StartComment`, which only a flow collection holds; it was lost. Corpus: 15,239 documents, 2,180 with
   flow, value, no flow left, same comments as the default render. No corpus document has a comment after `[` or `{`,
   so `ast/layout_block_test.go` pins it.
   - ✅ Fred 2026-12-05: the comment goes on the key line. `hoistBlockComment` puts a converted collection's first
     single comment (`StartComment`, else `Comment`) on the key or dash line wherever the source had it; a root
     collection keeps it above. A `codec` option is not needed: the encoder writes block unless `Flow(true)`.
5. ✅ 📚 **Docs**: merged (`6080775f`). Recipes `encoding/kyaml`, `documents/{sortkeys,expand,blocklayout}`, all in the playground
   menu; feature pages `ast.md`, `transform.md`. Added `ErrVerbatimLayout` (`ed14d388`; Fred: Verbatim is verbatim). Found 237
   (SortKeys moves the blank under a top comment), fixed in the renderer and SortKeys (`c41a7d8d`).

## Actions

1. ⛔ (won't do, Fred 2026-12-06: KYAML is good enough; the reference's tests skip the corner cases we cover) Pull the reference's test table (`kyaml_test.go`, ~85 KB) into a reference note, as the first byte-level fixture
   list.
2. ✅ Built and merged (`81c9e895`, `90588efd`); started as a spike. `ast/kyaml.go` (a tree walk shaped like the reference's), `ast.Layout`,
   `ast.WithLayout`, `ast.ErrKYAML`, `Renderer.RenderFile`. `internal/testintegration/kyaml_test.go` compares 22
   documents with `kyaml.Encoder.FromYAML` in both layouts, all equal: nested mappings, cuddled and uncuddled lists,
   folded strings with leading blanks and tabs, every escape, ambiguous keys, aliases (one level deeper, as the reference
   does), empty mapping values (`a: ,`). Comments: 17 commented documents match too (heads, line comments on keys and
   values, feet, a document head split off by a blank line, comments stopping a cuddle).
   - ✅ Merges: a `MergeKeyNode` (the parser's verdict: bare `<<` under `WithMergeKeys`, or `!!merge <<`) expands as
     ToJSON orders it, own keys first then merged ones not held yet, earlier sources winning; a merged entry's comments
     stay at the anchor; a merge into itself returns `ErrKYAML`. A `<<` that does not merge is written `"<<"`, as the
     reference does.
   - ✅ `codec.KYAML()` and `codec.KYAMLCompact()`: tree route only (no streaming), `---` above every document, and an
     error alongside `Indent`, `IndentSequence`, `Flow`, `JSON`, `UseSingleQuote`, `UseLiteralStyleIfMultiline`. The
     encoder stops quoting under KYAML (it wrote the quotes into `StringNode.Value`), and a `yaml.v3` node's quoted or
     block style becomes a plain string the layout quotes. 8 Go values match `FromObject` in both layouts.
   - A key and its value both carrying a line comment: the reference fails; we write `# c # d`, as the default layout.
   - ✅ `[]byte` (Fred 2026-12-05: a bug; proposal accepted). `fix/bytes-as-binary` `fcbfe2db`: a `[]byte` encodes as
     `!!binary` through the `Base64` path, tree and stream, and as the plain base64 string under `JSON()`; `[N]byte`
     stays a sequence; nil writes `!!binary ""`. No test had ever encoded a `[]byte`: the stream-vs-tree test draws
     its values from decoding YAML into `any`, and every differential test agreed with v3. Merges with `feat/kyaml`
     without conflict; on the merged tree KYAML writes `"aGk="` as the reference does.
   - ✅ Fixed on `feat/kyaml`: a `Base64` under KYAML is the plain base64 string, as under `JSON()`; it was a `!!binary`
     tag KYAML refuses.
   - ✅ Fred 2026-12-05: do not copy v3's comment placement; go-yaml places comments better, so a difference is
     expected. Byte comparison holds on comment-free documents; commented ones are compared where v3 agrees with us.

## Open items

- ✅ (settled by T3: the exponent keeps its `+`; `Normalize` keeps the `%YAML` line, `transform/normalize_test.go:60`) Canonical scalars, to settle on code: float spelling. `shapeOfNumber11` (`token/number.go:266`) wants a point and a
  signed exponent, so a 1.2 `1e10` is a string under 1.1; the canonical float carries both (`1.0e+10`), which 1.2 also
  reads as a float. Also: whether the output keeps, drops or rewrites the `%YAML` directive; `!!binary`
  left as it is.
- ✅ (settled by T4) A redundant tag: `!!int 1`, `!!str a`, `!!map` on a mapping. `!!str 1` is not redundant: it becomes `"1"`, and the tag
  goes.
- ✅ (`Verbatim` returns `ErrMove` or `ErrRemove` after a sort) Sorted keys and the verbatim renderer: `Renderer.Verbatim` carries comment edits and replaced nodes, and refuses a
  moved one. Check whether a sort can render verbatim or needs the plain renderer.
- ✅ (a note, nothing to do) The Marshal route needs few of the normalizations: map keys come out sorted, scalars canonical, comments only from
  `WithComment`. They matter mostly for a parsed document.
- ✅ (four departures, unit-tested) Where we leave the reference, each time because its output does not read back or reads back as something else
  (probed 2026-12-05, v1.6.0; unit tests in `ast/kyaml_test.go`):
  - an empty sequence entry: the reference writes `[\n  ,\n]`, which does not parse; we write `null`. An empty mapping
    value is written `a: ,` as the reference does: it reads back as null.
  - `&a [*a]`: the reference overflows the stack; we return `ErrKYAML`.
  - a collection key (`? [a]`): the reference writes `"": 1`; we return `ErrKYAML`.
  - on any error the reference has already written part of the document; we write nothing.
- ✅ (Fred 2026-12-06: a number key is quoted whatever its size; we are not bound by Go's number types. Merged
  (`46d2f6b2`): `kyamlAmbiguous` also asks `token.ScalarType` under 1.2 and 1.1, so KYAML now departs
  from the reference here, documented on `LayoutKYAML` and the recipe page) The reference's ambiguity check misses a number neither `strconv` call takes. Corrected 2026-12-06:
  `99999999999999999999` is quoted, since `ParseFloat` reads it as 1e20. The gap is a hex key past 64 bits
  (`0xFFFFFFFFFFFFFFFFFF`) or a decimal past float range (~310 digits). `kyamlAmbiguous` (`ast/kyaml.go:712-716`) copies the
  reference, so KYAML writes the string key bare, and every reader, ours included, reads it back as an integer:
  `codec.Marshal(map[string]int{"0xFFFFFFFFFFFFFFFFFF": 1}, codec.KYAML())` round-trips to key 4722366482869645213695.
  Only the KYAML layout has this gap: `Unmarshal` gives a `*big.Int` and `ToJSON` the decimal, as YAML reads the text.
- ✅ (`ErrAliasCycle`, and the alias budget in KYAML, `a64e2f3b`) The reference has no cycle check on aliases. Ours must not copy that.
- ⛔ (won't do, Fred 2026-12-06; we follow the encoder, per call 1) The KEP text and its own examples disagree on cuddling scalar lists and on quoting label keys such as
  `kubernetes.io/service-name`. The encoder settles both; note which we follow.

## Achievements

1. ✅ KYAML, 2026-12-05 ⭐⭐⭐ -- `ast.LayoutKYAML` and `LayoutKYAMLCompact`, `Renderer.RenderFile`, `codec.KYAML()` and
   `codec.KYAMLCompact()`. Byte-identical to `sigs.k8s.io/yaml` v1.6.0 on 23 documents, 17 commented ones and 8 Go values;
   four documented departures where the reference's output does not read back.
2. ✅ Found on the way: `[]byte` encoded as a list of integers (as yaml.v3), now `!!binary` (`fcbfe2db`) ⭐⭐

## Appendix: issues met on the way

- ✅ The plain renderer wrote a block node inside a flow collection unparseably (`inline` joined its block text with
  spaces): 32 of 33 probed placements broke, all but `[a: 1]`. Merged 2026-12-05 (`7ea498ed`):
  `Renderer.flowEntry` writes every flow entry with `flowing().bare()`, block scalars double-quoted, a one-entry block
  mapping in a flow sequence kept as a pair. `4610ebe6` then removes the edits' own flow handling (and moves the
  implicit-null spelling into `flowEntry`).
- ✅ Defect 232 (ToJSON, in-place source that merges in turn): merged 2026-12-05 (`2d9085d5`). On master 3,609 alias and 3,378 merge documents pass.
