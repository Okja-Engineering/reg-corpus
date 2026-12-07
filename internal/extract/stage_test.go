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
	"crypto/sha256"
	"encoding/hex"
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

// output is the claude CLI's --output-format json result with records and
// unplaced as its structured output.
func output(unplaced string, records ...string) string {
	return `{"type":"result","subtype":"success","is_error":false,"result":"","structured_output":{"records":[` +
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
		Model: model, CLI: cli, On: "2026-12-10", IDs: []registry.ID{"RX-41-D-02"},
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
		slices.Equal(a.Inputs, b.Inputs) && a.Model == b.Model && a.CLI == b.CLI && a.On == b.On &&
		slices.Equal(a.IDs, b.IDs) && slices.Equal(a.Unplaced, b.Unplaced)
}

func TestStageAppendsAndRecordsAttempts(t *testing.T) {
	root := fixture(t, nil)
	two := strings.Replace(body, "the borrower was not evaluated on other criteria", "for each such trial or permanent loan modification option", 1)
	if code, out, errOut := stage(t, root, "1024-41-d", output(`[]`, body, two), h1, h2); code != 0 || out != "staged 2 records\n" {
		t.Fatalf("exit %d, %q, %q", code, out, errOut)
	}
	g := `{"title":"Fixture proposal","modality":"obligation","duty_holder":"test party","action":{"summary":"fixture action","cite":"1024-41-g","text":"a servicer shall not move for foreclosure judgment or order of sale"}}`
	if code, out, errOut := stage(t, root, "1024-41-g", output(`[{"anchor":"1024-41-g-1","code":"no_duty"}]`, g)); code != 0 || out != "staged 1 record\n" {
		t.Fatalf("exit %d, %q, %q", code, out, errOut)
	}
	ls := manifest(t, root)
	if len(ls) != 2 || !slices.Equal(ls[0].Inputs, []string{h1, h2}) || !slices.Equal(ls[0].IDs, []registry.ID{"RX-41-D-02", "RX-41-D-03"}) {
		t.Errorf("first line %+v", ls[0])
	}
	if len(ls) == 2 && (!slices.Equal(ls[1].IDs, []registry.ID{"RX-41-G-01"}) || !slices.Equal(ls[1].Unplaced, []units.Unplaced{{Anchor: "1024-41-g-1", Code: "no_duty"}})) {
		t.Errorf("second line %+v", ls[1])
	}
}

func TestStageRefuses(t *testing.T) {
	var cases []struct {
		name  string
		files map[string]string
		unit  string
		out   string
		code  int
		say   []string
	}
	add := func(name string, files map[string]string, unit, out string, code int, say ...string) {
		cases = append(cases, struct {
			name  string
			files map[string]string
			unit  string
			out   string
			code  int
			say   []string
		}{name, files, unit, out, code, say})
	}
	for _, k := range append(slices.DeleteFunc(registry.EnvelopeKeys(), func(k string) bool { return k == "title" }), "name") {
		add("Y01 "+k, nil, "1024-41-d", output(`[]`, withKey(k, `"`+nonce+`"`)), 1, "records[0]: "+k+": Y01: ")
	}
	noAction := `{"title":"` + nonce + `","modality":"obligation","duty_holder":"test party"}`
	elsewhere := strings.Replace(body, `"cite":"1024-41-d","text":"the borrower was not evaluated on other criteria"`,
		`"cite":"1024-30-d","text":"A confirmed successor in interest shall be considered a borrower"`, 1)
	add("Y02 another section", nil, "1024-41-d", output(`[]`, elsewhere), 1, "records[0]: action.cite: Y02: ")
	add("Y02 no action", nil, "1024-41-d", output(`[]`, noAction), 1, "records[0]: action.cite: Y02: ")
	add("Y03 a registry record", map[string]string{"registry/records/RX-41-D-07.yaml": "x\n"}, "1024-41-d", output(`[]`, body), 1, "records[0]: action.cite: Y03: ")
	add("Y03 a rejected line", map[string]string{"registry/verify.log": "RX-41-D-05, 1, , tester, 2026-11-21, proposal_review\n"},
		"1024-41-d", output(`[]`, body), 1, "records[0]: action.cite: Y03: ")
	bad := strings.Replace(body, "not evaluated on other", "never evaluated on other", 1)
	add("a bad quote, second of two", nil, "1024-41-d", output(`[]`, body, bad), 1, "records[1]: action.text: Q06: ")
	dup := strings.Replace(body, body[strings.Index(body, `"action":`)+len(`"action":`):len(body)-1], goldenAction, 1)
	add("a duplicate of a staged golden", nil, "1024-41-d", output(`[]`, dup), 1, "records[0]: action: D01: ")
	add("a schema problem", nil, "1024-41-d", output(`[]`, strings.Replace(body, `"modality":"obligation"`, `"modality":"`+nonce+`"`, 1)), 1, "records[0]: modality: E03: ")
	add("a second run for the unit", map[string]string{units.ManifestPath: "- unit: 1024-41-d\n  hand_written: true\n"},
		"1024-41-d", output(`[]`, body), 1, units.ManifestPath+": [1]: M03: ")
	other := "- unit: 1024-41-a\n  prompt: extract-v1\n  prompt_sha256: " + promptSHA() + "\n  inputs: [" + h1 + "]\n  model: other-model\n  cli: \"" + cli + "\"\n  on: \"2026-12-01\"\n  ids: []\n  unplaced: []\n"
	add("another model than the manifest's", map[string]string{units.ManifestPath: other}, "1024-41-d", output(`[]`, body), 1, "--model")
	add("another prompt than the manifest's", map[string]string{units.ManifestPath: strings.Replace(strings.Replace(other, "other-model", model, 1), promptSHA(), h2, 1)},
		"1024-41-d", output(`[]`, body), 1, "prompts/extract-v1.md")
	add("an unparsable manifest", map[string]string{units.ManifestPath: "unit: [\n"}, "1024-41-d", output(`[]`, body), 1, units.ManifestPath+": <document>: M01: ")
	add("a bad unplaced code", nil, "1024-41-d", output(`[{"anchor":"1024-41-d","code":"`+nonce+`"}]`), 1, ": M01: ")
	add("not JSON", nil, "1024-41-d", nonce+"{", 1, "structured_output")
	add("no structured output", nil, "1024-41-d", `{"type":"result","is_error":true,"result":"`+nonce+`"}`, 1, "structured_output")
	add("records not a list", nil, "1024-41-d", `{"structured_output":{"records":{},"unplaced":[]}}`, 1, "structured_output")
	add("a unit not listed", nil, "1024-41-b-1", output(`[]`, body), 1, "not a unit of")
	add("no prompt", map[string]string{"prompts/extract-v1.md": ""}, "1024-41-d", output(`[]`, body), 1, "prompts/extract-v1.md")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t, tc.files)
			if tc.name == "no prompt" {
				os.Remove(filepath.Join(root, "prompts", "extract-v1.md"))
			}
			before := files(t, root)
			code, out, errOut := stage(t, root, tc.unit, tc.out)
			if code != tc.code || out != "" {
				t.Errorf("exit %d, stdout %q; want %d, empty", code, out, tc.code)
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
