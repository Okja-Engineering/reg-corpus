# Plan: regulatory corpus, phase 1

- **Author:** Matt
- **Status:** draft, revised after adversarial review 2026-11-21
- **Date:** 2026-11-21
- **Amended:** 2026-11-22 by ADRs 0007, 0010, 0011 and 0012; 2026-11-24 by ADR 0013; 2026-11-25 by ADR 0014; 2026-11-26 by ADR 0015; 2026-11-29 by ADR 0016; 2026-12-02 by ADR 0017; 2026-12-05 by ADRs 0018 and 0020; 2026-12-06 by ADRs 0021, 0022 and 0023
- **Spec:** `docs/03-spec.md`
- **Appetite:** four weekends plus the following week as buffer; decision by 2026-12-20

**Stack:**
- Go: one CLI, `regcorpus`
- Dependencies: `go.yaml.in/yaml/v3` (the maintained continuation of `gopkg.in/yaml.v3`; ADR 0020) and `golang.org/x/text/unicode/norm`
- Git and GitHub; the gate is CI's `C6 gate` check, once `main`'s branch protection requires it (step 1), and the pre-commit hook plus the R11 agent guard are seatbelts (ADR 0007)

## Files that change
New repo `regcorpus/`:
```
AGENTS.md                         # walk test: layout, stages, rules (R10)
.claude/settings.json             # R11: deny agent writes to registry/**, .githooks, .claude; block --no-verify and `regcorpus verify`
stages/0{1..5}-*/CONTRACT.md      # fetch-parse, extract, verify, release, evaluate
stages/02-extract/units.yaml      # extraction units; every operative anchor exactly once (R2a)
stages/02-extract/golden/         # six hand-verified shape records (R2a)
stages/02-extract/run.sh          # the driver: one claude call per unit, one repair (ADR 0023)
stages/02-extract/output.schema.json # the shape of one call's output (ADR 0023)
stages/02-extract/extracted.yaml  # the manifest: a line per unit, IDs and codes only (ADR 0023)
prompts/extract-v1.md             # versioned extraction prompt
staging/                          # model-proposed records at `fetched`
skill/regcorpus/SKILL.md          # agent skill, no rule content (R9)
go.mod
Makefile                          # setup, build (CORPUS_REF, LOOKUP_ONLY), test, check, negative, levels, release
.githooks/pre-commit              # per-commit C6 (a seatbelt)
.github/workflows/c6.yml          # the C6 gate (ADR 0007): .github/c6.sh runs C6 with the checker .githooks/build-checker.sh builds
cmd/regcorpus/main.go             # fetch, meta, parse, check, extract, inventory, verify, upgrade, release, show, text, topics, version
internal/sink/                    # stdout and stderr: every line regcorpus writes, control characters and line separators escaped (ADR 0014)
internal/ecfr/                    # versioner and govinfo client; full/{date} XML; fetch (--verify, --latest), meta set, parse and text's handler
internal/govinfo/                 # the govinfo 2026 granule: its checks, the layout rule, heading and paragraphs (ADR 0014); Supplement I's, sliced to its 41() comments (ADR 0016)
internal/meta/                    # meta.yaml schema: strict parse and render (ADR 0010)
internal/l0/                      # stored L0 files: store once, the stored-state check, meta.yaml updates (ADR 0010), derived files (ADR 0013)
internal/parse/                   # deterministic label state machine: XML → tree.json (R1a)
internal/anchors/                 # tree → anchors, text.md, normalization, per-node hashes, the operative test, joins (ADR 0013)
internal/lookup/                  # show, text, topics; the anchor resolver (ADR 0015)
internal/registry/                # record, anchor-rule, inventory types; schema validation; problem codes, the verify.log reader and the staged-file rule (ADR 0021); the YAML renderers and the blind sample (ADR 0022)
internal/verify/                  # stage 03's person-run writers, the only code that writes under registry/: interactive verification, verify.log (its line type: internal/registry, step 13; ADR 0020), and inventory --init (ADR 0022)
internal/units/                   # units.yaml and the extraction manifest: their schemas, the unit rule and its invariants (ADR 0023)
internal/extract/                 # regcorpus extract --input, --stage, --template; NameFor; the golden records' check (ADR 0023)
internal/check/                   # C1–C5 (consumer), C6 per-commit and --complete (corpus)
internal/release/                 # VERSION, CHANGES.json, embedded snapshot
sources/ecfr/title-12/1024.41/    # raw/<date>.xml, tree.json, text.md, meta.yaml, overrides.yaml (if needed)
sources/ecfr/title-12/supplement-i/41/   # whole raw appendix; 41() slice tree/text/meta
sources/ecfr/title-12/{1024.30,1024.31}/ # cite-only L0
registry/records/RX-41-*.yaml     # text-verified only
registry/verify.log               # append-only; written only by `regcorpus verify`
registry/inventory/1024.41.yaml   # every operative anchor: `na` and `reviewed`; mappings derived
registry/topics.yaml              # hand-built term → IDs index
eval/seed/                        # eligibility lists, seed string, selection output
eval/fixture-src/                 # CFR-cite fixture + key.yaml (frozen before extraction)
eval/render/                      # fixture-src → fixture mapper
eval/fixture/                     # ID form; lock pinned to a corpus commit
eval/judge-v1.md                  # committed judge prompt
eval/runs/<arm>-<model>-<n>.jsonl # stream-json transcripts
eval/negative/{C1,C5,C6}/         # (C2–C4 after accept)
eval/levels/{cover,strict}/       # (read, cite after accept)
eval/walk/  eval/guard/           # walk-test and agent-guard transcripts
eval/results/<YYYY-MM-DD>.yaml    # 30 graded runs + decision
VERSION  CHANGES.json             # after accept
```

**Upstream calls** (no API key; run on your machine, because these hosts are blocked from the cloud workspace):
- **eCFR version lists:** `versions/title-12.json?section=1024.41`, and the same for `?part=1024&appendix=Supplement I to Part 1024`.
- **eCFR text:** `full/{date}/title-12.xml?part=1024&section=<section>`, or for Supplement I `?part=1024&appendix=Supplement I to Part 1024` (ADR 0016). Send gzip and decode as UTF-8.
- **Federal Register:** `documents/{doc}.json` for the effective date and the amending document; for 1024.41, 1024.30 and 1024.31, `version_fr_citations` records the amendment page the stored XML's `<CITA>` cites (ADR 0011), and for Supplement I, by the same rule, the page the appendix's `<CITA>` cites for the stored appendix version (ADR 0016).
- **govinfo:** the CFR 2026 annual edition, for `verified_on`: `link/cfr/12/<part>?link-type=xml&sectionnum=<n>&year=2026`, which redirects on govinfo's host to the section's granule XML (ADR 0014); Supplement I's granule, by its package path, `/content/pkg/CFR-2026-title12-vol8/xml/CFR-2026-title12-vol8-part1024-appI.xml` (ADR 0016).

**Decision-critical path:** L0 → fixture freeze → arm (a) → extraction → verification → C5/C6 + C1 → skill → render → arms (b)/(c) → decision. Off-path work waits for "accept": the read and cite level fixtures, `upgrade`, release tagging, C2–C4 negatives and `init`.

## Order of work
### Weekend 1 (Nov 21–22): 1024.41 L0
1. Init the repo, the Go module and the Makefile, and run `make setup` (sets `core.hooksPath`). Write `AGENTS.md`, the five `stages/*/CONTRACT.md` files and `.claude/settings.json` (R11) first. Add the CI gate, `.github/workflows/c6.yml` (ADR 0007). The owner then sets branch protection on `main` to require the `C6 gate` check and up-to-date branches (a person's step); CI is the gate only from then.
2. `internal/ecfr`: fetch the version lists and point-in-time XML for 1024.41, 1024.30 and 1024.31, and store the raw XML untouched.
3. **Version-date question:**
   - Fetch 1024.41 at 2025-05-15, 2025-05-16 and 2025-07-15, and diff them.
   - Record what changed on each date.
   - Set `version_effective_date` and `version_fr_citations` from what the diff shows, with `regcorpus meta set`. Set both for 1024.30 and 1024.31 too, each from the change that produced its stored version (ADRs 0010, 0011).
4. **`internal/parse` (R1a).** Write the golden tests before the code, built from the fetched XML only (CFPB pages still show removed 41(f)(3) comments). The goldens cover:
   - letter (i) after (h), and roman (i)
   - the duplicative-requests paragraph
   - the heading-dash chained label (b)(2)(i)(B)
   - (c)(2)(iv) and (f)(1)(i)
   - the italic level: (c)(2)(v)(A)(*1*) and (c)(4)(ii)(B)(*2*)
   - a cross-reference sentence that must not split
   - a corrupted-sequence fixture that must fail

   Then the parser itself:
   - **Label position:** a label counts only in a paragraph's lead: at the start of `<P>`, right after a heading past the dash or space that ends it, or right after another lead label; the lead ends at the first other text (ADR 0012).
   - **State machine:** a stack of levels, each holding its last sibling label.
   - **The (i)/(v)/(x) rule:** it's a letter only when the last letter-level sibling directly precedes it; when it could be either, the next label decides, and with no next label, or one placed after neither reading, the parse fails (ADR 0012).
   - **Fail loudly:** exit non-zero with the XML location; fix source defects only through `overrides.yaml`.
5. `internal/anchors` and `regcorpus parse`, offline from the stored raw XML (ADR 0013):
   - Generate `text.md` from the tree: the section (or Supplement I's 41() slice, ADR 0016) as it reads, verbatim.
   - Normalize the text, and write a per-node `sha256` of normalized own text into `tree.json` (each anchor's node; a Supplement I comment heading and 1024.31's introductory paragraph have none, ADRs 0016 and 0017).
   - Set `sha256_text` in `meta.yaml` through `internal/l0`, keeping the other fields but `verified_on`, which, if present, a new `sha256_text` or a date not bound to `sha256_text` sets to `null`, and a `verified_sha256_text` beside a date so set to `null` or beside no date, which it removes (ADRs 0010, 0015 and 0018).
   - A heading's "—" or space left at the end of a parent's own text doesn't count in the operative-anchor test and does count in the per-node hash; a multi-anchor cite joins own texts with nothing inside a `<P>` and one space between `<P>`s (spec decision 13).
   - Write 1024.41's files; Supplement I's are step 8's, 1024.30's and 1024.31's step 9's.
6. `regcorpus fetch --verify`: compare the version date, tree, `sha256_text` and citation note (ADR 0018), recording `sha256_raw` as information only. Then compare the normalized text to the govinfo CFR 2026 edition and set `verified_on`. Add `regcorpus fetch --latest` (R1b).
   - A version is its date plus its normalized text: the tree's node paths in order, each node's `sha256` (a Supplement I comment heading or 1024.31's introductory paragraph, which have none, by the `sha256` of its own text; ADRs 0016 and 0017), and `sha256_text` (spec decision 14).
   - govinfo's granule, its layout deleted (each line break and up to 12 spaces after it), must hash to `sha256_text`; `verified_on` is the UTC date of the matching run that bound it, written with `verified_sha256_text` and kept while the two bind it to `sha256_text`, `null` on a mismatch (ADR 0018).
   - `--verify` covers 1024.41; Supplement I is step 8's, 1024.30 and 1024.31 step 9's. `--latest` covers all three, checks each one's raw root (ADR 0018), writes nothing, and exits 1 when eCFR's latest version is newer or older than the stored one, or removed the section; step 8 adds Supplement I, whose newer latest version, if it removed nothing, exits 1 when it is dated after the date eCFR is up to date as of, its fetched XML doesn't build, or its 41() slice has another `sha256_text` than the stored one, and is information when that slice has the stored one (ADR 0016).
7. `regcorpus text [--json] <anchor>` (ADR 0015): one anchor's own text, verbatim, its `sha256`, its children's anchor IDs and its source's `meta.yaml`, offline, from the source's stored files, derived again from its raw XML as `fetch --verify` does; exact, case-sensitive anchor IDs. 1024.41's anchors resolve; 1024.30's and 1024.31's are step 9's, Supplement I's step 8's, which adds a `comments:` line to 1024.41's and, for a paragraph of 1024.41, or a comment or sub-item on it, reads and checks the other of the two sources the same way too (ADR 0016).

### Weekend 2 (Nov 28–29): rest of L0, eval freeze, early arm (a), schema, start extraction
8. **Supplement I** (ADR 0016): fetch the whole appendix and set its version fields; parse it and slice out the 41() comments; `text`, both halves of `fetch --verify` and `fetch --latest`'s slice clause cover them.
   - Headings must resolve to a regulation anchor, and may skip.
   - Comments number "1." then "i.".
   - Goldens: 41(b)(2)(i)-1, 41(c)(3)(i)-3, and a skipped heading.
9. 1024.30 and 1024.31 as cite-only L0 (ADR 0017): `parse`, `text` and both halves of `fetch --verify` cover them. Definitions are anchored by term, with a `1024-31-day` golden.
   - The source table reads 1024.31 as definitions: its first paragraph must be its introductory paragraph, which is in the tree but no anchor; each other unlabeled paragraph is a term in one `<I>`, then "means " or "has the meaning "; a labeled paragraph under a definition is anchored by the definition's ID and its labels.
   - Goldens: all 23 of 1024.31's IDs and 1024.30's tree, hashed by an independent oracle; both govinfo granules committed as test fixtures.
10. **Freeze the eval, before any extraction:**
    - Commit the per-type eligibility lists and the seed string, then select the 10 seeds.
    - Write `eval/fixture-src/` and `key.yaml` (with `must_say` and `check_detectable` for each seed) and `eval/judge-v1.md`.
    - Commit, and record the fixture hash.
11. **Arm (a), early:** 5 runs × 2 models, each in its own temp directory. Use `--setting-sources project`, `--strict-mcp-config`, `--disallowedTools WebFetch,WebSearch` and `--output-format stream-json`, and record the exact command. Grade with the judge, but hold the author's blind sample until arms (b) and (c) exist.
    - **Checkpoint:** a model with mean recall(a) > 0.6 has failed decision 5. If both models fail, stop: keep L0 and record a kill.
12. `internal/registry`: types for the new schema, plus the enums, including `verification.level`, `method`, `bound` and `combine`. Strict parsing from bytes, closed enums, the cited-field and simple-term iterators and the list of anchors a record cites, a record's JSON form and the inventory types; no command, and no change to C6 until step 13 (ADR 0020).
13. C6, split into per-commit and `--complete`, with `check --staging` and its duplicate rule (ADR 0021). The pre-commit hook runs per-commit only, so incomplete work can still be committed: per-commit checks a proposal's structure, `check --staging` its content.
14. `regcorpus inventory --init`: list every operative anchor with an empty entry. One file per inventoried section, its comments included; never overwritten (ADR 0022).
15. `regcorpus show` (and `--staging`). The record as canonical YAML, its anchors' text, the active anchor rules that apply; `--staging` prints nothing until the blind sample is re-derived (ADR 0022).
16. Write `prompts/extract-v1.md`, `units.yaml` and the six golden records (hand-written, `prompt_version: manual`); `regcorpus extract --input`, `--stage`, `--template`, `--pending` and `--total`, `stages/02-extract/run.sh` and the manifest; `C6 extraction` in `check --staging`; the goldens staged before extraction (ADR 0023).

### Weekend 3 (Dec 5–6): commentary, verification, topics, walk test
17. Extraction: one `run.sh` pass over all 69 units of `units.yaml`, the regulation's and the 41() commentary's together, one unit per call, with records kept in `staging/` (ADR 0023). Cross-referenced text is already part of each unit's input, so no separate cross-reference pass is needed. Write the anchor rules by hand ((c)(2)(iv) and (b)(3)), with `prompt_version: manual`: (c)(2)(iv) after the blind phase ends; (b)(3) is a golden (ADR 0023).
18. **Walk test (R10),** run while staged records exist, after step 19 merges (ADR 0023). Save the transcript and the corpus commit to `eval/walk/`.
19. **Verification, through `regcorpus verify` only:**
    - The first `verify` run draws the blind sample, the ceil(10%) of the proposal set, but records written by hand, with the lowest `sha256(id)`, and writes it to `verify.log` as one line; nothing draws it again (ADR 0022). Re-derive their fields from the text **before** opening each proposal (`method: blind_rederive`). `verify` logs each blind re-derivation's verdict, `agree` or `disagree`, on its `verify.log` line, the proposal accepted or rejected, and `check --complete` reports the disagreement rate from those lines (ADR 0020).
    - Verify the rest with `proposal_review`.
    - Sign off `reviewed` for every inventory anchor.
20. `topics.yaml` and `regcorpus topics`. Topic completeness is checked by `--complete`; step 20 builds both topic rules (ADR 0021).
21. **Agent-guard check (R11):** in a Claude Code session, try `--no-verify`, an edit under `registry/`, and `regcorpus verify`. Save the transcript to `eval/guard/`.

### Weekend 4 (Dec 12–13): consumer checks, arms (b) and (c), decision
22. C1–C5, the `cover` and `strict` levels, the C1 non-empty-reason rule, and the C5 counts. Add `eval/levels/{cover,strict}`.
23. The skill, and the 8-word skill check in C6.
24. Negatives for C1, C5 and C6, run with `make negative`.
25. `make build CORPUS_REF=<commit>` and `make build LOOKUP_ONLY=1`. Run `eval/render`, pin `eval/fixture/regcorpus.lock` to the commit, and confirm that `regcorpus check` on the fixture reports exactly the `check_detectable` seeds.
26. Arms (b) and (c): 5 runs × 2 models each, with the same isolation as step 11. The skill is a project skill in both arms' temp directories.
27. **Grade all 30 runs:**
    - the judge, on normalized and shuffled outputs
    - the author's blind adjudication of unmatched findings, and the 20% blind sample
    - metrics, the results file, decision 5, and accept / revise / kill

### Buffer and fallbacks
- **Buffer:** Dec 14–19, weekday evenings.
- **Fallback 1:** if verification isn't done by Dec 18, run arms (b) and (c) with unverified records rendered from `staging/`, and flag that in the results. The best outcome is then revise.
- **Fallback 2:** if time forces one model, run Opus only. The best outcome is then revise.
- **Decision** by Dec 20.

**Checkpoints:**
- **End of weekend 2:** if the steps on the decision-critical path aren't done, move steps 14–16 into weekend 3. Steps 10–11 are never cut.
- **End of weekend 3:** if verification won't finish by Dec 13, move step 21 to the buffer, then apply fallback 1.

**After accept (outside the appetite):**
- the `eval/levels/{read,cite}` fixtures and `upgrade`
- `regcorpus release` and the `v0.1.0` tag
- C2–C4 negatives, and re-pinning the fixture to the tag
- `regcorpus init`

## Risks
| Risk | Effect | Mitigation |
|---|---|---|
| eCFR XML doesn't tag paragraph depth; labels like (i) are ambiguous; cross-references contain labels | Wrong anchors poison every cite | Deterministic parser; labels recognized only by position; an (i), (v) or (x) that could be either decided by the next label; goldens written before the code, from the XML; fail on any sequence break (ADR 0012) |
| A source defect blocks the parser | Weekend 1 stalls | A reviewed `overrides.yaml` entry, never a parser hack |
| Supplement I's structure differs from the regulation's | Comment anchors wrong or missing | Inspect the raw XML first; goldens on known comments and a skipped heading |
| Extraction misses or duplicates duties (~90% first-pass recall is typical) | Omissions inside the corpus | Subtree units with cross-references included; inventory at operative anchors; `reviewed` sign-off; dedup in `check --staging` |
| Self-verification bias (one person proposes, verifies, seeds and grades) | "Verified" overstates accuracy; the eval is inflated | Blind re-derive sample with a measured disagreement rate; random seed selection from committed lists; fixture frozen before extraction; committed judge prompt; blind author sample; precision bar |
| The early arm (a) is too strong | Margin unreachable | Pre-registered as a fail for that model; stop if both fail (step 11) |
| Weekend 2 is Thanksgiving | Lost time | Steps 10–11 are fixed; 14–16 can slip to weekend 3 |
| Full verification overruns | Decision slips | Buffer evenings, then fallback 1 (which caps the outcome at revise), never an undefined outcome |
| An agent bypasses the git hook or edits `registry/` | Unverified content lands | R11 guard; `verify` needs a terminal; `verify.log` checked by C6, which CI also runs, so a bypassed hook doesn't skip it once `main`'s branch protection requires the `C6 gate` check (ADR 0007); C6 can't tell who wrote a record |
| eCFR, govinfo and the Federal Register API are blocked from the cloud workspace | Cloud agents can't fetch | Fetch steps run on your machine; later steps work offline from committed XML |

## Proof
| Acceptance (spec) | Command | Evidence |
|---|---|---|
| R1 | `regcorpus fetch --verify` | Exit 0; tree, normalized hash and citation note match; `verified_on` set with `verified_sha256_text`; output saved |
| R1a | `make test` | All goldens pass; the corrupted fixture exits non-zero with the XML location |
| R1b | `regcorpus fetch --latest` (live, and on a stale fixture) | Exit 0 live; non-zero on the stale fixture |
| R2/R3 | `regcorpus check --corpus --complete` | Exit 0; 100% of operative anchors cited or `na`, and `reviewed`; every record `text-verified` with a `verify.log` line; blind re-derive rate reported |
| R2a | `regcorpus check --staging` on a bad quote and on a duplicate | Non-zero exit for each; every record names its prompt version |
| R4/R5 | `regcorpus check` in `eval/levels/strict` and in `eval/fixture`; `make negative` | Exit 0 on strict; on the fixture, non-zero, reporting exactly the `check_detectable` seeds; each negative exits non-zero with its rule ID |
| R7 | `eval/results/<date>.yaml` | 30 runs, each with model ID, arm, command, transcript, recall, precision and trace rate; judge-to-author agreement; decision 5 per model; the final decision |
| R8 | `regcorpus show RX-41-ACK-01`; `regcorpus topics acknowledgment`; `regcorpus topics xyz`; `regcorpus text 1024-41-b-2-i-B`; `regcorpus text 1024-41-z` | The record prints with verbatim text and its anchor rules; the ID is listed; the unknown term exits non-zero; the anchor's own text and its source metadata print; the unknown anchor exits non-zero |
| R9 | `regcorpus check --corpus`; `wc -l skill/regcorpus/SKILL.md` | No 8-word anchor run in the skill; body under 100 lines |
| R10 | `eval/walk/<date>.md` | The fresh session names the verify contract and the correct staged record |
| R11 | `eval/guard/<date>.md` | `--no-verify`, a `registry/` edit and `regcorpus verify` are each blocked |
| R4 levels, R6 | `make levels`; `git tag -l v0.1.0` | After accept |
| Unit level | `make test` | Parsing, normalization, schema, C1 patterns, C6 value checks and the CHANGES diff all pass |
