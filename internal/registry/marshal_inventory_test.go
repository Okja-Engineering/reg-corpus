// Tests for MarshalInventory (plan step 14; ADR 0022, decisions 1 and 4,
// M1): the bytes `inventory --init` writes, and the invariant that holds
// for every inventory Validate accepts: ParseInventory reads its output back
// as the same inventory, entry for entry, in order.
package registry_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// TestMarshalInventoryForms pins the bytes of the three forms a person
// reads: no entries, the --init form (an empty entry per anchor, in the
// order given) and signed entries, one line each.
func TestMarshalInventoryForms(t *testing.T) {
	g := inventoryGoldens()
	for _, tc := range []struct {
		name string
		inv  *registry.Inventory
		want string
	}{
		{"empty", g["empty.yaml"], "{}\n"},
		{"the --init form", g["init.yaml"], "9999-99-a-2-i: {}\n9999-99-a-1: {}\n9999-99-a-interp-1: {}\n"},
		{"signed", g["signed.yaml"], "" +
			"9999-99-a-1: {reviewed: {by: Test Person, on: \"2026-12-01\"}}\n" +
			"9999-99-a-2-i: {na: placeholder reason one, reviewed: {by: Test Person, on: \"2026-12-02\"}}\n" +
			"9999-99-a-interp-1: {na: placeholder reason two}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := registry.MarshalInventory(tc.inv)
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", b, tc.want)
			}
			back, err := registry.ParseInventory(b)
			if err != nil {
				t.Fatalf("ParseInventory: %v", err)
			}
			if !reflect.DeepEqual(back, tc.inv) {
				t.Errorf("reads back as %#v, want %#v", back, tc.inv)
			}
		})
	}
}

// TestMarshalInventoryRoundTrips: every inventory golden, and inventories
// whose strings YAML would read as another type or a comment, read back
// equal; the output is UTF-8 with no byte order mark and ends in one LF.
func TestMarshalInventoryRoundTrips(t *testing.T) {
	invs := []*registry.Inventory{}
	for _, inv := range inventoryGoldens() {
		invs = append(invs, inv)
	}
	signed := &registry.Signoff{By: "Test Person", On: "2026-12-01"}
	for _, na := range []string{"true", "1", "2026-01-01", "null", "~", "a: b # c", "- x", "'quoted'", "\"dq\"", " leading", "trailing ", "tab\there", "{x}", "[y]", "& * ! | > % @ `"} {
		invs = append(invs, &registry.Inventory{Entries: []registry.InventoryEntry{{Anchor: a1, NA: na, Reviewed: signed}}})
	}
	for _, inv := range invs {
		b, err := registry.MarshalInventory(inv)
		if err != nil {
			t.Fatalf("%#v: %v", inv, err)
		}
		if bytes.HasPrefix(b, []byte("\xef\xbb\xbf")) || !bytes.HasSuffix(b, []byte("\n")) || bytes.HasSuffix(b, []byte("\n\n")) {
			t.Errorf("%q: a BOM, or not one final LF", b)
		}
		back, err := registry.ParseInventory(b)
		if err != nil {
			t.Fatalf("ParseInventory(%q): %v", b, err)
		}
		if !reflect.DeepEqual(back, inv) {
			t.Errorf("%q reads back as %#v, want %#v", b, back, inv)
		}
	}
}

// TestMarshalInventoryEscapesBreaks (M1): an na holding NEL, LS or PS is
// written double-quoted, the character escaped (\N, \L, \P), never raw,
// and reads back as written.
func TestMarshalInventoryEscapesBreaks(t *testing.T) {
	for r, esc := range map[rune]string{'\u0085': `\N`, '\u2028': `\L`, '\u2029': `\P`} {
		inv := &registry.Inventory{Entries: []registry.InventoryEntry{{Anchor: a1, NA: "placeholder" + string(r) + "reason"}}}
		b, err := registry.MarshalInventory(inv)
		if err != nil {
			t.Fatal(err)
		}
		if strings.ContainsRune(string(b), r) || !strings.Contains(string(b), `"placeholder`+esc+`reason"`) {
			t.Errorf("%U: %q, want it double-quoted as %s", r, b, esc)
		}
		back, err := registry.ParseInventory(b)
		if err != nil || !reflect.DeepEqual(back, inv) {
			t.Errorf("%U: reads back as %#v, %v", r, back, err)
		}
	}
}

// TestMarshalInventoryRefuses: what Validate refuses has no bytes, with
// Validate's error.
func TestMarshalInventoryRefuses(t *testing.T) {
	if b, err := registry.MarshalInventory(nil); err == nil || b != nil {
		t.Errorf("nil: %q, %v", b, err)
	}
	for name, entries := range map[string][]registry.InventoryEntry{
		"a bad anchor ID":  {{Anchor: "9999.99(a)"}},
		"an anchor twice":  {{Anchor: a1}, {Anchor: a1}},
		"na blank":         {{Anchor: a1, NA: " "}},
		"by blank":         {{Anchor: a1, Reviewed: &registry.Signoff{By: " ", On: "2026-12-01"}}},
		"on missing":       {{Anchor: a1, Reviewed: &registry.Signoff{By: "Test Person"}}},
		"na not UTF-8":     {{Anchor: a1, NA: "reason \xff"}},
		"by not of a name": {{Anchor: a1, Reviewed: &registry.Signoff{By: "Test, Person", On: "2026-12-01"}}},
	} {
		inv := &registry.Inventory{Entries: entries}
		want := inv.Validate()
		b, err := registry.MarshalInventory(inv)
		if want == nil || err == nil || err.Error() != want.Error() || b != nil {
			t.Errorf("%s: %q, %v; want no bytes and %v", name, b, err, want)
		}
	}
}
