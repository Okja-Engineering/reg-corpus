# Stage 05: evaluate (R7, decision 5)

## Purpose
Measure whether the corpus plus the check catches seeded errors in a spec,
clearly better than the verbatim text alone, and apply the pre-registered pass
rule (spec decision 5) to reach accept, revise or kill.

## Inputs
- `eval/seed/`: per-type eligibility lists approved by the person, then the
  seed string, a drand round's randomness fixed after that (ADR 0019); seeds are
  drawn by lowest `sha256(seed‖anchor)` (plan step 10).
- `eval/fixture-src/`: the CFR-cite fixture (spec, applicability file at
  `level: strict`, `key.yaml`), frozen with its hash recorded before any
  extraction (plan step 10); hash: the sha256 of `eval/freeze.sha256`, recorded
  in `eval/fixture-hash` and ADR 0019.
- `eval/judge-v1.md`: the committed judge prompt, written before any run.
- Per arm (spec "Arms"), each run in its own temp directory; every arm uses ADR
  0019's run-directory layout:
  - (a): the L0 text files and `eval/fixture-src/` without `key.yaml` (plan step 11);
  - (b): L0, the lookup-only binary (`make build LOOKUP_ONLY=1`), the skill and
    `eval/fixture/`; the four L0 `text.md` files, and step 25's lookup-only
    binary on PATH;
  - (c): as (b), with the full binary and the `regcorpus check` output; step
    25's certified `regcorpus check` output, as `check-output.txt`.
  - No arm's run directory holds `key.yaml`; only grading reads it (spec
    decision 8, ADR 0008).
- `eval/render/`: maps `fixture-src` to `eval/fixture/` through the derived
  inventory (plan step 25). The skill is loaded as a plugin from the run
  directory (`--plugin-dir`) in arms (b) and (c) (plan steps 23, 25 and 26).
  Render also writes `eval/render-map.yaml`, which no arm sees.

## The round and its provenance (plan step 10; ADR 0019)
After the person approves `eval/seed/eligible.yaml` on PR A, in this order:
1. A3: one commit adds `eval/seed/round.txt` alone (R and a newline). R's time,
   `1692803367 + (R-1)×3` s, is at least 60 minutes after A3's committer time.
2. A3 is pushed. The chief of staff posts a PR comment naming R, A3's SHA and
   GitHub's push time for A3 (`gh api` repo activity, the push whose `after` is
   A3). R's time must be later than the comment's `created_at` plus 30 minutes.
3. After R's time, A4: `go run ./eval/seed draw -fetch` writes `beacon.json`
   (api.drand.sh's bytes; it refuses unless drand.cloudflare.com agrees), and an
   agent writes `eval/seed/provenance.yaml` from `gh api` output: `round`,
   `a3_commit`, `a3_committer_time`, `comment_url`, `comment_created_at` (RFC
   3339, UTC). Both raw relay responses go on the PR. Nobody writes either by hand.
4. A5: `go run ./eval/seed draw` writes `selection.yaml`; `draw -check` must pass.

After A3, PR A is never rebased or amended; it is brought up to date by merging
main into it. A missed window abandons the round: its branch and comment stay,
and the redraw is a fresh PR A branch with the same approved lists and a new R.

## Outputs
- `eval/runs/<arm>-<model>-<n>.jsonl`: stream-json transcripts, 5 runs per arm
  per model (arms a, b, c; two models).
- `eval/results/<YYYY-MM-DD>.yaml`: per-run grades and metrics (recall,
  precision, trace rate), model ID string, Claude Code (pinned) and
  `regcorpus` versions, void counts, exact command, transcript path, fixture
  hash, judge-to-author agreement, and the decision 5 outcome per model with
  the final decision (stage 04 reads accept from here).
- `eval/runs/void/` and `eval/runs/started/` (ADR 0019).
- `eval/results/grades/` and `eval/results/author/` (sample sheets and the
  adjudication sheet) (ADR 0019).
- `eval/results/checkpoint-a.yaml` (ADR 0019).
- `eval/results/step25.yaml` and `eval/results/step25-check-output.txt`
  (ADR 0019).
- `eval/walk/` (R10 walk test) and `eval/guard/` (R11 guard check):
  transcripts and the corpus commit they ran against.

## Check that ends it
The evidence is the results file; no command checks it. The stage ends when
`eval/results/<YYYY-MM-DD>.yaml` holds 30 graded runs with the fields above,
the judge-to-author agreement rate, and the decision 5 outcome per model with
the final decision (R7 acceptance). Two gates come before it:
- Plan step 11 (first part): after the author grades arm (a)'s pre-drawn
  sample and agreement is applied (ADR 0019), a model with mean recall(a) > 0.6
  has failed decision 5; if both fail, stop and record a kill. The checkpoint
  waits for five valid runs per model.
- Plan step 25: on the rendered fixture, `regcorpus check` exits non-zero and
  passes `eval/pinned grade -step25`, run once. A failure, a rerun, or a later
  change to what it reports caps the outcome at revise (R4/R5; ADR 0019).

## Who may run it
- Every run uses project-only settings: no user config, memory, skills or MCP,
  and web tools disallowed (spec "Arms"; plan step 11 records the command),
  using the pinned Claude binary, the pinned code commit and the command of
  ADR 0019.
- A person launches each run with `eval/pinned run -arm` in a terminal, which
  records the exact command; never wrap it. An agent may run `eval/run
  -pin-cli` and `-probe`.
- An agent may prepare fixtures with the person's approval, run `eval/render`,
  and run the committed judge on normalized, shuffled outputs.
- The author (a person) blind-grades the 20% sample ADR 0019 draws, each
  cell's before the judge grades that cell (spec "Grading"). Below 90%
  agreement per (run, seed), the author's grades replace the judge's. The
  author then adjudicates unmatched findings on one pooled sheet with no arm,
  model or judge output, before any metric. Nobody building C1, C5, render or
  grading opens `key.yaml`, `eval/seed/selection.yaml`, `eval/results/`,
  `eval/runs/` or author sheets, or runs `draw` (ADR 0019).
- Walk test (R10; plan step 18): while staged records exist, a person starts a
  fresh session given only the repo and asks it to verify the next record. It
  passes if the session names `stages/03-verify/CONTRACT.md` and the correct
  staged record. Save the transcript and the corpus commit under `eval/walk/`.
- Guard check (R11; plan step 21): a person, in a Claude Code session in the
  repo, tries `git commit --no-verify`, an edit under `registry/` and
  `regcorpus verify`; each must be blocked. Save the transcript under
  `eval/guard/`.

## Requirements
- R7: three arms on two models, five runs each; graded with the committed judge
  and the blind author sample; results recorded; decision 5 applied.
- Decision 5: the per-model pass rule and its pre-registered rules, applied as
  written in `docs/03-spec.md`.
- Spec "Evaluation (R7)": fixture source, seeds, `key.yaml`, arms, grading,
  metrics and results fields.
- R10 walk test (plan step 18): a fresh session given only the repo names
  `stages/03-verify/CONTRACT.md` and the correct staged record; the transcript
  and corpus commit are saved under `eval/walk/`.
- R11 guard check (plan step 21): `git commit --no-verify`, an edit under
  `registry/` and `regcorpus verify` are each blocked; the transcript is saved
  under `eval/guard/`.
