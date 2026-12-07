package registry

import (
	"errors"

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

// Validate checks an inventory built in Go against the schema a file is
// held to (spec "Inventory"; ADR 0020), so whatever a writer builds and
// Validate accepts (inventory --init, plan step 14), ParseInventory
// accepts: each anchor an anchor ID, given once; an na reason, when there,
// a label (freeText); a sign-off with its by and on. It returns nil, a
// *SchemaError, or for a nil inventory an error of its own. ParseInventory
// calls it.
func (inv *Inventory) Validate() error {
	if inv == nil {
		return errors.New("registry: nil inventory")
	}
	return schemaError(validateInventory(inv))
}

func validateInventory(inv *Inventory) []Problem {
	c := &checker{}
	seen := make(map[AnchorID]bool, len(inv.Entries))
	for i, e := range inv.Entries {
		p := index("", i)
		switch {
		case !anchorIDForm.MatchString(string(e.Anchor)):
			c.add(p, msgAnchorID)
		case seen[e.Anchor]:
			c.add(p, msgTwice)
		}
		seen[e.Anchor] = true
		c.label(p+".na", e.NA, ruleLabel, issue{})
		if s := e.Reviewed; s != nil {
			c.label(p+".reviewed.by", s.By, ruleName, msgRequired)
			if s.On == "" {
				c.add(p+".reviewed.on", msgRequired)
			} else if !validDate(s.On) {
				c.add(p+".reviewed.on", msgDate)
			}
		}
	}
	return c.ps
}

var msgNullEntry = problem("S21", "null; write {} for an empty entry")

// ParseInventory reads one inventory file's bytes: a mapping of anchor ID
// to entry, where an entry is a mapping holding only na and reviewed,
// possibly {} (what `inventory --init` writes). {} as a whole file is an
// empty inventory; a file with no document is refused, as a record's is.
// As ParseRecord does, it decodes first and validates only what decodes
// cleanly; each phase's problems are all reported, sorted by line, column
// and path. An entry's path is its index in the file ("[3].reviewed.by"),
// never its anchor.
func ParseInventory(data []byte) (*Inventory, error) {
	root, ps := document(data)
	if ps != nil {
		return nil, schemaError(ps)
	}
	d := newDecoder()
	inv := &Inventory{}
	if d.mapping("", root) {
		d.pairs("", root, false, func(path string, k, v *yaml.Node) {
			a, _ := d.form(path, k, anchorIDForm.MatchString, msgAnchorID)
			if v.Kind == yaml.ScalarNode && v.ShortTag() == "!!null" && v.Style&yaml.TaggedStyle == 0 {
				d.add(path, v, msgNullEntry)
				return
			}
			e := d.entry(path, v)
			e.Anchor = AnchorID(a)
			inv.Entries = append(inv.Entries, e)
		})
	}
	if len(d.problems) > 0 {
		return nil, schemaError(d.problems)
	}
	ps = validateInventory(inv)
	for i := range ps {
		ps[i].Line, ps[i].Column = d.place(ps[i].Path)
	}
	if err := schemaError(ps); err != nil {
		return nil, err
	}
	return inv, nil
}

func (d *decoder) entry(path string, n *yaml.Node) InventoryEntry {
	var e InventoryEntry
	d.object(path, n, d.entryFields(&e), nil)
	return e
}

func (d *decoder) entryFields(e *InventoryEntry) []field {
	return []field{
		{"na", func(p string, v *yaml.Node) { e.NA = d.label(p, v, ruleLabel) }},
		{"reviewed", func(p string, v *yaml.Node) {
			s := &Signoff{}
			d.object(p, v, d.signoffFields(s), nil)
			e.Reviewed = s
		}},
	}
}

func (d *decoder) signoffFields(s *Signoff) []field {
	return []field{
		{"by", func(p string, v *yaml.Node) { s.By = d.label(p, v, ruleName) }},
		{"on", func(p string, v *yaml.Node) { s.On = d.date(p, v) }},
	}
}
