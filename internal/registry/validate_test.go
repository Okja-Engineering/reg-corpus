// Tests for Validate on records built in Go (design 3.3, hunt M2): nil and
// typed-nil bodies and deadlines, zero required enums, forms a Go string type
// can hold, and that only *Term and *Compound are deadlines.
package registry_test

import (
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// Only *Term and *Compound are deadlines (checked at compile time).
var (
	_ registry.Deadline = (*registry.Term)(nil)
	_ registry.Deadline = (*registry.Compound)(nil)
	_ registry.Body     = (*registry.Obligation)(nil)
	_ registry.Body     = (*registry.AnchorRule)(nil)
)

// TestNothingElseIsADeadlineOrABody: no other type of the package satisfies
// the unions, a Part included, which holds a Term (hunt M2).
func TestNothingElseIsADeadlineOrABody(t *testing.T) {
	dl := reflect.TypeFor[registry.Deadline]()
	body := reflect.TypeFor[registry.Body]()
	for _, ty := range []reflect.Type{
		reflect.TypeFor[registry.Part](), reflect.TypeFor[*registry.Part](),
		reflect.TypeFor[registry.Term](), reflect.TypeFor[registry.Compound](),
		reflect.TypeFor[registry.Labeled](), reflect.TypeFor[*registry.Labeled](),
		reflect.TypeFor[registry.Cited](), reflect.TypeFor[*registry.Cited](),
		reflect.TypeFor[registry.Record](), reflect.TypeFor[*registry.Record](),
		reflect.TypeFor[*registry.Substitution](), reflect.TypeFor[*registry.Verification](),
	} {
		if ty.Implements(dl) {
			t.Errorf("%v implements Deadline", ty)
		}
		if ty.Implements(body) {
			t.Errorf("%v implements Body", ty)
		}
	}
	for _, ty := range []reflect.Type{reflect.TypeFor[*registry.Term](), reflect.TypeFor[*registry.Compound]()} {
		if ty.Implements(body) {
			t.Errorf("%v implements Body", ty)
		}
	}
	for _, ty := range []reflect.Type{reflect.TypeFor[*registry.Obligation](), reflect.TypeFor[*registry.AnchorRule]()} {
		if ty.Implements(dl) {
			t.Errorf("%v implements Deadline", ty)
		}
	}
}

// foreignDeadline and foreignBody are another package's types that satisfy
// the unions by embedding a member: Go can't stop that, so Validate refuses
// them (B1).
type (
	foreignDeadline struct{ *registry.Term }
	foreignBody     struct{ *registry.Obligation }
)

// valid is a valid obligation, built in Go, with a by_condition deadline.
func valid() *registry.Record {
	return &registry.Record{
		ID: "RX-41-TEST-01", Rev: 1, Status: registry.StatusActive, Title: "Test record",
		Verification: &registry.Verification{Level: registry.LevelFetched},
		Body: &registry.Obligation{
			Modality: registry.ModalityObligation, DutyHolder: "test party",
			Action: labeled("test action", "alpha bravo charlie delta", a1),
			Deadline: &registry.Compound{
				Combine: registry.CombineByCondition,
				Parts: []registry.Part{
					{Term: registry.Term{
						Amount: 11, DayType: registry.DayEntityBusinessDay, AnchorEvent: registry.EventAppealMade,
						Direction: registry.DirectionAfter, Bound: registry.BoundCeiling, Inclusive: ptr(true),
					}, When: &registry.Cited{}},
					{Term: registry.Term{DayType: registry.DayQualitative, AnchorEvent: registry.EventAppealMade},
						When: &registry.Cited{}},
				},
			},
		},
	}
}

func TestValidateGoBuiltRecords(t *testing.T) {
	oblig := func(r *registry.Record) *registry.Obligation { return r.Body.(*registry.Obligation) }
	parts := func(r *registry.Record) []registry.Part { return oblig(r).Deadline.(*registry.Compound).Parts }
	p := func(path, msg string) registry.Problem { return registry.Problem{Path: path, Msg: msg} }
	for _, tc := range []struct {
		name string
		edit func(r *registry.Record)
		want []registry.Problem
	}{
		{"valid", func(r *registry.Record) {}, nil},
		{"nil Body", func(r *registry.Record) { r.Body = nil }, []registry.Problem{p("kind", mRequired)}},
		{"typed-nil obligation", func(r *registry.Record) { r.Body = (*registry.Obligation)(nil) }, []registry.Problem{p("kind", mRequired)}},
		{"typed-nil anchor rule", func(r *registry.Record) { r.Body = (*registry.AnchorRule)(nil) }, []registry.Problem{p("kind", mRequired)}},
		{"nil Deadline is none", func(r *registry.Record) { oblig(r).Deadline = nil }, nil},
		{"typed-nil term", func(r *registry.Record) { oblig(r).Deadline = (*registry.Term)(nil) },
			[]registry.Problem{p("deadline", "a nil deadline (leave Deadline nil for none)")}},
		{"typed-nil compound", func(r *registry.Record) { oblig(r).Deadline = (*registry.Compound)(nil) },
			[]registry.Problem{p("deadline", "a nil deadline (leave Deadline nil for none)")}},
		{"a part with a zero term", func(r *registry.Record) { parts(r)[0].Term = registry.Term{} },
			[]registry.Problem{p("deadline.parts[0].anchor_event", mRequired), p("deadline.parts[0].day_type", mRequired)}},
		{"a by_condition part with nil when", func(r *registry.Record) { parts(r)[1].When = nil },
			[]registry.Problem{p("deadline.parts[1].when", mRequired)}},
		{"zero status", func(r *registry.Record) { r.Status = registry.Status{} }, []registry.Problem{p("status", mRequired)}},
		{"zero modality", func(r *registry.Record) { oblig(r).Modality = registry.Modality{} }, []registry.Problem{p("modality", mRequired)}},
		{"zero level", func(r *registry.Record) { r.Verification.Level = registry.Level{} }, []registry.Problem{p("verification.level", mRequired)}},
		{"zero combine", func(r *registry.Record) { oblig(r).Deadline.(*registry.Compound).Combine = registry.Combine{} },
			[]registry.Problem{p("deadline.combine", mRequired)}},
		{"zero substitution events", func(r *registry.Record) {
			r.Body = &registry.AnchorRule{Effect: labeled("test effect", ""), AppliesTo: []registry.ID{"RX-41-TEST-02"},
				Substitution: &registry.Substitution{}}
		}, []registry.Problem{p("substitution.from", mRequired), p("substitution.to", mRequired)}},
		{"rev 0", func(r *registry.Record) { r.Rev = 0 }, []registry.Problem{p("rev", mRequired)}},
		{"rev -1", func(r *registry.Record) { r.Rev = -1 }, []registry.Problem{p("rev", mInt)}},
		{"amount -1", func(r *registry.Record) { parts(r)[0].Term.Amount = -1 }, []registry.Problem{p("deadline.parts[0].amount", mInt)}},
		{"a bad ID", func(r *registry.Record) { r.ID = "junk" }, []registry.Problem{p("id", mID)}},
		{"a bad prompt version", func(r *registry.Record) { r.PromptVersion = "junk" }, []registry.Problem{p("prompt_version", mPrompt)}},
		{"a bad anchor ID in a cite", func(r *registry.Record) { oblig(r).Action.Cite = []registry.AnchorID{"junk"} },
			[]registry.Problem{p("action.cite[0]", mAnchorID)}},
		{"a bad day_type_cite", func(r *registry.Record) {
			parts(r)[0].Term.DayType, parts(r)[0].Term.DayTypeCite = registry.DayCalendar, "junk"
		}, []registry.Problem{p("deadline.parts[0].day_type_cite", mAnchorID)}},
		{"a bad superseded_by ID", func(r *registry.Record) {
			r.Status, r.SupersededBy = registry.StatusSuperseded, []registry.ID{"junk"}
		}, []registry.Problem{p("superseded_by[0]", mID)}},
		{"a bad date and hash", func(r *registry.Record) {
			r.Verification = &registry.Verification{Level: registry.LevelTextVerified, On: "2026-13-01",
				SourceHashes: map[registry.AnchorID]meta.SHA256{a1: "junk", "junk": hash('0')}}
			// A map has no file order: its problems are at the map's path, in
			// key order (a1's bad hash, then the bad key).
		}, []registry.Problem{p("verification.on", mDate), p("verification.source_hashes", mSHA), p("verification.source_hashes", mAnchorID)}},
		{"nil Verification", func(r *registry.Record) { r.Verification = nil }, []registry.Problem{p("verification", mRequired)}},
		{"nil Action", func(r *registry.Record) { oblig(r).Action = nil }, []registry.Problem{p("action", mRequired)}},
		{"an empty Action", func(r *registry.Record) { oblig(r).Action = &registry.Labeled{} }, []registry.Problem{p("action.summary", mRequired)}},
		{"nil Effect", func(r *registry.Record) {
			r.Body = &registry.AnchorRule{AppliesTo: []registry.ID{"RX-41-TEST-02"}}
		}, []registry.Problem{p("effect", mRequired)}},
		{"a deadline of another type", func(r *registry.Record) {
			oblig(r).Deadline = foreignDeadline{&registry.Term{DayType: registry.DayCalendar}}
		}, []registry.Problem{p("deadline", mNotDL)}},
		{"a body of another type", func(r *registry.Record) { r.Body = foreignBody{oblig(r)} }, []registry.Problem{p("kind", mRequired)}},
		{"verification.by blank", func(r *registry.Record) {
			r.Verification = &registry.Verification{Level: registry.LevelTextVerified, By: " \u200b"}
		}, []registry.Problem{p("verification.by", mBlank)}},
		{"verification.by not UTF-8", func(r *registry.Record) {
			r.Verification = &registry.Verification{Level: registry.LevelTextVerified, By: "Test \xffPerson"}
		}, []registry.Problem{p("verification.by", mUTF8)}},
		{"verification.by at fetched", func(r *registry.Record) { r.Verification.By = " " },
			[]registry.Problem{p("verification.by", mFetched)}},
		{"a title of a soft hyphen", func(r *registry.Record) { r.Title = "\u00ad" }, []registry.Problem{p("title", mBlank)}},
		{"a title not UTF-8", func(r *registry.Record) { r.Title = "Test \xffrecord" }, []registry.Problem{p("title", mUTF8)}},
		{"a duty_holder of controls", func(r *registry.Record) { oblig(r).DutyHolder = "\x00\x1b" }, []registry.Problem{p("duty_holder", mBlank)}},
		{"a quote not UTF-8", func(r *registry.Record) { oblig(r).Action.Text = "alpha \xff bravo" }, []registry.Problem{p("action.text", mUTF8)}},
		{"a when quote not UTF-8", func(r *registry.Record) { parts(r)[1].When.Text = "\xc3" }, []registry.Problem{p("deadline.parts[1].when.text", mUTF8)}},
		{"a label of a mark, a symbol, a number or punctuation is visible", func(r *registry.Record) {
			r.Title, oblig(r).DutyHolder, oblig(r).Action.Summary = "\u0301", "€ 5", "."
		}, nil},
		// Default-ignorable runes show nothing, though Unicode files some
		// as marks or letters, and U+2800, a symbol, shows no ink: all blank
		// (round 2, item 5). Beside a visible rune, one is allowed.
		{"a title of a combining grapheme joiner", func(r *registry.Record) { r.Title = "\u034f" }, []registry.Problem{p("title", mBlank)}},
		{"a duty_holder of a variation selector", func(r *registry.Record) { oblig(r).DutyHolder = "\ufe0f" },
			[]registry.Problem{p("duty_holder", mBlank)}},
		{"a summary of a Hangul filler", func(r *registry.Record) { oblig(r).Action.Summary = "\u3164" },
			[]registry.Problem{p("action.summary", mBlank)}},
		{"a title of a braille pattern blank", func(r *registry.Record) { r.Title = "\u2800 \u2800" }, []registry.Problem{p("title", mBlank)}},
		{"a symbol and its variation selector are visible", func(r *registry.Record) { r.Title = "\u2764\ufe0f" }, nil},
		{"superseded_by with no status: only the status is reported", func(r *registry.Record) {
			r.Status, r.SupersededBy = registry.Status{}, []registry.ID{"RX-41-TEST-02"}
		}, []registry.Problem{p("status", mRequired)}},
		{"release_conditions with no modality: only the modality is reported", func(r *registry.Record) {
			oblig(r).Modality, oblig(r).ReleaseConditions = registry.Modality{}, []registry.Cited{cited("alpha", a1)}
		}, []registry.Problem{p("modality", mRequired)}},
		{"an empty superseded_by is absent", func(r *registry.Record) { r.SupersededBy = []registry.ID{} }, nil},
		{"an empty source_hashes is absent at fetched", func(r *registry.Record) {
			r.Verification.SourceHashes = map[registry.AnchorID]meta.SHA256{}
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := valid()
			tc.edit(r)
			err := registry.Validate(r)
			if tc.want == nil {
				if err != nil {
					t.Fatalf("Validate = %v", err)
				}
				return
			}
			if got := schemaProblems(t, err); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("problems:%s\nwant:%s", showProblems(got), showProblems(tc.want))
			}
		})
	}
}

// TestProblemsKeepTheirOrderAmongEquals: problems are sorted by line,
// column and path, and those equal on all three keep the order they were
// found in (round 2, item 9). A Go-built record's problems have no
// position, and a map's are all at its path, found in key order, each
// key's bad hash before its bad anchor ID. With fourteen of them, and
// problems at a lesser path found after them, the sort has real work to
// do: an unstable sort of more than twelve reorders the equals.
func TestProblemsKeepTheirOrderAmongEquals(t *testing.T) {
	p := func(path, msg string) registry.Problem { return registry.Problem{Path: path, Msg: msg} }
	r := valid()
	r.Body.(*registry.Obligation).Action.Cite = []registry.AnchorID{"junk-a", "junk-b", "junk-c"}
	want := []registry.Problem{p("action.cite[0]", mAnchorID), p("action.cite[1]", mAnchorID), p("action.cite[2]", mAnchorID)}
	// Each key, in key order, has a bad hash (s), a bad anchor ID (a) or
	// both (b), in a pattern with no period an unstable sort could keep by
	// chance. Every key sorts by its number, 10 to 21.
	hashes := map[registry.AnchorID]meta.SHA256{}
	for i, kind := range "sasbbsaasbss" {
		key, sum := registry.AnchorID("9999-99-a-"+strconv.Itoa(10+i)), hash('0')
		if kind != 's' {
			key = registry.AnchorID("9999.99-" + strconv.Itoa(10+i))
		}
		if kind != 'a' {
			sum = "junk"
		}
		hashes[key] = sum
	}
	keys := slices.Sorted(maps.Keys(hashes))
	for _, k := range keys {
		if hashes[k] == "junk" {
			want = append(want, p("verification.source_hashes", mSHA))
		}
		if strings.HasPrefix(string(k), "9999.") {
			want = append(want, p("verification.source_hashes", mAnchorID))
		}
	}
	if n := len(want) - 3; n < 13 {
		t.Fatalf("only %d equal problems", n)
	}
	r.Verification = &registry.Verification{Level: registry.LevelTextVerified, SourceHashes: hashes}
	if got := schemaProblems(t, registry.Validate(r)); !reflect.DeepEqual(got, want) {
		t.Errorf("problems:%s\nwant:%s", showProblems(got), showProblems(want))
	}
}

// TestValidateNilRecord: a nil *Record is an error, not a problem list.
func TestValidateNilRecord(t *testing.T) {
	err := registry.Validate(nil)
	if err == nil || err.Error() != "registry: nil record" {
		t.Errorf("Validate(nil) = %v", err)
	}
	if _, ok := err.(*registry.SchemaError); ok {
		t.Errorf("Validate(nil) is a *SchemaError")
	}
}

// TestEnumsAreClosed: Go itself keeps each enum to its set outside the
// package (F9; round 2, item 3). Each is a struct of one unexported field,
// so another package can write only the zero literal, which means absent,
// and reflect can't set the field; and no enum type converts to another,
// nor from a struct of the same shape another package declares, so no
// conversion makes a value outside its set. What is left to build is the
// zero value and copies of the package's own values.
func TestEnumsAreClosed(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeFor[registry.Kind](), reflect.TypeFor[registry.Status](), reflect.TypeFor[registry.Modality](),
		reflect.TypeFor[registry.DayType](), reflect.TypeFor[registry.Event](), reflect.TypeFor[registry.Direction](),
		reflect.TypeFor[registry.Bound](), reflect.TypeFor[registry.Combine](), reflect.TypeFor[registry.Level](),
		reflect.TypeFor[registry.Method](),
	}
	for i, a := range types {
		if a.Kind() != reflect.Struct || a.NumField() != 1 || a.Field(0).IsExported() {
			t.Errorf("%v is not a struct of one unexported field", a)
			continue
		}
		if reflect.New(a).Elem().Field(0).CanSet() {
			t.Errorf("reflect can set %v's field", a)
		}
		f := a.Field(0)
		look := reflect.StructOf([]reflect.StructField{{Name: f.Name, PkgPath: "example.com/other", Type: f.Type}})
		if look.ConvertibleTo(a) {
			t.Errorf("another package's %v converts to %v", look, a)
		}
		for j, b := range types {
			if i != j && a.ConvertibleTo(b) {
				t.Errorf("%v converts to %v", a, b)
			}
		}
	}
}
