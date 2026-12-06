// Validate's checks of each enum against its set (round 2, item 3). Outside
// the package Go lets no value but the zero one and the set's own be built
// (TestEnumsAreClosed), so only a test inside it can put in a value outside
// a set: each enum field Validate reads, required or optional, holding one,
// is refused with its set's message at its path.
package registry

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func golden(t *testing.T, file string) *Record {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "records", file))
	if err != nil {
		t.Fatal(err)
	}
	r, err := ParseRecord(b)
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return r
}

func TestValidateRefusesAWordOutsideItsSet(t *testing.T) {
	oblig := func(r *Record) *Obligation { return r.Body.(*Obligation) }
	term := func(r *Record) *Term { return oblig(r).Deadline.(*Term) }
	for _, tc := range []struct {
		file, path, msg string // path: each path with the problem, split by spaces
		edit            func(r *Record)
	}{
		{"notice.yaml", "status", statuses.msg(), func(r *Record) { r.Status = Status{"bogus"} }},
		{"notice.yaml", "modality", modalities.msg(), func(r *Record) { oblig(r).Modality = Modality{"bogus"} }},
		{"notice.yaml", "verification.level", levels.msg(), func(r *Record) { r.Verification.Level = Level{"bogus"} }},
		{"notice.yaml", "verification.method", methods.msg(), func(r *Record) { r.Verification.Method = Method{"bogus"} }},
		{"notice.yaml", "deadline.day_type", dayTypes.msg(), func(r *Record) { term(r).DayType = DayType{"bogus"} }},
		{"notice.yaml", "deadline.anchor_event", events.msg(), func(r *Record) { term(r).AnchorEvent = Event{"bogus"} }},
		{"notice.yaml", "deadline.direction", directions.msg(), func(r *Record) { term(r).Direction = Direction{"bogus"} }},
		{"notice.yaml", "deadline.bound", bounds.msg(), func(r *Record) { term(r).Bound = Bound{"bogus"} }},
		{"by-condition.yaml", "deadline.combine", combines.msg(), func(r *Record) {
			oblig(r).Deadline.(*Compound).Combine = Combine{"bogus"}
		}},
		{"anchor-rule-substitution.yaml", "substitution.from", events.msg(), func(r *Record) {
			r.Body.(*AnchorRule).Substitution.From = Event{"bogus"}
		}},
		{"anchor-rule-substitution.yaml", "substitution.to", events.msg(), func(r *Record) {
			r.Body.(*AnchorRule).Substitution.To = Event{"bogus"}
		}},
		// A word of another enum's set is outside this one's.
		{"notice.yaml", "modality", modalities.msg(), func(r *Record) { oblig(r).Modality = Modality{"active"} }},
		// A rule that turns on the enum is not judged, as with none: only
		// the enum's problem is reported.
		{"notice.yaml", "status", statuses.msg(), func(r *Record) {
			r.Status, r.SupersededBy = Status{"bogus"}, []ID{"RX-41-TEST-02"}
		}},
		{"notice.yaml", "modality", modalities.msg(), func(r *Record) {
			oblig(r).Modality, oblig(r).ReleaseConditions = Modality{"bogus"}, []Cited{{Text: "alpha"}}
		}},
		{"notice.yaml", "deadline.day_type", dayTypes.msg(), func(r *Record) {
			term(r).DayType, term(r).DayTypeCite, term(r).Amount = DayType{"bogus"}, "9999-99-day", 0
		}},
		{"anchor-rule-substitution.yaml", "substitution.from substitution.to", events.msg(), func(r *Record) {
			s := r.Body.(*AnchorRule).Substitution
			s.From, s.To = Event{"bogus"}, Event{"bogus"}
		}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			r := golden(t, tc.file)
			tc.edit(r)
			var want []Problem
			for _, path := range strings.Fields(tc.path) {
				want = append(want, Problem{Path: path, Msg: tc.msg})
			}
			err := Validate(r)
			se, ok := err.(*SchemaError)
			if !ok || !reflect.DeepEqual(se.Problems, want) {
				t.Errorf("Validate = %v, want %v", err, want)
			}
		})
	}
}
