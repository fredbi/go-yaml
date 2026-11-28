> [!CAUTION]
> **Archived 2026-11-24 by Fred: finished.** `ToJSON` stays +9.46% against `25554c9`, none of it in the parse layer and most of it
> the fork itself (+5.80%); no single mechanism tested explains the rest, and taking it back needs the codec performance round Fred
> parked. Against unmarshal-then-`json.Marshal`, `ToJSON` is 1.57x faster and allocates 1.4 million fewer objects on golang_source.
> Every open item (the path option, `emit`'s per-token checks, the sink loop, the split benchmarks) is ⛔ won't do for that reason.
> The byte-sink lab (-0.68%) was commit `4ae6c58f` on branch `lab/tojson-sink`, deleted 2026-11-24 with its worktree.
> Regressions are caught by [stream 22](../22-open-issues.md) action 1.7. Do not update this document.

> [!NOTE]
> Last revision: 2026-11-24 sweep. Nothing in this stream has been built: `emit` still calls `step` on every token, the
> split-cost benchmarks are not in the tree, and Fred's question on sharing below `emit` is unanswered. Every item stays
> open and parked with the stream.
> Previous: 2026-09-18 — ⛔ **parked by Fred** after the sanity pass and the lab. The regression is not
> moot (**+9.46%** against the fork point, none of it in the parse layer), the machinery is not what pays for
> it, and taking it back means an in-depth performance round on the codec. Against the route a yaml/v3 user
> writes, `ToJSON` is still 1.57x faster and allocates 1.4 million fewer objects on golang_source.
> Previous: 2026-09-15 — opened. Fred read the cost of one reading as a performance question rather than a
> correctness one and asked for a plan of its own, on the day [stream 11](11-json-tokens.md) closed.

# Stream 14 — what one reading costs `ToJSON` [⚡]

## Summary

`codec.ToJSON` used to walk a document with a writer of its own. Since `e0e2f56` and `5d9e051` it is twelve lines
over `codec.ToJSONTokens`: range the tokens, append each through `appendJSONToken`. One reading of aliases, merges,
tags and refusals now serves both converters, and the defect class where the two disagreed is gone.

It costs **5.9% in time and 17.7% in allocations** against the writer it replaced. The conversion itself roughly
doubled — the parse hides most of it. About 40% of the regression is the emitter maintaining a state machine that
`ToJSON` never reads: `jsonTokener.step` keeps `JSONTokens.depth` and the `jsonPathFrame` stack so `Path` and
`Depth` can answer, and the byte sink asks for neither.

This stream decides whether to pay it or recover it, and how much of it can be recovered without giving back the
one reading.

## Context

Measured 2026-09-14 and 2026-09-15 on an AMD Ryzen 7 5800X, interleaved runs of separately built test binaries,
benchstat at `-count=8`. Two sequential `-count=6` runs of the same pair reported +2.95% and -1.24%, so interleaving
is not optional on this host.

**Against `25554c9`, the last commit where `ToJSON` had its own walk:** +5.9% geomean sec/op with every row at
p≤0.005, and +17.7% geomean allocs/op (azure_swagger 202 → 251, golang_source 207 → 283). B/op is unchanged to
within 0.01% — the extra allocations are small and the parse dominates.

**Where the time goes.** The floor is `parser.Walk` with a visitor whose `Enter` and `Leave` return true. Medians
of 6, in ms:

| workload | parse floor | old converter | emitter | sink loop | new converter | growth |
|---|---|---|---|---|---|---|
| azure_swagger | 18.5 | 1.5 | 1.5 | 1.5 | 3.0 | 1.99x |
| canada_geometry | 13.7 | 1.1 | 1.8 | 0.4 | 2.3 | 1.98x |
| citm_catalog | 40.8 | 2.8 | 4.3 | 1.4 | 5.7 | 2.05x |
| commented_swagger | 18.7 | 1.7 | 1.8 | 2.0 | 3.7 | 2.19x |
| golang_source | 129.1 | 11.4 | 14.8 | 5.2 | 20.0 | 1.75x |
| twitter_status | 20.3 | 2.5 | 1.6 | 2.4 | 4.0 | 1.61x |

The parse is 85-90% of the run. The emitter is the larger half of the new cost everywhere but twitter_status, so
this is not the price of going through tokens to reach bytes.

**Inside the emitter, bookkeeping beats production about 3 to 1.** Profiling the emitter alone on citm_catalog:
`jsonTokener.step` 1.45% flat, `wellFormed` 0.58%, `emit`'s own body 1.74%, against `emitScalarNode` plus
`scalarToken` at 1.2%. For every token `emit` runs the two-root check, the tag-peek hold, the suppress check, the
budget count, the merge-buffer check, the omap hold, `wellFormed`, then `step`.

**The one measurement that names a fix.** Deleting the `t.step(tok)` call and re-measuring: **-2.4% geomean**
(azure_swagger -4.3%, p=0.009; the other five move the same way below significance). That would put the gap at
roughly +3.4%.

⚠️ A profile of the whole `ToJSON` run says none of this. It puts the entire conversion under 5% with
`jsonTokener.Enter` at 4.85% cum and no hot spot, because the parse drowns everything. The floor benchmark and a
profile of the stage alone are what found it.

## What the sanity pass measured — 2026-09-18

Fred asked whether the regression is now moot, and if not, why sharing one reading cost anything. Measured on
an AMD Ryzen 7 5800X, separately built test binaries of `internal/analysis` run interleaved, `-count=8`,
benchstat. `internal/analysis` and `internal/analysis/workloads` have not changed since `25554c9`, so every
binary runs the same benchmark code over the same six documents.

**It is not moot. `ToJSON` is +9.46% geomean sec/op against `25554c9`**, rows from +7.99% to +11.11%, every
one at p≤0.002. Allocations are +4.71% (they were +17.7%) and B/op is +0.19%.

**The gap splits in two, and both halves are real.**

| step | geomean sec/op |
|---|---|
| `25554c9` -> `5d9e051`, the fork itself | **+5.80%** |
| `5d9e051` -> master, 44 commits | **+3.77%** |

The first reproduces the +5.9% recorded on 2026-09-14 to within a tenth of a point, which is the harness
checking itself across four days.

**The parse layer accounts for none of it.** `BenchmarkWorkloadTokenize` and `BenchmarkWorkloadParse` are
unchanged across the fork -- geomean -1.63%, no row significant. A walk floor built for the occasion --
`parser.New(parser.WithOmitNodePaths(), parser.WithJSONCompatible()).Walk(src, v)` with a visitor that does
nothing, written against each side's own `Visitor` -- is flat too: azure_swagger 17.91 -> 18.08,
citm_catalog 39.99 -> 40.37, golang_source 127.0 -> 128.0 ms. Only canada_geometry (-1.55%) and
twitter_status (+2.09%) move at all.

**So the whole gap is the conversion stage**, which is `ToJSON` minus that floor, in ms:

| workload | fork stage | master stage | growth |
|---|---|---|---|
| azure_swagger | 2.32 | 3.99 | 1.72x |
| canada_geometry | 1.19 | 2.30 | 1.93x |
| citm_catalog | 4.16 | 7.01 | 1.69x |
| commented_swagger | 2.28 | 3.60 | 1.58x |
| golang_source | 14.6 | 24.4 | 1.67x |
| twitter_status | 3.23 | 4.99 | 1.54x |

**Inside master's stage**, measured with a third benchmark that ranges the tokens and drops them, so the
emitter and the byte sink are separated (ms, medians of 6):

| workload | walk floor | emitter | sink loop | stage |
|---|---|---|---|---|
| azure_swagger | 18.23 | 2.39 | 1.43 | 3.82 |
| canada_geometry | 13.86 | 1.84 | 0.58 | 2.42 |
| citm_catalog | 40.10 | 6.28 | 1.74 | 8.02 |
| commented_swagger | 18.64 | 2.34 | 1.50 | 3.84 |
| golang_source | 127.0 | 18.7 | 5.4 | 24.1 |
| twitter_status | 20.00 | 2.57 | 2.49 | 5.06 |

On four of the six, the emitter alone now costs more than the whole old converter did.

### Why the fork itself cost 5.8%

Not the rule reading. Reading `jsonWriter.Enter` at `25554c9` beside `jsonTokener.Enter` on master, the two
run the same checks in the same order: the directive standing at a document's root, the merge frame, then
`isMergeKey`. What changed is what happens after the rules. The old writer appended bytes to one buffer. The
new one fills a `JSONToken` -- a string, a `token.Position`, a kind and a bool -- runs `wellFormed`, runs
`step`, hands it to `yield`, and `ToJSON`'s loop switches on `Kind` and appends.

No coroutine is involved: `JSONTokens.Tokens` is an `iter.Seq` and the walk pushes straight into `yield`, so
the 62 ns a token `BenchmarkPullOverhead` prices for `iter.Pull` is not being paid here.

A CPU profile of the emitter alone on citm_catalog puts `jsonTokener.Enter` at 510 ms of 6.01 s (8.49% cum)
and `Leave` at 120 ms. Inside `Enter`: `enterKey` 170 ms, `emitScalarNode` 70 ms, `open` 80 ms, and 160 ms in
the preamble that runs for every node whatever the document holds -- `isMergeKey` 50 ms, the
`In()`/`IsKey()`/`settleEntry` check 80 ms, `Document()` 30 ms. `emit` is 100 ms, of which `step` is 70 ms.

### The 44 commits since cost another 3.8%, and nothing tested explains it

A first bisect put it on the two walk-interface commits -- `9c53845` (`Enter` and `Leave` return an error)
+1.89%, `37123a0` (`Step` replaced by `Cursor`) +2.08% -- and read the cause as interface dispatch. Fred
answered that `Cursor` had beaten `Step` on other paths and that returning one pre-allocated error had
measured as a trifle. He was right to push: four mechanism tests followed and every one came back null.

**Not `errors.Is` on the skip path.** `jsonTokener.enterKey` returns `SkipNode` for every mapping key, and
the walk runs two `errors.Is` per skip -- one for `KeepNode` at `walk.go:434` and `:567`, one for `SkipNode`
at `:437` and `:571`. Putting an identity comparison in front of both changes nothing: no row significant in
either direction, one at +1.25% and one at -2.03%.

**Not the tape release on a skip.** `18189fd` against its parent: **+0.10%** geomean, no row past noise.

**Not the token position the struct used to carry.** `37123a0` dropped `Step.At`, so the converter went from
`t.open(JSONObjectStart, at.At)` to `t.open(JSONObjectStart, nodeAt(n))`, which calls `GetToken` per emitted
token. Making `nodeAt` return an empty position costs **-0.47%**, no row significant.

**Not the walk machinery.** Across `9c53845` the walk floor is flat on all six workloads while `ToJSON`
moves, so whatever it is lands on the converter's own path.

**What a cursor read does cost**, priced on master against the do-nothing floor with a visitor that calls the
four methods `jsonTokener.Enter` calls: azure_swagger +0.30, canada_geometry +0.19, citm_catalog +0.84,
commented_swagger +0.02, golang_source +1.1, twitter_status +0.32 ms -- 0.1% to 2.1% of a run.

⚠️ That prices **calling the cursor at all**, not the interface against a value struct. Nothing here compares
the two at equal work, so the claim that "an interface call does not inline where a struct field load did" is
**withdrawn**: it was never tested, and Fred's reading that `Cursor` beat `Step` elsewhere stands.

⚠️ The per-commit splits are weak. `9c53845` read +1.89% in the first bisect and +1.5% with two of six rows
significant in the second. Go benchmarks move 1 to 2% with code layout between builds. Read the range figures
as the measurement and the two commit figures as indications.

### With PGO on both sides — Fred's test, 2026-09-18

If code layout were hiding or inventing the gap, building each version against its own profile would close
it. It widens it.

Each commit was profiled with its own `BenchmarkToJSON` run, rebuilt with `go test -c -pgo=<its profile>`,
and all six binaries interleaved, `-count=8`:

| comparison | no PGO | PGO on both |
|---|---|---|
| `25554c9` -> master | +9.64% | **+11.29%** |
| `25554c9` -> `5d9e051`, the fork itself | +5.80% | **+7.00%** |
| `5d9e051` -> master, 44 commits | +3.77% | **+4.01%** |

So the regression is structural. Layout luck is not carrying it, and the non-PGO figures understate it.

📌 **And PGO itself gets less out of the newer code**: it is worth -9.68% at the fork point, -8.90% at
`5d9e051` and -8.32% on master. That 1.36-point spread is close to the whole widening, and it points the
same way as everything else here: what the converter now does per token -- fill a struct, call `yield`,
switch on the kind in the sink -- gives the compiler less to work with than appending bytes did.

### The lab — branch `lab/tojson-sink`, 2026-09-18

Fred's design: share at a lower level, give `ToJSON` its own loop, make `appendJSONToken` a method beside
`emit`, and split `emit` before the sink. Built as `4ae6c58`, both modules green, the corpus guard
`TestJSONTokensRebuildWhatToJSONWrites` passing.

What it does: `jsonTokener` carries the sink, `emit` appends the text itself where `text` is set, `step`
keeps the frames `wellFormed` reads either way and the pointer bookkeeping only for a range body, and
`JSONTokens.read` drives both. The options are settled once in `ToJSONTokens`.

⚠️ **One thing the design has to account for**: `step` cannot move to the token side whole, because
`wellFormed` reads the same frame stack -- `frames[n-1].array` and `.wantsKey`. So the earlier -1.58% for
deleting `t.step(tok)`, and stream 14's -2.4% before it, both measured a deletion that silently disables a
refusal rule. They are upper bounds, not the price of making `Path` and `Depth` opt-in.

**Result: -0.68% geomean, no row significant.** The yield closure is not what the conversion pays for.

**Six targeted removals, six nulls.** The identity fast path for `errors.Is`, the tape release commit
(+0.10%), `nodeAt` returning nothing (-0.47%), this lab (-0.68%), and never reading `node.Duplicates` in
`newAllowedRepeat` (-0.42%, though the profile reads `settleEntry` at 2.68% of the run on a document with no
merges). Only deleting `step` whole moved anything, and it broke a rule to do it.

### Where the cost actually is

Profiles of the same document, `citm_catalog`, 6 s each:

| frame | `25554c9` | master with the lab's byte sink |
|---|---|---|
| `Enter` | 3.52% cum | **10.54% cum** |
| `Leave` | 0.84% | 1.34% |

The new `Enter` costs three times the old one, with no iterator and no path bookkeeping under it. Inside it,
nothing is large: `enterKey` 2.51%, `settleEntry` 2.68%, `emit` 4.68%, `appendJSONToken` 2.01%,
`emitScalarNode` 1.84%, `keyName` 1.34%. That is why every single removal reads as noise -- the cost is
about ten small operations per token, not one.

The structural difference is the chokepoint. The old writer decided and appended at the same place:
`w.separate(at)`, then the bytes. The new one fills a `JSONToken`, carries it into `emit`, and `emit` runs
eight guards -- `extraRoot`, the tag peek hold, `suppress`, the budget count, the merge buffer, the omap
hold, `ended`, `wellFormed` -- before anything is written.

### What the 10% is measured against — Fred's ruling, 2026-09-18

⛔ **The stream is parked here.** Fred: "moving further means an in-depth analysis of the codec for
performance. We'll do that some day, but for now even 10% slower it still kicks, compared to the way you do
that with go-yaml/v3." Measured before parking it, so the figure is ours and not an impression --
`yaml.ToJSON(src)` against `v3.Unmarshal(src, &v)` then `json.Marshal(v)`, six workloads, medians of 6, and
v3 reads all six:

| workload | ToJSON | the v3 route | ratio |
|---|---|---|---|
| azure_swagger | 22.30 ms | 33.54 ms | 1.50x |
| canada_geometry | 16.36 ms | 46.39 ms | 2.84x |
| citm_catalog | 48.60 ms | 61.50 ms | 1.27x |
| commented_swagger | 22.93 ms | 36.52 ms | 1.59x |
| golang_source | 155.0 ms | 205.7 ms | 1.33x |
| twitter_status | 25.30 ms | 33.34 ms | 1.32x |

Geomean 34.2 ms against 53.7 ms: **the v3 route costs 1.57x our time**, and the 9.46% we are arguing about
is a tenth of a gap we are on the right side of.

The memory figures are not close at all. `golang_source`: **4.1 MB and 219 allocations against 68.6 MB and
1.4 million**. The route materialises the whole document as Go values before writing a byte, and it also
loses what JSON cannot hold on the way through -- key order, non-string keys, the distinction our converter
refuses on rather than inventing.

⛔ **So Fred's phrase is the answer, and this lab shared at too high a level.** (2026-11-24 sweep: the question to Fred is
unanswered; he parked the stream on 2026-09-18)
Sharing at `emit` keeps the
protocol; sharing lower means the rule helpers -- `isMergeKey`, the tag reader, the alias expansion, the key
naming, `scalarToken` -- are shared as functions while each sink writes at its own decision points. That is a
real refactor and it gives back the single chokepoint, so the defect class where the two converters disagree
returns for whatever the helpers do not cover. ❓ For Fred: worth it for ~6%, or is the chokepoint the price
of the guarantee?

### The `step` fix, re-measured

Deleting `t.step(tok)` from `emit` on today's master and interleaving against master: **-1.58% geomean**
(azure_swagger -2.47% p=0.050, citm_catalog -3.20% p=0.007, golang_source -1.32% p=0.010; the other three
below significance). The figure recorded on 2026-09-15 was -2.4%. It recovers about a sixth of the gap.

## Trajectory

1. ⛔ **Make the path and depth bookkeeping something a consumer asks for** (2026-11-24 sweep: still open, parked with the stream:
   `emit` still calls `t.step(tok)` on every token (`codec/jsontoken.go:656`), and `JSONTokens` has no option to turn the frames
   off; 1.1 to 1.3 untouched)
   [⚡]
   > `step` is the only piece the byte sink provably does not need, and it is 2.4% of the whole run.

   1. ⛔ Decide the shape: an option on `JSONTokens` that `ToJSON` leaves off, or a sink that declares what it reads
   2. ⛔ Build it, with `Path` and `Depth` returning something honest when the frames are off
   3. ⛔ Re-measure against `25554c9` and against master, interleaved, `-count=8`

   ⚠️ **The figures above date from 2026-09-14 and 2026-09-15 and master is 46 commits past `25554c9`** (2026-11-24 sweep:
   re-measured 2026-09-18 at +9.46%, [stream 15](15-second-round.md) action 11; master has moved again since)
   Most of those commits touch the parser, which is 85-90% of the run. Re-measure before acting on them. The pass is written up
   as [stream 15](15-second-round.md) trajectory 5.1: interleaved `-count=8` for what a consumer gets, and the
   parse-floor stage table for what the shared reading costs.

2. ⛔ **Price the rest of `emit`'s per-token checks** (2026-11-24 sweep: still open, parked: `emit` still runs `extraRoot`, the tag
   peek, `suppress`, the budget, the merge buffer, the omap hold and `wellFormed` per token; none measured one by one)
   [⚡]
   > Seven checks run for every token. Some are constant-fold candidates, some are only live for a document that
   > carries the feature at all.

   1. ⛔ Measure each: the two-root check, the tag peek, the suppress count, the budget, the merge buffer, the omap
      hold, `wellFormed`
   2. ⛔ Ask which can be hoisted out of the per-token path — a document with no tag never needs the peek, one with
      no `<<` never needs the buffer check
   3. ⛔ Take the ones that measure

3. ⛔ **Ask whether the sink loop can be cheaper** (2026-11-24 sweep: still open, parked; `ToJSON` still ranges over the `iter.Seq`)
   [⚡]
   > 0.4 to 5.2 ms across the workloads, the smaller half. `iter.Seq` compiles the range body into a closure and
   > costs a call per token.

   1. ⛔ Measure a direct-call sink against the `iter.Seq` handover
   2. ⚠️ Keep the public `Tokens()` iterator whatever the answer: it is the API `yaml-lexer` consumes

4. 🏁 **Put the split-cost benchmarks in the tree** (2026-11-24 sweep: still open: `internal/analysis/tojson_test.go` holds only
   `BenchmarkToJSON`; no parse-floor or no-sink benchmark is in the tree)
   [🏁]
   > They were a throwaway file for the measurement above and were deleted. The gate needs them again.

   1. ⛔ A parse-floor benchmark — `parser.Walk` with a no-op visitor, over `workloads.All()`
   2. ⛔ A `ToJSONTokens`-with-no-sink benchmark
   3. ⛔ Both in `internal/analysis/tojson_test.go`, beside `BenchmarkToJSON`, named for what they measure

## Actions

1. ⛔ **Decide the shape of the path option** (2026-11-24 sweep: still open, parked; `JSONTokens.Path` and `Depth` read the frames
   unconditionally)
   (trajectory 1.1). The question is whether `JSONTokens` grows an
   option or whether the emitter learns what its sink reads. `ToJSON` is the only in-repo consumer that wants
   neither `Path` nor `Depth`; `go-openapi/core/json/lexers/yaml-lexer` wants both, and it lives in another
   repository, so the API cannot simply drop them.
   - ⚠️ `Path` and `Depth` must not silently return a wrong answer when the frames are off. Returning a zero
     depth reads as a real depth.

2. ⛔ **Restore the split benchmarks** (2026-11-24 sweep: still open; see trajectory 4)
   (trajectory 4) before anything is changed, so the gate is in the tree and
   not in a session's scratch directory.

3. ⛔ **Price `emit`'s checks** (2026-11-24 sweep: still open, waits on action 2)
   (trajectory 2) — the measurement decides whether there is a second round here at
   all, and it is cheap to run once the benchmarks of action 2 exist.

## Achievements

Nothing yet — the stream opened 2026-09-15.

The measurements it starts from are in [stream 11](11-json-tokens.md) Action 3, which carries the full table and
the profile, and in the archived row 73 of [stream 2](correctness-closed.md).
