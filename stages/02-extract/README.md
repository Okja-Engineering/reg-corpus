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
2. `make build`, then `stages/02-extract/run.sh <unit>` for one unit first, then `run.sh`
   (every unit with no manifest line, from `regcorpus extract --pending`). The first unit is
   the check that the real CLI takes `run.sh`'s flags. A CLI that exits with no result stops
   the run, saying so: it's not counted as the model's failure. `run.sh` prints the units run
   and staged, and the IDs of units that failed twice. It prints the records staged in all
   (`extract --total`) only once every unit has a line, since a count over some units gives a
   unit's count by subtraction. It exits 0 when every unit run was staged, 1 when one failed
   twice, and 2 when it stopped.
3. The agent commits with the fixed message `Stage 02: extraction run (extract-v1)`.
4. A unit that failed twice, one of two ways, the person's choice:
   - The person writes its records by hand (`prompt_version: manual`), one at a time, without
     opening `staging/`:
     - `./regcorpus extract --template <anchor>` prints a skeleton whose ID is numbered from
       51, whatever is staged, so it shows nothing of the proposals.
     - The person fills it in outside the repo, then saves it as `staging/<its id>.yaml`, a new
       file; the next `--template` for the same name numbers past it.
     - The agent adds the unit's line, `- unit: <unit>` with `hand_written: true`.
   - Or the person approves a prompt change, `prompts/extract-v2.md`, and the units are run
     again under it.
5. Stage 02 ends when `regcorpus check --staging` exits 0: every unit has a line (`C6
   extraction`), and every staged record passes C6.

`regcorpus extract` exits 1 when it refuses the model's output (`run.sh` makes the one repair
call), and 3 when it stops on the corpus's or the run's state, which no call fixes:
- a pin (model, prompt sha256) or the manifest;
- a golden record not in `staging/` byte for byte;
- a stored source that refuses;
- a problem C6 finds in `staging/` that no proposal of this call causes.

`run.sh` then prints the reason (a C6 rule and code, never a staged path, ID or value) and
makes no further call. A person fixes the state; `run.sh` picks up at the next unit with no
line. The CLI version is recorded on each manifest line, not pinned; `run.sh` sets
`DISABLE_AUTOUPDATER=1` for the call.

Until every blind-sample ID has its blind line, no person opens a staged file, the manifest or
the extraction branch's diff, and no agent prints, summarizes or edits a proposal (stage 03).
