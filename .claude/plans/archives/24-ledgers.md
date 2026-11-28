> [!NOTE]
> 📦 Archived 2026-11-26 by Fred: done. Last commits `31a62212` (README) and `695efbfb` (`stateLedger` comments).
> 2026-11-26: actions 1-3 done and merged, master `63355f9a` (11 commits from `14f24d50`, not pushed). Every
> trajectory item is closed but the yamlgen registers, which stay as they are (see Achievements).
> 2026-11-26: Fred's four calls taken (trajectory 1). Two ledgers cannot move under `internal/ledgers`; see 1.2.
> 2026-11-26: action 2 done; the three branches it waited on merged to master `14f24d50`, not pushed.
> Last revision: 2026-11-25 -- opened by Fred, split out of [stream 10](10-quality-rounds.md) when that one was
> archived. Inventory taken on master `e9e562bb`.

# Stream 24 -- The ledgers: one ratchet, one place, green in CI

## Summary

A ledger records what a package is known to get wrong, keyed by the case that shows it, and fails both ways: a new
divergence fails, and so does a recorded one that stopped showing. We have 13 of them in five places. Four use
`ledgers.Compare`; eight write the check out by hand, each with its own messages. One of them is red on master for a reason that is not a defect.

This stream refactors and polishes them: one ratchet (`ledgers.Compare`), a ruling on what a ledger is allowed to fail on,
one placement rule, every ledger run in CI, and a README that says how to re-baseline each one.

## Context

The inventory, master `e9e562bb`:

| ledger | file | entries | ratchet |
|---|---|---|---|
| `positionLedger` | `internal/ledgers/scanner/position_test.go` | 0 | `ledgers.Compare` |
| `offsetMissLedger` | `internal/ledgers/scanner/offset_test.go` | 0 | `ledgers.Compare` |
| `extentLedger` | `internal/ledgers/scanner/extent_test.go` | 0 | `ledgers.Compare` |
| `stateLedger` | `internal/ledgers/scanner/state_test.go`, `yamlprobe` | 6 | `ledgers.Compare` |
| `keyLedger` | `parser/probe_test.go`, `yamlprobe` | 1 | its own |
| `acceptanceLedger` | `internal/conformance/acceptance_test.go` | 0 | its own, plus `assertLedgerIsExercised` |
| `jsonLedger` | `internal/conformance/json_test.go` | 2 | its own |
| `jsonTokenLedger` | `internal/conformance/jsontokens_test.go` | 2 | its own |
| `roundTripLedger` | `internal/conformance/roundtrip_test.go` | 0 | its own |
| `decodeLedger` | `internal/conformance/decode_test.go` | 31 | its own |
| `noExpectationPins` | `internal/conformance/noexpectation_test.go` | 9 | a pin table, not a ratchet |
| `walkStreamHoldOuts` | `codec/walkvalue_internal_test.go` | 0 | its own |
| `ledger` | `internal/testintegration/yamlgen/ledger_test.go`, its own module | 0 | its own, plus `TestEveryLedgerEntryNamesItsPin` |

`yamlgen.Ledger`, `yamlgen.Lax` and `yamlgen.Strict` are exported data about generated shapes, not a ratchet. They stay out
of scope, as stream 10 ruled.

What is known to be wrong:

- ✅ (2026-11-26, `4ad604b3`) **`TestStateLedger` is red on master** (`go test -tags yamlprobe ./internal/ledgers/scanner/`). Every entry still reads
  `Failed: 0`; only `Tested` moved (759,936 -> 759,907, 3,795 -> 3,796, ...). The ledger stores the denominator in the
  compared value, so any change to what the scanner tests counts as a defect. Stream 22 item 1.4 added a `ledgers` job to
  `go-test.yml` and re-baselined it in `71a1b1e4`; it has drifted again since.
- **Eight hand-written ratchets.** Only the four scanner ledgers use `ledgers.Compare`. Five conformance ledgers, `keyLedger`,
  `walkStreamHoldOuts` and the `yamlgen` ledger each write the two-way check out again.
- **Seven of the 13 are empty.** An empty ledger is a plain "everything passes" test with ledger machinery around it. That
  may be worth keeping, because the machinery documents how to record a regression, but it is a call to make once.
- **`internal/ledgers/README.md` is stale**: it lists "conformance's three and the root `decodeLedger`", which moved to
  `internal/conformance/` (`f47c97cc`, `b4f82c65`) and number six.
- Lessons already paid for, which the polish should build in:
  - [[a-ledger-sha-does-not-survive-rebase]]: key on the case name or the `TestFixed*` name, never on a SHA, in comments too.
  - [[a-ledgers-prose-is-not-its-data]]: `offsetMissLedger`'s comment was false about two of its five entries.
  - [[a-ledger-can-count-dead-state]]: `lastIndentLevel` was counted for three months after nothing read it.
  - [[hold-outs-key-on-the-difference]]: a guard should fail when the world changes, not when someone remembers.

## Trajectory

1. ✅ **Fred's calls**, 2026-11-26
   1. **A ledger fails on its defect count only.** `stateLedger` compares `Failed` exactly, logs `Tested`, and fails on
      `Tested` only when it falls to 0 (the harness went blind). The corpus fingerprint is logged, not compared.
   2. **Every ledger under `internal/ledgers/<package>/`.** Helpers are copied, as the README's step 4 already does.
      Two cannot move as things stand, and stay beside their package, listed in the README as exceptions:
      - `walkStreamHoldOuts`: `TestWalkMatchesTheStream` is `package codec` and decodes with the unexported
        `treeOnly()`.
      - the `yamlgen` `ledger`: it sits in the `internal/testintegration` module, which requires conformance-suites;
        the root module may not.
   3. **Empty ledgers keep the machinery**: an empty map and one `ledgers.Compare` call.
   4. **No `go.mod` for `internal/ledgers`.** Drop the promise of one from `doc.go` and the README.
2. ✅ **Green first**: re-baseline `stateLedger` under rule 1.1, and find the commit that moved its counts.
3. ✅ **One ratchet**: move every hand-written two-way check onto `ledgers.Compare`, or a sibling for struct values
   (`roundTripLedger` holds an outcome and a reason). One message shape for "new", "gone" and "moved".
4. ✅ **One placement**, as ruled in 1.2: the five `internal/conformance` ledgers, `noExpectationPins` with them if it
   stays a ledger, and `keyLedger` move to `internal/ledgers/conformance/` and `internal/ledgers/parser/`.
5. ✅ 🛠️ **Every ledger in CI** (`b2cee853`: the job runs `-tags yamlprobe ./...`; `internal/testintegration` runs in the
   shared monorepo job), with the tags it needs (`yamlprobe` for `stateLedger` and `keyLedger`), in one job.
6. ✅ 📚 **Polish**: one README naming every ledger, what it measures, and how to re-baseline it; comments that agree with
   the data; no SHA used as a key.

## Actions

1. ✅ `stateLedger` to rule 1.1: compare `Failed` only, `Tested` > 0, fingerprint logged.
2. ✅ Move each ledger (1.2), porting it to `ledgers.Compare` in the same commit, one ledger or one package per commit.
   Start with `jsonLedger` and `jsonTokenLedger` (two entries each, `map[string]string`); the rest follow by size.
   `walkStreamHoldOuts` and the `yamlgen` `ledger` stay put and only port to `ledgers.Compare`.
3. ✅ READMEs: `internal/ledgers/README.md` (lists two ledgers moved long ago, says no CI job passes the tag, promises a
   `go.mod`) and `scanner/README.md` (says three ledgers and "18 misses"; there are four, and `offsetMissLedger` is
   empty) rewritten to one table of every ledger, what it measures, how to re-baseline it.
4. ✅ Fred's four calls (Trajectory 1), 2026-11-26.
5. ✅ Merge the three branches this stream builds on: master `14f24d50`, 2026-11-26.
6. ✅ Bisect the `stateLedger` drift since `71a1b1e4`, then re-baseline. Two scanner fixes moved it, all at 0: `925f98fd`
   (+1 / +2 / +1 / 0 / 0) and `b026af07` (-31 / -31 / 0 / -5 / -3). Re-baselined in `4ad604b3`, and again over the v0.0.3
   corpus in `14f24d50`.

## Achievements

### 2026-11-26, branch `test/ledgers-one-place` ⭐⭐

1. `55387ed8` `stateLedger` compares disagreement counts only (rule 1.1); the checks and the corpus fingerprint are
   logged, and a named check that ran zero times fails. `corpusFingerprint` and the `disagreement` type are gone.
2. `42917fe1` the five Test Suite harnesses and `noexpectation_test.go` (it reads `decodeLedger`) move to
   `internal/ledgers/conformance/`, a pure rename. `internal/conformance` keeps the eight `ast.Renderer` tests.
3. `ledgers.CompareNames` added for ledgers that record a reason, not a measurement. Ported: `jsonLedger` and
   `jsonTokenLedger` (`8f9fc1be`), `decodeLedger` (`3c200969`), `walkStreamHoldOuts` (`4a3b950f`).
   `roundTripLedger` (`a36cdaae`) and `acceptanceLedger` (`532f77cf`) compare their measurement half (outcome,
   verdict) with `Compare`; `assertLedgerIsExercised` went, since `Compare` fails an entry for an unscored case as stale.
4. `b397d6ad` `keyLedger` moves to `internal/ledgers/parser/key_test.go`, same rule as `stateLedger`.
5. 🔥 **Found on the way: 2,192 corpus documents skipped for closed defects.** Hand-written substring checks above
   two ledgers held documents out and never retired, each citing a pin that no longer exists:
   - `492f74e3` `TestWalkMatchesTheStream`: five checks, 1,412 seeds. All now agree or are refused by both paths.
   - `4c7a25c5` `TestToJSONMatchesTheValueConverter`: nine checks, 780 seeds counted as "diverge on purpose", seven
     cited pins all gone. 301 now compare equal, the rest are refused by both.
   This is [[hold-outs-key-on-the-difference]] again: a skip keyed on the input does not notice the fix.
6. `63355f9a` one README table of the eleven ledgers, with ratchet, corpus and build tag; `scanner/README.md` fixed
   (four ledgers, not three; no "18 misses"; no "/tab at 100%"; CI does pass the tag); `doc.go` drops the `go.mod` promise.

7. `31a62212` the README opens with one line on the tree, and "Running them" notes that each directory holds test
   files only. Fred's patch also kept the `go.mod` promise; dropped, as call 1.4 ruled.
8. `695efbfb` (branch `test/state-ledger-comment`) `stateLedger`'s comments lose the per-commit history of how the
   number of checks moved at each re-baseline (57 lines), since that number is no longer compared, and cite no SHA.

Left as they are, by design: the `yamlgen` registers (`ledger`, `lax`, `strict`) are shape predicates that rapid
property tests consult through `yamlgen.Known`, so there is no fixed name set for `Compare`; their fixed direction is
`TestEveryLedgerEntryNamesItsPin` and the `TestFixed*` pins. Module-bound too: they need conformance-suites.

Root, `-tags yamlprobe ./...` and `go test work ./...` pass; lint 0 issues.
