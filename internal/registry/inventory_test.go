// Tests for inventory files (spec "Inventory"; R3; design 3.6): goldens,
// file order kept, Entry, and what ParseInventory refuses.
package registry_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func inventoryGoldens() map[string]*registry.Inventory {
	return map[string]*registry.Inventory{
		"init.yaml": {Entries: []registry.InventoryEntry{{Anchor: a2i}, {Anchor: a1}, {Anchor: ai1}}},
		"signed.yaml": {Entries: []registry.InventoryEntry{
			{Anchor: a1, Reviewed: &registry.Signoff{By: "Test Person", On: "2026-12-01"}},
			{Anchor: a2i, NA: "placeholder reason one", Reviewed: &registry.Signoff{By: "Test Person", On: "2026-12-02"}},
			{Anchor: ai1, NA: "placeholder reason two"},
		}},
		"empty.yaml": {},
	}
}

func TestInventoryGoldens(t *testing.T) {
	for file, want := range inventoryGoldens() {
		got, err := registry.ParseInventory(fixture(t, "inventory/"+file))
		if err != nil {
			t.Errorf("%s: %v", file, err)
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %#v\nwant %#v", file, got, want)
		}
	}
}

func TestInventoryEntry(t *testing.T) {
	inv := inventoryGoldens()["signed.yaml"]
	if e, ok := inv.Entry(a2i); !ok || e.NA != "placeholder reason one" {
		t.Errorf("Entry(%s) = %+v, %v", a2i, e, ok)
	}
	if e, ok := inv.Entry(ai1ii); ok {
		t.Errorf("Entry(%s) = %+v, want none", ai1ii, e)
	}
	if _, ok := (&registry.Inventory{}).Entry(a1); ok {
		t.Error("an empty inventory has an entry")
	}
}

// inventoryRows are the inventory files ParseInventory refuses, each with
// its exact problems.
func inventoryRows() []failRow {
	const signed = "9999-99-a-1: {reviewed: {by: Test Person, on: 2026-12-01}}\n"
	var rows []failRow
	for _, v := range badNames() {
		rows = append(rows, failRow{"reviewed by " + v.name, "9999-99-a-1: {reviewed: {by: " + v.yaml + ", on: 2026-12-01}}\n",
			[]want{{"[0].reviewed.by", "|by", mName}}, v.s})
	}
	// Decode judges a name, so a bad one is reported with decode's other
	// problems, not left for Validate, which runs only on a clean decode.
	rows = append(rows, failRow{"reviewed by not a name, beside an unknown key",
		"9999-99-a-1: {reviewed: {by: \"Person, Test\", on: 2026-12-01}, bogus_key: 1}\n",
		[]want{{"[0].reviewed.by", "|by", mName}, {"[0].bogus_key", "|bogus_key", mUnknown}}, "Person, Test"})
	return append(rows, []failRow{
		{"unknown entry key", "9999-99-a-1: {bogus_key: 1}\n", []want{{"[0].bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"unknown reviewed key", "9999-99-a-1: {reviewed: {by: Test Person, on: 2026-12-01, bogus_key: 1}}\n",
			[]want{{"[0].reviewed.bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{`na: ""`, "9999-99-a-1: {na: \"\"}\n", []want{{"[0].na", "|na", mBlank}}, ""},
		{"na blank", "9999-99-a-1: {na: \" \"}\n", []want{{"[0].na", "|na", mBlank}}, ""},
		{"na not a string", "9999-99-a-1: {na: 5}\n", []want{{"[0].na", "na: |5", mNotString}}, ""},
		{"na null", "9999-99-a-1: {na: ~}\n", []want{{"[0].na", "na: |~", mNull}}, ""},
		{"reviewed missing by", "9999-99-a-1: {reviewed: {on: 2026-12-01}}\n", []want{{"[0].reviewed.by", "reviewed: |{", mRequired}}, ""},
		{"reviewed missing on", "9999-99-a-1: {reviewed: {by: Test Person}}\n", []want{{"[0].reviewed.on", "reviewed: |{", mRequired}}, ""},
		{"reviewed: {}", "9999-99-a-1: {reviewed: {}}\n",
			[]want{{"[0].reviewed.by", "reviewed: |{}", mRequired}, {"[0].reviewed.on", "reviewed: |{}", mRequired}}, ""},
		{"reviewed by blank", "9999-99-a-1: {reviewed: {by: \" \", on: 2026-12-01}}\n", []want{{"[0].reviewed.by", "|by", mBlank}}, ""},
		{"reviewed not a mapping", "9999-99-a-1: {reviewed: yes}\n", []want{{"[0].reviewed", "reviewed: |yes", mNotMapping}}, ""},
		{"a bad date", "9999-99-a-1: {reviewed: {by: Test Person, on: 2026-02-30}}\n",
			[]want{{"[0].reviewed.on", "on: |2026-02-30", mDate}}, "2026-02-30"},
		{"a duplicate anchor", signed + "9999-99-a-1: {}\n", []want{{"[1]", "|9999-99-a-1: {}", mTwice}}, ""},
		{"a bad anchor ID", signed + "9999.99(a): {}\n", []want{{"[1]", "|9999.99(a)", mAnchorID}}, "9999.99(a)"},
		{"a null entry", signed + "9999-99-a-2-i:\n", []want{{"[1]", "9999-99-a-2-i:|", "null; write {} for an empty entry"}}, ""},
		{"a tagged null entry", signed + "9999-99-a-2-i: !!null\n", []want{{"[1]", "9999-99-a-2-i: |!!null", mTag}}, ""},
		{"an entry not a mapping", signed + "9999-99-a-2-i: [a]\n", []want{{"[1]", "9999-99-a-2-i: |[a]", mNotMapping}}, ""},
		{"a sequence root", "- 9999-99-a-1\n", []want{{"", "@1:1", mNotMapping}}, ""},
		{"a zero-byte file", "", []want{{"", "@0:0", mEmpty}}, ""},
		{"a comment-only file", "# nothing\n", []want{{"", "@0:0", mEmpty}}, ""},
		{"a second document", signed + "---\n9999-99-a-2-i: {}\n", []want{{"", "@2:1", mSecond}}, ""},
		{"an alias", "9999-99-a-1: &e {}\n9999-99-a-2-i: *e\n", []want{{"[0]", "9999-99-a-1: |&e", mAnchor}, {"[1]", "9999-99-a-2-i: |*e", mAlias}}, ""},
		{"not valid YAML", "9999-99-a-1: {\n", []want{{"", "@1:0", mNotYAML}}, ""},
		{"na a zero-width space", "9999-99-a-1: {na: \"\\u200b\"}\n", []want{{"[0].na", "|na", mBlank}}, ""},
		{"reviewed by a soft hyphen", "9999-99-a-1: {reviewed: {by: \"\\u00ad\", on: 2026-12-01}}\n", []want{{"[0].reviewed.by", "|by", mBlank}}, ""},
		{"reviewed by empty", "9999-99-a-1: {reviewed: {by: \"\", on: 2026-12-01}}\n", []want{{"[0].reviewed.by", "|by", mBlank}}, ""},
		{"a byte order mark", "\uFEFF" + signed, []want{{"", "@1:1", mBOM}}, ""},
		{"UTF-16", utf16LE(signed), []want{{"", "@1:1", mNotUTF8}}, ""},
		{"a raw NEL", "9999-99-a-1: {na: \"alpha\u0085bravo\"}\n", []want{{"", "alpha|\u0085", mBreak}}, ""},
		{"na a Hangul filler", "9999-99-a-1: {na: \"\\u3164\"}\n", []want{{"[0].na", "|na", mBlank}}, ""},
		{"reviewed by a braille pattern blank", "9999-99-a-1: {reviewed: {by: \"\\u2800\", on: 2026-12-01}}\n",
			[]want{{"[0].reviewed.by", "|by", mBlank}}, ""},
	}...)
}

// TestInventoryValidate: an inventory built in Go is held to the schema
// ParseInventory holds a file to, so what a writer (inventory --init, plan
// step 14) builds and Validate accepts, ParseInventory accepts (B5).
func TestInventoryValidate(t *testing.T) {
	if err := (*registry.Inventory)(nil).Validate(); err == nil || err.Error() != "registry: nil inventory" {
		t.Errorf("nil.Validate() = %v", err)
	}
	for file, inv := range inventoryGoldens() {
		if err := inv.Validate(); err != nil {
			t.Errorf("%s: Validate = %v", file, err)
		}
	}
	p := func(path, msg string) registry.Problem { return registry.Problem{Path: path, Msg: msg} }
	signed := &registry.Signoff{By: "Test Person", On: "2026-12-01"}
	for _, tc := range []struct {
		name    string
		entries []registry.InventoryEntry
		want    []registry.Problem
	}{
		{"an empty anchor", []registry.InventoryEntry{{}}, []registry.Problem{p("[0]", mAnchorID)}},
		{"a bad anchor ID", []registry.InventoryEntry{{Anchor: "9999.99(a)"}}, []registry.Problem{p("[0]", mAnchorID)}},
		{"an anchor twice", []registry.InventoryEntry{{Anchor: a1}, {Anchor: a2i}, {Anchor: a1}}, []registry.Problem{p("[2]", mTwice)}},
		{"na blank", []registry.InventoryEntry{{Anchor: a1, NA: " \u200b"}}, []registry.Problem{p("[0].na", mBlank)}},
		{"na not UTF-8", []registry.InventoryEntry{{Anchor: a1, NA: "reason \xff"}}, []registry.Problem{p("[0].na", mUTF8)}},
		{"reviewed empty", []registry.InventoryEntry{{Anchor: a1, Reviewed: &registry.Signoff{}}},
			[]registry.Problem{p("[0].reviewed.by", mRequired), p("[0].reviewed.on", mRequired)}},
		{"reviewed by blank", []registry.InventoryEntry{{Anchor: a1, Reviewed: &registry.Signoff{By: "\u00ad", On: "2026-12-01"}}},
			[]registry.Problem{p("[0].reviewed.by", mBlank)}},
		{"reviewed on not a date", []registry.InventoryEntry{{Anchor: a1, Reviewed: &registry.Signoff{By: "Test Person", On: "2026-02-30"}}},
			[]registry.Problem{p("[0].reviewed.on", mDate)}},
		{"valid", []registry.InventoryEntry{{Anchor: a1, Reviewed: signed}, {Anchor: a2i, NA: "placeholder reason"}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := (&registry.Inventory{Entries: tc.entries}).Validate()
			if tc.want == nil {
				if err != nil {
					t.Fatalf("Validate = %v", err)
				}
				return
			}
			if got := schemaProblems(t, err); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("problems:%s\nwant:%s", showProblems(got), showProblems(tc.want))
			}
		})
	}
}

// TestTheNameRule: one rule for a person's name, verification.by and
// reviewed.by alike, in a file and in Go (round 2, item 1): a good name
// passes all four ways in; a bad one is refused all four ways, as not a
// name.
func TestTheNameRule(t *testing.T) {
	byRecord := func(by string) *registry.Record {
		r := valid()
		r.Verification = &registry.Verification{Level: registry.LevelTextVerified, By: by}
		return r
	}
	byInventory := func(by string) *registry.Inventory {
		return &registry.Inventory{Entries: []registry.InventoryEntry{{Anchor: a1, Reviewed: &registry.Signoff{By: by, On: "2026-12-01"}}}}
	}
	recordSrc := func(n aName) string { return withVerification(with(verified, "by: Test Person", "by: "+n.yaml)) }
	inventorySrc := func(n aName) string { return "9999-99-a-1: {reviewed: {by: " + n.yaml + ", on: 2026-12-01}}\n" }
	for _, n := range goodNames() {
		if _, err := registry.ParseRecord([]byte(recordSrc(n))); err != nil {
			t.Errorf("verification.by %s: ParseRecord = %v", n.name, err)
		}
		if err := registry.Validate(byRecord(n.s)); err != nil {
			t.Errorf("verification.by %s: Validate = %v", n.name, err)
		}
		if _, err := registry.ParseInventory([]byte(inventorySrc(n))); err != nil {
			t.Errorf("reviewed.by %s: ParseInventory = %v", n.name, err)
		}
		if err := byInventory(n.s).Validate(); err != nil {
			t.Errorf("reviewed.by %s: Validate = %v", n.name, err)
		}
	}
	for _, n := range badNames() {
		want := []registry.Problem{{Path: "verification.by", Msg: mName}}
		if got := schemaProblems(t, registry.Validate(byRecord(n.s))); !reflect.DeepEqual(got, want) {
			t.Errorf("verification.by %s: Validate:%s", n.name, showProblems(got))
		}
		want = []registry.Problem{{Path: "[0].reviewed.by", Msg: mName}}
		if got := schemaProblems(t, byInventory(n.s).Validate()); !reflect.DeepEqual(got, want) {
			t.Errorf("reviewed.by %s: Validate:%s", n.name, showProblems(got))
		}
	}
}

func TestParseInventoryRefuses(t *testing.T) {
	for _, row := range inventoryRows() {
		t.Run(row.name, func(t *testing.T) {
			inv, err := registry.ParseInventory([]byte(row.src))
			if inv != nil || err == nil {
				t.Fatalf("ParseInventory = %+v, %v", inv, err)
			}
			got := schemaProblems(t, err)
			if exp := problems(t, row.src, row.want); !reflect.DeepEqual(got, exp) {
				t.Errorf("problems:%s\nwant:%s\nsource:\n%s", showProblems(got), showProblems(exp), row.src)
			}
			for _, p := range got {
				if row.bad != "" && strings.Contains(p.Msg, row.bad) {
					t.Errorf("message %q repeats %q", p.Msg, row.bad)
				}
			}
		})
	}
}
