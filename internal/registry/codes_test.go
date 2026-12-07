// Tests for the problem table (ADR 0021, Round 4 F6 and F7): each message
// is declared once with its code, the table is ADR 0021's S, E, Z and P
// rows both ways, a Problem is built only from a table entry, no code
// reads as a requirement ID; and for the closed form of a staged record's
// lines (Round 4 F2): KeyNames, ClosedPath, and S45 to S47, split out of
// "required" so a requirement conditioned on an enum value has its own code.
package registry_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// adrRow is one row of ADR 0021's problem table.
type adrRow struct{ text, cond, staged string }

var adrCode = regexp.MustCompile(`^[A-Z][0-9]{2}$`)

// adrRows reads ADR 0021's problem table (the first table, four columns):
// each row's code, and its text, condition and staged code with their
// backticks removed. Rows that reserve a range (U01–U05) are left out.
func adrRows(t *testing.T) map[string]adrRow {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join("..", "..", "docs", "adr", "0021-*.md"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("ADR 0021: %v, %v", matches, err)
	}
	b, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]adrRow{}
	for _, l := range strings.Split(string(b), "\n") {
		cells := strings.Split(l, " | ")
		if len(cells) != 4 || !strings.HasPrefix(l, "| ") || !strings.HasSuffix(l, " |") {
			continue
		}
		code := strings.TrimPrefix(cells[0], "| ")
		if !adrCode.MatchString(code) {
			continue
		}
		if _, dup := rows[code]; dup {
			t.Fatalf("ADR 0021 lists %s twice", code)
		}
		clean := func(s string) string { return strings.ReplaceAll(strings.TrimSuffix(s, " |"), "`", "") }
		rows[code] = adrRow{clean(cells[1]), clean(cells[2]), clean(cells[3])}
	}
	if len(rows) == 0 {
		t.Fatal("no rows read from ADR 0021's problem table")
	}
	return rows
}

// TestProblemTableIsADR0021s: registry's table holds exactly ADR 0021's S,
// E, Z and P rows, code for code and text for text, each code once. An E
// row reads "not one of the `<field>` words": its text is "not one of "
// and that enum's words.
func TestProblemTableIsADR0021s(t *testing.T) {
	rows := adrRows(t)
	want := map[string]string{}
	for code, r := range rows {
		if strings.ContainsAny(code[:1], "SEZP") {
			want[code] = r.text
		}
	}
	got := map[string]string{}
	for _, p := range registry.Issues() {
		if _, dup := got[p.Code]; dup {
			t.Errorf("the table declares %s twice", p.Code)
		}
		got[p.Code] = p.Msg
	}
	fields := registry.EnumFields()
	for code, text := range want {
		msg, ok := got[code]
		switch {
		case !ok:
			t.Errorf("%s is in ADR 0021 but not in the table", code)
		case code[0] == 'E':
			if text != "not one of the "+fields[code]+" words" || !strings.HasPrefix(msg, "not one of ") {
				t.Errorf("%s: ADR %q, table %q (field %q)", code, text, msg, fields[code])
			}
		case msg != text:
			t.Errorf("%s: ADR %q, table %q", code, text, msg)
		}
	}
	for code := range got {
		if _, ok := want[code]; !ok {
			t.Errorf("%s is in the table but not in ADR 0021", code)
		}
	}
	if len(got) != len(want) {
		t.Errorf("the table has %d rows, ADR 0021 %d", len(got), len(want))
	}
}

// TestNoCodeReadsAsARequirement: no code starts R or C, so none reads as
// R1 to R11 or C1 to C6 (Round 4 F7).
func TestNoCodeReadsAsARequirement(t *testing.T) {
	for _, p := range registry.Issues() {
		if strings.HasPrefix(p.Code, "R") || strings.HasPrefix(p.Code, "C") {
			t.Errorf("code %s", p.Code)
		}
	}
}

// TestProblemsAreBuiltFromTheTable: outside problem.go no source file of
// the package writes a Problem literal, so every Problem is built from a
// table entry, its code and message copied together (Round 4 F6).
func TestProblemsAreBuiltFromTheTable(t *testing.T) {
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || name == "problem.go" {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok {
				if id, ok := lit.Type.(*ast.Ident); ok && id.Name == "Problem" {
					t.Errorf("%s: a Problem literal outside problem.go", fset.Position(lit.Pos()))
				}
			}
			return true
		})
	}
}

// TestKeyNamesAreTheDecodersKeys: KeyNames is the sorted union of every
// object's keys, as the decoder reads them and the spec-sync test holds
// them to the spec's blocks.
func TestKeyNamesAreTheDecodersKeys(t *testing.T) {
	var want []string
	for _, ks := range registry.Keys() {
		want = append(want, ks...)
	}
	slices.Sort(want)
	want = slices.Compact(want)
	got := registry.KeyNames()
	if !slices.Equal(got, want) {
		t.Fatalf("KeyNames() = %v\nwant %v", got, want)
	}
	got[0] = "changed"
	if registry.KeyNames()[0] == "changed" {
		t.Error("KeyNames returns its own slice")
	}
}

// TestTextAndEnvelope (plan step 16; ADR 0023): Text gives each row's
// message by its code, and nothing for a code the table hasn't;
// EnvelopeKeys is the envelope's keys, as the decoder reads them, in a
// fresh slice.
func TestTextAndEnvelope(t *testing.T) {
	for _, i := range registry.Issues() {
		if got, ok := registry.Text(i.Code); !ok || got != i.Msg {
			t.Errorf("Text(%s) = %q, %v; want %q", i.Code, got, ok, i.Msg)
		}
	}
	if got, ok := registry.Text("Q01"); ok || got != "" {
		t.Errorf("Text(Q01) = %q, %v", got, ok)
	}
	got := registry.EnvelopeKeys()
	if !slices.Equal(got, registry.Keys()["envelope"]) {
		t.Errorf("EnvelopeKeys() = %v", got)
	}
	got[0] = "changed"
	if registry.EnvelopeKeys()[0] == "changed" {
		t.Error("EnvelopeKeys returns its own slice")
	}
}

// TestClosedPath: a problem's path as a staged record's line prints it,
// from KeyNames, [i] and <key N> only.
func TestClosedPath(t *testing.T) {
	const base = "id: RX-41-TEST-01\nrev: 1\nkind: obligation\nstatus: active\ntitle: Test record\n" +
		"modality: obligation\nduty_holder: test party\naction: {summary: test action}\n"
	for _, tc := range []struct{ name, src, want string }{
		{"a schema-shaped unknown key", base + "verification: {level: fetched}\nwithin_thirty_days_after_receipt: 1\n", "<key 10>"},
		{"another unknown key", base + "verification: {level: fetched}\n\"Some Key!\": 1\n", "<key 10>"},
		{"a known key's value", "id: 5\n", "id"},
		{"a nested known key", base + "verification: {level: bogus}\n", "verification.level"},
		{"an unknown nested key", base + "verification: {level: fetched, zz_top: 1}\n", "verification.<key 2>"},
		{"a non-string key", base + "verification: {level: fetched}\n? [1]\n: x\n", "<key 10>"},
		{"an alias as a key", base + "verification: {level: fetched}\nx: &a y\n*a : z\n", "<key 11>"},
		{"a key given twice", base + "verification: {level: fetched}\nqq_key: 1\nqq_key: 2\n", "<key 11>"},
		{"a source_hashes entry", base + "verification: {level: text-verified, source_hashes: {9999-99-a-1: junk}}\n",
			"verification.source_hashes[0]"},
		{"the document", "", "<document>"},
		{"not YAML", "a: [\n", "<document>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := registry.ParseRecord([]byte(tc.src))
			se, ok := err.(*registry.SchemaError)
			if !ok {
				t.Fatalf("error %v", err)
			}
			var got []string
			for _, p := range se.Problems {
				got = append(got, p.ClosedPath())
			}
			if !slices.Contains(got, tc.want) {
				t.Errorf("closed paths %q, want one %q (problems %v)", got, tc.want, se.Problems)
			}
		})
	}
	t.Run("an inventory entry", func(t *testing.T) {
		_, err := registry.ParseInventory([]byte("9999-99-a-1: {na: \"\"}\n"))
		se, ok := err.(*registry.SchemaError)
		if !ok || len(se.Problems) != 1 || se.Problems[0].ClosedPath() != "[0].na" {
			t.Errorf("error %v", err)
		}
	})
}

// TestConditionedRequirementsHaveTheirOwnCodes: a key required only for a
// kind of record (S45), unless the deadline is qualitative (S46), or in a
// by_condition part (S47); every other required key is S32.
func TestConditionedRequirementsHaveTheirOwnCodes(t *testing.T) {
	codes := func(t *testing.T, src string) map[string]string {
		t.Helper()
		_, err := registry.ParseRecord([]byte(src))
		se, ok := err.(*registry.SchemaError)
		if !ok {
			t.Fatalf("error %v for\n%s", err, src)
		}
		out := map[string]string{}
		for _, p := range se.Problems {
			out[p.Path] = p.Code
		}
		return out
	}
	const env = "id: RX-41-TEST-01\nrev: 1\nstatus: active\ntitle: Test record\nverification: {level: fetched}\n"
	got := codes(t, env+"kind: obligation\n")
	for path, code := range map[string]string{"modality": "S45", "duty_holder": "S45", "action": "S45"} {
		if got[path] != code {
			t.Errorf("%s: %s, want %s (%v)", path, got[path], code, got)
		}
	}
	got = codes(t, env+"kind: anchor_rule\n")
	for path, code := range map[string]string{"effect": "S45", "applies_to": "S45"} {
		if got[path] != code {
			t.Errorf("%s: %s, want %s (%v)", path, got[path], code, got)
		}
	}
	const obl = env + "kind: obligation\nmodality: obligation\nduty_holder: test party\naction: {summary: test action}\n"
	got = codes(t, obl+"deadline: {day_type: calendar, anchor_event: appeal_made}\n")
	for _, k := range []string{"amount", "direction", "bound", "inclusive"} {
		if got["deadline."+k] != "S46" {
			t.Errorf("deadline.%s: %s, want S46 (%v)", k, got["deadline."+k], got)
		}
	}
	got = codes(t, obl+"deadline: {combine: by_condition, parts: [{day_type: qualitative, anchor_event: appeal_made}, "+
		"{day_type: qualitative, anchor_event: appeal_made}]}\n")
	if got["deadline.parts[0].when"] != "S47" || got["deadline.parts[1].when"] != "S47" {
		t.Errorf("when: %v, want S47", got)
	}
	got = codes(t, obl+"deadline: {amount: 1}\n")
	if got["deadline.day_type"] != "S32" || got["deadline.anchor_event"] != "S32" {
		t.Errorf("day_type, anchor_event: %v, want S32", got)
	}
	got = codes(t, "rev: 1\n")
	if got["kind"] != "S32" {
		t.Errorf("kind: %v, want S32", got)
	}
}

// TestValidName: the name rule, exported so verify can check a person's
// name (git config user.name) before it writes one (Round 6).
func TestValidName(t *testing.T) {
	for _, s := range []string{"Test Person", "Zoë O'Neil-Smith", "T. Person 2"} {
		if !registry.ValidName(s) {
			t.Errorf("ValidName(%q) = false", s)
		}
	}
	for _, n := range badNames() {
		if registry.ValidName(n.s) {
			t.Errorf("ValidName(%q) = true", n.s)
		}
	}
	for _, s := range []string{"", " ", "Test²"} {
		if registry.ValidName(s) {
			t.Errorf("ValidName(%q) = true", s)
		}
	}
}
