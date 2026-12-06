package registry

import (
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// Record is one L1 record (spec "Definitions": Record; "L1 record";
// "Anchor rules"; ADR 0020). Its kind is its Body's: there is no separate
// kind field, so the two can't disagree. Zero values mean absent; Validate
// says which may be. A required object (Verification here, Action and
// Effect in the bodies) is a pointer, so a missing one (nil) differs from
// one written {} with every key missing, as in YAML.
type Record struct {
	ID            ID            // required
	Rev           int           // required, 1 or more
	PromptVersion PromptVersion // "" is absent, which is C6 registry-state's
	Status        Status        // required
	SupersededBy  []ID          // nil is absent; only on a superseded record, where empty is C6 references'
	Title         string        // a label; required, not blank
	Verification  *Verification // required, and its level
	Body          Body          // *Obligation or *AnchorRule; required
}

// Body is a record's kind-specific fields: *Obligation or *AnchorRule. Its
// method is unexported, so no other package can declare a Body of its own,
// though a type that embeds one of the two inherits it; Validate refuses
// any Body but a non-nil *Obligation or *AnchorRule.
type Body interface{ kind() Kind }

// Obligation is the body of a record of kind obligation (spec "L1 record";
// decision 1).
type Obligation struct {
	Modality          Modality `json:"modality"`                     // required
	DutyHolder        string   `json:"duty_holder"`                  // a label; required, not blank
	Action            *Labeled `json:"action"`                       // required, its summary too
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
	Effect       *Labeled      `json:"effect"`                 // required, its summary too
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
// cites are equal when they hold the same set of anchors (CiteKey).
type Cited struct {
	Cite []AnchorID `json:"cite,omitempty"` // nil is absent
	Text string     `json:"text,omitempty"` // "" is absent
}

// CiteKey is c's cite as a set: its anchors sorted, each once, each quoted
// as Go quotes a string, joined by commas. Two cites have the same key
// exactly when they hold the same anchors, whatever the order written and
// whatever the strings, so step 13 can group cited fields by it (round 2).
// An absent cite's key is "". c's cite is not reordered.
func (c Cited) CiteKey() string {
	a := slices.Clone(c.Cite)
	slices.Sort(a)
	var b strings.Builder
	for i, x := range slices.Compact(a) {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Quote(string(x)))
	}
	return b.String()
}

// SameAs reports whether c and o quote the same text from the same set of
// anchors (CiteKey): plan step 16's duplicate proposal is two records with
// the same action cite and text (R2a).
func (c Cited) SameAs(o Cited) bool { return c.Text == o.Text && c.CiteKey() == o.CiteKey() }

// Labeled is a cited field with a summary label: action and effect.
type Labeled struct {
	Summary string `json:"summary"` // a label; required, not blank
	Cited
}

// Deadline is an obligation's deadline: a simple *Term or a *Compound. Its
// method is unexported, so no other package can declare a Deadline of its
// own, though a type that embeds *Term or *Compound inherits it; Validate
// refuses any Deadline but a non-nil *Term or *Compound. A Part holds its
// Term as a named field, so it gains no method from it.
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
// registry record missing any of By, On, Method or SourceHashes is C6
// registry-state's. A blind re-derivation's verdict is not here: it is
// its verify.log line's (ADR 0020), so a later review can't erase it.
type Verification struct {
	Level        Level                    `json:"level"`
	By           string                   `json:"by,omitempty"`            // "" is absent
	On           meta.Date                `json:"on,omitempty"`            // "" is absent
	Method       Method                   `json:"method,omitzero"`         // zero is absent
	SourceHashes map[AnchorID]meta.SHA256 `json:"source_hashes,omitempty"` // nil is absent; every anchor the record cites (Anchors)
}

// Kind returns r's kind, its Body's; the zero Kind for a nil r, or a Body
// that is nil, typed nil or of another type.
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
// of conditions. An absent field is not yielded; a present one with no
// cite or text is. A part's *Cited is its term's. Each yielded pointer is
// r's own field. Validate checks every cite and quote through it, so this
// is the one list of cited fields.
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
			_ = (b.Action == nil || yield("action", &b.Action.Cited)) &&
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
			_ = (b.Effect == nil || yield("effect", &b.Effect.Cited)) && list("conditions", b.Conditions, yield)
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

// Terms yields each simple term of r's deadline with its path, "deadline"
// or "deadline.parts[i]", in order; each is r's own. C6's values rules
// (plan step 13) read each term through it, as Validate's term rules do.
func (r *Record) Terms() iter.Seq2[string, *Term] {
	return func(yield func(string, *Term) bool) {
		if r == nil {
			return
		}
		o, ok := r.Body.(*Obligation)
		if !ok || o == nil {
			return
		}
		switch d := o.Deadline.(type) {
		case *Term:
			if d != nil {
				yield("deadline", d)
			}
		case *Compound:
			if d == nil {
				return
			}
			for i := range d.Parts {
				if !yield(index("deadline.parts", i), &d.Parts[i].Term) {
					return
				}
			}
		}
	}
}

// Anchors returns every anchor r cites, each once, sorted: every cited
// field's cite and each term's day_type_cite (F7). source_hashes covers
// exactly these (spec "L1 record"); that comparison is C6's. R3's coverage
// counts cited fields only (CitedFields).
func (r *Record) Anchors() []AnchorID {
	var out []AnchorID
	for _, c := range r.CitedFields() {
		out = append(out, c.Cite...)
	}
	for _, t := range r.Terms() {
		if t.DayTypeCite != "" {
			out = append(out, t.DayTypeCite)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func index(path string, i int) string { return path + "[" + strconv.Itoa(i) + "]" }
