package registry

import (
	"errors"
	"slices"
	"strings"
)

// Each enum is a struct over its YAML word with one unexported field, so
// outside this package the only value that can be built is the zero value,
// which means "absent" and is never a valid word (F9). The named values are
// package vars, since Go has no constant structs: another package could
// reassign one, a deliberate act; this package never reads them for its own
// checks, which use each enum's table below, so a reassigned var changes
// nothing that parses or validates (hunt L1).

// enum is the shape every enum shares: one word, "" for the zero value.
type enum interface{ ~struct{ w string } }

// table is one enum's closed set: its YAML words in the spec's order
// (Level's in decision 2's), declared once; parsing, validating, the
// values functions and the "not one of" message all read it.
type table[E enum] struct {
	name  string // the Go type, for the zero value's MarshalText error
	words []string
}

func (t table[E]) parse(s string) (E, bool) {
	if !slices.Contains(t.words, s) {
		return E{}, false
	}
	return E{s}, true
}

// has reports whether e is a value of the set (not the zero value).
func (t table[E]) has(e E) bool { return slices.Contains(t.words, word(e)) }

func (t table[E]) values() []E {
	out := make([]E, len(t.words))
	for i, w := range t.words {
		out[i] = E{w}
	}
	return out
}

// msg is the problem for a word outside the set. It names the set, never
// the word written (design 3.7).
func (t table[E]) msg() string { return "not one of " + strings.Join(t.words, ", ") }

func word[E enum](e E) string { return struct{ w string }(e).w }

func marshalWord[E enum](t table[E], e E) ([]byte, error) {
	if word(e) == "" {
		return nil, errors.New("registry: an absent " + t.name + " has no word")
	}
	return []byte(word(e)), nil
}

// Kind is a record's kind (spec "Definitions": Record; "L1 record" kind).
type Kind struct{ w string }

// Status is a record's status (spec "L1 record"; "Superseded vs withdrawn").
type Status struct{ w string }

// Modality is an obligation's modality (spec "L1 record"; decision 1).
type Modality struct{ w string }

// DayType is how a deadline counts days (spec "L1 record"; "Qualitative
// deadlines").
type DayType struct{ w string }

// Event is a deadline's anchor_event, and a substitution's from and to: the
// fixed list (spec "Anchor events": adding one takes a spec change; R2).
type Event struct{ w string }

// Direction is whether a deadline falls after or before its event (spec
// "L1 record").
type Direction struct{ w string }

// Bound is whether a deadline is a ceiling or a floor (spec "L1 record";
// decision 1).
type Bound struct{ w string }

// Combine is how a compound deadline combines its parts (spec "L1 record";
// decision 1).
type Combine struct{ w string }

// Level is a record's verification level, ordered as decision 2 lists them:
// fetched, text-verified, second-reviewed (ADR 0020).
type Level struct{ w string }

// Method is how a record was verified (spec "L1 record"; stage 03).
type Method struct{ w string }

var (
	kinds      = table[Kind]{"Kind", []string{"obligation", "anchor_rule"}}
	statuses   = table[Status]{"Status", []string{"active", "superseded", "withdrawn"}}
	modalities = table[Modality]{"Modality", []string{"obligation", "prohibition", "permission"}}
	dayTypes   = table[DayType]{"DayType", []string{"calendar", "excluding_weekends_holidays", "entity_business_day", "qualitative"}}
	events     = table[Event]{"Event", []string{
		"application_received", "application_complete", "application_facially_complete",
		"acknowledgment_notice_provided", "determination_notice_provided", "offer_provided",
		"appeal_made", "foreclosure_sale_date", "first_notice_or_filing",
		"delinquency_start", "servicing_transfer_date",
	}}
	directions = table[Direction]{"Direction", []string{"after", "before"}}
	bounds     = table[Bound]{"Bound", []string{"ceiling", "floor"}}
	combines   = table[Combine]{"Combine", []string{"earliest_of", "by_condition"}}
	levels     = table[Level]{"Level", []string{"fetched", "text-verified", "second-reviewed"}}
	methods    = table[Method]{"Method", []string{"proposal_review", "blind_rederive"}}
)

// The values this package's own rules compare against: unexported, so no
// other package can change them.
var (
	kindObligation      = Kind{"obligation"}
	kindAnchorRule      = Kind{"anchor_rule"}
	statusSuperseded    = Status{"superseded"}
	modalityProhibition = Modality{"prohibition"}
	dayCalendar         = DayType{"calendar"}
	dayQualitative      = DayType{"qualitative"}
	combineByCondition  = Combine{"by_condition"}
	levelFetched        = Level{"fetched"}
	methodBlindRederive = Method{"blind_rederive"}
)

// The named values, one per word. Vars, not constants (see above).
var (
	KindObligation = kindObligation
	KindAnchorRule = kindAnchorRule

	StatusActive     = Status{"active"}
	StatusSuperseded = statusSuperseded
	StatusWithdrawn  = Status{"withdrawn"}

	ModalityObligation  = Modality{"obligation"}
	ModalityProhibition = modalityProhibition
	ModalityPermission  = Modality{"permission"}

	DayCalendar                  = dayCalendar
	DayExcludingWeekendsHolidays = DayType{"excluding_weekends_holidays"}
	DayEntityBusinessDay         = DayType{"entity_business_day"}
	DayQualitative               = dayQualitative

	EventApplicationReceived          = Event{"application_received"}
	EventApplicationComplete          = Event{"application_complete"}
	EventApplicationFaciallyComplete  = Event{"application_facially_complete"}
	EventAcknowledgmentNoticeProvided = Event{"acknowledgment_notice_provided"}
	EventDeterminationNoticeProvided  = Event{"determination_notice_provided"}
	EventOfferProvided                = Event{"offer_provided"}
	EventAppealMade                   = Event{"appeal_made"}
	EventForeclosureSaleDate          = Event{"foreclosure_sale_date"}
	EventFirstNoticeOrFiling          = Event{"first_notice_or_filing"}
	EventDelinquencyStart             = Event{"delinquency_start"}
	EventServicingTransferDate        = Event{"servicing_transfer_date"}

	DirectionAfter  = Direction{"after"}
	DirectionBefore = Direction{"before"}

	BoundCeiling = Bound{"ceiling"}
	BoundFloor   = Bound{"floor"}

	CombineEarliestOf  = Combine{"earliest_of"}
	CombineByCondition = combineByCondition

	LevelFetched        = levelFetched
	LevelTextVerified   = Level{"text-verified"}
	LevelSecondReviewed = Level{"second-reviewed"}

	MethodProposalReview = Method{"proposal_review"}
	MethodBlindRederive  = methodBlindRederive
)

// KindValues returns the kinds in the spec's order, in a fresh slice.
func KindValues() []Kind { return kinds.values() }

// StatusValues returns the statuses in the spec's order, in a fresh slice.
func StatusValues() []Status { return statuses.values() }

// ModalityValues returns the modalities in the spec's order, in a fresh slice.
func ModalityValues() []Modality { return modalities.values() }

// DayTypeValues returns the day types in the spec's order, in a fresh slice.
func DayTypeValues() []DayType { return dayTypes.values() }

// EventValues returns the anchor events in the spec's order, in a fresh slice.
func EventValues() []Event { return events.values() }

// DirectionValues returns the directions in the spec's order, in a fresh slice.
func DirectionValues() []Direction { return directions.values() }

// BoundValues returns the bounds in the spec's order, in a fresh slice.
func BoundValues() []Bound { return bounds.values() }

// CombineValues returns the combines in the spec's order, in a fresh slice.
func CombineValues() []Combine { return combines.values() }

// LevelValues returns the levels in decision 2's order, lowest first, in a
// fresh slice.
func LevelValues() []Level { return levels.values() }

// MethodValues returns the methods in the spec's order, in a fresh slice.
func MethodValues() []Method { return methods.values() }

// String returns the YAML word, or "" for the zero value (absent).
func (e Kind) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e Status) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e Modality) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e DayType) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e Event) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e Direction) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e Bound) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e Combine) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e Level) String() string { return e.w }

// String returns the YAML word, or "" for the zero value (absent).
func (e Method) String() string { return e.w }

// MarshalText returns the YAML word; the zero value (absent) has none and
// is an error. An optional enum field is tagged omitzero in JSON, so an
// absent one is omitted and this is never called for it.
func (e Kind) MarshalText() ([]byte, error) { return marshalWord(kinds, e) }

// MarshalText: see Kind.MarshalText.
func (e Status) MarshalText() ([]byte, error) { return marshalWord(statuses, e) }

// MarshalText: see Kind.MarshalText.
func (e Modality) MarshalText() ([]byte, error) { return marshalWord(modalities, e) }

// MarshalText: see Kind.MarshalText.
func (e DayType) MarshalText() ([]byte, error) { return marshalWord(dayTypes, e) }

// MarshalText: see Kind.MarshalText.
func (e Event) MarshalText() ([]byte, error) { return marshalWord(events, e) }

// MarshalText: see Kind.MarshalText.
func (e Direction) MarshalText() ([]byte, error) { return marshalWord(directions, e) }

// MarshalText: see Kind.MarshalText.
func (e Bound) MarshalText() ([]byte, error) { return marshalWord(bounds, e) }

// MarshalText: see Kind.MarshalText.
func (e Combine) MarshalText() ([]byte, error) { return marshalWord(combines, e) }

// MarshalText: see Kind.MarshalText.
func (e Level) MarshalText() ([]byte, error) { return marshalWord(levels, e) }

// MarshalText: see Kind.MarshalText.
func (e Method) MarshalText() ([]byte, error) { return marshalWord(methods, e) }

// AtLeast reports whether l is m or above in decision 2's order (fetched,
// text-verified, second-reviewed). The zero level is absent: it is at least
// nothing, and nothing is at least it.
func (l Level) AtLeast(m Level) bool {
	i, j := slices.Index(levels.words, l.w), slices.Index(levels.words, m.w)
	return i >= 0 && j >= 0 && i >= j
}
