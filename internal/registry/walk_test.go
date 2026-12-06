// Tests for a record's walks (CitedFields, Terms, Anchors) and the rules
// Validate applies through them (round 1, C1 and C4 L2): a path resolver
// written apart from CitedFields says where each cited field is, so a field
// the walk drops, or a pointer it yields to a copy, shows; every cited
// field refuses a repeated anchor; and the walks stop when asked, and run
// on nil and typed-nil values.
package registry_test

import (
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// shape is a record built in Go and every cited field's path in it, written
// out by hand in schema order.
type shape struct {
	name  string
	build func() *registry.Record
	paths []string
}

// maximal is a record of each shape with every cited field it can have, so
// that between them they hold every path CitedFields can yield.
func maximal() []shape {
	env := func(body registry.Body) *registry.Record {
		return &registry.Record{
			ID: "RX-41-TEST-01", Rev: 1, Status: registry.StatusActive, Title: "Test record",
			Verification: &registry.Verification{Level: registry.LevelFetched}, Body: body,
		}
	}
	term := func(amount int, text string) registry.Term {
		return registry.Term{
			Amount: amount, DayType: registry.DayEntityBusinessDay, AnchorEvent: registry.EventAppealMade,
			Direction: registry.DirectionAfter, Bound: registry.BoundCeiling, Inclusive: ptr(true),
			Cited: cited(text, a2i),
		}
	}
	return []shape{
		{"a prohibition with a by_condition deadline", func() *registry.Record {
			return env(&registry.Obligation{
				Modality: registry.ModalityProhibition, DutyHolder: "test party",
				Action:  labeled("test action", "alpha bravo", a1),
				Trigger: ptr(cited("charlie delta", a1)),
				Deadline: &registry.Compound{
					Combine: registry.CombineByCondition,
					Parts: []registry.Part{
						{Term: term(11, "echo foxtrot"), When: ptr(cited("golf hotel", ai1))},
						{Term: term(13, "india juliet"), When: ptr(cited("kilo lima", ai1))},
					},
					Cited: cited("mike november", a1),
				},
				Contents:          []registry.Cited{cited("oscar papa", a1), cited("quebec romeo", a2i)},
				Conditions:        []registry.Cited{cited("sierra tango", a1)},
				Exceptions:        []registry.Cited{cited("uniform victor", a1)},
				ReleaseConditions: []registry.Cited{cited("whiskey xray", a1)},
			})
		}, []string{
			"action", "trigger", "deadline",
			"deadline.parts[0]", "deadline.parts[0].when", "deadline.parts[1]", "deadline.parts[1].when",
			"contents[0]", "contents[1]", "conditions[0]", "exceptions[0]", "release_conditions[0]",
		}},
		{"an obligation with a simple deadline", func() *registry.Record {
			t := term(11, "echo foxtrot")
			return env(&registry.Obligation{
				Modality: registry.ModalityObligation, DutyHolder: "test party",
				Action: labeled("test action", "alpha bravo", a1), Deadline: &t,
			})
		}, []string{"action", "deadline"}},
		{"an anchor rule", func() *registry.Record {
			return env(&registry.AnchorRule{
				Effect:     labeled("test effect", "alpha bravo", a1),
				AppliesTo:  []registry.ID{"RX-41-TEST-02"},
				Conditions: []registry.Cited{cited("charlie delta", a1), cited("echo foxtrot", ai1)},
			})
		}, []string{"effect", "conditions[0]", "conditions[1]"}},
	}
}

var itemPath = regexp.MustCompile(`^([a-z_.]+)\[([0-9]+)\](\.when)?$`)

// resolve is the cited field at path in r, found by the path's own words
// and not through CitedFields; nil when r has none there.
func resolve(r *registry.Record, path string) *registry.Cited {
	var key string
	var i int
	var when bool
	if m := itemPath.FindStringSubmatch(path); m != nil {
		key, when = m[1], m[3] != ""
		i, _ = strconv.Atoi(m[2])
	}
	switch b := r.Body.(type) {
	case *registry.Obligation:
		switch {
		case path == "action":
			return &b.Action.Cited
		case path == "trigger":
			return b.Trigger
		case path == "deadline":
			switch d := b.Deadline.(type) {
			case *registry.Term:
				return &d.Cited
			case *registry.Compound:
				return &d.Cited
			}
		case key == "deadline.parts":
			p := &b.Deadline.(*registry.Compound).Parts[i]
			if when {
				return p.When
			}
			return &p.Term.Cited
		case key == "contents":
			return &b.Contents[i]
		case key == "conditions":
			return &b.Conditions[i]
		case key == "exceptions":
			return &b.Exceptions[i]
		case key == "release_conditions":
			return &b.ReleaseConditions[i]
		}
	case *registry.AnchorRule:
		switch {
		case path == "effect":
			return &b.Effect.Cited
		case key == "conditions":
			return &b.Conditions[i]
		}
	}
	return nil
}

// TestCitedFieldsAreTheRecordsOwn: CitedFields yields exactly the hand-made
// paths, in order, each the record's own field, as resolve finds it; and
// the goldens' yields are their own fields too.
func TestCitedFieldsAreTheRecordsOwn(t *testing.T) {
	check := func(name string, r *registry.Record, paths []string) {
		var got []string
		for p, c := range r.CitedFields() {
			got = append(got, p)
			if want := resolve(r, p); c != want || c == nil {
				t.Errorf("%s: %s yields %p, want the record's own %p", name, p, c, want)
			}
		}
		if !slices.Equal(got, paths) {
			t.Errorf("%s: CitedFields paths = %q, want %q", name, got, paths)
		}
	}
	for _, s := range maximal() {
		check(s.name, s.build(), s.paths)
	}
	for _, g := range goldens() {
		check(g.file, g.want, g.paths)
	}
}

// TestEveryCitedFieldRefusesARepeat: an anchor given twice in one cite is
// refused in every cited field there is, wherever it sits (C1); the fields
// are found by resolve, so one CitedFields drops is caught.
func TestEveryCitedFieldRefusesARepeat(t *testing.T) {
	n := 0
	for _, s := range maximal() {
		if err := registry.Validate(s.build()); err != nil {
			t.Fatalf("%s: Validate = %v", s.name, err)
		}
		for _, path := range s.paths {
			n++
			r := s.build()
			c := resolve(r, path)
			c.Cite = []registry.AnchorID{a1, ai1ii, a1}
			want := []registry.Problem{{Path: path + ".cite[2]", Msg: mTwiceCite}}
			if got := schemaProblems(t, registry.Validate(r)); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: %s:%s\nwant:%s", s.name, path, showProblems(got), showProblems(want))
			}
		}
	}
	if n < 17 {
		t.Errorf("only %d cited fields tried", n)
	}
}

// TestWalksStopAtEveryPosition: CitedFields and Terms honor a break after
// any yield; one that yielded again would panic.
func TestWalksStopAtEveryPosition(t *testing.T) {
	var rs []*registry.Record
	for _, s := range maximal() {
		rs = append(rs, s.build())
	}
	for _, g := range goldens() {
		rs = append(rs, g.want)
	}
	for _, r := range rs {
		total, terms := 0, 0
		for range r.CitedFields() {
			total++
		}
		for range r.Terms() {
			terms++
		}
		for k := 1; k <= total; k++ {
			n := 0
			for range r.CitedFields() {
				if n++; n == k {
					break
				}
			}
			if n != k {
				t.Errorf("%s: CitedFields ran %d times after a break at %d", r.ID, n, k)
			}
		}
		for k := 1; k <= terms; k++ {
			n := 0
			for range r.Terms() {
				if n++; n == k {
					break
				}
			}
			if n != k {
				t.Errorf("%s: Terms ran %d times after a break at %d", r.ID, n, k)
			}
		}
	}
}

// TestWalksOfNilValues: a nil record, a nil, typed-nil or foreign body, and
// a typed-nil deadline give no kind, nothing to walk but what is there, and
// no panic.
func TestWalksOfNilValues(t *testing.T) {
	act := func(d registry.Deadline) *registry.Record {
		return &registry.Record{Body: &registry.Obligation{Action: labeled("test action", "alpha", a1), Deadline: d}}
	}
	for _, tc := range []struct {
		name  string
		r     *registry.Record
		kind  registry.Kind
		paths []string
	}{
		{"a nil record", nil, registry.Kind{}, nil},
		{"no body", &registry.Record{}, registry.Kind{}, nil},
		{"a typed-nil obligation", &registry.Record{Body: (*registry.Obligation)(nil)}, registry.Kind{}, nil},
		{"a typed-nil anchor rule", &registry.Record{Body: (*registry.AnchorRule)(nil)}, registry.Kind{}, nil},
		{"a foreign body", &registry.Record{Body: foreignBody{&registry.Obligation{Action: labeled("x", "y", a1)}}}, registry.Kind{}, nil},
		{"no action or effect", &registry.Record{Body: &registry.Obligation{}}, registry.KindObligation, nil},
		{"no effect", &registry.Record{Body: &registry.AnchorRule{}}, registry.KindAnchorRule, nil},
		{"a typed-nil term", act((*registry.Term)(nil)), registry.KindObligation, []string{"action"}},
		{"a typed-nil compound", act((*registry.Compound)(nil)), registry.KindObligation, []string{"action"}},
		{"a foreign deadline", act(foreignDeadline{&registry.Term{Cited: cited("x", a2i)}}), registry.KindObligation, []string{"action"}},
	} {
		if got := tc.r.Kind(); got != tc.kind {
			t.Errorf("%s: Kind() = %q, want %q", tc.name, got, tc.kind)
		}
		var paths []string
		for p := range tc.r.CitedFields() {
			paths = append(paths, p)
		}
		if !slices.Equal(paths, tc.paths) {
			t.Errorf("%s: CitedFields paths = %q, want %q", tc.name, paths, tc.paths)
		}
		for p := range tc.r.Terms() {
			t.Errorf("%s: Terms yields %s", tc.name, p)
		}
		var want []registry.AnchorID
		if tc.paths != nil {
			want = []registry.AnchorID{a1}
		}
		if got := tc.r.Anchors(); !slices.Equal(got, want) {
			t.Errorf("%s: Anchors() = %q, want %q", tc.name, got, want)
		}
	}
}
