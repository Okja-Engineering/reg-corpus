// Tests for the eligibility lists (plan step 10; ADR 0019, "Lists"; design
// §2.2): related() as the footprint rule, and the committed eligible.yaml
// meeting the no-fail condition, each entry quoting its own text.
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestRelatedIsTheFootprintRule (the chief of staff's Round 15, F41): two
// anchors are related when the paragraphs they cover, a comment covering
// the paragraph it glosses, are the same or one is above the other; the
// relation is symmetric, and "-" bounds an ID's segments.
func TestRelatedIsTheFootprintRule(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"1024-41-c-1", "1024-41-c-1", true},
		{"1024-41-c", "1024-41-c-1-i", true},                        // an ancestor
		{"1024-41-c-1", "1024-41-c-1-interp-2", true},               // a comment on it
		{"1024-41-c-1-i", "1024-41-c-1-interp-2", true},             // a comment on its parent (R10 F-L7)
		{"1024-41-k-3", "1024-41-k-interp-1", true},                 // a comment on its ancestor (R10 F-L7)
		{"1024-41-c-1-i-A", "1024-41-c-1-interp-2", true},           // further down
		{"1024-41-c-interp-1", "1024-41-c-1-interp-2", true},        // comments on related paragraphs (F41)
		{"1024-41-c-1-interp-1", "1024-41-c-1-interp-2", true},      // two comments on one paragraph
		{"1024-41-c-1-interp-2", "1024-41-c-1-interp-2-i", true},    // a comment's sub-item
		{"1024-41-c-1-interp-2-i", "1024-41-c-1-interp-3-ii", true}, // sub-items of comments on one paragraph
		{"1024-41-interp-1", "1024-41-k-5", true},                   // a comment on the section
		{"1024-41-c-1", "1024-41-c-2", false},
		{"1024-41-c-1", "1024-41-c-10", false},
		{"1024-41-c-2-i", "1024-41-c-2-ii", false},
		{"1024-41-b-2-i-A", "1024-41-b-2-i-B-interp-1", false},
		{"1024-41-c-2-i-interp-1", "1024-41-c-2-ii", false},
		{"1024-41-c-2-i-interp-1", "1024-41-c-2-iii-interp-1", false},
		{"1024-41-i-interp-2", "1024-41-k-1-i", false},
	} {
		if got, back := related(tc.a, tc.b), related(tc.b, tc.a); got != tc.want || back != tc.want {
			t.Errorf("related(%s, %s) = %t, and the other way %t; want %t", tc.a, tc.b, got, back, tc.want)
		}
	}
}

// entryLine is an entry of the committed eligible.yaml: its ID, and a
// comment quoting its own text, marked "borderline:" if it is kept for
// the count (the chief of staff's Round 10, F-L8).
var entryLine = regexp.MustCompile(`^  - (\S+) # (?:borderline: )?"([^"]+)"$`)

// TestTheCommittedLists (R10 F-T5, F-T7): readLists passes on the committed
// eval/seed/eligible.yaml, so no draw from it can fail or skip; and each
// entry's comment quotes at most 12 words of the anchor's own text,
// verbatim.
func TestTheCommittedLists(t *testing.T) {
	k := testCorpus(t)
	lists, err := readLists(k, repoRoot)
	if err != nil {
		t.Fatalf("readLists on the committed lists: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(eligiblePath)))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for i, l := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(l, "  -") {
			continue
		}
		n++
		m := entryLine.FindStringSubmatch(l)
		switch {
		case m == nil:
			t.Errorf("line %d: %q; want an ID and a comment quoting its own text", i+1, l)
		case len(strings.Fields(m[2])) > 12:
			t.Errorf("line %d: %s's quote is %d words; want at most 12", i+1, m[1], len(strings.Fields(m[2])))
		case !k.operative(m[1]) || !strings.Contains(k.text(m[1]), m[2]):
			t.Errorf("line %d: %q is not in %s's own text, verbatim", i+1, m[2], m[1])
		}
	}
	total := 0
	for _, l := range lists {
		total += len(l)
	}
	if n != total {
		t.Errorf("%d entry lines; readLists read %d IDs", n, total)
	}
}
