package check

import (
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// realDirs is, under --staging, the real-directory rule on registry/ and
// registry/records/ (ADR 0021, decision 2), whose records the references
// rule reads: each, when there, is a directory, never followed (G12).
func realDirs(s *Snapshot, _ *corpusData) []Violation {
	var out []Violation
	for _, p := range []string{registryDir, recordsDir} {
		switch e, ok := s.registry[p]; {
		case !ok:
		case e.err != nil:
			out = append(out, violation(gRead, p, "", e.err.Error()))
		case e.kind != directory:
			out = append(out, violation(filled(gKind, "<kind>", e.kind.String()), p, "", ""))
		}
	}
	return out
}

// stagingState is C6 registry-state on staging/'s structure, in both modes
// (ADR 0021, decision 12): staging, when there, is a real directory (G14)
// that can be listed (G15); it holds only what registry.StagedIDs accepts
// (Z01, Z02), each a file that can be read (G15); and a staged record that
// parses is at fetched (G04) and names an ID and rev no verify.log line
// names (G16).
func stagingState(s *Snapshot, c *corpusData) []Violation {
	var out []Violation
	switch {
	case s.stagingIs != nil && *s.stagingIs != directory:
		out = append(out, violation(gStaging, stagingDir, "", ""))
	case s.stagedErr != nil:
		out = append(out, violation(gRead, stagingDir, "", ""))
	}
	for _, p := range c.stagingErrs {
		out = append(out, Violation{Rule: ruleState, Path: stagingDir, Field: p.Path, Code: p.Code})
	}
	for _, rec := range c.staged {
		if rec.err != nil {
			out = append(out, violation(gRead, rec.path, "", ""))
			continue
		}
		if rec.r == nil {
			continue
		}
		if rec.r.Verification.Level != registry.LevelFetched {
			out = append(out, violation(gNotFetch, rec.path, "verification.level", ""))
		}
		for _, l := range c.log.Lines {
			if l.ID == rec.id && l.Rev == rec.r.Rev {
				out = append(out, violation(gDecided, rec.path, "", ""))
				break
			}
		}
	}
	return out
}

// stagedPrompt is, under --staging, a staged record's prompt_version (G03).
func stagedPrompt(_ *Snapshot, c *corpusData) []Violation {
	var out []Violation
	for _, rec := range c.staged {
		if rec.r != nil && rec.r.PromptVersion == "" {
			out = append(out, violation(gPrompt, rec.path, "prompt_version", ""))
		}
	}
	return out
}
