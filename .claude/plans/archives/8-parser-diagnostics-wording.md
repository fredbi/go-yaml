> [!NOTE]
> 📦 Archived 2026-11-26 by Fred, with stream 8.
>
> Last revision: 2026-11-26 -- reviewed with Fred section by section, every section accepted; merged to master `f07f28c0`. Previous: first draft. Context document for [stream 8](8-parser-diagnostics.md),
> trajectory 4. Nothing here is applied yet.

# Stream 8 -- parser messages, proposed wording

The model (Fred, 2026-11-26): name the YAML construct with the spec's nouns -- mapping, sequence, flow collection, block
scalar, entry, key, node, anchor, tag, directive -- state the rule that failed, plain verbs. Pinned phrases in
conformance-suites are ignored; they adapt to us. Every message is in scope, guards and unreached ones included.

The examples are the shortest corpus, `Refusals()` or `messagePins` document reaching each call site, found by tagging
every `NewSyntax` and `ErrInvalidToken` with its caller for one run. A count is the number of corpus documents.

Legend: ✅ keep as it is. ✏️ proposed rewording. 🔍 I do not understand the site well enough yet to name the noun.
🔗 merges into another message, so the vocabulary shrinks. 🛡️ a guard between two layers.

## 1. Broken grammar

> Reviewed 2026-11-26: every ✏️ row accepted, row 6 kept as it is.

| now | site | example | proposed |
|---|---|---|---|
| `tab character cannot use as a sequence delimiter` | `scanner.go:820` (11) | `-\t-` | ✏️ `a tab cannot stand for the indentation a sequence entry needs` -- the twin of the mapping one below |
| `non-map value is specified` | `mapping.go:333` (247) | `a: 1` over `b` | ✏️ `a line at a mapping's column must open an entry: a key and its ':'` |
| `',' or ']' must be specified` | `flow.go:466` (43) | `[a []` | ✏️ `a flow sequence needs ',' or ']' after an entry` |
| `',' or '}' must be specified` | `flow.go:75`, `flow.go:278` (58) | `{a: 1 b: 2}` | ✏️ `a flow mapping needs ',' or '}' after an entry` |
| `unexpected directive value. document not started` | `grouping.go:586`, `:636` (449) | `%YAML 1.1` over `-` | ✏️ `a directive must be followed by a '---' line` |
| `value is not allowed in this context. map key-value is pre-defined` | `mapping.go:395` (211) | `a: b` over ` c` | ✅ kept (Fred: better than `a mapping entry holds one value, and this stands past it`) |
| `not enough length for escaped 8-bit character` | `string.go:350` (19) | `"\x0` | 🔗 ✏️ `\x takes two hexadecimal digits` |
| `not enough length for escaped UTF-16 character` | `string.go:362` (23) | `"\uFEF` | 🔗 ✏️ `\u takes four hexadecimal digits` |
| `not enough length for escaped UTF-32 character` | `string.go:401` (38) | `"\U000000` | 🔗 ✏️ `\U takes eight hexadecimal digits` |
| `not enough length for escaped UTF-16 surrogate pair` | `string.go:376` (1) | `"\uD800\uD"` | 🔗 ✏️ `a high surrogate must be followed by a \u low surrogate` |
| `specified not scalar tag` | `tags.go:22,25`, unreached | -- | ✏️ `a scalar tag stands on a node that is not a scalar` |
| `unexpected token. required string token` | `scalars.go:222` 🛡️ | -- | ✏️ `the content of a block scalar must be a string` |

## 2. Vague

> Reviewed 2026-11-26: every row accepted. The 🔍 rows were settled against perlref and libfyaml first. The mismatched
> closer (`[{]}`, libfyaml's "mismatched flow sequence end") gets a check of its own, in a separate change.

| now | site | example | proposed |
|---|---|---|---|
| `value is not allowed in this context` | `document.go:209` (1150) | `{}\|`, `[a]{}` | ✏️ `a document holds one root node, and this stands past it` |
| `mapping value is not allowed in this context` | `mapping.go:697` (60) | `a: b: c` | ✏️ `a mapping value cannot open a mapping on the line of its key` |
| `unexpected key name` | `mapping.go:612` (72) | a quoted key over two lines | 🔗 ✏️ `an implicit key must stand on one line` |
| `map key definition includes an implicit line break` | `mapping.go:603` (4) | `[a` over `: 1]` | 🔗 ✏️ the same |
| `could not find map value` | `flow.go:268` (61) | `{"":` | 🔗 ✏️ `a flow mapping is not closed by '}'` |
| `could not find flow map content` | `flow.go:192` (186) | `{a`, `{"a" x}`, `{a, b` | ✏️ `a flow mapping entry must be followed by ':', ',' or '}'` |
| `unexpected scalar value` | `scalars.go:104` (13) | `{"o0":: 0}` | 🔗 ✏️ `a flow mapping needs ',' or '}' after an entry` |
| `unexpected scalar value type` | `scalars.go:144` (24) | `&a *b`, `!!bool *TRUE` | ✏️ new `case token.AliasType`: `an alias cannot carry an anchor or a tag` |
| `unexpected scalar value type` | `scalars.go:144` | `[{]}` | ✏️ generic arm: `found %q where a scalar is expected`; the mismatched closer comes later |
| `unexpected map key` | `mapping.go:196`, `:411`, `:474` (4) | `[!<tag:yaml.org,2002:map> }{]` | ✏️ `found %q where a mapping key is expected` |
| `unexpected end content` | `reader.go:302` (1) | `a` over `... x` | ✏️ `a '...' line must hold nothing after the marker` |
| `found an invalid key for this map` | `token_group.go:1025` (5), `scalars.go:64` (1) | `]: 1` | 🔗 ✏️ `found ']' with no '[' to close` (and `'}'`/`'{'`) |
| `found unexpected document separator` | `document.go:22` (4) | `"a` over `---` over `b"` | ✏️ `a quoted scalar cannot hold a '---' or '...' line` |
| `value cannot be placed after document separator` | `reader.go:292` (2) | `--- b: 1` | ✏️ `a block mapping cannot start on the '---' line` |
| `block sequence entries are not allowed in this context` | `mapping.go:229` (13) | `a: - 1` | ✏️ `a block sequence cannot start on the line of its key` |

## 3. Internal names

> Reviewed 2026-11-26: every row accepted. No accepted message holds an apostrophe: `RefusalSignature` reads one as the
> start of a quoted run, so "key's" became "of its key" in sections 1 to 3.

| now | site | example | proposed |
|---|---|---|---|
| `could not find '[' character corresponding to ']'` | `scalars.go:59` (26) | `---` over `]` | 🔗 ✏️ `found ']' with no '[' to close` |
| `could not find '{' character corresponding to '}'` | `scalars.go:62` (1) | `&a [}]` | 🔗 ✏️ `found '}' with no '{' to close` |
| `sequence end token ']' not found` | `flow.go:491` (136) | `[` | ✏️ `a flow sequence is not closed by ']'` |
| `could not find flow mapping end token '}'` | `flow.go:101` (136) | `{` | ✏️ `a flow mapping is not closed by '}'` |
| `could not find end character of double-quoted text` | `string.go:510` (393) | `"` | ✏️ `a double-quoted scalar is not closed by '"'` |
| `could not find end character of single-quoted text` | `string.go:173` (229) | `'` | ✏️ `a single-quoted scalar is not closed by a single quote` |
| `could not find multi-line content` | `multiline.go:339`, unreached | -- | ✏️ `a block scalar header at column 1 has no content below it` |
| `cannot take map-key node` | `mapping.go:491`, unreached | -- | 🔗 ✏️ `this node cannot be a mapping key` |
| `cannot use this node as a map key` | `mapping.go:552`, unreached | -- | 🔗 ✏️ the same |
| `expected map key-value delimiter ':'` | `mapping.go:480`, unreached | -- | ✏️ `a mapping key needs a ':' after it` |
| `could not find value for mapping key` | `mapping.go:535`, unreached | -- | ✏️ `the '?' of an explicit key has no node after it` |
| `invalid header option: %q` | `multiline.go:456` (234) | `\|16` | ✏️ `a block scalar header cannot hold %q` |
| `found invalid tag character %q` | `tag.go`, `directives.go:73` (613) | `![ ]` | ✏️ `a tag cannot hold %q` |

## 4. One idea, several words

> Reviewed 2026-11-26: every row accepted.

| now | site | example | proposed |
|---|---|---|---|
| `anchors cannot be used consecutively` | `anchors.go:398` (11) | `&x !a` over `&y y` | ✏️ `a node takes at most one anchor` -- the twin of the tag one |
| `anchor is not allowed in this context` | `mapping.go:669` (22) | `a:` over `&x` | ✏️ `anchor is not indented past its key` -- the shape of `value is not indented past its key` |
| `tag is not allowed in this context` | `mapping.go:671` (9) | `a:` over `!foo x` | ✏️ `tag is not indented past its key` |
| `anchor is not allowed in this sequence context` | `sequence.go:206` (2) | `-` over `&a [x]` | ✏️ `anchor is not indented past its '-'` |
| `tag is not allowed in this sequence context` | `sequence.go:210` (5) | `-` over `!!null ~` | ✏️ `tag is not indented past its '-'` |
| `sequence entries are not allowed after anchor on the same line` | `properties.go:221` (13) | `&a -` | ✏️ `a block sequence cannot start on the line of its anchor` |
| `sequence entries are not allowed after a tag on the same line` | `properties.go:176` (8) | `!!int -` | ✏️ `a block sequence cannot start on the line of its tag` |
| `explicit keys are not allowed after anchor on the same line` | `properties.go:228` (3) | `&a ? a` | ✏️ `a block mapping cannot start on the line of its anchor` |
| `explicit keys are not allowed after a tag on the same line` | `properties.go:185` (2) | `! ? a` | ✏️ `a block mapping cannot start on the line of its tag` |
| `expected sequence element, but found ','` | `flow.go:455` (1) | `[,` | ✏️ `a flow sequence entry is missing before ','` |
| `expected mapping entry, but found ','` | `flow.go:64` (2) | `{,` | ✏️ `a flow mapping entry is missing before ','` |
| `tab character cannot stand for the indentation a mapping entry needs` | `map.go:38`, `:115` (31) | ` \ta: 1` | ✏️ `a tab cannot stand ...`: add the article |
| `tab character cannot be used for indentation in double-quoted text` | `string.go:257` (1) | `- "a` over `\t` over `"` | ✏️ `a tab cannot stand for the indentation of a line in a double-quoted scalar` |
| `tab character cannot be used for indentation in single-quoted text` | `string.go:135` (1) | the same, quoted `'` | ✏️ the same, `single-quoted` |
| `comment must be separated from the block scalar header by a space` | `multiline.go:439` (5) | `\|3#` | ✏️ `a comment must be separated from a block scalar header by a space` |
| `found a character that is not a hexadecimal digit in escaped 8-bit character` | `string.go:355` (91) | `"\x1"` | 🔗 `\x takes two hexadecimal digits` |
| `... in escaped UTF-16 character` | `string.go:367` (147) | `"\u00zz"` | 🔗 `\u takes four hexadecimal digits` |
| `... in escaped UTF-32 character` | `string.go:406` (145) | `"\U0000006E..."` | 🔗 `\U takes eight hexadecimal digits` |
| `... in the low surrogate` | `string.go:385` (1) | `"\uD800\uDCZZ"` | 🔗 `\u takes four hexadecimal digits` |
| `found unexpected character after high surrogate for UTF-16 surrogate pair` | `string.go:380` (1) | `"\uD800abcdefgh"` | 🔗 `a high surrogate must be followed by a \u low surrogate` |
| `found unexpected low surrogate after high surrogate` | `string.go:388` (1) | `"\uD800ꪪ"` | 🔗 the same |
| `unexpected format YAML directive` | `directives.go:34`, `:114` (8) | `%YAML` | ✏️ `%YAML takes one version number` |
| `unexpected format TAG directive` | `directives.go:61`, `:116` (21) | `%TAG !e!` | ✏️ `%TAG takes a handle and a prefix` |
| `YAML version has already been specified` | `directives.go:44` (1) | two `%YAML` lines | ✏️ `a document takes at most one %YAML directive` |
| `could not find merge key` | `tags.go:82`, `token_group.go:533` (44) | `!!merge` with no `<<` | ✏️ `a !!merge tag must stand on '<<'` |
| `could not find anchor value`, `undefined anchor name` | 🛡️ | -- | 🔗 `an anchor must be followed by a name`, the scanner's own message |
| `could not find alias value`, `undefined alias name` | 🛡️ | -- | 🔗 `an alias must be followed by a name` |
| `could not find directive value`, `undefined directive value` | 🛡️ | -- | 🔗 `a directive must be named right after its '%'` |
| `found an invalid token` | 🛡️ | -- | ✏️ `found text the scanner could not read as a token` |

## 5. Keep

The rest already has the model's shape, and stays: `a node takes at most one tag`, `value is not indented past its key`,
`value is not indented past its '-'`, `a scalar continues on a line that is not indented past the one it started on`,
`a flow collection continues on ...`, `an explicit key names one node, and this stands past it`,
`an anchor must be followed by a name` and its three siblings, `a directive must be named right after its '%'`,
the byte order mark, printable and JSON messages, `found a tab character where an indentation space is expected`,
the block scalar indentation messages, the tag handle and verbatim tag messages, `unknown YAML version %q`,
`found unknown escape character %q`, `found an escaped code point that is not a character`,
`'@' is a reserved character`, `a plain scalar cannot begin with %q`, the two `'-'`/`'#'` refusals,
`merge key requires a ':' and a value to merge`, `a source must be under %d bytes ...`.

## Effects

- 🔗 merges take the vocabulary from about 90 messages to about 70. `TestTheCorpusDrawsEveryComplaint` holds a list of
  signatures (`parserComplaints`) that moves with every rewording; it is ours and follows.
- conformance-suites: 14 `Refusals()` phrases change, among them `tab character cannot use as a sequence delimiter`,
  `found an invalid key for this map`, `not enough length for escaped`, `hexadecimal digit`, `anchors cannot be used
  consecutively`, `anchor is not allowed in this context`, `block sequence entries are not allowed in this context`,
  `cannot be placed after document separator`, `unexpected format TAG directive`, `sequence end token`, `flow mapping end
  token`; and the go-yaml stance's `could not find merge key` departure. `TestEveryRefusalSaysWhy` goes red here until
  they follow.
- go-yaml's own tests: about 220 assertion lines in about 40 test files name a message changed here. No golden file
  under `testdata/` holds one. `value is not allowed in this context` (19 lines) and the `on the same line` pair (21) carry
  most of it.

## Applied, 2026-11-26, merged to master `f07f28c0`

1. `7f458049` refact(parser): reword syntax errors to name the YAML construct -- sections 1 to 4. Deviations from the
   tables: the four `found an invalid key for this map` sites check three things, so they read `found %q where a mapping
   key is expected`, `found a ':' with no mapping key before it`, and `this node cannot be a mapping key`;
   `unexpected scalar value` reads `found %q where a scalar is expected` (its default arm reaches more than flow
   mappings); the header message is `a block scalar header cannot take this option: %q` (the colon keeps one signature).
2. `459e898e` fix(parser): `an alias cannot carry an anchor or a tag`, a new `token.AliasType` case.
3. `ad005898` feat(scanner): `Scanner.flowOpen`; `found ']' where '}' closes a flow mapping` and its twin.
4. `f07f28c0` fix(parser): `]: 1` reads `found ']' with no '[' to close`, pointing at the `]`.

Templates 79 -> 69 (then +3), ceiling 16 -> 9, `parserComplaints` 79 -> 79 signatures (76 after the merges, +1 alias,
+2 closers). The walk digest without messages is the same as master's at every step.

### conformance-suites: `yamlbuild.Refusals()` entries whose `Says` no longer matches

`TestEveryRefusalSaysWhy` is red on these 21 until conformance-suites takes the new wording, and the go-yaml stance's
`merge-key-without-mapping` departure matches `could not find merge key`, now `a !!merge tag must stand on '<<'`.

| entry | `Says` now | message now |
|---|---|---|
| a tab in the indentation of a nested mapping entry | `tab character cannot stand for the indentation a mapping entry needs` | `a tab cannot stand for the indentation a mapping entry needs` |
| a tab in front of a mapping key | the same | the same |
| a tab in front of a mapping key, further in | the same | the same |
| a tab in front of a quoted mapping key | the same | the same |
| a tab after a sequence entry's dash | the same | the same |
| a tab before a nested sequence entry | `tab character cannot use as a sequence delimiter` | `a tab cannot stand for the indentation a sequence entry needs` |
| an anchor alone at an empty entry's own column | `anchor is not allowed in this context` | `anchor is not indented past its key` |
| an anchor standing alone where an entry should be | the same | the same |
| a block sequence entry on a mapping value's own line | `block sequence entries are not allowed in this context` | `a block sequence cannot start on the line of its key` |
| a flow collection's closing bracket used as a mapping key | `found an invalid key for this map` | `found ']' with no '[' to close` |
| a value after a document separator | `cannot be placed after document separator` | `a block mapping cannot start on the '---' line` |
| an eight-bit escape with a digit missing | `is not a hexadecimal digit` | `\x takes two hexadecimal digits` |
| a surrogate pair cut short | `not enough length for escaped` | `a high surrogate must be followed by a \u low surrogate` |
| a low surrogate whose digits are not hexadecimal | `not a hexadecimal digit in the low surrogate` | `\u takes four hexadecimal digits` |
| a high surrogate followed by something that is not a low one | `after high surrogate` | `a high surrogate must be followed by a \u low surrogate` |
| a TAG directive with no prefix | `unexpected format TAG directive` | `the TAG directive takes a handle and a prefix` |
| a flow sequence that is never closed | `sequence end token` | `a flow sequence is not closed by ']'` |
| a flow mapping that is never closed | `flow mapping end token` | `a flow mapping is not closed by '}'` |
| two anchors on one node | `anchors cannot be used consecutively` | `a node takes at most one anchor` |
| two anchors on one node, with a tag between them | the same | the same |
| a flow sequence entry whose key ends a line | `map key definition includes an implicit line break` | `an implicit key must stand on one line` |
