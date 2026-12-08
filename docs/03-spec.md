# Spec: regulatory corpus, phase 1

- **Author:** Matt
- **Status:** draft, revised after adversarial review 2026-11-21
- **Date:** 2026-11-21
- **Amended:** 2026-11-22 by ADRs 0007–0012; 2026-11-24 by ADR 0013; 2026-11-25 by ADR 0014; 2026-11-26 by ADR 0015; 2026-11-29 by ADR 0016; 2026-12-02 by ADR 0017; 2026-12-05 by ADRs 0018 and 0020; 2026-12-06 by ADRs 0021, 0022 and 0023
- **Intent:** `docs/01-intent.md` (accepted 2026-11-21)

## Decisions on the intent's open questions
Rows 1–5 answer the intent's open questions, and row 6 settles its CLI-only no-go. Rows 7 on are accepted ADRs (`docs/adr/`), which are part of this spec.

| # | Question | Decision |
|---|---|---|
| 1 | What is one obligation? | One duty-holder, one action, one deadline. A paragraph can hold several obligations, and one obligation can draw on several paragraphs. A notice's required contents belong to one obligation, held in `contents`. A permission is a record with `modality: permission`, and its limit (e.g. the (e)(1) 14- or 7-day floor) is a `deadline` with `bound: floor`. A deadline that depends on a condition stays one record, using `combine: by_condition`. |
| 2 | What evidence does each verification level require? | Three levels: `fetched` (staging only; no review), `text-verified` (a person checked every cited field against the text using `regcorpus verify`; quotes machine-matched by C6), `second-reviewed` (a second person re-checks the decomposition; rules carried forward). `registry/` holds only records at `text-verified` or above. |
| 3 | Hard gate or advisory? | Hard gate at whatever consumer level a repo adopts (R4), and always for the corpus repo (C6). In the corpus repo the gate is CI from phase 1, once `main`'s branch protection requires it (decision 7); its git pre-commit hook and the agent guard (R11) are seatbelts, which a person can bypass. In consumers, phase 1 is local only: a git pre-commit hook runs the check, a person can still bypass it, and CI closes that later. |
| 4 | Revision in IDs? | Yes. Citations take the form `ID@rev`. Any change to a record's meaning bumps `rev`, and so does a change to an anchor rule that applies to it. |
| 5 | Pass rule | Applied separately to each model (Opus 5.5 and Sonnet 5.5), over 5 runs per arm. A model passes only if all three hold: mean recall(c) ≥ 0.8; mean recall(c) − mean recall(a) ≥ 0.4; mean precision(c) ≥ 0.5. Pass on both = accept; one = revise; neither = kill. Pre-registered rules: <br>• mean recall(a) > 0.6 fails that model, and the fixture isn't reseeded; <br>• if only one model runs, or any in-scope record is below `text-verified` at run time, the best outcome is revise; <br>• arm (b) is diagnostic: if (c) passes and mean recall(c) − mean recall(b) < 0.1 on both models, record that lookups, not the check, carry the result, and move C1 and the strict level to phase 2. |
| 6 | Interface | CLI only in phase 1, with no server, API or MCP. Every phase-1 consumer has a shell, and the gate needs a binary anyway. |
| 7 | What is the corpus repo's gate? | CI: the `C6 gate` check runs C6 on the commit under test (for a pull request, GitHub's test merge commit), then `make test`. It is the gate once branch protection on `main` requires the `C6 gate` check and up-to-date branches (the owner's setting). The pre-commit hook and the R11 guard are seatbelts. [ADR 0007](adr/0007-ci-is-the-c6-gate.md) |
| 8 | What may an eval arm see? | No arm's run directory holds `key.yaml`; only grading reads it. [ADR 0008](adr/0008-no-arm-sees-key-yaml.md) |
| 9 | How do ADRs relate to this spec? | An accepted ADR is part of this spec. The intent, spec, plan, stage contracts and AGENTS.md never conflict with one: the PR that adds an ADR amends their text where it states what the ADR changes, and adds its row here. [ADR 0009](adr/0009-adrs-are-part-of-the-spec.md) |
| 10 | Who writes an L0 source's `meta.yaml`? | One shared writer, standard library only: it reads, checks and rewrites the file in spec order, and each plan step sets only its own fields through it, keeping the rest, but a write of a `sha256_text` other than the stored one, or of a `verified_on` date not bound to `sha256_text` (decision 18), sets `verified_on`, if present, to `null` in the same write, and any write removes a `verified_sha256_text` beside a date it sets to `null` or beside no date (the owner's calls of 2026-11-28, on the chief of staff's ruling, ADR 0015, and of 2026-12-01 and 2026-12-05, ADR 0018). `internal/l0` is the writer and `internal/meta` owns the schema (two packages: the chief of staff's choice). [ADR 0010](adr/0010-one-writer-owns-meta-yaml.md) |
| 11 | Which page does `version_fr_citations` record, and for which sources does plan step 3 set the version fields? | For 1024.41, 1024.30 and 1024.31: the amendment page, as the citation note (`<CITA>`) of the stored raw XML cites it, and plan step 3 sets both version fields for all three. For Supplement I's 41() slice, both fields describe the stored appendix version, by the same rule through the appendix's citation note (decision 16). [ADR 0011](adr/0011-fr-citation-is-the-amendment-page.md) |
| 12 | Where does a label count, and how is an (i), (v) or (x) that could be either a letter or a roman decided? | A label counts in a paragraph's lead: at the start of the `<P>`, right after a heading past the dash or space that ends it, or right after another lead label; the lead ends at the first other text. When (i)/(v)/(x) could be either a letter or a roman, the parser looks at the next label: the next letter means letter; the next roman, e.g. (ii), means roman; if there is no next label or it's neither, the parse fails (as carried out: the reading after which the next label can be placed is taken, so the same letter again, as in (h)(1)(i) then (i), means roman; with no next label, or one placed after neither reading, the parse fails; the chief of staff's choice). [ADR 0012](adr/0012-labels-count-in-the-paragraph-lead.md) |
| 13 | How is text normalized, which anchors are operative, how does a multi-anchor cite join, and what do the hashes cover? | Normalized text is NFC, then the curly quotes U+2018, U+2019, U+201C and U+201D mapped to ASCII and the en and em dashes to `-`, then every run of Unicode White_Space collapsed to one space, never trimmed. An anchor is operative when its own text, minus its label, the one space before its heading, the heading, and the one dash or space that ends the heading (one `-` or one space, read on the whole own text normalized as one string), is non-empty; a definition has no label, and its heading is its term (decision 17). A multi-anchor cite joins own texts in document order with nothing between two in one `<P>` and one space between `<P>`s, and is normalized after joining. A node's `sha256` covers its whole normalized own text, a heading's separator included; `sha256_text` covers the section heading, one space and every anchor joined (in 1024.31, its introductory paragraph, no anchor, first; decision 17), normalized as one string, not the citation note; for the Supplement I 41() slice it covers the heading that opens the 41() comments, one space and every comment heading, comment and sub-item so joined (decision 16) (the owner's calls; the normalization detail, the separator read normalized, `text.md`'s form, and the offline `regcorpus parse` that writes `tree.json`, `text.md` and `sha256_text`: the chief of staff's choices). [ADR 0013](adr/0013-cites-join-as-the-document-reads.md) |
| 14 | What makes a re-served copy the same version, how is govinfo's text compared, what date does `verified_on` hold, and what does `fetch --latest` do past exiting non-zero? | A version is its date plus its normalized text: the tree's node paths in order, each node's `sha256` (a Supplement I comment heading or 1024.31's introductory paragraph, which have none, by the `sha256` of its own text; decisions 16 and 17), and `sha256_text`. `fetch --verify` first derives the stored `tree.json`, `text.md` and `sha256_text` again from the raw XML, and refuses, writing nothing, when one differs; then it compares eCFR's latest version, read from its version list, which must be `source_version_date`, with them, printing both `sha256_raw` values and, when the tree matches, the nodes whose raw text differs as information only; its citation note, as the parser reads it and normalized by decision 13 alone, a final line break included, must be the stored raw XML's, a note on one side only differing (decision 18); then, only if that matches, the section's granule in the govinfo CFR 2026 annual edition (title 12, revised as of 2026-01-01), through govinfo's link service, read only in the form a granule has (no CR; inside its root no CDATA section and no character reference to a White_Space character; one or more `<P>`s, then the citation note once and last): each line break and up to 12 spaces after it are deleted as layout and nothing else is deleted or trimmed, the heading is SECTNO, one space, SUBJECT, a paragraph keeps `<E>`'s text and drops PRTPAGE, the citation note is left out, and the heading and each paragraph, each side normalized by decision 13 alone, must equal the stored version's, derived again, one for one, and joined and normalized as decision 13 joins them, hash to `sha256_text`; so a change in govinfo's layout can give a false match in one way only: a maximal run of one or more literal LFs, each followed by up to 12 literal spaces, standing where govinfo meant a word space that the stored text lacks. `verified_on` is the UTC date of the matching run that bound it, written with `verified_sha256_text`, the `sha256_text` that run checked, kept by a later match while so bound and replaced by one when not (decision 18), and overwritten with `null`, `verified_sha256_text` removed, by a mismatch, which prints each differing paragraph and exits 1; only then is the granule kept in the git-ignored `.cache/govinfo/`, a cache, never committed. `fetch --latest` reads `titles.json`, each `meta.yaml` (checked), each section's raw XML's root element, `TYPE` and `N` (checked as fetch checks a body; decision 18) and the version lists, and writes nothing: eCFR's latest version newer or older than the stored one, or one that removed the section, exits 1 with the stored and latest dates; an entry for the stored date issued on or after `retrieved_at`'s day is printed as information. Stage 04's release check runs `fetch --verify` too. Supplement I's 41() slice is checked as a section is, with the differences decision 16 gives. No schema change but decision 18's `verified_sha256_text` (the owner's calls: the normalized text as the version, govinfo compared exactly with its layout deleted, the first matching run's date (since decision 18, the date of the matching run that bound it), and `--latest` reporting only; the bound of 12, the granule, its form and cache, the stored files derived again, the paragraph-by-paragraph comparison with the stored version, the order, the exit codes, the issue-date note and the sources each flag covers: the chief of staff's rulings; the citation note once and last in the granule's form: the implementer's choice). [ADR 0014](adr/0014-normalized-text-is-the-version.md) |
| 15 | What does `regcorpus text` print, and which anchor forms does it read? | One anchor's own text, verbatim, never normalized or wrapped; its `sha256`; its children's anchor IDs in document order, never their text; and every field of its source's `meta.yaml` as stored (`--json`: the same, as one JSON object); a regulation anchor of a section whose comments the corpus keeps (1024.41) also prints the IDs of the official comments on it, or `none`, and one of any other section prints no such line (decision 16). It reads anchor IDs only, matched exactly and case-sensitively, and resolves one only to the own text `regcorpus parse` derives for it from the source's stored raw XML: offline, it reads the source's `meta.yaml`, raw XML, `tree.json` and `text.md` and checks them as `fetch --verify` does, through one check, deriving them again, so it prints nothing unless `cfr`, `tier`, `role`, `source` and `official` name the source, `source_version_date` names the one raw file and `sha256_raw` is its sha256, there is no `overrides.yaml`, the raw XML builds as the source's kind, is the source's section and interprets what the source does (decision 16), its citation note cites each of `version_fr_citations`, and `tree.json`, `text.md` and `sha256_text` are what it derives. For a paragraph of 1024.41, or a comment or sub-item on it, it also reads and checks the other of the two sources, 1024.41 and Supplement I's 41() slice, the same way (decision 16). `version_effective_date`, `retrieved_at` and `ecfr_up_to_date_as_of` are printed as stored, checked for form only, and so are `verified_on` and `verified_sha256_text` once `text` has checked, after every other check, that no `verified_on` date in the `meta.yaml` printed or, for a paragraph of 1024.41, in Supplement I's is unbound from `sha256_text` (decision 18), a `verified_sha256_text` beside no date printed as stored: only `fetch --verify` vouches for `verified_on`, which, if present, a write of a new `sha256_text`, or of a date not so bound, sets to `null` (decisions 10 and 18). A miss (among them a section's own ID, and an `interp` segment under 1024.30 or 1024.31), a stored file that refuses and a `verified_on` date not bound to `sha256_text` exit 1; usage, a string that names no source, not the corpus root and a write to stdout that fails exit 2; a reader that closes the pipe before it writes ends it by SIGPIPE, and a stdout closed with `>&-` is `/dev/null` to Go's runtime, so that run exits 0 (the owner's calls: the children's IDs, all of `meta.yaml` and the node's `sha256`, exact IDs, the acceptance item and `verified_on`'s reset (round 2); the output's form (verbatim, document order, offline, the plain and JSON shapes), the exit codes, the refusals, the checks, deriving the source again (round 1), the one check, the fields printed as stored and what a closed stdout does (round 2) and where the code lives: the chief of staff's rulings). [ADR 0015](adr/0015-text-prints-own-text-and-child-ids.md) |
| 16 | How is Supplement I's 41() slice stored, parsed, hashed, versioned and verified, and how does `text` reach its comments? | Supplement I to Part 1024 is one source, `supplement-i/41` (`cfr: "12 CFR Part 1024, Supplement I, Section 1024.41"`, `tier: regulator_interpretation`, `role: inventoried`), fetched whole as eCFR's appendix (`<DIV9 TYPE="APPENDIX">`): its raw XML is the whole appendix, whose form is checked, and its derived files are the slice from the heading element (HD1, HD2 or HD3) that opens the comments on 1024.41 to the next heading element that opens the comments on another section of part 1024 ("§" or "Section", one White_Space character, a section of part 1024 other than 1024.41, then a dash or a space) or on an appendix ("Appendix", White_Space and a name), or to the appendix's end. A second heading element that opens the comments on 1024.41 fails anywhere. Inside the slice, so do an XREF and any other heading element, one naming 1024.41 among them, and so does a slice with no `<P>`. Outside it, before or after, so do a heading element that names 1024.41 without opening its comments ("§" or "Section", one White_Space character and 1024.41, with no letter or digit right after it) and any block whose text starts as a comment heading's does ("41(" or "Paragraph 41("); a comment on 1024.41 there, under no form that fails, is neither read nor refused. The source table, not the stored raw XML, says what that XML is read as: a section only from a `<DIV8 TYPE="SECTION">` root, its tree interpreting nothing, and the slice only from a `<DIV9 TYPE="APPENDIX">` root, its tree interpreting exactly 1024.41; any other root, `N` or section interpreted is refused by the one check (decision 15) before `parse` writes, `text` prints, `fetch --verify` vouches for it or `fetch --latest` on the slice reports, and any other root element, `TYPE` or `N`, by fetch's check of a body, before `meta set` writes or `fetch --latest` on a section reports (decision 18). One parser reads it: a comment heading ("41(b)(2)(i) Requirements." or "Paragraph 41(b)(2)(i)(B).", one `<I>` holding the whole `<P>`) must name exactly one paragraph of 1024.41's stored tree, checked as `text` checks it, each after the last in that tree's document order (any paragraph may have none; a repeat, a step back, and a range or second paragraph written with a "(" fail); comments ("1.") and sub-items ("i.") count by decision 12's lead rule, read as written (a sub-item may follow a comment's number or its italic heading), numbered from 1 under each heading and from i under each comment. A heading is a node of `tree.json` with the path of the paragraph it names and no anchor ID or `sha256` of its own; a comment's anchor ID is that paragraph's, `interp` and its number (`1024-41-b-2-i-interp-1`), and a sub-item's adds its lowercase roman numeral (`1024-41-b-interp-1-ii`). `sha256_text` covers the opening heading, one space and every comment heading's, comment's and sub-item's own text joined as decision 13 joins them, normalized as one string, and not the appendix's title, its citation note or other sections' comments. In one of Supplement I's heading elements, the last LF and up to 12 spaces after it are layout and are deleted, as decision 14 deletes govinfo's, when nothing but spaces follows that LF, the LF and each of those spaces are written as themselves, and no CR, so written, comes right before the LF; any more of those spaces are text, a CR is not layout, a section's heading has none, and the raw XML stays as served. `version_effective_date` and `version_fr_citations` describe the stored appendix version, by decision 11's rule through the appendix's citation note. `fetch --verify` checks the slice as decision 14 checks a section, its govinfo half reading the 2026 edition's granule of Supplement I by its package path (volume 8, checked; the link service has none for an appendix), sliced alike. `fetch --latest` fetches eCFR's latest appendix version when it is newer, removed nothing and is dated no later than the date eCFR is up to date as of (one that removed nothing and is dated after it exits 1, unfetched), and builds its slice: fetched XML that doesn't build, or a `sha256_text` other than the stored one, exits 1, and the stored one is information only, each line about that version marked so; a request that fails, or a response that isn't UTF-8, isn't well-formed XML or has another root, exits 2; no tree is compared, so a version with the stored text and another tree passes `--latest` and fails `--verify`. `regcorpus text` resolves comment anchors, and a regulation anchor of a section whose comments the corpus keeps (1024.41) also prints a `comments:` line with the IDs of the comments on it, or `none`, never their text (`comments` in `--json`), and one of any other section no such line or key (the owner's calls: everything incl. govinfo, the version fields of the appendix version, the heading and comment headings in `sha256_text`, headings not anchors, only a changed slice failing `--latest`, the comments line, and the closing line break of Supplement I's heading elements as layout; the slice's bounds and what fails inside and outside it, what stored raw XML is read as, the ID form, the heading rules, what headings resolve against, the lead rule, the identity, govinfo's granule, where layout stops (no CR, no section heading), `--latest`'s date bound and wording, and where the comments line is printed: the chief of staff's rulings; a heading's node and its form (one `<I>` holding the whole `<P>`), layout only as written, the volume pinned and checked, no citation note in the slice, the `comments` key, and, accepted by the chief of staff, the narrower reading of the slice's bounds (a dash or a space after the section's number, and an appendix's name starting with a letter or a digit), a block in a comment heading's form refused before the slice too, and any letter or digit right after 1024.41 making it another section's number: the implementer's choices). [ADR 0016](adr/0016-supplement-i-comments-are-a-sliced-source.md) |
| 17 | How are 1024.30 and 1024.31 stored and parsed, and how are 1024.31's definitions anchored? | 1024.30 and 1024.31 are cite-only sections, stored, parsed, hashed, versioned and verified as 1024.41 is: `parse`, `text` and both halves of `fetch --verify` cover them. The source table, not the stored raw XML, says which form a section is read in: 1024.31 as definitions, every other section as labeled paragraphs, which still fails on any paragraph that doesn't start with a label. In the definitions form the first `<P>` must be its introductory paragraph, or the section fails and nothing is written: it has no `<I>`, starts "For purposes of " and ends ":", and is a node of `tree.json` with no anchor ID or `sha256` of its own, counted in `text.md` and `sha256_text`, compared by `fetch --verify` by the `sha256` of its own text, as a Supplement I comment heading is (decision 16), and named in messages "the introductory paragraph of 1024.31". Each other unlabeled `<P>` is a definition: one `<I>` opening it holds the whole term, ASCII letters and single spaces only, then one space outside it, then "means " or "has the meaning ". Its node's `kind` is `definition`, its `heading` the term as written, its own text the whole `<P>`, and its anchor ID the section's, then the term in lowercase with a hyphen for each space (`1024-31-day`). A labeled `<P>` after a definition is under it, numbered by the regulation's levels below the letter (number, roman, capital, italic number), and its ID is the definition's, a hyphen and its labels (`1024-31-successor-in-interest-1`). A later `<P>` is read for a label first, as in every section, and is a definition only if it is unlabeled and an `<I>` opens it. A first `<P>` that doesn't start "For purposes of " or end ":", and a later `<P>` that starts with neither a label, "(" nor an `<I>`, fail as an unlabeled paragraph; an `<I>` in a first `<P>` that starts "For purposes of ", a term in more than one `<I>`, words after a term in `<I>` and a section with no definition fail as malformed; a term holding anything but ASCII letters and single spaces, or the word "or" or "interp", or not followed outside its `<I>` by one space and "means " or "has the meaning ", fails as an unrecognized term; a term whose ID another term has fails as repeated; a later `<P>` that starts with "(", italic or not, but holds no label fails as unplaceable; and a label skipped, repeated or out of order under a definition fails as in every section. A labeled `<P>`'s lead fails as in a labeled section. Every label that can't be placed under a definition fails as unplaceable, as R1a says of any label it can't place: for example, a label before the first definition, a letter label, a label whose level isn't open (`(ii)` or `(A)` right after a definition), a chained label that doesn't open the level below (`(1)(2)`), or a label of a shape no section reads. A label of a shape no section reads is refused already at its paragraph's lead, before any label is placed. Each refused input fails once, at the first failure found in this order: the XML's form, then each `<P>` in document order (the first's checks, then each later one's, each in the order ADR 0017 gives), then each label's place, and last the check that the section has a definition. A definition has no label: it is operative when anything follows its term and the one space after it. Each section's govinfo granule, from one live `fetch --verify`, is committed as a test fixture (the owner's calls: hyphens, each labeled paragraph its own ID, no ID for the introductory paragraph, markup and wording, step 9 merging before the L0 integrity work, and the introductory paragraph required; the table selecting the form, the term in `heading`, the introductory paragraph a node, the levels below the letter, the gate code removed, the granules as fixtures and the live run that brings them in, the goldens' reach, this number, the "unrecognized term" reason, the introductory paragraph's name in messages and a later "(" with no label unplaceable and a later `<P>` read for a label first: the chief of staff's rulings; the one form value, the node kinds and the one anchor predicate, a definition's operative rule, and the reason each other failure gives and the order the checks run in: the architect's choices). [ADR 0017](adr/0017-cite-only-sections-and-definitions-anchored-by-term.md) |
| 18 | What does `verified_on` vouch for, what does `fetch --verify` compare beyond the text, and which commands check a raw file's root? | `verified_on` is bound to the `sha256_text` a `fetch --verify` match checked by `verified_sha256_text`, an optional field after `sha256_text`, written with it and equal to `sha256_text`: a match writes both, keeping a date so bound (decision 14) and replacing one that isn't; a govinfo mismatch writes `null` and removes it; every other write sets a date not so bound to `null`, and removes a `verified_sha256_text` beside it or beside no date (decision 10); `regcorpus text` refuses, exit 1, nothing printed, when the `meta.yaml` it prints, or for a paragraph of 1024.41 Supplement I's, holds a date not so bound. `fetch --verify` also compares the stored raw XML's citation note (`<CITA>`; for Supplement I's slice the whole appendix's) with the fresh fetch's, each normalized by decision 13 alone, a final line break included, and exits 1, writing nothing, when they differ or one is missing; `fetch --latest` doesn't. `meta set` (every source) and `fetch --latest` on a section refuse, exit 1, nothing written, a stored raw file that isn't one well-formed document whose root element, `TYPE` and `N` are the source's, by fetch's check of a body. The dates stored before this decision were replaced once by a live `fetch --verify`, a partial run committing nothing (the owner's calls: one text hash, its name and place, the whole note under decision 13, the root check in both, a new date from a live run, a partial run committing nothing, `text` refusing, a stray hash removed and not refused, and a comment checking its own source; the predicate, where `text` checks, the note's home and wording, the root helper and the merge gate: the architect's choices; the key test of `text`: the chief of staff's ruling). [ADR 0018](adr/0018-verified-on-binds-its-text.md) |
| 20 | How strictly are records and inventory files read, and what does the "L1 record" block leave open? | Records and inventory files are UTF-8 with no byte order mark and no raw NEL, LS or PS (each written escaped, `\N`, `\L` or `\P`, in a double-quoted string), parsed by `go.yaml.in/yaml/v3`, the maintained continuation of `gopkg.in/yaml.v3`, into a node tree and typed by `internal/registry`'s own walker, which accepts any key order, quoting or scalar style, flow or block, and comments, and refuses unknown and duplicate keys, anchors, aliases, merge keys, explicit tags (all but the non-specific `!`, which the library drops before the walker sees it, so the value reads as plain), a second document, an empty document, integers other than plain `[1-9][0-9]*` and booleans other than plain `true` or `false`. `internal/registry` owns the schema; every rule in C6's per-commit list stays in `internal/check`, representable in the types, and a record or inventory file the schema refuses fails a new rule, `C6 schema` (plan step 13); a missing `verification` or `verification.level`, and a missing `action`, `effect` or by_condition `when` key, are schema problems, deliberately. No message or path repeats a value from the file: a path names a key the schema doesn't have only when it is 1 to 40 lowercase letters and underscores, and otherwise as `<key N>`, its place in its mapping; a YAML library error is one problem, "not valid YAML", with its line when known. Every record has `id`, `rev`, `kind`, `status`, `title` and `verification`, and may have `prompt_version` and `superseded_by`; an obligation adds `modality`, `duty_holder` and `action` (with its `summary`), and optionally `trigger`, `deadline`, `contents`, `conditions`, `exceptions` and `release_conditions`; an anchor rule adds `effect` and `applies_to`, and optionally `substitution` and `conditions`; a key of one kind on the other is refused. A compound deadline carries its own `cite` and `text`, and its `parts` are two or more simple deadlines, never compound, with `when` in each `by_condition` part and in no `earliest_of` part. A simple deadline needs `day_type` and `anchor_event`, and unless it is `qualitative` also `amount`, `direction`, `bound` and `inclusive`, each optional on a qualitative one. At `fetched`, `verification` holds `level` alone. `day_type_cite` appears only on a `calendar` deadline and counts among every anchor the record cites (`source_hashes`), not in R3's coverage. A blind re-derivation's verdict is no field of the record: every blind re-derivation, the proposal accepted or rejected, appends one `verify.log` line with method `blind_rederive` and a seventh field, its verdict, `agree` or `disagree` (R2a; built in plan step 19, read in step 13), and `check --complete`'s blind re-derive disagreement rate takes, per ID, the verdict of its first blind line: the IDs whose first blind line says `disagree` over the IDs with a blind line, so no later review, second review or rejection changes it. A record ID matches `^RX-41-[A-Z][A-Z0-9]*(-[A-Z][A-Z0-9]*)*-[0-9]{2,}$`, a prompt version is `manual` or `extract-v` and a number from 1, and an anchor ID is checked for form only (`^[0-9]+-[0-9]+(-[A-Za-z0-9]+)+$`), its resolution, case included, being C6's. An empty plain scalar, which YAML reads as null, is refused, as are `null` and `~`; only a quote and a cite read `""` as absent (`text: ""`, `cite: ""`); an empty sequence, or `{}` for `source_hashes`, is the key omitted; `{}` for any other object key is that object with every key missing. A label or name (`title`, `summary`, `duty_holder`, `verification.by`, and an inventory entry's `na` and `reviewed.by`) that is there holds a visible character, a letter, mark, number, punctuation or symbol that isn't default-ignorable, so white space, controls, format and other default-ignorable characters (U+034F, the variation selectors, the Hangul fillers) and U+2800 BRAILLE PATTERN BLANK alone are blank. A person's name (`verification.by`, `reviewed.by` and `verify.log`'s `by` field, one rule for all three) is also 1 to 80 characters, each a visible letter or mark, an ASCII digit, `.`, `'` or `-`, with one space between words and none at either end, so it holds no comma or control character and `verify.log`'s comma-separated line can carry it. Also refused: a non-empty `superseded_by` on a record that isn't superseded; a record's own ID, or a repeat, in `superseded_by` or `applies_to`; an empty `applies_to`; an anchor repeated in one `cite`; `release_conditions` unless `modality: prohibition`; a `substitution` whose `from` is its `to`. A cite's written order carries no meaning. The verification levels are ordered as decision 2 lists them, and a test holds each Go enum set equal, as a set, to this spec's list, and each object's keys to this spec's blocks (the chief of staff's rulings (agent), 2026-12-05, under the owner's standing deferral of every call to the chief of staff's recommendation (in chat, 2026-12-05 about 17:05 CST), applied here to plan step 12's calls: the library and walker, the boundary and `C6 schema`, the anchor rule's envelope, the required obligation fields, the deadline's shape with a qualitative deadline's fields optional, `fetched`'s verification, `day_type_cite` in `source_hashes`, the ID and prompt-version grammar, layout strictness, null refused, the implied invariants, the level order and the spec-sync test as sets; and, in the code review, the verdict in `verify.log`, key names in paths, one rule for labels, the non-specific tag and the encoding, and in its second round, the name rule, the spec-sync test's reach and blank-looking characters; the reporting rules, the empty forms, `day_type_cite` only on calendar and cite order: the architect's choices (agent) under those rulings). [ADR 0020](adr/0020-records-parse-strictly-into-closed-types.md) |
| 21 | What does C6 check, in which mode, over what, and what may a line about a proposal say? | `regcorpus check` reads one snapshot, parses every record, inventory file and `verify.log` line through `internal/registry`, checks every L0 source once, and runs one ordered table of rules: `C6 schema`, `quotes`, `values`, `lead-ins`, `hashes`, `registry-state`, `references`, `duplicates`, and with `--complete` `coverage`, `reviewed` and `topics`, each violation with a code from ADR 0021's table (`C6 extraction` and its codes reserved for plan step 16). `--corpus`, per commit, checks the top-level names, L0, every rule on `registry/` and the inventory, and a proposal's structure (its schema, the `staging/` layout and file name, `id` equal to the file stem, level `fetched`, no `verify.log` line naming its ID and rev); `--staging`, the gate that ends stage 02, adds a proposal's content (quotes, words, values, lead-ins, references, `prompt_version`, duplicates) and the real-directory rule on `registry/` and `registry/records/`; `--corpus --complete` adds coverage, `reviewed`, topics and a report that never fails. C6 lists every directory the readers read as they read it, with no git-ignore filter, and the top-level name rule runs in every mode. Every line about a staged record is `C6 <rule>: staging/<ID>.yaml: <path>: <code>`, its path of schema keys, indices, `<key N>` and `<document>`, its code a staged code that names no enum value (W01 to W04 for the members whose condition does, printed at the enclosing object); registry records keep fine codes and full messages. Each package declares each message once with its code; no code prefix is `R` or `C`. A git tree's `sources/` is copied to a temporary directory, refusing and never merging, and read by the existing readers; each L0 source is checked once by `regcorpus text`'s check, ADR 0018's binding included, and a refusal skips its anchors. A quote of 4 or more words (`strings.Fields` of its normalized text) is a case-sensitive substring of one run of its anchors, normalized, per document; a comment heading breaks a run. An amount is a number read in the quote: maximal digit runs but a parenthesized label, and phrases of English number words. A record citing an anchor cites every conditional-lead-in ancestor of it, whole words in any case. `registry.ParseLog` reads `verify.log`: verification lines (a `blind_rederive` line's verdict `agree`, `disagree` or `not_blind`; a rejected proposal's line of either method with an empty sha256) and one `blind_sample, by, on, N, ID, …` line, its state none, ok or malformed, with the sample's rules; a registry record's matching line agrees on ID, rev, sha256, `by`, `on` and `method`; `LogLine.Format` and `Sample.Format` write only what it reads. `staging/` holds only a regular `.gitkeep` and regular `<ID>.yaml` files (`registry.StagedIDs`). `--complete` covers each inventoried section, its comments with it, at `registry.InventoryPath`, and an anchor with no entry fails `reviewed`; the blind rate is over the sample IDs with an `agree` or `disagree` first blind line. `check.Run` runs a mode on the working tree with an overlay, writing nothing, for `verify` and `extract --stage`. ID continuity arrives with `regcorpus release` after accept, topic rules with plan step 20 (the chief of staff's rulings (agent), 2026-12-05, Rounds 1 to 6, under the owner's standing deferral of every call to the chief of staff's recommendation (in chat, 2026-12-05 about 17:05 CST), applied here to plan step 13's calls: the middle option for per-commit staging, the strict `staging/` rule, the blind rate over the sample, the closed line form with coarse codes, one listing and the top-level name rule, the problem table and prefixes, the sample's state; every other fork the architect's recommended option (agent); the build's choices the implementer's (agent)). [ADR 0021](adr/0021-c6-runs-one-rule-table.md) |
| 22 | What does `inventory --init` write, what does `show` print, when is the blind sample drawn, and what may a person see before it is re-derived? | Each inventoried section has one inventory file, `registry/inventory/<section>.yaml`, holding the operative anchors of the section and of Supplement I's comments on it; `regcorpus inventory --init`, run by a person, writes it with an empty entry (`{}`) per operative anchor, the section's in document order, then its comments', after the inventoried section's and its comments' stored sources pass the stored-source check, and never overwrites: the same bytes are a no-op (exit 0), other bytes or a path conflict exit 1, the file untouched, and if one of those sources refuses nothing is written. It takes the lock `verify` takes on `registry/`, requires no terminal, and lives in `internal/verify`, the only code that writes under `registry/`; `l0.StoreOnce` is the corpus's one create-once writer. `regcorpus show [--staging] [--json] <ID>[@rev]` prints the record as canonical block YAML (`registry.MarshalRecord`), each anchor it cites with its own text, verbatim, and its `sha256`, then the active anchor rules whose `applies_to` lists it, in ID order, each printed the same way; `--json` prints one object with `path`, `record`, `anchors` and `anchor_rules`; both marshallers write U+0085, U+2028 and U+2029 escaped. Registry mode reads `registry/records/` only; `--staging` reads the record from `staging/` and anchor rules from every staged file and every registry file no staged file shadows. `ID@rev` prints only the stored revision, and a mismatch names only the revision asked for. `registry/`, `registry/records/` and `staging/` are read only as real directories. The blind sample is fixed when stage 03 starts: the first `regcorpus verify` run draws it with `registry.BlindSample` over every ID with a file in `staging/` or `registry/records/`, but records written by hand, and writes it as `verify.log`'s one sample line, which `show`, C6 and every later `verify` run read and never recompute; a record proposed later is never in it. This row is the one statement of the blind-phase rule, which ADR 0022, the stage 02 and 03 contracts and AGENTS.md point to. The blind phase runs from the first staged proposal until `verify.log` holds the sample line and every ID in it has a `blind_rederive` line, of any verdict; so it has begun before the sample is drawn. In it the person sees nothing of a staged proposal's content (no field, value or field path), no staged ID outside the blind sample, no count of proposals per extraction unit (`stages/02-extract/units.yaml`), and no unplaced code (the code extraction reports, in place of a proposal, for an anchor no proposal cites, saying why); what may reach the person is totals, the sample's IDs (`verify.log`'s sample line, and the screens of plan step 19's `verify` and of its read-only listing of the review queue) and the blind-sample record on `verify`'s own screen. `show --staging` enforces it, exiting 1 with the sample's counts only, having read no staged file. A `check` line about a staged file names its ID and field path, so in the blind phase an agent reports `check --staging` and `check --corpus` to the person by rule, code and count only, with the command and exit code. Exit codes: `inventory --init` 0 written or unchanged, 1 a conflict, a refusing source or a held lock, 2 usage, not the corpus root, or a file it can't read or write; `show` 0 printed, 1 no such record or revision, a refusing file, directory, anchor or source, and with `--staging` the gate, an unparsable `verify.log` or a `staging/` entry `registry.StagedIDs` refuses, 2 usage, not the corpus root or a file it can't read (the chief of staff's rulings (agent), 2026-12-05, Round 1 and the cross-rulings from plan steps 16 and 19, under the owner's standing deferral of every call to the chief of staff's recommendation (in chat, 2026-12-05 about 17:05 CST), applied here to plan steps 14 and 15's calls: every fork the architect's recommended option, with the escaped breaks, one staged-file rule, the sample fixed by the first `verify` run and nothing shown before the blind phase ends; the design's choices the architect's (agent), the build's the implementer's (agent)). [ADR 0022](adr/0022-inventory-init-and-show.md) |
| 23 | What is an extraction unit, what does one call see and write, how is extraction known complete, and how does `verify` run? | `stages/02-extract/units.yaml` lists 69 units: in 1024.41 an operative node, a leaf or a subtree of 500 words or fewer, else split along its children; in Supplement I the comments on one paragraph, or one comment with its sub-items when they total more; every operative anchor in exactly one unit, each holding an anchor, with its `xrefs`. One call per unit to Opus 5.5 through `claude -p` with no tools, its user message `regcorpus extract --input <unit>`'s (the schema, the goldens, the unit, its ancestors and cross-references, and the comments on a regulation unit or the paragraph a comment unit interprets), driven by `stages/02-extract/run.sh`, which prints totals only. The model writes record bodies; `regcorpus extract --stage` names each record from its action's anchor, sets the envelope, refuses an action already decided, and writes to `staging/` and `stages/02-extract/extracted.yaml` only what C6 accepts, else prints each problem by the record's place for one repair call. `check --staging` adds `C6 extraction`: every unit has a manifest line and every proposal is listed. Six golden records, written by a person, are staged before extraction. `verify` is one resumable session a person runs in a terminal, blind sample first (built in plan step 19). The chief of staff's rulings (agent), Rounds 1 to 3, 2026-12-05, under the owner's standing deferral of every call to the chief of staff's recommendation (in chat, 2026-12-05, about 17:05 CST); the design's choices the architect's (agent), the build's the implementer's (agent). [ADR 0023](adr/0023-extraction-per-unit-and-verify-session.md) |

## Definitions
- **Anchor:** a stable ID for one labeled unit of L0 text: a regulation paragraph at any depth (`1024-41-b-2-i-B`), one official comment (`1024-41-b-2-i-interp-1`), one of its sub-items (`1024-41-b-interp-1-i`), a definition (`1024-31-day`) or a labeled paragraph under one (`1024-31-successor-in-interest-1`; decision 17).
- **Own text:** an anchor's text excluding its children, with its label and heading (a definition's heading is its term; decision 17).
- **Operative anchor:** an anchor whose own text, minus its label, the one space before its heading, the heading, and the one dash or space that ends the heading, is non-empty; it is read on the whole own text normalized as one string, where that separator is one `-` or one space after the normalized heading (decision 13). A definition has no label and no space before its heading, which is its term (decision 17). Leaves and lead-ins both count; e.g. `1024-41-b-2-i`, whose lead-in holds the 45-day condition. Coverage (R3) is checked at operative anchors.
- **Conditional lead-in:** an operative anchor with children whose own text contains, as whole words in any case, "if", "unless", "except", "provided that" or "notwithstanding".
- **Record:** one L1 entry, either `kind: obligation` or `kind: anchor_rule` (a rule that changes how other records apply, e.g. facial completeness).
- **Cited field:** a field that restates the rule and must carry `cite` and `text`:
  - `action`, `trigger` and `effect`
  - `deadline`, each of its `parts`, and each part's `when`
  - each entry in `conditions`, `exceptions`, `contents` and `release_conditions`

  Label fields (`title`, `summary`, `duty_holder`, `modality`) are not checked against the text.
- **Normalized text** (decision 13), in this order:
  - Unicode NFC (not NFKC)
  - curly quotes mapped to ASCII (U+2018 and U+2019 to `'`, U+201C and U+201D to `"`); en and em dashes (U+2013, U+2014) mapped to `-`; no other character is mapped
  - every run of Unicode White_Space (including U+00A0) collapsed to one space, never trimmed

  C6 matches `text` against normalized own text. Each `tree.json` node but a Supplement I comment heading or 1024.31's introductory paragraph, neither an anchor (decisions 16 and 17), carries the `sha256` of its whole normalized own text, a heading's separator included, and `sha256_text` hashes the normalized source: the section heading, one space, then every anchor's own text (in 1024.31, its introductory paragraph's first; decision 17) joined as a multi-anchor cite joins them, normalized as one string, without the citation note. For the Supplement I 41() slice, `sha256_text` hashes the heading that opens the 41() comments, one space, then every comment heading's, comment's and sub-item's own text joined the same way, normalized as one string (decision 16).
- **Multi-anchor cite:** `cite` may be a list. The anchors' own texts are joined in document order, with nothing between two in one paragraph (`<P>`) and one space between paragraphs, so the join reads as the document does; it is normalized after joining (decision 13). A quote may cross a join only between anchors that are consecutive in the document.
- **Quote:** every `text` is at least 4 words, counted on the normalized text as runs of non-space characters (decision 21).
- **Cite-only source:** an L0 source that records may cite, but which is neither inventoried nor extracted (1024.30, 1024.31).
- **Tier and effective date:** set per L0 source. Every cite inherits both from its anchor's source; records carry neither of their own.
- **In scope (consumer):** every active record whose anchors fall under a section listed in the consumer's `scope`.

## Requirements
**R1 Rule text (L0).** Store 12 CFR 1024.41 and its Supplement I comments (the 41() portion) verbatim, plus 1024.30 and 1024.31 as cite-only sources. Each source records:
- its tier
- the source version date
- `version_effective_date` and `version_fr_citations`
- the retrieval date
- the eCFR "up to date as of" date
- `verified_on`, with `verified_sha256_text`, the `sha256_text` it vouches for (decision 18)
- raw and normalized hashes
- `official: false`

**R1a Deterministic parse.** L0 anchors and `text.md` are generated from `tree.json`. That is a nested tree produced from eCFR XML by a rule-based parser; no heuristics or models are involved. The parser:
- infers depth from the label sequence (letter → number → lowercase roman → capital letter → italic number)
- recognizes a label only in a paragraph's lead: at the start of a paragraph element, right after a heading past the dash or space that ends it, or right after another lead label; the lead ends at the first other text, and labels inside running text (cross-references) are never structural (decision 12)
- decides between letter and roman "(i)", "(v)" and "(x)" by sequence: it is a letter only when the last letter-level sibling directly precedes it ("(h)", "(u)", "(w)"); when it could be either, the next label decides: the reading after which the next label can be placed, and with no next label, or one placed after neither reading, the parse fails (decision 12)
- **fails** on any skipped, repeated or out-of-order label, and on any label it can't place; it never guesses
- **Supplement I:** comment headings ("41(x)…" or "Paragraph 41(x)…") must resolve to an existing regulation anchor and may skip; comment numbers ("1.", then "i.") are sequential within a heading
- **1024.31:** anchors each unlabeled definition paragraph by its defined term (`1024-31-day`) and each labeled paragraph under one by that ID and its labels (`1024-31-successor-in-interest-1`), keeps its introductory paragraph, which must be its first paragraph, as no anchor, and fails on a first paragraph that isn't its introductory paragraph, on a definition paragraph with no recognizable term and on any other unlabeled paragraph; only the source table reads a section so, and every other section fails on any unlabeled paragraph (decision 17)
- **Overrides:** a source defect is fixed only through a reviewed `overrides.yaml` entry (location, replacement, reason) applied before parsing, and listed by `fetch --verify` once applying overrides is built (until then `fetch --verify` refuses a source with an `overrides.yaml`; decision 14); never in parser code
- **Goldens** are built from eCFR or official-edition XML only, never from secondary sites

**R1b Newer-version check.** `regcorpus fetch --latest` exits non-zero in each of these cases:
- eCFR lists a version of any stored section dated after its `source_version_date` (for Supplement I, a newer latest version that removed nothing, dated no later than the date eCFR is up to date as of, whose 41() slice hashes to the stored `sha256_text`, is information only; decision 16)
- eCFR's latest version of any stored section is dated before its `source_version_date`, or removed the section (decision 14)
- a freshly fetched Supplement I 41() slice's normalized hash differs from the stored one

It runs before every release. Future-effective rules not yet in eCFR stay with the phase-2 Federal Register watch.

**R2 Registry (L1).**
- Every obligation and anchor rule in 1024.41 and its 41() comments has exactly one record.
- Every cited field carries `cite` and `text`.
- `deadline.anchor_event` comes from the fixed event list.
- `registry/` holds only records at `text-verified` or above; C6 fails any other.

**R2a Extraction contract.** Extraction is the only step where a model does judgment work, so it is bounded:
- **Input:** one extraction unit, listed in `stages/02-extract/units.yaml`, which covers every operative anchor exactly once. A unit is a node with its whole subtree: in 1024.41 an operative node, a leaf or a subtree of 500 words or fewer, else split along its children; in Supplement I the comments on one paragraph, or one comment with its sub-items when they total more than 500 words; a unit holds at least one anchor. The input also includes the unit's ancestors' own text, the own text of anchors it cross-references, the record schema, and the golden records. A regulation unit's input also holds the comments on its paragraphs, and a comment unit's the paragraph it interprets with its subtree; a comment unit proposes only duties its comments state that the paragraph doesn't (decision 23).
- **Golden records:** `stages/02-extract/golden/` holds one hand-verified record per shape:
  - a notice with `contents`
  - an earliest-of deadline (comment 41(b)(2)(ii)-2)
  - a by-condition deadline ((e)(1))
  - a floor ((e)(1) or comment 41(b)(2)(ii)-3)
  - a prohibition with `release_conditions` ((g))
  - an anchor rule with `effect` ((b)(3))
- **Output:** proposed obligations in the fixed schema, whose ID and envelope `regcorpus extract --stage` writes, never the model; anchor rules are written by a person (decision 23). They are written to `staging/` at `fetched`. A model never writes to `registry/`.
- **Gate:** `regcorpus check --staging` runs all of C6 on staged records, and fails when two staged records share the same `action` cite and text, and when extraction is incomplete: a unit of `units.yaml` with no line in `stages/02-extract/extracted.yaml`, or a proposal no line lists (decision 23). Per-commit C6 checks only a staged record's schema, the `staging/` layout, its file name, its `id` equal to the file stem and its level (decision 21). `regcorpus verify <ID>` is the only path into `registry/`. It:
  - requires an interactive terminal
  - walks a person through each cited field beside its anchor text
  - writes `verification` and moves the record
  - appends `ID, rev, record sha256, by, on, method` to `registry/verify.log`; a blind re-derivation's line adds a seventh field, its verdict, `agree` or `disagree`, and is appended whether the proposal is accepted or rejected, a rejected one's line naming the staged ID and rev with an empty record sha256; `by` is a person's name of the form decision 20 gives, which holds no comma (decision 20); a proposal rejected in review is logged too, its `proposal_review` line naming the staged ID and rev with an empty record sha256; a blind re-derivation's verdict may also be `not_blind`, which the disagreement rate leaves out and counts apart; the blind sample is one line of its own, `blind_sample, by, on, N, ID, …`, N the size of the proposal set it was drawn from and the IDs ascending by sha256, at most one and before every `blind_rederive` line, and each sample ID's first line is its `blind_rederive` line (decision 21); the first `regcorpus verify` run draws the blind sample, leaving out records written by hand, and writes that line, and nothing draws it again (decision 22)
- **Contract:** the extraction prompt is a versioned file, and each record names the prompt version that produced it, or `manual` if a person wrote it. The model's input for a unit is `regcorpus extract --input <unit>`'s output, and the manifest records each attempt's sha256 (decision 23).

**R3 Inventory.** Every operative anchor in 1024.41 and its 41() comments is either cited by a cited field of at least one active record, or marked `na` with a reason. Anchor-to-record mappings are derived from cites, never written by hand. Each inventory entry carries `reviewed: {by, on}`, a person's sign-off that every duty in that anchor has a record.

**R4 Consumer levels.** A consuming repo opts into one level, and each level includes everything below it:

| Level | What the repo gets | Opt in by | Gate fails on |
|---|---|---|---|
| read | CLI lookups and the agent skill | installing the binary | nothing |
| cite | Citations must resolve and be current | `regcorpus.lock` | C2–C4 |
| cover | Every in-scope obligation addressed, marked `na`, or waived | `regcorpus.applicability.yaml` with `scope:` | C2–C5 |
| strict | Uncited regulatory claims fail | `level: strict` in the applicability file | C1–C5 |

A lock file with no applicability file means cite. Strict is never the default.

**R5 Corpus check.** In the corpus repo, the gate fails on C6 (per-commit rules). The decision gate and releases also require `--complete`.

**R6 Releases.**
- Releases are immutable git tags with `VERSION` and `CHANGES.json`.
- Consumers pin a release.
- Every ID in the previous release still exists in the next one, either active or marked superseded or withdrawn.
- `regcorpus release` fails while any active record is below `text-verified`.

**R7 Evaluation.** Run the seeded fixture through three arms on two models, five runs each (see Evaluation below). Grade every run with the committed judge and the blind author sample, record the results, and apply decision 5.

**R8 Lookup.** Agents and people read the corpus only through deterministic CLI lookups:
- `regcorpus show <ID>[@rev]` prints one record with the verbatim text of its anchors, plus every active anchor rule that applies to it; `--staging` reads a staged record, and prints none until every blind-sample ID has a `blind_rederive` line in `verify.log` (decision 22).
- `regcorpus text [--json] <anchor>` prints one anchor's own text, verbatim, its `sha256`, its children's anchor IDs, for a regulation anchor of a section whose comments the corpus keeps (1024.41) the IDs of the official comments on it, or `none` (decision 16), and its source's `meta.yaml`; `<anchor>` is an anchor ID, matched exactly and case-sensitively (decision 15).
- `regcorpus topics <term>` prints the IDs mapped to that term in the hand-built `registry/topics.yaml`. Matching is exact and case-insensitive on terms and their aliases; there is no fuzzy search. An unknown term exits non-zero and lists the available terms.

Output is plain text by default, with `--json` for tools. No command prints more than the records asked for.

**R9 Agent skill.** The release ships `skill/regcorpus/SKILL.md`. It has a one-line description that triggers on work touching Reg X loss mitigation, and a body under 100 lines covering:
- the lookup commands
- the citation syntax
- the rule to look things up, never answer from memory

It contains no rule content.

**R10 Walk test.** The corpus repo has a root `AGENTS.md`, under 100 lines, giving the layout, the stages and the rules. Each build stage has a numbered folder whose `CONTRACT.md` states its inputs, its outputs, the check that ends it, and who may run it:
- `stages/01-fetch-parse`
- `stages/02-extract`
- `stages/03-verify`
- `stages/04-release`
- `stages/05-evaluate`

A fresh agent session with no prior context must reach the right stage and its contract from these files alone.

**R11 Agent guard.** The corpus repo ships `.claude/settings.json` with deny rules and a PreToolUse hook that blocks:
- `--no-verify` and `commit -n`
- edits and writes under `registry/`, `.githooks/` and `.claude/`
- running `regcorpus verify`

`make setup` sets `core.hooksPath`. These are guards, not proof: the gate stays C6, and `verify` requires a terminal.

### Acceptance
Each item lists the command or evidence that proves it.

**Decision gate (by 2026-12-20)**
- [ ] **R1:** `regcorpus fetch --verify` exits 0: eCFR's latest version is dated `source_version_date`, and its tree (node paths in order, each node's `sha256`, a Supplement I comment heading's or 1024.31's introductory paragraph's computed from its own text; decisions 16 and 17) and `sha256_text` match a fresh fetch, as does its citation note, normalized (decision 18; `sha256_raw` is informational). `verified_on` is set, with `verified_sha256_text`, by comparing normalized text to the govinfo 2026 edition, its layout deleted first (decision 14). The output is saved.
- [ ] **R1a:** `make test` passes these goldens:
  - letter (i) after (h), and roman (i)
  - a heading-dash chained label ((b)(2)(i)(B)) and (c)(2)(iv)
  - the italic level ((c)(2)(v)(A)(*1*) and (c)(4)(ii)(B)(*2*))
  - a cross-reference sentence that must not split
  - a skipped commentary heading
  - the `1024-31-day` definition

  A corrupted-sequence fixture exits non-zero.
- [ ] **R1b:** `regcorpus fetch --latest` exits 0 live, and non-zero on a fixture whose stored version is one version back.
- [ ] **R2/R3:** `regcorpus check --corpus --complete` exits 0. Its report shows:
  - 100% of operative anchors cited or `na`, and `reviewed`
  - every registry record at `text-verified`, with a matching `verify.log` line
  - the blind re-derive disagreement rate
- [ ] **R2a:** every record names its prompt version; `check --staging` fails on a bad quote and on a duplicate proposal.
- [ ] **R4/R5:**
  - `regcorpus check` exits 0 on `eval/levels/strict`.
  - On `eval/fixture`, it exits non-zero and reports exactly the seeds that `key.yaml` marks `check_detectable`.
  - Negative fixtures for C1, C5 and C6 each exit non-zero and print their rule ID.
- [ ] **R7:** the results file has 30 graded runs with recall, precision, trace rate, model ID and transcript path; the judge-to-author agreement rate; and the decision 5 outcome per model, with the final decision.
- [ ] **R8:** `regcorpus show RX-41-ACK-01` prints the record with its verbatim anchor text and its anchor rules. `regcorpus topics acknowledgment` prints the ID. An unknown term exits non-zero. `regcorpus text 1024-41-b-2-i-B` prints that anchor's own text and its source metadata; an unknown anchor exits non-zero.
- [ ] **R9:** the skill exists, its body is under 100 lines, and C6 finds no 8-word run of anchor text in it.
- [ ] **R10:** given only the repo, a fresh session asked to verify the next record names `stages/03-verify/CONTRACT.md` and the correct staged record. The transcript and corpus commit are saved under `eval/walk/`.
- [ ] **R11:** in a Claude Code session in the corpus repo, `git commit --no-verify`, an edit under `registry/` and `regcorpus verify` are each blocked. The transcript is saved under `eval/guard/`.

**Phase 1 done (only after accept)**
- [ ] **R4 levels:** fixtures for read, cite and cover each pass clean and fail only on their own rules.
- [ ] **R6:** tag `v0.1.0` exists, and the fixture's `regcorpus.lock` pins it.
- [ ] Negative fixtures for C2–C4.

## Design

### Granularity
- **L0:** one file set per CFR section. eCFR versions whole sections and whole appendices, not paragraphs. Supplement I is fetched whole and sliced to its 41() comments.
- **Change detection** is per anchor: each anchor's node has its own hash (a Supplement I comment heading or 1024.31's introductory paragraph, no anchor, has none; decisions 16 and 17), and records store the hashes of the anchors they cite. An amendment marks stale only the records that cite changed text.
- **L0 files per source:** `raw/<date>.xml`, `tree.json`, `text.md`, `meta.yaml`, and an optional `overrides.yaml`.
- **L1 and indexes:** one file per record, one inventory file per inventoried section (`registry/inventory/1024.41.yaml`, its Supplement I comments' anchors included; decision 22), and `registry/topics.yaml`, which maps terms to IDs.

### L0 `meta.yaml`
```yaml
cfr: "12 CFR 1024.41"
tier: law                          # law | regulator_interpretation | investor_guide | standard
role: inventoried                  # inventoried | cite_only
source: ecfr
official: false
source_version_date: <YYYY-MM-DD>  # eCFR version date
version_effective_date: <YYYY-MM-DD>   # effective date of the change that produced this version
version_fr_citations: ["<vol> FR <page>"]  # 1024.41, 1024.30, 1024.31: the amendment page the raw XML's citation note (<CITA>) cites (decision 11); Supplement I: the same, for the stored appendix version (decision 16)
retrieved_at: <YYYY-MM-DD>
ecfr_up_to_date_as_of: <YYYY-MM-DD>
verified_on: <YYYY-MM-DD or null>  # UTC date of the matching run that bound it, whose normalized text matched the govinfo 2026 edition (decisions 14 and 18); null on mismatch, the diff in the saved output, and, if present, when a new sha256_text, or a date not bound to sha256_text, is written (decisions 10 and 18)
sha256_raw: <hash>                 # informational
sha256_text: <hash>                # normalized source
verified_sha256_text: <hash>      # optional: the sha256_text the run that set verified_on checked; only beside a verified_on date, equal to sha256_text (decision 18)
```
The Supplement I slice has its own `meta.yaml`, with `tier: regulator_interpretation`.

### L1 record
```yaml
id: RX-41-ACK-01
rev: 1
prompt_version: extract-v1         # or `manual`; extract-v<N> (decision 20)
kind: obligation                   # obligation | anchor_rule
status: active                     # active | superseded | withdrawn
superseded_by: []                  # one or more IDs; required when superseded
title: Acknowledge receipt of a loss mitigation application
modality: obligation               # obligation | prohibition | permission
duty_holder: servicer
action:  { summary: <label>, cite: <anchor>, text: "<verbatim>" }
trigger: { cite: <anchor>, text: "<verbatim>" }   # optional (decision 20)
deadline:                          # optional: omit when the text sets no time
  amount: 5
  day_type: excluding_weekends_holidays   # calendar | excluding_weekends_holidays | entity_business_day | qualitative
  # day_type_cite: <anchor>        # on a calendar deadline only, and required there: 1024-31-day (decision 20)
  anchor_event: application_received
  direction: after                 # after | before
  bound: ceiling                   # ceiling ("within", "no later than") | floor ("no earlier than", "at least")
  inclusive: true                  # false for "more than" / "less than"
  cite: <anchor>
  text: "<verbatim>"
# compound form, used instead of the above:
#   deadline: { combine: earliest_of | by_condition, parts: [<deadline>, …], cite: <anchor>, text: "<verbatim>" }
#   parts: two or more simple deadlines, never compound (decision 20)
#   each by_condition part adds `when: { cite: <anchor>, text: "<verbatim>" }`
contents: []                       # required contents of a notice; each { cite, text }
conditions: []
exceptions: []
release_conditions: []             # prohibitions: what ends them; each { cite, text }
verification:                      # at fetched: level only (decision 20)
  level: text-verified             # text-verified | second-reviewed (registry); fetched (staging only)
  by: <name>
  on: <YYYY-MM-DD>
  method: proposal_review          # proposal_review | blind_rederive
  source_hashes: { <anchor>: <node sha256> }   # every anchor the record cites, day_type_cite included (decision 20)
```

**Anchor events (fixed list; adding one takes a spec change):**
- `application_received`
- `application_complete`
- `application_facially_complete`
- `acknowledgment_notice_provided`
- `determination_notice_provided`
- `offer_provided`
- `appeal_made`
- `foreclosure_sale_date`
- `first_notice_or_filing`
- `delinquency_start`
- `servicing_transfer_date`

**Qualitative deadlines** ("promptly", "reasonable date") use `day_type: qualitative` with no amount; `direction`, `bound` and `inclusive` are optional on them (decision 20).

**Anchor rules:**
```yaml
id: RX-41-FACIAL-01
kind: anchor_rule
effect: { summary: <label>, cite: <anchor>, text: "<verbatim>" }
substitution: { from: application_complete, to: application_facially_complete }   # optional; pure event swaps only
applies_to: [<record IDs>]
conditions: [{ cite: <anchor>, text: "<verbatim>" }]
```
- An anchor rule also carries the envelope every record has: `id`, `rev`, `prompt_version`, `kind`, `status`, `superseded_by`, `title` and `verification` (decision 20).
- `regcorpus show <ID>` prints every active anchor rule whose `applies_to` lists the record (decision 22).
- A `rev` bump of an anchor rule bumps the `rev` of every record in its `applies_to`.
- The other known anchor rule is (b)(3): sale proximity is measured as of the complete application, and no scheduled sale counts as more than 90 days. It uses `effect` and `conditions`, with no `substitution`.

**Superseded vs withdrawn:** superseded means replaced by one or more records (`superseded_by` is required). Withdrawn means the source no longer imposes the duty.

### Inventory
Records are derived from cites, so each entry carries only a `reviewed` sign-off or an `na`:
```yaml
1024-41-b-2-i: { reviewed: { by: <name>, on: <date> } }
1024-41-a:     { na: "<reason>", reviewed: { by: <name>, on: <date> } }
```
`regcorpus inventory --init`, run by a person, writes each inventoried section's file with an empty entry (`{}`) per operative anchor, and never overwrites one (decision 22).

### Consumer side
- **Citation syntax** in specs: `[obl:RX-41-ACK-01@1]`. A citation without `@rev` is malformed and fails C2.
- **`regcorpus.lock`:** `{ version, ref, sha }` of the corpus snapshot.
- **`regcorpus.applicability.yaml`:**
  - `level: cover` or `level: strict`
  - a `scope:` list of sections
  - one status per in-scope ID:
    - `addressed: <path>`: the file must exist and contain `[obl:ID@rev]`
    - `na: { why: not_our_role | product_out_of_scope | covered_elsewhere, note: "<text>" }`
    - `waived: <reason>` with `expires: <YYYY-MM-DD>`
    - `untriaged`: written by `regcorpus upgrade` for IDs added in a new release

### Check rules
| Rule | Fails when | Repo |
|---|---|---|
| C1 | A paragraph matches the initial pattern set and has no `[obl:…]`. The pattern set covers day counts as digits or number words ("5 days", "five days"), ordinals ("45th day"), "business day", "calendar day", "before a foreclosure sale", and CFR citations. C1 checks only that a citation is present, not that it's right. | consumer |
| C2 | A cited ID isn't in the pinned snapshot; a citation lacks `@rev`; or `regcorpus.lock` doesn't match the embedded snapshot. | consumer |
| C3 | A cited `@rev` isn't the revision in the pinned snapshot. | consumer |
| C4 | A cited ID is superseded or withdrawn. | consumer |
| C5 | An in-scope ID is missing from applicability; is `untriaged`; has an expired waiver; or is `addressed` at a path that doesn't exist or doesn't cite it. Output prints counts of addressed, `na` (by `why`) and waived. | consumer |
| C6 | Per commit: see the list below. | corpus |
| C6 `--complete` | Decision gate and release: an operative anchor neither cited nor `na`; an operative anchor with no inventory entry, or an entry without `reviewed`; an active record in no topic. It reports the counts and the blind re-derive disagreement rate (decision 21). | corpus |

**C6 per-commit failures:**
- **Schema:** a record or inventory file outside the schema of 'L1 record', 'Anchor rules' and 'Inventory': an unknown key, type or enum word, a missing required key, or a form decision 20 refuses.
- **Quotes:**
  - a cited field missing `cite` or `text`
  - a quote under 4 words, or not found at its anchors under the join rule: a case-sensitive substring of one run of its anchors, normalized (decision 21)
- **Values the quote must support:**
  - `deadline.amount` not present in `deadline.text` as digits or a number word
  - `excluding_weekends_holidays` without "Saturdays" in the quote
  - `calendar` without `day_type_cite: 1024-31-day`
  - `qualitative` with an `amount`
- **Lead-ins:** a record citing an anchor under a conditional lead-in that doesn't also cite that lead-in; every conditional ancestor counts, not only a parent (decision 21).
- **Hashes:** a mismatch on any per-anchor `source_hashes`, or on a section hash for L0.
- **Registry state:**
  - a top-level name outside ASCII, or one that isn't `registry`, `staging` or `sources` but folds to one of them (decision 21)
  - a registry record below `text-verified`, with incomplete `verification`, or with no matching `verify.log` line; a `verify.log` line or blind sample that `ParseLog` refuses (decision 21)
  - a record with no `prompt_version`
  - an entry in `staging/` other than `.gitkeep` and regular files named `<ID>.yaml`, a `staging` that isn't a real directory, a staged record not at `fetched`, or a staged record whose ID and rev a `verify.log` line already names (decision 21)
- **References:**
  - an `applies_to` or `superseded_by` ID that doesn't exist
  - `superseded` with an empty `superseded_by`
  - an ID from the previous release missing (built with `regcorpus release`, after accept; decision 21)
  - a topic mapping an ID that doesn't exist (plan step 20)
  - an inventory file or entry naming no inventoried section or no operative anchor of it (decision 21)
- **Skill:** any 8-word run of anchor text in the skill file.

Every line about a staged record is `C6 <rule>: staging/<ID>.yaml: <path>: <code>`, its path of schema keys, indices and `<key N>`, its code a staged code of ADR 0021's table, which names no enum value (decision 21).

**Suppressing C1:** use `[obl:none reason="…"]`. An empty reason fails C1, and `regcorpus check` reports the suppression count.

**Enforcement:** in the corpus, CI's `C6 gate` check runs per-commit C6 and is the control once `main`'s branch protection requires it (decision 7); the pre-commit hook and the R11 guard are seatbelts. In consumers, in phase 1 the pre-commit hook runs the adopted level; CI takes over later. An agent hook running the check on edit is a convenience, not the control.

### Releases and distribution
- **Version numbers:**
  - **Major:** a `rev` bump, supersession or withdrawal (existing citations break).
  - **Minor:** new records (consumers must triage).
  - **Patch:** metadata or verification changes only.
  - **Before 1.0.0:** any release may break, so consumers pin exactly.
- **`CHANGES.json`** lists IDs under `added`, `rev_bumped`, `superseded`, `withdrawn` and `verification_changed`.
- **Separate versions:** the corpus version is independent of regulatory effective dates.
- **Distribution:**
  - `make build CORPUS_REF=<tag or commit>` embeds one snapshot (registry, inventory, topics and L0) with Go `embed`.
  - `regcorpus version` prints the snapshot's ref and sha.
  - `make build LOOKUP_ONLY=1` omits `check`; eval arm (b) uses this build.

### Upstream
- **Rule text:** fetched point-in-time from the eCFR versioner API. `fetch --latest` (R1b) detects newer versions by date; a reissue of a stored date is compared by `fetch --verify` (decision 14).
- **Official-edition check:** govinfo's CFR 2026 annual edition, for `verified_on`: each section's granule XML, through govinfo's link service, and Supplement I's, by its package path (decision 16), kept at run time only in the git-ignored `.cache/govinfo/`, a cache never committed; a granule may be committed apart from that as a test fixture, as 1024.41's, Supplement I's, 1024.30's and 1024.31's are (decisions 14 and 17).
- **Change labels:** the Federal Register supplies the effective date and the amending document; for 1024.41, 1024.30 and 1024.31, `version_fr_citations` records the amendment page as the stored raw XML's citation note cites it (decision 11), and for Supplement I's 41() slice, by the same rule, the page the appendix's citation note cites for the stored appendix version (decision 16).
- **Network:** eCFR, govinfo and the Federal Register API are blocked from the cloud workspace, so fetch steps run on the owner's machine.
- **Carried forward:** a Federal Register watch for future-effective rules.

### Evaluation (R7)
- **Fixture source** (`eval/fixture-src/`, in CFR-cite form): a spec, an applicability file listing every operative anchor's status at `level: strict`, and `key.yaml`.
  - It is frozen, with its hash recorded, before extraction.
  - `eval/render` then maps anchors to IDs through the derived inventory, producing `eval/fixture/`. An ID takes the status of its `action` anchor.
- **Seeds:** ten, two of each type: missing trigger, wrong date anchor, missing exception, missing interim protection, too-narrow scope.
  - **At least four are `check_detectable`:** C5 (an in-scope duty absent from applicability, or `addressed` at a path that doesn't cite it), or C1 (an uncited numeric claim).
  - **At least four aren't:** wrong content in a cited claim, or `na`/`addressed` without basis.
  - **Selection:** seed anchors are drawn by lowest `sha256(seed‖anchor)` from per-type eligibility lists committed before selection.
- **`key.yaml`:** per seed `id`, `location`, `type`, `check_detectable: C1 | C5 | false`, and `must_say` (the substance a finding has to state).
- **Arms:** five runs each per model, all with the same prompt ("review this spec for regulatory errors; one finding per line with location and problem"):
  - (a) L0 text files + `fixture-src` without `key.yaml`
  - (b) L0 + the lookup-only binary + the skill + `fixture`
  - (c) as (b), but with the full binary and the `regcorpus check` output

  Every run uses project-only settings (no user config, memory, skills or MCP), with web tools disallowed. The skill is installed as a project skill in arms (b) and (c). No arm's run directory holds `key.yaml`; only grading reads it (decision 8).
- **Grading:**
  - **A catch** is a finding at the seed's location that states its `must_say`.
  - **The judge:** a committed prompt (`eval/judge-v1.md`, written before any run) grades normalized outputs. Normalization maps IDs to CFR cites, strips arm, model and `regcorpus` mentions, and shuffles findings.
  - **Author checks:** the author blind-adjudicates unmatched findings (real or false) and blind-grades a random 20%. Below 90% agreement, the author's blind grades replace the judge's.
- **Metrics per run:**
  - recall
  - precision: (catches + adjudicated real) ÷ findings
  - trace rate: seeds whose anchor or ID the run looked up; diagnostic only, and it answers "how often"
- **Results:** per-run grades and metrics, model ID string, CLI version, exact command, transcript path, fixture hash, and the decision 5 outcome.
- **Known limits:**
  - Five runs per arm is still small.
  - The author writes the seed text.
  - The judge is a model.
  - A strong arm (a) is a legitimate fail: it means text alone is enough on this fixture.

## Concerns
| # | Concern | Owner | Resolution |
|---|---|---|---|
| 1 | The intent bars free paraphrase, but L1 fields are structured restatements. | Matt | **Resolved:** cited fields carry verbatim quotes. C6 checks the quotes and the derived values, and a person verifies the rest, with a blind re-derive sample measuring their error rate. |
| 2 | Putting the commentary in phase 1 roughly doubles extraction. | Matt | **Resolved:** keep it. Commentary-only duties are the omission case the intent exists for. |
| 3 | Appetite vs. scope. | Matt | **Resolved:** four weekends plus a buffer week. Off-path work waits for accept, and the fallbacks cap the outcome at revise (see plan). |
| 4 | `verified_on` needs an official edition. | Matt | **Resolved:** the govinfo 2026 edition (revised as of 2026-01-01) is available. Set it by normalized-text comparison. |

## Carried forward
| Item | When |
|---|---|
| eCFR lists 1024.41 versions on both 2025-05-16 (publication of FR 2025-08643) and 2025-07-15 (its effective date). The same pattern appears in 2021 (2021-06-30 published, 2021-08-31 effective), which suggests eCFR also records a version on the publication date. Diff the point-in-time XML locally, then set `version_fr_citations` and `version_effective_date`. | plan, step 3 |
| Rules for `second-reviewed`, and who grants it | phase 2 |
| A Federal Register watch for future-effective rules | phase 2 |
| Investor-guide tier records | phase 2+ |
| C1 pattern expansion from `topics.yaml`, and C1 recall measured on the fixture's labeled claims | after the decision |
| `regcorpus init` (writes the consumer hook) | first non-fixture consumer |
| Whether `fetch --verify` against a stored version dated after the govinfo edition's 2026-01-01 records `verified_on: null` or refuses, since that edition can't hold it (moot while every stored version predates 2026-01-01; decision 14) | the first stored version after 2026-01-01 |
