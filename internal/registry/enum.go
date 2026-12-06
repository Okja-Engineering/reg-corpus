package registry

import (
	"errors"
	"slices"
	"strings"
)

// Each enum is a struct of one unexported field holding its YAML word, the
// field named for its enum (F9; round 2, item 3). So Go keeps each enum to
// its set outside this package: another package can write only the zero
// literal, which means "absent" and is never a valid word; reflect can't
// set the field; and since each enum's underlying type is its own, no enum
// converts to another (Kind(StatusActive) doesn't compile), nor from a
// struct another package declares. What another package holds is the zero
// value or a copy of one this package made; only package unsafe gets
// round that, and Validate still checks each enum against its set. The
// named values are package vars, since Go has no constant structs: another
// package could reassign one, to another value of its type, a deliberate
// act; this package never reads them for its own checks, which use each
// enum's table below, so a reassigned var changes nothing that parses or
// validates (hunt L1).

// enum is what every enum has: equality, and its word as its String ("" for
// the zero value).
type enum interface {
	comparable
	String() string
}

// table is one enum's closed set: its values in the spec's order (Level's
// in decision 2's), declared once; parsing, validating, the values
// functions and the "not one of" message all read it.
type table[E enum] struct {
	name string // the Go type, for the zero value's MarshalText error
	set  []E
	bad  issue  // a word outside the set: the problem table's E row (msg)
	key  string // the field ADR 0021's E row names it by
}

// newTable declares an enum's table, and its row of the problem table:
// code, with "not one of " and the set's words, which names the set,
// never the word written (design 3.7).
func newTable[E enum](name, code, key string, set []E) table[E] {
	words := make([]string, len(set))
	for i, e := range set {
		words[i] = e.String()
	}
	return table[E]{name, set, problem(code, "not one of "+strings.Join(words, ", ")), key}
}

func (t table[E]) parse(s string) (E, bool) {
	for _, e := range t.set {
		if e.String() == s {
			return e, true
		}
	}
	var zero E
	return zero, false
}

// has reports whether e is a value of the set (not the zero value).
func (t table[E]) has(e E) bool { return slices.Contains(t.set, e) }

func (t table[E]) values() []E { return slices.Clone(t.set) }

// msg is the problem for a word outside the set.
func (t table[E]) msg() issue { return t.bad }

// field is the code of t's row in the problem table, and the field the
// ADR's row names it by.
func (t table[E]) field() (string, string) { return t.bad.code, t.key }

func marshalWord[E enum](t table[E], e E) ([]byte, error) {
	var zero E
	if e == zero {
		return nil, errors.New("registry: an absent " + t.name + " has no word")
	}
	return []byte(e.String()), nil
}

// Kind is a record's kind (spec "Definitions": Record; "L1 record" kind).
type Kind struct{ kind string }

// Status is a record's status (spec "L1 record"; "Superseded vs withdrawn").
type Status struct{ status string }

// Modality is an obligation's modality (spec "L1 record"; decision 1).
type Modality struct{ modality string }

// DayType is how a deadline counts days (spec "L1 record"; "Qualitative
// deadlines").
type DayType struct{ dayType string }

// Event is a deadline's anchor_event, and a substitution's from and to: the
// fixed list (spec "Anchor events": adding one takes a spec change; R2).
type Event struct{ event string }

// Direction is whether a deadline falls after or before its event (spec
// "L1 record").
type Direction struct{ direction string }

// Bound is whether a deadline is a ceiling or a floor (spec "L1 record";
// decision 1).
type Bound struct{ bound string }

// Combine is how a compound deadline combines its parts (spec "L1 record";
// decision 1).
type Combine struct{ combine string }

// Level is a record's verification level, ordered as decision 2 lists them:
// fetched, text-verified, second-reviewed (ADR 0020).
type Level struct{ level string }

// Method is how a record was verified (spec "L1 record"; stage 03).
type Method struct{ method string }

var (
	kinds      = newTable("Kind", "E01", "kind", []Kind{{"obligation"}, {"anchor_rule"}})
	statuses   = newTable("Status", "E02", "status", []Status{{"active"}, {"superseded"}, {"withdrawn"}})
	modalities = newTable("Modality", "E03", "modality", []Modality{{"obligation"}, {"prohibition"}, {"permission"}})
	dayTypes   = newTable("DayType", "E04", "day_type", []DayType{
		{"calendar"}, {"excluding_weekends_holidays"}, {"entity_business_day"}, {"qualitative"},
	})
	events = newTable("Event", "E05", "anchor_event", []Event{
		{"application_received"}, {"application_complete"}, {"application_facially_complete"},
		{"acknowledgment_notice_provided"}, {"determination_notice_provided"}, {"offer_provided"},
		{"appeal_made"}, {"foreclosure_sale_date"}, {"first_notice_or_filing"},
		{"delinquency_start"}, {"servicing_transfer_date"},
	})
	directions = newTable("Direction", "E06", "direction", []Direction{{"after"}, {"before"}})
	bounds     = newTable("Bound", "E07", "bound", []Bound{{"ceiling"}, {"floor"}})
	combines   = newTable("Combine", "E08", "combine", []Combine{{"earliest_of"}, {"by_condition"}})
	levels     = newTable("Level", "E09", "verification.level", []Level{{"fetched"}, {"text-verified"}, {"second-reviewed"}})
	methods    = newTable("Method", "E10", "method", []Method{{"proposal_review"}, {"blind_rederive"}})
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
	MethodBlindRederive  = Method{"blind_rederive"}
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
func (e Kind) String() string { return e.kind }

// String returns the YAML word, or "" for the zero value (absent).
func (e Status) String() string { return e.status }

// String returns the YAML word, or "" for the zero value (absent).
func (e Modality) String() string { return e.modality }

// String returns the YAML word, or "" for the zero value (absent).
func (e DayType) String() string { return e.dayType }

// String returns the YAML word, or "" for the zero value (absent).
func (e Event) String() string { return e.event }

// String returns the YAML word, or "" for the zero value (absent).
func (e Direction) String() string { return e.direction }

// String returns the YAML word, or "" for the zero value (absent).
func (e Bound) String() string { return e.bound }

// String returns the YAML word, or "" for the zero value (absent).
func (e Combine) String() string { return e.combine }

// String returns the YAML word, or "" for the zero value (absent).
func (e Level) String() string { return e.level }

// String returns the YAML word, or "" for the zero value (absent).
func (e Method) String() string { return e.method }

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
	i, j := slices.Index(levels.set, l), slices.Index(levels.set, m)
	return i >= 0 && j >= 0 && i >= j
}
