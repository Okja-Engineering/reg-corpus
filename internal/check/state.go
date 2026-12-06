package check

import (
	"path"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// layoutKind is the kind of entry the registry layout (spec "L1 and
// indexes") holds at p, spelled exactly, and whether it holds one there
// other than a record: a directory at registry/, records/ and inventory/;
// a regular file at verify.log, topics.yaml and inventory/*.yaml.
func layoutKind(p string) (kind, bool) {
	switch {
	case p == registryDir, p == recordsDir, p == inventoryDir:
		return directory, true
	case p == verifyLog, p == topicsFile, path.Dir(p) == inventoryDir && strings.HasSuffix(p, ".yaml"):
		return regular, true
	}
	return 0, false
}

// kindLines is what every mode says of registry entry p, e, where the
// layout holds a want: G15 when it can't be read; G12 when it is a kind
// registry/ never holds (a symlink, a gitlink, a special file); G17 when it
// is the other of a directory and a regular file. One condition, one code,
// in every mode (registryState, realDirs).
func kindLines(p string, e entry, want kind) []Violation {
	switch {
	case e.err != nil:
		return []Violation{violation(gRead, p, "", e.err.Error())}
	case e.kind != regular && e.kind != directory:
		return []Violation{violation(filled(gKind, "<kind>", e.kind.String()), p, "", "")}
	case e.kind != want:
		return []Violation{violation(filled(gWant, "<kind>", e.kind.String(), "<want>", want.String()), p, "", "")}
	}
	return nil
}

// registryState is C6 registry-state on registry/ (R2: it holds only
// verified records): every entry at or under a registry (registry/ in any
// ASCII case) is readable (G15) and a regular file or directory (G12);
// every entry in registry/records/ is a record file (registry.RecordFileID;
// G09) with a matching verify.log line (G05 to G08); every other entry is
// in the layout (G10) and of the kind it holds there (G17), a fold variant
// of registry/ itself being the top-level rule's. A record that parses is
// at text-verified or above (G01), with every review field (G02), and a
// prompt_version (G03). Every problem registry.ParseLog finds in
// verify.log is a line of its own.
func registryState(s *Snapshot, c *corpusData) []Violation {
	var out []Violation
	for _, p := range sortedKeys(s.registry) {
		e := s.registry[p]
		want, known := layoutKind(p)
		switch {
		case e.err != nil || e.kind != regular && e.kind != directory:
			out = append(out, kindLines(p, e, e.kind)...)
		case !strings.Contains(p, "/") && p != registryDir:
			// a fold variant of registry/: G13 (topLevel)
		case path.Dir(p) == recordsDir:
			if _, ok := registry.RecordFileID(path.Base(p)); e.kind != regular || !ok {
				out = append(out, violation(gRecords, p, "", ""))
			}
		case !known:
			out = append(out, violation(gLayout, p, "", ""))
		default:
			out = append(out, kindLines(p, e, want)...)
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
