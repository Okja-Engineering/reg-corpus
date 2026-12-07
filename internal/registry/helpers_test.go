package registry_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// The fixtures' anchor IDs: syntactically valid, and naming no anchor in any
// source (section 9999.99 exists nowhere), so no fixture pairs a real
// paragraph with a label (design section 8; AGENTS.md: no interpretations).
const (
	a1    registry.AnchorID = "9999-99-a-1"
	a2i   registry.AnchorID = "9999-99-a-2-i"
	ai1   registry.AnchorID = "9999-99-a-interp-1"
	ai1ii registry.AnchorID = "9999-99-a-interp-1-ii"
	term  registry.AnchorID = "9999-99-some-term"
	day   registry.AnchorID = "9999-99-day"
)

// hash is a sha256 written as 64 lowercase hex digits, starting with c.
func hash(c byte) meta.SHA256 {
	return meta.SHA256(string(c) + "123456789abcdef" + strings.Repeat("0123456789abcdef", 3))
}

func ptr[T any](v T) *T { return &v }

func cited(text string, cite ...registry.AnchorID) registry.Cited {
	return registry.Cited{Cite: cite, Text: text}
}

func labeled(summary, text string, cite ...registry.AnchorID) *registry.Labeled {
	return &registry.Labeled{Summary: summary, Cited: cited(text, cite...)}
}

// fixture reads a file under testdata/.
func fixture(t testing.TB, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// with returns src with each old replaced by its new, each old found exactly
// once, so a row can't silently test the base document.
func with(src string, pairs ...string) string {
	if len(pairs)%2 != 0 {
		panic("with: odd pairs")
	}
	for i := 0; i < len(pairs); i += 2 {
		if n := strings.Count(src, pairs[i]); n != 1 {
			panic(fmt.Sprintf("with: %q found %d times", pairs[i], n))
		}
		src = strings.Replace(src, pairs[i], pairs[i+1], 1)
	}
	return src
}

// without returns src with the line line removed (found exactly once).
func without(src, line string) string { return with(src, line+"\n", "") }

// at is the 1-based line and column of a marker in src: the marker's text
// with "|" removed must occur in src exactly once, and the position is where
// "|" stands. "@L:C" gives the position directly (0 when unknown).
func at(t *testing.T, src, marker string) (line, col int) {
	t.Helper()
	if strings.HasPrefix(marker, "@") {
		if _, err := fmt.Sscanf(marker, "@%d:%d", &line, &col); err != nil {
			t.Fatalf("marker %q: %v", marker, err)
		}
		return line, col
	}
	bar := strings.Index(marker, "|")
	if bar < 0 {
		t.Fatalf("marker %q has no |", marker)
	}
	needle := marker[:bar] + marker[bar+1:]
	if n := strings.Count(src, needle); n != 1 {
		t.Fatalf("marker %q: %q occurs %d times in\n%s", marker, needle, n, src)
	}
	off := strings.Index(src, needle) + bar
	line = 1 + strings.Count(src[:off], "\n")
	col = off - (strings.LastIndex(src[:off], "\n") + 1) + 1
	return line, col
}

// want is one expected problem: its path, where it is (an at marker) and its
// message.
type want struct{ path, at, msg string }

// problems resolves ws against src.
func problems(t *testing.T, src string, ws []want) []registry.Problem {
	t.Helper()
	var out []registry.Problem
	for _, w := range ws {
		l, c := at(t, src, w.at)
		out = append(out, registry.Problem{Path: w.path, Line: l, Column: c, Msg: w.msg})
	}
	return out
}

// schemaProblems is err's problems, failing the test unless err is a
// *registry.SchemaError and each problem's code is the table's code for its
// message (ADR 0021, Round 4 F6: every problem the goldens, failure rows
// and fuzz corpus produce has a code of the table). The problems are
// returned with Code, KeyIn and Key cleared, so the rows compare path,
// place and message; codes_test.go tests the rest.
func schemaProblems(t *testing.T, err error) []registry.Problem {
	t.Helper()
	se, ok := err.(*registry.SchemaError)
	if !ok {
		t.Fatalf("error %v (%T), want a *registry.SchemaError", err, err)
	}
	table := map[string]string{}
	for _, p := range registry.Issues() {
		table[p.Code] = p.Msg
	}
	out := make([]registry.Problem, len(se.Problems))
	for i, p := range se.Problems {
		if msg, ok := table[p.Code]; !ok || msg != p.Msg {
			t.Errorf("problem %+v: its code is not the table's for its message", p)
		}
		out[i] = registry.Problem{Path: p.Path, Line: p.Line, Column: p.Column, Msg: p.Msg}
	}
	return out
}

// aName is one person's name for the name rule's rows (round 2, item 1): a
// row's name, the Go string, and the same written as a YAML double-quoted
// scalar.
type aName struct{ name, s, yaml string }

func named(name, s string) aName { return aName{name, s, strconv.Quote(s)} }

// badNames are names the rule refuses that aren't blank: each holds a
// visible character, so the label rule alone would take it.
func badNames() []aName {
	return []aName{
		named("with a comma", "Person, Test"),
		named("with a semicolon", "Test; Person"),
		named("with a tab", "Test\tPerson"),
		named("with a control", "Test\x07Person"),
		named("with a line feed", "Test\nPerson"),
		named("with two spaces", "Test  Person"),
		named("with a leading space", " Test Person"),
		named("with a trailing space", "Test Person "),
		named("with a no-break space", "Test\u00a0Person"),
		named("with an underscore", "Test_Person"),
		named("with a non-ASCII digit", "Test Person \u0663"),
		named("with a typographic apostrophe", "Test O\u2019Person"),
		named("with a symbol", "Test Person \u00a9"),
		named("with a default-ignorable letter", "Test\u3164Person"),
		named("with a zero-width space", "Test\u200bPerson"),
		named("of 81 characters", strings.Repeat("\u00e9", 81)),
	}
}

// goodNames are names the rule takes.
func goodNames() []aName {
	return []aName{
		named("plain", "Test Person"),
		named("with . ' and -", "Zo\u00eb O'Person-Test Jr."),
		named("with a combining mark", "Jose\u0301 Test"),
		named("with digits", "Test Person 2"),
		named("of one letter", "T"),
		named("of 80 characters", strings.Repeat("\u00e9", 80)),
		named("in another script", "\u540d\u524d \u30c6\u30b9\u30c8"),
	}
}

func showProblems(ps []registry.Problem) string {
	var b strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&b, "\n  {%q, %d:%d, %q}", p.Path, p.Line, p.Column, p.Msg)
	}
	return b.String()
}
