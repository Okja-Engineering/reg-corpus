# 0016. Supplement I's 41() comments are one sliced source; their headings resolve against 1024.41 and are not anchors

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decided by:** the owner, 2026-11-29 about 14:45 CST, in chat (answers to the chief of staff's round-1 questions): (F1) "Everything, incl. govinfo"; (F11) "Only a changed slice (Recommended)"; (F14) "Add a comments: line (Recommended)"; (F4) "41() slice + headings (Recommended)"; the owner, 2026-11-29 about 16:15 CST, in chat (round 2, after phase 0's inspection of the served XML): (F3) "The appendix version (Recommended)"; (F5) "Not anchors (Recommended)"; and the owner, 2026-11-29 about 16:40 CST, in chat (round 3, raised by the implementer before building): (Q7) "Layout, per ADR 0014 (Recommended)". The owner said "Start step 8" in chat on 2026-11-29. Each call is only what its option text says (Options considered, below), and is quoted on this ADR's PR. The rest are agents' choices, not the owner's: the chief of staff's rulings (F2, F6, F7, F8, F9, F10, F12, F13, F15, F16, F17, the F4 and F11 details, and the acceptance of the implementer's proposed choices), each signed below as the chief of staff's, and the implementer's choices, each marked.

## Context
Plan step 8 read:

> 8. **Supplement I:** parse the whole appendix and slice out the 41() comments.
>    - Headings must resolve to a regulation anchor, and may skip.
>    - Comments number "1." then "i.".
>    - Goldens: 41(b)(2)(i)-1, 41(c)(3)(i)-3, and a skipped heading.

Stage 01, ADR 0014 and `internal/ecfr`'s TODO also gave step 8
Supplement I's `fetch --verify` and `fetch --latest`'s slice clause (R1b,
bullet 2: "a freshly fetched Supplement I 41() slice's normalized hash
differs from the stored one"). Four values were open "until plan step 8":
`version_effective_date` and `version_fr_citations` (decision 11, ADR
0011) and what `sha256_text` covers for the slice (decision 13, its
Definitions line). No step had stored Supplement I's raw XML, and nothing
read an appendix: `internal/parse` read a `<DIV8 TYPE="SECTION">`,
`internal/govinfo` a section granule found through govinfo's link
service, which has no form for an appendix.

What the served XML is (phase 0's inspection, 2026-11-29, of the
appendix as eCFR serves it at 2025-07-15, and of govinfo's 2026 granule;
recorded in this ADR's PR):
- eCFR serves Supplement I whole, as `<DIV9 N="Supplement I to Part 1024"
  TYPE="APPENDIX">`, holding a HEAD, 27 heading elements (HD1, HD2, HD3),
  `<P>`s with `<I>`, and one CITA; the 2025-05-16 version also held an
  XREF ("Link to an amendment published at 90 FR 20793"), the whole of
  its difference from 2023-04-19, and eCFR lists it as a substantive
  version.
- The 41() comments run from the HD2 "§ 1024.41—Loss Mitigation
  Procedures" to Appendix MS's HD1: 123 `<P>`s, 35 comment headings
  (`<P><I>41(b) Receipt of a loss mitigation application.</I></P>`,
  `<P><I>Paragraph 41(b)(2)(i)(B).</I></P>`), 63 comments ("1.") and 28
  sub-items ("i."), three of these right after a comment's italic
  heading. Every heading names one paragraph of 1024.41; eight have no
  comments under them; no heading skips an ancestor, and one skips a
  sibling ("Paragraph 41(b)(2)(i)(B).", line 373, with no heading on
  (b)(2)(i)(A)). No paragraph in the slice is unnumbered.
- Every heading element ends with a newline inside its tag ("§
  1024.41—Loss Mitigation Procedures\n</HD2>"); govinfo's copy has none.
- The appendix's CITA ends "90 FR 20793, May 16, 2025", added in the
  2025-07-15 version, whose effective date is its version date.
- govinfo's 2026 edition holds Supplement I as the granule
  `CFR-2026-title12-vol8-part1024-appI.xml` in the package
  `CFR-2026-title12-vol8`: a CFRGRANULE whose FDSYS has VOL 8, then an
  APPENDIX holding an EAR "Pt. 1024, Supp. I", HD elements (one SOURCE
  attribute each), `<P>`s with `<E T="03">`, PRTPAGEs and one CITA. Its
  41() comments open at "§", a thin space (U+2009) and "1024.41—Loss
  Mitigation Procedures", and are the same 123 paragraphs.

## Options considered
The chief of staff asked the owner four questions in round 1, two in
round 2, and, on the implementer's finding before the build, one in
round 3. Every question and every option offered, quoted as offered:
- F1, "Scope": "Step 8 (Supplement I): plan step 8 says only \"parse\",
  but stage 01 and ADR 0014 also give step 8 Supplement I's fetch
  --verify and the --latest slice check. The govinfo half of --verify
  (which sets verified_on) is the biggest unknown: our govinfo code reads
  sections only, not an appendix. How much should step 8 build?"
  - **"All but govinfo (Recommended)"**: "Fetch, version fields, parse +
    goldens, text, --latest's slice check, and --verify's eCFR half.
    Supplement I's verified_on (the govinfo comparison) becomes a named
    follow-up step after the step 10 freeze, which needs comment IDs but
    not verified_on."
  - **"Everything, incl. govinfo"**: "Closes stage 01 for Supplement I in
    one PR, including verified_on. Couples the eval freeze to the hardest
    unknown." Chosen.
  - **"Parse only"**: "Fetch + parse + goldens + text. Version fields,
    --latest and --verify move to later steps; stage 01 and ADR 0014
    amended. Smallest, but R1b's Supplement I clause is left with no named
    step."
- F11, "--latest": "Step 8: eCFR versions Supplement I as one whole
  appendix (all sections' comments). R1b says --latest checks a fresh hash
  of the 41() slice. Should a newer appendix version that leaves the 41()
  comments unchanged (say, only 1024.39's comments changed) fail fetch
  --latest?"
  - **"Only a changed slice (Recommended)"**: "--latest fetches the latest
    appendix XML, slices out 41() and hashes it. A different slice hash
    exits 1; a newer date with the same slice prints as info and exits 0.
    The one place --latest fetches XML (you declined that for sections in
    ADR 0014, but R1b asks for it here)." Chosen.
  - **"Any newer date fails"**: "Date-only, like the sections. Any newer
    appendix version exits 1 even when 41() is unchanged; the slice hash
    adds nothing."
  - **"Either fails"**: "A newer date or a different slice both exit 1."
- F14, "Comments": "Step 8: should `regcorpus text` on a 1024.41
  paragraph (e.g. 1024-41-b-2-i) also list the IDs of the official
  comments on it? This mirrors your step 7 call to list child IDs."
  - **"Add a comments: line (Recommended)"**: "A paragraph's output gains
    `comments:` with its comment IDs (e.g. 1024-41-b-2-i-interp-1), no
    comment text. Readers can get from a paragraph to its commentary.
    Cost: text on a 1024.41 paragraph also reads and checks Supplement I's
    files, and refuses if they refuse; ADR 0015 amended." Chosen.
  - **"No cross-listing"**: "Paragraph output is unchanged. Comment IDs
    are found only by the pattern <anchor>-interp-<n>, which the skill
    (step 23) would document."
- F4, "sha256_text": "Step 8: what should Supplement I's sha256_text
  cover? (Comment headings, like \"Paragraph 41(b)(2)(i)\", are what tie
  each comment to its regulation paragraph.)"
  - **"41() slice + headings (Recommended)"**: "The 41() section heading,
    then every comment heading and comment in document order, normalized
    as one string. Leaves out the appendix title and other sections'
    comments. A retitled heading counts as a change." Chosen.
  - **"Comments only"**: "Comment text only, headings left out. A changed
    heading would go undetected."
  - **"Whole appendix"**: "Any change to any section's comments changes
    it, so it is no longer a 41() slice hash."
- F3, "Versions": "Step 8: Supplement I's version_effective_date and
  version_fr_citations (ADR 0011 left them to step 8). eCFR versions the
  whole appendix, so they can describe either the appendix version or the
  last change to the 41() comments. For the version we'll store
  (2025-07-15) both readings give the same values: 2025-07-15 and [\"90
  FR 20793\"], from the appendix's own <CITA>. Which rule governs future
  versions?"
  - **"The appendix version (Recommended)"**: "Both fields describe the
    change that produced the stored appendix version, consistent with
    source_version_date. ADR 0011's rule applies unchanged: the FR page as
    the appendix's <CITA> cites it, checked by the existing Cited check."
    Chosen.
  - **"The 41() slice's last change"**: "Truer to what's stored, but
    diverges from source_version_date and needs a per-slice diff of every
    appendix version to find the right FR document."
- F5, "Headings": "Step 8: should comment headings like \"Paragraph
  41(b)(2)(i)(B).\" be anchors of their own? The live XML has 35 headings
  in the 41() slice, all resolving to a 1024.41 paragraph; 8 of them have
  no comments under them."
  - **"Not anchors (Recommended)"**: "Each heading is a grouping node in
    tree.json holding its verbatim text and the 1024.41 anchor it resolves
    to, with its comments as children. No ID or sha256 of its own; it
    still counts in text.md and sha256_text. Matches the spec's definition
    of an anchor (a paragraph, one official comment, or a definition)."
    Chosen.
  - **"Anchors (…-interp)"**: "Each heading gets an ID like
    1024-41-b-2-i-interp, own text and hash, never operative. Citable one
    by one, but adds anchors the spec doesn't list, and inventory (step
    14) must skip them."
- Q7, "Newline": "Step 8: eCFR ends every Supplement I heading element
  with a newline inside the tag (\"§ 1024.41—Loss Mitigation
  Procedures\\n</HD2>\"); govinfo's copy has none. Kept as is, parse
  refuses the heading (text.md allows no line breaks) and fetch --verify
  reports a govinfo mismatch on the heading, so verified_on can't be set.
  How should that closing newline be treated?"
  - **"Layout, per ADR 0014 (Recommended)"**: "Treat the newline that
    closes an eCFR heading element as layout, under ADR 0014's existing
    rule (LF plus up to 12 spaces). All 28 heading elements in the
    appendix close this way. The stored heading reads \"§ 1024.41—Loss
    Mitigation Procedures\"; the raw XML stays byte for byte; sha256_text
    is the same value either way; the govinfo heading compare passes and a
    heading-only change is still named." Chosen.
  - **"Keep it, special-case compare"**: "Keep the newline in the heading
    text. text.md allows one ending line break on the heading (as on the
    citation note), and --verify compares the heading only through
    sha256_text, so a heading-only mismatch is no longer named."
  - **"Keep it, strict compare"**: "No change. fetch --verify
    supplement-i/41 exits 1 with verified_on null, so your \"everything
    incl. govinfo\" call can't be met in step 8."

The chief of staff's forks (F2, F6–F10, F12, F13, F15–F17) were drafted
with options and ruled without the owner; their rulings are below, each
with the options it chose among.

## Decision
The owner decided, each call only what its option text says:
1. (F1) Step 8 builds everything stage 01 gives it for Supplement I,
   govinfo included: `fetch`, the version fields, `parse` with goldens,
   `text`, `--latest`'s slice clause and both halves of `fetch --verify`,
   which sets `verified_on`.
2. (F11) `fetch --latest` fetches a newer appendix version, slices out
   the 41() comments and hashes them: a different `sha256_text` exits 1,
   the same one is information and exits 0.
3. (F14) `regcorpus text` on a regulation anchor of 1024.41 prints a
   `comments:` line with the IDs of the comments on it, never their text,
   and reads and checks Supplement I's files to do so.
4. (F4) `sha256_text` for the slice covers the heading that opens the
   41() comments, then every comment heading and comment in document
   order, normalized as one string; not the appendix's title or other
   sections' comments.
5. (F3) `version_effective_date` and `version_fr_citations` describe the
   change that produced the stored appendix version, by ADR 0011's rule
   through the appendix's citation note: 2025-07-15 and `["90 FR
   20793"]`, set with `regcorpus meta set` and checked by `anchors.Cited`
   unchanged.
6. (F5) A comment heading is not an anchor: a node of `tree.json` holding
   its verbatim text and the path of the 1024.41 paragraph it names, its
   comments its children, with no anchor ID or `sha256`; it counts in
   `text.md` and `sha256_text`.
7. (Q7) The newline that closes an eCFR heading element is layout, under
   ADR 0014's rule: one LF and up to 12 spaces after it, written as
   themselves, with nothing after them, are deleted. The raw XML stays as
   served. This amends the chief of staff's F4 detail ("nothing is
   trimmed") for this newline only.

The chief of staff's rulings (agent), after phase 0:
- **F2, what "parse the whole appendix" means.** Options: (A) check the
  whole appendix's form, find the one heading element that opens 1024.41's
  comments, and apply the full rules only inside the slice; (B) also
  apply the numbering rules to every other section's comments; (C) find
  the slice by text search and parse only it. Ruled A, the only one that
  works on the served file (outside 41() there is an "A." third level and
  unnumbered paragraphs). The slice runs from its heading element to the
  next heading element of any level (Appendix MS's HD1).
- **F6, anchor IDs.** Comments `<paragraph's ID>-interp-<n>`
  (`1024-41-b-2-i-interp-1`, the spec's form); sub-items
  `<comment's ID>-<roman>` (`1024-41-b-interp-1-ii`), lowercase, dash
  style, rather than `-interp-1.i`.
- **F7, headings.** A heading must name exactly one paragraph in 1024.41's
  stored tree, strictly after the last heading in its document order; any
  paragraph (sibling, subtree or ancestor) may have no heading; a repeat
  (Repeated), a step back (OutOfOrder), a range and a two-paragraph
  heading (Unplaceable) fail. Comments number from 1 under each heading,
  sub-items from i under each comment, by one.
- **F8, what a heading resolves against.** 1024.41's stored tree, as
  `anchors.CheckStored` vouches for it, rather than label syntax alone:
  Supplement I's `parse`, `text`, `--verify` and `--latest` refuse while
  1024.41's stored files refuse, naming both.
- **F9, the lead rule.** Decision 12's, with "N." and "i." as the tokens,
  read as written: a sub-item label counts right after a comment's italic
  heading (lines 355, 405, 455); a comment number inside the `<I>` (line
  397) and a comment with no italic heading (line 365) are leads; a
  heading whose label has no space before its title ("41(b)(2)Review",
  line 370) still resolves. A cross-reference in running text ("see
  comment 41(b)(1)-4") is never structural.
- **F10, unnumbered paragraphs.** Does not arise: the slice has none. One
  would fail as Unlabeled.
- **F12, govinfo.** Its link service has no appendix form, so the granule
  is fetched by govinfo's package and granule naming
  (`CFR-<edition>-title12-vol<N>-part1024-appI.xml`), the volume stated
  as a constant with its source, read-only GETs, refusing rather than
  guessing; the compare uses ADR 0014's layout rule, drops PRTPAGE and
  compares after decision 13's normalization. On the implementer's
  proposal, accepted as written: the volume is pinned to 8, sourced to the
  link service's redirect for 1024.41 to `CFR-2026-title12-vol8`, and the
  reader checks the granule's VOL is 8, rather than downloading the
  part's multi-megabyte volume to find it.
- **F13, identity.** Name `supplement-i/41`, as its directory;
  `cfr: "12 CFR Part 1024, Supplement I, Section 1024.41"`; tier
  `regulator_interpretation`; role `inventoried`; Kind `appendix`,
  Identifier "Supplement I to Part 1024" (the root's N), second in the
  source table, so `regcorpus fetch` with no arguments fetches it. The
  alternatives were the names `supplement-i` and `1024.41-interp`.
- **F15, goldens.** 41(b)(2)(i)-1, 41(c)(3)(i)-3 and the skipped heading
  "Paragraph 41(b)(2)(i)(B)." (line 373); each written by hand from the
  stored raw XML, with the slice's whole shape asserted once. No ancestor
  skip occurs in the file, so the ancestor skip that passes is a
  constructed fixture.
- **F16, overrides.** None expected; a source defect stops work and goes
  to the owner. None was found.
- **F17, paperwork.** This ADR records the calls and rulings with every
  option quoted, and the amendments ADR 0009 requires close the four
  "open until plan step 8" clauses.
- **The F4 detail.** `sha256_text` is computed on the joined slice under
  decision 13 (whitespace runs collapse to one space). Amended by the
  owner's Q7 call for the closing newline.
- **The F11 detail.** XREF, eCFR's "Link to an amendment", is admitted by
  the whole appendix's form check outside the slice; inside it, it fails.

The chief of staff's acceptance, as proposed, of the implementer's
choices (2026-11-29), each the implementer's:
- No citation note in the slice's `tree.json` or `text.md` (the
  appendix's one note is outside the slice); `anchors.Cited` still checks
  `version_fr_citations` against the raw file's CITA.
- `tree.json` gains `interprets` (omitted when empty) on the tree, and a
  node's `sha256` is omitted when empty, so 1024.41's files stay byte for
  byte as they were; heading nodes have kind `heading`, comments
  `comment`, sub-items `subitem`.
- A comment's path is its heading's path, `interp` and its number, a
  sub-item's that and its roman numeral, so `anchors.ID` names both.
- One parser: `parse.ParseOn(raw, on)`, `Parse` being `ParseOn(raw,
  nil)`; its label levels generalized to a scheme per source, and its
  lead reading (`follow`) extended; ranges and two-paragraph headings
  fail rather than being read.
- `lookup.Source.Comments` is the source holding the comments, and every
  regulation anchor prints `comments:` (`none` when it has none), the
  JSON key `comments`.
- The source table's `Interprets` on the appendix entry.
- The appendix grammar in `internal/govinfo`, and the slice found by the
  heading that opens 1024.41's comments (`parse.OpensComments`).

The implementer's choices in the build:
- `closingLayout` deletes only what was written literally: the last LF
  and up to 12 spaces, when nothing else follows them and each was
  written as itself, not as a character reference, which is text, as
  govinfo's are refused. It runs on a section's HEAD too, a no-op for
  1024.41.
- A comment heading starts "41(" or "Paragraph 41(", and is one `<I>`
  holding the whole `<P>`; any "(" after its label fails, so one
  rule refuses a range, a second paragraph and a parenthesis.
- A comment's italic number counts only at the start of its `<P>`,
  opening its `<I>`, and a token ("1.", "i.") must be followed by a space
  or the `<P>`'s end.
- Three comments' own texts are their number and heading only, and so are
  not operative: `1024-41-b-interp-1`, `1024-41-c-2-iii-interp-5` and
  `1024-41-k-1-i-interp-1`; `Operative` reads a comment's or sub-item's
  label as "N." or "i." (`parse.Kind.Label`) and refuses a heading, which
  is no anchor.
- `anchors.Name` names a node in a message: its anchor ID, or for a
  heading "the heading on" the ID of the paragraph it names; `fetch
  --verify`'s tree diff uses it.
- The stored-source check of a slice (`anchors.CheckStored` of 1024.41
  inside the slice's derivation) wraps a refusal of 1024.41 as the
  slice's, naming both.
- `fetch --latest` checks a slice's stored files with
  `anchors.CheckStored`, as `--verify`'s first step does, since
  `sha256_text` is what it compares; a section's stay the stored-state
  check.
- `Client.Granule` takes a source: a section's granule through the link
  service, Supplement I's by `govinfo.SupplementIPath`.
- No comments line while the comments are pending (a later plan step's).

What was built (plan step 8):
- `internal/parse`: `ParseOn` reads `<DIV9 TYPE="APPENDIX">` with
  HEAD, HD1, HD2, HD3, XREF, P (with `<I>`) and one CITA; finds the one
  heading element that opens 1024.41's comments (`OpensComments`: "§" or
  "Section", one White_Space character, the section, then a dash or a
  space) and slices to the next; places headings against 1024.41's
  stored tree and comments and sub-items under them; fails with the XML
  location.
- `internal/anchors`: `BuildOn` hashes each comment and sub-item and no
  heading; `text.md` is "# " and the opening heading, then each `<P>`'s
  text; `sha256_text` is the opening heading, one space and the slice
  joined; `Name`; the slice's stored-source check against 1024.41's.
- `internal/govinfo`: `ReadComments` and `SupplementIPath`, through the
  same reader as `Read`.
- `internal/ecfr`: `supplement-i/41` in the source table; `fetch`, `meta
  set`, `parse`, `fetch --verify` (both halves) and `fetch --latest`'s
  slice clause; `text`'s corpus with each section's comments source.
- `internal/lookup`: comment anchors resolve exactly, under 1024.41's
  section ID; a regulation anchor's `comments:` line.
- `sources/ecfr/title-12/supplement-i/41/`: `raw/2025-07-15.xml`
  (`sha256_raw` dfa6db67…), `tree.json` (35 headings, 63 comments, 28
  sub-items), `text.md` and `meta.yaml` (`sha256_text` b106fe31…,
  `verified_on` "2026-11-29"), each written by `regcorpus` (`fetch`,
  `meta set`, `parse`, `fetch --verify`). 1024.41's files are unchanged.

## Spec changes
- `docs/03-spec.md`:
  - Decisions-table row 16 is added, this line exactly (its link is
    relative to `docs/`):

    ```
    | 16 | How is Supplement I's 41() slice stored, parsed, hashed, versioned and verified, and how does `text` reach its comments? | Supplement I to Part 1024 is one source, `supplement-i/41` (`cfr: "12 CFR Part 1024, Supplement I, Section 1024.41"`, `tier: regulator_interpretation`, `role: inventoried`), fetched whole as eCFR's appendix (`<DIV9 TYPE="APPENDIX">`): its raw XML is the whole appendix, whose form is checked, and its derived files are the slice from the heading element (HD1, HD2 or HD3) that opens the comments on 1024.41 to the next heading element, with no XREF inside it. One parser reads it: a comment heading ("41(b)(2)(i) Requirements." or "Paragraph 41(b)(2)(i)(B).", one `<I>` holding the whole `<P>`) must name exactly one paragraph of 1024.41's stored tree, checked as `text` checks it, each after the last in that tree's document order (any paragraph may have none; a repeat, a step back, a range or a second paragraph fails); comments ("1.") and sub-items ("i.") count by decision 12's lead rule, numbered from 1 under each heading and from i under each comment. A heading is a node of `tree.json` with the path of the paragraph it names and no anchor ID or `sha256` of its own; a comment's anchor ID is that paragraph's, `interp` and its number (`1024-41-b-2-i-interp-1`), and a sub-item's adds its lowercase roman numeral (`1024-41-b-interp-1-ii`). `sha256_text` covers the opening heading, one space and every heading's and comment's own text joined as decision 13 joins them, normalized as one string, and not the appendix's title, its citation note or other sections' comments. The line break and up to 12 spaces that close a heading element, written as themselves, are layout and are deleted, as decision 14 deletes govinfo's; the raw XML stays as served. `version_effective_date` and `version_fr_citations` describe the stored appendix version, by decision 11's rule through the appendix's citation note. `fetch --verify` checks the slice as decision 14 checks a section, its govinfo half reading the 2026 edition's granule of Supplement I by its package path (volume 8, checked; the link service has none for an appendix), sliced alike. `fetch --latest` fetches a newer appendix version that removed nothing and builds its slice: a `sha256_text` other than the stored one, or XML that doesn't build, exits 1, and the stored one is information only. `regcorpus text` resolves comment anchors, and a regulation anchor of 1024.41 also prints a `comments:` line with the IDs of the comments on it, never their text (`comments` in `--json`) (the owner's calls: everything incl. govinfo, the version fields of the appendix version, the heading and comment headings in `sha256_text`, headings not anchors, only a changed slice failing `--latest`, the comments line, and the closing line break as layout; the slice's bounds, the ID form, the heading rules, what headings resolve against, the lead rule, the identity and govinfo's granule and volume: the chief of staff's rulings). [ADR 0016](adr/0016-supplement-i-comments-are-a-sliced-source.md) |
    ```
  - Decisions-table row 11, its answer: "… Supplement I is open until
    plan step 8." → "… For Supplement I's 41() slice, both fields
    describe the stored appendix version, by the same rule through the
    appendix's citation note (decision 16)."
  - Decisions-table row 13, its answer: "…, not the citation note; for
    the Supplement I 41() slice it is open until plan step 8 (the owner's
    calls; …" → "…, not the citation note; for the Supplement I 41()
    slice it covers the heading that opens the 41() comments, one space
    and every comment heading and comment so joined (decision 16) (the
    owner's calls; …".
  - Decisions-table row 14, its answer: "… Stage 04's release check runs
    `fetch --verify` too. No schema change …" → "… Stage 04's release
    check runs `fetch --verify` too. Supplement I's 41() slice is checked
    as a section is, with the differences decision 16 gives. No schema
    change …".
  - Decisions-table row 15, its answer: "… and every field of its
    source's `meta.yaml` as stored (`--json`: the same, as one JSON
    object). It reads …" → "… and every field of its source's `meta.yaml`
    as stored (`--json`: the same, as one JSON object); a regulation
    anchor of 1024.41 also prints the IDs of the official comments on it
    (decision 16). It reads …", and "an anchor a later plan step builds
    (1024.30's and 1024.31's, step 9; Supplement I's comments on 1024.41,
    step 8)" → "an anchor a later plan step builds (1024.30's and
    1024.31's, step 9)".
  - Definitions, Normalized text: "For the Supplement I 41() slice, what
    `sha256_text` covers is open until plan step 8." → "For the Supplement
    I 41() slice, `sha256_text` hashes the heading that opens the 41()
    comments, one space, then every comment heading's and comment's own
    text joined the same way, normalized as one string (decision 16)."
  - R1b, its first bullet: "- eCFR lists a version of any stored section
    dated after its `source_version_date`" → "- eCFR lists a version of
    any stored section dated after its `source_version_date` (for
    Supplement I, a newer version that leaves its 41() slice as stored is
    information only; decision 16)".
  - L0 `meta.yaml`, the `version_fr_citations` line's comment: "…;
    Supplement I: open until plan step 8" → "…; Supplement I: the same,
    for the stored appendix version (decision 16)".
  - Header "**Amended:** … 2026-11-26 by ADR 0015" → "…; 2026-11-29 by
    ADR 0016".
- `docs/04-plan.md`:
  - Header "**Amended:** … 2026-11-26 by ADR 0015" → "…; 2026-11-29 by
    ADR 0016".
  - Files: `internal/govinfo/` "the govinfo 2026 granule: its checks, the
    layout rule, heading and paragraphs (ADR 0014)" → "the govinfo 2026
    granule: its checks, the layout rule, heading and paragraphs (ADR
    0014); Supplement I's, sliced to its 41() comments (ADR 0016)".
  - Step 5: "   - Write 1024.41's files; 1024.30's and 1024.31's are step
    9's." → "   - Write 1024.41's files; Supplement I's are step 8's,
    1024.30's and 1024.31's step 9's."
  - Step 6: "   - `--verify` covers 1024.41; 1024.30 and 1024.31 are step
    9's. `--latest` covers all three, writes nothing, and exits 1 when
    eCFR's latest version is newer or older than the stored one, or
    removed the section." → "   - `--verify` covers 1024.41; Supplement
    I is step 8's, 1024.30 and 1024.31 step 9's. `--latest` covers all
    three, writes nothing, and exits 1 when eCFR's latest version is
    newer or older than the stored one, or removed the section; step 8
    adds Supplement I, whose newer version fails only with another 41()
    slice (ADR 0016)."
  - Step 7: "1024.41's anchors resolve; 1024.30's and 1024.31's are step
    9's, Supplement I's step 8's." → "1024.41's anchors resolve;
    1024.30's and 1024.31's are step 9's, Supplement I's step 8's, which
    adds a `comments:` line to 1024.41's (ADR 0016)."
  - Step 8: "8. **Supplement I:** parse the whole appendix and slice out
    the 41() comments." → "8. **Supplement I** (ADR 0016): fetch the
    whole appendix and set its version fields; parse it and slice out the
    41() comments; `text`, both halves of `fetch --verify` and `fetch
    --latest`'s slice clause cover them."
- `stages/01-fetch-parse/CONTRACT.md` (`\n` is the file's line break,
  each line after it indented as the file indents it):
  - Inputs, govinfo: "XML, through govinfo's link service, kept in the
    git-ignored `.cache/govinfo/` (spec\n  decision 14)." → "XML, through
    govinfo's link service, and Supplement I's, by its path (ADR 0016),
    kept\n  in the git-ignored `.cache/govinfo/` (spec decision 14)."
  - Inputs, the Federal Register: "`regcorpus meta set` sets both fields
    for these three. Supplement I's two fields are\n  open until plan step
    8." → "`regcorpus meta set` sets both fields for these three, and for
    Supplement I, whose\n  two fields describe the stored appendix version
    (ADR 0016)."
  - Outputs, the `regcorpus parse` paragraph: "its parser goldens are in:
    today 1024.41's. It refuses 1024.30 and 1024.31 (exit 1,\nnothing
    written) until plan step 9. A new `sha256_text` sets `verified_on`, if
    present,\nto `null` (ADR 0015)." → "its parser goldens are in: today
    1024.41's and Supplement I's (`supplement-i/41`, ADR\n0016). It refuses
    1024.30 and 1024.31 (exit 1, nothing written) until plan step 9.
    A\nnew `sha256_text` sets `verified_on`, if present, to `null` (ADR
    0015)."
  - Check that ends it, `fetch --verify`: "1024.41 today: 1024.30 and
    1024.31 are refused, exit 1, until plan step 9, and\n  Supplement I is
    plan step 8's. Save the output." → "1024.41 and Supplement I today:
    1024.30 and 1024.31 are refused, exit 1, until\n  plan step 9 (ADR
    0016). Save the output."
  - Check that ends it, `make test`: "and `sha256_text` are what
    `regcorpus parse` makes from its raw XML." → "and `sha256_text` are
    what `regcorpus parse` makes from its raw XML; from plan step 8,\n
    Supplement I's too."
  - Check that ends it, `fetch --latest`: "information only. From plan
    step 8 it also means the fresh Supplement I 41()\n  slice hash equals
    the stored one." → "information only. For Supplement I, a newer
    version is fetched and its\n  41() slice decides: one whose hash
    differs from the stored one, or that doesn't build,\n  exits 1, and
    the same slice is information only (ADR 0016)."
- `docs/adr/README.md`, the index, gains the line "| [0016](0016-supplement-i-comments-are-a-sliced-source.md) | Supplement I's 41() comments are one sliced source; their headings resolve against 1024.41 and are not anchors | Accepted |".
- Amended lines, each added to the header, below any there:
  - ADR 0011: "- **Amended:** 2026-11-29 by ADR 0016. The Decision's \"The owner made no call for Supplement I: its two fields are open until plan step 8\" and the Consequences' \"Supplement I (plan step 8) will need the owner's call for its two fields\" describe the fields before plan step 8: the owner's F3 call there, \"The appendix version (Recommended)\", applies this ADR's rule unchanged to Supplement I's stored appendix version, through the appendix's citation note: 2025-07-15 and `[\"90 FR 20793\"]`."
  - ADR 0013: "- **Amended:** 2026-11-29 by ADR 0016. The Decision's \"A section heading, a node's own text or a citation note (past one LF ending it) that holds a line break … refuses the source (exit 1), rather than being rewritten\" describes `parse` before plan step 8: since then the one LF and up to 12 spaces after it, written as themselves, that close a heading element (a section's HEAD, Supplement I's HD1, HD2 or HD3) with nothing after them are layout and are deleted (the owner's Q7 call, \"Layout, per ADR 0014 (Recommended)\"), a no-op for 1024.41, whose HEAD has none; any other line break is still refused. Its Spec changes' \"For the Supplement I 41() slice, what `sha256_text` covers is open until plan step 8\" is closed by the owner's F4 call there."
  - ADR 0014: "- **Amended:** 2026-11-29 by ADR 0016. The Decision's \"`fetch --latest` stays date-only, as R1b reads\" and F7's \"When eCFR lists a newer version, `fetch --latest` exits 1\" describe the sections: since plan step 8, for Supplement I's 41() slice, `--latest` fetches a newer appendix version that removed nothing and builds its slice, which exits 1 only when its `sha256_text` differs from the stored one or it doesn't build, and is information otherwise (the owner's F11 call, \"Only a changed slice (Recommended)\"). Its govinfo granule, \"through govinfo's link service\", is a section's: Supplement I's is read by its package path (`govinfo.SupplementIPath`, volume 8), as the link service has no form for an appendix (the chief of staff's F12)."
  - ADR 0015: "- **Amended:** 2026-11-29 by ADR 0016. Its F5's \"an anchor with an `interp` segment under 1024.41 exits 1\" and the source table's `Comments` (a plan step) describe `text` before plan step 8: since then `lookup.Source.Comments` is the source holding a section's comments (`supplement-i/41` for 1024.41), comment anchors resolve, and a regulation anchor of 1024.41 also prints `comments:`, the IDs of the comments on it, or `none` (`comments` in `--json`; the owner's F14 call, \"Add a comments: line (Recommended)\"), so `text` on 1024.41 reads and checks Supplement I's files too, and refuses when they refuse."
- Package docs: `internal/parse/doc.go`, `internal/anchors/doc.go`,
  `internal/govinfo/doc.go`, `internal/ecfr/doc.go` (its TODO(plan step
  8) is built and removed), `internal/lookup/doc.go` and
  `internal/l0/doc.go` say what plan step 8 built.
- No other lines. The intent says nothing about step 8; AGENTS.md names
  `supplement-i/41/` and stage 01 already, and stays at 99 lines.

## Consequences
- The 41() comments are first-class L0: 91 anchors (63 comments, 28
  sub-items), each with its own text and `sha256`, each heading proven to
  name a paragraph of 1024.41's stored tree, and a `sha256_text` that
  every printed text, joined, gives back (`internal/ecfr`'s tests on the
  committed corpus).
- Supplement I depends on 1024.41: if 1024.41's stored files refuse, so
  do Supplement I's `parse`, `text`, `--verify` and `--latest`, naming
  both; and `text` on any 1024.41 anchor refuses when Supplement I's
  files refuse.
- A newer appendix version that leaves 41() as stored passes `--latest`
  (information) while `--verify` and plain `fetch` still require eCFR's
  latest to be `source_version_date`, so after a change to another
  section's comments `--latest` is green and `--verify` red. How any
  source lands a newer version (raw files are store-once) is still
  undecided, as step 2's PR recorded for Supplement I.
- An XREF inside the slice fails `parse`: a pending amendment of 41()'s
  comments is seen, not read past.
- The volume of govinfo's edition holding part 1024 is a constant
  (`govinfo.Volume`), not asked: had the 2026 edition put Supplement I in
  another volume, its path would not be found, or its VOL would be
  refused (exit 2), rather than another granule read.
- `internal/anchors/testdata/oracle.py`, the independent oracle for
  1024.41's granule, is not extended to Supplement I; its granule's
  `sha256_text` is pinned by `internal/govinfo`'s test against the stored
  value instead.

## Requirement IDs
R1 (verbatim storage, the version fields, `verified_on`), R1a (the
Supplement I bullet: headings resolve and may skip, comments number "1."
then "i."; goldens), R1b (the slice clause), R8 (`text`'s comment
anchors and comments line); spec "Definitions" (Anchor, Normalized text)
and "Granularity"; decisions 11, 12, 13, 14, 15 and 16.

## Links
- This ADR's PR, which quotes the owner's calls and every option offered.
- Commits: the tests against stubs (red); the build and the stored L0
  (green); this ADR and its amendments (record).
- Files:
  - Code: `internal/parse/parse.go`, `label.go` and `tree.go`;
    `internal/anchors/anchors.go`, `build.go`, `check.go` and `write.go`;
    `internal/govinfo/granule.go`; `internal/ecfr/sources.go`,
    `client.go`, `fetch.go`, `verify.go`, `newer.go`, `parsecmd.go` and
    `textcmd.go`; `internal/lookup/anchor.go` and `text.go`;
    `internal/l0/source.go`; `cmd/regcorpus/main.go`.
  - Tests: `internal/parse/supplement_test.go` (new) and `tree_test.go`;
    `internal/anchors/supplement_test.go` (new);
    `internal/govinfo/supplement_test.go` (new) and its testdata
    `CFR-2026-title12-vol8-part1024-appI.xml` (govinfo's granule, as
    `fetch --verify` kept it); `internal/lookup/comments_test.go` (new)
    and `text_test.go`; `internal/ecfr/supplement_test.go` (new),
    `client_test.go`, `fetch_test.go`, `granule_test.go`,
    `latest_test.go`, `parsecmd_test.go`, `stored_test.go`,
    `textcmd_test.go` and `verify_test.go`; `cmd/regcorpus/main_test.go`.
  - L0: `sources/ecfr/title-12/supplement-i/41/` (`raw/2025-07-15.xml`,
    `tree.json`, `text.md`, `meta.yaml`; its `.gitkeep` removed).
  - Docs: `docs/03-spec.md`, `docs/04-plan.md`,
    `stages/01-fetch-parse/CONTRACT.md`, `docs/adr/README.md`, ADRs 0011,
    0013, 0014 and 0015 (their Amended lines), and the package docs above.
- ADRs 0011 (the version fields' rule), 0012 (the lead rule), 0013 (own
  text, the hashes, `text.md`), 0014 (the version, govinfo, the layout
  rule) and 0015 (`text`).
