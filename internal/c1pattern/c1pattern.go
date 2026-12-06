// Package c1pattern is C1's pattern set (spec "Check rules", C1), pinned by
// ADR 0019 Decision 5 before the eval is frozen (plan step 10; design
// §2.1). C1 (plan step 22) calls Find and no other pattern code to decide
// whether a paragraph needs a citation; the eval's seed draw calls
// DayCount and its fixture lint (eval/seed) Find. Its non-test files are in
// the eval's freeze manifest (eval/freeze.sha256): any change to it after
// the freeze caps the eval's outcome at revise (ADR 0019 Decision 10,
// "Caps"), so its regexes change only with that ADR.
//
// Matching is case-insensitive, on the text as given, with Go's RE2
// (\b is an ASCII word boundary, and \s ASCII white space: space, tab,
// newline, form feed and carriage return). Between two words every pattern
// takes \s+, so a line break inside a paragraph is a space to it; a
// hyphenated form takes ASCII "-" only, and a no-break space, a Unicode
// hyphen or a dash is neither (a known limit). The patterns:
//   - P1, a day count: digits or a number word (one to ninety, optionally
//     hyphenated with one to nine, or hundred), then an optional hyphen or
//     white space, an optional "business" or "calendar", and "day" or
//     "days": "5 days", "five days", "30-day", "seven-day", "forty-five
//     days", "5 business days".
//   - P2, an ordinal day: "45th day", "120th day", "first business day".
//   - P3 "business day(s)", P4 "calendar day(s)", P5 "before a
//     foreclosure sale".
//   - P6, a CFR citation: "12 CFR" or "12 C.F.R.", "§", "1024." and
//     digits, a bare "paragraph (x)", "comment NN(", and "Supplement I".
//
// It holds no rule content: the patterns are the spec's list, made exact.
package c1pattern

import (
	"regexp"
	"slices"
	"strings"
)

// numberWord is P1's number words: one to ninety, optionally hyphenated
// with one to nine ("forty-five"), or hundred.
const numberWord = `(?:one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|thirty|forty|fifty|sixty|seventy|eighty|ninety|hundred)(?:-(?:one|two|three|four|five|six|seven|eight|nine))?`

// Pattern is one regex of the set, by the name of the pattern it belongs
// to (P1..P6; P6 is six regexes) and its expression as ADR 0019 pins it,
// compiled case-insensitive.
type Pattern struct {
	Name string
	Expr string
	re   *regexp.Regexp
}

var patterns = compile([]Pattern{
	{Name: "P1", Expr: `\b(?:\d+|` + numberWord + `)(?:-|\s+)?(?:business\s+|calendar\s+)?days?\b`},
	{Name: "P2", Expr: `\b(?:\d+(?:st|nd|rd|th)|first|second|third|fourth|fifth|sixth|seventh|eighth|ninth|tenth)(?:-|\s+)(?:business\s+|calendar\s+)?day\b`},
	{Name: "P3", Expr: `\bbusiness\s+days?\b`},
	{Name: "P4", Expr: `\bcalendar\s+days?\b`},
	{Name: "P5", Expr: `\bbefore\s+a\s+foreclosure\s+sale\b`},
	{Name: "P6", Expr: `\b\d+\s*C\.?F\.?R\.?\b`},
	{Name: "P6", Expr: `§`},
	{Name: "P6", Expr: `\b1024\.\d+\b`},
	{Name: "P6", Expr: `\bparagraphs?\s+\([a-z0-9]+\)`},
	{Name: "P6", Expr: `\bcomments?\s+\d+\(`},
	{Name: "P6", Expr: `\bsupplement\s+I\b`},
})

func compile(ps []Pattern) []Pattern {
	for i := range ps {
		ps[i].re = regexp.MustCompile(`(?i)` + ps[i].Expr)
	}
	return ps
}

// Patterns is the set, in order: P1 to P5, then P6's six regexes.
func Patterns() []Pattern { return slices.Clone(patterns) }

// Match is one match: the pattern it is of, "P1".."P6", and the byte
// offsets in the text of what it matched, [Start, End).
type Match struct {
	Pattern    string
	Start, End int
}

// Find is every match of every pattern in text, on the text as given (each
// regex's leftmost, non-overlapping matches), sorted by Start, then
// Pattern, then End; nil if none. C1 (plan step 22) calls it on each
// paragraph and no other pattern code: a paragraph fails C1 when Find
// returns any match and the paragraph holds no [obl: (ADR 0019, step 22
// pins).
func Find(text string) []Match {
	var out []Match
	for _, p := range patterns {
		for _, loc := range p.re.FindAllStringIndex(text, -1) {
			out = append(out, Match{Pattern: p.Name, Start: loc[0], End: loc[1]})
		}
	}
	slices.SortStableFunc(out, func(a, b Match) int {
		if a.Start != b.Start {
			return a.Start - b.Start
		}
		if a.Pattern != b.Pattern {
			return strings.Compare(a.Pattern, b.Pattern)
		}
		return a.End - b.End
	})
	return out
}

// DayCount reports whether text, as given, has a P1 or P2 match: a day
// count or an ordinal day. The eval's draw calls it on an anchor's own text
// exactly as stored, raw and not normalized, to decide which anchors can
// be the C1 seed (ADR 0019, "Lists").
func DayCount(text string) bool {
	return slices.ContainsFunc(Find(text), func(m Match) bool { return m.Pattern == "P1" || m.Pattern == "P2" })
}
