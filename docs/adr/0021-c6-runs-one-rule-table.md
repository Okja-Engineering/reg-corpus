# 0021. C6 runs one rule table over one snapshot: per-commit, `--staging` and `--complete`

- **Status:** Accepted
- **Date:** 2026-12-05
- **Decided by:**
  - The chief of staff (an agent), under the owner's standing deferral of every call to the
    chief of staff's recommendation (in chat, 2026-12-05, about 17:05 CST), applied here to plan
    step 13's calls: Round 1 at 18:57 CST, on the architect's forks F1 to F26 and the design's
    review; Round 2 at 19:23 CST and Round 4 at 20:50 CST, on the confirming reviews; Round 3 at
    19:37 CST, on the architect's flags; Round 5 at 21:03 CST, accepting revision 3 for the
    build; Round 6 at 21:15 CST, with later items at 21:27 and 21:33 CST, carrying what plan
    steps 16 and 19 and ADR 0020's confirming review need from this build. Also taken: the
    steps 14–15 thread's Round 1 rulings M2 and M3 (18:53 CST), recorded in that thread's
    rulings file (`teams/step14-15-inventory-show/rulings.md` in the work folder, and in that
    PR's rulings comment when it opens). The chief of staff changed F3 (the middle option), F4
    (the strict `staging/` rule) and F20 (the blind rate over the sample); in Round 2, the form
    of every line about a staged record, the snapshot's listing and the top-level name rule; in
    Round 4, coarse codes for staged records, the problem table's structure, the code prefixes
    and the sample's state. Every other fork stands at the architect's recommended option.
  - The architect made the design's choices under those rulings (Implementation, below); the
    implementer made the build's (marked there).
  - The rulings are recorded on this ADR's PR (Links). No call here is the owner's own.
- **Amended:** 2026-12-06 by ADR 0022. The problem table's K04 text, "inventory file missing; a
  person runs `regcorpus inventory --init`, which plan step 14 builds", describes C6 before plan
  step 14: since then the text ends at "`regcorpus inventory --init`". 2026-12-06 by ADR 0023:
  plan step 16 fills the reserved U and M rows of `C6 extraction` (decision 1), which the sync
  test now holds, and their lines are in the closed form, the manifests' paths with them.

## Context
Plan step 13 splits C6 into per-commit and `--complete`, and (moved here from plan step 16)
builds `check --staging` with its duplicate rule. Until now C6 checked only the registry's
layout and `verify.log` by file hash. The spec lists the rest (schema, quotes, values,
lead-ins, hashes, registry state, references) and leaves points open:

- The hook and CI check a git tree, but every L0 reader reads a directory; and `make check`
  skipped files git ignores, which `show` and `verify` read.
- What per-commit C6 checks of `staging/`, against plan step 13's "incomplete work can still be
  committed"; what `staging/` may hold.
- What "found at its anchors under the join rule" requires; what a word is; how an amount is
  found in a quote.
- "A child of a conditional lead-in" says a direct child, which leaves grandchildren under a
  conditional lead-in uncovered.
- What makes a `verify.log` line "matching", whether a malformed line fails, and (after ADR
  0020's review and the steps 14–15 rulings) how the blind verdict and the blind sample are
  written there.
- Whether ADR 0018's binding of `verified_on` is part of "a section hash for L0".
- How comment headings behave in a cite (ADR 0016 left it to this step).
- Whether an operative anchor with no inventory entry fails `--complete`.
- Two per-commit rules depend on files that don't exist yet: `registry/topics.yaml` (plan
  step 20) and a previous release (after accept).
- What a C6 line may say about a proposal a person may not yet see (ADR 0020's Consequences
  left it to steps 13 and 16). The threat model the rulings are graded against: a staged
  record's values reaching the person before its blind line; a gate that can be sidestepped; C6
  disagreeing with what `show`, `verify` or `BlindSample` read. Deliberate tampering by the
  owner is out of scope.

## Options considered
The architect's forks, each with its options, the ruled or recommended one first.

- **F1, reading a git tree's L0.** (A) copy the tree's `sources` entry into a temporary
  directory, refusing and never merging, and run the existing readers on it; (B) move L0's
  readers onto `fs.FS`; (C) trust `tree.json`.
- **F2, resolving many anchors.** (A) one `lookup.Index` on the loader `Anchor` uses, one
  refusal per source; (B) `Corpus.Anchor` per cited anchor.
- **F3, what per-commit checks of `staging/`.** (A, ruled the middle option) a proposal's
  structure per commit, its content under `--staging`; (B) every rule per commit; (C) nothing.
- **F4, what `staging/` holds.** (A, ruled) only a regular `.gitkeep` and regular files named
  `<ID>.yaml`; (B) read `*.yaml` and ignore the rest.
- **F5, the lead-in rule's reach.** (A) every conditional ancestor; (B) the direct parent.
- **F6, quote matching.** (A) a case-sensitive substring of one run's normalized join; (B) the
  quote overlaps every cited anchor.
- **F7, a word.** (A) `strings.Fields` of the normalized quote; (B) letter runs.
- **F8, an amount in a quote.** (A) read every number and compare values; (B) a substring.
- **F9, a matching `verify.log` line.** (A) ID, rev, sha256, `by`, `on`, `method`; (B) ID and
  sha256.
- **F10, a malformed `verify.log` line.** (A) a `C6 registry-state` line; (B) skip it.
- **F11, ADR 0018's binding.** (A) part of the L0 check; (B) ignored.
- **F12, ID continuity.** (A) with the release work after accept; (B) now.
- **F13, topic rules.** (A) with plan step 20, one `C6 topics` line until then; (B) skip
  silently; (C) define `topics.yaml` now.
- **F14, an anchor with no inventory entry.** (A) fails `C6 reviewed`; (B) passes.
- **F15, whose cites count for coverage.** (A) active registry records'; (B) staging's too.
- **F16, rules on a file the schema refuses.** (A) byte-level rules still run; (B) schema only.
- **F17, a cite into a refused source.** (A) skipped; (B) a line per field.
- **F18, duplicates.** (A) the same `action` cite set and normalized quote, staged pairs only;
  (B) exact bytes.
- **F19, the source table.** (A) `ecfr.CheckMain` passes it; (B) `check` imports `ecfr`; (C)
  a closure in `main.go`.
- **F20, the blind rate's population.** (A, ruled) the sample IDs with a `blind_rederive`
  line; (B) every ID with one.
- **F21, the gate tests.** (A) a person's commit of a drafted patch, the base record a fixture
  under `internal/`; (B) an inline record; (C) a prep commit on main.
- **F22, inventory files.** (A) one per inventoried section, its comments with it; (B) a file
  for the comments too.
- **F23, rule names.** (A) the spec's headings plus `duplicates`, `coverage`, `reviewed`,
  `topics`.
- **F24, `meta.ParseSHA256`.** (A) registry uses the export ADR 0020's PR made.
- **F25, the `verify.log` grammar.** (A) comma-separated trimmed fields, the sample line its
  own; (B) a seventh field on every line.
- **F26, where the sample line's rules live.** (A) in `registry.ParseLog`; (B) in C6 alone.
- **F27, what a line about a staged record may say.** (A, ruled) the closed form with coarse
  staged codes; withdrawn: a value-free property over free-form messages ("contains a value"
  could not be closed), then the closed form with fine codes (the choice of code told an enum
  value).
- **F28, what C6 lists.** (A, ruled) every directory the readers read, as they read it, with
  no git-ignore filter, and the top-level name rule in every mode; (B) the ignore filter.
- **F29, which PR carries shared code and text.** (A, ruled) ADR 0020's PR, then this, then
  the steps 14–15 PR.
- **F30, a rejected proposal's `proposal_review` line.** (A) an empty sha256 allowed; (B) only
  blind lines record a rejection.
- **F31, one writer per log form.** (A) `LogLine.Format` and `Sample.Format`; (B) step 19
  formats its own.
- **F32, C6 on a would-be tree.** (A) `check.Run` with an overlay; (B) a temporary copy.
- **F33, rules for steps 19 and 16.** (A) G16 now, and `C6 extraction`'s codes reserved; (B)
  step 16 adds them later.

## Decision
1. **(F23) One table.** `regcorpus check` reads one snapshot, parses every record, inventory
   file and `verify.log` line through `internal/registry`, checks every L0 source once, and
   runs one ordered table of rules: `C6 schema`, `C6 quotes`, `C6 values`, `C6 lead-ins`,
   `C6 hashes`, `C6 registry-state`, `C6 references`, `C6 duplicates`; with `--complete`,
   `C6 coverage`, `C6 reviewed` and `C6 topics`. Every violation has a code from the table
   below. `--staging` also runs `C6 extraction`, its codes U01 to U05 and M01 to M05, which
   plan step 16 fills in (ADR 0023).
2. **(F3) Modes.** `--corpus` is per-commit: the top-level name rule, L0, every rule on
   `registry/` and the inventory, and a proposal's structure (schema, `staging/` layout and file
   names, `id` equal to the file stem, level `fetched`, no `verify.log` line already naming its
   ID and rev); the hook and CI run it with `--tree`, unchanged. `--staging`, the gate that ends
   stage 02, runs the top-level name rule, the real-directory rule on `registry/` and
   `registry/records/`, L0's check and every rule on staged records: structure plus quotes,
   words, values, lead-ins, references, `prompt_version` and duplicates. `--corpus --complete`
   adds the `--complete` rules and a report. So, as plan step 13 says, incomplete work can still
   be committed: a proposal whose content is still wrong can be, and extraction ends only when
   `--staging` passes. Exit codes stay 0, 1, 2; an L0 refusal is 1.
3. **(N1; Round 4 F5) One listing.** C6 lists every directory the readers read, exactly as they
   read it. On a working tree, the root, `registry/` and `staging/` are listed with
   `os.ReadDir`, with no git-ignore filter, as `show`, `verify` and `BlindSample` list them. So
   `make check` refuses an ignored stray file under `registry/`, `staging/` or `sources/**/raw`
   (Finder's `.DS_Store`, editor swap and backup files, `.fetch-*` leftovers) and an ignored
   top-level name that isn't ASCII, where it used to skip them; the hook and CI see only what is
   committed. The top-level name rule runs in every mode: a top-level name outside ASCII, or one
   that isn't exactly `staging`, `registry` or `sources` but equals one under `strings.EqualFold`
   or Unicode full case folding, fails `C6 registry-state`. Where l0 also refuses (`Sources/` on
   a working tree, or with no `sources/` in a tree), its `C6 hashes` lines print as well.
4. **(N2, N3, N7; Round 4 F1, F2) The closed form, with coarse codes.** Every C6 line about a
   file under `staging/` is exactly `C6 <rule>: staging/<ID>.yaml: <path>: <code>` (for the
   directory itself, `C6 registry-state: staging: <name>: <code>`). `<path>` is built only from
   `registry.KeyNames()` (every decoder field list), `[i]` indices (map entries included),
   `<key N>` and the token `<document>`; a key not in `KeyNames()` is always `<key N>`, its
   place in its mapping. `<code>` is the problem's **staged code**: itself when its condition
   names no enum value, else a coarse code (W01 to W04) whose members span two or more
   enum-value conditions; a coarse code prints at the enclosing object's path, so neither the
   code nor the path tells an enum value. No staged code is defined by a condition on a single
   enum value. Nothing else from the file appears: no value, enum word, quote, label, date,
   count, line or column. This holds per-commit and under `--staging`, for every staged record,
   since the blind sample isn't fixed until stage 03 starts. Registry records, inventory files,
   `verify.log` and L0 keep fine codes and full messages: a schema line is `Problem.String()`,
   with ADR 0020's key naming; a rule line is its fine code's text.
5. **(Round 4 F6, F7) The problem table.** Each message is declared once with its code, in one
   table per package (`internal/registry`, `internal/check`); a problem or violation is built
   only from a table entry. `registry.Problem` gains `Code`, `KeyIn` and `Key` here, after ADR
   0020's PR merged. No code prefix is `R` or `C`, so no code reads as a requirement ID.
6. **(F1, F2, F11, F17; N6) L0.** For a git tree, the tree's `sources` entry is copied to a
   temporary directory and read by the existing readers. The copy refuses and never merges:
   writes are exclusive and confined to the directory, invalid and non-local names are refused,
   and every error creating or writing an entry, an existing path and an illegal byte sequence
   included, is a `C6 hashes` refusal; only failing to create the temporary directory is exit
   2. Every source in the source table is checked once by the one stored-source check
   `regcorpus text` makes, including ADR 0018's binding; each refusal is one `C6 hashes` line,
   per source, and its anchors are skipped by other rules. `internal/lookup` gains one index
   over the loader `Corpus.Anchor` uses, which keeps one result per source.
7. **(F6, F7) Quotes.** A quote is the field's `text` normalized by decision 13; it has at
   least 4 words (`strings.Fields`); it is found when it is a case-sensitive substring of one
   run (ADR 0013's `Runs`) of its cite's anchors, joined and normalized, runs taken per source
   document. A comment heading is never in a cite and breaks a run (ADR 0016's item 2). A quote
   need not touch every cited anchor.
8. **(F8) Values.** Checked per simple term on its own quote. `amount` is present when a number
   read from the quote equals it: maximal digit runs, except one enclosed in parentheses (a
   paragraph label), and maximal phrases of English number words joined by spaces or hyphens,
   any case.
9. **(F5) Lead-ins.** A record citing an anchor cites every anchor ancestor of it that is a
   conditional lead-in, amending the spec's "a child". "Contains" in "Conditional lead-in" is
   whole words, any case.
10. **(F9, F10, F25, F26; N10, N11; Round 4 F9; Round 6) `verify.log`.** `internal/registry`
    reads it (`ParseLog`): verification lines `ID, rev, record sha256, by, on, method`, a
    `blind_rederive` line adding its verdict (`agree`, `disagree` or `not_blind`), a rejected
    proposal's line of either method having an empty sha256 field (ADR 0020 for
    `blind_rederive`; here for `proposal_review`, for plan step 19), and the sample line
    `blind_sample, by, on, N, ID, …`, `N` decimal, at least 1, with no leading zero, fitting an
    `int`; every `by` follows ADR 0020's name rule, which `registry.ValidName` exports so
    `verify` can check a name before it writes. The sample line is the first line whose first
    field is `blind_sample`, and the log's sample state is explicit: none, ok, or malformed.
    Malformed is a problem; no sample is taken; the rules that need one, and the rate, are
    skipped; a later sample line is still a problem; the run fails; and `regcorpus verify` (plan
    step 19) refuses to run until a person repairs the log. With a sample, `ParseLog` also
    refuses a `blind_rederive` line before it or for an ID it doesn't list, a sample whose IDs
    repeat, aren't ascending by sha256 or aren't ceil(N/10) of N, and a sample ID whose first
    verification line isn't its `blind_rederive` line; with none, it refuses any
    `blind_rederive` line. C6 prints each problem as a `C6 registry-state` line. A registry
    record's matching line has its ID, rev and file sha256, and its `by`, `on` and `method`; a
    rejected line never matches. A staged record whose ID and rev a `verify.log` line already
    names, accepted or rejected, fails `C6 registry-state` (G16): a proposal with a line has
    been decided, and a re-proposal is refused in phase 1. `registry.LogLine.Format` and
    `registry.Sample.Format` write exactly the grammar `ParseLog` reads, refusing a value it
    would refuse; `verify` writes only through them.
11. **(Plan step 19) C6 on a would-be tree.** `check.Run(root, corpus, mode, overlay)` runs a
    mode on the working tree with an `Overlay` applied (files that would be written or removed
    under `registry/` or `staging/`, and plan step 16's manifests,
    `stages/02-extract/units.yaml` and `stages/02-extract/extracted.yaml`, which the snapshot
    reads in both modes), writing nothing; `Main` runs the same path with an empty overlay.
    `verify` and `extract --stage` call it before they write, so neither copies a C6 rule.
12. **(F4; N8) `staging/`.** It holds only a `.gitkeep` that is a regular file and regular files
    named `<ID>.yaml` with a lowercase `.yaml`, decided by `registry.StagedIDs` on
    `registry.RecordFileID`, which this PR adds for the steps 14–15 PR to use. `staging` must be
    a real directory, never followed; every other entry inside fails. An entry is named only if
    its name matches `^[A-Za-z0-9._-]{1,80}$`, else by position.
13. **(F15, F14, F22, F20; N4, N9) `--complete`.** For each inventoried section (a section, not
    a slice: a comments slice with the role comes with its section), in
    `registry.InventoryPath` of it: an operative anchor that no cited field of an active
    registry record cites and no entry marks `na` fails `C6 coverage`; one with no entry, or an
    entry without `reviewed`, fails `C6 reviewed`. An inventory file that is there but can't be
    used (the schema refuses it, it isn't a regular file, it can't be read, or a directory on
    its way isn't a real one) is not judged, as a refused section isn't: one K05 line under
    each rule, no line per anchor, and the report's counts not computed; K04 ("missing") is
    for nothing at its path. The report gives the counts and the blind
    re-derive disagreement rate: over the sample IDs whose first `blind_rederive` line says
    `agree` or `disagree`, those whose first one says `disagree`; sample IDs with no blind line
    yet, and those whose first blind line says `not_blind`, are counted apart; with no sample
    line it says stage 03 hasn't started. The report never fails.
14. **(F18, F16) Duplicates and schema failures.** Two staged records with the same `action`
    cite set (ADR 0020's `Cited.CiteKey()`) and the same normalized quote fail `C6 duplicates`
    under `--staging`, a line for each. A file the schema refuses still gets the byte-level
    rules.
15. **C6 additions** beyond the spec's list (with ADR 0020's three): the top-level name rule's
    fold variants (item 3); the real-directory rule on `registry/` and `registry/records/` under
    `--staging` (item 2); an inventory file at no `InventoryPath` of an inventoried section, and
    an inventory entry naming no operative anchor of its section, fail `C6 references`; the
    `staging/` rule of item 12 and G16 of item 10 are `C6 registry-state`.
16. **(F12, F13) Not built here.** "An ID from the previous release missing" arrives with the
    release work after accept (no release exists, and `v0.1.0` has none before it). Topic rules
    arrive with plan step 20; until then `--complete` prints one `C6 topics` line and can't
    pass. The skill rule is plan step 23's, as planned.

## Problem codes
One code per problem, declared with its text in one table per package. A sync test in
`internal/registry` walks its rows (`S`, `E`, `Z`, `P`) against this table both ways, row count
included, and one in `internal/check` the rest; a new code, or a changed text, is an amendment of
this ADR. Registry lines print the text; staged-record lines print the staged code. "Conditioned
on" names the enum and value(s) a problem's condition depends on, or "—". A staged code of "n/a"
never prints about a staged record. The `S` and `E` rows are ADR 0020's messages as it merged,
plus S45 to S47 (split out of "required" here) and S48 (the name rule's message, with "ASCII
digits"). An `E` row prints as "not one of " and that enum's words. S43 and S44 arise only for a
record built in Go. A text prints as written here, never escaped. A text ending "(the error
follows)", "(the reason follows)" or "(the refusal follows, quoted as `regcorpus text` prints it)"
prints with ": " and that detail after it, always quoted as Go's `strconv.Quote` quotes, so where
the table's words end is plain and another command's words ("nothing is printed") read as its; a
path or field holding what `strconv.Quote` would escape prints quoted; `<…>` in a text is filled in.

| Code | Text | Conditioned on | Staged code |
|---|---|---|---|
| S01 | not valid YAML | — | S01 |
| S02 | an empty document | — | S02 |
| S03 | a second document; a file holds one | — | S03 |
| S04 | not UTF-8; write UTF-8 without a byte order mark | — | S04 |
| S05 | a byte order mark; write UTF-8 without one | — | S05 |
| S06 | a raw NEL, LS or PS line break; write it escaped (\N, \L or \P) in a double-quoted string | — | S06 |
| S07 | not a mapping | — | S07 |
| S08 | not a list | — | S08 |
| S09 | not a string | — | S09 |
| S10 | not a string key | — | S10 |
| S11 | unknown key | — | S11 |
| S12 | not a key of an obligation record | kind: obligation | W01 |
| S13 | not a key of an anchor_rule record | kind: anchor_rule | W01 |
| S14 | not a key of a compound deadline | — | S14 |
| S15 | not a key of a part; parts don't nest | — | S15 |
| S16 | an alias; write the value out | — | S16 |
| S17 | an anchor; anchors and aliases are not allowed | — | S17 |
| S18 | a merge key; write the keys out | — | S18 |
| S19 | an explicit tag; tags are not allowed | — | S19 |
| S20 | null; omit it instead | — | S20 |
| S21 | null; write {} for an empty entry | — | n/a |
| S22 | not true or false | — | S22 |
| S23 | not a whole number from 1, written plainly | — | S23 |
| S24 | not a record ID (RX-41-NAME-NN) | — | S24 |
| S25 | not an anchor ID | — | S25 |
| S26 | not an anchor ID or a list of them | — | S26 |
| S27 | not a prompt version (manual or extract-vN) | — | S27 |
| S28 | not a date (YYYY-MM-DD) | — | S28 |
| S29 | not a sha256 (64 lowercase hex digits) | — | S29 |
| S30 | not valid UTF-8 | — | S30 |
| S31 | blank | — | S31 |
| S32 | required | — | S32 |
| S33 | given twice | — | S33 |
| S34 | given twice in this cite | — | S34 |
| S35 | the record's own ID | — | S35 |
| S36 | only on a superseded record | status: not superseded | W01 |
| S37 | only on a prohibition | modality: not prohibition | W01 |
| S38 | the same event as from | — (two values equal; names neither) | S38 |
| S39 | not at level fetched | level: fetched | W04 |
| S40 | only on a calendar deadline | day_type: not calendar | W01 |
| S41 | only in a by_condition part | combine: not by_condition | W01 |
| S42 | two or more parts | — | S42 |
| S43 | a nil deadline (leave Deadline nil for none) | — | S43 |
| S44 | not a simple or compound deadline | — | S44 |
| S45 | required for this kind of record | kind | W01 |
| S46 | required unless the deadline is qualitative | day_type: not qualitative | W01 |
| S47 | required in a by_condition part | combine: by_condition | W01 |
| S48 | not a name: letters, marks, ASCII digits, . ' or -, one space between words, 1 to 80 in all | — | S48 |
| E01 | not one of the `kind` words | — | E01 |
| E02 | not one of the `status` words | — | E02 |
| E03 | not one of the `modality` words | — | E03 |
| E04 | not one of the `day_type` words | — | E04 |
| E05 | not one of the `anchor_event` words | — | E05 |
| E06 | not one of the `direction` words | — | E06 |
| E07 | not one of the `bound` words | — | E07 |
| E08 | not one of the `combine` words | — | E08 |
| E09 | not one of the `verification.level` words | level: no allowed word | W04 |
| E10 | not one of the `method` words | — | E10 |
| Z01 | `staging/` holds only `.gitkeep` and regular files named `<ID>.yaml` | — | Z01 |
| Z02 | `.gitkeep` is not a regular file | — | Z02 |
| P01 | not a verification line (`ID, rev, sha256, by, on, method[, verdict]`; the sha256 empty only on a rejected proposal's line, of either method) | — | n/a |
| P02 | a second `blind_sample` line | — | n/a |
| P03 | a `blind_rederive` line with no `blind_sample` line before it | — | n/a |
| P04 | a `blind_rederive` line for an ID the blind sample doesn't list | — | n/a |
| P05 | the blind sample lists an ID twice | — | n/a |
| P06 | the blind sample's IDs are not ascending by sha256 | — | n/a |
| P07 | the blind sample doesn't list ceil(N/10) IDs | — | n/a |
| P08 | not a `blind_sample` line (`blind_sample, by, on, N, ID, …`, N from 1 with no leading zero); no sample is taken | — | n/a |
| P09 | a blind-sample ID whose first line isn't its `blind_rederive` line | — | n/a |
| Q01 | a cited field with no `cite` | — | Q01 |
| Q02 | a cited field with no `text` | — | Q02 |
| Q03 | a quote under 4 words | — | Q03 |
| Q04 | a quote that isn't valid text | — | Q04 |
| Q05 | a cite naming no anchor | — | Q05 |
| Q06 | a quote not found at its anchors (a quote crosses a join only between anchors consecutive in the document) | — | Q06 |
| V01 | `amount` is not a number read in the term's quote | day_type: not qualitative | W02 |
| V02 | `excluding_weekends_holidays`, but the quote lacks the word "Saturdays" | day_type: excluding_weekends_holidays | W02 |
| V03 | `calendar`, but `day_type_cite` isn't `1024-31-day` | day_type: calendar | W02 |
| V04 | `qualitative`, but it has an `amount` | day_type: qualitative | W02 |
| L01 | cites an anchor under a conditional lead-in the record doesn't cite | — | L01 |
| H01 | no `verification.source_hashes` entry for this anchor | — | n/a |
| H02 | its `source_hashes` entry is not the anchor's sha256 (its text changed since verification) | — | n/a |
| H03 | `source_hashes` holds an entry for an anchor the record doesn't cite | — | n/a |
| H04 | an L0 source refuses (the refusal follows, quoted as `regcorpus text` prints it) | — | n/a |
| H05 | the copy of the tree's `sources/` refuses this entry (the reason follows) | — | n/a |
| G01 | below `text-verified`; `registry/` holds only verified records | — | n/a |
| G02 | missing (incomplete `verification`) | — | n/a |
| G03 | no `prompt_version` | — | G03 |
| G04 | a staged record not at `fetched` | level: text-verified or second-reviewed | W04 |
| G05 | the `verify.log` line for this file disagrees with the record's `rev` or `verification` | — | n/a |
| G06 | no matching verify.log line | — | n/a |
| G07 | no matching verify.log line (registry/verify.log is missing) | — | n/a |
| G08 | sha256 mismatch: file is `<sha256>`; verify.log has `<sha256s>` for `<ID>` | — | n/a |
| G09 | registry/records/ holds only record files, each a regular file named for its record ID and .yaml (e.g. RX-41-A-01.yaml) | — | n/a |
| G10 | not in the registry layout: records/RX-*.yaml, verify.log, topics.yaml, inventory/*.yaml (names are case-sensitive) | — | n/a |
| G11 | top-level name is not ASCII; a checkout could fold it into registry/, staging/ or sources/ | — | n/a |
| G12 | is a `<kind>`; registry/ holds only regular files | — | n/a |
| G13 | top-level name folds to registry, staging or sources but isn't it | — | n/a |
| G14 | `staging` is not a real directory; it is read only as one | — | G14 |
| G15 | cannot read (the error follows) | — | G15 |
| G16 | a staged record whose ID and rev a `verify.log` line already names (decided; a re-proposal is refused in phase 1) | — | G16 |
| G17 | is a `<kind>`; the registry layout needs a `<want>` here | — | n/a |
| X01 | `applies_to` names no record in `registry/` | target kind: none | W03 |
| X02 | `applies_to` names an anchor rule | target kind: anchor_rule | W03 |
| X03 | `superseded_by` names no record in `registry/` | — | X03 |
| X04 | `superseded` with no `superseded_by` | status: superseded | W01 |
| X05 | `id` is not the file's name | — | X05 |
| X06 | names no operative anchor of its section | — | n/a |
| X07 | an inventory file of no inventoried section | — | n/a |
| D01 | the same `action` cite and quote as another staged record | — | D01 |
| K01 | neither cited by an active record nor `na` | — | n/a |
| K02 | no inventory entry | — | n/a |
| K03 | not `reviewed` | — | n/a |
| K04 | inventory file missing; a person runs `regcorpus inventory --init` | — | n/a |
| K05 | not judged while L0 or this inventory file refuses (another line says why) | — | n/a |
| T01 | not checked: `topics.yaml`'s schema and the topic rules arrive in plan step 20 | — | n/a |
| U01 | a `units.yaml` entry that doesn't resolve, isn't a valid unit root, or holds no anchor | — | n/a |
| U02 | an operative anchor of an inventoried section or its comments in no unit's content | — | n/a |
| U03 | an anchor in two units' content | — | n/a |
| U04 | an `xrefs` ID that names no anchor, or one in the unit's own content | — | n/a |
| U05 | `units.yaml` missing or not in the schema | — | n/a |
| M01 | the manifest missing or not in the schema (either line form) | — | n/a |
| M02 | a unit with no manifest line | — | n/a |
| M03 | a manifest line for no unit, or two for one | — | n/a |
| M04 | a staged record whose `prompt_version` isn't `manual`, listed under no manifest line | — | M04 |
| M05 | an ID listed twice in the manifest, under two lines or under one | — | n/a |

**Staged codes** (each names no enum value; its members' conditions span two or more):

| Staged code | Rule printed | Text | Members | Printed at |
|---|---|---|---|---|
| W01 | `C6 schema` | a key this record's kind, status, modality, day type or combine needs is missing, or one it doesn't allow is there | S12, S13, S36, S37, S40, S41, S45, S46, S47, X04 | the enclosing object (the path without its last key and any index after it; `<document>` when empty) |
| W02 | `C6 values` | the day type and the term's text or fields disagree | V01, V02, V03, V04 | the term |
| W03 | `C6 references` | an `applies_to` entry names no obligation record | X01, X02 | the entry |
| W04 | `C6 registry-state` | the level, or a verification field, doesn't fit a staged record | G04, E09, S39 | `verification` |

G06, G08, G10 and G12 keep the bytes they had before this ADR (the gate tests expect them; G08
and G12 fill their placeholders). G12 is for a kind `registry/` never holds (a symlink, a
gitlink, a special file), G17 for a directory where the layout needs a regular file or the
reverse; each is the one code for its condition in every mode, the real-directory rule
included. A `verify.log` problem prints as `line N: ` and its `P` text.
Lines that print an anchor ID (K01 to K03) or a source's refusal (H04) name no record value. Two
tests hold the staged column: every fine code maps to itself with "—" or to a W code whose
members' conditions name at least two different enum values; and records that differ in one
enum value, each making a member's condition true, print the same rule, path and staged code.

The U and M rows, filled by plan step 16 (ADR 0023), are in the sync test; every line about
`units.yaml` or the manifest is in the closed form, since the manifest lists staged IDs and
`unplaced` codes. Of them only M04 (a staged record listed under no manifest line) is about a
staged record: its condition, a `prompt_version` other than `manual`, names no enum value, and
hand-written records are outside the blind sample's population (the steps 16–19 rulings, F7), so
it tells nothing about a sample member.

## Implementation (the architect's choices, recorded for the next steps)
- (F19) `ecfr.CheckMain` passes the source table, `ecfr.Corpus`, so `internal/check` imports
  no network code.
- (F21) The gate tests copy `sources/` from HEAD's committed bytes and read their base record
  from `internal/check/testdata/gate/`; the hook test's change is a person's commit, as
  cbd3695 was; `c6_test.sh`'s is an agent's, which the owner reviews; both move their
  `notes.txt` fixture out of `staging/`.
- (F24) `meta.ParseSHA256`, exported by ADR 0020's PR, is what registry uses.
- The checker keeps the statement `vs := s.Violations()`, which both gate tests sabotage.
- `check.Overlay{Write map[string][]byte; Remove []string}` and `check.Run`: overlay paths are
  slash, local and regular files only; a path under `sources/` is an error (L0 is read from
  disk); listings and bytes are overlaid before parsing, and the real-directory and top-level
  rules still judge the real tree. What is at a path stays what it is, so `Run` reports what a
  run would after the writer's own calls: a write over an entry that isn't a regular file (a
  symlink, directory or special file, a manifest included), or a remove of a directory, is an
  error. `LogLine.Format` and `Sample.Format` return an error for a
  value `ParseLog` would refuse; a round-trip test holds every line `ParseLog` accepts equal
  after formatting and reading back.
- The token `<document>`; `Problem.ClosedPath()` (`KeyIn`, `Key`; S10 and S16 at the parent
  path with `<key N>`); the closed-form tests (a regex over every staged line, and a record
  seeded with a nonce that no line may hold); the code letters and numbering; S45 to S47;
  coarse codes printing at the enclosing object.
- The implementer's: plan step 10's loader had not landed, so `lookup.Index` and the
  per-source load land here, with `Corpus.Anchor` rebuilt on them, its errors and their order
  unchanged; an overlay path outside `registry/`, `staging/` and the two manifests is an error
  too, since nothing would read it; a registry record below `text-verified` gets G01 alone, not
  G02 for the review fields its level can't hold.

## Spec changes
This PR lands after ADR 0020's and before the steps 14–15 PR (Round 2 N5). The work folder's
`teams/shared/spec-text-merged.md` gives every bullet those PRs share at each step; this PR
applies only its own delta, written out here. Items marked **(shared)** are those.

- `docs/03-spec.md` decisions table: row 21, decision items 1 to 16 in one paragraph with their
  credits, then `[ADR 0021](adr/0021-c6-runs-one-rule-table.md)`. Row 20 (ADR 0020's): "each a
  letter or mark" → "each a visible letter or mark" (Round 6, ADR 0020's confirming review).
- Header "Amended" **(shared)**: `…; 2026-12-05 by ADRs 0018 and 0020` → the same, then
  `; 2026-12-06 by ADR 0021`.
- "Definitions", "Conditional lead-in": "whose own text contains" → "whose own text contains,
  as whole words in any case,". "Quote": "every `text` is at least 4 words" → "... at least 4
  words, counted on the normalized text as runs of non-space characters (decision 21)".
- R2a "Gate": "`regcorpus check --staging` runs C6 on staged records, and fails when two staged
  records share the same `action` cite and text." → "`regcorpus check --staging` runs all of C6
  on staged records, and fails when two staged records share the same `action` cite and text.
  Per-commit C6 checks only a staged record's schema, the `staging/` layout, its file name, its
  `id` equal to the file stem and its level (decision 21)."
- R2a, the `verify` bullet **(shared)**: after "(decision 20)", append "; a proposal rejected in
  review is logged too, its `proposal_review` line naming the staged ID and rev with an empty
  record sha256; a blind re-derivation's verdict may also be `not_blind`, which the
  disagreement rate leaves out and counts apart; the blind sample is one line of its own,
  `blind_sample, by, on, N, ID, …`, N the size of the proposal set it was drawn from and the IDs
  ascending by sha256, at most one and before every `blind_rederive` line, and each sample ID's
  first line is its `blind_rederive` line (decision 21)".
- "C6 per-commit failures":
  - Quotes: "a quote under 4 words, or not found at its anchors under the join rule" → "... under
    the join rule: a case-sensitive substring of one run of its anchors, normalized (decision
    21)".
  - Lead-ins: "a record citing a child of a conditional lead-in that doesn't also cite the
    lead-in" → "a record citing an anchor under a conditional lead-in that doesn't also cite
    that lead-in; every conditional ancestor counts, not only a parent (decision 21)".
  - Registry state **(shared)**: a first sub-bullet "a top-level name outside ASCII, or one
    that isn't `registry`, `staging` or `sources` but folds to one of them (decision 21)"; the
    second gains "; a `verify.log` line or blind sample that `ParseLog` refuses (decision 21)";
    a fourth "an entry in `staging/` other than `.gitkeep` and regular files named `<ID>.yaml`,
    a `staging` that isn't a real directory, a staged record not at `fetched`, or a staged
    record whose ID and rev a `verify.log` line already names (decision 21)".
  - References: "an ID from the previous release missing" → "... (built with `regcorpus
    release`, after accept; decision 21)"; "a topic mapping an ID that doesn't exist" → "...
    (plan step 20)"; a new bullet "an inventory file or entry naming no inventoried section or
    no operative anchor of it (decision 21)".
  - A closing paragraph: "Every line about a staged record is `C6 <rule>: staging/<ID>.yaml:
    <path>: <code>`, its path of schema keys, indices and `<key N>`, its code a staged code of
    ADR 0021's table, which names no enum value (decision 21)."
- "C6 `--complete`" row: "an inventory entry without `reviewed`" → "an operative anchor with no
  inventory entry, or an entry without `reviewed`"; append "It reports the counts and the blind
  re-derive disagreement rate (decision 21)."
- `docs/04-plan.md` header "Amended" **(shared)**: as the spec's. File map `internal/registry/`
  **(shared)**: append "; problem codes, the verify.log reader and the staged-file rule (ADR
  0021)". Step 13: "C6, split into per-commit and `--complete`. The pre-commit hook runs
  per-commit only, so incomplete work can still be committed." → "C6, split into per-commit and
  `--complete`, with `check --staging` and its duplicate rule (ADR 0021). The pre-commit hook
  runs per-commit only, so incomplete work can still be committed: per-commit checks a
  proposal's structure, `check --staging` its content." Step 16: drop ", plus `check --staging`
  with dedup". Step 20: "Topic completeness is checked by `--complete`." → "Topic completeness
  is checked by `--complete`; step 20 builds both topic rules (ADR 0021)."
- `stages/02-extract/CONTRACT.md` Outputs, the `staging/` bullet **(shared)**:
  `staging/RX-*.yaml` → `staging/<ID>.yaml`, and the bullet ends "`staging/` holds nothing else
  but `.gitkeep`, a regular file (C6; ADR 0021)." "Check that ends it": "built in plan step 16"
  → "built in plan step 13"; the "Until it exists" bullet removed.
- `stages/03-verify/CONTRACT.md`:
  - "Check that ends it", first bullet: "`make check` runs the branch's own checker on the
    working tree, leaving out files git ignores." → "`make check` runs the branch's own checker
    on the working tree, every file in it, as `show` and `verify` read it (ADR 0021). Delete
    stray files (Finder's .DS_Store, editor swap or backup files) before committing; `make
    check` names the rule."; the "Today that is the registry-state rule ..." sentences replaced
    by decision 1's rule list and decision 2's split, the layout addition kept with the
    top-level name rule, then "the skill's 8-word rule in plan step 23, topic rules in plan step
    20, ID continuity after accept".
  - The `--complete` bullet: "every inventory entry is `reviewed`" → "every operative anchor
    has an inventory entry and it is `reviewed`" (F14).
  - Outputs, the `verify.log` bullet **(shared)**: append "A proposal rejected in review is
    logged the same way, its `proposal_review` line with an empty record sha256, and a blind
    re-derivation's verdict may be `not_blind`, which the rate leaves out. The blind sample is
    one line, `blind_sample, by, on, N, ID, …`: at most one, before every `blind_rederive`
    line, listing each ID a `blind_rederive` line names; each sample ID's first line is its
    `blind_rederive` line (ADR 0021)."
  - The name rule: "each a letter or mark" → "each a visible letter or mark" (Round 6).
  - "Who may run it", the agent's commands **(shared)**: "(plan step 16)" → "(plan step 13)".
- `stages/04-release/CONTRACT.md` step 3: "including ID continuity (every ID in the previous
  release still exists ...)" → the same, then "(built with `regcorpus release`, after accept;
  ADR 0021)".
- `docs/adr/0020-records-parse-strictly-into-closed-types.md`: the name rule's "a letter or
  mark" → "a visible letter or mark", with an "Amended" header line (Round 6).
- `.gitignore`, the comment "`make check` reads the working tree and skips what git ignores
  (C6, R5)" → "`make check` reads the working tree, ignored files included (C6, R5; ADR 0021);
  these patterns keep them out of commits".
- `docs/adr/README.md`: the index row.
- AGENTS.md: no change (its 13-before-02 line already holds).

## Consequences
- Every commit runs per-commit C6 on the top-level names, L0, `registry/` and the structure of
  `staging/`. An eCFR amendment changes node hashes, so the commit that updates L0 also needs
  every affected record re-verified (`C6 hashes`): the spec's design, now enforced per commit.
- `check --staging` is the only place a proposal's content is checked before `verify`; stage
  02 ends with it, and no hook runs it.
- `make check` on a working tree now fails on an ignored stray file under `registry/`,
  `staging/` or `sources/**/raw`, or an ignored top-level name outside ASCII; stage 03 tells the
  person to delete such files. The hook and CI see committed files only.
- A line about a staged record says which rule failed where, by a staged code; a coarse code
  says less than the fine one, and whoever fixes the proposal reads the record to find which
  member fired. Registry records keep the fine code's text.
- A malformed sample line stops `verify` until a person repairs `verify.log`.
- `verify` (plan step 19) and `extract --stage` (plan step 16) ask C6 through `check.Run` before
  they write, and `verify` writes `verify.log` only through `LogLine.Format` and `Sample.Format`,
  so neither copies a rule or the grammar.
- `--complete` exits 1 until plan step 20 builds the topic rules.
- `internal/check` imports `internal/registry`, so main's checker needs `go.yaml.in/yaml/v3`;
  a person runs `go mod download` once after this merges (moved here from ADR 0020; listed in
  the PR body's Summary).
- The gate tests copy `sources/` from HEAD and read their base record from a fixture under
  `internal/`; the hook test's change is a person's commit.
- Step 10's seed tool, step 14's `inventory --init`, step 15's `show` and C6 share one loader
  with one result per source and one operative-anchor enumeration; steps 15 and 19 and C6
  share `StagedIDs` and `ParseLog`; step 19's `verify` writes the `verify.log` forms `ParseLog`
  reads.
- A proposal duplicating an already-verified record isn't flagged (extraction completes before
  verification).

## Requirement IDs
C6, R2, R2a, R3, R5; the R2/R3 and R2a decision-gate acceptance; decisions 2, 13, 15, 16, 18,
20.

## Links
- PR #22 (plan step 13), https://github.com/Okja-Engineering/reg-corpus/pull/22. Its description
  lists the departures from the design and the rulings.
- Commits:
  - the record: a2ef2f2;
  - registry: 09ebd86 (red), 99c8345 (green);
  - anchors: 2b945ff (red), d2606cc (green);
  - lookup: b03120e (red), 1e9eeb2 (green);
  - check: 04a8ea7 (red), then green in 30af4cd, 7d28545, c603950, 960df68 and c7fff40;
  - 87d2f9f (check's doc.go), 5b14ab1 (`c6_test.sh`), 7707b52 (regression tests).
- To be added: the rulings comment.
