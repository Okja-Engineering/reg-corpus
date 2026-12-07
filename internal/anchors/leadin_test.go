// The conditional lead-in (spec "Definitions"; ADR 0021, F5): an operative
// anchor with a child that is an anchor, whose whole own text, normalized,
// holds if, unless, except, provided that or notwithstanding as whole
// words, in any case. C6 lead-ins (plan step 13) reads it.
package anchors_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

func TestConditionalLeadIn(t *testing.T) {
	const child = "(1) Text of the child."
	for _, tc := range []struct {
		name  string
		paras []string
		path  string
		want  bool
	}{
		{"if", []string{"(a) If a thing happens, a party shall:", child}, "a", true},
		{"unless", []string{"(a) A party shall, unless a thing happens:", child}, "a", true},
		{"except", []string{"(a) Except as provided in this section:", child}, "a", true},
		{"provided that", []string{"(a) A party may act, provided that:", child}, "a", true},
		{"notwithstanding", []string{"(a) Notwithstanding another rule:", child}, "a", true},
		{"upper case", []string{"(a) IF A THING HAPPENS:", child}, "a", true},
		{"mixed case", []string{"(a) A party, UnLeSs told:", child}, "a", true},
		{"provided that across a no-break space", []string{"(a) A party may act, provided that:", child}, "a", true},
		{"provided that across two spaces", []string{"(a) A party may act, provided  that:", child}, "a", true},
		{"in the heading", []string{"(a) <I>If a thing happens.</I> A party shall:", child}, "a", true},
		{"modification is no if", []string{"(a) A modification of the terms:", child}, "a", false},
		{"exceptions is no except", []string{"(a) The exceptions are:", child}, "a", false},
		{"iffy is no if", []string{"(a) An iffy case:", child}, "a", false},
		{"provided alone", []string{"(a) A notice provided to the party:", child}, "a", false},
		{"provided, that is two words apart", []string{"(a) A party may act, provided, that is:", child}, "a", false},
		{"a leaf", []string{"(a) If a thing happens, a party shall act."}, "a", false},
		{"the child of a conditional lead-in", []string{"(a) If a thing happens:", "(1) If another does, act."}, "a-1", false},
		{"a heading-only lead-in", []string{"(a) <I>If applicable.</I>", child}, "a", false},
		{"no condition", []string{"(a) A party shall:", child}, "a", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := byPath(t, parseXML(t, section("", tc.paras...)))[tc.path]
			if n == nil {
				t.Fatalf("no node %s", tc.path)
			}
			got, err := anchors.ConditionalLeadIn(n)
			if err != nil || got != tc.want {
				t.Errorf("ConditionalLeadIn(%q) = %v, %v; want %v", n.Text, got, err, tc.want)
			}
		})
	}
	t.Run("a comment heading is no anchor, so none", func(t *testing.T) {
		for _, n := range walk(buildSupp(t).Tree.Children) {
			if n.Kind != parse.Heading {
				continue
			}
			if got, err := anchors.ConditionalLeadIn(n); got || err != nil {
				t.Errorf("heading %s: %v, %v", strings.Join(n.Path, "-"), got, err)
			}
		}
	})
}

// The stored sources' conditional lead-ins, in document order: each opens
// with or holds one of the words and has anchor children ((c)(3)(i) opens
// "Except as provided", its grandchildren (D)(1) and (D)(2) under it; the
// comment on (c)(4)(i) has sub-items).
var (
	conditional41 = []string{
		"1024-41-b-2-i", "1024-41-c-1", "1024-41-c-2-v-A", "1024-41-c-3-i", "1024-41-c-3-ii",
		"1024-41-c-4-ii-B", "1024-41-f-1", "1024-41-f-2", "1024-41-g", "1024-41-k-4",
	}
	conditionalSupp = []string{"1024-41-c-4-i-interp-1"}
)

// conditional is the IDs of t's conditional lead-ins, in document order.
func conditional(t *testing.T, tree *parse.Tree) []string {
	t.Helper()
	var out []string
	for _, n := range walk(tree.Children) {
		ok, err := anchors.ConditionalLeadIn(n)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			out = append(out, anchors.ID(tree.AnchorSection(), n.Path))
		}
	}
	return out
}

// TestConditionalLeadInsOfTheStoredSources pins them over the committed
// sources (L11): 1024.41's, and Supplement I's comments with sub-items. A
// changed source or rule shows here first.
func TestConditionalLeadInsOfTheStoredSources(t *testing.T) {
	for _, tc := range []struct {
		name string
		tree *parse.Tree
		want []string
	}{
		{"1024.41", build41(t).Tree, conditional41},
		{"supplement-i/41", buildSupp(t).Tree, conditionalSupp},
	} {
		if got := conditional(t, tc.tree); !slices.Equal(got, tc.want) {
			t.Errorf("%s: conditional lead-ins\n%q\nwant\n%q", tc.name, got, tc.want)
		}
	}
}
