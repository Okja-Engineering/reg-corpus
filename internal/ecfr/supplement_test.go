// Tests for fetch --verify and --latest on supplement-i/41, Supplement I's
// comments on 1024.41 (R1, R1b; plan step 8, ADR 0016), offline against the
// fake eCFR and govinfo: both halves of --verify (eCFR's fresh fetch,
// sliced and built as parse builds it; govinfo's granule of Supplement I,
// asked by its name, sliced alike), and --latest's slice clause (the
// owner's F11 call, "Only a changed slice").
package ecfr

import (
	"net/http"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/govinfo"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// The committed granule of Supplement I, and where govinfo serves it.
const (
	granuleSupp    = "internal/govinfo/testdata/CFR-2026-title12-vol8-part1024-appI.xml"
	govContentSupp = "/content/pkg/CFR-2026-title12-vol8/xml/CFR-2026-title12-vol8-part1024-appI.xml"
	textSupp       = "b106fe3191f4f2883af4edd2c748f7c81aeae79cef22b9315d9e6f5430246628"
	rawSupp        = "dfa6db674aeb1a9f4dede95d39335600e28168b4547bc3c7b240b6956ee1b2a2"
)

// suppFake is newFake serving supplement-i/41's committed raw XML at its
// stored date and govinfo's committed 2026 granule of Supplement I at its
// path, as eCFR and govinfo served them.
func suppFake(t *testing.T) (*fakeECFR, *Client) {
	t.Helper()
	f, c := newFake(t)
	f.set(xmlURI("2025-07-15", "supplement-i/41"), reply{body: string(repoFile(t, rawPath("supplement-i/41")))})
	f.set(govContentSupp, reply{body: string(repoFile(t, granuleSupp))})
	return f, c
}

// suppRoot is a corpus root holding 1024.41's and supplement-i/41's
// committed files, but for verified_on: 2026-11-20 in 1024.41's meta.yaml
// and v in supplement-i/41's.
func suppRoot(t *testing.T, v *meta.NullDate) (root, before string) {
	t.Helper()
	root = corpusRoot(t)
	stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
	return root, storedSuppOn(t, root, v)
}

// TestVerifySupplementMatches: the stored slice, the fresh fetch and
// govinfo's 2026 edition read alike, so --verify writes verified_on, one
// added line, and asks govinfo for Supplement I's granule by its path,
// never through the link service, which has none for an appendix.
func TestVerifySupplementMatches(t *testing.T) {
	f, c := suppFake(t)
	root, before := suppRoot(t, nil)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-29", "supplement-i/41")
	g := l0.SHA256Hex(repoFile(t, granuleSupp))
	want := "supplement-i/41: stored: tree.json, text.md and sha256_text are as regcorpus parse derives them from " + rawPath("supplement-i/41") + "\n" +
		"supplement-i/41: overrides: none\n" +
		"supplement-i/41: version: eCFR's latest 2025-07-15, stored source_version_date 2025-07-15: equal\n" +
		"supplement-i/41: tree: equal (126 nodes: the same paths in the same order, each with the same sha256)\n" +
		"supplement-i/41: sha256_text: equal, " + textSupp + "\n" +
		"supplement-i/41: citation note: equal (normalized)\n" +
		"supplement-i/41: sha256_raw: fresh " + rawSupp + ", stored " + rawSupp + " (information only)\n" +
		"supplement-i/41: govinfo: " + c.Govinfo + govContentSupp + " (DATE 2026-01-01, sha256 " + g + ")\n" +
		"supplement-i/41: govinfo 2026 edition: the heading and each of the 123 paragraphs equal the stored version's, normalized, and the text hashes to sha256_text\n" +
		"supplement-i/41: wrote " + metaPath("supplement-i/41") + ": verified_on: \"2026-11-29\"" + boundTail(`"2026-11-29"`, textSupp) + "\n" +
		"supplement-i/41: govinfo: stored .cache/govinfo/2026/title-12/supplement-i/41/" + g + ".xml\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("exit %d, stdout\n%s\nstderr %q; want 0 and\n%s", code, stdout, stderr, want)
	}
	if got, want := readFile(t, root, metaPath("supplement-i/41")), withVerifiedOn(t, before, `verified_on: "2026-11-29"`); got != want {
		t.Errorf("meta.yaml\n%s\nwant one added line\n%s", got, want)
	}
	if asked(f, "/link/") {
		t.Errorf("the link service was asked for Supplement I")
	}
}

// TestVerifyRepairsEitherSourcesDate (ADR 0018): with both 1024.41's and
// supplement-i/41's verified_on a date not bound to sha256_text (S2), each
// --verify renews its own source's date, bound, and leaves the other's
// file as it is, since neither reads the other's binding; text on a
// paragraph of 1024.41 refuses, naming 1024.41's meta.yaml, until both are
// bound.
func TestVerifyRepairsEitherSourcesDate(t *testing.T) {
	f, c := verifyFake(t)
	f.set(xmlURI("2025-07-15", "supplement-i/41"), reply{body: string(repoFile(t, rawPath("supplement-i/41")))})
	f.set(govContentSupp, reply{body: string(repoFile(t, granuleSupp))})
	date := &meta.NullDate{Date: "2026-11-20", Valid: true}
	root := corpusRoot(t)
	stored41(t, root, nil)
	storedSuppOn(t, root, nil)
	before41 := setBinding(t, root, "1024.41", date, "")
	setBinding(t, root, "supplement-i/41", date, "")
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-29", "supplement-i/41")
	if want := "supplement-i/41: wrote " + metaPath("supplement-i/41") + `: verified_on: "2026-11-29", verified_sha256_text: "` + textSupp + `"` + "\n"; code != 0 || stderr != "" || !strings.Contains(stdout, want) {
		t.Fatalf("--verify supplement-i/41: exit %d, stdout\n%s\nstderr %q; want 0 and %q", code, stdout, stderr, want)
	}
	if got := readFile(t, root, metaPath("1024.41")); got != before41 {
		t.Errorf("--verify supplement-i/41 changed 1024.41's meta.yaml:\n%s", got)
	}
	code, stdout, stderr = textAtRoot(t, root, "1024-41-b-2-i-B")
	if code != 1 || stdout != "" || !strings.Contains(stderr, metaPath("1024.41")+": verified_on \"2026-11-20\" has no verified_sha256_text") {
		t.Errorf("text: exit %d, stdout %q, stderr %q; want 1 naming 1024.41's unbound date", code, stdout, stderr)
	}
	code, stdout, stderr = verifyAt(t, root, c, "2026-11-29", "1024.41")
	if want := "1024.41: wrote " + metaPath("1024.41") + `: verified_on: "2026-11-29", verified_sha256_text: "` + text41 + `"` + "\n"; code != 0 || stderr != "" || !strings.Contains(stdout, want) {
		t.Fatalf("--verify 1024.41: exit %d, stdout\n%s\nstderr %q; want 0 and %q", code, stdout, stderr, want)
	}
	if code, stdout, stderr = textAtRoot(t, root, "1024-41-b-2-i-B"); code != 0 || stderr != "" || !strings.Contains(stdout, "\nverified_on: \"2026-11-29\"\n") {
		t.Errorf("text: exit %d, stdout %q, stderr %q; want 0 and the bound date", code, stdout, stderr)
	}
}

// TestVerifySupplementMismatches: a fresh fetch whose slice changed (a
// comment heading, a comment) exits 1, naming the node, asks govinfo for
// no granule and leaves meta.yaml as it was; a change outside the slice is
// no change; a govinfo edition whose comments differ exits 1 and writes
// verified_on: null, naming the paragraph.
func TestVerifySupplementMismatches(t *testing.T) {
	raw := string(repoFile(t, rawPath("supplement-i/41")))
	granule := string(repoFile(t, granuleSupp))
	for _, tc := range []struct {
		name, uri, body string
		code            int
		say             []string
		verified        string // verified_on after, "" for the stored one
	}{
		{"a comment heading changed", xmlURI("2025-07-15", "supplement-i/41"),
			strings.Replace(raw, "41(b)(3) Determining Protections.", "41(b)(3) Determining protections.", 1),
			1, []string{"tree: differs: the heading on 1024-41-b-3 changed"}, ""},
		{"a comment changed", xmlURI("2025-07-15", "supplement-i/41"),
			strings.Replace(raw, "as having been received 45 days or more", "as having been received 46 days or more", 1),
			1, []string{"tree: differs: 1024-41-b-2-i-interp-1 changed"}, ""},
		{"a comment outside the slice changed", xmlURI("2025-07-15", "supplement-i/41"),
			strings.Replace(raw, "Coverage of RESPA", "Coverage of RESPA.", 1),
			0, []string{"tree: equal (126 nodes", "sha256_text: equal, " + textSupp}, `"2026-11-29"`},
		{"govinfo's comment differs", govContentSupp,
			strings.Replace(granule, "as having been received 45 days or more", "as having been received 46 days or more", 1),
			1, []string{"govinfo 2026 edition: differs", "govinfo differs at the stored version's paragraph 19", "46 days"}, "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if (tc.uri == govContentSupp && tc.body == granule) || (tc.uri != govContentSupp && tc.body == raw) {
				t.Fatal("the case changes nothing")
			}
			f, c := suppFake(t)
			f.set(tc.uri, reply{body: tc.body})
			root, before := suppRoot(t, nil)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-29", "supplement-i/41")
			if code != tc.code {
				t.Errorf("exit %d, stdout\n%s\nstderr %q; want %d", code, stdout, stderr, tc.code)
			}
			for _, s := range tc.say {
				if !strings.Contains(stdout+stderr, s) {
					t.Errorf("output lacks %q:\n%s%s", s, stdout, stderr)
				}
			}
			m, err := meta.Parse([]byte(readFile(t, root, metaPath("supplement-i/41"))))
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case tc.verified == "" && readFile(t, root, metaPath("supplement-i/41")) != before:
				t.Errorf("meta.yaml written on an eCFR mismatch")
			case tc.verified == "null" && (m.VerifiedOn == nil || m.VerifiedOn.Valid):
				t.Errorf("verified_on %+v, want null", m.VerifiedOn)
			case tc.verified == `"2026-11-29"` && (m.VerifiedOn == nil || m.VerifiedOn.Date != "2026-11-29"):
				t.Errorf("verified_on %+v, want 2026-11-29", m.VerifiedOn)
			}
			if tc.uri != govContentSupp && tc.code == 1 && asked(f, "/content/") {
				t.Errorf("govinfo asked after an eCFR mismatch")
			}
		})
	}
}

// TestVerifySupplementChecksTheSectionFirst: the slice's headings resolve
// against 1024.41 as CheckStored vouches for it (the chief of staff's F8),
// so --verify supplement-i/41 refuses while 1024.41 refuses, naming both,
// asks nothing but titles.json and writes nothing.
func TestVerifySupplementChecksTheSectionFirst(t *testing.T) {
	f, c := suppFake(t)
	root, _ := suppRoot(t, nil)
	writeFile(t, root, dir41+"tree.json", "{}\n")
	before := tree(t, root)
	code, stdout, stderr := verifyAt(t, root, c, "2026-11-29", "supplement-i/41")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "supplement-i/41's comment headings resolve against 1024.41, which refuses") || !strings.Contains(stderr, dir41+"tree.json") {
		t.Errorf("exit %d, stdout %q, stderr %q; want 1, nothing printed, and the refusal naming both", code, stdout, stderr)
	}
	onlyTitlesAsked(t, f)
	if !equalTrees(before, tree(t, root)) {
		t.Errorf("files changed")
	}
}

// newerSupp is Supplement I's version list with one more version, at
// 2026-02-01, removed if removed.
func newerSupp(removed bool) string { return newerSuppAt("2026-02-01", removed) }

// newerSuppAt is Supplement I's version list with one more version, at
// date, removed if removed.
func newerSuppAt(date string, removed bool) string {
	r := "false"
	if removed {
		r = "true"
	}
	return strings.Replace(versionsSupp, `],"meta"`, `,{"date":"`+date+`","amendment_date":"`+date+`","issue_date":"`+date+`","identifier":"Supplement I to Part 1024","substantive":true,"removed":`+r+`,"type":"appendix"}],"meta"`, 1)
}

// TestLatestDecidesSupplementIByItsSlice: eCFR versions Supplement I
// whole, so a newer latest version that removed nothing, dated no later
// than the date eCFR is up to date as of, is fetched. One whose comments
// on 1024.41 hash to the stored sha256_text is information, its lines
// marked so, exit 0; one whose comments differ exits 1, saying sha256_text
// differs; and one whose fetched XML doesn't build exits 1, saying why. A
// newer latest version that removed the appendix exits 1 by the version
// list alone, its XML never asked for. In each case --latest writes
// nothing.
func TestLatestDecidesSupplementIByItsSlice(t *testing.T) {
	raw := string(repoFile(t, rawPath("supplement-i/41")))
	const line = "supplement-i/41: stored source_version_date 2025-07-15, eCFR's latest 2026-02-01: newer versions 2026-02-01\n"
	for _, tc := range []struct {
		name, body string
		removed    bool
		code       int
		stdout     []string
		stderr     string
	}{
		{"the same slice", strings.Replace(raw, "Coverage of RESPA", "Coverage of RESPA.", 1), false, 0,
			[]string{"supplement-i/41: information: stored source_version_date 2025-07-15, eCFR's latest 2026-02-01: newer versions 2026-02-01\n",
				"supplement-i/41: information: the comments on 1024.41 at 2026-02-01 hash to the stored sha256_text " + textSupp + "\n"}, ""},
		{"a changed slice", strings.Replace(raw, "as having been received 45 days or more", "as having been received 46 days or more", 1), false, 1,
			[]string{line, "supplement-i/41: the comments on 1024.41 at 2026-02-01 differ from the stored version: sha256_text "},
			"regcorpus fetch: supplement-i/41: stored source_version_date 2025-07-15, eCFR's latest 2026-02-01: newer versions 2026-02-01; the comments on 1024.41 at 2026-02-01 differ from the stored version: sha256_text "},
		{"a slice that doesn't build", strings.Replace(raw, "<P><I>41(b)(3) Determining", "<P><I>41(b)(4) Determining", 1), false, 1,
			[]string{line, "don't build as regcorpus parse builds the stored version"}, "names no paragraph of 1024.41"},
		{"a removal", "", true, 1,
			[]string{"eCFR's latest 2026-02-01 (removed): newer versions 2026-02-01 (removed)"}, "(R1b); nothing is written"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := suppFake(t)
			f.set(versionsURI("supplement-i/41"), reply{body: newerSupp(tc.removed)})
			if tc.body != "" {
				if tc.body == raw {
					t.Fatal("the case changes nothing")
				}
				f.set(xmlURI("2026-02-01", "supplement-i/41"), reply{body: tc.body})
			}
			root, _ := suppRoot(t, &meta.NullDate{Date: "2026-11-29", Valid: true})
			before := tree(t, root)
			code, stdout, stderr := latestAt(t, root, c, "supplement-i/41")
			if code != tc.code || !strings.Contains(stderr, tc.stderr) || (tc.code == 0 && stderr != "") {
				t.Errorf("exit %d, stderr %q; want %d and %q", code, stderr, tc.code, tc.stderr)
			}
			for _, s := range tc.stdout {
				if !strings.Contains(stdout, s) {
					t.Errorf("stdout lacks %q:\n%s", s, stdout)
				}
			}
			for l := range strings.Lines(stdout) {
				if info := strings.HasPrefix(l, "supplement-i/41: information: "); info != (tc.code == 0) {
					t.Errorf("exit %d, and the line %q is information: %v", tc.code, l, info)
				}
			}
			if !equalTrees(before, tree(t, root)) {
				t.Errorf("files changed")
			}
			if tc.removed && asked(f, apiPath+"/full/") {
				t.Errorf("a removed version's XML was asked")
			}
		})
	}
}

// TestLatestPrintsTheReissueNoteWhateverTheSliceDecides (PR #13's round 6,
// 1b): when eCFR's entry for the stored date has an issue_date on or after
// retrieved_at's day, or one that isn't a date (but not "" or null),
// --latest prints its note after its other lines, as it does for a
// section: whether a newer version's slice hashes to the stored
// sha256_text, differs or doesn't build, or that version is dated after
// the date eCFR is up to date as of, its request fails, its XML isn't
// well-formed, or it removed the appendix.
// The exit code and the other lines are as without the note. A section's
// are as before plan step 8.
func TestLatestPrintsTheReissueNoteWhateverTheSliceDecides(t *testing.T) {
	raw := string(repoFile(t, rawPath("supplement-i/41")))
	same := strings.Replace(raw, "Coverage of RESPA", "Coverage of RESPA.", 1)
	changed := strings.Replace(raw, "as having been received 45 days or more", "as having been received 46 days or more", 1)
	unbuilt := strings.Replace(raw, "<P><I>41(b)(3) Determining", "<P><I>41(b)(4) Determining", 1)
	const (
		late    = `"2026-11-30"`
		bad     = `"2026-11-3"`
		lateFor = " with issue_date 2026-11-30, issued on or after the day the stored file was fetched (retrieved_at "
		badFor  = " with issue_date \"2026-11-3\", not a YYYY-MM-DD date, so whether it was reissued since it was fetched is unknown; run regcorpus fetch --verify "
	)
	noteLate := "supplement-i/41: information: eCFR lists 2025-07-15" + lateFor + "2026-11-29); run regcorpus fetch --verify supplement-i/41\n"
	noteBad := "supplement-i/41: information: eCFR lists 2025-07-15" + badFor + "supplement-i/41\n"
	stands := func(to string) string {
		return "stored source_version_date 2025-07-15, eCFR's latest " + to + ": newer versions " + to + "\n"
	}
	const comments = "supplement-i/41: the comments on 1024.41 at 2026-02-01 "
	for _, tc := range []struct {
		name, section, date string
		removed             bool
		issued              string
		xml                 reply // at date
		code                int
		lines               []string // what each line of stdout starts with
	}{
		{"the stored slice", "supplement-i/41", "2026-02-01", false, late, reply{body: same}, 0,
			[]string{"supplement-i/41: information: " + stands("2026-02-01"), "supplement-i/41: information: the comments on 1024.41 at 2026-02-01 hash to the stored sha256_text " + textSupp + "\n", noteLate}},
		{"a changed slice", "supplement-i/41", "2026-02-01", false, late, reply{body: changed}, 1,
			[]string{"supplement-i/41: " + stands("2026-02-01"), comments + "differ from the stored version: ", noteLate}},
		{"a slice that doesn't build", "supplement-i/41", "2026-02-01", false, late, reply{body: unbuilt}, 1,
			[]string{"supplement-i/41: " + stands("2026-02-01"), comments + "don't build as regcorpus parse builds the stored version: ", noteLate}},
		{"a date after eCFR's", "supplement-i/41", "2026-12-15", false, late, reply{body: same}, 1,
			[]string{"supplement-i/41: " + stands("2026-12-15"), noteLate}},
		{"an XML request that fails", "supplement-i/41", "2026-02-01", false, late, reply{status: http.StatusInternalServerError, body: "down", raw: true}, 2,
			[]string{"supplement-i/41: " + stands("2026-02-01"), noteLate}},
		{"malformed XML", "supplement-i/41", "2026-02-01", false, late, reply{body: raw + "<P>"}, 2,
			[]string{"supplement-i/41: " + stands("2026-02-01"), noteLate}},
		{"a malformed issue_date, a changed slice", "supplement-i/41", "2026-02-01", false, bad, reply{body: changed}, 1,
			[]string{"supplement-i/41: " + stands("2026-02-01"), comments + "differ from the stored version: ", noteBad}},
		{"a removal", "supplement-i/41", "2026-02-01", true, late, reply{}, 1,
			[]string{"supplement-i/41: stored source_version_date 2025-07-15, eCFR's latest 2026-02-01 (removed): newer versions 2026-02-01 (removed)\n", noteLate}},
		{"a section's newer version", "1024.41", "2026-02-01", false, late, reply{}, 1,
			[]string{"1024.41: " + stands("2026-02-01"), "1024.41: information: eCFR lists 2025-07-15" + lateFor + "2026-11-22); run regcorpus fetch --verify 1024.41\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := suppFake(t)
			id, list := "Supplement I to Part 1024", newerSuppAt(tc.date, tc.removed)
			if tc.section == "1024.41" {
				id = tc.section
				list = strings.Replace(versions41, `],"meta"`, `,{"date":"`+tc.date+`","issue_date":"`+tc.date+`","identifier":"1024.41","removed":false}],"meta"`, 1)
			}
			f.set(versionsURI(tc.section), reply{body: strings.Replace(list, `],"meta"`,
				`,{"date":"2025-07-15","issue_date":`+tc.issued+`,"identifier":"`+id+`","removed":false}],"meta"`, 1)})
			if tc.xml.body != "" {
				f.set(xmlURI(tc.date, tc.section), tc.xml)
			}
			root, _ := suppRoot(t, nil)
			before := tree(t, root)
			code, stdout, stderr := latestAt(t, root, c, tc.section)
			lines := strings.SplitAfter(stdout, "\n")
			ok := len(lines) == len(tc.lines)+1 // stdout ends in a LF
			for i := 0; ok && i < len(tc.lines); i++ {
				ok = strings.HasPrefix(lines[i], tc.lines[i])
			}
			if code != tc.code || !ok || (code == 0) != (stderr == "") || strings.Contains(stderr, "issue_date") {
				t.Errorf("exit %d, stdout\n%s\nstderr %q; want %d and lines starting\n%s", code, stdout, stderr, tc.code, strings.Join(tc.lines, "\n"))
			}
			if !equalTrees(before, tree(t, root)) {
				t.Errorf("files changed")
			}
		})
	}
}

// TestLatestAsksForNoSliceAfterUpToDateAsOf (PR #13's round 1, §7, N1):
// --latest never asks eCFR for a date after the one title 12 is up to date
// as of (2026-11-19 in the fake), so a newer latest Supplement I version
// that removed nothing and is dated after it can't have its slice checked:
// it fails closed, exit 1, saying so, and no XML is asked for.
func TestLatestAsksForNoSliceAfterUpToDateAsOf(t *testing.T) {
	f, c := suppFake(t)
	f.set(versionsURI("supplement-i/41"), reply{body: newerSuppAt("2026-12-15", false)})
	f.set(xmlURI("2026-12-15", "supplement-i/41"), reply{body: string(repoFile(t, rawPath("supplement-i/41")))})
	root, _ := suppRoot(t, &meta.NullDate{Date: "2026-11-29", Valid: true})
	before := tree(t, root)
	code, stdout, stderr := latestAt(t, root, c, "supplement-i/41")
	const why = "the comments on 1024.41 at 2026-12-15 can't be checked until eCFR is up to date as of 2026-12-15 (title 12 is up to date as of 2026-11-19)"
	if code != 1 || !strings.Contains(stderr, why) || strings.Contains(stdout, "information") {
		t.Errorf("exit %d, stdout %q, stderr %q; want 1 and %q", code, stdout, stderr, why)
	}
	if asked(f, apiPath+"/full/") {
		t.Errorf("XML asked for a date after eCFR's up-to-date date")
	}
	if !equalTrees(before, tree(t, root)) {
		t.Errorf("files changed")
	}
}

// TestLatestChecksASliceDatedUpToDateAsOf (PR #13's round 2, §3, X9): the
// bound excludes only dates after the one title 12 is up to date as of, so
// a newer latest Supplement I version that removed nothing and is dated
// that very day (2026-11-19 in the fake) is fetched and its slice checked,
// and one that hashes to the stored sha256_text is information, exit 0.
func TestLatestChecksASliceDatedUpToDateAsOf(t *testing.T) {
	const day = "2026-11-19"
	raw := string(repoFile(t, rawPath("supplement-i/41")))
	f, c := suppFake(t)
	f.set(versionsURI("supplement-i/41"), reply{body: newerSuppAt(day, false)})
	f.set(xmlURI(day, "supplement-i/41"), reply{body: strings.Replace(raw, "Coverage of RESPA", "Coverage of RESPA.", 1)})
	root, _ := suppRoot(t, &meta.NullDate{Date: "2026-11-29", Valid: true})
	code, stdout, stderr := latestAt(t, root, c, "supplement-i/41")
	want := "supplement-i/41: information: the comments on 1024.41 at " + day + " hash to the stored sha256_text " + textSupp + "\n"
	if code != 0 || stderr != "" || !strings.Contains(stdout, want) {
		t.Errorf("exit %d, stdout %q, stderr %q; want 0 and %q", code, stdout, stderr, want)
	}
	if !asked(f, apiPath+"/full/"+day+"/") {
		t.Errorf("the slice dated eCFR's up-to-date date was not asked for")
	}
}

// TestLatestFetchesNoXMLWithoutANewerSlice: with eCFR's latest the stored
// version, --latest asks for no XML for supplement-i/41, and with a newer
// version of 1024.41, none for it: only a slice of Supplement I is decided
// by its text (F11).
func TestLatestFetchesNoXMLWithoutANewerSlice(t *testing.T) {
	f, c := suppFake(t)
	root, _ := suppRoot(t, nil)
	if code, stdout, stderr := latestAt(t, root, c, "supplement-i/41"); code != 0 || stdout != "supplement-i/41: stored source_version_date 2025-07-15, eCFR's latest 2025-07-15: no newer version\n" || stderr != "" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if asked(f, apiPath+"/full/") {
		t.Errorf("XML asked with no newer version")
	}
	f.set(versionsURI("1024.41"), reply{body: strings.Replace(versions41, `],"meta"`, `,{"date":"2026-02-01","issue_date":"2026-02-01","identifier":"1024.41","removed":false}],"meta"`, 1)})
	if code, _, _ := latestAt(t, root, c, "1024.41"); code != 1 || asked(f, apiPath+"/full/") {
		t.Errorf("1024.41 newer: exit %d, XML asked %v; want 1 and none", code, asked(f, apiPath+"/full/"))
	}
}

// TestLatestChecksTheSupplementsStoredFiles: sha256_text is what --latest
// compares a newer slice with, so it vouches for it as --verify does: a
// stale tree.json of supplement-i/41 refuses, exit 1, and so does a stale
// one of 1024.41, which its comment headings resolve against.
func TestLatestChecksTheSupplementsStoredFiles(t *testing.T) {
	for p, why := range map[string]string{
		dirSupp + "tree.json": "fetch --latest compares only what it derives again",
		dir41 + "tree.json":   "supplement-i/41's comment headings resolve against 1024.41, which refuses",
	} {
		_, c := suppFake(t)
		root, _ := suppRoot(t, nil)
		writeFile(t, root, p, "{}\n")
		if code, stdout, stderr := latestAt(t, root, c, "supplement-i/41"); code != 1 || stdout != "" || !strings.Contains(stderr, p) || !strings.Contains(stderr, why) {
			t.Errorf("%s stale: exit %d, stdout %q, stderr %q; want 1 and a refusal naming it", p, code, stdout, stderr)
		}
	}
}

// TestGranuleAsksForSupplementIByItsPath: Client.Granule for an appendix
// asks govinfo's content path for Supplement I's granule
// (govinfo.SupplementIPath), never the link service.
func TestGranuleAsksForSupplementIByItsPath(t *testing.T) {
	f, c := suppFake(t)
	s, _ := sourceNamed("supplement-i/41")
	from, body, err := c.Granule(t.Context(), s)
	if err != nil || from != c.Govinfo+govinfo.SupplementIPath("12", "1024", govinfo.EditionYear) || string(body) != string(repoFile(t, granuleSupp)) {
		t.Errorf("Granule = %q, %d bytes, %v", from, len(body), err)
	}
	if asked(f, "/link/") {
		t.Errorf("the link service was asked")
	}
}
