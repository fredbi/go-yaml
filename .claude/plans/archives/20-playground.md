> [!NOTE]
> 📦 Archived 2026-12-04 by Fred, complete. The playground runs on ixgo in the browser and is live on the doc site:
> tabs, tutorial and recipe entries, "Try it" links, light/dark from the site. Nothing is pushed past `b0680c0f`.
> Leftovers below under "Notes at archive", none of them open work.
> Branch `lab/playground-yaegi` (spikes `05c40244` yaegi, `b2473f5d` ixgo) deleted 2026-12-04 by Fred; never pushed,
> so the SHAs below survive only in the local reflog until git prunes them.

# Stream 20 -- A playground on the doc site

## Summary

A page on the doc site where a reader edits a YAML document, or an example's Go code, runs it in the browser against go-yaml, and
sees the result drawn: the value, the JSON, the tokens, the AST, the colorized document. Fred's idea is `traefik/yaegi` compiled to
WebAssembly with go-yaml built in. The survey finds three blockers in yaegi today, so this stream opens on a spike that measures
them, and keeps a no-interpreter fallback in view.

Open issues found by the 2026-11-24 sweep that are not about this stream live in [stream 22](../22-open-issues.md).

## Context

- **The fork removed upstream's wasi playground** ([stream 0](0-fork-posture.md), divergence 7). Its reasons are not recorded.
- **How yaegi would host go-yaml.** go-yaml is compiled into the WASM binary, and `yaegi extract` writes symbol tables for its
  packages; only the reader's snippet is interpreted. go-yaml's own `unsafe`, `reflect` and generics then do not matter.
- **What the snippet cannot reach** (from open yaegi issues, not yet verified on a build):
  - exported generic functions: `token.Make*[T Text]`, `MeasureOrigin`, `codec.RegisterCustom*` and `Custom*[T]`
    (yaegi #1647, #1700);
  - `iter.Seq` returns: `MapSlice.Keys`, `Values`, `All`, `JSONTokens.Tokens` -- range-over-func is yaegi #1743, open;
  - Go 1.26: our `go.mod` says `go 1.26.0`; yaegi v0.16.3 (2026-11-05) declares go 1.21, and #1703 (support Go 1.24) is open.
- **Browser target.** `GOOS=js GOARCH=wasm` runs in a browser through `wasm_exec.js` and `syscall/js`. `wasip1` needs a WASI shim
  in the page. No source shows yaegi running on `GOOS=js`.
- **The doc site** is Hugo with the Relearn theme. Example pages quote real Go through the `code` shortcode
  (`hack/doc-site/hugo/layouts/shortcodes/code.html`), and the sources are 22 `example_test.go` files (17 recipes, 5 tutorial) in the `docs/examples`
  module, so every example runs under `go test` with checked output.

## Trajectory

1. ✅ 🧪 **Spike yaegi** on a lab branch: a `GOOS=js` host with go-yaml's extracted symbols, running three of the 16 examples
   unchanged. Record: does it build on Go 1.26, the `.wasm` size raw and gzipped, start-up time, and which examples fail and why.
2. ✅ **Fred's call, on the spike's numbers: interpreter or not.** Settled 2026-12-04 (Fred): ixgo, the reader edits and
   runs Go. The one limit, compared with go.dev/play, is the import list (go-yaml and 23 standard packages); Fred accepts it.
   - (a) **yaegi**: edit and run Go. Examples that use generics or `range` over an iterator need a rewrite or stay read-only.
   - (b) **No interpreter**: one compiled `GOOS=js` module exporting a few functions (`decode`, `toJSON`, `tokens`, `ast`,
     `colorize`, `verbatim`) with their options as a form. The reader edits YAML and options, not Go. Smaller and certain to
     build, but no Go editing.
   - (c) (b) now, (a) later if yaegi catches up.
3. ✅ 🎨 **The rendering** (merged 2026-12-04: `2d0b0f7c`, `a68a5ed8`, `3b39db28`; Fred tested it locally; not pushed). A token strip coloured by `transform/colorize`, a collapsible AST tree, the JSON, and the error drawn
   with its source window. All of it comes from existing APIs.
4. ✅ 🛠️ **Build and publish** (2026-12-04: `update-doc.yml` builds the pack, `front-end-test.yml` gates the app, dependabot covers npm; live on go-openapi.github.io/go-yaml/playground/): a `hack/` target that builds the `.wasm`, copies it into the Hugo static tree, and a CI job that
   fails when it no longer builds. Load the `.wasm` only on the playground page.
5. ✅ 📚 **Hook the examples** (merged 2026-12-04: `31880e84`, `a4cfac5d`, `bc69f6d5`; Fred tested it locally; not pushed; design below): a "try it" link on each example page that opens the playground pre-filled. The same on
   each snippet of the tutorial and the bestiary, carried over from [stream 21](21-yaml-background-docs.md)
   when it was archived on 2026-11-26.

## Actions

1. ✅ 🧪 Run the spike (trajectory 1).
2. ✅ Ask Fred whether the reader edits Go or only YAML and options (trajectory 2): Go, through ixgo.

## Next

- ✅ 🎨 **Demo on ixgo** (week of 2026-11-30, merged 2026-12-04: `89fc5046`..`8c35be3f`): a small playground page with the look and feel of the go-openapi/codescan
  playground. Reuse its library loading and its virtual file system, and run one recipe end to end in the browser. Spikes
  committed on `lab/playground-yaegi`: `05c40244` (yaegi), `b2473f5d` (ixgo). Design below.

## Demo design (2026-12-04)

### What codescan does

`hack/doc-site/genspec-wasi` in go-openapi/codescan is a Svelte 5 + Vite + CodeMirror app around a `wasip1` command:

- **One compile, one instance per run.** `scan-worker.ts` compiles the `.wasm` once with `compileStreaming`, with a
  progress bar. Each scan instantiates a fresh copy, because a `wasip1` command ends at `proc_exit`.
- **Virtual file system.** `@bjorn3/browser_wasi_shim`: the worker turns a flat `path -> bytes` map into a
  `PreopenDirectory('/src')`, and caches the encoded bytes between runs.
- **One JSON envelope on stdout** (`-format=json`): the result, the diagnostics with positions, and runtime memory figures.
- **Embedding.** `vite build` writes fixed names (`assets/playground.js`, `assets/playground.css`). `dist-to-hugo.mjs`
  copies them and the `.wasm` into `hugo/themes/codescan-static/playground/`, which is not committed. The `playground`
  shortcode mounts the app, passes the `.wasm` URL, and adds Expand and Full screen controls. CSS tokens sit in a
  `@layer` scoped to `.cs-root`, so the host page can override them.

### Measured: start-up per instance

`wasip1` build of the spike's `startup-trim`, precompiled, under wasmtime: an empty host with all exports and the 23
stdlib packages registered exits in **0.01 s**. The snippet run takes 0.12 s, of which 0.11 s is ixgo's load, type-check
and SSA. So codescan's one-instance-per-run shape costs about 10 ms. Each run also starts with a fresh `reflectx` stub
table, which closes the 512-stub open item.

### Shape

- **Go host**: module `hack/playground` (own `go.mod`, outside `go.work`, like the spikes), command
  `cmd/yamlplay`, built for `wasip1`.
  - Input: the files under the `/src` preopen. The front-end writes the reader's Go file and any `testdata/` beside it.
  - A file with `Example*` functions runs each one and checks it against its `// Output:`. Otherwise it runs `main`.
  - Output: one JSON envelope on stdout: `stdout`, per example `{name, got, want, passed, error}`, a compile error with
    file, line and column, timings (load, run) and runtime memory. Per-example output goes through a file in an
    in-memory `/tmp` preopen, as in the spike's `capture_wasm.go`.
  - `exports/` and `stdtrim/` move over from `spike-ixgo`, with a `go generate` line for `qexp`.
- **Front-end**: `hack/doc-site/playground/`, copied from `genspec-wasi`, with the `cs-` prefix renamed `yp-`.
  - Kept: tokens and base CSS, `SplitPane`, `Tabs`, `Editor`, `Toolbar`, `StatusBar`, `Booting`, the worker, theme.
  - Dropped: tracking, search, file picker, Swagger UI, options panel, diagnostics drawer.
  - Left pane: the Go file, with a tab per `testdata` file. Right pane: the output, with each example marked pass or
    fail, and want and got side by side on a failure. Runs after a pause in editing, as codescan does.
  - **Examples menu**: the recipe files under `docs/examples`, pulled in at build time with `import.meta.glob(...,
    {query: '?raw'})`, with their `testdata`.
- **Doc site**: the `playground` shortcode, a `docs/doc-site/playground.md` page, and the pack under
  `hack/doc-site/hugo/themes/goyaml-static/playground/`, not committed.
- **Branch**: `feat/playground` from master. `lab/playground-yaegi` stays as the spikes' archive.

### Out of the demo

The rendering tabs (tokens, AST, colorize: trajectory 3), the CI job (trajectory 4), the "try it" links (trajectory 5),
and the generic API that needs `qexp -src`.

## Rendering tabs design (trajectory 3, 2026-12-04)

### Goal

The output pane gains tabs beside **Output**: **Tokens**, **AST**, **JSON** and **Colorized**. Each draws one YAML
document the way go-yaml reads it. A click on a token or a node puts the editor's cursor on its text.

### Where the YAML comes from

`yamlplay` already parses the Go file with `go/parser`. Every top-level `const` or `var` set to a raw string literal is a
candidate document, and a picker above the tabs lists them by name and line: `src (line 17)`.

- 14 of the 16 recipes in the menu keep their YAML this way, 16 documents (counted 2026-12-04): `anchors` has `src`
  and `tags`, `stream` has `jobs` and `broken`, the others `src`. Without one: `versions` (YAML inline in the calls)
  and `style` (encoding only). `stream/broken` and `subtree/src` fail to parse on purpose.
- A raw string has no escapes, so a YAML offset maps to a file offset by adding the literal's start plus one. That
  makes click-to-source exact.
- An interpreted string (`"a: 1\n"`) is not a candidate: its escapes break the offset map.

Rejected: a second editor tab holding `input.yaml`, read by the Go code with `os.ReadFile`. It changes every recipe,
and the recipes are the doc site's checked examples.

Later, not now: a YAML-only entry in the menu, which skips the interpreter (trajectory 2's option b).

### What draws each tab

The host draws all four with compiled go-yaml, not through ixgo. Generics and `qexp` gaps do not apply, and a
document costs a parse, not an interpreter load. The tabs work even when the Go file does not compile, as long as it
parses.

| Tab | API | Envelope field |
|---|---|---|
| Tokens | `parser.WithTokens` | `[{type, value, line, col, offset, len}]` |
| AST | `parser.ParseBytes` with `WithComments`, walked into a plain tree | `{type, tag, anchor, value, offset, len, path, children}` |
| JSON | `codec.ToJSON` | the JSON text, or the error |
| Colorized | `colorize.New` with a `Theme` whose `Style` writes markers, not ANSI | `[{class, offset, len}]` spans |
| (error) | `errors.FormatError(err, false, true)` | message, line, column and the source window |

- **Colorized.** `colorize` writes the source unchanged round the `Style` escapes. With `Prefix` and `Suffix` set to
  marker bytes per class, the host reads back the spans and the app draws them as CSS classes. Nothing parses HTML or
  ANSI.
- **Extent of a token.** `Position.Offset()` gives the start and `Token.EndOffset()` the end, in source bytes. The
  host's `len` is their difference; block scalar content starts early (see `token/README.md`), so the app trusts the
  offsets, not `Value`.
- **Size.** The envelope grows with the document. The recipes' documents are under 40 lines, so no cap now.

### Parse options

The tabs use the defaults: YAML 1.2, comments kept. A recipe that decodes under other options (`anchors` with
`WithYAMLVersion`, `versions`) shows a document parsed as the defaults read it. Open: a row of options above the
tabs (YAML version, merge keys).

### Front end

- Restore `Tabs.svelte` from codescan; the right pane becomes `Output | Tokens | AST | JSON | Colorized`.
- The document picker sits in the tab bar and hides when the file has one candidate.
- Tokens: a strip of chips, coloured by type, with the position on hover. AST: a collapsible tree, nodes labelled
  by type and value. JSON: read-only CodeMirror with `lang-json`. Colorized: the source with classes per span.
- A click sets `cursorTo` on the editor, through `goToLine` extended to take an offset.
- Light and dark colours come from the `yp-` tokens.

### Steps

1. 📝 Host: candidates and the four renderings in `run`, with tests on every recipe.
2. 📝 App: tabs, picker, the four views, click-to-source.
3. 📝 Doc page: a sentence per tab.

### Decisions (Fred, 2026-12-04)

- ✅ YAML from top-level raw string constants and variables.
- ✅ Defaults only; no options row.
- ✅ One branch for host and app.

### As built

- `Token.EndOffset()` includes the blanks and line break after a token; the host trims them (`textEnd`).
- `AnchorNode.Text()` returns the anchored node's text (a mapping's `:`); the tree shows `AnchorNode.Name` instead.
- `.wasm` +32 KB (27.85 MB); the envelope for a recipe is 6-11 KB.
- Checked in headless Chromium: all four tabs on `anchors`, clicks on a token, a span and a node select the right
  text, the picker on `stream`, `broken`'s error drawn and its position landing on line 35.

## "Try it" links design (trajectory 5, ✅ merged 2026-12-04)

### Goal

A link on each recipe page opens the Playground page with that recipe loaded.

### Facts

- The 16 recipe pages under `docs/doc-site/examples/` quote their file through the `code` shortcode, 6 to 13 times
  a page (`region`, `output`). The shortcode already prints a "Full source" footnote under each block.
- The playground's menu holds 16 recipes (`decoding/selfdecode` is out: generic API). Each has an id: its directory
  under `docs/examples`, such as `decoding/anchors`.
- The tutorial pages (`basic`, `intermediate`, `advanced`, `more`, `bestiary`: 164 `code` blocks) quote files that
  call `docs/examples/tutorial/internal/answer`, and the bestiary reads `testdata/*.yaml`. None runs in the
  playground yet: it needs `answer` loaded as source (`ctx.AddImport`) and the testdata written into `/src`.

### Shape

- **App**: on mount, read `?example=<id>` from the page URL and open that example; an unknown id falls back to the
  first entry, as `exampleById` does now.
- **Link**: `/playground/?example=<id>`, built with `relURL` so it follows the site's base.
- **Where**: the `code` shortcode adds "Try it in the playground" beside "Full source", for a file named
  `<section>/<recipe>/example_test.go` outside `tutorial/`. To keep one link per page, the shortcode records the
  file in `.Page.Store` and links only its first block.
- **Unsupported recipes**: a `playground.unsupported` list in the Hugo config (`decoding/selfdecode`), which the
  shortcode skips. It repeats `unsupported` in `examples.ts`; a test could compare the two.

### Decisions (Fred, 2026-12-04)

- ✅ One link per recipe page, on its first block.
- ✅ The tutorial and the bestiary join the playground.
- ✅ (B): one generated snippet per tutorial section.
- ✅ One link per tutorial page, opening the page's first section.

### Tutorial: two ways in

A tutorial section shows one YAML file, then the JSON one `Example` prints from it through `answer.Print`. Counted
2026-12-04: 88 examples over 80 `testdata` files (basic 7, intermediate 17, advanced 15, more 1, bestiary 48). The
calls take four shapes: `answer.Print(f)` 76, `Print(f, parser.WithYAMLVersion(parser.YAML11))` 5,
`answer.PrintDocuments(f)` 5, `Print(f, parser.WithMergeKeys())` 2. No testdata file holds a backquote, and all are
ASCII.

- **(A) Run the files as written.** Load `internal/answer` as source (`ctx.AddImport`), write the page's `testdata`
  into `/src`, set the guest's working directory to `/src`, and add file tabs to the left pane so the reader can edit
  the YAML. The YAML tabs would need to draw `testdata` files too. One menu entry per page; the bestiary opens as
  533 lines and 48 examples.
- **(B) One snippet per section, built at build time.** For each `Example` that calls `answer`, generate a small
  file: the YAML in a raw-string `const`, `answer`'s 20 lines of printing inlined, and the Example with its
  `// Output:`. The reader edits the YAML in the Go file, the YAML tabs draw it as they do for recipes, and the
  output is still checked. Menu: 88 entries under a "Tutorial" group, one link per section.
- Recommended: (B). It needs no host change, and a section's link opens what the section shows.

### As built

- `src/lib/tutorial.ts`: `snippetsOf` matches each Example with one regex and writes the snippet; ids are
  `tutorial/<page>/<suffix>`. All 88 pass under the native `yamlplay` (one-off dump, 2026-12-04).
- Menu: 105 entries (scratch, 16 recipes, 88 tutorial) under a heading per group; max-height 32rem, scrolls to the
  loaded entry, opens leftwards inside the app.
- Store `load(id)` without a run; `App` reads `?example=` on mount.
- Shortcode: partial `playground/example-id.html` maps a quoted file to an id. A tutorial page's first block is a
  `testdata` file, so the partial also maps `tutorial/<page>/testdata/<f>` to the Example that reads it (found in
  `example_test.go` through `resources.Get`). The first block is found by scanning `.Page.RawContent`:
  `.Page.Store` and `.Page.Scratch` both kept the flag across `hugo server` rebuilds and dropped every link.
- Site build: 21 pages carry one link each (15 recipe pages, self-decoding skipped; `features/values/yaml-versions`;
  5 tutorial pages);
  the primer quotes no example.
- Not done: no test compares `playground.unsupported` in `hugo.yaml` with `unsupported` in `examples.ts`.

## Open items (closed at archive)

- ✅ The app follows the system theme, not the Relearn variant: on a dark page it can be light. Merged 2026-12-04 from
  `feat/playground-theme` (`5b29c298`): light/dark only from `--BROWSER-theme`, no colours (Fred, option 1); not pushed.
- ✅ Copied codescan files (`tokens.css`, `base.css`, `SplitPane`, `ThemeToggle`, `theme.svelte.ts`, the shortcode
  script) kept codescan's long comments. Rewritten and merged 2026-12-04 (`b0680c0f`); not pushed.

### Notes at archive

- No test compares `playground.unsupported` in `hugo.yaml` with `unsupported` in `examples.ts`.
- `printJSON` in `tutorial.ts` copies `answer.Print` by hand; Fred accepts the drift risk (2026-12-04).
- npm 10.5.0 under Node 26 crashes (`edgesOut`) on `npm install` without a lockfile and on `npm audit fix`; npm 11
  works (`npx -y npm@11 audit fix`).

- Size budget for the `.wasm`. Measured: yaegi with a 20-package stdlib 4.3 MB gzipped, no interpreter 2.3 MB. No ceiling set yet.
- Report the two `qexp -src` bugs to ixgo, with Fred's go-ahead.

## Achievements

### 2026-12-04 -- published

- Fred pushed; the playground works on GitHub Pages. Pages serves `yamlplay.wasm` gzipped (5,634,270 bytes,
  `content-encoding: gzip`). master's branch protection requires "front-end tests completed" and
  "test / tests completed".

### 2026-12-04 -- ixgo demo, merged on master

- Fred tried it and merged it ("this is great"). After his question on what Run executes, the output header names the
  mode ("runs func main" / "runs each Example function, checked as go test does"), the failed columns read
  "got printed" / "want // Output:", and the page gained a "What Run does" section.

- **`hack/playground`** (own module, outside `go.work`): `yamlplay` runs one Go file under ixgo, Example functions
  checked against `// Output:` or `main`, and writes one JSON object. `TestEveryRecipeRuns` runs all 17 recipe files
  natively; `selfdecode` must fail naming `CustomUnmarshaler`. 27.8 MB / 5.6 MB gzipped for `wasip1`.
- **Start-up per instance**: about 10 ms under wasmtime (empty host 0.01 s), so every run gets a fresh instance,
  which also resets `reflectx`'s 512 method stubs: that open item is closed.
- **`hack/doc-site/playground`**: codescan's app, cut down. In headless Chromium 159: first run 0.5 s with compile,
  then 117-181 ms per recipe; all 54 examples of the 16 recipes pass. App 153 KB gzipped.
- **Doc site**: `docs/doc-site/playground.md` (weight 45) and the `playground` shortcode; checked under `hugo server`.
  Two Relearn leaks fixed: its unlayered `button { padding: 0 }` (our controls moved out of `@layer`), and its
  `pre:not(.mermaid)` (the output pane's `pre` scoped under `.body`).
- The Chrome extension was not connected; the browser checks ran through a CDP script in the scratchpad.

### 2026-11-28 -- ixgo spike

ixgo v1.2.9 (`goplus/ixgo`, formerly igop), stock Go 1.27.4, module `hack/playground/spike-ixgo`. GopherJS was checked and
dropped: v1.21.0 requires a Go 1.21.x GOROOT, and its `go1.22` branch is unfinished.

- **Examples run unchanged**: 142 of 146. Recipes 54/58, tutorial 88/88, probes 13/13, under wasmtime with no GOROOT. The
  4 failures are `selfdecode`, which needs generic `codec.CustomUnmarshaler`.
- **Methods work**: interpreted `UnmarshalYAML`, `UnmarshalText`, `MarshalYAML`, `StructField()`, type names, `range` over
  iterators. No patched toolchain needed.
- **Generics**: `qexp -src` fails on two ixgo bugs (unused `math` import in the `token` stub; `iter.Seq` vs `iter@patch.Seq`
  inference in `codec/internal/astutils`). Not reported upstream yet.
- **Size**: 27.7 MB raw / 5.6 MB gzip with 23 stdlib packages. **Start-up** in Chromium: ~110 ms compile, then ~0.4 s to
  type-check and build SSA, ~60 ms to run (cold first run 1.1 s).

### 2026-11-28 -- yaegi spike

Go 1.27.4, yaegi v0.16.3, branch `lab/playground-yaegi`, module `hack/playground/spike` (not in `go.work`).

- **Builds** for `GOOS=js` and `GOOS=wasip1`. `yaegi extract` needs a `go/token` rename in the `ast` and `token` tables, and
  drops generic functions without a warning.
- **Size**: 46.0 MB raw / 9.7 MB gzip with yaegi's full stdlib; 19.5 MB / 4.3 MB with 20 stdlib packages. Option (b),
  go-yaml compiled with four exported functions: 8.8 MB / 2.3 MB.
- **Start-up** in headless Chromium on localhost: trimmed yaegi 57-60 ms compile + 134-150 ms to first output; option (b)
  32-37 ms + 33-40 ms.
- **Examples**: 35 of the 17 recipe files' 58 pass unchanged, the same natively, under Node and under wasmtime. 17 more need
  a rewrite (`range` over `iter.Seq` 8, `slices.Sorted` 4, `errors.AsType` 3, a yaegi interface-conversion bug 2).
  6 cannot work: `codec.CustomUnmarshaler[T]` (4), validator field errors (1), a struct name in an error message (1).
- **Blocker**: yaegi types have no methods and no name under `reflect`, so go-yaml never calls an interpreted
  `UnmarshalYAML`, `MarshalYAML` or `UnmarshalText`. yaegi's `stdlib.MapTypes` fails the same way for `encoding/json`.
  A reader can decode into plain types and call non-generic API; they cannot write a type with custom (un)marshaling.
