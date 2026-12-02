// Goldens and fixtures for Supplement I's official comments on 12 CFR
// 1024.41 (R1a; plan step 8, ADR 0016), built from the stored raw XML of
// the appendix, read against 1024.41's. The goldens' expected values were
// written by hand from the appendix's XML, one <P> per line of it, not from
// the parser's output. Each fixture is the stored appendix with one change,
// made here with bytes.Replace, and must fail with its reason and its XML
// location, or, the ancestor skip and an XREF outside the slice, pass.
// TestTheCallerSaysWhichKindIsRead and TestMessagesNameTheRootElement read
// constructed XML instead, and TestOpensComments heading texts.
package parse_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/parse"
)

const suppPath = "../../sources/ecfr/title-12/supplement-i/41/raw/2025-07-15.xml"

func readSupp(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(suppPath)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// parseSupp parses data, the appendix's raw XML or a fixture made from it,
// against 1024.41's tree, parsed from its stored raw XML.
func parseSupp(t *testing.T, data []byte) (*parse.Tree, error) {
	t.Helper()
	return parse.ParseAs(data, parse.As{Form: parse.Comments, On: parseRaw(t)})
}

// cite writes a node of the slice as Supplement I cites it: a heading's
// paragraph "41(b)(2)(i)", a comment "41(b)(2)(i)-1", a sub-item
// "41(b)(2)(i)-1.ii".
func cite(n *parse.Node) string {
	head, rest, _ := strings.Cut(strings.Join(n.Path, " "), " "+parse.Interp)
	s := "41" + pathString(strings.Fields(head))
	if f := strings.Fields(rest); len(f) > 0 {
		s += "-" + f[0]
		if len(f) > 1 {
			s += "." + f[1]
		}
	}
	return s
}

// wantSlice is every node of the slice in document order, as cite writes
// it, one line per <P> of the raw XML (lines 354 to 476), a heading's
// marked "H".
var wantSlice = []string{
	"H 41(b)",
	"41(b)-1", "41(b)-1.i",
	"41(b)-1.ii",
	"H 41(b)(1)",
	"41(b)(1)-1",
	"41(b)(1)-1.i",
	"41(b)(1)-1.ii",
	"41(b)(1)-2",
	"41(b)(1)-3",
	"41(b)(1)-3.i",
	"41(b)(1)-3.ii",
	"41(b)(1)-4",
	"41(b)(1)-4.i",
	"41(b)(1)-4.ii",
	"41(b)(1)-4.iii",
	"41(b)(1)-5",
	"H 41(b)(2)",
	"H 41(b)(2)(i)",
	"41(b)(2)(i)-1",
	"H 41(b)(2)(i)(B)",
	"41(b)(2)(i)(B)-1",
	"H 41(b)(2)(ii)",
	"41(b)(2)(ii)-1",
	"41(b)(2)(ii)-2",
	"41(b)(2)(ii)-2.i",
	"41(b)(2)(ii)-2.ii",
	"41(b)(2)(ii)-2.iii",
	"41(b)(2)(ii)-2.iv",
	"41(b)(2)(ii)-3",
	"H 41(b)(3)",
	"41(b)(3)-1",
	"41(b)(3)-2",
	"H 41(c)",
	"H 41(c)(1)",
	"41(c)(1)-1",
	"41(c)(1)-2",
	"41(c)(1)-2.i",
	"41(c)(1)-2.ii",
	"41(c)(1)-3",
	"41(c)(1)-4",
	"H 41(c)(2)",
	"H 41(c)(2)(i)",
	"41(c)(2)(i)-1",
	"41(c)(2)(i)-2",
	"H 41(c)(2)(ii)",
	"41(c)(2)(ii)-1",
	"H 41(c)(2)(iii)",
	"41(c)(2)(iii)-1",
	"41(c)(2)(iii)-2",
	"41(c)(2)(iii)-3",
	"41(c)(2)(iii)-4",
	"41(c)(2)(iii)-5", "41(c)(2)(iii)-5.i",
	"41(c)(2)(iii)-5.ii",
	"41(c)(2)(iii)-6",
	"H 41(c)(2)(iv)",
	"41(c)(2)(iv)-1",
	"41(c)(2)(iv)-2",
	"H 41(c)(3)",
	"H 41(c)(3)(i)",
	"41(c)(3)(i)-1",
	"41(c)(3)(i)-2",
	"41(c)(3)(i)-3",
	"H 41(c)(4)",
	"H 41(c)(4)(i)",
	"41(c)(4)(i)-1",
	"41(c)(4)(i)-1.i",
	"41(c)(4)(i)-1.ii",
	"41(c)(4)(i)-2",
	"H 41(c)(4)(ii)",
	"41(c)(4)(ii)-1",
	"41(c)(4)(ii)-2",
	"H 41(d)",
	"41(d)-1",
	"41(d)-2",
	"41(d)-3",
	"41(d)-4",
	"H 41(f)",
	"41(f)-1",
	"41(f)-1.i",
	"41(f)-1.ii",
	"41(f)-1.iii",
	"41(f)-1.iv",
	"H 41(g)",
	"41(g)-1",
	"41(g)-2",
	"41(g)-3",
	"41(g)-4",
	"41(g)-5",
	"H 41(g)(3)",
	"41(g)(3)-1",
	"41(g)(3)-2",
	"H 41(h)",
	"H 41(h)(3)",
	"41(h)(3)-1",
	"H 41(i)",
	"41(i)-1",
	"41(i)-2",
	"H 41(k)",
	"41(k)-1",
	"H 41(k)(1)",
	"H 41(k)(1)(i)",
	"41(k)(1)(i)-1", "41(k)(1)(i)-1.i",
	"41(k)(1)(i)-1.ii",
	"41(k)(1)(i)-1.iii",
	"41(k)(1)(i)-2",
	"41(k)(1)(i)-3",
	"H 41(k)(1)(ii)",
	"41(k)(1)(ii)-1",
	"H 41(k)(2)",
	"H 41(k)(2)(ii)",
	"41(k)(2)(ii)-1",
	"41(k)(2)(ii)-1.i",
	"41(k)(2)(ii)-1.ii",
	"41(k)(2)(ii)-2",
	"41(k)(2)(ii)-3",
	"H 41(k)(3)",
	"41(k)(3)-1",
	"41(k)(3)-2",
	"H 41(k)(4)",
	"41(k)(4)-1",
	"41(k)(4)-2",
	"H 41(k)(5)",
	"41(k)(5)-1",
}

// sliceOf lists t's nodes in document order as wantSlice writes them.
func sliceOf(t *parse.Tree) []string {
	var got []string
	for _, n := range walk(t.Children) {
		s := cite(n)
		if n.Kind == parse.Heading {
			s = "H " + s
		}
		got = append(got, s)
	}
	return got
}

// TestSupplementSliceShape: the slice holds the 35 comment headings of the
// comments on 1024.41, each a top-level node of kind Heading with no
// sha256, and under each its comments, and under each comment its
// sub-items, at their kinds, in document order: 63 comments and 28
// sub-items. Its heading is the HD2 that opens it, its closing layout
// deleted (the owner's Q7 call), and it has no citation note.
func TestSupplementSliceShape(t *testing.T) {
	tree, err := parseSupp(t, readSupp(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := sliceOf(tree); !reflect.DeepEqual(got, wantSlice) {
		t.Fatalf("nodes (%d) =\n%s\nwant (%d)\n%s", len(got), strings.Join(got, "\n"), len(wantSlice), strings.Join(wantSlice, "\n"))
	}
	count := map[parse.Kind]int{}
	for _, h := range tree.Children {
		if h.Kind != parse.Heading || h.SHA256 != "" {
			t.Errorf("top-level node %s: kind %v, sha256 %q; want a heading with none", cite(h), h.Kind, h.SHA256)
		}
		count[h.Kind]++
		for _, c := range h.Children {
			if c.Kind != parse.Comment || len(c.Path) != len(h.Path)+2 || c.Path[len(h.Path)] != parse.Interp {
				t.Errorf("node %s under %s: kind %v, path %q", cite(c), cite(h), c.Kind, c.Path)
			}
			count[c.Kind]++
			for _, s := range c.Children {
				if s.Kind != parse.SubItem || len(s.Path) != len(c.Path)+1 || len(s.Children) != 0 {
					t.Errorf("node %s under %s: kind %v, path %q", cite(s), cite(c), s.Kind, s.Path)
				}
				count[s.Kind]++
			}
		}
	}
	if want := map[parse.Kind]int{parse.Heading: 35, parse.Comment: 63, parse.SubItem: 28}; !reflect.DeepEqual(count, want) {
		t.Errorf("kinds %v, want %v", count, want)
	}
	if tree.Section != "Supplement I to Part 1024" || tree.Interprets != "1024.41" || tree.AnchorSection() != "1024.41" {
		t.Errorf("section %q, interprets %q; want Supplement I to Part 1024 and 1024.41", tree.Section, tree.Interprets)
	}
	if want := "§ 1024.41—Loss Mitigation Procedures"; tree.Heading != want {
		t.Errorf("heading = %q, want %q", tree.Heading, want)
	}
	if tree.Citation != "" {
		t.Errorf("citation = %q, want none: the appendix's one note is outside the slice", tree.Citation)
	}
}

// suppGoldens are the chief of staff's F15: comment 41(b)(2)(i)-1 (line
// 372), comment 41(c)(3)(i)-3 (line 415), and the heading "Paragraph
// 41(b)(2)(i)(B)." (line 373), which skips its sibling (A), which has
// none.
var suppGoldens = []golden{
	{"41(b)(2)(i)-1", parse.Comment, "Foreclosure sale not scheduled.",
		"1. Foreclosure sale not scheduled. For purposes of § 1024.41(b)(2)(i), if no foreclosure sale has been scheduled as of the date a servicer receives a loss mitigation application, the servicer must treat the application as having been received 45 days or more before any foreclosure sale."},
	{"41(c)(3)(i)-3", parse.Comment, "Additional notices.",
		"3. Additional notices. Except as provided in § 1024.41(c)(3)(ii), § 1024.41(c)(3)(i) requires a servicer to provide a written notice every time a loss mitigation application becomes complete. For example, assume that a borrower first submits a complete loss mitigation application on March 1, and the servicer provides the notice under § 1024.41(c)(3)(i). Assume the servicer discovers on March 10 that it requires additional information or corrected documents regarding a source of income that the borrower previously identified. The servicer must promptly request such additional information or documents from the borrower pursuant to § 1024.41(c)(2)(iv). If the borrower subsequently completes the application on March 21, the servicer must provide another notice in accordance with § 1024.41(c)(3)(i), unless an exception applies under § 1024.41(c)(3)(ii). See comment 41(c)(3)(i)-1."},
	{"41(b)(2)(i)(B)", parse.Heading, "", "Paragraph 41(b)(2)(i)(B)."},
}

func TestSupplementGoldens(t *testing.T) {
	tree, err := parseSupp(t, readSupp(t))
	if err != nil {
		t.Fatal(err)
	}
	nodes := map[string]*parse.Node{}
	for _, n := range walk(tree.Children) {
		nodes[cite(n)] = n
	}
	for _, g := range suppGoldens {
		t.Run(g.path, func(t *testing.T) {
			n, ok := nodes[g.path]
			if !ok {
				t.Fatalf("no node %s", g.path)
			}
			if n.Kind != g.kind || n.Heading != g.heading || n.Text != g.text {
				t.Errorf("kind %v, heading %q, text\n%q\nwant kind %v, heading %q, text\n%q", n.Kind, n.Heading, n.Text, g.kind, g.heading, g.text)
			}
		})
	}
	// The skipped heading resolves to (b)(2)(i)(B), whose sibling (A) has
	// no heading, and holds its one comment.
	h := nodes["41(b)(2)(i)(B)"]
	if h == nil || !reflect.DeepEqual(h.Path, []string{"b", "2", "i", "B"}) || len(h.Children) != 1 || cite(h.Children[0]) != "41(b)(2)(i)(B)-1" {
		t.Errorf("the heading on (b)(2)(i)(B): %+v; want path b 2 i B and one comment, 41(b)(2)(i)(B)-1", h)
	}
	if _, ok := nodes["41(b)(2)(i)(A)"]; ok {
		t.Errorf("a node on (b)(2)(i)(A), which has no heading")
	}
}

// TestSupplementOwnTextsPartitionEachParagraph: each <P> of the slice,
// read with a regexp, not the parser, is exactly its nodes' own texts
// joined: a heading's, or a comment's and its sub-items'.
func TestSupplementOwnTextsPartitionEachParagraph(t *testing.T) {
	raw := readSupp(t)
	from := bytes.Index(raw, []byte("<HD2>§ 1024.41—"))
	to := bytes.Index(raw, []byte("<HD1>Appendix MS to Part 1024"))
	if from < 0 || to < from {
		t.Fatal("the slice's bounds are not in the stored XML")
	}
	var want []string
	for _, m := range paraRE.FindAllSubmatch(raw[from:to], -1) {
		want = append(want, string(italRE.ReplaceAll(m[1], nil)))
	}
	tree, err := parseSupp(t, raw)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(want))
	for _, n := range walk(tree.Children) {
		if n.Para < 1 || n.Para > len(want) {
			t.Fatalf("node %s: para %d of %d", cite(n), n.Para, len(want))
		}
		got[n.Para-1] += n.Text
	}
	if len(want) != 123 {
		t.Errorf("%d <P>s in the slice, want 123", len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("<P> %d: own texts\n%q\nwant\n%q", i+1, got[i], want[i])
		}
	}
}

// suppFixtures are the stored appendix with one change each, and how the
// parse must fail: its reason, label and location.
var suppFixtures = []struct {
	name         string
	old, new     string
	reason       parse.Reason
	label        string
	line, column int
	detail       string // part of the message
}{
	// 41(b)(2)(ii)-2 numbered 3: after 41(b)(2)(ii)-1 the next is 2.
	{"a skipped comment number", "<P>2. <I>No later than the next milestone.", "<P>3. <I>No later than the next milestone.",
		parse.Skipped, "3.", 377, 4, "after 41(b)(2)(ii)-1 the next comment label is 2."},
	// 41(b)(2)(ii)-2 numbered 1: it repeats 41(b)(2)(ii)-1.
	{"a repeated comment number", "<P>2. <I>No later than the next milestone.", "<P>1. <I>No later than the next milestone.",
		parse.Repeated, "1.", 377, 4, "it repeats 41(b)(2)(ii)-1"},
	// A heading on (b)(4), which 1024.41 doesn't have.
	{"an unresolvable heading", "<P><I>41(b)(3) Determining Protections.", "<P><I>41(b)(4) Determining Protections.",
		parse.Unplaceable, "41(b)(4)", 383, 7, "names no paragraph of 1024.41"},
	// A heading on (c)(2)(ii) after the one on (c)(2)(iii).
	{"an out-of-order heading", "<P><I>41(c)(2)(iv) Facially", "<P><I>41(c)(2)(ii) Facially",
		parse.OutOfOrder, "41(c)(2)(ii)", 408, 7, "before the one the heading before it names"},
	// "Paragraph 41(c)(3)." right after "41(c)(3) Notice of complete application.".
	{"a repeated heading", "<P><I>Paragraph 41(c)(3)(i).</I>", "<P><I>Paragraph 41(c)(3).</I>",
		parse.Repeated, "41(c)(3)", 412, 17, "repeats the heading before it"},
	// A range heading whose end is written with a "(" names two paragraphs.
	{"a range heading", "<P><I>41(c)(2)(i) In general.", "<P><I>41(c)(2)(i)-(ii) In general.",
		parse.Unplaceable, "41(c)(2)(i)", 395, 19, "names one paragraph"},
	// A comment before the slice's first comment heading is on no paragraph.
	{"a comment before the first heading", "<HD2>§ 1024.41—Loss Mitigation Procedures\n</HD2>\n",
		"<HD2>§ 1024.41—Loss Mitigation Procedures\n</HD2>\n<P>1. Text.</P>\n",
		parse.Unplaceable, "1.", 354, 4, "before the first comment heading"},
	// Comment 41(b)(1)-4 without its number: no lead.
	{"a paragraph with no label", "<P>4. Although a servicer", "<P>Although a servicer",
		parse.Unlabeled, "", 365, 4, "does not start with a comment heading"},
	// An italic number whose heading is another <I>, not the rest of its own.
	{"an italic number with a heading apart", "<P>1. <I>Foreclosure sale not scheduled.</I> For purposes of § 1024.41(b)(2)(i),",
		"<P><I>1.</I> <I>Foreclosure sale not scheduled.</I> For purposes of § 1024.41(b)(2)(i),",
		parse.Malformed, "", 372, 13, "is followed by one space and its heading, in the same <I>"},
	// eCFR's link to an amendment, inside the slice.
	{"an XREF inside the slice", "<P>1. <I>Foreclosure sale not scheduled.</I> For purposes of § 1024.41(b)(2)(i),",
		"<XREF ID=\"20250516\" REFID=\"36\" AMDINSN=\"5\">Link to an amendment published at 90 FR 20793, May 16, 2025.</XREF>\n<P>1. <I>Foreclosure sale not scheduled.</I> For purposes of § 1024.41(b)(2)(i),",
		parse.Malformed, "", 372, 1, "an XREF inside the comments on 1024.41"},
}

func TestSupplementFixtures(t *testing.T) {
	raw := readSupp(t)
	for _, c := range suppFixtures {
		t.Run(c.name, func(t *testing.T) {
			if bytes.Count(raw, []byte(c.old)) != 1 {
				t.Fatalf("%q is not in the stored XML exactly once", c.old)
			}
			tree, err := parseSupp(t, bytes.Replace(raw, []byte(c.old), []byte(c.new), 1))
			if err == nil {
				t.Fatalf("ParseAs succeeded with %d headings, want a %s error", len(tree.Children), c.reason)
			}
			var pe *parse.Error
			if !errors.As(err, &pe) {
				t.Fatalf("error %v is not a *parse.Error", err)
			}
			if pe.Reason != c.reason || pe.Label != c.label || pe.Line != c.line || pe.Column != c.column || !strings.Contains(err.Error(), c.detail) {
				t.Errorf("error = %s %s at %d:%d (%v), want %s %s at %d:%d, saying %q",
					pe.Reason, pe.Label, pe.Line, pe.Column, err, c.reason, c.label, c.line, c.column, c.detail)
			}
			if want := fmt.Sprintf("line %d, column %d: %s", c.line, c.column, c.reason); !strings.Contains(err.Error(), want) {
				t.Errorf("message %q does not hold %q", err, want)
			}
		})
	}
}

// TestSupplementPasses: an ancestor may lack a heading (the chief of
// staff's F7, a constructed fixture, since the file has no ancestor
// skip): without "41(b)(2)Review…", the headings on (b)(2)(i) and
// (b)(2)(ii) resolve all the same. And an XREF outside the slice is read
// for its form only (the chief of staff's F11 detail): the slice is as
// before.
func TestSupplementPasses(t *testing.T) {
	raw := readSupp(t)
	whole, err := parseSupp(t, raw)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("an ancestor skip", func(t *testing.T) {
		const line = "<P><I>41(b)(2)Review of loss mitigation application submission.</I></P>\n"
		if bytes.Count(raw, []byte(line)) != 1 {
			t.Fatalf("%q is not in the stored XML exactly once", line)
		}
		tree, err := parseSupp(t, bytes.Replace(raw, []byte(line), nil, 1))
		if err != nil {
			t.Fatal(err)
		}
		want := slicesWithout(wantSlice, "H 41(b)(2)")
		if got := sliceOf(tree); !reflect.DeepEqual(got, want) {
			t.Errorf("nodes =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})
	t.Run("an XREF outside the slice", func(t *testing.T) {
		const at = "<HD2>Introduction\n</HD2>\n"
		if bytes.Count(raw, []byte(at)) != 1 {
			t.Fatalf("%q is not in the stored XML exactly once", at)
		}
		xref := "<XREF ID=\"20250516\" REFID=\"36\" AMDINSN=\"5\">Link to an amendment published at 90 FR 20793, May 16, 2025.</XREF>\n"
		tree, err := parseSupp(t, bytes.Replace(raw, []byte(at), []byte(at+xref), 1))
		if err != nil {
			t.Fatal(err)
		}
		if sliceJSON(t, tree) != sliceJSON(t, whole) {
			t.Errorf("the slice differs with an XREF outside it")
		}
	})
}

// TestAnItalicNumberBeforeASubItem (round 6, A-F2): an italic comment
// number needs its heading only when no sub-item label follows its one
// space, italic or not. With one, it is a comment with no heading, and the
// sub-item is its child (spec row 16; round 1, §3, as round 6 reads it).
// The two own texts are the whole <P>. With text there instead, it is
// Malformed.
func TestAnItalicNumberBeforeASubItem(t *testing.T) {
	on, err := parse.Parse(doc(`<DIV8 N="1024.41" TYPE="SECTION"><HEAD>Head.</HEAD><P>(a) Text.</P></DIV8>`))
	if err != nil {
		t.Fatal(err)
	}
	appendix := func(p string) []byte {
		return doc(`<DIV9 N="Supplement I to Part 1024" TYPE="APPENDIX"><HEAD>Head.</HEAD><HD2>§ 1024.41—Head</HD2><P><I>41(a) Head.</I></P>` + p + "</DIV9>")
	}
	for _, p := range []string{"<P><I>1.</I> i. Text.</P>", "<P><I>1. </I>i. Text.</P>"} {
		tree, err := parse.ParseAs(appendix(p), parse.As{Form: parse.Comments, On: on})
		if err != nil {
			t.Errorf("%s: %v, want it read", p, err)
			continue
		}
		nodes := walk(tree.Children)
		if len(nodes) != 3 || cite(nodes[1]) != "41(a)-1" || nodes[1].Heading != "" || nodes[1].Text != "1. " ||
			cite(nodes[2]) != "41(a)-1.i" || nodes[2].Text != "i. Text." {
			t.Errorf("%s: %+v, want 41(a)-1, \"1. \" with no heading, and 41(a)-1.i, \"i. Text.\"", p, nodes)
		}
	}
	var pe *parse.Error
	if _, err := parse.ParseAs(appendix("<P><I>1.</I> Text.</P>"), parse.As{Form: parse.Comments, On: on}); !errors.As(err, &pe) || pe.Reason != parse.Malformed ||
		!strings.Contains(err.Error(), "an italic comment number 1. is followed by one space and its heading, in the same <I>") {
		t.Errorf("an italic number, then text: %v, want Malformed, for its heading", err)
	}
}

// TestAHeadingRangeWithNoParenthesis (round 6, A-A3): a comment heading's
// range or second paragraph fails only when it is written with a "(" (the
// range fixture above). Written without one, it is part of the title after
// the label, which is not parsed, so the heading names only its label's
// paragraph, and its own text is its whole <P>.
func TestAHeadingRangeWithNoParenthesis(t *testing.T) {
	raw := readSupp(t)
	for _, c := range []struct{ old, new, path, text string }{
		{"<P><I>41(c)(2)(i) In general.</I></P>", "<P><I>41(c)(2)(i)-iii In general.</I></P>", "41(c)(2)(i)", "41(c)(2)(i)-iii In general."},
		{"<P><I>Paragraph 41(g)(3).</I></P>", "<P><I>Paragraph 41(g)(1)–3.</I></P>", "41(g)(1)", "Paragraph 41(g)(1)–3."},
		{"<P><I>Paragraph 41(g)(3).</I></P>", "<P><I>Paragraph 41(g)(1) and 3.</I></P>", "41(g)(1)", "Paragraph 41(g)(1) and 3."},
	} {
		if bytes.Count(raw, []byte(c.old)) != 1 {
			t.Fatalf("%q is not in the stored XML exactly once", c.old)
		}
		tree, err := parseSupp(t, bytes.Replace(raw, []byte(c.old), []byte(c.new), 1))
		if err != nil {
			t.Errorf("%s: %v, want it read", c.new, err)
			continue
		}
		if !slices.ContainsFunc(tree.Children, func(n *parse.Node) bool {
			return n.Kind == parse.Heading && cite(n) == c.path && n.Text == c.text
		}) {
			t.Errorf("%s: no heading on %s with the text %q", c.new, c.path, c.text)
		}
	}
}

// slicesWithout is s without the one element v.
func slicesWithout(s []string, v string) []string {
	var out []string
	for _, x := range s {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}

// TestTheCallerSaysWhichKindIsRead (PR #13's round 3, §1): the caller, not
// the XML, says whether a section or a slice is read. In the labeled and
// the definitions forms (plan step 9, ADR 0017) only a <DIV8
// TYPE="SECTION"> is read, and its tree interprets nothing; in the
// comments form, against a section's tree, only a <DIV9 TYPE="APPENDIX">,
// and its tree interprets exactly that section. Each kind is tried with
// DIV8 and DIV9, each in lower case too, paired with TYPE SECTION and
// APPENDIX, each in
// lower case too (round 4, N1) and, in upper case, with one space before
// it or one after it (round 5, S2). A pairing that isn't the kind's own is
// refused around each kind's content, by the message that names the root
// wanted; the kind's own is read around its own content.
func TestTheCallerSaysWhichKindIsRead(t *testing.T) {
	const (
		sectionBody     = `<HEAD>Head.</HEAD><P>(a) Text.</P>`
		appendixBody    = `<HEAD>Head.</HEAD><HD2>§ 1024.41—Head</HD2><P><I>41(a) Head.</I></P><P>1. Text.</P>`
		definitionsBody = `<HEAD>Head.</HEAD><P>For purposes of this subpart:</P><P><I>Day</I> means calendar day.</P>`
	)
	root := func(name, typ, body string) []byte {
		return doc("<" + name + ` N="Supplement I to Part 1024" TYPE="` + typ + `">` + body + "</" + name + ">")
	}
	on, err := parse.Parse(doc(`<DIV8 N="1024.41" TYPE="SECTION">` + sectionBody + "</DIV8>"))
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []struct {
		name, root, typ, interprets string
		as                          parse.As
	}{
		{"a section", "DIV8", "SECTION", "", parse.As{}},
		{"a definitions section", "DIV8", "SECTION", "", parse.As{Form: parse.Definitions}},
		{"a slice", "DIV9", "APPENDIX", "1024.41", parse.As{Form: parse.Comments, On: on}},
	} {
		for _, name := range []string{"DIV8", "DIV9", "div8", "div9"} {
			for _, typ := range []string{"SECTION", "APPENDIX", "section", "appendix", " SECTION", "SECTION ", " APPENDIX", "APPENDIX "} {
				for content, body := range map[string]string{"a section": sectionBody, "a slice": appendixBody, "a definitions section": definitionsBody} {
					tree, err := parse.ParseAs(root(name, typ, body), kind.as)
					what := fmt.Sprintf("<%s TYPE=%q> holding %s, read as %s", name, typ, content, kind.name)
					if name != kind.root || typ != kind.typ {
						want := fmt.Sprintf("parse: line 2, column 1: malformed: the root element is not <%s TYPE=%q>", kind.root, kind.typ)
						if err == nil || err.Error() != want {
							t.Errorf("%s: %v, want %s", what, err, want)
						}
						continue
					}
					if content != kind.name {
						continue // its own kind's root: the content decides, as elsewhere
					}
					if err != nil || tree.Section != "Supplement I to Part 1024" || tree.Interprets != kind.interprets {
						t.Errorf("%s: %+v, %v; want it read, interpreting %q", what, tree, err, kind.interprets)
					}
				}
			}
		}
	}
}

// TestMessagesNameTheRootElement (PR #13's round 4, N5): the ten messages
// here, for each kind, name the element that kind is read from, "the
// section element" or "the appendix element": three for what is before it
// (one "text outside" it, a byte order mark), five for what is wrong with
// it or directly in it, and two for what is after it. The section's are as
// before plan step 8, and a definitions section's are a section's (plan
// step 9, ADR 0017).
func TestMessagesNameTheRootElement(t *testing.T) {
	const (
		sectionBody     = `<HEAD>Head.</HEAD><P>(a) Text.</P>`
		appendixBody    = `<HEAD>Head.</HEAD><HD2>§ 1024.41—Head</HD2><P><I>41(a) Head.</I></P><P>1. Text.</P>`
		definitionsBody = `<HEAD>Head.</HEAD><P>For purposes of this subpart:</P><P><I>Day</I> means calendar day.</P>`
	)
	on, err := parse.Parse(doc(`<DIV8 N="1024.41" TYPE="SECTION">` + sectionBody + "</DIV8>"))
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []struct {
		element, open, noN, body, end string
		as                            parse.As
	}{
		{"the section element", `<DIV8 N="1024.41" TYPE="SECTION">`, `<DIV8 TYPE="SECTION">`, sectionBody, "</DIV8>", parse.As{}},
		{"the section element", `<DIV8 N="1024.31" TYPE="SECTION">`, `<DIV8 TYPE="SECTION">`, definitionsBody, "</DIV8>", parse.As{Form: parse.Definitions}},
		{"the appendix element", `<DIV9 N="Supplement I to Part 1024" TYPE="APPENDIX">`, `<DIV9 TYPE="APPENDIX">`, appendixBody, "</DIV9>", parse.As{Form: parse.Comments, On: on}},
	} {
		root := kind.open + kind.body + kind.end
		if _, err := parse.ParseAs(doc(root), kind.as); err != nil {
			t.Fatalf("%s: %v, want the control read", kind.element, err)
		}
		in := fmt.Sprintf("line 2, column %d", len(kind.open)+1)
		after := fmt.Sprintf("line 2, column %d", len(root)+1)
		for _, tc := range []struct{ at, msg, xml string }{
			{"line 2, column 1", "unexpected processing instruction before " + kind.element, decl + "<?pi x?>" + root},
			{"line 2, column 1", "unexpected comment before " + kind.element, decl + "<!-- c -->" + root},
			{"line 1, column 1", "text outside " + kind.element, "\xef\xbb\xbf" + decl + root},
			{after, "content after " + kind.element, decl + root + "<?pi x?>"},
			{after, "content after " + kind.element, decl + root + "<!-- c -->"},
			{"line 2, column 1", kind.element + " has no N attribute", decl + kind.noN + kind.body + kind.end},
			{"line 2, column 1", kind.element + " has no <HEAD>", decl + kind.open + kind.end},
			{in, "text directly in " + kind.element, decl + kind.open + "x" + kind.body + kind.end},
			{in, "unexpected <FP> in " + kind.element, decl + kind.open + "<FP>x</FP>" + kind.body + kind.end},
			{in, "unexpected comment in " + kind.element, decl + kind.open + "<!-- c -->" + kind.body + kind.end},
		} {
			want := "parse: " + tc.at + ": malformed: " + tc.msg
			if _, err := parse.ParseAs([]byte(tc.xml), kind.as); err == nil || err.Error() != want {
				t.Errorf("%v, want %s", err, want)
			}
		}
	}
}

// TestOpensComments: the heading that opens a section's comments, as eCFR
// and govinfo write it, and with the minus sign U+2212, a dash too by ADR
// 0012's rule (round 5's addendum); and headings that don't open them.
func TestOpensComments(t *testing.T) {
	for _, tc := range []struct {
		text, section string
		want          bool
	}{
		{"§ 1024.41—Loss Mitigation Procedures", "1024.41", true},
		{"§ 1024.41—Loss Mitigation Procedures", "1024.41", true},
		{"§ 1024.41—Loss Mitigation Procedures\n", "1024.41", true},
		{"Section 1024.38—General servicing policies, procedures, and requirements.", "1024.38", true},
		{"Section 1024.5 Coverage of RESPA", "1024.5", true},
		{"§ 1024.41−Loss Mitigation Procedures", "1024.41", true}, // the minus sign U+2212
		{"§ 1024.410—Other", "1024.41", false},
		{"§ 1024.41—Loss Mitigation Procedures", "1024.4", false},
		{"§1024.41—Loss Mitigation Procedures", "1024.41", false},
		{"§  1024.41—Loss Mitigation Procedures", "1024.41", false},       // two spaces (round 3, §2)
		{"§ 1024.41\xc2\xa0Loss Mitigation Procedures", "1024.41", false}, // a no-break space (U+00A0) after the number
		{"41(b) Receipt of a loss mitigation application.", "1024.41", false},
		{"Appendix MS to Part 1024—Mortgage Servicing Model Forms and Clauses", "1024.41", false},
	} {
		if got := parse.OpensComments(tc.text, tc.section); got != tc.want {
			t.Errorf("OpensComments(%q, %q) = %v, want %v", tc.text, tc.section, got, tc.want)
		}
	}
}
