// Tests for PR #13's round 3, §1 (Codex's P2 at 1621ee6, and the round 2
// confirm's F1; ADR 0016): what the source table says a source is (its
// root's element and TYPE, its N, and the section it interprets) is
// checked on the stored raw XML by the one parser and the one check, so a
// raw file of another kind is never parsed, printed or vouched for. Each
// raw file tried here is constructed; the other source's, where a test
// stores one, is the committed one. The tests run offline: the refusals of
// fetch --verify and --latest come before any request but titles.json, and
// parse and text make none.
package ecfr

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// rawOf is constructed raw XML: root around content, its one citation note
// citing each of cites.
func rawOf(root rootElement, content string, cites []meta.Citation) []byte {
	note := ""
	for _, c := range cites {
		note += string(c) + "; "
	}
	return []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" + root.String() + "\n" + content +
		`<CITA TYPE="N">[` + note + "]</CITA>\n</" + root.Name + ">\n")
}

// sectionContent is a section's of labeled paragraphs, definitionsContent
// one of definitions (an introductory paragraph and one definition, as
// 1024.31's are read; ADR 0017), and commentsContent an appendix's, whose
// comments are on section.
const (
	sectionContent     = "<HEAD>Head.</HEAD>\n<P>(a) Text.</P>\n"
	definitionsContent = "<HEAD>Head.</HEAD>\n<P>For purposes of this subpart:</P>\n<P><I>Day</I> means calendar day.</P>\n"
)

func commentsContent(section string) string {
	_, num, _ := strings.Cut(section, ".")
	return "<HEAD>Head.</HEAD>\n<HD2>§ " + section + "—Head\n</HD2>\n<P><I>" + num + "(a) Head.</I></P>\n<P>1. Text.</P>\n"
}

// regulation is the tree of a constructed section, for a slice to resolve
// its comment headings against.
func regulation(t *testing.T, section string) *parse.Tree {
	t.Helper()
	d, err := anchors.Build(rawOf(rootElement{"DIV8", "SECTION", section}, sectionContent, nil))
	if err != nil {
		t.Fatal(err)
	}
	return d.Tree
}

// forge makes raw the raw XML of the source named name in root, and its
// tree.json, text.md and meta.yaml's hashes what raw derives to against on
// (in the comments form; nil: as a labeled section), so it is consistent
// with itself: only what the source table says of the source can refuse
// it.
func forge(t *testing.T, root, name string, raw []byte, on *parse.Tree) {
	t.Helper()
	as := parse.As{}
	if on != nil {
		as = parse.As{Form: parse.Comments, On: on}
	}
	d, err := anchors.BuildAs(raw, as)
	if err != nil {
		t.Fatal(err)
	}
	dir := "sources/ecfr/title-12/" + name + "/"
	writeFile(t, root, rawPath(name), string(raw))
	writeFile(t, root, dir+"tree.json", string(d.TreeJSON))
	writeFile(t, root, dir+"text.md", string(d.TextMD))
	m, err := meta.Parse([]byte(readFile(t, root, metaPath(name))))
	if err != nil {
		t.Fatal(err)
	}
	m.SHA256Raw, m.SHA256Text = meta.SHA256(l0.SHA256Hex(raw)), d.SHA256Text
	b, err := meta.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, metaPath(name), string(b))
}

// TestNoReaderTakesARawFileOfAnotherKind: a section stored as Supplement
// I (Codex's repro: parse wrote a tree that interprets nothing, and text
// on 1024-41-b-2-i printed "comments: none"), an appendix stored as
// 1024.41, and a slice of another section's comments, each consistent
// with itself, are refused by parse, text (plain and --json, a paragraph
// and a comment), fetch --verify and fetch --latest supplement-i/41: exit
// 1, the raw file and why named, nothing on stdout, no request but
// titles.json, and no file changed (verified_on among them). Where 1024.41
// is the one forged, parse and fetch --verify are tried on both sources.
// fetch --latest 1024.41 is not tried here: for a section it checks only
// the raw file's root (TestLatestRefusesARawFileWithAnotherRoot; ADR 0018).
func TestNoReaderTakesARawFileOfAnotherKind(t *testing.T) {
	const supp = "supplement-i/41"
	suppCites, cites41 := []meta.Citation{"90 FR 20793"}, []meta.Citation{"90 FR 20792"}
	onSupp := [][]string{
		{"parse", supp}, {"--verify", supp}, {"--latest", supp},
		{"text", "1024-41-b-2-i"}, {"text", "--json", "1024-41-b-2-i"},
		{"text", "1024-41-b-2-i-interp-1"}, {"text", "--json", "1024-41-b-2-i-interp-1"},
	}
	for _, tc := range []struct {
		name, source string
		raw          []byte
		on           *parse.Tree // what the forgery derives its files against
		why          string
		runs         [][]string
	}{
		{"a section as the appendix", supp,
			rawOf(rootElement{"DIV8", "SECTION", "Supplement I to Part 1024"}, sectionContent, suppCites), nil,
			`the root element is not <DIV9 TYPE="APPENDIX">`, onSupp},
		{"an appendix as the section", "1024.41",
			rawOf(rootElement{"DIV9", "APPENDIX", "1024.41"}, commentsContent("1024.41"), cites41), regulation(t, "1024.41"),
			`the root element is not <DIV8 TYPE="SECTION">`,
			[][]string{
				{"parse", "1024.41"}, {"parse", supp},
				{"--verify", "1024.41"}, {"--verify", supp}, {"--latest", supp},
				{"text", "1024-41-a"}, {"text", "--json", "1024-41-a"},
				{"text", "1024-41-a-interp-1"}, {"text", "--json", "1024-41-a-interp-1"},
			}},
		{"a slice of another section's comments", supp,
			rawOf(rootElement{"DIV9", "APPENDIX", "Supplement I to Part 1024"}, commentsContent("1024.30"), suppCites), regulation(t, "1024.30"),
			"no heading opens the comments on 1024.41", onSupp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, run := range tc.runs {
				f, c := suppFake(t)
				root, _ := suppRoot(t, &meta.NullDate{Date: "2026-11-29", Valid: true})
				forge(t, root, tc.source, tc.raw, tc.on)
				before := tree(t, root)
				var code int
				var stdout, stderr string
				switch run[0] {
				case "parse":
					code, stdout, stderr = parseAt(t, root, run[1:]...)
				case "text":
					code, stdout, stderr = textAtRoot(t, root, run[1:]...)
				default:
					code, stdout, stderr = fetchAt(t, root, c, "2026-11-30", run...)
				}
				if code != 1 || stdout != "" || !strings.Contains(stderr, rawPath(tc.source)+": ") || !strings.Contains(stderr, tc.why) {
					t.Errorf("%v: exit %d, stdout %q, stderr %q; want 1, nothing printed, and %s and %q", run, code, stdout, stderr, rawPath(tc.source), tc.why)
				}
				onlyTitlesAsked(t, f)
				if !equalTrees(before, tree(t, root)) {
					t.Errorf("%v: files changed", run)
				}
			}
		})
	}
}

// TestTheCheckReadsOnlyWhatTheTableSays: every source in the table says
// one thing of its kind (an appendix, the comments form, an Interprets and
// a stored section to resolve against, all or none; ADR 0017), and passes
// its form on (stored); and the one check's derivation (anchors.Write,
// parse's) takes raw XML whose root is the one the table gives
// (Source.root: the one fetch accepts from eCFR) around the source's own
// content, read in its form, and its tree.json then names the section and
// what it interprets as the table does. It tries DIV8 and DIV9, TYPE
// SECTION and APPENDIX, each in lower case too (round 4, N1), each
// upper-case TYPE with one space before it or one after it too (round 5,
// S2), the source's N and two others (1024.99 and Supplement I to Part
// 1026), and a section's content of labeled paragraphs, one of
// definitions and 1024.41's comments: every other pairing of these is a
// conflict, with nothing written.
func TestTheCheckReadsOnlyWhatTheTableSays(t *testing.T) {
	for _, s := range sources {
		st := s.stored()
		slice := s.Kind == KindAppendix
		if s.isSlice() != slice || (s.Form == l0.FormComments) != slice || (s.Interprets != "") != slice || (st.Interprets != nil) != slice || slice && st.Interprets.Section != s.Interprets {
			t.Errorf("%s: Kind %s, Form %d, Interprets %q, stored against %+v: the table says two things of one source", s.Name, s.Kind, s.Form, s.Interprets, st.Interprets)
		}
		if st.Form != s.Form {
			t.Errorf("%s: stored form %d, the table's %d", s.Name, st.Form, s.Form)
		}
		m, err := meta.Parse(repoFile(t, metaPath(s.Name)))
		if err != nil {
			t.Fatal(err)
		}
		own := sectionContent
		switch s.Form {
		case l0.FormComments:
			own = commentsContent(s.Interprets)
		case l0.FormDefinitions:
			own = definitionsContent
		}
		took := 0
		for _, name := range []string{"DIV8", "DIV9", "div8", "div9"} {
			for _, typ := range []string{"SECTION", "APPENDIX", "section", "appendix", " SECTION", "SECTION ", " APPENDIX", "APPENDIX "} {
				for _, n := range []string{s.Identifier, "1024.99", "Supplement I to Part 1026"} {
					for _, content := range []string{sectionContent, definitionsContent, commentsContent("1024.41")} {
						r := rootElement{name, typ, n}
						root := corpusRoot(t)
						if s.isSlice() {
							stored41(t, root, nil)
						}
						storedSourceBody(t, root, s.Name, rawOf(r, content, m.VersionFRCitations))
						before := tree(t, root)
						_, err := anchors.Write(root, st)
						if r != s.root() || content != own {
							if code := exitCode(err); err == nil || code != 1 {
								t.Errorf("%s as %s holding %q: %v (exit %d), want a conflict", r, s.Name, content, err, code)
							}
							if !equalTrees(before, tree(t, root)) {
								t.Errorf("%s as %s: files changed", r, s.Name)
							}
							continue
						}
						if err != nil {
							t.Errorf("%s as %s: %v, want it read", r, s.Name, err)
							continue
						}
						took++
						var got parse.Tree
						if err := json.Unmarshal([]byte(readFile(t, root, st.TreePath())), &got); err != nil {
							t.Fatal(err)
						}
						if got.Section != s.Identifier || got.Interprets != s.Interprets {
							t.Errorf("%s: tree.json is of section %q, interpreting %q; want %q and %q", s.Name, got.Section, got.Interprets, s.Identifier, s.Interprets)
						}
					}
				}
			}
		}
		if took != 1 {
			t.Errorf("%s: %d forms read, want its own alone", s.Name, took)
		}
	}
}
