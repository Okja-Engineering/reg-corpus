// Package anchors turns a parsed tree into anchors and a source's derived L0
// files: it normalizes text, names anchors, decides which are operative,
// joins own texts for a multi-anchor cite, and builds tree.json (each
// anchor with the sha256 of its normalized own text), text.md and
// sha256_text from a source's raw XML. It never reads what the text means.
//
// Requirements: R1 (hashes and metadata), R1a (text.md generated from
// tree.json), spec "Definitions" (anchor, own text, operative anchor,
// normalized text, multi-anchor cite) and "Granularity" (per-node hashes).
// Built in plan step 5; the owner's calls and the chief of staff's choices
// are ADR 0013.
//
//   - Normalize (normalize.go): Unicode NFC (golang.org/x/text, the module's
//     one dependency), then U+2018 and U+2019 to ', U+201C and U+201D to ",
//     U+2013 and U+2014 to -, then every run of Unicode White_Space to one
//     space, nothing trimmed (pins N1–N5). Hash is the lowercase hex sha256
//     of a text's normalized UTF-8 bytes. Both refuse text that isn't valid
//     UTF-8 with an error, rather than read it as U+FFFD.
//   - ID (anchors.go): the section with "." made "-", then the label path
//     joined by "-": 1024-41-b-2-i-B, and for the italic level
//     1024-41-c-2-v-A-1.
//   - Operative: a node's own text minus its label, the one space before
//     its heading, the heading, and the one dash or space that ends the
//     heading is not empty (the owner's F1 call). It is decided on the whole
//     own text normalized as one string, past the normalized label, space
//     and heading, so an em or en dash, a no-break space or a run of
//     White_Space is that one separator, and a heading's own trailing
//     White_Space is the heading's one space. Same kind, same path, same
//     heading and same normalized own text give the same verdict. 75 of 1024.41's 91
//     nodes are operative.
//   - ConditionalLeadIn: an operative anchor with a child that is an anchor,
//     whose whole own text normalized holds "if", "unless", "except",
//     "provided that" or "notwithstanding" as whole words, in any case (ADR
//     0021, F5). C6 lead-ins (plan step 13) requires a record citing an
//     anchor to cite each such ancestor of it too. 10 of 1024.41's
//     anchors are, and one comment of Supplement I's.
//   - Document: a tree's nodes in document order, each before its children,
//     this package's one notion of document order and of nodes consecutive
//     in it (internal/parse lists a section's paths in the same order, to
//     place a slice's headings).
//     Runs splits a cite into runs of consecutive anchors; Join gives one
//     string per run, own texts with nothing between two in one <P> and one
//     space between <P>s (the owner's F2 call), raw, so a quote is matched
//     within one run's text normalized as one string (N6), and never crosses
//     a join between anchors that aren't consecutive. Both refuse an empty
//     cite, a nil anchor, one not in the document and one given twice, each
//     with its named error.
//   - Build (build.go): BuildAs in the labeled form, parse.Parse, then each
//     node's sha256 is Hash of its
//     whole own text, its heading's separator included (the owner's F1 call);
//     tree.json is the tree's JSON form (EncodeTree: two-space indent, no
//     HTML escaping, a trailing LF); text.md is the section as it reads
//     (TextMD: "# " and the HEAD, each <P>'s text, the CITA, each after a
//     blank line, verbatim, with no markup but the "# " that starts the
//     heading line; the chief of staff's F5 choice, T1, ending with exactly
//     one LF), and a HEAD, a node's own text or a CITA that holds a line
//     break (but one LF ending the CITA), or nothing but White_Space (an
//     empty line), is refused, not rewritten; sha256_text is Hash of the
//     HEAD, one space and the whole document joined as one run (SectionText;
//     the owner's F3 call, the CITA left out), normalized as one string. The
//     same raw bytes give the same bytes out.
//   - The one check of a stored source (check.go; round 2 of PR #11, §2),
//     network-free, in this order, each refusal an *l0.Conflict: (1) its
//     identity and raw file (l0's Stored: meta.yaml names the source, raw/
//     holds exactly the raw file it describes, with sha256_raw's bytes); (2)
//     no overrides.yaml, since applying overrides isn't built (R1a); (3) the
//     raw XML builds in the source's form (BuildAs, the form l0.Source.Form
//     names: the parser's location, another kind's root among what it
//     refuses, or where text.md would break a line or show an empty one);
//     (4) it is the source's section (l0.Source.Section, the root's N) and
//     interprets what the source does (l0.Source.Interprets' Section, or
//     nothing); (5) its citation note cites each of version_fr_citations
//     (Cited, cited.go, the check meta set makes, ADR 0011); then (6)
//     tree.json, text.md and sha256_text are what it derives
//     (Derived.Stale). So what the source table says a source is, its root's
//     element, TYPE and N and the section it interprets, is checked on the
//     stored raw XML here and in the parser, never taken from it (PR #13's
//     round 3, §1). l0's Stored, step 1, parses no XML, so a command that
//     makes it and not steps 2 to 4 (meta set and fetch --latest on a
//     section) checks only that the raw XML is one well-formed document with
//     the root's element, TYPE and N, by fetch's check of a body
//     (internal/ecfr's storedRoot, ADR 0018), not that it builds or what it
//     interprets; meta set also makes step 5's check of the citations it
//     sets; plain fetch makes it too, then compares the stored bytes with
//     the XML eCFR serves, whose root it has checked. Steps 2 to 5 are one
//     unexported derivation. Its write half is Write; its check half is
//     Check (fetch --verify, inside l0.Update, which makes step 1) and
//     CheckStored (step 1 by l0.Read and Stored, then Check: `regcorpus
//     text`, internal/lookup, plan step 7, ADR 0015; fetch --latest on a
//     slice of Supplement I; and the derivation itself, of the section a
//     slice interprets: plan step 8, below).
//   - Write (write.go): `regcorpus parse` (internal/ecfr, parsecmd.go) calls
//     it with a source from the source table. Through l0.Update, under the
//     source's lock and after the stored-state check (ADR 0010), it derives
//     the source from the raw XML that check read (steps 2 to 5), sets
//     sha256_text, and hands Update tree.json's and text.md's bytes, which
//     Update alone writes (only what differs). Update keeps every other
//     field but verified_on and verified_sha256_text: it sets verified_on,
//     if present, to null when sha256_text changes or it is a date not bound
//     to sha256_text, and removes a verified_sha256_text beside a date it
//     sets to null or beside no date (the owner's call Q5, 2026-11-28, on
//     the chief of staff's round-2 ruling §1; ADR 0015; ADR 0018). It
//     refuses (*l0.Conflict, nothing written) what Update refuses and what
//     steps 2 to 5 refuse, and returns the meta.yaml Update left.
//   - Derived.Stale (write.go) is the one comparison of a source's stored
//     L0 with what BuildAs derived from its raw XML: tree.json and text.md
//     (l0.State.Stale) and meta.yaml's sha256_text, naming each that
//     differs: step 6 of Check, through which fetch --verify (plan step 6,
//     ADR 0014) refuses to vouch, `regcorpus text` to print, fetch --latest
//     to compare a slice of Supplement I, and the derivation of a slice to
//     resolve its headings against the section it interprets, while it
//     names any.
//
// Built (plan step 8; ADR 0016): Supplement I's official comments on
// 1024.41 as anchors.
//   - BuildAs(raw, parse.As{Form: parse.Comments, On: on}) builds a slice
//     of Supplement I: parse.ParseAs against on, 1024.41's tree, then
//     each comment's and sub-item's sha256 as a node's; a comment heading,
//     no anchor (the owner's F5), has none. text.md is "# " and the heading
//     that opens the comments, then each <P>'s text (headings and comments)
//     after a blank line, with no citation note; sha256_text is Hash of
//     that heading, one space and the slice joined as one run (the owner's
//     F4). Derived.As.On is the tree its headings resolved against. When
//     text.md refuses the heading it starts with, the error names where
//     that came from: 1024.41's "1024.41 HEAD", or, in a tree the parser
//     made, the slice's opening heading element and its line ("<HD2> at
//     line 352", parse.Tree.HeadingFrom), the line counted as parse's
//     errors count it (PR #13's round 1, §5). It names a comment heading
//     it refuses as Name does, below.
//   - ID names a comment by its path: 1024-41-b-2-i-interp-1, a sub-item
//     1024-41-b-interp-1-ii (parse.Tree.AnchorSection, the section the
//     slice interprets). Name (anchors.go) is how a message names a node:
//     an anchor by its ID, a heading as "the heading on" the ID of the
//     paragraph it names, and, since plan step 9, 1024.31's introductory
//     paragraph as "the introductory paragraph of 1024.31". Operative
//     reads a comment's label as "1." and a sub-item's as "i."
//     (parse.Kind.Label), and refuses a heading; three comments are their
//     number and heading only, so not operative.
//   - The one check of a stored source (check.go): for a slice
//     (l0.Source.Interprets), step 3 builds the raw XML against the section
//     it interprets as CheckStored vouches for that section (the chief of
//     staff's F8), so a refusal of 1024.41 is a refusal of the slice,
//     naming both. CheckStoredOn is that check given the section's, when
//     the caller has just made it (regcorpus text's comments line), so one
//     call checks 1024.41 once (round 1, §9). Given another section's
//     check, it refuses, by step 3 or step 4 (round 3, §1); given one with
//     no tree, by step 4's refusal, made before anything is built (the
//     chief of staff's M-B ruling, ADR 0017).
//
// Built (plan step 9; ADR 0017): 1024.31's definitions as anchors, and
// the form that says how a source's raw XML is read.
//   - BuildAs(raw, as) reads raw in the form as names (parse.As: Labeled,
//     the zero value, which Build is; Definitions, 1024.31's; Comments,
//     with as.On, a slice of Supplement I's), and Derived.As is that as, so
//     a fresh copy is built as the stored one was. The check's step 3
//     takes the form from l0.Source.Form (parseForm, the one mapping from
//     l0.Form; an unknown value is refused, naming the raw file), and the
//     tree from l0.Source.Interprets; ParseAs refuses a form and a tree
//     that don't go together, so a source table that pairs them wrongly is
//     refused, never read another way.
//   - A definition's ID is its slug, the term in lowercase with a hyphen
//     for each space, then any label values: 1024-31-day,
//     1024-31-successor-in-interest-1. Its lead is its term alone, with no
//     label, so Operative takes the term and the one space or dash after
//     it away. 1024.31's introductory paragraph is no anchor (no ID, the
//     owner's F3; parse.Kind.Anchor): it has no sha256 (the chief of
//     staff's C3), Operative and lead refuse it, and Name calls it "the
//     introductory paragraph of 1024.31". Its
//     own text is in text.md and sha256_text, as a comment heading's is.
//
// This package imports internal/parse, internal/l0, internal/meta and
// x/text, never internal/ecfr, so `fetch --verify` (internal/ecfr, plan
// step 6, ADR 0014) checks the stored source with Check, refusing
// stored files that aren't BuildAs's (as `regcorpus text` does, from
// internal/lookup, which has no network code), rebuilds a fresh fetch with
// BuildAs, as the stored source was read, and compares its nodes with the
// stored tree's, compares govinfo's
// paragraphs with Document.Paragraphs one by one, and hashes govinfo's
// heading and paragraphs as sha256_text is (JoinSection, the one join
// SectionText uses too).
//
// Not built here: applying overrides (the first source that needs one);
// C6's quote matching, within one run of a cite's Join, and its hash
// checks (plan step 13); the conditional-lead-in test (plan step 13);
// inventory --init (plan step 14).
package anchors
