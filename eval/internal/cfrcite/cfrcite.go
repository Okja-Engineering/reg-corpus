// Package cfrcite is the CFR-cite form the eval's fixture source is written
// in (spec "Evaluation (R7)": `eval/fixture-src/`, "in CFR-cite form"; plan
// step 10, ADR 0019; design §2.1), and the [cfr:<cite>] markers that carry
// it in the fixture's spec.md.
//
//   - A regulation anchor of 1024.41 is "12 CFR 1024.41" and each label in
//     parentheses: 1024-41-c-2-v-A-1 is 12 CFR 1024.41(c)(2)(v)(A)(1).
//   - A Supplement I comment on it is "comment 41", its paragraph's labels
//     in parentheses, "-" and its number, and for a sub-item "." and its
//     roman numeral: 1024-41-b-2-ii-interp-2 is comment 41(b)(2)(ii)-2, and
//     1024-41-b-1-interp-4-i is comment 41(b)(1)-4.i.
//   - The cite-only 1024.30 is as 1024.41 (12 CFR 1024.30(b)(1)); 1024.31
//     is its section, a space, its definition's term in parentheses (the
//     slug with spaces) and any labels: 12 CFR 1024.31 (day), 12 CFR
//     1024.31 (successor in interest)(1).
//
// Format and Parse are one-to-one for 1024.41 and its comments: Parse
// accepts a cite only if Format writes it from the ID Parse reads. Format
// alone covers 1024.30 and 1024.31, which the fixture never cites (ADR
// 0019, "Fixture source"); grading's normalization formats them. Neither
// reads the corpus: whether an ID names a stored anchor is the caller's to
// check (lookup.Corpus.Operative). The eval's graders read this package,
// so they run it from a git archive of a pinned commit (ADR 0019
// Decision 8, "Pinned code").
package cfrcite

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// The three sections whose anchor IDs Format reads, by ID prefix.
const (
	id41 = "1024-41-"
	id30 = "1024-30-"
	id31 = "1024-31-"
)

// interp is the segment of a comment's anchor ID before its number
// (parse.Interp).
const interp = "interp"

var (
	label  = regexp.MustCompile(`^(?:[a-z]+|[1-9][0-9]*|[A-Z]+)$`)
	number = regexp.MustCompile(`^[1-9][0-9]*$`)
	// roman is a sub-item's numeral: a valid lowercase roman numeral, i
	// to xxxix.
	roman = regexp.MustCompile(`^(?:x{1,3}(?:ix|iv|v?i{0,3})|ix|iv|v?i{1,3}|v)$`)
	word  = regexp.MustCompile(`^[a-z]+$`)

	reg41     = regexp.MustCompile(`^12 CFR 1024\.41((?:\([A-Za-z0-9]+\))+)$`)
	comment41 = regexp.MustCompile(`^comment 41((?:\([A-Za-z0-9]+\))*)-([0-9]+)(?:\.([a-z]+))?$`)
	parens    = regexp.MustCompile(`\(([A-Za-z0-9]+)\)`)
)

// ErrNotACite is what Parse and Format refuse with, each refusal naming
// what it refused.
var ErrNotACite = errors.New("cfrcite: not a cite of an anchor in the fixture's form")

func refuse(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrNotACite}, a...)...)
}

// labels is "(" + l + ")" for each l, after checking each is a label: a
// run of lowercase letters, of digits not starting 0, or of capitals.
func labels(id string, ls []string) (string, error) {
	var b strings.Builder
	for _, l := range ls {
		if !label.MatchString(l) {
			return "", refuse("%q: %q is no label", id, l)
		}
		b.WriteString("(" + l + ")")
	}
	return b.String(), nil
}

// Format is the cite of the anchor ID id, of 1024.41, its 41() comments,
// 1024.30 or 1024.31. It refuses (ErrNotACite) an ID of any other section,
// a section's own ID, an empty segment, a segment that is no label, an
// "interp" segment outside 1024.41, a comment without a number, or with a
// number starting 0, or with more than a number and a roman numeral after
// it, a sub-item whose numeral is no lowercase roman numeral from i to
// xxxix, and a 1024.31 ID with no term.
func Format(id string) (string, error) {
	var sec string
	switch {
	case strings.HasPrefix(id, id41):
		sec = "1024.41"
	case strings.HasPrefix(id, id30):
		sec = "1024.30"
	case strings.HasPrefix(id, id31):
		sec = "1024.31"
	default:
		return "", refuse("%q is no anchor ID of 1024.41, its comments, 1024.30 or 1024.31", id)
	}
	segs := strings.Split(id[len(id41):], "-")
	at := -1
	for i, s := range segs {
		if s == interp {
			if at >= 0 || sec != "1024.41" {
				return "", refuse("%q: %q only once, and only under 1024.41", id, interp)
			}
			at = i
		}
	}
	switch {
	case at >= 0:
		para, rest := segs[:at], segs[at+1:]
		ls, err := labels(id, para)
		if err != nil {
			return "", err
		}
		if len(rest) == 0 || len(rest) > 2 || !number.MatchString(rest[0]) {
			return "", refuse("%q: a comment is its paragraph, %q, its number and at most a roman numeral", id, interp)
		}
		c := "comment 41" + ls + "-" + rest[0]
		if len(rest) == 2 {
			if !roman.MatchString(rest[1]) {
				return "", refuse("%q: %q is no sub-item", id, rest[1])
			}
			c += "." + rest[1]
		}
		return c, nil
	case sec == "1024.31":
		// The term is every segment before the trailing run of numbers, the
		// only labels under a definition of 1024.31.
		n := len(segs)
		for n > 0 && number.MatchString(segs[n-1]) {
			n--
		}
		if n == 0 {
			return "", refuse("%q: a 1024.31 anchor ID starts with its term", id)
		}
		for _, w := range segs[:n] {
			if !word.MatchString(w) {
				return "", refuse("%q: %q is no word of a term", id, w)
			}
		}
		ls, err := labels(id, segs[n:])
		if err != nil {
			return "", err
		}
		return "12 CFR 1024.31 (" + strings.Join(segs[:n], " ") + ")" + ls, nil
	}
	ls, err := labels(id, segs)
	if err != nil {
		return "", err
	}
	return "12 CFR " + sec + ls, nil
}

// Parse is the anchor ID of c, a cite of a regulation anchor of 1024.41 or
// of a 41() comment in exactly the form Format writes, so Format(Parse(c))
// is c and Parse(Format(id)) is id. Anything else is refused
// (ErrNotACite): another section (1024.30 and 1024.31 included: the
// fixture never cites them), another spelling, case or spacing, an empty
// or zero-led label, and a stray character anywhere.
func Parse(c string) (string, error) {
	var id string
	if m := reg41.FindStringSubmatch(c); m != nil {
		id = "1024-41"
		for _, p := range parens.FindAllStringSubmatch(m[1], -1) {
			id += "-" + p[1]
		}
	} else if m := comment41.FindStringSubmatch(c); m != nil {
		id = "1024-41"
		for _, p := range parens.FindAllStringSubmatch(m[1], -1) {
			id += "-" + p[1]
		}
		id += "-" + interp + "-" + m[2]
		if m[3] != "" {
			id += "-" + m[3]
		}
	} else {
		return "", refuse("%q is neither \"12 CFR 1024.41\" and labels nor \"comment 41\", labels, \"-\" and a number", c)
	}
	back, err := Format(id)
	if err != nil {
		return "", err
	}
	if back != c {
		return "", refuse("%q is not the form of %s, %q", c, id, back)
	}
	return id, nil
}

// Marker is one [cfr:<cite>] marker on a line: its cite, the anchor ID
// Parse reads from it, and its bytes, [Start, End), brackets included.
type Marker struct {
	Cite, ID   string
	Start, End int
}

// open is how a marker starts.
const open = "[cfr:"

// Markers is every [cfr:<cite>] marker on line, in order, one cite each.
// A marker never closed by "]", one holding another's "[cfr:", and one
// whose cite Parse refuses (a list, a space, another section) are errors,
// and no markers are returned; a line with none gives nil.
func Markers(line string) ([]Marker, error) {
	var out []Marker
	for at := 0; ; {
		i := strings.Index(line[at:], open)
		if i < 0 {
			return out, nil
		}
		start := at + i
		j := strings.IndexByte(line[start:], ']')
		if j < 0 {
			return nil, fmt.Errorf("cfrcite: a marker at byte %d is never closed by \"]\"", start)
		}
		end := start + j + 1
		cite := line[start+len(open) : end-1]
		if strings.Contains(cite, open) {
			return nil, fmt.Errorf("cfrcite: a marker at byte %d holds another marker's %q", start, open)
		}
		id, err := Parse(cite)
		if err != nil {
			return nil, fmt.Errorf("cfrcite: the marker at byte %d: %w", start, err)
		}
		out = append(out, Marker{Cite: cite, ID: id, Start: start, End: end})
		at = end
	}
}
