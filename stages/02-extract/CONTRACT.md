# Stage 02: extract proposed records (R2, R2a)

## Purpose
Propose L1 records from L0 text, one extraction unit at a time. This is the
only step where a model does judgment work, so it is bounded (R2a). Every field
that restates the rule carries a `cite` and a verbatim `text` quote. Proposals
are not verified records; stage 03 decides what enters `registry/`.

## Inputs
For one unit (R2a):
- The unit, listed in `stages/02-extract/units.yaml` (plan step 16). The file
  covers every operative anchor exactly once; a unit is a paragraph with its
  whole subtree.
- The own text of the unit's ancestors and of the anchors it cross-references,
  from stage 01's `tree.json`.
- The record schema (spec "L1 record"; types in `internal/registry`, plan step 12).
- The golden records in `stages/02-extract/golden/`: one hand-verified record per
  shape listed in R2a (plan step 16).
- The versioned extraction prompt, `prompts/extract-v1.md` (plan step 16).

Preconditions, all before any extraction starts (stage 05):
- the eval fixture is frozen, with its hash recorded (plan step 10);
- arm (a) has run and its checkpoint passed: at least one model has mean
  recall(a) at or below 0.6 (plan step 11). If both fail, there is no extraction.
- `units.yaml` and `prompts/extract-v1.md` are approved by a person.

## Outputs
- `staging/<ID>.yaml`: proposed records in the fixed schema, at
  `verification.level: fetched`, each naming the `prompt_version` that produced
  it, or `manual` if a person wrote it (R2a). Nothing is written to `registry/`.
  `staging/` holds nothing else but `.gitkeep`, a regular file (C6; ADR 0021).
- The whole set: every unit in `units.yaml` is extracted before verification
  (stage 03) starts, because the blind sample is drawn from the full set.

## Check that ends it
- `regcorpus check --staging` exits 0 (R2a; built in plan step 13). Exit 0 means
  C6 passes on every staged record and no two staged records share the same
  `action` cite and text.

## Who may run it
- An agent may propose records into `staging/` only, using the approved prompt.
- An agent may draft `units.yaml` and the prompt; a person approves them, and a
  new prompt version is a new file (R2a).
- A model never writes, moves or edits anything under `registry/`.
- Blind sample (stage 03): the ceil(10%) proposals with the lowest sha256 of
  their ID, drawn from the full set (records written by hand left out) by the
  first `regcorpus verify` run and written to `verify.log`, are re-derived by
  a person before the person sees them. Any proposal may fall in it, so
  report extraction to the person by totals only, and until every
  blind-sample ID has its `blind_rederive` line in `verify.log` show the
  person only what the spec's decision 22 allows (ADR 0022).
- Golden records and anchor rules are written by a person, with
  `prompt_version: manual` (plan steps 16 and 17).

## Requirements
- R2: one record per obligation and anchor rule; every cited field carries
  `cite` and `text`; `deadline.anchor_event` comes from the spec's fixed list.
- R2a: unit input, golden records, output to `staging/` at `fetched`, the
  `check --staging` gate, and the versioned prompt.
- Spec "Definitions": cited field, quote (at least 4 words), multi-anchor cite.
