// Tests for the closed enums (design 3.1; F9; ADR 0020): each set in the
// spec block's order (Level in decision 2's), each named var one of its
// values, the zero value absent, and Level's order.
package registry_test

import (
	"encoding"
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

// TestReassignedVarsDontChangeParsing: the named values are vars (Go has no
// constant structs; hunt L1), but parsing reads the package's own table, so
// reassigning one from outside changes nothing ParseRecord accepts.
func TestReassignedVarsDontChangeParsing(t *testing.T) {
	saved := registry.LevelFetched
	registry.LevelFetched = registry.Level{}
	defer func() { registry.LevelFetched = saved }()
	r, err := registry.ParseRecord([]byte(oblBase))
	if err != nil {
		t.Fatal(err)
	}
	if r.Verification.Level != saved {
		t.Errorf("level = %q, want %q", r.Verification.Level, saved)
	}
	if registry.LevelValues()[0] != saved {
		t.Errorf("LevelValues()[0] = %q", registry.LevelValues()[0])
	}
}
