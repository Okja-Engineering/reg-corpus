// Package govinfo reads the official edition that `regcorpus fetch
// --verify` compares L0 with: govinfo's CFR annual edition, as one
// section's granule XML, or Supplement I's (R1; spec "Upstream", "Concerns" 4). Built in plan
// step 6; the owner's calls and the chief of staff's rulings are ADR 0014.
// It does no I/O: internal/ecfr's client fetches the granule (a section's
// through govinfo's link service, LinkPath; Supplement I's by its path,
// SupplementIPath) and its --verify compares. Supplement I's reading is
// built in plan step 8 (ADR 0016; the bullet on ReadComments, below).
//
//   - The edition is pinned (EditionTitle, EditionYear, EditionDate): the
//     CFR 2026 annual edition, title 12 revised as of 2026-01-01 (F2: G1).
//   - Read reads a granule's whole form, a closed grammar, and refuses
//     anything else (ErrNotGranule), never reading past it: valid UTF-8 with
//     no CR; inside the root, no CDATA section and no character reference
//     to a White_Space character (a space, a line break, a no-break space
//     or any other); one well-formed document (parse.WellFormed, fetch's
//     check of eCFR's XML) whose root CFRGRANULE holds an FDSYS, then one
//     SECTION, and nothing else; the FDSYS's elements in govinfo's order,
//     its CFRTITLE 12, a PARENT naming the section's part, and its DATE the
//     edition's (else ErrOtherEdition); the SECTION a SECTNO, normalized
//     "§ " and the section (else ErrOtherSection), a SUBJECT, then one or
//     more <P>s, none of nothing but White_Space, and page breaks
//     (PRTPAGE), then one citation note (CITA), last, as the granules of
//     1024.30, 1024.31 and 1024.41 have; a <P> text, <E>s of text and
//     empty PRTPAGEs; an attribute only where govinfo's granules have one
//     (an <E>'s T="03", say); a DATE only in the FDSYS; the CFRTITLE, DATE
//     and SECTNO one plain run of text each; no comment or processing
//     instruction inside the root (worklist round 1, §3; round 2, §2). A
//     value of the granule's that an error names is quoted.
//   - The layout rule (F3: C1; Layout): govinfo pretty-prints its XML, so
//     each line break, together with up to Indent (12) spaces after it, is
//     layout and is deleted, in each run of character data on its own, the
//     SECTNO's and SUBJECT's too. Nothing else is deleted or trimmed: a
//     space that is not among the first 12 after a break (one before the
//     first break of a run of them, or a thirteenth after the last) is
//     text, and so is White_Space at a text's edge, every paragraph's
//     alike, as decision 13 trims nothing. Indent is the most govinfo's
//     pretty-printer emits there (a <P>'s content, three levels of four
//     in). The heading is the SECTNO, one space and the SUBJECT; a
//     paragraph is its text with each <E>'s text in place and each PRTPAGE
//     dropped; the CITA is left out, as sha256_text leaves eCFR's out (ADR
//     0013, F3).
//   - What fetch --verify compares: the heading and each paragraph, each
//     side normalized by decision 13 alone, with the stored version's, one
//     for one, and the hash anchors.JoinSection and anchors.Hash give,
//     sha256_text's. Every character is compared but the layout. So a
//     change in govinfo's layout can give a false mismatch (verified_on:
//     null), and a false match in one way only: where govinfo meant a
//     space, between two words or at a text's edge, and wrote it as a
//     maximal run of one or more literal LFs, each followed by up to 12
//     literal spaces, while the stored text has no space there, the two
//     read alike. The live granules of 1024.30, 1024.31 and 1024.41 equal
//     the paragraphs of the stored raw XML one for one once both are normalized, 8, 24 and 75 of
//     them, with nothing trimmed (ADR 0014, "A correction to F3's option
//     text", which corrects "never a false match").
//   - ReadComments (plan step 8; ADR 0016: the owner's F1, "Everything,
//     incl. govinfo"; the chief of staff's F12) reads govinfo's granule of
//     Supplement I to Part 1024 through the same reader as Read, its form
//     Read's but that the root holds an APPENDIX: an EAR (one plain run of
//     text, else ErrNotGranule; "Pt. 1024, Supp. I", else
//     ErrOtherSection), then HDs (each with any SOURCE or none)
//     and <P>s, which hold what a section's do, and page breaks, in any order, then one
//     CITA, last; its FDSYS may hold a TITLE, which a section granule's may
//     not (it refuses, as before plan step 8; PR #13's round 1, §8), and
//     its VOL must be Volume, 8 (else ErrNotGranule). The errors for
//     another VOL and for another EAR call it an appendix granule. It
//     slices the comments on a section as
//     regcorpus parse slices eCFR's, by parse's predicates: exactly one HD
//     opens them (parse.OpensComments; govinfo writes "§", a thin space and
//     "1024.41—"), else ErrOtherSection, and they run to the next HD that
//     opens the comments on another section of the part or on an appendix
//     (parse.EndsComments), or to the appendix's end, holding one or more
//     <P>s. An HD inside them that opens no other comments, one naming the
//     section itself among them, refuses, and so do, outside them, before
//     or after, an HD that names the section without opening its comments
//     (parse.NamesSection; round 6, 1a), and a <P> or an HD whose text has
//     a comment heading's form (parse.CommentHeading), each with
//     ErrNotGranule (round 1, §1; round 2, §1 and §2). A comment on the
//     section outside them, under no form refused, is neither read nor
//     refused (round 6). The heading is the opening HD's text, its layout
//     deleted, and the paragraphs the slice's; the CITA is left out. The
//     2026 granule's 123 paragraphs equal supplement-i/41's stored ones one
//     for one once both are normalized, and its heading and paragraphs,
//     joined and normalized as sha256_text's are, hash to supplement-i/41's
//     sha256_text. Volume is stated, not asked: the link service has no
//     form for an appendix, and its redirect for 1024.41 names
//     CFR-2026-title12-vol8; SupplementIPath is govinfo's package and
//     granule naming for that volume.
//   - An independent oracle, internal/anchors/testdata/oracle.py (Python's
//     standard library), decodes the committed granule of 1024.41 with its
//     own XML parser, refuses a CR, and inside the root a CDATA section or a
//     reference to a White_Space character, applies the layout rule to each
//     run on its own, trims nothing, and computes the same hash;
//     granule_test.go pins it: 1024.41's sha256_text. It is not extended to
//     Supplement I, whose granule supplement_test.go pins to the stored
//     sha256_text, nor to 1024.30 and 1024.31, whose granules (plan step 9,
//     ADR 0017) cite_only_test.go pins to the stored sha256_text, which
//     internal/anchors/testdata/oracle_cite_only.py computes from eCFR's
//     raw XML.
//
// It holds no rule content and reads nothing into the text: the comparison
// is equality of normalized text.
package govinfo
