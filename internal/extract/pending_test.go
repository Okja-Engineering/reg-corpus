// extract --pending and --total (ADR 0023, decision 4): the driver's
// unit list and its run-state check before any call, read by
// internal/units alone (a comment or a flow-style line is YAML, not a
// unit); and the records total, printed only once every unit has a line.
package extract_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/units"
)

// modelLine is a manifest model line for unit, run with model and the
// fixture prompt, listing ids.
func modelLine(unit string, ids ...string) string {
	return "- unit: " + unit + "\n  prompt: extract-v1\n  prompt_sha256: " + promptSHA() + "\n  inputs: [" + h1 + "]\n  model: " + model + "\n  model_usage: [" + model + "]" +
		"\n  cli: \"" + cli + "\"\n  on: \"2026-12-01\"\n  ids: [" + strings.Join(ids, ", ") + "]\n  unplaced: []\n"
}

// unitList is every unit of the committed units.yaml, in its order.
func unitList(t *testing.T) []string {
	t.Helper()
	es, ps := units.ParseUnits([]byte(read(t, filepath.Join(repo, filepath.FromSlash(units.UnitsPath)))))
	if ps != nil {
		t.Fatal(ps)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Unit)
	}
	return out
}

func TestPending(t *testing.T) {
	all := unitList(t)
	// A comment after a unit's line, and a hand_written line in flow
	// style, are YAML: the unit is the unit, and the flow line closes it.
	commented := strings.Replace(read(t, filepath.Join(repo, filepath.FromSlash(units.UnitsPath))), "- unit: "+all[1]+"\n", "- unit: "+all[1]+" # a note\n", 1)
	root := fixture(t, map[string]string{
		units.UnitsPath:    commented,
		units.ManifestPath: "- {unit: " + all[0] + ", hand_written: true}\n" + modelLine(all[2]),
		"staging/.fetch-1": "x",
	})
	code, out, errOut := run(t, root, "--pending", "--model", model)
	if want := strings.Join(slices.Concat(all[1:2], all[3:]), "\n") + "\n"; code != 0 || out != want || errOut != "" {
		t.Errorf("exit %d, stdout %q, stderr %q; want %q", code, out, errOut, want)
	}
	if _, err := os.Lstat(filepath.Join(root, "staging", ".fetch-1")); err == nil {
		t.Error("a leftover temp file kept")
	}
	if code, out, _ := run(t, root, "--pending", "--model", model, all[4], all[1]); code != 0 || out != all[4]+"\n"+all[1]+"\n" {
		t.Errorf("named units: exit %d, stdout %q", code, out)
	}
	for _, tc := range []struct {
		name string
		args []string
		say  string
	}{
		{"a unit with a line", []string{all[1], all[2]}, "M03"},
		{"a unit not listed", []string{"1024-41-b-1"}, "not a unit of"},
		{"another model", nil, "--model"},
	} {
		m := model
		if tc.name == "another model" {
			m = "other-model"
		}
		before := files(t, root)
		if code, out, errOut := run(t, root, append([]string{"--pending", "--model", m}, tc.args...)...); code != 3 || out != "" || !strings.Contains(errOut, tc.say) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want 3, saying %q", tc.name, code, out, errOut, tc.say)
		}
		unchanged(t, root, before)
	}
}

func TestTotal(t *testing.T) {
	all := unitList(t)
	var hand strings.Builder
	for _, u := range all[2:] {
		hand.WriteString("- unit: " + u + "\n  hand_written: true\n")
	}
	lines := modelLine(all[0], "RX-41-A-01", "RX-41-A-02") + hand.String()
	// Until every unit has a line, nothing: a count over some units is a
	// per-unit count by subtraction (spec decision 22).
	if code, out, errOut := run(t, fixture(t, map[string]string{units.ManifestPath: lines}), "--total"); code != 0 || out != "" || errOut != "" {
		t.Errorf("a unit with no line: exit %d, stdout %q, stderr %q; want 0, nothing", code, out, errOut)
	}
	if code, out, errOut := run(t, fixture(t, nil), "--total"); code != 0 || out != "" || errOut != "" {
		t.Errorf("no manifest: exit %d, stdout %q, stderr %q; want 0, nothing", code, out, errOut)
	}
	done := lines + modelLine(all[1], "RX-41-B-01")
	if code, out, errOut := run(t, fixture(t, map[string]string{units.ManifestPath: done}), "--total"); code != 0 || out != "3\n" || errOut != "" {
		t.Errorf("every unit with a line: exit %d, stdout %q, stderr %q; want 3", code, out, errOut)
	}
	if code, out, _ := run(t, fixture(t, map[string]string{units.ManifestPath: "unit: [\n"}), "--total"); code != 3 || out != "" {
		t.Errorf("an unparsable manifest: exit %d, stdout %q; want 3", code, out)
	}
}
