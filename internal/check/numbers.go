package check

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	// numeralRun is a maximal run of ASCII digits.
	numeralRun = regexp.MustCompile(`[0-9]+`)
	// numberPhrase is a maximal phrase of English number words joined by
	// spaces or hyphens, any case, whole words.
	numberPhrase = regexp.MustCompile(`(?i)\b(?:` + numberWord + `)(?:[ -]+(?:` + numberWord + `))*\b`)
)

// numberWords are the words numberPhrase reads, and what each is.
var numberWords = map[string]int{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
	"seventeen": 17, "eighteen": 18, "nineteen": 19, "twenty": 20, "thirty": 30, "forty": 40, "fifty": 50,
	"sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90, "hundred": 100, "thousand": 1000,
}

// numberWord is numberWords' keys as a regexp alternation, longest first,
// so "seventeen" is read whole, not as "seven".
var numberWord = func() string {
	ws := make([]string, 0, len(numberWords))
	for w := range numberWords {
		ws = append(ws, w)
	}
	slices.SortFunc(ws, func(a, b string) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	return strings.Join(ws, "|")
}()

// numbers is every number read in q (ADR 0021, decision 8): each maximal
// run of ASCII digits, so "47th" and "47-day" read 47 and "147" 147, but
// not one enclosed exactly in parentheses, "(2)", a paragraph label; and
// each maximal phrase of number words, "forty-seven" or "one hundred
// twenty", read as its value, to the thousands.
func numbers(q string) []int {
	var out []int
	for _, m := range numeralRun.FindAllStringIndex(q, -1) {
		if m[0] > 0 && q[m[0]-1] == '(' && m[1] < len(q) && q[m[1]] == ')' {
			continue
		}
		if n, err := strconv.Atoi(q[m[0]:m[1]]); err == nil {
			out = append(out, n)
		}
	}
	for _, m := range numberPhrase.FindAllString(q, -1) {
		out = append(out, phraseValue(m))
	}
	return out
}

// phraseValue is a phrase of number words' value: units, teens and tens
// add; "hundred" multiplies what came since the last thousand; "thousand"
// closes a group.
func phraseValue(s string) int {
	total, cur := 0, 0
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ' ' || r == '-' }) {
		switch v := numberWords[w]; v {
		case 100:
			cur = max(cur, 1) * 100
		case 1000:
			total += max(cur, 1) * 1000
			cur = 0
		default:
			cur += v
		}
	}
	return total + cur
}
