# Playground spike: ixgo on WebAssembly

A throw-away module, the sequel to `../spike` (yaegi). Same question: can an interpreter compiled to WebAssembly, with go-yaml
built in, run the doc site's examples in a browser? Nothing here ships.

Measured on 2026-11-28 with Go 1.27.4 (stock toolchain) and [ixgo](https://github.com/goplus/ixgo) v1.2.9, the renamed
`goplus/igop`.

## Layout

| Path | Content |
|---|---|
| `exports/` | `qexp` output for go-yaml's 9 public packages, without `-src` |
| `stdtrim/` | blank imports of the 23 `ixgo/pkg/...` standard-library packages the examples need |
| `runner/` | type-checks an `example_test.go`, then runs each `Example` in a fresh `ixgo.Interp` and checks its `// Output:` |
| `cmd/native`, `cmd/native-trim` | run the runner with ixgo's full stdlib bundle, or with `stdtrim` |
| `cmd/startup`, `cmd/startup-trim` | time one snippet that decodes into a type with its own `UnmarshalText` |
| `probes/` | copied from `../spike`; `go test ./probes` passes, so each expected output is right |

```sh
export GOWORK=off
go run ./cmd/native-trim probes/*_test.go $(find ../../../docs/examples -name example_test.go)
GOOS=wasip1 GOARCH=wasm go build -o ixgo.wasm ./cmd/native-trim
wasmtime run --dir "$ROOT::$ROOT" --dir "$TMP::$TMP" --env SPIKE_TMP="$TMP" \
  --env SPIKE_ANSWER="$ROOT/docs/examples/tutorial/internal/answer" ixgo.wasm <absolute paths>
```

`SPIKE_TMP` holds the files that stand in for `os.Pipe` on WebAssembly. `SPIKE_ANSWER` registers the tutorial's
`internal/answer` package as interpreted source: natively ixgo finds it with `go list`, which WebAssembly cannot run.

## Results

### Build

`GOOS=js` and `GOOS=wasip1` both build on the stock Go 1.27.4. ixgo needs no patched toolchain: the `goplus.ifacefuncval`
build tag and `iface_patch` are optional, and the default `reflectx` method stubs work on wasm.

`qexp` skips generic functions without `-src`: `codec.CustomUnmarshaler`, `CustomMarshaler`, `RegisterCustomMarshaler`,
`RegisterCustomUnmarshaler`, `token.MeasureOrigin` and `token.TrailingBreaksIn`. With `-src`, two packages fail to load:

- `token`: the exported source stub keeps `import "math"` after dropping the bodies that used it;
- `codec`: the stub imports `codec/internal/astutils` from source, and `slices.Collect(n.Entries())` at `astutils.go:107`
  fails to infer `E`. The compiled `ast` export returns the real `iter.Seq`, and interpreted source sees ixgo's patched
  `iter@patch.Seq`.

Both are ixgo bugs. Neither is reported upstream yet.

### Examples

| Set | Pass | Fail | Where |
|---|---|---|---|
| probes (`../spike/probes`) | 13 | 0 | native, Node, wasmtime |
| recipes, 17 files | 54 | 4 | native, Node, wasmtime; all 4 are `selfdecode`, which needs `codec.CustomUnmarshaler` |
| tutorial, 5 files | 88 | 0 | native, wasmtime |

The yaegi spike's blocker is gone. Interpreted types keep their methods and their names under `reflect`: go-yaml calls an
interpreted `UnmarshalYAML`, `UnmarshalText` and `MarshalYAML`, sees `StructField()` on validator errors, and `%T` prints
`probes_test.Doc`. `range` over `iter.Seq`, `slices.Sorted` and `errors.AsType` all work, and so does the interface conversion
yaegi got wrong. Every example runs unchanged; none was rewritten.

Under Node, ixgo can read standard-library source from GOROOT on disk; a browser cannot. The wasmtime runs preopen only the
repository, so they stand for the browser: the trimmed set passes there with no GOROOT. Chromium needed `cmp` and `math/bits`
added to `stdtrim`, because ixgo's `GOOS=js` build loads `slices` from source.

### Size and start-up

| Build (`GOOS=js`, `-ldflags=-s`) | Raw | gzip -9 |
|---|---|---|
| ixgo, full stdlib bundle | 52.6 MB | 10.7 MB |
| ixgo, `stdtrim` (23 packages) | 27.7 MB | 5.6 MB |
| yaegi, 20 packages (`../spike`) | 19.5 MB | 4.3 MB |
| no interpreter (`../spike/cmd/nointerp`) | 8.8 MB | 2.3 MB |

`cmd/startup-trim` in headless Chromium on localhost, three runs (download excluded):

| Run | Compile | Load, type-check, SSA | Run |
|---|---|---|---|
| 1 (cold) | 269 ms | 1.13 s | 143 ms |
| 2 | 116 ms | 420 ms | 61 ms |
| 3 | 109 ms | 353 ms | 57 ms |

Each run of a snippet type-checks it with `go/types` and builds SSA before it runs, so ixgo answers in about 0.5 s where yaegi
answers in about 0.2 s. Under Node the same snippet loads in 250 ms.

## Open questions

- `reflectx` installs each interpreted method into one of 512 precompiled stubs. A page that runs many snippets in one
  `.wasm` instance may exhaust them; reload the instance, or generate a larger table with `icall_gen`. Not measured.
- Generic go-yaml API needs `qexp -src`, blocked by the two bugs above.
- The page must hand ixgo every interpreted package (`ctx.AddImport`) and every file an example reads (`testdata/`), through a
  virtual file system.
