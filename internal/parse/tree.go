package parse

import "fmt"

// Tree is one parsed CFR section: the section's DIV8, with its HEAD and CITA
// kept as character data (the CITA, for every form, also as Note) and its
// labeled paragraphs, or for 1024.31 its introductory paragraph,
// definitions and their labeled paragraphs (plan step 9, ADR 0017), as
// nodes. Or the slice of Supplement I that holds the official comments on
// one section (plan step 8, ADR 0016): the appendix's DIV9, sliced from
// the heading that opens that section's comments to the next that opens
// the comments on another section of its part or on an appendix, or to the
// appendix's end (EndsComments; PR #13's rounds 1 and 2, §1), its comment
// headings, comments and sub-items as nodes, and no Citation (the
// appendix's one note is outside the slice, so text.md shows none); Note
// holds that note, for fetch --verify to compare (ADR 0018).
type Tree struct {
	Section string `json:"section"` // the root's N attribute, e.g. "1024.41", or "Supplement I to Part 1024"
	// Interprets is, for a slice of Supplement I, the section whose
	// comments it holds, e.g. "1024.41"; empty for a section.
	Interprets string  `json:"interprets,omitempty"`
	Heading    string  `json:"heading"`            // the HEAD's character data, or the slice's opening heading's, its closing layout deleted
	Citation   string  `json:"citation,omitempty"` // the CITA's character data, verbatim
	Children   []*Node `json:"children"`           // top-level nodes (letters, comment headings, or 1024.31's introductory paragraph and definitions), in document order
	// HeadingFrom is, for a slice of Supplement I as ParseAs read it, the
	// heading element Heading is from and its line, counted as a parse
	// error counts one: "<HD2> at line 352". It is not in tree.json, so a tree
	// read back from it has none, nor does a section, whose Heading is its
	// HEAD's (PR #13's round 1, §5).
	HeadingFrom string `json:"-"`
	// Note is the root's citation note (<CITA>) as ParseAs read it, verbatim:
	// a section's, which Citation also holds, or for a slice of Supplement I
	// the whole appendix's one note, which the slice leaves out. nil when the
	// root holds none. It is not in tree.json, so a tree read back from it has
	// none: only trees ParseAs built are compared by it (fetch --verify,
	// ADR 0018).
	Note *string `json:"-"`
}

// AnchorSection is the section t's anchor IDs are under: the section it
// interprets, for a slice of Supplement I, else its own.
func (t *Tree) AnchorSection() string {
	if t.Interprets != "" {
		return t.Interprets
	}
	return t.Section
}

// Interp is the path segment that marks a Supplement I comment: a
// comment's path is its heading's path, Interp and its number (spec
// "Definitions": 1024-41-b-2-i-interp-1).
const Interp = "interp"

// Node is one labeled unit of a section at any depth, or, in a slice of
// Supplement I, a comment heading (Kind Heading), a comment or a sub-item,
// or, in 1024.31, its introductory paragraph (Intro) or a definition
// (Definition; plan step 9, ADR 0017).
type Node struct {
	// Path is the anchor ID's segments after the section: label values
	// from the top level down, e.g. ["b", "2", "i", "B"]; for a comment
	// heading, the path of the paragraph it resolves to, which is not an
	// anchor of the slice (the owner's F5); for a comment, its heading's
	// path, Interp and its number, and for a sub-item that and its roman
	// numeral: ["b", "2", "i", "interp", "1", "i"]; for a definition, its
	// slug, and for a label under it the slug then the label values:
	// ["successor-in-interest", "1"]; for the introductory paragraph,
	// empty, no anchor (the owner's F3).
	Path    []string `json:"path"`
	Kind    Kind     `json:"kind"`              // the level kind of the last label; Heading for a comment heading, Definition or Intro for 1024.31's
	Para    int      `json:"para"`              // the <P> its own text is in, counted from 1 in document order, among the section's or the slice's
	Heading string   `json:"heading,omitempty"` // the italic heading right after the label, if any, or a definition's term as written inside its <I>
	Text    string   `json:"text"`              // own text: label and heading included, children excluded, verbatim; a comment heading's, an introductory paragraph's and a definition's, its whole <P>
	// SHA256 is the sha256 of the normalized own text; empty until
	// internal/anchors fills it (plan step 5), and for a node that is no
	// anchor (Kind.Anchor: a comment heading or the introductory
	// paragraph), which has none of its own (the owner's F5; the chief of
	// staff's C3).
	SHA256   string  `json:"sha256,omitempty"`
	Children []*Node `json:"children,omitempty"`
}

// Kind is a label's level kind. Depth follows from it: a letter is always
// at the top level, a number under a letter, and so on down to the italic
// number. In a slice of Supplement I a comment heading is at the top
// level, a comment ("1.") under it and a sub-item ("i.") under that. In
// 1024.31 the introductory paragraph and each definition are at the top
// level, and a definition's labels under it, from the number down.
type Kind int

// The level kinds, in depth order: the regulation's, then Supplement I's,
// then 1024.31's two top-level kinds.
const (
	Letter     Kind = iota // (a)
	Number                 // (1)
	Roman                  // (i), lowercase roman
	Capital                // (A)
	Italic                 // (1) with the number in <I>
	Heading                // a comment heading, "41(b)(2)(i) Requirements." or "Paragraph 41(c)(3)(i).": not an anchor
	Comment                // 1.
	SubItem                // i., lowercase roman
	Definition             // a definition of 1024.31, "<I>Day</I> means calendar day.": no label; its heading is its term
	Intro                  // 1024.31's introductory paragraph, "For purposes of this subpart:": not an anchor
)

var kindNames = [...]string{"letter", "number", "roman", "capital", "italic", "heading", "comment", "subitem", "definition", "intro"}

// Label is how a label of kind k with value v reads in the text: "(" v ")"
// for the regulation's kinds, v "." for a comment or a sub-item, and ""
// for a comment heading, whose label ("41(b)(2)(i)", in its text and in
// errors) is not one value's, and for a definition and an introductory
// paragraph, which have none.
func (k Kind) Label(v string) string {
	switch k {
	case Comment, SubItem:
		return v + "."
	case Heading, Definition, Intro:
		return ""
	}
	return "(" + v + ")"
}

// Anchor reports whether a node of kind k is an anchor, with an ID and a
// sha256 of its own: every kind but a comment heading (the owner's F5, ADR
// 0016) and an introductory paragraph (no ID, the owner's F3; no sha256,
// the chief of staff's C3; ADR 0017).
func (k Kind) Anchor() bool { return k != Heading && k != Intro }

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("Kind(%d)", int(k))
	}
	return kindNames[k]
}

// MarshalText writes a Kind by its name; an unknown Kind is an error.
func (k Kind) MarshalText() ([]byte, error) {
	if k < 0 || int(k) >= len(kindNames) {
		return nil, fmt.Errorf("parse: unknown kind %d", int(k))
	}
	return []byte(kindNames[k]), nil
}

// UnmarshalText reads a Kind by its name; an unknown name is an error.
func (k *Kind) UnmarshalText(b []byte) error {
	for i, name := range kindNames {
		if string(b) == name {
			*k = Kind(i)
			return nil
		}
	}
	return fmt.Errorf("parse: unknown kind %q", b)
}

// Reason names why a parse failed.
type Reason string

// The reasons a parse fails.
const (
	Skipped     Reason = "skipped"
	Repeated    Reason = "repeated"
	OutOfOrder  Reason = "out of order"
	Unplaceable Reason = "unplaceable"
	Unlabeled   Reason = "unlabeled paragraph"
	Malformed   Reason = "malformed"
	// Unrecognized is a definition of 1024.31 with no recognizable term
	// (R1a): its term's characters or spaces, the word "or" or "interp" in
	// it, or what follows it (the chief of staff's Q3, ADR 0017).
	Unrecognized Reason = "unrecognized term"
)

// Error is a parse failure at a location in the XML. Line and Column are
// 1-based; Column counts bytes. The package doc says what each reason's
// location points at.
type Error struct {
	Line, Column int
	Reason       Reason
	Label        string // the label as its character data reads, e.g. "(C)"; empty if none
	Detail       string
}

func (e *Error) Error() string {
	if e.Label == "" {
		return fmt.Sprintf("parse: line %d, column %d: %s: %s", e.Line, e.Column, e.Reason, e.Detail)
	}
	return fmt.Sprintf("parse: line %d, column %d: %s label %s: %s", e.Line, e.Column, e.Reason, e.Label, e.Detail)
}
