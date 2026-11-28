> [!NOTE]
> Last revision: 2026-11-28 -- yaegi and ixgo spikes run on `lab/playground-yaegi` (worktree `.worktrees/playground`),
> results in `hack/playground/spike/README.md` and `hack/playground/spike-ixgo/README.md` there. ixgo clears yaegi's
> blocker. Fred: (b) and go.dev/play links are known ground (testify, codescan); this stream explores the Go playground.

# Stream 20 -- A playground on the doc site

## Summary

A page on the doc site where a reader edits a YAML document, or an example's Go code, runs it in the browser against go-yaml, and
sees the result drawn: the value, the JSON, the tokens, the AST, the colorized document. Fred's idea is `traefik/yaegi` compiled to
WebAssembly with go-yaml built in. The survey finds three blockers in yaegi today, so this stream opens on a spike that measures
them, and keeps a no-interpreter fallback in view.

Open issues found by the 2026-11-24 sweep that are not about this stream live in [stream 22](22-open-issues.md).

## Context

- **The fork removed upstream's wasi playground** ([stream 0](archives/0-fork-posture.md), divergence 7). Its reasons are not recorded.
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
2. 🔍 **Fred's call, on the spike's numbers: interpreter or not.**
   - (a) **yaegi**: edit and run Go. Examples that use generics or `range` over an iterator need a rewrite or stay read-only.
   - (b) **No interpreter**: one compiled `GOOS=js` module exporting a few functions (`decode`, `toJSON`, `tokens`, `ast`,
     `colorize`, `verbatim`) with their options as a form. The reader edits YAML and options, not Go. Smaller and certain to
     build, but no Go editing.
   - (c) (b) now, (a) later if yaegi catches up.
3. 📝 🎨 **The rendering.** A token strip coloured by `transform/colorize`, a collapsible AST tree, the JSON, and the error drawn
   with its source window. All of it comes from existing APIs.
4. 📝 🛠️ **Build and publish**: a `hack/` target that builds the `.wasm`, copies it into the Hugo static tree, and a CI job that
   fails when it no longer builds. Load the `.wasm` only on the playground page.
5. 📝 📚 **Hook the examples**: a "try it" link on each example page that opens the playground pre-filled. The same on
   each snippet of the tutorial and the bestiary, carried over from [stream 21](archives/21-yaml-background-docs.md)
   when it was archived on 2026-11-26.

## Actions

1. ✅ 🧪 Run the spike (trajectory 1).
2. 🔍 Ask Fred whether the reader edits Go or only YAML and options (trajectory 2), once the spike has numbers.

## Next

- 📝 🎨 **Demo on ixgo** (week of 2026-11-30): a small playground page with the look and feel of the go-openapi/codescan
  playground. Reuse its library loading and its virtual file system, and run one recipe end to end in the browser. Spikes
  committed on `lab/playground-yaegi`: `05c40244` (yaegi), `b2473f5d` (ixgo).

## Open items

- Size budget for the `.wasm`. Measured: yaegi with a 20-package stdlib 4.3 MB gzipped, no interpreter 2.3 MB. No ceiling set yet.
- `reflectx` has 512 method stubs per `.wasm` instance; whether a long session of snippets exhausts them is not measured.
- Report the two `qexp -src` bugs to ixgo, with Fred's go-ahead.
- The Go Playground already runs public modules, so a plain "open in go.dev/play" link costs nothing and could ship first.

## Achievements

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
