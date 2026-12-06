package registry

import (
	"go.yaml.in/yaml/v3"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// Inventory is one inventory file (spec "Inventory"; R3): an entry per
// anchor, in file order, each anchor once. Which file an anchor belongs in,
// and whether every operative anchor has an entry, are C6's (plan step 13)
// and `inventory --init`'s (plan step 14).
type Inventory struct{ Entries []InventoryEntry }

// InventoryEntry is one anchor's entry. Records are derived from cites, so
// it carries only an na reason and a sign-off.
type InventoryEntry struct {
	Anchor   AnchorID
	NA       string   // the na reason; "" is not na; when present, not blank
	Reviewed *Signoff // nil until a person signs off, which C6 --complete reports
}

// Signoff is a person's sign-off that every duty in the anchor has a record
// or an na with a reason (R3).
type Signoff struct {
	By string    // required, not blank
	On meta.Date // required
}

// Entry returns a's entry, if inv has one.
func (inv *Inventory) Entry(a AnchorID) (InventoryEntry, bool) {
	for _, e := range inv.Entries {
		if e.Anchor == a {
			return e, true
		}
	}
	return InventoryEntry{}, false
}

// Validate is a stub until fix round 1's green commit.
func (inv *Inventory) Validate() error { return nil }

const msgNullEntry = "null; write {} for an empty entry"

// ParseInventory reads one inventory file's bytes: a mapping of anchor ID
// to entry, where an entry is a mapping holding only na and reviewed,
// possibly {} (what `inventory --init` writes). {} as a whole file is an
// empty inventory; a file with no document is refused, as a record's is.
// Every problem is reported, sorted by line, column and path. An entry's
// path is its index in the file ("[3].reviewed.by"), never its anchor.
func ParseInventory(data []byte) (*Inventory, error) {
	root, ps := document(data)
	if ps != nil {
		return nil, schemaError(ps)
	}
	d := newDecoder()
	inv := &Inventory{}
	if d.mapping("", root) {
		d.pairs("", root, byIndex(""), func(path string, k, v *yaml.Node) {
			a, ok := d.form(path, k, anchorIDForm.MatchString, msgAnchorID)
			if v.Kind == yaml.ScalarNode && v.ShortTag() == "!!null" && v.Style&yaml.TaggedStyle == 0 {
				d.add(path, v, msgNullEntry)
				return
			}
			e := d.entry(path, v)
			e.Anchor = AnchorID(a)
			if ok {
				inv.Entries = append(inv.Entries, e)
			}
		})
	}
	if err := schemaError(d.problems); err != nil {
		return nil, err
	}
	return inv, nil
}

func (d *decoder) entry(path string, n *yaml.Node) InventoryEntry {
	var e InventoryEntry
	d.object(path, n, []field{
		{"na", func(p string, v *yaml.Node) { e.NA = d.nonBlank(p, v) }},
		{"reviewed", func(p string, v *yaml.Node) { e.Reviewed = d.signoff(p, v) }},
	}, nil)
	return e
}

// signoff decodes reviewed: by and on, both required.
func (d *decoder) signoff(path string, n *yaml.Node) *Signoff {
	s := &Signoff{}
	has := map[string]bool{}
	d.object(path, n, []field{
		{"by", func(p string, v *yaml.Node) { s.By, has["by"] = d.nonBlank(p, v), true }},
		{"on", func(p string, v *yaml.Node) { s.On, has["on"] = d.date(p, v), true }},
	}, nil)
	if pos, isMapping := d.mappings[path]; isMapping {
		for _, k := range []string{"by", "on"} {
			if !has[k] {
				d.addAt(child(path, k), pos, msgRequired)
			}
		}
	}
	return s
}

// nonBlank is free text that, when present, is not blank; a blank one is
// reported at its key.
func (d *decoder) nonBlank(path string, n *yaml.Node) string {
	before := len(d.problems)
	s := d.text(path, n)
	if len(d.problems) == before && isBlank(s) {
		d.addAt(path, d.keys[path], msgBlank)
	}
	return s
}
