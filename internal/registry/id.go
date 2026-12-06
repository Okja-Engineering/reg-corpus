package registry

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// ID is a record ID, e.g. RX-41-ACK-01 (spec "L1 record"; ADR 0020): RX-41,
// one or more hyphen-joined names of capitals and digits, each starting with
// a capital, and a serial of two or more digits. It holds no "@", "]" or
// space, so a citation [obl:ID@rev] parses unambiguously (spec "Consumer
// side"). Values come from ParseID.
type ID string

// AnchorID is an anchor ID as a record cites it (spec "Definitions":
// Anchor). ParseAnchorID checks its form only: whether it names an anchor,
// case included, is C6's, which resolves it exactly (decision 15).
type AnchorID string

// PromptVersion is the extraction prompt that produced a record,
// extract-v<N>, or manual for one a person wrote (R2a; ADR 0020).
type PromptVersion string

// Ref is a citation of one revision of a record, ID@rev (decision 4; R8's
// show <ID>[@rev]).
type Ref struct {
	ID  ID
	Rev int // 1 or more
}

var (
	idForm       = regexp.MustCompile(`^RX-41-[A-Z][A-Z0-9]*(-[A-Z][A-Z0-9]*)*-[0-9]{2,}$`)
	anchorIDForm = regexp.MustCompile(`^[0-9]+-[0-9]+(-[A-Za-z0-9]+)+$`)
	promptForm   = regexp.MustCompile(`^(manual|extract-v[1-9][0-9]*)$`)
	revForm      = regexp.MustCompile(`^[1-9][0-9]*$`)
)

// The messages for a value of the wrong form. None repeats the value
// (design 3.7). msgRef is a parse error's only; it is no row of the
// problem table, since no file holds a ref.
var (
	msgInt      = problem("S23", "not a whole number from 1, written plainly")
	msgID       = problem("S24", "not a record ID (RX-41-NAME-NN)")
	msgAnchorID = problem("S25", "not an anchor ID")
	msgPrompt   = problem("S27", "not a prompt version (manual or extract-vN)")
	msgDate     = problem("S28", "not a date (YYYY-MM-DD)")
	msgSHA256   = problem("S29", "not a sha256 (64 lowercase hex digits)")
)

const msgRef = "not a record ID and a revision (ID@rev)"

// ParseID returns s as an ID, or an error unless it has an ID's form.
func ParseID(s string) (ID, error) {
	if !idForm.MatchString(s) {
		return "", errors.New("registry: " + msgID.msg)
	}
	return ID(s), nil
}

// ParseAnchorID returns s as an AnchorID, or an error unless it has an
// anchor ID's form: digits, a hyphen, digits, then one or more hyphens each
// followed by ASCII letters and digits (every ID anchors.ID makes). It
// refuses whitespace, punctuation, empty segments and non-ASCII; it doesn't
// decide case, which only resolution can.
func ParseAnchorID(s string) (AnchorID, error) {
	if !anchorIDForm.MatchString(s) {
		return "", errors.New("registry: " + msgAnchorID.msg)
	}
	return AnchorID(s), nil
}

// ParsePromptVersion returns s as a PromptVersion, or an error unless it is
// manual or extract-v and a number from 1, without leading zeros.
func ParsePromptVersion(s string) (PromptVersion, error) {
	if !promptForm.MatchString(s) {
		return "", errors.New("registry: " + msgPrompt.msg)
	}
	return PromptVersion(s), nil
}

// ParseRef returns s, written ID@rev, as a Ref, or an error unless the ID
// has an ID's form and rev is a number from 1 without leading zeros. The
// @rev is required: a citation without it is malformed (spec "Consumer
// side").
func ParseRef(s string) (Ref, error) {
	id, rev, ok := strings.Cut(s, "@")
	if !ok || !idForm.MatchString(id) {
		return Ref{}, errors.New("registry: " + msgRef)
	}
	n, ok := parseRev(rev)
	if !ok {
		return Ref{}, errors.New("registry: " + msgRef)
	}
	return Ref{ID: ID(id), Rev: n}, nil
}

// String returns r written ID@rev.
func (r Ref) String() string { return string(r.ID) + "@" + strconv.Itoa(r.Rev) }

// parseRev reads a whole number from 1 written without sign or leading
// zeros, as rev and amount are.
func parseRev(s string) (int, bool) {
	if !revForm.MatchString(s) {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// validSHA256 reports whether s has meta's sha256 form (meta.ParseSHA256).
func validSHA256(s meta.SHA256) bool {
	_, err := meta.ParseSHA256(string(s))
	return err == nil
}

// validDate reports whether s is a real calendar date written YYYY-MM-DD.
func validDate(s meta.Date) bool {
	_, err := meta.ParseDate(string(s))
	return err == nil
}
