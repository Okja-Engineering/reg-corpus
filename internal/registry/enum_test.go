// Tests for the closed enums (design 3.1; F9; ADR 0020): each set in the
// spec block's order (Level in decision 2's), each named var one of its
// values, the zero value absent, and Level's order.
package registry_test

import (
	"encoding"
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

type word interface {
	comparable
	String() string
	encoding.TextMarshaler
}

// checkEnum: values() returns the words in order, each var in vars is the
// value at its index, the slice is fresh, and the zero value is absent.
func checkEnum[E word](t *testing.T, name string, values func() []E, vars []E, words []string) {
	t.Helper()
	got := values()
	var gotWords []string
	for _, v := range got {
		gotWords = append(gotWords, v.String())
		b, err := v.MarshalText()
		if err != nil || string(b) != v.String() {
			t.Errorf("%s %q: MarshalText = %q, %v", name, v, b, err)
		}
	}
	if !slices.Equal(gotWords, words) {
		t.Errorf("%sValues() = %q, want %q", name, gotWords, words)
	}
	if !slices.Equal(got, vars) {
		t.Errorf("%sValues() differs from the named vars", name)
	}
	if len(got) > 0 {
		var zero E
		got[0] = zero
		if values()[0] == zero {
			t.Errorf("%sValues() shares its slice", name)
		}
	}
	var zero E
	if zero.String() != "" {
		t.Errorf("zero %s String() = %q", name, zero.String())
	}
	if b, err := zero.MarshalText(); err == nil {
		t.Errorf("zero %s MarshalText = %q, want an error", name, b)
	}
	if slices.Contains(values(), zero) {
		t.Errorf("zero %s is a value", name)
	}
}

func TestEnums(t *testing.T) {
	checkEnum(t, "Kind", registry.KindValues,
		[]registry.Kind{registry.KindObligation, registry.KindAnchorRule},
		[]string{"obligation", "anchor_rule"})
	checkEnum(t, "Status", registry.StatusValues,
		[]registry.Status{registry.StatusActive, registry.StatusSuperseded, registry.StatusWithdrawn},
		[]string{"active", "superseded", "withdrawn"})
	checkEnum(t, "Modality", registry.ModalityValues,
		[]registry.Modality{registry.ModalityObligation, registry.ModalityProhibition, registry.ModalityPermission},
		[]string{"obligation", "prohibition", "permission"})
	checkEnum(t, "DayType", registry.DayTypeValues,
		[]registry.DayType{registry.DayCalendar, registry.DayExcludingWeekendsHolidays, registry.DayEntityBusinessDay, registry.DayQualitative},
		[]string{"calendar", "excluding_weekends_holidays", "entity_business_day", "qualitative"})
	checkEnum(t, "Event", registry.EventValues,
		[]registry.Event{
			registry.EventApplicationReceived, registry.EventApplicationComplete, registry.EventApplicationFaciallyComplete,
			registry.EventAcknowledgmentNoticeProvided, registry.EventDeterminationNoticeProvided, registry.EventOfferProvided,
			registry.EventAppealMade, registry.EventForeclosureSaleDate, registry.EventFirstNoticeOrFiling,
			registry.EventDelinquencyStart, registry.EventServicingTransferDate,
		},
		[]string{
			"application_received", "application_complete", "application_facially_complete",
			"acknowledgment_notice_provided", "determination_notice_provided", "offer_provided",
			"appeal_made", "foreclosure_sale_date", "first_notice_or_filing",
			"delinquency_start", "servicing_transfer_date",
		})
	checkEnum(t, "Direction", registry.DirectionValues,
		[]registry.Direction{registry.DirectionAfter, registry.DirectionBefore}, []string{"after", "before"})
	checkEnum(t, "Bound", registry.BoundValues,
		[]registry.Bound{registry.BoundCeiling, registry.BoundFloor}, []string{"ceiling", "floor"})
	checkEnum(t, "Combine", registry.CombineValues,
		[]registry.Combine{registry.CombineEarliestOf, registry.CombineByCondition}, []string{"earliest_of", "by_condition"})
	checkEnum(t, "Level", registry.LevelValues,
		[]registry.Level{registry.LevelFetched, registry.LevelTextVerified, registry.LevelSecondReviewed},
		[]string{"fetched", "text-verified", "second-reviewed"})
	checkEnum(t, "Method", registry.MethodValues,
		[]registry.Method{registry.MethodProposalReview, registry.MethodBlindRederive},
		[]string{"proposal_review", "blind_rederive"})
}

// TestLevelAtLeast: decision 2's order, fetched < text-verified <
// second-reviewed; the zero level (absent) is at least nothing and nothing
// is at least it.
func TestLevelAtLeast(t *testing.T) {
	lv := registry.LevelValues()
	if len(lv) != 3 {
		t.Fatalf("LevelValues() = %q", lv)
	}
	for i, l := range lv {
		for j, m := range lv {
			if got := l.AtLeast(m); got != (i >= j) {
				t.Errorf("%s.AtLeast(%s) = %v", l, m, got)
			}
		}
		if l.AtLeast(registry.Level{}) || (registry.Level{}).AtLeast(l) {
			t.Errorf("%s and the zero level compare", l)
		}
	}
	if (registry.Level{}).AtLeast(registry.Level{}) {
		t.Error("zero.AtLeast(zero)")
	}
}

// namedVars is a pointer to every named enum value the package exports.
func namedVars() []any {
	return []any{
		&registry.KindObligation, &registry.KindAnchorRule,
		&registry.StatusActive, &registry.StatusSuperseded, &registry.StatusWithdrawn,
		&registry.ModalityObligation, &registry.ModalityProhibition, &registry.ModalityPermission,
		&registry.DayCalendar, &registry.DayExcludingWeekendsHolidays, &registry.DayEntityBusinessDay, &registry.DayQualitative,
		&registry.EventApplicationReceived, &registry.EventApplicationComplete, &registry.EventApplicationFaciallyComplete,
		&registry.EventAcknowledgmentNoticeProvided, &registry.EventDeterminationNoticeProvided, &registry.EventOfferProvided,
		&registry.EventAppealMade, &registry.EventForeclosureSaleDate, &registry.EventFirstNoticeOrFiling,
		&registry.EventDelinquencyStart, &registry.EventServicingTransferDate,
		&registry.DirectionAfter, &registry.DirectionBefore,
		&registry.BoundCeiling, &registry.BoundFloor,
		&registry.CombineEarliestOf, &registry.CombineByCondition,
		&registry.LevelFetched, &registry.LevelTextVerified, &registry.LevelSecondReviewed,
		&registry.MethodProposalReview, &registry.MethodBlindRederive,
	}
}

// TestReassignedVarsChangeNoRule: the named values are vars (Go has no
// constant structs; hunt L1), but every rule reads the package's own
// values, so with every named var set to its zero from outside, each golden
// still parses to the same record, Validate accepts it, its JSON is the
// same, and each refused row is refused with the same problems (C4 L1).
func TestReassignedVarsChangeNoRule(t *testing.T) {
	gs := goldens()
	var before [][]byte
	for _, g := range gs {
		b, err := json.Marshal(g.want)
		if err != nil {
			t.Fatal(err)
		}
		before = append(before, b)
	}
	rows := failRows()
	var refused [][]registry.Problem
	for _, row := range rows {
		_, err := registry.ParseRecord([]byte(row.src))
		refused = append(refused, schemaProblems(t, err))
	}
	for _, p := range namedVars() {
		v := reflect.ValueOf(p).Elem()
		saved := reflect.ValueOf(v.Interface())
		v.SetZero()
		defer v.Set(saved)
	}
	if registry.LevelFetched != (registry.Level{}) {
		t.Fatal("the vars were not zeroed")
	}
	for i, g := range gs {
		got, err := registry.ParseRecord(fixture(t, "records/"+g.file))
		if err != nil || !reflect.DeepEqual(got, g.want) {
			t.Errorf("%s: ParseRecord = %v", g.file, err)
		}
		if err := registry.Validate(g.want); err != nil {
			t.Errorf("%s: Validate = %v", g.file, err)
		}
		if b, err := json.Marshal(g.want); err != nil || string(b) != string(before[i]) {
			t.Errorf("%s: JSON = %s, %v", g.file, b, err)
		}
	}
	for i, row := range rows {
		_, err := registry.ParseRecord([]byte(row.src))
		if got := schemaProblems(t, err); !reflect.DeepEqual(got, refused[i]) {
			t.Errorf("%s:%s\nwant:%s", row.name, showProblems(got), showProblems(refused[i]))
		}
	}
	if registry.LevelValues()[0].String() != "fetched" {
		t.Errorf("LevelValues()[0] = %q", registry.LevelValues()[0])
	}
}
