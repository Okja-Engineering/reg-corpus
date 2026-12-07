package registry

import (
	"slices"
	"strings"
)

// promptManual is a record a person wrote (R2a).
const promptManual PromptVersion = "manual"

// BlindSample draws the blind sample from the proposal set rs (stage 03;
// ADR 0022, decision 6): the ceil(10%) of its IDs with the lowest sha256
// of the ID string (UTF-8, no newline), ascending by it, as a Sample with
// SetSize, N, the number of IDs drawn from, and IDs; its By and On are left
// for verify, which writes it once, through Sample.Format, on its first
// run (plan step 19). A record written by hand (prompt_version: manual) is
// no proposal: it is neither drawn nor counted (the cross-ruling from plan
// steps 16 and 19). Each ID counts once, whatever its order or repeats in
// rs; a nil record is skipped. Nothing else draws the sample: show, C6 and
// later verify runs read it from verify.log's sample line.
func BlindSample(rs []*Record) Sample {
	seen := map[ID]bool{}
	var ids []ID
	for _, r := range rs {
		if r == nil || r.PromptVersion == promptManual || seen[r.ID] {
			continue
		}
		seen[r.ID] = true
		ids = append(ids, r.ID)
	}
	slices.SortFunc(ids, func(a, b ID) int { return strings.Compare(idSHA256(a), idSHA256(b)) })
	n := (len(ids) + 9) / 10
	return Sample{SetSize: len(ids), IDs: ids[:n:n]}
}
