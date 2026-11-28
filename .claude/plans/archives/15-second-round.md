> [!NOTE]
> Archived 2026-11-26 by Fred: all six areas closed. Its last open item, an oracle test at the 1024-character key
> bound, is tracked in stream 22 section 5. PGO is documented (`docs/doc-site/about/performance.md`,
> `internal/benchmarks/README.md`, `internal/benchmarks/default.pgo`), and the `ledgers` CI job runs `stateLedger`
> (`ae1a593d`); its red state is followed in stream 24.
> Previous: 2026-11-24 sweep — 2c, 3.7, 3a, 3f and 4a closed against the code. Still open: the 1024
> oracle report test (1), PGO documentation (action 4), `stateLedger` outside CI (appendix D). 5.2 and 5.3
> stay parked with trajectory 5. The walk sentinels are now `ErrSkipNode`, `ErrKeepNode`, `ErrStopWalk`
> (`af939595`); the text below keeps the old names.
> Previous: 2026-09-18 — trajectories 1, 2 and 3 are closed, and Fred read the five examples back and
> accepted them, which closes 4a. Trajectory 2 closed on measurements alone, with no code shipped; see 2b to
> 2h. Trajectory 3 reached master as 26 commits, `KeepNode` and the walking path reader included; see 3e to
> 3j. Trajectory 4's five examples and the API audit reached master as 11 commits; see 4a and 4b. 4b closes on
> three changes Fred named on 2026-09-18, which landed with two more; see 4b. All three merges are on
> master. Opened 2026-09-15. The first objectives are met, and Fred set out the quirks, disappointments and
> leads layer by layer on the day. This document holds the crossroads, the measurements taken to check it, and what
> gets decided before any code moves. Nothing here is scheduled yet; it is written to be argued with.

# Stream 15 — the second round

## Summary

The first set of objectives is reached: a conformant parser and AST, strict 1.2 with 1.1 on request, directives,
comments, tags, aliases, verbatim reconstruction, JSON both ways, Go values both ways, a unique test suite, and a
consensus position measured against other libraries. 108 defects closed and none open. That is the anchor point.

This round asks what comes next, in six areas Fred named: the scanner's architecture, the parser's flow-style memory,
the walk's interface, the AST's usability, the converters' shared rules, and splitting the test suite out.

**Four areas are done.** Fred chose the flow-style cliff on 2026-09-15 and it landed that day. The scanner and
parser handover closed on 2026-09-16 on measurement alone: the scanner is faster than the reference by a wide
margin, the descent has no hot spot, and a compiler flag beats anything we would have written. The walk's
interface closed on 2026-09-17: `Step` is gone, `Enter` and `Leave` return an error, and Fred accepted it by
reading the four call sites back. ⚠️ Read the
Context before expecting the parse layer to move the yaml/v3 comparison: it will not, and a first reading of the
measurements that tied them together was wrong.

The AST's usability round ran on 2026-09-17 and closed on 2026-09-18: five worked examples, seven builders
and lookups added, three members cut from `Node`, and three defects found (141, 142, 143). Fred read the
examples back and accepted them, and 4b's five commits finished the audit on 2026-09-18. What is left is
the converters and splitting the test suite out.

## Context

### What the parse layer actually costs, against yaml/v3

`BenchmarkWorkloadParse` (our `parser.ParseBytes` into our AST) against `BenchmarkWorkloadV3Node` (v3 into
`yaml.Node`), `-count=6`, medians. This is the like-for-like comparison for scanner plus parser; it is **not**
`BenchmarkWorkloads`, which measures the whole decode and puts us 1.28x ahead.

| workload | flow openers / KB | scan ms | our parse ms | v3 ms | time vs v3 | bytes vs v3 |
|---|---|---|---|---|---|---|
| canada_geometry | 0.0 | 7.7 | 18.0 | 26.5 | **0.68x** | **0.86x** |
| azure_swagger | 0.6 | 7.7 | 24.3 | 23.8 | 1.02x | 1.14x |
| commented_swagger | 0.6 | 8.6 | 25.0 | 25.1 | 0.99x | 1.02x |
| twitter_status | 1.7 | 10.0 | 27.7 | 22.1 | 1.25x | 1.23x |
| golang_source | 3.2 | 51.7 | 152.7 | 144.3 | 1.06x | 1.31x |
| citm_catalog | 15.1 | 16.1 | 50.9 | 39.4 | **1.29x** | **1.50x** |
| geomean | | | | | 1.03x | 1.16x |

Two things fall out of this table.

**The scanner is about a third of the parse.** 7.7 ms of 24.3 on azure_swagger, 16.1 of 50.9 on citm_catalog. Two
thirds of the time is downstream of it. A round that rebuilds the scanner's interface is aimed at the smaller third,
unless what it really changes is the handover — which is the two thirds.

⛔ **"The gap against v3 tracks flow density" — proposed on 2026-09-15 and disproved the same day.** The ordering
looked convincing: no flow at all is where we are furthest ahead, the densest flow is where we are furthest behind.
Then the flow openers were counted properly. **Every one of them in the whole workload corpus is an empty
collection** — `{}` or `[]`: citm_catalog 8,697 of 8,697, golang_source 12,106 of 12,106, twitter_status 746 of 753.
An empty collection holds nothing and releases at once, so the mechanism proposed for the gap cannot be touching it.
The column counted a character that co-occurred with the gap.

`BenchmarkFlowToJSON`'s own comment said as much before anyone measured it: *"The workload corpus was rewritten as
block YAML, so it says nothing about what flow costs."*

**So the citm_catalog gap — 1.29x time, 1.50x bytes, our worst row — is unexplained**, and the flow work will not
close it. It wants its own measurement, and that is a separate action.

### What a flow collection costs

`TestFlowGathersWhatBlockLetsGo`, the same document written both ways, peak live bytes:

| entries | block | flow | flow/block |
|---|---|---|---|
| 100 | 66K | 160K | 2.41x |
| 1,000 | 232K | 1,499K | 6.44x |
| 10,000 | 848K | 17,298K | 20.39x |
| 50,000 | 3,790K | 87,207K | 23.01x |

The ratio climbs with the document, so this is not a constant overhead: it is the absence of windowing. A JSON
document is valid YAML written entirely in flow, so `ToJSON` on JSON-shaped input gets none of it.

⚠️ The test's own comment blames `node.Values` growing, and that is no longer true — see the section below. Read the
number, not the explanation beside it.

### What the walk already does with a flow

Fred's concern on 2026-09-15: the AST and `Walk` are not designed to receive nodes that are part of the same flow of
tokens. **Measured the same day, they already are.** Walking `[{a: 1},{a: 2},{a: 3},{a: 4}]` and the block document
holding the same values produces the same shape of visit, entry by entry, with `len(Values) == 0` on every collection
at `Enter` and at `Leave`:

    Enter SequenceNode flow=true len(Values)=0
      Enter MappingNode flow=true len(Values)=0
        Enter StringNode / Leave StringNode
        Enter IntegerNode / Leave IntegerNode
      Leave MappingNode len(Values)=0
      ... three more, then
    Leave SequenceNode len(Values)=0

`holdFlowEntry` already declines to append to `node.Values` when the parse is walking and keeps nothing, so the node
side of a flow is windowed exactly as a block one is.

**Where the 23x actually is.** An allocation profile of `BenchmarkFlowToJSON`, a 20,000-entry flow document, puts
95% of it under `parser.(*reader).fill`: `group.(*Grouper).pass` 53% cum, `tokenarena.TokenArena.grow` 42% flat,
`group.stageMapKeysByValue` 33% cum, `flushMapKeysByValue` 20%. **No `ast` frame appears in the top 24.** The
grouper stages the whole flow collection before the parser sees any of it, so the token arena has to hold every
token of the flow at once.

Two things are missing on the flow side and both sit below the AST:

| windowing | block | flow |
|---|---|---|
| node arena, `markNodes` / `rewindNodes` | yes | yes |
| `node.Values` left empty on a walk | yes | yes |
| tape run, `holdRun` / `releaseRun` | yes | **no** |
| grouper staging | per entry | **the whole collection** |

So appendix C is settled: the narrow reading, and narrower than it was written. No AST type changes and no change to
what `Walk` promises a visitor. ⚠️ What does need care is that a group released early must not take with it a token
something still holds — the anchors' tape spans, and `token.Origin` for verbatim. That is appendix B's contract,
arriving sooner than expected.

### Why the grouping holds a flow at all — the catch

Fred, 2026-09-15: if the AST works fine, why group flow-style tokens at all? There is a reason, and the
specification put it there.

**A flow collection can stand as a mapping key.** `[a, b]: v` keys on the whole sequence and `{x: 1}: v` on the
whole mapping. So while a flow collection is open, no token inside it can be handed on: the collection may close and
a `:` may follow, and then every token of it belongs to a key. `keyWindow.keepFrom` says exactly that:

    func (w *keyWindow) keepFrom() int {
        if len(w.openers) > 0 {
            // A collection still open may yet close and stand as a key.
            return withKeyProperties(w.held, w.openers[0])
        }

`w.openers[0]` is the **outermost** open collection. In a document that is one flow — a JSON document — that index
is 0 from the second token to the last, `releaseWindow` hands on nothing, and every token accumulates in `w.held`.
The 23x is that, and it is the correct answer to the question as posed.

**The escape hatch is bounded lookahead, and half of it is already written.** An implicit key must be a single-line
node, so a flow collection that has crossed a line break can no longer be one. `keyBefore` already applies that rule
— it refuses `map key definition includes an implicit line break` — but it applies it **at the `:`, after the fact**,
where it could equally release the window the moment the break is passed.

The second bound is the one nobody has implemented: YAML limits an implicit key to **1024 characters**. A flow
collection longer than that cannot be a key either, whatever line it is on. Nothing in `parser/`, `internal/scanner/`
or `token/` mentions the limit today.

Together the two bound the window to one line or 1024 characters, whichever comes first, instead of to the document.
⚠️ They cover different documents, so both are needed: pretty-printed JSON is freed by the line rule, and the
minified JSON that `BenchmarkFlowToJSON` and `TestFlowGathersWhatBlockLetsGo` both write — one line, no breaks — is
freed only by the character limit.

So goccy's decision was right and incomplete: the grouping is necessary, the unbounded holding is not.

### Where the 1024-character bound binds — asked of the consensus, 2026-09-15

7.4.2 bounds *where the `:` may appear*: "the ':' indicator must appear at most 1024 Unicode characters beyond the
start of the key. In addition, the key is restricted to a single line." Fred, 2026-09-15: that says nothing about a
key carrying no `:` at all — `{a, b}` holds two keys with implicit null values — so both readings fit the words.

**Only `go.yaml.in/yaml/v3` enforces the bound at all, and it answers the question cleanly.** A plain scalar key,
which every implementation can represent, bisected at the boundary:

| shape | ≤ 1024 | ≥ 1025 |
|---|---|---|
| `key: v` — implicit key with a `:` | v3 parses | **v3 refuses** |
| `{key}` — a key with no `:` | v3 parses | v3 parses |
| `? key` over `: v` — explicit key | v3 parses | v3 parses |

v3's message is libyaml's *"mapping values are not allowed in this context"*, which is what a reader says when the
simple-key window has expired and the `:` no longer has a key in front of it. So the literal reading is the
operative one: **the bound constrains the distance to the `:`, and a key with no value is not bounded.** Neither is
an explicit `?` key.

**The consensus is three to one against enforcing it.** `perlref` — the YAML 1.2 reference parser, and the only
syntax oracle this repository has — accepts a 1,200-character implicit key, and so do libfyaml and we. Only v3
refuses.

⚠️ A collection used as a key says nothing here. libfyaml and v3 refuse `[a, b]: v` at **any** length because
neither holds a sequence in its value model, so those rows are loader verdicts and not syntax.

**The tension this creates for the flow window.** Releasing on the bound and accepting keys past it are
incompatible as stated: a released token cannot be put back into a key group. Three ways out, and the choice is
Fred's.

1. **Enforce 1024.** The window is bounded and the code is simple. It newly refuses documents `perlref` and
   libfyaml accept, which is a conformance regression against the syntax oracle, and it is the same class as
   defects 46 and 47 in reverse.
2. **Release at 1024 and re-read on demand.** Hand the window on at the bound, keep the tape position of the
   collection's start, and if a `:` does arrive, read the key back off the tape. `holdRun` and `releaseRun` already
   save tape positions, so the mechanism is there. We keep accepting what `perlref` accepts, the window is bounded
   in every ordinary document, and only a document past the bound pays.
3. **Leave the bound alone** and rely on the line-break rule only. That frees pretty-printed JSON and leaves
   minified JSON exactly where it is, which is the case the work is for.

📝 **The measurement that sizes the choice**: how many of the corpus's 21,843 cases carry an implicit key longer
than 1024 characters? If the answer is zero, option 2's fallback never runs on anything real.

### The release rules, as Fred set them out on 2026-09-15

Fred's reading, and the one this round builds to: the bound exists to stop the grammar needing unbounded lookahead,
so it governs **when a non-scalar key becomes decidable**, not the position of a `:` as such. The spec's own next
sentence agrees — *"without the above restrictions, practical one-pass parsing would have been impossible to
implement"*. Apply it where it was invented for, not across the board, so we keep the consensus on scalar keys.

Four rules, in the order they fire. The first three decide early; the fourth is the last stand. R4 was settled on
2026-09-15 and the other three follow from the grammar, so the design is closed and what remains is `keepFrom`.

**R1 — value position on the same line.** A flow collection whose `[` or `{` stands on the same line as, and after,
a `:` is that `:`'s value and can never be a key. Release at the opener, no bound needed. This is the commonest
shape of all: a JSON payload under a key, `data: [ ... ]`.

⚠️ It must be the same line. `k:` over `  [a, b]: v` is a nested block mapping whose key is the sequence, and both
we and `perlref` accept it. A `:` followed by a break decides nothing.

**R2 — a line break crossed, with no `?`.** An implicit key is a single-line node, so a collection that has crossed
a break cannot be one. Release. This frees pretty-printed JSON standing as a whole document. The exemption is
`?`: an explicit key may span lines and run to any length, and `hasNoKey` already says so.

**R3 — settled by what follows the closer.** Fred's rule: after a closer, a `,` or the enclosing closer settles that
collection as a value. ⚠️ It fires only once an enclosing collection has been released by R1, R2 or R4, because
`keepFrom` pins the window to `w.openers[0]`, the outermost.

**R4 — the 1024-character last stand, for a non-scalar key written without `?`.** Still undecidable at the bound:
record that this cannot be a key, release the window, and raise an error if a `:` arrives afterwards to claim
otherwise. This frees minified JSON standing as a whole document, which never breaks a line.

✅ **Decided 2026-09-15, Fred: bound the implicit form only.** A `?` key is exempt however long it runs. The bound
guards against **speculation**, not against size: without `?` the parser buffers not yet knowing whether it has a
key, and that is the unbounded lookahead 7.4.2 names. With `?` it knows at the first token, so the accumulation is
deliberate and costs what the author chose -- and we bound no value, so refusing `? [10MB]` while accepting
`k: [10MB]` would protect nothing. In accordance with the spirit of the specification, if not with its wording.

The error carries the remedy, so one sentence covers the whole rule:

    a non-scalar key written without "?" is limited to 1024 characters -- announce it with "?" if it must be longer

⚠️ A second remedy exists and is arguably the better way to write one: anchor the collection where it is a value
and alias it into key position. `anchor: &big [ ... ]` over `*big : v` parses here and in `perlref`, and the alias
is one short token, so the window never widens.

- ✅ **The Unicode detail costs nothing.** `Column` already counts characters, not bytes -- `internal/scanner/scanner.go`
  says so where it advances them -- and an implicit key is single-line by definition, so
  `tk.Column() - start.Column()` **is** "Unicode characters beyond the start of the key". No twist needed.
- ✅ **The risk is measurable and it is zero on everything we test.** No line exceeds 1024 characters in the six
  workloads (longest 587) or in any of the 1,206 YAML Test Suite fixtures (longest 64).
- ⚠️ **R4's assumption is wrong inside a flow mapping.** `{a, b}` holds two keys with implicit null values, which is
  how `!!set` is written, so an entry of a `{...}` is a key whether a `:` follows or not. There is no key-or-value
  question to defer there, and "assume not a key" would answer it wrongly. Inside `{...}` the entry can be grouped
  as a key at once; R4 belongs to a flow sequence and to the document level, where an entry is a value until a `:`
  says otherwise.
- 📌 This meets defect 138. We refuse `{[a, b]}` today where `perlref` accepts it, and that is the same shape R4
  reasons about, so 138 closes with these rules and not before them.

### Three things settled on 2026-09-15, after the rules were drafted

**The bound is for non-scalar keys, and the measurement is not close.** The key window holds `*TapeToken`
pointers, and the scanner makes **one token** of a scalar however long it is. The same 200,000 characters
standing as a key, parsed:

| key shape | time | bytes | allocations |
|---|---|---|---|
| one long scalar | 377 us | 487 KB | **47** |
| a flow collection | 20,280 us | 13,020 KB | **2,548** |

54x the time and 27x the memory for the same character count. A long scalar key imposes no lookahead cost, so
bounding it would refuse documents and buy nothing. **R4 applies to a non-scalar key only.**

**`!!set` does not license the implied null value; the syntax does.** All four implementations parse `{a, b}`,
`{a}`, `? a` over `? b`, and `{a, b: 1}` untagged, and adding `!!set` changes no verdict. The tag names a mapping
whose values are all null and adds nothing to the grammar. So the carve-out stands on the shape: **an entry of a
flow mapping is a key whether a `:` follows or not**, tagged or not.

⚠️ The one shape we refuse is `{[x, y]}` — tagged or untagged — which `perlref` accepts. That is defect 138.

**The consensus cannot settle this one, and it is worth writing down why.** Each oracle is disqualified for a
different reason:

- `perlref` resolves a whole document into events and has no streaming constraint to respect, so it never needs
  the bound and never enforces it;
- `go.yaml.in/yaml/v3` enforces 1024 on a scalar key but refuses a non-scalar key at any length, because it holds
  keys in a Go map;
- libfyaml refuses a non-scalar key too.

So on the question actually in front of us — where a **non-scalar** key stops being decidable — no implementation
is a witness. **We are on our own here**, and the argument has to come from the spec's stated purpose: bounded
lookahead for one-pass parsing.

📌 **Defect 138 belongs to this work.** `{[a, b]}` is refused by the same `keepFrom` and `keyBefore` machinery the
release rules rewrite, and it is the shape R4 reasons about. It closes here, not separately.

### Where an edge case gets caught — Fred, 2026-09-15

The corpus is not the place to ask for every edge case, and this round proved it twice: a flow collection past
1024 characters and a valueless collection key appear in none of its 21,843 documents, the second because the
parser refused the shape outright, so nothing could draw it. Both regressions reached master.

**The properties and the fuzzers are where this belongs**, and improving what they assert is the work. A
generator that cannot draw a shape the parser refuses is blind to it by construction, which is the trap to
design against: a property that says "what the reference parser accepts, we accept" finds it where a corpus
census cannot.

### What holds this round up

108 closed defects, every ledger ratcheting in both directions, 100% of every suite the harnesses can score, and a
generated corpus of 21,843 cases over 605 buckets. **That is what makes an architectural round affordable**: a change
this size would otherwise be a bet. Every step below is held to the same gate — both modules, the tagged ledgers, and
the conformance scores unchanged.

## Trajectory

1. ✅ **Window a flow collection, as a block one already is** [⚡] — landed 2026-09-15, `e28792c` and `94114a5`
   > The AST and the walk were never in it: the walk already received a flow entry by entry with `Values` empty,
   > and the whole cost sat in `parser/group` and the token arena.

   All four release rules are in `keyWindow.keepFrom`. `ToJSON` over 20,000 entries, identical documents:

   | shape | master | after |
   |---|---|---|
   | `[{...}]` one line -- minified JSON | 35,624,099 B/op, 2,670 allocs | **1,501,172, 106** |
   | `[{...}]` one entry to a line -- pretty JSON | 34,949,876, 2,665 | **810,930, 95** |
   | `k: [{...}]` -- a payload under a key | 35,622,136, 2,675 | **1,533,412, 113** |
   | a block sequence of small flow maps -- control | 1,622,500, 102 | 1,622,592, 104 |

   `flow_wide` is 60,003 tokens and the grouping held more than 50,000 at once; it holds 2. A one-line flow
   document of 40,001 tokens holds 285 -- the lookahead 7.4.2 allows, not the document.

   - ⚠️ **Releasing made the window slide, which revived a quadratic shift.** `TestWindowShiftStaysLinear`
     caught it: 25,000 nested brackets moved 649 million elements against a bound of 200,000. Openers now count
     from the start of the document instead of being re-indexed on each release, and a window over 256 tokens
     re-slices forward and is copied back only once the room behind it has grown past it. A small window keeps
     the in-place copy, which costs nothing when it empties -- taking that away regressed the block control from
     1.6 MB to 3.0 MB before it was caught.
   - ⚠️ **One diagnostic had to be rescued.** The descent now reaches the end of the tokens before the scanner
     has refused a badly indented continuation, so `flow: [a,` over `b,` over `c]` came out as a missing `]` at
     the `[`. `parseFlowSequence` and `parseFlowMap` prefer the complaint the reader already kept, which names
     the line at fault as libfyaml does. Twelve lines; the machinery was already there.
   - ✅ **Defect 138 closed on its own look, `8a01a77`.** The release rules left `keyBefore`'s refusal alone, so
     `{[x, y]}` still drew *could not find flow map content* after them. The cause was elsewhere:
     `parseFlowMap` read a valueless key with `parseScalarValue`. Chasing it found the rule underneath -- an
     entry of a flow mapping is a key whatever follows it, so the implicit-key restrictions do not reach
     inside one -- which also undid a refusal `94114a5` had introduced for `{[...]: v}` past 1024 characters,
     and a message `e28792c` had broken for `[a,` over ` b]: v`. Both are in `6ba92cd` and `8a01a77`.
   - 📝 The oracle evidence behind the bound -- the bisected 1024/1025 boundary, which shapes can still become a
     key, that `!!set` licenses nothing extra, and both remedies for a long non-scalar key -- was written as a
     report test and is not in the tree. `parser.TestANonScalarKeyIsBoundedUnlessAnnounced` carries the reasoning
     in its doc comment; the oracle run does not.
     ➡️ Moved to stream 22 section 5 on archiving, 2026-11-26. Still open 2026-11-24: no 1024/1025 oracle test in go-yaml or conformance-suites. The only 1,025 cases
     are `ast.TestRenderAKeyPast1024CharactersAsAnExplicitKey`, which tests rendering, not the oracle.

2. ✅ **The scanner and parser handover — closed 2026-09-16, measured and not built** [⚡]
   > Fred, 2026-09-16: "close trajectory 2. I think that the perf topic scanner/parser is mostly done by now."
   > It opened as SAX with `Visit(token.Type, *token.Token) Visitor` and the token arena moving to the scanner.
   > Eight measurements (2b to 2h) took it apart. No code shipped and none should.

   What the round established, in the order it was found:

   | # | question | answer |
   |---|---|---|
   | 2b | why is citm 1.33x v3? | v3 gets fast on 6-byte tokens; our cost is flat |
   | 2c | what is copy elimination worth? | **nothing** — the cost is the first touch of the cell, not the copy |
   | 2d | is the scanner the wall? | **no** — ours is 1.6 to 2.5x faster than v3's and allocates 300 to 5000x less |
   | 2e | where does a parse go? | descent 26%, scanner 20%, grouping 17%, cells 14%, GC 5% |
   | 2f | is a push descent faster? | by 15 ns a token, and dispatch eats 6 of them |
   | 2g | what is the descent made of? | ~110 ns a token on five of six workloads, no hot spot, three buffers |
   | 2h | should we keep going? | **no** — PGO alone is 8 to 11%, more than every hand optimisation together |

   ⛔ **Closed with it:** the arena moving to the scanner, `Next()` on the arena, the `token.Token` field reorder
   (patch parked, 0 to 4% and under the noise floor), the SAX inversion, and 2e's three local candidates.

   📌 **What survives, for whoever opens this again.** Three things PGO cannot do, none of them scheduled:
   one buffer from the scanner to the descent instead of three (2g, ~4 to 5%); a smaller tape cell; and not
   running `resolveTimestamp` on 1.2 documents or `takeLineComment` with comments off. 📚 And the one gain that
   is real and free: **tell users that go-yaml runs 8 to 11% faster under `-pgo`**, and publish a profile.

   🛠️ The lab stays alive on branch `lab/parser-layers`: `internal/analysis/v3lab` (v3's entry points, fetched
   by `fetch.sh`, plus `layers.py`) and `internal/analysis/pushpull_test.go`. Nothing on master.

2b. ✅ **What the citm_catalog gap is — measured 2026-09-15** [⚡]
   > Fred's hunch: citm is adversarial to a copy-token design because it holds a great many very small items.
   > The density is confirmed and the direction is not: v3 gets fast there, we stay level.

   Per-token cost, `-count=6`, medians, against the token counts `TestTokenDensity` reports:

   | workload | bytes/token | scan ns/tok | parse ns/tok | v3 ns/tok | ours/v3 |
   |---|---|---|---|---|---|
   | azure_swagger | 15.3 | 263 | 790 | 759 | 1.04x |
   | canada_geometry | 11.0 | 258 | 540 | 844 | 0.64x |
   | **citm_catalog** | **6.0** | 192 | **584** | **438** | **1.33x** |
   | commented_swagger | 16.2 | 259 | 790 | 749 | 1.05x |
   | golang_source | 12.9 | 186 | 547 | 515 | 1.06x |
   | twitter_status | 12.5 | 290 | 778 | 627 | 1.24x |

   **Our cost per token is flat** -- 540 to 790 ns over every workload -- and citm sits at 584, below our own
   average. **v3's varies twofold**, 438 to 844, and citm is its cheapest document by a wide margin. The gap is
   v3 getting fast there, not us getting slow.

   The mechanism that fits: a libyaml-style scanner spends much of its per-token work in proportion to the
   scalar's length, so on 6-byte tokens that part nearly disappears. Our per-token cost is more fixed and does
   not shrink with the token.

   ⚠️ **Density alone does not decide it.** canada_geometry is v3's most expensive document per token, 844, at
   11.0 bytes/token -- a large array of floats it is slow on for its own reasons, which is where our 0.64x
   comes from. Six points support the citm fact and not a general law.

   📌 **This is the argument for trajectory 2.** citm carries by far the most tokens per byte, so it is where a
   fixed per-token overhead is most exposed -- and "stop copying tokens, move the arena to the scanner" attacks
   exactly that. citm is the benchmark that would show it, and 584 -> 438 ns/token is the size of the prize.

2c. ✅ **What the handover is worth — measured 2026-09-16** [⚡] (2026-11-24 sweep: closed with trajectory 2;
   the pointer handover was never built, and `TokenArena.Add` still takes its argument by value)
   > Measured before the refactor, not after. The copy elimination is worth about 3%, and the citm gap is not
   > where trajectory 2b guessed it was.

   **One token copy costs 1.8 ns.** A throwaway probe charged 24 extra `token.Token` copies per token in
   `scanner.Context.addTokenValue`. `BenchmarkShapeParse/flow_brackets` went 127.6 -> 141.5 ms, +10.8%, medians of
   six interleaved runs of separately built binaries. The handover removes about six copies per token --
   `appendToken`, `popValue`, `recordToken` twice, `Lookback.read` twice, `TapeToken.Raw` -- so **11 ns of a
   400 ns/token parse: 2.7%**.

   **Where the citm parse goes**, GC off, `BenchmarkWorkloadParse/citm_catalog`, 60 iterations:

   | frame | share of samples |
   |---|---|
   | `reader.fill`, the whole handover leg | 48.3% |
   | -- `Scanner.scan` | 18.5% |
   | -- `group.Grouper.pass` | 15.0% |
   | -- `tokenarena.Add` | 5.9% |
   | -- the copies: `appendToken`, `TapeToken.Raw`, `popValue`, `Lookback.read` | ~4% |
   | the descent and the AST | ~50% |

   **GC is not the gap either.** Our parse against v3's node parse on citm: 50.8 vs 41.6 ms with the collector on
   (1.22x), 39.0 vs 29.6 ms with `GOGC=off` (1.32x). Turning it off speeds us 23% and v3 29%, so the ratio widens.

   **On the whole decode we are level on citm and ahead everywhere else.** `BenchmarkWorkloads`, into `any`:

   | workload | v3 | ours | ratio | v3 bytes | our bytes | v3 allocs | our allocs |
   |---|---|---|---|---|---|---|---|
   | azure_swagger | 29.4 ms | 25.0 ms | **0.85x** | 10.0 MB | 3.1 MB | 198,945 | 12,493 |
   | canada_geometry | 42.1 ms | 18.2 ms | **0.43x** | 10.5 MB | 1.15 MB | 284,122 | 37,982 |
   | citm_catalog | 54.7 ms | 55.4 ms | **1.01x** | 20.4 MB | 5.9 MB | 418,530 | 54,433 |

   v3 spends 15 ms walking its node tree into Go values on citm; we spend 2.8 ms. It wins the parse and gives the
   win back in the decode. Our parse retains 20.7 MB against v3's 13.8 MB, in 23x fewer objects.

   📌 **What this leaves.** A pointer handover is still the right shape -- it removes copies, it lets
   `Lookback.prev` and `Context.lastTk` hold the arena cell instead of a copy of it, and `arena.Add` and
   `TapeToken.Raw` merge into one write. Call it 5 to 8% on the token-dense shapes. It does not close 1.32x.
   The blocks that could are `Grouper.pass` at 15% and the descent at 50%, and neither is a copying problem.

2d. ✅ **Scanner against scanner — measured 2026-09-16, and it overturns the round's premise** [⚡]
   > Fred, 2026-09-16: v3 only exposes a decoder, so every earlier comparison measured our grouping and AST
   > against work v3 never does. Drive v3's own `yaml_parser_scan` and `yaml_parser_parse` instead.

   The lab copies `go.yaml.in/yaml/v3@v3.0.5`'s sources with the package clause changed, so its unexported
   entry points can be called with no decoder on either side. Medians of three, `-benchtime 1s`.

   **The scanner is our fastest layer, not our wall.**

   | workload | ours | v3 | v3/ours | ours B/op | v3 B/op | ours allocs | v3 allocs |
   |---|---|---|---|---|---|---|---|
   | azure_swagger | 5.10 ms | 12.86 ms | **2.52x** | 4,112 | 1,829,451 | 18 | 53,984 |
   | canada_geometry | 5.02 ms | 8.19 ms | **1.63x** | 912 | 578,201 | 5 | 28,646 |
   | citm_catalog | 9.17 ms | 17.62 ms | **1.92x** | 1,048 | 1,513,978 | 8 | 59,356 |
   | commented_swagger | 5.59 ms | 13.82 ms | **2.47x** | 4,112 | 2,540,459 | 18 | 56,014 |
   | golang_source | 34.08 ms | 70.70 ms | **2.07x** | 1,128 | 6,227,025 | 8 | 247,688 |
   | twitter_status | 6.49 ms | 10.85 ms | **1.67x** | 102,456 | 1,346,682 | 587 | 41,226 |

   We scan at 64 to 111 MB/s, v3 at 33 to 55. The Go port of libyaml copies every scalar into a fresh `[]byte`
   -- 1.5 to 6 MB and 28,000 to 248,000 allocations a document -- where our `token.Value` slices the source.
   "Packed, no memory moves" describes libyaml in C; it does not describe this port.

   **What each side spends above its scanner**, subtracting the scan from the total:

   | workload | our AST - our scan | v3 events - v3 scan |
   |---|---|---|
   | azure_swagger | 21.4 ms | 0.9 ms |
   | canada_geometry | 15.2 ms | 0.9 ms |
   | citm_catalog | 44.9 ms | 3.5 ms |
   | commented_swagger | 19.6 ms | 1.4 ms |
   | golang_source | 116.0 ms | 10.3 ms |
   | twitter_status | 21.1 ms | 1.4 ms |

   v3's parser costs 6 to 13% on top of its scanner, because it emits events and builds nothing. Ours costs four
   to thirteen times the scan.

   📌 **citm, decomposed.** Our 54.1 ms parse: scanner 9.2, grouping ~8, tape arena and the copies ~5,
   descent and AST nodes ~27, the rest GC. v3 reaches a comparable tree (`Unmarshal` into `yaml.Node`) in
   41.6 ms: scanner 17.6, events +3.5, node tree +20.5. **We win the scan by 8.4 ms and lose the build by
   20.9 ms.** The handover refactor targets the ~2 ms of copies inside that.

   ⛔ **This retires the scanner wall.** Trajectory 2 was aimed at the one layer where we are already twice as
   fast as the reference. The work worth doing is above it: `Grouper.pass` at 15% of the parse, and the descent
   and AST construction at 50%.

2e. ✅ **Where our own parse spends its time — measured 2026-09-16** [⚡]
   > Fred: the parse goes through several layers before it hands out an AST node, and a pprof listing does not
   > say which. `v3lab/layers.py` puts every symbol in exactly one layer, so the shares add to 100%.

   `GOGC=off`, `BenchmarkWorkloadParse`, 80 iterations. citm_catalog is flow-dense at 6.0 bytes/token,
   azure_swagger is ordinary block YAML at 15.3.

   | layer | citm | azure |
   |---|---|---|
   | descent | **26.4%** | 20.7% |
   | scanner | 19.6% | **26.2%** |
   | grouping | **17.5%** | 11.6% |
   | ast | 6.5% | 7.3% |
   | tape arena | 6.2% | 5.5% |
   | GC | 4.7% | 7.3% |
   | handover (`reader.fill`, `peek`, `take`) | 4.2% | 3.7% |
   | run arena | 3.9% | 3.7% |
   | token (`Lookback.read`) | 3.0% | 6.1% |
   | allocation | 3.0% | 1.8% |
   | defer | 2.1% | 1.4% |
   | keys | 1.5% | 0.6% |

   **The grouping costs 17.5% on a flow-dense document and 11.6% on a block one**, which is Fred's suspicion
   confirmed. It has no hot spot: `TapeToken.Raw` 80 ms, `TapeToken.Type` 70, `TokenGroup.Len` 50,
   `Grouper.pass` 50, `stageMapKeysByValue` 40, `TapeToken.Column` 40. Half of it is the small accessors, each
   of which tests `t.Group != nil` and reads through the group where there is one.

   **The cell machinery is 14.3% of citm** -- tape arena 6.2, handover 4.2, run arena 3.9 -- against the 2.7%
   the copies cost. `tokenarena.Add` alone is 6.2%: 7.79 million calls at **27 ns each**, which is a lot for
   handing out a slot in a chunk already allocated.

   **Where the 20.1 MB of a citm parse comes from**, same run, `alloc_space`:

   | layer | MB per parse | share |
   |---|---|---|
   | ast (`Arena` blocks) | 8.2 | 40.8% |
   | tape arena | 7.0 | 35.0% |
   | run arena | 3.1 | 15.3% |
   | descent | 1.5 | 7.6% |

   The tape is 72 bytes a token and holds all 97,430 of them, since a full parse pins the arena for the AST to
   point into. Every byte of all three arenas holds pointers, so `heapSetTypeSmallHeader` writes a bitmap for
   20 MB on each parse -- 4.7% of the parse, inside the GC bucket, with the collector switched off.

   📌 **Three candidates, in order of what the numbers support.**

   1. **`tokenarena.Add` takes its argument by value.** `reader.fill` writes the cell twice: `Add(TapeToken{})`
      copies a zero value in with its write barriers, then `held.Raw(tk, seq)` overwrites it. A `Next()` that
      hands back the slot without copying anything into it removes one 72-byte write and its barriers per
      token. Small, contained, and worth about 3% if `Add` halves.
   2. **The grouping's accessors.** 190 ms of citm's 590 ms goes to `Type`, `Column`, `Line` and `Raw` asking
      `t.Group != nil` on every read. The state machine reads a token several times per pass.
   3. **Defers in the descent.** `parseMap` sets up six, `parseSequence` four, `parseFlowSequence` three, and
      every node pays `deferreturn` walking them. 2.1% of citm, 1.4% of azure.

   ⚠️ The descent at 26.4% has no single symbol above `tokenRef.draw` at 90 ms. It is the largest layer and the
   least concentrated, so it needs a design answer rather than a patch.

2f. ✅ **Push against pull, priced in the lab — measured 2026-09-16** [⚡]
   > Fred: the earlier measurement looked at the scanner alone, where pulling won. Does the trade move when the
   > descent is built around a scanner that calls a Visitor?

   `BenchmarkPushPull` runs one grammar -- the block descent's column rule -- over the workloads under each
   delivery. `TestArmsAgree` holds every arm to the same token count and depth, so only the delivery differs.

   **`scan_pull` and `scan_push` are not contenders.** They are the two floors, with the grammar taken out:
   read every token, count it, parse nothing. They are there so each arm can be read against its own floor.

   Per token, citm_catalog, 97,430 tokens, medians of seven. **Read it by column.**

   | what the arm does | pulls (`NextToken`) | pushes (`Tokens`) |
   |---|---|---|
   | read the tokens, no grammar | 94.5 ns (`scan_pull`) | **78.4 ns** (`scan_push`) |
   | + the grammar, direct calls | 95.1 (`pull_recursive`) - 93.9 (`pull_machine`) | **80.3** (`push_machine`) |
   | + the grammar through a `Visitor` interface | -- | 85.3 (`push_visitor_ptr`) |
   | + the grammar through a `func(...) state` | -- | 87.4 (`push_state_func`) |

   Changing the column is worth about 15 ns a token. Changing the row inside the pull column is worth nothing --
   `pull_machine` against `pull_recursive` is a wash, so recursion costs us nothing. The harness's noise floor is
   about 1.5 ns a token.

   **Dispatching per token costs about 6 ns whichever way it is written.** Fred's rule is right and the numbers
   show it: Go keeps a value in the interface's data word when the value is one pointer wide, so `*ptrVisitor`
   and a func value both box nothing, and both arms allocate 1,032 B for the whole document. The 6 ns is not the
   interface -- it is losing the direct call. `push_machine` calls a concrete method the compiler inlines into
   the loop; an indirect call through an itab and one through a func pointer cost the same as each other.

   ⚠️ That 6 ns is a floor, not a ceiling. The skeleton's call site is monomorphic, so the branch predictor hits
   it every time. A real descent with a dozen states would mispredict.

   Two arms are kept out of that table because they measure a mistake and not a design:

   | arm | ns/token | B/op | what it prices |
   |---|---|---|---|
   | push_visitor_slot | 124.9 | 1,559,913 | boxing a visitor wider than one interface word |
   | push_visitor | 151.8 | 4,677,603 | `&tk` handed to an interface method, so every token goes to the heap |

   Against today's `pull_recursive`, on three workloads:

   | workload | delivery saving | push, direct calls | push, through a `Visitor` |
   |---|---|---|---|
   | citm_catalog | 14.7 ns/token | **-19.1%** | -10.0% |
   | azure_swagger | 15.8 ns/token | -13.3% | -6.7% |
   | golang_source | 12.1 ns/token | -10.9% | -5.3% |

   **Fred's hunch holds, and the earlier reading did not contradict it.** `BenchmarkPullOverhead`'s doc already
   records `NextToken` costing 15 to 20 ns a token more than `Tokens`; what it parked was `iter.Pull`, a
   coroutine, which is a different thing from a callback.

   📌 **Four findings.**

   1. **The win is the delivery, not the shape of the descent.** `pull_machine` against `pull_recursive` is a
      wash. Recursion costs us nothing; re-entering `Scanner.NextToken` costs 12 to 16 ns a token.
   2. **The interface eats about half of it.** `push_visitor_ptr` is 7.8 ns a token over a direct call.
   3. **Two implementation traps cost more than the whole design.** Handing `&tk` to an interface method puts
      every token on the heap: 72 ns a token and 4.7 MB for citm. Boxing a visitor wider than one word costs
      45 ns a token. A pointer receiver and a token slot the scanner owns remove both.
   4. **Where the 15 ns actually go.** `Context.addTokenValue` returns before `appendToken` when a yield is
      set, so the push path skips the `pending` buffer and the re-entry through the scan loop. That is the whole
      difference, and it is the argument for the scanner writing tokens where the parse will read them.

   ⚠️ **What the skeleton cannot answer.** Its grammar needs no lookahead and the real descent does, so a push
   descent would have to keep a buffer of its own and hand some of the 15 ns back. And the skeleton builds no
   tree, so it says nothing about whether a state-machine descent constructs an AST faster than a recursive one.
   On a full citm parse the absolute saving is 1.4 to 1.8 ms of 47 ms: **3 to 4%**, not 26%.

   📌 **A smaller change with the same ceiling.** `iter.Seq` cannot be paused, so taking the push delivery means
   inverting everything above the scanner. A batched pull would not: `NextTokens(dst []token.Token) int`, with
   the scanner writing straight into the caller's cells and skipping `pending`, amortises the re-entry over the
   batch. Its ceiling is `scan_push`, the same 15 ns a token, and the descent goes on pulling. What has to be
   checked first is `reader.fill`'s claim that the grouping can query the scanner about the token in hand, which
   a batch breaks.

2g. ✅ **The descent, broken down across six workloads — measured 2026-09-16** [⚡]
   > Fred: one workload will not do, and citm is peculiar for its density. Drill into the descent.

   `GOGC=off`, `BenchmarkWorkloadParse`, 70 to 500 iterations each, flat samples per symbol divided by tokens.
   The descent here is package `parser` minus `reader`, so it excludes the scanner, the grouping and both arenas.

   | descent, ns per token | azure | canada | citm | commented | golang | twitter |
   |---|---|---|---|---|---|---|
   | mappings | 51.9 | 0.6 | 41.6 | 51.3 | 34.6 | 48.7 |
   | cursor | 26.5 | 20.4 | 27.2 | 31.1 | 27.3 | 26.8 |
   | scalars | 11.8 | 9.9 | 8.7 | 12.8 | 11.7 | 7.1 |
   | comments | 6.2 | 5.5 | 8.2 | 4.1 | 12.7 | 12.0 |
   | sequences | 1.1 | 20.4 | 9.2 | 2.0 | 7.3 | 2.8 |
   | levels | 6.8 | 4.4 | 3.6 | 8.1 | 6.8 | 2.8 |
   | 1.1 timestamps | 2.8 | 3.3 | 4.1 | 4.1 | 5.4 | 2.8 |
   | flow and other | 1.7 | 16.0 | 5.2 | 0.7 | 5.4 | 3.5 |
   | **descent** | **108.8** | **80.5** | **107.8** | **114.1** | **111.1** | **106.6** |
   | whole parse | 567.7 | 427.5 | 489.1 | 558.8 | 518.6 | 558.2 |

   ✅ **citm is not peculiar, and neither is its density.** Its descent costs 107.8 against 106.6 to 114.1 on
   four others, and its whole parse 489 against 427 to 568. It is mid-range on both. Every conclusion drawn
   from citm alone in 2b through 2f survives the other five.

   📌 **Five findings.**

   1. **The descent costs about 110 ns a token whatever the document is.** canada_geometry's 80.5 is the one
      exception and it explains itself: it is a sequence of floats, so the mapping machinery falls from ~50 to
      0.6 and takes the difference with it.
   2. **Mappings are a third to a half of it**, 35 to 52 ns a token.
   3. **The cursor is uniform** -- 20 to 31 ns a token on every shape including canada -- because it is paid per
      token and not per node. It is `tokenRef.draw/at/forget` and `context.goNext/withGroup/withChild`.
   4. **The cursor is three buffers.** A token goes `scanner.pending` -> `reader.out` -> `tokenRef.tokens`, and
      the descent indexes the third. `tokenRef.forget` compacts its slice with a `memmove` as the parse walks.
      The 15 ns a token trajectory 2f found is the first buffer; the cursor's 20 to 31 is the second and third.
   5. **Work for features not in use, on the default path.** Comments cost 4 to 13 ns a token with
      `WithComments` off. `resolveTimestamp` costs 3 to 5 on documents whose version cannot resolve one -- its
      guard tests `tk.Type()`, `inBlockScalar()` and `isTagged()` before the cheap and decisive
      `schemaInForce() != Schema11`. `context.withChild` builds an `ast.PathNode` for every node, about 5.
      Together 12 to 23 ns a token: **11 to 20% of the descent**.

   ⚠️ **There is no hot spot to patch.** The largest single symbol is `parseMapEntry` at 13 ns a token and the
   top twenty-six sum to the whole 110. Finding 5 is the only part that answers to small fixes, and it is worth
   about 2 to 4% of a parse.

2h. ✅ **PGO says stop — measured 2026-09-16** [⚡]
   > Fred's rule, from the JSON lexer: when PGO alone moves the needle, the gains left are in inlining, layout
   > and prediction, which we do not control. That is the signal to stop chasing local optimisations or to
   > change tack.

   The six profiles of 2g merged into one `.pgo` file, the analysis binary built twice, eight interleaved
   rounds, medians:

   | workload | no PGO | PGO | change |
   |---|---|---|---|
   | azure_swagger | 23.68 ms | 21.11 ms | **-10.9%** |
   | canada_geometry | 19.26 | 17.65 | -8.3% |
   | citm_catalog | 54.00 | 49.28 | -8.7% |
   | commented_swagger | 25.77 | 23.40 | -9.2% |
   | golang_source | 170.11 | 154.16 | -9.4% |
   | twitter_status | 27.98 | 25.59 | -8.5% |

   **Where it lands**, citm, flat ms by layer:

   | layer | no PGO | PGO | change |
   |---|---|---|---|
   | scanner | 1580 | 1200 | **-380** |
   | grouping | 1060 | 690 | **-370 (-35%)** |
   | descent | 2100 | 1840 | -260 |
   | allocation | 310 | 130 | -180 |
   | defer | 250 | 120 | -130 (-52%) |
   | GC | 510 | 420 | -90 |
   | tape arena | 580 | 620 | +40 |
   | ast | 560 | 620 | +60 |

   📌 **The rule fires.** PGO's two biggest wins are the scanner and the grouping -- the layers 2e measured as
   many small accessors, `TapeToken.Type`, `Column`, `Line`, `TokenGroup.Len` -- which it inlines across the
   package boundary on the hot path. It halves the defer cost too. Those were 2e's three candidates and the
   compiler takes all three for nothing. **PGO alone is worth more than every hand optimisation measured in this
   round put together**: the token reorder 0 to 4%, the push delivery 3 to 4%, the feature guards 2 to 4%, each
   of them a day or a rewrite.

   ⛔ **So the local optimisations are closed.** 2c's copy elimination, 2e's three candidates and the
   `tokenarena.Add` reorder all go with them.

   ✅ **What PGO cannot do is what is left**, and it is the whole of the design work:
   - it cannot remove a buffer, so the three-buffer cursor of 2g stays three buffers;
   - it cannot shrink a cell, so a token is still 72 bytes on the tape;
   - it cannot skip work for a feature nobody asked for -- `resolveTimestamp` still runs on 1.2 documents and
     `takeLineComment` still calls the map runtime with comments off.

   ⚠️ **Two caveats on the 9%.** The profile came from the same benchmarks, so it is the best case; a
   consumer's own profile matches less well. And `-pgo` applies to a main package and propagates to its
   dependencies, so a library cannot ship one: this is a gain **our users** can take. 📚 Worth documenting, and
   worth publishing a representative profile with.

3. ✅ **Make `Walk` intuitive and retire `Step` — closed 2026-09-17** [📚]
   > Fred: the interface feels unnatural and the questions `Step` answers have simpler answers.

   1. ✅ The three recorded traps are the evidence: a block collection's position moves between `Enter` and `Leave`,
      `Step.Depth` counts anchors and tags, and `Step.Index` counts handovers rather than entries. The four
      consumers are surveyed in 3a, which adds a fourth trap: `Enter`'s `bool` does not skip what its doc says
   2. ✅ Design what a caller actually asks, and answer it without a struct that carries the parser's state — 3b
   3. ✅ Build it: `Cursor`, `Closing`, `SkipNode`, `StopWalk` and the error returns, with the four consumers
      moved — 3e. `Closing` carries `HoldsKey` only: `KeyName` was dropped in 3e.5
   4. ✅ `transform.Piece` carries `Depth` and `Key` in place of the embedded `parser.Step` — 3e.3
   5. ✅ `defer p.leave` sits next to `p.enter` in `parser/mapping.go`, and a refusal still reaches the visitor
      only through the caller — 3d, 3e.1
   6. ✅ Two findings from the read-through, taken up the same day — 3h
   7. ✅ `KeepNode`: let a visitor receive a subtree whole — 3j (2026-11-24 sweep: `42aad050` feat(parser): add
      KeepNode to hand a Visitor a subtree whole; renamed `ErrKeepNode` in `af939595`)

3a. ✅ **The four consumers, side by side — surveyed 2026-09-16** [📚] (2026-11-24 sweep: survey done; 3e acted on
   it and 3f read it again)
   > What each one asks the walk for, and what it rebuilds because the walk will not answer.

   | consumer | builds | files | `Enter`+`Leave` | `Step` fields read | its own stacks |
   |---|---|---|---|---|---|
   | `codec.valueBuilder` | `any` values (`WalkValues`, untyped decode) | `walkvalue.go`, 811 | 93 | `Key`, `Depth`, `In` | `stack []buildFrame`, `open []string`, `named map[string]any` |
   | `codec.typedBuilder` | a Go struct, no tree — SPIKE | `walkstruct.go`, 718 | 80 | `Key` | `stack []typedFrame` |
   | `codec.jsonTokener` | JSON tokens (`ToJSONTokens`, and `ToJSON` over it) | `jsontokener.go` + `jsontokenemit.go` + `jsontokenmerge.go`, 1091 | 127 | `Key`, `Depth`, `In`, `At`, `Document` | `maps`, `tags`, `keys`, `omaps`, `expanding` |
   | `transform.walker` | pieces tiling the source | `walk.go`, 421 | 30 | none — copies the whole `Step` into `Piece` | `labels map[int]label` |

   `ToJSON` is no longer a consumer: it appends the tokens `ToJSONTokens` hands over and puts the commas and
   colons back in `appendJSONToken`. The note on `Step` still lists it as one and says it reads `Index` -- it
   reads nothing.

   **`Step` carries six fields and the consumers read two.**

   - `Index` has no reader outside `parser/walkdigest_test.go`, which prints every field.
   - `In` is compared against `KindNone` three times and `KindMapping` once. `KindSequence`, `KindAnchor`,
     `KindTag` and `KindKey` are never named outside the parser.
   - `Depth` is read eleven times, and eight of those are `jsonTokener` matching a `Leave` to its `Enter`, which
     it does on depth because it may not compare node pointers. The other three are `Depth == 0` beside
     `In == KindNone` to find a document's root, and the field note already says the second test repeats the first.
   - `At` has one reader, `jsonTokener`. It repeats `node.GetToken().Position` everywhere except a block mapping,
     where `Enter` and `Leave` deliberately report two different positions.
   - `Document` has one reader, `jsonTokener`.
   - `Key` has four.

   **What the parser computes, and hands over to nobody.**

   1. **The key's name.** `Parser.mapKeyIdentity` returns a `string` and a `token.KeyKind` for every key, because
      `parser/key.Ledger` needs both to find a repeat. The walk drops them, and each consumer names the key again:
      `mapKeyString` -> `ast.KeyName`, `entryText` -> `ast.KeyName`, and `jsonTokener`'s three -- `keyName`,
      `wrappedKeyName` and `emitKey`. `parser/key`'s own doc says to edit naming and uniqueness together; here
      they sit in different packages.
   2. **Whether the entry's key repeats.** The parse records the repeat before the value under it is handed over.
      The consumer cannot be told, so `newAllowedRepeat` watches `len(node.Duplicates)` grow and diffs it against
      a counter to attribute the repeat to the entry in hand. `refuseDuplicateKeys` then re-reads the same slice
      at `Leave`, in three consumers.
   3. **The anchors being read.** `anchorTable.open` holds them, innermost last. `valueBuilder` keeps
      `open []string` and calls `slices.Contains` on it to catch an alias standing inside its own anchor.
   4. **Whether a node is a `<<`.** `isMergeKey` is a three-way type switch over `MergeKeyNode`, a `!!merge` tag
      and `MappingKeyNode.IsMergeKey`. Two consumers call it; `typedBuilder` writes the test again inline.
   5. **The tokens.** `transform.Walk` runs a second `scanner.Scanner` over the same source, because the tokens
      tile the document and the nodes do not. The parse scanned every one of them and kept none.
   6. **A scalar under a property.** `parseScalarValue` builds it without going through `parseToken`, so the walk
      never reaches it. `valueBuilder.propertyValue`, `jsonTokener.closeTag` and `transform.labelParts` each read
      `node.Value` themselves; `typedBuilder` gives up and asks for the tree.

   **Three faults in the interface**, as the walk stood on 2026-09-16, before 3e. 3e.1 fixed the first. Faults 2
   and 3 stand, and 3f lists them again with what a consumer still pays for them.

   1. ✅ **A visitor could not stop the walk, and could not report an error** — fixed by 3e.1. `Enter` returned a
      `bool` that meant "skip this subtree", `Leave` returned nothing. `parser.walkState.err` was read at
      `parser/walk.go:212` and written nowhere -- dead since it was added. So all four consumers kept an error
      field and a sticky flag, re-tested it at the top of `Enter` and of `Leave`, and the parse read the rest of
      the stream after they had given up.
   2. **The key is announced where it cannot be named.** `Step.Key` marks the outermost node standing for the key
      -- a `?`, an anchor, a tag -- and each of those is handed over before the parse has read what it stands on.
      `jsonTokener` answers with a `keys []tokenKeyMark` stack closed on depth, carrying a ⛔ comment on why the
      pointer will not do. `typedBuilder` cannot answer at all and asks for the tree.
   3. **A node pointer is not an identity.** The arena hands cells out again behind the descent, so two nodes of
      one document are often one pointer. `Visitor`'s doc says it, `tokenKeyMark` says it, and
      `transform.emitLabeled` says it with a corpus count: 5,226 false repeats over 12,597 documents. Every
      "match my `Leave` to my `Enter`" therefore runs through `Step.Depth`.

   **What it costs when the walk cannot serve.** `walkstruct.go` has 23 `errNeedsTheTree` sites. When one fires,
   `Decoder.decodeInit` throws the whole walk away and parses the source again into a tree. The four node types
   that trigger it at `Enter` -- `AnchorNode`, `AliasNode`, `TagNode`, `MappingKeyNode` -- are the four the walk
   hands over and then reclaims, so there is no subtree left to copy.

   **One thing to fix whatever the design becomes.** `transform.Walk` is the only consumer that does not pass
   `parser.WithOmitNodePaths()`, so it builds an `ast.PathNode` for every node. It reads none of them. `Piece.Node`
   is public, so a caller's `Transformer` could ask for a path -- which makes it an option to add, and the
   default to flip.

   📌 **`Step` is public twice.** `transform.Piece` embeds it as a field, so retiring it changes two packages'
   APIs, not one.

3b. ✅ **What replaces `Step` — Fred's design, 2026-09-16, built in 3e** [📚]
   > `Step` is a view on the parser's state that got materialised. Hand the node and a narrow interface over
   > instead, and let `Enter` and `Leave` return an error.

   **`Index` goes, and does not come back here.** Nothing reads it, and it could not answer the question it
   looks like it answers: a consumer counting a mapping's members wants what was written, and a `<<` or a `&!`
   hands two things over for one member. Only the node knows whether a merge expanded, so the count belongs to
   the AST. Fred, 2026-09-16.

   **✅ `Enter`'s `bool` did not do what its doc said — closed by 3e.1, re-checked 2026-09-19.** The doc read
   "Returning false skips the content" and the parse read the content either way. All 8 `p.enter` and
   `p.enterKey` call sites ignored the returned value (`anchors.go:368`, `flow.go:23` and `:298`,
   `scalars.go:214`, `sequence.go:73`, `mapping.go:220` and `:419`, `tags.go:50`), so the `bool` only set
   `walkState.skip` and stopped the handovers below it.

   The `bool` is gone and `SkipNode` took its place. Its doc now states the mechanism
   (`parser/walk.go:114`): "Leave is not called for a node whose Enter skipped it, and the parse reads the
   content all the same: the descent builds the whole document whatever a visitor asks for, and SkipNode stops
   the handovers below." The code matches it: `Parser.enter` sets `walk.skip = 1` and returns false without
   pushing a frame (`parser/walk.go:437`), `Parser.leave` decrements it and hands nothing over
   (`parser/walk.go:474`), and the descent builds the node's content regardless. Two subtests of
   `TestAVisitorStopsTheWalk` in `parser/walkstop_test.go:133` hold both halves: a visitor answering `SkipNode`
   to every mapping still gets the parse's refusal of the third document in the stream, and a visitor skipping
   one sequence receives no `leave Sequence`, none of the integers inside it, and the mapping's `Leave` after
   it. The descent was not taught to unwind, and that stays out of scope.

   Where the 28 returns from the four `Enter` methods go: 9 are "I have failed, carrying my own error", 8 are
   "skip this", the rest descend. The 9 are what an `error` return removes, along with the 8 sticky-flag guards
   at the top of the four `Enter`s and the four `Leave`s.

   **The shape.**

   ```go
   // Cursor answers where the walk stands. It is valid for the duration of the call.
   type Cursor interface {
       Depth() int
       In() Kind
       IsRoot() bool
       IsKey() bool
       Document() int
   }

   // Closing adds what only a completed node can answer.
   type Closing interface {
       Cursor
       End() token.Position
       KeyName() (string, token.KeyKind)
   }

   type Visitor interface {
       Enter(node ast.Node, at Cursor) error
       Leave(node ast.Node, at Closing) error
   }

   // SkipNode stops the node's content being handed over. Leave is not called for the node.
   var SkipNode = errors.New("skip this node")
   ```

   `*walkState` implements both, so the interface value holds one pointer and allocates nothing -- the
   direct-interface rule from 2f. The type stays unexported, so the interface is the only public face and a
   caller cannot ask these questions outside a walk.

   **It also copies less.** `parser.Step` is 56 bytes, built fresh by `Parser.step` and passed by value on every
   `Enter` and every `Leave` -- 112 bytes a node, plus the copy `transform.Enter` makes into `Piece` and the copy
   `Piece` makes on its way to a `Transformer`. An interface value is 16. And `step` computes eagerly: it reads
   both stack tails and calls `node.GetToken()` whether or not the consumer asks, which on `typedBuilder`
   (reads `Key` alone) and `transform.walker` (reads nothing) is the whole of it. A cursor computes on demand.
   Fred, 2026-09-16: "without the Step struct I already feel quite relieved of an outlandish weight".

   **Which questions are legit where.** This is the whole reason for two interfaces.

   | question | `Enter` | `Leave` |
   |---|---|---|
   | `Depth`, `In`, `Document` | same value | same value -- `leave` pops before it computes them |
   | `IsKey` | true, and the key cannot be named yet | true, and now it can |
   | where the node starts | `node.GetToken().Position` | same |
   | where the node ends | not known | `End()` |
   | the key's name | not known | `KeyName()` |

   `Step.At` was those last two rolled into one field, which is where trap 1 comes from: a block mapping's token
   is its first key at `Enter` and the `:` after it at `Leave`. Splitting the question removes the trap. `Enter`
   needs no position at all -- every consumer reading `at.At` there could read the node.

   **Two new answers the cursor makes possible**, both already computed by the parse and thrown away (see 3a):
   `KeyName()` hands back what `Parser.mapKeyIdentity` gave `parser/key.Ledger`, and a `KeyRepeats()` on the
   value's `Cursor` would retire `newAllowedRepeat`'s diffing of `len(node.Duplicates)`.

   **One thing to decide.** An error from a visitor can stop the walk two ways:

   - **Suppress.** `walkState.err` is set, nothing more is handed over, and `Walk` returns it. The parse still
     reads the stream to the end. One field, no descent changes, and it is what the `bool` does today.
   - **Unwind.** Thread it through the 8 `enter` sites, each of which already sits in a function returning an
     `error`. The caller that wants this is `Decoder.walkInto`: it walks a whole document, hits one of its 23
     `errNeedsTheTree` sites, and then parses the source again into a tree.

   📌 Suppress first, because it is the honest description of what is already there. Price the unwind against
   the typed decoder's fallback before threading it.

3c. ✅ **Expensive node queries the parser could answer from state — surveyed 2026-09-16, settled in 3e.4 and 3e.5** [📚]
   > Fred's question: where does a consumer pay for a query when a field the parse already holds would do?

   **1. `jsonTokener` keeps a second copy of `parser/key.Set`.** Every `tokenMapFrame` holds `keys []string`,
   appended in `settleEntry` and again in `closeMapping` for every entry of every mapping -- whether or not the
   mapping has a `<<`. It answers one question: does this mapping write this name itself, so that a merged key
   stays out? `closeMapping` asks it with `slices.Contains(frame.keys, member.key)`.

   `parser/key.Set` holds exactly that, for every mapping open at that point, and is the most tuned structure in
   the parser: a scan of the innermost mapping's own tail, one word per key in `filter` so sixteen fit a cache
   line against the 32 bytes an entry takes, and a hash index past `spillAt` for a document built to be slow.
   The probe `mapkey.stackTailIsOneMapping` holds the invariant, nil over 180,000 recordings.

   ✅ **The parser's set is still live at `Leave`.** `parser/mapping.go:218` registers `defer p.keys.Open(mapNode)()`
   and `:281` registers `defer p.leave(ctx, mapNode)`, so LIFO runs `leave` first and closes the key set after.
   A `Closing.HoldsKey(name string, kind token.KeyKind) bool` can be answered.

   The allocation was already fought once: `pushMap`'s comment records that growing a `keys` slice per mapping
   "was a third of what the conversion allocated", and it now reuses the room a popped frame grew. What is left
   is keeping and appending the second copy.

   ⚠️ **One difference to settle before swapping them.** `key.Set` compares on `(name, token.KeyKind)`, because
   3.2.1.1 makes the type half the identity -- "7" and "007" are one key, "1" and "1.0" are two. `frame.keys`
   compares the JSON member name alone. Under `WithJSONCompatible`, which `ToJSON` always sets, the parse records
   the pairs JSON cannot tell apart, so the two readings may already agree; that has to be checked, not assumed.

   **2. A mapping key is named twice, and a numeric one is parsed and formatted twice.** `token.KeyName` is not a
   field read. An integer key runs `ParseWholeNumber` then `strconv.FormatUint`; a float runs `ParseFloat` then
   `FormatFloat`; past `int64` or `float64` both go through `big.Int` or `big.Float` and `.String()`. Each format
   allocates.

   The parse runs it for every key, through `Parser.mapKeyIdentity` -> `ast.ComparedKeyName` -> `ScalarKeyName`
   -> `token.KeyName`, to feed the ledger. Then the consumer runs the same chain again: `mapKeyString` and
   `entryText` both call `ast.KeyName`. For `valueBuilder` a numeric key is parsed a third time, by
   `IntegerNode.GetValue()`, to get the value.

   A string key costs nothing extra -- `token.KeyName` returns the text -- and nearly every key is a string. So
   this is worth fixing because one name should have one reading, not because the corpus pays much for it.
   `Closing.KeyName() (string, token.KeyKind)` hands back what the ledger was given.

   **3. `valueBuilder` rebuilds `anchorTable.open`.** It keeps `open []string` and calls `slices.Contains` on it
   to catch an alias standing inside its own anchor. `anchorTable.open` is the same stack, and `reading()`
   already reports on it. It is as deep as the document nests, so the cost is small; the state is simply not
   shown.

   **4. Also double, narrowly.** Under `WithJSONCompatible` a tagged scalar is resolved twice:
   `parser.jsonNumberless` calls `TagNode.Resolve()`, and `jsonTokener.taggedValue` or
   `valueBuilder.taggedWalkValue` call it again on the same node.

   **⛔ Three suspects that are not findings**, checked so nobody checks them again:

   - `GetToken()` is a field read on every node type -- `MappingNode`, `SequenceNode`, `AnchorNode`,
     `MappingKeyNode` all `return n.Start`. Nothing walks to find a token.
   - `valueBuilder` duplicates no key set. `buildFrame.holds` is a lookup into the `map[string]any` it is
     already building, so the answer is the value it is constructing.
   - `IntegerNode.GetValue()` parsing the text is not repeated work. The scanner types a scalar by its grammar
     and never computes the value, so the consumer's parse is the first one.

3d. ✅ **What a visitor sees when the parse refuses the document — measured 2026-09-16, fixed by 3e.1** [📚]
   > Fred's question. The visitor is never told, and on a mapping it does not get its `Leave` either.

   **The error never reaches the visitor.** `Parser.Walk` returns `drawUnder(src, err)` to whoever called it, and
   the visitor simply stops being called. There is no hook to tell it the stream was cut, so a consumer learns
   only from its own caller: `WalkValues` returns the error, `JSONTokens.Tokens` puts it in `s.err` for `Err()`,
   and `transform.Walk` returns it with whatever it had written left standing.

   **`Enter` and `Leave` stay balanced everywhere except a mapping.** Seven of the eight `p.leave` calls sit on
   the line after their `p.enter`, deferred, so they run as the descent unwinds an error:
   `anchors.go:368`, `flow.go:23` and `:298`, `sequence.go:73`, `mapping.go:419`, `tags.go:50`, and the pair at
   `scalars.go:214` which is called straight through.

   ⛔ `parser/mapping.go` is the exception. `p.enter(ctx, mapNode, KindMapping)` is at line 220 and
   `defer p.leave(ctx, mapNode)` at line 281, with **four `return nil, err` between them** (229, 252, 265, 268).
   A mapping that fails anywhere in its entries is entered and never left.

   Traced on `"a:\n  b: 1\n  c: [1, 2\n"`, which fails on the unclosed flow sequence:

   ```
   enter Mapping  depth=0        <- never left
     enter String depth=1 key    LEAVE String
     enter Mapping depth=1       <- never left
       ... entries ...
       enter Sequence depth=2    LEAVE Sequence   <- flow.go:299 is deferred, so this one runs
   ```

   `ToJSONTokens` on the same source hands over `{ "a" { "b" 1 "c" [ 1 2 ]` and **neither `}`**. The `]` closes
   because the sequence's `leave` is deferred next to its `enter`; the two objects stay open. A consumer ranging
   over `Tokens()` sees an unbalanced run and finds out why only from `Err()`.

   **The fix is one line**: register `defer p.leave(ctx, mapNode)` right after the `p.enter` at `mapping.go:220`.
   ✅ Verified. It leaves the whole suite green except `TestTheWalkHandsOverTheSameTree`, whose digest covers
   "323 documents walked and 94 refused" -- so the ledger pins today's behaviour and moves for exactly this
   reason. `internal/testintegration` passes untouched.

   ⚠️ Moving it does not change the defer order that 3c depends on. `defer p.keys.Open(mapNode)()` is registered
   at line 218, before either position, so LIFO still runs `leave` first and closes the key set after.
   `mapNode.Values` is filled at line 280 on the success path, and a deferred call runs at return whatever line
   registers it, so nothing about a document that parses changes.

   **What this decides for 3b.** A `Leave` that returns an `error` will be called while the parse is already
   unwinding a refusal of its own. The walk keeps the first error and does not let a `Leave` on the unwind path
   replace the parse's, or the consumer would be told the mapping never closed instead of why the document was
   refused.

   📌 **And it is the argument for telling the visitor.** Balanced calls are not the same as knowing: a consumer
   that writes a closing token in `Leave` will write `}` for a mapping the source never closed. Either `Walk`
   hands the error to the visitor before it unwinds, or the contract says plainly that a `Leave` may close a node
   the document did not.

3e. ✅ **The build order — all landed on `walk/cursor` by 2026-09-17** [📚]
   > Decided before coding, so the commits split free. Each step is green on its own.

   1. ✅ **`fix(parser)`: call Leave for a mapping when the document is refused** — landed on `walk/cursor`
      as `5357b14`. `TestARefusedDocumentLeavesEveryNodeItEntered` fails on the parent: 463 of 7,095 refused
      documents left a node open. The digest moved on 26 of its 418 sources, every one refused.
   2. ✅ **`feat(parser)`: let a Visitor stop the walk by returning an error** — `9c53845`. `Enter` and `Leave`
      return `error`; `SkipNode` carries what `false` meant and `StopWalk` stops with none, named after
      `io/fs.SkipDir` and `SkipAll`. `walkState.err` is live. A parse refusal still wins over a visitor's error,
      which 3d required. `TestAVisitorStopsTheWalk` holds all five answers and carries a control case, since
      every other assertion there is an "and nothing more arrived".
      ⚠️ Only two of the eight guards went. The other six now return the consumer's state to the walk instead
      of testing it in silence, which is the point of them.
   3. ✅ **`refact(parser)`: replace `Step` with the `Cursor` interface** — `37123a0`. `Index` and `At` are
      both dropped, not made methods: nothing read `Index`, and `At` repeated `node.GetToken().Position` at the
      time of the call, block mapping included. `IsRoot()` retires the `Depth == 0 && In == KindNone` pair.
      `transform.Piece` carries `Depth` and `Key` in place of the embedded `Step`, since a `Piece` outlives the
      call that built it. `TestTheCursorAnswersTheSameAtLeave` holds the contract a consumer folds on.
      ⚠️ **`Closing` was not built.** It had nothing to carry once `At` turned out to be a duplicate, so
      `Leave` takes a `Cursor` too. `Closing` arrives with `KeyName()` in step 5, which is what earns it.
   4. ✅ **`perf(codec)`: answer a merged key from the parser's own key ledger** — `35be8f8`. `parser.Closing`
      arrives here with `HoldsKey`, reading the new `key.Set.Holds`. `tokenMapFrame.keys` becomes `brought` and
      holds only what earlier merges put in, which the parse never saw.
      ⚠️ **The `(name, kind)` question was the right one to ask and the answer is no.** `Set.Record` compares
      the name and the node; `Set.Holds` compares the name alone, which is what a JSON member is named by.
      Swapping in `Record`'s reading writes `{"1":"own","1":"merged"}` for
      `base: &b {"1": merged}` over `m: {<<: *b, 1: own}`. The name-alone index already exists under
      `UseJSONNames`, keyed on `anyKind`, which is what `WithJSONCompatible` records — so 3c.1's claim holds,
      but only for that index and only under that option.
      `TestAMergedKeyLosesToTheMappingsOwn` pins 20 shapes; three of them fail if `Holds` compares the node.
      `ToJSON` writes the same bytes over 19,842 corpus documents, with and without `WithMergeKeys`.
      📌 **Fred, 2026-09-17: `<<` merges under 1.1 or under a written `!!merge`, not at 1.2 by default.**
      `Parser.mergeKeysInForce` is `p.opts.mergeKeys || p.schemaInForce() == token.Schema11`, and at 1.2 with
      no option a bare `<<` is an ordinary key spelled `"<<"` -- documented on `WithMergeKeys`, not a defect.
      The first guard reached only the `WithMergeKeys` route, where `isMergeKey` reads three node shapes.
      `TestEveryRouteToAMergeAnswersAlike` now covers all of them and pins the 1.2 non-merge reading.
   5. ⛔ **`perf(parser)`: hand the key's name to the walk — dropped 2026-09-17, measured and read.**
      3c.2 was right that a key is named twice and wrong that the two are one reading.

      **There is no time in it.** Over the YAML Test Suite: 490 mapping keys, 447 string, 21 null, 22 other,
      and **no int, float or bool key at all**. `token.KeyName` returns the text for a string, so the branch
      that parses and formats -- `ParseWholeNumber` then `FormatUint`, `ParseFloat` then `FormatFloat` --
      never runs on the corpus. Nothing measurable to win.

      **The parse computes the comparison name; a consumer wants the display name.** `ast.KeyName` is the one
      rule and it holds -- it was written to replace three separate namings, one of which keyed
      `!!float 1.0: x` under "1" and put a float in the integers' namespace. What the parse adds on top of it
      is what a duplicate check needs and a writer does not:

      - `mapKeyIdentity` calls `ast.ComparedKeyName`, which folds the name through `ast.CanonicalKeyName`
        into the form two keys are compared in: a timestamp is re-read in UTC, so a key written in another
        zone compares under a name no document spells. See
        [[an-aliased-timestamp-key-reads-back-as-source-text]].
      - it passes `p.aliasKeyIdentity` as the `ast.KeyAlias`, where `ast.KeyName` passes one reading
        `ast.AliasNode.Target`. That is the parameter's purpose: on a walk `Target` points at a recycled cell
        and only the anchor table's recorded string outlives the entry.

      So `Closing.KeyName()` would hand a consumer the comparison name, which is not the one it wants, and
      handing over the display name too would have the parse compute both. `ast.KeyName` already gives a
      consumer its own for a type switch and, on this corpus, no allocation.

      ⚠️ `token.KeyOther` is an answer and not a failure -- the node has no scalar spelling. What each
      consumer does then is its own policy: `mapKeyString` takes the decoded value, `entryText` gives up,
      `keyText` reads `jsonScalarOf`. A cursor method would not unify that and should not try.

      📌 One real departure, and it is already filed in the code: `jsonTokener.wrappedKeyName` does not call
      `ast.KeyName` for a wrapped key, and its comment calls two of its rows "a defect the two converters
      share rather than a rule", mirrored on purpose so `ToJSON` and `ToJSONTokens` move together and pinned
      by `TestJSONTokensSpellAKeyAsToJSONDoes`. That is where a naming round starts.

      **And the parse names the key after it hands it over.** `p.handKey(ctx, key)` runs before
      `p.mapKeyIdentity(key)` on all three paths (`flow.go:158`, `flow.go:258`, `mapping.go:153`), so the
      name would have to be computed earlier and stashed, and three consumers moved from naming at `Enter`
      to naming at `Leave`.

      Cost: reordering the parse, and handing consumers a name computed for a different job. Gain: nothing on
      the clock. 📌 **Do not reopen this as a performance change.**

   5b. ⛔ **What is left of 3c.2: `newAllowedRepeat` — not built, and closed 2026-09-19.** The parse knows, as
      it records a key, that it repeats an earlier one and whether the repeat is allowed. `codec/keys.go`
      watches `len(node.Duplicates)` grow and diffs it against `tokenMapFrame.dups` to attribute the repeat to
      the entry in hand, and a `Cursor.KeyRepeats()` answered at the value's `Enter`, where `settleEntry` asks
      now, would retire the diff.

      **What it would remove:** two fields of `tokenMapFrame` (`node *ast.MappingNode`, `dups int`),
      `newAllowedRepeat` (18 lines in `codec/keys.go`), and the reset at `codec/jsontokener.go:237` that keeps a
      `<<` written twice from being charged to the entry after it. A flag the parse sets at each key record
      cannot drift, so that exception would go with it. Nothing else: `jsonTokener` is the only consumer that
      asks. A decoder filling a map keeps the last entry by assigning, so it needs no signal, and `transform`
      does not look at keys.

      **Why the diff does not drift, checked on 29 shapes, 2026-09-19.** `newAllowedRepeat` rests on the parse
      recording a repeat before the entry's value is handed over. That holds for every key `ToJSON` accepts.
      `Parser.recordKeyOnce` records a key as it is read, and names a scalar, a block scalar and an alias --
      `mapKeyIdentity` resolves an alias through `p.aliasKeyIdentity`. The keys it cannot name fall to
      `Parser.recordBuiltKeyOnce`, which runs from `Parser.mappingValue` *after* the value is built and handed
      over, and those are the collection keys: `mappingValue` refuses them three lines earlier under
      `p.opts.jsonCompatible`, which both converters always set. So a repeat recorded late never reaches
      `settleEntry`. Probed and correct: a repeat under an anchor, a tag, a `?`, a block or folded scalar key, a
      multiline plain and a quoted key, an alias key, an empty and a quoted-empty key, a repeat whose value is
      an anchor, a mapping or absent, `&!` on either side of the repeat, a repeat nested in an inner mapping,
      and `<<` written twice, thrice, as a sequence, and before, after and around a repeat. An alias to a
      collection standing as a key is refused with "a sequence cannot be a JSON key", as an inline collection
      key is.

      **Verdict: do not build it.** The gain is 20 lines in one consumer and no time on the clock; the cost is a
      public method on `Cursor` that one caller asks and every other walk carries. `TestAnAllowedRepeatKeepsOneEntryOnEveryPath`
      (`codec/allowduplicatekey_test.go`) already pins the behaviour end to end, including the double `<<`, so a
      parser change that stopped recording repeats during the walk fails there. Build it if a second consumer
      needs the answer per entry, or if the ledger comes to hold it for another reason.

      ✅ What was written down instead: `newAllowedRepeat`'s doc now carries the invariant it rests on --
      `cbb35df` on `doc/allowed-repeat`, one comment, no code.
   6. ✅ **`perf(transform)`: stop building node paths nobody reads** — `b347f49`. `transform.WithNodePaths`
      turns them back on, and `Piece.Node`'s doc says `GetPath` returns `""` without it. 3.70 -> 3.33 MB an op
      on a flat 10,000-key document (3f).
   7. ✅ **`doc(ast)`: say that `KeyName` identifies a key and does not render it** — `49918d5`. Came out of
      step 5: `KeyName` feeds the duplicate check through `ComparedKeyName`, and `ast` renders a key.
   8. ✅ **The second scan** — `9f0e4a6` and `c2ea661`, see 3g. Then `feb50d4` from the read-through (3i).

   ⚠️ Steps 2 and 3 each touch all four consumers' signatures, so each consumer is edited twice. That is the
   price of two reviewable commits instead of one that changes what a visitor is handed and what it may answer
   at the same time.

   📌 **How it is judged**, Fred 2026-09-16: once it lands green, ask how much better off a consumer is. The
   measure is 3a read again -- the stacks each consumer still keeps, and what it still recomputes.

3f. ✅ **3a read again, which is how Fred said to judge it — 2026-09-17** [📚] (2026-11-24 sweep: reading done.
   3g removed the second scan. `jsonTokener` still holds `keys []tokenKeyMark`, at `codec/jsontoken.go:304`)
   > "Once it lands green, ask how much better off a consumer is." The answer is honest and mixed.

   **The consumers did not get smaller.** `Enter`+`Leave`, before and after:

   | consumer | before | after |
   |---|---|---|
   | `codec.valueBuilder` | 93 | 87 |
   | `codec.typedBuilder` | 80 | 73 |
   | `codec.jsonTokener` | 127 | 128 |
   | `transform.walker` | 30 | 32 |

   **And no workload got faster.** `BenchmarkWorkloads/goopenapi`, `-count=6`, medians, master against the
   branch: citm_catalog -1.7%, golang_source -3.0%, twitter_status +1.1% on time -- all inside the ±3% noise
   floor 2c established -- and under 0.2% on bytes and allocations. Nothing there was ever the target: those
   decode string-keyed documents with no merge and no transform.

   Where a number does move: `transform.Walk` on a flat 10,000-key document, 3.70 -> 3.33 MB an op and
   217 -> 192 allocations, because the path trie is gone.

   **What a consumer did get.**

   1. It can stop the walk and say why. Four error fields still exist, but they now *return* through `Enter`
      and `Leave` instead of being re-tested in silence while the parse read on.
   2. It is handed one pointer, not a 56-byte struct built twice a node, and nothing is computed unless it
      asks. `Index` had no reader and `At` repeated `node.GetToken().Position`; both are gone.
   3. `IsRoot()` retired the `Depth == 0 && In == KindNone` pair in three places.
   4. A refused document leaves every node it entered, so a writer's closers balance (3d).
   5. `jsonTokener` records no key for a mapping with no `<<`, and `transform` builds no path.

   **⛔ What the round did not touch, and now looks structural.** Every consumer still keeps its own stack --
   `valueBuilder.stack` and `open`, `typedBuilder.stack`, `jsonTokener`'s six, `transform.labels` -- and no
   cursor method retires them, because what a consumer keeps per level is its own fold: a Go value, a
   `reflect.Value`, a run of JSON tokens, a label. The walk's `in`/`index`/`key` are not that.

   Three facts from 3a are unchanged and none of them is an interface problem:

   - the key is announced where it cannot be named, so `jsonTokener` still holds `keys []tokenKeyMark`;
   - a node pointer is still not an identity, so every `Leave`-to-`Enter` match still runs through `Depth()`;
   - `transform.Walk` still runs a second `scanner.Scanner` over the source, because the tokens tile the
     document and the nodes do not.

   📌 **The reading to keep.** The walk's interface was carrying weight it should not have -- a dead field, a
   duplicated one, a `bool` that could not report a failure, a struct copied twice a node. That is fixed and
   it was worth fixing. What it was never carrying is the consumers' own cost. A consumer folds a document
   into something, and the fold is its own.

3g. ✅ **The second scan, closed 2026-09-17** [⚡]
   > The one of 3f's three that was a missing feature and not a fact about folding. Fred agreed it was the
   > next thing to measure, and `BenchmarkAgainstTheTree`'s own comment had named the fix years before.

   `parser.WithTokens(fn func(token.Token))` calls fn for every token the scanner cuts, from `reader.fill`,
   before the comment drop and before the grouping. `transform.walker` keeps no `scanner.Scanner`
   (`9f0e4a6`, `c2ea661`).

   | flat document | before | after | |
   |---|---|---|---|
   | 100 keys | 298 us | 261 us | **-12.5%** |
   | 1,000 keys | 2.82 ms | 2.55 ms | **-9.7%** |
   | 10,000 keys | 29.4 ms | 25.4 ms | **-13.5%** |

   It costs a fixed 3 KB and four allocations for the queue: 0.1% of what a 10,000-key transform allocates,
   5% of a 100-key one.

   Two things the measurement settled that reading could not:

   - **The queue is bounded at 5 tokens** on a flat 10,000-key document, and 67 over the whole corpus. The
     scanner runs ahead of the descent by what the grouping holds, which trajectory 1 already bounded.
   - ⚠️ **Restarting the queue only where the transform catches up exactly never fires.** It runs a few
     tokens behind almost always, so the slice grew to hold every token of the document -- capacity 30,573
     on a 10,000-key document with a high-water mark of 5. `compactAt` moves the rest to the front once 32
     have been written, and the capacity is flat at 37 whatever the document's length.

   And the correctness question, answered over the corpus rather than argued: of 19,841 sources, 795 hand
   over fewer tokens than a bare scan and **none of those parses cleanly**. A refused document stops where
   the parse stops, which is where `transform.Walk` stops too -- it returns the error without calling
   `finish`.

3h. ✅ **Parked during the UX read-through — Fred, 2026-09-17, both taken up the same day** [⚡]
   > Item 1 fixed by `18189fd`. Item 2 led to defects 139 and 140 in the correctness plan, both fixed; the
   > typed walk's own limit (`errNeedsTheTree`) is unchanged and documented.
   > Two findings from reading the call sites back. Neither is a regression; both predate the round. Fred
   > takes them up next, and neither blocks merging `walk/cursor`.

   1. ⚠️ **A skipped subtree suspends the tape release.** `Parser.leave` and `Parser.handAs` return early on
      `walk.skip > 0`, before `p.readTo(ctx)`, and `readTo` is what moves the tape's tail so chunks behind the
      descent are freed. A visitor skipping everything allocated 1.31 MB against 751 KB, and 191 allocations
      against 120, on a 2,000-key flat document. The old `bool` did exactly the same; what changed is that
      `SkipNode` is now named and documented, so a caller will reach for it. Either fix it or say it in
      [Visitor]'s contract.
   2. ⚠️ **`codec.typedBuilder` gives up on every anchor, alias, tag and "?" key.** `errNeedsTheTree` at
      `walkstruct.go`, and the decode then parses the source a second time into a tree. It is the SPIKE's
      documented limit, not a defect, and Fred read it as surprising for a decode into a Go struct.

3i. ✅ **The verdict, read off the call sites — Fred, 2026-09-17** [📚]
   > The acceptance check he set in 3e: unroll the four call sites before and after, one at a time, and say
   > what changed. His conclusion, in his words:

   - the API is **leaner and well-differentiated on both the `Enter` and `Leave` paths**;
   - **a use site reads more clearly with the cursor's methods than with the `Step` struct**;
   - **10% on one code path, not across the board** -- the transform's second scan, and nothing on the
     decode workloads;
   - the call sites got **a small refactor, not a big change**;
   - so **readability at the call sites has not changed much**: 📌 *"the `Step` did its job, it was just the
     wrong support"*;
   - **and he prefers the new `Walk` signature.**

   That reading matches what the round measured. `Step` answered four real questions -- `Depth`, `In`, `Key`,
   `Document` -- and a consumer still asks all four. Only `Index` had no reader and only `At` repeated
   `ast.Node.GetToken`. What was wrong was the carrier: a 56-byte struct built twice a node, computed eagerly
   for consumers that read one field of it, storable in a frame where nothing should outlive the call, and
   paired with a `bool` that could not tell "skip this" from "I have failed".

   What the read-through itself turned up, which no benchmark would have:

   - `transform` no longer sets up a second scanner in agreement with the parse, so `WithYAMLVersion`'s
     warning about the two disagreeing had nothing left to warn about;
   - `buildFrame` carried 56 bytes of `Step` to read one bool at `Leave`; a `Cursor` cannot be stored, so
     the compiler made the frame say what it needed;
   - `valueBuilder.Enter` used to `return true` -- descend -- on a node whose `aliasValue` had just failed;
   - `typedBuilder` spelled `errNeedsTheTree`, which costs a whole second parse, the same way it spelled
     "ignore a comment";
   - and `at.Document()` seven times in one method, which the struct had hidden and Fred caught on sight
     (`feb50d4`).

3j. ✅ **`KeepNode`: a visitor asks for a subtree whole — Fred, 2026-09-17, both steps landed** [📚]
   > The search-path case: walk a document for a path expression, skip every branch that does not match,
   > and keep what matches as an AST. Skipping works and now releases the tape (`18189fd`). Keeping does not.

   **What a visitor gets today.** A walk keeps none of a collection's entries: `Parser.hold`, the
   `MappingRun` assignment in `parseMapping`, and the same gates in `sequence.go` and `flow.go` all test
   `p.walking() && p.keepsNothing()`. So a mapping or a sequence reaches `Leave` with empty `Values` and
   renders `{}` or `[]` -- measured on the original node and on its `ast.Clone`, while the same document
   parsed into a tree clones and renders in full. The `Visitor` doc says so since `d9ad859`.

   The two exceptions already exist: `keepsNothing()` is false inside a mapping key and inside an anchor,
   and a collection under either arrives whole (checked: `&x {b: 1, c: [d]}`, `? {c: 1}`, `{[a, b]: 1}`,
   and a block mapping under an anchor). `KeepNode` is a third reason for the same predicate.

   **The contract.**

   - `Enter` returns `KeepNode`: nothing inside the node is handed over, as for `SkipNode`, but `Leave`
     is called, with the node whole. It is valid until `Leave` returns; `ast.Clone` keeps it, with its
     own tokens.
   - On a scalar or a node with no content (`handAs`) it reads as `nil`: the node is already whole.
   - From `Leave` it is an error, as `SkipNode` is.
   - The cursor answers at that `Leave` as it did at `Enter`, and `HoldsKey` works on a kept mapping.
   - A kept subtree costs its own size in nodes and tokens until its `Leave` returns, and no more.

   **The mechanism.** Three switches, all of which already exist for anchors.

   1. **Retention.** `walkState.keep` counts open kept nodes, and `keepsNothing()` returns false while it
      is positive. One predicate moves every gate: `hold`, the `Values` assignments, and
      `markNodes`/`rewindNodes`. ⚠️ The gates must move together -- keeping a node while the arena still
      rewinds under it builds a node that holds itself ([[walk-rewind-builds-a-cycle]]). Changing only the
      predicate is what keeps them together.
   2. **Handovers.** `enterAs` sets `skip = 1` as for `SkipNode`, and `leave` calls `Visitor.Leave` for the
      kept node when its skip unwinds, then decrements `keep`.
   3. **The tape.** `Pin` at `Enter`, `Unpin` after `Leave` returns, and no `Save`: an anchor saves its
      chunks to the document's end because an alias may read them later, and nothing reads a kept node
      after its `Leave`. `releaseSkipped` stands still while `keep` is positive, as it does under `quiet`.
      The node cells go back when the enclosing entry rewinds, which is after `Leave`, so
      `pinAnchoredNodes`' `Commit` is not wanted here.

   **What the existing consumers see: nothing.** The change is opt-in, and checked against all four
   production visitors -- `codec.valueBuilder`, `codec.typedBuilder`, `codec.jsonTokener`,
   `transform.walker`, the only callers of `Parser.Walk` outside tests.

   - None of them returns a value it does not already return, so `keep` stays zero and every gate reads
     as today.
   - None reads the `Values` of a collection it was handed. They reach whole trees only through nodes the
     parse already keeps: `AliasNode.Target` (`jsonTokener.emitTree`) and the wrappers around a key.
   - Retention under a key or an anchor does not change.

   Guards to run, and to see unmoved: `fixedWalkDigest`, `TestWalkLetsTheTapeGo`,
   `TestAWalkReceivingNothingStillReleasesTheTape`, and `BenchmarkWorkloads` bytes and allocations.

   **What proves the feature.** Over the corpus, the suite and the fuzz seeds, read with
   `tokenarena.MinChunk`: a visitor that keeps each node at some depth and clones it at `Leave` gets
   exactly what `ast.Clone` gives on the same node of a parsed tree, rendered. Vary the depth and the node
   kind. Plus the memory side: keeping one small subtree of a large flat document allocates what a
   skipping walk does, plus the subtree.

   **The first user.** `internal/yamlpath.Path.ReadNode` parses the whole document into a tree and filters
   it. A walk that skips every branch off the path and keeps the match does the same job with the memory
   of the match. Measure it against the tree on a large document before calling it a win.

   **Open.**

   - The name. `KeepNode` reads as the opposite of `SkipNode`, which is the point.
   - Keep *and* descend: a visitor that wants the subtree whole and its handovers too. Not in the first
     cut -- `skip` would have to stop meaning "no handovers", and nothing asks for it yet.

   ⛔ **No general Retain/Release on the walk — settled with Fred, 2026-09-17.** Five reasons:

   1. Retention acts while the content is read, so only `Enter` can decide it. At `Leave` the entries
      are handed over and their cells reused.
   2. Release has nothing to do: it is the default below a node, it means nothing before a kept node's
      `Leave`, and keeping past `Leave` is `ast.Clone`'s job.
   3. The parse keeps nodes under a key and under an anchor for itself. A visitor's `Release` there would
      break the duplicate check and alias resolution, so it could only be a request the parse ignores.
   4. `Cursor` stays a read-only view. Controls go in return values, as `SkipNode` and `StopWalk` do.
   5. A sentinel is scoped to one subtree and closes at its `Leave`. A Retain/Release pair can be left open
      by a visitor that fails or stops.

   Keep-and-descend, if something needs it, follows the same shape: a second answer from `Enter`, or a
   `Retain()` valid only during `Enter`.

   **Build order.** 1. `feat(parser)`: `KeepNode`, with the equivalence and memory guards above.
   2. `perf(yamlpath)` or wherever the path reader lives: read by walking, with the measurement.

   ✅ **Step 1 landed as `42aad05`, 2026-09-17.** Built as designed: `walkState.keeping`, read by
   `keepsNothing`; `Pin` in `Parser.keep`, `Unpin` in `leave` after `Visitor.Leave`; `releaseSkipped` stands
   still while keeping; `handAs` reads `KeepNode` as nil.

   - `TestAKeptNodeMatchesTheParsedTree`: 19,840 sources at `tokenarena.MinChunk`, depths 0 to 3,
     297,903 kept nodes checked against the parse's node from the same token and type, none without a
     counterpart. With `markNodes`/`rewindNodes` made to ignore `keeping`, `ast.Clone` on a kept node
     overflows the stack: the self-holding node the design warned about, caught.
   - `TestKeepingASubtreeCostsTheSubtree`: keeping costs 5 allocations over skipping, on 5,000 keys and on
     20,000. With `Unpin` removed, 383 against 174. The clone itself costs 29 more, which the test leaves
     out.
   - Existing consumers: both modules green, `fixedWalkDigest` unmoved, and `BenchmarkWorkloads` allocates
     the same count on all six workloads, bytes within 0.01%.
   - ⚠️ `TestAKeptNodeMatchesTheParsedTree` takes about 20 s; it runs in parallel with the rest.

   ✅ **Step 2 landed, 2026-09-17: `Path.ReadNode` walks** (`915773a`, `8068adc`, `f49175d`, `3b596eb`).
   Fred: "YAML path is a very good example to stress our Walk". It did stress it, three ways.

   - `internal/yamlpath/walk.go`: `pathWalker` keeps one frame per open node -- select, index, all,
     recursive, keep -- skips every branch off the path, and keeps the match. `..name` keeps each matching
     value and reads the matches below it from the copy, since `KeepNode` does not descend.
   - `TestReadingAPathByWalkingAnswersAsTheTree`: 91,019 paths drawn from each corpus, suite and seed
     document; 44,146 answer with a node. Same rendering, same `GetPath`, same refusal text. About 19 s.
   - **Found on the way, and fixed:**
     1. ⚠️ **The tape was quadratic under a pin** (`8068adc`). `holdRun` saves one token per collection,
        and `TokenArena.Save`/`Release` walked every chunk in hand; a pin keeps them all. Predates
        `KeepNode`: `golang_source` under one anchor walked in 430 ms against 130 ms, now 163 ms.
        `Stats.Visited` counts it; `TestASaveCostsTheChunksItCovers` reads 400,000 visits on the old scan
        against 2,000.
     2. **A block collection's token moves between `Enter` and `Leave`** -- 3a's first trap, met again.
        `..name`'s answer takes its `Start` at the node's `Leave`, as the tree does.
     3. **`ast.Clone` drops the paths, and its doc said it carried them** (`3b596eb`, doc only).
        `cloneWithPaths` copies them back, since the tree answer carries them.
   - **Measured** (`BenchmarkReadNode`):

     | document / path | tree | walk |
     |---|---|---|
     | canada_geometry `$.type` | 22 ms, 5.9 MB | 18 ms, 0.92 MB |
     | golang_source `$.username` | 158 ms, 61 MB | 131 ms, 4.3 MB |
     | twitter_status `$.search_metadata` | 35 ms, 8.7 MB | 22 ms, 0.83 MB |
     | citm_catalog `$..seatCategoryId` | 69 ms, 31 MB | 54 ms, 2.4 MB |
     | golang_source `$.tree` (most of it) | 155 ms, 61 MB | 206 ms, 111 MB |

     ⚠️ A large answer pays for the copy: `ast.Clone` allocates per node and per token, 618,650 times for
     `$.tree`. And the walk reads the stream to its end after the answer, which is Action 8.

4. ✅ **An AST usability round, judged by examples** [📚] — written 2026-09-17, read back and accepted 2026-09-18
   > Fred's yardstick, and the right one: if the example reads well the abstraction worked.

   1. ✅ Write a YAML config file from nothing — `Example_buildADocument`
   2. ✅ Add a comment to an existing document — `Example_addAComment`
   3. ✅ Strip every comment from a document — `Example_stripComments`, verbatim since 142 was fixed
   4. ✅ Support a custom tag — `Example_resolveACustomTag`, GitLab CI's `!reference`
   5. ✅ Read the four back — Fred, 2026-09-18: "the AST API has been reviewed, with its examples - and it's
      good. 4a is done IMHO". The fifth example, reading a key through a "<<" and through an alias, was written
      after the first read-back and read with them.

4a. ✅ **What writing the four turned up — 2026-09-17, `ab65bde` on `ast/examples`** [📚] (2026-11-24 sweep: closed
   by Fred on 2026-09-18. 4a.6 and 4a.7 are unchanged: the `ErrMove` message does not name `ast.Clone`, and
   `VerbatimFile` still needs `WithSource`. Neither was filed as work)
   > Written the way a first-time user would, library unchanged. The first draft of each ran; what follows is
   > what it took to make each one right.

   **Two defects, filed in the correctness plan.**

   - **141:** `ast.Filter` and `ast.FilterFile` panic on a stream holding an empty document. `ast.Walk`
     passes the nil `Body` to `Visit`, and its own doc says a node must not be nil. `"---\n"`, a comment-only
     file, and `"a: 1\n---\n"` all panic.
   - **142:** `ast.Walk` visits `BaseNode.Comment` and no other comment slot, so `Filter(CommentType, ...)`
     misses head, line, foot, start and end comments. `Walk` reaches 1,362 of the 1,676 comment tokens the
     scanner cuts over the suite and the corpus. It blocks the verbatim way to strip comments:
     `CommentGroupNode.Remove` on everything `Filter` finds, then `VerbatimFile`, keeps the layout and leaves
     `# The end.`, a `FootComment`.

   **Findings on how the API reads.**

   1. ⚠️ **A hand-built string node writes its text as it is.** `ast.String(token.New("8080", ...))` renders
      `8080` and reads back as an integer; 10 of 14 ambiguous texts do not come back as the string built,
      and `a: b`, `- x`, `@x` and `%x` render invalid YAML. `token.String` does the same. The encoder quotes
      before it builds the token (`codec.encodeString`), and nothing exported does it for a caller: the
      example spells it with `token.IsNeedQuoted` and `strconv.Quote`, which fixes all 15 cases tried.
   2. **Every node stands on a token**, spelled twice (`token.New(value, org, token.Position{})`), and the
      collections want tokens that mean nothing to a caller: `":"` for a mapping, `"-"` for a sequence.
      `ast.Mapping` takes its entries, `ast.Sequence` takes none.
   3. **Stripping comments re-lays the document.** `Renderer.File` with `WithComments(false)` works and
      drops the source's indentation of a sequence. The verbatim route needs 142.
   4. **No lookup by key.** Examples 2 and 4 each write the loop over `MappingNode.Values` with
      `ast.KeyName`. The path engine returns the value, and a head comment goes on the entry.
   5. **No splice.** `SequenceNode` has `Replace(idx, value)` one for one; example 4 rebuilds `Values`.
   6. **A moved node needs `ast.Clone`.** Without it `VerbatimFile` returns `ErrMove`, with a clear message
      that does not name the remedy, and leaves partial output, as documented.
   7. **`Renderer.Verbatim` needs the source handed in again** with `WithSource`; the file does not keep it.
   8. **The comment slots are hard to pick without reading the docs**: `BaseNode.Comment` means a different
      thing per node type, and the docs say so. `SetHeadComment` on the entry and `SetComment` on the value
      did the right thing on the first try.
   9. What read well: `VerbatimFile` kept `port: 8080   # the listener` byte for byte beside an added
      comment; `TagNode.URI` named the custom tag directly; `ast.Parent` found the sequence to splice.

   ✅ **141 and 142 fixed on `ast/examples`, 2026-09-17**, and 4a.3 with them: `Example_stripComments`
   removes every group `FilterFile` finds and writes verbatim, keeping the source's indentation.
   `ast.Walk` now visits every comment slot once, in document order; a reflection walk of the node fields
   finds 20,185 groups over the corpus, the suite and the seeds, and `Walk` reaches each exactly once.

   ✅ **4a.1, 4a.2 and 4a.4 answered by `ast.Text`, `ast.Entry`, `ast.Map`, `ast.Seq` and the `Lookup`
   family** (`4cf9ca1`, `c6d4144`), and the examples rewritten with them (`6f6a09f`). Fred, 2026-09-17:
   "a neat way to write a document programmatically without loading the already bloated node interface".
   A fifth example reads a key through a "<<" and through an alias.

4b. ✅ **The inherited API, questioned — Fred, 2026-09-17, closed 2026-09-18** [📚]
   > "We essentially inherited everything from goccy's original project: this is the first time we really
   > challenge it." Usage counted across the repo, with ast's own recursion discounted. The README says
   > there is no release and the API will change, so a cut costs nobody.

   **Removed (tier 1 and 2, Fred: "no question about their removal").**

   - `Node.AddColumn` and `token.Token.AddColumn` (`3cdcffc`): no caller outside `ast`, and inside it only
     its own 19 implementations plus four column shifts in `Merge` and `Replace`, for a renderer that lays
     out from depth. 167 lines.
   - `Node.SetPath`, `IsInvalidTokenTypeError`, `IsInvalidAnchorNameError`, `IsInvalidAliasNameError`,
     `CommentGroupNode.StringWithSpace` (`f300b33`): no caller at all. `PathNode.Literal` with
     `SetPathNode` is what `SetPath` did.
   - `Node.MarshalYAML` (`df14558`, `3f0d57d`): the encoder now writes a node where it stands instead of
     rendering it and parsing the text back. The `Node` interface is down from 11 members to 8.

   ⚠️ **The round trip was losing information**, which the direct path shows: of 34,745 parsed bodies,
   17,521 marshal differently now -- comments kept in 5,412 of them, a node under a `%TAG` handle no longer
   refused as undefined, and a block scalar written under its own header. It also uncovered defect 143.

   **Tier 3, ruled on by Fred on 2026-09-18.** "We'll leave tier 3 for now, and just keep them for the
   record, except the following things todo that would close 4b."

   1. ⛔ `ArrayNode` and `ArrayNodeIter`: only the decoder uses them, to iterate `SequenceNode.Values` through
      a `TagNode`. The iterator type has no user outside `ast`. Kept for the record; nothing moves.
   2. ⛔ `MapNode` and `MapNodeIter` earn their place: `MergeEntry.Sources` and `LookupIn` need an interface
      over a mapping and a `SequenceMergeValueNode`, which is not a `Node`. Kept as it is.
   3. ✅ `ArenaStats` and `TypeStats`: exported instrumentation with no user outside `ast`. **They stay** --
      we measure the arena with them -- **but off the standard build.** Put `Arena.Stats`, `ArenaStats` and
      `TypeStats` behind the `yamlprobe` tag. `ast/scrub_on.go` and `ast/scrub_off.go` already split this
      package that way, so the shape is settled; decide what, if anything, the tag-off file exports.
      **Done, `0f1abcf`**: `ast/arenastats_on.go` holds the two types, `Arena.Stats` and the two `stats`
      methods, and nothing replaces them on a standard build -- no caller needed one. The counters stay on
      every build, since `block.nodes`, `blocks` and `cells` cost an increment per node either way.
   4. ✅ `ast.Parent` searches from the root on every call, so example 4 pays a whole-tree walk per tag.
      **Kept, and the reason is example 4 itself**: `!reference` is how GitLab CI resolves one part of a
      document into another, and resolving it means holding the tree and searching it. Fred, 2026-09-18:
      "I think this is the actual case when we need to pin and explore the whole tree, I think this is
      unavoidable for that specific use case." Say so in the docstring: `Parent` walks from `root`, costs a
      whole-tree descent per call, and needs the tree to still stand -- which rules out a consumer that
      answered `KeepNode` for one subtree and let the parser reuse the rest.
      **Done, `2ff560e`.** The docstring now states the identity match, `Parent(root, root)` returning root,
      the descent per call, and the whole tree standing at once. Writing the first test `Parent` has ever had
      turned up two limits, both now documented and pinned: `parentFinder` has no `*CommentGroupNode` case,
      so nothing inside a comment group is reached, and a `SequenceNode` is descended by `Values` and not
      `Entries`.
   5. ✅ `File.Read` is right as it stands. Fred, 2026-09-18: "this method should just be a wrapper around
      the default Renderer (like String()) but expose a reader interface instead." That is what it does:
      `File.String` is `defaultRenderer.File(f)`, and `Read` hands those bytes out, taking the text once and
      starting over after `io.EOF`. The surprise was mine and it belongs to the caller, not the method --
      `yamlpath.Path.ReadNode(file)` in the tests renders a parsed file back to text so the path engine can
      parse it again. Nothing to do here; the caller is Action 10.
   6. ✅ `SequenceNode` has `Replace` and no insert, so example 4 rebuilds `Values` to splice. **Added,
      `8e0ca1b`**: `Insert(idx int, values ...Node) error` puts values before the value at idx, appends at
      `len(Values)`, and refuses an index outside the sequence. It opens a nil cell in `Entries` and
      `ValueHeadComments` for each value added, and leaves both alone where the parse left them empty, as
      `ast.Seq` does.

      **Which renderer shows a misalignment, measured.** `Renderer.File` reads `Values`, `Entries` and
      `ValueHeadComments` by the same index, so growing `Values` alone puts a later value's head comment
      above an earlier one: for `- a`, `# about b`, `- b`, `# about c`, `- c` it writes `# about b` above
      `a`. `Renderer.Verbatim` matches an entry to its value by identity, searching outwards from the index
      (`verbatim.go:1221`), so it renders the same either way and guards nothing here. The test reads the
      laid-out render.

      ✅ **`Remove(idx int) error` added, `2cc963b`**, on Fred's word of 2026-09-18. `!reference` is a
      splice -- one value out, N in -- which `Insert` alone cannot spell. A splice now reads
      `parent.Insert(at, copies...)` then `parent.Remove(at + len(copies))`, and example 4 no longer walks
      `Values` building a new slice. `Remove` closes the cell the value held in `Entries` and
      `ValueHeadComments`, so the values after it keep the entry and head comment they were written with.

      ✅ **Defect 144 fixed, `e214a2d`.** `Replace` bounded only the high side, so `Replace(-1, v)` panicked
      with an index out of range where every other bad index returns an error. It now refuses anything
      outside `[0, len(Values))`, as `Insert` and `Remove` do, and its comment -- "Replace replace value
      node" -- states what survives the call instead. The guard panics on the parent commit.

5. ⛔ **A second sanity pass on the converters** [⚡] — the pass ran 2026-09-18 and Fred parked what it found
   > The first round left one reading for `ToJSON` and `ToJSONTokens`. It cost 5.9% and 17.7% more allocations,
   > which Fred reads as the shared method not accounting for what this transform needs.

   1. ✅ **Re-measured against the fork point, 2026-09-18. The regression is not moot: +9.46%.** The full
      write-up is in [stream 14](14-json-token-cost.md), "What the sanity pass measured". In short:

      - **`ToJSON` is +9.46% geomean sec/op against `25554c9`**, every row p≤0.002, allocations +4.71%.
      - **The gap splits.** The fork itself costs +5.80%, reproducing the +5.9% recorded on 2026-09-14; the
        44 commits since cost another +3.77%.
      - **The parse layer accounts for none of it.** Tokenize and Parse are unchanged, and a walk floor --
        the same two options, a visitor that does nothing -- is flat: golang_source 127.0 -> 128.0 ms.
      - **The conversion stage carries all of it**, at 1.54x to 1.93x the old converter. The emitter is the
        larger half everywhere but twitter_status, and on four workloads it alone costs more than the whole
        old converter did.
      - **The fork's own 5.8% is the token stream, not the rules.** Both visitors run the same checks in the
        same order; the old one appended bytes, the new one fills a `JSONToken`, runs `wellFormed` and
        `step`, yields, and the sink switches and appends. No `iter.Pull` is involved.
      - **The 3.8% since is unexplained.** A bisect put it on `9c53845` and `37123a0` and read the cause as
        interface dispatch; Fred answered that `Cursor` had beaten `Step` elsewhere. Four mechanism tests
        followed and all came back null: `errors.Is` on the skip path (an identity fast path changes
        nothing), the tape release on a skip (`18189fd`, +0.10%), the token position `Step` used to carry
        (`nodeAt` returning nothing, -0.47%), and the walk machinery (the floor is flat across `9c53845`
        while `ToJSON` moves). Calling the cursor four times a node costs 0.1% to 2.1% of a run, which
        prices the calls and not the interface against a struct. The claim about inlining is withdrawn.
      - **PGO on both sides widens it**, which rules layout out: +11.29% end to end against +9.64%, the fork
        half +7.00% against +5.80%, the 44 commits +4.01% against +3.77%. PGO is worth -9.68% at the fork
        point and -8.32% on master, and that 1.36-point spread is most of the widening.
      - **`step` re-measured**: deleting it is worth **-1.58%**, not the -2.4% recorded. A sixth of the gap.

      ⛔ **Parked by Fred, 2026-09-18**, after the lab on `lab/tojson-sink` showed the machinery is not what
      pays: giving `ToJSON` its own byte sink, with no iterator and no path bookkeeping, is worth -0.68% and
      no row significant. Six targeted removals came back null. The cost is about ten small operations a
      token in `emit` and `Enter`, most of them the rules that closed the defect class where the two
      converters disagreed, and taking it back means an in-depth performance round on the codec.

      📌 **What the 10% is measured against.** `yaml.ToJSON(src)` against `v3.Unmarshal(src, &v)` then
      `json.Marshal(v)`, the route a yaml/v3 user writes: geomean 34.2 ms against 53.7 ms, so **the v3 route
      costs 1.57x our time**, and on golang_source we allocate 4.1 MB in 219 objects against 68.6 MB in 1.4
      million. Fred: "even 10% slower it still kicks".

      📌 **How it was run**, for whoever repeats it: `internal/analysis` and its `workloads` package have not
      changed since `25554c9`, so `go test -c ./internal/analysis` in a worktree at each commit gives
      binaries that run the same benchmark code over the same six documents. Interleave them -- two
      sequential `-count=6` runs of one pair once reported +2.95% and -1.24% on this host. The walk floor and
      the emitter-only benchmark were added as an untracked file in each worktree, since a floor written
      against `Step` does not compile against `Cursor`.
   2. 📝 The hints idea is [stream 14](14-json-token-cost.md): a caller says what it reads, and the emitter stops
      keeping what nobody asks for. `jsonTokener.step` keeps `Path` and `Depth` frames for a sink that reads neither.
      Parked with trajectory 5, 2026-11-24: `step` still runs on every token (`codec/jsontoken.go:656`), and
      stream 14 is parked
   3. 🔍 Ask the same question of the encoder and the decoder: what do they each read that the shared rule computes anyway.
      Parked with trajectory 5, 2026-11-24: not taken up

6. ➡️ **Wrap the test suite up and move it out** -- **moved to [stream 16](16-conformance-split.md)**,
   opened 2026-09-19 on Fred's five rulings.
   > [Stream 4](4-test-suite-generator.md) has always said the generator is a temporary tenant.

   The work is larger than a trajectory of this stream: a module layout, a test triage of 29 files, a
   release format and two coverage gaps. It has its own document now. The clear-cut inside `go-yaml` comes
   first and the move after.

## Actions

1. ✅ **Write the four AST examples** (trajectory 4) — five in the end, `ab65bde` and `6f6a09f`, accepted by
   Fred on 2026-09-18. They found defects 141, 142 and 143, and produced seven builders and lookups.

2. ➡️ **Open the test suite split** (trajectory 6) -- opened 2026-09-19 as
   [stream 16](16-conformance-split.md), which carries the rulings, the measurements and the actions.

3. ✅ **Retire `Step` for `Cursor`** (trajectory 3) — nine commits on `walk/cursor`, accepted by Fred on
   2026-09-17. Fred merges and pushes.

4. ✅ 📚 **Document the PGO gain** and publish a representative profile. Done after the 2026-11-24 sweep:
   `docs/doc-site/about/performance.md`, `internal/benchmarks/README.md` and `internal/benchmarks/default.pgo`.

5. ⛔ Trajectory 2 is closed. Do not reopen it on a number smaller than the 8 to 11% a consumer gets from `-pgo`.

6. ✅ **Take up the two parked findings** (3h) — done 2026-09-17: `18189fd`, and defects 139 and 140.

7. ✅ **Build `KeepNode`** (3j) — `42aad05`; `Path.ReadNode` walks since `f49175d`. Opt-in, so the four existing consumers see
   no change.

8. ✅ **`StopWalk` stops the parse** — Fred, 2026-09-17: justified already by sparing a visitor
   `SkipNode` to the end; stopping the reading is what only the parser can add. `b807772`: a private
   `walkStopped` panic unwinds the descent and `Walk` recovers it. A later refusal is not reported; a
   visitor wanting the whole stream checked answers `SkipNode` instead. `f01aa65`: `pathWalker` hands a
   settled `.name` or `[k]` answer up at once, so `canada_geometry` `$.type` reads in 0.26 ms against
   21 ms, and `twitter_status` `$.statuses[3].user` in 1.5 ms against 32 ms.

9. ✅ **Close 4b** — five commits, merged to master 2026-09-18: `0f1abcf` puts the arena's figures
   behind `yamlprobe`, `2ff560e` documents and tests `ast.Parent`, `8e0ca1b` adds `SequenceNode.Insert`.
   `e214a2d` fixes defect 144, found while adding `Insert`, and `2cc963b` adds `SequenceNode.Remove` so a
   splice reads as two calls -- both on Fred's word of 2026-09-18. Both modules green on master,
   `golangci-lint` clean. Fred pushes.

10. ✅ **Stop passing a parsed `*ast.File` to `Path.Read` and `Path.ReadNode`** in `path_test.go` -- done
   2026-09-19 on `test/path-reader`, and it was four sites and not two: `TestPath_ReservedKeyword`,
   `TestPath_Invalid` twice, `TestPath_ReadNode`. Each called `parser.ParseBytes(test.src)` and passed the
   `*ast.File` to a method taking an `io.Reader`, so `File.Read` rendered the tree back to text, `ReadNode`
   copied it into a `bytes.Buffer` and the path engine parsed the document a second time. `53ba699` passes
   `strings.NewReader(test.src)`, as lines 195 and 1234 of the same file already did, and `06fa4c2` corrects
   the "expected error" message on `TestPath_ReadNode`'s success path. `TestPath_FilterFile` still covers the
   tree. `Read` and `ReadNode` were both right -- they read a stream, and `f49175d` and `f01aa65` made
   `ReadNode` walk it.

11. ✅ **Re-measure `ToJSON` against `25554c9`** (trajectory 5.1) — done 2026-09-18. **+9.46%, so the
   regression is not moot.** The fork itself costs +5.80% and the walk-interface commits another +3.77%;
   the parse layer is unchanged and the conversion stage carries all of it. Written up in
   [stream 14](14-json-token-cost.md).

## Appendix — concerns to argue with

### A. ✅ The SAX win and the SAX shape are two changes — settled 2026-09-16 by 2f

They are indeed two, and both were priced: the inversion is worth 15 ns a token and the dispatch costs 6 of
them back, whether it is written as an interface or as a `func(...) state`. The caution about a Go switch
beating a table held.

The original argument follows.

The win described — the arena owned by the scanner, `*token.Token` handed over, no data moved between layers — does
not need a callback. A pull API can hand back a pointer into the scanner's arena exactly as well as a push one can.
So there are two proposals here and they should be measured apart: **stop copying tokens**, and **invert the control
flow**. The first is where the bytes are; the second is a much larger change to the parser and the descent.

One caution on the shape itself. `Visit(token.Type, *token.Token) Visitor` returning the next visitor is
`go/ast.Visitor`'s pattern, and for a *tree* it reads well. A token stream is flat, so the returned visitor is not a
descent — it is the parser's next state, expressed as an interface value. That is a dynamic dispatch per token, and
this codebase has measured a Go switch beating a table twice, in the JSON parser and in the YAML scanner. The state
machine that replaced the grouper's stack of closures is the same lesson. Worth a microbenchmark before the shape is
fixed, since the parser's main loop reacting to `token.Type` is what we would be replacing.

`iter.Seq` against a pull API was already parked once, in [stream 11](11-json-tokens.md): `iter.Pull` costs a
coroutine switch per token. `BenchmarkPullOverhead` in `internal/analysis` exists and is the place to start.

### B. ⛔ Who owns a token, and how long does it live — not needed, 2026-09-16

The contract was to be written before the arena moved into the scanner. The arena is not moving, so no
lifetime changes and nothing has to be restated. Whoever reopens this writes it first.

The original question follows.

If the scanner owns the arena and hands `*token.Token` over, the lifetime has to be stated, because three things
already depend on it and they do not agree:

- **verbatim** needs `token.Origin` to stay a slice of the source for the life of the document;
- **anchors** need the tape to keep every anchored span to the document's end, which `closeAnchor` already does;
- **the walk** promises its nodes only until `Leave` returns, and a token handed to a visitor is a different promise
  from a node handed to one.

A pointer into an arena that is recycled is the shape of defect 72, where `AliasNode.Target` read another part of the
document and every small fixture passed. Write the contract first.

### C. "Nodes within a flow" — ✅ settled 2026-09-15, it moves less than feared

The question was whether the AST grows a way to represent a collection that is not complete yet, or whether only the
parser changes. It is the second, and the AST needs nothing: a flow mapping is already a `MappingNode` with
`IsFlowStyle`, the walk already receives one with `Values` empty, and entries already arrive one at a time. The
measurement is in "What the walk already does with a flow" above. What remains is a `parser/group` and token arena
round.

### D. What the round is held to

The anchor point is the thing to defend, and the instruments already exist to defend it: `go test ./...`,
`go test -tags yamlprobe ./internal/ledgers/...`, both other modules, and the conformance scores in
[stream 2](../2-correctness.md). A ledger that stops showing a recorded defect fails, which is what makes a refactor of
this size something other than a bet. ⚠️ The scanner ledgers are the ones that matter most here and `stateLedger` is
the one no CI job runs. ✅ Closed by `ae1a593d`, which adds a `ledgers` job to
`.github/workflows/go-test.yml`. Its red state since 2026-11-25 is followed in stream 24.

## Achievements

### 1. Window a flow collection ⭐⭐⭐

Landed 2026-09-15 in `e28792c`, `94114a5`, `6ba92cd` and `8a01a77`. A flow collection is held only as far as
7.4.2 allows a key to run. Minified JSON fell from 35.6 MB to 1.5 MB an op, pretty-printed 43 times less, a
payload under a key 23 times less; `flow_wide` held more than 50,000 tokens and now holds 2. Defect 138 closed
on its own look, with two adjacent divergences.

### 2. The scanner and parser handover ⭐⭐

Closed 2026-09-16 without shipping code, which is the achievement. Eight measurements replaced a premise --
"the scanner is the wall, and the gap is a copy-token design" -- with numbers: our scanner is 1.6 to 2.5 times
faster than yaml/v3's, copy elimination is worth nothing, the descent has no hot spot, and PGO alone beats every
hand optimisation on the table. Two instruments came out of it and stay on `lab/parser-layers`: `v3lab`, which
calls v3's own entry points so the layers can be compared one at a time, and `layers.py`, which attributes a
profile to each layer of the parse.

⚠️ Cost: a day, and two changes built and thrown away. The PGO check would have closed it in an hour if it had
been run first. That is now a memory.

### 3. The walk's interface ⭐⭐

Landed 2026-09-16 and 17 on `walk/cursor`, nine commits. `Step` is retired for `Cursor` and `Closing`;
`Enter` and `Leave` return an error, with `SkipNode` and `StopWalk` carrying what a `bool` could not say;
a mapping the walk entered is left when the document is refused; `transform` reads the parse's own tokens
instead of scanning the source twice, which is 10 to 13% of a transform; and two consumers stopped
recording what nobody reads.

Judged as Fred asked, by reading the four call sites back: leaner, better differentiated, and the right
support at last for questions `Step` was already answering. See 3i.

⛔ What it did not do: make the consumers smaller, or move any decode workload. Each consumer folds a
document into something of its own, and the walk was never carrying that.

### 4. The AST, judged by examples and challenged ⭐⭐⭐

Landed 2026-09-17 on `ast/examples`, eleven commits. Five examples -- build a document, add a comment, strip
every comment, look a key up through a merge and an alias, resolve GitLab CI's `!reference` -- written the
way a first-time user would, then read back.

They found two defects in the walker (`ast.Filter` panicking on an empty document; `ast.Walk` reaching one
comment slot of eleven) and a third in the renderer (143, open). They also produced the first additions the
AST has had for its own sake: `Text`, `Entry`, `Map` and `Seq` to write a document without tokens, and
`Lookup`, `LookupIn` and `LookupMerged` to read one with the merge type's precedence.

Then the inherited surface was challenged for the first time: `AddColumn`, `SetPath`, `MarshalYAML` and four
helpers went, and encoding a node stopped rendering it to text and parsing it back -- which was losing
comments on 5,412 of 34,745 corpus bodies and refusing a node under a `%TAG` handle.

Fred, 2026-09-17: "the AST API covers these diversified use cases well and with a readable code to work with
a yaml document, either synthetic or from a parse". He read the examples back on 2026-09-18 and accepted
them, which closes 4a, and 4b closed on 2026-09-18.

### What the perf story ends on — Fred, 2026-09-16

Four results, in his words:

1. **The cost of flow-only documents is down**, JSON in particular: 35.6 MB an op to 1.5 MB.
2. **The last gap is closed**, and it was flow-style: defect 138, with two adjacent divergences.
3. **The scanner is maxed out.** Any single optimisation now lands well below what turning PGO on gives, which
   is the signal to stop.
4. **Beating this level needs a major rethink.** The common ideas were explored and measured -- pushing tokens,
   a SAX callback, pointer handover, copy elimination -- and none is better than what is there; several are
   worse.

📌 **And the reading to keep.** What is left looks like an incompressible processing cost, implied by covering
the whole spec and the YAML variants. **go-yaml/v3 does not compete on fair ground here**: a Go decoder may skip
or ignore what it will discard at the end, and we may not. Comments, non-scalar keys, verbatim origins,
directives, both versions' resolution -- we carry all of it through the parse because a caller can ask for any
of it. That is where the per-token cost goes, and it is not waste.

⛔ **End of the performance story for this round.**
