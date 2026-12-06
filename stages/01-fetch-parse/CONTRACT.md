# Stage 01: fetch and parse L0 (R1, R1a, R1b)

## Purpose
Store the rule text verbatim (R1) and turn it into a deterministic tree of
anchors (R1a), so every later stage cites stable anchors with known hashes.
This stage records what the source says. It never decides what the source means.

## Inputs
- The eCFR versioner API: version lists and point-in-time XML for 1024.41,
  Supplement I to Part 1024 (sliced to its 41() comments), 1024.30 and 1024.31
  (plan, upstream calls). These hosts are blocked from the cloud workspace, so
  fetches run on the owner's machine.
- The govinfo CFR 2026 annual edition, to set `verified_on` (R1): each section's granule
  XML, through govinfo's link service, and Supplement I's, by its path (ADR 0016), kept
  in the git-ignored `.cache/govinfo/` (spec decision 14).
- The Federal Register, for `version_effective_date` and the amending document (R1).
  For 1024.41, 1024.30 and 1024.31, `version_fr_citations` records the amendment page
  as the stored raw XML's citation note (`<CITA>`) cites it (spec decision 11), and
  `regcorpus meta set` sets both fields for these three, and for Supplement I, whose
  two fields describe the stored appendix version (ADR 0016).
- `overrides.yaml` per source, if a source defect needs one (R1a). Each entry
  has a location, a replacement and a reason, and is reviewed.

## Outputs
Per source directory: `sources/ecfr/title-12/1024.41/`,
`sources/ecfr/title-12/supplement-i/41/`, `sources/ecfr/title-12/1024.30/`,
`sources/ecfr/title-12/1024.31/`:
- `raw/<date>.xml`: the fetched XML, untouched (Supplement I: the whole appendix).
- `tree.json`: the parsed tree; each anchor's node carries the `sha256` of its normalized
  own text (spec decision 13); a Supplement I comment heading and 1024.31's
  introductory paragraph, no anchors, have none (ADRs 0016 and 0017).
- `text.md`: generated from `tree.json`: the section, or Supplement I's 41() slice, as it
  reads, verbatim, with no markup but the "# " that starts its heading line.
- `meta.yaml`: the fields listed in R1 and the spec's L0 `meta.yaml` (tier, role,
  version dates, retrieval date, eCFR "up to date as of", `verified_on` and
  `verified_sha256_text`, `sha256_raw`, `sha256_text`, `official: false`).
- `overrides.yaml`: only if needed.

`regcorpus parse <section>` writes `tree.json` and `text.md` and sets `sha256_text`,
offline, from the stored raw XML (plan step 5), for each of the four sources, 1024.31
read as definitions, as the source table says; it refuses 1024.31 (exit 1, nothing
written) on any failure spec decision 17 lists, among them a first paragraph that
isn't its introductory paragraph (ADR 0017). A source's parser goldens come first: it
joins the source table only in the change that adds them (ADR 0017). A new
`sha256_text`, or a `verified_on` date not bound to `sha256_text`, sets `verified_on`,
if present, to `null`, and a `verified_sha256_text` beside it or beside no date is
removed (ADRs 0015 and 0018).

Local exploratory downloads go in `.cache/` (git-ignored); the committed raw XML
of L0 lives only under `sources/**/raw/`. A test fixture under `internal/*/testdata/`
(1024.41's govinfo granule, say) is not L0 (spec decision 14).

## Check that ends it
- `regcorpus fetch --verify` exits 0 (R1; spec decision 14). Exit 0 means eCFR's
  latest version is dated `source_version_date`, its tree (node paths in order, each
  node's `sha256`, a Supplement I comment heading's or 1024.31's introductory
  paragraph's computed from its own text; ADRs 0016 and 0017) and `sha256_text` match
  a fresh fetch, as does its citation note, normalized (ADR 0018; `sha256_raw` is
  informational), the govinfo 2026 edition's text, its layout deleted, hashes to
  `sha256_text`, `verified_on` is set, with `verified_sha256_text` equal to
  `sha256_text`, and there is no `overrides.yaml` (it prints "overrides: none"; one is
  refused until applying overrides is built, R1a). It covers all four sources (1024.30
  and 1024.31 since plan step 9, ADR 0017). Save the output.
- `make test` exits 0 with the parser goldens in it (R1a). Exit 0 then means
  every golden passes and the corrupted-sequence fixture is rejected. Each
  source has its own goldens: 1024.41 in plan step 4, Supplement I in plan
  step 8, and 1024.30/1024.31 (cite-only; the `1024-31-day` golden) in plan
  step 9. Until a source's goldens exist, `make test` passing says nothing
  about R1a for that source: do not report R1a met for it; name its plan step.
  From plan step 5, exit 0 also means 1024.41's committed `tree.json`, `text.md`
  and `sha256_text` are what `regcorpus parse` makes from its raw XML; from plan step 8,
  Supplement I's too; from plan step 9, 1024.30's and 1024.31's too.
- `regcorpus fetch --latest` exits 0 (R1b; spec decision 14). Exit 0 means eCFR's
  latest version of each stored section is its stored one, and each section's raw XML
  is one well-formed document whose root element, `TYPE` and `N` are the section's
  (ADR 0018); a newer, an older or a removed latest version exits 1. A reissue of a
  stored date is printed as information only. For Supplement I, a newer latest version
  that removed nothing, dated no later than the date eCFR is up to date as of, is
  fetched and its 41() slice decides: fetched XML that doesn't build, or a slice with
  another `sha256_text` than the stored one, exits 1, and a slice with the stored one
  is information only; one that removed nothing and is dated after that date is not
  fetched and exits 1 (ADR 0016).

## Who may run it
- A person or an agent, on the owner's machine (the cloud workspace cannot reach
  the upstream hosts). Later stages work offline from the committed XML.
- An agent may write parser code and goldens, run the checks above, and run
  `regcorpus parse`, which is offline and derives every file from the committed
  raw XML; a person reviews its output in the PR diff.
- A source defect is fixed only by a reviewed `overrides.yaml` entry, never in
  parser code and never by editing stored text.

## Requirements
- R1: verbatim storage and the metadata each source records.
- R1a: deterministic, rule-based parse. Labels count only in a paragraph's
  lead: at the start of a paragraph element, right after a heading past the
  dash or space that ends it, or right after another lead label; the lead
  ends at the first other text (spec decision 12). (i)/(v)/(x) resolved by
  sequence, and by the next label when it could be either; any skipped,
  repeated, out-of-order or unplaceable label fails; goldens are built from
  eCFR or official-edition XML only.
- R1b: the newer-version check, run before every release (stage 04).
- Spec "Granularity": one file set per CFR section; per-anchor hashes.
