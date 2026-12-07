// Tests for round 2 of PR #11 (ADR 0015): parse, fetch --verify and text
// derive a stored source through one function (§2), and a parse that changes
// sha256_text sets verified_on, if present, to null (§1); since ADR 0018,
// verified_sha256_text binds a date to the sha256_text a matching run saw:
// parse and meta set clear a date not bound to it, and text refuses one.
// Offline: fetch --verify runs against the package's fakes, and every
// refusal here comes before any request but titles.json.
package ecfr

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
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
// ADR 0015). A parse that writes the sha256_text it finds keeps verified_on,
// bound to it (ADR 0018), and writes nothing; a parse that writes another (a
// raw XML edited, its sha256_raw made to match: round 2's code confirm's
// c-rawedit-parse) sets verified_on to null in the same write, removing
// verified_sha256_text with it, and says the date was set to null, naming
// the new sha256_text as the cause (ADR 0018), and text then prints that
// null; a parse after that changes nothing.
func TestParseNullsVerifiedOnOnlyForANewSHA256Text(t *testing.T) {
	root := corpusRoot(t)
	kept := stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
	storedSupp(t, root)
	metaLine := func(verb string, sum meta.SHA256, verified string) string {
		if verb == "wrote" && verified == "null" { // the write set the date to null, and says so (ADR 0018)
			return "1024.41: wrote " + metaPath("1024.41") + `: sha256_text: "` + string(sum) + `"` + newTextTail + "\n"
		}
		return "1024.41: " + verb + " " + metaPath("1024.41") + `: sha256_text: "` + string(sum) + `", verified_on: ` + verified + boundTail(verified, string(sum)) + "\n"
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

// The words every command that writes meta.yaml (parse, meta set) ends its
// meta.yaml line with when the writer's rule set a verified_on date to
// null, naming the rule that did (a new sha256_text, ADR 0015, or a date
// not bound to sha256_text, ADR 0018), or removed a verified_sha256_text
// beside no date (ADR 0018).
const (
	newTextTail = "; verified_on: null (sha256_text changed; ADR 0015)"
	unboundTail = "; verified_on: null (it was a date not bound to sha256_text; ADR 0018)"
	removedTail = "; verified_sha256_text removed (it stood beside no verified_on date; ADR 0018)"
)

// TestParseClearsAnUnboundDateOrAStrayHash (ADR 0018, the owner's Q1 and
// Q8): parse, with its derived files current, writes meta.yaml when it
// holds a verified_on date not bound to sha256_text (null) or a
// verified_sha256_text beside no date (removed), offline, and says so in
// meta set's words; it keeps a bound date, printing its hash. A parse of
// supplement-i/41 leaves 1024.41's unbound date as it is.
func TestParseClearsAnUnboundDateOrAStrayHash(t *testing.T) {
	date := &meta.NullDate{Date: "2026-11-20", Valid: true}
	derived := "1024.41: unchanged " + dir41 + "tree.json\n1024.41: unchanged " + dir41 + "text.md\n"
	for _, tc := range []struct {
		name string
		v    *meta.NullDate
		h    meta.SHA256
		line string // meta.yaml's line
	}{
		{"S2 a date with no hash", date, "", "wrote " + metaPath("1024.41") + `: sha256_text: "` + text41 + `"` + unboundTail},
		{"S3 a date bound to another sha256_text", date, otherText, "wrote " + metaPath("1024.41") + `: sha256_text: "` + text41 + `"` + unboundTail},
		{"S5 null beside a hash", &meta.NullDate{}, meta.SHA256(text41), "wrote " + metaPath("1024.41") + `: sha256_text: "` + text41 + `", verified_on: null` + removedTail},
		{"S6 absent beside a hash", nil, meta.SHA256(text41), "wrote " + metaPath("1024.41") + `: sha256_text: "` + text41 + `"` + removedTail},
		{"S1 a date bound to sha256_text", date, meta.SHA256(text41),
			"unchanged " + metaPath("1024.41") + `: sha256_text: "` + text41 + `", verified_on: "2026-11-20", verified_sha256_text: "` + text41 + `"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpusRoot(t)
			stored41(t, root, nil)
			before := setBinding(t, root, "1024.41", tc.v, tc.h)
			code, stdout, stderr := parseAt(t, root, "1024.41")
			if want := derived + "1024.41: " + tc.line + "\n"; code != 0 || stdout != want || stderr != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q; want 0 and\n%s", code, stdout, stderr, want)
			}
			m, err := meta.Parse([]byte(readFile(t, root, metaPath("1024.41"))))
			if err != nil {
				t.Fatal(err)
			}
			if m.Binding() != nil || (m.VerifiedSHA256Text != "") != m.Dated() || m.Dated() != (tc.h == meta.SHA256(text41) && tc.v == date) {
				t.Errorf("meta.yaml after parse: verified_on %+v, verified_sha256_text %q", m.VerifiedOn, m.VerifiedSHA256Text)
			}
			if tc.line[:9] == "unchanged" && readFile(t, root, metaPath("1024.41")) != before {
				t.Errorf("meta.yaml rewritten")
			}
		})
	}
	root := corpusRoot(t)
	stored41(t, root, nil)
	storedSuppOn(t, root, nil)
	before := setBinding(t, root, "1024.41", date, "")
	if code, stdout, stderr := parseAt(t, root, "supplement-i/41"); code != 0 || stderr != "" {
		t.Errorf("parse supplement-i/41: exit %d, stdout %q, stderr %q; want 0", code, stdout, stderr)
	}
	if readFile(t, root, metaPath("1024.41")) != before {
		t.Errorf("parse supplement-i/41 changed 1024.41's meta.yaml")
	}
}

// TestTextRefusesAnUnboundDate (ADR 0018, the owner's Q5, Q8 and Q9): text
// exits 1 and prints nothing when the meta.yaml it prints holds a
// verified_on date not bound to sha256_text (no verified_sha256_text, S2,
// or another, S3), or, for a paragraph of 1024.41, when supplement-i/41's
// does, naming that meta.yaml. A comment checks only supplement-i/41's.
// Every other state prints, a verified_sha256_text beside no date (S5, S6)
// as stored.
func TestTextRefusesAnUnboundDate(t *testing.T) {
	date := &meta.NullDate{Date: "2026-11-20", Valid: true}
	ids := []string{"1024-41-b-2-i-B", "1024-41-a", "1024-41-b-2-i-interp-1"}
	refused := map[string][]string{ // the IDs a bad date in each source refuses
		"1024.41":         {"1024-41-b-2-i-B", "1024-41-a"},
		"supplement-i/41": {"1024-41-b-2-i-B", "1024-41-a", "1024-41-b-2-i-interp-1"},
	}
	sumOf := map[string]meta.SHA256{"1024.41": meta.SHA256(text41), "supplement-i/41": textSupp}
	for _, bad := range []string{"1024.41", "supplement-i/41"} {
		for _, st := range []struct {
			name string
			v    *meta.NullDate
			h    meta.SHA256
		}{
			{"S2", date, ""}, {"S3", date, otherText},
			{"S1", date, sumOf[bad]}, {"S4", &meta.NullDate{}, ""}, {"S5", &meta.NullDate{}, sumOf[bad]},
			{"S6", nil, sumOf[bad]}, {"S7", nil, ""},
		} {
			root := corpusRoot(t)
			stored41(t, root, date)
			storedSuppOn(t, root, date)
			setBinding(t, root, bad, st.v, st.h)
			before := tree(t, root)
			for _, id := range ids {
				for _, args := range [][]string{{id}, {"--json", id}} {
					code, stdout, stderr := textAtRoot(t, root, args...)
					if (st.name == "S2" || st.name == "S3") && slices.Contains(refused[bad], id) {
						if want := metaPath(bad) + `: verified_on "2026-11-20" `; code != 1 || stdout != "" || !strings.Contains(stderr, want) {
							t.Errorf("%s %s, text %v: exit %d, stdout %q, stderr %q; want 1, nothing printed, and %q", bad, st.name, args, code, stdout, stderr, want)
						}
						continue
					}
					if code != 0 || stderr != "" {
						t.Errorf("%s %s, text %v: exit %d, stderr %q; want 0", bad, st.name, args, code, stderr)
						continue
					}
					printsBad := id != "1024-41-b-2-i-interp-1" == (bad == "1024.41")
					if (st.name == "S5" || st.name == "S6") && printsBad {
						want := "\nverified_sha256_text: \"" + string(sumOf[bad]) + "\"\n"
						if args[0] == "--json" {
							want = `"verified_sha256_text":"` + string(sumOf[bad]) + `"`
						}
						if !strings.Contains(stdout, want) {
							t.Errorf("%s %s, text %v: stdout lacks %q, the hash as stored:\n%s", bad, st.name, args, want, stdout)
						}
					}
				}
			}
			if !equalTrees(before, tree(t, root)) {
				t.Errorf("%s %s: files changed", bad, st.name)
			}
		}
	}
	root := corpusRoot(t)
	storedCommittedOn(t, root, "1024.30", nil)
	setBinding(t, root, "1024.30", date, "")
	if code, stdout, stderr := textAtRoot(t, root, "1024-30-a"); code != 1 || stdout != "" || !strings.Contains(stderr, metaPath("1024.30")+`: verified_on "2026-11-20" has no verified_sha256_text`) {
		t.Errorf("1024.30 S2, text 1024-30-a: exit %d, stdout %q, stderr %q; want 1 naming its meta.yaml", code, stdout, stderr)
	}
}

// TestTextRefusesAnUnboundDateLast (ADR 0018's "Where text checks", the
// architect's, which for a comment is the owner's Q9: a comment's "refusal
// order, wording and exit codes … stay as they are"): text's refusal of an
// unbound date comes after every refusal it made before ADR 0018, still
// before anything is printed. So an ID that names no anchor is a miss
// (lookup.ErrNoAnchor, its own words) in a source whose date is unbound, a
// comment's too; and a paragraph of 1024.41 whose own date is unbound gets
// supplement-i/41's stored-file refusal while that source refuses. Of the
// dates themselves, the printed source's is checked first (the same "Where
// text checks"): a paragraph of 1024.41 with both dates unbound names
// 1024.41's meta.yaml, not supplement-i/41's. Each exits 1 with nothing
// printed and nothing written.
func TestTextRefusesAnUnboundDateLast(t *testing.T) {
	date := &meta.NullDate{Date: "2026-11-20", Valid: true}
	for _, tc := range []struct {
		name      string
		unbound   []string
		id        string
		edit      func(t *testing.T, root string)
		want, not string // in stderr; not in it
		miss      bool   // lookup.ErrNoAnchor
	}{
		{"no such paragraph", []string{"1024.41"}, "1024-41-z", nil, `no anchor "1024-41-z" in 1024.41`, "verified_on", true},
		{"no such comment", []string{"supplement-i/41"}, "1024-41-b-2-i-interp-99", nil, `no anchor "1024-41-b-2-i-interp-99" in supplement-i/41`, "verified_on", true},
		{"a paragraph while supplement-i/41 refuses", []string{"1024.41"}, "1024-41-a",
			func(t *testing.T, root string) { writeFile(t, root, dirSupp+"text.md", "stale\n") },
			dirSupp + "text.md", "verified_on", false},
		{"a paragraph with comments while both dates are unbound", []string{"1024.41", "supplement-i/41"}, "1024-41-b-2-i", nil,
			metaPath("1024.41") + `: verified_on "2026-11-20" has no verified_sha256_text`, metaPath("supplement-i/41"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpusRoot(t)
			stored41(t, root, date)
			storedSuppOn(t, root, date)
			for _, id := range tc.unbound {
				setBinding(t, root, id, date, "")
			}
			if tc.edit != nil {
				tc.edit(t, root)
			}
			before := tree(t, root)
			for _, args := range [][]string{{tc.id}, {"--json", tc.id}} {
				code, stdout, stderr := textAtRoot(t, root, args...)
				if code != 1 || stdout != "" || !strings.Contains(stderr, tc.want) || strings.Contains(stderr, tc.not) {
					t.Errorf("text %v: exit %d, stdout %q, stderr %q; want 1, nothing printed, %q and no %q", args, code, stdout, stderr, tc.want, tc.not)
				}
			}
			if _, err := Corpus(root).Anchor(tc.id); errors.Is(err, lookup.ErrNoAnchor) != tc.miss {
				t.Errorf("Anchor(%q): %v; want ErrNoAnchor %t", tc.id, err, tc.miss)
			}
			if !equalTrees(before, tree(t, root)) {
				t.Errorf("files changed")
			}
		})
	}
}
