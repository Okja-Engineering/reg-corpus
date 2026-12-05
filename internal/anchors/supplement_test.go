// Supplement I's official comments on 1024.41 (R1, R1a; plan step 8, ADR
// 0016): BuildAs in the comments form hashes each comment and sub-item,
// gives the comment
// headings no sha256 of their own (the owner's F5), and makes text.md and
// sha256_text of the slice, its headings included (the owner's F4); the
// committed files are its build; and a slice is checked against the stored
// section its headings resolve against.
package anchors_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// The stored slice of Supplement I, by slash path from the corpus root.
const (
	dirSupp  = "sources/ecfr/title-12/supplement-i/41"
	rawSupp  = dirSupp + "/raw/2025-07-15.xml"
	treeSupp = dirSupp + "/tree.json"
	textSupp = dirSupp + "/text.md"
	metaSupp = dirSupp + "/meta.yaml"
)

// suppText is the slice's sha256_text. govinfo's 2026 edition of
// Supplement I, read by its own reader (internal/govinfo, ReadComments)
// and sliced by the same predicates, hashes to the same value: a second
// reading of the same text, from govinfo's XML (plan step 8, phase 0: 123
// of 123 paragraphs match once normalized).
const suppText = "b106fe3191f4f2883af4edd2c748f7c81aeae79cef22b9315d9e6f5430246628"

var srcSupp = l0.Source{
	Dir: dirSupp, CFR: "12 CFR Part 1024, Supplement I, Section 1024.41", Tier: meta.TierRegulatorInterpretation,
	Role: meta.RoleInventoried, Section: "Supplement I to Part 1024", Name: "supplement-i/41",
	Form: l0.FormComments, Interprets: &src41,
}

func buildSupp(t *testing.T) *anchors.Derived {
	t.Helper()
	as := parse.As{Form: parse.Comments, On: build41(t).Tree}
	d, err := anchors.BuildAs(readRepo(t, rawSupp), as)
	if err != nil {
		t.Fatal(err)
	}
	if d.As != as {
		t.Errorf("Derived.As is %+v, not the form and section's tree its headings resolved against", d.As)
	}
	return d
}

// TestBuildAsHashesEveryCommentAndNoHeading: each comment and sub-item
// carries the sha256 of its normalized own text; a comment heading, no
// anchor, carries none, and Operative refuses it; sha256_text is of the
// slice's heading, then every <P> of it, headings included (F4).
func TestBuildAsHashesEveryCommentAndNoHeading(t *testing.T) {
	d := buildSupp(t)
	kinds := map[parse.Kind]int{}
	var notOperative []string
	for _, n := range walk(d.Tree.Children) {
		kinds[n.Kind]++
		if n.Kind == parse.Heading {
			if n.SHA256 != "" {
				t.Errorf("%s: sha256 %q, want none", anchors.Name(d.Tree, n), n.SHA256)
			}
			if _, err := anchors.Operative(n); err == nil {
				t.Errorf("%s: Operative gave a verdict on a heading", anchors.Name(d.Tree, n))
			}
			continue
		}
		if n.SHA256 != sum(normalize(t, n.Text)) {
			t.Errorf("%s: sha256 %q, want sha256 of %q", anchors.Name(d.Tree, n), n.SHA256, normalize(t, n.Text))
		}
		if ok, err := anchors.Operative(n); err != nil {
			t.Fatal(err)
		} else if !ok {
			notOperative = append(notOperative, anchors.Name(d.Tree, n))
		}
	}
	if kinds[parse.Heading] != 35 || kinds[parse.Comment] != 63 || kinds[parse.SubItem] != 28 {
		t.Errorf("kinds %v, want 35 headings, 63 comments, 28 sub-items", kinds)
	}
	// A comment whose heading a sub-item follows in its <P> holds its
	// number and heading only (lines 355, 405, 455).
	if want := "1024-41-b-interp-1 1024-41-c-2-iii-interp-5 1024-41-k-1-i-interp-1"; strings.Join(notOperative, " ") != want {
		t.Errorf("not operative: %q, want %q", notOperative, want)
	}
	if d.SHA256Text != suppText {
		t.Errorf("sha256_text = %s, want %s", d.SHA256Text, suppText)
	}
	if got := anchors.SectionText(d.Tree); !strings.HasPrefix(got, "§ 1024.41—Loss Mitigation Procedures 41(b) Receipt of a loss mitigation application. 1. Successors in interest. i. If a servicer") {
		t.Errorf("the slice's text starts %q", got[:120])
	}
}

// TestSupplementTextMD: text.md is the slice as it reads: its opening
// heading, its closing layout deleted, then each <P>, comment headings
// included, and no citation note.
func TestSupplementTextMD(t *testing.T) {
	d := buildSupp(t)
	md := string(d.TextMD)
	const start = "# § 1024.41—Loss Mitigation Procedures\n\n41(b) Receipt of a loss mitigation application.\n\n1. Successors in interest. i. If a servicer"
	if !strings.HasPrefix(md, start) {
		t.Errorf("text.md starts %q, want %q", md[:min(len(md), len(start))], start)
	}
	if n := strings.Count(md, "\n\n"); n != 123 {
		t.Errorf("text.md has %d paragraphs after its heading, want 123", n)
	}
	// It ends with the slice's last <P>, read from the raw XML, and one LF.
	raw := string(readRepo(t, rawSupp))
	end := strings.Index(raw, "<HD1>Appendix MS to Part 1024")
	last := raw[strings.LastIndex(raw[:end], "<P>")+len("<P>") : strings.LastIndex(raw[:end], "</P>")]
	last = strings.NewReplacer("<I>", "", "</I>", "").Replace(last)
	if !strings.HasSuffix(md, "\n\n"+last+"\n") {
		t.Errorf("text.md ends %q, want the slice's last <P>, %q, and one LF", md[max(0, len(md)-80):], last)
	}
	if strings.Contains(md, "[78 FR") {
		t.Errorf("text.md holds the appendix's citation note, which is outside the slice")
	}
}

// TestCommittedSupplementFilesAreTheBuild: supplement-i/41's committed
// tree.json and text.md are byte for byte what BuildAs makes from its
// stored raw XML in the comments form against the tree Build makes from
// 1024.41's, its meta.yaml's sha256_text is suppText, which is BuildAs's
// (TestBuildAsHashesEveryCommentAndNoHeading), and tree.json names the
// section it interprets.
func TestCommittedSupplementFilesAreTheBuild(t *testing.T) {
	d := buildSupp(t)
	if got := readRepo(t, treeSupp); !bytes.Equal(got, d.TreeJSON) {
		t.Errorf("%s is not what BuildAs makes from %s; run regcorpus parse supplement-i/41", treeSupp, rawSupp)
	}
	if got := readRepo(t, textSupp); !bytes.Equal(got, d.TextMD) {
		t.Errorf("%s is not what BuildAs makes from %s; run regcorpus parse supplement-i/41", textSupp, rawSupp)
	}
	m, err := meta.Parse(readRepo(t, metaSupp))
	if err != nil {
		t.Fatal(err)
	}
	if m.SHA256Text != suppText {
		t.Errorf("%s sha256_text = %q, want %q", metaSupp, m.SHA256Text, suppText)
	}
	if !strings.Contains(string(readRepo(t, treeSupp)), "\n  \"interprets\": \"1024.41\",\n") {
		t.Errorf("%s does not name the section it interprets", treeSupp)
	}
}

// TestASliceIsCheckedAgainstTheStoredSection: Write and CheckStored read
// supplement-i/41 against 1024.41 as CheckStored vouches for it (the
// chief of staff's F8): with 1024.41's derived files committed, Write
// derives and writes the slice's and CheckStored vouches for it; with
// 1024.41's tree.json stale, Write refuses, naming both, and leaves the
// slice's tree.json as it was.
func TestASliceIsCheckedAgainstTheStoredSection(t *testing.T) {
	root, _ := stored(t, dirSupp, rawSupp)
	for _, f := range []string{raw41, meta41, tree41, text41} {
		put(t, root, f, readRepo(t, f))
	}
	d := buildSupp(t)
	if _, err := anchors.Write(root, srcSupp); err != nil {
		t.Fatal(err)
	}
	if got, _ := get(t, root, treeSupp); got != string(d.TreeJSON) {
		t.Errorf("tree.json is not BuildAs's")
	}
	if _, _, err := anchors.CheckStored(root, srcSupp, "a test reads only what it derives again"); err != nil {
		t.Errorf("CheckStored = %v, want the slice vouched for", err)
	}

	put(t, root, tree41, []byte("{}\n"))
	before, _ := get(t, root, treeSupp)
	_, err := anchors.Write(root, srcSupp)
	if !isConflict(err) || !strings.Contains(err.Error(), "supplement-i/41's comment headings resolve against 1024.41, which refuses") || !strings.Contains(err.Error(), "tree.json") {
		t.Errorf("Write = %v; want a conflict naming the slice, 1024.41 and its tree.json", err)
	}
	if after, _ := get(t, root, treeSupp); after != before {
		t.Errorf("tree.json written after a refusal")
	}
}

// TestASliceInterpretsTheSourcesSection (PR #13's round 3, §1): the one
// check refuses a slice whose derived tree interprets another section than
// the source table's, whatever section's check its caller hands it
// (CheckStoredOn). The constructed appendix holds comments on 1024.30 and
// on 1024.41, so it builds against either, and the stored files are what
// it derives against the section handed over, so nothing else refuses. A
// check with no tree is refused before anything is built: the slice's
// tree would interpret nothing (the chief of staff's M-B ruling, ADR
// 0017). It is tried with a section's stored files, which interpret
// nothing too, and with the appendix's, built against 1024.41, whose
// refusal before plan step 9 was the build's (its root is no section's):
// either way the refusal is that the tree interprets nothing.
func TestASliceInterpretsTheSourcesSection(t *testing.T) {
	const cita = `<CITA TYPE="N">[90 FR 20793, May 16, 2025]</CITA>`
	reg := func(n string) []byte {
		return []byte(`<DIV8 N="` + n + `" TYPE="SECTION"><HEAD>Head.</HEAD><P>(a) Text.</P>` + cita + `</DIV8>`)
	}
	appendix := []byte(`<DIV9 N="Supplement I to Part 1024" TYPE="APPENDIX"><HEAD>Head.</HEAD>` +
		`<HD2>§ 1024.30—Head</HD2><P><I>30(a) Head.</I></P><P>1. Text on 30.</P>` +
		`<HD2>§ 1024.41—Head</HD2><P><I>41(a) Head.</I></P><P>1. Text on 41.</P>` + cita + `</DIV9>`)
	on := func(n string) *anchors.Derived {
		d, err := anchors.Build(reg(n))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, tc := range []struct {
		name, refusal string
		raw           []byte
		on            *anchors.Derived
		built         *anchors.Derived // the check the stored files are derived against, if not on
	}{
		{"1024.41's check", "", appendix, on("1024.41"), nil},
		{"1024.30's check", `interprets "1024.30", not "1024.41"`, appendix, on("1024.30"), nil},
		{"a check with no tree", `interprets "", not "1024.41"`, reg("Supplement I to Part 1024"), &anchors.Derived{}, nil},
		{"a check with no tree, the appendix stored", `interprets "", not "1024.41"`, appendix, &anchors.Derived{}, on("1024.41")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			built := tc.built
			if built == nil {
				built = tc.on
			}
			as := parse.As{Form: parse.Comments, On: built.Tree}
			if built.Tree == nil {
				as = parse.As{}
			}
			d, err := anchors.BuildAs(tc.raw, as)
			if err != nil {
				t.Fatal(err)
			}
			root, metaYAML := storedBody(t, dirSupp, rawSupp, tc.raw)
			m, err := meta.Parse(metaYAML)
			if err != nil {
				t.Fatal(err)
			}
			m.SHA256Text = d.SHA256Text
			if metaYAML, err = meta.Marshal(m); err != nil {
				t.Fatal(err)
			}
			put(t, root, metaSupp, metaYAML)
			put(t, root, treeSupp, d.TreeJSON)
			put(t, root, textSupp, d.TextMD)
			got, _, err := anchors.CheckStoredOn(root, srcSupp, tc.on, "a test reads only what it derives again")
			if tc.refusal == "" {
				if err != nil {
					t.Errorf("CheckStoredOn = %v, want the slice vouched for", err)
				}
				return
			}
			if got != nil || !isConflict(err) || !strings.Contains(err.Error(), rawSupp) || !strings.Contains(err.Error(), tc.refusal) {
				t.Errorf("CheckStoredOn vouches for it: %v, error %v; want a conflict naming %s and %s", got != nil, err, rawSupp, tc.refusal)
			}
		})
	}
}

// TestWhatASourceIsIsCheckedBeforeItsCitations (PR #13's round 4, N2): the
// one check refuses raw XML of another kind, of another section, or
// interpreting another section before it reads the citation note. Each raw
// file here cites 1 FR 1, not what meta.yaml records, and each control,
// the source's own, gets past those checks and is refused by the
// citations, so both would refuse the others and which one does is the
// order.
func TestWhatASourceIsIsCheckedBeforeItsCitations(t *testing.T) {
	const cita = `<CITA TYPE="N">[1 FR 1]</CITA>`
	section := func(n string) []byte {
		return []byte(`<DIV8 N="` + n + `" TYPE="SECTION"><HEAD>Head.</HEAD><P>(a) Text.</P>` + cita + `</DIV8>`)
	}
	appendix := func(n string) []byte {
		return []byte(`<DIV9 N="` + n + `" TYPE="APPENDIX"><HEAD>Head.</HEAD>` +
			`<HD2>§ 1024.30—Head</HD2><P><I>30(a) Head.</I></P><P>1. Text on 30.</P>` +
			`<HD2>§ 1024.41—Head</HD2><P><I>41(a) Head.</I></P><P>1. Text on 41.</P>` + cita + `</DIV9>`)
	}
	on := func(n string) *anchors.Derived {
		d, err := anchors.Build(section(n))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	const uncited = "not cited in the citation note"
	for _, tc := range []struct {
		name string
		src  l0.Source
		raw  []byte
		on   *anchors.Derived
		want string
	}{
		{"control: the section", src41, section("1024.41"), nil, uncited},
		{"a section: another kind", src41, appendix("1024.41"), nil, `the root element is not <DIV8 TYPE="SECTION">`},
		{"a section: another N", src41, section("1024.30"), nil, `is section "1024.30"'s raw XML`},
		{"control: the slice", srcSupp, appendix(srcSupp.Section), on("1024.41"), uncited},
		{"a slice: another kind", srcSupp, section(srcSupp.Section), on("1024.41"), `the root element is not <DIV9 TYPE="APPENDIX">`},
		{"a slice: another N", srcSupp, appendix("Supplement I to Part 1026"), on("1024.41"), `is section "Supplement I to Part 1026"'s raw XML`},
		{"a slice: another section interpreted", srcSupp, appendix(srcSupp.Section), on("1024.30"), `interprets "1024.30", not "1024.41"`},
	} {
		raw := tc.src.Dir + "/raw/2025-07-15.xml"
		root, _ := storedBody(t, tc.src.Dir, raw, tc.raw)
		_, _, err := anchors.CheckStoredOn(root, tc.src, tc.on, "a test reads only what it derives again")
		if !isConflict(err) || !strings.Contains(err.Error(), raw) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v; want a conflict naming %s and %s", tc.name, err, raw, tc.want)
		}
	}
}

// TestALineBreakClosingAHeadingRefuses (PR #13's round 1, §2 and §5): the
// owner's Q7 call makes layout only a literal LF, and up to 12 spaces,
// closing one of Supplement I's heading elements. 1024.41's HEAD closed by
// a line break refuses, as before plan step 8; the slice's opening heading
// closed by a CR, alone or before its LF, refuses too, and the refusal
// names that heading element and its line, not the appendix's HEAD.
func TestALineBreakClosingAHeadingRefuses(t *testing.T) {
	const head = "<HEAD>§ 1024.41 Loss mitigation procedures.</HEAD>"
	raw := readRepo(t, raw41)
	for _, closing := range []string{"\n", "\n" + strings.Repeat(" ", 12)} {
		data := bytes.Replace(raw, []byte(head), []byte(strings.Replace(head, "</HEAD>", closing+"</HEAD>", 1)), 1)
		if d, err := anchors.Build(data); err == nil || !strings.Contains(err.Error(), "1024.41 HEAD holds a line break") {
			t.Errorf("1024.41's HEAD closed by %q: Build = %v (derived %v); want it refused, naming 1024.41 HEAD", closing, err, d != nil)
		}
	}
	const opener = "<HD2>§ 1024.41—Loss Mitigation Procedures\n</HD2>"
	supp := readRepo(t, rawSupp)
	on := build41(t).Tree
	for _, closing := range []string{"\r\n", "\r"} {
		data := bytes.Replace(supp, []byte(opener), []byte(strings.Replace(opener, "\n</HD2>", closing+"</HD2>", 1)), 1)
		d, err := anchors.BuildAs(data, parse.As{Form: parse.Comments, On: on})
		if err == nil || !strings.Contains(err.Error(), "<HD2> at line 352") || !strings.Contains(err.Error(), "holds a line break") || strings.Contains(err.Error(), "HEAD") {
			t.Errorf("the opening HD2 closed by %q: BuildAs = %v (derived %v); want it refused, naming <HD2> at line 352", closing, err, d != nil)
		}
	}
}
