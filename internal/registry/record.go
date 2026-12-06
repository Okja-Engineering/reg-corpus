package registry

import (
	"iter"
	"slices"
	"strconv"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// Record is one L1 record (spec "Definitions": Record; "L1 record";
// "Anchor rules"; ADR 0020). Its kind is its Body's: there is no separate
// kind field, so the two can't disagree. Zero values mean absent; Validate
// says which may be.
type Record struct {
	ID            ID            // required
	Rev           int           // required, 1 or more
	PromptVersion PromptVersion // "" is absent, which is C6 registry-state's
	Status        Status        // required
	SupersededBy  []ID          // nil is absent; only on a superseded record, where empty is C6 references'
	Title         string        // a label; required, not blank
	Verification  Verification  // required (its level is)
	Body          Body          // *Obligation or *AnchorRule; required
}

// Body is a record's kind-specific fields. It is sealed: only *Obligation
// and *AnchorRule implement it.
type Body interface{ kind() Kind }

// Obligation is the body of a record of kind obligation (spec "L1 record";
// decision 1).
type Obligation struct {
	Modality          Modality `json:"modality"`                     // required
	DutyHolder        string   `json:"duty_holder"`                  // a label; required, not blank
	Action            Labeled  `json:"action"`                       // required, its summary too
	Trigger           *Cited   `json:"trigger,omitempty"`            // nil is absent
	Deadline          Deadline `json:"deadline,omitempty"`           // nil is none (the text sets no time)
	Contents          []Cited  `json:"contents,omitempty"`           // a notice's required contents
	Conditions        []Cited  `json:"conditions,omitempty"`         //
	Exceptions        []Cited  `json:"exceptions,omitempty"`         //
	ReleaseConditions []Cited  `json:"release_conditions,omitempty"` // only with modality prohibition: what ends it
}

// AnchorRule is the body of a record of kind anchor_rule: a rule that
// changes how other records apply (spec "Anchor rules").
type AnchorRule struct {
	Effect       Labeled       `json:"effect"`                 // required, its summary too
	Substitution *Substitution `json:"substitution,omitempty"` // nil is absent; pure event swaps only
	AppliesTo    []ID          `json:"applies_to"`             // required: one or more, each once, never the rule's own ID
	Conditions   []Cited       `json:"conditions,omitempty"`   //
}

func (*Obligation) kind() Kind { return kindObligation }
func (*AnchorRule) kind() Kind { return kindAnchorRule }

// Substitution swaps one anchor event for another in the records an anchor
// rule applies to. Both are required, and they differ.
type Substitution struct {
	From Event `json:"from"`
	To   Event `json:"to"`
}

// Cited is a cited field's cite and quote (spec "Definitions": Cited field;
// Multi-anchor cite). Either may be absent, which is C6 quotes' to report.
// The cite's anchors are each given once; the order written carries no
// meaning, since the spec joins them in document order (ADR 0020), so two
// cites are equal when they hold the same anchors.
type Cited struct {
	Cite []AnchorID `json:"cite,omitempty"` // nil is absent
	Text string     `json:"text,omitempty"` // "" is absent
}

// Labeled is a cited field with a summary label: action and effect.
type Labeled struct {
	Summary string `json:"summary"` // a label; required, not blank
	Cited
}

// Deadline is an obligation's deadline, a simple *Term or a *Compound. It is
// sealed: only those two implement it (a Part holds a Term as a named
// field, so it gains no method from it).
type Deadline interface{ isDeadline() }

// Term is a simple deadline (spec "L1 record"; ADR 0020). day_type and
// anchor_event are required; unless day_type is qualitative, so are
// amount, direction, bound and inclusive, each optional on a qualitative
// one. A qualitative term with an amount, and a calendar term without
// day_type_cite, are C6 values'.
type Term struct {
	Amount      int       `json:"amount,omitempty"`        // 0 is absent; else 1 or more
	DayType     DayType   `json:"day_type"`                //
	DayTypeCite AnchorID  `json:"day_type_cite,omitempty"` // "" is absent; only on a calendar term
	AnchorEvent Event     `json:"anchor_event"`            //
	Direction   Direction `json:"direction,omitzero"`      //
	Bound       Bound     `json:"bound,omitzero"`          //
	Inclusive   *bool     `json:"inclusive,omitempty"`     // nil is absent
	Cited                 // a deadline is a cited field
}

// Compound is a deadline that combines two or more simple ones (spec "L1
// record"; decision 1). It is itself a cited field, so it carries its own
// cite and text (ADR 0020). Parts don't nest.
type Compound struct {
	Combine Combine `json:"combine"`
	Parts   []Part  `json:"parts"`
	Cited
}

// Part is one part of a compound deadline: a simple term, and in a
// by_condition compound, when it applies. When is required in a
// by_condition part and refused in an earliest_of one.
type Part struct {
	Term Term
	When *Cited
}

func (*Term) isDeadline()     {}
func (*Compound) isDeadline() {}

// Verification is a record's verification block (spec "L1 record";
// decision 2; stage 03 "Outputs"; ADR 0020). Level is required. At fetched
// it is all there is: the other fields record a person's review. A
// registry record missing any of By, On, Method or SourceHashes, or
// Disagreed when Method is blind_rederive, is C6 registry-state's.
type Verification struct {
	Level        Level                    `json:"level"`
	By           string                   `json:"by,omitempty"`            // "" is absent
	On           meta.Date                `json:"on,omitempty"`            // "" is absent
	Method       Method                   `json:"method,omitzero"`         // zero is absent
	SourceHashes map[AnchorID]meta.SHA256 `json:"source_hashes,omitempty"` // nil is absent; every anchor the record cites (Anchors)
	// Disagreed is the person's verdict on a blind re-derivation: whether it
	// disagreed with the proposal (ADR 0020), written by verify (plan step
	// 19). Only with method blind_rederive; nil is absent.
	Disagreed *bool `json:"disagreed,omitempty"`
}

// Kind returns r's kind, its Body's; the zero Kind for a nil or typed-nil
// Body, or a nil r.
func (r *Record) Kind() Kind {
	if r == nil {
		return Kind{}
	}
	switch b := r.Body.(type) {
	case *Obligation:
		if b != nil {
			return b.kind()
		}
	case *AnchorRule:
		if b != nil {
			return b.kind()
		}
	}
	return Kind{}
}

// CitedFields yields every cited field of r (spec "Definitions": Cited
// field) with its path, in schema order: action, trigger, deadline, each
// deadline.parts[i] and its when, then each of contents, conditions,
// exceptions and release_conditions; for an anchor rule, effect, then each
// of conditions. An absent optional field is not yielded; a present one
// with no cite or text is. A part's *Cited is its term's. Each yielded
// pointer is r's own field.
func (r *Record) CitedFields() iter.Seq2[string, *Cited] {
	return func(yield func(string, *Cited) bool) {
		if r == nil {
			return
		}
		switch b := r.Body.(type) {
		case *Obligation:
			if b == nil {
				return
			}
			_ = yield("action", &b.Action.Cited) &&
				(b.Trigger == nil || yield("trigger", b.Trigger)) &&
				deadlineFields(b.Deadline, yield) &&
				list("contents", b.Contents, yield) &&
				list("conditions", b.Conditions, yield) &&
				list("exceptions", b.Exceptions, yield) &&
				list("release_conditions", b.ReleaseConditions, yield)
		case *AnchorRule:
			if b == nil {
				return
			}
			_ = yield("effect", &b.Effect.Cited) && list("conditions", b.Conditions, yield)
		}
	}
}

func deadlineFields(d Deadline, yield func(string, *Cited) bool) bool {
	switch d := d.(type) {
	case *Term:
		return d == nil || yield("deadline", &d.Cited)
	case *Compound:
		if d == nil {
			return true
		}
		if !yield("deadline", &d.Cited) {
			return false
		}
		for i := range d.Parts {
			p := &d.Parts[i]
			path := index("deadline.parts", i)
			if !yield(path, &p.Term.Cited) || (p.When != nil && !yield(path+".when", p.When)) {
				return false
			}
		}
	}
	return true
}

func list(key string, cs []Cited, yield func(string, *Cited) bool) bool {
	for i := range cs {
		if !yield(index(key, i), &cs[i]) {
			return false
		}
	}
	return true
}

// Anchors returns every anchor r cites, each once, sorted: every cited
// field's cite and each term's day_type_cite (F7). source_hashes covers
// exactly these (spec "L1 record"); that comparison is C6's. R3's coverage
// counts cited fields only (CitedFields).
func (r *Record) Anchors() []AnchorID {
	var out []AnchorID
	if r == nil {
		return nil
	}
	for _, c := range r.CitedFields() {
		out = append(out, c.Cite...)
	}
	if o, ok := r.Body.(*Obligation); ok && o != nil {
		for _, t := range terms(o.Deadline) {
			if t.DayTypeCite != "" {
				out = append(out, t.DayTypeCite)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// terms returns d's simple terms: d itself, or a compound's parts' terms.
func terms(d Deadline) []*Term {
	switch d := d.(type) {
	case *Term:
		if d != nil {
			return []*Term{d}
		}
	case *Compound:
		if d != nil {
			out := make([]*Term, len(d.Parts))
			for i := range d.Parts {
				out[i] = &d.Parts[i].Term
			}
			return out
		}
	}
	return nil
}

func index(path string, i int) string { return path + "[" + strconv.Itoa(i) + "]" }

// Terms is a stub until fix round 1's green commit.
func (r *Record) Terms() iter.Seq2[string, *Term] { return func(func(string, *Term) bool) {} }

// SameAs is a stub until fix round 1's green commit.
func (c Cited) SameAs(o Cited) bool { return false }
