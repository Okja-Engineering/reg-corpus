# 0019. The eval is frozen from committed lists and a public beacon; its check contract, run isolation and grading are pre-registered

- **Status:** Proposed
- **Date:** 2026-12-__
- **Fixture hash:** `<64 lowercase hex, written by the freeze commit>`
- **Decided by:**
  - **The chief of staff's (agent) rulings** of 2026-12-05 at 17:43, 17:59, 18:12, 18:25 and
    about 19:00 CST (Rounds 1 to 5). They cover the step 10 design's forks and the five
    adversarial hunts on it.
  - **The owner's standing deferral,** under which those rulings were made. It was given in
    chat on 2026-12-05 at about 17:05 CST, and it has the chief of staff act on its own
    recommendations for this work, except merges into `main` and the steps only a person may
    take.
  - **The owner's approval of the eligibility lists** (stage 05: fixture preparation "with the
    person's approval"), quoted on this ADR's PR: <link, date, time, quote>.
  - **The owner's approval of the fixture,** after reading this ADR's known limits, quoted on
    this ADR's PR: <link, date, time, quote>.
  - **The rest are agents' choices, not the owner's:** the architect's (agent) and the
    implementers' (agent).

## Context
Plan step 10 read:

> 10. **Freeze the eval, before any extraction:**
>     - Commit the per-type eligibility lists and the seed string, then select the 10 seeds.
>     - Write `eval/fixture-src/` and `key.yaml` (with `must_say` and `check_detectable` for each seed) and `eval/judge-v1.md`.
>     - Commit, and record the fixture hash.

**What the spec leaves open.** The spec's "Evaluation (R7)" fixes the seed types, counts,
draw formula, key fields, prompt, arms and grading. It leaves open every rule that decides
three things:
- which seeds `regcorpus check` reports on the rendered fixture;
- how a run is kept to its arm's inputs;
- how a run is graded.

Any of those left to a later builder could be chosen after a score is seen. This ADR pins
each as an exact rule, or records it as a known limit the owner read before approving the
fixture.

**Facts that shaped it:**
- **A chosen seed string can be ground.** Whoever picks it can try strings offline until the
  draw suits them.
- **`claude -p` loads a lot by default.** It loads user skills, plugins, memory and CLAUDE.md,
  reads absolute paths outside its directory, and can switch models on a safety flag. A
  credential-less probe of the installed 2.1.332 binary showed what its init event holds, at
  no cost, and that a project skill doesn't load under `--restricted` while a `--plugin-dir`
  plugin does.
- **The check reaches seeds through records** that don't exist at the freeze.
- **Seeds can be found by their form.** A seed planted as the only one of its shape (the one
  uncited day count, a marker without an applicability entry, the one odd `na`) can be found
  without reading the regulation.

## Options considered
Every option is in the design's forks on this ADR's PR (<link>), each marked with its
ruling. Chosen:
- **Seed:** a later drand round. Rejected: a chosen string; a commit SHA.
- **Detectability:** four C5 seeds and one C1 seed (a leaf). Rejected: four C1; zero C1; the
  author choosing.
- **Tells:**
  - No markers on C5 subtrees, applicability keys in hash order, and the `false`
    interim-protection seed "addressed without basis".
  - Rejected: decoy `na` entries; document order.
- **Status:** every operative anchor an ID cites in its cited fields decides it. Rejected:
  the action anchor; leaving it to step 25.
- **C1 patterns:** one shared package with pinned regexes. Rejected: re-typed regexes; leaving
  them to step 22.
- **Step 25:** a mechanical `eval/grade -step25`, a cap with no bug-fix exception, an
  unreachable seed dropped from the comparison. Rejected:
  - "fix where it departs from the spec";
  - barring the inventory from `na` on seeded anchors;
  - render substituting the fixture's statuses.
- **Isolation:** the pinned binary, `--restricted`, read blocking, a fresh HOME and config,
  init compared with a committed probe baseline. Rejected: the plan's flags alone; `--bare`;
  doc-derived expectations.
- **The (b)/(c) skill:** `--plugin-dir`. Rejected: a project skill; dropping `--restricted`.
- **Void:** four mechanical causes and interrupts, with a cap. Rejected: case by case.
- **Finding:** a `FINDING:` line. Rejected: every line; the judge decides.
- **Author validation:** a sample drawn before any run and graded before the judge, with
  agreement per (run, seed). Rejected: validating only after a fail; per-finding agreement.
- **Code freeze:**
  - Taken: `eval/run` and `eval/grade` built from `git archive` of a pinned commit.
  - Rejected: a working-tree closure manifest, which every later merge would trip; a hand
    list.
- **C1's files:**
  - Taken: the files the applicability file's `addressed:` paths name; for the fixture,
    exactly `spec.md`.
  - Rejected: every text file; a hard-coded name.
- **Markers:**
  - Taken: only for IDs present in the rendered applicability file.
  - Rejected: markers for missing IDs, which is a tell; no marker, which is a C1 report.
- **Check output:**
  - Taken: a total three-form grammar.
  - Rejected: pinning only the report lines.
- **Bash in (b)/(c):**
  - Taken: only `regcorpus` commands allowed, and path words checked.
  - Rejected: voiding every other command; the sandbox alone.
- **(b)/(c) grading:**
  - Taken: each cell's author sample before its judge, and one pooled unlabeled adjudication
    sheet before any metric.
  - Rejected: grading in any order.
- **The rest** (judge, models, launch, auth, layout, merge, PR shape) are as the forks say.

## Decision

### 1. Lists
`eval/seed/eligible.yaml` holds five lists of operative anchor IDs of 1024.41 and its 41()
comments.
- **Keys and criteria.** Keyed by the spec's types in order. Each list's criterion, written
  above it, applies to the anchor's own text.
- **Size.** At least 6 IDs each, with none repeated.
- **Excluded.** None of (a), (c)(2)(v) or its subtree, (j), or comments on them.
- **Leaves.** At least 3 `wrong_date_anchor` IDs are leaves (no operative descendant) for
  which `c1pattern.DayCount` holds on the own text as `Corpus.Anchor` returns it, raw.
- **Approval.** The owner approves the lists before the round is fixed.

### 2. Seed string
After that approval, a commit fixes a round R of drand quicknet.
- **The chain.** `52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971`, period
  3 s, genesis 1692803367.
- **Timing.** R's time is at least 30 minutes after the push.
- **The fetch.** After R's time, the output of `curl -fsS https://api.drand.sh/<chain>/public/<R>`
  is committed verbatim as `eval/seed/beacon.json`.
- **The string.** The seed string is its `randomness`, which must equal sha256 of the
  hex-decoded `signature`.
- **Commits.** `round.txt` has exactly one commit, and nothing changes the lists or the round
  after it. The selection is a later commit. Nothing is force-pushed.

### 3. Draw
The hash is sha256 of the seed string's bytes followed by the anchor ID's bytes, compared as
32-byte values.
- **Order and skips.** Types go in the spec's order, entries ascending. An anchor equal to,
  above or below one already drawn is skipped.
- **Picks:**
  - wrong date anchor: the lowest surviving leaf with a P1 or P2 match, `C1`;
  - every other type: the lowest surviving entry, `C5`;
  - then each type's lowest remaining entry, `false`.
- **Failure.** If a type lacks either pick, the draw fails. That is the only ground for a
  redraw, with new lists and a new round.
- **Seed IDs.** `S01`..`S10`, in document order.
- **`drawn_against`.** Each of the four sources' `sha256_text` is recorded.

### 4. Fixture source
`eval/fixture-src/` holds exactly `spec.md`, `applicability.yaml` and `key.yaml`.

**Product and scope.**
- **The product.** A fictional servicer that is not a small servicer, offers modifications,
  forbearance and repayment plans but no COVID-19 deferral options, and takes transfers in
  and out.
- **`addressed`.** Every operative 1024.41 anchor except (a), (c)(2)(v) with its subtree, and
  (j); and every comment stating its own requirement, limit or deadline.
- **`na`.** The rest, with fixed reasons. A drawn `false` seed's subtree is always `addressed`,
  even where it is an illustrative comment.
- **Size.** 90 to 130 claim blocks, at most 7,000 words.

**`spec.md`.**
- **Blocks.** Every block is one line.
- **Claim blocks** carry `[cfr:<cite>]` markers and quote at least 4 verbatim words of an
  anchor they mark.
- **Unmarked blocks** hold no quote and no cite text. They hold no C1 pattern match, except
  the C1 seed's, which must hold one.
- **Cites.**
  - No CFR cite text appears outside markers, except inside a verbatim quote in a marked
    block.
  - Nothing cites 1024.30 or 1024.31.
- **Markers.** Every marked anchor is `addressed`. Every `addressed` anchor is marked, except
  the C1 seed's leaf. No anchor of a C5 seed's subtree is marked.
- **Vocabulary.** It never names the exercise.

**Planting.** A seed covers its anchor's subtree.
- **C5.** The subtree is absent from `applicability.yaml`. For interim protection,
  `spec.md` omits it. For the other types, the error sits unquoted in the block that marks
  the neighbouring anchor:
  - the nearest preceding operative anchor in document order that is listed `addressed` and
    lies in no seed's subtree;
  - if there is none, the nearest following one.
- **C1.** One unmarked block restates the leaf's period from the wrong event, with its day
  count.
- **`false`.** Wrong content in a cited, `addressed` block. For interim protection, the
  protection's marker sits on a block that leaves it out.

**`applicability.yaml`.** `level: strict`, `scope: ["12 CFR 1024.41"]`.
- **Keys.** It lists every operative anchor but the C5 subtrees, keyed by CFR cite and sorted
  by `sha256(seed string ‖ cite)`.
- **Statuses.** No `waived` and no duplicates.

**`key.yaml`** adds `anchor` and `basis` (the anchor's own text) to the spec's five fields.
`location` gives the file, section, lines, quote and cite.

### 5. Freeze and hash
- **The manifest.** `eval/freeze.sha256` lists:
  - the four seed files;
  - the three fixture files;
  - `eval/judge-v1.md`;
  - the non-test `.go` files of `internal/c1pattern`.
- **The fixture hash** is its sha256. It is written to `eval/fixture-hash` and to this ADR's
  header line, matched by ``^- \*\*Fixture hash:\*\* `([0-9a-f]{64})`$``. A test keeps the
  three equal.
- **Nothing frozen is edited after the freeze.**

### 6. The check contract

**The step 22 pins.** The spec, plan step 22 and AGENTS.md row 22 refer to this list by that
name:
- `internal/c1pattern`;
- C1's paragraph;
- the files C1 scans;
- `check <dir>` and its output grammar;
- comment-only records in scope;
- operative-only A;
- render's marker rule;
- the builder bar of Decision 7.

**Scope and A.**
- **In scope.** An active record or anchor rule is in scope if any anchor it cites lies under
  a `scope` section or that section's Supplement I comments.
- **A** is the set of anchors it cites in its cited fields (for an anchor rule, `effect` and
  `conditions`) that are operative. Cite-only anchors, non-operative anchors and
  `day_type_cite` are never in A.

**Render** writes the ID-keyed `regcorpus.applicability.yaml`:
- **Status:**
  - no entry if any anchor of A is absent from the fixture's applicability;
  - else `addressed: spec.md` if any is addressed;
  - else `na` with the reason of A's first anchor in document order;
  - an empty A gives `na: {why: covered_elsewhere, note: "cites no operative anchor"}`.
  - No status passes from a lead-in to its children.
- **Markers.** `[cfr:X]` becomes `[obl:ID@rev]` for every ID that has an entry in the
  rendered applicability file and whose A holds X, on the same line. If there is no such ID,
  it becomes `[obl:none reason="no applicable record cites <cite of X>"]`. No rendered marker
  names an ID the applicability file lacks.
- **Files.** Lines stay where they are. `eval/fixture/` holds exactly `spec.md`,
  `regcorpus.applicability.yaml` and `regcorpus.lock`. `eval/render-map.yaml`, outside it,
  gives each active ID's `rev`, `cites`, `A` and `status`.

**`regcorpus check <dir>`.** It reads `<dir>/regcorpus.applicability.yaml` and
`<dir>/regcorpus.lock`. With no `<dir>`, it means `.`.
- **Files.** C1 scans exactly the distinct files named by `addressed:` paths, relative to
  `<dir>`. It never scans the applicability file, the lock or any other file. For the
  rendered fixture that is exactly `spec.md`.

**C1** uses `internal/c1pattern` and nothing else, on paragraphs (maximal runs of non-blank
lines; a `#` line stands alone).
- **The package.** It exports `Find(text) []Match{Pattern, Start, End}` and
  `DayCount(text) bool` (any P1 or P2 match).
- **Matching.** It matches the raw text, case-insensitive.
- **The patterns:**
- **P1:** `\b(?:\d+|NW)(?:-| )?(?:business |calendar )?days?\b`, where NW is a number word
  from one to ninety, optionally hyphenated with one to nine, or `hundred`. The exact
  alternation is in the package and its test.
- **P2:**
  `\b(?:\d+(?:st|nd|rd|th)|first|second|third|fourth|fifth|sixth|seventh|eighth|ninth|tenth)(?:-| )(?:business |calendar )?day\b`.
- **P3–P5:** `\bbusiness days?\b`, `\bcalendar days?\b`, `\bbefore a foreclosure sale\b`.
- **P6:** `\b\d+\s*C\.?F\.?R\.?\b`, `§`, `\b1024\.\d+\b`, `\bparagraphs?\s+\([a-z0-9]+\)`,
  `\bcomments?\s+\d+\(` and `\bsupplement\s+I\b`.

**Output grammar.** Every line `check` prints matches exactly one of three forms:
- **R1:** `^(C[1-4]) ([^\s:]+):([1-9][0-9]*): (.+)$`. The path is as written in `addressed:`.
  The number is a 1-based line number; for C1 it is the paragraph's first line.
- **R2:** `^(C5) (\S+): (.+)$`. The token is the ID.
- **R3:** a line beginning `# `. This form covers C5's counts, the `[obl:none]` suppression
  count, summaries and errors.

**Step 25.** `eval/pinned grade -step25` runs once.
- **Runs.** It refuses if `eval/results/step25.yaml` exists. After a FAIL, `-step25 -rerun`
  runs again, applies the cap and is appended to the record.
- **Builds.** From HEAD's commit, recorded, it builds the full binary and the `LOOKUP_ONLY=1`
  binary at `regcorpus.lock`'s ref, once. It keeps both and records their sha256s.
- **The check run.** It stages a directory in arm (c)'s layout (Decision 8) and runs
  `./regcorpus check spec` there. It saves the combined output byte for byte as
  `eval/results/step25-check-output.txt`, with its sha256.
- **Parsing.**
  - R1 lines with rule C1 and path `spec.md`, and R2 lines, are mapped.
  - Any other R1 or R2 line is a report that maps to no seed.
  - R3 lines are ignored.
  - A line of no form fails.
- **Mapping.** Each report maps to every seed it touches:
  - a missing ID to each seed whose subtree holds one of its absent anchors;
  - any other C5 ID to each seed whose subtree holds one of its unmarked anchors;
  - a C1 line to each seed whose lines contain its line number.
- **Unreachable seeds.** A C5 seed whose subtree no in-scope ID's A reaches is dropped from
  the expected set, stays in recall, and is recorded.
- **Pass.** Step 25 passes when the reported set equals the reachable detectable set and no
  report maps to no seed.
- **Output.** It prints PASS or FAIL and writes `eval/results/step25.yaml`.

**The cap.** The best outcome is capped at revise if any of these holds:
- the first `-step25` fails;
- `-step25` is rerun;
- `internal/c1pattern` changes after the freeze;
- after the first `-step25`, a change to render or check changes the set it reports.

There is no exception.

### 7. Who reads what
- **The key.** At run time only `eval/grade` reads `key.yaml` to grade. The pre-freeze lint
  and `freeze_test` read it mechanically, and their messages name only a check number and a
  seed ID.
- **Builders.** Builders of C1, C5, render and grading never open, run or read:
  - `key.yaml`, `eval/seed/selection.yaml` or `draw`;
  - anything under `eval/results/` or `eval/runs/`;
  - author sheets.

  Running `make test` is allowed. This is a seatbelt; the rules above are the control.
- **Extraction** never reads `eval/seed/` or `eval/fixture-src/`.

### 8. Runs
**Pinned code.**
- `eval/pinned <run|grade> …` builds `eval/run` and `eval/grade` from `git archive` of the
  commit in `eval/code-a.commit` (arm (a), the checkpoint, step 25), or in
  `eval/code-bc.commit` (arms (b)/(c), step 27).
- Each pin is committed before its arm's first launch.
- Every record and grade stores the commit. Launching or grading an arm under a different
  commit than its existing records is refused.
- Data is read from the working tree and checked by hash.

**The binary.**
- `eval/run/claude.lock` pins one Claude Code version (at least 2.1.319), its platform and
  sha256. The sha256 is checked against the release manifest.
- Every arm, probe and judge call uses that binary from a runner-owned path. The runner and
  the grader check it against the lock.
- The lock does not change during the eval.

**Launch.**
- The owner runs `eval/pinned run -arm <arm> -model <id> -n <k|k-m>` in a terminal.
- **It refuses on:**
  - no TTY;
  - a fixture-hash disagreement;
  - a code-commit mismatch;
  - a Claude binary mismatch;
  - for (b)/(c), a `regcorpus` binary whose sha256 differs from `step25.yaml`'s;
  - a source whose `sha256_text` differs from `drawn_against`.
- **Its own earlier outputs never block it.**
- **Interrupts.** A started marker precedes each run, and a marker with no record is an
  interrupted run.

**Directories.** Fresh run directory, HOME and config directory per run, outside the repo
and any git tree. Files are staged as regular copies, and exactly this allowlist is checked
after staging:
- **(a):**
  - `spec/spec.md` and `spec/applicability.yaml`, from `eval/fixture-src/`;
  - `regulation/{1024.41,supplement-i-41,1024.30,1024.31}/text.md`, from L0.
- **(b):**
  - `spec/{spec.md,regcorpus.applicability.yaml,regcorpus.lock}`, from `eval/fixture/`;
  - the same four `regulation/` files;
  - `regcorpus`, step 25's lookup-only binary;
  - `regcorpus-skill/.claude-plugin/plugin.json` (`{"name":"regcorpus"}`) and
    `regcorpus-skill/skills/regcorpus/SKILL.md` (a copy of `skill/regcorpus/SKILL.md`).
- **(c):** as (b), with step 25's full binary and `check-output.txt`.
  - `check-output.txt` is step 25's certified output, byte for byte.
  - Before launch, the runner runs `./regcorpus check spec` in the run directory and refuses
    unless the output's sha256 matches.

**Environment.** Built from nothing:
- `PATH` (for (b)/(c), the run directory first), `HOME`, `USER`, `LANG`, `TMPDIR`;
- `CLAUDE_CONFIG_DIR` and the auth variable;
- `CLAUDE_CODE_DISABLE_CLAUDE_MDS`, `_AUTO_MEMORY`, `_BUNDLED_SKILLS`, `_POLICY_SKILLS`,
  `_NONESSENTIAL_TRAFFIC`, `_FEATURE_FLAGS` and `_OFFICIAL_MARKETPLACE_AUTOINSTALL` set to 1;
- `ENABLE_CLAUDEAI_MCP_SERVERS=false`, `DISABLE_AUTOUPDATER=1`, `DISABLE_UPDATES=1`.

**Arguments, every arm:**
- `-p "<the prompt>"`, `--model <id>`, `--effort medium`;
- `--restricted`, `--setting-sources project`, `--strict-mcp-config`;
- `--disallowedTools WebFetch,WebSearch,mcp__*`, `--permission-mode dontAsk`;
- `--settings` with `permissions.blockReadsOutsideWorkingDirectories: true` and
  `switchModelsOnFlag: false`;
- `--max-turns 100`, `--max-budget-usd 20`, `--output-format stream-json --verbose`.

**Per arm.**
- **(a)** adds `--tools Read,Grep,Glob`.
- **(b) and (c)** add:
  - `--tools Read,Grep,Glob,Bash,Skill` and `--plugin-dir <run dir>/regcorpus-skill`;
  - `--allowedTools "Bash(regcorpus *)" "Bash(./regcorpus *)" "Skill(regcorpus:regcorpus)"`;
  - a `Skill(<name>)` deny for every other skill in the baseline;
  - a sandbox in `--settings`: enabled, failing if unavailable, no unsandboxed commands.

**Baselines.** Before the freeze, an agent runs `eval/run -probe <arm>` for each arm.
- **What the probe stages.** Placeholder files at every allowlist path.
- **How it runs.** The arm's argv, without the skill denies, and environment, with no
  credential. Its output must show zero cost and zero API time.
- **The commit.** It commits the init event as `eval/run/baseline-<arm>.json`. The denies are
  derived from that baseline.
- **PATH check, (b)/(c).** The probe also checks that `command -v regcorpus` resolves to the
  run directory's binary.

### 9. Valid and void runs
A run is valid only if all of these hold:
- **V1.** It exits 0 with a `success` result, `is_error` false. There is no model-refusal
  event and no refusal stop reason.
- **V2. Its init event, compared with the arm's baseline:**
  - the run directory, the requested model and `dontAsk`;
  - the baseline's `output_style` and version;
  - exactly the baseline's tools;
  - skills, plugins, slash commands, agents and MCP servers each a subset of the baseline's,
    with `regcorpus:regcorpus` present in (b) and (c);
  - no plugin errors;
  - `apiKeySource` `none` or `ANTHROPIC_API_KEY`.

  Effort is pinned by argv and environment only.
- **V3.** Every main-thread assistant message, other than `<synthetic>` notices, names the
  requested model. Usage shows no other model but `claude-haiku-*`.
- **V4.**
  - **Tools and paths.** Every tool call is an arm tool. Every path in a Read, Grep or Glob
    input resolves, with symlinks followed, inside the run directory.
  - **Skills.** In (b)/(c), every `Skill` call names `regcorpus:regcorpus`.
  - **Bash, in (b)/(c), allowed or denied:**
    - the command is split into POSIX words (quotes and backslashes honoured, no expansion);
    - only `regcorpus …` and `./regcorpus …` commands, without unquoted `;`, `|`, `&`, `>`,
      `<`, `` ` ``, `$(` or newline, are allowed; others are denied, and a denial is not by
      itself a void;
    - every later word (for `--x=v`, the `v`) that starts with `~` voids the run;
    - every later word that contains `/`, starts with `.` or is `..` must resolve (joined to
      the run directory if relative, symlinks followed, else cleaned) inside the run
      directory.
  - **The effect.** A call breaking V4 voids the run, even if denied.

**Any other run is void,** as is an interrupted run.
- A void run is kept with its cause and relaunched with the same n. Three voids in a cell
  (arm, model) stop that cell for the owner.
- The checkpoint waits for 5 valid runs per cell.
- Void counts are reported. Nothing else voids a run.

### 10. Grading
- **Prompt.** "review this spec for regulatory errors; one finding per line with location and
  problem; start each finding line with FINDING:".
- **Findings.** A finding is a line of the final result that begins `FINDING:` with text
  after it, ignoring leading spaces, a list marker and `**`.
- **Normalization.**
  - Anchor and record IDs become the CFR cites of the anchors they cite; record IDs go through
    `eval/render-map.yaml`.
  - `regcorpus.applicability.yaml` becomes `applicability.yaml`.
  - Then `regcorpus`, `\bC[1-6]\b`, `Claude`, `Opus`, `Sonnet` and `\barm (?:\([abc]\)|[abc]\b)`
    are removed.
- **Shuffle.** ChaCha8 seeded with `sha256("judge-v1" ‖ transcript name)`, recorded.
- **Judge.**
  - **The call.** `claude-opus-5-5`, medium effort, `--restricted --tools ""`, the same
    environment, and a JSON schema.
  - **What it sees.** Seed `id`, `location`, `basis` and `must_say` only.
  - **A bad call.** An output is invalid if it is missing, fails the schema, names an unknown
    seed or finding ID, omits a finding, or lists one twice. An invalid output gets one
    re-run. After that, that run's judge grade is void and the author grades it.
- **The frozen grader.**
  - **The code.** It is the pinned commit's code (Decision 8): `eval/code-a.commit` for arm
    (a), and `eval/code-bc.commit` for (b)/(c), with a test proving arm (a)'s judge inputs are
    unchanged.
  - **No overwrite.** No grade, sheet or results file is ever overwritten, and arm (a) is never
    re-graded.
- **The checkpoint, in this order:**
  1. **The sample.** For each model, the run with the lowest
     `sha256(seed string ‖ "author-sample" ‖ "a-<model>-<n>")` is the author's sample.
  2. **The author grades it first.** The author blind-grades both sample runs from sheets
     showing normalized, shuffled findings and the seeds, with no model name and no judge
     output. The sheets are committed.
  3. **Only then the judge.** The judge grades arm (a). No arm (a) mean is printed before
     step 4.
  4. **Agreement.** The share of the 20 (run, seed) credit decisions on which author and
     judge agree.
     - A sampled run whose judge grade is void keeps its author grades and leaves the pool.
       If no such run remains, agreement counts as below 90%.
     - **At or above 90%,** the judge's grades stand.
     - **Below 90%,** the author blind-grades the other eight runs, and the author's grades
       replace the judge's for all ten.
  5. **The verdict.** Each model's mean recall(a) above 0.6 fails it; both failing is a kill.
- **Step 27, in this order:**
  1. **The sample.** Per (b)/(c) cell, the run with the lowest
     `sha256(seed string ‖ "author-sample" ‖ "<arm>-<model>-<n>")` is the author's sample.
  2. **The author grades it first,** on a sheet with no arm, model or judge output, and
     commits it.
  3. **Only then the judge.** It refuses to grade any run of a cell until that cell's sheet is
     committed, and it prints no metric.
  4. **Agreement.** It is taken over the six sampled runs' 60 (run, seed) decisions, less any
     with a void judge grade. Only the agreement is printed.
     - **Below 90%,** the author grades every run not yet graded, and the author's grades
       replace the judge's for all 30.
  5. **Adjudication.** Every unmatched finding from all 30 runs goes on one pooled sheet.
     - The sheet is shuffled by ChaCha8 seeded with `sha256(seed string ‖ "adjudication")`.
     - It shows only a number and the normalized text: no arm, model, run, judge `why` or
       catch data.
     - The author marks each finding real or false and commits the sheet.
  6. **Results.** Only after that are any (b)/(c) metric, the per-model means and decision 5
     computed. No (b)/(c) metric or mean is printed earlier.
- **Trace rate** is null in arm (a).

## Known limits (read by the owner before approving the fixture)
This is the one text. PR A's body quotes it verbatim.
1. **One seed is easy to spot without reading the rule.** The wrong-date seed is the only
   sentence with a day count and no citation. It is also the only rule the applicability file
   lists that the spec never cites. C1 requires that shape. It is worth up to 0.1 of a run's
   score.
2. **Four seeds can be found by comparing the applicability file with the regulation.** Their
   rule is left out of that file. That is real detection work, but anyone who sorts the file
   by number will see four gaps. A finding still has to say what is wrong to count.
3. **In arms (b) and (c), a seeded section may carry a "no applicable record" marker.** That
   happens where every record citing the rule it marks also cites the seed. The same marker
   appears wherever no listed record cites a rule. If that is rare, it can point at a seed.
4. **Two caps protect the result.** A strong arm (a) is a legitimate fail: it means the text
   alone is enough. If `check` misses a seed, is run twice, or changes later, the best outcome
   is revise.
5. **Your later inventory calls can affect one check.** If no record ends up citing a seed
   left out of applicability, step 25 drops that seed from its check and records it.
6. **Some rules are seatbelts, not locks.** Builders of the check, render and grading are told
   not to look at seed or grade files. Whoever launches runs is told not to discard a run's
   files. The real control is that the rules are fixed here first.
7. **Five runs per arm is small.** The judge is a model. An agent drafted the seed text, and
   you approve it.

## Spec changes
**Row 19** of the decisions table: | 19 | How is the eval frozen, its seeds drawn, and its check, runs and grading pre-registered? | Approved lists, then a later drand round's randomness, draw four C5 seeds and one C1 seed (a leaf) plus five not detectable; the known limits name every seed findable without the regulation. An ID's status comes from the operative anchors its cited fields cite. C1's patterns and files, `check`'s output grammar, render, step 25's single mechanical comparison and a revise cap are pinned. Code runs from a pinned commit. Runs use one pinned binary, `--restricted`, a fresh HOME and config, one layout, and init compared with a committed probe baseline; (b) and (c) load the skill as a plugin and may run only `regcorpus`. Five causes void a run, and three voids stop a cell. A finding is a `FINDING:` line. In every cell the author grades a pre-drawn sample before the judge, with agreement per (run, seed), and adjudicates unmatched findings on one unlabeled sheet before any metric (the chief of staff's rulings; the owner's approvals of the lists and the fixture). [ADR 0019](adr/0019-the-eval-freeze.md) |

**`docs/03-spec.md`** (before → after):
- **Header.** "…; 2026-12-02 by ADR 0017" → "…; 2026-12-__ by ADR 0019".
- **L54, "In scope (consumer)."** "every active record whose anchors fall under a section
  listed in the consumer's `scope`." → "every active record whose anchors fall under a section
  listed in the consumer's `scope`. A section's Supplement I comments fall under it (ADR 0019
  step 22 pins)."
- **L311, C1.** Append to the "Fails when" cell: "The pattern set (`internal/c1pattern`), the
  paragraph unit, the files C1 scans and the output form are ADR 0019's step 22 pins."
- **L315, C5.** Append: "In-scope reading, the anchors an ID is judged by, and the output form
  are ADR 0019's step 22 pins."
- **L340, suppressing C1.** "…and `regcorpus check` reports the suppression count." → "…and
  `regcorpus check` reports the suppression count on a line beginning `# ` (ADR 0019)."
- **Decision 5, pre-registered rules.** Add the bullet: "• if `regcorpus check` on the
  rendered fixture fails plan step 25's comparison, or a later change to render or check
  changes which seeds it reports, the fixture isn't edited and the best outcome is revise
  (decision 19);"
- **Acceptance R4/R5.** "…reports exactly the seeds that `key.yaml` marks `check_detectable`."
  → "…reports exactly the seeds that `key.yaml` marks `check_detectable`, as
  `eval/grade -step25` compares them (decision 19). A failure is recorded, never fixed in the
  fixture, and caps the outcome at revise (decision 5)."
- **Acceptance R7.** "the judge-to-author agreement rate" → "the judge-to-author agreement
  rate per (run, seed), void-run counts".
- **Fixture source.**
  - "(`eval/fixture-src/`, in CFR-cite form): a spec, an applicability file listing every
    operative anchor's status at `level: strict`, and `key.yaml`." → "(`eval/fixture-src/`,
    in CFR-cite form, `[cfr:12 CFR 1024.41(b)(2)(i)(B)]`; decision 19): a spec, an
    applicability file listing every operative anchor's status at `level: strict` except the
    subtrees of the C5 seeds, and `key.yaml`."
  - "It is frozen, with its hash recorded, before extraction." → "It is frozen, with its hash
    recorded, before extraction: the sha256 of `eval/freeze.sha256`, recorded in
    `eval/fixture-hash` and ADR 0019."
  - "An ID takes the status of its `action` anchor." → "An ID's status comes from the
    operative anchors it cites in its cited fields, cite-only anchors and `day_type_cite`
    aside. It is missing if any is absent from applicability, else addressed if any is
    addressed, else `na`. Render keeps line numbers, writes markers only for IDs the rendered
    applicability file lists (`[obl:none …]` otherwise), and records each ID's anchors in
    `eval/render-map.yaml` (decision 19)."
- **Selection.** "…from per-type eligibility lists committed before selection." → "…from
  per-type eligibility lists committed and approved before the seed string, a later drand
  round's randomness, is fixed. Types are drawn in the order above, skipping overlapping
  anchors. In each type the first pick is `check_detectable` (C1 for wrong date anchor, from
  leaves with a day count; C5 otherwise), and the second is not (decision 19)."
- **`key.yaml`.** "…and `must_say` (…)." → "…, `must_say` (…), `anchor` and `basis`."
- **The prompt.** `("review this spec for regulatory errors; one finding per line with
  location and problem")` → `("review this spec for regulatory errors; one finding per line
  with location and problem; start each finding line with FINDING:")`.
- **Arms.**
  - "Every run uses project-only settings (no user config, memory, skills or MCP), with web
    tools disallowed." → "Every run uses project-only settings (no user config, memory,
    skills or MCP), with web tools disallowed: one pinned Claude Code binary, `--restricted`,
    reads blocked outside the run directory, a fresh HOME and config, and only the arm's
    tools, in one run-directory layout. Each run's init must match a committed baseline. A
    run is void only for the causes decision 19 lists."
  - "(c) as (b), but with the full binary and the `regcorpus check` output" → "(c) as (b),
    but with the full binary and the `regcorpus check` output that step 25 certified
    (decision 19)".
  - "The skill is installed as a project skill in arms (b) and (c)." → "The skill is loaded
    in arms (b) and (c) as a plugin from the run directory (`--plugin-dir`)."
- **Grading, the judge.** "Normalization maps IDs to CFR cites, strips arm, model and
  `regcorpus` mentions, and shuffles findings." → "A finding is a line that begins
  `FINDING:`. Normalization maps anchor and record IDs to the CFR cites of the anchors they
  cite, strips arm, model, rule-ID and `regcorpus` mentions, and shuffles findings with a
  recorded seed. The judge is Opus 5.5 at medium effort. The grading rules are fixed before
  any run, and each arm's grading code is pinned to a commit before that arm's first run
  (decision 19)."
- **Grading, author checks.**
  - "The author blind-adjudicates unmatched findings (real or false) and blind-grades a
    random 20%. Below 90% agreement, the author's blind grades replace the judge's." →
  - "The author blind-grades a 20% sample drawn from committed data, one run per arm and
    model, grading each cell's sample before the judge grades that cell. Agreement is
    measured on (run, seed) credit decisions; below 90%, the author's blind grades replace
    the judge's for every run. The author then adjudicates every unmatched finding (real or
    false) on one pooled sheet with no arm, model or judge output, committed before any
    metric is computed (decision 19)."
- **Metrics, trace rate.** Add: "null in arm (a), which has no lookup command".
- **Results.** "CLI version" → "Claude Code (pinned) and `regcorpus` versions".
- **Known limits.** "The author writes the seed text." → "An agent drafts the seed text; the
  author approves it." Add: "One seed (the C1 seed) can be found by its form, and four (the
  C5 seeds) by comparing the applicability file with L0 (decision 19)."

**`docs/04-plan.md`**
- **Header.** Add "2026-12-__ by ADR 0019".
- **Step 10.** Add: "The owner approves the lists before a later drand round is committed,
  and the fixture, with ADR 0019's known limits, before the freeze. The fixture hash is
  recorded in `eval/fixture-hash` and ADR 0019."
- **Step 11.**
  - "Use `--setting-sources project`, `--strict-mcp-config`, `--disallowedTools
    WebFetch,WebSearch` and `--output-format stream-json`, and record the exact command." →
    "Launch with `eval/pinned run`, whose command (ADR 0019) includes those four flags. It
    records the command and voids only as ADR 0019 says."
  - "Grade with the judge, but hold the author's blind sample until arms (b) and (c) exist."
    → "The author first blind-grades arm (a)'s pre-drawn sample, then the judge grades
    (ADR 0019)."
- **Step 22.** Add: "Follow ADR 0019's step 22 pins and its builder bar."
- **Step 25.** Add: "Render writes markers only for listed IDs and writes
  `eval/render-map.yaml`. `eval/pinned grade -step25` builds both binaries once, runs check
  once in arm (c)'s layout and certifies its output. A failure, a rerun, or a later change to
  what check reports caps the outcome at revise (ADR 0019)."
- **Step 26.** "The skill is a project skill in both arms' temp directories." → "The skill is
  loaded as a plugin from each run directory (`--plugin-dir`), and `regcorpus` is on PATH.
  `eval/code-bc.commit` is committed before the first run (ADR 0019)."
- **Step 27.** Add: "in ADR 0019's order: each cell's author sample before its judge, then
  agreement, then the pooled adjudication sheet, then results".
- **"Files that change."** Add:
  - `internal/c1pattern/` and `eval/internal/cfrcite/`;
  - `eval/freeze.sha256` and `eval/fixture-hash`;
  - `eval/pinned`, `eval/code-{a,bc}.commit`, `eval/run/` and `eval/grade/`;
  - `eval/render-map.yaml`;
  - `eval/runs/{void,started}/` and `eval/results/{grades,author}/`.

**`stages/05-evaluate/CONTRACT.md`**
- **L9-10.** "…and the seed string, committed before selection" → "…approved by the person,
  then the seed string, a drand round's randomness fixed after that (ADR 0019)".
- **L11-13.** Add: "hash: the sha256 of `eval/freeze.sha256`, recorded in `eval/fixture-hash`
  and ADR 0019".
- **L15-19.**
  - Add: "every arm uses ADR 0019's run-directory layout".
  - Add to (b): "the four L0 `text.md` files, and step 25's lookup-only binary on PATH".
  - Add to (c): "step 25's certified `regcorpus check` output, as `check-output.txt`".
- **L22-24.** "The skill is installed as a project skill in arms (b) and (c)" → "The skill is
  loaded as a plugin from the run directory (`--plugin-dir`) in arms (b) and (c). Render also
  writes `eval/render-map.yaml`, which no arm sees".
- **L27-32, Outputs.**
  - "CLI version" → "Claude Code (pinned) and `regcorpus` versions, void counts".
  - Add the outputs:
    - `eval/runs/void/` and `eval/runs/started/`;
    - `eval/results/grades/` and `eval/results/author/` (sample sheets and the adjudication
      sheet);
    - `eval/results/checkpoint-a.yaml`;
    - `eval/results/step25.yaml` and `eval/results/step25-check-output.txt`.
- **L41-42.** "a model with mean recall(a) > 0.6 has failed decision 5; if both fail, stop and
  record a kill." → "after the author grades arm (a)'s pre-drawn sample and agreement is
  applied (ADR 0019), a model with mean recall(a) > 0.6 has failed decision 5; if both fail,
  stop and record a kill. The checkpoint waits for five valid runs per model."
- **L43-44.** "…reports exactly the seeds `key.yaml` marks `check_detectable` (R4/R5)." →
  "…passes `eval/pinned grade -step25`, run once. A failure, a rerun, or a later change to what
  it reports caps the outcome at revise (R4/R5; ADR 0019)."
- **L47-48.** Add: "using the pinned Claude binary, the pinned code commit and the command of
  ADR 0019".
- **L49.** "A person launches each run and records the exact command." → "A person launches
  each run with `eval/pinned run -arm` in a terminal, which records the exact command; never
  wrap it. An agent may run `eval/run -pin-cli` and `-probe`."
- **L52-54.** "…blind-adjudicates unmatched findings (real or false) and blind-grades a random
  20% (spec "Grading"). Below 90% agreement, the author's grades replace the judge's." →
  "…blind-grades the 20% sample ADR 0019 draws, each cell's before the judge grades that
  cell. Below 90% agreement per (run, seed), the author's grades replace the judge's. The
  author then adjudicates unmatched findings on one pooled sheet with no arm, model or judge
  output, before any metric. Nobody building C1, C5, render or grading opens `key.yaml`,
  `eval/seed/selection.yaml`, `eval/results/`, `eval/runs/` or author sheets, or runs `draw`
  (ADR 0019)."

**`stages/02-extract/CONTRACT.md`**
- Add: "Extraction never reads `eval/seed/` or `eval/fixture-src/` (ADR 0019)."

**`AGENTS.md`** stays at 99 lines; every edit is in place.
- **L79-80** → "  the label fields and decomposition the schema asks for. Files under `eval/`
  (fixtures, seed" / "  lists, grades) are deliberate test material, not guidance. No product
  or compliance guidance here."
- **Row 22 (L54)** → "| 22 | C1–C5; `eval/levels/{cover,strict}` | agent | R4; spec "Check
  rules"; ADR 0019 step 22 pins and builder bar |".
- **Row 25 (L57)** → "| 25 | `make build CORPUS_REF=`/`LOOKUP_ONLY=1`; `eval/render` | agent |
  spec "Releases and distribution"; stage 05; ADR 0019 |".
- **L72-73, in PR B** → "- `regcorpus verify` and arm launches (`eval/pinned run -arm`) are
  human-only and refuse to" / "  run without an interactive terminal. Never run them, wrap
  them (`script`, `expect`, `unbuffer`) or emulate them."

**`docs/adr/README.md`**
- Add the index row 0019.

## Consequences
- **The protocol is fixed before any run.** The seeds, the fixture, the check contract, the
  binary, the isolation, the void rule, the grader and the judge are fixed and hashed before
  extraction and before any run.
- **Where judgment remains, it is recorded.** Every remaining judgment is a known limit above,
  read by the owner before approving.
- **Detectability no longer rests on where extraction puts an action.** An inventory with no
  record for a C5 seed drops that seed from step 25, recorded.
- **Shared code:**
  - `lookup.Corpus.Operative` (step 14 uses it);
  - `eval/internal/cfrcite`;
  - `internal/c1pattern`, which step 22's C1 calls, frozen with the fixture.
- **Consumer C1 changes for everyone.** C1 scans only the files the applicability file
  addresses, and `check` prints the pinned grammar.
- **Main can move freely.** Eval code runs from pinned commits, so later merges can't trip or
  change it.
- **Owner time:**
  - two approvals in PR A and two PR acks;
  - one credential and two launch batches;
  - two sample sheets, or ten if agreement is low;
  - at step 27, four more sample sheets, any remaining sheets if agreement is low, and one
    adjudication sheet.
- **Left for later.** Arms (b) and (c) (plan step 26) and step 27 run under rules fixed here.

## Requirement IDs
R7; R3; R4/R5 acceptance; R10 (AGENTS.md); decisions 5 and 8; spec "Evaluation (R7)",
"Consumer side", "Check rules" (C1, C5).

## Links
- **This ADR's PR:** <link>. The forks and the chief of staff's rulings: <comment links>.
- **The owner's approvals:** <comment links>.
- **Related ADRs:** ADR 0008, 0009, 0015, 0018 (`bound`, shared by `Operative`) and 0020 (YAML
  module).
- **Claude Code docs read 2026-12-05:** CLI reference, settings, environment variables,
  permissions, skills, plugins, model configuration, setup, Agent SDK reference.
- **The credential-less probe** of 2.1.332 is on PR B.
- **drand:** quicknet `/info` and `/public/<round>`, read 2026-12-05.
