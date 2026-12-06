package check

import (
	"regexp"
	"slices"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// dayCite is the one anchor a calendar deadline's day_type_cite names
// (spec "L1 record"): 1024.31's definition of "day".
const dayCite = "1024-31-day"

var saturdays = regexp.MustCompile(`\bSaturdays\b`)

// values is C6 values (ADR 0021, decision 8) on each simple term of each
// record that parses, on the term's own quote, normalized, at the term's
// path: an amount, when there is one and a quote, is a number read in the
// quote (V01), unless the term is qualitative, which has none (V04); an
// excluding_weekends_holidays quote holds the word "Saturdays" (V02); a
// calendar term's day_type_cite is 1024-31-day (V03).
func values(recs []*record) []Violation {
	var out []Violation
	for _, rec := range recs {
		if rec.r == nil {
			continue
		}
		for p, t := range rec.r.Terms() {
			q, err := anchors.Normalize(t.Text)
			if err != nil {
				q = ""
			}
			add := func(i issue) { out = append(out, violation(i, rec.path, p, "")) }
			switch t.DayType {
			case registry.DayQualitative:
				if t.Amount != 0 {
					add(vQualAmount)
				}
				continue
			case registry.DayExcludingWeekendsHolidays:
				if q != "" && !saturdays.MatchString(q) {
					add(vSaturdays)
				}
			case registry.DayCalendar:
				if t.DayTypeCite != dayCite {
					add(vCalendar)
				}
			}
			if t.Amount != 0 && q != "" && !slices.Contains(numbers(q), t.Amount) {
				add(vAmount)
			}
		}
	}
	return out
}
