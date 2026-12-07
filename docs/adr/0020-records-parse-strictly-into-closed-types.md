# 0020. Records and inventory parse strictly into closed types; the schema's open points settled

- **Status:** Accepted
- **Date:** 2026-12-05
- **Amended:** 2026-12-06 by ADR 0021: the name rule's "each a letter or mark" now reads "each a
  visible letter or mark", as the rule has always been built (Round 6 of plan step 13's
  rulings); `verify.log`'s reader and C6's rules are ADR 0021's.
- **Decided by:**
  - No call here is the owner's own. Every choice below is an agent's, under the owner's
    standing deferral of every call to the chief of staff's recommendation (in chat,
    2026-12-05 about 17:05 CST), applied here to plan step 12's calls. Each is marked
    below by who made it:
    - the chief of staff's rulings (agent): on the architect's forks F1 to F17, 2026-12-05
      17:29 CST, taking the recommended option on F1 to F4, F6 to F15 and F17 and changing
      F5 and F16 after the design review; on the design review's findings; on the code
      review's findings, round 1 (2026-12-05), and round 2 (2026-12-05, 20:47 CST); and
      from the design of plan steps 14 and 15, on when `MarshalRecord` arrives;
    - the architect's choices (agent), R1 to R5, made in the design's revision under the
      chief of staff's rulings on the design review;
    - the implementer's choices (agent), made in the build and in the code review's fixes.
  - The rulings are recorded on this ADR's PR (Links).

## Context
Plan step 12 builds `internal/registry`: the Go types for the spec's "L1 record", "Anchor
rules" and "Inventory", with their enums, so that C6 (step 13), `inventory --init` (14),
`show` (15), extraction and `check --staging` (16) and `verify` (19) read one schema. The
spec leaves points open that each of those steps depends on:

- The compound deadline example (`{ combine, parts }`) has no `cite` or `text`, while
  "Definitions" list `deadline` itself as a cited field.
- The anchor-rule example has no `rev`, `prompt_version`, `status`, `title` or
  `verification`, which `verify` and C6 need of every record.
- Whether parts nest, what a staged record's `verification` holds at `fetched`, whether
  `trigger` is required, which fields a qualitative deadline needs, where `day_type_cite`
  may appear and whether it counts among "every anchor the record cites", and the form of
  a record ID and a prompt version are unstated.
- R2 requires `anchor_event` from the fixed list and R2a "the fixed schema", but no rule in
  C6's per-commit list fails a record with an unknown key, type or enum word.
- The decision-gate acceptance for R2/R3 needs `check --corpus --complete` to report "the
  blind re-derive disagreement rate", and stage 03 leaves how `verify` records a
  disagreement to plan step 19, while R2a fixes `verify.log`'s six fields.
- The plan's stack names `gopkg.in/yaml.v3`, archived on 2025-04-01; the YAML organization
  maintains it as `go.yaml.in/yaml/v3`, with the same API. Step 2 dropped yaml.v3 because
  the gate's scaffolded build had no `go.sum`; the owner's commit `cbd3695` (ADR 0013, F4)
  fixed that, and the option the owner chose there, in the chief of staff's words,
  expected yaml.v3 to need the same edit at step 12.
- yaml v3's struct decoding reads `1.0` into an `int` and `True` or `yes` into a `bool`,
  and expands aliases; its node parser does not report a duplicate key; its error
  messages can repeat the file's text; it drops the non-specific tag `!` before a node
  tree shows it, and reads a raw NEL, LS or PS as a line break or folds it into a space.

## Options considered
Each fork and choice with its options, the recommended or taken one first.

**The architect's forks (the chief of staff ruled on each):**
- **F1, the YAML library and decoder.** (A) `go.yaml.in/yaml/v3` into a node tree, typed
  by registry's own walker; (B) the archived `gopkg.in/yaml.v3`, same walker; (C) struct
  decoding with `KnownFields(true)`, which reads `1.0` as an `int`, `yes` as a `bool` and
  expands aliases; (D) the standard library only, a hand-written YAML parser.
- **F2, the registry/C6 boundary.** (A) registry owns the schema, and every rule in the
  spec's C6 list stays in `check`, representable in the types, with schema problems a new
  rule, `C6 schema`; (B) registry refuses every rule decidable from one record, tagged
  with its C6 name; (C) registry only maps types, and every check is `check`'s.
- **F3, what an anchor rule carries.** (A) an obligation's envelope plus `effect`,
  `substitution`, `applies_to` and `conditions`; (B) the example as written, without
  `rev`, `status`, `title` or `verification`; (C) A plus `exceptions`.
- **F4, the required obligation fields.** (A) `modality`, `duty_holder` and `action` with
  its `summary`, `trigger` and `deadline` optional; (B) `trigger` required too.
- **F5, the deadline's shape.** (A) a compound carries its own `cite` and `text`, parts
  are two or more simple terms, `when` exactly on by_condition parts, and every simple
  term needs `direction`, `bound` and `inclusive`; (B) the compound as the example shows
  it, with no quote of its own; (C) A with nested parts; (D) A with `direction`, `bound`
  and `inclusive` optional on a qualitative term, as `amount` is.
- **F6, `verification` at `fetched`.** (A) `level` alone; (B) `source_hashes` allowed
  too; (C) anything, left to C6.
- **F7, `day_type_cite` among the anchors a record cites.** (A) yes for `source_hashes`,
  no for R3's coverage; (B) no.
- **F8, ID and prompt-version grammar.** (A) narrow now
  (`^RX-41-[A-Z][A-Z0-9]*(-[A-Z][A-Z0-9]*)*-[0-9]{2,}$`; `manual` or `extract-vN`);
  (B) any section number; (C) what `check` accepts today, `RX-` and `[A-Z0-9-]`.
- **F9, enums in Go.** (A) a struct of one unexported field; (B) string types with
  constants.
- **F10, layout.** (A) strict on the schema, tolerant of layout; (B) canonical only.
- **F11, YAML renderers.** (A) later, each with its first caller; (B) now.
- **F12, the `verify.log` line type.** (A) in registry with step 13, its first reader;
  (B) in registry now.
- **F13, null and empty values.** (A) refused, an empty `text` or `cite` read as absent;
  (B) null means absent.
- **F14, invariants the spec implies.** (A) refuse each; (B) refuse none.
- **F15, the sha256 check while PR #17 is open.** (A) a registry-local check, and export
  `meta.ParseSHA256` after #17 merges; (B) export it in this PR, conflicting with #17;
  (C) registry's own `Date` and `SHA256` types.
- **F16, a spec-sync test.** (A) each enum equal to the spec's list in order; (B) none.
  The review showed "in order" can't hold for `level`, and the ruling took sets.
- **F17, where this record lands.** (A) in this PR, merging after PR #17 if #17 is ready
  first; (B) with step 13.

**The architect's choices in the revision:**
- **R1, the blind disagreement's home.** (A) `verification.disagreed`, a bool; (B)
  per-field detail; (C) a top-level key. Replaced in the code review (A1 below).
- **R2, the reporting rules.** Two phases, decode then Validate, each reporting all;
  `kind` missing judged against either kind's keys; one problem for a library error.
- **R3, empty forms.** (A) `[]` and `source_hashes: {}` absent, `{}` for an object present
  with every key missing; (B) `{}` absent for objects too.
- **R4, `day_type_cite` placement.** (A) only on a calendar term; (B) anywhere.
- **R5, cite order.** (A) the order written carries no meaning, cites equal as sets; (B)
  registry sorts cites.

**The code review's findings, round 1 (the chief of staff ruled on each):**
- **A1, the blind verdict.** (A) in the append-only `verify.log`, whose line survives
  re-verification, second review and rejection; (B) keep `verification.disagreed`, which
  a later review or a rejected proposal erases.
- **A2, an unknown key in a path.** (A) its name only when it is 1 to 40 lowercase
  letters and underscores, else `<key N>`; (B) its name always, as built.
- **A3, free text.** (A) one rule for every label: at least one visible character;
  (B) per-field checks, as built.
- **A4, the non-specific tag `!`.** (A) state the carve-out and pin it with a test;
  (B) refuse it below the node tree, by scanning the file's bytes.
- **A5, encoding.** (A) UTF-8 with no byte order mark and no raw NEL, LS or PS; (B) any
  encoding the library reads.

**The code review's findings, round 2 (the chief of staff ruled on each):**
- **A person's name.** (A) one form for `verification.by`, `reviewed.by` and
  `verify.log`'s `by`: letters, marks, ASCII digits, `.`, `'` and `-`, one space between
  words, 1 to 80 characters; (B) the label rule, as built, which lets a comma or a
  control through to a comma-separated log line.
- **The spec-sync test's reach.** (A) every object the decoder reads, writing a block's
  prose in flow form where needed; (B) narrow the claim to the six objects it read.
- **The enums' closure.** (A) a distinct underlying type per enum, so Go refuses a
  conversion; (B) keep the shared shape and claim only Validate's membership check.
- **Blank-looking runes.** (A) default-ignorable runes are not visible, and U+2800 is
  ruled one way or the other and tested; (B) the five categories alone, as built.
- **A cite-set key.** (A) an exported key, equal for equal sets, with `SameAs` built on
  it; (B) `SameAs` alone, leaving step 13 to re-derive set equality.

## Decision
### The chief of staff's rulings (agent)
1. **(F1, F10; A4, A5)** Records and inventory files are parsed by `go.yaml.in/yaml/v3`
   into a node tree and typed by `internal/registry`'s own walker. It accepts any key
   order, quoting or scalar style, flow or block, and comments, and refuses unknown and
   duplicate keys, anchors, aliases, merge keys, explicit tags, a second document, an
   empty document, integers other than plain `[1-9][0-9]*`, and booleans other than
   plain `true` or `false`. Every explicit tag is refused but the non-specific `!`, which
   the library drops before the walker sees the node, so the value reads as plain; a
   test pins that, so a library change shows. A file is UTF-8 with no byte order mark,
   so its bytes, and its `verify.log` sha256, have one form, and holds no raw NEL, LS or
   PS, which the library reads as a line break or a space: each is written escaped
   (`\N`, `\L`, `\P`) in a double-quoted string.
2. **(F2; A2)** `internal/registry` owns the schema; every rule in C6's per-commit list
   stays in `internal/check` and stays representable in the types, so C6 reports it under
   its own name; a record or inventory file the schema refuses fails a new rule, `C6
   schema`, built in plan step 13. Two deliberate exceptions are schema problems: a
   missing `verification` or `verification.level`, and a missing `action`, `effect` or
   by_condition `when` key (C6 quotes covers such a field when present without `cite` or
   `text`). No message repeats a value from the file, and no path does: a key the schema
   doesn't have is named only when it is 1 to 40 lowercase letters and underscores, and
   otherwise as `<key N>`, its 1-based place in its mapping, so no quote written as a key
   and no control character reaches a person. A YAML library error becomes one problem,
   "not valid YAML", with its line when known.
3. **(F3)** Every record has `id`, `rev`, `kind`, `status`, `title` and `verification`, and
   may have `prompt_version` (its absence is C6 registry-state's) and `superseded_by`. An
   obligation adds `modality`, `duty_holder`, `action`, and optionally `trigger`,
   `deadline`, `contents`, `conditions`, `exceptions` and `release_conditions`; an anchor
   rule adds `effect`, `applies_to`, and optionally `substitution` and `conditions`. A key
   of one kind on the other is refused.
4. **(F4)** `trigger` is optional; `modality`, `duty_holder` and `action` (with its
   `summary`) are required.
5. **(F5, changed in the design review)** A compound deadline carries its own `cite` and
   `text`; its `parts` are two or more simple deadlines, never compound; `when` is
   required in each `by_condition` part and refused in an `earliest_of` part. A simple
   deadline needs `day_type` and `anchor_event`; unless `day_type` is `qualitative` it
   also needs `amount`, `direction`, `bound` and `inclusive`. On a qualitative deadline
   each of those four is optional, so nothing forces a value the text doesn't state, the
   principle item 4 applies to `trigger`.
6. **(F6, F7)** At `fetched`, `verification` holds `level` alone: `by`, `on`, `method`
   and a non-empty `source_hashes` are refused there. "Every anchor the record cites"
   (`source_hashes`) includes `day_type_cite`; R3's coverage counts cited fields only.
7. **(A1, replacing R1)** A blind re-derivation's verdict lives in the append-only
   `verify.log`, not in the record, so every verdict is as durable as what puts it in the
   rate's denominator: every blind re-derivation, the proposal accepted or rejected,
   appends one line with method `blind_rederive` and a seventh field, `agree` or
   `disagree`; a rejected proposal's line names the staged ID and rev with an empty
   record sha256. The rate is, per ID, the verdict of its first blind line: the IDs whose
   first blind line says `disagree` over the IDs with a blind line. Step 19 writes the
   line, step 13 reads it; the record has no verdict field. A line's `by` is a person's
   name of item 9's form, so no field holds a comma. What happens to a rejected
   proposal's staged file, and whether its ID can be proposed again, is defined by plan
   step 19, whose design is in progress (round 2).
8. **(F8)** A record ID matches `^RX-41-[A-Z][A-Z0-9]*(-[A-Z][A-Z0-9]*)*-[0-9]{2,}$`; a
   prompt version is `manual` or `extract-v` and a number from 1. An anchor ID is checked
   for form only (`^[0-9]+-[0-9]+(-[A-Za-z0-9]+)+$`); whether it names an anchor, case
   included, is C6's.
9. **(F13, F14; A3)** An empty plain scalar, which YAML reads as null, is refused, as are
   `null` and `~`: omit the key instead. Only a quote and a cite read `""` as absent
   (`text: ""`, `cite: ""`, and `cite: []`). A label or name (`title`, `summary`,
   `duty_holder`, `verification.by`, and an inventory entry's `na` and `reviewed.by`)
   that is there holds at least one visible character, a letter, mark, number,
   punctuation or symbol that isn't default-ignorable, so white space, controls, format
   and other default-ignorable characters (U+034F, the variation selectors, the Hangul
   fillers) and U+2800 BRAILLE PATTERN BLANK alone are blank (round 2: U+2800, a symbol
   with no dots, counts as blank, since it shows nothing). A person's name
   (`verification.by`, `reviewed.by` and `verify.log`'s `by` field, one rule for all
   three; round 2) is also 1 to 80 characters, each a visible letter or mark, an ASCII digit,
   `.`, `'` or `-`, with one space between words and none at either end, so it holds no
   comma or control character and `verify.log`'s comma-separated line can carry it.
   Validate holds a record or inventory built in Go to the same rules, and to valid UTF-8
   in every text field. Also refused: a non-empty `superseded_by` on
   a record that isn't superseded; a record's own ID, or a repeat, in `superseded_by` or
   `applies_to`; an empty `applies_to`; an anchor repeated in one `cite`;
   `release_conditions` unless `modality: prohibition`; a `substitution` whose `from` is
   its `to`.
10. **(F16, changed in the design review)** The verification levels are ordered as
    decision 2 lists them: `fetched`, `text-verified`, `second-reviewed`. A test holds
    each Go enum set equal, as a set, to the spec's list, and, since the code review
    (C5), each object's keys equal to the keys the spec's blocks show: since round 2,
    every object the decoder reads (a record's envelope, an obligation's and an anchor
    rule's own keys, `verification`, a simple and a compound deadline, a part, `action`
    and `effect`, a cited field, a `substitution`, an inventory entry and its sign-off).
11. **(F9, F11, F12, F15, F17; the design of plan steps 14 and 15)** For the next steps:
    enums are closed struct types whose zero value means absent (an absent optional one
    is omitted from a record's JSON). Since round 2 Go enforces the closure: each enum's
    one unexported field is named for it, so each underlying type is its own, and no
    enum converts to another or from another package's struct; another package can
    build only the zero value or copy one of the set's, and reflect can't set the field.
    Only package unsafe gets round that, and Validate still checks each enum against its
    set. `MarshalInventory` arrives with step 14 and
    `MarshalRecord` with its first caller (step 15's `show`); the `verify.log` line type
    arrives with step 13, in `internal/registry`; registry reads the sha256 form through
    `meta.ParseSHA256`, exported here now that PR #17 has merged (F15 had planned it as a
    follow-up); this record lands with step 12.
12. **(The code review's other rulings, round 1)** `Validate` refuses a `Deadline` that
    isn't a non-nil `*Term` or `*Compound`, as it refuses such a `Body` (B1), and the
    docs claim only what Go enforces; a missing `action`, `effect` or `verification` is
    reported at its own key (B2); repeats are found in linear time (B3); the package
    exports what steps 13 and 16 need once, a record's simple terms and whether two
    cited fields are the same (B4); `Inventory.Validate` holds an inventory built in Go
    to the schema a file is held to (B5); fixtures use day counts 1024.41 never sets
    (B6).
13. **(The code review's rulings, round 2)** A person's name has one form (item 9); the
    spec-sync test reads every object the decoder reads (item 10); Go enforces the
    enums' closure (item 11); default-ignorable runes and U+2800 are blank (item 9);
    `Cited.CiteKey` is the cite-set key (R5); a rejected proposal's staged file and ID
    are step 19's (item 7). The tests hold what the docs claim: the linear-time test
    compares two sizes, never a clock limit; a test with more than twelve tied problems
    pins the stable sort; a problem at line 1, column 1 prints both; and no fixture
    amount is a day count the stored rule text states.

### The architect's choices (agent)
- **R2, the reporting rules.** Decode collects every problem it finds; only a record that
  decodes cleanly is validated, so a field that failed to decode is never also reported
  missing. Each phase's problems are all reported, sorted by line, column and path. With
  `kind` missing or unknown, the envelope is decoded and any other key is judged only by
  whether either kind has it.
- **R3, the empty forms.** An empty sequence, or `{}` for `source_hashes`, is the key
  omitted; `{}` for any other object key is that object with every key missing, so
  `trigger: {}` stays visible to C6 quotes. A zero-byte or comment-only file is refused;
  an inventory of `{}` is valid and empty.
- **R4, `day_type_cite`** appears only on a `calendar` deadline.
- **R5, cite order.** A cite's written order carries no meaning: registry keeps it and
  refuses repeats, and two cites are equal as sets: `Cited.CiteKey` is the cite as a
  set, the same for two cites exactly when they hold the same anchors, and
  `Cited.SameAs` is the key's equality and the text's (round 2).
- **R1** (`verification.disagreed`) is replaced by item 7.

### The implementer's choices (agent)
- **`Record.MarshalJSON` validates first,** so a record Validate refuses has no JSON form,
  not only one with a zero required enum, as the design said.
- **JSON escapes what YAML would not read back** (`yamlSafe`): NEL, DEL, the C1 controls,
  U+FFFE and U+FFFF, which `encoding/json` writes raw, so a quote holding one still reads
  back as itself.
- **The round trip** holds for every record Validate accepts, but for an empty, non-nil
  list or map, which is written as nil is and reads back nil.
- **`Anchors` includes every term's `day_type_cite`,** not only a calendar term's; on a
  record Validate accepts they are the same.
- **An inventory entry written as null** has its own message, "null; write {} for an
  empty entry", since `inventory --init` writes `{}`.
- **A key is judged by its text,** whatever type YAML gives it: one YAML reads as a number
  or a bool is an unknown key, or a malformed anchor ID; a key that isn't a scalar is
  "not a string key".
- **Required objects are pointers** (`Record.Verification`, `Obligation.Action`,
  `AnchorRule.Effect`), so a missing one differs from `{}`.
- **The names** `Record.Terms`, `Cited.SameAs`, `Cited.CiteKey` and `Inventory.Validate`; the one
  free-text rule (`freeText`) shared by the decoder and Validate; and each object's keys
  read from the fields the decoder reads it by, so no key list is kept twice.
- **`go.mod`** gained `go.yaml.in/yaml/v3` in the green commit, not the red one: the stub
  imported nothing, so `go mod tidy` would have dropped it there.
- **A rule that turns on an enum is judged only by an enum of its set:** with the status
  or modality absent or outside its set, a non-empty `superseded_by` or
  `release_conditions` isn't reported, and likewise what a term needs with its day
  type, `when` with the combine, and a substitution's `to` with its `from`, so only the
  enum's own problem is.
- **Round 2's choices:** U+2800 counts as blank (the ruling left it open); a name that
  is blank is "blank", and one that isn't but breaks the form is "not a name"; the
  typographic apostrophe (U+2019) isn't among the name's characters, as ruled; a
  `CiteKey` quotes each anchor as Go quotes a string, so it is exact for any strings,
  and holds each anchor once, so a repeat is the same set; the enums' non-member rows
  are a test inside the package, since reflect can't set an unexported field; and the
  linear-time test compares n with 4n, under eight times, where the ruling's example
  was 2n under three, since the measured ratios (2.8 to 4.9 linear, 13.5 to 17.6
  pairwise) leave more room at 4n.

## Spec changes
Every edit below keeps the lines the spec-sync test reads in the form it parses: the
`kind:`, `status:`, `modality:`, `day_type:`, `direction:`, `bound:`, `level:` and
`method:` lines of the "L1 record" block are not edited; the compound line keeps
`combine: <words>,`; the "Anchor events" list and decision 2's row are not edited.

- `docs/03-spec.md`, decisions table, a new row after row 18 (ADR 0018's; row 19 is
  reserved for plan step 10): `| 20 | How strictly are records and inventory files read,
  and what does the "L1 record" block leave open? | …`, the decision above in one
  paragraph, with its credits, then `[ADR
  0020](adr/0020-records-parse-strictly-into-closed-types.md) |`.
- `docs/03-spec.md` header, "Amended": `2026-12-05 by ADR 0018` → `2026-12-05 by ADRs
  0018 and 0020`.
- `docs/03-spec.md` R2a, `verify`'s line: ``appends `ID, rev, record sha256, by, on,
  method` to `registry/verify.log` `` → the same, then ``; a blind re-derivation's line
  adds a seventh field, its verdict, `agree` or `disagree`, and is appended whether the
  proposal is accepted or rejected, a rejected one's line naming the staged ID and rev
  with an empty record sha256; `by` is a person's name of the form decision 20 gives,
  which holds no comma (decision 20)``.
- `docs/03-spec.md` "L1 record" block:
  - ``prompt_version: extract-v1         # or `manual` `` → ``prompt_version: extract-v1         # or `manual`; extract-v<N> (decision 20)``
  - `trigger: { cite: <anchor>, text: "<verbatim>" }` → the same, then `   # optional (decision 20)`
  - `  day_type_cite: <anchor>          # required for calendar: 1024-31-day` →
    `  # day_type_cite: <anchor>        # on a calendar deadline only, and required there: 1024-31-day (decision 20)`,
    commented, since the block's deadline is not a calendar one and the block parses
    under this decision (a test holds it)
  - `#   deadline: { combine: earliest_of | by_condition, parts: [<deadline>, …] }` →
    `#   deadline: { combine: earliest_of | by_condition, parts: [<deadline>, …], cite: <anchor>, text: "<verbatim>" }`,
    then a new line `#   parts: two or more simple deadlines, never compound (decision 20)`
  - ``#   each by_condition part adds `when: { cite, text }` `` →
    ``#   each by_condition part adds `when: { cite: <anchor>, text: "<verbatim>" }` ``, a
    flow mapping, so the spec-sync test reads a part's `when` as it reads every other
    object's keys (round 2)
  - `verification:` → `verification:                      # at fetched: level only (decision 20)`
  - `source_hashes: { <anchor>: <node sha256> }   # every anchor the record cites` →
    `source_hashes: { <anchor>: <node sha256> }   # every anchor the record cites, day_type_cite included (decision 20)`
- `docs/03-spec.md`: "**Qualitative deadlines** ("promptly", "reasonable date") use
  `day_type: qualitative` with no amount." → "... with no amount; `direction`, `bound`
  and `inclusive` are optional on them (decision 20)."
- `docs/03-spec.md` "Anchor rules": after the YAML block, a new first bullet: "An anchor
  rule also carries the envelope every record has: `id`, `rev`, `prompt_version`, `kind`,
  `status`, `superseded_by`, `title` and `verification` (decision 20)."
- `docs/03-spec.md` "C6 per-commit failures": a new first bullet, "**Schema:** a record or
  inventory file outside the schema of 'L1 record', 'Anchor rules' and 'Inventory': an
  unknown key, type or enum word, a missing required key, or a form decision 20 refuses."
- `docs/04-plan.md` header, "Amended": `2026-12-05 by ADR 0018` → `2026-12-05 by ADRs
  0018 and 0020`.
- `docs/04-plan.md` stack: ``- Dependencies: `gopkg.in/yaml.v3` and
  `golang.org/x/text/unicode/norm` `` → ``- Dependencies: `go.yaml.in/yaml/v3` (the
  maintained continuation of `gopkg.in/yaml.v3`; ADR 0020) and
  `golang.org/x/text/unicode/norm` ``
- `docs/04-plan.md` file map: `internal/verify/                  # interactive verification; verify.log`
  → `internal/verify/                  # interactive verification; writes verify.log (its line type: internal/registry, step 13; ADR 0020)`
- `docs/04-plan.md` step 12: ``12. `internal/registry`: types for the new schema, plus the
  enums, including `verification.level`, `method`, `bound` and `combine`.`` → the same,
  then `` Strict parsing from bytes, closed enums, the cited-field and simple-term
  iterators and the list of anchors a record cites, a record's JSON form and the
  inventory types; no command, and no change to C6 until step 13 (ADR 0020).``
- `docs/04-plan.md` step 19: "(`method: blind_rederive`), and record the disagreement
  rate." → "(`method: blind_rederive`). `verify` logs each blind re-derivation's verdict,
  `agree` or `disagree`, on its `verify.log` line, the proposal accepted or rejected, and
  `check --complete` reports the disagreement rate from those lines (ADR 0020)."
- `stages/03-verify/CONTRACT.md` "Outputs": after the `verify.log` line's fields, "A blind
  re-derivation's line adds a seventh field, the person's verdict, `agree` or
  `disagree`, and is appended whether the proposal is accepted or rejected; a rejected
  proposal's line names its staged ID and rev, with an empty record sha256 (ADR 0020).
  `by` is the person's name, 1 to 80 characters of letters, marks, ASCII digits, `.`,
  `'` and `-`, with one space between words and none at either end, so no field of the
  line holds a comma; `verification.by` and `reviewed.by` follow the same rule (ADR
  0020)." Then a new bullet: "What happens to a rejected proposal's staged file, and
  whether its ID can be proposed again, is defined by plan step 19, whose design is in
  progress (ADR 0020)." And the rate's paragraph, from "The blind records are those logged with `method:
  blind_rederive`; ... How `verify` records a disagreement is built in plan step 19;
  `check --complete` reports the rate." → "During `verify`, the person compares each
  blind re-derivation with the proposal, and `verify` (plan step 19) logs the verdict on
  that re-derivation's line. `check --complete` reports the rate: per ID, the verdict of
  its first blind line; the IDs whose first blind line says `disagree`, over the IDs
  with a blind line (ADR 0020)."
- `docs/adr/README.md` index: `| [0020](0020-records-parse-strictly-into-closed-types.md) |
  Records and inventory parse strictly into closed types; the schema's open points
  settled | Accepted |`
- No other lines. AGENTS.md and stage 02 already point at `internal/registry` for the
  schema.

## Consequences
- Step 16's prompt and six golden records are written against this schema, and the golden
  records are parsed by `registry.ParseRecord` before extraction starts; a shape they need
  and this refuses comes back as an amendment, not a workaround.
- Step 13 builds `C6 schema` and the C6-listed rules on registry's types (reading each
  cited field through `CitedFields` and each simple term through `Terms`), replaces
  `check`'s `RX-*` prefix test with `registry.ParseID`, moves `verify.log` reading into a
  registry `LogLine` type with the optional seventh field, reports the disagreement rate
  from it, and records the C6 additions the bytes alone can't decide: a record's `id`
  equals its file stem; a staged record is at `fetched`; an `applies_to` ID names an
  obligation.
- When step 13 makes `check` import `internal/registry`, the pre-commit hook's build of
  main's checker needs `go.yaml.in/yaml/v3` in the module cache or the network; a person
  runs `go mod download` once after step 13 merges. Until then the checker's build
  doesn't import it.
- Step 13 groups cited fields by `Cited.CiteKey`, and step 16's duplicate-proposal check
  reads `Cited.SameAs`; step 19's `verify` writes the
  verdict on each blind re-derivation's `verify.log` line, accepted or rejected; no schema
  change is needed for either.
- The schema's messages and paths repeat no value from a file; what `check --staging`
  prints for a blind-sample ID otherwise is steps 13's and 16's to decide.
- Widening the ID or prompt-version grammar, allowing nested parts, `day_type_cite` on
  other day types, or per-field disagreement detail later breaks no existing record;
  narrowing would.

## Requirement IDs
R2, R2a, R3, R8 (`ID@rev`, `--json`), C6; the R2/R3 decision-gate acceptance; decisions 1,
2, 4 and 9. Item 2 carries R2's "fixed schema"; item 7 carries R2a's `verify.log` line and
the R2/R3 acceptance's rate.

## Links
- This ADR's PR, https://github.com/Okja-Engineering/reg-corpus/pull/18, with the comment recording the chief of staff's rulings on the forks and the options each chose: https://github.com/Okja-Engineering/reg-corpus/pull/18#issuecomment-7448235722; the code review's round-1 fixes, each finding with its commit, in https://github.com/Okja-Engineering/reg-corpus/pull/18#issuecomment-7449235110; and round 2's, in a later comment on the same PR.
- The commits, rebased onto main at 1930171: the record (this ADR and the documents), 7847138; red (goldens and failure tests against stubs), 85d6005; green (the package, and `go.mod`), 1ca9f14; the package docs, c7c6dad; this ADR's first Links, 4e158e6; the code review's round 1, a25fa25 (red) to e1f341f, with this ADR's rewrite, e218eda, among them, and its Links, 8a9833c; round 2, 8ed5ab7 (red) to e8a0065, with this ADR's round-2 record, fc90dff, among them; and these Links, the commit after e8a0065.
