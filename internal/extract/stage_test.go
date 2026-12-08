// extract --stage (ADR 0023, decision 4; design 4.3, 13.1 #5): the
// envelope, named from the action's anchor and numbered past the staged
// goldens; each refusal (Y01 for name and every envelope key, kind
// included; Y02; Y03 by a registry record and by a rejected line); a bad
// quote and a duplicate of a staged golden, each by records[i] with no
// staged path or ID; a second run for the unit (M03, through the overlaid
// manifest); attempt 2's two input hashes; a held lock waited for;
// leftover temp files removed; nothing written on any refusal; and a nonce
// in the model's output in no line.
package extract_test

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/check"
	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/extract"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

const (
	nonce = "NONCE7f3a9c"
	h1    = "1111111111111111111111111111111111111111111111111111111111111111"
	h2    = "2222222222222222222222222222222222222222222222222222222222222222"
	model = "claude-opus-5-5"
	cli   = "9.9.9 (Claude Code)"
	// body is a proposal for unit 1024-41-d: its quote is verbatim, and
	// not the golden's, so it duplicates nothing.
	body = `{"title":"Fixture proposal ` + nonce + `","modality":"obligation","duty_holder":"test party","action":{"summary":"fixture action","cite":"1024-41-d","text":"the borrower was not evaluated on other criteria"}}`
	// goldenAction is the golden RX-41-D-01's action.
	goldenAction = `{"summary":"fixture action","cite":"1024-41-d","text":"a servicer shall state in the notice sent to the borrower"}`
)

// output is the claude CLI's --output-format json result of a successful
// call that model answered, with records and unplaced as its structured
// output.
func output(unplaced string, records ...string) string {
	return result(`"subtype":"success","is_error":false,"modelUsage":{"`+model+`":{"inputTokens":9,"outputTokens":9}}`, unplaced, records...)
}

// result is a CLI result with the fields head (JSON members), then the
// structured output.
func result(head, unplaced string, records ...string) string {
	return `{"type":"result",` + head + `,"result":"","structured_output":{"records":[` +
		strings.Join(records, ",") + `],"unplaced":` + unplaced + `}}`
}

// withKey is body with key: value added first.
func withKey(key, value string) string { return `{"` + key + `":` + value + `,` + body[1:] }

// stage runs --stage for unit in root, the output out written to a file
// outside root, attempt n with hashes.
func stage(t *testing.T, root, unit, out string, hashes ...string) (int, string, string) {
	t.Helper()
	from := filepath.Join(t.TempDir(), "out.json")
	if err := os.WriteFile(from, []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	if hashes == nil {
		hashes = []string{h1}
	}
	return run(t, root, "--stage", unit, "--attempt", itoa(len(hashes)), "--inputs", strings.Join(hashes, ","),
		"--model", model, "--cli", cli, "--from", from)
}

func itoa(n int) string { return string(rune('0' + n)) }

func promptSHA() string {
	h := sha256.Sum256([]byte(prompt))
	return hex.EncodeToString(h[:])
}

// manifest is root's manifest's lines.
func manifest(t *testing.T, root string) []units.Line {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(units.ManifestPath)))
	if err != nil {
		t.Fatal(err)
	}
	ls, ps := units.ParseManifest(b)
	if ps != nil {
		t.Fatalf("manifest: %v", ps)
	}
	return ls
}

func TestStageWrites(t *testing.T) {
	root := fixture(t, nil)
	// The clock reads just before midnight UTC, in another zone: the line
	// is dated by the UTC date --stage read, whenever the test runs.
	extract.SetClock(t, func() time.Time { return time.Date(2026, 12, 9, 19, 59, 59, 0, time.FixedZone("EST", -5*3600)) })
	code, out, errOut := stage(t, root, "1024-41-d", output(`[]`, body))
	if code != 0 || out != "staged 1 record\n" || errOut != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	b, err := os.ReadFile(filepath.Join(root, "staging", "RX-41-D-02.yaml"))
	if err != nil {
		t.Fatal(err) // numbered past the staged golden RX-41-D-01
	}
	r, err := registry.ParseRecord(b)
	if err != nil {
		t.Fatal(err)
	}
	if r.ID != "RX-41-D-02" || r.Rev != 1 || r.Kind() != registry.KindObligation || r.Status != registry.StatusActive ||
		r.PromptVersion != "extract-v1" || r.Verification.Level != registry.LevelFetched || r.Verification.By != "" {
		t.Errorf("envelope %+v", r)
	}
	if canon, err := registry.MarshalRecord(*r); err != nil || string(canon) != string(b) {
		t.Errorf("not MarshalRecord's bytes: %v", err)
	}
	want := units.Line{
		Unit: "1024-41-d", Prompt: "extract-v1", PromptSHA256: promptSHA(), Inputs: []string{h1},
		Model: model, ModelUsage: []string{model}, CLI: cli, On: "2026-12-10", IDs: []registry.ID{"RX-41-D-02"},
	}
	if got := manifest(t, root); len(got) != 1 || !same(got[0], want) {
		t.Errorf("manifest %+v, want %+v", got, want)
	}
	vs, err := check.Run(root, ecfr.Corpus, check.ModeStaging, check.Overlay{})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vs {
		if v.Path != units.ManifestPath || v.Code != "M02" {
			t.Errorf("check --staging: %s", v)
		}
	}
}

func same(a, b units.Line) bool {
	return a.Unit == b.Unit && a.HandWritten == b.HandWritten && a.Prompt == b.Prompt && a.PromptSHA256 == b.PromptSHA256 &&
		slices.Equal(a.Inputs, b.Inputs) && a.Model == b.Model && slices.Equal(a.ModelUsage, b.ModelUsage) && a.CLI == b.CLI && a.On == b.On &&
		slices.Equal(a.IDs, b.IDs) && slices.Equal(a.Unplaced, b.Unplaced)
}

// TestStageAddsToAnyManifestForm: whatever YAML form the earlier lines take
// (the empty sequence [], a flow sequence, no final newline), the manifest
// --stage writes reads as those lines and the unit's new one (PR #25,
// external review 4836265537).
func TestStageAddsToAnyManifestForm(t *testing.T) {
	for _, old := range []string{"[]\n", "[]", "[{unit: 1024-41-a, hand_written: true}]\n", "- unit: 1024-41-a\n  hand_written: true"} {
		t.Run(old, func(t *testing.T) {
			root := fixture(t, map[string]string{units.ManifestPath: old})
			before, _ := units.ParseManifest([]byte(old))
			if code, out, errOut := stage(t, root, "1024-41-d", output(`[]`, body)); code != 0 {
				t.Fatalf("exit %d, %q, %q", code, out, errOut)
			}
			ls := manifest(t, root)
			if len(ls) != len(before)+1 || ls[len(ls)-1].Unit != "1024-41-d" {
				t.Errorf("lines %+v, want %+v and 1024-41-d's", ls, before)
			}
			for i, l := range before {
				if !same(ls[i], l) {
					t.Errorf("line %d %+v, want %+v", i, ls[i], l)
				}
			}
		})
	}
}

// TestStageRecordsEveryModel: the result must name --model in modelUsage,
// and the CLI may name others beside it (a small model for a title, say):
// the line records every model the result names, in order, for an audit.
func TestStageRecordsEveryModel(t *testing.T) {
	root := fixture(t, nil)
	two := result(`"subtype":"success","is_error":false,"modelUsage":{"`+model+`":{},"claude-haiku-4-5":{}}`, `[]`, body)
	if code, out, errOut := stage(t, root, "1024-41-d", two); code != 0 {
		t.Fatalf("exit %d, %q, %q", code, out, errOut)
	}
	if ls := manifest(t, root); !slices.Equal(ls[0].ModelUsage, []string{"claude-haiku-4-5", model}) || ls[0].Model != model {
		t.Errorf("line %+v", ls[0])
	}
}

func TestStageAppendsAndRecordsAttempts(t *testing.T) {
	root := fixture(t, nil)
	two := strings.Replace(body, "the borrower was not evaluated on other criteria", "for each such trial or permanent loan modification option", 1)
	if code, out, errOut := stage(t, root, "1024-41-d", output(`[]`, body, two), h1, h2); code != 0 || out != "staged 2 records\n" {
		t.Fatalf("exit %d, %q, %q", code, out, errOut)
	}
	if code, out, errOut := stage(t, root, "1024-41-g", output(gUnplaced, gRecord)); code != 0 || out != "staged 1 record\n" {
		t.Fatalf("exit %d, %q, %q", code, out, errOut)
	}
	ls := manifest(t, root)
	if len(ls) != 2 || !slices.Equal(ls[0].Inputs, []string{h1, h2}) || !slices.Equal(ls[0].IDs, []registry.ID{"RX-41-D-02", "RX-41-D-03"}) {
		t.Errorf("first line %+v", ls[0])
	}
	want := []units.Unplaced{{Anchor: "1024-41-g-1", Code: "no_duty"}, {Anchor: "1024-41-g-2", Code: "no_duty"}, {Anchor: "1024-41-g-3", Code: "other"}}
	if len(ls) == 2 && (!slices.Equal(ls[1].IDs, []registry.ID{"RX-41-G-01"}) || !slices.Equal(ls[1].Unplaced, want)) {
		t.Errorf("second line %+v", ls[1])
	}
}

const (
	// gRecord is a proposal for unit 1024-41-g (1024-41-g and g-1 to g-3),
	// citing 1024-41-g; gUnplaced lists the other three.
	gRecord   = `{"title":"Fixture proposal","modality":"obligation","duty_holder":"test party","action":{"summary":"fixture action","cite":"1024-41-g","text":"a servicer shall not move for foreclosure judgment or order of sale"}}`
	gUnplaced = `[{"anchor":"1024-41-g-1","code":"no_duty"},{"anchor":"1024-41-g-2","code":"no_duty"},{"anchor":"1024-41-g-3","code":"other"}]`
)

// TestStageRefuses: --stage refuses the model's output (exit 1), for the
// repair call: each problem by its place in the output, records[i] or
// unplaced[j], or on the would-be manifest line; never a staged path, an
// ID or a value from the output; nothing written.
func TestStageRefuses(t *testing.T) {
	type tcase struct {
		name  string
		files map[string]string
		unit  string
		out   string
		say   []string
	}
	var cases []tcase
	add := func(name string, files map[string]string, unit, out string, say ...string) {
		cases = append(cases, tcase{name, files, unit, out, say})
	}
	for _, k := range append(slices.DeleteFunc(registry.EnvelopeKeys(), func(k string) bool { return k == "title" }), "name") {
		add("Y01 "+k, nil, "1024-41-d", output(`[]`, withKey(k, `"`+nonce+`"`)), "records[0]: "+k+": Y01: ")
	}
	noAction := `{"title":"` + nonce + `","modality":"obligation","duty_holder":"test party"}`
	elsewhere := strings.Replace(body, `"cite":"1024-41-d","text":"the borrower was not evaluated on other criteria"`,
		`"cite":"1024-30-d","text":"A confirmed successor in interest shall be considered a borrower"`, 1)
	add("Y02 another section", nil, "1024-41-d", output(`[]`, elsewhere), "records[0]: action.cite: Y02: ")
	add("Y02 no action", nil, "1024-41-d", output(`[]`, noAction), "records[0]: action.cite: Y02: ")
	add("Y02 an anchor that names none", nil, "1024-41-d", output(`[]`, strings.Replace(body, `"cite":"1024-41-d"`, `"cite":"1024-41-zz"`, 1)), "records[0]: action.cite: Y02: ")
	add("Y03 a registry record", map[string]string{"registry/records/RX-41-D-07.yaml": "x\n"}, "1024-41-d", output(`[]`, body), "records[0]: action.cite: Y03: ")
	add("Y03 a rejected line", map[string]string{"registry/verify.log": "RX-41-D-05, 1, , tester, 2026-11-21, proposal_review\n"},
		"1024-41-d", output(`[]`, body), "records[0]: action.cite: Y03: ")
	bad := strings.Replace(body, "not evaluated on other", "never evaluated on other", 1)
	add("a bad quote, second of two", nil, "1024-41-d", output(`[]`, body, bad), "records[1]: action.text: Q06: ")
	dup := strings.Replace(body, body[strings.Index(body, `"action":`)+len(`"action":`):len(body)-1], goldenAction, 1)
	add("a duplicate of a staged golden", nil, "1024-41-d", output(`[]`, dup), "records[0]: action: D01: ")
	add("a schema problem", nil, "1024-41-d", output(`[]`, strings.Replace(body, `"modality":"obligation"`, `"modality":"`+nonce+`"`, 1)), "records[0]: modality: E03: ")
	add("a bad unplaced code", nil, "1024-41-d", output(`[{"anchor":"1024-41-d","code":"`+nonce+`"}]`), ": M01: ")
	// unplaced: each entry one of the unit's own content anchors, listed
	// once and cited by no record; every content anchor cited or unplaced.
	add("an unplaced anchor of another unit", nil, "1024-41-g", output(`[{"anchor":"1024-41-d","code":"no_duty"},`+gUnplaced[1:], gRecord), "unplaced[0]: anchor: Y07: ")
	add("an unplaced anchor listed twice", nil, "1024-41-g", output(gUnplaced[:len(gUnplaced)-1]+`,{"anchor":"1024-41-g-1","code":"other"}]`, gRecord), "unplaced[3]: anchor: Y07: ")
	add("an unplaced anchor a record cites", nil, "1024-41-g", output(`[{"anchor":"1024-41-g","code":"no_duty"},`+gUnplaced[1:], gRecord), "unplaced[0]: anchor: Y07: ")
	add("a content anchor neither cited nor unplaced", nil, "1024-41-g", output(`[{"anchor":"1024-41-g-1","code":"no_duty"},{"anchor":"1024-41-g-3","code":"other"}]`, gRecord), "unplaced: 1024-41-g-2: Y08: ")
	add("errored records and junk unplaced", nil, "1024-41-d", output(`[{"anchor":"1024-41-g-1","code":"no_duty"}]`), "unplaced[0]: anchor: Y07: ", "unplaced: 1024-41-d: Y08: ")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t, tc.files)
			before := files(t, root)
			code, out, errOut := stage(t, root, tc.unit, tc.out)
			if code != 1 || out != "" {
				t.Errorf("exit %d, stdout %q; want 1, empty", code, out)
			}
			for _, s := range tc.say {
				if !strings.Contains(errOut, s) {
					t.Errorf("stderr %q lacks %q", errOut, s)
				}
			}
			for _, s := range []string{nonce, "staging/", "RX-41-"} {
				if strings.Contains(errOut, s) {
					t.Errorf("stderr %q holds %q", errOut, s)
				}
			}
			unchanged(t, root, before)
		})
	}
}

// TestStageCallFailed: a result that isn't a successful call the pinned
// model answered with structured output is the call's failure, not its
// records' (exit 4): one fixed line, the same whatever the output holds,
// which run.sh may show the person when the unit fails twice; nothing
// written. A subtype the CLI documents is named; any other is "another".
func TestStageCallFailed(t *testing.T) {
	const (
		failed   = "regcorpus extract: --from is the result of a call that failed (is_error %s, subtype %s); nothing is written\n"
		noOutput = "regcorpus extract: --from is not the claude CLI's JSON result with a structured_output of records and unplaced lists; nothing is written\n"
		unpinned = "regcorpus extract: --from's modelUsage doesn't name --model: another model answered, or none is named; nothing is written\n"
	)
	usage := `"modelUsage":{"` + model + `":{}}`
	for _, tc := range []struct{ name, out, say string }{
		{"not JSON", nonce + "{", noOutput},
		{"not a result", `{"type":"` + nonce + `","subtype":"success","is_error":false,` + usage + `,"structured_output":{"records":[],"unplaced":[]}}`, noOutput},
		{"no structured output", `{"type":"result","subtype":"success","is_error":false,"result":"` + nonce + `",` + usage + `}`, noOutput},
		{"records not a list", `{"type":"result","subtype":"success","is_error":false,` + usage + `,"structured_output":{"records":{},"unplaced":[]}}`, noOutput},
		{"an errored result", result(`"subtype":"success","is_error":true,`+usage, `[]`, body), fmt.Sprintf(failed, "true", "success")},
		{"a result that isn't a success", result(`"subtype":"error_max_turns","is_error":false,`+usage, `[]`, body), fmt.Sprintf(failed, "false", "error_max_turns")},
		{"a subtype the CLI doesn't document", result(`"subtype":"`+nonce+`","is_error":true,`+usage, `[]`, body), fmt.Sprintf(failed, "true", "another")},
		{"another model answered", result(`"subtype":"success","is_error":false,"modelUsage":{"claude-other-1":{}}`, `[]`, body), unpinned},
		{"no model named", result(`"subtype":"success","is_error":false`, `[]`, body), unpinned},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t, nil)
			before := files(t, root)
			if code, out, errOut := stage(t, root, "1024-41-d", tc.out); code != 4 || out != "" || errOut != tc.say {
				t.Errorf("exit %d, stdout %q, stderr %q; want 4, empty, %q", code, out, errOut, tc.say)
			}
			unchanged(t, root, before)
		})
	}
}

// TestStageStops: --stage refuses the run's state, which no call fixes
// (exit 3), before reading the output: each reason value-free, naming no
// proposal's ID or field; nothing written.
func TestStageStops(t *testing.T) {
	other := "- unit: 1024-41-a\n  prompt: extract-v1\n  prompt_sha256: " + promptSHA() + "\n  inputs: [" + h1 + "]\n  model: other-model\n  model_usage: [other-model]\n  cli: \"" + cli + "\"\n  on: \"2026-12-01\"\n  ids: []\n  unplaced: []\n"
	unlisted := strings.Replace(strings.Replace(goldens[goldenD+".yaml"], "id: "+goldenD, "id: RX-41-D-09", 1), "prompt_version: manual", "prompt_version: extract-v1", 1)
	// An invented quote of 1024-31-day, staged while 1024.31's L0 refuses
	// (C6 quotes skips its anchors then): the run stops.
	invented := strings.Replace(body, `}}`, `},"conditions":[{"cite":"1024-31-day","text":"Day means business day for this record"}]}`, 1)
	for _, tc := range []struct {
		name  string
		files map[string]string
		rm    []string
		unit  string
		out   string
		say   string
		never []string
	}{
		{name: "another model than the manifest's", files: map[string]string{units.ManifestPath: other}, say: "--model"},
		{name: "another prompt than the manifest's", files: map[string]string{units.ManifestPath: strings.Replace(strings.Replace(other, "other-model", model, 1), promptSHA(), h2, 1)}, say: "prompts/extract-v1.md"},
		{name: "a second run for the unit", files: map[string]string{units.ManifestPath: "- unit: 1024-41-d\n  hand_written: true\n"}, say: "M03"},
		// A stop names the manifest's problems by file and code only: a
		// field, ids[5], would count a unit's records, and so would the
		// number of lines, so a line is said once (row 22).
		{name: "an unparsable manifest", files: map[string]string{units.ManifestPath: "unit: [\n"}, say: "regcorpus extract: " + units.ManifestPath + ": M01: ", never: []string{"<document>"}},
		{name: "a manifest line with two bad IDs", files: map[string]string{units.ManifestPath: modelLine("1024-41-a", "RX-41-D-02", "x", "y")},
			say: "regcorpus extract: " + units.ManifestPath + ": M01: ", never: []string{"ids[", "[0]"}},
		{name: "an ID the manifest lists twice", files: map[string]string{units.ManifestPath: modelLine("1024-41-a", "RX-41-D-02", "RX-41-D-03", "RX-41-D-03", "RX-41-D-02")},
			say: "C6 extraction: " + units.ManifestPath + ": M05: ", never: []string{"ids[", "[0]"}},
		{name: "no prompt", rm: []string{"prompts/extract-v1.md"}, say: "prompts/extract-v1.md"},
		{name: "a unit not listed", unit: "1024-41-b-1", say: "not a unit of"},
		// units.yaml lists no proposal: its lines keep the anchor ID.
		{name: "units.yaml failing its invariants", files: map[string]string{units.UnitsPath: "- unit: 1024-41-d\n  xrefs: []\n"}, say: units.UnitsPath + ": 1024-41-a: U02: "},
		{name: "a cite-only source that refuses", files: map[string]string{"sources/ecfr/title-12/1024.31/text.md": "changed\n"}, out: output(`[]`, invented), say: "C6 hashes: sources/ecfr/title-12/1024.31"},
		{name: "a golden not staged", rm: []string{"staging/" + goldenD + ".yaml"}, say: "stages/02-extract/golden/" + goldenD + ".yaml"},
		{name: "a golden staged with other bytes", files: map[string]string{"staging/" + goldenD + ".yaml": goldens[goldenD+".yaml"] + "# changed\n"}, say: "stages/02-extract/golden/" + goldenD + ".yaml"},
		{name: "a staged file no line lists", files: map[string]string{"staging/RX-41-D-09.yaml": unlisted}, say: "C6 extraction: a staged file: M04", never: []string{"RX-41-D-09"}},
		// The writer would store RX-41-D-02 and RX-41-D-03: a directory at
		// the second path refuses the run before the first is written.
		{name: "a staged entry in a write's way", files: map[string]string{"staging/RX-41-D-03.yaml/x": "x"}, out: output(`[]`, body, strings.Replace(body, "the borrower was not evaluated on other criteria", "for each such trial or permanent loan modification option", 1)), say: "C6 registry-state: a staged file", never: []string{"RX-41-D-03"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t, tc.files)
			for _, p := range tc.rm {
				if err := os.Remove(filepath.Join(root, filepath.FromSlash(p))); err != nil {
					t.Fatal(err)
				}
			}
			unit, out := cmp.Or(tc.unit, "1024-41-d"), cmp.Or(tc.out, output(`[]`, body))
			before := files(t, root)
			code, stdout, errOut := stage(t, root, unit, out)
			if code != 3 || stdout != "" || strings.Count(errOut, tc.say) != 1 {
				t.Errorf("exit %d, stdout %q, stderr %q; want 3, empty, saying %q once", code, stdout, errOut, tc.say)
			}
			for _, s := range append([]string{nonce, "records["}, tc.never...) {
				if strings.Contains(errOut, s) {
					t.Errorf("stderr %q holds %q", errOut, s)
				}
			}
			unchanged(t, root, before)
		})
	}
}

// TestStageStopsOnAChangeMidRun: a source that starts refusing after the
// state was checked (here, while --stage reads the clock) suspends C6's
// quote rule on the call's records, so nothing is written: --stage writes
// only what C6 judged on every rule.
func TestStageStopsOnAChangeMidRun(t *testing.T) {
	root := fixture(t, nil)
	extract.SetClock(t, func() time.Time {
		write(t, root, map[string]string{"sources/ecfr/title-12/1024.31/text.md": "changed\n"})
		return time.Now()
	})
	before := files(t, root)
	if code, out, errOut := stage(t, root, "1024-41-d", output(`[]`, body)); code != 3 || out != "" || !strings.Contains(errOut, "C6 hashes: sources/ecfr/title-12/1024.31") {
		t.Errorf("exit %d, stdout %q, stderr %q; want 3, the source's refusal", code, out, errOut)
	}
	unchanged(t, root, before)
}

// TestStageRecordsTheCLI: the claude CLI's version is recorded on each
// line and pinned to nothing (the CLI updates itself); the model and the
// prompt stay pinned (TestStageStops).
func TestStageRecordsTheCLI(t *testing.T) {
	earlier := "- unit: 1024-41-a\n  prompt: extract-v1\n  prompt_sha256: " + promptSHA() + "\n  inputs: [" + h1 + "]\n  model: " + model + "\n  model_usage: [" + model + "]\n  cli: \"9.9.8 (Claude Code)\"\n  on: \"2026-12-01\"\n  ids: []\n  unplaced: []\n"
	root := fixture(t, map[string]string{units.ManifestPath: earlier})
	if code, out, errOut := stage(t, root, "1024-41-d", output(`[]`, body)); code != 0 {
		t.Fatalf("exit %d, %q, %q", code, out, errOut)
	}
	if ls := manifest(t, root); len(ls) != 2 || ls[0].CLI != "9.9.8 (Claude Code)" || ls[1].CLI != cli || ls[1].Model != model {
		t.Errorf("lines %+v", ls)
	}
}

// TestStageNumbers: a proposal's number is the next below 51 free for its
// name among staging/'s files and the manifest's IDs; a record a person
// wrote, numbered from 51 (--template), moves no proposal's number.
func TestStageNumbers(t *testing.T) {
	hand := strings.Replace(strings.Replace(goldens[goldenD+".yaml"], "id: "+goldenD, "id: RX-41-D-51", 1),
		"a servicer shall state in the notice sent to the borrower", "for each such trial or permanent loan modification option", 1)
	listed := "- unit: 1024-41-a\n  prompt: extract-v1\n  prompt_sha256: " + promptSHA() + "\n  inputs: [" + h1 + "]\n  model: " + model + "\n  model_usage: [" + model + "]\n  cli: \"" + cli + "\"\n  on: \"2026-12-01\"\n  ids: [RX-41-D-02]\n  unplaced: []\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"past the staged golden", nil, "RX-41-D-02"},
		{"a person's record at 51", map[string]string{"staging/RX-41-D-51.yaml": hand}, "RX-41-D-02"},
		{"past an ID the manifest lists", map[string]string{units.ManifestPath: listed}, "RX-41-D-03"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t, tc.files)
			if code, out, errOut := stage(t, root, "1024-41-d", output(`[]`, body)); code != 0 {
				t.Fatalf("exit %d, %q, %q", code, out, errOut)
			}
			ls := manifest(t, root)
			if got := ls[len(ls)-1].IDs; !slices.Equal(got, []registry.ID{registry.ID(tc.want)}) {
				t.Errorf("ids %q, want %s", got, tc.want)
			}
		})
	}
}

// TestStageNumbersEndAt50: --stage numbers a name's proposals 01 to 50. A
// record that would be the name's 51st, past what is staged and listed or
// past the output's own records, is a refusal of the output (Y09, exit 1),
// as Y03 is: it names no count, and nothing is written.
func TestStageNumbersEndAt50(t *testing.T) {
	upTo := func(n int) string { // a line listing RX-41-D-02 to RX-41-D-<n>
		var ids []string
		for i := 2; i <= n; i++ {
			ids = append(ids, fmt.Sprintf("RX-41-D-%02d", i))
		}
		return modelLine("1024-41-a", ids...)
	}
	two := strings.Replace(body, "the borrower was not evaluated on other criteria", "for each such trial or permanent loan modification option", 1)
	t.Run("the 50th", func(t *testing.T) {
		root := fixture(t, map[string]string{units.ManifestPath: upTo(49)})
		if code, out, errOut := stage(t, root, "1024-41-d", output(`[]`, body)); code != 0 || out != "staged 1 record\n" {
			t.Fatalf("exit %d, %q, %q", code, out, errOut)
		}
		if ls := manifest(t, root); !slices.Equal(ls[len(ls)-1].IDs, []registry.ID{"RX-41-D-50"}) {
			t.Errorf("ids %q, want RX-41-D-50", ls[len(ls)-1].IDs)
		}
	})
	for _, tc := range []struct {
		name, listed, out, say string
	}{
		{"the 51st, past 50 staged and listed", upTo(50), output(`[]`, body), "records[0]: action.cite: Y09: "},
		{"the 51st, past the output's own", upTo(49), output(`[]`, body, two), "records[1]: action.cite: Y09: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t, map[string]string{units.ManifestPath: tc.listed})
			before := files(t, root)
			code, out, errOut := stage(t, root, "1024-41-d", tc.out)
			if code != 1 || out != "" || !strings.Contains(errOut, tc.say) || strings.Count(errOut, "Y09") != 1 {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, empty, one line saying %q", code, out, errOut, tc.say)
			}
			for _, s := range []string{nonce, "RX-41-", "staging/"} {
				if strings.Contains(errOut, s) {
					t.Errorf("stderr %q holds %q", errOut, s)
				}
			}
			unchanged(t, root, before)
		})
	}
}

// TestStageWaitsForTheLock holds staging/'s lock while --stage runs: the
// writer says when it asks for the lock and when it has it, so the test
// knows it is waiting, and the order of events shows it took the lock only
// after the test released it. No timing window; the writer's goroutine
// touches no t.
func TestStageWaitsForTheLock(t *testing.T) {
	root := fixture(t, nil)
	unlock, err := l0.Lock(filepath.Join(root, "staging"))
	if err != nil {
		t.Fatal(err)
	}
	events := make(chan string, 3)
	extract.SetLock(t, func(dir string) (func(), error) {
		events <- "asked"
		u, err := l0.Lock(dir)
		events <- "locked"
		return u, err
	})
	from := filepath.Join(t.TempDir(), "out.json")
	if err := os.WriteFile(from, []byte(output(`[]`, body)), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan int)
	go func() {
		done <- extract.Main(ecfr.Corpus, root, []string{"--stage", "1024-41-d", "--attempt", "1", "--inputs", h1,
			"--model", model, "--cli", cli, "--from", from}, io.Discard, io.Discard)
	}()
	select {
	case e := <-events:
		if e != "asked" {
			t.Fatalf("first event %q, want asked", e)
		}
	case code := <-done:
		t.Fatalf("exit %d without asking for staging/'s lock", code)
	}
	events <- "released"
	unlock()
	if code := <-done; code != 0 {
		t.Errorf("exit %d after the lock was released", code)
	}
	if a, b := <-events, <-events; a != "released" || b != "locked" {
		t.Errorf("events after asking: %q, %q; want released, then locked", a, b)
	}
}

func TestStageRemovesLeftovers(t *testing.T) {
	root := fixture(t, map[string]string{"staging/.fetch-123": "x", "stages/02-extract/.fetch-456": "x"})
	if code, _, errOut := stage(t, root, "1024-41-d", output(`[]`, body)); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, p := range []string{"staging/.fetch-123", "stages/02-extract/.fetch-456"} {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p))); err == nil {
			t.Errorf("%s left", p)
		}
	}
}
