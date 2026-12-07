package registry

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// Problem is one way a record, inventory file or verify.log falls outside
// its schema. Msg names what is expected and never repeats a value from
// the file (a quote, label, enum word, ID or date): a staged record may be
// in the blind sample, whose fields no person may see before re-deriving
// them (stage 03). Nor does Path: it names schema keys and indexes, and a
// key the schema doesn't have by its name only when that is lowercase
// letters and underscores, 40 at most, else as "<key N>", its 1-based place
// in its mapping (ADR 0020). So no file text but a schema-shaped key name,
// and no control character, reaches a printed problem.
//
// Code is the problem's code in ADR 0021's table, which declares Msg with
// it: a Problem is made only from a row of the table (issue.at), so the
// two always agree. A line about a staged record prints the code and
// ClosedPath, never Msg or Path (ADR 0021, decision 4).
type Problem struct {
	Path   string // e.g. "deadline.parts[1].when.cite[0]"; "" for the document itself
	Line   int    // 1-based; 0 when unknown
	Column int    // 1-based; 0 when unknown
	Msg    string // the table's text for Code
	Code   string // e.g. "S11"
	// KeyIn and Key say which key of an object the problem is about, when
	// it is raised at one: Key is the key's 1-based place in its mapping,
	// KeyIn the path of that mapping; Key is 0 otherwise. A key that isn't
	// a string (S10) or is an alias (S16) has no path of its own, so its
	// problem is at the mapping's (Path == KeyIn). An entry of a map
	// (source_hashes, an inventory's anchors) is named by its index, and
	// sets no Key.
	KeyIn string
	Key   int
}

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

// Document is the closed path of a problem about a file as a whole.
const Document = "<document>"

// ClosedPath is p's path as a line about a staged record prints it (ADR
// 0021, decision 4): built only from KeyNames, "[i]" indices and "<key
// N>", or Document for the file as a whole. A key not in KeyNames is
// "<key N>" whatever its spelling, so the name ADR 0020 gives a
// schema-shaped unknown key (Path) is not used. Every other segment of a
// path is one by construction: the decoder never descends into a key it
// doesn't know, and names a map's entries by index.
func (p Problem) ClosedPath() string {
	if p.Key == 0 {
		if p.Path == "" {
			return Document
		}
		return p.Path
	}
	name := "<key " + strconv.Itoa(p.Key) + ">"
	if p.Path != p.KeyIn {
		last := p.Path
		if p.KeyIn != "" {
			last = strings.TrimPrefix(p.Path, p.KeyIn+".")
		}
		if _, ok := slices.BinarySearch(keyNames, last); ok {
			name = last
		}
	}
	return child(p.KeyIn, name)
}

// SchemaError is every problem found in one phase (ParseRecord), or in
// one file (ParseLog, StagedIDs), in order.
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

// issue is one row of the problem table (ADR 0021, "Problem codes"): a
// code and its message, declared together by problem. Every Problem is
// made from one (at), so a code and its message can't be paired wrongly.
type issue struct{ code, msg string }

// issues is the problem table: every row the package declares, in the
// order the declarations run. A sync test holds it equal to ADR 0021's S,
// E, Z and P rows.
var issues []issue

// Text is the message of the problem table's row with code code, and
// whether the table has one: a writer that prints a staged record's
// problem by its code and closed path (plan step 16's extract --stage, for
// its repair turn; ADR 0023) prints the rule with it, never the file's
// values.
func Text(code string) (string, bool) {
	for _, i := range issues {
		if i.code == code {
			return i.msg, true
		}
	}
	return "", false
}

// problem declares a row of the problem table.
func problem(code, msg string) issue {
	i := issue{code, msg}
	issues = append(issues, i)
	return i
}

// at is a Problem of i at path and position.
func (i issue) at(path string, line, col int) Problem {
	return Problem{Path: path, Line: line, Column: col, Msg: i.msg, Code: i.code}
}

// The messages more than one file uses.
var (
	msgRequired   = problem("S32", "required")
	msgBlank      = problem("S31", "blank")
	msgTwice      = problem("S33", "given twice")
	msgNotMapping = problem("S07", "not a mapping")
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
