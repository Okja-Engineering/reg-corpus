package parse

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Parse parses one eCFR section's XML into a Tree: ParseAs in the labeled
// form, the zero As, so an appendix fails as Malformed, and so does a
// paragraph that doesn't start with a label.
func Parse(data []byte) (*Tree, error) { return ParseAs(data, As{}) }

// Form is how a source's XML is read (plan step 9, ADR 0017).
type Form int

// The forms: a section whose <P>s each open with a label, the zero value;
// a section of definitions (1024.31); and a slice of Supplement I, its
// comment headings resolved against a section's tree.
const (
	Labeled Form = iota
	Definitions
	Comments
)

var formNames = [...]string{"labeled", "definitions", "comments"}

func (f Form) String() string {
	if f < 0 || int(f) >= len(formNames) {
		return fmt.Sprintf("Form(%d)", int(f))
	}
	return formNames[f]
}

// As is how a source's XML is read: its caller, never the XML, gives it.
// On is, for Comments, the section's tree the comment headings resolve
// against, and nil for any other form.
type As struct {
	Form Form
	On   *Tree
}

// check refuses an inconsistent As: an unknown form, Comments with no On,
// or another form with one.
func (as As) check() error {
	switch {
	case as.Form < 0 || int(as.Form) >= len(formNames):
		return fmt.Errorf("parse: unknown form %d", int(as.Form))
	case as.Form == Comments && as.On == nil:
		return errors.New("parse: the comments form is read against a section's tree, and none was given")
	case as.Form != Comments && as.On != nil:
		return fmt.Errorf("parse: only the comments form is read against a section's tree, and the %s form was given one", as.Form)
	}
	return nil
}

// ParseAs parses one eCFR source's XML into a Tree, in the form as names.
// Its caller, not the XML, says which it is (the chief of staff's C1, ADR
// 0017): Labeled and Definitions read a section, whose root is <DIV8
// TYPE="SECTION">; Comments reads Supplement I, whose root is <DIV9
// TYPE="APPENDIX">, sliced to the official comments on as.On's section,
// whose comment headings resolve against as.On's nodes (plan step 8, ADR
// 0016). Any other root, the other kind's among them, fails as Malformed
// (PR #13's round 3, §1), so a tree interprets as.On's section, or nothing
// without it. An inconsistent as (check) is refused before the XML is
// read, with a plain error, not an *Error. It reads in three passes and
// fails with one *Error, from the first pass that fails (the package doc
// says which of a pass's failures): the XML's form (Malformed: WellFormed,
// then the section's or the appendix's form and, for an appendix, its
// slice), each paragraph's lead (Unlabeled; Unplaceable for a label's
// shape or position, or a "(" after a comment heading's label; Malformed
// for a misplaced heading, a second <I> right after a heading, a comment
// heading that is not one <I> holding its <P>, or an italic comment number
// that neither its heading, in the same <I>, nor another label follows
// past one space; in the definitions form, the introductory paragraph's
// and each definition's checks, Unrecognized among them), then each
// label's place in document order (Skipped, Repeated, OutOfOrder,
// Unplaceable). A comment heading's place is the paragraph of as.On it
// names: Unplaceable when as.On has none, Repeated when the last heading
// names it, OutOfOrder when it comes before that one. A comment or
// sub-item before the first heading is Unplaceable, as is a label before
// the first definition. Last, a definitions section with no definition
// fails as Malformed at its root's start tag.
func ParseAs(data []byte, as As) (*Tree, error) {
	if err := as.check(); err != nil {
		return nil, err
	}
	p := &parser{data: data, dec: xml.NewDecoder(bytes.NewReader(data)), form: as.Form, on: as.On}
	if err := WellFormed(data, nil); err != nil {
		var fe *FormError
		errors.As(err, &fe) // with no root func, WellFormed's only error
		return nil, p.fail(fe.Offset, Malformed, "", fe.Msg)
	}
	paras, err := p.section()
	if err != nil {
		return nil, err
	}
	p.open, p.last = levels{scheme: regulation}, -1
	if p.appendix() {
		p.order = map[string]int{}
		for i, path := range paths(p.on.Children, nil) {
			p.order[path] = i
		}
	}
	if p.definitions() {
		p.terms = map[string]int{}
	}
	var leads []lead
	for i, pa := range paras {
		ls, err := p.leads(pa, i+1)
		if err != nil {
			return nil, err
		}
		leads = append(leads, ls...)
	}
	if err := p.place(leads); err != nil {
		return nil, err
	}
	if p.definitions() && len(p.terms) == 0 {
		return nil, p.fail(p.rootStart(), Malformed, "", "a definitions section holds at least one definition")
	}
	return p.tree, nil
}

type parser struct {
	data []byte
	dec  *xml.Decoder
	tree *Tree
	form Form   // the form the caller reads the XML in
	on   *Tree  // for Comments, the section the appendix's comments interpret; else nil
	open levels // the open levels while labels are placed
	// For a slice of Supplement I: the paths of on's nodes in document
	// order, by joined path, and the last comment heading placed (-1
	// before the first). For a definitions section: each term's slug, and
	// the paragraph it is in.
	order map[string]int
	last  int
	terms map[string]int
	// current is the top-level node labels go under: the last comment
	// heading or definition placed, or nil (a labeled section, or before
	// the first). prefix is its nodes' path before their labels' values:
	// a comment heading's path and Interp, or a definition's slug.
	current *Node
	prefix  []string
}

// rootStart is the offset of the root element's start tag: the first
// start tag, as WellFormed and root have read it.
func (p *parser) rootStart() int {
	dec := xml.NewDecoder(bytes.NewReader(p.data))
	for {
		off := int(dec.InputOffset())
		tok, err := dec.Token()
		if _, ok := tok.(xml.StartElement); ok || err != nil {
			return off
		}
	}
}

// paths lists nodes and their descendants' paths, each joined by "-", in
// document order, each node before its children.
func paths(nodes []*Node, out []string) []string {
	for _, n := range nodes {
		out = append(out, strings.Join(n.Path, "-"))
		out = paths(n.Children, out)
	}
	return out
}

// appendix reports whether the parser reads a slice of Supplement I: its
// caller gave the comments form (ParseAs). The XML never decides.
func (p *parser) appendix() bool { return p.form == Comments }

// definitions reports whether the parser reads a section of definitions:
// its caller gave the definitions form (ParseAs). The XML never decides.
func (p *parser) definitions() bool { return p.form == Definitions }

// element is the root element's name in the messages that use it, by the
// kind the caller reads (appendix; PR #13's round 4, N5): root's
// "unexpected … before", "text outside" and "… has no N attribute";
// section's "text directly in", "unexpected … in", "… has no <HEAD>" and,
// for a section, "… has no <P>"; and end's "content after". No other
// message uses it: for instance, not WellFormed's; not next's, such as the
// one that refuses a namespaced root, which names the XML's own element;
// not slice's; and not the one that refuses the root for its name or TYPE,
// which gives the start tag wanted (root).
func (p *parser) element() string {
	if p.appendix() {
		return "the appendix element"
	}
	return "the section element"
}

// next returns the next token and the byte offset where it starts. Tokens
// are contiguous, so a token starts where the one before it ended. WellFormed
// has passed the same bytes, so the decoder fails here only at the end.
// CDATA, a namespaced element, an attribute on HEAD, HD1, HD2, HD3, P or I,
// one but TYPE on CITA, or one but ID, REFID and AMDINSN on XREF (attrs),
// and a character reference to a surrogate fail: 1024.41's form and
// Supplement I's hold none of them, and the decoder would store a surrogate
// as U+FFFD.
func (p *parser) next() (xml.Token, int, error) {
	off := int(p.dec.InputOffset())
	tok, err := p.dec.Token()
	if err == io.EOF {
		return nil, off, err
	}
	if err != nil {
		return nil, off, p.fail(off, Malformed, "", err.Error())
	}
	switch t := tok.(type) {
	case xml.CharData:
		if bytes.HasPrefix(p.data[off:], []byte("<![CDATA[")) {
			return nil, off, p.fail(off, Malformed, "", "unexpected CDATA section")
		}
	case xml.StartElement:
		if t.Name.Space != "" {
			return nil, off, p.fail(off, Malformed, "", fmt.Sprintf("element <%s> has namespace %q", t.Name.Local, t.Name.Space))
		}
		if allowed, ok := attrs[t.Name.Local]; ok {
			for _, a := range t.Attr {
				if a.Name.Space != "" || !slices.Contains(allowed, a.Name.Local) {
					return nil, off, p.fail(off, Malformed, "", fmt.Sprintf("unexpected attribute %q on <%s>", Qualified(a.Name), t.Name.Local))
				}
			}
		}
	}
	switch tok.(type) {
	case xml.CharData, xml.StartElement: // where a reference is decoded
		if i, ref := surrogate(p.data[off:p.dec.InputOffset()]); i >= 0 {
			return nil, off, p.fail(off+i, Malformed, "", "character reference "+ref+" is to a surrogate")
		}
	}
	return xml.CopyToken(tok), off, nil
}

// attrs is the attributes each element of a section's or an appendix's
// content may carry, none for most. <DIV8> and <DIV9> are not here: the
// root's attributes are read where it is. An XREF, eCFR's "Link to an
// amendment", carries its three (the chief of staff's F11 detail).
var attrs = map[string][]string{
	"HEAD": nil, "HD1": nil, "HD2": nil, "HD3": nil, "P": nil, "I": nil,
	"CITA": {"TYPE"}, "XREF": {"ID", "REFID", "AMDINSN"},
}

// surrogate finds the first character reference in raw XML to a surrogate,
// U+D800 to U+DFFF: its index and its text, or -1.
func surrogate(raw []byte) (int, string) {
	for i := 0; ; i += 2 {
		j := bytes.Index(raw[i:], []byte("&#"))
		if j < 0 {
			return -1, ""
		}
		i += j
		semi := bytes.IndexByte(raw[i:], ';')
		if semi < 0 {
			return -1, ""
		}
		ref := string(raw[i : i+semi+1])
		if r, _ := charRef(ref[1 : len(ref)-1]); r >= 0xD800 && r <= 0xDFFF {
			return i, ref
		}
	}
}

// fail is an *Error at a byte offset in the XML (at).
func (p *parser) fail(off int, reason Reason, label, detail string) *Error {
	line, column := p.at(off)
	return &Error{Line: line, Column: column, Reason: reason, Label: label, Detail: detail}
}

// at is the line and column, both from 1, of a byte offset in the XML. A
// line ends at a LF, a CR LF or a lone CR, as XML's line ends do; a column
// counts bytes.
func (p *parser) at(off int) (line, column int) {
	off = min(off, len(p.data))
	line, start := 1, 0
	for i, c := range p.data[:off] {
		if c == '\n' || c == '\r' && (i+1 == len(p.data) || p.data[i+1] != '\n') {
			line, start = line+1, i+1
		}
	}
	return line, off - start + 1
}

// space fails unless character data that starts at off is only XML
// whitespace (space, tab, CR, LF), located at its first other byte. A
// no-break space or a byte-order mark is text.
func (p *parser) space(cd xml.CharData, off int, detail string) error {
	i := 0
	for i < len(cd) && strings.IndexByte(xmlSpace, cd[i]) >= 0 {
		i++
	}
	if i == len(cd) {
		return nil
	}
	raw := p.data[off:p.dec.InputOffset()]
	return p.fail(off+rawOffsets(raw, len(cd))[i], Malformed, "", detail)
}

// what names a token other than character data or an end tag in a message:
// a start tag, a comment or a processing instruction. WellFormed has
// refused every directive, so none reaches here.
func what(tok xml.Token) string {
	switch t := tok.(type) {
	case xml.StartElement:
		return "<" + t.Name.Local + ">"
	case xml.Comment:
		return "comment"
	}
	return "processing instruction"
}

// section reads the root (root) and what it holds: a HEAD, the P elements
// (in an appendix, heading elements and XREFs among them), then at most
// one CITA. It returns the P elements' content, an appendix's only those
// in its slice (slice).
func (p *parser) section() ([]*para, error) {
	start, err := p.root()
	if err != nil {
		return nil, err
	}
	element := p.element()
	var blocks []block
	var head, cita bool
	for {
		tok, off, err := p.next()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.CharData:
			if err := p.space(t, off, "text directly in "+element); err != nil {
				return nil, err
			}
		case xml.EndElement: // </DIV8> or </DIV9>: the decoder has checked it matches
			if !head {
				return nil, p.fail(start, Malformed, "", element+" has no <HEAD>")
			}
			if p.appendix() {
				if err := p.end(); err != nil {
					return nil, err
				}
				return p.slice(start, blocks)
			}
			var paras []*para
			for _, b := range blocks {
				paras = append(paras, b.para)
			}
			if len(paras) == 0 {
				return nil, p.fail(start, Malformed, "", element+" has no <P>")
			}
			return paras, p.end()
		case xml.StartElement:
			name := t.Name.Local
			switch {
			case name == "HEAD" && !head:
				head = true
				text, _, err := p.text(name)
				if err != nil {
					return nil, err
				}
				if !p.appendix() { // an appendix's own title is outside every slice
					p.tree.Heading = text // a section's HEAD has no closing layout (closingLayout)
				}
			case name == "P" && head && !cita:
				pa, err := p.readPara(off)
				if err != nil {
					return nil, err
				}
				blocks = append(blocks, block{name: name, off: off, text: pa.text, para: pa})
			case (headingElement(name) || name == "XREF") && p.appendix() && head && !cita:
				text, written, err := p.text(name)
				if err != nil {
					return nil, err
				}
				blocks = append(blocks, block{name: name, off: off, text: closingLayout(text, written)})
			case name == "CITA" && head && !cita:
				cita = true
				text, _, err := p.text(name)
				if err != nil {
					return nil, err
				}
				p.tree.Note = &text
				if !p.appendix() { // an appendix's one note is outside every slice
					p.tree.Citation = text
				}
			default:
				return nil, p.fail(off, Malformed, "", "unexpected "+what(tok)+" in "+element)
			}
		default:
			return nil, p.fail(off, Malformed, "", "unexpected "+what(tok)+" in "+element)
		}
	}
}

// block is one child of the root as read, with its character data: a <P>
// and its content, or in an appendix a heading element (HD1, HD2, HD3) or
// an XREF, its closing layout deleted (closingLayout).
type block struct {
	name string
	off  int // its start tag's offset
	text string
	para *para // a <P>'s content, nil for any other
}

// headingElement reports whether name is one of eCFR's heading elements
// in an appendix below its HEAD.
func headingElement(name string) bool { return name == "HD1" || name == "HD2" || name == "HD3" }

// slice finds, in an appendix's blocks, the comments on p.on's section
// (the chief of staff's F2, as PR #13's round 1, §1, amends it): exactly
// one heading element opens them (OpensComments), and they run to the
// next heading element that opens the comments on another section of its
// part or on an appendix (EndsComments), or to the appendix's end; the
// heading that opens them, its closing layout deleted (block), is the
// tree's, and where it is, its HeadingFrom. Inside the slice, a heading
// element that opens no other comments fails, as does an XREF, eCFR's
// link to an amendment (the chief of staff's F11 detail), and a slice
// with no paragraph. Outside it, before or after, so does any other
// heading element that names the section (NamesSection; round 6, 1a; a
// second one that opens its comments fails first), and any block, a <P>,
// a heading element or an XREF, in the form of a comment heading on the
// section (CommentHeading; round 2, §2: the appendix writes other
// sections' comment headings as HD2 and HD3 too). Otherwise the rest of
// the appendix is checked for its form only, so a comment on the section
// there, under no form refused, is neither read nor refused. It returns
// the slice's <P>s.
func (p *parser) slice(start int, blocks []block) ([]*para, error) {
	sec := p.on.Section
	opens := -1
	for i, b := range blocks {
		if !headingElement(b.name) || !OpensComments(b.text, sec) {
			continue
		}
		if opens >= 0 {
			return nil, p.fail(b.off, Malformed, "", "a second heading opens the comments on "+sec)
		}
		opens = i
	}
	if opens < 0 {
		return nil, p.fail(start, Malformed, "", "no heading opens the comments on "+sec+` ("§ `+sec+`—" or "Section `+sec+`")`)
	}
	from := blocks[opens]
	line, _ := p.at(from.off)
	p.tree.Heading, p.tree.HeadingFrom = from.text, fmt.Sprintf("<%s> at line %d", from.name, line)
	end := len(blocks)
	for i := opens + 1; i < end; i++ {
		switch b := blocks[i]; {
		case headingElement(b.name) && EndsComments(b.text, sec):
			end = i
		case headingElement(b.name):
			return nil, p.fail(b.off, Malformed, "", fmt.Sprintf("a heading element inside the comments on %s, %q, opens no other section's or appendix's comments, so it does not end them", sec, b.text))
		case b.name == "XREF":
			return nil, p.fail(b.off, Malformed, "", "an XREF inside the comments on "+sec+": eCFR's link to an amendment is read only outside them")
		}
	}
	if end == opens+1 {
		return nil, p.fail(from.off, Malformed, "", "the comments on "+sec+" hold no <P>")
	}
	var paras []*para
	for i, b := range blocks {
		switch _, heading := CommentHeading(b.text, sec); {
		case opens < i && i < end: // only <P>s are left inside the slice
			paras = append(paras, b.para)
		case heading: // a <P>, a heading element or an XREF
			return nil, p.fail(b.off, Malformed, "", fmt.Sprintf("a comment heading outside the comments on %s, %q: they run from the heading that opens them to the next that opens another section's or appendix's comments", sec, b.text))
		case i != opens && headingElement(b.name) && NamesSection(b.text, sec):
			return nil, p.fail(b.off, Malformed, "", fmt.Sprintf("a heading element outside the comments on %s, %q, names %s but does not open them", sec, b.text, sec))
		}
	}
	return paras, nil
}

// OpensComments reports whether text, a heading element's character data
// in Supplement I, opens the official comments on section (plan step 8,
// ADR 0016): "§" or "Section", one White_Space character, the section, and
// then a dash (isDash: Pd or U+2212) or a space. eCFR writes "§ 1024.41—Loss Mitigation
// Procedures", "Section 1024.5 Coverage of RESPA" and "Section
// 1024.38—General servicing policies…"; govinfo writes "§", a thin space
// (U+2009) and "1024.41—". internal/govinfo slices its edition by it too.
func OpensComments(text, section string) bool {
	s, ok := commentsOn(text)
	return ok && s == section
}

// NamesSection reports whether text, a heading element's character data in
// Supplement I, starts by naming section, whether or not it opens its
// comments (PR #13's round 6, 1a): "§" or "Section", one White_Space
// character and the section, with no letter or digit right after it, as in
// "§ 1024.41(k)(5) continued", "Section 1024.41, continued" and "§
// 1024.41", but not "§ 1024.410" or "§ 1024.41a" (commentsOn). By it,
// outside the comments on section, slice refuses a heading element that
// names section without opening them, and internal/govinfo an HD.
func NamesSection(text, section string) bool {
	s, _ := commentsOn(text)
	return s == section
}

// commentsOn is the section text, a heading element's character data in
// Supplement I, names at its start, or "" when it names none, and whether
// text opens that section's official comments. Text names a section by
// "§" or "Section", one White_Space character and the section written
// <part>.<section> in ASCII digits, with no letter or digit right after
// it, and opens its comments when a dash (isDash: Pd or U+2212) or a space
// comes right after it. It is the one reader of that shape: OpensComments
// and NamesSection use nothing else, and EndsComments also reads an
// appendix's.
func commentsOn(text string) (section string, ok bool) {
	for _, word := range []string{"§", "Section"} {
		rest, ok := strings.CutPrefix(text, word)
		if !ok {
			continue
		}
		r, n := utf8.DecodeRuneInString(rest)
		if n == 0 || !unicode.Is(unicode.White_Space, r) {
			continue
		}
		rest = rest[n:]
		part := leadingDigits(rest)
		if part == "" || !strings.HasPrefix(rest[len(part):], ".") {
			continue
		}
		num := leadingDigits(rest[len(part)+1:])
		if num == "" {
			continue
		}
		section = part + "." + num
		if r, _ = utf8.DecodeRuneInString(rest[len(section):]); r == ' ' || isDash(r) {
			return section, true
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return section, false
		}
	}
	return "", false
}

// leadingDigits is the run of ASCII digits s starts with.
func leadingDigits(s string) string {
	return s[:len(s)-len(strings.TrimLeft(s, "0123456789"))]
}

// EndsComments reports whether text, a heading element's character data in
// Supplement I, opens the official comments on another section or an
// appendix, and so ends the comments on section before it (PR #13's round
// 1, §1, which amends the chief of staff's F2, and round 2, §1): another
// section of section's part, in OpensComments' shape (commentsOn), or an
// appendix, "Appendix", a White_Space run and a name (its first character
// a letter or a digit). No other heading ends them, only the appendix's
// end: a heading inside them that names section itself ("§ 1024.41(k)(5)
// continued", "Section 1024.41, continued", "§ 1024.41"), a near-miss
// ("§1024.42", "AppendixMS", "§ 41(g)") or a comment heading ("Paragraph
// 41(g).") fails rather than ending them, and so would any other heading
// right after them ("Subpart D—…", "Sec. 1024.42", "§§ 1024.42–43",
// "Supplement II") until a ruling. eCFR writes "§ 1024.40—…", "Section
// 1024.38—…" and "Appendix MS to Part 1024—…"; govinfo a thin space
// (U+2009) after "§". internal/govinfo slices its edition by it too.
func EndsComments(text, section string) bool {
	if s, ok := commentsOn(text); ok {
		part, _, _ := strings.Cut(section, ".")
		return s != section && strings.HasPrefix(s, part+".")
	}
	rest, ok := strings.CutPrefix(text, "Appendix")
	name := strings.TrimLeftFunc(rest, func(r rune) bool { return unicode.Is(unicode.White_Space, r) })
	r, _ := utf8.DecodeRuneInString(name)
	return ok && len(name) < len(rest) && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

// CommentHeading reports whether text, a block's character data in
// Supplement I (a <P>'s, a heading element's or an XREF's), is in the form of a
// comment heading on section, by its text alone: it starts "41(" or
// "Paragraph 41(", 41 being the number in its part of section (phase 0;
// the chief of staff's F7 and F9), and where its label, "41(…", starts.
// Inside the slice of the comments on section such a <P> is a comment
// heading (headingLead); outside it, any block in that form fails (slice;
// PR #13's round 1, §1; round 2, §2). A heading in another form ("§
// 41(k)(5).") isn't one by this test. internal/govinfo refuses a <P> or an
// HD in that form outside its slice alike.
func CommentHeading(text, section string) (label int, ok bool) {
	_, num, _ := strings.Cut(section, ".")
	label = len(text) - len(strings.TrimPrefix(text, "Paragraph "))
	return label, strings.HasPrefix(text[label:], num+"(")
}

// LayoutIndent is the most spaces after a line break that are layout
// (ADR 0014, F3: C1): govinfo's Indent, and the bound of the closing
// layout of one of Supplement I's heading elements in eCFR's XML, an HD1,
// HD2 or HD3 (closingLayout).
const LayoutIndent = 12

// closingLayout deletes the layout that closes one of Supplement I's
// heading elements, s its character data and written its last run as
// written in the XML: its last line break, a LF, and up to LayoutIndent
// spaces after it, when nothing but spaces follows the LF, and it and each
// of those spaces, any past the twelfth among them, was written as itself,
// as ADR 0014's layout rule deletes a line break and up to 12 spaces after
// it (the owner's Q7 call, "Layout, per ADR 0014", ADR 0016: every
// heading element of Supplement I closes so, and govinfo's copy has no
// such break). Only a literal LF is layout (PR #13's round 1, §2): a CR,
// alone or before the LF (the decoder reads both as a LF), is text, as
// govinfo refuses a CR, and so is a line break or a space written as a
// character reference, as govinfo's are refused, and any space past the
// twelfth, as in govinfo's. Nothing else is deleted; the raw XML stays as
// it is.
// section calls it on an XREF's text too, where it changes only the text a
// message quotes (slice). The owner's Q7 call was asked of Supplement I's
// heading elements alone, so a section's HEAD has no closing layout: one that holds a line break
// refuses the source (text.md), as before plan step 8.
func closingLayout(s, written string) string {
	i := strings.LastIndexByte(s, '\n')
	if i < 0 || strings.Trim(s[i+1:], " ") != "" {
		return s
	}
	if layout := s[i:]; !strings.HasSuffix(written, layout) || strings.HasSuffix(written, "\r"+layout) {
		return s
	}
	rest := s[i+1:]
	return s[:i] + rest[min(len(rest), LayoutIndent):]
}

// root reads up to the root element, with an N, and returns its offset:
// <DIV8 TYPE="SECTION"> for a section, <DIV9 TYPE="APPENDIX"> for a slice
// of Supplement I (appendix). The one processing instruction allowed is the
// XML declaration, which WellFormed has allowed only at the very start; and
// a byte-order mark, which WellFormed allows, is text here.
func (p *parser) root() (int, error) {
	element := p.element()
	for {
		tok, off, err := p.next()
		if err != nil {
			return 0, err
		}
		switch t := tok.(type) {
		case xml.ProcInst:
			if t.Target != "xml" {
				return 0, p.fail(off, Malformed, "", "unexpected "+what(tok)+" before "+element)
			}
		case xml.CharData:
			if err := p.space(t, off, "text outside "+element); err != nil {
				return 0, err
			}
		case xml.StartElement:
			p.tree = &Tree{Section: attr(t, "N")}
			name, typ := "DIV8", "SECTION"
			if p.appendix() {
				name, typ = "DIV9", "APPENDIX"
				p.tree.Interprets = p.on.Section
			}
			if t.Name.Local != name || attr(t, "TYPE") != typ {
				return 0, p.fail(off, Malformed, "", fmt.Sprintf("the root element is not <%s TYPE=%q>", name, typ))
			}
			if p.tree.Section == "" {
				return 0, p.fail(off, Malformed, "", element+" has no N attribute")
			}
			return off, nil
		default:
			return 0, p.fail(off, Malformed, "", "unexpected "+what(tok)+" before "+element)
		}
	}
}

// end checks that nothing but text follows the root element: no comment
// or processing instruction. WellFormed has checked the text is XML
// whitespace, as written, and that no element follows, so next() fails here
// only at the end: what else it refuses (CDATA, an element, a reference to a
// surrogate) WellFormed has refused past the root. The error is returned
// all the same, never dropped.
func (p *parser) end() error {
	for {
		tok, off, err := p.next()
		if err == io.EOF {
			return nil
		} else if err != nil { // not reached; see above
			return err
		}
		if _, ok := tok.(xml.CharData); !ok {
			return p.fail(off, Malformed, "", "content after "+p.element())
		}
	}
}

// attr is the value of an attribute with no namespace, or "".
func attr(t xml.StartElement, name string) string {
	for _, a := range t.Attr {
		if a.Name.Space == "" && a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// text reads the character data of an element that holds no elements, and
// its last run as written in the XML (closingLayout reads it).
func (p *parser) text(name string) (text, written string, err error) {
	var b strings.Builder
	for {
		tok, off, err := p.next()
		if err != nil {
			return "", "", err
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
			written = string(p.data[off:p.dec.InputOffset()])
		case xml.EndElement:
			return b.String(), written, nil
		default:
			return "", "", p.fail(off, Malformed, "", fmt.Sprintf("unexpected %s in <%s>", what(tok), name))
		}
	}
}

// para is one <P>'s character data, with each byte's italic flag and the
// byte offset in the XML it was decoded from.
type para struct {
	text   string
	italic []bool
	raw    []int
	opens  []open // its <I> start tags, in order
	start  int    // the offset of its <P> start tag
}

// open is an <I> start tag: the index in the paragraph's text where its
// element begins, and the tag's XML offset.
type open struct{ at, offset int }

// offset is the XML byte offset of the paragraph's text at index i, or of
// its start tag past the text's end: for an empty <P>, one that holds only
// an italic comment number, and in the definitions form an empty first
// <P> (I1), a definition's <I> that holds the whole <P> (D2) and a term
// with nothing after its one space (D7; termLead).
func (pa *para) offset(i int) int {
	if i < len(pa.raw) {
		return pa.raw[i]
	}
	return pa.start
}

// readPara reads the content of the <P> whose start tag is at offset start:
// character data and <I> elements, not nested.
func (p *parser) readPara(start int) (*para, error) {
	var b strings.Builder
	pa := &para{start: start}
	italic := false
	for {
		tok, off, err := p.next()
		if err != nil {
			return nil, err
		}
		in := "<P>"
		if italic {
			in = "<I>"
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
			for _, o := range rawOffsets(p.data[off:p.dec.InputOffset()], len(t)) {
				pa.raw = append(pa.raw, off+o)
				pa.italic = append(pa.italic, italic)
			}
		case xml.StartElement:
			if t.Name.Local != "I" || italic {
				return nil, p.fail(off, Malformed, "", "unexpected "+what(tok)+" in "+in)
			}
			italic = true
			pa.opens = append(pa.opens, open{b.Len(), off})
		case xml.EndElement: // </I>, or </P>: the decoder has checked it matches
			if !italic {
				pa.text = b.String()
				return pa, nil
			}
			if o := pa.opens[len(pa.opens)-1]; o.at == b.Len() {
				return nil, p.fail(o.offset, Malformed, "", "unexpected empty <I> in <P>")
			}
			italic = false
		default:
			return nil, p.fail(off, Malformed, "", "unexpected "+what(tok)+" in "+in)
		}
	}
}

// rawOffsets maps each of the n decoded bytes of a character-data token to
// its offset in raw, the token's bytes in the XML: an entity's decoded bytes
// all map to its "&", and a decoded "\n" from "\r\n" to the "\r".
func rawOffsets(raw []byte, n int) []int {
	out := make([]int, 0, n)
	for j := 0; j < len(raw) && len(out) < n; {
		switch {
		case raw[j] == '&' && bytes.IndexByte(raw[j:], ';') > 0:
			semi := j + bytes.IndexByte(raw[j:], ';')
			for range entityLen(string(raw[j+1 : semi])) {
				out = append(out, j)
			}
			j = semi + 1
		case raw[j] == '\r' && j+1 < len(raw) && raw[j+1] == '\n':
			out = append(out, j)
			j += 2
		default:
			out = append(out, j)
			j++
		}
	}
	for len(out) < n { // not reached for well-formed XML without CDATA; keeps the map total
		out = append(out, len(raw))
	}
	return out
}

// entityLen is the UTF-8 length of what an entity reference decodes to.
func entityLen(name string) int {
	if r, ok := charRef(name); ok {
		return len(string(rune(r)))
	}
	return 1 // amp, lt, gt, quot, apos
}

// charRef is the code point of a character reference's name, "#64" or
// "#x40", without its "&" and ";". ok is false for any other name.
func charRef(name string) (int64, bool) {
	var r int64
	var err error
	switch {
	case strings.HasPrefix(name, "#x"):
		r, err = strconv.ParseInt(name[2:], 16, 32)
	case strings.HasPrefix(name, "#"):
		r, err = strconv.ParseInt(name[1:], 10, 32)
	default:
		return 0, false
	}
	return r, err == nil
}
