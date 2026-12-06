package check

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// cited is every anchor a cited field of an active registry record cites
// (R3: day_type_cite is no cited field).
func cited(c *corpusData) map[string]bool {
	out := map[string]bool{}
	for _, rec := range c.records {
		if rec.r == nil || rec.r.Status != registry.StatusActive {
			continue
		}
		for _, x := range rec.r.CitedFields() {
			for _, a := range x.Cite {
				out[string(a)] = true
			}
		}
	}
	return out
}

// sectionCoverage is one inventoried section's anchors as --complete judges
// them.
type sectionCoverage struct {
	name, file string
	ops        []string // its operative anchors, then its comments'
	refused    string   // what refuses, so nothing is judged: "L0" (it or its comments) or "its inventory file"; "" if nothing
	inv        *registry.Inventory
	missing    bool // nothing is at its inventory file's path
}

func sections(s *Snapshot, c *corpusData) []sectionCoverage {
	var out []sectionCoverage
	for _, name := range c.ix.Inventoried() {
		sc := sectionCoverage{name: name, file: registry.InventoryPath(name)}
		ops, err := c.ix.Operative(name)
		sc.ops = ops
		sc.inv, sc.missing = inventoryAt(s, c, sc.file)
		switch {
		case err != nil:
			sc.refused = "L0"
		case sc.inv == nil && !sc.missing:
			sc.refused = "its inventory file"
		}
		out = append(out, sc)
	}
	return out
}

// inventoryAt is what --complete reads at inventory path p: the inventory,
// when p is a regular file that can be read and parses; else missing, when
// nothing is at p and every directory on its way that is there is a real
// one that could be listed (nothing hides a file there); else neither: an
// entry is there that can't be used, which another line names (G12, G15,
// G17, or the file's C6 schema lines).
func inventoryAt(s *Snapshot, c *corpusData, p string) (inv *registry.Inventory, missing bool) {
	for d := path.Dir(p); d != "."; d = path.Dir(d) {
		if e, ok := s.registry[d]; ok && (e.kind != directory || e.err != nil) {
			return nil, false
		}
	}
	if _, ok := s.registry[p]; !ok {
		return nil, true
	}
	if f := c.inventories[p]; f != nil {
		return f.inv, false
	}
	return nil, false
}

// coverage is C6 coverage and C6 reviewed (ADR 0021, decision 13), at each
// inventoried section's inventory file, by anchor ID: each operative
// anchor of the section and its comments is cited by an active record or
// na (K01); has an entry (K02) that is reviewed (K03). A missing file is
// one K04 line, its anchors not cited each K01. While L0 refuses the
// section or its comments, or its inventory file is there but can't be
// used, nothing is judged: one K05 line under each rule.
func coverage(s *Snapshot, c *corpusData) []Violation {
	var cov, rev []Violation
	in := cited(c)
	for _, sc := range sections(s, c) {
		if sc.refused != "" {
			cov = append(cov, violation(kRefused, sc.file, "", ""))
			rev = append(rev, violation(kRefusedRv, sc.file, "", ""))
			continue
		}
		if sc.missing {
			rev = append(rev, violation(kNoFile, sc.file, "", ""))
		}
		for _, id := range sc.ops {
			var e registry.InventoryEntry
			ok := false
			if sc.inv != nil {
				e, ok = sc.inv.Entry(registry.AnchorID(id))
			}
			if !in[id] && e.NA == "" {
				cov = append(cov, violation(kNeither, sc.file, id, ""))
			}
			switch {
			case sc.inv == nil:
			case !ok:
				rev = append(rev, violation(kNoEntry, sc.file, id, ""))
			case e.Reviewed == nil:
				rev = append(rev, violation(kUnseen, sc.file, id, ""))
			}
		}
	}
	return append(cov, rev...)
}

// topics is C6 topics until plan step 20: one line saying it isn't built,
// so --complete can't pass yet (ADR 0021, decision 16).
func topics(_ *Snapshot, _ *corpusData) []Violation {
	return []Violation{violation(tNotBuilt, topicsFile, "", "")}
}

// report is --complete's report (ADR 0021, decision 13), three lines: the
// operative anchors and how they are covered and reviewed; the registry's
// records, their levels and their verify.log lines; and the blind
// re-derive disagreement rate.
func (s *Snapshot) report() []string {
	c := s.parsed
	return []string{anchorsReport(s, c), recordsReport(c), rateReport(c)}
}

func anchorsReport(s *Snapshot, c *corpusData) string {
	in := cited(c)
	var parts []string
	total, nCited, nNA, neither, reviewed := 0, 0, 0, 0, 0
	for _, sc := range sections(s, c) {
		if sc.refused != "" {
			return "operative anchors: not computed (" + sc.name + " refuses: " + sc.refused + ")"
		}
		comments := 0
		for _, id := range sc.ops {
			if slices.Contains(strings.Split(id, "-"), "interp") {
				comments++
			}
			var e registry.InventoryEntry
			if sc.inv != nil {
				e, _ = sc.inv.Entry(registry.AnchorID(id))
			}
			switch {
			case in[id]:
				nCited++
			case e.NA != "":
				nNA++
			default:
				neither++
			}
			if e.Reviewed != nil {
				reviewed++
			}
		}
		total += len(sc.ops)
		parts = append(parts, fmt.Sprintf("%s: %d, comments: %d", sc.name, len(sc.ops)-comments, comments))
	}
	return fmt.Sprintf("operative anchors: %d (%s); cited %d, na %d, neither %d; reviewed %d",
		total, strings.Join(parts, "; "), nCited, nNA, neither, reviewed)
}

func recordsReport(c *corpusData) string {
	active, verified, matched := 0, 0, 0
	for _, rec := range c.records {
		if rec.err == nil {
			if _, ok := logMatch(c, rec); ok {
				matched++
			}
		}
		if rec.r == nil {
			continue
		}
		if rec.r.Status == registry.StatusActive {
			active++
		}
		if rec.r.Verification.Level.AtLeast(registry.LevelTextVerified) {
			verified++
		}
	}
	return fmt.Sprintf("registry records: %d (active %d); at text-verified or above %d; with a matching verify.log line %d",
		len(c.records), active, verified, matched)
}

// rateReport is the blind re-derive disagreement rate (ADR 0021, decision
// 13): over the sample IDs whose first blind_rederive line says agree or
// disagree, those whose first one says disagree; sample IDs with no blind
// line yet, and those whose first says not_blind, counted apart.
func rateReport(c *corpusData) string {
	const head = "blind re-derive disagreement rate: "
	switch {
	case c.logErr != nil || c.log.State == registry.SampleMalformed:
		return head + "not computed (registry/verify.log doesn't parse)"
	case c.log.State == registry.SampleNone:
		return head + "no sample line (stage 03 has not started)"
	}
	first := map[registry.ID]registry.Verdict{}
	for _, l := range c.log.Lines {
		if _, ok := first[l.ID]; !ok && l.Method == registry.MethodBlindRederive {
			first[l.ID] = l.Verdict
		}
	}
	disagree, judged, none, notBlind := 0, 0, 0, 0
	for _, id := range c.log.Sample.IDs {
		switch v, ok := first[id]; {
		case !ok:
			none++
		case v == registry.VerdictNotBlind:
			notBlind++
		default:
			judged++
			if v == registry.VerdictDisagree {
				disagree++
			}
		}
	}
	rate := fmt.Sprintf("%d of %d", disagree, judged)
	if judged > 0 {
		rate += fmt.Sprintf(" (%.1f%%)", 100*float64(disagree)/float64(judged))
	}
	return fmt.Sprintf("%s%s; sample IDs with no blind line yet: %d; not_blind: %d", head, rate, none, notBlind)
}
