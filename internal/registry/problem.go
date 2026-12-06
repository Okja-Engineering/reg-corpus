package registry

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// Problem is one way a record or inventory file falls outside the schema.
// Msg names what is expected and never repeats a value from the file (a
// quote, label, enum word, ID or date): a staged record may be in the blind
// sample, whose fields no person may see before re-deriving them (stage
// 03). Nor does Path: it names schema keys and indexes, and a key the
// schema doesn't have by its name only when that is lowercase letters and
// underscores, 40 at most, else as "<key N>", its 1-based place in its
// mapping (ADR 0020). So no file text but a schema-shaped key name, and no
// control character, reaches a printed problem.
type Problem struct {
	Path   string // e.g. "deadline.parts[1].when.cite[0]"; "" for the document itself
	Line   int    // 1-based; 0 when unknown
	Column int    // 1-based; 0 when unknown
	Msg    string
	Code   string
	KeyIn  string
	Key    int
}

// issue is a stub until the problem table is built.
type issue struct{ code, msg string }

var issues []issue

func (i issue) at(path string, line, col int) Problem {
	return Problem{Path: path, Line: line, Column: col, Msg: i.msg}
}

// ClosedPath is a stub until the closed form is built.
func (p Problem) ClosedPath() string { return p.Path }

// KeyNames is a stub until the closed form is built.
func KeyNames() []string { return nil }

// String returns p as "line L, column C: path: msg", leaving out what is
// unknown or empty.
func (p Problem) String() string {
	var b strings.Builder
	if p.Line > 0 {
		b.WriteString("line " + strconv.Itoa(p.Line))
		if p.Column > 0 {
			b.WriteString(", column " + strconv.Itoa(p.Column))
		}
		b.WriteString(": ")
	}
	if p.Path != "" {
		b.WriteString(p.Path + ": ")
	}
	b.WriteString(p.Msg)
	return b.String()
}

// SchemaError is every problem found in one phase (ParseRecord), sorted by
// line, column and path.
type SchemaError struct{ Problems []Problem }

// Error returns the first problem, and how many more there are.
func (e *SchemaError) Error() string {
	if len(e.Problems) == 0 {
		return "registry: schema error"
	}
	s := "registry: " + e.Problems[0].String()
	if n := len(e.Problems) - 1; n > 0 {
		s += " (and " + strconv.Itoa(n) + " more)"
	}
	return s
}

// The messages more than one file uses.
const (
	msgRequired   = "required"
	msgBlank      = "blank"
	msgTwice      = "given twice"
	msgNotMapping = "not a mapping"
)

// schemaError sorts ps by line, column and path, keeping the order found
// among equals, or returns nil when there are none.
func schemaError(ps []Problem) error {
	if len(ps) == 0 {
		return nil
	}
	slices.SortStableFunc(ps, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column), strings.Compare(a.Path, b.Path))
	})
	return &SchemaError{Problems: ps}
}
