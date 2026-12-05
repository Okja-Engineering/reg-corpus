// The bounds of Supplement I's 41() slice and the rules read inside it
// (plan step 8, ADR 0016; PR #13's round 1, §1 to §4): fixtures made from
// the stored appendix with one change each, which fail with their reason,
// label and location (sliceFixtures), are read with the stored slice's
// nodes (TestSliceEndsWhereOtherCommentsOpen,
// TestWhatIsNotRefusedOutsideTheSlice), or change only what closes the
// opening heading (TestClosingLayoutIsALiteralLF). The location a
// failing fixture expects is where its marker starts in the fixture's XML,
// found here, not by the parser. TestASectionHeadHasNoClosingLayout changes
// the stored 1024.41 instead, and TestEndsComments and TestNamesSection
// read heading texts.
package parse_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// at is where marker starts in data, which holds it exactly once: its line,
// a line ending at a LF, a CR LF or a lone CR, and its column in bytes,
// from 1.
func at(t *testing.T, data []byte, marker string) (line, column int) {
	t.Helper()
	if n := bytes.Count(data, []byte(marker)); n != 1 {
		t.Fatalf("the fixture holds %q %d times, want once", marker, n)
	}
	off := bytes.Index(data, []byte(marker))
	line, start := 1, 0
	for i, c := range data[:off] {
		if c == '\n' || c == '\r' && (i+1 == len(data) || data[i+1] != '\n') {
			line, start = line+1, i+1
		}
	}
	return line, off - start + 1
}

// fixture is the stored appendix with old, which it holds once, made new.
func fixture(t *testing.T, raw []byte, old, new string) []byte {
	t.Helper()
	if bytes.Count(raw, []byte(old)) != 1 {
		t.Fatalf("%q is not in the stored XML exactly once", old)
	}
	return bytes.Replace(raw, []byte(old), []byte(new), 1)
}

// sliceJSON is a tree as compact JSON, to compare two trees: not
// tree.json's bytes, which internal/anchors writes indented, HTML's
// characters unescaped, and with each anchor's sha256.
func sliceJSON(t *testing.T, tree *parse.Tree) string {
	t.Helper()
	b, err := json.Marshal(tree)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Text of the stored appendix the fixtures change: whole elements, but for
// comment1 and subItemII, which are the starts of theirs.
const (
	opener     = "<HD2>§ 1024.41—Loss Mitigation Procedures\n</HD2>"
	appendixMS = "<HD1>Appendix MS to Part 1024—Mortgage Servicing Model Forms and Clauses\n</HD1>\n"
	intro      = "<HD2>Introduction\n</HD2>\n"
	headingG   = "<P><I>41(g) Prohibition on foreclosure sale.</I></P>\n"
	heading2i  = "<P><I>41(b)(2)(i) Requirements.</I></P>"
	comment1   = "<P>1. <I>Successors in interest.</I> i. If a servicer receives"
	subItemII  = "<P>ii. If a servicer receives a loss mitigation application from a potential successor in interest and elects"
)

// sliceFixtures fail: each with its reason, its label and the location of
// its marker.
var sliceFixtures = []struct {
	name, old, new string
	reason         parse.Reason
	label          string
	marker         string // where the error points, in the fixture
	detail         string // part of the message
}{
	// §1: a heading element inside the slice that opens the comments on no
	// other section of part 1024 and on no appendix fails; it never ends
	// the slice.
	{"an HD3 inside the slice", headingG, "<HD3>41(g) Prohibition on foreclosure sale.\n</HD3>\n",
		parse.Malformed, "", "<HD3>41(g)", "a heading element inside the comments on 1024.41"},
	{"an HD2 Paragraph 41(g) inside the slice", headingG, "<HD2>Paragraph 41(g).\n</HD2>\n" + headingG,
		parse.Malformed, "", "<HD2>Paragraph 41(g)", "a heading element inside the comments on 1024.41"},
	// Round 2, §1: a heading naming the sliced section itself opens no
	// other section's comments, so it fails rather than ending the slice.
	{"an HD3 § 1024.41(k)(5) inside the slice", headingG, "<HD3>§ 1024.41(k)(5) continued\n</HD3>\n" + headingG,
		parse.Malformed, "", "<HD3>§ 1024.41(k)(5)", "a heading element inside the comments on 1024.41"},
	{"an HD2 Section 1024.41, continued inside the slice", headingG, "<HD2>Section 1024.41, continued\n</HD2>\n" + headingG,
		parse.Malformed, "", "<HD2>Section 1024.41, continued", "a heading element inside the comments on 1024.41"},
	{"an HD3 bare § 1024.41 inside the slice", headingG, "<HD3>§ 1024.41\n</HD3>\n" + headingG,
		parse.Malformed, "", "<HD3>§ 1024.41\n", "a heading element inside the comments on 1024.41"},
	// Round 2, §3 (X1, X2): near-misses of an opener fail inside the slice.
	{"an HD2 §1024.42 with no space inside the slice", headingG, "<HD2>§1024.42—Another Section\n</HD2>\n" + headingG,
		parse.Malformed, "", "<HD2>§1024.42", "a heading element inside the comments on 1024.41"},
	{"an HD2 Section1024.42 with no space inside the slice", headingG, "<HD2>Section1024.42 Another section.\n</HD2>\n" + headingG,
		parse.Malformed, "", "<HD2>Section1024.42", "a heading element inside the comments on 1024.41"},
	{"an HD1 AppendixMS with no space inside the slice", headingG, "<HD1>AppendixMS to Part 1024\n</HD1>\n" + headingG,
		parse.Malformed, "", "<HD1>AppendixMS", "a heading element inside the comments on 1024.41"},
	{"an HD3 § 41(g) inside the slice", headingG, "<HD3>§ 41(g)\n</HD3>\n" + headingG,
		parse.Malformed, "", "<HD3>§ 41(g)", "a heading element inside the comments on 1024.41"},
	// Round 2, §2: a 41() heading written as a heading element outside the
	// slice is refused too, after it and before it.
	{"an HD3 41() heading after Appendix MS opens", appendixMS, appendixMS + "<HD3>41(l) Another paragraph.\n</HD3>\n",
		parse.Malformed, "", "<HD3>41(l)", "outside the comments on 1024.41"},
	{"an HD3 Paragraph 41() heading before the slice", intro, intro + "<HD3>Paragraph 41(b)(1).\n</HD3>\n",
		parse.Malformed, "", "<HD3>Paragraph 41(b)(1)", "outside the comments on 1024.41"},
	{"an HD3 41() heading as the last block", `<CITA TYPE="N">`, "<HD3>41(l) Another paragraph.\n</HD3>\n" + `<CITA TYPE="N">`,
		parse.Malformed, "", "<HD3>41(l)", "a comment heading outside the comments on 1024.41"},
	// §1: a <P> in the form of a 41() comment heading is refused outside
	// the slice, after it and before it.
	{"a 41() heading after Appendix MS opens", appendixMS, appendixMS + "<P><I>41(l) Another paragraph.</I></P>\n",
		parse.Malformed, "", "<P><I>41(l)", "outside the comments on 1024.41"},
	{"a Paragraph 41() heading before the slice", intro, intro + "<P><I>Paragraph 41(b)(1).</I></P>\n",
		parse.Malformed, "", "<P><I>Paragraph 41(b)(1)", "outside the comments on 1024.41"},
	// Round 6, 1a: a heading element outside the slice whose text starts by
	// naming 1024.41 is refused, whatever follows the number but a letter
	// or a digit, after the slice and before it, at each level.
	{"an HD2 § 1024.41(k)(5) continued after the slice", appendixMS, appendixMS + "<HD2>§ 1024.41(k)(5) continued\n</HD2>\n<P>2. Another comment.</P>\n",
		parse.Malformed, "", "<HD2>§ 1024.41(k)(5)", `a heading element outside the comments on 1024.41, "§ 1024.41(k)(5) continued", names 1024.41`},
	{"an HD3 Section 1024.41, continued after the slice", appendixMS, appendixMS + "<HD3>Section 1024.41, continued\n</HD3>\n<P>2. Another comment.</P>\n",
		parse.Malformed, "", "<HD3>Section 1024.41, continued", `a heading element outside the comments on 1024.41, "Section 1024.41, continued", names 1024.41`},
	{"an HD1 bare § 1024.41 after the slice", appendixMS, appendixMS + "<HD1>§ 1024.41\n</HD1>\n<P>2. Another comment.</P>\n",
		parse.Malformed, "", "<HD1>§ 1024.41\n", `a heading element outside the comments on 1024.41, "§ 1024.41", names 1024.41`},
	{"an HD3 § 1024.41(k)(5) continued before the slice", intro, intro + "<HD3>§ 1024.41(k)(5) continued\n</HD3>\n<P>2. Another comment.</P>\n",
		parse.Malformed, "", "<HD3>§ 1024.41(k)(5)", `a heading element outside the comments on 1024.41, "§ 1024.41(k)(5) continued", names 1024.41`},
	{"an HD1 Section 1024.41, continued before the slice", intro, intro + "<HD1>Section 1024.41, continued\n</HD1>\n<P>2. Another comment.</P>\n",
		parse.Malformed, "", "<HD1>Section 1024.41, continued", `a heading element outside the comments on 1024.41, "Section 1024.41, continued", names 1024.41`},
	{"an HD2 bare § 1024.41 before the slice", intro, intro + "<HD2>§ 1024.41\n</HD2>\n<P>2. Another comment.</P>\n",
		parse.Malformed, "", "<HD2>§ 1024.41\n", `a heading element outside the comments on 1024.41, "§ 1024.41", names 1024.41`},
	{"an HD2 § 1024.41(k)(5) continued as the first block", intro, "<HD2>§ 1024.41(k)(5) continued\n</HD2>\n" + intro,
		parse.Malformed, "", "<HD2>§ 1024.41(k)(5)", `a heading element outside the comments on 1024.41, "§ 1024.41(k)(5) continued", names 1024.41`},
	// Round 7, S2: as the appendix's last block too (its CITA isn't one).
	{"an HD2 § 1024.41(k)(5) continued as the last block", `<CITA TYPE="N">`, "<HD2>§ 1024.41(k)(5) continued\n</HD2>\n" + `<CITA TYPE="N">`,
		parse.Malformed, "", "<HD2>§ 1024.41(k)(5)", `a heading element outside the comments on 1024.41, "§ 1024.41(k)(5) continued", names 1024.41`},
	// A second heading opens the comments on 1024.41 (CM19).
	{"a second opening heading", appendixMS, appendixMS + "<HD2>§ 1024.41—Loss Mitigation Procedures, again\n</HD2>\n",
		parse.Malformed, "", "<HD2>§ 1024.41—Loss Mitigation Procedures, again", "a second heading opens the comments on 1024.41"},
	{"a second opening heading as the last block", `<CITA TYPE="N">`, "<HD2>§ 1024.41—Loss Mitigation Procedures, again\n</HD2>\n" + `<CITA TYPE="N">`,
		parse.Malformed, "", "<HD2>§ 1024.41—Loss Mitigation Procedures, again", "a second heading opens the comments on 1024.41"},
	// A heading element carries no attribute (CM20).
	{"an attribute on an HD1", "<HD1>Appendix MS to Part 1024—", "<HD1 SOURCE=\"HD1\">Appendix MS to Part 1024—",
		parse.Malformed, "", "<HD1 SOURCE", "unexpected attribute"},
	// §3: decision 12's third position: a sub-item counts right after a
	// comment number, so the next <P>'s "i." repeats it.
	{"a sub-item right after a comment number", "<P>4. Although a servicer", "<P>4. i. Although a servicer",
		parse.Repeated, "i.", "i. A servicer requires additional", "it repeats 41(b)(1)-4.i"},
	// §4: a sub-item number is not italic (CM7).
	{"an italic sub-item number", subItemII, strings.Replace(subItemII, "<P>ii.", "<P><I>ii.</I>", 1),
		parse.Unplaceable, "ii.", "ii.</I> If a servicer", "a sub-item number is not italic"},
	// A comment number has no leading zero (CM8).
	{"a comment number with a leading zero", "<P>1. <I>Foreclosure sale not scheduled.</I> For purposes", "<P>01. <I>Foreclosure sale not scheduled.</I> For purposes",
		parse.Unplaceable, "01.", "01. <I>Foreclosure", "a comment number with a leading zero"},
	// A comment heading is one <I> holding the whole <P> (CM9, CM10).
	{"a comment heading partly italic", heading2i, "<P><I>41(b)(2)(i)</I> Requirements.</P>",
		parse.Malformed, "", " Requirements.</P>", "a comment heading is one <I> element holding the whole paragraph"},
	{"a comment heading in two <I>s", heading2i, "<P><I>41(b)(2)(i)</I><I> Requirements.</I></P>",
		parse.Malformed, "", "<I> Requirements.</I>", "a comment heading is one <I> element holding the whole paragraph"},
	// An italic number counts only at the start of its <P> (CM11).
	{"an italic sub-item number after a heading", comment1, strings.Replace(comment1, "</I> i. ", "</I> <I>i.</I> ", 1),
		parse.Unplaceable, "i.", "i.</I> If a servicer", "an italic comment number is read only at the start of a paragraph"},
	// An italic comment number's heading follows one space, not two (CM17).
	{"two spaces after an italic comment number", "<P><I>2. Servicer discretion.</I>", "<P><I>2.  Servicer discretion.</I>",
		parse.Malformed, "", "  Servicer discretion.</I>", "is followed by one space and its heading"},
	// The first sub-item under a comment is i. (CM22).
	{"a first sub-item ii.", comment1, strings.Replace(comment1, "</I> i. ", "</I> ii. ", 1),
		parse.Skipped, "ii.", "ii. If a servicer receives a loss mitigation application from a potential successor in interest before", "the first subitem label under 41(b)-1 is i."},
	// A sub-item repeated is Repeated (CM23).
	{"a repeated sub-item", subItemII, strings.Replace(subItemII, "<P>ii.", "<P>i.", 1),
		parse.Repeated, "i.", "i. If a servicer receives a loss mitigation application from a potential successor in interest and elects", "it repeats 41(b)-1.i"},
}

func TestSliceFixturesFail(t *testing.T) {
	raw := readSupp(t)
	for _, c := range sliceFixtures {
		t.Run(c.name, func(t *testing.T) {
			data := fixture(t, raw, c.old, c.new)
			line, column := at(t, data, c.marker)
			tree, err := parseSupp(t, data)
			if err == nil {
				t.Fatalf("ParseAs succeeded with %d headings, want a %s error at %d:%d", len(tree.Children), c.reason, line, column)
			}
			var pe *parse.Error
			if !errors.As(err, &pe) {
				t.Fatalf("error %v is not a *parse.Error", err)
			}
			if pe.Reason != c.reason || pe.Label != c.label || pe.Line != line || pe.Column != column || !strings.Contains(err.Error(), c.detail) {
				t.Errorf("error = %s %q at %d:%d (%v), want %s %q at %d:%d, saying %q",
					pe.Reason, pe.Label, pe.Line, pe.Column, err, c.reason, c.label, line, column, c.detail)
			}
		})
	}
}

// TestSliceEndsWhereOtherCommentsOpen: the slice ends at the next heading
// element that opens the comments on another section of part 1024 or on
// an appendix, at any level: an HD1 "Appendix …" (the stored file), or
// here an HD2 "§ 1024.42…", an HD3 "Section 1024.42…" or an HD2
// "Appendix …", each with the stored slice. And an em dash ends a
// comment's italic heading as a space does, so the sub-item right after
// it counts (decision 12; CM16).
func TestSliceEndsWhereOtherCommentsOpen(t *testing.T) {
	raw := readSupp(t)
	whole, err := parseSupp(t, raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, old, new string }{
		{"an HD2 § 1024.42", appendixMS, "<HD2>§ 1024.42—Another Section\n</HD2>\n"},
		{"an HD3 Section 1024.42", appendixMS, "<HD3>Section 1024.42 Another section.\n</HD3>\n"},
		{"an HD2 Appendix", appendixMS, "<HD2>Appendix MT to Part 1024—Another Appendix\n</HD2>\n"},
		{"an em dash before an inline sub-item", comment1, strings.Replace(comment1, "</I> i. ", "</I>—i. ", 1)},
	} {
		t.Run(c.name, func(t *testing.T) {
			tree, err := parseSupp(t, fixture(t, raw, c.old, c.new))
			if err != nil {
				t.Fatal(err)
			}
			if got := sliceOf(tree); strings.Join(got, "\n") != strings.Join(wantSlice, "\n") {
				t.Errorf("nodes (%d) =\n%s\nwant (%d)\n%s", len(got), strings.Join(got, "\n"), len(wantSlice), strings.Join(wantSlice, "\n"))
			}
			if c.old == appendixMS && sliceJSON(t, tree) != sliceJSON(t, whole) {
				t.Errorf("the slice differs from the stored one")
			}
		})
	}
}

// TestWhatIsNotRefusedOutsideTheSlice (round 6, 1a): a heading element
// naming a longer number than 1024.41 is not refused, before the slice or
// after it, at each level, and the slice is the stored one. The rule is for
// heading elements alone, so a <P> that names 1024.41 is not refused
// either, nor is a <P> in a form of a comment heading that the parser
// doesn't look for. These and the comment after each are neither read nor
// refused (ADR 0016, Consequences).
func TestWhatIsNotRefusedOutsideTheSlice(t *testing.T) {
	raw := readSupp(t)
	whole, err := parseSupp(t, raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range []string{
		"<HD1>§ 1024.410\n</HD1>\n",
		"<HD2>§ 1024.410(a) continued\n</HD2>\n",
		"<HD3>Section 1024.410, continued\n</HD3>\n",
		"<HD1>Section 1024.41a, continued\n</HD1>\n",
		"<HD2>§ 1024.41a\n</HD2>\n",
		"<HD3>§ 1024.41a(b) continued\n</HD3>\n",
		"<P>§ 1024.41(k)(5) continued</P>\n",
		"<P><I>§ 41(k)(5).</I></P>\n",
		"<P><I>Paragraphs 41(k)(4) and (5).</I></P>\n",
	} {
		for where, at := range map[string]string{"after": appendixMS, "before": intro} {
			t.Run(where+" "+block, func(t *testing.T) {
				tree, err := parseSupp(t, fixture(t, raw, at, at+block+"<P>2. Another comment.</P>\n"))
				if err != nil {
					t.Fatal(err)
				}
				if sliceJSON(t, tree) != sliceJSON(t, whole) {
					t.Errorf("the slice differs from the stored one")
				}
			})
		}
	}
}

// TestEndsComments (round 2, §1): a heading element ends the comments on
// a section only when it opens another section's of the same part, in
// OpensComments' shape, or an appendix's ("Appendix", White_Space and a
// name); a heading naming the section itself, a near-miss, or anything
// else ends nothing.
func TestEndsComments(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"§ 1024.42—Another Section", true},
		{"§ 1024.42—Another Section", true},
		{"Section 1024.5 Coverage of RESPA", true},
		{"Section 1024.38—General servicing policies, procedures, and requirements.", true},
		{"Appendix MS to Part 1024—Mortgage Servicing Model Forms and Clauses", true},
		{"Appendix MS-3—Model Force-Placed Insurance Notice Forms", true},
		{"§ 1024.41—Loss Mitigation Procedures", false},
		{"§ 1024.41(k)(5) continued", false},
		{"Section 1024.41, continued", false},
		{"§ 1024.41", false},
		{"§ 1024.42", false},
		{"§1024.42—Another Section", false},
		{"Section1024.42 Another section.", false},
		{"AppendixMS to Part 1024", false},
		{"Appendix ", false},
		{"§ 41(g)", false},
		{"§ 1026.42—Another Part", false},
		{"Subpart D—Something", false},
		{"Sec. 1024.42 Something", false},
		{"§§ 1024.42–1024.43", false},
		{"Supplement II", false},
		{"Paragraph 41(g).", false},
		// Round 3, §2: the rules the round-2 confirm's mutants M1, M5, M6,
		// M7 and M16 change.
		{"§ 1024.42—Relation to § 1024.41", true},    // M1: what it opens decides, not what it names
		{"§ 1024.42\xc2\xa0Another Section", false},  // M5: a no-break space (U+00A0) after the number
		{"§  1024.42—Another Section", false},        // M6: two White_Space characters after "§"
		{"Section  1024.42 Another section.", false}, // M6: and after "Section"
		{"Appendix 1 to Part 1024", true},            // M7: a name that starts with a digit
		{"§ 10245.1—Another Part", false},            // M16: the part is all that comes before the dot
		// Round 5's addendum: the minus sign U+2212 is a dash too, by ADR
		// 0012's rule.
		{"§ 1024.42−Another Section", true},
	} {
		if got := parse.EndsComments(tc.text, "1024.41"); got != tc.want {
			t.Errorf("EndsComments(%q, 1024.41) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

// TestNamesSection (round 7, S1): a heading element's text names 1024.41
// when it starts with "§" or "Section", one White_Space character and
// 1024.41, with no letter or digit, ASCII or not, right after it. With a
// dash or a space there, it opens the comments too (OpensComments).
func TestNamesSection(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"§ 1024.41", true},
		{"§ 1024.41(k)(5) continued", true},
		{"Section 1024.41, continued", true},
		{"§ 1024.41.", true},
		{"Section 1024.41: continued", true},
		{"§ 1024.41; continued", true},
		{"Section 1024.41/1024.42", true},
		{"§ 1024.41\xc2\xa0continued", true}, // a no-break space (U+00A0)
		{"§ 1024.41—Loss Mitigation Procedures", true},
		{"Section 1024.41 Loss mitigation procedures.", true},
		{"§\xe2\x80\x891024.41(k)(5) continued", true}, // a thin space (U+2009) after "§"
		{"§\xc2\xa01024.41(k)(5) continued", true},     // a no-break space (U+00A0) after "§"
		{"§ 1024.41[k] continued", true},
		{"§ 1024.41\xc2\xbd", true}, // ½ (U+00BD), a number but not a digit
		{"§ 1024.41\xcc\x81", true}, // U+0301, a combining mark
		{"§ 1024.410", false},
		{"§ 1024.41a", false},
		{"Section 1024.41A", false},
		{"§ 1024.41\xc3\xa9", false},       // é (U+00E9), a letter
		{"§ 1024.41\xce\xb1", false},       // α (U+03B1), a letter
		{"Section 1024.41\xd9\xa0", false}, // U+0660, a digit
		{" § 1024.41(k)(5) continued", false},
		{"§-1024.41(k)(5) continued", false},
		{"§  1024.41(k)(5) continued", false},
		{"Section  1024.41, continued", false},
		{"§1024.41(k)(5) continued", false},
		{"Section1024.41, continued", false},
		{"§ 1024.42(a) continued", false},
		{"Section 1026.41, continued", false},
	} {
		if got := parse.NamesSection(tc.text, "1024.41"); got != tc.want {
			t.Errorf("NamesSection(%q, 1024.41) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

// TestClosingLayoutIsALiteralLF: what closes the heading element that
// opens the slice is layout only when it is a LF written as itself and up
// to 12 spaces (the owner's Q7 call; PR #13's round 1, §2): a thirteenth
// space is text, kept; a CR, alone or before the LF, and a LF written as a
// character reference are kept, for text.md to refuse.
func TestClosingLayoutIsALiteralLF(t *testing.T) {
	raw := readSupp(t)
	const heading = "§ 1024.41—Loss Mitigation Procedures"
	for _, c := range []struct{ name, closing, want string }{
		{"LF", "\n", heading},
		{"LF and 12 spaces", "\n" + strings.Repeat(" ", 12), heading},
		{"LF and 13 spaces", "\n" + strings.Repeat(" ", 13), heading + " "},
		{"CR LF", "\r\n", heading + "\n"},
		{"a lone CR", "\r", heading + "\n"},
		{"a LF as a reference", "&#10;", heading + "\n"},
		{"a space and LF", " \n", heading + " "},
	} {
		t.Run(c.name, func(t *testing.T) {
			tree, err := parseSupp(t, fixture(t, raw, opener, "<HD2>"+heading+c.closing+"</HD2>"))
			if err != nil {
				t.Fatal(err)
			}
			if tree.Heading != c.want {
				t.Errorf("heading = %q, want %q", tree.Heading, c.want)
			}
		})
	}
}

// TestASectionHeadHasNoClosingLayout: the owner's Q7 call is Supplement
// I's heading elements' only; a section's HEAD keeps a line break that
// closes it, for text.md to refuse, as before plan step 8.
func TestASectionHeadHasNoClosingLayout(t *testing.T) {
	const head = "<HEAD>§ 1024.41 Loss mitigation procedures.</HEAD>"
	raw := readRaw(t)
	for _, closing := range []string{"\n", "\n" + strings.Repeat(" ", 12)} {
		tree, err := parse.Parse(fixture(t, raw, head, strings.Replace(head, "</HEAD>", closing+"</HEAD>", 1)))
		if err != nil {
			t.Fatal(err)
		}
		if want := "§ 1024.41 Loss mitigation procedures." + closing; tree.Heading != want {
			t.Errorf("heading = %q, want %q", tree.Heading, want)
		}
	}
}
