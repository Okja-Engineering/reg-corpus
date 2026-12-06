package registry

import (
	"io/fs"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// Stubs for the red commit: the API the tests use, with no behaviour.

func keyLists() map[string][]string {
	d := newDecoder()
	return map[string][]string{
		"envelope":     keys(d.envelopeFields(&Record{})),
		"obligation":   keys(d.obligationFields(&Obligation{})),
		"anchor_rule":  keys(d.anchorRuleFields(&AnchorRule{})),
		"verification": keys(d.verificationFields(&Verification{})),
		"term":         keys(d.termFields(&Term{})),
		"compound":     keys(d.compoundFields(&Compound{})),
		"part":         keys(d.partFields(&Part{})),
		"labeled":      keys(d.labeledFields(&Labeled{})),
		"cited":        keys(d.citedFields(&Cited{})),
		"substitution": keys(d.substitutionFields(&Substitution{})),
		"entry":        keys(d.entryFields(&InventoryEntry{})),
		"signoff":      keys(d.signoffFields(&Signoff{})),
	}
}

func ValidName(string) bool { return false }

func RecordFileID(string) (ID, bool) { return "", false }

func StagedIDs([]fs.DirEntry) ([]ID, error) { return nil, nil }

func InventoryPath(string) string { return "" }

type Verdict struct{ verdict string }

var VerdictAgree, VerdictDisagree, VerdictNotBlind Verdict

type LogLine struct {
	Line    int
	ID      ID
	Rev     int
	SHA256  meta.SHA256
	By      string
	On      meta.Date
	Method  Method
	Verdict Verdict
}

type SampleState int

const (
	SampleNone SampleState = iota
	SampleOK
	SampleMalformed
)

type Sample struct {
	Line    int
	By      string
	On      meta.Date
	SetSize int
	IDs     []ID
}

type Log struct {
	State  SampleState
	Sample *Sample
	Lines  []LogLine
}

func ParseLog([]byte) (*Log, error) { return &Log{}, nil }

func (LogLine) Format() (string, error) { return "", nil }

func (Sample) Format() (string, error) { return "", nil }
