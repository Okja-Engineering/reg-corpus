// 1024.30 and 1024.31, the cite-only sections (R1a; plan step 9, ADR
// 0017). 1024.30 is read as labeled paragraphs, as 1024.41 is. 1024.31 is
// read as definitions, as the source table says (the chief of staff's C1):
// its first paragraph is its introductory paragraph (the owner's Q1), each
// other unlabeled paragraph a definition, its term in one <I> (the owner's
// F1 and F4), and a labeled paragraph under a definition is anchored under
// it (the owner's F2), on the regulation's levels below the letter (the
// chief of staff's C4). The goldens were written by hand from the stored
// raw XML, not from the parser's output; most failures are on a small
// synthetic section.
package parse_test

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/parse"
)

const (
	raw30Path = "../../sources/ecfr/title-12/1024.30/raw/2018-04-19.xml"
	raw31Path = "../../sources/ecfr/title-12/1024.31/raw/2025-07-15.xml"
)

// definitions is how the source table reads 1024.31.
var definitions = parse.As{Form: parse.Definitions}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// nodeGolden is one node as the stored raw XML gives it: its path, kind,
// paragraph and heading, and the start of its own text.
type nodeGolden struct {
	path    string
	kind    parse.Kind
	para    int
	heading string
	text    string
}

// checkNodes compares the tree's nodes, in document order, with want, each
// own text by its start.
func checkNodes(t *testing.T, tree *parse.Tree, want []nodeGolden) {
	t.Helper()
	nodes := walk(tree.Children)
	if len(nodes) != len(want) {
		t.Errorf("%d nodes, want %d", len(nodes), len(want))
	}
	for i := range min(len(nodes), len(want)) {
		n, w := nodes[i], want[i]
		if got := strings.Join(n.Path, "-"); got != w.path || n.Kind != w.kind || n.Para != w.para || n.Heading != w.heading || !strings.HasPrefix(n.Text, w.text) {
			t.Errorf("node %d = %q %s P%d heading %q text %q; want %q %s P%d heading %q text starting %q",
				i+1, got, n.Kind, n.Para, n.Heading, n.Text, w.path, w.kind, w.para, w.heading, w.text)
		}
	}
}

// TestGoldens1024_30: 1024.30 reads as a labeled section: 9 nodes, (c) a
// heading only, with (1) chained after it in the same <P>.
func TestGoldens1024_30(t *testing.T) {
	tree, err := parse.ParseAs(readFile(t, raw30Path), parse.As{})
	if err != nil {
		t.Fatal(err)
	}
	if tree.Section != "1024.30" || tree.Heading != "§ 1024.30 Scope." || tree.Interprets != "" {
		t.Errorf("section %q, heading %q, interprets %q", tree.Section, tree.Heading, tree.Interprets)
	}
	checkNodes(t, tree, []nodeGolden{
		{"a", parse.Letter, 1, "In general.", "(a) In general. Except as provided in paragraphs (b) and (c) of this section,"},
		{"b", parse.Letter, 2, "Exemptions.", "(b) Exemptions. Except as otherwise provided in § 1024.41(j),"},
		{"b-1", parse.Number, 3, "", "(1) A servicer that qualifies as a small servicer"},
		{"b-2", parse.Number, 4, "", "(2) A servicer with respect to any reverse mortgage transaction"},
		{"b-3", parse.Number, 5, "", "(3) A servicer with respect to any mortgage loan for which the servicer is a qualified lender as that term is defined in 12 CFR 617.7000."},
		{"c", parse.Letter, 6, "Scope of certain sections.", "(c) Scope of certain sections. "},
		{"c-1", parse.Number, 6, "", "(1) Section 1024.33(a) only applies to reverse mortgage transactions."},
		{"c-2", parse.Number, 7, "", "(2) The procedures set forth in §§ 1024.39 through 1024.41"},
		{"d", parse.Letter, 8, "Successors in interest.", "(d) Successors in interest. A confirmed successor in interest shall be considered a borrower"},
	})
	n := byPath(t, tree)
	if got := n["(c)"].Text; got != "(c) Scope of certain sections. " {
		t.Errorf("(c)'s own text = %q, want its label and heading alone", got)
	}
}

// golden31 is 1024.31 as its stored raw XML reads: the introductory
// paragraph, then 16 definitions, two of them with numbered paragraphs.
var golden31 = []nodeGolden{
	{"", parse.Intro, 1, "", "For purposes of this subpart:"},
	{"confirmed-successor-in-interest", parse.Definition, 2, "Confirmed successor in interest", "Confirmed successor in interest means a successor in interest once"},
	{"consumer-reporting-agency", parse.Definition, 3, "Consumer reporting agency", "Consumer reporting agency has the meaning set forth in section 603"},
	{"day", parse.Definition, 4, "Day", "Day means calendar day."},
	{"delinquency", parse.Definition, 5, "Delinquency", "Delinquency means a period of time"},
	{"hazard-insurance", parse.Definition, 6, "Hazard insurance", "Hazard insurance means insurance on the property"},
	{"loss-mitigation-application", parse.Definition, 7, "Loss mitigation application", "Loss mitigation application means an oral or written request"},
	{"loss-mitigation-option", parse.Definition, 8, "Loss mitigation option", "Loss mitigation option means an alternative to foreclosure"},
	{"master-servicer", parse.Definition, 9, "Master servicer", "Master servicer means the owner of the right to perform servicing."},
	{"mortgage-loan", parse.Definition, 10, "Mortgage loan", "Mortgage loan means any federally related mortgage loan"},
	{"qualified-written-request", parse.Definition, 11, "Qualified written request", "Qualified written request means a written correspondence"},
	{"qualified-written-request-1", parse.Number, 12, "", "(1) States the reasons the borrower believes the account is in error; or"},
	{"qualified-written-request-2", parse.Number, 13, "", "(2) Provides sufficient detail to the servicer"},
	{"reverse-mortgage-transaction", parse.Definition, 14, "Reverse mortgage transaction", "Reverse mortgage transaction has the meaning set forth in 12 CFR 1026.33(a)."},
	{"service-provider", parse.Definition, 15, "Service provider", "Service provider means any party retained by a servicer"},
	{"subservicer", parse.Definition, 16, "Subservicer", "Subservicer means a servicer that does not own the right"},
	{"successor-in-interest", parse.Definition, 17, "Successor in interest", "Successor in interest means a person to whom an ownership interest"},
	{"successor-in-interest-1", parse.Number, 18, "", "(1) A transfer by devise, descent, or operation of law"},
	{"successor-in-interest-2", parse.Number, 19, "", "(2) A transfer to a relative resulting from the death of a borrower;"},
	{"successor-in-interest-3", parse.Number, 20, "", "(3) A transfer where the spouse or children of the borrower"},
	{"successor-in-interest-4", parse.Number, 21, "", "(4) A transfer resulting from a decree of a dissolution of marriage"},
	{"successor-in-interest-5", parse.Number, 22, "", "(5) A transfer into an inter vivos trust in which the borrower"},
	{"transferee-servicer", parse.Definition, 23, "Transferee servicer", "Transferee servicer means a servicer that obtains or will obtain"},
	{"transferor-servicer", parse.Definition, 24, "Transferor servicer", "Transferor servicer means a servicer, including a table-funding mortgage broker"},
}

func parse31(t *testing.T) *parse.Tree {
	t.Helper()
	tree, err := parse.ParseAs(readFile(t, raw31Path), definitions)
	if err != nil {
		t.Fatalf("ParseAs(%s, definitions): %v", raw31Path, err)
	}
	return tree
}

// TestGoldens1024_31: all 24 nodes in order; the introductory paragraph
// with an empty path; each definition's term as its heading and its whole
// <P> as its own text; and the lead-ins' numbered paragraphs under them.
func TestGoldens1024_31(t *testing.T) {
	tree := parse31(t)
	if tree.Section != "1024.31" || tree.Heading != "§ 1024.31 Definitions." || tree.Interprets != "" || !strings.HasPrefix(tree.Citation, "[78 FR 10876") {
		t.Errorf("section %q, heading %q, interprets %q, citation %q", tree.Section, tree.Heading, tree.Interprets, tree.Citation)
	}
	checkNodes(t, tree, golden31)
	intro := tree.Children[0]
	if intro.Path == nil || len(intro.Path) != 0 || len(intro.Children) != 0 || intro.Text != "For purposes of this subpart:" {
		t.Errorf("the introductory paragraph: path %#v, %d children, text %q; want [], none, its whole <P>", intro.Path, len(intro.Children), intro.Text)
	}
	if len(tree.Children) != 17 {
		t.Errorf("%d top-level nodes, want the introductory paragraph and 16 definitions", len(tree.Children))
	}
	n := map[string]*parse.Node{}
	for _, x := range walk(tree.Children) {
		n[strings.Join(x.Path, "-")] = x
	}
	if got := n["day"]; got.Text != "Day means calendar day." || got.Heading != "Day" || len(got.Children) != 0 {
		t.Errorf("day: %+v", got)
	}
	for parent, kids := range map[string][]string{
		"qualified-written-request": {"qualified-written-request-1", "qualified-written-request-2"},
		"successor-in-interest":     {"successor-in-interest-1", "successor-in-interest-2", "successor-in-interest-3", "successor-in-interest-4", "successor-in-interest-5"},
	} {
		var got []string
		for _, c := range n[parent].Children {
			got = append(got, strings.Join(c.Path, "-"))
		}
		if !reflect.DeepEqual(got, kids) {
			t.Errorf("%s's children = %v, want %v", parent, got, kids)
		}
	}
	if got := n["successor-in-interest-5"]; got.Heading != "" || !strings.Contains(got.Text, "an inter vivos trust") {
		t.Errorf("successor-in-interest-5: heading %q, text %q; want inter vivos as running text", got.Heading, got.Text)
	}
	const p24 = "Transferor servicer means a servicer, including a table-funding mortgage broker or dealer on a first- lien dealer loan, that transfers or will transfer the right to perform servicing pursuant to an agreement or understanding."
	if got := n["transferor-servicer"].Text; got != p24 {
		t.Errorf("P24 = %q, want %q, byte for byte", got, p24)
	}
}

// TestDeterministic1024_31: the same bytes give the same tree.
func TestDeterministic1024_31(t *testing.T) {
	if a, b := parse31(t), parse31(t); !reflect.DeepEqual(a, b) {
		t.Errorf("two parses of 1024.31 differ")
	}
}

// defs builds a definitions section whose i-th paragraph is on line 4+i,
// starting at column 4 (after "<P>"), as section does.
func defs(paras ...string) []byte { return section(paras...) }

// The introductory paragraph and a definition, as 1024.31 writes them.
const (
	introP = "For purposes of this subpart:"
	day    = "<I>Day</I> means calendar day."
)

// The details of the definitions form's failures.
const (
	dIntro    = `the first paragraph of a definitions section is its introductory paragraph: no <I>, starting "For purposes of " and ending ":"`
	dIntroI   = "an introductory paragraph has no <I>"
	dOther    = "the paragraph does not start with a label or a term in one <I>; only the first paragraph is introductory"
	dOneI     = "a term is one <I> element"
	dWording  = `a term is followed by one space and "means " or "has the meaning "`
	dChars    = "a term holds only ASCII letters and single spaces"
	dOr       = `a term holding the word "or" may be two terms`
	dInterp   = `a term holding the word "interp" would read as a comment's ID`
	dSpace    = "one space, outside its <I>, follows a term"
	dItalic   = "the words after a term are not in <I>"
	dNoDef    = "a definitions section holds at least one definition"
	dNoTerm   = "a label before the first definition is under no term"
	dLabeled  = "the paragraph does not start with a label"
	dBroken   = `a "(" here starts no label`
	dNoLetter = "letter labels are not read here"
)

// defsFailure is a definitions section that fails: paras[at] holds the
// fault, at mark's first byte, at its <P> start tag for "<P>", or at its
// last byte, an ASCII character, for "<last>"; with at -1, at the root's
// start tag.
type defsFailure struct {
	name   string
	paras  []string
	at     int
	mark   string
	reason parse.Reason
	label  string
	detail string
}

var defsFailures = []defsFailure{
	// The introductory paragraph (the owner's F4 and Q1): checked first,
	// in the order I1, I2, I3, whatever shape the first paragraph has.
	{"I1: a definition first", []string{day}, 0, "Day", parse.Unlabeled, "", dIntro},
	{"I1: a label first", []string{"(a) Text.", day}, 0, "(a)", parse.Unlabeled, "", dIntro},
	{"I1: a parenthesis with no label first", []string{"(text without a label)", day}, 0, "(text", parse.Unlabeled, "", dIntro},
	{"I1: other text first", []string{"Text.", day}, 0, "Text", parse.Unlabeled, "", dIntro},
	{"I1: an empty paragraph first", []string{"", day}, 0, "<P>", parse.Unlabeled, "", dIntro},
	{"I1: italic text after other words", []string{"In <I>this</I> subpart:", day}, 0, "In", parse.Unlabeled, "", dIntro},
	{"I2: an <I> in it", []string{"<I>For purposes of this subpart:</I>", day}, 0, "<I>", parse.Malformed, "", dIntroI},
	{"I2 before I3", []string{"For purposes of <I>this</I> subpart", day}, 0, "<I>", parse.Malformed, "", dIntroI},
	{"I3: no colon", []string{"For purposes of this subpart", day}, 0, "<last>", parse.Unlabeled, "", dIntro},
	{"I3: a reference last", []string{"For purposes of this subpart&#x2019;", day}, 0, "&", parse.Unlabeled, "", dIntro},
	{"I1: no space after its words", []string{"For purposes ofthis subpart:", day}, 0, "For", parse.Unlabeled, "", dIntro},
	{"I3: a dash last, at its first byte", []string{"For purposes of this subpart—", day}, 0, "—", parse.Unlabeled, "", dIntro},
	{"a second introductory paragraph", []string{introP, introP, day}, 1, "For", parse.Unlabeled, "", dOther},
	{"an introductory paragraph after a definition", []string{introP, day, introP}, 2, "For", parse.Unlabeled, "", dOther},
	{"an introductory paragraph alone", []string{introP}, -1, "", parse.Malformed, "", dNoDef},

	// A definition's term and wording (the owner's F1 and F4), in the order
	// D1 to D9.
	{"D1: a term in two <I>s", []string{introP, "<I>Loss</I><I> mitigation</I> means x."}, 1, "<I> mitigation", parse.Malformed, "", dOneI},
	{"D2: the whole paragraph in the <I>", []string{introP, "<I>Day means calendar day.</I>"}, 1, "<P>", parse.Unrecognized, "", dWording},
	{"D3: a character reference", []string{introP, "<I>Day&#x2019;s</I> means x."}, 1, "&", parse.Unrecognized, "", dChars},
	{"D3: a hyphen", []string{introP, "<I>First-lien</I> means x."}, 1, "-", parse.Unrecognized, "", dChars},
	{"D3: a digit", []string{introP, "<I>Day2</I> means x."}, 1, "2", parse.Unrecognized, "", dChars},
	{"D3: a comma", []string{introP, "<I>A, B</I> means x."}, 1, ",", parse.Unrecognized, "", dChars},
	{"D4: a leading space", []string{introP, "<I> Day</I> means x."}, 1, " Day", parse.Unrecognized, "", dChars},
	{"D4: a trailing space", []string{introP, "<I>Day </I> means x."}, 1, " </I>", parse.Unrecognized, "", dChars},
	{"D4: two spaces", []string{introP, "<I>Loss  mitigation</I> means x."}, 1, " mitigation", parse.Unrecognized, "", dChars},
	{"D5: or", []string{introP, "<I>Deed or note</I> means x."}, 1, "or note", parse.Unrecognized, "", dOr},
	{"D5: OR", []string{introP, "<I>Deed OR note</I> means x."}, 1, "OR", parse.Unrecognized, "", dOr},
	{"D5: Interp", []string{introP, "<I>Interp</I> means x."}, 1, "Interp", parse.Unrecognized, "", dInterp},
	{"D5: interp inside", []string{introP, "<I>Official interp rule</I> means x."}, 1, "interp", parse.Unrecognized, "", dInterp},
	{"D6: no space", []string{introP, "<I>Day</I>means x."}, 1, "means", parse.Unrecognized, "", dSpace},
	{"D6: a no-break space", []string{introP, "<I>Day</I>&#xA0;means x."}, 1, "&", parse.Unrecognized, "", dSpace},
	{"D6: two spaces", []string{introP, "<I>Day</I>  means x."}, 1, " means", parse.Unrecognized, "", dSpace},
	{"D7: other wording", []string{introP, "<I>Day</I> includes x."}, 1, "includes", parse.Unrecognized, "", dWording},
	{"D7: Means", []string{introP, "<I>Day</I> Means x."}, 1, "Means", parse.Unrecognized, "", dWording},
	{"D7: nothing after the space", []string{introP, "<I>Day</I> "}, 1, "<P>", parse.Unrecognized, "", dWording},
	{"D8: the wording in <I>", []string{introP, "<I>Day</I> <I>means</I> calendar day."}, 1, "<I>means", parse.Malformed, "", dItalic},
	{"D9: a term twice", []string{introP, day, day}, 2, "Day", parse.Repeated, "", `its slug, "day", is the term's in paragraph 2`},
	{"D9: a term in another case", []string{introP, day, "<I>day</I> means x."}, 2, "day", parse.Repeated, "", `its slug, "day", is the term's in paragraph 2`},
	{"D9: the earlier term's paragraph", []string{introP, "<I>Night</I> means x.", day, day}, 3, "Day", parse.Repeated, "", `its slug, "day", is the term's in paragraph 3`},
	{"D7: \"means\" with no space after it", []string{introP, "<I>Day</I> meanswhile x."}, 1, "meanswhile", parse.Unrecognized, "", dWording},
	{"D7: \"has the meaning\" with no space after it", []string{introP, "<I>Day</I> has the meaningful x."}, 1, "has", parse.Unrecognized, "", dWording},
	{"D8: an <I> inside the wording", []string{introP, "<I>Day</I> me<I>ans</I> calendar day."}, 1, "<I>ans", parse.Malformed, "", dItalic},
	{"D8: the wording's last space in <I>", []string{introP, "<I>Day</I> means<I> x</I>."}, 1, "<I> x", parse.Malformed, "", dItalic},

	// Two faults in one definition: the first check in the order D1 to D9
	// that fails wins, wherever the other fault is.
	{"D1 before D2", []string{introP, "<I>Day</I><I> means x.</I>"}, 1, "<I> means", parse.Malformed, "", dOneI},
	{"D3 before D5", []string{introP, "<I>Or day2</I> means x."}, 1, "2", parse.Unrecognized, "", dChars},
	{"D3 before D6", []string{introP, "<I>Day2</I>means x."}, 1, "2", parse.Unrecognized, "", dChars},
	{"D5 before D6", []string{introP, "<I>Deed or note</I>means x."}, 1, "or note", parse.Unrecognized, "", dOr},
	{"D6 before D9", []string{introP, day, "<I>Day</I>means x."}, 2, "means", parse.Unrecognized, "", dSpace},
	{"D8 before D9", []string{introP, day, "<I>Day</I> <I>means</I> x."}, 2, "<I>means", parse.Malformed, "", dItalic},

	// Labeled paragraphs: under a definition, on the levels below the
	// letter (the chief of staff's C4), from (1), each after its sibling.
	{"a label before the first definition", []string{introP, "(1) Text.", day}, 1, "(1)", parse.Unplaceable, "(1)", dNoTerm},
	{"a label and no definition: the label's place is checked first", []string{introP, "(1) Text."}, 1, "(1)", parse.Unplaceable, "(1)", dNoTerm},
	{"(2) first", []string{introP, day, "(2) Text."}, 2, "(2)", parse.Skipped, "(2)", `the first number label under "Day" is (1)`},
	{"(1) twice", []string{introP, day, "(1) Text.", "(1) Text."}, 3, "(1)", parse.Repeated, "(1)", `it repeats "Day"(1)`},
	{"(1) after (2)", []string{introP, day, "(1) Text.", "(2) Text.", "(1) Text."}, 4, "(1)", parse.OutOfOrder, "(1)", `it comes after "Day"(2)`},
	{"a letter under a definition", []string{introP, day, "(a) Text."}, 2, "(a)", parse.Unplaceable, "(a)", dNoLetter},
	{"(i) with no number open", []string{introP, day, "(i) Text."}, 2, "(i)", parse.Unplaceable, "(i)", "roman labels sit under number labels; no level is open"},
	// Every label that can't be placed under a definition is Unplaceable,
	// as R1a says of any label it can't place (fit): one whose level isn't
	// open, and a chained one that doesn't open the level below.
	{"(ii) with no number open", []string{introP, day, "(ii) x"}, 2, "(ii)", parse.Unplaceable, "(ii)", "roman labels sit under number labels; no level is open"},
	{"(A) with no roman open", []string{introP, day, "(A) x"}, 2, "(A)", parse.Unplaceable, "(A)", "capital labels sit under roman labels; no level is open"},
	{"an italic number with no capital open", []string{introP, day, "(<I>1</I>) x"}, 2, "(", parse.Unplaceable, "(1)", "italic labels sit under capital labels; no level is open"},
	{"(1)(2): a chained label opens the level below", []string{introP, day, "(1)(2) x"}, 2, "(2)", parse.Unplaceable, "(2)", `in a paragraph's lead it follows "Day"(1), so it opens the level below it`},

	// Other paragraphs after a definition: unlabeled text fails as
	// Unlabeled, and a "(" that starts no label as Unplaceable, as in
	// every other section (the chief of staff's M-A), an italic one too,
	// since a paragraph that starts with "(" is read for a label before it
	// is read for a term (the chief of staff's ruling on PR #16's code
	// review, round 1).
	{"text after a definition", []string{introP, day, "Text."}, 2, "Text", parse.Unlabeled, "", dOther},
	{"text with a later <I> after a definition", []string{introP, day, "Text <I>x</I>."}, 2, "Text", parse.Unlabeled, "", dOther},
	{"a parenthesis with no label after a definition", []string{introP, day, "(text without a label)"}, 2, "(text", parse.Unplaceable, "", dBroken},
	{"an italic parenthesis with no label after a definition", []string{introP, day, "<I>(</I>text"}, 2, "(", parse.Unplaceable, "", dBroken},
	{"a label in italic parentheses after a definition", []string{introP, day, "<I>(1)</I> a"}, 2, "(1)", parse.Unplaceable, "(1)", "its parentheses are italic"},
}

// TestDefinitionsReadALabelAsEverySectionDoes: a paragraph after a
// definition that starts with a "(" that starts no label, italic or not,
// or with a label of a shape no section reads, fails with the reason,
// label, location and detail it has after a label of a labeled section. A
// label of a shape both read is placed by its own section's levels, so it
// may fail differently, or not at all, and isn't compared here.
func TestDefinitionsReadALabelAsEverySectionDoes(t *testing.T) {
	for _, p := range []string{
		"(text without a label)",
		"<I>(</I>text",
		"<I>(</I>1) a",
		"<I>(1)</I> a",
		"<I>(a)</I> a",
		"(<I>a</I>) a",
		"(1<I>2</I>) a",
		"(01) a",
	} {
		var errs [2]*parse.Error
		for i, c := range []struct {
			data []byte
			as   parse.As
		}{
			{defs(introP, day, p), definitions},
			{section("(a) Text.", "(b) Text.", p), parse.As{}},
		} {
			_, err := parse.ParseAs(c.data, c.as)
			if !errors.As(err, &errs[i]) {
				t.Fatalf("%q in the %s form: %v; want a *parse.Error", p, c.as.Form, err)
			}
		}
		if d, l := *errs[0], *errs[1]; d != l {
			t.Errorf("%q: the definitions form gives %v\nthe labeled form gives %v", p, errs[0], errs[1])
		}
	}
}

// TestDefinitionsTermLetters: a term may hold every ASCII letter, A to Z
// and a to z, the first and last of each range among them.
func TestDefinitionsTermLetters(t *testing.T) {
	tree, err := parse.ParseAs(defs(introP, "<I>AZ az</I> means x."), definitions)
	if err != nil {
		t.Fatal(err)
	}
	if n := tree.Children[1]; strings.Join(n.Path, "-") != "az-az" || n.Heading != "AZ az" {
		t.Errorf("node = %+v; want the path az-az, the heading \"AZ az\"", n)
	}
}

// TestDefinitionsErrorText: a definitions-form failure prints its reason as
// the chief of staff's Q3 words it, "unrecognized term".
func TestDefinitionsErrorText(t *testing.T) {
	_, err := parse.ParseAs(defs(introP, "<I>Day</I> includes x."), definitions)
	const want = `parse: line 5, column 15: unrecognized term: a term is followed by one space and "means " or "has the meaning "`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v\nwant %s", err, want)
	}
}

// TestDefinitionsFail: each failure's reason, label, line, column and
// detail. Every case but the introductory paragraph's has a valid one
// first.
func TestDefinitionsFail(t *testing.T) {
	for _, c := range defsFailures {
		t.Run(c.name, func(t *testing.T) {
			data := defs(c.paras...)
			line, column := 2, 1 // the root's start tag
			if c.at >= 0 {
				line = 4 + c.at
				switch p := c.paras[c.at]; c.mark {
				case "<P>":
					column = 1
				case "<last>":
					column = 4 + len(p) - 1
				default:
					column = col(p, c.mark)
				}
			}
			tree, err := parse.ParseAs(data, definitions)
			var pe *parse.Error
			if !errors.As(err, &pe) {
				n := 0
				if tree != nil {
					n = len(walk(tree.Children))
				}
				t.Fatalf("ParseAs = %d nodes, error %v; want a *parse.Error", n, err)
			}
			if pe.Reason != c.reason || pe.Label != c.label || pe.Line != line || pe.Column != column || pe.Detail != c.detail {
				t.Errorf("error = %s %q at %d:%d: %q (%v)\nwant %s %q at %d:%d: %q",
					pe.Reason, pe.Label, pe.Line, pe.Column, pe.Detail, err, c.reason, c.label, line, column, c.detail)
			}
		})
	}
}

// TestDefinitionsPlaceFourDeep: under a definition, a number, a roman
// numeral, a capital and an italic number, each its own <P> or chained
// (the chief of staff's C4); (i) after (1) is roman, as no letter level is
// open there.
func TestDefinitionsPlaceFourDeep(t *testing.T) {
	tree, err := parse.ParseAs(defs(introP, day, "(1) One.", "(i) Roman.", "(A)(<I>1</I>) Deep.", "(B) Second."), definitions)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range walk(tree.Children) {
		got = append(got, strings.Join(n.Path, "-")+" "+n.Kind.String())
	}
	want := []string{" intro", "day definition", "day-1 number", "day-1-i roman", "day-1-i-A capital", "day-1-i-A-1 italic", "day-1-i-B capital"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("nodes = %q, want %q", got, want)
	}
}

// TestDefinitionsHasTheMeaning: "has the meaning " is the other wording,
// and an <I> later in a definition's running text is text.
func TestDefinitionsHasTheMeaning(t *testing.T) {
	tree, err := parse.ParseAs(defs(introP, "<I>Loss mitigation option</I> has the meaning set forth in <I>x</I>.", day), definitions)
	if err != nil {
		t.Fatal(err)
	}
	if n := tree.Children[1]; strings.Join(n.Path, "-") != "loss-mitigation-option" || n.Heading != "Loss mitigation option" ||
		n.Text != "Loss mitigation option has the meaning set forth in x." {
		t.Errorf("node = %+v", n)
	}
}

// TestWrongForm: each section read in the other form fails at its first
// paragraph, line 4, column 4, as Unlabeled, the detail telling them
// apart; and a labeled section refuses a definition after its first
// paragraph, at the term's first character, as any unlabeled paragraph.
func TestWrongForm(t *testing.T) {
	for _, c := range []struct {
		name   string
		data   []byte
		as     parse.As
		line   int
		column int
		detail string
	}{
		{"1024.31 read as labeled", readFile(t, raw31Path), parse.As{}, 4, 4, dLabeled},
		{"1024.41 read as definitions", readRaw(t), definitions, 4, 4, dIntro},
		{"1024.30 read as definitions", readFile(t, raw30Path), definitions, 4, 4, dIntro},
		{"a definition in a labeled section", section("(a) Text.", day), parse.As{}, 5, 7, dLabeled},
	} {
		_, err := parse.ParseAs(c.data, c.as)
		var pe *parse.Error
		if !errors.As(err, &pe) || pe.Reason != parse.Unlabeled || pe.Line != c.line || pe.Column != c.column || pe.Detail != c.detail {
			t.Errorf("%s: %v; want unlabeled paragraph at %d:%d: %q", c.name, err, c.line, c.column, c.detail)
		}
	}
}

// TestParseAsRefusesAnInconsistentAs: a form and a tree that don't go
// together, or an unknown form, are refused before the XML is read, with a
// plain error, not a *parse.Error, whatever the bytes: well-formed XML or
// not. Nothing panics, and each form is named as String names it.
func TestParseAsRefusesAnInconsistentAs(t *testing.T) {
	on, err := parse.Parse(section("(a) Text."))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		as   parse.As
		want string
	}{
		{parse.As{Form: parse.Comments}, "parse: the comments form is read against a section's tree, and none was given"},
		{parse.As{Form: parse.Labeled, On: on}, "parse: only the comments form is read against a section's tree, and the labeled form was given one"},
		{parse.As{Form: parse.Definitions, On: on}, "parse: only the comments form is read against a section's tree, and the definitions form was given one"},
		{parse.As{Form: parse.Form(3)}, "parse: unknown form 3"},
		{parse.As{Form: parse.Form(-1)}, "parse: unknown form -1"},
	} {
		for _, data := range [][]byte{section("(a) Text."), []byte("<")} {
			tree, err := parse.ParseAs(data, c.as)
			var pe *parse.Error
			if err == nil || errors.As(err, &pe) || tree != nil || err.Error() != c.want {
				t.Errorf("ParseAs(%q, %+v) = %v, %v; want the plain error %q", data[:1], c.as, tree, err, c.want)
			}
		}
	}
	for f, want := range map[parse.Form]string{parse.Labeled: "labeled", parse.Definitions: "definitions", parse.Comments: "comments", parse.Form(3): "Form(3)"} {
		if got := f.String(); got != want {
			t.Errorf("Form(%d).String() = %q, want %q", int(f), got, want)
		}
	}
}

// TestKindsOfTheDefinitionsForm: a definition is an anchor with no label;
// an introductory paragraph has no label and is no anchor; and the stored
// 1024.31's is written as these tests write it.
func TestKindsOfTheDefinitionsForm(t *testing.T) {
	if parse.Definition.Label("day") != "" || parse.Intro.Label("") != "" {
		t.Errorf("a definition or an introductory paragraph has a label")
	}
	if !parse.Definition.Anchor() || parse.Intro.Anchor() {
		t.Errorf("Anchor: definition %v, intro %v; want true and false", parse.Definition.Anchor(), parse.Intro.Anchor())
	}
	if !bytes.Contains(readFile(t, raw31Path), []byte("<P>For purposes of this subpart:</P>")) {
		t.Errorf("the stored 1024.31 has no introductory paragraph as these tests write it")
	}
}
