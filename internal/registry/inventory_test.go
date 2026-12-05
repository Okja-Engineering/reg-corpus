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

func TestParseInventoryRefuses(t *testing.T) {
	const signed = "9999-99-a-1: {reviewed: {by: Test Person, on: 2026-12-01}}\n"
	for _, row := range []failRow{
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
		{"an entry not a mapping", signed + "9999-99-a-2-i: [a]\n", []want{{"[1]", "9999-99-a-2-i: |[a]", mNotMapping}}, ""},
		{"a sequence root", "- 9999-99-a-1\n", []want{{"", "@1:1", mNotMapping}}, ""},
		{"a zero-byte file", "", []want{{"", "@0:0", mEmpty}}, ""},
		{"a comment-only file", "# nothing\n", []want{{"", "@0:0", mEmpty}}, ""},
		{"a second document", signed + "---\n9999-99-a-2-i: {}\n", []want{{"", "@2:1", mSecond}}, ""},
		{"an alias", "9999-99-a-1: &e {}\n9999-99-a-2-i: *e\n", []want{{"[0]", "9999-99-a-1: |&e", mAnchor}, {"[1]", "9999-99-a-2-i: |*e", mAlias}}, ""},
		{"not valid YAML", "9999-99-a-1: {\n", []want{{"", "@2:0", mNotYAML}}, ""},
	} {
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
