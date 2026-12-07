package check

// leadIns is C6 lead-ins (ADR 0021, decision 9): every anchor a record
// that parses cites has each of its conditional-lead-in ancestors cited by
// the record too; else one L01 line for the anchor, at the first path
// citing it. An anchor that doesn't resolve is skipped (C6 quotes or C6
// hashes says why).
func leadIns(c *corpusData, recs []*record) []Violation {
	var out []Violation
	for _, rec := range recs {
		if rec.r == nil {
			continue
		}
		cited := map[string]bool{}
		all := rec.r.Anchors()
		for _, a := range all {
			cited[string(a)] = true
		}
		at := citePaths(rec.r)
		for _, a := range all {
			res, err := c.ix.Resolve(string(a))
			if err != nil {
				continue
			}
			for _, l := range res.LeadIns {
				if !cited[l] {
					out = append(out, violation(lLeadIn, rec.path, at[a], ""))
					break
				}
			}
		}
	}
	return out
}
