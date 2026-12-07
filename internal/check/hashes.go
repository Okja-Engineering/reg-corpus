package check

import (
	"maps"
	"slices"
)

// hashesL0 is C6 hashes on L0 (ADR 0021, decision 6): one H04 line per
// source the index refuses, at its directory, its text the refusal as
// regcorpus text prints it; and one H05 line per entry a tree's copy of
// sources/ refused.
func hashesL0(s *Snapshot, c *corpusData) []Violation {
	out := slices.Clone(s.copyErrs)
	for _, r := range c.ix.Refused() {
		out = append(out, violation(hL0, r.Dir, "", r.Err.Error()))
	}
	return out
}

// hashesRecords is C6 hashes on each registry record that parses and has
// source_hashes (one without is registry-state's G02): each anchor it
// cites has an entry (H01) equal to the anchor's sha256 (H02), at the
// first path citing it; and it has no entry for an anchor it doesn't cite
// (one H03 line). An anchor that doesn't resolve is skipped (C6 quotes or
// C6 hashes on L0 says why).
func hashesRecords(_ *Snapshot, c *corpusData) []Violation {
	var out []Violation
	for _, rec := range c.records {
		if rec.r == nil || rec.r.Verification == nil || len(rec.r.Verification.SourceHashes) == 0 {
			continue
		}
		hs := rec.r.Verification.SourceHashes
		at := citePaths(rec.r)
		all := rec.r.Anchors()
		for _, a := range all {
			res, err := c.ix.Resolve(string(a))
			if err != nil {
				continue
			}
			switch h, ok := hs[a]; {
			case !ok:
				out = append(out, violation(hNoEntry, rec.path, at[a], ""))
			case string(h) != res.Node.SHA256:
				out = append(out, violation(hStale, rec.path, at[a], ""))
			}
		}
		for _, a := range slices.Sorted(maps.Keys(hs)) {
			if !slices.Contains(all, a) {
				out = append(out, violation(hExtra, rec.path, "verification.source_hashes", ""))
				break
			}
		}
	}
	return out
}

// sortedKeys is m's keys, sorted.
func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }
