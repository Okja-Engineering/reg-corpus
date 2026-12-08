// Tests for the extraction manifest's reader and writer (plan step 16;
// ADR 0023, decision 5): both line forms, the schema's problems at closed
// fields, and Marshal's output read back as the line it was given.
package units_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

const sha1 = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const sha2 = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

func modelLine() units.Line {
	return units.Line{
		Unit: "1024-41-b", Prompt: "extract-v1", PromptSHA256: sha1, Inputs: []string{sha1, sha2},
		Model: "claude-opus-5-5", ModelUsage: []string{"claude-haiku-4-5", "claude-opus-5-5"}, CLI: "2.1.300 (Claude Code)", On: "2026-12-09",
		IDs:      []registry.ID{"RX-41-B-01", "RX-41-B-02"},
		Unplaced: []units.Unplaced{{Anchor: "1024-41-b-3", Code: "no_duty"}},
	}
}

func TestManifestRoundTrip(t *testing.T) {
	hand := units.Line{Unit: "1024-41-c-4", HandWritten: true}
	empty := modelLine()
	empty.IDs, empty.Unplaced = nil, nil
	var body []byte
	for _, l := range []units.Line{modelLine(), hand, empty} {
		b, err := l.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(b), "- unit: ") || !strings.HasSuffix(string(b), "\n") {
			t.Errorf("Marshal = %q", b)
		}
		body = append(body, b...)
	}
	ls, ps := units.ParseManifest(body)
	if ps != nil || len(ls) != 3 {
		t.Fatalf("ParseManifest = %+v, %q\n%s", ls, problems(ps), body)
	}
	want := modelLine()
	if l := ls[0]; l.Unit != want.Unit || l.Prompt != want.Prompt || l.PromptSHA256 != sha1 || !slices.Equal(l.Inputs, want.Inputs) ||
		l.Model != want.Model || !slices.Equal(l.ModelUsage, want.ModelUsage) || l.CLI != want.CLI || l.On != want.On || !slices.Equal(l.IDs, want.IDs) || !slices.Equal(l.Unplaced, want.Unplaced) || l.HandWritten {
		t.Errorf("line 0 = %+v", l)
	}
	if l := ls[1]; l.Unit != "1024-41-c-4" || !l.HandWritten || l.Prompt != "" {
		t.Errorf("line 1 = %+v", l)
	}
	if l := ls[2]; len(l.IDs) != 0 || len(l.Unplaced) != 0 {
		t.Errorf("line 2 = %+v", l)
	}
	if !strings.Contains(string(body), "ids: [RX-41-B-01, RX-41-B-02]") || !strings.Contains(string(body), "\n  model_usage: [claude-haiku-4-5, claude-opus-5-5]\n") {
		t.Errorf("ids are not one flow line:\n%s", body)
	}
}

func TestManifestRefuses(t *testing.T) {
	b, _ := modelLine().Marshal()
	good := string(b)
	for _, tc := range []struct {
		body string
		want []string
	}{
		{"", []string{"<document>: M01"}},
		{"{a: b}\n", []string{"<document>: M01"}},
		{"- [\n", []string{"<document>: M01"}},
		{"- x\n", []string{"[0]: M01"}},
		{strings.Replace(good, "  prompt: extract-v1\n", "", 1), []string{"[0].prompt: M01"}},
		{strings.Replace(good, "extract-v1", "manual", 1), []string{"[0].prompt: M01"}},
		{strings.Replace(good, "prompt_sha256: "+sha1, "prompt_sha256: abc", 1), []string{"[0].prompt_sha256: M01"}},
		{strings.Replace(good, "inputs: ["+sha1+", "+sha2+"]", "inputs: []", 1), []string{"[0].inputs: M01"}},
		{strings.Replace(good, ", "+sha2+"]", ", x]", 1), []string{"[0].inputs[1]: M01"}},
		{strings.Replace(good, "on: \"2026-12-09\"", "on: \"2026-02-30\"", 1), []string{"[0].on: M01"}},
		// model_usage: every model the call's result names, one at least.
		{strings.Replace(good, "  model_usage: [claude-haiku-4-5, claude-opus-5-5]\n", "", 1), []string{"[0].model_usage: M01"}},
		{strings.Replace(good, "model_usage: [claude-haiku-4-5, claude-opus-5-5]", "model_usage: []", 1), []string{"[0].model_usage: M01"}},
		{strings.Replace(good, "model_usage: [claude-haiku-4-5, ", "model_usage: [\"\", ", 1), []string{"[0].model_usage[0]: M01"}},
		{strings.Replace(good, "RX-41-B-02", "rx-41-b-02", 1), []string{"[0].ids[1]: M01"}},
		{strings.Replace(good, "code: no_duty", "code: maybe", 1), []string{"[0].unplaced[0].code: M01"}},
		{strings.Replace(good, "anchor: 1024-41-b-3", "anchor: x y", 1), []string{"[0].unplaced[0].anchor: M01"}},
		{good + "  note: x\n", []string{"[0]: M01"}},
		{"- unit: 1024-41-b\n  hand_written: false\n", []string{"[0].hand_written: M01"}},
		{"- unit: 1024-41-b\n  hand_written: true\n  model: x\n", []string{"[0]: M01"}},
		{"- hand_written: true\n", []string{"[0].unit: M01"}},
		{good + "- unit: 1024-41-c\n  hand_written: yes\n", []string{"[1].hand_written: M01"}},
	} {
		if _, ps := units.ParseManifest([]byte(tc.body)); !slices.Equal(problems(ps), tc.want) {
			t.Errorf("%q: %q, want %q", tc.body, problems(ps), tc.want)
		}
	}
	if _, err := (units.Line{Unit: "1024-41-b"}).Marshal(); err == nil {
		t.Error("Marshal of a line with neither form: no error")
	}
}
