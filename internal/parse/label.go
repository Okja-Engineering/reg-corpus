package parse

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// lead is one label of a paragraph's lead, with its heading and own text;
// or a whole <P> placed at the top level as itself (top): in a slice of
// Supplement I, a comment heading naming one paragraph of the section the
// comments interpret; in a definitions section, a definition or the
// introductory paragraph.
type lead struct {
	label   label
	para    int  // the <P> it is in, from 1, among a section's or a slice's
	chained bool // it follows another label of the same lead
	heading string
	text    string   // own text: from its label up to the next lead label or the end of the <P>; a top-level <P>'s, the whole <P>
	top     bool     // a comment heading, a definition or the introductory paragraph, of kind kind
	kind    Kind     // Heading, Definition or Intro, when top
	path    []string // the paragraph a comment heading names, e.g. ["b", "2", "i"]; a definition's slug, e.g. ["day"]
}

// label is a label as the text shows it, with its readings: "(" token ")",
// or in a slice of Supplement I a comment's "1.", a sub-item's "i." or a
// comment heading's "41(b)(2)(i)".
type label struct {
	text       string    // e.g. "(C)", markup dropped
	start, end int       // its bytes in the paragraph's text
	offset     int       // the XML byte offset of its first character
	readings   []reading // one; for (i), (v) and (x) two, the letter then the roman; for a comment heading's, none
}

// reading is a label read as one kind at one value: (C) is (Capital, 3).
type reading struct {
	kind  Kind
	value int
}

// leads finds the labels of a paragraph's lead (ADR 0012): the label at its
// start, then whatever follow decides comes after each label and heading.
// In a slice of Supplement I a paragraph is a comment heading, told by its
// text (headingLead), or a lead whose labels are a comment's "1." and a
// sub-item's "i." (commentAt; the chief of staff's F9). In a definitions
// section (plan step 9, ADR 0017) the first paragraph is the introductory
// paragraph, whatever its shape (introLead; the owner's Q1). Any other is
// read for a label first, as in every section: one that starts with a
// label is a lead, and one that starts with "(", italic or not, is one or
// fails as Unplaceable (the chief of staff's M-A, and the ruling on PR
// #16's code review, round 1). An unlabeled paragraph that opens with an
// <I> is a definition (termLead). Any other paragraph fails as Unlabeled.
func (p *parser) leads(pa *para, n int) ([]lead, error) {
	if p.appendix() {
		if ld, ok, err := p.headingLead(pa, n); ok || err != nil {
			return []lead{ld}, err
		}
	}
	if p.definitions() && n == 1 {
		ld, err := p.introLead(pa, n)
		return []lead{ld}, err
	}
	l, ok, err := p.tokenAt(pa, 0)
	switch {
	case err != nil:
		return nil, err
	case !ok && p.appendix():
		return nil, p.fail(pa.offset(0), Unlabeled, "", "the paragraph does not start with a comment heading, a comment number (\"1.\") or a sub-item number (\"i.\")")
	case !ok && strings.HasPrefix(pa.text, "("):
		return nil, p.broken(pa, 0)
	case !ok && p.definitions() && len(pa.opens) > 0 && pa.opens[0].at == 0:
		ld, err := p.termLead(pa, n)
		return []lead{ld}, err
	case !ok && p.definitions():
		return nil, p.fail(pa.offset(0), Unlabeled, "", "the paragraph does not start with a label or a term in one <I>; only the first paragraph is introductory")
	case !ok:
		return nil, p.fail(pa.offset(0), Unlabeled, "", "the paragraph does not start with a label")
	}
	var out []lead
	for {
		ld := lead{label: l, para: n, chained: len(out) > 0}
		f, err := p.follow(pa, l.end, l, afterLabel)
		if err != nil {
			return nil, err
		}
		if f.heading {
			ld.heading = pa.text[f.start:f.end]
			if f, err = p.follow(pa, f.end, l, afterHeading); err != nil {
				return nil, err
			}
		}
		out = append(out, ld)
		if !f.chain {
			break
		}
		l = f.label
	}
	for i := range out {
		end := len(pa.text)
		if i+1 < len(out) {
			end = out[i+1].label.start
		}
		out[i].text = pa.text[out[i].label.start:end]
	}
	return out, nil
}

// next is what follow finds after a lead label or a heading: a chained
// label, a heading (its bytes in the paragraph's text), or neither, and
// the lead ends.
type next struct {
	chain, heading bool
	label          label
	start, end     int
}

// after names what a run follows: a lead label, a heading, or a dash
// inside a heading.
type after int

const (
	afterLabel after = iota
	afterHeading
	afterDash
)

// follow decides what comes at pos, right after the lead label label, or
// after its heading. It is the one place where the lead goes on, ends,
// or almost goes on and fails. A run is the text up to the first letter or
// digit, italic or not; in a section, paren decides every "(" in every
// run. The cases:
//  1. A chained label: right after the label, or past exactly one "—" or
//     one space after its heading. A bad label shape there fails.
//  2. Any other "(" in the run from pos fails (paren). After a label, that
//     run also holds the start of any heading.
//  3. After a label, the <I> element in the run or right after it is the
//     heading. It fails past anything but one space outside the <I>, with a
//     space first inside it, or with a second <I> right after it. A "(" in
//     the run after each dash inside it fails (paren).
//  4. Otherwise the lead ends, and running text starts at the run's end:
//     "(a) 2(1)" holds the running text "2(1)".
//
// Where cases 2 and 3 find more than one failure, follow reports the one
// that comes first in the XML (an italic comment number's, below, are
// italicHeading's, in its own order).
//
// In a slice of Supplement I the labels are a comment's "1." and a
// sub-item's "i." (commentAt), which start with a letter or a digit, so no
// run holds one, and paren is not called: neither case 2 nor case 3's
// check after a dash arises, and a "(" there is text. Such a label is
// followed by a space or ends its <P>, so case 1's "right after the label"
// is past one space: "4. i." chains a sub-item to its comment, as "1.
// <I>Heading.</I> i." does after a heading (decision 12, read as written;
// PR #13's round 1, §3). A comment number may be inside
// its heading's <I>, as in "<I>2. Servicer discretion.</I>" (the chief of
// staff's F9): then its heading is the rest of that one <I> element, past
// one space (italicHeading). But follow looks for case 1's label first, so
// an italic comment number may have a sub-item after it and no heading, as
// in "<I>1.</I> i. Text." and "<I>1. </I>i. Text." (the chief of staff's
// reading of round 1, §3, in round 6); with neither, "<I>1.</I> Text."
// fails.
func (p *parser) follow(pa *para, pos int, label label, w after) (next, error) {
	s, prev := pa.text, label.text
	run := pos + len(nonWord(s[pos:]))
	seps := []string{""}
	switch {
	case w == afterHeading:
		seps = []string{"—", " "}
	case p.appendix(): // a space follows a comment's or sub-item's label, or it ends its <P> (commentAt)
		seps = []string{" "}
	}
	for _, sep := range seps {
		if l, ok, err := p.tokenAt(pa, pos+len(sep)); ok && strings.HasPrefix(s[pos:], sep) {
			return next{chain: true, label: l}, err
		}
	}
	if w == afterLabel && pa.italic[label.start] { // an italic comment number
		return p.italicHeading(pa, label, pos)
	}
	var err error
	if !p.appendix() {
		err = p.paren(pa, pos, run, w, prev)
	}
	if w == afterHeading {
		return next{}, err
	}

	h := -1
	for i := pos; i <= run && i < len(s); i++ {
		if pa.italic[i] {
			h = i
			break
		}
	}
	if h < 0 {
		return next{}, err
	}
	end := h + 1
	for end < len(s) && pa.italic[end] {
		end++
	}
	errs := []error{err}
	r, _ := utf8.DecodeRuneInString(s[h:])
	switch {
	case unicode.IsSpace(r):
		errs = append(errs, p.fail(pa.offset(h), Malformed, "", "a heading follows its label past one space outside the <I>, not a space inside it"))
	case s[pos:h] != " ":
		errs = append(errs, p.fail(pa.offset(h), Malformed, "", "a heading follows its label past one space; here "+describe(s[pos:h])+" separates them"))
	}
	errs = append(errs, p.oneElement(pa, h, end))
	for i, r := range s[h:end] {
		if c := h + i + utf8.RuneLen(r); isDash(r) && !p.appendix() {
			if err := p.paren(pa, c, c+len(nonWord(s[c:end])), afterDash, prev); err != nil {
				errs = append(errs, err)
				break
			}
		}
	}
	if err := earliest(errs); err != nil {
		return next{}, err
	}
	return next{heading: true, start: h, end: end}, nil
}

// italicHeading reads the heading of an italic comment number, label,
// whose <I> opens the paragraph (commentAt), when no label follows it
// (follow): exactly one space, italic, at pos, then the heading, italic
// and not starting with a space, the rest of that <I> element. Without
// that space and the heading's italic first character, it fails as
// Malformed at pos; else a second <I> in the italic text, whether it holds
// the heading or comes right after it, fails at its start tag
// (oneElement).
func (p *parser) italicHeading(pa *para, label label, pos int) (next, error) {
	s, h := pa.text, pos+1
	if pos >= len(s) || s[pos] != ' ' || !pa.italic[pos] || h >= len(s) || !pa.italic[h] || s[h] == ' ' {
		return next{}, p.fail(pa.offset(min(pos, len(s))), Malformed, "", "an italic comment number "+label.text+" is followed by one space and its heading, in the same <I>")
	}
	end := h
	for end < len(s) && pa.italic[end] {
		end++
	}
	if err := p.oneElement(pa, label.start, end); err != nil {
		return next{}, err
	}
	return next{heading: true, start: h, end: end}, nil
}

// tokenAt reads a lead's label at index i of a paragraph's text: a
// regulation's "(x)" (labelAt), or in a slice of Supplement I a comment's
// "1." or a sub-item's "i." (commentAt).
func (p *parser) tokenAt(pa *para, i int) (label, bool, error) {
	if p.appendix() {
		return p.commentAt(pa, i)
	}
	return p.labelAt(pa, i)
}

// commentAt reads a comment's or a sub-item's label at index i of a
// paragraph's text (the chief of staff's F6 and F9): ASCII digits or
// lowercase letters, then ".", then a space or the paragraph's end. Digits
// are a comment's number; a lowercase roman numeral written the standard
// way is a sub-item's. ok reports that shape with one of the two; anything
// else with the shape ("ab.", "a1.", or digits too large for an int) is no
// label. A label is one run of text, all italic or none of it, in one <I>
// element; an italic label is a comment number, only at the paragraph's
// start, opening its <I> (follow reads the sub-item or italicHeading the
// heading after it); and a comment number has no leading zero. A label
// that breaks one of these fails as Unplaceable.
func (p *parser) commentAt(pa *para, i int) (l label, ok bool, err error) {
	s := pa.text
	j := i
	for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] >= 'a' && s[j] <= 'z') {
		j++
	}
	if j == i || j >= len(s) || s[j] != '.' || j+1 < len(s) && s[j+1] != ' ' {
		return label{}, false, nil
	}
	tok := s[i:j]
	n, numErr := strconv.Atoi(tok)
	r, isRoman := roman(tok)
	if numErr != nil && !isRoman {
		return label{}, false, nil
	}
	l = label{text: s[i : j+1], start: i, end: j + 1, offset: pa.offset(i)}
	italic := pa.italic[i]
	var why string
	switch {
	case slices.Contains(pa.italic[i:j+1], !italic):
		why = "part of the label is italic"
	case pa.opened(i, j+1) != nil:
		why = "the label is in more than one <I> element"
	case italic && (i != 0 || len(pa.opens) == 0 || pa.opens[0].at != 0):
		why = "an italic comment number is read only at the start of a paragraph, opening its <I>"
	case italic && isRoman:
		why = "a sub-item number is not italic"
	case numErr == nil && tok[0] == '0':
		why = "a comment number with a leading zero"
	case numErr == nil:
		l.readings = []reading{{Comment, n}}
	default:
		l.readings = []reading{{SubItem, r}}
	}
	if why != "" {
		return l, true, p.fail(l.offset, Unplaceable, l.text, why)
	}
	return l, true, nil
}

// headingLead reads a paragraph of a slice of Supplement I that is a
// comment heading, told by its text (CommentHeading: it starts "41(" or
// "Paragraph 41(", 41 being the number in its part of the section the
// comments interpret). ok reports that. A heading
// is one <I> element holding the whole <P>, else it fails as Malformed.
// Its label is that number and one or more labels "(x)" (ASCII letters or
// digits), which name the paragraph it resolves to (place); a title may
// follow, past a space or none ("41(b)(2)Review of…"). Any "(" after its
// label, in a second label, a range or second paragraph written with one,
// or a parenthesis, fails as Unplaceable there, as does a "(" in the label
// that starts no label. Nothing else after the label is parsed: it is the
// title, so a range or second paragraph written with no "(" is part of it
// ("41(g)(1)–3" names g-1; PR #13's round 6, A-A3).
func (p *parser) headingLead(pa *para, n int) (lead, bool, error) {
	_, num, _ := strings.Cut(p.on.Section, ".")
	s := pa.text
	start, ok := CommentHeading(s, p.on.Section)
	if !ok {
		return lead{}, false, nil
	}
	if i := slices.Index(pa.italic, false); i >= 0 {
		return lead{}, true, p.fail(pa.offset(i), Malformed, "", "a comment heading is one <I> element holding the whole paragraph")
	}
	if len(pa.opens) > 1 {
		return lead{}, true, p.fail(pa.opens[1].offset, Malformed, "", "a comment heading is one <I> element holding the whole paragraph")
	}
	var path []string
	pos := start + len(num)
	for pos < len(s) && s[pos] == '(' {
		j := pos + 1
		for j < len(s) && isAlnum(s[j]) {
			j++
		}
		if j == pos+1 || j >= len(s) || s[j] != ')' {
			return lead{}, true, p.broken(pa, pos)
		}
		path = append(path, s[pos+1:j])
		pos = j + 1
	}
	l := label{text: s[start:pos], start: start, end: pos, offset: pa.offset(start)}
	if q := strings.IndexByte(s[pos:], '('); q >= 0 {
		return lead{}, true, p.fail(pa.offset(pos+q), Unplaceable, l.text, "a comment heading names one paragraph: a second label, a range or a parenthesis after its label is not read")
	}
	return lead{label: l, para: n, text: s, top: true, kind: Heading, path: path}, true, nil
}

// The wordings that follow a definition's term, past one space (the
// owner's F4).
var wordings = []string{"means ", "has the meaning "}

// introDetail is the detail of a first paragraph of a definitions section
// that isn't its introductory paragraph.
const introDetail = `the first paragraph of a definitions section is its introductory paragraph: no <I>, starting "For purposes of " and ending ":"`

// introLead reads the first paragraph of a definitions section, which must
// be its introductory paragraph, whatever its shape (the owner's F4 and
// Q1), checked in this order, the first failure winning: it starts "For
// purposes of " (else Unlabeled at its first character, or its <P> tag if
// it is empty), it holds no <I> (else Malformed at the first <I>'s start
// tag), and its last character is ":" (else Unlabeled at that character's
// first byte, a character reference at its "&"). It is a top-level node of
// kind Intro, with an empty path, no heading and its whole <P> as own text:
// no anchor (the owner's F3).
func (p *parser) introLead(pa *para, n int) (lead, error) {
	s := pa.text
	if !strings.HasPrefix(s, "For purposes of ") {
		return lead{}, p.fail(pa.offset(0), Unlabeled, "", introDetail)
	}
	if len(pa.opens) > 0 {
		return lead{}, p.fail(pa.opens[0].offset, Malformed, "", "an introductory paragraph has no <I>")
	}
	if r, size := utf8.DecodeLastRuneInString(s); r != ':' {
		return lead{}, p.fail(pa.offset(len(s)-size), Unlabeled, "", introDetail)
	}
	return lead{para: n, text: s, top: true, kind: Intro, path: []string{}}, nil
}

// termLead reads a paragraph of a definitions section, not its first, that
// opens with an <I> and with no label or "(" (leads): a definition (the
// owner's F1 and F4). Its term is the italic run the <I> opens,
// text[:end]; the checks run in this order, the first failure winning, D3
// and D4 together, byte by byte:
//
//	D1 the term is one <I>: no other starts inside it or right after it
//	   (Malformed, at that <I>'s start tag);
//	D2 text follows the term outside its <I> (Unrecognized, at the <P> tag);
//	D3 the term holds only ASCII letters and spaces (Unrecognized, at the
//	   first other byte);
//	D4 no space in it is its first byte, follows another or is its last
//	   (Unrecognized, at that space);
//	D5 no word of it is "or" or "interp", in any case (Unrecognized, at
//	   that word's first byte);
//	D6 exactly one space, U+0020, follows the term (Unrecognized, at the
//	   byte after the term if it isn't one, else at the second space);
//	D7 "means " or "has the meaning " follows that space (Unrecognized,
//	   at the byte after the space, or at the <P> tag if none follows it);
//	D8 none of that wording is italic (Malformed, at the start tag of the
//	   <I> that opens inside it);
//	D9 no earlier definition has its slug (Repeated, at its first
//	   character).
//
// Its slug is the term in lowercase, a hyphen for each space. It is a
// top-level node of kind Definition, with the path [slug], the term as
// written as its heading, and its whole <P> as own text. No label is read
// in it: the term and wording end its lead (decision 12), and a later <I>
// is running text.
func (p *parser) termLead(pa *para, n int) (lead, error) {
	s := pa.text
	end := 0
	for end < len(s) && pa.italic[end] {
		end++
	}
	if o := pa.opened(0, end+1); o != nil {
		return lead{}, p.fail(o.offset, Malformed, "", "a term is one <I> element")
	}
	wording := `a term is followed by one space and "means " or "has the meaning "`
	if end == len(s) {
		return lead{}, p.fail(pa.offset(end), Unrecognized, "", wording)
	}
	term := s[:end]
	for i := range len(term) {
		c := term[i]
		letter := c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
		if !letter && (c != ' ' || i == 0 || term[i-1] == ' ' || i == end-1) {
			return lead{}, p.fail(pa.offset(i), Unrecognized, "", "a term holds only ASCII letters and single spaces")
		}
	}
	slug := strings.ReplaceAll(strings.ToLower(term), " ", "-")
	at := 0
	for _, w := range strings.Split(slug, "-") {
		switch w {
		case "or":
			return lead{}, p.fail(pa.offset(at), Unrecognized, "", `a term holding the word "or" may be two terms`)
		case Interp:
			return lead{}, p.fail(pa.offset(at), Unrecognized, "", `a term holding the word "interp" would read as a comment's ID`)
		}
		at += len(w) + 1
	}
	switch {
	case s[end] != ' ':
		return lead{}, p.fail(pa.offset(end), Unrecognized, "", "one space, outside its <I>, follows a term")
	case end+1 < len(s) && s[end+1] == ' ':
		return lead{}, p.fail(pa.offset(end+1), Unrecognized, "", "one space, outside its <I>, follows a term")
	}
	i := slices.IndexFunc(wordings, func(w string) bool { return strings.HasPrefix(s[end+1:], w) })
	if i < 0 {
		return lead{}, p.fail(pa.offset(end+1), Unrecognized, "", wording)
	}
	if o := pa.opened(end, end+1+len(wordings[i])); o != nil {
		return lead{}, p.fail(o.offset, Malformed, "", "the words after a term are not in <I>")
	}
	if k, ok := p.terms[slug]; ok {
		return lead{}, p.fail(pa.offset(0), Repeated, "", fmt.Sprintf("its slug, %q, is the term's in paragraph %d", slug, k))
	}
	p.terms[slug] = n
	return lead{para: n, heading: term, text: s, top: true, kind: Definition, path: []string{slug}}, nil
}

// oneElement fails at the first <I> start tag inside the italic text from
// h to end other than the one at h, which is the heading's own, or an
// italic comment number's (italicHeading): a second <I> right after the
// heading, or one that holds an italic comment number's heading. No <I> is
// empty (readPara), so none starts between a label and a heading outside
// its <I>, and none at end.
func (p *parser) oneElement(pa *para, h, end int) error {
	if o := pa.opened(h, end); o != nil {
		return p.fail(o.offset, Malformed, "", "a heading is one <I> element; here a second <I> follows it")
	}
	return nil
}

// opened is the first <I> start tag strictly inside the paragraph's text
// from a to b, or nil. In italic text it is where a second <I> starts right
// after another ends, which the italic flags, the same on both sides, don't
// show.
func (pa *para) opened(a, b int) *open {
	for k, o := range pa.opens {
		if a < o.at && o.at < b {
			return &pa.opens[k]
		}
	}
	return nil
}

// earliest is the failure among errs that comes first in the XML; of two at
// one place, the first in errs. It is nil if there is none.
func earliest(errs []error) error {
	var first *Error
	for _, err := range errs {
		e, ok := err.(*Error)
		if ok && (first == nil || e.Line < first.Line || e.Line == first.Line && e.Column < first.Column) {
			first = e
		}
	}
	if first == nil {
		return nil
	}
	return first
}

// paren is the one rule for a "(" in a section's run, the text s[a:b] after
// a lead label, a heading or a dash inside a heading, up to the first
// letter or digit (ADR 0012); follow doesn't call it for a slice of
// Supplement I. The first "(" in it fails as Unplaceable: as a "(" that
// starts no label, or as a label past the wrong separator, in the italic
// text where a heading goes, or after the dash.
func (p *parser) paren(pa *para, a, b int, w after, prev string) error {
	q := strings.IndexByte(pa.text[a:b], '(')
	if q < 0 {
		return nil
	}
	i := a + q
	l, ok, _ := p.labelAt(pa, i)
	var why string
	switch {
	case !ok:
		return p.broken(pa, i)
	case w == afterDash:
		why = "it follows a dash inside the heading of " + prev
	case w == afterLabel && pa.italic[i]:
		why = "it is in the italic text after " + prev + ", before any letter or digit, where a heading goes"
	case w == afterLabel:
		why = "a label follows another only with nothing between them, or past its heading; here " + describe(pa.text[a:i]) + " separates them"
	default:
		why = `a label follows a heading only past one "—" or one space; here ` + describe(pa.text[a:i]) + " separates them"
	}
	return p.fail(l.offset, Unplaceable, l.text, why)
}

// isDash reports a dash, inside a heading (follow) or after the section a
// heading element of Supplement I names (commentsOn): any Unicode dash
// punctuation (Pd) or the minus sign U+2212.
func isDash(r rune) bool {
	return unicode.Is(unicode.Pd, r) || r == '\u2212'
}

// broken fails at a "(" where a label goes that starts no label.
func (p *parser) broken(pa *para, i int) error {
	return p.fail(pa.offset(i), Unplaceable, "", `a "(" here starts no label`)
}

// nonWord is the run at the start of s of anything but letters and digits.
func nonWord(s string) string {
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return s[:i]
		}
	}
	return s
}

func describe(sep string) string {
	if sep == "" {
		return "nothing"
	}
	return strconv.Quote(sep)
}

// labelAt reads a label at index i of a paragraph's text: "(", ASCII
// letters or digits, ")". ok reports that shape. err is set for a shape
// with no reading: italic parentheses, a token that is not one run of text
// (partly italic, or in more than one <I> element), an italic token that
// is not a number, or a token that is no label. A token is one run when its
// italic flags agree and no <I> starts inside it: <I> elements don't nest
// and none is empty, so each element boundary inside a token changes the
// flag or starts an <I>.
func (p *parser) labelAt(pa *para, i int) (l label, ok bool, err error) {
	s := pa.text
	if i >= len(s) || s[i] != '(' {
		return label{}, false, nil
	}
	j := i + 1
	for j < len(s) && isAlnum(s[j]) {
		j++
	}
	if j == i+1 || j >= len(s) || s[j] != ')' {
		return label{}, false, nil
	}
	l = label{text: s[i : j+1], start: i, end: j + 1, offset: pa.offset(i)}
	italic := pa.italic[i+1]
	var why string
	switch {
	case pa.italic[i] || pa.italic[j]:
		why = "its parentheses are italic"
	case slices.Contains(pa.italic[i+1:j], !italic):
		why = "part of the label is italic"
	case pa.opened(i+1, j) != nil:
		why = "the label is in more than one <I> element"
	default:
		l.readings, why = readings(s[i+1:j], italic)
	}
	if why != "" {
		return l, true, p.fail(l.offset, Unplaceable, l.text, why)
	}
	return l, true, nil
}

func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// readings gives a label token's readings, or why it has none. Only (i),
// (v) and (x) read both as a letter and as a roman numeral (R1a); (c), (d),
// (l) and (m) are letters.
func readings(tok string, italic bool) ([]reading, string) {
	if n, err := strconv.Atoi(tok); err == nil && tok[0] != '0' {
		if italic {
			return []reading{{Italic, n}}, ""
		}
		return []reading{{Number, n}}, ""
	}
	if italic {
		return nil, "an italic label that is not a number"
	}
	if len(tok) == 1 && tok[0] >= 'A' && tok[0] <= 'Z' {
		return []reading{{Capital, int(tok[0]-'A') + 1}}, ""
	}
	if len(tok) == 1 && tok[0] >= 'a' && tok[0] <= 'z' {
		rs := []reading{{Letter, int(tok[0]-'a') + 1}}
		if tok == "i" || tok == "v" || tok == "x" {
			r, _ := roman(tok)
			rs = append(rs, reading{Roman, r})
		}
		return rs, ""
	}
	if r, ok := roman(tok); ok {
		return []reading{{Roman, r}}, ""
	}
	return nil, "not a letter, number, roman numeral or capital letter"
}

var romanDigits = []struct {
	value int
	text  string
}{{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"},
	{50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"}}

func toRoman(n int) string {
	var b strings.Builder
	for _, d := range romanDigits {
		for ; n >= d.value; n -= d.value {
			b.WriteString(d.text)
		}
	}
	return b.String()
}

// roman reads a lowercase roman numeral written the standard way.
func roman(tok string) (int, bool) {
	n, rest := 0, tok
	for _, d := range romanDigits {
		for strings.HasPrefix(rest, d.text) {
			n, rest = n+d.value, rest[len(d.text):]
		}
	}
	return n, n > 0 && rest == "" && toRoman(n) == tok
}

// labelText writes a value as a label of a kind, e.g. (Capital, 2) is "(B)",
// (Comment, 2) is "2." and (SubItem, 3) is "iii.".
func labelText(k Kind, v int) string {
	switch k {
	case Letter:
		return "(" + string(rune('a'+v-1)) + ")"
	case Roman:
		return "(" + toRoman(v) + ")"
	case Capital:
		return "(" + string(rune('A'+v-1)) + ")"
	case Comment:
		return strconv.Itoa(v) + "."
	case SubItem:
		return toRoman(v) + "."
	default:
		return "(" + strconv.Itoa(v) + ")"
	}
}

// value is a label's value as its path holds it: "b", "2", "iii", "B".
func value(k Kind, v int) string {
	return strings.TrimSuffix(strings.Trim(labelText(k, v), "()"), ".")
}

// The numbering schemes, each a list of kinds by depth: a section's
// labels, the comments under one comment heading of Supplement I
// (comments "1.", then sub-items "i."; spec R1a, the chief of staff's F6),
// and the labels under one definition of a definitions section, the
// regulation's levels below the letter (the chief of staff's C4, ADR 0017).
var (
	regulation = []Kind{Letter, Number, Roman, Capital, Italic}
	commentary = []Kind{Comment, SubItem}
	definition = []Kind{Number, Roman, Capital, Italic}
)

// levels is the open levels of one numbering scheme: at[d] is the value of
// the last label at depth d, whose kind is scheme[d]. A label of the kind
// at depth d is a child of the open level d-1 and a sibling of the open
// level d, which closes the levels below it. The open levels are the
// tree's last node at each depth, below under: nothing for a section, the
// comment heading the comments are under for Supplement I ("41(b)(2)(i)"),
// and the definition's term, quoted, in a definitions section
// ("\"Successor in interest\"").
type levels struct {
	scheme []Kind
	at     []int
	under  string
}

// depth is k's depth in v's scheme, -1 if it has none there.
func (v levels) depth(k Kind) int { return slices.Index(v.scheme, k) }

// path writes the open levels as they are cited: "(b)(2)(i)" for a
// section, "41(b)(2)(ii)-2.iii" for comments, as Supplement I cites a
// sub-item ("comment 41(b)(1)-4.iii"), and "\"Successor in interest\"(1)"
// under a definition.
func (v levels) path() string {
	var b strings.Builder
	b.WriteString(v.under)
	for d, val := range v.at {
		switch v.scheme[d] {
		case Comment:
			b.WriteString("-" + strconv.Itoa(val))
		case SubItem:
			b.WriteString("." + toRoman(val))
		default:
			b.WriteString(labelText(v.scheme[d], val))
		}
	}
	return b.String()
}

// fit says why a reading can't be placed on the open levels, or returns ""
// if it can. A chained label, one after another in a lead, opens the level
// below the label before it, which is the last open level.
func (v levels) fit(r reading, chained bool) (Reason, string) {
	k := v.depth(r.kind)
	switch {
	case k < 0:
		return Unplaceable, fmt.Sprintf("%s labels are not read here", r.kind)
	case k > len(v.at):
		open := "no level is open"
		if len(v.at) > 0 {
			open = "the open levels are " + v.path()
		}
		return Unplaceable, fmt.Sprintf("%s labels sit under %s labels; %s", r.kind, v.scheme[k-1], open)
	case chained && k < len(v.at):
		return Unplaceable, "in a paragraph's lead it follows " + v.path() + ", so it opens the level below it"
	case k == len(v.at):
		if r.value == 1 {
			return "", ""
		}
		under := "at the top level"
		if k > 0 || v.under != "" {
			under = "under " + v.path()
		}
		return Skipped, fmt.Sprintf("the first %s label %s is %s", r.kind, under, labelText(r.kind, 1))
	}
	last, at := v.at[k], levels{v.scheme, v.at[:k+1], v.under}.path()
	switch {
	case r.value == last+1:
		return "", ""
	case r.value == last:
		return Repeated, "it repeats " + at
	case r.value < last:
		return OutOfOrder, "it comes after " + at
	}
	return Skipped, fmt.Sprintf("after %s the next %s label is %s", at, r.kind, labelText(r.kind, last+1))
}

func (v levels) fits(l lead, r reading) bool {
	reason, _ := v.fit(r, l.chained)
	return reason == ""
}

// with is the open levels after a reading that fits is placed.
func (v levels) with(r reading) levels {
	return levels{v.scheme, append(slices.Clone(v.at[:v.depth(r.kind)]), r.value), v.under}
}

// place puts each lead's label in the tree, in document order. A top-level
// <P> is placed as itself (placeTop). In a slice of Supplement I a comment
// heading, and in a definitions section a definition, opens new levels of
// its scheme under it, and a label before the first has none to go under:
// it fails as Unplaceable (the spec gives a comment there no ID, the chief
// of staff's F7; a label there is under no term, ADR 0017). A node's path
// is the prefix of the node it is under, then the open levels' values.
func (p *parser) place(leads []lead) error {
	for i, ld := range leads {
		if ld.top {
			if err := p.placeTop(ld); err != nil {
				return err
			}
			continue
		}
		switch {
		case p.appendix() && p.current == nil:
			return p.fail(ld.label.offset, Unplaceable, ld.label.text, "a comment before the first comment heading of the comments on "+p.on.Section+" is on no paragraph")
		case p.definitions() && p.current == nil:
			return p.fail(ld.label.offset, Unplaceable, ld.label.text, "a label before the first definition is under no term")
		}
		r, err := p.choose(leads, i)
		if err != nil {
			return err
		}
		if reason, why := p.open.fit(r, ld.chained); reason != "" {
			return p.fail(ld.label.offset, reason, ld.label.text, why)
		}
		p.open = p.open.with(r)
		n := &Node{Path: slices.Clone(p.prefix), Kind: r.kind, Para: ld.para, Heading: ld.heading, Text: ld.text}
		siblings := &p.tree.Children
		if p.current != nil {
			siblings = &p.current.Children
		}
		for d, val := range p.open.at {
			n.Path = append(n.Path, value(p.open.scheme[d], val))
		}
		for range len(p.open.at) - 1 {
			last := (*siblings)[len(*siblings)-1]
			siblings = &last.Children
		}
		*siblings = append(*siblings, n)
	}
	return nil
}

// placeTop places a top-level <P> as a node of its own kind (ld.kind),
// with its path, heading and whole <P> as own text. The introductory
// paragraph of a definitions section, path [], has nothing under it. A
// definition, path [slug], opens the definition scheme's levels under its
// term. A comment heading (the chief of staff's F7 and F8) must name a
// node of the section the comments interpret, the tree ParseAs was given,
// and come after the last heading in that tree's document order; else it
// fails as Unplaceable (no such node), Repeated (the last heading's) or
// OutOfOrder (one before it). Any node may have no heading: a sibling, a
// subtree or an ancestor of one that has. A heading's path is the node's
// it names, and it opens the commentary scheme's levels, its comments'
// paths being that path and Interp, then their numbers.
func (p *parser) placeTop(ld lead) error {
	switch ld.kind {
	case Definition:
		p.prefix = slices.Clone(ld.path)
		p.open = levels{scheme: definition, under: strconv.Quote(ld.heading)}
	case Heading:
		sec := p.on.Section
		at, ok := p.order[strings.Join(ld.path, "-")]
		switch {
		case !ok:
			return p.fail(ld.label.offset, Unplaceable, ld.label.text, "it names no paragraph of "+sec+"'s stored tree")
		case at == p.last:
			return p.fail(ld.label.offset, Repeated, ld.label.text, "it repeats the heading before it, on the same paragraph of "+sec)
		case at < p.last:
			return p.fail(ld.label.offset, OutOfOrder, ld.label.text, "it names a paragraph of "+sec+" before the one the heading before it names")
		}
		p.last = at
		p.prefix = append(slices.Clone(ld.path), Interp)
		p.open = levels{scheme: commentary, under: ld.label.text}
	}
	n := &Node{Path: ld.path, Kind: ld.kind, Para: ld.para, Heading: ld.heading, Text: ld.text}
	p.tree.Children = append(p.tree.Children, n)
	if ld.kind != Intro {
		p.current = n
	}
	return nil
}

// choose picks the reading of the i-th label. (i), (v) or (x) is a letter
// only when the last letter-level sibling directly precedes it, that is
// when the letter reading fits; otherwise it is roman. When the roman
// reading fits too, the next label in document order decides (ADR 0012):
// the reading after which it fits is taken. If no label follows, or the
// next fits after neither reading, the parse fails. No label fits after
// both. Say the letter reading is the letter L. After it, the next label
// fits only as the letter L+1 or a first number; after the roman reading,
// under (L-1)(n), only as the letter L, the number n+1 (not 1), the next
// roman or a first capital. A next (i), (v) or (x) fits after the letter
// reading only as L+1, which is (j), (w) or (y), none of them (i), (v) or
// (x).
func (p *parser) choose(leads []lead, i int) (reading, error) {
	ld := leads[i]
	if len(ld.label.readings) == 1 {
		return ld.label.readings[0], nil
	}
	letter, roman := ld.label.readings[0], ld.label.readings[1]
	if !p.open.fits(ld, letter) {
		return roman, nil
	}
	if !p.open.fits(ld, roman) {
		return letter, nil
	}
	both := fmt.Sprintf("it could be %s or %s", p.open.with(letter).path(), p.open.with(roman).path())
	if i+1 == len(leads) {
		return reading{}, p.fail(ld.label.offset, Unplaceable, ld.label.text, both+", and no label follows to decide")
	}
	next := leads[i+1]
	var took []reading
	for _, r := range ld.label.readings {
		after := p.open.with(r)
		if slices.ContainsFunc(next.label.readings, func(nr reading) bool { return after.fits(next, nr) }) {
			took = append(took, r)
		}
	}
	if len(took) != 1 {
		return reading{}, p.fail(ld.label.offset, Unplaceable, ld.label.text,
			both+", and the next label, "+next.label.text+", fits after neither")
	}
	return took[0], nil
}
