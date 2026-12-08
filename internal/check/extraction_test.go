// Tests for C6 extraction (ADR 0023, decision 5; ADR 0021's U and M
// rows): under --staging only, units.yaml's invariants (U01 to U05) and
// the manifest's (M01 to M05), each line in the closed form at its
// manifest's path or the staged record's; a hand_written line accepted; a
// model line listing a proposal accepted; and not run by --corpus.
package check

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	unitsLine    = "C6 extraction: stages/02-extract/units.yaml: "
	manifestLine = "C6 extraction: stages/02-extract/extracted.yaml: "
	shaA         = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

// modelLine is a manifest model line for unit, listing ids.
func modelLine(unit string, ids ...string) string {
	return "- unit: " + unit + "\n  prompt: extract-v1\n  prompt_sha256: " + shaA + "\n  inputs: [" + shaA + "]\n" +
		"  model: claude-opus-5-5\n  model_usage: [claude-opus-5-5]\n  cli: 2.1.300\n  on: 2026-12-09\n  ids: [" + strings.Join(ids, ", ") + "]\n  unplaced: []\n"
}

func itoa(i int) string { return strconv.Itoa(i) }

// without is the committed units, one left out.
func without(id string) []string {
	return slices.DeleteFunc(slices.Clone(unitIDs), func(u string) bool { return u == id })
}

// unitsYAML is a units.yaml listing ids, each with xrefs.
func unitsYAML(ids []string, xrefs map[string]string) string {
	var b strings.Builder
	for _, id := range ids {
		b.WriteString("- unit: " + id + "\n  xrefs: [" + xrefs[id] + "]\n")
	}
	return b.String()
}

func TestExtractionPassesWhenComplete(t *testing.T) {
	check(t, corpus(t, nil), stagingFlags, 0)
	// A proposal a model line lists, beside the hand_written lines.
	p := strings.Replace(proposal(obligation(id1, action30)), "prompt_version: manual", "prompt_version: extract-v1", 1)
	files := merge(stagedFiles(p), map[string]string{extractedLog: modelLine("1024-41-a", id1) + handWritten(without("1024-41-a")...)})
	check(t, corpus(t, files), stagingFlags, 0)
}

func TestExtractionLines(t *testing.T) {
	last := len(unitIDs)
	ext := strings.Replace(proposal(obligation(id1, action30)), "prompt_version: manual", "prompt_version: extract-v1", 1)
	for _, tc := range []struct {
		name  string
		files map[string]string
		gone  []string
		want  []string
	}{
		{"units.yaml missing", nil, []string{unitsFile}, []string{unitsLine + "<document>: U05"}},
		{"units.yaml not in the schema", map[string]string{unitsFile: "- unit: 1024-41-a\n"}, nil,
			[]string{unitsLine + "[0].xrefs: U05"}},
		{"the manifest missing", nil, []string{extractedLog}, []string{manifestLine + "<document>: M01"}},
		{"the manifest not in the schema", map[string]string{extractedLog: handWritten(unitIDs...) + "- unit: 1024-41-a\n  hand_written: false\n"}, nil,
			[]string{manifestLine + "[" + itoa(last) + "].hand_written: M01"}},
		{"an entry that doesn't resolve", map[string]string{unitsFile: unitsYAML(append(slices.Clone(unitIDs), "1024-41-zz"), nil)}, nil,
			[]string{unitsLine + "[" + itoa(last) + "]: U01"}},
		{"an operative anchor in no unit, and a line for no unit", map[string]string{unitsFile: unitsYAML(without("1024-41-a"), nil)}, nil,
			[]string{manifestLine + "[0]: M03", unitsLine + "1024-41-a: U02"}},
		{"an anchor in two units, and a unit with no line", map[string]string{unitsFile: unitsYAML(append(slices.Clone(unitIDs), "1024-41-b-2-ii-interp-1"), nil)}, nil,
			[]string{manifestLine + "1024-41-b-2-ii-interp-1: M02", unitsLine + "1024-41-b-2-ii-interp-1: U03"}},
		{"an xref naming no anchor, and one in its own unit", map[string]string{unitsFile: unitsYAML(unitIDs, map[string]string{"1024-41-a": "1024-30-d, 1024-41-zz, 1024-41-a"})}, nil,
			[]string{unitsLine + "[0].xrefs[1]: U04", unitsLine + "[0].xrefs[2]: U04"}},
		{"a unit with no line", map[string]string{extractedLog: handWritten(without("1024-41-b")...)}, nil,
			[]string{manifestLine + "1024-41-b: M02"}},
		{"two lines for one unit", map[string]string{extractedLog: handWritten(append(slices.Clone(unitIDs), "1024-41-b")...)}, nil,
			[]string{manifestLine + "[" + itoa(last) + "]: M03"}},
		{"a proposal no line lists", stagedFiles(ext), nil,
			[]string{"C6 extraction: staging/" + id1 + ".yaml: <document>: M04"}},
		{"an ID under two lines", merge(stagedFiles(ext), map[string]string{extractedLog: modelLine("1024-41-a", id1) + modelLine("1024-41-b", id1) + handWritten(without("1024-41-a")[1:]...)}), nil,
			[]string{manifestLine + "[1].ids[0]: M05"}},
		// The same defect, an ID listed twice, under one line (M05's text says so).
		{"an ID twice under one line", merge(stagedFiles(ext), map[string]string{extractedLog: modelLine("1024-41-a", id1, id1) + handWritten(without("1024-41-a")...)}), nil,
			[]string{manifestLine + "[0].ids[1]: M05"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpus(t, tc.files)
			for _, p := range tc.gone {
				if err := os.Remove(filepath.Join(root, filepath.FromSlash(p))); err != nil {
					t.Fatal(err)
				}
			}
			check(t, root, stagingFlags, 1, tc.want...)
			check(t, root, corpusFlags, 0)
		})
	}
}

// A manifest that is a directory, or a symlink, is not in the schema.
func TestExtractionManifestKinds(t *testing.T) {
	root := corpus(t, nil)
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(extractedLog))); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, filepath.FromSlash(extractedLog)), 0o755); err != nil {
		t.Fatal(err)
	}
	check(t, root, stagingFlags, 1, manifestLine+"<document>: M01")
	root = corpus(t, nil)
	p := filepath.Join(root, filepath.FromSlash(unitsFile))
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	mklink(t, filepath.Join(t.TempDir(), "x"), p)
	check(t, root, stagingFlags, 1, unitsLine+"<document>: U05")
}

// Every extraction line is closed: rule, path, a field of indices, schema
// keys, an anchor or unit ID or <document>, and a code; nothing read from
// the manifest but a unit's ID.
func TestExtractionLinesAreClosed(t *testing.T) {
	closed := regexp.MustCompile(`^C6 extraction: (stages/02-extract/(units|extracted)\.yaml|staging/RX-[A-Z0-9-]+\.yaml): ` +
		`(<document>|\[[0-9]+\](\.[a-z_0-9]+(\[[0-9]+\])?(\.[a-z]+)?)?|[0-9]+-[0-9]+(-[A-Za-z0-9]+)+): [UM]0[1-5]$`)
	root := corpus(t, map[string]string{
		unitsFile:    unitsYAML(append(without("1024-41-a"), "1024-41-zz"), map[string]string{"1024-41-b": "1024-41-zz"}),
		extractedLog: "- unit: 1024-41-a\n  hand_written: true\n- {unit: x, prompt: \"SECRET-NONCE\"}\n",
	})
	_, got := lines(t, "--staging", "--root", root)
	if len(got) < 4 {
		t.Fatalf("lines %q", got)
	}
	for _, l := range got {
		if !closed.MatchString(l) || strings.Contains(l, "SECRET") {
			t.Errorf("not closed: %q", l)
		}
	}
}
