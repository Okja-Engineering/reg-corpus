// Tests for round 2 of PR #11 (ADR 0015): parse, fetch --verify and text
// derive a stored source through one function (§2), and a parse that
// changes sha256_text sets verified_on, if present, to null (§1). Offline:
// fetch --verify runs against the package's fakes, and every refusal here
// comes before any request but titles.json.
package ecfr

import (
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// textAtRoot runs regcorpus text in root.
func textAtRoot(t *testing.T, root string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errw strings.Builder
	code = textMain(root, args, &out, &errw)
	return code, out.String(), errw.String()
}

// setMeta41 rewrites root's 1024.41 meta.yaml as change leaves it.
func setMeta41(t *testing.T, root string, change func(*meta.Meta)) {
	t.Helper()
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

// TestEveryReaderChecksAStoredSourceAlike: parse, fetch --verify and text
// derive a stored source through one function (round 2, §2), so each
// refuses the stored states tried here, exit 1, with the same reason, and
// writes nothing: another section's raw XML stored as 1024.41's, with
// its derived files or without them (the code confirm's c-other30-flow:
// parse wrote 1024.30's tree into 1024.41/ with exit 0, and text's advice
// to run parse looped), and a version_fr_citations the raw XML's <CITA>
// doesn't cite (c-cita), as meta set checks a citation. fetch --verify asks
// nothing but titles.json first.
func TestEveryReaderChecksAStoredSourceAlike(t *testing.T) {
	raw30 := string(repoFile(t, rawPath("1024.30")))
	otherSection := func(derived bool) func(t *testing.T, root string) {
		return func(t *testing.T, root string) {
			writeFile(t, root, rawPath("1024.41"), raw30)
			var sum meta.SHA256
			if derived {
				d, err := anchors.Build([]byte(raw30))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, root, dir41+"tree.json", string(d.TreeJSON))
				writeFile(t, root, dir41+"text.md", string(d.TextMD))
				sum = d.SHA256Text
			}
			setMeta41(t, root, func(m *meta.Meta) {
				m.SHA256Raw = meta.SHA256(sha(raw30))
				if derived {
					m.SHA256Text = sum
				}
			})
		}
	}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, root string)
		say   []string // what every reader's refusal says
	}{
		{"another section's raw XML", otherSection(false),
			[]string{rawPath("1024.41") + ` is section "1024.30"'s raw XML, not 1024.41's`}},
		{"another section's raw XML, its files derived", otherSection(true),
			[]string{rawPath("1024.41") + ` is section "1024.30"'s raw XML, not 1024.41's`}},
		{"a citation the raw XML's <CITA> doesn't cite", func(t *testing.T, root string) {
			setMeta41(t, root, func(m *meta.Meta) { m.VersionFRCitations = []meta.Citation{"90 FR 20792", "1 FR 1"} })
		}, []string{`"1 FR 1" is not cited in the citation note (<CITA>) of ` + rawPath("1024.41"), "version_fr_citations"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, reader := range []string{"parse", "fetch --verify", "text"} {
				f, c := verifyFake(t)
				root := corpusRoot(t)
				stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
				tc.setup(t, root)
				before := tree(t, root)
				var code int
				var stdout, stderr string
				switch reader {
				case "parse":
					code, stdout, stderr = parseAt(t, root, "1024.41")
				case "fetch --verify":
					code, stdout, stderr = verifyAt(t, root, c, "2026-11-25", "1024.41")
					onlyTitlesAsked(t, f)
				case "text":
					code, stdout, stderr = textAtRoot(t, root, "1024-41-a")
				}
				if code != 1 || stdout != "" {
					t.Errorf("%s: exit %d, stdout %q, stderr %q; want 1, nothing printed", reader, code, stdout, stderr)
				}
				for _, s := range tc.say {
					if !strings.Contains(stderr, s) {
						t.Errorf("%s: stderr %q lacks %q", reader, stderr, s)
					}
				}
				if strings.Contains(stderr, "run regcorpus parse") {
					t.Errorf("%s: stderr %q says to run regcorpus parse, which refuses it too", reader, stderr)
				}
				if after := tree(t, root); !equalTrees(before, after) {
					t.Errorf("%s: files changed: before %v, after %v", reader, keysOf(before), keysOf(after))
				}
			}
		})
	}
}

// TestEachReaderWordsItsRefusals: the one check words a refusal as its
// caller does (round 3, §1 and §3). parse keeps main's words for an
// overrides.yaml and for raw XML that doesn't build (confirm2-code's
// dump-main.txt); fetch --verify keeps its own, and text, since round 2,
// fetch --verify's; a stale derived file names what the caller does only
// with what it derives again (L2). Each is the whole of stderr, byte for
// byte, exit 1.
func TestEachReaderWordsItsRefusals(t *testing.T) {
	raw31 := string(repoFile(t, rawPath("1024.31")))
	_, err := anchors.Build([]byte(raw31))
	if err == nil {
		t.Fatal("1024.31's raw XML builds; the case needs raw XML that doesn't")
	}
	overrides := dir41 + "overrides.yaml exists, and applying overrides isn't built yet: the first source that needs a reviewed override builds it"
	build := rawPath("1024.41") + ": " + err.Error()
	stale := dir41 + "text.md: missing, or not what regcorpus parse derives from " + rawPath("1024.41") + ", and "
	regen := ": run regcorpus parse 1024.41 to regenerate them; nothing is written (R1)\n"
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, root string)
		want  map[string]string // each reader's whole stderr; a reader not named isn't run
	}{
		{"an overrides.yaml", func(t *testing.T, root string) { writeFile(t, root, dir41+"overrides.yaml", "") }, map[string]string{
			"parse":          "regcorpus parse: 1024.41: " + overrides + " (R1a). Parsing as if it weren't there would drop its fixes, so nothing is written\n",
			"fetch --verify": "regcorpus fetch: 1024.41: " + overrides + ", and fetch --verify then lists them (R1a); nothing is written\n",
			"text":           "regcorpus text: " + overrides + ", and fetch --verify then lists them (R1a); nothing is written\n",
		}},
		{"raw XML that doesn't build", func(t *testing.T, root string) {
			writeFile(t, root, rawPath("1024.41"), raw31)
			setMeta41(t, root, func(m *meta.Meta) { m.SHA256Raw = meta.SHA256(sha(raw31)) })
		}, map[string]string{
			"parse":          "regcorpus parse: 1024.41: " + build + "\n",
			"fetch --verify": "regcorpus fetch: 1024.41: " + build + "; nothing is written\n",
			"text":           "regcorpus text: " + build + "; nothing is written\n",
		}},
		{"a stale text.md", func(t *testing.T, root string) {
			writeFile(t, root, dir41+"text.md", strings.Replace(readFile(t, root, dir41+"text.md"), "A borrower may enforce", "A borrower may not enforce", 1))
		}, map[string]string{
			"fetch --verify": "regcorpus fetch: 1024.41: " + stale + "fetch --verify vouches only for what it derives again" + regen,
			"text":           "regcorpus text: " + stale + "regcorpus text prints only what it derives again" + regen,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, reader := range []string{"parse", "fetch --verify", "text"} {
				want, ok := tc.want[reader]
				if !ok {
					continue
				}
				f, c := verifyFake(t)
				root := corpusRoot(t)
				stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
				tc.setup(t, root)
				before := tree(t, root)
				var code int
				var stdout, stderr string
				switch reader {
				case "parse":
					code, stdout, stderr = parseAt(t, root, "1024.41")
				case "fetch --verify":
					code, stdout, stderr = verifyAt(t, root, c, "2026-11-25", "1024.41")
					onlyTitlesAsked(t, f)
				case "text":
					code, stdout, stderr = textAtRoot(t, root, "1024-41-a")
				}
				if code != 1 || stdout != "" || stderr != want {
					t.Errorf("%s: exit %d, stdout %q, stderr\n%q\nwant 1, nothing printed, and\n%q", reader, code, stdout, stderr, want)
				}
				if after := tree(t, root); !equalTrees(before, after) {
					t.Errorf("%s: files changed", reader)
				}
			}
		})
	}
}

// TestTextPrintsTheUncheckedFieldsAsStored: the meta.yaml fields nothing
// stored can check (version_effective_date, retrieved_at,
// ecfr_up_to_date_as_of, verified_on) are printed as stored; fetch writes
// the second and third and fetch --verify the last (round 2, §2).
func TestTextPrintsTheUncheckedFieldsAsStored(t *testing.T) {
	root := corpusRoot(t)
	stored41(t, root, &meta.NullDate{Date: "1999-01-01", Valid: true})
	storedSupp(t, root)
	setMeta41(t, root, func(m *meta.Meta) {
		m.VersionEffectiveDate, m.RetrievedAt, m.ECFRUpToDateAsOf = "1990-01-01", "1980-01-01", "1970-01-01"
	})
	code, stdout, stderr := textAtRoot(t, root, "1024-41-a")
	for _, want := range []string{`version_effective_date: "1990-01-01"`, `retrieved_at: "1980-01-01"`, `ecfr_up_to_date_as_of: "1970-01-01"`, `verified_on: "1999-01-01"`} {
		if code != 0 || !strings.Contains(stdout, "\n"+want+"\n") {
			t.Errorf("exit %d, stdout %q, stderr %q; want 0 and %q", code, stdout, stderr, want)
		}
	}
}

// TestParseNullsVerifiedOnOnlyForANewSHA256Text: verified_on vouches for
// one sha256_text (the owner's call Q5, 2026-11-28, on the chief of staff's
// round-2 ruling §1, which came from the owner's step 6 calls F1 and F5;
// ADR 0015). A parse that writes the sha256_text it finds keeps verified_on
// and writes nothing; a parse that writes another (a raw XML edited, its
// sha256_raw made to match: round 2's code confirm's c-rawedit-parse) sets
// verified_on to null in the same write and says so, and text then prints
// that null; a parse after that changes nothing.
func TestParseNullsVerifiedOnOnlyForANewSHA256Text(t *testing.T) {
	root := corpusRoot(t)
	kept := stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
	storedSupp(t, root)
	metaLine := func(verb string, sum meta.SHA256, verified string) string {
		return "1024.41: " + verb + " " + metaPath("1024.41") + `: sha256_text: "` + string(sum) + `", verified_on: ` + verified + "\n"
	}
	code, stdout, stderr := parseAt(t, root, "1024.41")
	if want := "1024.41: unchanged " + dir41 + "tree.json\n1024.41: unchanged " + dir41 + "text.md\n" + metaLine("unchanged", meta.SHA256(text41), `"2026-11-20"`); code != 0 || stdout != want || stderr != "" {
		t.Fatalf("unchanged: exit %d, stdout %q, stderr %q; want 0 and\n%s", code, stdout, stderr, want)
	}
	if got := readFile(t, root, metaPath("1024.41")); got != kept {
		t.Errorf("a parse that changes nothing rewrote meta.yaml:\n%s", got)
	}

	edited := strings.Replace(string(repoFile(t, rawPath("1024.41"))), "within 5 days (excluding", "within 50 days (excluding", 1)
	writeFile(t, root, rawPath("1024.41"), edited)
	setMeta41(t, root, func(m *meta.Meta) { m.SHA256Raw = meta.SHA256(sha(edited)) })
	d, err := anchors.Build([]byte(edited))
	if err != nil {
		t.Fatal(err)
	}
	if d.SHA256Text == meta.SHA256(text41) {
		t.Fatal("the edit doesn't change sha256_text")
	}
	for _, verb := range []string{"wrote", "unchanged"} {
		code, stdout, stderr = parseAt(t, root, "1024.41")
		if want := "1024.41: " + verb + " " + dir41 + "tree.json\n1024.41: " + verb + " " + dir41 + "text.md\n" + metaLine(verb, d.SHA256Text, "null"); code != 0 || stdout != want || stderr != "" {
			t.Fatalf("%s: exit %d, stdout %q, stderr %q; want 0 and\n%s", verb, code, stdout, stderr, want)
		}
		m, err := meta.Parse([]byte(readFile(t, root, metaPath("1024.41"))))
		if err != nil {
			t.Fatal(err)
		}
		if m.SHA256Text != d.SHA256Text || m.VerifiedOn == nil || m.VerifiedOn.Valid {
			t.Errorf("%s: meta.yaml has sha256_text %s, verified_on %+v; want %s and null", verb, m.SHA256Text, m.VerifiedOn, d.SHA256Text)
		}
	}
	code, stdout, stderr = textAtRoot(t, root, "1024-41-b-2-i-B")
	if code != 0 || !strings.Contains(stdout, "within 50 days") || !strings.Contains(stdout, "\nverified_on: null\n") {
		t.Errorf("text: exit %d, stdout %q, stderr %q; want 0, the edited text and verified_on: null", code, stdout, stderr)
	}
}
