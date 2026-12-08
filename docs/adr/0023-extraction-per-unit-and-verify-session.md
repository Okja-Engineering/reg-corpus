# 0023. Extraction runs one unit per call on deterministic inputs, and `verify` is a resumable person-only session that writes only what C6 accepts

- **Status:** Accepted
- **Date:** 2026-12-06
- **Decided by:**
  - No call here is the owner's own. Every choice is an agent's, under the owner's standing
    deferral of every call to the chief of staff's recommendation (in chat, 2026-12-05, about
    17:05 CST), applied to plan steps 16 and 19:
    - the chief of staff's rulings (agent), Round 1 (2026-12-05 20:58 CST), on forks F1 to F23:
      F21, F8 and F7 accepted; F1, F2, F12 to F16 and F20 as recommended; F18 B not now; the
      rest as recommended; with the threat model below;
    - Round 2 (2026-12-05 21:15 CST), on the one design hunt (3 HIGH, 11 MEDIUM, 10 LOW), every
      finding ruled; the four the hunter marked for the owner (H1, H3, M11, L10) ruled under the
      deferral;
    - Round 3 (2026-12-05 21:33 CST), on the design's two flags: the `not_blind` verdict word
      (decision 17) and the ID's number as a known limit;
    - the architect's choices (agent), and the implementer's (agent), listed below.
  - The owner is told, not asked: the calendar against the estimate (L10); the F21 commitment and
    F8's cost, as a stage 03 instruction before extraction starts (Round 1).
  - Threat model (Round 1): in scope, an agent writing under `registry/` or running `verify`; a
    staged proposal's fields reaching the person before a blind-sample record's blind line; a
    crash that corrupts the registry; `verify` writing a record C6 refuses. Out of scope:
    deliberate tampering by the owner (a known limit).
- **Built:** in two PRs. Plan step 16's (decisions 1 to 6 and 16) carries this ADR; the items
  marked "built in plan step 19" are that step's PR's.

## Context
Plan step 16 writes the extraction inputs (`units.yaml`, `prompts/extract-v1.md`, six golden
records) and starts extraction; plan step 19 builds `regcorpus verify`, the only path into
`registry/`. The spec leaves open:

- What exactly a unit is beyond "a paragraph with its whole subtree", how cross-references are
  found, and what a comment unit sees of the paragraph it interprets (R2a Input).
- Which model, how it is invoked, what it writes, and who writes a record's envelope and ID.
- How anyone knows extraction is complete before stage 03 draws the sample "from the full set".
- How a blind re-derivation is presented and captured, what the person sees before the proposal
  opens, and which surfaces may show anything staged before every sample ID has its blind line.
- How `verify` writes safely (atomic, ordered, one writer at a time) and knows C6 will accept it.
- How it refuses `script`, `expect` and `unbuffer`, which each give the child a real terminal.
- The order after the blind sample: ascending ID puts an anchor rule before the records its
  `applies_to` names, which C6 references refuses.
- The owner's time: about 70 proposals and 7 records written by hand from 69 units, 163
  operative anchors to sign off; the decision is due 2026-12-20, fallback 1 on 2026-12-18.

## Options considered
Each fork's options and the reasons for the choice are in the design's forks file (Links).

- **F1 units:** (A) one size rule, operative nodes never split, 500 words; (B) top-level
  paragraphs; (C) every operative anchor; (D) by hand.
- **F2 context:** (A) regulation units see their comments, comment units the paragraph they
  interpret, and propose commentary-only duties; (B) R2a's list as written; (C) a paragraph and
  its comments in one call.
- **F3 envelope:** (A) the writer; (B) the model.
- **F4 repair:** (A) one repair turn; (B) none; (C) until clean.
- **F5 invocation:** (A) Opus 5.5 via `claude -p`, no tools, safe mode, Go for the deterministic
  pieces and a shell driver; (B) Go calling `claude`; (C) inputs assembled by hand; (D) both
  models.
- **F6 completeness:** (A) a manifest and `C6 extraction` in `--staging`; (B) the person
  confirms; (C) nothing.
- **F7 population:** (A) `manual` records excluded; (B) every staged ID.
- **F8 blind screen:** (A) the unit only; (B) the unit and the action's anchor; (C) the ID only.
- **F9 capture:** (A) a full record in `$EDITOR`, a mechanical comparison, the person's verdict,
  "take mine"; (B) notes; (C) a questionnaire.
- **F10 screen:** (A) one per record grouped by anchor, with unquoted spans; (B) one per field;
  (C) A with a forced cursor walk.
- **F11 edit:** (A) the whole record at the field's line; (B) a spliced field.
- **F12 order:** (A) blind by hash, then by unit in document order, manual obligations, anchor
  rules after their targets; (B) ascending ID.
- **F13 rejection:** (A) a line for either method, empty sha256, staged file removed; (B) no line
  in review; (C) keep the file.
- **F14 commit:** (A) record, log, staged removal, recovery by removal; (B) journal and
  roll-forward; (C) log first.
- **F15 C6:** (A) `check.Run` with an overlay; (B) a local subset; (C) write, check, undo.
- **F16 wrappers:** (A) terminal, `CLAUDECODE`, ancestors, fail closed; (B) terminal only; (C) A
  plus interpreters.
- **F17 queue:** (A) `regcorpus pending`; (B) prose only.
- **F18 inventory:** (A) by hand, with `inventory --status`; (B) sign-off inside `verify`;
  (C) no aid.
- **F19 date:** (A) UTC; (B) local.
- **F20 record:** (A) one ADR; (B) two.
- **F21 branch flow:** (A) one integration branch, PR to main after the blind phase; (B) the usual
  PR, ack on evidence; (C) uncommitted `staging/`.
- **F22 goldens:** (A) copied into `staging/` and verified; (B) examples only.
- **F23 UI:** (A) lines through the sink, raw mode for keys; (B) a full-screen TUI.

## Decision
Every fork's A (F8's B), as ruled in Rounds 1 to 3.

### Extraction (plan step 16)
1. **(F1)** `stages/02-extract/units.yaml` lists 69 units in review order. A unit is a node with
   its whole subtree: in 1024.41, an operative node, a leaf, or a subtree of 500 words or fewer,
   else split along its children; in Supplement I, every comment on one paragraph when 500 words
   or fewer (`<paragraph ID>-interp`), else each comment with its sub-items. A unit holds at
   least one anchor: a comment heading with no comment gets no unit and no call. Every operative
   anchor of 1024.41 and its comments is in exactly one unit, and no anchor in two; each unit
   root's ancestors are non-operative. The comments on a paragraph the rule split come straight
   after the last regulation unit of its subtree and that unit's comments. Each unit lists
   `xrefs`, anchor IDs found by a closed set of citation forms, approved by the person. A
   generator drafts the file; a test holds the committed file to the invariants.
2. **(F2)** A unit's call gets R2a's inputs and, for a regulation unit, the comments on its
   paragraphs; for a comment unit, the paragraph it interprets with its whole subtree. A comment
   unit's call proposes only duties its comments state that the paragraph doesn't.
3. **(F5)** One call per unit to Opus 5.5 (`claude-opus-5-5`) through `claude -p`, with no tools,
   `--safe-mode`, no MCP, a fresh temp directory, nothing persisted; the system prompt is the
   prompt file and the user message `regcorpus extract --input <unit>`'s output.
   `stages/02-extract/run.sh` drives it, one unit at a time, on the units
   `regcorpus extract --pending` prints. It prints unit counts, and a records total only once
   every unit has a manifest line (`extract --total`): never a record ID, a per-unit count or
   an `unplaced` code. Its commits carry the fixed message
   `Stage 02: extraction run (extract-v1)`.
4. **(F3, F4)** The model writes record bodies only: no `name` and no envelope key, `kind`
   included. `regcorpus extract --stage <unit>` takes the lock on `staging/`, refuses a record
   holding either (Y01), derives each ID from the action's first cite (`RX-41-<NameFor(anchor)>-
   <NN>`, decision 16; Y02 when that is no anchor of 1024.41 or its comments), refuses an action
   whose name already has a record in `registry/records/` or a `verify.log` line (Y03; no
   re-proposal), and sets `kind: obligation`, `rev: 1`, `status: active`, the prompt version and
   `verification: {level: fetched}`. It renders with `registry.MarshalRecord`, asks C6
   (`--staging`, on the would-be tree with the new files and the would-be manifest) and writes
   nothing on any problem, printing each by the record's place `records[i]`, never a staged path
   or ID; else it stores each file once and the unit's manifest line. One repair call per unit
   gets those lines (exit 1), or the fixed line of a call that failed (exit 4), which `run.sh`
   shows the person when the unit fails twice. A problem no call fixes, the corpus's or the run's state, is a
   stop (exit 3, value-free), and `run.sh` makes no further call. One extraction uses one model
   and one prompt: `--stage` stops a run whose model or prompt hash differs from the manifest's
   earlier lines. Each line records the CLI version, which isn't pinned.
5. **(F6)** `stages/02-extract/extracted.yaml` records per unit the prompt and its hash, one
   input hash per attempt, the model, every model the call's result names (`model_usage`),
   the CLI version, the UTC date, the IDs and `unplaced`
   codes, never a field; or, for a unit that failed twice and was written by hand,
   `hand_written: true`. `check --staging` gains `C6 extraction` (U01–U05, M01–M05; ADR 0021's
   table), its lines in the closed form.
6. **(F22, H3)** Six golden records in `stages/02-extract/golden/`, written by a person from the
   skeleton `regcorpus extract --template` prints, `prompt_version: manual`, at `fetched`,
   tested for the six shapes and C6's staged content rules, and copied into `staging/` before
   extraction starts. Every hand-written anchor rule names only golden obligations until its turn
   in `verify`, after the blind phase; plan step 17's (c)(2)(iv) rule is written after the blind
   phase ends; a test on the committed staging set holds it.

### Verification (built in plan step 19)
7. **(F16)** `verify` refuses (exit 2, nothing written or created) without a terminal, with
   `CLAUDECODE` set, or with an ancestor whose executable's base name is `script`, `expect`,
   `unbuffer`, `tclsh*` or `claude`, or whose argv holds `claude-code`; the process table is read
   with comm as the rest of the line after the second field; failing to read it refuses. A
   seatbelt beside the R11 guard.
8. **(F14)** `verify` refuses a checkout where the local `origin/main` isn't an ancestor of HEAD,
   printing the remedy; it holds `l0.TryLock("registry")` for the session, as `inventory --init`
   does; a first run answered `n` leaves nothing created.
9. **(F7, F8, F9)** The first run passes the full stage 02 gate once (its lines as codes, no
   staged path), draws the sample over staged records not written by hand, and writes the sample
   line. Each sample ID, in hash order: the person sees the unit, its context and the action's
   anchor IDs, writes a record in `$EDITOR` from a skeleton holding only those anchors' texts,
   sees a field-by-field comparison, gives the verdict (agree when the proposal records what
   theirs records, field for field, a quote's span aside), and accepts, edits, takes their own
   (`manual`) or rejects: one line with the verdict. The blind state lives in `.verify/`, which
   is git-ignored and not a cache; while a sample ID lacks its blind line and that state is
   missing, `verify` refuses, and the only way on is to log the affected records as not blind
   (Y06; decision 17). Until every sample ID has its blind line, `pending` lists only the
   sample's items. Its text changes (M7) to stage 03's contract, plan step 19 and R2a's `verify`
   bullets are made by plan step 19's PR; the stage 02 blind-sample bullet and the F21 line
   (Spec changes) are made now, before extraction starts.
10. **(F10, F11, F12, F23)** Then, once every sample ID has its line: by unit in `units.yaml`'s
    order, records by ID; then hand-written obligations; then anchor rules after their
    `applies_to` (one naming a rejected obligation is on the list with Y05, blocking nothing).
    One screen per record, each cited anchor's verbatim text with the fields that quote it and
    the spans no field quotes; single keys; the editor at the field's line; lines through the
    sink, no ANSI. Later runs check registry-mode C6, the staged file under review and the lock,
    not the whole staged set.
11. **(F13)** A rejection writes `ID, rev, , by, on, <method>[, verdict]` and removes the staged
    file (ADR 0021's P01 accepts the empty sha256 on `proposal_review`).
12. **(F15, F14; H2)** Each commit is pre-checked with `check.Run` on the would-be tree; any
    violation at the record or `verify.log` writes nothing. Then the record (`StoreOnce`, never
    an overwrite, synced with its directory), then the whole log replaced atomically, then the
    staged file removed. At start, temp files are removed, and a record with no line and no
    committed version at HEAD, or a staged file with a line, is listed and removed on the
    person's yes; a record with a matching line, or one HEAD holds, is never removed. `on` is
    the UTC date (F19).
13. **(F17)** `regcorpus pending [--json]` prints the queue `verify` walks.
14. **(F18)** The inventory is signed off by hand; `regcorpus inventory --status` lists each
    unsigned operative anchor with the records citing it.
15. **C6** (built in plan step 13): G16, a staged record whose ID and rev a `verify.log` line
    names.

### Both
16. **The record ID's name (H1; the architect's mapping):** `NameFor` takes the anchor ID's
    segments after `1024-41-`, upper-cases each, and joins them with `-`, gluing a segment that
    starts with a digit to the one before (`1024-41-c-2-v-A-1` → `C2-V-A1`;
    `1024-41-b-1-interp-1-i` → `B1-INTERP1-I`). All 182 anchors of 1024.41 and its comments, the
    163 operative ones included, map to distinct names the ID rule accepts (`TestNameFor`).
    `extract --template` uses it, so hand-written records follow the one ID rule; it numbers
    them from 51, and `--stage` numbers proposals below 51 (the implementer's choices).
17. **The not-blind line (M2; Round 3, Flag 1; built in plan step 19):** a sample record whose
    blind state was lost is logged `ID, rev, <sha256 or empty>, by, on, blind_rederive,
    not_blind`; `ParseLog` accepts the word, and `--complete`'s rate counts it outside both its
    numerator and its denominator.

### The writers' refusal codes
Closed and value-free, in no C6 table (Y is a prefix no table uses):

| Code | Who | Refuses when |
|---|---|---|
| Y01 | `extract --stage` | a record of the model's output holds `name` or an envelope key (`kind` included) |
| Y02 | `extract --stage` | its action's first cite is not an anchor of 1024.41 or its comments |
| Y03 | `extract --stage` | its action's name already has a record in `registry/records/` or a `verify.log` line |
| Y07 | `extract --stage` | an `unplaced` anchor that is not of the unit's content, is listed twice, or is cited by a record |
| Y08 | `extract --stage` | an anchor of the unit's content that no record cites and `unplaced` doesn't list |
| Y09 | `extract --stage` | a record that would be its action's name's 51st proposal (`--stage` numbers 01 to 50) |
| Y04 | `verify` (plan step 19) | a sample ID has neither a staged file nor a line; remedy: restore the file from HEAD |
| Y05 | `verify`, `pending` (plan step 19) | a staged anchor rule's `applies_to` names a rejected obligation: on the to-do list; blocks nothing |
| Y06 | `verify` (plan step 19) | the log has a sample line, a sample ID lacks its blind line, and the blind state is missing |

### The architect's choices (agent)
- `extract --input`'s message parts and headings; the manifest's keys; `unplaced`'s four codes.
- `NameFor` (decision 16); the place of a split paragraph's comments (decision 1); `.verify/`
  for the blind state, drafts, `seen` marks and timing; `records[i]` in the repair turn.
- `by` defaults to the sample line's, else `git config user.name` checked with the exported
  name rule, confirmed once a run (plan step 19).
- `l0.Lock`, `l0.TryLock` and `l0.Replace` exported (plan step 15 did it); `extract --stage`
  locks `staging/`.
- `verify <ID>` kept, refused when the order doesn't allow that record now (plan step 19).

### The implementer's choices (agent), plan step 16
- `units.yaml` and the manifest are read by a package of their own, `internal/units`, which
  `internal/check` (`C6 extraction`) and `internal/extract` both import; in `internal/extract`
  it would make an import cycle, since `extract --stage` calls `check.Run`.
- U03 is any anchor in two units' content, not only an operative one, so C6 and `TestUnits`
  hold one "no overlap". U02 and U03 name the anchor ID, M02 the unit ID; U05 and M01 give one
  closed line per problem; M04 is for a set `prompt_version` other than `manual` (an empty one is
  G03's).
- `TestUnits`' failure cases are `internal/units` tests on the committed L0 with fixture entry
  lists, not fixture trees with invented text.
- The generator's `xrefs` leave out anchors the message already gives (the unit's content, its
  ancestors, the comments on it, the paragraph it interprets).
- Step 10's CLI version lock is not on main, and the CLI updates itself, so the CLI is not
  pinned: each manifest line records `claude --version`, and `run.sh` sets
  `DISABLE_AUTOUPDATER=1` for the call. `--stage` pins the model and the prompt's sha256 to the
  manifest's earlier lines (decision 4). (Revised at the gate: the first build pinned the CLI
  too, which stopped a run at the CLI's first update.)
- `TestGoldens` skips while `golden/` holds no entry but `.gitkeep` (the person's commit); the
  six-shape claim is a test helper, and `--input` refuses with no golden.
- `--input` fences each golden in a yaml code block, so its comments don't read as the message's
  headings, and leaves out a context part with no anchor. Goldens are held to C6's schema,
  quotes, values, lead-ins and references rules.
- `output.schema.json` lists a record's body keys and closes the object, so the CLI holds the
  model to them; Y01 stays the writer's check.
- New exports: `lookup.Index.Trees` (copies, the caller's own), `registry.Text`,
  `registry.EnvelopeKeys`, `check.Text`.
- `run.sh` keeps the CLI's stderr in the call's temporary directory, so nothing it prints
  reaches the person (H1).

At the gate (round 1):
- **Two exits for two kinds of refusal.** `extract` exits 1 for a refusal of the model's output,
  which the repair call can fix, and 3 for a stop: the corpus's or the run's state, which no
  call fixes. `run.sh` stops on 3 with `--stage`'s reason and makes no further call. The stops
  are:
  - a pin (model, prompt sha256), the manifest (M01, M03), no prompt, a unit not in
    `units.yaml`, or `units.yaml` failing its invariants;
  - a stored source that refuses, or an `l0.Conflict`;
  - a golden record that fails its checks, or isn't in `staging/` byte for byte;
  - any C6 problem in `staging/` before the call, and one after it that no record of the output
    accounts for.
  A stop prints C6's rule and code with "a staged file", never a staged path, ID or value.
- **Only a success counts.** `--stage` reads the result only when its `subtype` is `success`,
  `is_error` is false, and `modelUsage` names the `--model` (other models may sit beside it).
  Anything else is the call's failure (exit 1; exit 4 since the confirm, below).
- **Every content anchor is accounted for.** Every anchor of the unit's content is cited by a
  record or listed once in `unplaced`, and `unplaced` holds only those anchors (Y07, Y08).
- **The person's records are numbered from 51.** `--template` numbers a person's record from
  51, past any number of 51 or more that its name has in `staging/`, `registry/records/` or
  `verify.log`. So its output doesn't depend on how many proposals are staged, and it never
  reuses a decided ID. `--stage` numbers below 51, past every staged and manifest-listed ID of
  the name, and refuses a 51st (a stop until the confirm; Y09 since). C6's ID rule accepts
  both ranges.
- **`extract --pending` and `extract --total`.** `run.sh` takes its units from `--pending`
  (checked again before every call), not from parsing YAML in the shell. It prints the records
  total from `--total`, which prints nothing until every unit has a line.
- **The call is bounded.** Each call runs in its own process group, killed after
  `CALL_TIMEOUT` seconds (default 1800) or when `run.sh` is stopped. The environment is a
  whitelist: `PATH`, `HOME`, `USER`, `LOGNAME`, `TMPDIR`, `LANG`, `ANTHROPIC_API_KEY` and
  `DISABLE_AUTOUPDATER=1`.
- **A CLI that fails is not a model that failed.** A non-zero exit with no result stops the run
  (exit 2) and makes no repair call.
- **M05 within one line.** M05 covers an ID listed twice under one line, as well as under two.

At the confirm (gate round 1's, 2026-12-07):
- **A call that failed has its own exit, 4.** A result that isn't JSON of type `result`, isn't a
  success, has no `modelUsage` key `--model`, or has no structured output gets one fixed line:
  it names `is_error` and the subtype, one the CLI documents or "another", and nothing of the
  output. `run.sh` makes the one repair call on it, as on exit 1, and when a unit fails twice
  prints why: that line, or only that the output was refused. The problems of exit 1 count a
  unit's records, so they are never shown.
- **A 51st proposal is the output's refusal (Y09, exit 1), not a stop.** The count is the
  call's, so the person never sees it; as with Y03, the state it meets existed before the call.
- **A stop names the manifest, as a staged file, by code alone, each line once.** A field such
  as `ids[5]`, or how many lines repeat, would count a unit's records (decision 22).
- **`model_usage`.** `--stage` needs `--model` among the result's `modelUsage` keys, not alone:
  the CLI may use a small model beside it (for a title, say). Each model line records every key,
  in order, so an audit sees them.
- **TERM, then KILL.** A call's process group gets TERM on its timeout or when `run.sh` is
  stopped, and KILL if any of it is left 5 seconds later.
- **A prompt change is a code change.** The prompt's version and path are constants of
  `--stage` and `run.sh`; `extract-v2.md` comes with a PR that changes both (README).
- **The manifest is written whole, by `Line.Marshal`.** `--stage` writes the header, each
  earlier line and the unit's new one, rather than appending to the file's bytes, so any form
  the reader accepts (`[]`, a flow sequence) takes the new line. A comment a person added to
  the file isn't kept.
- **`event_not_listed` is for an anchor no record cites.** The draft prompt asked for it on an
  anchor a record also cited, which `unplaced` (Y07) refuses; it now leaves the deadline out
  and lists the anchor only if no record cites it.

## Spec changes
- `docs/03-spec.md`: header "Amended" gains ADR 0023; the decisions table gains row 23.
- R2a **Input**: "A unit is a paragraph with its whole subtree, e.g. (c)(3)(i) with (A)–(F)." →
  decision 1's unit rule; after "the golden records." the context of decision 2.
- R2a **Output**: "proposed records in the fixed schema" → "proposed obligations in the fixed
  schema, whose ID and envelope `regcorpus extract --stage` writes, never the model; anchor rules
  are written by a person (decision 23)".
- R2a **Gate**, `check --staging`: gains "and when extraction is incomplete: a unit of
  `units.yaml` with no line in `stages/02-extract/extracted.yaml`, or a proposal no line lists
  (decision 23)". Its `verify` bullets change in plan step 19's PR.
- R2a **Contract**: gains "The model's input for a unit is `regcorpus extract --input <unit>`'s
  output, and the manifest records each attempt's sha256 (decision 23)."
- `docs/04-plan.md`: step 16 names what it builds; step 17's anchor rules; step 18 after step
  19 merges; the file map gains `internal/units/`, `internal/extract/` and stage 02's files. Step
  19's text changes in its PR.
- `stages/02-extract/CONTRACT.md`: Inputs (decision 2's context; the goldens staged before
  extraction), Outputs (the manifest), "Check that ends it" (`C6 extraction`), "Who may run it"
  (`run.sh`; the anchor-rule rule; the blind-sample bullet of M7; the F21 line).
- `stages/03-verify/CONTRACT.md`: the F21 line. The rest of decision 9's changes there are plan
  step 19's.
- `docs/adr/0021-c6-runs-one-rule-table.md`: an "Amended" line; the U and M rows filled.
- `AGENTS.md`: the 02 row's "agent proposes into `staging/` only" → "agent runs `run.sh`;
  writes only `staging/` and `stages/02-extract/extracted.yaml`".
- `docs/adr/README.md`: the index row.

## Consequences
- The stage 02 gate means "complete": `check --staging` fails until every unit has a manifest
  line. `verify` runs that gate once, at the draw; later starts aren't blocked by staged files
  other than the one under review.
- Every staged proposal already passes C6's content rules; the person reviews meaning.
- C6 is asked, not copied: `extract --stage` (and `verify`, plan step 19) call `check.Run`, so a
  rule added to C6 binds both writers at once.
- The extraction story is reviewed as code only; its staged content is checked by C6 (F21, M11).
- Owner time: about 3.5 hours in stage 02 and 13–16 hours central in stage 03 (9 to 24), with
  fallback 1 as the plan's answer if the ETA passes 2026-12-18.
- **Known limits:**
  - The seatbelts (the guard, `verify`'s attended check) stop shortcuts, not attackers. A
    process detached from its ancestors (reparented to PID 1: `nohup` with `setsid`, a command
    sent to an already-running tmux or screen server, `at` or `launchd`, `ssh localhost`) that
    also lacks `CLAUDECODE` gets past the attended check.
  - C6 can't tell who wrote a record and a matching line; the person's own tampering (editing
    `.verify/`, the log or records by hand) is out of scope.
  - **The H1 channel is narrowed, not closed.** A staged record's ID carries no model text (its
    name is its action anchor's). `run.sh` prints unit counts, and a records total only once
    every unit has a line. `extract --template` numbers from 51 whatever is staged. A stop
    names a C6 rule and code, never a staged path, ID, value or a field of the manifest, and
    says each line once. Plan step 19 is to hold
    `pending`, `verify`'s gate output and commit messages to the same rule. What remains:
    - `staging/`, the manifest and the branch's diff hold every ID, count and code, and only
      the rule keeps them unopened (F21; stage 03).
    - `extract --stage` prints its unit's count, `staged N records`, to its caller; `run.sh`
      doesn't pass it on.
    - `run.sh <unit>` on one unit says whether that unit staged.
    - The action's anchor is shown before the proposal (F8).
    - The ID's number above 01 says another record shares that anchor, a count and never a
      field (Round 3, Flag 2).
  - **`--stage` writes all or nothing only up to an IO error.** It checks every write path
    before the first write, but a write that fails partway leaves the files stored so far with
    no manifest line, and nothing rolls them back. The next run stops on them (M04, a staged
    file no line lists). To recover, with no run going, remove each staged file `--stage` wrote
    (`prompt_version: extract-v<N>`) whose ID no manifest line lists; this prints nothing and
    keeps every `manual` record:
    ```
    for f in staging/RX-*.yaml; do [ -f "$f" ] && grep -qx 'prompt_version: extract-v[0-9]*' "$f" && ! grep -qsFw "$(basename "$f" .yaml)" stages/02-extract/extracted.yaml && rm -f "$f"; done
    ```
    Then run the unit again.
  - A lost `.verify/` costs the affected sample records their blindness: they are logged not
    blind (decision 17).
  - A blind re-derivation made after earlier proposals were seen can be shaped by them (the
    sample is verified first, in hash order, to keep that small); one person verifies, seeds and
    grades (the spec's self-verification risk).

## Requirement IDs
R2, R2a (Input, Golden records, Output, Gate, Contract), R3 (sign-off aid), R5 (C6 per-commit),
R10 (`pending` for the walk test), R11 (the attended check beside the guard); the R2/R3
decision-gate acceptance (the blind rate); decisions 1, 2, 4 and 9; ADRs 0019 to 0022.

## Links
- The design (revision 1), its forks and the rulings (Rounds 1 to 3): the team folder for plan
  steps 16 and 19 (not committed), with `h1-name-check.sh`, kept as `TestNameFor`.
- Plan step 16's PR (this ADR's), #25, and plan step 19's: added as it opens.
- Gate round 1 on #25: the chief of staff's rulings, PR comment 7472404710. The fixes, each
  red then green:
  - `Index.Trees`: e6d9e82, 37024e8;
  - one path source and no `Layout.Operative`: 26db983;
  - M05 within one line: 5165711;
  - deterministic tests: 1fba3f0;
  - `TestGoldens`' skip: fa84b0a, 2210b45;
  - exit 3, the success result, Y07 and Y08, numbering from 51: 9778a8e, 7460034, 5554b23;
  - `run.sh`, `--pending` and `--total`: 573849d, 6f319b8, 9df113e;
  - this ADR's and the docs' text: the commit after them.
- The confirm of gate round 1 on #25 (7 LOW items, ruled by the chief of staff, 2026-12-07;
  the team folder). The fixes, each red then green:
  - Y09 for a 51st proposal, and the 50/51 boundary tested: 2bf5e01, c6f5ee5;
  - a stop's manifest lines by code alone, once: 7aae0c7, ccc23f0;
  - `model_usage`: 03515f4, 37059aa;
  - exit 4 and `run.sh`'s reason for a unit that failed twice: 2f6430f, 4901d37;
  - TERM, then KILL: 3d4bef6, 29869d9;
  - this ADR's and the README's text: 48b93d6.
- The external review of 48b93d6: the manifest written whole (review comment 4836265537):
  84ea985, 9a94db0; `event_not_listed` in the draft prompt (4836265547): 2823415; this text:
  the commit after them.
