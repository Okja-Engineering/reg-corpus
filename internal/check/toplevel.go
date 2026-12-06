package check

import (
	"strings"

	"golang.org/x/text/cases"
)

// The top-level names the corpus's readers read by name.
var topNames = []string{registryDir, stagingDir, sourcesName}

// fold is Unicode full case folding, which a case-insensitive filesystem
// approximates (APFS reads "ﬆaging" as staging).
var fold = cases.Fold()

// topLevel is the top-level name rule (ADR 0021, decision 3), in every
// mode: a name that isn't exactly registry, staging or sources but equals
// one of them ignoring ASCII case or under full case folding is G13; any
// other name that isn't ASCII is G11. One line per name.
func topLevel(s *Snapshot, _ *corpusData) []Violation {
	var out []Violation
	for _, t := range s.top {
		folds := false
		for _, n := range topNames {
			if t.name != n && (strings.EqualFold(t.name, n) || fold.String(t.name) == n) {
				folds = true
			}
		}
		switch {
		case folds:
			out = append(out, violation(gFolds, t.name, "", ""))
		case !isASCII(t.name):
			out = append(out, violation(gASCII, t.name, "", ""))
		}
	}
	return out
}
