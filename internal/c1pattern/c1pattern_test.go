// Tests for C1's pattern set (spec "Check rules", C1; ADR 0019 Decision 5;
// design §2.1): the regexes are exactly the pinned ones; each pattern has
// a phrase it matches and one it doesn't; matching is case-insensitive and
// returns every match; and every day count in the four stored text.md
// files matches, found here by a reading of the text that shares no code
// with the patterns.
package c1pattern_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/okja-engineering/reg-corpus/internal/c1pattern"
)

// nw is the number-word alternation ADR 0019 pins inside P1.
const nw = `(?:one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|thirty|forty|fifty|sixty|seventy|eighty|ninety|hundred)(?:-(?:one|two|three|four|five|six|seven|eight|nine))?`

// pinned is ADR 0019 Decision 5's set, as the ADR writes it: a change to
// any regex is a change to the frozen eval (design §2.4.6), so it shows
// here first.
var pinned = []struct{ name, expr string }{
	{"P1", `\b(?:\d+|` + nw + `)(?:-|\s+)?(?:business\s+|calendar\s+)?days?\b`},
	{"P2", `\b(?:\d+(?:st|nd|rd|th)|first|second|third|fourth|fifth|sixth|seventh|eighth|ninth|tenth)(?:-|\s+)(?:business\s+|calendar\s+)?day\b`},
	{"P3", `\bbusiness\s+days?\b`},
	{"P4", `\bcalendar\s+days?\b`},
	{"P5", `\bbefore\s+a\s+foreclosure\s+sale\b`},
	{"P6", `\b\d+\s*C\.?F\.?R\.?\b`},
	{"P6", `§`},
	{"P6", `\b1024\.\d+\b`},
	{"P6", `\bparagraphs?\s+\([a-z0-9]+\)`},
	{"P6", `\bcomments?\s+\d+\(`},
	{"P6", `\bsupplement\s+I\b`},
}

func TestThePatternsAreThePinnedOnes(t *testing.T) {
	got := c1pattern.Patterns()
	if len(got) != len(pinned) {
		t.Fatalf("%d patterns; want %d", len(got), len(pinned))
	}
	for i, p := range pinned {
		if got[i].Name != p.name || got[i].Expr != p.expr {
			t.Errorf("pattern %d: %s %q; want %s %q", i, got[i].Name, got[i].Expr, p.name, p.expr)
		}
	}
}

// names is the patterns that match s, each once, in P1..P6 order.
func names(s string) []string {
	var out []string
	for _, sp := range c1pattern.Find(s) {
		if !slices.Contains(out, sp.Pattern) {
			out = append(out, sp.Pattern)
		}
	}
	slices.Sort(out)
	return out
}

// TestEachPatternMatchesAndMisses: a positive and a negative per pattern,
// the day-count phrases design §2.1 names among the positives.
func TestEachPatternMatchesAndMisses(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want []string
	}{
		// P1: digits or number words, hyphen or space, optional day type.
		{"within 5 days of receipt", []string{"P1"}},
		{"within five days of receipt", []string{"P1"}},
		{"a 30-day period", []string{"P1"}},
		{"a seven-day notice", []string{"P1"}},
		{"thirty days after", []string{"P1"}},
		{"forty-five days after", []string{"P1"}},
		{"Seven-Day notice", []string{"P1"}},
		{"5 business days", []string{"P1", "P3"}},
		{"ten calendar days", []string{"P1", "P4"}},
		{"one hundred days", []string{"P1"}},
		{"5days", []string{"P1"}},
		{"the number of days", nil},
		{"someday soon", nil},
		{"weekdays", nil},
		// P2: ordinals.
		{"the 45th day", []string{"P2"}},
		{"the 120th day", []string{"P2"}},
		{"the first business day", []string{"P2", "P3"}},
		{"the third day", []string{"P2"}},
		{"the 45th of the month", nil},
		{"the eleventh day", nil},
		// P3, P4.
		{"by the next business day", []string{"P3"}},
		{"by the next calendar day", []string{"P4"}},
		{"business hours", nil},
		{"calendar year", nil},
		// P5.
		{"Before a foreclosure sale, the servicer", []string{"P5"}},
		{"before the foreclosure sale", nil},
		// P6.
		{"12 CFR 1024.41", []string{"P6"}},
		{"12 C.F.R. part 1024", []string{"P6"}},
		{"under § 41", []string{"P6"}},
		{"section 1024.41", []string{"P6"}},
		{"paragraph (c)(1)", []string{"P6"}},
		{"paragraphs (b) and (c)", []string{"P6"}},
		{"comment 41(b)-1", []string{"P6"}},
		{"Supplement I to part 1024", []string{"P6"}},
		{"see the paragraph above", nil},
		{"a comment on 41", nil},
		{"supplemental information", nil},
		{"version 1024", nil},
		// Between words, P1 to P5 take any run of ASCII white space, as P6
		// does, so a paragraph that breaks a line inside a phrase still
		// matches (the chief of staff's Round 13, F3).
		{"within 30\ndays of receipt", []string{"P1"}},
		{"within 30\tdays", []string{"P1"}},
		{"within 30  days", []string{"P1"}},
		{"thirty\r\ndays after", []string{"P1"}},
		{"5 business\ndays", []string{"P1", "P3"}},
		{"ten\tcalendar  days", []string{"P1", "P4"}},
		{"the 45th\nday", []string{"P2"}},
		{"the first  business\tday", []string{"P2", "P3"}},
		{"by the next business\nday", []string{"P3"}},
		{"by the next calendar\tday", []string{"P4"}},
		{"Before a\nforeclosure  sale, the servicer", []string{"P5"}},
		// Known limit (Round 13, F3): the hyphen stays ASCII "-", and a
		// no-break space, a Unicode hyphen or a dash is no space.
		{"within 30 days", nil},
		{"a 30‐day period", nil},
		{"a 30–day period", nil},
		{"before a foreclosure sale", nil},
		{"forty‑five days", []string{"P1"}}, // only "five days"
		// Nothing.
		{"The servicer must respond promptly.", nil},
	} {
		if got := names(tc.s); !slices.Equal(got, tc.want) {
			t.Errorf("Match(%q) by %v; want %v", tc.s, got, tc.want)
		}
	}
}

// TestMatchReturnsEveryMatch: every match of every pattern, in order of
// where it starts, each span the bytes it matched.
func TestMatchReturnsEveryMatch(t *testing.T) {
	s := "Within 5 days, and again 10 business days later, per 12 CFR 1024.41."
	got := c1pattern.Find(s)
	var texts []string
	for i, sp := range got {
		texts = append(texts, sp.Pattern+":"+s[sp.Start:sp.End])
		if i > 0 && got[i-1].Start > sp.Start {
			t.Errorf("span %d starts before span %d", i, i-1)
		}
	}
	want := []string{"P1:5 days", "P1:10 business days", "P3:business days", "P6:12 CFR", "P6:1024.41"}
	if !slices.Equal(texts, want) {
		t.Errorf("Match: %v; want %v", texts, want)
	}
	if got := c1pattern.Find("no day count here"); got != nil {
		t.Errorf("Match of nothing: %v; want nil", got)
	}
}

// TestDayCount: true exactly when Find has a P1 or P2 match, on the text
// as given (raw: a no-break space between a count and "days" is no space
// to P1, so the draw reads own text exactly as stored).
func TestDayCount(t *testing.T) {
	for s, want := range map[string]bool{
		"within 30 days":            true,
		"the 45th day":              true,
		"a seven-day notice":        true,
		"the next business day":     false, // P3 only
		"before a foreclosure sale": false,
		"12 CFR 1024.41":            false,
		"no count":                  false,
		"within 30\u00a0days":       false, // a no-break space
		"within 30\ndays":           true,  // a line break inside a paragraph
	} {
		if got := c1pattern.DayCount(s); got != want {
			t.Errorf("DayCount(%q) = %t; want %t", s, got, want)
		}
	}
}

// numberWords is every English number word up to ninety-nine and
// "hundred", written out here apart from the package's alternation.
func numberWords() map[string]bool {
	ones := strings.Fields("one two three four five six seven eight nine")
	words := map[string]bool{"hundred": true}
	for _, w := range append(ones, strings.Fields("ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen")...) {
		words[w] = true
	}
	for _, tens := range strings.Fields("twenty thirty forty fifty sixty seventy eighty ninety") {
		words[tens] = true
		for _, o := range ones {
			words[tens+"-"+o] = true
		}
	}
	return words
}

// isCount reports whether w, lowercased, counts days: digits, a number
// word, or an ordinal (digits and a suffix, or first to tenth).
func isCount(w string) bool {
	w = strings.ToLower(w)
	if numberWords()[w] {
		return true
	}
	digits := strings.TrimRightFunc(w, unicode.IsLetter)
	if digits != "" && strings.Trim(digits, "0123456789") == "" {
		suffix := w[len(digits):]
		return suffix == "" || slices.Contains([]string{"st", "nd", "rd", "th"}, suffix)
	}
	return slices.Contains(strings.Fields("first second third fourth fifth sixth seventh eighth ninth tenth"), w)
}

// TestEveryStoredDayCountMatches (design §2.1): in each of the four stored
// text.md files, every "day" or "days" whose word before it, past an
// optional "business" or "calendar", is a count, joined by a space or a
// hyphen, lies inside a P1 or P2 match of its paragraph. The day counts
// are found by splitting words, not by the patterns.
func TestEveryStoredDayCountMatches(t *testing.T) {
	word := regexp.MustCompile(`[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*`)
	n := 0
	for _, dir := range []string{"1024.41", "supplement-i/41", "1024.30", "1024.31"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "sources", "ecfr", "title-12", filepath.FromSlash(dir), "text.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, para := range strings.Split(string(b), "\n\n") {
			locs := word.FindAllStringIndex(para, -1)
			for i, l := range locs {
				w := para[l[0]:l[1]]
				// A hyphenated count and day ("30-day") is one word here.
				count, day := "", ""
				switch {
				case strings.HasSuffix(strings.ToLower(w), "-day"), strings.HasSuffix(strings.ToLower(w), "-days"):
					count, day = w[:strings.LastIndex(w, "-")], w
				case strings.EqualFold(w, "day"), strings.EqualFold(w, "days"):
					j := i - 1
					if j >= 0 && slices.Contains([]string{"business", "calendar"}, strings.ToLower(para[locs[j][0]:locs[j][1]])) {
						j--
					}
					if j >= 0 && strings.TrimSpace(para[locs[j][1]:l[0]]) == "" || j >= 0 && para[locs[j][1]:l[0]] == "-" {
						count, day = para[locs[j][0]:locs[j][1]], w
					}
				}
				if count == "" || !isCount(count) {
					continue
				}
				n++
				covered := false
				for _, sp := range c1pattern.Find(para) {
					if (sp.Pattern == "P1" || sp.Pattern == "P2") && sp.Start <= l[0] && l[1] <= sp.End {
						covered = true
					}
				}
				if !covered {
					t.Errorf("%s: the day count %q ... %q is in no P1 or P2 match", dir, count, day)
				}
			}
		}
	}
	if n < 60 {
		t.Errorf("%d day counts found in the stored text; the reading found too few to be one", n)
	}
	t.Logf("%d day counts, each matched", n)
}
