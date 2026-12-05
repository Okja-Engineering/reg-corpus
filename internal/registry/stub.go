package registry

// Stub signatures for plan step 12's red commit: the API the tests call,
// with no behavior. The green commit replaces this file.

import (
	"errors"
	"iter"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

var errNotBuilt = errors.New("registry: not built")

type Kind struct{ w string }
type Status struct{ w string }
type Modality struct{ w string }
type DayType struct{ w string }
type Event struct{ w string }
type Direction struct{ w string }
type Bound struct{ w string }
type Combine struct{ w string }
type Level struct{ w string }
type Method struct{ w string }

func (e Kind) String() string      { return "" }
func (e Status) String() string    { return "" }
func (e Modality) String() string  { return "" }
func (e DayType) String() string   { return "" }
func (e Event) String() string     { return "" }
func (e Direction) String() string { return "" }
func (e Bound) String() string     { return "" }
func (e Combine) String() string   { return "" }
func (e Level) String() string     { return "" }
func (e Method) String() string    { return "" }

func (e Kind) MarshalText() ([]byte, error)      { return nil, nil }
func (e Status) MarshalText() ([]byte, error)    { return nil, nil }
func (e Modality) MarshalText() ([]byte, error)  { return nil, nil }
func (e DayType) MarshalText() ([]byte, error)   { return nil, nil }
func (e Event) MarshalText() ([]byte, error)     { return nil, nil }
func (e Direction) MarshalText() ([]byte, error) { return nil, nil }
func (e Bound) MarshalText() ([]byte, error)     { return nil, nil }
func (e Combine) MarshalText() ([]byte, error)   { return nil, nil }
func (e Level) MarshalText() ([]byte, error)     { return nil, nil }
func (e Method) MarshalText() ([]byte, error)    { return nil, nil }

func (l Level) AtLeast(m Level) bool { return false }

var (
	KindObligation = Kind{"obligation"}
	KindAnchorRule = Kind{"anchor_rule"}

	StatusActive     = Status{"active"}
	StatusSuperseded = Status{"superseded"}
	StatusWithdrawn  = Status{"withdrawn"}

	ModalityObligation  = Modality{"obligation"}
	ModalityProhibition = Modality{"prohibition"}
	ModalityPermission  = Modality{"permission"}

	DayCalendar                  = DayType{"calendar"}
	DayExcludingWeekendsHolidays = DayType{"excluding_weekends_holidays"}
	DayEntityBusinessDay         = DayType{"entity_business_day"}
	DayQualitative               = DayType{"qualitative"}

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
	CombineByCondition = Combine{"by_condition"}

	LevelFetched        = Level{"fetched"}
	LevelTextVerified   = Level{"text-verified"}
	LevelSecondReviewed = Level{"second-reviewed"}

	MethodProposalReview = Method{"proposal_review"}
	MethodBlindRederive  = Method{"blind_rederive"}
)

func KindValues() []Kind           { return nil }
func StatusValues() []Status       { return nil }
func ModalityValues() []Modality   { return nil }
func DayTypeValues() []DayType     { return nil }
func EventValues() []Event         { return nil }
func DirectionValues() []Direction { return nil }
func BoundValues() []Bound         { return nil }
func CombineValues() []Combine     { return nil }
func LevelValues() []Level         { return nil }
func MethodValues() []Method       { return nil }

type ID string

func ParseID(s string) (ID, error) { return "", errNotBuilt }

type Ref struct {
	ID  ID
	Rev int
}

func ParseRef(s string) (Ref, error) { return Ref{}, errNotBuilt }
func (r Ref) String() string         { return "" }

type AnchorID string

func ParseAnchorID(s string) (AnchorID, error) { return "", errNotBuilt }

type PromptVersion string

func ParsePromptVersion(s string) (PromptVersion, error) { return "", errNotBuilt }

type Record struct {
	ID            ID
	Rev           int
	PromptVersion PromptVersion
	Status        Status
	SupersededBy  []ID
	Title         string
	Verification  Verification
	Body          Body
}

func (r *Record) Kind() Kind { return Kind{} }

func (r *Record) CitedFields() iter.Seq2[string, *Cited] {
	return func(func(string, *Cited) bool) {}
}

func (r *Record) Anchors() []AnchorID { return nil }

func (r Record) MarshalJSON() ([]byte, error) { return nil, errNotBuilt }

type Body interface{ kind() Kind }

type Obligation struct {
	Modality          Modality
	DutyHolder        string
	Action            Labeled
	Trigger           *Cited
	Deadline          Deadline
	Contents          []Cited
	Conditions        []Cited
	Exceptions        []Cited
	ReleaseConditions []Cited
}

func (*Obligation) kind() Kind { return Kind{} }

type AnchorRule struct {
	Effect       Labeled
	Substitution *Substitution
	AppliesTo    []ID
	Conditions   []Cited
}

func (*AnchorRule) kind() Kind { return Kind{} }

type Substitution struct{ From, To Event }

type Cited struct {
	Cite []AnchorID
	Text string
}

type Labeled struct {
	Summary string
	Cited
}

type Deadline interface{ isDeadline() }

type Term struct {
	Amount      int
	DayType     DayType
	DayTypeCite AnchorID
	AnchorEvent Event
	Direction   Direction
	Bound       Bound
	Inclusive   *bool
	Cited
}

func (*Term) isDeadline() {}

type Compound struct {
	Combine Combine
	Parts   []Part
	Cited
}

func (*Compound) isDeadline() {}

type Part struct {
	Term Term
	When *Cited
}

func (p Part) MarshalJSON() ([]byte, error) { return nil, errNotBuilt }

type Verification struct {
	Level        Level
	By           string
	On           meta.Date
	Method       Method
	SourceHashes map[AnchorID]meta.SHA256
	Disagreed    *bool
}

type Inventory struct{ Entries []InventoryEntry }

type InventoryEntry struct {
	Anchor   AnchorID
	NA       string
	Reviewed *Signoff
}

type Signoff struct {
	By string
	On meta.Date
}

func (inv *Inventory) Entry(a AnchorID) (InventoryEntry, bool) { return InventoryEntry{}, false }

type Problem struct {
	Path   string
	Line   int
	Column int
	Msg    string
}

func (p Problem) String() string { return "" }

type SchemaError struct{ Problems []Problem }

func (e *SchemaError) Error() string { return "" }

func ParseRecord(data []byte) (*Record, error)       { return nil, errNotBuilt }
func Validate(r *Record) error                       { return errNotBuilt }
func ParseInventory(data []byte) (*Inventory, error) { return nil, errNotBuilt }
