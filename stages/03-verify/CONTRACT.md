# Stage 03: verify records into the registry (R2a gate, R3, C6)

## Purpose
A person checks each proposed record against the text and, if it holds, moves
it into `registry/` at `text-verified` (spec decision 2). This is the only path
for a record into `registry/`. A person also signs off the inventory, by hand (R3).

## Inputs
- The full proposal set from stage 02: every ID in `staging/` or already moved
  to `registry/records/`. Verification starts only once extraction is complete.
- L0 anchor text from stage 01, shown beside each cited field.
- `registry/inventory/1024.41.yaml`, created with empty entries by
  `regcorpus inventory --init`, run by a person (plan step 14).

### Which record is next (plan step 19)
- **Pending:** a staged record whose `ID@rev` is not in `registry/records/` at
  that rev.
- **Blind sample:** the ceil(10%) IDs of the full proposal set, records
  written by hand (`prompt_version: manual`) left out, with the lowest
  sha256 of the ID string (UTF-8, no trailing newline; e.g.
  `printf %s RX-41-ACK-01 | shasum -a 256`), drawn once, by the first
  `regcorpus verify` run, which writes them to `verify.log` as one line;
  every later reader takes the sample from that line, and a record proposed
  later is never in it (ADR 0022). These are verified first, in
  ascending hash order, with `method: blind_rederive`: the person re-derives
  every field from the text before opening the proposal.
- **The rest:** in ascending ID order, with `method: proposal_review`.
- **Next record:** the first pending record in that order.

## Outputs
- `registry/records/RX-*.yaml`, each with a complete `verification` block
  (`level`, `by`, `on`, `method`, `source_hashes`).
- One appended line per verification in `registry/verify.log`:
  `ID, rev, record sha256, by, on, method` (R2a). The log is append-only.
  A blind re-derivation's line adds a seventh field, the person's verdict,
  `agree` or `disagree`, and is appended whether the proposal is accepted or
  rejected; a rejected proposal's line names its staged ID and rev, with an
  empty record sha256 (ADR 0020). A proposal rejected in review is logged the
  same way, its `proposal_review` line with an empty record sha256, and a blind
  re-derivation's verdict may be `not_blind`, which the rate leaves out. The
  blind sample is one line, `blind_sample, by, on, N, ID, …`: at most one,
  before every `blind_rederive` line, listing each ID a `blind_rederive` line
  names; each sample ID's first line is its `blind_rederive` line (ADR 0021).
  `by` is the person's name, 1 to 80 characters, each a visible letter or
  mark, an ASCII digit, `.`, `'` or `-`, with one
  space between words and none at either end, so no field of the line
  holds a comma; `verification.by` and `reviewed.by` follow the same rule
  (ADR 0020).
- What happens to a rejected proposal's staged file, and whether its ID can
  be proposed again, is defined by plan step 19, whose design is in progress
  (ADR 0020).
- `reviewed: {by, on}` on every inventory entry, a person's sign-off that every
  duty in that anchor has a record or an `na` with a reason (R3).
- The blind re-derive disagreement rate (R2/R3 acceptance). During `verify`,
  the person compares each blind re-derivation with the proposal, and
  `verify` (plan step 19) logs the verdict on that re-derivation's line.
  `check --complete` reports the rate: per ID, the verdict of its first blind
  line; the IDs whose first blind line says `disagree`, over the IDs with a
  blind line (ADR 0020).

## Check that ends it
- Per record and per commit: `regcorpus check --corpus` exits 0 (C6). CI, the
  gate, runs it on each push and pull request, and the pre-commit hook on each
  commit: both with `--tree`, the hook on the commit with main's checker, and
  CI on the pushed commit or, for a pull request, GitHub's test merge commit,
  with origin/main's checker (the base's only while origin/main has none).
  `make check` runs the branch's own checker on the working tree, every file in
  it, as `show` and `verify` read it (ADR 0021). Delete stray files (Finder's
  .DS_Store, editor swap or backup files) before committing; `make check` names
  the rule. Exit 0 means every per-commit rule passes: `C6 schema`, `quotes`,
  `values`, `lead-ins`, `hashes` (every L0 source, and each record's
  `source_hashes`), `registry-state` and `references` on `registry/` and the
  inventory, and a proposal's structure in `staging/` (its schema, file name,
  `id` and level); `check --staging` adds the rest on proposals (ADR 0021).
  With them runs a layout rule that the spec's C6 list doesn't name (a C6
  addition, recorded as a finding in PR #1), with the top-level name rule: no
  top-level name outside ASCII or folding to `registry`, `staging` or
  `sources`; every entry under `registry/` (or any ASCII case variant of that
  name) is a regular file or directory; and nothing else is there but
  `verify.log`, `topics.yaml` and `inventory/*.yaml`, spelled exactly. Not
  built yet: the skill's 8-word rule in plan step 23, topic rules in plan step
  20, ID continuity after accept.
- For the stage as a whole: `regcorpus check --corpus --complete` exits 0 (R2/R3;
  plan step 13). Exit 0 means every operative anchor is cited or `na`, every
  operative anchor has an inventory entry and it is `reviewed`, and every
  active record is in a topic. So it
  also needs `registry/inventory/` (plan step 14) and `registry/topics.yaml`
  with `regcorpus topics` (plan step 20).

## Who may run it
- A person only. Records enter `registry/records/`, and lines enter
  `verify.log`, only through `regcorpus verify <ID>`, run in an interactive
  terminal (R2a; plan step 19); the command refuses to run without one. The
  inventory is created by `regcorpus inventory --init`, run by a person; its
  `reviewed` and `na` entries are written by hand by a person (R3).
- An agent must not run, wrap or emulate `regcorpus verify`, and must not write
  anything under `registry/` (R11). An agent asked to verify a record names the
  next record (above) and this contract, and hands the terminal step to a person.
- Until `verify.log` holds a `blind_rederive` line for every blind-sample ID,
  the person is shown only what the spec's decision 22 allows: the
  re-derivation must not see the proposal, nor another proposal on the same
  paragraph (ADR 0022).
- Extraction and verification run on one integration branch, whose PR into
  main opens only once every blind-sample ID has its blind line. Until then no
  person opens that branch's diff, `staging/`,
  `stages/02-extract/extracted.yaml` or their notifications; no hunter,
  reviewer or fixer reads them; and no agent edits a model proposal, which
  changes only through the person's edit in `verify` (decision 23).
- Otherwise an agent may run `regcorpus check --staging` (plan step 13),
  `regcorpus show --staging <ID>` (plan step 15), which enforces that rule,
  and `regcorpus check --corpus` to prepare and to report, reporting `check`
  as decision 22 says until then.

## Requirements
- R2: `registry/` holds only records at `text-verified` or above.
- R2a gate: `regcorpus verify` is the only path for records into `registry/`; it needs a
  terminal and appends to `verify.log`.
- R3: inventory coverage and the `reviewed` sign-off; mappings derived from cites.
- C6 registry state: a registry record below `text-verified`, with incomplete
  `verification`, or with no matching `verify.log` line fails.
