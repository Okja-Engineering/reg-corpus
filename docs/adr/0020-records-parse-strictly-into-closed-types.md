# 0020. Records and inventory parse strictly into closed types; the schema's open points settled

- **Status:** Accepted
- **Date:** 2026-12-05
- **Decided by:**
  - The chief of staff (an agent), 2026-12-05 17:29 CST, ruling on the architect's forks F1 to
    F17 and on the round-1 review of the step 12 design, under the owner's standing deferral to
    the chief of staff's recommendation on plan step 12's calls, given in chat on 2026-12-05 at
    about 17:05 CST. The chief of staff took the architect's recommended option on F1 to F4, F6
    to F15 and F17, and changed F5 and F16 after the review.
  - The architect made the revision's calls R1 to R5 under the chief of staff's ruling on the
    review's findings.
  - The rulings are recorded on this ADR's PR (Links). No call here is the owner's own.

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
  disagreement to plan step 19. But R2a fixes `verify.log`'s six fields, and C6's layout
  rule allows no other file under `registry/`, so the schema had no place for it.
- The plan's stack names `gopkg.in/yaml.v3`, archived on 2025-04-01; the YAML organization
  maintains it as `go.yaml.in/yaml/v3`, with the same API. Step 2 dropped yaml.v3 because
  the gate's scaffolded build had no `go.sum`; the owner's commit `cbd3695` (ADR 0013, F4)
  fixed that, and the owner's answer there expected a YAML dependency at step 12.
- yaml v3's struct decoding reads `1.0` into an `int` and `True` or `yes` into a `bool`,
  and expands aliases; its node parser does not report a duplicate key; its error
  messages can repeat the file's text.

## Options considered
As forks F1 to F17 and revision calls R1 to R5 list them on the PR, recommended option first.
In short: the YAML library and decoder (`go.yaml.in/yaml/v3` with registry's own node
walker; the archived module; struct decoding; a standard-library parser); the registry/C6
boundary (schema in registry, every C6-listed rule representable and left to C6; or the
record-local C6 rules in registry; or no rules in registry); the anchor rule's fields;
required obligation fields; the deadline's shape (a qualitative deadline's `direction`,
`bound` and `inclusive` required, or optional: the review moved the ruling to optional);
`fetched`'s verification; `day_type_cite` in `source_hashes`, and only on calendar
deadlines; ID and prompt-version grammar; enum representation; layout strictness; YAML
renderers now or later; who owns `verify.log`'s line type; null and empty forms; implied
invariants; the sha256 check and PR #17; a spec-sync test (in order, or as sets: the
review moved it to sets); where this record lands; where the blind disagreement lives (a
boolean in `verification`, per-field detail, or a top-level key).

## Decision
1. **(F1, F10)** Records and inventory files are parsed by `go.yaml.in/yaml/v3` into a node
   tree and typed by `internal/registry`'s own walker. It accepts any key order, quoting or
   scalar style, flow or block, and comments, and refuses unknown and duplicate keys,
   anchors, aliases, merge keys, explicit tags, a second document, an empty document,
   integers other than plain `[1-9][0-9]*`, and booleans other than plain `true` or
   `false`.
2. **(F2)** `internal/registry` owns the schema; every rule in C6's per-commit list stays in
   `internal/check` and stays representable in the types, so C6 reports it under its own
   name; a record or inventory file the schema refuses fails a new rule, `C6 schema`,
   built in plan step 13. Two deliberate exceptions are schema problems: a missing
   `verification` or `verification.level`, and a missing `action`, `effect` or
   by_condition `when` key (C6 quotes covers such a field when present without `cite` or
   `text`). No message repeats a value from the file; a YAML library error becomes one
   problem, "not valid YAML", with its line when known.
3. **(F3)** Every record has `id`, `rev`, `kind`, `status`, `title` and `verification`, and
   may have `prompt_version` (its absence is C6 registry-state's) and `superseded_by`. An
   obligation adds `modality`, `duty_holder`, `action`, and optionally `trigger`,
   `deadline`, `contents`, `conditions`, `exceptions` and `release_conditions`; an anchor
   rule adds `effect`, `applies_to`, and optionally `substitution` and `conditions`. A key
   of one kind on the other is refused.
4. **(F4)** `trigger` is optional; `modality`, `duty_holder` and `action` (with its
   `summary`) are required.
5. **(F5, changed in review)** A compound deadline carries its own `cite` and `text`; its
   `parts` are two or more simple deadlines, never compound; `when` is required in each
   `by_condition` part and refused in an `earliest_of` part. A simple deadline needs
   `day_type` and `anchor_event`; unless `day_type` is `qualitative` it also needs
   `amount`, `direction`, `bound` and `inclusive`. On a qualitative deadline each of those
   four is optional, so nothing forces a value the text doesn't state, the principle item
   4 applies to `trigger`.
6. **(F6, F7, R4)** At `fetched`, `verification` holds `level` alone: `by`, `on`, `method`,
   a non-empty `source_hashes` and `disagreed` are refused there. `day_type_cite` appears
   only on a `calendar` deadline, and "every anchor the record cites" (`source_hashes`)
   includes it; R3's coverage counts cited fields only.
7. **(R1)** `verification` gains an optional `disagreed: true | false`, allowed only with
   `method: blind_rederive`: the person's verdict, written by `verify` (plan step 19),
   that their blind re-derivation disagreed with the proposal. Its absence on a
   `blind_rederive` record is C6 registry-state's incomplete verification, and `check
   --complete`'s blind re-derive disagreement rate is the records with `disagreed: true`
   over those logged `blind_rederive`. What counts as a disagreement is step 19's.
8. **(F8)** A record ID matches `^RX-41-[A-Z][A-Z0-9]*(-[A-Z][A-Z0-9]*)*-[0-9]{2,}$`; a
   prompt version is `manual` or `extract-v` and a number from 1. An anchor ID is checked
   for form only (`^[0-9]+-[0-9]+(-[A-Za-z0-9]+)+$`); whether it names an anchor, case
   included, is C6's.
9. **(F13, F14, R3, R5)** `null` and empty values are refused. An empty sequence, or `{}`
   for `source_hashes`, is the same as the key omitted; `{}` for any other object key is
   that object with every key missing; `text: ""` is an absent quote. Also refused: a
   non-empty `superseded_by` on a record that isn't superseded; a record's own ID, or a
   repeat, in `superseded_by` or `applies_to`; an empty `applies_to`; an anchor repeated
   in one `cite`; `release_conditions` unless `modality: prohibition`; a `substitution`
   whose `from` is its `to`. A cite's written order carries no meaning: cites are equal
   as sets.
10. **(F16, changed in review)** The verification levels are ordered as decision 2 lists
    them: `fetched`, `text-verified`, `second-reviewed`. A test holds each Go enum set
    equal, as a set, to the spec's list.
11. **(F9, F11, F12, F15, F17)** Implementation choices recorded for the next steps:
    enums are closed struct types whose zero value means absent (an absent optional one is
    omitted from a record's JSON); `MarshalInventory` and `MarshalRecord` arrive with
    steps 14 and 19; the `verify.log` line type arrives with step 13, in
    `internal/registry`; registry checks sha256 form locally until `internal/meta` exports
    its parser after PR #17; this record lands with step 12.

## Spec changes
Every edit below keeps the lines the spec-sync test reads in the form it parses: the
`kind:`, `status:`, `modality:`, `day_type:`, `direction:`, `bound:`, `level:` and
`method:` lines of the "L1 record" block are not edited; the compound line keeps
`combine: <words>,`; the "Anchor events" list and decision 2's row are not edited.

- `docs/03-spec.md`, decisions table, a new row after row 17 (row 18 is ADR 0018's, on PR
  #17; row 19 is reserved for plan step 10): `| 20 | How strictly are records and inventory
  files read, and what does the "L1 record" block leave open? | …`, decision items 1 to 10
  above in one paragraph, with their credits, then `[ADR
  0020](adr/0020-records-parse-strictly-into-closed-types.md) |`.
- `docs/03-spec.md` header, "Amended": append `; 2026-12-05 by ADR 0020`.
- `docs/03-spec.md` "L1 record" block:
  - ``prompt_version: extract-v1         # or `manual` `` → ``prompt_version: extract-v1         # or `manual`; extract-v<N> (decision 20)``
  - `trigger: { cite: <anchor>, text: "<verbatim>" }` → the same, then `   # optional (decision 20)`
  - `day_type_cite: <anchor>          # required for calendar: 1024-31-day` → `day_type_cite: <anchor>          # required for calendar: 1024-31-day; only on calendar (decision 20)`
  - `#   deadline: { combine: earliest_of | by_condition, parts: [<deadline>, …] }` →
    `#   deadline: { combine: earliest_of | by_condition, parts: [<deadline>, …], cite: <anchor>, text: "<verbatim>" }`,
    then a new line `#   parts: two or more simple deadlines, never compound (decision 20)`
  - `verification:` → `verification:                      # at fetched: level only (decision 20)`
  - `source_hashes: { <anchor>: <node sha256> }   # every anchor the record cites` →
    `source_hashes: { <anchor>: <node sha256> }   # every anchor the record cites, day_type_cite included (decision 20)`
  - a new last line in the block, after `source_hashes`:
    `  disagreed: false                 # blind_rederive only: the re-derivation disagreed with the proposal (decision 20)`
- `docs/03-spec.md`: "**Qualitative deadlines** ("promptly", "reasonable date") use
  `day_type: qualitative` with no amount." → "... with no amount; `direction`, `bound`
  and `inclusive` are optional on them (decision 20)."
- `docs/03-spec.md` "Anchor rules": after the YAML block, a new first bullet: "An anchor
  rule also carries the envelope every record has: `id`, `rev`, `prompt_version`, `kind`,
  `status`, `superseded_by`, `title` and `verification` (decision 20)."
- `docs/03-spec.md` "C6 per-commit failures": a new first bullet, "**Schema:** a record or
  inventory file outside the schema of 'L1 record', 'Anchor rules' and 'Inventory': an
  unknown key, type or enum word, a missing required key, or a form decision 20 refuses."
  And under "Registry state", "with incomplete `verification`" → "with incomplete
  `verification` (for `blind_rederive`, `disagreed` included; decision 20)".
- `docs/04-plan.md` header, "Amended": append `; 2026-12-05 by ADR 0020`.
- `docs/04-plan.md` stack: ``- Dependencies: `gopkg.in/yaml.v3` and
  `golang.org/x/text/unicode/norm` `` → ``- Dependencies: `go.yaml.in/yaml/v3` (the
  maintained continuation of `gopkg.in/yaml.v3`; ADR 0020) and
  `golang.org/x/text/unicode/norm` ``
- `docs/04-plan.md` file map: `internal/verify/                  # interactive verification; verify.log`
  → `internal/verify/                  # interactive verification; writes verify.log (its line type: internal/registry, step 13; ADR 0020)`
- `docs/04-plan.md` step 12: ``12. `internal/registry`: types for the new schema, plus the
  enums, including `verification.level`, `method`, `bound` and `combine`.`` → the same,
  then `` Strict parsing from bytes, closed enums, the cited-field and anchor iterators, a
  record's JSON form and the inventory types; no command, and no change to C6 until step
  13 (ADR 0020).``
- `stages/03-verify/CONTRACT.md` "Outputs": "each with a complete `verification` block
  (`level`, `by`, `on`, `method`, `source_hashes`)." → "... (`level`, `by`, `on`,
  `method`, `source_hashes`, and for a `blind_rederive` record `disagreed`; ADR 0020)."
  And "How `verify` records a disagreement is built in plan step 19;" → "`verify` records
  it in the record's `verification.disagreed` (ADR 0020), built in plan step 19;".
- `docs/adr/README.md` index: `| [0020](0020-records-parse-strictly-into-closed-types.md) |
  Records and inventory parse strictly into closed types; the schema's open points
  settled | Accepted |`
- No other lines. AGENTS.md and stage 02 already point at `internal/registry` for the
  schema.

## Consequences
- Step 16's prompt and six golden records are written against this schema, and the golden
  records are parsed by `registry.ParseRecord` before extraction starts; a shape they need
  and this refuses comes back as an amendment, not a workaround.
- Step 13 builds `C6 schema` and the C6-listed rules on registry's types, replaces
  `check`'s `RX-*` prefix test with `registry.ParseID`, moves `verify.log` reading into a
  registry `LogLine` type, reports the disagreement rate from `verification.disagreed`,
  and records the C6 additions the bytes alone can't decide: a record's `id` equals its
  file stem; a staged record is at `fetched`; an `applies_to` ID names an obligation.
- Step 19's `verify` writes `disagreed` for each blind record; no schema change is needed
  for it.
- `main`'s `go.mod` requires `go.yaml.in/yaml/v3`, so the pre-commit hook's build of main's
  checker needs that module in the cache or the network; a person runs `go mod download`
  once after this merges.
- The schema's messages repeat no value from a file; what `check --staging` prints for a
  blind-sample ID otherwise is steps 13's and 16's to decide.
- Widening the ID or prompt-version grammar, allowing nested parts, `day_type_cite` on
  other day types, or per-field disagreement detail later breaks no existing record;
  narrowing would.

## Requirement IDs
R2, R2a, R3, R8 (`ID@rev`, `--json`), C6; the R2/R3 decision-gate acceptance; decisions 1,
2, 4 and 9.

## Links
- This ADR's PR, https://github.com/Okja-Engineering/reg-corpus/pull/18, with the comment recording the chief of staff's rulings and the options each chose: https://github.com/Okja-Engineering/reg-corpus/pull/18#issuecomment-7448235722.
- The commits: the record (this ADR and the documents), cc1b775; red (goldens and failure tests against stubs), 55b611a; green (the package, and `go.mod`), 8c2920f; the package docs, 3d3e46a; and this ADR's Links, the commit after it.
- Follow-up issue: export `meta.ParseSHA256` after PR #17 merges; filed when this PR merges.
