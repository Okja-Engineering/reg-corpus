// Tests for what plan steps 13 and 16 read through the package rather than
// re-derive (B4): a record's simple terms, with their paths, and whether two
// cited fields quote the same text from the same anchors; and that Validate
// stays linear in a record's size (B3).
package registry_test

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// TestTerms: Terms yields each simple term of a record's deadline with its
// path, the record's own *Term, a compound's parts in order; nothing for a
// record without one; and it honors a break.
func TestTerms(t *testing.T) {
	want := map[string][]string{
		"notice.yaml":                   {"deadline"},
		"earliest-of.yaml":              {"deadline.parts[0]", "deadline.parts[1]"},
		"by-condition.yaml":             {"deadline.parts[0]", "deadline.parts[1]"},
		"qualitative.yaml":              {"deadline"},
		"prohibition.yaml":              nil,
		"anchor-rule-substitution.yaml": nil,
	}
	for _, g := range goldens() {
		paths, ok := want[g.file]
		if !ok {
			continue
		}
		var got []string
		for p, term := range g.want.Terms() {
			got = append(got, p)
			o := g.want.Body.(*registry.Obligation)
			var own *registry.Term
			switch d := o.Deadline.(type) {
			case *registry.Term:
				own = d
			case *registry.Compound:
				own = &d.Parts[len(got)-1].Term
			}
			if term != own {
				t.Errorf("%s: %s yields %p, want the record's own %p", g.file, p, term, own)
			}
		}
		if !slices.Equal(got, paths) {
			t.Errorf("%s: Terms paths = %q, want %q", g.file, got, paths)
		}
	}
	var by *registry.Record
	for _, g := range goldens() {
		if g.file == "by-condition.yaml" {
			by = g.want
		}
	}
	n := 0
	for range by.Terms() {
		n++
		break
	}
	if n != 1 {
		t.Errorf("Terms ran %d times after a break", n)
	}
	for _, r := range []*registry.Record{
		nil, {}, {Body: (*registry.Obligation)(nil)},
		{Body: &registry.Obligation{Deadline: (*registry.Term)(nil)}},
		{Body: &registry.Obligation{Deadline: (*registry.Compound)(nil)}},
	} {
		for p := range r.Terms() {
			t.Errorf("%+v: yields %s", r, p)
		}
	}
}

// TestCiteKey: two cites have the same key exactly when they hold the same
// set of anchors, whatever the order written, for any strings at all, so
// step 13 can group cited fields by it (round 2, item 6); SameAs is the
// key's equality and the text's; and neither reorders a cite.
func TestCiteKey(t *testing.T) {
	alphabet := []registry.AnchorID{"", ",", `"`, `","`, "a", "a,b", "b", a1}
	var cites [][]registry.AnchorID
	var grow func(c []registry.AnchorID)
	grow = func(c []registry.AnchorID) {
		cites = append(cites, c)
		if len(c) == 3 {
			return
		}
		for _, a := range alphabet {
			grow(append(slices.Clip(c), a))
		}
	}
	grow(nil)
	set := func(c []registry.AnchorID) string {
		s := slices.Clone(c)
		slices.Sort(s)
		return fmt.Sprintf("%q", slices.Compact(s))
	}
	keys := make([]string, len(cites))
	for i, c := range cites {
		keys[i] = registry.Cited{Cite: c}.CiteKey()
	}
	for i, a := range cites {
		for j, b := range cites {
			if (keys[i] == keys[j]) != (set(a) == set(b)) {
				t.Fatalf("CiteKey(%q) = %q, CiteKey(%q) = %q", a, keys[i], b, keys[j])
			}
			x, y := registry.Cited{Cite: a, Text: "alpha"}, registry.Cited{Cite: b, Text: "alpha"}
			if x.SameAs(y) != (keys[i] == keys[j]) {
				t.Fatalf("SameAs(%q, %q) = %v", a, b, x.SameAs(y))
			}
			if y.Text = "bravo"; x.SameAs(y) {
				t.Fatalf("SameAs(%q, %q) with other texts", a, b)
			}
		}
	}
	c := cited("alpha", a2i, a1)
	_ = c.CiteKey()
	if !slices.Equal(c.Cite, []registry.AnchorID{a2i, a1}) {
		t.Errorf("CiteKey reordered its cite: %q", c.Cite)
	}
}

// TestSameAs: two cited fields are the same when they quote the same text
// from the same set of anchors, in any order written (ADR 0020: a cite's
// order carries no meaning); step 16's duplicate-proposal check reads this.
func TestSameAs(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b registry.Cited
		want bool
	}{
		{"identical", cited("alpha bravo", a1, a2i), cited("alpha bravo", a1, a2i), true},
		{"order written", cited("alpha bravo", a1, a2i), cited("alpha bravo", a2i, a1), true},
		{"both empty", registry.Cited{}, registry.Cited{}, true},
		{"nil and empty cite", registry.Cited{Text: "x"}, registry.Cited{Cite: []registry.AnchorID{}, Text: "x"}, true},
		{"other text", cited("alpha bravo", a1), cited("alpha charlie", a1), false},
		{"other anchor", cited("alpha bravo", a1), cited("alpha bravo", a2i), false},
		{"a subset", cited("alpha bravo", a1, a2i), cited("alpha bravo", a1), false},
		{"same length, a repeat", cited("alpha bravo", a1, a1), cited("alpha bravo", a1, a2i), false},
		{"a repeat is the same set", cited("alpha bravo", a1, a1), cited("alpha bravo", a1), true},
	} {
		if got := tc.a.SameAs(tc.b); got != tc.want {
			t.Errorf("%s: a.SameAs(b) = %v, want %v", tc.name, got, tc.want)
		}
		if got := tc.b.SameAs(tc.a); got != tc.want {
			t.Errorf("%s: b.SameAs(a) = %v, want %v", tc.name, got, tc.want)
		}
	}
	a := cited("alpha bravo", a2i, a1)
	_ = a.SameAs(cited("alpha bravo", a1, a2i))
	if !slices.Equal(a.Cite, []registry.AnchorID{a2i, a1}) {
		t.Errorf("SameAs reordered its receiver's cite: %q", a.Cite)
	}
}

// TestValidateIsLinear: Validate's repeat checks don't grow with the square
// of a list's length (B3; round 2, item 4). Its time on 4n IDs and anchors
// is under eight times its time on n: linear work grows four times, pairwise
// work sixteen. Each time is the best of five runs, so a pause in one run
// doesn't decide it, and the test holds on any machine and under -race,
// since it compares two times, never one with a clock limit.
func TestValidateIsLinear(t *testing.T) {
	record := func(n int) *registry.Record {
		ids := make([]registry.ID, n)
		cite := make([]registry.AnchorID, n)
		for i := range n {
			ids[i] = registry.ID(fmt.Sprintf("RX-41-TEST-%06d", i))
			cite[i] = registry.AnchorID(fmt.Sprintf("9999-99-a-%d", i))
		}
		r := valid()
		r.Body = &registry.AnchorRule{Effect: labeled("test effect", "alpha bravo", cite...), AppliesTo: ids}
		return r
	}
	best := func(r *registry.Record) time.Duration {
		var min time.Duration
		for i := range 5 {
			runtime.GC()
			start := time.Now()
			if err := registry.Validate(r); err != nil {
				t.Fatalf("Validate = %v", err)
			}
			if d := time.Since(start); i == 0 || d < min {
				min = d
			}
		}
		return min
	}
	const n = 5_000
	small, large := best(record(n)), best(record(4*n))
	if ratio := float64(large) / float64(small); ratio >= 8 {
		t.Errorf("Validate took %v on %d IDs and anchors and %v on %d: %.1f times as long", small, n, large, 4*n, ratio)
	}
}
