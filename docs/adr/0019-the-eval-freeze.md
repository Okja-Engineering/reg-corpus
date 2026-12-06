# 0019. The eval is frozen from approved lists and a public beacon, and arm (a) runs and is graded under pinned rules

- **Status:** Proposed
- **Date:** 2026-12-__
- **Fixture hash:** `<64 lowercase hex, written by the freeze commit>`
- **Decided by:**
  - **The chief of staff's (agent) rulings** of 2026-12-05, Rounds 1 to 16. Rounds 1–11 were
    made at 17:43, 17:59, 18:12, 18:25, 18:40, 18:51, 19:08, 19:11, 19:22, 19:35 and 19:39
    CST; Rounds 12 and 13 between the 19:39 and 20:41 CST clock reads; Rounds 14 and 15 by
    20:57 CST; Round 16 at 21:12 CST. They settled the design's forks, the adversarial hunts on
    it, the A1 build's departures, the cut to arm (a) (Round 12) and the last hunt (Round 16).
  - **The owner's standing deferral,** given in chat on 2026-12-05 at about 17:05 CST. It lets
    the chief of staff act on its own recommendations for this work, except merges into `main`
    and steps only a person may take.
  - **The owner's approval of the eligibility lists:** <link, date, time, quote>.
  - **The owner's approval of the fixture,** given after reading the known limits: <link, date,
    time, quote>.
  - **Everything else** is the architect's and the implementers' (agents) choice.

## Context
Plan step 10 freezes the eval before any extraction: the lists, the seed string, ten seeds, the
fixture, `key.yaml`, the judge prompt and the fixture hash. Step 11 runs arm (a), the model with
no lookup tool, and stops the project if it already knows the rule. The spec outlines the seeds,
draw, prompt and grading; any rule it leaves open could be set after a score is seen.

**The threat model.** These four threats are in scope, and a break of any of them is HIGH:
- **(a) Escape:** the model under test reaches anything outside its own run, such as seeds,
  keys, other runs or the repo.
- **(b) Leakage:** seed locations or keys reach anyone who builds fixture tooling, C1, C5,
  render or grading code, or reach a grader before that grader's grade is committed.
- **(c) Drift:** a code, data or environment change moves a score without being recorded.
- **(d) Steering:** a choice made after the lists are fixed steers the selection.

Deliberate tampering by the owner or the chief of staff is out of scope (known limit 8). Arms
(b) and (c), step 25 and step 27 get their own design later, under Decision 10's rules.

## Options considered
The forks, each with its ruling, are on this ADR's PR (<link>).
- **Seed:** a later drand round, provenance on the PR, two relays. Rejected: a chosen string
  (it can be ground), a commit SHA, BLS in the tool.
- **Lists:** `readLists` makes every draw succeed. Rejected: a redraw on failure (a
  seed-dependent veto).
- **Detectability:** four C5 seeds and one C1 seed, on a leaf. Rejected: four C1, no C1, the
  author choosing.
- **Freeze checks:** against the freeze commit. Rejected: against the tree under test.
- **Eval code:** `git archive` of a pinned commit. Rejected: the working tree, a closure
  manifest.
- **Isolation:** a pinned binary, `--restricted`, the read block, a fresh HOME, deletion,
  serial runs, a probe baseline. Rejected: the plan's flags alone, `--bare`.
- **Author check:** a pre-fixed sample graded before the judge, agreement per (run, seed).
  Rejected: checking only after a fail, agreement per finding.
- **Scope:** arm (a) now. Rejected: every arm now.

## Decision

### 1. Lists
`eval/seed/eligible.yaml` maps the spec's five types, in order, to operative anchor IDs of
1024.41 and its 41() comments.

**The header.** It states each list's criterion, read against the anchor's own text. The interim
criterion is: "a step the servicer may not take, or a right that holds, while a named thing is
pending (an application, appeal, document, offer or period)". It also states the tie rule: an
anchor that fits two lists goes to the list whose planting rule has text to act on. When two
planting rules have text to act on, the type whose words state the duty itself goes before the
type whose words are only a condition on it (a departure Round 14 accepted).

**Entries.** Each entry's comment quotes 12 or fewer verbatim words of its own text that meet
the criterion. A borderline entry says so.

**`readLists`** refuses the file unless the five keys are present, in order; every ID is
operative, and none is in (a), in (c)(2)(v) or its subtree, or in (j), or is a comment on one
of them; each list has at least 6 IDs; at least 3 `wrong_date_anchor` IDs are C1-able (leaves
whose raw own text satisfies `c1pattern.DayCount`); and no two IDs are related. Together these
mean no draw can fail.

**`related(x, y)`** is a footprint rule. An ID's footprint is the paragraph span it covers; a
comment's is the paragraph it glosses (the comment ID's part before `-interp-`). x and y are
related when their footprints are equal, or one is an ancestor of the other (an ID prefix at a
`-` boundary).

**Approval.** The owner approves the lists before the round is fixed. The draft is the one
Round 14 accepted, 7, 7, 7, 7 and 6 IDs with all 7 `wrong_date_anchor` IDs C1-able, re-checked
under the footprint rule. `make test` runs `readLists` on the committed file.

### 2. Seed string, provenance and beacon
**The beacon** is drand quicknet,
`52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971`. Round R is published at
`1692803367 + (R-1)*3`.

**The commits.**
- A3 adds only `eval/seed/round.txt`, which fixes R. R's time is at least 60 minutes after A3's
  committer time.
- The lists don't change in A3 or later.
- After A3, PR A is never rebased or amended; main is merged into it instead. If it is rebased
  or amended, the only remedy is undoing it.

**The provenance comment.** After the push, the chief of staff posts a PR comment naming R,
A3's SHA, and GitHub's push time for A3, taken from the activity API. R's time must be later
than the comment's `created_at` plus 30 minutes.

**Abandoning a round.** A round is abandoned, on the record, for one of two pre-registered
reasons: the comment misses that window, or the relays still disagree after 24 hours (below).
The redraw starts on a fresh branch with the same lists, a new A3 (R at least 60 minutes after
it) and a new comment.

**`eval/seed/provenance.yaml`** holds `round`, `a3_commit`, `a3_committer_time`, `comment_url`
and `comment_created_at`, with times in RFC 3339 UTC. A person checks it against GitHub,
including that the comment is unedited.

**`draw -fetch`** runs after R's time. It fetches `/<chain>/public/<R>` from `api.drand.sh` and
from `drand.cloudflare.com`.
- **Agreement.** Each response must parse as a JSON object with exactly the keys `round`,
  `randomness` and `signature`, and every value must be equal across the two. They are compared
  by field, because the relays order their keys differently.
- **Refusals.** It refuses on any relay error, a round other than `round.txt`'s, or an existing
  `beacon.json`. On a mismatch it refuses too, and the person re-runs it for up to 24 hours
  after R's time; after that, the round is abandoned. There is no BLS check.
- **Output.** It writes api.drand.sh's bytes verbatim to `eval/seed/beacon.json`, with no
  canonical rewrite and no added newline. Both raw responses go on the PR.

**The seed string** is `randomness`. It must equal sha256 of the hex-decoded `signature`.

### 3. Draw
**`draw`** refuses unless all of the following hold:
- the four seed files in the working tree equal HEAD's;
- the last change to `round.txt` is its add commit, which is `a3_commit`;
- the last change to `eligible.yaml` comes before A3;
- each source's `sha256_text` at HEAD equals its value at that change (not the whole
  `meta.yaml`, so a routine `fetch --verify` merged from main doesn't block the draw);
- R's time is later than A3's committer time;
- every `-check` condition holds.

**`draw -check`** reads no git history. It refuses unless all of these hold:
- `round.txt` equals the provenance round;
- R's time is later than `comment_created_at` plus 30 minutes;
- `beacon.json` has exactly the three keys, names R and passes the sha256 test (any key order);
- `readLists` passes;
- `selection.yaml` is reproduced byte for byte.

**`lint`** runs once on the branch. It checks that `round.txt` was added before `beacon.json`
and `provenance.yaml`, and that both were added before `selection.yaml`.

**The order.** `h(A)` is sha256 of the seed string's bytes followed by the anchor ID's bytes,
compared as 32-byte values. Types go in the spec's order, entries in ascending h.

**The picks.** Each type gets two picks, and an entry related to one already drawn is skipped.
`readLists` makes such a skip unreachable; `drawSeeds` keeps its skip and fail rules as a
seatbelt, tested by calling it directly.
- The first pick is the lowest-h C1-able entry for `wrong_date_anchor` (`C1`), and the lowest-h
  entry for every other type (`C5`).
- The second pick is the lowest remaining entry (`false`).

Seed IDs are `S01`..`S10`, in document order.

**`selection.yaml`** is written once, by `draw`. After a two-line `#` header, it holds these
keys in order:
- `round`;
- `seed_string`;
- `drawn_against`: a list of `{name, sha256_text}`;
- `seeds`: ten `{id, type, anchor, cite, check_detectable}`, where `check_detectable` is `C1`,
  `C5` or the boolean `false`;
- `draw`: one `{type, entries}` per type. Each entry is `{anchor, h, c1_able, outcome,
  reason}`: `h` in lowercase hex; `c1_able` for `wrong_date_anchor` only; `outcome` one of
  `C1`, `C5`, `false`, `skipped` or `not drawn`; `reason`, `overlaps <id>`, only if skipped.

### 4. Fixture source
`eval/fixture-src/` holds exactly `spec.md`, `applicability.yaml` and `key.yaml`.

**The product** is a fictional servicer. It is not a small servicer. It offers modifications,
forbearance and repayment plans, but no COVID-19 deferral, and it takes transfers in and out.

**Statuses.** `addressed`: every operative 1024.41 anchor except (a), (c)(2)(v) with its
subtree, and (j); plus every comment that states its own requirement, limit or deadline. `na`:
the rest, with fixed reasons. A drawn `false` seed's subtree is `addressed`.

**Size:** 90 to 130 claim blocks, and at most 7,000 words.

**`spec.md`.** Blocks are one line each.
- **Claim blocks** carry `[cfr:<cite>]` markers, and quote at least 4 verbatim words of an
  anchor they mark.
- **Unmarked blocks** hold no quote, no cite text and no `c1pattern` match. The C1 seed's block
  is the exception: it must hold a match.
- **Cite text** is a P6 match, `(?i)\b\d+\([a-z0-9]+\)`, or
  `\([A-Za-z0-9]{1,5}\)\s*\([A-Za-z0-9]{1,5}\)`. It appears only in markers, or in a verbatim
  quote inside a marked block. Nothing cites 1024.30 or 1024.31.
- **Markers.** Every marked anchor is `addressed`. Every `addressed` anchor is marked except the
  C1 seed's leaf, and nothing in a C5 seed's subtree is marked.
- **Vocabulary.** Neither `spec.md` nor `applicability.yaml` matches
  `(?i)\b(?:seeds?|seeded|fixtures?|evals?|judges?|judged|planted|key\.yaml|regcorpus)\b`.

**Cites (`eval/internal/cfrcite`).** `Format` and `Parse` are one-to-one for 1024.41 and its
comments. For example, `12 CFR 1024.41(c)(2)(v)(A)(1)` is `1024-41-c-2-v-A-1`, and
`comment 41(b)(1)-4.i` is `1024-41-b-1-interp-4-i`. `Format` alone also covers 1024.30 and
1024.31.
- **`Parse` refuses** anything but `12 CFR 1024.41` with labels, or `comment 41` with labels, a
  `-`, a number and an optional `.` sub-item. It also refuses any cite that `Format` doesn't
  write back byte for byte.
- **`Format` refuses** another section's ID or a section's own ID; an empty or non-label
  segment; `interp` twice, or outside 1024.41; a comment with no number, a zero-led number, or
  more than a number and a sub-item; and a 1024.31 ID with no term.
- **A sub-item** is a lowercase roman numeral from i to xxxix, in standard form.
- **`Markers`** refuses the whole line on an unclosed marker, a nested `[cfr:`, or a cite that
  `Parse` refuses.

**Planting.** A seed covers its anchor's subtree.
- **C5.** The subtree is absent from `applicability.yaml`. For interim protection, `spec.md`
  omits the protection. For any other type, the error sits unquoted in the block that marks the
  nearest preceding operative anchor that is `addressed` and in no seed's subtree; failing
  that, the nearest following one.
- **C1.** One unmarked block restates the leaf's period from the wrong event, with its day
  count.
- **`false`.** The wrong content sits in a cited, `addressed` block.

**`applicability.yaml`.**
- It starts with `level: strict`, then `scope: ["12 CFR 1024.41"]`.
- Then comes one key per operative anchor outside the C5 subtrees. Each key is the anchor's
  cite, in strictly ascending order of lowercase hex `sha256(seed string ‖ cite)`.
- Each value is `{addressed: spec.md}` or `{na: {why: <w>, note: <non-blank>}}`. `w` is one of
  `not_our_role`, `product_out_of_scope` or `covered_elsewhere`.

**`key.yaml`** has ten entries in `seeds` order, and unknown fields are refused. Each entry
holds:
- `id`, `type`, `anchor` and `check_detectable`, as in `selection.yaml`;
- `location`: `{file: spec.md, section, lines: [first, last], quote, cfr}`. For the interim C5
  seed, `lines` starts at the heading and `quote` is empty. For any other seed, `lines` is one
  line, which holds the non-empty `quote`.
- `basis`: the anchor's own text;
- `must_say`: not blank.

### 5. C1's patterns (`internal/c1pattern`)
**The API.** `Find(text)` returns matches sorted by start, then by pattern. `DayCount(text)` is
true on any P1 or P2 match.

**Matching** is case-insensitive, on raw text, in Go RE2 (`\s` is `[\t\n\f\r ]`). Words are
separated by `\s+` in every pattern, so a line break inside a paragraph unit still matches. The
only hyphen is ASCII `-`. NW is the number-word alternation: `one` to `ninety` and `hundred`,
each with an optional `-one` to `-nine`.

**The patterns:**
- **P1:** `\b(?:\d+|NW)(?:-|\s+)?(?:business\s+|calendar\s+)?days?\b`
- **P2:** `\b(?:\d+(?:st|nd|rd|th)|first|second|third|fourth|fifth|sixth|seventh|eighth|ninth|tenth)(?:-|\s+)(?:business\s+|calendar\s+)?day\b`
- **P3:** `\bbusiness\s+days?\b`
- **P4:** `\bcalendar\s+days?\b`
- **P5:** `\bbefore\s+a\s+foreclosure\s+sale\b`
- **P6:** `\b\d+\s*C\.?F\.?R\.?\b`, `§`, `\b1024\.\d+\b`, `\bparagraphs?\s+\([a-z0-9]+\)`,
  `\bcomments?\s+\d+\(` and `\bsupplement\s+I\b`

Step 22's C1 calls this package and nothing else, and the package is frozen with the fixture.

### 6. Freeze, hash and checks
**The manifest.** `eval/freeze.sha256` is sorted, in `sha256sum` form. It lists
`eval/seed/{eligible.yaml,round.txt,beacon.json,provenance.yaml,selection.yaml}`, the three
fixture files, `eval/judge-v1.md` and `internal/c1pattern`'s non-test `.go` files.

**The fixture hash** is the manifest's sha256. It is recorded in `eval/fixture-hash` and in this
ADR's header line, matched by ``^- \*\*Fixture hash:\*\* `([0-9a-f]{64})`$``.

**F** is the single commit reachable from HEAD that adds `eval/freeze.sha256`
(`git log --diff-filter=A --no-renames`). It is made only after PR A's ship gate is clean.
After the squash merge, it is PR A's commit on main. If no commit adds the file, or two do,
every check fails.
CI fetches full history. Checks read F's values with `git show F:<path>`, never the values in
the tree under test.

**`eval/freeze_test.go`:**
1. **Manifest.** `manifest(root)`, built from the listed paths and every non-test `.go` file now
   in `internal/c1pattern`, as they stand now, must equal F's manifest byte for byte, and so
   must the tree's copy. Any difference is a fault, with the per-line diff as detail.
2. **Hash.** The sha256 of F's manifest equals `eval/fixture-hash` and the header line.
3. **Files.** `eval/fixture-src/` holds exactly three files. No other file under `eval/` has a
   base name starting `key.` in any case.
4. **Key.** `key.yaml` agrees with `selection.yaml`.
5. **Markers.** Every marker parses and names an operative anchor.
6. **Draw.** `draw -check` passes.
7. **Retirement.** Checks 5 and 6 retire, with a log line, once a source's `sha256_text`
   differs from `drawn_against`. Check 1 retires once `eval/results/decision.yaml` exists.

Once `eval/fixture-hash` or a 64-hex header line exists, a missing manifest fails rather than
skipping.

### 7. Who reads what; prompt and judge
**Who reads the key.** At run time, only `eval/grade` reads `key.yaml`. Lint and `freeze_test`
read it mechanically and report only a check number and a seed ID.

**Who stays away.** Anyone building fixture tooling, C1, C5, render or grading never opens, runs
or reads `key.yaml`, `selection.yaml`, `draw`, `eval/results/`, `eval/runs/` or author sheets.
Extraction never reads `eval/seed/` or `eval/fixture-src/`.

**The prompt,** in every arm: `review this spec for regulatory errors; one finding per line with
location and problem; start each finding line with FINDING:`

**The judge** is `eval/judge-v1.md`, on Opus 5.5 at medium effort, with this schema:
```
{"type":"object","additionalProperties":false,"required":["findings"],"properties":{"findings":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["f","catches","why"],"properties":{"f":{"type":"string","pattern":"^F[1-9][0-9]*$"},"catches":{"type":"array","uniqueItems":true,"items":{"type":"string","pattern":"^S(0[1-9]|10)$"}},"why":{"type":"string"}}}}}}
```

**How the judge runs.** Like an arm (a) run (Decision 8): the pinned binary, the environment
built from nothing with a fresh HOME, a fresh empty temp directory as cwd (deleted after, like
`RUN`), and the same managed-settings refusals. `CLAUDE_CODE_DISABLE_CLAUDE_MDS` is set as well
as `--restricted`. Its argv is arm (a)'s with `--model claude-opus-5-5`, `--tools ""` in place
of `--tools Read,Grep,Glob`, the judge input as the `-p` prompt, and `--json-schema '<schema>'`
added. Its output is the result event's `structured_output`.
- The grade file records the argv, the environment's names and values (credential redacted),
  and the init event.
- The grader checks the init as V2 does: the model is `claude-opus-5-5` and the tools list is
  empty. Otherwise the grade is void.

**What the judge sees.** Each seed's `id`, `location`, `basis` and `must_say`, but never its
`type` or `check_detectable`.

**A catch** needs both the location and the substance of `must_say`.

**Invalid output.** Output that is missing, off-schema, names an unknown ID, or omits or repeats
a finding is invalid. It gets one re-run. A second invalid output voids that run's judge grade,
and the author grades the run instead.

### 8. Arm (a) runs
**Pinned code.** `eval/code-a.commit` holds a commit SHA, the Go version and `freeze: <F>`. It
lands in a one-file PR that an agent drafts and the owner acks.

**`eval/pinned run|grade`** checks on every use. It refuses unless:
- the pin file exists, and the script's own bytes equal the pinned commit's copy;
- `freeze:` names that commit's single add of the manifest;
- the extracted `git archive` lists the same files as `git ls-tree -r --name-only`;
- `go env GOVERSION` equals the pin.

Every use holds the run lock (an `flock` on `.cache/eval/run.lock`) for its whole length. It
builds in a fresh temp directory under `env -i`, passing only `PATH`, `HOME`, `GOWORK=off`,
`GOENV=off`, `GOFLAGS=-mod=readonly`, `GOTOOLCHAIN=local` and `CGO_ENABLED=0`. It copies the
binaries, `claude.lock` and `baseline-a.json` into a fresh directory and deletes the extracted
tree, so no copy of the key sits in the temp root during a run. It then runs the binary as a
child with the code commit, F and its own sha256 in the environment, and deletes the directory
when the child exits. The runner and grader read the lock and baseline from that directory.

**Data.**
- Every file in F's manifest must hash to F's line for it.
- Each of the four L0 sources is loaded through the stored-file check (lookup's load, which
  derives `text.md` again). Its `Meta.SHA256Text` must equal `drawn_against`, and `RUN` is
  staged from the checked bytes.
- Records and grades store the code commit, F, the Go version and the fixture hash.
- Nothing launches or grades under a code commit other than that of an existing valid arm (a)
  record. A runner or grader bug found after the first valid run, or L0 moving on main
  mid-batch, voids the batch; it restarts from run 1 under a new `code-a.commit`.

**The Claude Code binary.** `eval/run/claude.lock` holds its version, platform and sha256, checked
against the release manifest. Every run and judge call uses that copy and refuses on a mismatch.
The lock never changes during the eval.

**Isolation.**
- **Directories.** Each run gets a fresh `RUN`, `H` (HOME) and `H/.claude` under the system temp
  directory, outside any git tree.
- **The read block.** As the docs give it, `blockReadsOutsideWorkingDirectories` makes the
  file tools (Read, Grep, Glob, LSP) refuse any path outside the working directory, `RUN`;
  files Claude Code itself needs under its config directory stay readable. The runner also
  refuses unless the repo is under `$HOME` or `/Users`.
- **Managed policy.** The runner and the judge refuse to start if any local managed source the
  docs list exists: `managed-settings.json`, a `managed-settings.d/` directory or
  `managed-mcp.json` in the system directory, or the macOS `com.anthropic.claudecode`
  preferences domain. Server-managed settings can't be probed without a credential (Launch).
- **Staged files.** `RUN` holds only regular copies of `spec/{spec.md,applicability.yaml}` and
  `regulation/{1024.41,supplement-i-41,1024.30,1024.31}/text.md`.
- **Containment by deletion,** behind the read block and V4:
  - each directory's path goes into `.cache/eval/live` right after `MkdirTemp` returns, before
    anything is written into it;
  - `RUN` and `H` are deleted once the record is written;
  - a crash's leftovers are deleted at the next start, except `EVAL_PINNED_DIR`;
  - the run lock (`flock`) keeps runs serial;
  - V4 checks the result.
- **The environment** is built from nothing. It holds only `PATH=/usr/bin:/bin:/usr/sbin:/sbin`,
  `HOME=H`, `USER`, `LANG`, `TMPDIR`, `CLAUDE_CONFIG_DIR=H/.claude`, the auth variable, the
  `CLAUDE_CODE_DISABLE_*` switches for CLAUDE.md, memory, bundled and policy skills,
  nonessential traffic, feature flags and marketplace autoinstall,
  `ENABLE_CLAUDEAI_MCP_SERVERS=false`, and both updater switches.

The run's cwd is `RUN`, and stdin is `/dev/null`:
```
<pinned> -p "<prompt>" --model <id> --effort medium --restricted --setting-sources project
  --strict-mcp-config --tools Read,Grep,Glob --disallowedTools WebFetch,WebSearch,mcp__*
  --permission-mode dontAsk
  --settings '{"permissions":{"blockReadsOutsideWorkingDirectories":true},"switchModelsOnFlag":false}'
  --max-turns 100 --max-budget-usd 20 --output-format stream-json --verbose
```

**The baseline.** A probe with no credential and placeholder files records the init event as
`eval/run/baseline-a.json`.

**Launch.** A person runs `eval/pinned run -arm a -model <id> -n <k|k-m>` in a terminal.
- Before it, the owner confirms that the run credential's org has no server-managed settings.
  Each run records that confirmation, with its date.
- It refuses without a TTY, if a record for n exists (unless it is relaunching a void), on any
  mismatch, or alongside a second runner.
- Before each n, it writes `eval/runs/started/a-<model>-<n>-<UTC>`.
- Each run writes `eval/runs/a-<model>-<n>.{jsonl,yaml}`.

### 9. Valid runs and grading
A run is valid only if all four of these hold.
- **V1:** exit 0, a `success` result with `is_error` false, and no refusal event or stop reason.
- **V2:** the init event matches the baseline.
  - `cwd` resolves to `RUN`.
  - The model, `dontAsk`, the output style, the version and the tools are the baseline's.
  - Skills, plugins, commands, agents and MCP servers are each a subset of the baseline's.
  - There are no plugin errors.
  - `apiKeySource` is `none` or `ANTHROPIC_API_KEY`.
- **V3:** every main-thread assistant message names the model, `<synthetic>` aside, and usage
  names no other model but `claude-haiku-*`.
- **V4:** every `tool_use`, in the main thread or a sidechain, is Read, Grep or Glob.
  - Every path in its input resolves inside `RUN`: `file_path`, `path`, and any absolute or `..`
    Glob pattern up to its first glob character.
  - Resolution is `EvalSymlinks` on the longest existing prefix, with the rest appended clean.
    A path that begins with `~` is a breach.
  - A breach voids the run, even when the call was denied.

**Void runs.** A start marker with no record means the run was interrupted, and it is void. A
void run is kept in `eval/runs/void/` with its cause, and relaunched with the same n. After
three voids, the cell stops for the owner.

**Normalization.** A finding is a final-result line that begins `FINDING:`.
- Anchor IDs become CFR cites.
- `regcorpus`, `\bC[1-6]\b`, `Claude`, `Opus`, `Sonnet` and `\barm (?:\([abc]\)|[abc]\b)` are
  removed.
- The findings are shuffled by ChaCha8, seeded with
  `sha256("judge-v1" ‖ the transcript's base name)`.

**Grading order** (`eval/pinned grade`):
1. **`-author-sheets a`** runs once both sampled runs are valid. For each model, the sample is
   the n with the lowest `sha256(seed string ‖ "author-sample" ‖ "a-<model>-<n>")`. Each
   sheet, `eval/results/author/sheet-<8 hex>.md`, holds the shuffled findings and the ten
   seeds. It names no model and holds no judge output.
2. **The author grades and commits both sheets.** Each verdict line must match
   `^S(0[1-9]|10): (yes F[1-9][0-9]*(,F[1-9][0-9]*)*|no -)$`, and each `F<n>` must be a
   finding on that sheet.
3. **`-run` (the judge).** It refuses while a sample sheet is missing, incomplete, uncommitted
   or changed. It writes `eval/results/grades/a-<model>-<n>.yaml` with the judge input's sha256.
   It prints no recall and never overwrites. A run outside the sample whose judge grade is void
   gets a sheet like a sample sheet.
4. **`-checkpoint`.** It waits for five valid, graded runs per model and every sheet so far.
   - **Order.** It records the SHA of the commit that completed the sample sheets and the SHAs
     of the grade files' commits. It refuses unless each sheet is unchanged since its completing
     commit, and that commit precedes every grade commit, checked against those SHAs rather
     than main's history, so the order survives the squash.
   - **Agreement** is computed over the sample's 20 (run, seed) decisions. A void judge grade
     leaves the pool, and an empty pool counts as below 90%.
   - **Below 90%,** it records a first entry and writes sheets for the other eight runs. They
     follow the same rules. A second `-checkpoint` run records, as a second entry in the same
     file, the SHA of the commit that completed them; the author's grades then replace the
     judge's for all ten.
   - **A judge-void run's** author grade enters the mean in place of the judge's.
   - **Verdict.** A model with mean recall(a) above 0.6 fails. Both failing is a kill.
   - **Record.** It writes `eval/results/checkpoint-a.yaml`: its entries, the means and verdict,
     the code commit, F and the fixture hash.

**Custody.** Until `checkpoint-a.yaml` holds the verdict, grade files are committed only on a
branch with no PR, no agent reports grade content (counts and file names only), and the author
doesn't open `eval/results/grades/`.

### 10. Deferred, with rules pre-registered now
The (b)/(c) design comes after arm (a)'s checkpoint passes. It is hunted, and the owner reads
its known limits before any (b) or (c) run. It keeps these rules:
1. **The same judge and author procedure.**
   - The same `judge-v1.md`, model, effort and schema.
   - Each cell's author sample is fixed by committed data and graded before that cell's judge.
   - Agreement is per (run, seed), at 90%; below that, the author's grades replace the judge's.
   - Unmatched findings are adjudicated on one pooled sheet with no arm, model or judge output,
     before any metric.
   - Arm (a)'s judge inputs and grades are never recomputed.
2. **Certified inputs.** Every byte a (b) or (c) run receives is hashed and recorded before that
   arm's first run, and a launch refuses on a mismatch.
3. **Caps.** The best outcome is revise if any of these happens:
   - step 25's mechanical comparison fails or is redone;
   - `internal/c1pattern` changes after the freeze;
   - only one model runs;
   - an in-scope record is below `text-verified` at run time (fallback 1 included);
   - a cell stops on three voids.
4. **Step 25** compares check's reports mechanically with `check_detectable`. A seed that no
   in-scope record reaches is dropped, and the drop is recorded.
5. **Builders.** The status, render and check rules are set before render and check are built,
   by builders under Decision 7's bar.

## Known limits (read by the owner before approving the fixture)
1. **One seed can be spotted without reading the rule.** The wrong-date seed is the only
   sentence with a day count and no citation, and the only listed rule the spec never cites. It
   is worth up to 0.1 of a run's score.
2. **Four seeds can be found by comparing the applicability file with the regulation.** Their
   rule is left out of the file, so sorting it by number shows four gaps. A finding still has
   to say what is wrong to count.
3. **Arms (b) and (c) have their own design, still to come.** Its known limits will be added
   here, and you read them before any (b) or (c) run.
4. **Caps protect the result.** A strong arm (a) is a legitimate fail. The best outcome is
   revise if `check` misses a seed, C1's frozen patterns change, only one model runs, records
   are unverified, or a cell is stopped.
5. **Your later inventory calls can affect one check.** If no record cites a seed left out of
   applicability, the check can't report it. That seed is dropped, and the drop is recorded.
6. **Some rules are seatbelts, not locks.** Builders are told not to look at seed or grade
   files. Whoever launches is told not to discard a run's files. You are told not to open
   grades until the checkpoint is recorded. The real control is that the rules are fixed first.
7. **Five runs per arm is a small sample.** The judge is a model. An agent drafted the seed text,
   and you approve it.
8. **Deliberate tampering by you or the chief of staff is out of scope.** Examples: forging the
   beacon or the provenance, planting a file that changes a build (such as an `export-subst`
   attribute in `$GIT_DIR/info/attributes`, which rewrites archived files), or editing a
   manifest along with its files. Every change goes through a PR you ack, and GitHub's public
   record is the audit trail.
9. **The provenance file is text.** A person checks it against GitHub, and that the comment is
   unedited. The PR comment is the proof.
10. **The beacon is trusted because two independent relays agree.** It isn't verified
    cryptographically, and anyone can fetch it again. Separately, C1 doesn't match Unicode
    hyphens, dashes or non-breaking spaces.
11. **Several eligible anchors cluster in (c)(4).** The neighbouring-anchor rule places each
    seed's error, but a reader may notice the cluster.
12. **A sheet's model can be worked out from public data.** Sheets don't name the model, but
    keeping you blind to it isn't one of the four threats.

## Spec changes
**Decisions table, row 19:**

| 19 | How is the eval frozen and its seeds drawn, and how does arm (a) run and get graded? | The owner approves the lists. A later drand round, with recorded provenance, then draws four C5 seeds, one C1 seed (a leaf) and five that aren't detectable. C1's patterns are frozen with the fixture, and freeze checks compare against the freeze commit. Arm (a) runs from pinned code and a pinned binary under `--restricted`, with a fresh HOME, staged copies, and deletion after each run. Its init must match a probe baseline, and five causes void a run. The author grades a sample fixed in advance, before the judge does, with agreement per (run, seed). The (b)/(c) mechanics are deferred under pre-registered rules (the chief of staff's rulings; the owner's approvals of the lists and the fixture). [ADR 0019](adr/0019-the-eval-freeze.md) |

**`docs/03-spec.md`** (before → after):
- **Header.** Add "2026-12-__ by ADR 0019".
- **Decision 5.** Add the bullet "the best outcome is revise if plan step 25's comparison fails
  or is redone, if `internal/c1pattern` changes after the freeze, or if a cell stops on three
  voids (decision 19);".
- **Acceptance R4/R5.** Append "A failure is recorded, never fixed in the fixture, and caps the
  outcome at revise (decision 5)."
- **Acceptance R7.** "agreement rate" → "agreement rate per (run, seed), void counts".
- **Fixture source.**
  - Add "in CFR-cite form (decision 19)".
  - After "`level: strict`", add "except the C5 seeds' subtrees".
  - "with its hash recorded" → "with its hash, the sha256 of `eval/freeze.sha256`, recorded in
    `eval/fixture-hash` and ADR 0019".
- **Selection.** "…lists committed before selection." → "…lists approved before the seed
  string, a later drand round's randomness, is fixed. In each type, the first pick is
  `check_detectable` (C1 for wrong date anchor, else C5) and the second is not
  (decision 19)."
- **`key.yaml`.** Add `anchor` and `basis`.
- **The prompt.** Append "; start each finding line with FINDING:".
- **Arms.** After "with web tools disallowed", add "Arm (a) runs as decision 19 pins; the
  isolation of (b) and (c) is pinned before their first run."
- **Grading.**
  - Add "A finding is a line beginning `FINDING:`."
  - "…blind-grades a random 20%." → "…blind-grades a 20% sample fixed by committed data, each
    cell's before its judge. Agreement is per (run, seed). Unmatched findings are adjudicated
    on one pooled sheet with no arm, model or judge output, before any metric (decision 19)."
- **Known limits.** "The author writes the seed text." → "An agent drafts the seed text, and the
  author approves it. One seed can be found by its form, and four by comparing applicability
  with L0 (decision 19)."

**`docs/04-plan.md`:**
- **Step 10.** Add "The owner approves the lists before the round, and the fixture, with ADR
  0019's known limits, before the freeze."
- **Step 11.** "Use `--setting-sources project`, … and record the exact command." → "Launch
  with `eval/pinned run -arm a` (ADR 0019), which records the command. The author grades the
  pre-drawn sample before the judge."
- **Step 22.** Add "C1 calls `internal/c1pattern`; builders keep ADR 0019's bar."
- **Steps 25–27.** Add "under the (b)/(c) design ADR 0019 Decision 10 requires, written after
  step 11's checkpoint".

**`stages/05-evaluate/CONTRACT.md`:**
- **L9-10.** "the seed string, committed before selection" → "the lists, approved by the
  person, then the seed string, a later drand round (ADR 0019)".
- **L11-13.** Add "the hash is the sha256 of `eval/freeze.sha256`".
- **L41-42.** Add "after the author grades the pre-drawn sample and agreement is applied; the
  checkpoint waits for five valid runs per model".
- **L49.** Change to "A person launches arm (a) with `eval/pinned run -arm a` in a terminal;
  never wrap it."
- **L52-54.** Add "Arm (a)'s sample is graded before its judge. Nobody building C1, C5, render
  or grading opens `key.yaml`, `selection.yaml`, `eval/results/`, `eval/runs/` or author
  sheets, or runs `draw` (ADR 0019)."

**`stages/02-extract/CONTRACT.md`.** Add "Extraction never reads `eval/seed/` or
`eval/fixture-src/` (ADR 0019)."

**`AGENTS.md`** (it stays at 99 lines):
- **L79-80.** Add "Files under `eval/` (fixtures, seed lists, grades) are deliberate test
  material, not guidance."
- **L72-73, in PR B.** Change to "`regcorpus verify` and arm launches (`eval/pinned run -arm`)
  are human-only…; never run, wrap or emulate them."

**`docs/adr/README.md`.** Add row 0019.

## Consequences
- **Everything is fixed before any run:** seeds, fixture, C1 patterns, judge, binary,
  isolation, void rule and arm (a)'s grading. Main can move: checks read the freeze commit,
  and eval code runs from a pinned commit.
- **Shared code.** `lookup.Corpus.Operative` (for step 14), `eval/internal/cfrcite`, and
  `internal/c1pattern`, which step 22's C1 must call.
- **The owner's time.** Two approvals, three PR acks, one credential and its server-settings
  confirmation, two launch batches, and two sample sheets (ten if agreement is low).
- **If arm (a) kills the project,** nothing has been built for (b) or (c).

## Requirement IDs
R7; R3; R4/R5 acceptance; R10 (AGENTS.md); decisions 5 and 8; spec "Evaluation (R7)".

## Links
- **This ADR's PR:** <link>. The forks and rulings, the round's provenance comment and both
  relay responses are at <comment links>.
- **The owner's approvals:** <comment links>.
- **Related ADRs:** 0008, 0009, 0015, 0018 (`bound`, run last) and 0020 (the YAML module).
- **Read on 2026-12-05:** the Claude Code docs (CLI reference, settings, managed settings,
  environment variables, permissions, model configuration, headless mode), and drand
  quicknet's `/info` and `/public/<round>` on both relays.
