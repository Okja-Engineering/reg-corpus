// Tests for `regcorpus parse` (R1, R1a; plan step 5, ADR 0013): offline, it
// writes each named section's tree.json and text.md and sets sha256_text
// in its meta.yaml through internal/anchors and internal/l0; the exit
// codes are 0 ok, 1 refused (nothing written), 2 usage or a file it can't
// read or write, the larger across sections.
package ecfr

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

func repoFile(t *testing.T, slash string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(slash)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// storedSource puts the committed raw XML and meta.yaml of section id into
// root, its meta.yaml without sha256_text, and returns that meta.yaml.
func storedSource(t *testing.T, root, id string) string {
	t.Helper()
	return storedSourceBody(t, root, id, repoFile(t, rawPath(id)))
}

// storedSourceBody is storedSource with body as the raw XML, which
// meta.yaml's sha256_raw then describes.
func storedSourceBody(t *testing.T, root, id string, body []byte) string {
	t.Helper()
	m, err := meta.Parse(repoFile(t, metaPath(id)))
	if err != nil {
		t.Fatal(err)
	}
	m.SHA256Text, m.SHA256Raw = "", meta.SHA256(l0.SHA256Hex(body))
	b, err := meta.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, rawPath(id), string(body))
	writeFile(t, root, metaPath(id), string(b))
	return string(b)
}

func parseAt(t *testing.T, root string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = parseMain(root, args, &out, &errb)
	return code, out.String(), errb.String()
}

func exists(root, slash string) bool {
	_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(slash)))
	return err == nil
}

// committedTail is what parse prints after sha256_text on meta.yaml's line
// for a storedSource fixture of id, which keeps id's committed verified_on
// and verified_sha256_text beside no sha256_text, when meta.yaml is verb
// ("wrote" or "unchanged"). The write that sets sha256_text sets a date to
// null (the owner's call Q5, 2026-11-28, on the chief of staff's round-2
// ruling §1 of PR #11; ADR 0015), saying so with that rule, and removes a
// hash beside no date, saying so (ADR 0018); after it, verified_on, if
// present, is null.
func committedTail(t *testing.T, id, verb string) string {
	t.Helper()
	m, err := meta.Parse(repoFile(t, metaPath(id)))
	if err != nil {
		t.Fatal(err)
	}
	if verb == "wrote" && m.Dated() {
		return newTextTail
	}
	tail := ""
	if m.VerifiedOn != nil {
		tail = ", verified_on: null"
	}
	if verb == "wrote" && m.VerifiedSHA256Text != "" {
		tail += removedTail
	}
	return tail
}

// lines41 is what parse prints for 1024.41 when each file is verb ("wrote"
// or "unchanged"), its sha256_text sum, from a storedSource fixture
// (committedTail).
func lines41(t *testing.T, verb string, sum meta.SHA256) string {
	dir := "sources/ecfr/title-12/1024.41/"
	return "1024.41: " + verb + " " + dir + "tree.json\n" +
		"1024.41: " + verb + " " + dir + "text.md\n" +
		"1024.41: " + verb + " " + dir + "meta.yaml: sha256_text: \"" + string(sum) + "\"" + committedTail(t, "1024.41", verb) + "\n"
}

func TestParseWritesThenChangesNothing(t *testing.T) {
	root := corpusRoot(t)
	storedSource(t, root, "1024.41")
	d, err := anchors.Build(repoFile(t, rawPath("1024.41")))
	if err != nil {
		t.Fatal(err)
	}
	for _, verb := range []string{"wrote", "unchanged"} {
		code, stdout, stderr := parseAt(t, root, "1024.41")
		if want := lines41(t, verb, d.SHA256Text); code != 0 || stdout != want || stderr != "" {
			t.Fatalf("exit %d, stdout %q, stderr %q; want 0 and\n%s", code, stdout, stderr, want)
		}
	}
	dir := "sources/ecfr/title-12/1024.41/"
	if readFile(t, root, dir+"tree.json") != string(d.TreeJSON) || readFile(t, root, dir+"text.md") != string(d.TextMD) {
		t.Errorf("tree.json or text.md is not Build's")
	}
}

// TestParseFailureExitsOneAndWritesNothing: raw XML that doesn't parse
// exits 1 with the parser's location, and nothing is written. (1024.31's
// raw XML stands in for 1024.41's: read as labeled paragraphs, 1024.41's
// form, it fails at its introductory paragraph, line 4, column 4.)
func TestParseFailureExitsOneAndWritesNothing(t *testing.T) {
	root := corpusRoot(t)
	before := storedSourceBody(t, root, "1024.41", repoFile(t, rawPath("1024.31")))
	code, stdout, stderr := parseAt(t, root, "1024.41")
	want := "regcorpus parse: 1024.41: " + rawPath("1024.41") + ": parse: line 4, column 4: unlabeled paragraph"
	if code != 1 || stdout != "" || !strings.HasPrefix(stderr, want) {
		t.Errorf("exit %d, stdout %q, stderr %q; want 1, nothing printed, %q", code, stdout, stderr, want)
	}
	dir := "sources/ecfr/title-12/1024.41/"
	if exists(root, dir+"tree.json") || exists(root, dir+"text.md") || readFile(t, root, metaPath("1024.41")) != before {
		t.Errorf("1024.41's files changed")
	}
}

// TestParseWritesNothingForANamingHeadingOutsideTheSlice (PR #13's round 6,
// 1a): with a heading element that names 1024.41 before or after
// the slice, and a comment under it, parse supplement-i/41 exits 1, names
// the raw file, its line and the heading, and changes no file.
func TestParseWritesNothingForANamingHeadingOutsideTheSlice(t *testing.T) {
	raw := string(repoFile(t, rawPath("supplement-i/41")))
	for _, tc := range []struct{ name, at, heading, where string }{
		{"after", "<HD1>Appendix MS to Part 1024—Mortgage Servicing Model Forms and Clauses\n</HD1>\n", "§ 1024.41(k)(5) continued", "line 479, column 1"},
		{"before", "<HD2>Introduction\n</HD2>\n", "Section 1024.41, continued", "line 7, column 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if strings.Count(raw, tc.at) != 1 {
				t.Fatalf("%q is not in the stored XML exactly once", tc.at)
			}
			root := corpusRoot(t)
			stored41(t, root, nil)
			storedSourceBody(t, root, "supplement-i/41", []byte(strings.Replace(raw, tc.at, tc.at+"<HD2>"+tc.heading+"\n</HD2>\n<P>2. Another comment.</P>\n", 1)))
			before := tree(t, root)
			code, stdout, stderr := parseAt(t, root, "supplement-i/41")
			want := "regcorpus parse: supplement-i/41: " + rawPath("supplement-i/41") + ": parse: " + tc.where +
				": malformed: a heading element outside the comments on 1024.41, \"" + tc.heading + "\", names 1024.41"
			if code != 1 || stdout != "" || !strings.HasPrefix(stderr, want) {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, nothing printed, and\n%s", code, stdout, stderr, want)
			}
			if !equalTrees(before, tree(t, root)) {
				t.Errorf("files changed")
			}
		})
	}
}

// TestParseWritesTheCiteOnlySections (plan step 9, ADR 0017): parse writes
// 1024.30's and 1024.31's tree.json, text.md and sha256_text, 1024.31 read
// as definitions, byte for byte the committed files, and a re-run prints
// "unchanged" for each and changes nothing. storedSource keeps the
// committed verified_on, which plan step 9's live run of fetch --verify
// set, beside no sha256_text, so the new sha256_text sets it to null and
// the line says so (committedTail).
func TestParseWritesTheCiteOnlySections(t *testing.T) {
	root := corpusRoot(t)
	storedSource(t, root, "1024.30")
	storedSource(t, root, "1024.31")
	sums := map[string]string{
		"1024.30": "93afe8fe8152fdc7b4f174506149d957aaa4fbe63a9bf150faf4e0214dbbe160",
		"1024.31": "6336413122f16d4c5d048d2e729679d91539106d906cc4f7f2eab07b47954c15",
	}
	for _, verb := range []string{"wrote", "unchanged"} {
		code, stdout, stderr := parseAt(t, root, "1024.30", "1024.31")
		want := ""
		for _, id := range []string{"1024.30", "1024.31"} {
			dir := "sources/ecfr/title-12/" + id + "/"
			want += id + ": " + verb + " " + dir + "tree.json\n" + id + ": " + verb + " " + dir + "text.md\n" +
				id + ": " + verb + " " + dir + "meta.yaml: sha256_text: \"" + sums[id] + "\"" + committedTail(t, id, verb) + "\n"
		}
		if code != 0 || stdout != want || stderr != "" {
			t.Fatalf("%s: exit %d, stdout %q, stderr %q; want 0 and\n%s", verb, code, stdout, stderr, want)
		}
	}
	for _, id := range []string{"1024.30", "1024.31"} {
		dir := "sources/ecfr/title-12/" + id + "/"
		for _, f := range []string{"tree.json", "text.md"} {
			if readFile(t, root, dir+f) != string(repoFile(t, dir+f)) {
				t.Errorf("%s%s is not the committed file", dir, f)
			}
		}
	}
}

// TestParseRefuses1024_31WithoutItsIntroductoryParagraph (the owner's Q1;
// H1): 1024.31's raw XML less its first <P>, the introductory paragraph,
// line and LF, re-stored with its sha256_raw, exits 1 with nothing written,
// and names the raw file and where the parser stops: the first <P> left,
// a definition, now on line 4, whose term starts at column 7, past
// "<P><I>".
func TestParseRefuses1024_31WithoutItsIntroductoryParagraph(t *testing.T) {
	const intro = "<P>For purposes of this subpart:</P>\n"
	raw := string(repoFile(t, rawPath("1024.31")))
	if strings.Count(raw, intro) != 1 {
		t.Fatalf("1024.31's raw XML does not hold %q once", intro)
	}
	root := corpusRoot(t)
	storedSourceBody(t, root, "1024.31", []byte(strings.Replace(raw, intro, "", 1)))
	before := tree(t, root)
	code, stdout, stderr := parseAt(t, root, "1024.31")
	want := "regcorpus parse: 1024.31: " + rawPath("1024.31") + `: parse: line 4, column 7: unlabeled paragraph: the first paragraph of a definitions section is its introductory paragraph: no <I>, starting "For purposes of " and ending ":"`
	if code != 1 || stdout != "" || !strings.HasPrefix(stderr, want) {
		t.Errorf("exit %d, stdout %q, stderr %q; want 1, nothing printed, and\n%s", code, stdout, stderr, want)
	}
	if !equalTrees(before, tree(t, root)) {
		t.Errorf("files changed")
	}
}

// TestParseRefusesARepeatedTerm: a 1024.31 whose second definition has
// the first's slug (D9) exits 1 with nothing written, naming the raw file
// and the reason.
func TestParseRefusesARepeatedTerm(t *testing.T) {
	m, err := meta.Parse(repoFile(t, metaPath("1024.31")))
	if err != nil {
		t.Fatal(err)
	}
	raw := rawOf(rootElement{"DIV8", "SECTION", "1024.31"},
		"<HEAD>Head.</HEAD>\n<P>For purposes of this subpart:</P>\n<P><I>Day</I> means calendar day.</P>\n<P><I>day</I> means a day.</P>\n",
		m.VersionFRCitations)
	root := corpusRoot(t)
	storedSourceBody(t, root, "1024.31", raw)
	before := tree(t, root)
	code, stdout, stderr := parseAt(t, root, "1024.31")
	if code != 1 || stdout != "" || !strings.Contains(stderr, rawPath("1024.31")+": parse: ") || !strings.Contains(stderr, `repeated: its slug, "day", is the term's in paragraph 2`) {
		t.Errorf("exit %d, stdout %q, stderr %q; want 1, nothing printed, and the repeated slug", code, stdout, stderr)
	}
	if !equalTrees(before, tree(t, root)) {
		t.Errorf("files changed")
	}
}

// TestParseAndVerifyRead1024_31AsDefinitions: 1024.41's raw XML stored as
// 1024.31's, with its sha256_raw and 1024.31's citations, is read as
// definitions, as the source table says, never as labeled paragraphs:
// parse and fetch --verify exit 1, changing nothing, with the
// introductory paragraph's reason at line 4, column 4, its "(a)".
func TestParseAndVerifyRead1024_31AsDefinitions(t *testing.T) {
	want := rawPath("1024.31") + `: parse: line 4, column 4: unlabeled paragraph: the first paragraph of a definitions section is its introductory paragraph`
	for _, cmd := range []string{"parse", "--verify"} {
		root := corpusRoot(t)
		storedSourceBody(t, root, "1024.31", repoFile(t, rawPath("1024.41")))
		before := tree(t, root)
		var code int
		var stdout, stderr string
		if cmd == "parse" {
			code, stdout, stderr = parseAt(t, root, "1024.31")
		} else {
			f, c := verifyFake(t)
			code, stdout, stderr = verifyAt(t, root, c, "2026-12-02", "1024.31")
			onlyTitlesAsked(t, f)
		}
		if code != 1 || stdout != "" || !strings.Contains(stderr, want) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want 1, nothing printed, and %q", cmd, code, stdout, stderr, want)
		}
		if !equalTrees(before, tree(t, root)) {
			t.Errorf("%s: files changed", cmd)
		}
	}
}

// TestParseExitCodesCombine: each section is parsed whatever another's
// outcome, and the larger code wins, in either order: a refused section
// (1024.30 holding an overrides.yaml, 1) beside one that can't be read (2)
// exits 2, and beside one written (0), 1.
func TestParseExitCodesCombine(t *testing.T) {
	for _, tc := range []struct {
		name     string
		readable bool
		args     []string
		code     int
	}{
		{"refused, then unreadable", false, []string{"1024.30", "1024.41"}, 2},
		{"unreadable, then refused", false, []string{"1024.41", "1024.30"}, 2},
		{"refused, then written", true, []string{"1024.30", "1024.41"}, 1},
		{"written, then refused", true, []string{"1024.41", "1024.30"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpusRoot(t)
			storedSource(t, root, "1024.41")
			storedSource(t, root, "1024.30")
			writeFile(t, root, "sources/ecfr/title-12/1024.30/overrides.yaml", "[]\n")
			if !tc.readable {
				raw := filepath.Join(root, filepath.FromSlash(rawPath("1024.41")))
				if err := os.Chmod(raw, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.Chmod(raw, 0o644) })
			}
			code, _, stderr := parseAt(t, root, tc.args...)
			if code != tc.code || !strings.Contains(stderr, "regcorpus parse: 1024.30: sources/ecfr/title-12/1024.30/overrides.yaml exists") {
				t.Errorf("exit %d, stderr %q; want %d, 1024.30 refused for its overrides.yaml", code, stderr, tc.code)
			}
			if !tc.readable && !strings.Contains(stderr, "regcorpus parse: 1024.41: ") {
				t.Errorf("stderr %q lacks 1024.41's error", stderr)
			}
		})
	}
}

func TestParseOverridesExitOne(t *testing.T) {
	root := corpusRoot(t)
	before := storedSource(t, root, "1024.41")
	writeFile(t, root, "sources/ecfr/title-12/1024.41/overrides.yaml", "[]\n")
	code, stdout, stderr := parseAt(t, root, "1024.41")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "overrides.yaml") {
		t.Errorf("exit %d, stdout %q, stderr %q; want 1 naming overrides.yaml", code, stdout, stderr)
	}
	if exists(root, "sources/ecfr/title-12/1024.41/tree.json") || readFile(t, root, metaPath("1024.41")) != before {
		t.Errorf("files were written")
	}
}

func TestParseUsage(t *testing.T) {
	root := corpusRoot(t)
	for _, tc := range []struct {
		name   string
		root   string
		args   []string
		code   int
		stdout string // prefix
		stderr string // prefix
	}{
		{"help", root, []string{"-h"}, 0, "usage: regcorpus parse", ""},
		{"--help", root, []string{"--help"}, 0, "usage: regcorpus parse", ""},
		{"no section", root, nil, 2, "", "regcorpus parse: no section"},
		// A usage error's line, then the usage (worklist round 3, §1: the
		// usage is written apart, a line at a time).
		{"a flag", root, []string{"--all"}, 2, "", "regcorpus parse: \"--all\": parse takes no flags\nusage: regcorpus parse"},
		{"a flag after a section", root, []string{"1024.41", "-n"}, 2, "", `regcorpus parse: "-n": parse takes no flags`},
		{"unknown section", root, []string{"1024.99"}, 2, "", `regcorpus parse: unknown section "1024.99" (known: 1024.41, supplement-i/41, 1024.30, 1024.31)`},
		{"not the corpus root", t.TempDir(), []string{"1024.41"}, 2, "", "regcorpus parse: "},
		{"no meta.yaml", root, []string{"1024.41"}, 1, "", "regcorpus parse: 1024.41: " + metaPath("1024.41") + " does not exist"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := parseAt(t, tc.root, tc.args...)
			if code != tc.code || !strings.HasPrefix(stdout, tc.stdout) || (tc.stdout == "" && stdout != "") ||
				!strings.HasPrefix(stderr, tc.stderr) || (tc.stderr == "" && stderr != "") {
				t.Errorf("exit %d, stdout %q, stderr %q; want %d, %q, %q", code, stdout, stderr, tc.code, tc.stdout, tc.stderr)
			}
		})
	}
}

// TestParseUsageGivesExitCodes: -h names every exit code (AGENTS.md: each
// command's -h gives them), which sources parse writes, what a failure
// part-way leaves, that exit 1 writes nothing for that section, a comment's
// ID, which of tree.json's nodes have a sha256, what text.md and
// sha256_text cover for each kind of source, what a comment heading must
// name and lacks, which line breaks closing a heading are layout, what ends
// the slice, which heading elements inside it fail, and which blocks outside
// it do (round 5's addendum; round 6, 1a) and which comments there are
// neither read nor refused, that supplement-i/41's check includes
// 1024.41's, and what text.md can't hold: a line break but one LF ending the
// citation note, and a part that would show as an empty line, only in what
// goes in it; and how 1024.31 is read as definitions, its introductory
// paragraph required and no anchor, and its anchor IDs (plan step 9).
func TestParseUsageGivesExitCodes(t *testing.T) {
	_, stdout, _ := parseAt(t, corpusRoot(t), "-h")
	usage := strings.Join(strings.Fields(stdout), " ")
	for _, want := range []string{
		"Exit 0:", "Exit 1:", "Exit 2:", "offline", "overrides.yaml", "1024.41, supplement-i/41, 1024.30 or 1024.31",
		"a re-run writes the rest", "nothing written for that section",
		"1024-41-b-2-i-interp-1", "must name one paragraph of 1024.41's stored tree", "no ID or sha256 of its own",
		"any other heading element, one naming 1024.41 among them, are refused",
		"each anchor's node with the sha256 of its normalized own text (a Supplement I comment heading, or 1024.31's introductory paragraph, no anchor, has none)",
		// Plan step 9 (ADR 0017): 1024.31's definitions form.
		"1024.31 is read as definitions, as the source table says",
		`Its first <P> must be its introductory paragraph, with no <I>, starting "For purposes of " and ending ":", or 1024.31 is refused`,
		`one <I> opening it holds the whole term, ASCII letters and single spaces only, then one space and "means " or "has the meaning "`,
		"anchored by the term in lowercase, a hyphen for each space (1024-31-day)",
		"(1024-31-successor-in-interest-1); a letter label there is refused",
		`A term holding the word "or" or "interp", or with another term's ID, is refused.`,
		`no markup but the "# " that starts its heading line`,
		"anywhere but one LF ending it", "shows as an empty line",
		// Round 6, 1a: exactly what is refused outside the slice, and the
		// limit; C-A6: which section ends it.
		`to the next one that opens the comments on another section of part 1024 ("§ 1024.42—…", "Section 1024.38—…") or on an appendix ("Appendix MS …"), or to the appendix's end`,
		`Outside it, before or after, parse also refuses any other heading element that starts by naming 1024.41 ("§" or "Section", one White_Space character and 1024.41, with no letter or digit right after it), such as "§ 1024.41(k)(5) continued" or a second one that opens the comments on 1024.41, and a <P>, heading element or XREF in the form of a 41() comment heading, starting "41(" or "Paragraph 41(".`,
		"A comment on 1024.41 outside the slice, under no form parse refuses, is neither read nor refused.",
		// Round 6, C-R5: what text.md and sha256_text hold for a slice.
		"the section, or supplement-i/41's slice, as it reads, generated from the tree: its heading (a section's HEAD, or the heading that opens the slice), each paragraph and a section's citation note, verbatim",
		"(the sha256 of that heading and the paragraphs, normalized as one string, a section's citation note left out)",
		// Round 6, C-A4 and A-F5: which closing LF and spaces are layout.
		"the last LF and up to 12 spaces after it are layout, not text, when nothing but spaces follows that LF, the LF and each of those spaces are written as themselves, and no CR, so written, comes right before the LF; a CR is never layout, and a section's HEAD has no layout",
		// Round 6, C-R4: 1024.41 is checked for the slice; C-A5: what
		// text.md can't show, only what goes in it.
		"there is no overrides.yaml, for supplement-i/41 the stored 1024.41 passes the check text makes of it, the raw XML parses as the kind and form the source table says",
		`1024.31 as definitions and every other section as labeled paragraphs`,
		"the check above refuses, for supplement-i/41 its check of 1024.41 among it (no meta.yaml: run regcorpus fetch first)",
		"or holds a heading, a paragraph or a citation note to go in text.md (for supplement-i/41, only the slice's heading and paragraphs) that text.md can't show as it reads",
		// ADR 0018: the binding.
		"keeping every other field but verified_on and verified_sha256_text: when sha256_text changes, or verified_on is a date not bound to sha256_text (verified_sha256_text absent or another), verified_on, if present, is set to null in the same write, since it vouches for no text this sha256_text names (only fetch --verify sets a date); and a verified_sha256_text beside a date so set to null, or beside no date, is removed (ADR 0018).",
		// The ship gate's R4: the line says what the writer's rule
		// changed, as meta set's does; round 2's S2: which rule set a
		// date to null, and that a removed hash is added to the line.
		`meta.yaml's line gives its sha256_text and, when it has one, its verified_on and verified_sha256_text, but a verified_on date the write set to null: the line ends instead with "verified_on: null" and the rule that set it, "sha256_text changed" or "it was a date not bound to sha256_text". When the write removed a verified_sha256_text beside no date, the line ends by saying so. meta set's line ends in the same words.`,
	} {
		if !strings.Contains(usage, want) {
			t.Errorf("usage lacks %q:\n%s", want, stdout)
		}
	}
}
