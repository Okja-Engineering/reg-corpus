// Tests for `regcorpus fetch --verify` (R1; plan step 6, ADR 0014),
// offline.
package ecfr

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

const dir41 = "sources/ecfr/title-12/1024.41/"

// verifiedAs sets m's verified_on to v (nil: absent) as fetch --verify
// leaves it: a date bound to m's sha256_text by verified_sha256_text, or
// null or absent beside none (ADR 0018).
func verifiedAs(m *meta.Meta, v *meta.NullDate) {
	m.VerifiedOn, m.VerifiedSHA256Text = v, ""
	if v != nil && v.Valid {
		m.VerifiedSHA256Text = m.SHA256Text
	}
}

// stored41 puts 1024.41's committed raw XML, tree.json and text.md into
// root, and its committed meta.yaml with verified_on set to v (nil:
// absent; verifiedAs), and returns that meta.yaml.
func stored41(t *testing.T, root string, v *meta.NullDate) string {
	t.Helper()
	m, err := meta.Parse(repoFile(t, metaPath("1024.41")))
	if err != nil {
		t.Fatal(err)
	}
	verifiedAs(&m, v)
	b, err := meta.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{rawPath("1024.41"), dir41 + "tree.json", dir41 + "text.md"} {
		writeFile(t, root, p, string(repoFile(t, p)))
	}
	writeFile(t, root, metaPath("1024.41"), string(b))
	return string(b)
}

// dirSupp is Supplement I's comments on 1024.41 (plan step 8, ADR 0016).
const dirSupp = "sources/ecfr/title-12/supplement-i/41/"

// storedSupp puts supplement-i/41's committed raw XML, tree.json, text.md
// and meta.yaml into root, as committed, and returns that meta.yaml. Its
// headings resolve against 1024.41 (stored41).
func storedSupp(t *testing.T, root string) string {
	t.Helper()
	for _, p := range []string{rawPath("supplement-i/41"), dirSupp + "tree.json", dirSupp + "text.md", metaPath("supplement-i/41")} {
		writeFile(t, root, p, string(repoFile(t, p)))
	}
	return readFile(t, root, metaPath("supplement-i/41"))
}

// storedSuppOn is storedSupp with verified_on set to v (nil: absent;
// verifiedAs).
func storedSuppOn(t *testing.T, root string, v *meta.NullDate) string {
	t.Helper()
	storedSupp(t, root)
	m, err := meta.Parse(repoFile(t, metaPath("supplement-i/41")))
	if err != nil {
		t.Fatal(err)
	}
	verifiedAs(&m, v)
	b, err := meta.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, metaPath("supplement-i/41"), string(b))
	return string(b)
}

// withVerifiedOn is meta.yaml b, which has neither, with line added after
// ecfr_up_to_date_as_of (spec order: verified_on comes before sha256_raw)
// and, when line sets a date, verified_sha256_text, b's sha256_text, last
// (ADR 0018).
func withVerifiedOn(t *testing.T, b, line string) string {
	t.Helper()
	i := strings.Index(b, "sha256_raw: ")
	if i < 0 || strings.Contains(b, "verified_") {
		t.Fatalf("no sha256_raw, or a verified_ field, in %q", b)
	}
	out := b[:i] + line + "\n" + b[i:]
	if line != "verified_on: null" {
		_, sum, ok := strings.Cut(b, "\nsha256_text: ")
		if !ok {
			t.Fatalf("no sha256_text in %q", b)
		}
		out += "verified_sha256_text: " + sum
	}
	return out
}

// boundTail is what follows verified_on, verified, in a line --verify or
// parse prints: verified_sha256_text, sum, when verified is a date (ADR
// 0018).
func boundTail(verified, sum string) string {
	if verified == "null" {
		return ""
	}
	return `, verified_sha256_text: "` + sum + `"`
}

// The govinfo paths the fake serves for 1024.30 and 1024.31 (plan step 9),
// as for 1024.41: the link service, which redirects on the same host to
// the granule, committed from the live run that set their verified_on.
var citeOnlyGranules = []struct{ id, link, content, granule string }{
	{"1024.30", "/link/cfr/12/1024?link-type=xml&sectionnum=30&year=2026",
		"/content/pkg/CFR-2026-title12-vol8/xml/CFR-2026-title12-vol8-sec1024-30.xml",
		"internal/govinfo/testdata/CFR-2026-title12-vol8-sec1024-30.xml"},
	{"1024.31", "/link/cfr/12/1024?link-type=xml&sectionnum=31&year=2026",
		"/content/pkg/CFR-2026-title12-vol8/xml/CFR-2026-title12-vol8-sec1024-31.xml",
		"internal/govinfo/testdata/CFR-2026-title12-vol8-sec1024-31.xml"},
}

// verifyFake is newFake serving 1024.41's, 1024.30's and 1024.31's
// committed raw XML at their stored dates and govinfo's committed 2026
// granule of each behind the link service, as govinfo served them.
func verifyFake(t *testing.T) (*fakeECFR, *Client) {
	t.Helper()
	f, c := newFake(t)
	f.set(xmlURI("2025-07-15", "1024.41"), reply{body: string(repoFile(t, rawPath("1024.41")))})
	f.set(xmlURI("2018-04-19", "1024.30"), reply{body: string(repoFile(t, rawPath("1024.30")))})
	f.set(xmlURI("2025-07-15", "1024.31"), reply{body: string(repoFile(t, rawPath("1024.31")))})
	for _, g := range citeOnlyGranules {
		f.set(g.link, govRedirect(g.content))
		f.set(g.content, reply{body: string(repoFile(t, g.granule))})
	}
	f.set(govLink41, govRedirect(govContent41))
	f.set(govContent41, reply{body: string(repoFile(t, granule41))})
	return f, c
}

func verifyAt(t *testing.T, root string, c *Client, day string, args ...string) (int, string, string) {
	t.Helper()
	return fetchAt(t, root, c, day, append([]string{"--verify"}, args...)...)
}

var (
	text41 = "ecda50e7ce958e2fd19a8f1843b3c60bde0dcf533cc2c313cb9c1e1960760fe1"
	raw41  = "3b69726d99fb64837c2f0767f257cff830a1d3602f16a9749615c31f9ace840b"
)

// cache41 is where --verify keeps the granule with sha256 sum.
func cache41(sum string) string { return ".cache/govinfo/2026/title-12/1024.41/" + sum + ".xml" }

// verifyLines is what --verify 1024.41 prints when everything matches:
// metaVerb and verified for meta.yaml, then cacheVerb for the granule's
// cache file, kept only once verified_on is decided and written.
func verifyLines(t *testing.T, c *Client, cacheVerb, metaVerb, verified string) string {
	g := l0.SHA256Hex(repoFile(t, granule41))
	return "1024.41: stored: tree.json, text.md and sha256_text are as regcorpus parse derives them from " + rawPath("1024.41") + "\n" +
		"1024.41: overrides: none\n" +
		"1024.41: version: eCFR's latest 2025-07-15, stored source_version_date 2025-07-15: equal\n" +
		"1024.41: tree: equal (91 nodes: the same paths in the same order, each with the same sha256)\n" +
		"1024.41: sha256_text: equal, " + text41 + "\n" +
		"1024.41: citation note: equal (normalized)\n" +
		"1024.41: sha256_raw: fresh " + raw41 + ", stored " + raw41 + " (information only)\n" +
		"1024.41: govinfo: " + c.Govinfo + govContent41 + " (DATE 2026-01-01, sha256 " + g + ")\n" +
		"1024.41: govinfo 2026 edition: the heading and each of the 75 paragraphs equal the stored version's, normalized, and the text hashes to sha256_text\n" +
		"1024.41: " + metaVerb + " " + metaPath("1024.41") + ": verified_on: " + verified + boundTail(verified, text41) + "\n" +
		"1024.41: govinfo: " + cacheVerb + " " + cache41(g) + "\n"
}

// sourcesOf is tree(t, root) restricted to sources/: what --verify may
// change.
func sourcesOf(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for p, v := range tree(t, root) {
		if strings.HasPrefix(p, "sources/") {
			out[p] = v
		}
	}
	return out
}

// asked reports whether any request's path starts with prefix.
func asked(f *fakeECFR, prefix string) bool {
	for _, r := range f.requests() {
		if strings.HasPrefix(r.URL.Path, prefix) {
			return true
		}
	}
	return false
}

// TestVerifyWritesOneLineThenChangesNothing: a match writes verified_on,
// the UTC date of the run, as one added line of meta.yaml; a later run that
// still matches prints "unchanged" and changes no byte (F5: V-a).
func TestVerifyWritesOneLineThenChangesNothing(t *testing.T) {
	_, c := verifyFake(t)
	root := corpusRoot(t)
	before := stored41(t, root, nil)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
	if want := verifyLines(t, c, "stored", "wrote", `"2026-11-25"`); code != 0 || stdout != want || stderr != "" {
		t.Fatalf("exit %d, stdout\n%s\nstderr %q; want 0 and\n%s", code, stdout, stderr, want)
	}
	if got, want := readFile(t, root, metaPath("1024.41")), withVerifiedOn(t, before, `verified_on: "2026-11-25"`); got != want {
		t.Fatalf("meta.yaml\n%s\nwant one added line\n%s", got, want)
	}
	srcs := sourcesOf(t, root)
	code, stdout, stderr = verifyAt(t, root, c, "2026-12-03", "1024.41")
	if want := verifyLines(t, c, "unchanged", "unchanged", `"2026-11-25"`); code != 0 || stdout != want || stderr != "" {
		t.Fatalf("second run: exit %d, stdout\n%s\nstderr %q; want 0 and\n%s", code, stdout, stderr, want)
	}
	if after := sourcesOf(t, root); !equalTrees(srcs, after) {
		t.Errorf("the second run changed files under sources/")
	}
}

// otherText is a sha256_text no source holds.
const otherText = "2222222222222222222222222222222222222222222222222222222222222222"

// setBinding sets verified_on to v (nil: absent) and verified_sha256_text to
// h ("": absent) in source id's meta.yaml in root, whatever the pairing (ADR
// 0018's states S1 to S7), and returns that meta.yaml.
func setBinding(t *testing.T, root, id string, v *meta.NullDate, h meta.SHA256) string {
	t.Helper()
	m, err := meta.Parse([]byte(readFile(t, root, metaPath(id))))
	if err != nil {
		t.Fatal(err)
	}
	m.VerifiedOn, m.VerifiedSHA256Text = v, h
	b, err := meta.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, metaPath(id), string(b))
	return string(b)
}

// TestVerifyKeepsABoundDateAndReplacesAnyOther: a match keeps a date bound
// to sha256_text (F5: V-a), and replaces any other verified_on, with or
// without a verified_sha256_text, by the run's UTC date bound to the
// sha256_text it checked (ADR 0018, the owner's Q1 and Q4).
func TestVerifyKeepsABoundDateAndReplacesAnyOther(t *testing.T) {
	date := &meta.NullDate{Date: "2026-11-20", Valid: true}
	for _, tc := range []struct {
		name     string
		v        *meta.NullDate
		h        meta.SHA256
		verb     string
		verified string
	}{
		{"S1 a date bound to sha256_text", date, meta.SHA256(text41), "unchanged", `"2026-11-20"`},
		{"S2 a date with no hash", date, "", "wrote", `"2026-11-25"`},
		{"S3 a date bound to another sha256_text", date, otherText, "wrote", `"2026-11-25"`},
		{"S4 null", &meta.NullDate{}, "", "wrote", `"2026-11-25"`},
		{"S5 null beside a hash", &meta.NullDate{}, meta.SHA256(text41), "wrote", `"2026-11-25"`},
		{"S6 absent beside a hash", nil, meta.SHA256(text41), "wrote", `"2026-11-25"`},
		{"S7 absent", nil, "", "wrote", `"2026-11-25"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, c := verifyFake(t)
			root := corpusRoot(t)
			stored41(t, root, nil)
			setBinding(t, root, "1024.41", tc.v, tc.h)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if want := verifyLines(t, c, "stored", tc.verb, tc.verified); code != 0 || stdout != want || stderr != "" {
				t.Fatalf("exit %d, stdout\n%s\nstderr %q; want 0 and\n%s", code, stdout, stderr, want)
			}
			got := readFile(t, root, metaPath("1024.41"))
			if want := "\nverified_on: " + tc.verified + "\n"; !strings.Contains(got, want) || !strings.HasSuffix(got, "\nverified_sha256_text: \""+text41+"\"\n") {
				t.Errorf("meta.yaml\n%s\nwant verified_on: %s, and verified_sha256_text %s last", got, tc.verified, text41)
			}
		})
	}
}

// TestVerifyPassesAByteOnlyReissue: a fresh fetch whose bytes differ but
// whose normalized text is the same is the same version (F1: A): both
// sha256_raw values and the nodes whose raw text differs are printed as
// information, and verified_on is written.
func TestVerifyPassesAByteOnlyReissue(t *testing.T) {
	f, c := verifyFake(t)
	fresh := strings.Replace(string(repoFile(t, rawPath("1024.41"))), "shall exercise reasonable diligence", "shall  exercise reasonable"+string(rune(0xA0))+"diligence", 1)
	f.set(xmlURI("2025-07-15", "1024.41"), reply{body: fresh})
	root := corpusRoot(t)
	stored41(t, root, nil)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
	for _, want := range []string{
		"1024.41: tree: equal (91 nodes: the same paths in the same order, each with the same sha256)\n",
		"1024.41: sha256_text: equal, " + text41 + "\n",
		"1024.41: sha256_raw: fresh " + l0.SHA256Hex([]byte(fresh)) + ", stored " + raw41 + " (information only)\n",
		"1024.41: raw text differs, normalized alike (information only): 1024-41-b-1\n",
		"1024.41: wrote " + metaPath("1024.41") + ": verified_on: \"2026-11-25\"" + boundTail(`"2026-11-25"`, text41) + "\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q", want)
		}
	}
	if code != 0 || stderr != "" {
		t.Errorf("exit %d, stderr %q; want 0 and empty\n%s", code, stderr, stdout)
	}
	if got := readFile(t, root, rawPath("1024.41")); got != string(repoFile(t, rawPath("1024.41"))) {
		t.Errorf("the stored raw XML changed")
	}
}

// noteOf is the text of the one citation note in raw, an eCFR XML whose
// note holds no markup, as the parser reads it.
func noteOf(t *testing.T, raw string) string {
	t.Helper()
	_, rest, ok := strings.Cut(raw, `<CITA TYPE="N">`)
	note, _, ok2 := strings.Cut(rest, "</CITA>")
	if !ok || !ok2 || strings.Contains(note, "<") {
		t.Fatalf("no plain citation note in the raw XML")
	}
	return note
}

// quotedNote is a note as --verify names it: normalized (decision 13
// alone) and quoted.
func quotedNote(t *testing.T, note string) string {
	t.Helper()
	n, err := anchors.Normalize(note)
	if err != nil {
		t.Fatal(err)
	}
	return strconv.Quote(n)
}

// TestVerifyComparesTheCitationNote (ADR 0018, the owner's Q2 and Q6): the
// stored raw XML's citation note (<CITA>; for supplement-i/41 the whole
// appendix's) must be the fresh fetch's, each normalized by decision 13
// alone, a final line break included. A note that differs, or is on one
// side only, is a finding: exit 1, both notes named on stdout and in the
// error, govinfo never asked, nothing written. An empty note is not no
// note, a section's or the appendix's, stored or fresh. Notes alike once
// normalized, no note on either side, and a byte-only change outside
// Supplement I's slice still pass.
func TestVerifyComparesTheCitationNote(t *testing.T) {
	raw41, rawS := string(repoFile(t, rawPath("1024.41"))), string(repoFile(t, rawPath("supplement-i/41")))
	raw30, raw31 := string(repoFile(t, rawPath("1024.30"))), string(repoFile(t, rawPath("1024.31")))
	note41, noteS := noteOf(t, raw41), noteOf(t, rawS)
	cita := func(raw string) string { return `<CITA TYPE="N">` + noteOf(t, raw) + "</CITA>" }
	replaced := func(raw, old, new string) string {
		t.Helper()
		if strings.Count(raw, old) != 1 {
			t.Fatalf("%q is not in the raw XML once", old)
		}
		return strings.Replace(raw, old, new, 1)
	}
	noCITA41 := replaced(raw41, cita(raw41)+"\n", "")
	emptyCITA41 := replaced(raw41, cita(raw41), `<CITA TYPE="N"></CITA>`)
	// storedAs stores raw as 1024.41's version, citing nothing, as a note
	// that is empty or missing cites nothing.
	storedAs := func(raw string) func(t *testing.T) string {
		return func(t *testing.T) string {
			root := corpusRoot(t)
			storeVersion(t, root, raw)
			m, err := meta.Parse([]byte(readFile(t, root, metaPath("1024.41"))))
			if err != nil {
				t.Fatal(err)
			}
			m.VersionFRCitations = nil
			b, err := meta.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, root, metaPath("1024.41"), string(b))
			return root
		}
	}
	date := &meta.NullDate{Date: "2026-11-20", Valid: true}
	for _, tc := range []struct {
		name, id string
		fresh    string                    // the fresh fetch's raw XML
		store    func(t *testing.T) string // a corpus root, the stored source in it
		line     string                    // the note's line on stdout, after "<id>: citation note: "
		code     int
	}{
		{"a word of 1024.41's note", "1024.41", replaced(raw41, "May 16, 2025]", "May 17, 2025]"), nil,
			"differs: stored " + quotedNote(t, note41) + ", fresh " + quotedNote(t, strings.Replace(note41, "May 16, 2025]", "May 17, 2025]", 1)), 1},
		{"1024.41's fresh note without its final line break", "1024.41", replaced(raw41, "2025]\n</CITA>", "2025]</CITA>"), nil,
			"differs: stored " + quotedNote(t, note41) + ", fresh " + quotedNote(t, strings.TrimSuffix(note41, "\n")), 1},
		{"1024.41's stored note without its final line break", "1024.41", raw41,
			func(t *testing.T) string {
				root := corpusRoot(t)
				storeVersion(t, root, replaced(raw41, "2025]\n</CITA>", "2025]</CITA>"))
				return root
			},
			"differs: stored " + quotedNote(t, strings.TrimSuffix(note41, "\n")) + ", fresh " + quotedNote(t, note41), 1},
		{"1024.41's fresh fetch with no note", "1024.41", noCITA41, nil,
			"differs: stored " + quotedNote(t, note41) + ", fresh none", 1},
		{"1024.41's fresh note empty", "1024.41", emptyCITA41, nil,
			"differs: stored " + quotedNote(t, note41) + `, fresh ""`, 1},
		// An empty note is not no note, either way round.
		{"1024.41's stored note empty, the fresh fetch with none", "1024.41", noCITA41, storedAs(emptyCITA41),
			`differs: stored "", fresh none`, 1},
		{"1024.41's stored version with no note, the fresh note empty", "1024.41", emptyCITA41, storedAs(noCITA41),
			`differs: stored none, fresh ""`, 1},
		{"a page of the appendix's note, its 90 FR 20793 kept", "supplement-i/41", replaced(rawS, "88 FR 16542", "88 FR 16543"), nil,
			"differs: stored " + quotedNote(t, noteS) + ", fresh " + quotedNote(t, strings.Replace(noteS, "88 FR 16542", "88 FR 16543", 1)), 1},
		{"the appendix's fresh note empty", "supplement-i/41", replaced(rawS, cita(rawS), `<CITA TYPE="N"></CITA>`), nil,
			"differs: stored " + quotedNote(t, noteS) + `, fresh ""`, 1},
		{"the appendix's fresh fetch with no note", "supplement-i/41", replaced(rawS, cita(rawS), ""), nil,
			"differs: stored " + quotedNote(t, noteS) + ", fresh none", 1},
		{"a word of 1024.30's note", "1024.30", replaced(raw30, "Oct. 19, 2016]", "Oct. 20, 2016]"), nil,
			"differs: stored " + quotedNote(t, noteOf(t, raw30)) + ", fresh " + quotedNote(t, strings.Replace(noteOf(t, raw30), "Oct. 19, 2016]", "Oct. 20, 2016]", 1)), 1},
		{"a word of 1024.31's note", "1024.31", replaced(raw31, "May 16, 2025]", "May 17, 2025]"), nil,
			"differs: stored " + quotedNote(t, noteOf(t, raw31)) + ", fresh " + quotedNote(t, strings.Replace(noteOf(t, raw31), "May 16, 2025]", "May 17, 2025]", 1)), 1},
		// Guard rows: each exits 0. Before ADR 0018 each did too, without
		// the citation note line it now prints.
		{"no note on either side", "1024.41", noCITA41, storedAs(noCITA41),
			"none, stored or fresh", 0},
		{"White_Space runs and a no-break space in the note", "1024.41", replaced(raw41, "[78 FR 10876, Feb. 14, 2013,", "[78 FR 10876,  Feb. 14,\t2013,"), nil,
			"equal (normalized)", 0},
		// ADR 0018's correction to Q6, the chief of staff's: a second final
		// line break collapses with the first under decision 13, so the
		// notes compare equal; only a dropped one differs. (A section's
		// fresh XML with it doesn't build:
		// TestVerifyRefusesASectionNoteWithASecondFinalBreak.)
		{"the appendix's fresh note with a second final line break", "supplement-i/41", replaced(rawS, "2025]\n</CITA>", "2025]\n\n</CITA>"), nil,
			"equal (normalized)", 0},
		{"a byte-only change in the appendix outside the slice", "supplement-i/41", replaced(rawS, "Coverage of RESPA", "Coverage  of RESPA"), nil,
			"equal (normalized)", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			f.set(xmlURI("2025-07-15", "supplement-i/41"), reply{body: rawS})
			f.set(govContentSupp, reply{body: string(repoFile(t, granuleSupp))})
			f.set(xmlURI(latest[tc.id], tc.id), reply{body: tc.fresh})
			var root string
			switch {
			case tc.store != nil:
				root = tc.store(t)
			case tc.id == "supplement-i/41":
				root, _ = suppRoot(t, date)
			case tc.id == "1024.41":
				root = corpusRoot(t)
				stored41(t, root, date)
			default:
				root = corpusRoot(t)
				storedCommittedOn(t, root, tc.id, date)
			}
			before := sourcesOf(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", tc.id)
			if want := tc.id + ": citation note: " + tc.line + "\n"; code != tc.code || !strings.Contains(stdout, want) {
				t.Errorf("exit %d, stdout\n%s\nstderr %q; want %d and %q", code, stdout, stderr, tc.code, want)
			}
			if tc.code == 0 {
				if stderr != "" {
					t.Errorf("stderr %q", stderr)
				}
				return
			}
			finding := "regcorpus fetch: " + tc.id + ": eCFR's fresh fetch of " + latest[tc.id] + " differs from the stored version: citation note: " +
				strings.TrimPrefix(tc.line, "differs: ") + "; nothing is written (R1)\n"
			if stderr != finding {
				t.Errorf("stderr %q; want %q", stderr, finding)
			}
			if !equalTrees(before, sourcesOf(t, root)) {
				t.Errorf("files changed under sources/")
			}
			if asked(f, "/link/") || asked(f, "/content/") {
				t.Errorf("govinfo was asked after a note that differs")
			}
		})
	}
}

// TestVerifyRefusesASectionNoteWithASecondFinalBreak (ADR 0018's correction
// to Q6, the chief of staff's): for a section, whose note text.md shows on
// one line, a fresh note with a second final line break makes eCFR's fresh
// XML fail to build as parse builds it, before the notes are compared, so
// --verify exits 1 and writes nothing, as for any fresh XML that doesn't
// build; the appendix's note, outside text.md, compares equal
// (TestVerifyComparesTheCitationNote).
func TestVerifyRefusesASectionNoteWithASecondFinalBreak(t *testing.T) {
	raw41 := string(repoFile(t, rawPath("1024.41")))
	if strings.Count(raw41, "2025]\n</CITA>") != 1 {
		t.Fatal("1024.41's note doesn't end in one line break")
	}
	f, c := verifyFake(t)
	f.set(xmlURI(latest["1024.41"], "1024.41"), reply{body: strings.Replace(raw41, "2025]\n</CITA>", "2025]\n\n</CITA>", 1)})
	root := corpusRoot(t)
	stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
	before := sourcesOf(t, root)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
	if want := "doesn't build as regcorpus parse builds the stored version: anchors: 1024.41 CITA holds a line break"; code != 1 || !strings.Contains(stderr, want) || strings.Contains(stdout, "citation note:") {
		t.Errorf("exit %d, stdout\n%s\nstderr %q; want 1, no note compared, and %q", code, stdout, stderr, want)
	}
	if !equalTrees(before, sourcesOf(t, root)) {
		t.Errorf("files changed under sources/")
	}
	if asked(f, "/link/") || asked(f, "/content/") {
		t.Errorf("govinfo was asked")
	}
}

// TestVerifyEcfrMismatchesWriteNothing: a newer version, a removal, or a
// fresh fetch whose normalized text changed exits 1, names what differs
// (the changed nodes), writes nothing, and never asks govinfo (F4 c, F6).
func TestVerifyEcfrMismatchesWriteNothing(t *testing.T) {
	newer := strings.Replace(versions41, `],"meta"`, `,{"date":"2026-01-10","amendment_date":"2026-01-10","issue_date":"2026-01-10","identifier":"1024.41","substantive":true,"removed":false,"type":"section"}],"meta"`, 1)
	removed := strings.Replace(newer, `"date":"2026-01-10","amendment_date":"2026-01-10","issue_date":"2026-01-10","identifier":"1024.41","substantive":true,"removed":false`,
		`"date":"2026-01-10","amendment_date":"2026-01-10","issue_date":"2026-01-10","identifier":"1024.41","substantive":true,"removed":true`, 1)
	raw := string(repoFile(t, rawPath("1024.41")))
	for _, tc := range []struct {
		name   string
		uri    string
		reply  reply
		stdout []string
		stderr []string
		xml    bool // whether the eCFR XML is fetched
	}{
		{"a newer version", versionsURI("1024.41"), reply{body: newer},
			[]string{"1024.41: version: eCFR's latest 2026-01-10, stored source_version_date 2025-07-15: newer versions 2026-01-10\n"},
			[]string{"2026-01-10", "2025-07-15", "fetch --latest"}, false},
		{"the latest removed it", versionsURI("1024.41"), reply{body: removed}, nil,
			[]string{"2026-01-10 (removed)", "fetch --latest"}, false},
		{"a word changed", xmlURI("2025-07-15", "1024.41"), reply{body: strings.Replace(raw, "application 45 days or more", "application 46 days or more", 1)},
			[]string{"1024.41: tree: differs: 1024-41-b-2-i changed\n", "1024.41: sha256_text: differs, fresh "},
			[]string{"1024-41-b-2-i changed", "nothing is written"}, true},
		{"a paragraph added", xmlURI("2025-07-15", "1024.41"), reply{body: strings.Replace(raw, "<CITA", "<P>(l) Added.</P>\n<CITA", 1)},
			[]string{"1024.41: tree: differs: 1024-41-l added\n"},
			[]string{"1024-41-l added"}, true},
		{"a fresh fetch that doesn't parse", xmlURI("2025-07-15", "1024.41"), reply{body: strings.Replace(raw, "(b) <I>Receipt", "(c) <I>Receipt", 1)},
			nil, []string{"parse: line"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			f.set(tc.uri, tc.reply)
			root := corpusRoot(t)
			stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
			srcs := tree(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != 1 || !strings.HasPrefix(stderr, "regcorpus fetch: 1024.41: ") {
				t.Errorf("exit %d, stderr %q; want 1 and an error for 1024.41", code, stderr)
			}
			for _, w := range tc.stdout {
				if !strings.Contains(stdout, w) {
					t.Errorf("stdout %q lacks %q", stdout, w)
				}
			}
			for _, w := range tc.stderr {
				if !strings.Contains(stderr, w) {
					t.Errorf("stderr %q lacks %q", stderr, w)
				}
			}
			if strings.Contains(stdout, "wrote") || strings.Contains(stdout, "govinfo") {
				t.Errorf("stdout %q; want no govinfo line and nothing written", stdout)
			}
			if after := tree(t, root); !equalTrees(srcs, after) {
				t.Errorf("files changed: before %v, after %v", keysOf(srcs), keysOf(after))
			}
			if asked(f, "/link/") || asked(f, "/content/") {
				t.Errorf("govinfo was asked; want it never asked after an eCFR mismatch (F4 c)")
			}
			if got := asked(f, apiPath+"/full/"); got != tc.xml {
				t.Errorf("eCFR XML fetched: %t, want %t", got, tc.xml)
			}
		})
	}
}

// unbound is meta.yaml b, whose verified_on line is date and which binds it
// by verified_sha256_text, with verified_on null and no
// verified_sha256_text: what a govinfo mismatch writes (ADR 0018).
func unbound(t *testing.T, b, date string) string {
	t.Helper()
	i := strings.Index(b, "verified_sha256_text: ")
	if i < 0 || !strings.Contains(b, date+"\n") {
		t.Fatalf("no %s bound by verified_sha256_text in %q", date, b)
	}
	return strings.Replace(b[:i], date+"\n", "verified_on: null\n", 1)
}

// TestVerifyGovinfoMismatchWritesNull: a granule whose normalized text
// differs by one word writes verified_on: null over an earlier date, bound
// to sha256_text, and removes verified_sha256_text (ADR 0018), prints each
// differing paragraph, and exits 1 (F4 a, b; F8: E-a); a re-run that still
// differs leaves null as it is.
func TestVerifyGovinfoMismatchWritesNull(t *testing.T) {
	f, c := verifyFake(t)
	g := strings.Replace(string(repoFile(t, granule41)), "application 45 days or more", "application 46 days or more", 1)
	f.set(govContent41, reply{body: g})
	root := corpusRoot(t)
	before := stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
	for i, verb := range []string{"wrote", "unchanged"} {
		code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
		for _, want := range []string{
			"1024.41: govinfo 2026 edition: differs: its normalized text hashes to ",
			", not sha256_text " + text41 + "\n",
			"1024.41: govinfo differs at the stored version's paragraph 3 of 75, govinfo's paragraph 3 of 75:\n",
			`1024.41:   stored:  "(2) Review of loss mitigation application submission-(i) Requirements. If a servicer receives a loss mitigation application 45 days or more`,
			`1024.41:   govinfo: "(2) Review of loss mitigation application submission-(i) Requirements. If a servicer receives a loss mitigation application 46 days or more`,
			"1024.41: " + verb + " " + metaPath("1024.41") + ": verified_on: null\n",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("run %d: stdout lacks %q\n%s", i+1, want, stdout)
			}
		}
		if strings.Count(stdout, "govinfo differs at") != 1 {
			t.Errorf("run %d: want exactly one differing paragraph\n%s", i+1, stdout)
		}
		if code != 1 || !strings.Contains(stderr, "verified_on") || !strings.Contains(stderr, "null") {
			t.Errorf("run %d: exit %d, stderr %q; want 1 and an error saying verified_on is null", i+1, code, stderr)
		}
		if got, want := readFile(t, root, metaPath("1024.41")), unbound(t, before, `verified_on: "2026-11-20"`); got != want {
			t.Errorf("run %d: meta.yaml\n%s\nwant\n%s", i+1, got, want)
		}
	}
}

// TestVerifyMatchesAGranuleDifferingOnlyInLayout: line breaks and their
// indentation moved, added or removed (the layout rule, F3: C1) change
// nothing; the cache keeps the granule as served.
func TestVerifyMatchesAGranuleDifferingOnlyInLayout(t *testing.T) {
	f, c := verifyFake(t)
	g := string(repoFile(t, granule41))
	g = strings.Replace(g, "A borrower may enforce", "A borrower \n            may enforce", 1)
	g = strings.Replace(g, "(a) \n            <E T=\"03\">Enforcement", "(a) <E T=\"03\">Enforcement", 1)
	g = strings.Replace(g, "loss mitigation", "loss miti\ngation", 1)
	f.set(govContent41, reply{body: g})
	root := corpusRoot(t)
	stored41(t, root, nil)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "and the text hashes to sha256_text\n") {
		t.Errorf("exit %d, stdout\n%s\nstderr %q; want 0 and a match", code, stdout, stderr)
	}
	if got := readFile(t, root, cache41(l0.SHA256Hex([]byte(g)))); got != g {
		t.Errorf("the cached granule is not the bytes served")
	}
}

// TestVerifyGovinfoErrorsWriteNothing: a granule of another section or
// edition, one that isn't a granule, or a govinfo HTTP error exits 2 with
// nothing written under sources/.
func TestVerifyGovinfoErrorsWriteNothing(t *testing.T) {
	g := string(repoFile(t, granule41))
	for _, tc := range []struct {
		name  string
		uri   string
		reply reply
		want  string
	}{
		{"another section", govContent41, reply{body: strings.Replace(g, "1024.41</SECTNO>", "1024.40</SECTNO>", 1)}, "another section"},
		{"another edition", govContent41, reply{body: strings.Replace(g, "<DATE>2026-01-01</DATE>", "<DATE>2025-01-01</DATE>", 1)}, "another edition"},
		{"not UTF-8", govContent41, reply{body: strings.Replace(g, "Loss mitigation procedures.", "Loss \xff", 1)}, "not a govinfo"},
		{"eCFR's XML", govContent41, reply{body: string(repoFile(t, rawPath("1024.41")))}, "not a govinfo"},
		{"no granule", govContent41, reply{status: http.StatusNotFound, body: "not found", raw: true}, "404"},
		{"the link service down", govLink41, reply{status: http.StatusServiceUnavailable, body: "down", raw: true}, "503"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			f.set(tc.uri, tc.reply)
			root := corpusRoot(t)
			stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
			srcs := sourcesOf(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != 2 || !strings.Contains(stderr, tc.want) || strings.Contains(stdout, "wrote") {
				t.Errorf("exit %d, stdout %q, stderr %q; want 2, an error naming %q, nothing written", code, stdout, stderr, tc.want)
			}
			if after := sourcesOf(t, root); !equalTrees(srcs, after) {
				t.Errorf("files under sources/ changed")
			}
		})
	}
}

// TestVerifyRefusalsWriteNothingAndAskNothing: a stored state verify
// can't compare (an overrides.yaml, no sha256_text, no tree.json, no
// meta.yaml) exits 1 with nothing written, before any request but
// titles.json.
func TestVerifyRefusalsWriteNothingAndAskNothing(t *testing.T) {
	noText := func(t *testing.T, root string) {
		m, err := meta.Parse([]byte(stored41(t, root, nil)))
		if err != nil {
			t.Fatal(err)
		}
		m.SHA256Text = ""
		b, _ := meta.Marshal(m)
		writeFile(t, root, metaPath("1024.41"), string(b))
	}
	for _, tc := range []struct {
		name    string
		setup   func(*testing.T, string)
		section string
		want    string
	}{
		{"an overrides.yaml", func(t *testing.T, root string) {
			stored41(t, root, nil)
			writeFile(t, root, dir41+"overrides.yaml", "")
		}, "1024.41", "overrides.yaml"},
		{"no sha256_text", noText, "1024.41", "regcorpus parse"},
		{"no tree.json", func(t *testing.T, root string) {
			stored41(t, root, nil)
			if err := os.Remove(filepath.Join(root, filepath.FromSlash(dir41+"tree.json"))); err != nil {
				t.Fatal(err)
			}
		}, "1024.41", "tree.json"},
		{"no meta.yaml", func(t *testing.T, root string) {}, "1024.41", "regcorpus fetch first"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			root := corpusRoot(t)
			tc.setup(t, root)
			before := tree(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", tc.section)
			if code != 1 || !strings.Contains(stderr, tc.want) || strings.Contains(stdout, "wrote") {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, an error naming %q, nothing written", code, stdout, stderr, tc.want)
			}
			if after := tree(t, root); !equalTrees(before, after) {
				t.Errorf("files changed: before %v, after %v", keysOf(before), keysOf(after))
			}
			for _, r := range f.requests() {
				if r.URL.Path != apiPath+"/titles.json" {
					t.Errorf("asked %s; want only titles.json before a refusal", r.URL)
				}
			}
		})
	}
}

// storedCommittedOn is storedCommitted with verified_on set to v (nil:
// absent; verifiedAs), and returns that meta.yaml.
func storedCommittedOn(t *testing.T, root, id string, v *meta.NullDate) string {
	t.Helper()
	storedCommitted(t, root, id)
	m, err := meta.Parse(repoFile(t, metaPath(id)))
	if err != nil {
		t.Fatal(err)
	}
	verifiedAs(&m, v)
	b, err := meta.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, metaPath(id), string(b))
	return string(b)
}

// committedText is source id's committed sha256_text.
func committedText(t *testing.T, id string) string {
	t.Helper()
	m, err := meta.Parse(repoFile(t, metaPath(id)))
	if err != nil {
		t.Fatal(err)
	}
	return string(m.SHA256Text)
}

// TestVerifyEverySource: with no section, --verify covers every source,
// and with each stored as committed and served as eCFR and govinfo served
// it, each passes, writes verified_on, the run's UTC date, and keeps its
// granule: exit 0, nothing on stderr (stage 01's end check, F10; plan step
// 9's live run committed 1024.30's and 1024.31's granules).
func TestVerifyEverySource(t *testing.T) {
	f, c := verifyFake(t)
	f.set(xmlURI("2025-07-15", "supplement-i/41"), reply{body: string(repoFile(t, rawPath("supplement-i/41")))})
	f.set(govContentSupp, reply{body: string(repoFile(t, granuleSupp))})
	root := corpusRoot(t)
	stored41(t, root, nil)
	storedSuppOn(t, root, nil)
	storedCommittedOn(t, root, "1024.30", nil)
	storedCommittedOn(t, root, "1024.31", nil)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-25")
	if code != 0 || stderr != "" {
		t.Errorf("exit %d, stderr %q; want 0 and nothing\n%s", code, stderr, stdout)
	}
	for _, id := range []string{"1024.41", "supplement-i/41", "1024.30", "1024.31"} {
		if want := id + ": wrote " + metaPath(id) + `: verified_on: "2026-11-25"` + boundTail(`"2026-11-25"`, committedText(t, id)) + "\n"; !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q\n%s", want, stdout)
		}
		if !strings.Contains(readFile(t, root, metaPath(id)), `verified_on: "2026-11-25"`) {
			t.Errorf("%s has no verified_on: \"2026-11-25\"", metaPath(id))
		}
	}
}

// TestCommittedVerifiedDatesAreBound is the merge gate (ADR 0018): every
// committed source's meta.yaml holds no verified_on date that isn't bound
// to its sha256_text by verified_sha256_text (meta.Binding). A hash beside
// no date passes (the owner's Q8). CI runs it on a PR's test merge, so an
// unbound date, from a hand edit or a clean but unbound git merge, can't
// reach main. With the committed-files tests of internal/anchors, a bound
// date is bound to the text regcorpus parse derives.
func TestCommittedVerifiedDatesAreBound(t *testing.T) {
	for _, s := range sources {
		st, err := l0.Read(repoRoot, s.stored())
		if err != nil {
			t.Fatalf("%s: %v", s.Name, err)
		}
		if st.Meta == nil {
			t.Errorf("%s: no meta.yaml", s.Name)
			continue
		}
		if err := st.Meta.Binding(); err != nil {
			t.Errorf("%s: %v; run regcorpus fetch --verify %s (ADR 0018)", s.stored().MetaPath(), err, s.Name)
		}
	}
}

// TestVerifyMatchesTheCiteOnlyGranules (plan step 9, ADR 0017): 1024.30
// and 1024.31, stored as committed but with no verified_on, and served as
// eCFR and govinfo served them on the live run, match govinfo's 2026
// edition, heading and each paragraph (8, and 24 with 1024.31's
// introductory paragraph): the first run writes verified_on and keeps the
// granule, and a re-run changes no byte (F5: V-a).
func TestVerifyMatchesTheCiteOnlyGranules(t *testing.T) {
	for _, tc := range []struct {
		id, paragraphs, text string
	}{
		{"1024.30", "8", "93afe8fe8152fdc7b4f174506149d957aaa4fbe63a9bf150faf4e0214dbbe160"},
		{"1024.31", "24", "6336413122f16d4c5d048d2e729679d91539106d906cc4f7f2eab07b47954c15"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			_, c := verifyFake(t)
			root := corpusRoot(t)
			before := storedCommittedOn(t, root, tc.id, nil)
			var granule, served string
			for _, cg := range citeOnlyGranules {
				if cg.id == tc.id {
					granule, served = cg.granule, cg.content
				}
			}
			g := l0.SHA256Hex(repoFile(t, granule))
			cache := ".cache/govinfo/2026/title-12/" + tc.id + "/" + g + ".xml"
			for i, verb := range []string{"wrote", "unchanged"} {
				code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", tc.id)
				for _, want := range []string{
					tc.id + ": sha256_text: equal, " + tc.text + "\n",
					tc.id + ": govinfo: " + c.Govinfo + served + " (DATE 2026-01-01, sha256 " + g + ")\n",
					tc.id + ": govinfo 2026 edition: the heading and each of the " + tc.paragraphs + " paragraphs equal the stored version's, normalized, and the text hashes to sha256_text\n",
					tc.id + ": " + verb + " " + metaPath(tc.id) + `: verified_on: "2026-11-25"` + boundTail(`"2026-11-25"`, tc.text) + "\n",
					cache + "\n",
				} {
					if !strings.Contains(stdout, want) {
						t.Errorf("run %d: stdout lacks %q\n%s", i+1, want, stdout)
					}
				}
				if code != 0 || stderr != "" {
					t.Errorf("run %d: exit %d, stderr %q; want 0", i+1, code, stderr)
				}
				if got, want := readFile(t, root, metaPath(tc.id)), withVerifiedOn(t, before, `verified_on: "2026-11-25"`); got != want {
					t.Errorf("run %d: meta.yaml\n%s\nwant\n%s", i+1, got, want)
				}
				if readFile(t, root, cache) != string(repoFile(t, granule)) {
					t.Errorf("run %d: %s is not the granule as served", i+1, cache)
				}
			}
		})
	}
}

// TestVerifyGovinfoMismatchWritesNullForTheCiteOnlySections (plan step 9):
// a granule of 1024.30 or 1024.31 whose normalized text differs by one
// word writes verified_on: null over an earlier date, bound to sha256_text,
// removing verified_sha256_text (ADR 0018), and exits 1, naming the
// differing paragraph (F4 a, b).
func TestVerifyGovinfoMismatchWritesNullForTheCiteOnlySections(t *testing.T) {
	for _, tc := range []struct {
		id, old, new, differs string
	}{
		{"1024.30", "only applies to reverse mortgage transactions", "only applies to forward mortgage transactions",
			"1024.30: govinfo differs at the stored version's paragraph 6 of 8, govinfo's paragraph 6 of 8:\n"},
		{"1024.31", "means calendar day.", "means business day.",
			"1024.31: govinfo differs at the stored version's paragraph 4 of 24, govinfo's paragraph 4 of 24:\n"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			f, c := verifyFake(t)
			for _, cg := range citeOnlyGranules {
				if cg.id == tc.id {
					g := string(repoFile(t, cg.granule))
					if strings.Count(g, tc.old) != 1 {
						t.Fatalf("%s does not hold %q once", cg.granule, tc.old)
					}
					f.set(cg.content, reply{body: strings.Replace(g, tc.old, tc.new, 1)})
				}
			}
			root := corpusRoot(t)
			before := storedCommittedOn(t, root, tc.id, &meta.NullDate{Date: "2026-11-20", Valid: true})
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", tc.id)
			for _, want := range []string{
				tc.id + ": govinfo 2026 edition: differs: its normalized text hashes to ",
				tc.differs,
				tc.id + ": wrote " + metaPath(tc.id) + ": verified_on: null\n",
			} {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout lacks %q\n%s", want, stdout)
				}
			}
			if code != 1 || !strings.Contains(stderr, "verified_on") || !strings.Contains(stderr, "null") {
				t.Errorf("exit %d, stderr %q; want 1 and an error saying verified_on is null", code, stderr)
			}
			if got, want := readFile(t, root, metaPath(tc.id)), unbound(t, before, `verified_on: "2026-11-20"`); got != want {
				t.Errorf("meta.yaml\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// storedCommitted puts section id's committed raw XML, tree.json, text.md
// and meta.yaml into root, as committed (plan step 9 for 1024.30 and
// 1024.31).
func storedCommitted(t *testing.T, root, id string) {
	t.Helper()
	dir := "sources/ecfr/title-12/" + id + "/"
	for _, p := range []string{rawPath(id), dir + "tree.json", dir + "text.md", metaPath(id)} {
		writeFile(t, root, p, string(repoFile(t, p)))
	}
}

// TestVerifyBuildsTheCiteOnlySectionsInTheirForm (plan step 9, ADR 0017;
// M3): with no govinfo granule of 1024.30 or 1024.31 served, a fresh
// fetch equal to the stored raw XML builds in the source table's form
// and its tree is equal, 9 nodes for 1024.30 and 24 for 1024.31, its
// introductory paragraph among them, compared by its own text's hash; the
// run then stops at govinfo, whose link answers 404: exit 2, nothing
// written. A fresh rebuild that dropped 1024.31's form would stop before,
// at "doesn't build".
func TestVerifyBuildsTheCiteOnlySectionsInTheirForm(t *testing.T) {
	for _, tc := range []struct{ id, link, nodes string }{
		{"1024.30", "/link/cfr/12/1024?link-type=xml&sectionnum=30&year=2026", "9"},
		{"1024.31", "/link/cfr/12/1024?link-type=xml&sectionnum=31&year=2026", "24"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			f, c := verifyFake(t)
			f.set(tc.link, reply{status: http.StatusNotFound, body: "not found", raw: true})
			root := corpusRoot(t)
			storedCommitted(t, root, tc.id)
			before := tree(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", tc.id)
			want := tc.id + ": tree: equal (" + tc.nodes + " nodes: the same paths in the same order, each with the same sha256)\n"
			if code != 2 || !strings.Contains(stdout, want) || !strings.Contains(stdout, tc.id+": sha256_text: equal, ") || !strings.Contains(stderr, "404") || strings.Contains(stdout, "wrote") {
				t.Errorf("exit %d, stdout %q, stderr %q; want 2 at govinfo's 404 after %q", code, stdout, stderr, want)
			}
			if !equalTrees(before, tree(t, root)) {
				t.Errorf("files changed")
			}
			if !asked(f, "/link/cfr/12/1024") {
				t.Errorf("govinfo was not asked")
			}
			for _, r := range f.requests() {
				if strings.HasPrefix(r.URL.Path, "/link/") && r.URL.RequestURI() != tc.link {
					t.Errorf("asked govinfo %s; want %s", r.URL.RequestURI(), tc.link)
				}
			}
		})
	}
}

// TestVerifyFindsAChangedCiteOnlySection (plan step 9, ADR 0017): a fresh
// fetch of 1024.30 or 1024.31 that differs from the stored raw XML is a
// finding, exit 1, with nothing written and govinfo never asked: a changed
// paragraph of each, named by its anchor ID; 1024.31's introductory
// paragraph changed, named so; and a 1024.31 with no introductory
// paragraph, which doesn't build as definitions (I1 at line 4, column 7;
// F8).
func TestVerifyFindsAChangedCiteOnlySection(t *testing.T) {
	const intro = "<P>For purposes of this subpart:</P>\n"
	raw30, raw31 := string(repoFile(t, rawPath("1024.30"))), string(repoFile(t, rawPath("1024.31")))
	if strings.Count(raw31, intro) != 1 {
		t.Fatalf("1024.31's raw XML does not hold %q once", intro)
	}
	for _, tc := range []struct {
		name, id, uri, fresh string
		say                  []string
	}{
		{"a word of 1024.30 changed", "1024.30", xmlURI("2018-04-19", "1024.30"),
			strings.Replace(raw30, "only applies to reverse mortgage transactions", "only applies to forward mortgage transactions", 1),
			[]string{"1024.30: tree: differs: 1024-30-c-1 changed\n", "1024.30: sha256_text: differs, fresh "}},
		{"a word of 1024.31 changed", "1024.31", xmlURI("2025-07-15", "1024.31"),
			strings.Replace(raw31, "<I>Day</I> means calendar day.", "<I>Day</I> means business day.", 1),
			[]string{"1024.31: tree: differs: 1024-31-day changed\n", "1024.31: sha256_text: differs, fresh "}},
		{"1024.31's introductory paragraph changed", "1024.31", xmlURI("2025-07-15", "1024.31"),
			strings.Replace(raw31, intro, "<P>For purposes of this part:</P>\n", 1),
			[]string{"1024.31: tree: differs: the introductory paragraph of 1024.31 changed\n", "1024.31: sha256_text: differs, fresh "}},
		{"1024.31 with no introductory paragraph", "1024.31", xmlURI("2025-07-15", "1024.31"),
			strings.Replace(raw31, intro, "", 1),
			[]string{`doesn't build as regcorpus parse builds the stored version: parse: line 4, column 7: unlabeled paragraph: the first paragraph of a definitions section is its introductory paragraph: no <I>, starting "For purposes of " and ending ":"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			f.set(tc.uri, reply{body: tc.fresh})
			root := corpusRoot(t)
			storedCommitted(t, root, tc.id)
			before := tree(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", tc.id)
			if code != 1 || !strings.HasPrefix(stderr, "regcorpus fetch: "+tc.id+": ") || strings.Contains(stdout, "wrote") || strings.Contains(stdout, "govinfo") {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, a finding for %s, nothing written", code, stdout, stderr, tc.id)
			}
			for _, w := range tc.say {
				if !strings.Contains(stdout+stderr, w) {
					t.Errorf("stdout %q, stderr %q lack %q", stdout, stderr, w)
				}
			}
			if !equalTrees(before, tree(t, root)) {
				t.Errorf("files changed")
			}
			if asked(f, "/link/") || asked(f, "/content/") {
				t.Errorf("govinfo was asked after an eCFR finding")
			}
		})
	}
}

// TestVerifyFailuresBeforeTheGranuleExitTwo: eCFR mid-import, or an eCFR
// HTTP error, exits 2 with nothing written.
func TestVerifyFailuresBeforeTheGranuleExitTwo(t *testing.T) {
	for _, tc := range []struct {
		name, uri string
		reply     reply
	}{
		{"an import in progress", apiPath + "/titles.json", reply{body: strings.Replace(titlesJSON, `"import_in_progress":false`, `"import_in_progress":true`, 1)}},
		{"the version list down", versionsURI("1024.41"), reply{status: http.StatusInternalServerError, body: "down", raw: true}},
		{"no XML", xmlURI("2025-07-15", "1024.41"), reply{status: http.StatusNotFound, body: "{}", raw: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			f.set(tc.uri, tc.reply)
			root := corpusRoot(t)
			stored41(t, root, nil)
			before := tree(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != 2 || stderr == "" || strings.Contains(stdout, "wrote") {
				t.Errorf("exit %d, stdout %q, stderr %q; want 2 and nothing written", code, stdout, stderr)
			}
			if after := tree(t, root); !equalTrees(before, after) {
				t.Errorf("files changed")
			}
			if asked(f, "/link/") {
				t.Errorf("govinfo was asked")
			}
		})
	}
}

func TestVerifyAndLatestAreUsedAlone(t *testing.T) {
	for _, args := range [][]string{
		{"--verify", "--latest"},
		{"--latest", "--verify"},
		{"--verify", "--date", "2025-05-15"},
		{"--date", "2025-05-15", "--latest"},
		{"1024.41", "--verify"},
	} {
		f, c := verifyFake(t)
		root := corpusRoot(t)
		code, stdout, stderr := fetchAt(t, root, c, "2026-11-25", args...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, "usage: regcorpus fetch") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q; want 2 and usage", args, code, stdout, stderr)
		}
		if n := len(f.requests()); n != 0 {
			t.Errorf("%q: %d requests, want 0", args, n)
		}
	}
}

// TestFetchHelpGivesVerifyAndLatest: -h documents both flags and the exit
// codes of each (F8).
func TestFetchHelpGivesVerifyAndLatest(t *testing.T) {
	code, stdout, _ := fetchAt(t, corpusRoot(t), nil, "2026-11-25", "-h")
	for _, want := range []string{
		"usage: regcorpus fetch [--date YYYY-MM-DD | --verify | --latest] [section ...]",
		"--verify",
		"--latest",
		"verified_on",
		"govinfo",
		"normalized text",
		"layout",
		"information only",
		"writes verified_on: null",
		"Supplement I",
		"plan step 8",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("fetch -h lacks %q", want)
		}
	}
	// Each exit row this round adds (worklist round 1, §1, §2, §5 and
	// fetch.go's exit 1), read with its line breaks as spaces.
	flat := strings.Join(strings.Fields(stdout), " ")
	for _, want := range []string{
		// Round 2 of PR #11, §2: the one check, in its order; PR #13's
		// round 4, N3: the kind and the section interpreted too.
		"no overrides.yaml (applying overrides isn't built yet, R1a; with none, it prints \"overrides: none\"); the raw XML builds as regcorpus parse builds it, as the source's kind (a section, or Supplement I's appendix), is the source's section (its root's N) and interprets what the source does, each as the source table says, and its citation note (<CITA>) cites each of version_fr_citations",
		"tree.json, text.md and sha256_text are as regcorpus parse derives them from it",
		"regcorpus text checks a stored source the same way",
		"the fresh fetch doesn't build",
		"older: eCFR's list ends before the stored version",
		"eCFR no longer lists the stored version as latest",
		"a cache file under .cache/ that can't be kept",
		"a disposable cache, which may be deleted",
		// PR #14's owner-approved help (item 3; item 1, C-P5), pinned so
		// the wording before PR #14 fails.
		"1. What is stored: the check above; no overrides.yaml",
		"(darwin and linux have it). Each section is fetched whatever another's outcome",
		// Worklist round 2, §1 and §7 (R-N8): what is compared with
		// govinfo, and where the lock starts and ends.
		"must equal the stored version's, one for one",
		"It holds the source's lock from the stored-state check through the write of verified_on",
		"After the lock is released it keeps the granule",
		// Worklist round 3, §4 (N-b): a <P> of nothing but White_Space is
		// refused, a no-break space's too.
		"one or more <P>s, none of only White_Space",
		// PR #13's round 6: how --verify compares a comment heading
		// (C-A10), what ends the slice (C-A6), an appendix granule's form
		// (C-R6), and what --latest does for supplement-i/41 (C-A2, C-A11),
		// in full in its summary and Exit 0 too.
		"check that eCFR's latest version of each stored section is the stored one, or for supplement-i/41 a newer one that removed nothing, dated no later than the date eCFR is up to date as of, whose 41() slice hashes to the stored sha256_text (R1b); writes nothing",
		"with --latest, eCFR's latest version is the stored one, or for supplement-i/41 a newer one that removed nothing, dated no later than the date eCFR is up to date as of, whose comments on 1024.41 hash to the stored sha256_text. Exit 1:",
		"each with the same sha256 of its normalized own text, worked out for a Supplement I comment heading or 1024.31's introductory paragraph, which tree.json gives none) and the stored sha256_text",
		"to the next that opens the comments on another section of part 1024 or on an appendix, or to the appendix's end (regcorpus parse -h)",
		`Its form is a section granule's, but that its FDSYS may hold a TITLE, and that in place of the SECTION it has an APPENDIX: an EAR ("Pt. 1024, Supp. I"), then headings (HD), <P>s and any page breaks, in any order, then one citation note. Its VOL must be 8`,
		"when eCFR's latest version is newer, removed nothing and is dated no later than the date eCFR is up to date as of, it is fetched and built as regcorpus parse builds the stored one, and its comments on 1024.41 decide (R1b; the owner's F11 call): fetched XML that doesn't build, or comments whose sha256_text, which is printed, isn't the stored one, exit 1; comments that hash to the stored one make that version information, each of its lines marked so",
		"A newer latest version that removed nothing and is dated after the date eCFR is up to date as of is never asked for: it exits 1, its comments unchecked. A request that fails, or a response that isn't UTF-8, isn't well-formed XML or has another root, exits 2",
		// Round 7, T4: the issue_dates --latest prints, whatever else it
		// finds (round 6, 1b).
		"An entry for the stored date whose issue_date is on or after retrieved_at's day, a possible reissue, or isn't a date (but not \"\" or null), is printed as information and doesn't change the exit code, whatever else --latest finds: --verify compares its text",
		// ADR 0018: the binding, the note and the root.
		"the govinfo 2026 edition, and set verified_on with verified_sha256_text (R1)",
		"Its citation note (<CITA>; for supplement-i/41 the whole appendix's), normalized by decision 13 alone, a final line break included, must be the stored raw XML's; a note on one side only differs.",
		`writes only verified_on and verified_sha256_text in meta.yaml (through internal/l0), keeping every other field. On a match it sets the run's UTC date and verified_sha256_text, the sha256_text it checked, unless verified_on is a date bound to sha256_text already (verified_sha256_text equal to it), which stays, so a re-run that still matches changes nothing ("unchanged"); a date not so bound is replaced (ADR 0018). On a govinfo mismatch it prints what differs, each paragraph normalized, writes verified_on: null over any date and removes verified_sha256_text.`,
		"--latest (plan step 6, ADR 0014) reads each section's meta.yaml, checked as above, checks that a section's raw XML is one well-formed document with the section's root element, TYPE and N, as fetch checks a body before storing it (ADR 0018), and reads eCFR's version list",
		"Exit 0: ok; with --verify, matched, verified_on set with verified_sha256_text, or kept while bound;",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("fetch -h lacks %q", want)
		}
	}
	// Worklist round 3, §4 (N-c): the Exit 1 list scopes a name in another
	// case to sources/, since under .cache/ it is exit 2. (N-a's refusal of
	// 1024.30 and 1024.31 went with plan step 9, which built them.)
	_, exit1, _ := strings.Cut(flat, "Exit 1:")
	exit1, _, _ = strings.Cut(exit1, "Exit 2:")
	for _, want := range []string{
		" under sources/, a conflict with a stored file, a symlink or a file in place of a directory, or a name that differs only in case",
		"(under .cache/ each is exit 2, below)",
		"With --verify, also a refusal or a finding, with nothing written: step 1 refuses;",
		// PR #13's round 6, C-R3 and C-A11: --latest's refusal of
		// supplement-i/41's stored files, and its findings.
		"its tree or sha256_text differs, or its citation note differs.",
		// Round 2 of the ship gate, S4: what the one exit 1 that writes
		// writes (ADR 0018).
		"And a govinfo mismatch, which writes verified_on: null, removes verified_sha256_text and exits 1.",
		// ADR 0018: a section's raw root.
		"With --latest, also: for a section, a stored raw file that isn't well-formed or whose root element isn't the section's; for supplement-i/41, --verify's step 1 refuses; eCFR's latest version is newer than the stored one (for supplement-i/41, when it removed nothing, only if it is dated after the date eCFR is up to date as of, its fetched XML doesn't build, or its comments on 1024.41 have another sha256_text), older (eCFR no longer lists the stored version as latest), or removed the section",
	} {
		if !strings.Contains(exit1, want) {
			t.Errorf("fetch -h's Exit 1 list lacks %q: %q", want, exit1)
		}
	}
	if code != 0 {
		t.Errorf("exit %d, want 0", code)
	}
}

// onlyTitlesAsked fails unless every request f got was titles.json's.
func onlyTitlesAsked(t *testing.T, f *fakeECFR) {
	t.Helper()
	for _, r := range f.requests() {
		if r.URL.Path != apiPath+"/titles.json" {
			t.Errorf("asked %s; want only titles.json", r.URL)
		}
	}
}

// TestVerifyRederivesTheStoredFilesFirst: verified_on vouches for the
// stored L0 as a whole, so --verify first derives tree.json, text.md and
// sha256_text again from the raw XML the stored-state check read, as
// regcorpus parse does, and refuses (exit 1, nothing written, no request
// but titles.json) when any stored one differs, naming each and saying
// regcorpus parse regenerates it (worklist round 1, §1: G1, B1, Codex P2).
func TestVerifyRederivesTheStoredFilesFirst(t *testing.T) {
	raw := string(repoFile(t, rawPath("1024.41")))
	setMeta := func(t *testing.T, root string, change func(*meta.Meta)) {
		m, err := meta.Parse([]byte(readFile(t, root, metaPath("1024.41"))))
		if err != nil {
			t.Fatal(err)
		}
		change(&m)
		b, err := meta.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, root, metaPath("1024.41"), string(b))
	}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, root string)
		named map[string]bool // which of tree.json, text.md and sha256_text the refusal names
	}{
		{"a raw word edited, sha256_raw made to match", func(t *testing.T, root string) {
			edited := strings.Replace(raw, "application 45 days or more", "application 99 days or more", 1)
			writeFile(t, root, rawPath("1024.41"), edited)
			setMeta(t, root, func(m *meta.Meta) { m.SHA256Raw = meta.SHA256(sha(edited)) })
		}, map[string]bool{"tree.json": true, "text.md": true, "sha256_text": true}},
		{"text.md replaced", func(t *testing.T, root string) {
			writeFile(t, root, dir41+"text.md", "tampered\n")
		}, map[string]bool{"text.md": true}},
		{"a node's text in tree.json, its sha256 kept", func(t *testing.T, root string) {
			b := readFile(t, root, dir41+"tree.json")
			writeFile(t, root, dir41+"tree.json", strings.Replace(b, "A borrower may enforce", "A borrower may NOT enforce", 1))
		}, map[string]bool{"tree.json": true}},
		{"sha256_text edited", func(t *testing.T, root string) {
			setMeta(t, root, func(m *meta.Meta) { m.SHA256Text = meta.SHA256(strings.Repeat("0", 64)) })
		}, map[string]bool{"sha256_text": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			root := corpusRoot(t)
			stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
			tc.setup(t, root)
			before := tree(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != 1 || !strings.Contains(stderr, "regcorpus parse 1024.41") || strings.Contains(stdout, "wrote") {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, an error saying regcorpus parse 1024.41 regenerates them, nothing written", code, stdout, stderr)
			}
			for _, name := range []string{"tree.json", "text.md", "sha256_text"} {
				if strings.Contains(stderr, name) != tc.named[name] {
					t.Errorf("stderr %q: names %s %t, want %t", stderr, name, !tc.named[name], tc.named[name])
				}
			}
			if after := tree(t, root); !equalTrees(before, after) {
				t.Errorf("files changed: before %v, after %v", keysOf(before), keysOf(after))
			}
			onlyTitlesAsked(t, f)
		})
	}
}

// TestVerifyDecidesBeforeTheCache: the verdict and the verified_on write
// depend only on the fetched bytes and the stored L0, never on the
// git-ignored cache (worklist round 1, §2: IO-F1, F2, F6). Whatever is
// wrong with the cache (a corrupt file under the granule's sha256 name,
// .cache/govinfo a file, a read-only directory, a symlink at the file),
// a mismatch still writes null and prints the diff, a match still writes
// the date, and then the cache's failure exits 2 in a message of its own:
// the file, a disposable cache under the git-ignored .cache/, which may be
// deleted.
func TestVerifyDecidesBeforeTheCache(t *testing.T) {
	good := string(repoFile(t, granule41))
	bad := strings.Replace(good, "application 45 days or more", "application 46 days or more", 1)
	for _, tc := range []struct {
		name  string
		spoil func(t *testing.T, root, cached, body string)
	}{
		{"a corrupt file under the sha256 name", func(t *testing.T, root, cached, body string) {
			writeFile(t, root, cached, "corrupt")
		}},
		{".cache/govinfo a file", func(t *testing.T, root, cached, body string) {
			writeFile(t, root, ".cache/govinfo", "a file")
		}},
		{"a read-only directory", func(t *testing.T, root, cached, body string) {
			if os.Geteuid() == 0 {
				t.Skip("running with privileges that write to a mode-0555 directory")
			}
			d := filepath.Join(root, filepath.FromSlash(cached), "..")
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(d, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(d, 0o755) })
		}},
		{"a symlink at the file, to the same bytes", func(t *testing.T, root, cached, body string) {
			writeFile(t, root, "elsewhere.xml", body)
			at := filepath.Join(root, filepath.FromSlash(cached))
			if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(root, "elsewhere.xml"), at); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		for _, m := range []struct {
			name, body string
			was        *meta.NullDate
			verified   string
		}{
			{"a match", good, nil, `"2026-11-25"`},
			{"a mismatch", bad, &meta.NullDate{Date: "2026-11-20", Valid: true}, "null"},
		} {
			t.Run(tc.name+", "+m.name, func(t *testing.T) {
				f, c := verifyFake(t)
				f.set(govContent41, reply{body: m.body})
				root := corpusRoot(t)
				stored41(t, root, m.was)
				cached := cache41(sha(m.body))
				tc.spoil(t, root, cached, m.body)
				code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
				if code != 2 {
					t.Errorf("exit %d, want 2 (the cache failed)", code)
				}
				if want := "1024.41: wrote " + metaPath("1024.41") + ": verified_on: " + m.verified + boundTail(m.verified, text41) + "\n"; !strings.Contains(stdout, want) {
					t.Errorf("stdout lacks %q\n%s", want, stdout)
				}
				if got := readFile(t, root, metaPath("1024.41")); !strings.Contains(got, "verified_on: "+m.verified+"\n") {
					t.Errorf("meta.yaml\n%s\nwant verified_on: %s", got, m.verified)
				}
				for _, want := range []string{cached, "disposable cache", "git-ignored .cache/", "may be deleted"} {
					if !strings.Contains(stderr, want) {
						t.Errorf("stderr %q lacks %q", stderr, want)
					}
				}
				if strings.Contains(stdout, "unchanged "+cached) || strings.Contains(stdout, "stored "+cached) {
					t.Errorf("stdout %q reports the cache kept", stdout)
				}
				if m.verified == "null" && (!strings.Contains(stdout, "govinfo differs at") || !strings.Contains(stderr, "null")) {
					t.Errorf("stdout %q, stderr %q; want the diff printed and the mismatch reported", stdout, stderr)
				}
			})
		}
	}
}

// TestVerifyComparesParagraphByParagraph: govinfo's paragraphs must equal
// the stored version's one for one, normalized, besides the joined text
// hashing to sha256_text (worklist round 1, §4 d and h; G3, G5). A
// paragraph split in two, or two merged, hashes alike when joined but is a
// mismatch, and only the paragraphs affected are printed, never a cascade;
// an empty <P> is a structure the reader doesn't read (exit 2).
func TestVerifyComparesParagraphByParagraph(t *testing.T) {
	g := string(repoFile(t, granule41))
	const (
		promptly = "<P>(A) Promptly upon receipt of a loss mitigation application, review"
		shall    = "a servicer shall:\n        </P>\n        <P>(A) Promptly"
		last     = "applicable time period.\n        </P>\n        <CITA>"
	)
	for _, tc := range []struct {
		name, granule string
		code          int
		stdout        []string
	}{
		{"a paragraph split in two", strings.Replace(g, promptly, "<P>(A) Promptly upon receipt of a loss mitigation application,</P>\n        <P>review", 1), 1, []string{
			"1024.41: govinfo 2026 edition: differs: its normalized text hashes to sha256_text, but its heading and paragraphs are not the stored version's one for one\n",
			"1024.41: govinfo 2026 edition: 76 paragraphs, the stored version's 75\n",
			"1024.41: govinfo differs at the stored version's paragraph 4 of 75, govinfo's paragraphs 4-5 of 76:\n",
		}},
		{"two paragraphs merged", strings.Replace(g, shall, "a servicer shall: (A) Promptly", 1), 1, []string{
			"1024.41: govinfo 2026 edition: differs: its normalized text hashes to sha256_text, but its heading and paragraphs are not the stored version's one for one\n",
			"1024.41: govinfo 2026 edition: 74 paragraphs, the stored version's 75\n",
			"1024.41: govinfo differs at the stored version's paragraphs 3-4 of 75, govinfo's paragraph 3 of 74:\n",
		}},
		{"an empty P in the middle", strings.Replace(g, promptly, "<P/>\n        "+promptly, 1), 2, nil},
		{"an empty P last", strings.Replace(g, last, "applicable time period.\n        </P>\n        <P></P>\n        <CITA>", 1), 2, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.granule == g {
				t.Fatal("the case doesn't change the granule")
			}
			f, c := verifyFake(t)
			f.set(govContent41, reply{body: tc.granule})
			root := corpusRoot(t)
			stored41(t, root, nil)
			before := sourcesOf(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != tc.code {
				t.Errorf("exit %d, want %d; stdout\n%s\nstderr %q", code, tc.code, stdout, stderr)
			}
			for _, want := range tc.stdout {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout lacks %q\n%s", want, stdout)
				}
			}
			switch tc.code {
			case 1:
				if n := strings.Count(stdout, "govinfo differs at"); n != 1 {
					t.Errorf("%d differing places printed, want 1, the paragraphs affected\n%s", n, stdout)
				}
				if !strings.Contains(readFile(t, root, metaPath("1024.41")), "verified_on: null\n") {
					t.Errorf("verified_on is not null")
				}
			case 2:
				if !strings.Contains(stderr, "empty") || !equalTrees(before, sourcesOf(t, root)) {
					t.Errorf("stderr %q; want an empty P refused, nothing under sources/ changed", stderr)
				}
			}
		})
	}
}

// TestVerifyNamesATextChangeOutsideTheNodes: a fresh fetch whose nodes are
// the same but whose heading, or whose grouping of nodes into <P>s, is
// another has another sha256_text, and --verify names what differs (F1:
// "names the changed nodes"; worklist round 1, §7: B4).
func TestVerifyNamesATextChangeOutsideTheNodes(t *testing.T) {
	raw := string(repoFile(t, rawPath("1024.41")))
	for _, tc := range []struct{ name, fresh, want string }{
		{"the heading", strings.Replace(raw, "Loss mitigation procedures.</HEAD>", "Loss mitigation procedure.</HEAD>", 1), "the heading"},
		{"a node in a <P> of its own", strings.Replace(raw, "Receipt of a loss mitigation application</I>—(1) <I>Complete", "Receipt of a loss mitigation application</I>—</P>\n<P>(1) <I>Complete", 1),
			"1024-41-b-1 starts a paragraph"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.fresh == raw {
				t.Fatal("the case doesn't change the raw XML")
			}
			f, c := verifyFake(t)
			f.set(xmlURI("2025-07-15", "1024.41"), reply{body: tc.fresh})
			root := corpusRoot(t)
			stored41(t, root, nil)
			before := tree(t, root)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != 1 || !strings.Contains(stdout, "1024.41: tree: equal") || !strings.Contains(stdout, tc.want) || !strings.Contains(stderr, tc.want) {
				t.Errorf("exit %d, stdout\n%s\nstderr %q; want 1, the tree equal, and %q named on both", code, stdout, stderr, tc.want)
			}
			if !equalTrees(before, tree(t, root)) || asked(f, "/link/") {
				t.Errorf("files changed, or govinfo asked")
			}
		})
	}
}

// TestCompareTreesNamesEachDifference: every way two trees can differ is
// named: a node changed, removed or added, or the same nodes in another
// order (F6: T2).
func TestCompareTreesNamesEachDifference(t *testing.T) {
	n := func(label, sum string) *parse.Node {
		return &parse.Node{Path: []string{label}, Para: 1, Text: "(" + label + ") x", SHA256: sum}
	}
	tr := func(ns ...*parse.Node) *parse.Tree { return &parse.Tree{Section: "1024.41", Children: ns} }
	a, b, c := n("a", "1"), n("b", "2"), n("c", "3")
	for _, tc := range []struct {
		name          string
		stored, fresh *parse.Tree
		want          string
	}{
		{"equal", tr(a, b), tr(a, b), ""},
		{"changed", tr(a, b), tr(a, n("b", "9")), "1024-41-b changed"},
		{"removed", tr(a, b, c), tr(a, c), "1024-41-b removed"},
		{"added", tr(a, c), tr(a, b, c), "1024-41-b added"},
		{"another order", tr(a, b), tr(b, a), "the same nodes in another order"},
	} {
		changed, _, err := compareTrees(tc.stored, tc.fresh)
		if got := strings.Join(changed, ", "); got != tc.want || err != nil {
			t.Errorf("%s: %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
}

// TestCompareTreesNamesAHeadingByItsParagraph: in a slice of Supplement I,
// nodes are named under the section it interprets, and a comment heading,
// which has no sha256 of its own (the owner's F5), is compared by its
// text's hash and named as the heading on its paragraph (plan step 8, ADR
// 0016).
func TestCompareTreesNamesAHeadingByItsParagraph(t *testing.T) {
	tr := func(heading, comment string) *parse.Tree {
		c := &parse.Node{Path: []string{"b", parse.Interp, "1"}, Kind: parse.Comment, Para: 2, Text: comment, SHA256: hashOf(t, comment)}
		h := &parse.Node{Path: []string{"b"}, Kind: parse.Heading, Para: 1, Text: heading, Children: []*parse.Node{c}}
		return &parse.Tree{Section: "Supplement I to Part 1024", Interprets: "1024.41", Children: []*parse.Node{h}}
	}
	for _, tc := range []struct {
		name          string
		stored, fresh *parse.Tree
		want          string
	}{
		{"equal", tr("41(b) Receipt.", "1. Text."), tr("41(b) Receipt.", "1. Text."), ""},
		{"normalized alike", tr("41(b) Receipt.", "1. Text."), tr("41(b)  Receipt.", "1. Text."), ""},
		{"a heading", tr("41(b) Receipt.", "1. Text."), tr("41(b) Receipts.", "1. Text."), "the heading on 1024-41-b changed"},
		{"a comment", tr("41(b) Receipt.", "1. Text."), tr("41(b) Receipt.", "1. Texts."), "1024-41-b-interp-1 changed"},
	} {
		changed, _, err := compareTrees(tc.stored, tc.fresh)
		if got := strings.Join(changed, ", "); got != tc.want || err != nil {
			t.Errorf("%s: %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
}

func hashOf(t *testing.T, s string) string {
	t.Helper()
	h, err := anchors.Hash(s)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// TestDatesAreUTCDates: verified_on and retrieved_at are the run's UTC
// date, whatever the machine's time zone: at 01:00 on 2026-11-26 in UTC+14
// it is 2026-11-25 in UTC (F5; spec "L0 meta.yaml").
func TestDatesAreUTCDates(t *testing.T) {
	at := time.Date(2026, 11, 26, 1, 0, 0, 0, time.FixedZone("UTC+14", 14*60*60))
	run := func(root string, c *Client, args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := fetcher{root: root, client: c, now: func() time.Time { return at }}.main(args, &out, &errb)
		return code, out.String() + errb.String()
	}
	_, c := verifyFake(t)
	root := corpusRoot(t)
	stored41(t, root, nil)
	if code, out := run(root, c, "--verify", "1024.41"); code != 0 || !strings.Contains(readFile(t, root, metaPath("1024.41")), `verified_on: "2026-11-25"`) {
		t.Errorf("--verify: exit %d, %s\nmeta.yaml\n%s\nwant verified_on: \"2026-11-25\"", code, out, readFile(t, root, metaPath("1024.41")))
	}
	_, c = newFake(t)
	root = corpusRoot(t)
	if code, out := run(root, c, "1024.41"); code != 0 || !strings.Contains(readFile(t, root, metaPath("1024.41")), `retrieved_at: "2026-11-25"`) {
		t.Errorf("fetch: exit %d, %s; want retrieved_at: \"2026-11-25\"", code, out)
	}
}

// TestVerifyAdviceFollowsTheDirection: when eCFR's latest version isn't
// the stored date, a newer one points to fetch --latest, and an older one
// says eCFR's list ends before the stored version (worklist round 1, §5).
func TestVerifyAdviceFollowsTheDirection(t *testing.T) {
	older := strings.Replace(versions41, `{"date":"2025-07-15","amendment_date":"2025-07-15","issue_date":"2025-07-15","identifier":"1024.41","substantive":true,"removed":false,"type":"section"},`, "", 1)
	if older == versions41 {
		t.Fatal("the case doesn't change the list")
	}
	f, c := verifyFake(t)
	f.set(versionsURI("1024.41"), reply{body: older})
	root := corpusRoot(t)
	stored41(t, root, nil)
	before := tree(t, root)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
	for _, want := range []string{"2025-05-16", "2025-07-15", "ends before the stored version"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q lacks %q", stderr, want)
		}
	}
	if code != 1 || strings.Contains(stderr, "fetch --latest") || !strings.Contains(stdout, "1024.41: version: eCFR's latest 2025-05-16, stored source_version_date 2025-07-15: eCFR no longer lists the stored version as latest\n") {
		t.Errorf("exit %d, stdout %q, stderr %q; want 1, eCFR's latest 2025-05-16, and no advice to run fetch --latest", code, stdout, stderr)
	}
	if !equalTrees(before, tree(t, root)) || asked(f, "/full/") {
		t.Errorf("files changed, or the XML fetched")
	}
}

// storeVersion puts raw into root as 1024.41's stored version, beside the
// tree.json, text.md and sha256_text regcorpus parse derives from it and
// its own sha256_raw: a stored state --verify's derivation accepts.
func storeVersion(t *testing.T, root, raw string) {
	t.Helper()
	d, err := anchors.Build([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	stored41(t, root, nil)
	writeFile(t, root, rawPath("1024.41"), raw)
	writeFile(t, root, dir41+"tree.json", string(d.TreeJSON))
	writeFile(t, root, dir41+"text.md", string(d.TextMD))
	m, err := meta.Parse([]byte(readFile(t, root, metaPath("1024.41"))))
	if err != nil {
		t.Fatal(err)
	}
	m.SHA256Raw, m.SHA256Text = meta.SHA256(sha(raw)), d.SHA256Text
	b, err := meta.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, metaPath("1024.41"), string(b))
}

// TestVerifyComparesGovinfoWithTheStoredVersion: verified_on says the
// stored version reads as govinfo prints it, so govinfo is compared with
// the stored version --verify derived again, never with the fresh fetch,
// whose bytes may differ from it (F1: A). A stored grouping of nodes into
// <P>s that govinfo doesn't have is a mismatch even when eCFR serves
// govinfo's; a fresh fetch grouped otherwise, or one with a space before
// </HEAD>, is a byte-only reissue that doesn't touch the govinfo verdict
// (worklist round 2, §1: C-N1, C-N2).
func TestVerifyComparesGovinfoWithTheStoredVersion(t *testing.T) {
	raw := string(repoFile(t, rawPath("1024.41")))
	regrouped := strings.Replace(raw, "loss mitigation options.</I> (A) Notwithstanding", "loss mitigation options.</I> </P>\n<P>(A) Notwithstanding", 1)
	headSpace := strings.Replace(raw, "Loss mitigation procedures.</HEAD>", "Loss mitigation procedures. </HEAD>", 1)
	if regrouped == raw || headSpace == raw {
		t.Fatal("a case doesn't change the raw XML")
	}
	for _, tc := range []struct {
		name, stored, fresh string
		code                int
		verified            string
		stdout              []string
	}{
		{"the stored version in 76 <P>s, eCFR serving govinfo's 75", regrouped, raw, 1, "null", []string{
			"1024.41: govinfo 2026 edition: 75 paragraphs, the stored version's 76\n",
			"1024.41: govinfo differs at the stored version's paragraphs 15-16 of 76, govinfo's paragraph 15 of 75:\n",
		}},
		{"the fresh fetch in 76 <P>s, the stored version in govinfo's 75", raw, regrouped, 0, `"2026-11-25"`, []string{
			"1024.41: govinfo 2026 edition: the heading and each of the 75 paragraphs equal the stored version's, normalized, and the text hashes to sha256_text\n",
		}},
		{"the fresh fetch with a space before </HEAD>", raw, headSpace, 0, `"2026-11-25"`, []string{
			"1024.41: sha256_text: equal, " + text41 + "\n",
			"1024.41: govinfo 2026 edition: the heading and each of the 75 paragraphs equal the stored version's, normalized, and the text hashes to sha256_text\n",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			f.set(xmlURI("2025-07-15", "1024.41"), reply{body: tc.fresh})
			root := corpusRoot(t)
			storeVersion(t, root, tc.stored)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != tc.code || !strings.Contains(stdout, "1024.41: tree: equal") {
				t.Errorf("exit %d, want %d and the trees equal; stdout\n%s\nstderr %q", code, tc.code, stdout, stderr)
			}
			for _, want := range append(tc.stdout, "1024.41: wrote "+metaPath("1024.41")+": verified_on: "+tc.verified+boundTail(tc.verified, text41)+"\n") {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout lacks %q\n%s", want, stdout)
				}
			}
		})
	}
}

// TestVerifyReadsEveryEdgeAsText: decision 13 trims nothing, and neither
// side is trimmed before it, so White_Space at an edge that the layout rule
// doesn't delete (a no-break space, a space before a break, a thirteenth
// after one) is text: at the last paragraph's edge, or the SUBJECT's, it is
// a mismatch that writes null, and a heading that differs is printed
// (worklist round 2, §1: R-N2, M22).
func TestVerifyReadsEveryEdgeAsText(t *testing.T) {
	g := string(repoFile(t, granule41))
	const (
		last    = "applicable time period.\n        </P>"
		subject = "Loss mitigation procedures.</SUBJECT>"
	)
	thirteen := "\n" + strings.Repeat(" ", 13)
	heading := []string{
		"1024.41: govinfo differs at the heading:\n",
		"1024.41:   stored:  \"§ 1024.41 Loss mitigation procedures.\"\n",
		"1024.41:   govinfo: \"§ 1024.41 Loss mitigation procedures. \"\n",
	}
	paragraph := []string{"1024.41: govinfo differs at the stored version's paragraph 75 of 75, govinfo's paragraph 75 of 75:\n"}
	for _, tc := range []struct {
		name, granule string
		stdout        []string
	}{
		{"a space before the last </P>", strings.Replace(g, last, "applicable time period. \n        </P>", 1), paragraph},
		{"a no-break space before the last </P>", strings.Replace(g, last, "applicable time period."+string(rune(0xA0))+"\n        </P>", 1), paragraph},
		{"a break and 13 spaces before the last </P>", strings.Replace(g, last, "applicable time period."+thirteen+"</P>", 1), paragraph},
		// Inside the text, the joined hash can't see an edge, so only the
		// paragraph compared one for one does.
		{"a no-break space ending the first paragraph", strings.Replace(g, "pursuant to applicable law.\n        </P>", "pursuant to applicable law."+string(rune(0xA0))+"\n        </P>", 1),
			[]string{"1024.41: govinfo 2026 edition: differs: its normalized text hashes to sha256_text, but its heading and paragraphs are not the stored version's one for one\n",
				"1024.41: govinfo differs at the stored version's paragraph 1 of 75, govinfo's paragraph 1 of 75:\n"}},
		{"a no-break space ending the SUBJECT", strings.Replace(g, subject, "Loss mitigation procedures."+string(rune(0xA0))+"</SUBJECT>", 1), heading},
		{"a break and 13 spaces ending the SUBJECT", strings.Replace(g, subject, "Loss mitigation procedures."+thirteen+"</SUBJECT>", 1), heading},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.granule == g {
				t.Fatal("the case doesn't change the granule")
			}
			f, c := verifyFake(t)
			f.set(govContent41, reply{body: tc.granule})
			root := corpusRoot(t)
			stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != 1 || !strings.Contains(stderr, "null") {
				t.Errorf("exit %d, stderr %q; want 1, a mismatch\n%s", code, stderr, stdout)
			}
			for _, want := range append(tc.stdout, "1024.41: wrote "+metaPath("1024.41")+": verified_on: null\n") {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout lacks %q\n%s", want, stdout)
				}
			}
		})
	}
}

// TestVerifyNamesARemovalAtTheStoredDate: when eCFR's latest entry is
// dated the stored date and removed the section, --verify says exactly
// that, exits 1 and writes nothing, and gives no advice to run fetch
// --latest, which would say the same (worklist round 2, §4: C-N5). Its
// stdout line says that fact too, never that the two equal dates differ
// (worklist round 3, §3: S1).
func TestVerifyNamesARemovalAtTheStoredDate(t *testing.T) {
	f, c := verifyFake(t)
	f.set(versionsURI("1024.41"), reply{body: strings.Replace(versions41, `],"meta"`,
		`,{"date":"2025-07-15","issue_date":"2025-08-01","identifier":"1024.41","removed":true}],"meta"`, 1)})
	root := corpusRoot(t)
	stored41(t, root, nil)
	before := tree(t, root)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
	const line = "stored source_version_date 2025-07-15, eCFR's latest 2025-07-15 (removed): the latest entry, at the stored date, removed the section"
	if want := "regcorpus fetch: 1024.41: " + line + "; nothing is written (R1)\n"; code != 1 || stderr != want {
		t.Errorf("exit %d, stderr %q; want 1 and %q", code, stderr, want)
	}
	if want := "1024.41: version: eCFR's latest 2025-07-15 (removed), stored source_version_date 2025-07-15: the latest entry, at the stored date, removed the section\n"; !strings.HasSuffix(stdout, want) {
		t.Errorf("stdout %q; want it to end %q", stdout, want)
	}
	if strings.Contains(stdout+stderr, "fetch --latest") || !equalTrees(before, tree(t, root)) || asked(f, "/full/") {
		t.Errorf("stdout %q: advice to run fetch --latest, files changed, or the XML fetched", stdout)
	}
}

// TestUpstreamValuesArePrintedQuoted: the output is saved as evidence, so
// an eCFR or govinfo value printed in it is validated to its form first or
// quoted: no line break or escape in one can start a line of its own
// (worklist round 2, §3: C-N4).
func TestUpstreamValuesArePrintedQuoted(t *testing.T) {
	const forged = "\n1024.30: stored source_version_date 2018-04-19, eCFR's latest 2018-04-19: no newer version"
	quoted := strconv.Quote(forged)
	quoted = quoted[1 : len(quoted)-1]
	t.Run("an issue_date", func(t *testing.T) {
		for _, issued := range []string{forged, "\x1b[2K\x1b[1A" + forged} {
			b, _ := json.Marshal(issued)
			f, c := newFake(t)
			root := storedAll(t)
			f.set(versionsURI("1024.41"), reply{body: strings.Replace(versions41, `],"meta"`,
				`,{"date":"2025-07-15","issue_date":`+string(b)+`,"identifier":"1024.41","removed":false}],"meta"`, 1)})
			code, stdout, stderr := latestAt(t, root, c, "1024.41")
			if code != 0 || strings.ContainsAny(stdout, "\x1b") || strings.Contains(stdout, forged) || !strings.Contains(stdout, "issue_date "+strconv.Quote(issued)+", not a YYYY-MM-DD date") {
				t.Errorf("issue_date %q: exit %d, stdout %q, stderr %q; want 0 and it quoted", issued, code, stdout, stderr)
			}
		}
	})
	raw := string(repoFile(t, rawPath("1024.41")))
	for _, tc := range []struct{ name, fresh string }{
		{"an eCFR root's N", strings.Replace(raw, `<DIV8 N="1024.41"`, `<DIV8 N="1024.41&#10;1024.30: stored source_version_date 2018-04-19, eCFR's latest 2018-04-19: no newer version"`, 1)},
		{"an eCFR root's TYPE", strings.Replace(raw, `TYPE="SECTION"`, `TYPE="SECTION&#10;1024.30: stored source_version_date 2018-04-19, eCFR's latest 2018-04-19: no newer version"`, 1)},
		{"an eCFR root's namespace", strings.Replace(strings.Replace(raw, `<DIV8 N="1024.41"`, `<x:DIV8 xmlns:x="&#10;1024.30: stored source_version_date 2018-04-19, eCFR's latest 2018-04-19: no newer version" N="1024.41"`, 1), "</DIV8>", "</x:DIV8>", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.fresh == raw {
				t.Fatal("the case doesn't change the raw XML")
			}
			f, c := verifyFake(t)
			f.set(xmlURI("2025-07-15", "1024.41"), reply{body: tc.fresh})
			root := corpusRoot(t)
			stored41(t, root, nil)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			if code != 2 || strings.Contains(stdout+stderr, forged) || !strings.Contains(stderr, quoted) {
				t.Errorf("exit %d, stdout %q, stderr %q; want 2 and the value quoted", code, stdout, stderr)
			}
		})
	}
}
