// Tests for records (spec "L1 record", "Anchor rules"; R2, R2a; ADR 0020):
// one golden per shape, parsed to exactly its Go value; the cited-field and
// anchor iterators; and the states the spec's C6 list names, which parse so
// that C6 can report each under its own rule (design sections 5 and 8).
package registry_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// golden is one shape: its file under testdata/records/, the record it
// parses to, the paths CitedFields yields in order, and Anchors.
type golden struct {
	file    string
	want    *registry.Record
	paths   []string
	anchors []registry.AnchorID
}

// staged is an active obligation at fetched, citing a1 in its action, with
// edit applied: the shape most goldens vary.
func staged(id registry.ID, title string, edit func(r *registry.Record, o *registry.Obligation)) *registry.Record {
	o := &registry.Obligation{
		Modality:   registry.ModalityObligation,
		DutyHolder: "test party",
		Action:     labeled("test action", "alpha bravo charlie delta", a1),
	}
	r := &registry.Record{
		ID: id, Rev: 1, PromptVersion: "extract-v1", Status: registry.StatusActive, Title: title,
		Verification: registry.Verification{Level: registry.LevelFetched},
		Body:         o,
	}
	if edit != nil {
		edit(r, o)
	}
	return r
}

func goldens() []golden {
	return []golden{
		{"notice.yaml", &registry.Record{
			ID: "RX-41-TEST-01", Rev: 1, PromptVersion: "extract-v1", Status: registry.StatusActive,
			Title: "Test notice",
			Verification: registry.Verification{
				Level: registry.LevelTextVerified, By: "Test Person", On: "2026-12-01",
				Method:       registry.MethodProposalReview,
				SourceHashes: map[registry.AnchorID]meta.SHA256{a1: hash('0'), a2i: hash('1'), ai1: hash('2')},
			},
			Body: &registry.Obligation{
				Modality:   registry.ModalityObligation,
				DutyHolder: "test party",
				Action:     labeled("test action", "alpha bravo charlie delta echo", a1),
				Trigger:    ptr(cited("foxtrot golf hotel india", a1)),
				Deadline: &registry.Term{
					Amount: 5, DayType: registry.DayExcludingWeekendsHolidays,
					AnchorEvent: registry.EventApplicationReceived, Direction: registry.DirectionAfter,
					Bound: registry.BoundCeiling, Inclusive: ptr(true), Cited: cited("juliet kilo lima mike", a1),
				},
				Contents: []registry.Cited{cited("november oscar papa quebec", a2i), cited("romeo sierra tango uniform", ai1)},
			},
		}, []string{"action", "trigger", "deadline", "contents[0]", "contents[1]"}, []registry.AnchorID{a1, a2i, ai1}},

		{"earliest-of.yaml", staged("RX-41-TEST-02", "Test earliest of", func(r *registry.Record, o *registry.Obligation) {
			r.Rev, r.PromptVersion = 2, "manual"
			o.Deadline = &registry.Compound{
				Combine: registry.CombineEarliestOf,
				Parts: []registry.Part{
					{Term: registry.Term{
						Amount: 30, DayType: registry.DayCalendar, DayTypeCite: day,
						AnchorEvent: registry.EventOfferProvided, Direction: registry.DirectionAfter,
						Bound: registry.BoundCeiling, Inclusive: ptr(true), Cited: cited("echo foxtrot golf hotel", a2i),
					}},
					{Term: registry.Term{
						Amount: 10, DayType: registry.DayEntityBusinessDay,
						AnchorEvent: registry.EventAppealMade, Direction: registry.DirectionAfter,
						Bound: registry.BoundCeiling, Inclusive: ptr(true), Cited: cited("india juliet kilo lima", ai1),
					}},
				},
				Cited: cited("mike november oscar papa", a2i),
			}
		}), []string{"action", "deadline", "deadline.parts[0]", "deadline.parts[1]"}, []registry.AnchorID{a1, a2i, ai1, day}},

		{"by-condition.yaml", staged("RX-41-TEST-03", "Test by condition", func(r *registry.Record, o *registry.Obligation) {
			r.PromptVersion = "extract-v2"
			o.Deadline = &registry.Compound{
				Combine: registry.CombineByCondition,
				Parts: []registry.Part{
					{Term: registry.Term{
						Amount: 37, DayType: registry.DayCalendar, DayTypeCite: day,
						AnchorEvent: registry.EventForeclosureSaleDate, Direction: registry.DirectionBefore,
						Bound: registry.BoundCeiling, Inclusive: ptr(false), Cited: cited("echo foxtrot golf hotel", a2i),
					}, When: ptr(cited("india juliet kilo lima", a2i))},
					{Term: registry.Term{
						Amount: 90, DayType: registry.DayCalendar, DayTypeCite: day,
						AnchorEvent: registry.EventForeclosureSaleDate, Direction: registry.DirectionBefore,
						Bound: registry.BoundCeiling, Inclusive: ptr(false), Cited: cited("mike november oscar papa", ai1),
					}, When: ptr(cited("quebec romeo sierra tango", ai1ii))},
				},
				Cited: cited("uniform victor whiskey xray", a2i),
			}
		}), []string{"action", "deadline", "deadline.parts[0]", "deadline.parts[0].when", "deadline.parts[1]", "deadline.parts[1].when"},
			[]registry.AnchorID{a1, a2i, ai1, ai1ii, day}},

		{"permission-floor.yaml", staged("RX-41-TEST-04", "Test permission", func(r *registry.Record, o *registry.Obligation) {
			o.Modality = registry.ModalityPermission
			o.Action = labeled("test action", "alpha bravo charlie delta", a2i)
			o.Deadline = &registry.Term{
				Amount: 14, DayType: registry.DayCalendar, DayTypeCite: day,
				AnchorEvent: registry.EventDeterminationNoticeProvided, Direction: registry.DirectionAfter,
				Bound: registry.BoundFloor, Inclusive: ptr(false), Cited: cited("echo foxtrot golf hotel", a2i),
			}
		}), []string{"action", "deadline"}, []registry.AnchorID{a2i, day}},

		{"prohibition.yaml", staged("RX-41-TEST-05", "Test prohibition", func(r *registry.Record, o *registry.Obligation) {
			r.Rev = 3
			o.Modality = registry.ModalityProhibition
			o.Conditions = []registry.Cited{cited("echo foxtrot\ngolf hotel", a2i)}
			o.Exceptions = []registry.Cited{cited("india juliet kilo lima", ai1)}
			o.ReleaseConditions = []registry.Cited{cited("mike november oscar papa", a1), cited("quebec romeo sierra tango", ai1ii)}
		}), []string{"action", "conditions[0]", "exceptions[0]", "release_conditions[0]", "release_conditions[1]"},
			[]registry.AnchorID{a1, a2i, ai1, ai1ii}},

		{"qualitative.yaml", staged("RX-41-TEST-06", "Test qualitative", func(r *registry.Record, o *registry.Obligation) {
			o.Deadline = &registry.Term{
				DayType: registry.DayQualitative, AnchorEvent: registry.EventApplicationComplete,
				Cited: cited("echo foxtrot golf hotel", a1),
			}
		}), []string{"action", "deadline"}, []registry.AnchorID{a1}},

		{"qualitative-direction.yaml", staged("RX-41-TEST-07", "Test qualitative with direction", func(r *registry.Record, o *registry.Obligation) {
			o.Deadline = &registry.Term{
				DayType: registry.DayQualitative, AnchorEvent: registry.EventFirstNoticeOrFiling,
				Direction: registry.DirectionBefore, Bound: registry.BoundCeiling,
				Cited: cited("echo foxtrot golf hotel", a2i),
			}
		}), []string{"action", "deadline"}, []registry.AnchorID{a1, a2i}},

		{"multi-cite.yaml", staged("RX-41-TEST-08", "Test multi cite", func(r *registry.Record, o *registry.Obligation) {
			o.Action = labeled("test action", "alpha bravo charlie delta", a2i, a1) // the order written
			o.Trigger = ptr(cited("echo foxtrot golf hotel", ai1))
		}), []string{"action", "trigger"}, []registry.AnchorID{a1, a2i, ai1}},

		{"calendar.yaml", staged("RX-41-TEST-09", "Test calendar", func(r *registry.Record, o *registry.Obligation) {
			r.Verification = registry.Verification{
				Level: registry.LevelTextVerified, By: "Test Person", On: "2026-12-02",
				Method:       registry.MethodProposalReview,
				SourceHashes: map[registry.AnchorID]meta.SHA256{a1: hash('0'), day: hash('3')},
			}
			o.Deadline = &registry.Term{
				Amount: 120, DayType: registry.DayCalendar, DayTypeCite: day,
				AnchorEvent: registry.EventDelinquencyStart, Direction: registry.DirectionAfter,
				Bound: registry.BoundFloor, Inclusive: ptr(true), Cited: cited("echo foxtrot golf hotel", a1),
			}
		}), []string{"action", "deadline"}, []registry.AnchorID{a1, day}},

		{"anchor-rule-substitution.yaml", &registry.Record{
			ID: "RX-41-TESTRULE-01", Rev: 1, PromptVersion: "manual", Status: registry.StatusActive,
			Title:        "Test rule with substitution",
			Verification: registry.Verification{Level: registry.LevelFetched},
			Body: &registry.AnchorRule{
				Effect: labeled("test effect", "alpha bravo charlie delta", a1),
				Substitution: &registry.Substitution{
					From: registry.EventApplicationComplete, To: registry.EventApplicationFaciallyComplete,
				},
				AppliesTo: []registry.ID{"RX-41-TEST-01", "RX-41-TEST-02"},
			},
		}, []string{"effect"}, []registry.AnchorID{a1}},

		{"anchor-rule-conditions.yaml", &registry.Record{
			ID: "RX-41-TESTRULE-02", Rev: 1, PromptVersion: "manual", Status: registry.StatusActive,
			Title:        "Test rule with conditions",
			Verification: registry.Verification{Level: registry.LevelFetched},
			Body: &registry.AnchorRule{
				Effect:     labeled("test effect", "alpha bravo charlie delta", a2i),
				AppliesTo:  []registry.ID{"RX-41-TEST-03"},
				Conditions: []registry.Cited{cited("echo foxtrot golf hotel", ai1), cited("india juliet kilo lima", a1, a2i)},
			},
		}, []string{"effect", "conditions[0]", "conditions[1]"}, []registry.AnchorID{a1, a2i, ai1}},

		{"staged.yaml", staged("RX-41-TEST-10", "Test staged", nil), []string{"action"}, []registry.AnchorID{a1}},

		{"blind-disagreed.yaml", staged("RX-41-TEST-11", "Test blind disagreed", func(r *registry.Record, o *registry.Obligation) {
			r.Verification = registry.Verification{
				Level: registry.LevelTextVerified, By: "Test Person", On: "2026-12-03",
				Method:       registry.MethodBlindRederive,
				SourceHashes: map[registry.AnchorID]meta.SHA256{a1: hash('0')},
				Disagreed:    ptr(true),
			}
		}), []string{"action"}, []registry.AnchorID{a1}},

		{"blind-agreed.yaml", staged("RX-41-TEST-12", "Test blind agreed", func(r *registry.Record, o *registry.Obligation) {
			r.Verification = registry.Verification{
				Level: registry.LevelTextVerified, By: "Test Person", On: "2026-12-03",
				Method:       registry.MethodBlindRederive,
				SourceHashes: map[registry.AnchorID]meta.SHA256{a1: hash('0')},
				Disagreed:    ptr(false),
			}
		}), []string{"action"}, []registry.AnchorID{a1}},

		{"superseded.yaml", staged("RX-41-TEST-13", "Test superseded", func(r *registry.Record, o *registry.Obligation) {
			r.Rev, r.Status = 2, registry.StatusSuperseded
			r.SupersededBy = []registry.ID{"RX-41-TEST-14", "RX-41-TEST-15"}
		}), []string{"action"}, []registry.AnchorID{a1}},

		{"active-empty-superseded-by.yaml", staged("RX-41-TEST-14", "Test active", nil), []string{"action"}, []registry.AnchorID{a1}},

		{"withdrawn.yaml", staged("RX-41-TEST-15", "Test withdrawn", func(r *registry.Record, o *registry.Obligation) {
			r.Rev, r.Status = 4, registry.StatusWithdrawn
		}), []string{"action"}, []registry.AnchorID{a1}},

		{"second-reviewed.yaml", staged("RX-41-TEST-16", "Test second reviewed", func(r *registry.Record, o *registry.Obligation) {
			o.Action = labeled("test action", "alpha bravo charlie delta", term)
			r.Verification = registry.Verification{
				Level: registry.LevelSecondReviewed, By: "Test Person", On: "2026-12-04",
				Method:       registry.MethodProposalReview,
				SourceHashes: map[registry.AnchorID]meta.SHA256{term: hash('4')},
			}
		}), []string{"action"}, []registry.AnchorID{term}},

		{"flow.yaml", staged("RX-41-TEST-17", "Test flow", func(r *registry.Record, o *registry.Obligation) {
			o.Conditions = []registry.Cited{cited("echo foxtrot golf hotel", a2i)}
			o.Deadline = &registry.Term{
				Amount: 3, DayType: registry.DayEntityBusinessDay,
				AnchorEvent: registry.EventServicingTransferDate, Direction: registry.DirectionBefore,
				Bound: registry.BoundCeiling, Inclusive: ptr(true), Cited: cited("india juliet kilo lima", a1),
			}
		}), []string{"action", "deadline", "conditions[0]"}, []registry.AnchorID{a1, a2i}},
	}
}

// TestGoldensParse: each golden parses to exactly its Go value, and Validate
// accepts that value as built in Go.
func TestGoldensParse(t *testing.T) {
	for _, g := range goldens() {
		t.Run(g.file, func(t *testing.T) {
			got, err := registry.ParseRecord(fixture(t, "records/"+g.file))
			if err != nil {
				t.Fatalf("ParseRecord: %v", err)
			}
			if !reflect.DeepEqual(got, g.want) {
				t.Errorf("ParseRecord =\n%#v\nwant\n%#v", got, g.want)
			}
			if err := registry.Validate(g.want); err != nil {
				t.Errorf("Validate(want) = %v", err)
			}
		})
	}
}

// TestEveryGoldenFileIsListed: no file under testdata/records/ escapes the
// table, so the goldens, JSON and fuzz tests see the same set.
func TestEveryGoldenFileIsListed(t *testing.T) {
	files, err := filepath.Glob("testdata/records/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	for _, g := range goldens() {
		listed = append(listed, "testdata/records/"+g.file)
	}
	slices.Sort(listed)
	if !slices.Equal(files, listed) {
		t.Errorf("files %v, table %v", files, listed)
	}
}

// TestKind: a record's kind is its body's; a nil or typed-nil body has none.
func TestKind(t *testing.T) {
	for _, tc := range []struct {
		name string
		body registry.Body
		want registry.Kind
	}{
		{"obligation", &registry.Obligation{}, registry.KindObligation},
		{"anchor rule", &registry.AnchorRule{}, registry.KindAnchorRule},
		{"nil", nil, registry.Kind{}},
		{"typed-nil obligation", (*registry.Obligation)(nil), registry.Kind{}},
		{"typed-nil anchor rule", (*registry.AnchorRule)(nil), registry.Kind{}},
	} {
		r := &registry.Record{Body: tc.body}
		if got := r.Kind(); got != tc.want {
			t.Errorf("%s: Kind() = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestCitedFieldsAndAnchors: for each golden, CitedFields yields exactly the
// cited fields, in schema order, each pointing into the record; Anchors is
// every anchor cited, sorted and distinct, a calendar term's day_type_cite
// included (F7).
func TestCitedFieldsAndAnchors(t *testing.T) {
	for _, g := range goldens() {
		t.Run(g.file, func(t *testing.T) {
			r := g.want
			var paths []string
			for p, c := range r.CitedFields() {
				if c == nil {
					t.Fatalf("%s: nil *Cited", p)
				}
				paths = append(paths, p)
			}
			if !slices.Equal(paths, g.paths) {
				t.Errorf("CitedFields paths = %q, want %q", paths, g.paths)
			}
			if got := r.Anchors(); !slices.Equal(got, g.anchors) {
				t.Errorf("Anchors() = %q, want %q", got, g.anchors)
			}
		})
	}
}

// TestCitedFieldsPointIntoTheRecord: the yielded *Cited is the record's own
// field, a compound part's its term's (design 3.4).
func TestCitedFieldsPointIntoTheRecord(t *testing.T) {
	var by golden
	for _, g := range goldens() {
		if g.file == "by-condition.yaml" {
			by = g
		}
	}
	o := by.want.Body.(*registry.Obligation)
	c := o.Deadline.(*registry.Compound)
	wantPtrs := map[string]*registry.Cited{
		"action":                 &o.Action.Cited,
		"deadline":               &c.Cited,
		"deadline.parts[0]":      &c.Parts[0].Term.Cited,
		"deadline.parts[0].when": c.Parts[0].When,
		"deadline.parts[1]":      &c.Parts[1].Term.Cited,
		"deadline.parts[1].when": c.Parts[1].When,
	}
	n := 0
	for p, got := range by.want.CitedFields() {
		n++
		if got != wantPtrs[p] {
			t.Errorf("%s: yields %p, want %p", p, got, wantPtrs[p])
		}
	}
	if n != len(wantPtrs) {
		t.Errorf("yields %d fields, want %d", n, len(wantPtrs))
	}
}

// TestCitedFieldsStops: the iterator honors a break.
func TestCitedFieldsStops(t *testing.T) {
	r := goldens()[0].want
	n := 0
	for range r.CitedFields() {
		n++
		if n == 2 {
			break
		}
	}
	if n != 2 {
		t.Errorf("ran %d times", n)
	}
}

// TestCitedFieldsOfNoBody: a record with no body, or a typed-nil one, has no
// cited fields and no anchors, and neither call panics.
func TestCitedFieldsOfNoBody(t *testing.T) {
	for _, b := range []registry.Body{nil, (*registry.Obligation)(nil), (*registry.AnchorRule)(nil)} {
		r := &registry.Record{Body: b}
		for p := range r.CitedFields() {
			t.Errorf("%T: yields %s", b, p)
		}
		if a := r.Anchors(); len(a) != 0 {
			t.Errorf("%T: Anchors() = %q", b, a)
		}
	}
}

// oblBase is a minimal valid obligation at fetched; the failure and
// boundary rows edit it.
const oblBase = `id: RX-41-TEST-01
rev: 1
kind: obligation
status: active
title: Test record
modality: obligation
duty_holder: test party
action: {summary: test action, cite: 9999-99-a-1, text: alpha bravo charlie delta}
verification: {level: fetched}
`

// ruleBase is a minimal valid anchor rule at fetched.
const ruleBase = `id: RX-41-TEST-09
rev: 1
kind: anchor_rule
status: active
title: Test rule
effect: {summary: test effect, cite: 9999-99-a-1, text: alpha bravo charlie delta}
applies_to: [RX-41-TEST-01]
verification: {level: fetched}
`

// calTerm is a complete calendar term, for a deadline row to edit.
const calTerm = "{amount: 5, day_type: calendar, day_type_cite: 9999-99-day, anchor_event: application_received, " +
	"direction: after, bound: ceiling, inclusive: true, cite: 9999-99-a-1, text: echo foxtrot golf hotel}"

// verified is a complete text-verified verification by proposal review.
const verified = "verification: {level: text-verified, by: Test Person, on: 2026-12-01, method: proposal_review, " +
	"source_hashes: {9999-99-a-1: 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef}}"

// TestTheC6StatesParse: each state the spec's C6 list names (design section
// 5) parses, and the value holds it, so step 13 reports it under its own
// rule.
func TestTheC6StatesParse(t *testing.T) {
	oblig := func(r *registry.Record) *registry.Obligation { return r.Body.(*registry.Obligation) }
	term := func(r *registry.Record) *registry.Term { return oblig(r).Deadline.(*registry.Term) }
	for _, tc := range []struct {
		name string
		src  string
		ok   func(r *registry.Record) bool
	}{
		{"quotes: a cited field with no cite", oblBase + "trigger: {text: echo foxtrot golf hotel}\n",
			func(r *registry.Record) bool { return oblig(r).Trigger.Cite == nil && oblig(r).Trigger.Text != "" }},
		{"quotes: a cited field with no text", oblBase + "trigger: {cite: 9999-99-a-1}\n",
			func(r *registry.Record) bool { return oblig(r).Trigger.Text == "" && len(oblig(r).Trigger.Cite) == 1 }},
		{"quotes: cite: []", oblBase + "trigger: {cite: [], text: echo foxtrot golf hotel}\n",
			func(r *registry.Record) bool { return oblig(r).Trigger.Cite == nil }},
		{`quotes: cite: ""`, oblBase + "trigger: {cite: \"\", text: echo foxtrot golf hotel}\n",
			func(r *registry.Record) bool { return oblig(r).Trigger.Cite == nil }},
		{`quotes: text: ""`, oblBase + "trigger: {cite: 9999-99-a-1, text: \"\"}\n",
			func(r *registry.Record) bool { return oblig(r).Trigger.Text == "" }},
		{"quotes: trigger: {}", oblBase + "trigger: {}\n",
			func(r *registry.Record) bool { return reflect.DeepEqual(oblig(r).Trigger, &registry.Cited{}) }},
		{"quotes: an action with only its summary",
			with(oblBase, ", cite: 9999-99-a-1, text: alpha bravo charlie delta}", "}"),
			func(r *registry.Record) bool {
				return reflect.DeepEqual(oblig(r).Action, registry.Labeled{Summary: "test action"})
			}},
		{"quotes: a by_condition part's when: {}",
			oblBase + "deadline: {combine: by_condition, cite: 9999-99-a-1, text: mike november oscar papa, parts: [" +
				with(calTerm, "}", ", when: {}}") + ", " + with(calTerm, "}", ", when: {cite: 9999-99-a-2-i}}") + "]}\n",
			func(r *registry.Record) bool {
				return reflect.DeepEqual(oblig(r).Deadline.(*registry.Compound).Parts[0].When, &registry.Cited{})
			}},
		{"values: qualitative with an amount",
			oblBase + "deadline: {amount: 5, day_type: qualitative, anchor_event: application_received, cite: 9999-99-a-1, text: echo foxtrot golf hotel}\n",
			func(r *registry.Record) bool {
				return term(r).Amount == 5 && term(r).DayType == registry.DayQualitative
			}},
		{"values: calendar without day_type_cite",
			oblBase + "deadline: " + with(calTerm, "day_type_cite: 9999-99-day, ", "") + "\n",
			func(r *registry.Record) bool {
				return term(r).DayType == registry.DayCalendar && term(r).DayTypeCite == ""
			}},
		{"references: superseded with superseded_by: []",
			with(oblBase, "status: active", "status: superseded\nsuperseded_by: []"),
			func(r *registry.Record) bool { return r.Status == registry.StatusSuperseded && r.SupersededBy == nil }},
		{"references: superseded with no superseded_by", with(oblBase, "status: active", "status: superseded"),
			func(r *registry.Record) bool { return r.Status == registry.StatusSuperseded && r.SupersededBy == nil }},
		{"registry state: no prompt_version", oblBase,
			func(r *registry.Record) bool { return r.PromptVersion == "" }},
		{"registry state: text-verified without by", oblBase[:len(oblBase)-len("verification: {level: fetched}\n")] +
			with(verified, "by: Test Person, ", "") + "\n",
			func(r *registry.Record) bool { return r.Verification.By == "" && r.Verification.On != "" }},
		{"registry state: text-verified without on", oblBase[:len(oblBase)-len("verification: {level: fetched}\n")] +
			with(verified, "on: 2026-12-01, ", "") + "\n",
			func(r *registry.Record) bool { return r.Verification.On == "" && r.Verification.By != "" }},
		{"registry state: text-verified without method", oblBase[:len(oblBase)-len("verification: {level: fetched}\n")] +
			with(verified, "method: proposal_review, ", "") + "\n",
			func(r *registry.Record) bool { return r.Verification.Method == registry.Method{} }},
		{"registry state: text-verified without source_hashes", oblBase[:len(oblBase)-len("verification: {level: fetched}\n")] +
			with(verified, ", source_hashes: {9999-99-a-1: 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef}", "") + "\n",
			func(r *registry.Record) bool { return r.Verification.SourceHashes == nil }},
		{"registry state: blind_rederive without disagreed", oblBase[:len(oblBase)-len("verification: {level: fetched}\n")] +
			with(verified, "proposal_review", "blind_rederive") + "\n",
			func(r *registry.Record) bool {
				return r.Verification.Method == registry.MethodBlindRederive && r.Verification.Disagreed == nil
			}},
		{"registry state: a registry-level record below text-verified is representable", oblBase,
			func(r *registry.Record) bool { return r.Verification.Level == registry.LevelFetched }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := registry.ParseRecord([]byte(tc.src))
			if err != nil {
				t.Fatalf("ParseRecord: %v\n%s", err, tc.src)
			}
			if !tc.ok(r) {
				t.Errorf("value doesn't hold the state: %#v", r)
			}
		})
	}
}
