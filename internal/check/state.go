package check

import (
	"path"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// inLayout reports whether p, of kind k, is a place the registry holds other
// than a record (spec "L1 and indexes"), spelled exactly: the directories
// registry/, records/ and inventory/; verify.log, topics.yaml and
// inventory/*.yaml.
func inLayout(p string, k kind) bool {
	switch p {
	case registryDir, recordsDir, inventoryDir:
		return k == directory
	case verifyLog, topicsFile:
		return k == regular
	}
	return k == regular && path.Dir(p) == inventoryDir && strings.HasSuffix(p, ".yaml")
}

// registryState is C6 registry-state on registry/ (R2: it holds only
// verified records): every entry at or under a registry (registry/ in any
// ASCII case) is a readable (G15) regular file or directory (G12); every
// entry in registry/records/ is a record file (registry.RecordFileID; G09)
// with a matching verify.log line (G05 to G08); every other entry is in
// the layout (G10), a fold variant of registry/ itself being the top-level
// rule's. A record that parses is at text-verified or above (G01), with
// every review field (G02), and a prompt_version (G03). Every problem
// registry.ParseLog finds in verify.log is a line of its own.
func registryState(s *Snapshot, c *corpusData) []Violation {
	var out []Violation
	for _, p := range sortedKeys(s.registry) {
		e := s.registry[p]
		switch {
		case e.err != nil:
			out = append(out, violation(gRead, p, "", e.err.Error()))
		case e.kind != regular && e.kind != directory:
			out = append(out, violation(filled(gKind, "<kind>", e.kind.String()), p, "", ""))
		case !strings.Contains(p, "/") && p != registryDir:
			// a fold variant of registry/: G13 (topLevel)
		case path.Dir(p) == recordsDir:
			if _, ok := registry.RecordFileID(path.Base(p)); e.kind != regular || !ok {
				out = append(out, violation(gRecords, p, "", ""))
			}
		case !inLayout(p, e.kind):
			out = append(out, violation(gLayout, p, "", ""))
		}
	}
	for _, rec := range c.records {
		if rec.err != nil {
			continue
		}
		if v, ok := logMatch(c, rec); !ok {
			out = append(out, v)
		}
		if rec.r == nil {
			continue
		}
		ver := rec.r.Verification
		switch {
		case !ver.Level.AtLeast(registry.LevelTextVerified):
			out = append(out, violation(gBelow, rec.path, "", ""))
		default:
			for _, f := range []struct {
				key   string
				there bool
			}{
				{"by", ver.By != ""}, {"on", ver.On != ""}, {"method", ver.Method != (registry.Method{})},
				{"source_hashes", len(ver.SourceHashes) > 0},
			} {
				if !f.there {
					out = append(out, violation(gMissing, rec.path, "verification."+f.key, ""))
				}
			}
		}
		if rec.r.PromptVersion == "" {
			out = append(out, violation(gPrompt, rec.path, "prompt_version", ""))
		}
	}
	if c.logErr != nil {
		for _, p := range c.logErr.Problems {
			out = append(out, Violation{Rule: ruleState, Path: verifyLog, Field: "line " + strconv.Itoa(p.Line), Msg: p.Msg, Code: p.Code})
		}
	}
	return out
}

// logMatch finds rec's verify.log line: one with its ID and its file's
// sha256 (a rejected proposal's line, with none, never matches), and for a
// record that parses, its rev and its verification's by, on and method
// (G05); else the line saying why, G06 to G08, whose bytes the gate tests
// pin.
func logMatch(c *corpusData, rec *record) (Violation, bool) {
	if c.logMissing {
		return violation(gNoLog, rec.path, "", ""), false
	}
	var hashes []string
	var same []registry.LogLine
	for _, l := range c.log.Lines {
		if l.ID != rec.id || l.SHA256 == "" {
			continue
		}
		hashes = append(hashes, string(l.SHA256))
		if string(l.SHA256) == rec.sha {
			same = append(same, l)
		}
	}
	switch {
	case len(hashes) == 0:
		return violation(gUnlogged, rec.path, "", ""), false
	case len(same) == 0:
		return violation(filled(gMismatch, "<sha256s>", strings.Join(hashes, ", "), "<sha256>", rec.sha, "<ID>", string(rec.id)), rec.path, "", ""), false
	case rec.r == nil:
		return Violation{}, true
	}
	v := rec.r.Verification
	for _, l := range same {
		if l.Rev == rec.r.Rev && l.By == v.By && l.On == v.On && l.Method == v.Method {
			return Violation{}, true
		}
	}
	return violation(gDisagree, rec.path, "", ""), false
}
