package check

import (
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// target is what a reference can name: a record file, of a kind when it
// parses.
type target func(id registry.ID) (*record, bool)

// references checks the record IDs rec names (C6 references): an
// applies_to entry names a record (X01) that is no anchor rule (X02); a
// superseded_by entry names a record (X03); a superseded record names its
// successor (X04). A record that fails the schema counts as existing, of
// no known kind.
func references(rec *record, find target) []Violation {
	var out []Violation
	r := rec.r
	if a, ok := r.Body.(*registry.AnchorRule); ok {
		for i, id := range a.AppliesTo {
			p := "applies_to[" + strconv.Itoa(i) + "]"
			switch t, ok := find(id); {
			case !ok:
				out = append(out, violation(xNoRecord, rec.path, p, ""))
			case t.r != nil && t.r.Kind() == registry.KindAnchorRule:
				out = append(out, violation(xAnchorRule, rec.path, p, ""))
			}
		}
	}
	for i, id := range r.SupersededBy {
		if _, ok := find(id); !ok {
			out = append(out, violation(xNoSuper, rec.path, "superseded_by["+strconv.Itoa(i)+"]", ""))
		}
	}
	if r.Status == registry.StatusSuperseded && len(r.SupersededBy) == 0 {
		out = append(out, violation(xSuperseded, rec.path, "superseded_by", ""))
	}
	return out
}

// stem is X05: a record's id is the ID its file's name holds.
func stem(rec *record) []Violation {
	if rec.r != nil && rec.r.ID != rec.id {
		return []Violation{violation(xStem, rec.path, "id", "")}
	}
	return nil
}

// referencesRegistry is C6 references on registry records, which name
// registry records only.
func referencesRegistry(_ *Snapshot, c *corpusData) []Violation {
	var out []Violation
	find := func(id registry.ID) (*record, bool) { t, ok := c.byID[id]; return t, ok }
	for _, rec := range c.records {
		out = append(out, stem(rec)...)
		if rec.r != nil {
			out = append(out, references(rec, find)...)
		}
	}
	return out
}

// stagedStem is X05 on staged records, in both modes.
func stagedStem(_ *Snapshot, c *corpusData) []Violation {
	var out []Violation
	for _, rec := range c.staged {
		out = append(out, stem(rec)...)
	}
	return out
}

// referencesStaged is, under --staging, C6 references on staged records,
// which name a staged or a registry record.
func referencesStaged(_ *Snapshot, c *corpusData) []Violation {
	var out []Violation
	find := func(id registry.ID) (*record, bool) {
		if t, ok := c.stagedByID[id]; ok {
			return t, true
		}
		t, ok := c.byID[id]
		return t, ok
	}
	for _, rec := range c.staged {
		if rec.r != nil {
			out = append(out, references(rec, find)...)
		}
	}
	return out
}

// referencesInventory is C6 references on the inventory (ADR 0021,
// decision 15): every inventory file is at the registry.InventoryPath of
// an inventoried section (X07), and each of its entries names an operative
// anchor of that section or its comments (X06, by the anchor's ID). While
// the section refuses, its entries aren't judged (C6 hashes says why).
func referencesInventory(s *Snapshot, c *corpusData) []Violation {
	var out []Violation
	sections := map[string]string{}
	for _, name := range c.ix.Inventoried() {
		sections[registry.InventoryPath(name)] = name
	}
	for _, p := range sortedKeys(s.registry) {
		if e := s.registry[p]; e.kind != regular || path.Dir(p) != inventoryDir || !strings.HasSuffix(p, ".yaml") {
			continue
		}
		name, ok := sections[p]
		if !ok {
			out = append(out, violation(xInventory, p, "", ""))
			continue
		}
		f := c.inventories[p]
		if f == nil || f.inv == nil {
			continue
		}
		ops, err := c.ix.Operative(name)
		if err != nil {
			continue
		}
		for _, e := range f.inv.Entries {
			if !slices.Contains(ops, string(e.Anchor)) {
				out = append(out, violation(xOperative, p, string(e.Anchor), ""))
			}
		}
	}
	return out
}

// duplicates is C6 duplicates (ADR 0021, decision 14), under --staging:
// staged obligations that parse, whose action has a cite and a quote,
// grouped by the action's cite set (Cited.CiteKey) and normalized quote;
// each member of a group of two or more is a D01 line at its action.
func duplicates(_ *Snapshot, c *corpusData) []Violation {
	groups := map[string][]*record{}
	var keys []string
	for _, rec := range c.staged {
		if rec.r == nil {
			continue
		}
		o, ok := rec.r.Body.(*registry.Obligation)
		if !ok || o.Action == nil || len(o.Action.Cite) == 0 || o.Action.Text == "" {
			continue
		}
		q, err := anchors.Normalize(o.Action.Text)
		if err != nil {
			continue
		}
		k := o.Action.CiteKey() + "\x00" + q
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], rec)
	}
	var out []Violation
	for _, k := range keys {
		if g := groups[k]; len(g) > 1 {
			for _, rec := range g {
				out = append(out, violation(dDuplicate, rec.path, "action", ""))
			}
		}
	}
	return out
}
