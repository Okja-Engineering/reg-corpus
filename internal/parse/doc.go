// Package parse is the deterministic, rule-based label state machine that turns
// eCFR XML into a tree (R1a). It recognizes labels only by position, resolves
// (i)/(v)/(x) by sequence, and fails on any label it cannot place. It never
// guesses, and it never reads what the text means.
//
// Built (plan step 4): Parse for a section of 1024.41's form: a <DIV8
// TYPE="SECTION"> with an N attribute, holding one HEAD, then one or more P
// elements, then at most one CITA, with <I> the only element inside a P, not
// nested and not empty. HEAD, P and I carry no attribute and CITA none but
// TYPE; the DIV8's other attributes are not read. Anything else fails as
// Malformed: another element, a second HEAD or CITA, a P before the HEAD or
// after the CITA, no HEAD, no P, an empty <I> (<I></I> or <I/>), another
// attribute, a comment, a directive, CDATA, a namespaced element, a
// processing instruction other than one XML declaration at the very start
// of the file, a character reference to a surrogate (U+D800 to U+DFFF), and
// character data outside HEAD, P and CITA that is not XML whitespace (space,
// tab, CR, LF), such as a no-break space or a byte-order mark. Inside the
// section that is judged as decoded, so a character reference to whitespace
// passes; outside it, as written (WellFormed), so one fails.
//
// WellFormed (wellformed.go) is the one check of an XML document's form, and
// Parse runs it first. Among others, fetch (internal/ecfr) runs it on every
// body before storing it and on the stored raw file meta set or a section's
// --latest reads (ADR 0018), anchors.Cited on the raw XML meta set reads
// citations from, and internal/govinfo on each granule it reads, so they
// refuse the same malformed XML and can't drift apart. What it refuses
// fails as Malformed with its message: XML that is not well-formed, an XML
// declaration that breaks its grammar, a duplicate attribute on any element
// (the root's too), text or a second element outside the root, and a
// declaration such as <!DOCTYPE>; such text, declaration or PI is named as
// written, quoted. Parse's own rules above then apply. It lives
// here because fetch may import parse but parse must not import internal/ecfr,
// which holds the network client, and a package of its own isn't needed for
// one function. The root element is left to the caller: fetch checks it is the
// source's, of every body and, for meta set and a section's --latest, of
// the stored raw file (ADR 0018), Parse that it is a <DIV8
// TYPE="SECTION"> with an N (ParseAs, in the definitions form a <DIV8
// TYPE="SECTION"> too, and in the comments form, given a section to
// interpret, a <DIV9 TYPE="APPENDIX">, below).
//
// Parse reads in three passes and reports one failure, from the first pass
// that fails: the XML's form, WellFormed's and then the rules above, each the
// first fault the reader meets as it reads; then each paragraph's lead, the
// paragraphs in order, and within a lead the failure that comes first in the
// XML; then each label's place in document order. In a slice of Supplement I
// (plan step 8, below) some checks keep an order of their own, not always
// the XML's, such as slice's, after the whole appendix is read, headingLead's
// on a comment heading and italicHeading's on an italic comment number, and
// so do 1024.31's introductory paragraph's and each definition's (plan step
// 9, below), each in its table's order.
//
//   - Label position (ADR 0012, spec decision 12): a label counts only in a
//     paragraph's lead: at the start of the <P>, right after a heading past
//     the one "—" or one space that ends it, or right after another lead
//     label ("(A)(<I>1</I>)"). The lead ends at the first other text; a
//     label after that is running text (a cross-reference) and is never
//     structural. A label after another in one lead must open the level
//     below it.
//   - Where the lead almost goes on (ADR 0012), decided in one place,
//     follow in label.go. A run is the text up to the first letter or
//     digit, italic or not: after a label (so it holds the start of any
//     heading), after a heading, and after each dash inside a heading. A
//     dash there is any Unicode dash punctuation, Pd (in Go's Unicode 17.0.0
//     tables: U+002D, U+058A, U+05BE, U+1400, U+1806, U+2010 to U+2015,
//     U+2E17, U+2E1A, U+2E3A, U+2E3B, U+2E40, U+2E5D, U+301C, U+3030,
//     U+30A0, U+FE31, U+FE32, U+FE58, U+FE63, U+FF0D, U+10D6E and
//     U+10EAD), or the minus sign U+2212. Each case:
//     1. A chained label: right after a label with nothing between, or
//     right after a heading past exactly one "—" or one space.
//     2. One rule, paren in label.go, decides every other "(" in every
//     run: the first fails as Unplaceable at that "(". If no label starts
//     there, it is a "(" that starts no label ("(1 )", "(1.)", "()", "(é)",
//     "(see below)"), as at the start of a <P>. If one does, it is a label
//     past the wrong separator ("(a) (1)", or "–", ". " or two spaces after
//     a heading), in the italic text where a heading goes, before its
//     first letter or digit ("(a) <I>“(1) Head”</I>"), or after a dash
//     inside a heading ("(a) <I>Head—(1) Sub.</I>"). So a heading that
//     begins with a parenthesis fails ("(a) <I>(see below) Head.</I>"); a
//     parenthesis later in its words, after its first letter or digit and
//     not after a dash, is its text ("(see (1))").
//     3. A heading is one <I> element after a label and exactly one space
//     outside the <I>. Italic text in the run, or right after it, past
//     anything else (nothing, two spaces, a no-break space, a quotation
//     mark), or with a space first inside the <I>, fails as Malformed at
//     its first italic character. A second <I> right after the heading
//     fails as Malformed at its start tag.
//     4. Otherwise the lead ends at the run's end, and what follows is
//     running text: in "(a) 2(1) text." the digit ends the run, so "(1)"
//     is running text.
//   - Label shape: "(", ASCII letters or digits, ")". A label's token is one
//     run of text: all in one <I> element or none of it in any. Only an
//     italic-level label has italics: its whole token, a number, is in one
//     <I>, as in "(<I>1</I>)". Italic parentheses, a partly italic token, a
//     token in more than one <I> element ("(<I>1</I><I>2</I>)"), an italic
//     letter, a number with a leading zero or too large for an int, and a
//     roman numeral not written the standard way fail as Unplaceable.
//   - Depth comes from the label sequence: letter, number, lowercase roman,
//     capital letter, italic number. A stack of open levels holds each
//     level's last value; a label of a kind is a child of the open level
//     above it and closes the levels below it.
//   - (i), (v) and (x) read both as a letter and as a roman numeral; (c),
//     (d), (l) and (m) are letters only. Each is a letter only when the last
//     letter-level sibling directly precedes it ((h), (u), (w)); otherwise
//     roman. When the roman reading can be placed too, the next label in
//     document order decides (ADR 0012): the reading after which it can be
//     placed is taken. If no label follows, or the next can be placed after
//     neither, the parse fails as Unplaceable, naming both readings.
//   - Each label must follow its last sibling by one, and a new level starts
//     at its first label. Otherwise the parse fails with an *Error naming the
//     reason: Skipped, Repeated, OutOfOrder or Unplaceable. A <P> that does
//     not start with a label fails as Unlabeled (in the definitions form, one
//     that starts with no label and no term either, but for the first,
//     below).
//   - Locations: an *Error holds a line and a column, in bytes, in the XML.
//     A line ends at LF, at CRLF or at a lone CR, as XML reads line ends.
//     For a label, they are its "(", or in a slice of Supplement I the
//     first character of a comment's or sub-item's, or of a comment
//     heading's ("41(", past any "Paragraph "); for a "(" that starts no
//     label, or one after a comment heading's label, that "("; for
//     Unlabeled, the paragraph's first character, or its <P> tag if
//     it is empty; for a misplaced heading, its first italic character, and
//     for a second <I> right after a heading, its start tag, but for the
//     heading of an italic comment number that no other label follows
//     (follow), where italicHeading's comment (label.go) says, pos being
//     the character after the number's ".", or the <P> tag if there is
//     none; for a comment heading that isn't one <I> holding its <P>, its
//     first character outside an <I>, or if there is none its second <I>'s
//     start tag; for a slice with no <P>, the
//     start tag of the heading that opens it; for an introductory
//     paragraph or a definition of 1024.31, where its table (plan step 9,
//     below) says, Unrecognized among them; for any other Malformed,
//     the start of what is wrong: the element or token (an element's start
//     tag for an attribute it may not carry, an empty <I>'s start tag), the
//     character reference to a surrogate, the first byte of stray text that
//     is not whitespace (outside the root, as written: the "&" of a
//     character reference), the root's start tag (<DIV8>, or an appendix's
//     <DIV9>) for a missing N or HEAD, a section with no P, an appendix
//     with no heading that opens the comments, or a definitions section
//     with no definition, the end of the file for no
//     root element, and for XML that is not well-formed, the start of the
//     token the decoder was reading (e.g. the text that holds a bad
//     entity), or the end of a truncated file. Only the messages that
//     element (parse.go) lists call the root "the section element" or "the
//     appendix element", by the kind read (PR #13's round 4, N5, and round
//     5, S1): the others, such as the one that refuses a namespaced root,
//     don't.
//   - Deterministic: the same bytes, read in the same form, on the same
//     section or on none (ParseAs, below), give the same tree.
//
// The tree (tree.go), for a section of labeled paragraphs (plan steps 8
// and 9, below, say how a slice's and 1024.31's differ): a Tree is the
// section, holding the DIV8's N attribute,
// the HEAD's and the CITA's character data (they are not paragraphs and have
// no label path) and the top-level nodes. A Node holds its label path (label
// values from the top level down, e.g. ["b", "2", "i", "B"]), its level kind,
// the <P> its own text is in (Para, counted from 1), its heading if any, its
// own text and its children in document order. Own text is the XML's
// character data verbatim, not normalized: from the node's label up to the
// next lead label in the same <P>, or the end of the <P>. So it holds the
// label and heading, and the own texts of one <P>, joined, are exactly its
// character data; with Para, the tree alone gives back each paragraph's text
// and which nodes share one. The "—" or space after a heading that a child's
// label follows stays at the end of the parent's own text, and a label
// followed at once by its child's label has its label alone as own text
// ("(A)"). internal/anchors (plan step 5, ADR 0013) decides what that
// separator means: the operative-anchor test leaves it out, the per-node
// hash keeps it, and a multi-anchor join puts nothing between own texts of
// one <P>. Inline <I> is carried as its character data, its markup dropped:
// in a heading, in an italic label ("(<I>1</I>)" is "(1)", its kind Italic)
// and in running text. Locations are not in the tree, so the tree depends on
// the text, not the XML's layout.
//
// The tree's JSON form is the json tags on Tree and Node, kinds by name
// ("letter", "number", "roman", "capital", "italic", "heading", "comment",
// "subitem", "definition", "intro"). This package owns it. Each node's
// sha256, of its normalized own text, is empty in what ParseAs returns,
// and an empty sha256 is left out of the JSON, as is an empty
// "interprets"; internal/anchors sets each anchor's (Kind.Anchor: not a
// comment heading's or an introductory paragraph's) and writes the tree to
// tree.json as that JSON.
//
// ParseAs(data, as) is the one parser; as (As) is how the caller reads the
// XML: its Form and, for the comments form alone, On, the section's tree
// to resolve against. Parse is ParseAs(data, As{}), the labeled form. An
// inconsistent As (an unknown form, the comments form with no On, another
// form with one) is refused before the XML is read, with a plain error.
//
// Built (plan step 8; ADR 0016): ParseAs in the comments form, with on
// (As.On) the section's tree, the one parser for a section and for
// Supplement I's official comments on on's section (1024.41).
//   - Form: Supplement I is a <DIV9 TYPE="APPENDIX"> with an N, holding one
//     HEAD, then <P>s, heading elements (HD1, HD2, HD3) and XREFs (eCFR's
//     links to an amendment) in any order, then at most one CITA, with the
//     same rules as a section's for what may be in a P and where. The
//     caller says which kind is read, never the XML: in the labeled and
//     definitions forms only a section's root is, and in the comments form
//     only the appendix's, so the other
//     kind's root fails as Malformed (PR #13's round 3, §1). The whole
//     appendix is checked for form (the chief of staff's F2); outside the
//     slice, all else that is refused is any other heading element that
//     names on's section, a second opening heading among them, and a block
//     in a comment heading's form (below).
//   - The slice (parse.go, slice): exactly one heading element opens the
//     comments on on's section (OpensComments: "§" or "Section", one
//     White_Space character, the section, then a dash or a space), and
//     they run to the next heading element that opens the comments on
//     another section or an appendix (EndsComments: another section of the
//     part, "1024.", in OpensComments' shape, read by the one commentsOn,
//     or "Appendix", a White_Space run and a name) or to the appendix's end.
//     Each of these fails as Malformed, with its location: a heading
//     element inside the slice that opens no other comments, one naming
//     on's section among them ("§ 1024.41(k)(5) continued"); an XREF inside
//     it; a second opening heading, or none; a slice with no <P>; and
//     outside the slice, before it or after it, any other heading element
//     that names on's section (NamesSection: the shape that opens its
//     comments, but for what comes after the section, which is anything but
//     a letter or a digit, or nothing; round 6, 1a), and a <P>, heading
//     element or XREF whose text has a comment heading's form
//     (CommentHeading, the one test headingLead makes too; PR #13's round 1,
//     §1, which amends the chief of staff's F2: "to the next HD of any
//     level"; round 2, §1 and §2). So a heading that would come right after
//     the slice's <P>s and opens neither ("Subpart D—…", "Supplement II")
//     refuses the source until a ruling (round 2, §4). But a comment on
//     on's section outside the slice, under no form refused ("§
//     41(k)(5).", say), is neither read nor refused (round 6).
//     internal/govinfo's ReadComments slices by the same four
//     predicates. The tree's Section is the appendix's N, its
//     Interprets on's section, its Heading the opening heading's text, its
//     HeadingFrom that element and its line (for a message; not in
//     tree.json), and it has no Citation: the appendix's one note is
//     outside the slice. Its Note is the appendix's note, not in tree.json
//     (ADR 0018).
//   - Closing layout (closingLayout): the last LF in one of Supplement I's
//     heading elements and up to LayoutIndent (12) spaces after it are
//     deleted, when nothing but spaces follows the LF, and it and each of
//     those spaces is written as itself, as govinfo's layout is (the
//     owner's Q7 call, asked of these elements alone). Any more spaces are
//     text, and so is a character reference to either, and a CR written
//     before the LF or alone, which text.md refuses in the slice's heading.
//     A section's HEAD has no closing layout: one that holds a line break
//     refuses the source, as before plan step 8 (round 1, §2).
//   - Comment headings (label.go, headingLead and placeHeading): a <P> of
//     the slice that starts "41(" or "Paragraph 41(" is a heading, one <I>
//     holding the whole <P>; its labels name one node of on (41(b)(2)(i)
//     names b-2-i), past which a title may follow with a space or none; any
//     later "(" fails as Unplaceable, so a range or second paragraph
//     written with one does. Nothing else in the title is parsed, so one
//     written with no "(" is part of it ("41(g)(1)–3" names g-1; round 6).
//     It must name a node of on (else Unplaceable) after the last
//     heading's in on's document order (Repeated, OutOfOrder); any node may
//     have none (the chief of staff's F7, F8). A heading is a top-level
//     node of kind Heading with the path of the node it names and its
//     whole <P> as own text: no anchor of its own (the owner's F5). In a
//     slice, Para counts the slice's <P>s.
//   - Comments and sub-items (commentAt): decision 12's lead rule with
//     "1." (Comment) and "i." (SubItem) as the tokens, each followed by a
//     space or the <P>'s end (the chief of staff's F9): a <P> that is no
//     comment heading starts with one, else it fails as Unlabeled, or as
//     Unplaceable if it starts with a label that commentAt recognizes and
//     then refuses, such as "01." (its comment says which); an italic
//     comment number counts only at the start of its <P>, opening
//     its <I>, whose rest is its heading (italicHeading), unless a sub-item
//     follows it past one space, when it has none ("<I>1.</I> i. Text.";
//     follow; round 6, A-F2); a sub-item may follow a comment's heading, or
//     its number and the one space after it ("4. i. Although"; round 1,
//     §3), in one <P>. Comments count from 1 under each heading, sub-items
//     from i under each comment, by one (else Skipped, Repeated, OutOfOrder or
//     Unplaceable, as a label of the regulation's fails); a comment or
//     sub-item before any heading fails as Unplaceable. A comment's path
//     is its heading's path, Interp ("interp") and its number; a sub-item's that and its numeral.
//   - The levels (levels): one scheme at a time, the regulation's five, or
//     under each of Supplement I's comment headings comment and sub-item;
//     Kind.Label gives how a label reads ("(b)", "1.", "i.").
//
// Built (plan step 9; ADR 0017): ParseAs in the definitions form, for
// 1024.31, a section whose paragraphs are an introductory paragraph and
// definitions. The source table gives the form (the chief of staff's C1),
// never the XML; the section's form, its root and what may be in a P are
// a labeled section's.
//   - Paragraphs (label.go, leads): the first is the introductory
//     paragraph, whatever its shape (introLead). Any later one is read for
//     a label first, as in a labeled section: one that starts with a label
//     is a lead, and one that starts with "(", italic or not, is one or
//     fails as Unplaceable, as in every section; then an unlabeled one that
//     opens with <I> is a definition (termLead); any other fails as
//     Unlabeled at its first character, or its <P> tag if it is empty.
//   - The introductory paragraph, checked in this order (I1, I2, I3): it
//     starts "For purposes of " (else Unlabeled, at its first character or
//     its <P> tag), holds no <I> (else Malformed, at the first <I>'s start
//     tag), and ends with ":" (else Unlabeled, at its last character's
//     first byte). It is a top-level node of kind Intro, with an empty
//     path, Para 1, no heading and its whole <P> as own text: no anchor
//     (the owner's F3).
//   - A definition, checked in this order, the first failure winning (D1
//     to D9; termLead's comment gives each location, the <P> tag for D2
//     and for D7 with nothing after the space): its term is one <I>
//     (Malformed); text follows it outside the <I>; the term holds only
//     ASCII letters and single spaces, none first or last; no word of it
//     is "or" or "interp"; one space, U+0020, follows it outside the <I>;
//     then "means " or "has the meaning " (each Unrecognized,
//     "unrecognized term"); no <I> opens in
//     those words (Malformed); and no earlier definition has its slug
//     (Repeated). Its slug is the term in lowercase with a hyphen for each
//     space. It is a top-level node of kind Definition, path [slug], the
//     term as written inside the <I> as its heading, and its whole <P> as
//     own text, term included. Labels are not read inside it.
//   - Labels after a definition are under it: number, lowercase roman,
//     capital letter, italic number, as the regulation's below the letter
//     level, each node's path the slug then the labels' values
//     (["successor-in-interest", "1"]). A labeled paragraph's lead fails
//     as in a labeled section. Every label that can't be placed under a
//     definition fails as unplaceable, as R1a says of any label it can't
//     place: for example, a label before the first definition, a letter
//     label, a label whose level isn't open ((ii) or (A) right after a
//     definition), a chained label that doesn't open the level below
//     ((1)(2)), or a label of a shape no section reads. A label of a shape
//     no section reads is refused already at its paragraph's lead, before
//     any label is placed. Each is Unplaceable, with the detail place, fit
//     or labelAt gives it ("a label before the first definition is under
//     no term", "letter labels are not read here"). Skipped, Repeated and
//     OutOfOrder are as in every scheme. A definitions section with no
//     definition fails as Malformed at its root's start tag, a check made
//     last: every paragraph's lead and every label's place (ParseAs's
//     second and third passes) come before it, so an introductory
//     paragraph followed only by labels fails at the first label, as
//     Unplaceable.
//
// Not built here:
//   - Writing tree.json, text.md and per-node hashes into sources/,
//     normalizing text and anchor IDs from label paths (1024-41-b-2-i-B):
//     internal/anchors (plan step 5) and `regcorpus parse`.
//   - Overrides: 1024.41, Supplement I, 1024.30 and 1024.31 parse with no
//     override, so none are applied yet. The first source that needs a
//     reviewed overrides.yaml entry builds its application, before parsing
//     (R1a).
package parse
