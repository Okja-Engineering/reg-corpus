// Tests for reading govinfo's granule of Supplement I to Part 1024 (R1;
// plan step 8, ADR 0016: the owner's F1, "Everything, incl. govinfo"; the
// chief of staff's F12): its path, the comments on 1024.41 it gives, which
// hash to supplement-i/41's sha256_text, and the granules it refuses.
package govinfo_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/govinfo"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// The committed granule: govinfo's CFR 2026 edition of Supplement I to
// Part 1024, as govinfo served it on 2026-11-29 at SupplementIPath and
// regcorpus fetch --verify supplement-i/41 kept it in .cache/.
const (
	granuleSupp       = "testdata/CFR-2026-title12-vol8-part1024-appI.xml"
	granuleSuppSHA256 = "143f69a117d7bce9f392e22ef671570e25bed335b3c89fbf2e56a5abfbfc22d4"
	// suppText is supplement-i/41's sha256_text, derived from eCFR's XML by
	// internal/parse: govinfo's slice, read by this package, hashes to it.
	suppText = "b106fe3191f4f2883af4edd2c748f7c81aeae79cef22b9315d9e6f5430246628"
)

func TestSupplementIPath(t *testing.T) {
	const want = "/content/pkg/CFR-2026-title12-vol8/xml/CFR-2026-title12-vol8-part1024-appI.xml"
	if got := govinfo.SupplementIPath("12", "1024", "2026"); got != want {
		t.Errorf("SupplementIPath = %q, want %q", got, want)
	}
	if govinfo.Volume != "8" || govinfo.Indent != parse.LayoutIndent {
		t.Errorf("Volume %q, Indent %d; want 8 and parse.LayoutIndent", govinfo.Volume, govinfo.Indent)
	}
}

// TestTheCommittedSupplementGranuleGivesSHA256Text: the comments on
// 1024.41 in govinfo's granule, sliced from the HD that opens them to the
// next HD, are 123 paragraphs under "§", a thin space and "1024.41—Loss
// Mitigation Procedures", the comment headings among them, each <E>'s
// text in place, each PRTPAGE dropped, the layout deleted; joined and
// normalized as sha256_text's are, they give supplement-i/41's committed
// sha256_text.
func TestTheCommittedSupplementGranuleGivesSHA256Text(t *testing.T) {
	b := read(t, granuleSupp)
	if h := l0.SHA256Hex(b); h != granuleSuppSHA256 {
		t.Fatalf("%s has sha256 %s, want %s, govinfo's bytes", granuleSupp, h, granuleSuppSHA256)
	}
	s, err := govinfo.ReadComments(b, "1024.41", govinfo.EditionDate)
	if err != nil {
		t.Fatal(err)
	}
	heading := "§" + string(rune(0x2009)) + "1024.41—Loss Mitigation Procedures"
	if s.Date != "2026-01-01" || s.Heading != heading || len(s.Paragraphs) != 123 {
		t.Fatalf("Date %q, Heading %q, %d paragraphs; want 2026-01-01, %q, 123", s.Date, s.Heading, len(s.Paragraphs), heading)
	}
	if got := sectionText(t, s); got != suppText {
		t.Errorf("sha256 of the comments' text = %s, want %s", got, suppText)
	}
	m, err := meta.Parse(read(t, "../../sources/ecfr/title-12/supplement-i/41/meta.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(m.SHA256Text) != suppText {
		t.Errorf("supplement-i/41's committed sha256_text %s, want %s", m.SHA256Text, suppText)
	}
	for i, want := range map[int]string{
		0:   "41(b) Receipt of a loss mitigation application.",
		1:   "1. Successors in interest. i. If a servicer receives",
		19:  "Paragraph 41(b)(2)(i)(B).",
		122: "1. Obtaining evidence of borrower acceptance.",
	} {
		if !strings.HasPrefix(s.Paragraphs[i], want) {
			t.Errorf("paragraph %d = %.120q, want it to start %q", i+1, s.Paragraphs[i], want)
		}
	}
	for i, p := range s.Paragraphs {
		if strings.Contains(p, "\n") || strings.Contains(p, "  ") || strings.HasPrefix(p, " ") || strings.HasSuffix(p, " ") {
			t.Errorf("paragraph %d keeps layout: %.80q", i+1, p)
		}
	}
	// A section's granule is not Supplement I's, nor Supplement I's a
	// section's.
	if _, err := govinfo.Read(b, "1024.41", govinfo.EditionDate); !errors.Is(err, govinfo.ErrNotGranule) {
		t.Errorf("Read(Supplement I) = %v; want ErrNotGranule", err)
	}
	if _, err := govinfo.ReadComments(read(t, granule41), "1024.41", govinfo.EditionDate); !errors.Is(err, govinfo.ErrNotGranule) {
		t.Errorf("ReadComments(1024.41's granule) = %v; want ErrNotGranule", err)
	}
}

// TestReadCommentsRefusesWhatIsNotSupplementI: the committed granule with
// one change each is refused, never read past: a form the grammar doesn't
// read, another volume, part or edition, another appendix (its EAR), and
// no HD, or two, opening the comments on 1024.41, or none of its <P>s.
func TestReadCommentsRefusesWhatIsNotSupplementI(t *testing.T) {
	ok := string(read(t, granuleSupp))
	opens := "<HD SOURCE=\"HD2\">§" + string(rune(0x2009)) + "1024.41—Loss Mitigation Procedures</HD>"
	if strings.Count(ok, opens) != 1 {
		t.Fatalf("the committed granule holds %q %d times, want once", opens, strings.Count(ok, opens))
	}
	for _, tc := range []struct {
		name, old, new string
		want           error
	}{
		{"another volume", "<VOL>8</VOL>", "<VOL>7</VOL>", govinfo.ErrNotGranule},
		{"another part", `HEADING="PART 1024"`, `HEADING="PART 1026"`, govinfo.ErrNotGranule},
		{"another edition", "<DATE>2026-01-01</DATE>", "<DATE>2025-01-01</DATE>", govinfo.ErrOtherEdition},
		{"another appendix", "<EAR>Pt. 1024, Supp. I</EAR>", "<EAR>Pt. 1026, Supp. I</EAR>", govinfo.ErrOtherSection},
		{"no HD opens the comments", opens, strings.Replace(opens, "1024.41", "1024.42", 1), govinfo.ErrOtherSection},
		{"two HDs open the comments", opens, opens + "\n" + opens, govinfo.ErrOtherSection},
		{"two HDs open the comments, one the last block", "<CITA>", opens + "\n<CITA>", govinfo.ErrOtherSection},
		{"no <P> in the comments", opens, opens + "\n<HD SOURCE=\"HD1\">Appendix X</HD>", govinfo.ErrNotGranule},
		{"a SECTION in place of the APPENDIX", "<APPENDIX>", "<SECTION>", govinfo.ErrNotGranule},
		{"an unknown element in the APPENDIX", opens, opens + "<GPH/>", govinfo.ErrNotGranule},
		{"an HD with an attribute it doesn't read", opens, strings.Replace(opens, `SOURCE="HD2"`, `SOURCE="HD2" ID="x"`, 1), govinfo.ErrNotGranule},
		{"an element in an HD", opens, strings.Replace(opens, "Loss", "<E T=\"03\">Loss</E>", 1), govinfo.ErrNotGranule},
		{"the EAR after an HD", "<EAR>Pt. 1024, Supp. I</EAR>", "<HD SOURCE=\"HED\">x</HD><EAR>Pt. 1024, Supp. I</EAR>", govinfo.ErrNotGranule},
		{"the TITLE after the ANCESTORS", "<TITLE>Official Bureau Interpretations</TITLE>", "", govinfo.ErrNotGranule},
		{"a P after the CITA", "</APPENDIX>", "<P>x</P></APPENDIX>", govinfo.ErrNotGranule},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(ok, tc.old) {
				t.Fatalf("%q is not in the committed granule", tc.old)
			}
			b := strings.Replace(ok, tc.old, tc.new, 1)
			if tc.name == "the TITLE after the ANCESTORS" {
				b = strings.Replace(b, "</ANCESTORS>", "</ANCESTORS>\n<TITLE>Official Bureau Interpretations</TITLE>", 1)
			}
			if tc.name == "a SECTION in place of the APPENDIX" {
				b = strings.Replace(b, "</APPENDIX>", "</SECTION>", 1)
			}
			s, err := govinfo.ReadComments([]byte(b), "1024.41", govinfo.EditionDate)
			if !errors.Is(err, tc.want) {
				t.Errorf("ReadComments = %v, %v; want %v", s, err, tc.want)
			}
		})
	}
}

// TestReadCommentsSlicesAsParseDoes (PR #13's round 1, §1): govinfo's
// slice ends where eCFR's does, at the next HD that opens the comments on
// another section of part 1024 or on an appendix (parse.EndsComments), and
// these are refused as parse refuses them: an HD inside it that opens no
// other comments, a heading naming 1024.41 itself among them (round 2,
// §1), and, outside it,
// a comment heading on 41() in a <P> or an HD (parse.CommentHeading; round
// 2, §2) and an HD that names 1024.41 (parse.NamesSection; round 6, 1a).
// An HD that names a longer number, and a <P> that names 1024.41, are not.
func TestReadCommentsSlicesAsParseDoes(t *testing.T) {
	ok := string(read(t, granuleSupp))
	const appendixMS = `<HD SOURCE="HD1">Appendix MS to Part 1024—Mortgage Servicing Model Forms and Clauses</HD>`
	const intro = `<HD SOURCE="HD2">Introduction</HD>`
	const comment = "\n<P>2. Another comment.</P>"
	for _, tc := range []struct {
		name, old, new string
		paragraphs     int // the slice's, or 0 for a refusal
		say            string
	}{
		{"an HD2 § 1024.42 ends it", appendixMS, `<HD SOURCE="HD2">§ 1024.42—Another Section</HD>`, 123, ""},
		{"an HD3 Section 1024.42 ends it", appendixMS, `<HD SOURCE="HD3">Section 1024.42 Another section.</HD>`, 123, ""},
		{"an HD inside it that opens nothing", appendixMS, `<HD SOURCE="HD3">Paragraph 41(k)(5)(i).</HD>` + "\n" + appendixMS, 0,
			`an HD inside the comments on 1024.41, "Paragraph 41(k)(5)(i).", opens no other section's or appendix's comments`},
		{"a 41() heading after it", appendixMS, appendixMS + "\n" + `<P><E T="03">41(l) Another paragraph.</E></P>`, 0,
			`a comment heading on 1024.41 outside its comments: "41(l) Another paragraph."`},
		{"a Paragraph 41() heading before it", intro, intro + "\n" + `<P><E T="03">Paragraph 41(b)(1).</E></P>`, 0,
			`a comment heading on 1024.41 outside its comments: "Paragraph 41(b)(1)."`},
		// Round 2, §1: a heading naming 1024.41 itself ends nothing.
		{"an HD § 1024.41(k)(5) inside it", appendixMS, `<HD SOURCE="HD3">§ 1024.41(k)(5) continued</HD>` + "\n" + appendixMS, 0,
			`an HD inside the comments on 1024.41, "§ 1024.41(k)(5) continued", opens no other`},
		{"an HD Section 1024.41, continued inside it", appendixMS, `<HD SOURCE="HD2">Section 1024.41, continued</HD>` + "\n" + appendixMS, 0,
			`an HD inside the comments on 1024.41, "Section 1024.41, continued", opens no other`},
		{"an HD bare § 1024.41 inside it", appendixMS, `<HD SOURCE="HD3">§ 1024.41</HD>` + "\n" + appendixMS, 0,
			`an HD inside the comments on 1024.41, "§ 1024.41", opens no other`},
		// Round 2, §3 (X1, X2): near-misses of an opener.
		{"an HD §1024.42 inside it", appendixMS, `<HD SOURCE="HD2">§1024.42—Another Section</HD>` + "\n" + appendixMS, 0,
			`an HD inside the comments on 1024.41, "§1024.42—Another Section", opens no other`},
		{"an HD AppendixMS inside it", appendixMS, `<HD SOURCE="HD1">AppendixMS to Part 1024</HD>` + "\n" + appendixMS, 0,
			`an HD inside the comments on 1024.41, "AppendixMS to Part 1024", opens no other`},
		{"an HD § 41(g) inside it", appendixMS, `<HD SOURCE="HD3">§ 41(g)</HD>` + "\n" + appendixMS, 0,
			`an HD inside the comments on 1024.41, "§ 41(g)", opens no other`},
		// Round 2, §2: a 41() heading as an HD outside it, after and before.
		{"an HD 41() heading after it", appendixMS, appendixMS + "\n" + `<HD SOURCE="HD3">41(l) Another paragraph.</HD>`, 0,
			`a comment heading on 1024.41 outside its comments: "41(l) Another paragraph."`},
		{"an HD Paragraph 41() heading before it", intro, intro + "\n" + `<HD SOURCE="HD3">Paragraph 41(b)(1).</HD>`, 0,
			`a comment heading on 1024.41 outside its comments: "Paragraph 41(b)(1)."`},
		{"an HD 41() heading as the last block", "<CITA>", `<HD SOURCE="HD3">41(l) Another paragraph.</HD>` + "\n<CITA>", 0,
			`a comment heading on 1024.41 outside its comments: "41(l) Another paragraph."`},
		// Round 6, 1a: an HD outside it that names 1024.41, after and
		// before, as govinfo writes it (a thin space) and as eCFR does.
		{"an HD § 1024.41(k)(5) after it", appendixMS, appendixMS + "\n" + `<HD SOURCE="HD2">§` + string(rune(0x2009)) + `1024.41(k)(5) continued</HD>` + comment, 0, // the error quotes it, escaped
			`an HD outside the comments on 1024.41, "§\` + `u20091024.41(k)(5) continued", names 1024.41`},
		{"an HD Section 1024.41, continued after it", appendixMS, appendixMS + "\n" + `<HD SOURCE="HD3">Section 1024.41, continued</HD>` + comment, 0,
			`an HD outside the comments on 1024.41, "Section 1024.41, continued", names 1024.41`},
		{"an HD bare § 1024.41 after it", appendixMS, appendixMS + "\n" + `<HD SOURCE="HD1">§ 1024.41</HD>` + comment, 0,
			`an HD outside the comments on 1024.41, "§ 1024.41", names 1024.41`},
		{"an HD § 1024.41(k)(5) before it", intro, intro + "\n" + `<HD SOURCE="HD3">§ 1024.41(k)(5) continued</HD>` + comment, 0,
			`an HD outside the comments on 1024.41, "§ 1024.41(k)(5) continued", names 1024.41`},
		{"an HD Section 1024.41, continued before it", intro, intro + "\n" + `<HD SOURCE="HD1">Section 1024.41, continued</HD>` + comment, 0,
			`an HD outside the comments on 1024.41, "Section 1024.41, continued", names 1024.41`},
		{"an HD bare § 1024.41 before it", intro, intro + "\n" + `<HD SOURCE="HD2">§ 1024.41</HD>` + comment, 0,
			`an HD outside the comments on 1024.41, "§ 1024.41", names 1024.41`},
		{"an HD § 1024.41(k)(5) as the first block", `<HD SOURCE="HED">`, `<HD SOURCE="HD2">§ 1024.41(k)(5) continued</HD>` + "\n" + `<HD SOURCE="HED">`, 0,
			`an HD outside the comments on 1024.41, "§ 1024.41(k)(5) continued", names 1024.41`},
		// Round 7, S2: as the APPENDIX's last block too (its CITA isn't one).
		{"an HD § 1024.41(k)(5) as the last block", "<CITA>", `<HD SOURCE="HD2">§ 1024.41(k)(5) continued</HD>` + "\n<CITA>", 0,
			`an HD outside the comments on 1024.41, "§ 1024.41(k)(5) continued", names 1024.41`},
		// A longer number, and a <P>, are not refused.
		{"an HD § 1024.410 after it", appendixMS, appendixMS + "\n" + `<HD SOURCE="HD2">§ 1024.410(a) continued</HD>` + comment, 123, ""},
		{"an HD § 1024.41a after it", appendixMS, appendixMS + "\n" + `<HD SOURCE="HD3">§ 1024.41a</HD>` + comment, 123, ""},
		{"an HD Section 1024.410 before it", intro, intro + "\n" + `<HD SOURCE="HD1">Section 1024.410, continued</HD>` + comment, 123, ""},
		{"an HD Section 1024.41a before it", intro, intro + "\n" + `<HD SOURCE="HD2">Section 1024.41a, continued</HD>` + comment, 123, ""},
		{"a <P> § 1024.41(k)(5) after it", appendixMS, appendixMS + "\n" + `<P>§ 1024.41(k)(5) continued</P>` + comment, 123, ""},
		{"a <P> § 1024.41(k)(5) before it", intro, intro + "\n" + `<P>§ 1024.41(k)(5) continued</P>` + comment, 123, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if strings.Count(ok, tc.old) != 1 {
				t.Fatalf("%q is not in the committed granule once", tc.old)
			}
			s, err := govinfo.ReadComments([]byte(strings.Replace(ok, tc.old, tc.new, 1)), "1024.41", govinfo.EditionDate)
			switch {
			case tc.paragraphs > 0 && (err != nil || len(s.Paragraphs) != tc.paragraphs):
				t.Errorf("ReadComments = %v; want %d paragraphs", err, tc.paragraphs)
			case tc.paragraphs == 0 && (!errors.Is(err, govinfo.ErrNotGranule) || !strings.Contains(err.Error(), tc.say)):
				t.Errorf("ReadComments = %v; want ErrNotGranule saying %q", err, tc.say)
			}
		})
	}
}

// TestAppendixGranuleErrorsNameAnAppendix (PR #13's round 1, §8, N5a): the
// refusals of another VOL and of another EAR in Supplement I's granule
// call it an appendix granule, never a section's. (An EAR that isn't one
// plain run of text is the grammar's refusal, which names the element.)
func TestAppendixGranuleErrorsNameAnAppendix(t *testing.T) {
	ok := string(read(t, granuleSupp))
	for _, tc := range []struct{ old, new, say string }{
		{"<VOL>8</VOL>", "<VOL>7</VOL>", `the appendix granule's VOL "7", want 8`},
		{"<EAR>Pt. 1024, Supp. I</EAR>", "<EAR>Pt. 1026, Supp. I</EAR>", `the appendix granule's EAR "Pt. 1026, Supp. I", want "Pt. 1024, Supp. I"`},
	} {
		_, err := govinfo.ReadComments([]byte(strings.Replace(ok, tc.old, tc.new, 1)), "1024.41", govinfo.EditionDate)
		if err == nil || !strings.Contains(err.Error(), tc.say) || strings.Contains(err.Error(), "section granule") || strings.Contains(err.Error(), "another section:") {
			t.Errorf("%s: ReadComments = %v; want it to say %q and call it no section's", tc.new, err, tc.say)
		}
	}
}
