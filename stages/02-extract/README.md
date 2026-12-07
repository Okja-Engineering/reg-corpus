# Stage 02's files (R2a; ADR 0023)

The contract is `CONTRACT.md`; this lists what is here and how a run goes.

| File | What it is | Written by |
|---|---|---|
| `units.yaml` | the 69 extraction units, in review order, each with its `xrefs` | an agent drafts (the generator in `internal/extract/draft_test.go`); a person approves |
| `golden/*.yaml` | the six golden records, one per R2a shape | a person, from `regcorpus extract --template <anchor>` |
| `extracted.yaml` | the manifest: a line per unit, IDs and codes only | `regcorpus extract --stage`; a `hand_written` line on the person's word |
| `output.schema.json` | the shape of one call's output, checked by the claude CLI | an agent |
| `run.sh` | the driver: one call per unit, one repair call | an agent |

The prompt is `prompts/extract-v1.md`: an agent drafts it, a person approves it, and once it is
used any change is a new file, `extract-v2.md`.

## Approvals (before the first call)

- `units.yaml`: awaiting approval. The person fills its header's "Approved by <person> on
  <date>" after: `go test ./internal/extract -run TestUnits` passes; the units read as pieces to
  review one at a time; five units' `xrefs` spot-checked with `regcorpus text`, adding any
  reference `go test ./internal/extract -run TestUnitsDraft -update` reported as unresolved
  (`.cache/extract/units.draft.report.txt`) that names an anchor.
- `prompts/extract-v1.md`: awaiting approval. It asks for verbatim quotes and the schema's labels
  only; nothing in it interprets, explains or gives an example of the rule's content. The person
  records the approval here, with the file's sha256.
- `golden/`: the person writes the six records and commits them; `go test ./internal/extract
  -run TestGoldens` passes (it skips while `golden/` holds none).

## A run

1. An agent copies `golden/*.yaml` into `staging/` unchanged, so `--stage`'s numbering and
   duplicate check see them.
2. `make build`, then `stages/02-extract/run.sh <unit>` for one unit first (a call the CLI
   refuses counts as a failed attempt), then `run.sh` (every unit with no manifest line). It
   prints totals only, and the IDs of units that failed twice.
3. The agent commits with the fixed message `Stage 02: extraction run (extract-v1)`.
4. A unit that failed twice: the person writes its records (`prompt_version: manual`, from
   `--template`), and the agent adds the unit's line, `- unit: <unit>` with `hand_written: true`.
5. Stage 02 ends when `regcorpus check --staging` exits 0: every unit has a line (`C6
   extraction`), and every staged record passes C6.

Until every blind-sample ID has its blind line, no person opens a staged file, the manifest or
the extraction branch's diff, and no agent prints, summarizes or edits a proposal (stage 03).
