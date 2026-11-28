> [!NOTE]
> Last revision: 2026-11-25 -- opened and parked. Fred chose option A first (the root module requires core/json); this
> stream holds option B, the rework of the dependencies, for later. Nothing here is started.

# Stream 23 -- A json module, with an internal pivot

## Summary

`codec.FromJSON` now reads JSON with the lexer of `github.com/go-openapi/core/json` (option A, branch
`feat/fromjson-core`), so every user of go-yaml's root module inherits core/json, swag/conv and swag/pools. Option B
keeps the root module free of core: the JSON features move to a nested module `github.com/go-openapi/go-yaml/json`,
with names that no longer stutter, and core's `yaml-lexer` imports that module instead of `codec`.

## Context

- Measured 2026-11-25 (stream 22 item 12, lab `lab/fromjson-core`): the core lexer route takes 0.32-0.36 of v3's
  route on every workload and allocates no more than the YAML parser route (37.8k against 38.0k on golang_source).
- core's `json/lexers/yaml-lexer` (branch `feat/yaml-lexer-go-yaml`, worktree
  `/home/fred/src/github.com/go-openapi/core/.worktrees/feat/yaml-lexer/json/lexers/yaml-lexer`) consumes
  `codec.ToJSONTokens`, `JSONTokens.Tokens()` and the parser options only.
- Moving the JSON code wholesale fails: `codec` calls the engine itself in three places.
  - `encode.go`: `fromJSON(jsonBytes, false)` turns a `MarshalJSON` result into YAML.
  - `decode.go`: `ToJSON(b)` hands an `UnmarshalJSON` method its JSON under `UseJSONUnmarshaler`.
  - `types.go`: a `MarshalJSON` method on a codec type calls `ToJSON`.
  With the engine in `go-yaml/json`, the root would import it, and core with it.
- What the engine takes from codec's internals (compiled apart, 2026-11-25): `Encoder.encodeString` (with no options
  it reduces to `token.IsNeedQuoted` and `strconv.Quote`), the scratch-node helpers of the stream path,
  `mergeTagError` (decode.go), ten functions of `codec/internal/astutils`, three of `codec/internal/codecutils`, and
  `internal/nocopy`. About 2,700 lines of code and 3,500 of tests.

## Trajectory

1. 📝 **The pivot.** Move the engine (`jsonTokener`, `ToJSONTokens`, `toJSON`, the JSON-to-YAML stream writer) into
   `github.com/go-openapi/go-yaml/internal/jsonconv`. Move `codec/internal/astutils` and `codecutils` to
   `go-yaml/internal/`, and `mergeTagError` with them. `codec` keeps its three uses through `internal/jsonconv`.
2. 📝 **The module.** `github.com/go-openapi/go-yaml/json`, requiring core/json, exports the API without the `JSON`
   prefix: for instance `json.FromYAML` (was `codec.ToJSON`), `json.Tokens` and `json.Token` (was `JSONTokens`,
   `JSONToken`), `json.ToYAML` (was `codec.FromJSON`, on core's lexer), `json.TokensToYAML` (was `FromJSONTokens`).
   A nested module may import the root's `internal/` by path; gopls does so with `golang.org/x/tools/internal`.
3. 📝 **The consumer.** core's `yaml-lexer` imports `go-yaml/json`. The graph `yaml-lexer -> go-yaml/json -> core/json`
   has no cycle: `core/json` and `yaml-lexer` are separate modules.
4. 📝 **The root.** The root module drops core/json again. codec's `MarshalJSON` path keeps the YAML parser route.

## Actions

1. 🔍 Fred's call: remove `codec.ToJSON`, `codec.FromJSON` and `codec.ToJSONTokens`, or keep them as forwarders
   (no release yet, so removal costs nothing outside this repository and core's branch).
2. 🔍 Fred's call: the exported names of the json module.
3. 📝 Release in lockstep: `go-yaml/json` depends on internal packages, so both modules are tagged from one commit.
4. 📝 Keep the agreement test (`TestTheLexerAndTheParserAgreeOnTheJSONTestSuite`, 318 files) across the move: it is
   the guard between the json module's lexer route and codec's parser route.

## Achievements

None yet.
