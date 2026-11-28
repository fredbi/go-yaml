> [!NOTE]
> 📦 Closed 2026-11-27 by Fred and archived. Both halves done: the 1 TiB cap is on master, and code scanning is at zero
> open alerts. One known gap stays, by Fred's call: trajectory 4's scan past 2^31 (no cursor seam). The +1.2% B/op drift
> on parse is accepted.
>
> Previous: 2026-11-27 (evening) -- CodeQL half done. Both scan workflows re-enabled with `workflow_dispatch`
> (`11160438`). The fresh analysis found a real bug behind the float conversion alerts, fixed as stream 2 defect 218
> (`bc76a2c4`); the rest dismissed as false positives, CodeQL alerts at zero. x/crypto bumped (merged)
> (`321689b0`), not merged.
>
> Previous: 2026-11-27 -- lab merged to master (ff to `4f080651`). The 1 TiB layout costs no time and +1.2% B/op on parse.
> The scanner bench's +8.45% B/op was a new Scanner per run crossing the 768 -> 896 B size class; a reused Scanner allocates 0 B.
> The benches now reuse one (`d9459cfe`). The CodeQL half stays open.
>
> Previous: 2026-11-26 -- lab opened on `lab/offset-width` (`.worktrees/offset-width`, from `fd6a49c2`). The lab builds the
> 1 TiB layout and measures each layer; see "The lab" below.
>
> Previous: 2026-11-24 -- drafted from a read-only survey of master `6046ef22`. Nothing built. Two calls for Fred below
> (the target cap, and whether the CodeQL half stays in this stream).

# Stream 18 -- Lifting the 2 GiB cap, and the integer-conversion alerts

## Summary

The scanner rejects a source of 2 GiB or more (`maxSourceLen = math.MaxInt32 - 1`, `internal/scanner/source.go:23`), because
every byte offset, line, column and token sequence number is 32 bits wide. This stream widens what must be widened, keeps
`token.Token` at its current size if it can, and clears the integer-conversion alerts CodeQL raises.

The two halves were listed separately. The survey shows they barely overlap: CodeQL flags none of the int32 narrowings, and the
three open conversion alerts sit on number parsing, not on offsets. See the appendix.

Open issues found by the 2026-11-24 sweep that are not about this stream live in [stream 22](../22-open-issues.md).

## Context

- **Why 32 bits.** `13c4783a` (2026-08-24) took `Position` from four `int` (32 B) to four `int32` (16 B) and `Token` from 96 B to
  72 B, for 4.3% fewer parse bytes. `3275fb1a` (2026-09-03) packed `Offset` and `IndentNum` into one `where uint64`, so the token
  fits the register ABI; `TestTokenFitsTheRegisterABI` holds it at 8 registers. `Token` is 56 B today, `Position` 16 B.
- **Why the cap is one check.** `115ee441` (2026-09-06) added `maxSourceLen` so no position can wrap. `validateSource` and
  `validateJSONSource` return `ErrInvalidToken` ("a source must be under %d bytes"). `posInt` (`source.go:61`) narrows the counts
  and carries the only gosec G115 `nolint`. One check per document replaced checked conversions at 11 sites.
- **What a wider cap touches** (file:line from the survey, to re-check when work starts):
  - `token`: `Position.Line`/`Column` (`position.go:19-20`), the `where` packing and its mask (`:25`, `:29`), `Offset`,
    `IndentNum`, `SetOffset`, `At` (`:32-44`), `Token.end` and `EndOffset` (`token.go:39`, `:368`), `EndLine` in 32 bits of
    `spans` (`:195`), `CommentBreaksAbove`/`TrailingBreaks` (`:201-227`), `EndLine int32` (`:293`). All public.
  - scanner: cursor `idx`, `size`, `origin*` (`cursor.go:25-36`); `line`, `column`, `indentNum`, flow counters, `flowIndent`
    (`scanner.go:~29-42`); `context.go:265`; indent columns in `multiline.go:334`, `:490-494`.
  - parser: tape `seq int32` (`group/tape.go:23,41,51`), `arena.Run` seqs, `Take`, `Release` (`arena/run.go:54-163`),
    `walk.go:379`, `:710-736`, `anchorFrom []int32` (`api.go:64`), `version.go:79`, `key/set.go:30`, `key/ledger.go:53`. These
    count tokens, and a token count is bounded by the byte count.
  - ast and codec: `extent` and `held` (`verbatim.go:104`, `:289`), `rendered.go:37,45`, `path.go:42`, `codec/jsontoken.go:311,870`,
    `codec/encode.go:488`.
- **Layouts measured on paper** (none built):
  - all `int`: 72 B, 9 registers -- breaks the ABI test.
  - `Offset` and `end` as `int64`, the rest `int32`: 64 B.
  - `uint32` offsets and seqs, signed sentinels reviewed: 56 B, cap at 4 GiB.
  - `where` kept packed as a 40-bit offset and a 24-bit indent, `end` widened to `int64` in an existing padding slot: 56 B, cap at
    1 TiB, indent capped at 16 M columns. Untested.
- **A cap above 2 GiB needs the source in memory** today: every entry point takes `[]byte`. A larger cap is only useful with
  [stream 19](../19-reader-input.md), or for callers who already hold a 3 GiB buffer.

## Trajectory

1. ✅ **Fred's call: the target.** The lab picked 1 TiB. 4 GiB (`uint32`, fewest changes, same size) or 1 TiB (packed 40/24, same size if the padding
   slot holds). `int64` everywhere is out unless both fail the ABI test.
2. ✅ ⚡ **Prototype the chosen layout on a branch** and measure `BenchmarkParseBytes`, `BenchmarkWorkloads` and the register test
   before touching the scanner. Stop if bytes per op or time move by more than noise.
3. ✅ **Widen in one pass, package by package**: `token`, then `internal/scanner`, then `parser/group` and `parser/arena`, then
   `ast` and `codec`. Move `maxSourceLen` to the new bound, keep it one check, keep `posInt` as the one narrowing.
4. ⛔ 🏁 **Test the boundary without a 4 GiB fixture.** Known gap, left by Fred 2026-11-27. Done: the length predicate, `lineLimits` at its edges, a
   Position round-trip at `maxSourceLen`. Not done: a scan through the scanner with offsets past 2^31 (no cursor seam). Add a seam so a test can start the cursor near the cap (an internal option
   or a test-only constructor), and pin: the last accepted length, the first refused one, a token whose `end` crosses 2^31.
5. ✅ 😇 **CodeQL** (see appendix): fix or dismiss with a reason the three `go/incorrect-integer-conversion` alerts; bump the
   dependencies behind the three advisories on `internal/testintegration/go.mod`.
6. ✅ 📚 Update `docs/doc-site/about/status.md`, which documents the 2 GiB limit.

## The lab ⚡ 🧪

> Fred 2026-11-26: the crux is the performance impact. The lab measures before anything goes to master.

**Why one variant, not two.** Both targets keep the structs at their size. `Token` has a 4-byte pad after `end int32`, and
`TapeToken` (56 + 8 + 4 = 68 B, padded to 72) has one after `seq int32`, so `end` and `seq` widen to 64 bits for free. The 1 TiB
layout is then the 4 GiB one plus a 40/24 mask, and it stays signed, so the unsigned-sentinel audit goes away. If 1 TiB costs
nothing over noise, the 4 GiB variant answers no question. Build 1 TiB; fall back to `uint32` only if the mask shows up.

**The layout under test.**

- `Position`: `Line`, `Column` stay `int32` fields; `where` packs a 40-bit offset and a 24-bit indent. `Offset()`, `IndentNum()`
  and `At` take and return `int`. No release since the fork (newest tag v1.9.8 is from 2022), so the API change is free.
- `Token.end` and `TapeToken.seq` become `int64` (or `int`) in the pad slots.
- Scanner, parser, ast and codec counters go to `int`. `maxSourceLen` becomes `min(1<<40, math.MaxInt) - 1`, so a 32-bit build
  keeps 2 GiB.
- Two new refusals, both cheap: an indent of 2^24 columns or more, and a line count past `math.MaxInt32`. Each costs one compare
  where the scanner already counts.

**Steps, one commit each, measured after each** against baseline binaries built from `fd6a49c2`:

0. ✅ Noise floor: interleaved A/A of the baseline, 10 runs. `Workloads` geomean moves 0.56%, rows ±3-8%; `ParseBytes` rows
   ±5-32% unpinned, so ParseBytes runs pinned from here (`GOMAXPROCS=2 taskset -c 4,5`, 20 rounds): rows ±2-8% at 1000.
   B/op and allocs are exact.
1. ✅ `token` storage only (`7f4661bc`): 40/24 packing, accessors still `int32`. Measures the mask alone. ⭐⭐
   - our `Workloads`+`ToJSON` geomean -0.56% (A/A: -0.56%); `ParseBytes` pinned +0.37%; B/op and allocs identical.
   - `commented_swagger` moved -4% in ToJSON and +6.7% in Workloads, opposite signs on one document: noise.
   - Verdict: the mask is free. Calling the accessors `int` is now the only cost question.
2. ✅ Widen everything in one commit (`e40eaa1b`, 58 files): `Offset()`, `IndentNum()`, `At`, `EndOffset()`, `Extent` to `int`,
   `Token.end` and `TapeToken.seq` to `int`, every scanner/parser/ast-verbatim/codec counter with them. `Line`/`Column` stay
   int32 and narrow in `token.At` and `posInt`. Cap still 2 GiB. This is the widest version: an upper bound on the cost. ⭐⭐
   - Pinned, 20 rounds vs `fd6a49c2`:

     | bench | time | B/op | allocs |
     |---|---|---|---|
     | ours `Workloads`+`ToJSON` | +0.95% geomean (A/A 0.56%); one row +4.4% | +0.2..+1.8% | = |
     | `ParseBytes` | -2.6%, no row significant | **+2.8%**; flat-1000 +6.6%, blockscalars-1000 +5.7% | = |
     | `ScannerNextToken` | -0.9% geomean; quoted/escaped -2..-7%, **blockscalars +5..6%** | +8.45% | = |

   - Sizes, base -> s2: `Scanner` 728 -> 840, `Context` 440 -> 520 (`cursor` 120 -> 144), `MultiLineState` 88 -> 112,
     `mapKeyRef` 24 -> 32. `Token` 56 and `TapeToken` 72 unchanged, as designed.
   - Bytes, from a `-memprofilerate 1` diff of flat-1000: `key.(*Set).recordIndexed` +60 KB a run, because
     `map[mapKeyRef]token.Position` slots grow 40 -> 48 B and the index holds two entries a key; `arena.Run.advance` +4 KB a run
     (`seqs []int`). The scanner structs are a per-document constant: +0.2% on real workloads, +8% on the scanner's tiny docs.
   - Time: the blockscalars CPU diff spreads both ways (`scan` +0.13 s, `updateNewLineInFolded` -0.15 s), no hotspot, while
     quoted got 6% faster. Reads as layout ([[walk-timing-moves-with-layout]]): not settled without a padded or PGO build.
   - DESIGN.md §7 already measured the reverse (scanner counters int -> int32): +0.23%, "a wash". Consistent.
3. ✅ Trim what the 1 TiB target does not need, and measure again:
   - ✅ `mapKeyRef.base` to `uint32` (`b33363fc`, Fred's pick: every base is non-negative). `refAt` does the one conversion;
     `Set.indexed` guards every index use with `uint(base) <= math.MaxUint32`, so a mapping past that keeps the scan (no
     error path; 4 G open keys already take 128 GiB of entries). `uint(...)` keeps the 386 build compiling. Back to 24 B.
     Pinned, 20 rounds vs `fd6a49c2` (`lab18/s3/`):

     | bench | time | B/op | allocs |
     |---|---|---|---|
     | ours `Workloads`+`ToJSON` | -0.46% geomean, no row significant | +0.56% geomean (+0.14..+1.38%) | = |
     | `ParseBytes` | -0.61% geomean; nested/deepindent-1000 +3%, deepindent-100 +31% ± 21% | **+1.19%** (was +2.8%); flat-1000 +0.74% (was +6.6%) | = |

     The 60 KB came back. ParseBytes time was noisier than in step 2 (flat rows ±26-62%, load average 1.2), so the +3% rows
     are not read as a cost until the PGO step. B/op left: about +1% on every shape.
   - Profile diff of nested-1000 (`lab18/s3/nested-*.mem`): the whole remainder is `arena.Run.advance`, the `seqs []int` of each
     block (`internal/arena/run.go:104`), in both Run instantiations. `tokenarena` is flat, as `TapeToken` kept 72 B.
     Fred 2026-11-27: a 1% drift is not much. `seqs` stays `int` unless the PGO step changes the picture.
   - `arena.Run.seqs`: keep `int` (4 KB), or store int32 offsets from the block's first seq.
   - Scanner structs: leave; a per-document constant.
4. ✅ PGO builds of base and s3, to tell layout from cost. Each variant gets its own merged profile (`Workloads`+`ToJSON`,
   `ParseBytes`, `ScannerNextToken`, pinned, 1 s each), then 20 interleaved pinned rounds of the three (`lab18/pgo/`, `run4.sh`).
   PGO places and inlines from the profile, so a gap that survives it is cost; one that vanishes was layout. ✅ ⭐⭐

   | bench (PGO base vs PGO s3) | time | per-row moves |
   |---|---|---|
   | ours `Workloads`+`ToJSON` | +1.04% geomean, no row significant | -- |
   | `ParseBytes` | +1.54% geomean | blockscalars-1000 **-6.95%**, flat-100 +13% ± 38% |
   | `ScannerNextToken` | -0.17% geomean | blockscalars -2..-3%, escaped -3..-5%; commented/flow/nested **+4..+6%** |

   - The scanner rows trade signs between builds of the same scanner code (s2 and s3 differ only in `parser/internal/key`):
     blockscalars +4.9/+6.4% without PGO, -3.0/-1.7% with it; commented -2.9/-2.5% without, +5.0/+6.1% with. A row moves
     ±6% with layout, and the geomean stays inside ±1% in both builds. No row shows a cost that holds across builds.
   - PGO itself is worth about 14% on the scanner (geomean 265.8 -> 228.4 µs, base, separate runs), far above anything here.
   - Verdict: widening to `int` costs no time. The cost is bytes: +1.19% on parse, +0.56% on our workloads, all `seqs []int`.
5. ✅ The cap and the refusals (`4f080651`). ⭐⭐
   - `maxSourceLen = min(1<<token.OffsetBits, math.MaxInt+1) - 1`: 1 TiB less a byte, so the stream end's offset (= len) fits
     40 bits; `math.MaxInt` on 32-bit.
   - `lineLimits{indent, width, breaks}` in `source.go`, run by `checkSourceSize` after the length check, on both the YAML and the
     JSON path. Three refusals: a line over `MaxInt32 - 1` bytes (column stands one past), more than `MaxInt32 - 1` breaks
     (LF, CR LF, lone CR), a line opening with more than 2^24 - 1 blanks (spaces and tabs, which is what `indentNum` counts).
   - Found while writing it: the plan named two refusals, but a column overflows on one line of 2 GiB, so there are three.
   - Cost: returns at once under 16 MiB (every corpus document). Above, one `strings.IndexByte` per line: 4 GB/s on a 32 MiB source
     of 23-byte lines, against a parse at 8-18 MB/s, so under 0.5% of a parse. Breaks are counted only past 2 GiB.
   - Tests: `TestLineLimitsAtTheirEdges` reads each refusal one byte either side under limits of 3/5/2;
     `TestSourceLinesFitAPosition` ties the production limits to the Position fields; `TestValidateSourceRefusesAnIndentPast24Bits`
     reaches the indent refusal at its real limit with 16 MiB of spaces. The other two need 2 GiB and stay predicate-only.
   - Docs: `scanner.go` Performance, `DESIGN.md` §6, doc-site `about/status.md`, the vocabulary test comment.

**What counts.** Time and B/op from `BenchmarkWorkloads/*/goopenapi`, `BenchmarkParseBytes` and `BenchmarkToJSON`, with
benchstat against the noise floor. Peak live heap on the largest workload. `TestTokenFitsTheRegisterABI` stays at 8, and
`unsafe.Sizeof` of `Token` and `TapeToken` stays 56 and 72. A layer that moves past noise gets profiled alone before going on.

**Raw results** go to the session scratchpad `lab18/`; the numbers that matter get copied here.

## Actions

1. ✅ ⚡ Run the lab above. It replaces trajectory 1: the measurements picked 1 TiB. Merged 2026-11-27 (4 commits).
2. ✅ 😇 Clear the CodeQL list. Done 2026-11-27:
   - Both scan workflows had been disabled for inactivity; re-enabled, and `workflow_dispatch` added (`11160438`).
   - The float64 case in `decodeValue` was a real bug: `vv <= math.MaxInt64` admits 2^63 as a float, and `int64(2^63)`
     wraps to `math.MinInt64`. Fixed as stream 2 defect 218 (`bc76a2c4`), with Fred's ruling that a fraction into an
     integer is an error.
   - Dismissed as false positives: #61 and #71 (`ParseInteger`, bounded by `ParseWholeNumber`), #70 and #72 (CodeQL
     taints the float64 branch of the type switch from `ParseUint`). #59 and #60 stayed open on a one-off default-setup
     analysis at `1cf3cc07`; Fred cleared them.
   - Trivy #67-69: `golang.org/x/crypto` v0.55.0 -> v0.59.0 in `internal/testintegration` on `chore/bump-x-crypto`
     (`321689b0`), x/sys and x/text with it. Merged and pushed 2026-11-27; the rescan closed #67-69 as fixed. Zero open alerts. The three advisories hit `ssh` and `openpgp`, which nothing imports (only `sha3`); govulncheck reports 0.

## Open items

- ⛔ Signed sentinels: moot, offsets stayed signed `int`.
- ✅ `Line` and `Column` stay `int32`; `lineLimits` refuses a line of 2 GiB or more.
- ⛔ Narrowing `arena.Run.seqs` to win back the +1.2% B/op on parse: not done, the drift is accepted (Fred, 2026-11-27).
- ⛔ Known gap: no test scans past 2^31 through the scanner (trajectory 4).

## Achievements

- Source cap raised from 2 GiB to 1 TiB, with `Position` packing a 40-bit offset and a 24-bit indent (56 B a token), at
  no measured time cost and +1.2% B/op on parse.
- `lineLimits` refuses a line, a line count or an indent that a `Position` cannot hold.
- Code scanning at zero: one real bug found behind the alerts and fixed (stream 2 defect 218), the rest dismissed with
  reasons, the scan workflows re-enabled with `workflow_dispatch`, `x/crypto` bumped in the test module.

## Appendix -- the CodeQL alerts on 2026-11-24

From `gh api repos/go-openapi/go-yaml/code-scanning/alerts`, open only:

| # | rule | where (now) | reading |
|---|---|---|---|
| 61 | `go/incorrect-integer-conversion` | `token/number.go:575`, `-int64(u)` after `ParseUint` | guarded by `u == 1<<63` just before; looks false positive |
| 59, 60 | `go/incorrect-integer-conversion` | `codec/decode.go:1463`, `:1468` | guarded by `vv <= math.MaxInt64`; looks false positive |
| -- | 3 dependency advisories | `internal/testintegration/go.mod` | GO-2026-5932, CVE-2026-78662, CVE-2026-56855 |

Twelve conversion alerts were fixed earlier and none dismissed. CodeQL does not see the int32 offset narrowings: `posInt` is gosec's
G115, already handled by the cap. If Fred meant a sweep of every `int32(`/`uint32(` narrowing for its own sake, that is a code-quality
pass for [stream 10](10-quality-rounds.md), not a CodeQL item.
