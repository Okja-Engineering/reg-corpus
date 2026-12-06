# 0016. Supplement I's 41() comments are one sliced source; their headings resolve against 1024.41 and are not anchors

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decided by:** the owner, 2026-11-29 about 14:45 CST, in chat (answers to the chief of staff's round-1 questions): (F1) "Everything, incl. govinfo"; (F11) "Only a changed slice (Recommended)"; (F14) "Add a comments: line (Recommended)"; (F4) "41() slice + headings (Recommended)"; the owner, 2026-11-29 about 16:15 CST, in chat (round 2, after phase 0's inspection of the served XML): (F3) "The appendix version (Recommended)"; (F5) "Not anchors (Recommended)"; and the owner, 2026-11-29 about 16:40 CST, in chat (round 3, raised by the implementer before building): (Q7) "Layout, per ADR 0014 (Recommended)". The owner said "Start step 8" in chat on 2026-11-29. Each call is only what its option text says (Options considered, below), and is quoted on this ADR's PR, [#13](https://github.com/Okja-Engineering/reg-corpus/pull/13), in the chief of staff's [calls comment](https://github.com/Okja-Engineering/reg-corpus/pull/13#issuecomment-7264625093). The rest are agents' choices, not the owner's: the chief of staff's rulings (F2, F6, F7, F8, F9, F10, F12, F13, F15, F16, F17, the F4 and F11 details, the acceptance of the implementer's proposed choices, and the rulings on PR #13's round-1, round-2, round-3, round-4, round-5, round-6 and round-7 reviews and in round 5's addendum), each signed below as the chief of staff's, and the implementer's choices, each marked.
- **Amended:** 2026-12-02 by ADR 0017. Its "One parser: `parse.ParseOn(raw, on)`, `Parse` being `ParseOn(raw, nil)`", the round-3 choice "`ParseOn`'s `on` alone says the kind: nil, a section; else the appendix", "`Derived.On` is the tree the build was given, with no condition" and "`ecfr.Source.isSlice` (`Interprets` set) is the one predicate of a slice" describe the API before plan step 9: since then `parse.ParseAs(raw, as)` reads the form `as.Form` names (labeled, definitions, or comments resolved against `as.On`), `anchors.BuildAs` and `Derived.As` carry it, and `isSlice` is `Form == l0.FormComments`, from the source's `Form`, the table's `Interprets` being what that form needs (the chief of staff's C1; the architect's choice). Its "`anchors.Name` names a node in a message: its anchor ID, or for a heading" and `Operative`'s "refuses a heading, which is no anchor" name only a comment heading: since plan step 9, `Name`, `Operative` and every other test of an anchor ask `parse.Kind.Anchor()`, false for a comment heading and for 1024.31's introductory paragraph, and `Name` then tells those two apart by kind, to name each (the architect's choice; the introductory paragraph's name, the chief of staff's Q5). Its "No comments line while the comments are pending (a later plan step's)." describes `text` before plan step 9: since then nothing is pending (the chief of staff's C5), and `text` prints no comments line only for a comment, or for a paragraph of a section whose comments the corpus doesn't keep. Its Spec changes' "an anchor a later plan step builds (1024.30's and 1024.31's, step 9)" (row 15), and stage 01's "It refuses 1024.30 and 1024.31 (exit 1, nothing written) until plan step 9" and "1024.30 and 1024.31 are refused, exit 1, until", describe the corpus before plan step 9, which covers both sections. Its Spec changes' copy of the line it adds to ADR 0013, "through the same check", was too broad when written: `parse` refuses those states through `anchors.derive`, and replaces derived files that differ (PR #14's item 5, C-P11; the owner's call there).
- **Amended:** 2026-12-05 by ADR 0018. The Consequences' "`fetch --latest` on a section and `meta set` don't refuse it: they make only the stored-state check …", its measurements, and "Whether to extend it goes to the L0-integrity follow-up …", with the round-4 ruling's "This PR does not extend it to a section's `fetch --latest`, or to `meta set` on any source", describe both commands before ADR 0018, since which both refuse a raw root of another element, `TYPE` or `N` (the owner's Q3), though that check doesn't show which section an appendix's comments are on (Q3's option text); "a forged note with version fields to match passes `fetch --verify`" describes `--verify` before it compared the citation note (the owner's Q2). The choice on `--latest`'s check of a slice's stored files, "a section's stay the stored-state check", and its Amended line on ADR 0014, which reads that ADR's "`fetch --latest` stays date-only, as R1b reads" as describing the sections, describe a section's `--latest` before ADR 0018, since which it also checks the raw root. Its Spec changes' row 16, "any other root, `N` or section interpreted is refused by the one check (decision 15) before `parse` writes, `text` prints, `fetch --verify` vouches for it or `fetch --latest` on the slice reports", gains that root check before `meta set` writes or `fetch --latest` on a section reports (decision 18); its row 14's "No schema change" gains `verified_sha256_text` (the owner's Q1); its copies of plan step 6, "`--latest` covers all three, writes nothing,", and of stage 04's step 1, "or a removed latest version exits 1)", gain the check of each section's raw root (the owner's Q3); and its stage 01 copy, "new `sha256_text` sets `verified_on`, if present, to `null` (ADR 0015)", gives the writer's rule before ADR 0018, since which a new `sha256_text` (ADR 0015's Q5) or a `verified_on` date not bound to `sha256_text` (the owner's Q1) sets `verified_on`, if present, to `null`, the `verified_sha256_text` beside it removed with it (the architect's `meta.Unbind`), and a `verified_sha256_text` beside no date, a stray hash, is removed (the owner's Q8). What it built, `meta.yaml`'s "`verified_on` "2026-11-29"", names a date ADR 0018's live run replaces (the owner's Q4).

## Context
Plan step 8 read:

> 8. **Supplement I:** parse the whole appendix and slice out the 41() comments.
>    - Headings must resolve to a regulation anchor, and may skip.
>    - Comments number "1." then "i.".
>    - Goldens: 41(b)(2)(i)-1, 41(c)(3)(i)-3, and a skipped heading.

Stage 01, ADR 0014 and `internal/ecfr`'s TODO also gave step 8
Supplement I's `fetch --verify` and `fetch --latest`'s slice clause (R1b,
bullet 2: "a freshly fetched Supplement I 41() slice's normalized hash
differs from the stored one"). Three values were open "until plan step 8":
`version_effective_date` and `version_fr_citations` (decision 11, ADR
0011) and what `sha256_text` covers for the slice (decision 13, its
Definitions line). No step had stored Supplement I's raw XML, and nothing
read an appendix: `internal/parse` read a `<DIV8 TYPE="SECTION">`,
`internal/govinfo` a section granule found through govinfo's link
service, which has no form for an appendix.

What the served XML is (phase 0's inspection, 2026-11-29, of the
appendix as eCFR serves it at 2025-07-15, and of govinfo's 2026 granule;
recorded in the "Phase 0 inspection" section of this ADR's PR, #13):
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
  comments under them; no heading skips an ancestor, and some skip
  siblings, "Paragraph 41(b)(2)(i)(B)." (line 373, with no heading on
  (b)(2)(i)(A)) among them (round 6 corrects "one skips a sibling"). No
  paragraph in the slice is unnumbered.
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

The draft mandate's other forks were ruled by the chief of staff without
the owner; the rulings are below, each with the options it chose among.
F7–F9, F13, F15 and F17 were drafted as the chief of staff's; F6 as
settled by the spec for comments (its Definitions' one example) and the
chief of staff's for sub-items; F16 as settled by the spec (R1a). F2, F10 and
F12 were drafted as the owner's ("OWNER, light"; "OWNER, only if phase 0
finds any"; "OWNER; tied to F1") and ruled by the chief of staff after
phase 0, which showed that F2's option B fails on the served file and
that F10 does not arise; under the owner's F1 call, F12 is a design
detail. The draft reserved F2 for the owner, who did not rule it.

## Decision
The owner decided, each call only what its option text says:
1. (F1) Step 8 builds everything stage 01 gives it for Supplement I,
   govinfo included: `fetch`, the version fields, `parse` with goldens,
   `text`, `--latest`'s slice clause and both halves of `fetch --verify`,
   which sets `verified_on`.
2. (F11) `fetch --latest` fetches a newer appendix version, slices out
   the 41() comments and hashes them: a different `sha256_text` exits 1,
   the same one is information and exits 0. (Which newer version it
   fetches, and what else exits 1 or 2, are under Consequences.)
3. (F14) `regcorpus text` on a regulation anchor of 1024.41 prints a
   `comments:` line with the IDs of the comments on it, never their text,
   and reads and checks Supplement I's files to do so.
4. (F4) `sha256_text` for the slice covers the heading that opens the
   41() comments, then every comment heading and comment in document
   order, normalized as one string; not the appendix's title or other
   sections' comments. (As built, each comment's sub-items are covered
   with it.)
5. (F3) `version_effective_date` and `version_fr_citations` describe the
   change that produced the stored appendix version, by ADR 0011's rule
   through the appendix's citation note: 2025-07-15 and `["90 FR
   20793"]`, set with `regcorpus meta set` and checked by `anchors.Cited`
   unchanged.
6. (F5) A comment heading is not an anchor: a grouping node in
   `tree.json` holding its verbatim text and the 1024.41 anchor it
   resolves to, with its comments as its children, and no ID or `sha256`
   of its own; it still counts in `text.md` and `sha256_text`. (That the
   node holds the path of the paragraph it names, with kind `heading`, is
   the implementer's: row 16, under Spec changes, states the path, and
   the accepted choices below the kind.)
7. (Q7) The newline that closes an eCFR heading element of Supplement I
   (the question asked of these alone) is layout, under ADR 0014's rule:
   LF plus up to 12 spaces. The raw XML stays byte for byte. This amends
   the chief of staff's F4 detail ("nothing is trimmed") for this newline
   only. (That the LF and up to 12 spaces after it are deleted only when
   nothing but spaces follows that LF, and it and each of those spaces
   are written as themselves, is the implementer's, below; that a CR,
   alone or before the LF, is not layout, and that a section's HEAD has
   none, are the chief of staff's round-1 rulings, §2, below.)

The chief of staff's rulings (agent), after phase 0:
- **F2, what "parse the whole appendix" means.** Options: (A) check the
  whole appendix's form, find the one heading element that opens 1024.41's
  comments, and apply the full rules only inside the slice; (B) also
  apply the numbering rules to every other section's comments; (C) find
  the slice by text search and parse only it. Ruled A, the only one that
  works on the served file (outside 41() there is an "A." third level and
  unnumbered paragraphs). The slice runs from its heading element to the
  next heading element of any level (Appendix MS's HD1). Amended by the
  round-1 and round-2 rulings, §1, below: to the next heading element
  that opens the comments on another section of part 1024 or on an
  appendix, or to the appendix's end.
- **F6, anchor IDs.** Comments `<paragraph's ID>-interp-<n>`
  (`1024-41-b-2-i-interp-1`, the spec's form); sub-items
  `<comment's ID>-<roman>` (`1024-41-b-interp-1-ii`), lowercase, dash
  style, rather than `-interp-1.i`.
- **F7, headings.** A heading must name exactly one paragraph in 1024.41's
  stored tree, strictly after the last heading in its document order; any
  paragraph (sibling, subtree or ancestor) may have no heading; a repeat
  (Repeated), a step back (OutOfOrder), a range and a two-paragraph
  heading (Unplaceable) fail. Comments number from 1 under each heading,
  sub-items from i under each comment, by one. Limited by the round-6
  ruling, A-A3, below: a range or a two-paragraph heading fails only when
  it is written with a "(".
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
  comment 41(b)(1)-4") is never structural. Amended by the round-1
  ruling, §3, below: a sub-item label counts right after a comment's
  number too.
- **F10, unnumbered paragraphs.** Drafted: "Default. The parse fails
  (Unlabeled), and work comes back with the count and examples." Options
  then: "fold them into the preceding comment's own text across `<P>`s,
  which changes decision 13's \"own text is one `<P>`'s run\" property";
  "make them their own anchors"; "not an override: an override may only
  fix a defect, not reshape layout." Ruled: does not arise, the slice has
  none. One would fail as Unlabeled.
- **F12, govinfo.** Drafted under F1-A: "`LinkPath` gains an appendix
  form, and `govinfo.Read` gains an appendix grammar." The ruling, in
  full: "(under the owner's F1-A): govinfo's link service has no appendix
  form, so the granule is fetched by govinfo's package/granule URL
  convention (`CFR-<edition>-title12-vol<N>-part1024-appI.xml`), with the
  volume taken from an official govinfo listing if one exists without an
  API key, else stated as a constant with its source; read-only GETs;
  refuse rather than guess. The compare uses ADR 0014's layout rule, drops
  `PRTPAGE`, and compares after decision 13's normalization." Its first
  preference, a listing, was replaced by the pin: on the implementer's
  proposal, accepted as written, the volume is a constant, 8, sourced to
  the link service's redirect for 1024.41 to `CFR-2026-title12-vol8`, and
  the reader checks the granule's VOL is 8, rather than downloading the
  part's multi-megabyte volume to find it.
- **F13, identity.** Name `supplement-i/41`, as its directory;
  `cfr: "12 CFR Part 1024, Supplement I, Section 1024.41"`; tier
  `regulator_interpretation`; role `inventoried`; Kind `appendix`,
  Identifier "Supplement I to Part 1024" (the root's N); `regcorpus
  fetch` with no arguments fetches it too. The alternatives were the
  names `supplement-i` and `1024.41-interp`. (Its place, second in the
  source table, is the implementer's, below.)
- **F15, goldens.** 41(b)(2)(i)-1, 41(c)(3)(i)-3 and the skipped heading
  "Paragraph 41(b)(2)(i)(B)." (line 373); each written by hand from the
  stored raw XML, with the slice's whole shape asserted once. No ancestor
  skip occurs in the file, so the ancestor skip that passes is a
  constructed fixture.
- **F16, overrides.** None expected; a source defect stops work and goes
  to the owner. None was found.
- **F17, paperwork.** This ADR records the calls and rulings with every
  option quoted, and the amendments ADR 0009 requires close the five
  "open until plan step 8" clauses: the spec's rows 11 and 13, its
  Definitions' Normalized text and its L0 `meta.yaml` comment, and stage
  01's Federal Register input (the draft counted the spec's four).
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
  fail rather than being read. Limited by the round-6 ruling, A-A3,
  below, to those written with a "(".
- `lookup.Source.Comments` is the source holding the comments, and every
  regulation anchor prints `comments:` (`none` when it has none), the
  JSON key `comments`. Amended by the round-1 ruling, §6, below: only a
  regulation anchor of a section whose comments the corpus keeps prints
  it.
- The source table's `Interprets` on the appendix entry, and
  `supplement-i/41` second in the table.
- The appendix grammar in `internal/govinfo`, and the slice found by the
  heading that opens 1024.41's comments (`parse.OpensComments`).

The implementer's choices in the build:
- `closingLayout` deletes only what was written literally: the last LF
  and up to 12 spaces after it, when nothing but spaces follows that LF,
  and it and each of those spaces, any past the twelfth among them, was
  written as itself, not as a character reference, which is text, as
  govinfo's are refused. Any more of those spaces are text. (Round 6
  gives the whole condition.) It ran on a section's HEAD too, a no-op for
  1024.41, and deleted a closing CR LF, until the round-1 ruling, §2,
  below.
- A comment heading starts "41(" or "Paragraph 41(", and is one `<I>`
  holding the whole `<P>`; any "(" after its label fails, so one rule
  refuses a range or a second paragraph written with a "(", and a
  parenthesis (limited so in round 6, A-A3, below).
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
  `anchors.CheckStored`, the same check as `--verify`'s first step
  (`anchors.Check`, inside `l0.Update`), since `sha256_text` is what it
  compares; a section's stay the stored-state check.
- `Client.Granule` takes a source: a section's granule through the link
  service, Supplement I's by `govinfo.SupplementIPath`.
- No comments line while the comments are pending (a later plan step's).

What was built (plan step 8):
- `internal/parse`: `ParseOn` reads `<DIV9 TYPE="APPENDIX">` with
  HEAD, HD1, HD2, HD3, XREF, P (with `<I>`) and at most one CITA; finds
  the one heading element that opens 1024.41's comments
  (`OpensComments`: "§" or "Section", one White_Space character, the
  section, then a dash or a space) and slices to the next that opens the
  comments on another section of part 1024 or on an appendix, or to the
  appendix's end (rounds 1 and 2, §1); places headings against 1024.41's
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

The chief of staff's rulings on PR #13's round-1 review (agent,
2026-11-29), reconciled from five hunters' findings at `cf85e05` (Codex's
reviews found none), each fixed at its root, test first:
- **§1, the slice fails closed.** Every 41() comment in the stored
  appendix is in `tree.json` or refused; L0 never drops text silently.
  Amending F2: the slice ends at the next heading element (HD1, HD2 or
  HD3) whose text, after decision 13's normalization, opens another
  section's or appendix's comments: it starts "§ 1024.", "Section 1024."
  or "Appendix ". The appendix's end ends it too. A heading element
  inside the slice that opens none fails `parse`, with its location, and
  a `<P>` after the slice in a 41() heading's form fails too. govinfo's
  slice uses the same rule, one predicate. Amended by the round-2
  rulings, §1 and §2, below: of the headings on sections, only one that
  opens the comments on another section of part 1024 ends it, and a
  heading element outside it in that form fails too. Limited by the
  round-6 ruling, 1a, below: a comment on 1024.41 outside the slice is
  refused only under a form that fails there, which now includes a
  heading element that names 1024.41 without opening its comments. One
  under any other form is neither read nor refused (Consequences).
- **§2, heading layout within Q7.** Q7 was asked of Supplement I's
  heading elements only: `closingLayout` applies to them and never to a
  section's HEAD, so a 1024.41 HEAD that holds a line break refuses the
  source, as before plan step 8. Only a literal LF (and up to 12 spaces)
  closing the element is layout: a written CR, alone or in CR LF, is
  refused, as govinfo's is.
- **§3, decision 12's third position.** Read as written: a sub-item label
  counts right after a comment's number too ("4. i. Although"), as it
  does right after its italic heading. The served file has no such form,
  so the stored output is unchanged.
- **§4.** Every rule is pinned by a fixture that a code mutant of it
  fails, but §9's: its one check of 1024.41 a call is measured
  (Consequences), not pinned by a failing test.
- **§5.** A refusal of the slice's opening heading names that element
  and its line, as `parse`'s errors do.
- **§6, the `comments:` line.** Amending the implementer's accepted
  "every regulation anchor prints comments:": a regulation anchor of a
  section whose comments the corpus keeps (today 1024.41) prints
  `comments:`, with its comment IDs or `none`; one of any other section
  prints no comments line, and `--json` no `comments` key. So `none`
  means only that the paragraph has no official comments.
- **§7, `--latest`.** It never asks for a date after eCFR's "up to date as
  of": a newer Supplement I version dated after it exits 1, saying its
  slice can't be checked until then, and no XML is asked for (N1). The
  owner's option text stands ("slices out 41() and hashes it"), and the
  output claims only what is checked: the newer version's 41() text hashes
  to the stored `sha256_text`, with no tree compared (N2). Every line
  about a newer version with the stored slice is information (N3). The
  help texts, plan step 6 and stage 04 say what it does, the "doesn't
  build" exit too.
- **§8, govinfo.** FDSYS's TITLE is admitted only in an appendix granule
  (N4); the VOL and EAR errors name an appendix granule as one (N5a); one
  predicate decides whether a source is the slice, for the client's URL
  and the reader alike (N5b).
- **§9, the resolver's cost.** `text` checks 1024.41 once per call: the
  comments line reuses the check the call already made.

The implementer's choices in round 1:
- The two predicates are `parse.EndsComments`, which takes the part from
  the section ("1024" from "1024.41"), and `parse.CommentHeading`, the one
  test `headingLead` makes ("41(" or "Paragraph 41(" at the `<P>`'s
  start, by text alone); `internal/govinfo` calls both. A `<P>` in a
  heading's form is refused outside the slice before it as well as after
  it, as the invariant reads ("every 41() comment … in `tree.json` or
  refused"; round 6, 1a, limits it).
- `parse.Tree.HeadingFrom` names the opening element and its line for a
  message ("<HD2> at line 352"); it is not in `tree.json`.
- `anchors.CheckStoredOn` is `CheckStored` of a slice given the check of
  the section it interprets; `lookup`'s comments line calls it.
- `ecfr.Source.isSlice` (`Interprets` set) is the one predicate of a
  slice, for the URL, the reader, `--latest`, `text`'s corpus,
  `commentsOn` and what its raw XML is read as and against
  (`interpreted`, which round 6 adds here).
- `newer` takes the date eCFR is up to date as of, from the `titles.json`
  every fetch reads first, as `latest()` has it.

The chief of staff's rulings on PR #13's round-2 review (agent,
2026-11-29), reconciled from the code and record confirms of round 1 at
`a621438` (Codex's review found none), each fixed at its root, test
first:
- **§1, only another section's or appendix's comments end the slice.**
  Round 1's §1 said "opens another section's or appendix's commentary",
  and the code must say the same: a section heading ends the slice only
  in `OpensComments`' shape, the part, a section number other than the
  sliced section's, then the dash or the White_Space run; an appendix
  heading only as "Appendix " followed by a name. Any other heading
  element inside the slice fails, every heading naming 1024.41 among them
  ("§ 1024.41(k)(5) continued", "Section 1024.41, continued", a bare
  "§ 1024.41"), each of which round 1 let end the slice, dropping the
  comments after it, in `parse` and govinfo alike.
- **§2, any block outside the slice.** The refusal of a 41() comment
  heading's form outside the slice applies to heading elements (HD1, HD2,
  HD3) as well as `<P>`, before the slice and after it, in both readers:
  the appendix writes comment headings as HD2 and HD3 elsewhere ("17(k)",
  "Paragraph 5(c)(1).").
- **§3, the near-misses pinned.** "§1024.42", "Section1024.42" and
  "AppendixMS" inside the slice fail, as does an HD reading "§ 41(g)";
  `--latest`, given a latest version dated exactly the date eCFR is up to
  date as of, fetches it and, when its slice hashes to the stored
  `sha256_text`, exits 0.
- **§4, recorded, not changed.** A heading after the 41() comments that
  opens neither another section's nor an appendix's comments refuses the
  whole source until a ruling, by design (Consequences).
- **§5, the record.** The help texts, the package docs, stage 01, the
  Amended lines and this ADR say what rounds 1 and 2 decided.
- **The implementer's departure, accepted.** The implementer's round-1
  refusal of a block in a 41() comment heading's form *before* the slice
  as well as after it, wider than round 1's §1, which named only after,
  stands: it fails closed, and the code confirm found it refuses no
  legitimate text in the served appendix.

The implementer's choices in round 2:
- One reader of the section a heading opens, `parse.commentsOn`, serves
  `OpensComments` and `EndsComments`: "§" or "Section", one White_Space
  character, the section in ASCII digits (`<part>.<number>`), then a
  dash or a space, as `OpensComments` has read it since plan step 8. A
  dash is what ADR 0012's rule counts inside a heading: any Unicode dash
  punctuation (Pd) or the minus sign U+2212 (`isDash`). (Round 5's
  addendum, item 1, corrects "a dash (Pd)" here.) So §1's "the dash or
  the White_Space run" is read in that shape: a
  heading of another section followed by anything else (a bare
  "§ 1024.42", or a no-break space after the number) fails rather than
  ending the slice.
- An appendix's name is what follows "Appendix" and a White_Space run,
  and starts with a letter or a digit.
- `parse -h`, `fetch -h` and `parse.Tree`'s doc say where the slice
  ends. Of these, only `parse -h` says what is refused, and that only a
  literal LF closing one of Supplement I's heading elements is layout;
  its test pins the new words. (Round 6 corrects this: it said all three
  say what is refused.)

The chief of staff's rulings on PR #13's round-3 review (agent,
2026-11-29), reconciled from Codex's review and the round 2 confirm
(code and record together), both at `1621ee6`:
- **§1, the source table says what stored raw XML is.** Found by Codex
  (a P2, https://github.com/Okja-Engineering/reg-corpus/pull/13#discussion_r4734175829)
  and, independently, by the confirm (its F1). Given 1024.41's tree,
  `parse.ParseOn` still read a `<DIV8 TYPE="SECTION">` root, and the one
  check compared only its `N`: with a section of that `N` stored as
  `supplement-i/41`, its hash and citations made to match, `parse` wrote
  an unsliced tree, and `text 1024-41-b-2-i` printed `comments: none`.
  The invariant: everything the source table says about a source's
  identity (its root's element and TYPE, its N, and the section it
  interprets) is checked on the stored raw XML by the one check, before
  anything is written, printed or vouched for. Ruled: a slice source
  reads only a `<DIV9 TYPE="APPENDIX">` root, and its tree must interpret
  exactly the section the table says; a section source reads only a
  `<DIV8 TYPE="SECTION">` root, and its tree interprets nothing; fixed in
  the one parser and the one check, with no test in each command. What
  the commands that don't make that check do is under Consequences.
- **§2, the recorded predicate rules pinned** (the confirm's F2): "§
  1024.42—Relation to § 1024.41" ends the slice; a no-break space after
  the number, a second White_Space character after "§" or "Section", and
  "§ 10245.1" don't end it; an appendix's name may start with a digit.
- **§3, the record** (the confirm's F5, F6 and F7): ADR 0014's Amended
  line names stage 01's `fetch --verify` sentence too; three lines are
  reflowed; and row 16 credits the implementer with the narrower reading
  of the slice's bounds, which the chief of staff accepted.

The implementer's choices in round 3:
- `ParseOn`'s `on` alone says the kind: nil, a section; else the appendix,
  whose tree's `Interprets` is `on`'s section. The other kind's root fails
  as any other does, Malformed at the root, naming the one root read ("the
  root element is not <DIV9 TYPE=\"APPENDIX\">"), so each command's words
  for a raw file that doesn't build (ADR 0015) hold.
- The section interpreted is compared beside the `N`, the check's fourth
  step, before the citations. It also covers what Codex didn't report:
  `CheckStoredOn` took the section's check its caller gave it, whichever
  section that was, so given 1024.30's check it vouched for a slice of
  1024.30's comments as `supplement-i/41`, and given a check with no tree,
  for a section. No command passed either.
- `Derived.On` is the tree the build was given, with no condition.
- One test reads, for every source in the table, each pairing of element,
  TYPE, `N` and content it lists (both elements, both TYPEs, the source's
  `N` and two others, a section's content and a slice's), and only the
  root `Source.root` gives, around the source's own content, is read; it
  also checks that the table's Kind and `Interprets` agree. Round 4 adds
  each element and TYPE in lower case, and round 5 each upper-case TYPE
  with one space before it or one after it.

The chief of staff's rulings on PR #13's round-4 review (agent,
2026-11-29), reconciled from the round 3 confirm (code and record
together; seven LOW findings, N1 to N7, and no wrong accept or refusal)
and the implementer's round-3 report, both at `b63991e`, where Codex's
code review found none. No accept or refusal decision changes:
- **Item 1, how far round 3's invariant reaches** (the implementer's
  question). It covers the commands that derive, print or vouch for rule
  text: `parse`, `text`, `fetch --verify`, and `fetch --latest` on the
  slice. This PR does not extend it to a section's `fetch --latest`, or
  to `meta set` on any source. The reasons, and the follow-up, are under
  Consequences, as is what `meta set` reads (N4).
- **Item 2, the source lists** (the implementer's report): `meta set -h`
  and `internal/ecfr/doc.go` on `fetch` left out `supplement-i/41`, and
  the latter gave every source a section's root. Each usage that lists a
  command's sources is tested against the source table.
- **Items 3 and 4, two pins.** The root's element and TYPE are matched
  exactly, case too (N1), and the other kind, another `N` and another
  section interpreted are refused before the citations are read (N2).
- **Item 5:** `fetch -h`'s `--verify` step 1 says the kind read and the
  section interpreted, as `parse -h` and `text -h` do (N3).
- **Item 6:** the parser names its root one way, by the kind read; a
  section's messages stay byte for byte main's (N5).
- **Item 7:** this record. N6 and N7 are in PR #13's body, which the
  chief of staff corrects.

The implementer's choices in round 4:
- One method, `parser.element`, names the root, "the section element" or
  "the appendix element", in the parser's messages that use it:
  "unexpected … before", "text outside" and "… has no N attribute" (in
  `root`); "text directly in", "unexpected … in", "… has no <HEAD>" and,
  for a section, "… has no <P>" (in `section`); and "content after" (in
  `end`). No other message uses it: for instance, the one that refuses a
  namespaced root names the XML's own element, and the one that refuses a
  root of another name or TYPE gives the start tag wanted, as before.
  (Round 5, S1, limits this to the messages that use it, and round 6
  gives examples in place of a list of the others.) Since `b63991e` four
  messages change, for an appendix alone: a processing instruction before
  the root, a comment before it ("unexpected … before the appendix
  element"), a byte-order mark ("text outside the appendix element"), and
  a comment or processing instruction after the root ("content after the
  appendix element").
- The source table isn't exported, so the test of the usages reads it
  from the error an unknown section gets, and holds `regcorpus help` and
  the `-h` of `fetch`, `meta` and `parse` to it, in its order. A command
  whose usage takes a section fails the test until its list is added. No
  test reads the package docs.
- The test of the order pins the kind and the `N` for a section and for
  the slice, and the section interpreted for the slice, each beside the
  source's own raw file, which gets past those checks and is refused by
  the citations (round 6's wording).

The chief of staff's rulings on PR #13's round-5 review (agent,
2026-11-29), reconciled from the round 4 confirm (one hunter, code and
record), at `0574ce6`, where Codex's code review had no findings (its
security review completed, but its status gives no result either way).
The confirm found no wrong accept, refusal or output. It reported F1 and
F2 as real and S1 and S2 as suspected, all four LOW; the chief of staff
checked each against the code and classified it REAL. No decision or
message changes. Before the addendum below, no help text or output
changes either, and non-test code changes only in its comments; the
addendum changes two passages of `parse -h`, and no other non-test code:
- **F1:** the doc of `lookup`'s `Corpus.Anchor` still described `text`
  before plan step 8. Ruled: its whole ordered list is rewritten from the
  code, and every case where `--json` has no `comments` key is given.
- **F2 and S1:** `parser.element`'s comment, its test's, the parse
  package doc and round 4's choice above claimed more about how messages
  name the root than is true. Ruled: each is limited to what is true, the
  messages that use `parser.element`; the test covers ten for each kind.
- **S2:** the confirm's mutant B5, a parser that trims white space around
  TYPE, survived. Ruled: both identity tests try a TYPE with white space
  around it, for both kinds. The code already compared TYPE exactly.
- **Item 5, the class F1 belongs to:** text on main that this PR made
  false. Earlier rounds swept the help texts, the package docs and this
  record, but not the comments on functions, types and fields. Ruled:
  every comment in each non-test Go file this PR changes is read against
  the code; what this PR made false is fixed, and a list of an order,
  cases or inputs that it left incomplete is completed; wording that is
  still true stays; and what was already false on main for another reason
  is reported and left alone. What the changed test files' comments on
  this PR's behavior say a test covers is checked too.
- **Item 6:** this record.

The implementer's choices in round 5:
- The white space tried is one space, before or after an upper-case
  TYPE, and no other.
- `parser.element`'s comment lists the messages that use it, as round 4's
  choice above now does, and the parse package doc refers to that
  comment rather than listing them again. Round 4's item 6 stays as
  ruled: "one way" is about the messages that use `parser.element`.

The chief of staff's rulings in round 5's addendum (agent, 2026-11-30),
on the three questions in the round 5 fixer's report, at `b659213`. The
chief of staff checked each against the code. No accept or refusal
decision changes, and no non-test code but `parse -h`'s text:
- **Item 1, which dashes count after the section's number:** the record
  changes, not the code. `commentsOn` uses `isDash`, which was on main
  before this PR and is ADR 0012's rule. Row 16 says only "a dash", so it
  agrees. The round 2 choice above said "(Pd)", which was wrong.
  `TestOpensComments` and `TestEndsComments` pin U+2212 there; both pass
  without a code change.
- **Item 2, comment headings in a cite:** plan step 13's to settle, and
  not changed here. What `Runs` and `Join` do is under Consequences.
- **Item 3, two passages of `parse -h`:** the one this PR wrote on what
  is refused outside the slice left out an XREF, and this PR made the one
  that gave each node of `tree.json` a `sha256` false. Ruled: both are
  corrected and pinned in the test of `parse -h`, and the other help
  texts are checked for the same two statements. None makes either
  falsely, so none changes.
- **Item 4:** this record.

The implementer's choices in round 5's addendum:
- For `tree.json`, `parse -h` says what stage 01 says: each anchor's node
  has the `sha256`, and a Supplement I comment heading, no anchor, has
  none.
- `fetch -h`'s `--verify` step 2 stays. It says the nodes are compared,
  "each with the same sha256 of its normalized own text", not that each
  holds one, and `compareTrees` compares a comment heading by that hash
  too. (Round 6, C-A10, changes that text to say that a comment
  heading's hash is worked out, since `tree.json` gives it none.)

The chief of staff's rulings on PR #13's round-6 review (agent,
2026-11-30), reconciled from the round 5 confirm and four full reads of
what this PR wrote or affected: A, parse and govinfo; B, anchors, l0 and
lookup; C, ecfr, `cmd/regcorpus` and the help texts; and D, the record.
All were at `2420f01`, where Codex's code review had no findings (its
security review completed, but its status gives no result either way).
The confirm reported one finding as real and two as suspected (K1 to
K3), all LOW and in comments; the four reads reported 43 as real and 60
as ambiguous (an ID such as A-F1 is the lens and its finding). The chief
of staff checked A-F1, A-F2, A-A3, C-R1 and K1 to K3 against the code and
ruled them real, and left each of the others for the implementer to
check. A-F1 and C-R1 are MEDIUM. 1a changes what is refused and 1b what
is printed; the other fixes change only help text, tests, comments and
the record (this ADR, the Amended lines, the spec, the plan and the
stages):
- **1a (A-F1), a heading outside the slice that names 1024.41.** Outside
  the slice, before or after it, a heading element (HD1, HD2 or HD3) that
  names the sliced section fails, in `parse` and govinfo alike, through
  one predicate. It names the section when its text, read as the openers'
  is (below), starts with "§" or "Section", one White_Space character
  and the section's number, which doesn't continue as a longer one:
  1024.41 is named, 1024.410 and 1024.41a are not, and anything else, or
  nothing, may follow. A second heading that opens 1024.41's comments
  keeps its own error. Until now, a heading outside the slice that named
  1024.41 without opening its comments was skipped, with the comments
  after it: "§ 1024.41(k)(5) continued" after Appendix MS's heading, for
  one. The stored appendix and the committed granule hold none. This
  changes what is refused, and limits round 1's §1, whose claim ("Every
  41() comment in the stored appendix is in `tree.json` or refused") is
  wider than what the code refuses, after this ruling too. The ruling
  isn't extended to `<P>`s or to other forms, such as "§ 41(k)(5)." or
  "Paragraphs 41(k)(4) and (5).": no list of forms can be complete, and
  refusing a `<P>` that starts with the section's name could stop the
  source over ordinary text. So the text that said no comment is dropped
  unread now says what is refused instead, and the limit is under
  Consequences. The text tested, the openers' too, is the element's
  character data: `parse` first deletes its closing layout
  (`closingLayout`), govinfo each run's layout (`Layout`), and nothing
  else is deleted or normalized. (Round 7, T5, corrects "after the
  normalization the openers get".)
- **1b (C-R1), `--latest`'s reissue notes.** The line about a possible
  reissue of the stored date is printed whatever the outcome, as on main,
  once the version list is read. This PR's early returns skipped it for
  `supplement-i/41` when a newer latest version that removed nothing had
  a changed slice, or XML that didn't build, was dated after the date
  eCFR is up to date as of, or couldn't be fetched. No exit code changes,
  nor any line of a run that exits 0, or of a section's. The notes have
  one copy of the loop.
- **A-F2, the code stays.** `<P><I>1.</I> i. Text.</P>` and
  `<P><I>1. </I>i. Text.</P>` are read as comment 1, with no heading, and
  its sub-item i, and `<P><I>1.</I> Text.</P>` is refused (Malformed).
  This is the chief of staff's reading of round 1's §3, as row 16 says: a
  sub-item may follow a comment's number or its italic heading. No text
  is dropped.
- **A-A3, the code stays.** A range or a second paragraph in a comment
  heading fails only when it is written with a "(": "41(g)(1)–3" names
  (g)(1). Nothing after the label is parsed, since it is the paragraph's
  title, and a dash there could be ordinary. Row 16, its copy here and
  the comments are limited to that.
- **Text.** Each other finding is checked against the code. If it is
  real, it is corrected, and if it is ambiguous, it is reworded, with the
  least change, to be true either way; the owner's quoted words never
  change. The same statement is corrected wherever this PR says it. The
  searches covered section wording applied to the slice, and summaries
  that left out a caller or a kind of source; lists that left out comment
  IDs; "comment" with or without its sub-items; shortened `--latest`
  conditions; three-source or section-only wording in test comments;
  copies of one fact that weren't all updated; and claims about the order
  of checks.
- **Not changed.** No message or printed line changes but 1a's new
  errors, 1b's notes and the help text. The messages and lines that
  A-F7, A-A6, A-A12, A-A19, C-A10 and C-A12 are about stay. A-F7's is a
  section's message too, and those stay byte for byte main's. A-A6's,
  A-A12's and A-A19's refusals are right, and their messages still show
  where they fail. C-A10's line is right for the hashes it compares.
  C-A12's line is main's, and the help calls every source a `<section>`.
  Text already false, incomplete or loose on main stays, but for
  `SectionText`'s comment (M1), which shares a sentence with a finding,
  and any sentence a fix rewrites anyway.
- **This record.** Where a finding shows that earlier text here is false,
  the text is corrected. Some corrections carry a note, some are named in
  the last of the implementer's choices in round 6, below, and PR #13's
  commits show all of them.

The implementer's choices in round 6:
- The predicate is `parse.NamesSection`. `commentsOn` stays the one
  reader of "§" or "Section" and a section's number: it now also returns
  the section when what follows the number is no dash or space, and no
  letter or digit (Unicode's). `OpensComments` and `EndsComments` read
  what they did. (The chief of staff's examples are 1024.410 and
  1024.41a; that any letter or digit right after the number makes it
  another's is this reading, which round 7, T7, accepts.)
- Outside the slice, one pass over the blocks, in document order, tests
  each for a 41() comment heading's form and for a heading that names the
  section, and the first to match either is reported. No block is both,
  so the order of the two tests within a block can't matter. A second
  heading that opens 1024.41's comments is refused before either, as it
  was.
- In `internal/ecfr`, `newer` has one return after it reads the version
  list and finds where the stored version stands in it: it adds
  `reissueNotes`' lines after those of `decide`, which returns what
  decides and its error. So the notes come after the other lines on every
  such path, as they did where they were printed. An empty version list
  is still an error, with no line.
- The same conditions say which version `--latest` fetches for
  `supplement-i/41`, in the help's summaries too: eCFR's latest, when it
  is newer, removed nothing and is dated no later than the date eCFR is up
  to date as of. "Doesn't build" is said of fetched XML, since a
  response that isn't UTF-8, isn't well-formed XML or has another root
  exits 2, as before.
- Most help passages were pinned in the red commit. Three were pinned in
  the green commit, each seen to fail before its help changed: `text -h`'s
  Exit 1 passage (B-A13), and `fetch -h`'s `--latest` summary and its
  Exit 0. The green commit also corrects one of red's pins, govinfo's
  heading with a thin space, whose error quotes that character as an
  escape.
- Round 6 also changes these, among others:
  - above: the parentheses after calls 2, 4 and 7; where the slice ends,
    in F2's amendment and in what was built; and, in the choice on
    `--latest`'s check of a slice's stored files, what `--verify`'s first
    step calls;
  - under Consequences: what gives back `sha256_text`; `--latest`'s
    conditions; what fails inside and outside the slice; where a heading
    is a known stop; and that the stored-state check parses no XML, where
    it said it reads none.

The chief of staff's rulings on PR #13's round-7 review (agent,
2026-11-30), reconciled from two final confirms, one of the code and one
of the record, both at `faa715e`, where Codex's code review had no
findings (its security review completed, but its status gives no result
either way). By their labels, the code confirm reported three findings
as real and one as suspected, plus test gaps. The record confirm
reported five as real and one as suspected, three of them wholly or
partly in PR #13's body. All were LOW, and none was about behavior. The
only non-test code that changes is one passage of `fetch -h` (T4):
- **S1 to S4, tests.** Each passes on `faa715e`'s code: what makes a
  heading's text name 1024.41 (`TestNamesSection`, S1); a heading that
  names it as the appendix's last block, in `parse` and govinfo (S2); the
  line that refuses `supplement-i/41` when `fetch --verify` covers every
  source (S3); and one reissue note for a late or malformed `issue_date`
  that two entries for the stored date share, and none for `""` or null
  (S4).
- **T1 to T4, text.** Corrected: in `internal/parse/doc.go`, where an
  error about an italic comment number's heading is (T1) and which
  `<P>`s fail as Unplaceable rather than Unlabeled (T2); in
  `latest_test.go`'s header, which latest versions let `--latest` exit 0
  for a section and which make it exit 1 (T3). Comments and `fetch -h`
  now say that an `issue_date` of `""` or null gets no note (T4).
- **T5, the code stays.** After "§" or "Section", 1a's test reads one
  White_Space character, as the openers do, so a heading with two spaces
  there doesn't name the section. That is part of 1a's limit
  (Consequences).
- **T7, accepted.** Round 6's ruling was only that the number doesn't
  continue as a longer one, with 1024.410 and 1024.41a as examples. The
  implementer's reading, that any letter or digit right after it makes it
  another section's, is accepted, and row 16 and its copy say so.
- **T6, T8 and T9, this record.** What it says about marking round 6's
  corrections (T6) and about the order of round 6's two tests outside the
  slice (T8) is reworded, and round 7 is recorded (T9).

The implementer's choices in round 7:
- T1 and T2 point to `italicHeading`'s and `commentAt`'s comments rather
  than repeat them.
- The header T3 corrects also says that a possible reissue is told by its
  `issue_date`.
- The pin of `fetch -h`'s sentence on the notes holds the whole sentence
  and replaces round 6's pin of its end. It fails on `faa715e`'s code.

## Spec changes
- `docs/03-spec.md`:
  - Decisions-table row 16 is added, this line exactly (its link is
    relative to `docs/`):

    ```
    | 16 | How is Supplement I's 41() slice stored, parsed, hashed, versioned and verified, and how does `text` reach its comments? | Supplement I to Part 1024 is one source, `supplement-i/41` (`cfr: "12 CFR Part 1024, Supplement I, Section 1024.41"`, `tier: regulator_interpretation`, `role: inventoried`), fetched whole as eCFR's appendix (`<DIV9 TYPE="APPENDIX">`): its raw XML is the whole appendix, whose form is checked, and its derived files are the slice from the heading element (HD1, HD2 or HD3) that opens the comments on 1024.41 to the next heading element that opens the comments on another section of part 1024 ("§" or "Section", one White_Space character, a section of part 1024 other than 1024.41, then a dash or a space) or on an appendix ("Appendix", White_Space and a name), or to the appendix's end. A second heading element that opens the comments on 1024.41 fails anywhere. Inside the slice, so do an XREF and any other heading element, one naming 1024.41 among them, and so does a slice with no `<P>`. Outside it, before or after, so do a heading element that names 1024.41 without opening its comments ("§" or "Section", one White_Space character and 1024.41, with no letter or digit right after it) and any block whose text starts as a comment heading's does ("41(" or "Paragraph 41("); a comment on 1024.41 there, under no form that fails, is neither read nor refused. The source table, not the stored raw XML, says what that XML is read as: a section only from a `<DIV8 TYPE="SECTION">` root, its tree interpreting nothing, and the slice only from a `<DIV9 TYPE="APPENDIX">` root, its tree interpreting exactly 1024.41; any other root, `N` or section interpreted is refused by the one check (decision 15) before `parse` writes, `text` prints, `fetch --verify` vouches for it or `fetch --latest` on the slice reports. One parser reads it: a comment heading ("41(b)(2)(i) Requirements." or "Paragraph 41(b)(2)(i)(B).", one `<I>` holding the whole `<P>`) must name exactly one paragraph of 1024.41's stored tree, checked as `text` checks it, each after the last in that tree's document order (any paragraph may have none; a repeat, a step back, and a range or second paragraph written with a "(" fail); comments ("1.") and sub-items ("i.") count by decision 12's lead rule, read as written (a sub-item may follow a comment's number or its italic heading), numbered from 1 under each heading and from i under each comment. A heading is a node of `tree.json` with the path of the paragraph it names and no anchor ID or `sha256` of its own; a comment's anchor ID is that paragraph's, `interp` and its number (`1024-41-b-2-i-interp-1`), and a sub-item's adds its lowercase roman numeral (`1024-41-b-interp-1-ii`). `sha256_text` covers the opening heading, one space and every comment heading's, comment's and sub-item's own text joined as decision 13 joins them, normalized as one string, and not the appendix's title, its citation note or other sections' comments. In one of Supplement I's heading elements, the last LF and up to 12 spaces after it are layout and are deleted, as decision 14 deletes govinfo's, when nothing but spaces follows that LF, the LF and each of those spaces are written as themselves, and no CR, so written, comes right before the LF; any more of those spaces are text, a CR is not layout, a section's heading has none, and the raw XML stays as served. `version_effective_date` and `version_fr_citations` describe the stored appendix version, by decision 11's rule through the appendix's citation note. `fetch --verify` checks the slice as decision 14 checks a section, its govinfo half reading the 2026 edition's granule of Supplement I by its package path (volume 8, checked; the link service has none for an appendix), sliced alike. `fetch --latest` fetches eCFR's latest appendix version when it is newer, removed nothing and is dated no later than the date eCFR is up to date as of (one that removed nothing and is dated after it exits 1, unfetched), and builds its slice: fetched XML that doesn't build, or a `sha256_text` other than the stored one, exits 1, and the stored one is information only, each line about that version marked so; a request that fails, or a response that isn't UTF-8, isn't well-formed XML or has another root, exits 2; no tree is compared, so a version with the stored text and another tree passes `--latest` and fails `--verify`. `regcorpus text` resolves comment anchors, and a regulation anchor of a section whose comments the corpus keeps (1024.41) also prints a `comments:` line with the IDs of the comments on it, or `none`, never their text (`comments` in `--json`), and one of any other section no such line or key (the owner's calls: everything incl. govinfo, the version fields of the appendix version, the heading and comment headings in `sha256_text`, headings not anchors, only a changed slice failing `--latest`, the comments line, and the closing line break of Supplement I's heading elements as layout; the slice's bounds and what fails inside and outside it, what stored raw XML is read as, the ID form, the heading rules, what headings resolve against, the lead rule, the identity, govinfo's granule, where layout stops (no CR, no section heading), `--latest`'s date bound and wording, and where the comments line is printed: the chief of staff's rulings; a heading's node and its form (one `<I>` holding the whole `<P>`), layout only as written, the volume pinned and checked, no citation note in the slice, the `comments` key, and, accepted by the chief of staff, the narrower reading of the slice's bounds (a dash or a space after the section's number, and an appendix's name starting with a letter or a digit), a block in a comment heading's form refused before the slice too, and any letter or digit right after 1024.41 making it another section's number: the implementer's choices). [ADR 0016](adr/0016-supplement-i-comments-are-a-sliced-source.md) |
    ```
  - Decisions-table row 11, its answer: "… Supplement I is open until
    plan step 8." → "… For Supplement I's 41() slice, both fields
    describe the stored appendix version, by the same rule through the
    appendix's citation note (decision 16)."
  - Decisions-table row 13, its answer: "…, not the citation note; for
    the Supplement I 41() slice it is open until plan step 8 (the owner's
    calls; …" → "…, not the citation note; for the Supplement I 41()
    slice it covers the heading that opens the 41() comments, one space
    and every comment heading, comment and sub-item so joined (decision
    16) (the owner's calls; …".
  - Decisions-table row 14, its answer: "… Stage 04's release check runs
    `fetch --verify` too. No schema change …" → "… Stage 04's release
    check runs `fetch --verify` too. Supplement I's 41() slice is checked
    as a section is, with the differences decision 16 gives. No schema
    change …".
  - Decisions-table row 15, its answer: "… and every field of its
    source's `meta.yaml` as stored (`--json`: the same, as one JSON
    object). It reads …" → "… and every field of its source's `meta.yaml`
    as stored (`--json`: the same, as one JSON object); a regulation
    anchor of a section whose comments the corpus keeps (1024.41) also
    prints the IDs of the official comments on it, or `none`, and one of
    any other section prints no such line (decision 16). It reads …",
    and "an anchor a later plan step builds (1024.30's and 1024.31's,
    step 9; Supplement I's comments on 1024.41, step 8)" → "an anchor a
    later plan step builds (1024.30's and 1024.31's, step 9)"; and "the
    raw XML builds and is the source's section, its citation note cites"
    → "the raw XML builds as the source's kind, is the source's section
    and interprets what the source does (decision 16), its citation note
    cites"; and "are what it derives. `version_effective_date`," → "are
    what it derives. For a paragraph of 1024.41, or a comment or sub-item
    on it, it also reads and checks the other of the two sources, 1024.41
    and Supplement I's 41() slice, the same way (decision 16).
    `version_effective_date`,".
  - Decisions-table row 14, its answer: "A version is its date plus its
    normalized text: the tree's node paths in order, each node's `sha256`,
    and `sha256_text`." → "A version is its date plus its normalized
    text: the tree's node paths in order, each node's `sha256` (a
    Supplement I comment heading, which has none, by the `sha256` of its
    own text; decision 16), and `sha256_text`."
  - Definitions, Anchor: "one official comment
    (`1024-41-b-2-i-interp-1`), or a definition" → "one official comment
    (`1024-41-b-2-i-interp-1`) or one of its sub-items
    (`1024-41-b-interp-1-i`), or a definition".
  - Definitions, Normalized text: "Each `tree.json` node carries the
    `sha256` of its whole normalized own text," → "Each `tree.json` node
    but a Supplement I comment heading, which is no anchor (decision 16),
    carries the `sha256` of its whole normalized own text,".
  - Definitions, Normalized text: "For the Supplement I 41() slice, what
    `sha256_text` covers is open until plan step 8." → "For the Supplement
    I 41() slice, `sha256_text` hashes the heading that opens the 41()
    comments, one space, then every comment heading's, comment's and
    sub-item's own text joined the same way, normalized as one string
    (decision 16)."
  - R1b, its first bullet: "- eCFR lists a version of any stored section
    dated after its `source_version_date`" → "- eCFR lists a version of
    any stored section dated after its `source_version_date` (for
    Supplement I, a newer latest version that removed nothing, dated no
    later than the date eCFR is up to date as of, whose 41() slice hashes
    to the stored `sha256_text`, is information only; decision 16)".
  - R8: "its `sha256`, its children's anchor IDs and its source's
    `meta.yaml`; `<anchor>` is" → "its `sha256`, its children's anchor
    IDs, for a regulation anchor of a section whose comments the corpus
    keeps (1024.41) the IDs of the official comments on it, or `none`
    (decision 16), and its source's `meta.yaml`; `<anchor>` is".
  - R1's acceptance item: "(node paths in order, each node's `sha256`)" →
    "(node paths in order, each node's `sha256`, a Supplement I comment
    heading's computed from its own text; decision 16)".
  - Granularity, Change detection: "each node has its own hash," → "each
    anchor's node has its own hash (a Supplement I comment heading, no
    anchor, has none; decision 16),".
  - L0 `meta.yaml`, the `version_fr_citations` line's comment: "…;
    Supplement I: open until plan step 8" → "…; Supplement I: the same,
    for the stored appendix version (decision 16)".
  - Upstream, "Official-edition check": "each section's granule XML,
    through govinfo's link service, kept at run time only" → "each
    section's granule XML, through govinfo's link service, and Supplement
    I's, by its package path (decision 16), kept at run time only", and
    "as a test fixture, as 1024.41's is (decision 14)." → "as a test
    fixture, as 1024.41's and Supplement I's are (decision 14)."
  - Upstream, "Change labels": "as the stored raw XML's citation note
    cites it (decision 11)." → "as the stored raw XML's citation note
    cites it (decision 11), and for Supplement I's 41() slice, by the same
    rule, the page the appendix's citation note cites for the stored
    appendix version (decision 16)."
  - Header "**Amended:** … 2026-11-26 by ADR 0015" → "…; 2026-11-29 by
    ADR 0016".
- `docs/04-plan.md`:
  - Header "**Amended:** … 2026-11-26 by ADR 0015" → "…; 2026-11-29 by
    ADR 0016".
  - Files: `internal/govinfo/` "the govinfo 2026 granule: its checks, the
    layout rule, heading and paragraphs (ADR 0014)" → "the govinfo 2026
    granule: its checks, the layout rule, heading and paragraphs (ADR
    0014); Supplement I's, sliced to its 41() comments (ADR 0016)".
  - Upstream calls, "eCFR text": "`full/{date}/title-12.xml?part=1024&section=<section>`.
    Send gzip" → "`full/{date}/title-12.xml?part=1024&section=<section>`,
    or for Supplement I `?part=1024&appendix=Supplement I to Part 1024`
    (ADR 0016). Send gzip".
  - Upstream calls, "Federal Register": "the amendment page the stored
    XML's `<CITA>` cites (ADR 0011)." → "the amendment page the stored
    XML's `<CITA>` cites (ADR 0011), and for Supplement I, by the same
    rule, the page the appendix's `<CITA>` cites for the stored appendix
    version (ADR 0016)."
  - Upstream calls, "govinfo": "which redirects on govinfo's host to the
    section's granule XML (ADR 0014)." → "which redirects on govinfo's
    host to the section's granule XML (ADR 0014); Supplement I's granule,
    by its package path,
    `/content/pkg/CFR-2026-title12-vol8/xml/CFR-2026-title12-vol8-part1024-appI.xml`
    (ADR 0016)."
  - Step 5: "   - Generate `text.md` from the tree: the section as it
    reads, verbatim." → "   - Generate `text.md` from the tree: the
    section (or Supplement I's 41() slice, ADR 0016) as it reads,
    verbatim."; "write a per-node `sha256` of normalized own text into
    `tree.json`." → "write a per-node `sha256` of normalized own text into
    `tree.json` (each anchor's node; a Supplement I comment heading has
    none, ADR 0016)."; and "   - Write 1024.41's files; 1024.30's and
    1024.31's are step 9's." → "   - Write 1024.41's files; Supplement
    I's are step 8's, 1024.30's and 1024.31's step 9's."
  - Step 6: "the tree's node paths in order, each node's `sha256`, and
    `sha256_text` (spec decision 14)." → "the tree's node paths in order,
    each node's `sha256` (a Supplement I comment heading, which has none,
    by the `sha256` of its own text; ADR 0016), and `sha256_text` (spec
    decision 14)."
  - Step 6: "   - `--verify` covers 1024.41; 1024.30 and 1024.31 are step
    9's. `--latest` covers all three, writes nothing, and exits 1 when
    eCFR's latest version is newer or older than the stored one, or
    removed the section." → "   - `--verify` covers 1024.41; Supplement
    I is step 8's, 1024.30 and 1024.31 step 9's. `--latest` covers all
    three, writes nothing, and exits 1 when eCFR's latest version is
    newer or older than the stored one, or removed the section; step 8
    adds Supplement I, whose newer latest version, if it removed nothing,
    exits 1 when it is dated after the date eCFR is up to date as of, its
    fetched XML doesn't build, or its 41() slice has another
    `sha256_text` than the stored one, and is information when that slice
    has the stored one (ADR 0016)."
  - Step 7: "1024.41's anchors resolve; 1024.30's and 1024.31's are step
    9's, Supplement I's step 8's." → "1024.41's anchors resolve;
    1024.30's and 1024.31's are step 9's, Supplement I's step 8's, which
    adds a `comments:` line to 1024.41's and, for a paragraph of 1024.41,
    or a comment or sub-item on it, reads and checks the other of the two
    sources the same way too (ADR 0016)."
  - Step 8: "8. **Supplement I:** parse the whole appendix and slice out
    the 41() comments." → "8. **Supplement I** (ADR 0016): fetch the
    whole appendix and set its version fields; parse it and slice out the
    41() comments; `text`, both halves of `fetch --verify` and `fetch
    --latest`'s slice clause cover them."
- `stages/01-fetch-parse/CONTRACT.md` (`\n` is the file's line break,
  each line after it indented as the file indents it):
  - Outputs, `tree.json` and `text.md`: "- `tree.json`: the parsed tree;
    each node carries the `sha256` of its normalized own text\n  (spec
    decision 13).\n- `text.md`: generated from `tree.json`: the section as
    it reads, verbatim, with no\n  markup but the \"# \" that starts its
    heading line." → "- `tree.json`: the parsed tree; each anchor's node
    carries the `sha256` of its normalized\n  own text (spec decision 13);
    a Supplement I comment heading, no anchor, has none\n  (ADR 0016).\n-
    `text.md`: generated from `tree.json`: the section, or Supplement I's
    41() slice, as it\n  reads, verbatim, with no markup but the \"# \"
    that starts its heading line."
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
  - Check that ends it, `fetch --verify`: "node's `sha256`) and" →
    "node's `sha256`, a Supplement I comment heading's computed from its
    own text;\n  ADR 0016) and".
  - Check that ends it, `make test`: "and `sha256_text` are what
    `regcorpus parse` makes from its raw XML." → "and `sha256_text` are
    what `regcorpus parse` makes from its raw XML; from plan step
    8,\n  Supplement I's too."
  - Check that ends it, `fetch --latest`: "information only. From plan
    step 8 it also means the fresh Supplement I 41()\n  slice hash equals
    the stored one." → "information only. For Supplement I, a newer latest
    version that removed nothing,\n  dated no later than the date eCFR is
    up to date as of, is fetched and its 41() slice\n  decides: fetched
    XML that doesn't build, or a slice with another `sha256_text`
    than\n  the stored one, exits 1, and a slice with the stored one is
    information only; one\n  that removed nothing and is dated after that
    date is not fetched and exits 1\n  (ADR 0016)."
- `stages/04-release/CONTRACT.md`, Check that ends it, step 1 (`\n` as
  above): "or a removed latest version exits 1) and the Supplement I 41()
  slice is\n   unchanged." → "or a removed latest version exits 1), but
  for Supplement I a newer latest\n   version that removed nothing, dated
  no later than the date eCFR is up to\n   date as of, whose 41() slice
  hashes to the stored `sha256_text`, is\n   information and exits 0; one
  whose fetched XML doesn't build or whose\n   slice has another
  `sha256_text`, or one that removed nothing and is dated\n   after that
  date, exits 1 (spec decision 16)."
- `docs/adr/README.md`, the index, gains the line "| [0016](0016-supplement-i-comments-are-a-sliced-source.md) | Supplement I's 41() comments are one sliced source; their headings resolve against 1024.41 and are not anchors | Accepted |".
- Amended lines, each added to the header, below any there:
  - ADR 0011: "- **Amended:** 2026-11-29 by ADR 0016. The Decision's \"The owner made no call for Supplement I: its two fields are open until plan step 8\", the Consequences' \"Supplement I (plan step 8) will need the owner's call for its two fields\", and its Spec changes' \"Supplement I is open until plan step 8\" (row 11), \"Supplement I: open until plan step 8\" (L0 `meta.yaml`) and \"`regcorpus meta set` sets both fields for these three. Supplement I's two fields are open until plan step 8\" (stage 01) describe the fields before plan step 8: the owner's F3 call there, \"The appendix version (Recommended)\", applies this ADR's rule unchanged to Supplement I's stored appendix version, through the appendix's citation note: 2025-07-15 and `[\"90 FR 20793\"]`. Its Spec changes' \"`version_fr_citations` records the amendment page as the stored raw XML's citation note cites it (decision 11)\" (Upstream) and \"`version_fr_citations` records the amendment page the stored XML's `<CITA>` cites (ADR 0011)\" (plan, Upstream calls) name 1024.41, 1024.30 and 1024.31, and gain Supplement I, by the same rule."
  - ADR 0013: "- **Amended:** 2026-11-29 by ADR 0016. The Decision's \"A section heading, a node's own text or a citation note (past one LF ending it) that holds a line break … refuses the source (exit 1), rather than being rewritten\" describes `parse` before plan step 8: since then, in one of Supplement I's heading elements (HD1, HD2 or HD3), the last LF and up to 12 spaces after it are layout and are deleted, when nothing but spaces follows that LF, the LF and each of those spaces are written as themselves, and no CR, so written, comes right before the LF (the owner's Q7 call, \"Layout, per ADR 0014 (Recommended)\", asked of those elements alone); a section's HEAD has none, and any other line break in those texts, a CR among them, is still refused (the chief of staff's round-1 ruling on PR #13, §2). F5's \"`# ` and the section heading, a blank line, then each `<P>`'s text (its own texts joined by the F2 rule) with a blank line between, and last the citation note\" describes a section's `text.md`: the slice's starts with `# ` and the heading that opens it, and has no citation note. F6's \"Supplement I has no raw XML yet (step 8)\" and the Decision's \"Today it writes 1024.41's files and refuses 1024.30 and 1024.31\" describe the corpus before plan step 8, which stores Supplement I and writes its files too. F9's \"`parse.Node` gains `sha256`\" holds with the field omitted when empty since plan step 8, as a comment heading's is. Its Spec changes' \"not the citation note; for the Supplement I 41() slice it is open until plan step 8\" (row 13) and \"For the Supplement I 41() slice, what `sha256_text` covers is open until plan step 8\" (Definitions) are closed by the owner's F4 call there. Its Spec changes' \"Each `tree.json` node carries the `sha256` of its whole normalized own text\" (Definitions) and \"`tree.json`: the parsed tree; each node carries the `sha256` of its normalized own text\" (stage 01) hold since plan step 8 for each anchor's node: a Supplement I comment heading, no anchor, has none (the owner's F5 call, \"Not anchors (Recommended)\"). Its Spec changes' \"Generate `text.md` from the tree: the section as it reads, verbatim\" and \"Write 1024.41's files; 1024.30's and 1024.31's are step 9's\" (plan step 5), and \"`text.md`: generated from `tree.json`: the section as it reads, verbatim\", \"its parser goldens are in: today 1024.41's\" and \"and `sha256_text` are what `regcorpus parse` makes from its raw XML\" (stage 01) describe the sources before plan step 8, which adds Supplement I's 41() slice to each. The line above's \"raw XML of another section\" is wider since PR #13's round 3: `parse` also refuses raw XML whose root is another kind's than the source's, and a tree that interprets another section than the source does, through the same check (the chief of staff's round-3 ruling on PR #13, §1)."
  - ADR 0014: "- **Amended:** 2026-11-29 by ADR 0016. The Decision's \"`fetch --latest` stays date-only, as R1b reads\" and F7's \"When eCFR lists a newer version, `fetch --latest` exits 1\" describe the sections: since plan step 8, for Supplement I's 41() slice, `--latest` fetches eCFR's latest appendix version when it is newer, removed nothing and is dated no later than the date eCFR is up to date as of (one that removed nothing and is dated after it exits 1, unfetched), and builds its slice: fetched XML that doesn't build, or a `sha256_text` other than the stored one, exits 1, and the stored one is information (the owner's F11 call, \"Only a changed slice (Recommended)\"; the date bound, the chief of staff's round-1 ruling on PR #13, §7). Its Spec changes' \"`--verify` covers 1024.41; 1024.30 and 1024.31 are step 9's. `--latest` covers all three, writes nothing, and exits 1 when eCFR's latest version is newer or older than the stored one, or removed the section\" (plan step 6), \"information only. From plan step 8 it also means the fresh Supplement I 41() slice hash equals the stored one\" (stage 01, `fetch --latest`) and \"or a removed latest version exits 1) and the Supplement I 41() slice is unchanged\" (stage 04) describe `--latest` before plan step 8, which builds that rule. F10's \"`--verify` covers 1024.41 only and refuses 1024.30 and 1024.31 until plan step 9\", the Consequences' \"`fetch --verify` with no section exits 1 until plan steps 8 and 9, since it refuses 1024.30 and 1024.31 (and Supplement I isn't stored)\" and its Spec changes' \"1024.41 today: 1024.30 and 1024.31 are refused, exit 1, until plan step 9, and Supplement I is plan step 8's\" (stage 01, `fetch --verify`) describe `--verify` before plan step 8, which stores Supplement I and covers it (the owner's F1 call, \"Everything, incl. govinfo\"). Its Spec changes' \"A version is its date plus its normalized text: the tree's node paths in order, each node's `sha256`, and `sha256_text`\" (row 14), \"(node paths in order, each node's `sha256`)\" (R1), \"its tree (node paths in order, each node's `sha256`) and `sha256_text` match a fresh fetch\" (stage 01, `fetch --verify`) and \"the tree's node paths in order, each node's `sha256`, and `sha256_text` (spec decision 14)\" (plan step 6), with the Decision's \"its tree's node paths, their per-node `sha256` and `sha256_text`\" and F6's \"the tree matches when it has the same node paths in the same order, each with the same `sha256`\", compare a Supplement I comment heading, which has no `sha256` (the owner's F5 call), by the `sha256` of its own text, and row 14's \"Stage 04's release check runs `fetch --verify` too. No schema change\" gains that Supplement I's slice is checked as a section is, with decision 16's differences. Its govinfo granule, \"through govinfo's link service\", as its Spec changes' \"each section's granule XML, through govinfo's link service, kept at run time only\" (Upstream), \"which redirects on govinfo's host to the section's granule XML (ADR 0014)\" (plan, Upstream calls), \"XML, through govinfo's link service, kept in the git-ignored `.cache/govinfo/`\" (stage 01) and \"the govinfo 2026 granule: its checks, the layout rule, heading and paragraphs (ADR 0014)\" (plan) give it, is a section's: Supplement I's is read by its package path (`govinfo.SupplementIPath`, volume 8), as the link service has no form for an appendix (the chief of staff's F12). Upstream's \"as a test fixture, as 1024.41's is (decision 14)\" gains Supplement I's granule, a test fixture since plan step 8. The line above's \"which also refuses raw XML of another section\" is wider since PR #13's round 3: that check also refuses raw XML whose root is another kind's than the source's, and a tree that interprets another section than the source does (the chief of staff's round-3 ruling on PR #13, §1)."
  - ADR 0015: "- **Amended:** 2026-11-29 by ADR 0016. Its F5's \"an anchor with an `interp` segment under 1024.41 exits 1\", §5's \"An `interp` segment names plan step 8 only under 1024.41\", the order of checks' \"an `interp` segment (step 8 under 1024.41, else no anchor)\", and the source table's `Comments` (a plan step), as the implementer's choices and the package docs name it, describe `text` before plan step 8: since then `internal/ecfr`'s source table has no `Comments` (the appendix entry's `Interprets` and `commentsOn` replace it), `lookup.Source.Comments` is the source holding a section's comments (`supplement-i/41` for 1024.41), comment anchors resolve, and a regulation anchor of a section whose comments the corpus keeps (1024.41) also prints `comments:`, the IDs of the comments on it, or `none`, and one of any other section no comments line (`comments` in `--json`; the owner's F14 call, \"Add a comments: line (Recommended)\"; where it is printed, the chief of staff's round-1 ruling on PR #13, §6), so `text` on a paragraph of 1024.41, or on a comment or sub-item on one, reads and checks both sources, and prints nothing when either refuses. The output's \"`children: ` and its children's IDs in document order, space-separated, or `none`; `meta.yaml: ` and the source's `meta.yaml` path\" and \"the keys `anchor`, `text`, `sha256`, `children` (an array), `meta_path` and `meta`\" gain that line and that key, each after `children`. In the order of checks' \"then the stored files, through `anchors.CheckStored`\" and \"then the anchor in the derived tree\", a comment's or sub-item's files and tree are Supplement I's, and that check also checks 1024.41's, against which the comment headings resolve. A paragraph that 1024.41's derived tree holds then has Supplement I's files checked, against that tree; an ID it doesn't hold is refused without reading them. Its Context's \"Supplement I is not in the source table (step 8)\" describes the corpus before plan step 8, which adds it. Its Spec changes' \"and every field of its source's `meta.yaml` as stored (`--json`: the same, as one JSON object). It reads\" (row 15) and \"prints one anchor's own text, verbatim, its `sha256`, its children's anchor IDs and its source's `meta.yaml`\" (R8) gain that comments line, row 15's \"are what it derives. `version_effective_date`\" gains that the other source is checked too, and its \"an anchor a later plan step builds (1024.30's and 1024.31's, step 9; Supplement I's comments on 1024.41, step 8)\" (row 15) and \"1024.41's anchors resolve; 1024.30's and 1024.31's are step 9's, Supplement I's step 8's\" (plan step 7) describe `text` before plan step 8, which builds Supplement I's comment anchors and that line. The Consequences' \"What a call costs\" figures are step 7's, before the comments line: since then a call on a paragraph of 1024.41 also builds Supplement I, about 15 ms of CPU in-process and 20 ms a process (ADR 0016, Consequences). Round 2's §2's \"the raw XML's section is the source's\", the implementer's choices' \"the raw XML's section, its citation note, `Derived.Stale`\", \"One: the derived tree's `section` is the source's\" and \"(steps 2 to 5: overrides, `Build`, section, citations)\", and its Spec changes' \"the raw XML builds and is the source's section\" (row 15) give the one check before PR #13's round 3: since then its build reads the raw XML only as the source's kind (a section's root, or Supplement I's appendix root), and its section check also refuses a tree that interprets another section than the source does (the chief of staff's round-3 ruling on PR #13, §1)."
- Package docs: `internal/parse/doc.go`, `internal/anchors/doc.go`,
  `internal/govinfo/doc.go`, `internal/ecfr/doc.go` (its TODO(plan step
  8) is built and removed), `internal/lookup/doc.go` and
  `internal/l0/doc.go` say what plan step 8 built, the first five what
  round 1 changed, `internal/parse/doc.go`, `internal/govinfo/doc.go`,
  `internal/ecfr/doc.go` and `internal/lookup/doc.go` what round 2
  changed, and `internal/parse/doc.go`, `internal/anchors/doc.go`,
  `internal/ecfr/doc.go` and `internal/lookup/doc.go` what round 3
  changed, as `parse -h` and `text -h` do, and `internal/parse/doc.go`
  and `internal/ecfr/doc.go` what round 4 changed, as `fetch -h` and
  `meta -h` do. Round 5 corrects all six, and no help text; its
  addendum corrects `parse -h`, and none of the six. Round 6 corrects all
  six, the top-level usage, `fetch -h`, `parse -h` and `text -h`. Round 7
  corrects `internal/parse/doc.go`, `internal/ecfr/doc.go` and `fetch -h`.
- No other lines. The intent says nothing about step 8; AGENTS.md names
  `supplement-i/41/` and stage 01 already, and stays at 99 lines.

## Consequences
- The 41() comments are first-class L0: 91 anchors (63 comments, 28
  sub-items), each with its own text and `sha256`, each heading proven to
  name a paragraph of 1024.41's stored tree, and a `sha256_text` that
  every printed text, joined with the opening heading and the comment
  headings from `tree.json`, gives back (`internal/ecfr`'s tests on the
  committed corpus).
- Supplement I depends on 1024.41: if 1024.41's stored files refuse, so
  do Supplement I's `parse`, `text`, `--verify` and `--latest`, naming
  both; and `text` on any 1024.41 anchor refuses when Supplement I's
  files refuse.
- `text` costs more: a paragraph of 1024.41 also builds Supplement I for
  its comments line, which checks it against the call's one check of
  1024.41 (round 1, §9). In CPU time (getrusage, user plus system), on an
  Apple M5 Pro at a load average of about 3.5 to 5, two runs each, at
  round 1's green `f726c02`: in-process (`textMain` over 2,000 calls
  after 20 warm-up calls), 15.2 and 15.7 ms for `1024-41-b-2-i` and 15.2
  and 15.3 ms for `1024-41-b-2-i-interp-1`; a whole process
  (`RUSAGE_CHILDREN` over 300 runs after 5 warm-up runs), 20.1 and 20.1
  ms, and 20.1 and 19.4 ms. At `cf85e05`, which checked 1024.41 twice,
  the paragraph took 18.9 and 18.6 ms in-process and 22.1 and 23.0 ms a
  process. ADR 0015's figures, 3.9 to 4.25 ms a call in-process and 7.9
  and 8.0 ms a process run, are step 7's, before the comments line. On
  file in the team's `build/r1/measure/`.
- `--latest` fetches eCFR's latest appendix version when it is newer,
  removed nothing and is dated no later than the date eCFR is up to date
  as of. A newer one that removed nothing and is dated after it exits 1,
  unfetched. An older one, or one that removed the appendix, exits 1 by
  the version list alone. Fetched XML that doesn't build, or a slice whose
  `sha256_text` isn't the stored one, exits 1. A request that fails, or a
  response that isn't UTF-8, isn't well-formed XML or has another root,
  exits 2. A slice that hashes to the stored `sha256_text` passes
  (information), while `--verify` and plain `fetch` still require eCFR's
  latest to be `source_version_date`, so after a change to another
  section's comments alone, once `--latest` can fetch it, `--latest` is
  green and `--verify` red. `--latest` compares `sha256_text` alone, not
  the tree, so a newer version it fetches whose 41() text hashes to the
  stored value but whose tree differs passes `--latest` and fails
  `--verify` (round 1, §7, N2). How any source lands a newer version (raw
  files are store-once) is still undecided, as step 2's PR, #2, recorded
  for Supplement I.
- Each of these fails `parse`, and govinfo's reading, so it stops the
  corpus rather than ending the slice or being skipped (rounds 1 and 2,
  §1 and §2, and round 6, 1a):
  - anywhere, a second heading element that opens the comments on
    1024.41;
  - inside the slice, any other heading element that doesn't open the
    comments on another section of part 1024 or on an appendix, one
    naming 1024.41 among them;
  - outside it, before or after, a heading element that names 1024.41
    without opening its comments, or a block in a 41() comment heading's
    form.
- A limit (round 6, 1a; round 7, T5): a comment on 1024.41 outside the
  slice, under no form that fails there, is neither read nor refused.
  Examples are one under "§ 41(k)(5)." or "Paragraphs 41(k)(4) and (5).",
  under a heading "§  1024.41(k)(5) continued" with two spaces after "§",
  or under a `<P>` that starts "§ 1024.41". No list of forms can be
  complete, and refusing a `<P>` that starts with the section's name could
  stop the source over ordinary text.
- A comment heading's range or second paragraph written with no "(" is
  read as part of its title: "41(g)(1)–3" names (g)(1) (round 6, A-A3).
  Nothing after the label is parsed, since it is the paragraph's title,
  and a dash there could be ordinary.
- An italic comment number can have a sub-item after it and no heading:
  `<P><I>1.</I> i. Text.</P>` and `<P><I>1. </I>i. Text.</P>` are read as
  a comment and its sub-item, and `<P><I>1.</I> Text.</P>` fails. No text
  is dropped (round 6, A-F2).
- A known stop that needs a ruling when it happens (round 2, §4): a
  future heading after the 41() comments, before the heading that would
  end the slice, that doesn't open the comments on another section of
  part 1024 or on an appendix in the shapes above ("Subpart D—…", "Sec.
  1024.42", "§§ 1024.42–43", "Supplement II") refuses the whole source,
  in `parse` and govinfo alike, until a ruling says whether it ends the
  slice. It fails closed, by design.
- Raw XML of another kind or section, or interpreting another section,
  refuses `parse`, `text`, `fetch --verify` and, for Supplement I, `fetch
  --latest` (round 3, §1). `fetch --latest` on a section and `meta set`
  don't refuse it: they make only the stored-state check (`Stored`:
  `meta.yaml`'s identity, the raw file and its hash), which parses no
  XML, and `meta set`, when it sets citations, then checks that the
  whole raw file is well-formed (`parse.WellFormed`) and reads its
  citation note, but never checks the root's identity (round 4, N4).
  Measured at `2c84b37`, offline, on constructed files consistent
  with themselves: `fetch --latest 1024.41` exits 0 with an appendix, or
  a section whose `N` is 1024.30, stored as 1024.41, and `meta set`
  writes `version_effective_date` with either, or with a section stored
  as `supplement-i/41`. Plain `fetch` makes that check too, but refuses
  each of these, since it compares the stored bytes with the XML eCFR
  serves, whose root it has checked. `check --corpus` reads no L0 file
  yet (C6's remaining rules are plan step 13's). That `--latest` on a
  section makes only that check is the implementer's choice above, and
  `meta set`'s check is ADR 0010's. This PR does not extend §1's
  invariant to either (the chief of staff's round-4 ruling on PR #13,
  item 1: an agent's, not the owner's):
  - Neither prints rule text or vouches for it. `parse`, `text` and
    `fetch --verify` refuse the same file, and stage 04 runs `fetch
    --verify` before every release too.
  - For the three sections, both behave as at main. The round 3 confirm
    ran `fetch --latest` and three `meta set`s, offline, on 84 forged
    states of 1024.41, 1024.30 and 1024.31, six of them twice: in all 360
    runs the exit code, the output and the files changed were as at main
    (round 6 corrects "each of 90 forged states"). The implementer's
    re-run of its test found the same at `70548fc` (this PR's base),
    `b63991e` and `214af25`. `meta set` on `supplement-i/41` is new in
    this PR, so main has nothing to compare it with.
  - Whether to extend it goes to the L0-integrity follow-up the owner
    will be offered, with the `verified_on` binding and the forged
    citation note (round 1's S28 and S40: `Cited` checks membership only,
    so any page the note cites passes, and the fresh `sha256_raw` is
    information only, so a forged note with version fields to match
    passes `fetch --verify`).
- An XREF inside the slice fails `parse`: a pending amendment of 41()'s
  comments is seen, not read past.
- A known point for plan step 13 to settle (round 5's addendum, item 2):
  `internal/anchors`' `Runs` and `Join` don't check a node's kind, so a
  comment heading node passed to them is taken as any node is, and two
  comments with a comment heading between them aren't consecutive. A
  heading has no anchor ID, so a caller that resolves a cite's IDs as
  `text` does (`internal/lookup`'s `find`, which skips headings) never
  gets one. No command builds a cite yet: outside the tests, only `Join`
  calls `Runs`, and nothing calls `Join`.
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
- This ADR's PR, PR #13 (https://github.com/Okja-Engineering/reg-corpus/pull/13),
  with the comment quoting the owner's calls and every option offered
  (https://github.com/Okja-Engineering/reg-corpus/pull/13#issuecomment-7264625093);
  its body's "Phase 0 inspection" section holds the inspection note.
- Commits:
  - `87f0903` (red): the tests against stubs, the stored raw XML
    (`supplement-i/41/raw/2025-07-15.xml`, written by `regcorpus fetch`)
    and the govinfo testdata
    (`CFR-2026-title12-vol8-part1024-appI.xml`).
  - `ef33e42` (green): the build and the rest of the stored L0
    (`tree.json`, `text.md`, `meta.yaml`; the `.gitkeep` removed).
  - `cf85e05` (record): this ADR; the spec, the plan and stage 01; the
    index in `docs/adr/README.md`; the Amended lines of ADRs 0011, 0013,
    0014 and 0015; and the package docs.
  - Review round 1: `347c4ed` (red), the tests for the reconciled
    worklist; `f726c02` (green), its fixes; `a621438` (record), round 1 in
    this ADR, the spec, the plan, stages 01 and 04, the Amended lines of
    ADRs 0011, 0013, 0014 and 0015, and the package docs.
  - Review round 2: `e8b25d7` (red), the tests for its worklist;
    `5172af4` (green), its fixes, the help texts of `parse` and `fetch`
    among them; `1621ee6` (record), round 2 in this ADR, the spec's row
    16, stage 01, the Amended lines of ADRs 0011, 0013, 0014 and 0015, and
    the package docs.
  - Review round 3: `1d02250` (red), the tests for its worklist;
    `2c84b37` (green), §1's fix; `b63991e` (record), round 3 in this ADR,
    the spec's rows 15 and 16, the Amended lines of ADRs 0013, 0014 and
    0015, the help texts of `parse`, `text` and (reflowed only) `fetch`,
    and the package docs.
  - Review round 4: `c2108fc` (red), the tests for its worklist;
    `214af25` (green), the parser's messages, the help texts of `fetch`
    and `meta`, and the package docs; `0574ce6` (record), round 4 in this
    ADR, and a sentence each of `internal/ecfr/doc.go` and
    `internal/parse/doc.go`.
  - Review round 5: `277deaf` (test), S2's cases, which pass as
    committed, and the test comments; `49eede9` (comments), the comments
    of 21 non-test Go files, the six package docs among them; `b659213`
    (record), round 5 in this ADR.
  - Round 5's addendum: `618ad2d` (red), the pins of `parse -h`'s two
    passages, which fail there, and the U+2212 cases, which pass as
    committed; `85a4f36` (green), the two passages; `2420f01` (record),
    the addendum in this ADR.
  - Review round 6: `41ba178` (red), the tests of 1a, 1b, A-F2, A-A3 and
    the help texts; `79ec605` (green), the two fixes, the help texts of
    the top-level usage, `fetch`, `parse` and `text`, the comments (test
    comments among them) and the package docs; `faa715e` (record), round
    6 in this ADR, the spec, the plan, stages 01 and 04, and the Amended
    lines of ADRs 0011, 0013, 0014 and 0015.
  - Review round 7: `8872f12` (tests and text), the tests of S1 to S4, the
    pin and the passage of `fetch -h`, and T1 to T4's comments; and the
    record commit that holds this line, round 7 in this ADR and the
    spec's row 16.
- Files:
  - Code: `internal/parse/parse.go`, `label.go` and `tree.go`;
    `internal/anchors/anchors.go`, `build.go`, `check.go`, `write.go` and
    (a comment, round 6) `normalize.go`; `internal/govinfo/granule.go`;
    `internal/ecfr/sources.go`, `client.go`, `fetch.go`, `verify.go`,
    `newer.go`, `parsecmd.go`, `textcmd.go` and (round 4) `metaset.go`;
    `internal/lookup/anchor.go` and `text.go`; `internal/l0/source.go`;
    `cmd/regcorpus/main.go`.
  - Tests: `internal/parse/supplement_test.go` (new), `slice_test.go`
    (new in round 1) and `tree_test.go`;
    `internal/anchors/supplement_test.go` (new);
    `internal/govinfo/granule_test.go` (round 1) and
    `supplement_test.go` (new) and its testdata
    `CFR-2026-title12-vol8-part1024-appI.xml` (govinfo's granule, as
    `fetch --verify` kept it); `internal/lookup/comments_test.go` (new)
    and `text_test.go`; `internal/ecfr/supplement_test.go` (new),
    `identity_test.go` (new in round 3), `client_test.go`, `fetch_test.go`, `granule_test.go`,
    `latest_test.go`, `parsecmd_test.go`, `stored_test.go`,
    `textcmd_test.go` and `verify_test.go`; `cmd/regcorpus/main_test.go`.
  - L0: `sources/ecfr/title-12/supplement-i/41/` (`raw/2025-07-15.xml`,
    `tree.json`, `text.md`, `meta.yaml`; its `.gitkeep` removed).
  - Docs: `docs/03-spec.md`, `docs/04-plan.md`,
    `stages/01-fetch-parse/CONTRACT.md`, `stages/04-release/CONTRACT.md`
    (round 1), `docs/adr/README.md`, ADRs 0011, 0013, 0014 and 0015
    (their Amended lines), and the package docs above.
- ADRs 0011 (the version fields' rule), 0012 (the lead rule, and which
  characters are a dash), 0013 (own text, the hashes, `text.md`), 0014
  (the version, govinfo, the layout rule) and 0015 (`text`).
