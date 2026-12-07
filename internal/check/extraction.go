package check

import (
	"strconv"

	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

// extraction is C6 extraction (ADR 0023, decision 5), under --staging
// only: stage 02 is complete. units.yaml is there and in the schema (U05)
// and holds its invariants (internal/units' Layout.Check: U01 to U04,
// which wait while L0 refuses, as C6 hashes says); the manifest is there
// and in the schema (M01); each unit has one line (M02), and each line a
// unit (M03); a staged record not written by hand is listed (M04); no ID
// is listed twice (M05). A manifest's schema problems stand alone: the
// rules across files wait for it. Every line is in the closed form: a
// manifest lists staged IDs and unplaced codes, so a line about it names
// an index, a key, or a unit's or anchor's ID, never a value.
func extraction(s *Snapshot, c *corpusData) []Violation {
	var out []Violation
	add := func(path, field, code string) { out = append(out, violation(unitsCodes[code], path, field, "")) }
	read := func(p string) ([]byte, bool) {
		e, ok := s.manifests[p]
		return e.body, ok && e.kind == regular && e.err == nil
	}
	var entries []units.Entry
	b, ok := read(unitsFile)
	var ps []units.Problem
	if ok {
		entries, ps = units.ParseUnits(b)
	} else {
		ps = []units.Problem{{Field: registry.Document, Code: "U05"}}
	}
	for _, p := range ps {
		add(unitsFile, p.Field, p.Code)
	}
	unitsOK := ps == nil
	var layout *units.Layout
	if unitsOK {
		if l, err := units.NewLayout(c.ix); err == nil {
			layout = l
			for _, p := range l.Check(entries) {
				add(unitsFile, p.Field, p.Code)
			}
		}
	}
	var lines []units.Line
	b, ok = read(extractedLog)
	if ok {
		lines, ps = units.ParseManifest(b)
	} else {
		ps = []units.Problem{{Field: registry.Document, Code: "M01"}}
	}
	for _, p := range ps {
		add(extractedLog, p.Field, p.Code)
	}
	if ps != nil {
		return out
	}
	if unitsOK {
		lined := map[string]bool{}
		for i, l := range lines {
			if lined[l.Unit] || !listed(entries, l.Unit) {
				add(extractedLog, "["+strconv.Itoa(i)+"]", "M03")
			}
			lined[l.Unit] = true
		}
		if layout != nil {
			for _, e := range entries {
				if _, err := layout.Unit(e.Unit); err == nil && !lined[e.Unit] {
					add(extractedLog, e.Unit, "M02")
				}
			}
		}
	}
	ids := map[registry.ID]bool{}
	for i, l := range lines {
		for j, id := range l.IDs {
			if ids[id] {
				add(extractedLog, "["+strconv.Itoa(i)+"].ids["+strconv.Itoa(j)+"]", "M05")
			}
			ids[id] = true
		}
	}
	for _, rec := range c.staged {
		if rec.r != nil && rec.r.PromptVersion != "" && rec.r.PromptVersion != "manual" && !ids[rec.id] {
			add(rec.path, "", "M04")
		}
	}
	return out
}

// listed reports whether es lists unit.
func listed(es []units.Entry, unit string) bool {
	for _, e := range es {
		if e.Unit == unit {
			return true
		}
	}
	return false
}
