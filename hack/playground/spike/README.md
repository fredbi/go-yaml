# Playground spike: yaegi on WebAssembly

A throw-away module that answers one question: can [yaegi](https://github.com/traefik/yaegi), compiled to WebAssembly with
go-yaml built in, run the doc site's examples in a browser? Nothing here ships.

Measured on 2026-11-28 with Go 1.27.4 and yaegi v0.16.3.

## Layout

| Path | Content |
|---|---|
| `symbols/` | `yaegi extract` output for go-yaml's 9 public packages, plus `symbols.go` |
| `trimstd/` | 20 of yaegi's 154 stdlib symbol tables, copied from `yaegi/stdlib` |
| `runner/` | interprets an `example_test.go` and checks each `Example` against its `// Output:` |
| `cmd/native` | runs the runner on the host, or under `GOOS=js` / `GOOS=wasip1` |
| `cmd/startup`, `cmd/startup-trim` | time interpreter set-up and one snippet, full and trimmed stdlib |
| `cmd/nointerp` | the no-interpreter option: go-yaml compiled to `js/wasm`, exporting `toJSON`, `decode`, `ast`, `colorize` |
| `probes/` | small examples that isolate one interpreter gap each; `go test ./probes` passes, so each expected output is right |
| `web/` | `index.html` times both `.wasm` builds in a browser; `nointerp.mjs` does the same under Node |

```sh
export GOWORK=off
go run ./cmd/native $(find ../../../docs/examples -name example_test.go -not -path '*tutorial*')
GOOS=js GOARCH=wasm go build -o spike.wasm ./cmd/native
node "$(go env GOROOT)/lib/wasm/wasm_exec_node.js" spike.wasm <files>
```

For `web/index.html`, build `cmd/startup-trim` and `cmd/nointerp` into `web/` as `startup-trim.wasm` and `nointerp.wasm`,
copy `$(go env GOROOT)/lib/wasm/wasm_exec.js` beside them, and serve the directory.

## Results

### Build

Both `GOOS=js` and `GOOS=wasip1` build on Go 1.27.4. yaegi's stdlib tables carry a `go1.22` build tag, so they build on any
later Go, but they list the Go 1.22 API: `errors.AsType`, `slices.Sorted` and the `iter` package are missing.

`yaegi extract` needs one fix: it imports `go/token` and our `token` under the same name in the `ast` and `token` tables. The
spike renames `go/token` to `gotoken` in those two files with `sed`.

go-yaml and its dependencies are compiled into the host, not interpreted, so assembly in a dependency matters only to the
build. `go-openapi/core/json` v0.0.3 has 4 `_amd64.s` files, in `internal/utf8x` and
`lexers/default-lexer/internal/strscan`; each package has a `//go:build !amd64` fallback (`validate_noasm.go`,
`scan_noasm.go`), which `GOARCH=wasm` links. `FromJSON` and the rest of `conversion/tojson` pass under both targets. A new
assembly file in `core/json` without a fallback would break both the yaegi build and `cmd/nointerp`.

`yaegi extract` drops generic functions without a warning: `codec.RegisterCustomMarshaler`, `RegisterCustomUnmarshaler`,
`CustomUnmarshaler` and `token.TrailingBreaksIn` are absent from the tables.

### Size and start-up

| Build | Raw | gzip -9 | Start-up |
|---|---|---|---|
| yaegi, full stdlib (154 packages) | 46.0 MB | 9.7 MB | Node 0.65 s wall |
| yaegi, `trimstd` (20 packages), `-ldflags=-s` | 19.5 MB | 4.3 MB | Chromium 57-60 ms compile + 134-150 ms to first output; Node 0.28 s wall |
| no interpreter (`cmd/nointerp`), `-ldflags=-s` | 8.8 MB | 2.3 MB | Chromium 32-37 ms compile + 33-40 ms to ready |

Chromium times come from headless Chromium on localhost, three runs, so download time is excluded. In the trimmed yaegi run,
`interp.New` plus `Use` takes 51-63 ms, `Eval` of the snippet 12-15 ms, and its first call 31-35 ms.

### The examples

17 non-tutorial files hold 58 examples. 35 pass under yaegi, natively, under Node (`GOOS=js`) and under wasmtime
(`GOOS=wasip1`). The tutorial's 5 files (88 examples) were not run: they import `tutorial/internal/answer` and read
`testdata/`.

| Cause | Examples | Files | Can a rewrite fix it? |
|---|---|---|---|
| `range` over an `iter.Seq` (yaegi #1743) panics with `nil type` at compile time. Calling the iterator by hand works, as does a `Len`/`At` loop (`probes/iter_test.go`, `probes/indexloop_test.go`). | 8 | `keyorder`, `jsontokens` | Yes |
| `slices.Sorted` missing (Go 1.23) | 4 | `comments` | Yes: `sort` |
| `errors.AsType` missing (Go 1.26) | 3 | `unknownfields` | Yes: `errors.As` |
| `codec.CustomUnmarshaler[T]` dropped by extract | 4 | `selfdecode` | No |
| go-yaml cannot see methods of interpreted types | 1 | `validate` (`StructField()`) | No |
| interpreted types have no name in `reflect` | 1 | `stream` (error reads `field .Every`, not `Job.Every`) | No |
| yaegi bug: a pointer returned by an interpreted func, passed to a compiled interface parameter | 2 | `xorder` | Yes: `var t transform.Transformer = newXOrder()` |

Under `GOOS=js` and `GOOS=wasip1`, 5 more examples fail in the harness alone: they write to `os.Stdout` directly, and
`os.Pipe` does not exist on WebAssembly. A page captures those writes by replacing `globalThis.fs.writeSync`, as
`web/index.html` does.

### The blocker: methods of interpreted types

yaegi builds an interpreted type with `reflect.StructOf`, so `reflect` sees it with no name and no methods. go-yaml finds every
customisation hook by reflection. `probes/methods_test.go` shows `UnmarshalYAML`, `UnmarshalText` and `MarshalYAML` are all
ignored on interpreted types. `%T` prints `struct { Size struct { N int }; ... }`.

yaegi's own escape hatch, `stdlib.MapTypes`, wraps a top-level argument in an interface wrapper before a compiled call.
`probes/json_test.go` shows it fails for `encoding/json` too: a nested field's `UnmarshalText` is ignored, and at top level
`json.Unmarshal` receives a non-pointer wrapper. Registering go-yaml's entry points in `MapTypes` made `codec.Unmarshal` fail
with `decode target is not a pointer`.

A reader of the playground can therefore decode into plain structs, maps and slices, and call any non-generic go-yaml function.
They cannot write a type with its own `UnmarshalYAML`, `MarshalYAML`, `UnmarshalText` or validator field errors.
