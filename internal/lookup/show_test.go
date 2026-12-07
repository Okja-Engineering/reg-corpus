// Tests for `regcorpus show [--staging] [--json] <ID>[@rev]` (R8; plan step
// 15, ADR 0022) on corpus roots made in t.TempDir() from the committed
// sources (storedEvery) and fixture records. The fixtures carry no claim
// about the regulation: their quotes, titles and summaries are placeholder
// words, and their anchor IDs are real only so that show can resolve them.
// What show prints and in which order, the anchor rules that apply, @rev,
// the blind-sample gate of --staging (nothing from a staged file before
// every blind-sample ID has its blind_rederive line), and what it refuses.
package lookup_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

const (
	obl1  = "RX-41-SHOWOBL-01"
	obl2  = "RX-41-SHOWOBL-02"
	rule1 = "RX-41-SHOWRULE-01"
	rule2 = "RX-41-SHOWRULE-02"
	rule3 = "RX-41-SHOWRULE-03"
	rule4 = "RX-41-SHOWRULE-04"
	stg1  = "RX-41-SHOWSTG-01"
	// sentinel is in every staged fixture's title, summaries and quotes:
	// no stream may hold it while the gate is shut.
	sentinel = "SENTINEL"
)

// verified is the verification block of a fixture in registry/records/.
const verified = "verification: { level: text-verified, by: Test Person, on: 2026-12-06, method: proposal_review }\n"

// fetched is the verification block of a staged fixture.
const fetched = "verification: { level: fetched }\n"

// obligation is a fixture obligation: rev, title, its action's cite and,
// with a deadline, a calendar term citing 1024-41-b-2-i-B and 1024-31-day.
func obligation(id string, rev int, title, cite string, deadline bool, verification string) string {
	s := fmt.Sprintf(`id: %s
rev: %d
prompt_version: extract-v1
kind: obligation
status: active
title: %s
modality: obligation
duty_holder: test party
action: { summary: %s action, cite: %s, text: "alpha bravo charlie delta %s" }
`, id, rev, title, title, cite, title)
	if deadline {
		s += `deadline:
  amount: 71
  day_type: calendar
  day_type_cite: 1024-31-day
  anchor_event: delinquency_start
  direction: after
  bound: floor
  inclusive: true
  cite: 1024-41-b-2-i-B
  text: "echo foxtrot golf hotel"
`
	}
	return s + verification
}

// anchorRule is a fixture anchor rule with status, applying to appliesTo,
// its effect citing 1024-30-d.
func anchorRule(id, status, title, appliesTo, verification string) string {
	s := fmt.Sprintf(`id: %s
rev: 1
prompt_version: manual
kind: anchor_rule
status: %s
`, id, status)
	if status == "superseded" {
		s += "superseded_by: [" + rule1 + "]\n"
	}
	return s + fmt.Sprintf(`title: %s
effect: { summary: %s effect, cite: 1024-30-d, text: "alpha bravo charlie delta %s" }
applies_to: [%s]
`, title, title, title, appliesTo) + verification
}

// showRoot is a corpus root holding the committed sources and files, by
// slash path: registry/records/ holds obl1 (rev 7, with a calendar
// deadline), obl2, the active rule1 applying to obl1, and rule2 (withdrawn)
// and rule3 (superseded), which list obl1 but no longer apply; staging/
// holds rule4, an active rule listing obl1, and stg1, a proposal; then
// files, each replacing or adding a file ("" removes one).
func showRoot(t *testing.T, files map[string]string) string {
	t.Helper()
	root := storedEvery(t)
	base := map[string]string{
		"registry/records/" + obl1 + ".yaml":  obligation(obl1, 7, "Show obligation one", "1024-41-b-2-i", true, verified),
		"registry/records/" + obl2 + ".yaml":  obligation(obl2, 1, "Show obligation two", "1024-30-d", false, verified),
		"registry/records/" + rule1 + ".yaml": anchorRule(rule1, "active", "Show rule one", obl1, verified),
		"registry/records/" + rule2 + ".yaml": anchorRule(rule2, "withdrawn", "Show rule two", obl1, verified),
		"registry/records/" + rule3 + ".yaml": anchorRule(rule3, "superseded", "Show rule three", obl1, verified),
		"staging/" + rule4 + ".yaml":          anchorRule(rule4, "active", sentinel+" rule four", obl1, fetched),
		"staging/" + stg1 + ".yaml":           obligation(stg1, 1, sentinel+" staged", "1024-41-b-2-i", false, fetched),
		"staging/.gitkeep":                    "",
	}
	for p, b := range files {
		base[p] = b
	}
	for p, b := range base {
		if b == "" && p != "staging/.gitkeep" {
			continue
		}
		put(t, root, p, []byte(b))
	}
	return root
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// byHash is ids ascending by the sha256 of each.
func byHash(ids ...string) []string {
	out := slices.Clone(ids)
	slices.SortFunc(out, func(a, b string) int { return strings.Compare(sha(a), sha(b)) })
	return out
}

// sampleLine is verify.log's sample line listing ids, drawn from a set of n.
func sampleLine(n int, ids ...string) string {
	return fmt.Sprintf("blind_sample, Test Person, 2026-12-06, %d, %s\n", n, strings.Join(byHash(ids...), ", "))
}

// blindLine is id's blind_rederive line: accepted (agree) or rejected
// (disagree, with no record sha256).
func blindLine(id string, accepted bool) string {
	if accepted {
		return id + ", 1, " + sha(id) + ", Test Person, 2026-12-06, blind_rederive, agree\n"
	}
	return id + ", 1, , Test Person, 2026-12-06, blind_rederive, disagree\n"
}

// openLog is a verify.log whose one blind-sample ID has its line: the gate
// is open.
var openLog = sampleLine(1, "RX-41-SHOWBLIND-01") + blindLine("RX-41-SHOWBLIND-01", true)

func show(c lookup.Corpus, args ...string) (code int, stdout, stderr string) {
	var out, errw writes
	code = lookup.ShowMain(c, args, sink.New(&out), sink.New(&errw))
	return code, out.String(), errw.String()
}

// block is a record as show prints it, then each of its anchors, given in
// the order show must print them: the header, MarshalRecord's lines, and a
// block per anchor of its ID, its own text as Corpus.Anchor resolves it,
// and its sha256, blocks separated by an empty line.
func block(t *testing.T, c lookup.Corpus, root, path string, anchors ...string) string {
	t.Helper()
	r, err := registry.ParseRecord(committedAt(t, root, path))
	if err != nil {
		t.Fatal(err)
	}
	y, err := registry.MarshalRecord(*r)
	if err != nil {
		t.Fatal(err)
	}
	s := fmt.Sprintf("%s@%d %s\n%s", r.ID, r.Rev, path, y)
	for _, id := range anchors {
		a, err := c.Anchor(id)
		if err != nil {
			t.Fatal(err)
		}
		s += "\n" + id + "\n" + a.Text + "\nsha256: " + a.SHA256 + "\n"
	}
	return s
}

func committedAt(t *testing.T, root, slash string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(slash)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestShowPrintsARecord (R8 acceptance): the record, its anchors in
// Anchors' order (a calendar term's day_type_cite among them), then the
// active anchor rules that list it, in ID order, each with its anchors: not
// the withdrawn or superseded rule that lists it, nor the staged one.
func TestShowPrintsARecord(t *testing.T) {
	root := showRoot(t, nil)
	c := withComments(root)
	code, stdout, stderr := show(c, obl1)
	want := block(t, c, root, "registry/records/"+obl1+".yaml", "1024-31-day", "1024-41-b-2-i", "1024-41-b-2-i-B") +
		"\nanchor rules: " + rule1 + "\n\n" +
		block(t, c, root, "registry/records/"+rule1+".yaml", "1024-30-d")
	if code != 0 || stdout != want || stderr != "" {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant exit 0, stdout:\n%s", code, stderr, stdout, want)
	}
	code, stdout, _ = show(c, obl2)
	want = block(t, c, root, "registry/records/"+obl2+".yaml", "1024-30-d") + "\nanchor rules: none\n"
	if code != 0 || stdout != want {
		t.Errorf("no rules: exit %d, stdout:\n%s\nwant:\n%s", code, stdout, want)
	}
	// Two active rules print in ID order.
	root = showRoot(t, map[string]string{"registry/records/RX-41-SHOWRULE-00.yaml": anchorRule("RX-41-SHOWRULE-00", "active", "Show rule zero", obl1, verified)})
	if _, stdout, _ = show(withComments(root), obl1); !strings.Contains(stdout, "\nanchor rules: RX-41-SHOWRULE-00 "+rule1+"\n") {
		t.Errorf("two rules: %s", stdout)
	}
}

// TestShowPlainBytes: show's plain output, byte for byte, for a record with
// no anchor rule: the header line, the record as canonical block YAML
// (indented two spaces, a list two more under its key, the date-shaped on
// quoted), an empty line, the anchor block, an empty line and "anchor
// rules: none". Only the anchor's own text and sha256 come from the corpus.
func TestShowPlainBytes(t *testing.T) {
	c := withComments(showRoot(t, nil))
	a, err := c.Anchor("1024-30-d")
	if err != nil {
		t.Fatal(err)
	}
	want := `RX-41-SHOWOBL-02@1 registry/records/RX-41-SHOWOBL-02.yaml
id: RX-41-SHOWOBL-02
rev: 1
prompt_version: extract-v1
kind: obligation
status: active
title: Show obligation two
modality: obligation
duty_holder: test party
action:
  summary: Show obligation two action
  cite:
    - 1024-30-d
  text: alpha bravo charlie delta Show obligation two
verification:
  level: text-verified
  by: Test Person
  on: "2026-12-06"
  method: proposal_review

1024-30-d
` + a.Text + `
sha256: ` + a.SHA256 + `

anchor rules: none
`
	if code, stdout, stderr := show(c, obl2); code != 0 || stdout != want || stderr != "" {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant exit 0, stdout:\n%s", code, stderr, stdout, want)
	}
}

// showJSON is --json's object.
type showJSON struct {
	Path    string          `json:"path"`
	Record  json.RawMessage `json:"record"`
	Anchors []struct {
		Anchor, Text, SHA256 string
	} `json:"anchors"`
	AnchorRules []struct {
		Path    string          `json:"path"`
		Record  json.RawMessage `json:"record"`
		Anchors []struct{ Anchor, Text, SHA256 string }
	} `json:"anchor_rules"`
}

// TestShowJSON: one line, a JSON object whose record is the record's JSON
// form, whose anchors' texts are Corpus.Anchor's byte for byte, and whose
// anchor_rules is [] when none apply.
func TestShowJSON(t *testing.T) {
	root := showRoot(t, nil)
	c := withComments(root)
	code, stdout, stderr := show(c, "--json", obl1)
	if code != 0 || stderr != "" || strings.Count(stdout, "\n") != 1 {
		t.Fatalf("exit %d, stderr %q, stdout %q; want one line", code, stderr, stdout)
	}
	var got showJSON
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatal(err)
	}
	r, err := registry.ParseRecord(committedAt(t, root, "registry/records/"+obl1+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "registry/records/"+obl1+".yaml" || string(got.Record) != string(want) {
		t.Errorf("path %q, record %s; want %s", got.Path, got.Record, want)
	}
	var ids []string
	for _, a := range got.Anchors {
		ids = append(ids, a.Anchor)
		an, err := c.Anchor(a.Anchor)
		if err != nil || a.Text != an.Text || a.SHA256 != an.SHA256 {
			t.Errorf("%s: %q %s; want %q %s (%v)", a.Anchor, a.Text, a.SHA256, an.Text, an.SHA256, err)
		}
	}
	if !slices.Equal(ids, []string{"1024-31-day", "1024-41-b-2-i", "1024-41-b-2-i-B"}) {
		t.Errorf("anchors %v", ids)
	}
	if len(got.AnchorRules) != 1 || got.AnchorRules[0].Path != "registry/records/"+rule1+".yaml" ||
		len(got.AnchorRules[0].Anchors) != 1 || got.AnchorRules[0].Anchors[0].Anchor != "1024-30-d" {
		t.Errorf("anchor_rules %+v", got.AnchorRules)
	}
	if _, stdout, _ = show(c, "--json", obl2); !strings.HasSuffix(stdout, `"anchor_rules":[]}`+"\n") {
		t.Errorf("no rules: %s", stdout)
	}
}

// TestShowRev: ID@rev prints the stored revision; another, below or above
// it, is exit 1, and
// neither stream holds the stored one's number (7); an argument that is
// neither an ID nor ID@rev is a usage error.
func TestShowRev(t *testing.T) {
	c := withComments(showRoot(t, nil))
	_, plain, _ := show(c, obl1)
	if code, stdout, _ := show(c, obl1+"@7"); code != 0 || stdout != plain {
		t.Errorf("@7: exit %d; want the record", code)
	}
	for _, rev := range []string{"2", "8"} { // below and above the stored 7
		code, stdout, stderr := show(c, obl1+"@"+rev)
		want := "regcorpus show: registry/records/" + obl1 + ".yaml holds another revision than " + rev + "; the corpus keeps one revision of a record, and an earlier one is in git history or a release\n"
		if code != 1 || stdout != "" || stderr != want || strings.Contains(stdout+stderr, "7") {
			t.Errorf("@%s: exit %d, stdout %q, stderr %q; want 1, %q", rev, code, stdout, stderr, want)
		}
	}
	for _, arg := range []string{"rx-41-showobl-01", obl1 + "@", obl1 + "@0", obl1 + "@07", "1024-41-a"} {
		if code, stdout, stderr := show(c, arg); code != 2 || stdout != "" || !strings.HasPrefix(stderr, "regcorpus show: ") || !strings.Contains(stderr, "usage: regcorpus show") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q; want 2 and the usage", arg, code, stdout, stderr)
		}
	}
}

// TestShowWhichStore: registry mode never reads staging/, so a staged ID is
// "no record" with a hint that says nothing of whether a staged file
// exists; --staging reads the staged file of an ID in both stores, and an
// ID only in registry/records/ is "no staged record", once the gate is
// open; while it is shut, the gate decides first.
func TestShowWhichStore(t *testing.T) {
	hint := "; a staged record is read with --staging\n"
	c := withComments(showRoot(t, map[string]string{"registry/verify.log": openLog}))
	for _, id := range []string{stg1, "RX-41-NOSUCH-01"} {
		code, stdout, stderr := show(c, id)
		if want := "regcorpus show: no record " + id + " in registry/records/" + hint; code != 1 || stdout != "" || stderr != want {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want 1, %q", id, code, stdout, stderr, want)
		}
	}
	both := withComments(showRoot(t, map[string]string{
		"registry/verify.log":        openLog,
		"staging/" + obl2 + ".yaml":  obligation(obl2, 2, "Show staged two", "1024-30-d", false, fetched),
		"staging/" + rule4 + ".yaml": "",
		"staging/" + stg1 + ".yaml":  "",
	}))
	if code, stdout, _ := show(both, "--staging", obl2); code != 0 || !strings.HasPrefix(stdout, obl2+"@2 staging/"+obl2+".yaml\n") || !strings.Contains(stdout, "Show staged two") {
		t.Errorf("--staging, in both stores: exit %d, stdout:\n%s", code, stdout)
	}
	code, stdout, stderr := show(both, "--staging", obl1)
	want := "regcorpus show: no staged record " + obl1 + " in staging/; a verified record is read without --staging\n"
	if code != 1 || stdout != "" || stderr != want {
		t.Errorf("--staging, registry only: exit %d, stdout %q, stderr %q; want 1, %q", code, stdout, stderr, want)
	}
	shut := withComments(showRoot(t, nil))
	if code, stdout, stderr := show(shut, "--staging", obl1); code != 1 || stdout != "" || !strings.HasPrefix(stderr, "regcorpus show: withheld: ") {
		t.Errorf("--staging, registry only, gate shut: exit %d, stdout %q, stderr %q; want the gate's message", code, stdout, stderr)
	}
}

// TestShowStagingGate (F8; M3, M4): --staging prints no staged record
// until verify.log holds the sample line and every ID in it has a
// blind_rederive line, of any verdict; until then it exits 1 naming only
// counts, having read no staged file, and no stream holds anything of a
// staged record. The sample is the line's, never recomputed.
func TestShowStagingGate(t *testing.T) {
	blind := []string{"RX-41-SHOWBLIND-01", "RX-41-SHOWBLIND-02", "RX-41-SHOWBLIND-03", "RX-41-SHOWBLIND-04", "RX-41-SHOWBLIND-05"}
	notStarted := "regcorpus show: withheld: registry/verify.log has no blind-sample line yet (stage 03 has not started); show --staging prints no staged record until every blind-sample ID has its blind_rederive line (stages 02 and 03)\n"
	counts := "regcorpus show: withheld: 3 of 5 blind-sample IDs have no blind_rederive line in registry/verify.log; show --staging prints no staged record until every one has (stage 03)\n"
	twoLogged := sampleLine(50, blind...) + blindLine(blind[0], true) + blindLine(blind[3], false)
	for _, tc := range []struct {
		name   string
		files  map[string]string
		code   int
		stderr string // exact, or with doesn't, a prefix
	}{
		{"no verify.log", nil, 1, notStarted},
		{"verify.log without a sample line", map[string]string{"registry/verify.log": obl1 + ", 7, " + sha(obl1) + ", Test Person, 2026-12-06, proposal_review\n"}, 1, notStarted},
		{"a blind-sample ID with no blind_rederive line", map[string]string{"registry/verify.log": twoLogged}, 1, counts},
		{"a staged file that doesn't parse, the gate shut", map[string]string{
			"registry/verify.log":       twoLogged,
			"staging/" + stg1 + ".yaml": "id: [" + sentinel + "\n",
		}, 1, counts},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := withComments(showRoot(t, tc.files))
			for _, args := range [][]string{{"--staging", stg1}, {"--staging", "--json", rule4}, {"--staging", blind[0]}, {"--staging", stg1 + "@1"}} {
				code, stdout, stderr := show(c, args...)
				if code != tc.code || stdout != "" || stderr != tc.stderr {
					t.Errorf("%v: exit %d, stdout %q, stderr %q; want %d, %q", args, code, stdout, stderr, tc.code, tc.stderr)
				}
				if strings.Contains(stdout+stderr, sentinel) {
					t.Errorf("%v: a staged record's text reached a stream", args)
				}
			}
		})
	}
	// A proposal_review line for a sample ID before its blind line opens
	// nothing: the log doesn't parse (P09), and show refuses it.
	c := withComments(showRoot(t, map[string]string{"registry/verify.log": sampleLine(1, blind[0]) +
		blind[0] + ", 1, " + sha(blind[0]) + ", Test Person, 2026-12-06, proposal_review\n"}))
	if code, stdout, stderr := show(c, "--staging", stg1); code != 1 || stdout != "" || stderr != "regcorpus show: registry/verify.log doesn't parse; run regcorpus check\n" {
		t.Errorf("a proposal_review line first: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	// Every sample ID has its line, accepted or rejected: the gate opens.
	all := sampleLine(50, blind...)
	for i, id := range blind {
		all += blindLine(id, i%2 == 0)
	}
	c = withComments(showRoot(t, map[string]string{"registry/verify.log": all}))
	if code, stdout, stderr := show(c, "--staging", stg1); code != 0 || !strings.HasPrefix(stdout, stg1+"@1 staging/"+stg1+".yaml\n") || stderr != "" {
		t.Errorf("gate open: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// TestShowGateConditions: the gate's own conditions. One blind-sample ID
// with no blind_rederive line is enough to withhold; the gate is judged
// before staging/ is listed, so while it is shut no stream names a staged
// entry, even one the staged-file rule refuses; and verify.log is read only
// as a regular file: a symlink to a log that would open the gate, or a
// directory, refuses, and nothing staged is printed.
func TestShowGateConditions(t *testing.T) {
	two := []string{"RX-41-SHOWBLIND-01", "RX-41-SHOWBLIND-02"}
	hidden := "RX-41-SHOWHIDDEN-01" // a staged ID outside the sample
	notRegular := "regcorpus show: registry/verify.log is not a regular file; run regcorpus check\n"
	for _, tc := range []struct {
		name   string
		files  map[string]string
		edit   func(t *testing.T, root string)
		stderr string
	}{
		{"one sample ID without its line", map[string]string{"registry/verify.log": sampleLine(20, two...) + blindLine(two[0], true)}, nil,
			"regcorpus show: withheld: 1 of 2 blind-sample IDs have no blind_rederive line in registry/verify.log; show --staging prints no staged record until every one has (stage 03)\n"},
		{"a misnamed staged entry, the gate shut", map[string]string{"staging/" + hidden + ".yml": "x\n"}, nil,
			"regcorpus show: withheld: registry/verify.log has no blind-sample line yet (stage 03 has not started); show --staging prints no staged record until every blind-sample ID has its blind_rederive line (stages 02 and 03)\n"},
		{"verify.log a symlink to an open log", map[string]string{"elsewhere/verify.log": openLog}, func(t *testing.T, root string) {
			if err := os.Symlink(filepath.Join(root, "elsewhere", "verify.log"), filepath.Join(root, "registry", "verify.log")); err != nil {
				t.Fatal(err)
			}
		}, notRegular},
		{"verify.log a directory", nil, func(t *testing.T, root string) {
			if err := os.Mkdir(filepath.Join(root, "registry", "verify.log"), 0o755); err != nil {
				t.Fatal(err)
			}
		}, notRegular},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := showRoot(t, tc.files)
			if tc.edit != nil {
				tc.edit(t, root)
			}
			code, stdout, stderr := show(withComments(root), "--staging", stg1)
			if code != 1 || stdout != "" || stderr != tc.stderr {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, %q", code, stdout, stderr, tc.stderr)
			}
			if strings.Contains(stdout+stderr, sentinel) || strings.Contains(stdout+stderr, hidden) {
				t.Errorf("a staged record or ID reached a stream: %q", stdout+stderr)
			}
		})
	}
}

// TestShowSampleIsFixed (M3): with the gate open, a proposal staged after
// the sample line, whose ID's sha256 is lower than the sample ID's, so a
// recomputed sample would take it, never enters the sample: the gate stays
// open, and it, a listed ID's staged file and an earlier proposal print.
func TestShowSampleIsFixed(t *testing.T) {
	listed := "RX-41-SHOWBLIND-01"
	late := ""
	for i := 1; i < 100 && late == ""; i++ {
		if id := fmt.Sprintf("RX-41-SHOWLATE-%02d", i); sha(id) < sha(listed) {
			late = id
		}
	}
	if late == "" {
		t.Fatal("no late ID hashes below the sample's")
	}
	c := withComments(showRoot(t, map[string]string{
		"registry/verify.log":         openLog,
		"staging/" + late + ".yaml":   obligation(late, 1, "Show late", "1024-30-d", false, fetched),
		"staging/" + listed + ".yaml": obligation(listed, 1, "Show listed", "1024-30-d", false, fetched),
	}))
	for _, id := range []string{late, listed, stg1} {
		if code, stdout, stderr := show(c, "--staging", id); code != 0 || !strings.HasPrefix(stdout, id+"@1 staging/") || stderr != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want it printed", id, code, stdout, stderr)
		}
	}
}

// TestShowStagingAnchorRules (F11): --staging finds anchor rules in the
// staging view, every staged file and every registry file no staged file
// shadows: staged rules and a registry rule all print, in ID order (a
// staged one first, then the registry's, then a staged one), and a
// registry rule shadowed by a staged file of its ID prints as staged.
func TestShowStagingAnchorRules(t *testing.T) {
	const rule0 = "RX-41-SHOWRULE-00"
	staged := withComments(showRoot(t, map[string]string{
		"registry/verify.log":        openLog,
		"staging/" + obl1 + ".yaml":  obligation(obl1, 8, "Show staged one", "1024-41-b-2-i", false, fetched),
		"staging/" + rule0 + ".yaml": anchorRule(rule0, "active", "Show staged rule zero", obl1, fetched),
	}))
	_, stdout, _ := show(staged, "--staging", obl1)
	if !strings.Contains(stdout, "\nanchor rules: "+rule0+" "+rule1+" "+rule4+"\n") ||
		!strings.Contains(stdout, "\n"+rule1+"@1 registry/records/"+rule1+".yaml\n") || !strings.Contains(stdout, "\n"+rule4+"@1 staging/"+rule4+".yaml\n") {
		t.Errorf("staged and registry rules:\n%s", stdout)
	}
	shadowed := withComments(showRoot(t, map[string]string{
		"registry/verify.log":        openLog,
		"staging/" + obl1 + ".yaml":  obligation(obl1, 8, "Show staged one", "1024-41-b-2-i", false, fetched),
		"staging/" + rule1 + ".yaml": anchorRule(rule1, "active", "Show staged rule one", obl1, fetched),
	}))
	_, stdout, _ = show(shadowed, "--staging", obl1)
	if !strings.Contains(stdout, "\n"+rule1+"@1 staging/"+rule1+".yaml\n") || strings.Contains(stdout, "registry/records/"+rule1) || !strings.Contains(stdout, "Show staged rule one") {
		t.Errorf("a shadowed registry rule:\n%s", stdout)
	}
}

// TestShowRefuses: a record file in the store that doesn't parse, the
// record's id not its file's name, the record or another a symlink (each
// read only as a regular file), a cite that doesn't resolve, the record's
// or an applying anchor rule's (no rule that applies is dropped), a stored
// source that refuses, an entry the staged-file rule refuses (with
// --staging, the gate open), and registry/, registry/records/ or staging/
// a symlink, each exit 1 with nothing printed and no record's content in
// either stream; not the corpus root exits 2.
func TestShowRefuses(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		edit  func(t *testing.T, root string)
		args  []string
		say   string // in stderr
	}{
		{"another record that doesn't parse", map[string]string{"registry/records/RX-41-SHOWBAD-01.yaml": "id: [\n"}, nil,
			[]string{obl2}, "regcorpus show: cannot list the anchor rules that apply: registry/records/RX-41-SHOWBAD-01.yaml doesn't parse; run regcorpus check\n"},
		{"the record doesn't parse", map[string]string{"registry/records/" + obl2 + ".yaml": "id: [\n"}, nil,
			[]string{obl2}, "regcorpus show: registry/records/" + obl2 + ".yaml doesn't parse: "},
		{"its id is not its name", map[string]string{"registry/records/" + obl2 + ".yaml": obligation(rule4, 1, "Show misnamed", "1024-30-d", false, verified)}, nil,
			[]string{obl2}, "regcorpus show: registry/records/" + obl2 + ".yaml: its id is not " + obl2 + ", its file's name; run regcorpus check\n"},
		{"another record whose id is not its name", map[string]string{"registry/records/RX-41-SHOWBAD-01.yaml": anchorRule(rule4, "active", "Show misnamed rule", obl2, verified)}, nil,
			[]string{obl2}, "regcorpus show: cannot list the anchor rules that apply: registry/records/RX-41-SHOWBAD-01.yaml: its id is not RX-41-SHOWBAD-01, its file's name; run regcorpus check\n"},
		{"an applying rule's cite that doesn't resolve", map[string]string{"registry/records/" + rule1 + ".yaml": strings.Replace(anchorRule(rule1, "active", "Show rule one", obl1, verified), "1024-30-d", "1024-30-zz", 1)}, nil,
			[]string{obl1}, "regcorpus show: registry/records/" + rule1 + ".yaml: anchor 1024-30-zz: "},
		{"the record a symlink", nil, func(t *testing.T, root string) { moveAndLink(t, root, "registry/records/"+obl1+".yaml") },
			[]string{obl1}, "regcorpus show: registry/records/" + obl1 + ".yaml is not a regular file; run regcorpus check\n"},
		{"another record a symlink", nil, func(t *testing.T, root string) { moveAndLink(t, root, "registry/records/"+rule2+".yaml") },
			[]string{obl1}, "regcorpus show: cannot list the anchor rules that apply: registry/records/" + rule2 + ".yaml is not a regular file; run regcorpus check\n"},
		{"a cite that doesn't resolve", map[string]string{"registry/records/" + obl2 + ".yaml": obligation(obl2, 1, "Show unresolved", "1024-41-zz", false, verified)}, nil,
			[]string{obl2}, "regcorpus show: registry/records/" + obl2 + ".yaml: anchor 1024-41-zz: "},
		{"a stored source that refuses", nil, func(t *testing.T, root string) {
			put(t, root, treePath, append(committed(t, treePath), ' '))
		}, []string{obl1}, "regcorpus show: registry/records/" + obl1 + ".yaml: anchor 1024-41-b-2-i: "},
		{"a staged entry the rule refuses", map[string]string{"registry/verify.log": openLog, "staging/notes.txt": "x\n"}, nil,
			[]string{"--staging", stg1}, "regcorpus show: staging/ holds an entry other than .gitkeep and regular <ID>.yaml files: "},
		{"registry/ a symlink", nil, func(t *testing.T, root string) { moveAndLink(t, root, "registry") },
			[]string{obl1}, "regcorpus show: registry is not a real directory"},
		{"registry/records/ a symlink", nil, func(t *testing.T, root string) { moveAndLink(t, root, "registry/records") },
			[]string{obl1}, "regcorpus show: registry/records is not a real directory"},
		{"staging/ a symlink", map[string]string{"registry/verify.log": openLog}, func(t *testing.T, root string) { moveAndLink(t, root, "staging") },
			[]string{"--staging", stg1}, "regcorpus show: staging is not a real directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := showRoot(t, tc.files)
			if tc.edit != nil {
				tc.edit(t, root)
			}
			code, stdout, stderr := show(withComments(root), tc.args...)
			if code != 1 || stdout != "" || !strings.HasPrefix(stderr, tc.say) {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, %q", code, stdout, stderr, tc.say)
			}
			for _, s := range []string{"alpha bravo", sentinel, "Show "} {
				if strings.Contains(stderr, s) {
					t.Errorf("stderr holds a record's text %q: %q", s, stderr)
				}
			}
		})
	}
	code, stdout, stderr := show(withComments(t.TempDir()), obl1)
	if code != 2 || stdout != "" || !strings.HasPrefix(stderr, "regcorpus show: ") || !strings.Contains(stderr, "is not a corpus root") {
		t.Errorf("not the corpus root: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// moveAndLink moves root's directory at slash path p aside and puts a
// symlink to it in its place.
func moveAndLink(t *testing.T, root, p string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(p))
	aside := full + "-real"
	if err := os.Rename(full, aside); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(aside, full); err != nil {
		t.Fatal(err)
	}
}

// TestShowUsage: -h prints the usage, exit 0; no ID, two, or an unknown
// flag is a usage error, exit 2.
func TestShowUsage(t *testing.T) {
	c := withComments(showRoot(t, nil))
	code, stdout, stderr := show(c, "-h")
	if code != 0 || !strings.HasPrefix(stdout, "usage: regcorpus show [--staging] [--json] <ID>[@rev]\n") || stderr != "" {
		t.Errorf("-h: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	// Exit 1 lists every refusal of the gate's file (TestShowGateConditions).
	if want := "a registry/verify.log that isn't a regular file or doesn't parse"; !strings.Contains(strings.Join(strings.Fields(stdout), " "), want) {
		t.Errorf("-h lacks %q:\n%s", want, stdout)
	}
	for _, args := range [][]string{nil, {obl1, obl2}, {"--all", obl1}, {obl1, "--json"}} {
		if code, stdout, stderr := show(c, args...); code != 2 || stdout != "" || !strings.HasPrefix(stderr, "regcorpus show: ") || !strings.Contains(stderr, "usage: regcorpus show") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q; want 2 and the usage", args, code, stdout, stderr)
		}
	}
}
