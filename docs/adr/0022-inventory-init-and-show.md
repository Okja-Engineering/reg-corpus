# 0022. `inventory --init` writes one empty sign-off sheet per inventoried section; `show` prints a record, its anchors' text and the anchor rules that apply; the blind sample is fixed when stage 03 starts, and `--staging` prints nothing until it is re-derived

- **Status:** Accepted
- **Date:** 2026-12-06
- **Decided by:**
  - The chief of staff (an agent), under the owner's standing deferral of every call to the
    chief of staff's recommendation (in chat, 2026-12-05, about 17:05 CST), applied here to plan
    steps 14 and 15's calls: Round 1 at 18:53 CST, on the architect's forks F1 to F14 and the
    design's review, taking the recommended option on each and ruling M1 (both marshallers
    write U+0085, U+2028 and U+2029 escaped), M2 (one strict definition of a staged proposal
    file), M3 (the blind sample fixed by the first `verify` run, as a line in `verify.log`), M4
    (stages 02 and 03: no proposal's fields to the person until every blind-sample ID is
    re-derived) and L1 to L10; and the cross-rulings from plan steps 16 and 19 at 20:58 and
    21:15 CST (`BlindSample` takes records and leaves out `prompt_version: manual` ones;
    `inventory --init` takes the lock `verify` takes; this PR carries `l0`'s lock exports;
    nothing from a staged file reaches the person before the blind phase ends).
  - The architect made the design's choices under those rulings, and the implementer the
    build's (marked below).
  - The chief of staff's rulings on the PR's gate round 1, 2026-12-06 20:17 CST, under the
    same deferral: the blind-phase rule stated once, in the spec's decision 22, with `check`
    reported by rule, code and count until the blind phase ends; `l0.Replace` refusing what
    `StoreOnce` refuses at the file; a directory sync that fails after a file has landed
    reported as written; the K04 amendment of ADR 0021 kept (Spec changes).
  - The gate rulings are posted on this ADR's PR (Links); the design rulings are given above by
    date and substance. No call here is the owner's own.

## Context
Plan step 14 builds `regcorpus inventory --init` ("list every operative anchor with an empty
entry") and step 15 `regcorpus show` (and `--staging`). The spec and contracts leave open:

- Spec "Granularity" says "one inventory file per section", while Supplement I's 41() comments
  are their own L0 source (ADR 0016); C6 already reads one file per inventoried section, its
  comments with it (ADR 0021, F22). What `--init` does when the file exists is unstated.
- R8 gives `show <ID>[@rev]` "one record with the verbatim text of its anchors, plus every
  anchor rule that applies to it", plain by default and `--json`, but not the plain form, what
  `@rev` does when the registry holds another revision, whether a superseded or withdrawn anchor
  rule "applies", or `--staging` at all (plan step 15 and stage 03 name it).
- Stage 03 draws the blind sample as the ceil(10%) of "the full proposal set" with the lowest
  sha256 of the ID, without saying when; a set that grows after the draw moves the sample. ADR
  0021 gave the sample its `verify.log` line, but not who draws it or when. Stage 02 forbids
  showing any proposal to the person until stage 03 allows it; stage 03 lets an agent run
  `show --staging <ID>` but restricts only blind-sample proposals. Proposals on the same
  paragraph overlap, so a non-blind one can show a person the model's decomposition of a
  paragraph they are still re-deriving.
- ADR 0020, item 11: `MarshalInventory` arrives with step 14, `MarshalRecord` with step 15's
  `show`. Records and inventory files are UTF-8 with no BOM and no raw U+0085, U+2028 or U+2029.
- The R11 guard has blocked the common forms of `regcorpus inventory --init` for agents since
  plan step 1. It is a seatbelt (ADR 0007): an agent write under `registry/` stays possible by
  routes it doesn't parse.

## Options considered
The architect's forks, recommended (and ruled) option first:
- **F1, PR shape.** (A) one PR, one ADR, the step 14 half green alone; (B) two PRs, one ADR;
  (C) two PRs, two ADRs.
- **F2, inventory files.** (A) one per inventoried section, its comments included; (B) one per
  L0 source.
- **F3, an existing file.** (A) create once: the same bytes a no-op, other bytes a refusal;
  (B) always refuse; (C) merge in missing entries.
- **F4, a terminal for `--init`.** (A) none; (B) `verify`'s terminal requirement.
- **F5, entry order.** (A) the section's anchors then its comments', each in document order;
  (B) comments interleaved; (C) sorted.
- **F6, the writer.** (A) `l0.StoreOnce`, made the corpus's create-once writer; (B) its own
  `O_EXCL` write; (C) a second create-once writer.
- **F7, the plain record.** (A) canonical block YAML from the parsed record; (B) the stored
  bytes; (C) indented JSON; (D) a layout of its own.
- **F8, the blind sample and the gate.** (A) fixed once by the first `verify` run and all or
  nothing; (B) recomputed each run, all or nothing; (C) per ID with a "verification started"
  proxy; (D) per ID alone.
- **F9, where `--init` lives.** (A) `internal/verify`; (B) a new package; (C) `internal/ecfr`.
- **F10, `ID@rev` naming another revision.** (A) exit 1, naming only the revision asked for;
  (B) read git history; (C) ignore `@rev`.
- **F11, where `--staging` finds anchor rules.** (A) the staging view: staged files and the
  registry files no staged file shadows; (B) `staging/` only; (C) the registry only.
- **F12, an anchor block.** (A) ID, own text, `sha256`; (B) and `meta.yaml`; (C) and children.
- **F13, the operative-anchor enumerator.** (A) the one shared enumerator; (B) a copy; (C) its
  own.
- **F14, the shared helpers.** (A) `internal/registry`; (B) `internal/verify`; (C) each caller.

## Decision
1. **(F2, F5)** Each inventoried section (source table `role: inventoried`; today 1024.41) has
   one inventory file, `registry/inventory/<section>.yaml` (`registry.InventoryPath`), holding
   the operative anchors of the section and of Supplement I's comments on it. `regcorpus
   inventory --init` writes it with one empty entry (`<anchor>: {}`) per operative anchor, the
   section's in document order, then its comments', as `lookup.Index.Operative` lists them after
   the inventoried section's and its comments' stored sources pass the one stored-source check
   (a cite-only section's source isn't checked).
2. **(F3, F6)** `--init` never overwrites. It renders every file first, then creates `registry/`
   if missing, takes `l0.TryLock` on it (held: exit 1), and stores each file through
   `l0.StoreOnce`, reporting its result: the same bytes already there, exit 0, "unchanged";
   other bytes, or a path conflict, exit 1, the file untouched; else stored once, never
   half-written. If any section's stored sources refuse, nothing is written or created.
   `l0.StoreOnce` is the corpus's one create-once writer; its messages name neither fetch nor
   L0.
3. **(F4, F9)** A person runs `--init`; the R11 guard blocks the common forms of an agent
   running it; the binary requires no terminal, since it writes only empty entries and never
   touches an existing file. `internal/verify` holds it beside `verify`: the only code that
   writes under `registry/`. Both take the same lock, `l0.TryLock` on `registry/`.
4. **(F7, F12; M1)** `regcorpus show [--staging] [--json] <ID>[@rev]` prints the record as
   canonical block YAML (`registry.MarshalRecord`, from the record's JSON form), each anchor it
   cites (`Record.Anchors`: every cited field's cite and every term's `day_type_cite`, sorted)
   with its own text, verbatim, and its `sha256`, then `anchor rules:` and their IDs, or
   `none`, then each such anchor rule, printed the same way. `--json` prints one JSON object
   with `path`, `record`, `anchors` and `anchor_rules`. Everything is resolved before anything
   is printed. `MarshalRecord` and `MarshalInventory` write any string holding U+0085, U+2028 or
   U+2029 double-quoted, escaped.
5. **(F10, F11; L7, L8)** An anchor rule applies when it is `active` and its `applies_to` lists
   the record. Registry mode reads `registry/records/` only. `--staging` reads the record from
   `staging/`, and anchor rules from every staged file and every registry file whose ID has no
   staged file. `ID@rev` prints only the stored revision; another is exit 1, and the message
   names the revision asked for, not the stored one. `registry/`, `registry/records/` and
   `staging/` are read only as real directories, never through a symlink.
6. **(F8; M3)** The blind sample is fixed when stage 03 starts: the first `regcorpus verify` run
   draws it over the proposal set at that moment (every ID with a file in `staging/` or
   `registry/records/`, but records written by hand, `prompt_version: manual`) with
   `registry.BlindSample` (the ceil(10%) IDs with the lowest sha256 of the ID string, ascending
   by it) and appends it to `registry/verify.log` as its one sample line (ADR 0021). `show`, C6
   and every later `verify` run read the sample from that line and never recompute it; a record
   proposed later is never in it.
7. **(F8; M4)** The blind phase runs from the first staged proposal until `verify.log` holds
   the sample line and every ID in it has a `blind_rederive` line, whatever its verdict, as
   the spec's decision 22 (`docs/03-spec.md`, row 22) defines it. What may reach the person
   during it is stated once, in that row, and the stage 02 and 03 contracts and AGENTS.md
   point there; this decision doesn't restate it. `show --staging` enforces it:
   it prints no staged record until the sample line exists and every ID in it has its line,
   and until then exits 1 naming only the sample's counts, having read no staged file.
8. **(F14; M2)** `registry.StagedIDs` (ADR 0021) is the one definition of a staged proposal file
   for C6, `show --staging` and `verify`; `show --staging` refuses a `staging/` it refuses.
9. **Exit codes.** `inventory --init`: 0 written or unchanged; 1 a file with other bytes, a
   stored source that refuses, a path conflict, `registry/` locked; 2 usage, not the corpus
   root, a file it can't read or write, a failed write to stdout. `show`: 0 printed; 1 no such
   record or revision, a record file that refuses, a directory that isn't real, an anchor that
   doesn't resolve or a source that refuses, and with `--staging` the gate, a `verify.log` that
   doesn't parse, or an entry the staged-file rule refuses; 2 usage, not the corpus root, a file
   it can't read, a failed write to stdout.
10. **(F1, F13)** One PR builds both steps; its commits are ordered so the step 14 half is green
    alone.

The architect's choices under these rulings: the plain output's layout; the anchor-rule store's
name ("the staging view"); the gate's two messages; the counted `l0/store.go` rewording; the
test plan. The implementer's, against main as it stands after ADRs 0020 and 0021:
- Operative anchors come from `lookup.Index.Operative` (ADR 0021), which replaces plan step
  10's `Corpus.Operative`; `show` resolves anchors through one `lookup.Index` (`Resolve`), not
  `Corpus.Anchor` per anchor, so a call checks each source once.
- `BlindSample` returns a `registry.Sample` with `SetSize` and `IDs` (its `by` and `on` left for
  `verify`), so `Sample.Format` writes it.
- In registry mode `show` never reads `staging/`: its "no record" message always says a staged
  record is read with `--staging`, so it can't tell whether a staged ID exists (decision 7).
- `l0` exports `Lock`, a non-blocking `TryLock` (`ErrLocked`) and `Replace`, and `StoreOnce`
  and `Replace` sync the directory after the link or rename (the cross-ruling; plan step 19
  rebases onto them).
- From the gate's fix pass (the fixer's calls): `Replace` makes `StoreOnce`'s check of the file
  itself (`regularAt`): a name in another case, a directory or a special file there is refused,
  and so is a symlink, refused rather than replaced, since a corpus file is read and written
  only as a regular file (as `StoreOnce`, `Update` and `show`'s gate hold). A directory sync
  that fails once the file has landed is reported as such: `StoreOnce` returns stored true and
  `Replace` written true, with an error saying the file is written, and `Update`'s `Wrote`
  names the file. Every caller prints its line for a file by one rule, `l0.Said` (the confirm
  round's fix): "wrote" or "stored" whenever the file landed, then the error, "unchanged" only
  when nothing failed. So `inventory --init`, `parse`, `meta set` and `fetch` (raw XML,
  `meta.yaml`, `--date`, and `--verify`'s `meta.yaml` with any govinfo mismatch it reached,
  and its granule) report a file that landed; the cache's error for one says it is written,
  not that the cache can't keep it. The umask reaches the directories a command creates;
  `meta.yaml`'s directory, read first, is reached through a test seam (`update`, `storeOnce`
  in `internal/ecfr`). `show` keeps its record IDs in the order its directories list them, so
  nothing it prints rests on a map's order.

## Spec changes
- `docs/03-spec.md`, decisions table, a new row 22: decision items 1 to 9 above in one
  paragraph, with their credits, then the link; the row is the one statement of the
  blind-phase rule (decision 7), which defines when the blind phase starts and ends, names what
  may reach the person in it, in its own words (a per-unit count, an unplaced code), and how an
  agent reports `check` until it ends.
- `docs/03-spec.md` header, "Amended": "2026-12-06 by ADR 0021" → "2026-12-06 by ADRs 0021 and
  0022".
- `docs/03-spec.md` "Granularity": "one inventory file per section" → "one inventory file per
  inventoried section (`registry/inventory/1024.41.yaml`, its Supplement I comments' anchors
  included; decision 22)".
- `docs/03-spec.md` R2a, the `verify.log` bullet: append "; the first `regcorpus verify` run
  draws the blind sample, leaving out records written by hand, and writes that line, and nothing
  draws it again (decision 22)".
- `docs/03-spec.md` R8, the `show` bullet: "… plus every anchor rule that applies to it." →
  "… plus every active anchor rule that applies to it; `--staging` reads a staged record, and
  prints none until every blind-sample ID has a `blind_rederive` line in `verify.log`
  (decision 22)."
- `docs/03-spec.md` "Anchor rules": "`regcorpus show <ID>` prints every anchor rule whose
  `applies_to` lists the record." → "… every active anchor rule … (decision 22)."
- `docs/03-spec.md` "Inventory": a new line after the YAML block, "`regcorpus inventory
  --init`, run by a person, writes each inventoried section's file with an empty entry (`{}`)
  per operative anchor, and never overwrites one (decision 22)."
- `docs/04-plan.md` header, "Amended": as the spec's. File map: `internal/registry/` appends
  "; the YAML renderers and the blind sample (ADR 0022)"; `internal/verify/` becomes "stage
  03's person-run writers, the only code that writes under registry/: interactive
  verification, verify.log (…), and inventory --init (ADR 0022)". Step 14 appends "One file per
  inventoried section, its comments included; never overwritten (ADR 0022)." Step 15 appends
  "The record as canonical YAML, its anchors' text, the active anchor rules that apply;
  `--staging` prints nothing until the blind sample is re-derived (ADR 0022)." Step 19: "First
  pick 10% of staged records by lowest `sha256(id)`." → "The first `verify` run draws the blind
  sample, the ceil(10%) of the proposal set, but records written by hand, with the lowest
  `sha256(id)`, and writes it to `verify.log` as one line; nothing draws it again (ADR 0022)."
- `stages/02-extract/CONTRACT.md` "Who may run it", the blind-sample bullet: drawn "by the
  first `regcorpus verify` run and written to `verify.log`", hand-written records left out, and
  "report extraction by IDs and counts only; never print, show or summarize a proposal's fields
  to the person until stage 03 allows it" → "report extraction to the person by totals only,
  and until every blind-sample ID has its `blind_rederive` line in `verify.log` show the person
  only what the spec's decision 22 allows (ADR 0022)".
- `stages/03-verify/CONTRACT.md` "Which record is next", the blind-sample bullet: drawn once,
  by the first `regcorpus verify` run, which writes it to `verify.log` as one line; every later
  reader takes it from that line, and a record proposed later, or written by hand, is never in
  it (ADR 0022). "Who may run it": "An agent must not print, open or summarize a blind-sample
  proposal until `verify.log` holds that ID's `blind_rederive` line" → "Until `verify.log`
  holds a `blind_rederive` line for every blind-sample ID, the person is shown only what the
  spec's decision 22 allows" (ADR 0022); and "`regcorpus show --staging <ID>` (plan step
  15)" → "… (plan step 15), which enforces that rule", the bullet ending "reporting `check` as
  decision 22 says until then".
- `AGENTS.md` "Reporting at the end of a stage", item 1, which asks for a check's full output,
  appends "; in the blind phase (spec decision 22), `check`'s output by rule, code and count
  only": a `check` line about a staged file names its ID and field path. It narrows the full
  output for that window and keeps AGENTS.md under 100 lines (R10).
- `docs/adr/README.md`: the index row.
- `docs/adr/0021-c6-runs-one-rule-table.md`: the problem table's K04 text drops "which plan
  step 14 builds", now built, and an "Amended" header line says so; C6's message follows.
  This departs from `docs/adr/README.md`, which leaves an amended sentence as written: ADR
  0021's table is the message source C6's sync test (`internal/check/codes_test.go`) holds the
  code to, so it is amended in place, and its Amended line quotes the sentence as it was.
- No other lines. ADR 0020's item 11 already says `MarshalRecord` arrives with step 15's `show`;
  ADR 0021 already gives the sample line's grammar and the strict `staging/` rule.

## Consequences
- A person runs `regcorpus inventory --init` once, before stage 03's sign-off, and commits
  `registry/inventory/1024.41.yaml`; C6 checks it from then on, and `check --corpus --complete`
  moves from "inventory file missing" (K04) to an unreviewed entry per anchor (K03). A later L0
  version that changes the operative set is handled by hand, guided by `--complete`; `--init`
  won't rewrite a signed file.
- Plan step 19's first `verify` run writes the sample line with `BlindSample` and
  `Sample.Format`; later runs and `show` read it. A record proposed after the draw is verified by
  `proposal_review`.
- `show --staging` is unusable until the blind sample is re-derived; stage 03 verifies those
  first. The rule binds every other way a person could see a proposal through the contracts
  and AGENTS.md only. A known limit: the pre-commit hook and CI print a staged file's
  structural problem in `check`'s line form, its ID and field path, to whoever commits or reads
  the run.
- Fallback 1's rendering of unverified records from `staging/` is `eval/render`'s, an agent step
  whose output goes to eval run directories, not to the person; this decision doesn't block it.
- A temporary file a crash leaves under `registry/inventory/` is not git-ignored: C6's layout
  rule reports it.
- `show` reads the working tree, as `text` does; the embedded snapshot is plan step 25's.

## Requirement IDs
R2a (verify.log, the blind sample), R3, R8 (`show`, `--json`, "never more than asked"), R11, C6;
the R8 acceptance item; decisions 2, 4, 16, 20 and 21.

## Links
- This ADR's PR, #23, and on it the chief of staff's rulings on gate round 1:
  https://github.com/Okja-Engineering/reg-corpus/pull/23#issuecomment-7469674280.
- The PR's commits, in order:
  - the build: `f981dc0` the record; `1abed50` red and `01c04e8` green (step 14); `104dc14`
    red and `6cf6097` green (step 15); `b055450` red and `30e74d5` green (K04's text);
    `e9191c4` step 14's acceptance test;
  - the gate's fix pass: `4332804` (item 2), `fd64677` (item 3) and `4196729` (item 4), tests;
    `ed684e2` red and `dfe833f` green (item 5); `179f3bb` red and `9cd9e5f` green (item 6);
    `0cce38c` and `6f34730` (item 7), tests; `f12cafd` red and `013e1bc` green (item 7, help
    text); `94828ba` (item 4's wording); `58f330a`, the blind-phase rule stated once (item 1)
    and this record (item 8);
  - the confirm round's fixes (five LOWs): `c5251ad` red and `798c0e5` green (LOWs 1 to 3: one
    rule, `l0.Said`, for what a caller prints of a file that landed); `b9eeac5`, plan step
    12's `TestValidateIsLinear` counted rather than timed; and the commit that adds this line,
    the blind phase's start and spec row 22's terms (LOWs 4 and 5).
