> [!NOTE]
> 📦 Archived 2026-11-26 by Fred, complete.
>
> Last revision: 2026-11-26 (late) -- conformance-suites v0.0.4 bumped (`fd6a49c2`, on master); nothing open.
>
> Before: 2026-11-26 (night) -- bookkeeping. Trajectory 1 to 4 done on master `1aed2457` (not pushed); one item
> left, and it waits on conformance-suites (4.4). ⚠️ `TestEveryRefusalSaysWhy` is red on master on 21 `Refusals()`
> entries until then, by Fred's call. The five unproven messages stay unreached (Fred, item closed).
> Previous: 2026-11-26 (evening, trajectory 4 merged `f07f28c0`), 2026-11-26 (step 2, `7db4c564`; group C, `3034f4e6`),
> 2026-11-24 (sweep: 76 templates, 25 unreached), 2026-09-10 (opened: 27 messages nothing provokes).

# Stream 8 — Parser diagnostics

## Summary

Scrub the parser's error vocabulary: find the messages nothing provokes, provoke or delete them, and word the rest so
they name the YAML construct and the rule that failed.

Where it stands on master `1aed2457`: **70 message templates, 9 unreached, ceiling 9** (it was 79, 27 and 27). The
corpus refuses 9,415 of 28,278 compact cases with 80 distinct complaints. Of the 9 unreached, 2 are guards between two
layers, 2 are kept on purpose, and 5 have no route that fuzzing found and none proven absent.

Doing it found nine defects (213 to 217 filed, four more fixed in their own commits), one of them a panic.

## Context

The measurement is automatic: `TestTheParserVocabularyGapIsMeasured` in
`internal/testintegration/yamlcorpus/vocabulary_test.go` reads the `NewSyntax` and `ErrInvalidToken` literals out of
every package under `parser/` and `internal/scanner/` with `go/ast` (`parser/internal/group` included since
`140eb7d3`), normalizes them as `yamlbuild.RefusalSignature` normalizes a real message, and names what the corpus,
`yamlbuild.Refusals()` and our own `messagePins` do not reach.

What pins wording, and where:

- `messagePins` (go-yaml, `internal/testintegration/yamlcorpus/messagepins_test.go`): six documents, five messages,
  checked by `TestEveryMessagePinSaysWhy`.
- `yamlbuild.Refusals()` (conformance-suites, 42 entries): checked by our `TestEveryRefusalSaysWhy`.
- `parserComplaints` (go-yaml, `refusals_test.go`): every signature the compact corpus draws, 80 today.
- `TestTheWalkHandsOverTheSameTree` hashes each refusal's message; it was re-baselined twice for wording only, after
  checking that the digest with the message left out was master's.

Two traps, both met on 2026-11-26:

- `RefusalSignature` reads an apostrophe as the start of a quoted run, so no message holds one ("the line of its key",
  not "its key's line"), and a `%q` of free text splits into several signatures unless a colon precedes it (the
  signature drops what follows a colon): `a block scalar header cannot take this option: %q`.
- A message built with `fmt.Sprintf` counts as a template only where `NewSyntax`/`ErrInvalidToken` takes the call; the
  `%s` of `%YAML`/`%TAG` became two literals for that reason (`a2859692`), and `%TAG` in a literal is read as a `%T` verb.

## Trajectory

1. ✅ **Triage** the unreached messages into reachable, reachable elsewhere, guard, dead (2026-11-26). Coverage over both
   modules, 1,080 probes, and fuzzing with a panic on each site (four rounds, 3 min per target).
2. ✅ **Provoke what is reachable**, with pins of our own (`messagePins`), since `Refusals()` lives in conformance-suites.
3. ✅ **Delete what is dead**: three checks `parseScalarValue` made impossible (`3034f4e6`). Fred kept the eight guards and
   had them marked (`e224e7d4`); six of them now share the scanner's message for the same fault.
4. ✅ **Judge the wording** (Fred's rulings, 2026-11-26; table and decisions in the
   [wording document](8-parser-diagnostics-wording.md)):
   1. The model is the recent shape: name the construct with the spec's nouns, state the rule that failed, plain verbs.
   2. Pinned phrases are ignored: conformance-suites adapts its `Refusals()` to our messages.
   3. Every message is in scope, guards and unreached included.
   4. ✅ (`fd6a49c2`, conformance-suites v0.0.4) conformance-suites releases with the new `Says` values and the go-yaml stance's `merge-key-without-mapping`
      departure (it matches the old `could not find merge key`). Then bump `internal/testintegration/go.mod`, rerun
      `TestEveryRefusalSaysWhy`, and move what a bump moves: the corpus copy, `stateLedger`, the two ast floors.
   5. ⛔ Positions (does an error point at the right place): out of scope, "a deep rabbit hole, not now".

## Actions

1. ✅ **The conformance-suites bump** (4.4) -- `fd6a49c2`, v0.0.4. `TestEveryRefusalSaysWhy` passes; the corpus adds
   `{?}` and relabels one flow pair, both already rejected; `stateLedger` and the ast floors hold unchanged. The 21 entries and their new messages are listed at
   the end of the [wording document](8-parser-diagnostics-wording.md).
2. ⛔ **The five unproven messages** -- Fred, 2026-11-26: left as they are, unreached, and the item closed. None was
   reached in 11 min of fuzzing with a panic on its site, the old wording included:
   - `a scalar tag stands on a node that is not a scalar` (`parser/tags.go:22,25`): reached once by `"!!int !a\n? x"`
     before `eb39d5ef` sent that shape to `a node takes at most one tag`;
   - `a block scalar header at column 1 has no content below it` (`internal/scanner/multiline.go`): its one route found,
     DEL in the content, now refuses the DEL (`ce9ed56c`);
   - `a mapping key needs a ':' after it`, `the '?' of an explicit key has no node after it`, and `this node cannot be a
     mapping key` (two sites), all in `parser/mapping.go`.

## Achievements

### 2026-11-26 ⭐⭐⭐

1. ✅ **Triage and deletion** [🏁] (`2152f7cb`, `3034f4e6`, `e224e7d4`): ceiling 28 -> 25 -> 22; three dead checks gone,
   eight guards marked.
2. ✅ **Pins of our own** [🏁] (`a2859692`, `7db4c564`): `messagePins`, five messages; ceiling 22 -> 16.
3. ✅ **The wording** (`7f458049`, `459e898e`, `ad005898`, `f07f28c0`), reviewed section by section with Fred:
   - every parser and scanner message names the construct; the escape messages merge into `\x takes two hexadecimal
     digits` and its twins; the guards take the scanner's message; templates 79 -> 69, ceiling 16 -> 9;
   - two new checks with their own messages: `an alias cannot carry an anchor or a tag`, and a scanner stack of open flow
     collections (`Scanner.flowOpen`) that refuses `[{]}` with `found ']' where '}' closes a flow mapping`;
   - `]: 1` reads `found ']' with no '[' to close` and points at the `]`.
4. ✅ **Nine defects found on the way**, each fixed and tested:
   - 🔥 213 (`69e2919c`): `ParseBytes("|\n\n\t ")` panicked in `Scanner.emptyLinesToken`, a regression from `925f98fd`;
   - 214 (`8eac0092`): a `\r\n` inside a quoted scalar read as two breaks;
   - 215 (`c5219188`): anchors named `-`, `?`, `<<:` refused;
   - 216 (`231429c5`): a tab after a flow quoted scalar's indentation refused;
   - 217 (`ce9ed56c`): DEL in a root block scalar refused as a block with no content;
   - `eb39d5ef`: a second tag over a collection named as `specified not scalar tag`;
   - `459e898e`, `ad005898`: the two new checks above;
   - `1aed2457` (stream 22 item 7.11, from the conformance-suites report): a lone `?` before a flow indicator read as
     the scalar `"?"`.
5. ⛔ withdrawn on the way: `!!str [a]` parses, and the decoder refuses it; syntax and load stage both behave.

### 2026-09-10 ⭐⭐

6. ✅ **The vocabulary is measured, not counted** [🏁]: `TestTheParserVocabularyGapIsMeasured` replaced a hand-count that
   said 93 where the source had 79.
7. ✅ **Eight provoked on purpose** [🏁]: byte order marks in two positions, a value after a document separator, four
   escape and surrogate faults, a `%TAG` with no prefix. Two are documents YAML 1.2 accepts.

## Closed open items

- ✅ "A message with no path may still be right to keep": Fred's ruling, 2026-11-26 -- keep the guards, comment them.
- ✅ "Wording is not measured at all": `messagePins`, `Refusals()` and `parserComplaints` pin every reached message, and
  the vocabulary test fails a template nothing reaches past the ceiling. Positions stay unmeasured (4.5).
- ✅ "The ceiling wants lowering": 9, and the comment above `const ceiling` records each step.

## Reference

- [wording document](8-parser-diagnostics-wording.md) -- the reviewed table, what was applied, the `Refusals()` list.
- `internal/testintegration/yamlcorpus/vocabulary_test.go`, `messagepins_test.go`, `refusals_test.go`.
- conformance-suites `yaml/yamlgen/yamlbuild/refusals.go` -- `RefusalSignature` and `Refusals()`.
- Stream 2 closed table, defects 213 to 217.
