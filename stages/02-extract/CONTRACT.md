# Stage 02: extract proposed records (R2, R2a)

## Purpose
Propose L1 records from L0 text, one extraction unit at a time. This is the
only step where a model does judgment work, so it is bounded (R2a). Every field
that restates the rule carries a `cite` and a verbatim `text` quote. Proposals
are not verified records; stage 03 decides what enters `registry/`.

## Inputs
For one unit (R2a):
- The unit, listed in `stages/02-extract/units.yaml` (plan step 16). The file
  covers every operative anchor exactly once; a unit is a node with its whole
  subtree, within 500 words where an operative node allows (ADR 0023).
- The own text of the unit's ancestors and of the anchors it cross-references,
  from stage 01's `tree.json`; for a regulation unit, the comments on its
  paragraphs; for a comment unit, the paragraph it interprets with its subtree.
  `regcorpus extract --input <unit>` prints the whole message (ADR 0023).
- The record schema (spec "L1 record"; types in `internal/registry`, plan step 12).
- The golden records in `stages/02-extract/golden/`: one hand-verified record per
  shape listed in R2a (plan step 16).
- The versioned extraction prompt, `prompts/extract-v1.md` (plan step 16).

Preconditions, all before any extraction starts (stage 05):
- the eval fixture is frozen, with its hash recorded (plan step 10);
- arm (a) has run and its checkpoint passed: at least one model has mean
  recall(a) at or below 0.6 (plan step 11). If both fail, there is no extraction.
- `units.yaml` and `prompts/extract-v1.md` are approved by a person;
- the golden records are committed, and copied unchanged into `staging/`.

## Outputs
- `staging/<ID>.yaml`: proposed records in the fixed schema, at
  `verification.level: fetched`, each naming the `prompt_version` that produced
  it, or `manual` if a person wrote it (R2a). Nothing is written to `registry/`.
  `staging/` holds nothing else but `.gitkeep`, a regular file (C6; ADR 0021).
- `stages/02-extract/extracted.yaml`: a line per unit, written by `regcorpus
  extract --stage` (IDs and codes only), or `hand_written: true` for a unit
  that failed twice and whose records a person wrote (ADR 0023).
- The whole set: every unit in `units.yaml` is extracted before verification
  (stage 03) starts, because the blind sample is drawn from the full set.

## Check that ends it
- `regcorpus check --staging` exits 0 (R2a; built in plan steps 13 and 16).
  Exit 0 means C6 passes on every staged record, no two staged records share
  the same `action` cite and text, and `C6 extraction` passes: every unit
  extracted and every proposal listed in the manifest.

## Who may run it
- An agent may propose records into `staging/`, and their lines into
  `stages/02-extract/extracted.yaml`, only, using the approved prompt: it runs
  `stages/02-extract/run.sh` on the owner's machine (README.md).
- An agent may draft `units.yaml` and the prompt; a person approves them, and a
  new prompt version is a new file (R2a).
- A model never writes, moves or edits anything under `registry/`.
- Blind sample (stage 03): the first `verify` run draws the ceil(10%) model
  proposals (records not written by hand) with the lowest sha256 of their ID
  from the full set, and a person re-derives each from its unit's text and its
  action's anchor before seeing it. Any proposal may fall in it, so until
  every sample ID has its blind line: report extraction by unit counts, and
  records totals over every unit only (no staged ID, per-unit count or
  `unplaced` code); commit it with the fixed
  message `Stage 02: extraction run (extract-v1)`; never print, show,
  summarize or edit a proposal; and show the person only what the spec's
  decision 22 allows (ADRs 0022 and 0023).
- Extraction and verification run on one integration branch, whose PR into
  main opens only once every blind-sample ID has its blind line. Until then no
  person opens that branch's diff, `staging/`,
  `stages/02-extract/extracted.yaml` or their notifications; no hunter,
  reviewer or fixer reads them; and no agent edits a model proposal, which
  changes only through the person's edit in `verify` (decision 23).
- Golden records and anchor rules are written by a person, with
  `prompt_version: manual` (plan steps 16 and 17). A hand-written anchor rule
  names only golden obligations until its turn in `verify`; plan step 17's are
  written after the blind phase ends (ADR 0023).

## Requirements
- R2: one record per obligation and anchor rule; every cited field carries
  `cite` and `text`; `deadline.anchor_event` comes from the spec's fixed list.
- R2a: unit input, golden records, output to `staging/` at `fetched`, the
  `check --staging` gate, and the versioned prompt.
- Spec "Definitions": cited field, quote (at least 4 words), multi-anchor cite.
