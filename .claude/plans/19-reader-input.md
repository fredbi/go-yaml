> [!NOTE]
> Last revision: 2026-11-24 -- drafted from a read-only survey of master `6046ef22` and the paused streaming work. Nothing built.
> One call for Fred: which goal an `io.Reader` serves.

# Stream 19 -- Reading from an io.Reader

## Summary

Every entry point takes a whole `[]byte`, and `codec.NewDecoder` reads its `io.Reader` to the end before the first parse. This
stream designs real reader input: bounded memory on a large stream, a first document decoded before the last one arrives, and the
same results as the `[]byte` path. It reopens stream 3 item 6, "the last architectural move", which has been paused since
2026-08-27.

Open issues found by the 2026-11-24 sweep that are not about this stream live in [stream 22](22-open-issues.md).

## Context

- **Entry points today**, all `[]byte`: `parser.ParseBytes` (`api.go:21`), `(*Parser).Parse` (`:150`), `(*Parser).Walk`
  (`walk.go:327`); `codec.Unmarshal`, `ToJSON`, `ToJSONTokens`, `FromJSON` (`codec_api.go:85-163`); the root wrappers
  (`yaml.go:19-34`); `scanner.Init` and `InitJSON` (`internal/scanner/scanner.go:102`, `:120`).
- **`NewDecoder(io.Reader)`** (`codec/decode.go:128`) calls `codecutils.ReadAll` in `decodeInit` and keeps the bytes as
  `d.source` for error excerpts. A `*bytes.Buffer` is taken as is, a `*bytes.Reader` copied, anything else `io.Copy`d.
- **The source stays whole because of three things:**
  - `token.Origin` is a slice of the source, and must stay one for verbatim rendering (stream 3, the 2026-08-27 ruling).
  - `VerbatimFile` and error excerpts read the source back.
  - `Scanner.Init` runs `validateStream` and `firstUnprintable` over the whole source.
- **What the paused work found** (`reference/streaming-puzzle.md`, `3-performance.md`):
  1. Streaming the whole group layer cost +20-29% time for -3.5% bytes, and was reverted.
  2. The tape and progressive mode landed since: the descent reads the stream and reclaims behind it. The parser half is done.
  3. The scanner owes a chunk-shaped `firstUnprintable` and `validateStream`.
  4. `errors.Source{Text, FirstLine}` was built ahead of time for a sliding window.
  5. Multi-document streaming wins nothing on our workloads, which are single documents.
- **Peak memory is the yardstick** ([stream 17](archives/17-typed-decoder.md), Fred 2026-11-21): the walk peaks at 0.2 MB where the tree
  takes 333 MB. A reader that copies the source into a window and then holds every `Origin` gains nothing.

## Trajectory

1. 🔍 **Fred's call: the goal.**
   - (a) **Large single documents in bounded memory** -- a sliding window under the scanner; tokens a walk keeps copy their
     `Origin` out of the window. Needs [stream 18](archives/18-offset-width.md) for anything past 2 GiB.
   - (b) **Long multi-document streams** (logs, Kubernetes manifests, `kubectl get -o yaml` piped in) -- read one document at a
     time; each document is still a whole `[]byte`. Much cheaper, and it fits the decoder's one-document-per-`Decode` rule.
   - (c) both, (b) first.
2. 🔍 **Check the document splitter (b) against the spec.** A `---` or `...` at column 0 ends a document, and the spec forbids
   both inside a block scalar or a multi-line quoted scalar (`c-forbidden`). If that holds, a line reader can cut documents before
   the scanner sees them. Verify on the YAML Test Suite and the corpus: split, parse each piece, compare with the whole parse.
   Directives (`%YAML`) belong to the document they precede.
3. 📝 **(b) Document-at-a-time reader** for `codec.NewDecoder` and a `parser` stream entry. Error positions add the document's
   base line and offset.
4. 📝 **(a) Windowed scanner** -- the cursor reads chunks; `Origin` points into the window and is copied when a token outlives it;
   `validateStream` and `firstUnprintable` run per chunk. `WithComments`, `VerbatimFile` and the AST keep the whole-source path.
5. 📝 ⚡ **Measure peak heap**, not allocations, against the `[]byte` path on one large document and a 10,000-document stream.
6. 📝 🏁 **Differential test**: for every corpus document, reader input and `[]byte` input give the same tokens, the same values
   and the same errors at the same positions. Feed the reader one byte at a time as well.

## Actions

1. 🔍 Ask Fred for the goal (trajectory 1).
2. 📝 🔍 Run the splitter check (trajectory 2) as a scratch test; it settles whether (b) is a week or a month.

## Open items

- Which API: `parser.ParseReader`, a `parser.Stream` that yields documents, or both? Decide after trajectory 1.
- Does `ToJSONTokens` gain a reader entry? It already windows flow input (stream 15) and is the natural first consumer of (a).

## Achievements

None yet.
