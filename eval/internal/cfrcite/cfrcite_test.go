// Tests for the CFR-cite form of the eval's fixture source (spec
// "Evaluation (R7)", "in CFR-cite form"; ADR 0019; design §2.1): Format
// and Parse are one-to-one over every operative anchor of 1024.41 and its
// 41() comments, read from the committed corpus; Format alone covers every
// anchor of the cite-only 1024.30 and 1024.31, which Parse refuses; every
// other form is refused; and Markers finds [cfr:<cite>] markers.
package cfrcite_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/eval/internal/cfrcite"
	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// root is the corpus root, from this package's directory.
const root = "../../.."

func TestTheDesignsExamples(t *testing.T) {
	for _, tc := range []struct{ id, cite string }{
		{"1024-41-c-2-v-A-1", "12 CFR 1024.41(c)(2)(v)(A)(1)"},
		{"1024-41-a", "12 CFR 1024.41(a)"},
		{"1024-41-b-2-ii-interp-2", "comment 41(b)(2)(ii)-2"},
		{"1024-41-b-1-interp-4-i", "comment 41(b)(1)-4.i"},
		{"1024-41-b-interp-1", "comment 41(b)-1"},
	} {
		if got, err := cfrcite.Format(tc.id); got != tc.cite || err != nil {
			t.Errorf("Format(%s) = %q, %v; want %q", tc.id, got, err, tc.cite)
		}
		if got, err := cfrcite.Parse(tc.cite); got != tc.id || err != nil {
			t.Errorf("Parse(%q) = %q, %v; want %s", tc.cite, got, err, tc.id)
		}
	}
	for _, tc := range []struct{ id, cite string }{
		{"1024-30-b-1", "12 CFR 1024.30(b)(1)"},
		{"1024-31-day", "12 CFR 1024.31 (day)"},
		{"1024-31-successor-in-interest-1", "12 CFR 1024.31 (successor in interest)(1)"},
	} {
		if got, err := cfrcite.Format(tc.id); got != tc.cite || err != nil {
			t.Errorf("Format(%s) = %q, %v; want %q", tc.id, got, err, tc.cite)
		}
		if got, err := cfrcite.Parse(tc.cite); err == nil {
			t.Errorf("Parse(%q) = %q; want a refusal: Format alone covers 1024.30 and 1024.31", tc.cite, got)
		}
	}
}

// TestRoundTripOverEveryOperativeAnchor: for each of the 163 operative
// anchors, Parse(Format(id)) is id, and no two share a cite.
func TestRoundTripOverEveryOperativeAnchor(t *testing.T) {
	as, err := ecfr.Corpus(root).Operative("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	if len(as) != 163 {
		t.Fatalf("%d operative anchors; want 163", len(as))
	}
	seen := map[string]string{}
	for _, a := range as {
		c, err := cfrcite.Format(a.ID)
		if err != nil {
			t.Errorf("Format(%s): %v", a.ID, err)
			continue
		}
		if back, err := cfrcite.Parse(c); back != a.ID || err != nil {
			t.Errorf("Parse(Format(%s)) = Parse(%q) = %q, %v", a.ID, c, back, err)
		}
		if other, ok := seen[c]; ok {
			t.Errorf("%s and %s are both %q", other, a.ID, c)
		}
		seen[c] = a.ID
	}
}

// TestFormatCoversTheCiteOnlySections: every anchor of 1024.30's and
// 1024.31's committed trees formats as its section, then for 1024.31 the
// term of its definition in lowercase in parentheses, then each label in
// parentheses, worked out here from the tree.
func TestFormatCoversTheCiteOnlySections(t *testing.T) {
	n := 0
	for _, sec := range []string{"1024.30", "1024.31"} {
		tr := committed(t, sec)
		var walk func(ns []*parse.Node, term string)
		walk = func(ns []*parse.Node, term string) {
			for _, nd := range ns {
				if !nd.Kind.Anchor() {
					continue
				}
				labels := nd.Path
				if nd.Kind == parse.Definition {
					term = strings.ToLower(nd.Heading)
				}
				if sec == "1024.31" {
					labels = nd.Path[1:]
				}
				want := "12 CFR " + sec
				if sec == "1024.31" {
					want += " (" + term + ")"
				}
				for _, l := range labels {
					want += "(" + l + ")"
				}
				id := anchors.ID(sec, nd.Path)
				if got, err := cfrcite.Format(id); got != want || err != nil {
					t.Errorf("Format(%s) = %q, %v; want %q", id, got, err, want)
				}
				n++
				walk(nd.Children, term)
			}
		}
		walk(tr.Children, "")
	}
	if n != 9+23 {
		t.Errorf("%d anchors formatted; want 1024.30's 9 and 1024.31's 23", n)
	}
}

// committed is the committed tree.json of section sec, decoded.
func committed(t *testing.T, sec string) *parse.Tree {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "sources", "ecfr", "title-12", sec, "tree.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tr parse.Tree
	if err := json.Unmarshal(b, &tr); err != nil {
		t.Fatal(err)
	}
	return &tr
}

// TestParseRefuses: anything but the exact form Format writes for 1024.41
// and its comments.
func TestParseRefuses(t *testing.T) {
	for _, c := range []string{
		"",
		"12 CFR 1024.41",
		"12 CFR 1024.41(b)(2) ",
		" 12 CFR 1024.41(b)",
		"12 CFR  1024.41(b)",
		"12 cfr 1024.41(b)",
		"12 C.F.R. 1024.41(b)",
		"12 CFR 1024.41 (b)",
		"12 CFR 1024.41(b)(02)",
		"12 CFR 1024.41(b)()",
		"12 CFR 1024.41(b)(Ab)",
		"12 CFR 1024.41(b)(2",
		"12 CFR 1024.41(b)(2)-1",
		"12 CFR 1024.41(b)(2)(interp)(1)",
		"§ 1024.41(b)",
		"1024.41(b)",
		"1024-41-b",
		"12 CFR 1024.30(b)(1)",
		"12 CFR 1024.31 (day)",
		"12 CFR 1024.31(day)",
		"Comment 41(b)-1",
		"comment 41(b)",
		"comment 41(b)-01",
		"comment 41(b)-0",
		"comment 41(b)-1.",
		"comment 41(b)-1.I",
		"comment 41(b)-1.i.ii",
		"comment 41(b)-1-i",
		"comment 1024.41(b)-1",
		"comment 41 (b)-1",
		"comment 30(b)-1",
	} {
		if id, err := cfrcite.Parse(c); err == nil {
			t.Errorf("Parse(%q) = %q; want a refusal", c, id)
		}
	}
}

// TestFormatRefuses: anything that is no anchor ID of the four sources'
// forms.
func TestFormatRefuses(t *testing.T) {
	for _, id := range []string{
		"", "1024-41", "1024-41-", "1024-41-b--1", "1024-41-b-2-", "1024-40-a", "1024-410-a",
		"1024-41-b2", "1024-41-b-02", "1024-41-Ab",
		"1024-41-b-interp", "1024-41-b-interp-01", "1024-41-b-interp-1-i-ii", "1024-41-b-interp-1-I", "1024-41-b-interp-x",
		"1024-30-a-interp-1", "1024-30",
		"1024-31", "1024-31-1", "1024-31-Day", "1024-31-interp-1", "1024-31-day-interp-1",
		"12 CFR 1024.41(b)",
	} {
		if c, err := cfrcite.Format(id); err == nil {
			t.Errorf("Format(%q) = %q; want a refusal", id, c)
		}
	}
}

// TestSubItemsAreRomanNumeralsIToXXXIX (the chief of staff's Round 13, F4):
// a sub-item's numeral is a valid lowercase roman numeral from i to xxxix,
// written out here from the numbers; every other string of i, v, x and l up
// to seven letters ("iiii", "vx", "lxl", "xl" among them) is refused by
// Format and Parse alike.
func TestSubItemsAreRomanNumeralsIToXXXIX(t *testing.T) {
	valid := map[string]bool{}
	for n := 1; n <= 39; n++ {
		s := strings.Repeat("x", n/10)
		s += []string{"", "i", "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix"}[n%10]
		valid[s] = true
	}
	if len(valid) != 39 || !valid["xxxix"] || !valid["xiv"] || valid["xl"] {
		t.Fatalf("the numerals worked out here: %v", valid)
	}
	strs := []string{""}
	for size := 1; size <= 7; size++ {
		var next []string
		for _, s := range strs {
			for _, c := range "ivxl" {
				next = append(next, s+string(c))
			}
		}
		strs = next
		for _, s := range strs {
			id, cite := "1024-41-b-interp-1-"+s, "comment 41(b)-1."+s
			got, ferr := cfrcite.Format(id)
			back, perr := cfrcite.Parse(cite)
			switch {
			case valid[s] && (got != cite || ferr != nil || back != id || perr != nil):
				t.Errorf("%q: Format %q, %v; Parse %q, %v; want %q both ways", s, got, ferr, back, perr, cite)
			case !valid[s] && (ferr == nil || perr == nil):
				t.Errorf("%q: Format %q, %v; Parse %q, %v; want both to refuse", s, got, ferr, back, perr)
			}
		}
	}
}

// TestMarkers: every [cfr:<cite>] marker on a line, in order, each with its
// cite, the anchor ID it parses to and its byte span; a marker whose cite
// Parse refuses, or one never closed, is an error.
func TestMarkers(t *testing.T) {
	line := `The servicer must act "within 5 days" [cfr:12 CFR 1024.41(b)(2)(i)(B)] and [cfr:comment 41(b)-1].`
	ms, err := cfrcite.Markers(line)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range ms {
		got = append(got, m.ID+"|"+m.Cite+"|"+line[m.Start:m.End])
	}
	want := []string{
		"1024-41-b-2-i-B|12 CFR 1024.41(b)(2)(i)(B)|[cfr:12 CFR 1024.41(b)(2)(i)(B)]",
		"1024-41-b-interp-1|comment 41(b)-1|[cfr:comment 41(b)-1]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Markers: %q; want %q", got, want)
	}
	if ms, err := cfrcite.Markers("no marker here, not even [obl:RX-1@1]"); ms != nil || err != nil {
		t.Errorf("no marker: %v, %v", ms, err)
	}
	for _, bad := range []string{
		"[cfr:12 CFR 1024.41(z)(2) ]",
		"[cfr: 12 CFR 1024.41(b)]",
		"[cfr:12 CFR 1024.30(b)]",
		"[cfr:12 CFR 1024.41(b), 12 CFR 1024.41(c)]",
		"[cfr:12 CFR 1024.41(b)",
		"[cfr:12 CFR 1024.41(b)[cfr:12 CFR 1024.41(c)]",
		"[cfr:]",
	} {
		if ms, err := cfrcite.Markers(bad); err == nil {
			t.Errorf("Markers(%q) = %v; want an error", bad, ms)
		}
	}
}
