> [!NOTE]
> Archived 2026-11-26 by Fred, complete. The "try it" links on the tutorial and bestiary snippets moved to
> [stream 20](../20-playground.md) trajectory 5.
> Last revision: 2026-11-25 -- done and merged. `doc/yaml-tutorial` rebased onto master and fast-forwarded (Fred), tip
> `b8ebf580`; `fix/binary-whitespace` merged too (`1d7b73c3`, defect 212). Both branches and worktrees removed. Every SHA
> here is on master. Left: the "try it" links, waiting on stream 20.
>
> History: 2026-11-24 drafted. 2026-11-25 Fred's sketches settled the placement (`25c90b6f`), and the work ran on
> `doc/yaml-tutorial` the same day.

# Stream 21 -- YAML background and a bestiary, on the doc site

## Summary

Two new parts of the doc site. **The YAML tutorial** explains YAML itself: where it comes from, its versions, basic,
intermediate and advanced features, and its relatives. **The bestiary** collects short, legal, barely readable documents that a
parser must cope with, each shown with what go-yaml makes of it. **The posture page** records go-yaml's rulings on the questions
YAML leaves open. Every snippet runs under `go test`, so a page cannot drift from the parser.

Open issues found by the 2026-11-24 sweep that are not about this stream live in [stream 22](../22-open-issues.md).

## Context

- `features/values/yaml-versions.md`, `anchors-and-aliases.md` and `comments.md` cover parts of YAML from the API side; the
  new pages link to them and do not repeat them.
- Snippets are `.yaml` files under `docs/examples/tutorial/<page>/testdata/`, each with an `Example` printing go-yaml's JSON or
  its error (`docs/examples/tutorial/internal/answer`). Pages quote both with the `code` shortcode. The Hugo mount of
  `docs/examples` includes `**/*.yaml`.
- Bestiary sources: the YAML Test Suite, closed defect pins (`archives/correctness-closed.md`), and the generated corpus
  (`internal/testintegration/yamlcorpus/testdata/yaml-compact.jsonl.gz`, `yamlcorpus/48`, 28,488 cases).

## Trajectory

1. ✅ **Placement**, from Fred's sketches: a top-level **YAML tutorial** section, and a **Posture** page under `about/`.
2. ✅ 🛠️ **The mechanism**: one `.yaml` per snippet, one `Example` per answer, quiz answers collapsed in `expand`.
3. ✅ 📚 **The tutorial pages**: primer, basic, intermediate (expert quiz), advanced (guru quiz), the bestiary (impossible
   level), more (KYAML, YAMLStar, YAMLScript).
4. ✅ 📚 **The posture page**, with the yaml-versions page brought in line with it.
5. 📝 🎨 Once [stream 20](../20-playground.md) ships, a "try it" link on each snippet.

## Actions

1. 📝 🎨 "Try it" links on each snippet, once the playground (stream 20) ships.
2. ✅ Leftovers, merged to master 2026-11-25 (tip `51eb1fb1`; branch and worktree removed):
   - `96ee5cdf` refact(codec): `withoutBase64Breaks` dropped for `token.CanonicalBase64`. (A defect-212 follow-up, not a docs
     item; it was parked here by mistake.)
   - `4facfc44`: the root `|3` entry. The reference parser (`~/.cache/go-openapi/yaml-reference-parser`) agrees with go-yaml:
     corpus `generated/927` `"|3-\n  |a"` reads `"|a"`, its `indent a line further` mutation `"    |a"`. libyaml and pure
     PyYAML 6.0.1 count from 0: they reject the first and read `"   |a"`. Bestiary now 42 entries.
   - `51eb1fb1`: the primer claim sourced. metacpan.org/pod/YAML: "YAML.pm was the very first YAML implementation in the
     world, released in 2001"; first release 0.25 on 2001-12-19 (metacpan.org/dist/YAML).
3. Not this stream's: `yamlcorpus` `TestTheCorpusCopyIsTheEmbeddedOne` and `TestTheCorpusDrawsEveryComplaint` fail on master.
   The testdata copy is `yamlcorpus/48` and conformance-suites v0.0.2 embeds `yamlcorpus/47`; they wait on a
   conformance-suites release. Do not run `-yamlcorpus.write`: it would replace the newer copy with the older one.

## Achievements

### The tutorial ⭐⭐

- ✅ `43a29b60`: the mechanism, the basic page (7 snippets) and the first 3 bestiary entries. Fred 2026-11-25: JSON
  indented, no source link per answer, one collapsed answer per quiz question.
- ✅ `c5ccb6d0`: the intermediate page (anchors, block scalars and chomping, documents, tags, explicit and complex keys;
  expert quiz). `answer.PrintDocuments` prints every document of a stream.
- ✅ `3082c9a8`: the advanced page (`%YAML`, `%TAG`, merge keys under 1.2 and with `WithMergeKeys`, indentation
  indicators, non-specific and local tags; guru quiz).
- ✅ Fred's review: `907452a9` (his rewording), `68ec5acf` (clip named as the default; three expert puzzles: core tags, a flow
  sequence as a key, the non-specific tag), `b6717e9d` (`!!merge <<` under 1.2, a link to `ast`'s `!reference` example,
  three guru puzzles on `!!set`, `!!pairs`, `!!timestamp`).
- ✅ `ac7868ee`: the primer (2001 origin and authors, versions 1.0-1.2.2, what 1.2 changed, sources cited) and "More"
  (KYAML with the KYAML reference's Pod; YAMLStar and YAMLScript). Facts from yaml.org, the specs, KEP-5295, the KYAML
  reference and both GitHub repositories.

### The bestiary ⭐⭐⭐

- ✅ `5b7d80eb`: from 3 entries to 29, in eight themed groups; five show the 1.1 reading beside 1.2. Shapes from closed
  defects 95, 128, 131 and 209.
- ✅ `12712c90`: Norway moved to the intermediate quiz (Fred: intermediate, not impossible).
- ✅ `b42d9308`: 13 entries from the generated corpus, each a mutation that stayed legal (`&YAML 1.2`, `----`, `&a1!`,
  `! [FALSE ~]`, ...). 16,239 of the 25,084 mutated documents in `yamlcorpus/48` are still legal YAML.
- Now 41 entries: 28 hand-written, 13 generated.

### The posture page ⭐⭐

- ✅ `99e1b428`: the grammar (Fred's text), the consensus and our three-part rule, 1.1 against 1.2, one ruling per quirk of
  Fred's list, the Go quirks. Every go-yaml claim probed 2026-11-25; one probe overturned a draft line (`ToJSON` parses the
  whole stream, so a broken later document fails it).
- ✅ `b8ebf580`: the yaml-versions page rewritten on tested Examples (`docs/examples/decoding/versions`). Dropped two stale
  claims: "a plain date is never a timestamp" (1.1 resolves it) and "no codec route to the version" (`WithParserOptions`).
- UTF-16 and UTF-32: not planned (Fred, 2026-11-25); the page names the departure from YAML 1.2.2 §5.2.

### Found on the way

- ✅ Defect 212, `!!binary` refusing white space inside its base64: filed, fixed by `1d7b73c3`, archived.
- ✅ Defect 207's "unfiled panic" line in stream 2 was stale: re-measured on master, closed.
