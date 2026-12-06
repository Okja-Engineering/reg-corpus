// Tests for --complete (ADR 0021, decisions 13 and 16): C6 coverage and C6
// reviewed over the inventoried section's operative anchors, C6 topics'
// one line until plan step 20, and the report.
package check

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

const (
	invPath   = "registry/inventory/1024.41.yaml"
	topicsT01 = "C6 topics: registry/topics.yaml: not checked: topics.yaml's schema and the topic rules arrive in plan step 20"
	k04       = "C6 reviewed: " + invPath + ": inventory file missing; a person runs regcorpus inventory --init, which plan step 14 builds"
	k05       = "not judged while L0 or this inventory file refuses (another line says why)"
)

var completeFlags = []string{"--corpus", "--complete"}

// ops is 1024.41's operative anchors and its comments', as --complete
// enumerates them.
func ops(t *testing.T) []string {
	t.Helper()
	o, err := committedIndex.Operative("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(o, "1024-41-b-2-i-B") || !slices.ContainsFunc(o, func(a string) bool { return strings.Contains(a, "-interp-") }) {
		t.Fatalf("operative anchors %v; want 1024.41's and its comments'", o)
	}
	return o
}

func k01(a string) string {
	return "C6 coverage: " + invPath + ": " + a + ": neither cited by an active record nor na"
}

// complete runs --corpus --complete and returns its violation lines and its
// report lines apart.
func complete(t *testing.T, root string) (int, []string, []string) {
	t.Helper()
	code, got := lines(t, append(completeFlags, "--root", root)...)
	i := slices.IndexFunc(got, func(l string) bool { return strings.HasPrefix(l, "C6 report: ") })
	if i < 0 || len(got)-i != 3 {
		t.Fatalf("lines %q; want three report lines last", got)
	}
	return code, got[:i], got[i:]
}

func comments(o []string) int {
	n := 0
	for _, a := range o {
		if strings.Contains(a, "-interp-") {
			n++
		}
	}
	return n
}

func TestCompleteWithNoRegistry(t *testing.T) {
	o := ops(t)
	code, vs, report := complete(t, corpus(t, nil))
	var want []string
	for _, a := range o {
		want = append(want, k01(a))
	}
	want = append(want, k04, topicsT01)
	if code != 1 || strings.Join(vs, "\n") != strings.Join(want, "\n") {
		t.Fatalf("exit %d, lines:\n%s\nwant exit 1, lines:\n%s", code, strings.Join(vs, "\n"), strings.Join(want, "\n"))
	}
	wantReport := []string{
		fmt.Sprintf("C6 report: operative anchors: %d (1024.41: %d, comments: %d); cited 0, na 0, neither %d; reviewed 0",
			len(o), len(o)-comments(o), comments(o), len(o)),
		"C6 report: registry records: 0 (active 0); at text-verified or above 0; with a matching verify.log line 0",
		"C6 report: blind re-derive disagreement rate: no sample line (stage 03 has not started)",
	}
	if !slices.Equal(report, wantReport) {
		t.Fatalf("report:\n%s\nwant:\n%s", strings.Join(report, "\n"), strings.Join(wantReport, "\n"))
	}
	// --corpus alone judges neither coverage nor topics, and prints no report.
	check(t, corpus(t, nil), corpusFlags, 0)
}

func TestCoverageAndReviewed(t *testing.T) {
	o := ops(t)
	const cited, unseen = "1024-41-b-2-i-B", "1024-41-a"
	missing := o[len(o)-1]
	var inv strings.Builder
	for _, a := range o {
		switch a {
		case missing:
		case cited:
			inv.WriteString(a + ": {}\n")
		case unseen:
			inv.WriteString(a + ": {na: test reason}\n")
		default:
			inv.WriteString(a + ": {na: test reason, reviewed: {by: Test Person, on: 2026-12-01}}\n")
		}
	}
	action := "action:\n  summary: test action\n  cite: " + cited + "\n  text: \"Notify the borrower in writing within 5 days\"\n"
	active := verified(t, obligation(id1, action+trigger41), cited, "1024-41-b-2-i")
	files := merge(registered(active), map[string]string{invPath: inv.String()})
	code, vs, report := complete(t, corpus(t, files))
	want := []string{
		k01(missing),
		"C6 reviewed: " + invPath + ": " + cited + ": not reviewed",
		"C6 reviewed: " + invPath + ": " + unseen + ": not reviewed",
		"C6 reviewed: " + invPath + ": " + missing + ": no inventory entry",
		topicsT01,
	}
	// the rev lines are in the anchors' order
	if slices.Index(o, unseen) < slices.Index(o, cited) {
		want[1], want[2] = want[2], want[1]
	}
	if code != 1 || !slices.Equal(vs, want) {
		t.Fatalf("exit %d, lines:\n%s\nwant exit 1, lines:\n%s", code, strings.Join(vs, "\n"), strings.Join(want, "\n"))
	}
	if r := report[0]; !strings.HasSuffix(r, fmt.Sprintf("; cited 2, na %d, neither 1; reviewed %d", len(o)-3, len(o)-3)) {
		t.Errorf("report %q", r)
	}
	if r := report[1]; r != "C6 report: registry records: 1 (active 1); at text-verified or above 1; with a matching verify.log line 1" {
		t.Errorf("report %q", r)
	}

	// Cited only by a record of each status but active: not cited. The
	// superseded one parses (its successor is active and cites nothing
	// inventoried).
	successor := verified(t, obligation(id2, action30), "1024-30-d")
	for _, status := range []string{"withdrawn", "superseded\nsuperseded_by: [" + id2 + "]"} {
		body := verified(t, strings.Replace(obligation(id1, action+trigger41), "status: active", "status: "+status, 1), cited, "1024-41-b-2-i")
		_, vs, _ = complete(t, corpus(t, merge(registered(body, successor), map[string]string{invPath: inv.String()})))
		if !slices.Contains(vs, k01(cited)) || slices.ContainsFunc(vs, func(l string) bool {
			return !strings.HasPrefix(l, "C6 coverage: ") && !strings.HasPrefix(l, "C6 reviewed: ") && l != topicsT01
		}) {
			t.Errorf("a %s record: %q; want its cite not to count, and no other rule's line", status, vs)
		}
	}
}

func TestCompleteWhileL0Refuses(t *testing.T) {
	root := corpus(t, map[string]string{invPath: emptyInv})
	if err := os.Remove(filepath.Join(root, "sources", "ecfr", "title-12", "1024.41", "tree.json")); err != nil {
		t.Fatal(err)
	}
	code, vs, report := complete(t, root)
	want := []string{
		"C6 coverage: " + invPath + ": " + k05,
		"C6 reviewed: " + invPath + ": " + k05,
		topicsT01,
	}
	var got []string
	for _, l := range vs {
		if !strings.HasPrefix(l, "C6 hashes: ") {
			got = append(got, l)
		}
	}
	if code != 1 || !slices.Equal(got, want) || len(vs) == len(got) {
		t.Fatalf("exit %d, lines %q; want H04 lines and %q", code, vs, want)
	}
	if report[0] != "C6 report: operative anchors: not computed (1024.41 refuses: L0)" {
		t.Errorf("report %q", report[0])
	}
}

// An inventory file that is there but can't be used (it fails the schema;
// it, or a directory on its way, is a symlink, a directory or regular file
// of the wrong kind, or can't be read) is not judged: one K05 line under
// each rule, no K01 to K04 line, and the report's counts not computed.
// K04 ("missing") is only for nothing at its path.
func TestInventoryNotJudged(t *testing.T) {
	o := ops(t)
	var full strings.Builder // every anchor na and reviewed: nothing to report if it were read
	for _, a := range o {
		full.WriteString(a + ": {na: test reason, reviewed: {by: Test Person, on: 2026-12-01}}\n")
	}
	unreadable := func(p string) func(t *testing.T, root string) {
		return func(t *testing.T, root string) {
			f := filepath.Join(root, filepath.FromSlash(p))
			if err := os.Chmod(f, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(f, 0o755) })
			if _, err := os.Open(f); err == nil {
				if _, err := os.ReadDir(f); err == nil {
					t.Skip("running with privileges that read a mode-0 file")
				}
			}
		}
	}
	link := func(p string) func(t *testing.T, root string) {
		return func(t *testing.T, root string) {
			elsewhere := t.TempDir()
			write(t, elsewhere, map[string]string{"1024.41.yaml": full.String()})
			mklink(t, elsewhere, filepath.Join(root, filepath.FromSlash(p)))
		}
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		make  func(t *testing.T, root string)
	}{
		{"it fails the schema", map[string]string{invPath: strings.Replace(full.String(), "on: 2026-12-01", "on: 2026-13-01", 1)}, nil},
		{"it is a directory", map[string]string{invPath + "/x": "x\n"}, nil},
		{"it is a symlink", nil, func(t *testing.T, root string) {
			elsewhere := filepath.Join(t.TempDir(), "1024.41.yaml")
			write(t, filepath.Dir(elsewhere), map[string]string{"1024.41.yaml": full.String()})
			write(t, root, map[string]string{"registry/verify.log": ""})
			os.MkdirAll(filepath.Join(root, "registry", "inventory"), 0o755)
			mklink(t, elsewhere, filepath.Join(root, filepath.FromSlash(invPath)))
		}},
		{"it can't be read", map[string]string{invPath: full.String()}, unreadable(invPath)},
		{"inventory/ is a regular file", map[string]string{"registry/inventory": "x\n"}, nil},
		{"inventory/ is a symlink", map[string]string{"registry/verify.log": ""}, link("registry/inventory")},
		{"inventory/ can't be listed", map[string]string{invPath: full.String()}, unreadable("registry/inventory")},
		{"registry/ is a regular file", map[string]string{"registry": "x\n"}, nil},
		{"registry/ is a symlink", nil, func(t *testing.T, root string) {
			elsewhere := t.TempDir()
			write(t, elsewhere, map[string]string{"inventory/1024.41.yaml": full.String(), "verify.log": ""})
			mklink(t, elsewhere, filepath.Join(root, "registry"))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpus(t, tc.files)
			if tc.make != nil {
				tc.make(t, root)
			}
			code, vs, report := complete(t, root)
			var judged, other []string
			for _, l := range vs {
				switch {
				case strings.HasPrefix(l, "C6 coverage: "), strings.HasPrefix(l, "C6 reviewed: "):
					judged = append(judged, l)
				case l != topicsT01:
					other = append(other, l)
				}
			}
			want := []string{"C6 coverage: " + invPath + ": " + k05, "C6 reviewed: " + invPath + ": " + k05}
			if code != 1 || !slices.Equal(judged, want) || len(other) == 0 {
				t.Fatalf("exit %d, coverage and reviewed lines %q, others %q; want %q and a line saying why", code, judged, other, want)
			}
			if report[0] != "C6 report: operative anchors: not computed (1024.41 refuses: its inventory file)" {
				t.Errorf("report %q", report[0])
			}
		})
	}
}

// rate is the report's rate line for verify.log bytes s.
func rate(t *testing.T, s string) string {
	t.Helper()
	c := &corpusData{}
	log, err := registry.ParseLog([]byte(s))
	c.log = log
	errors.As(err, &c.logErr)
	return strings.TrimPrefix(rateReport(c), "blind re-derive disagreement rate: ")
}

func TestReportRate(t *testing.T) {
	ids := []string{"RX-41-A-01", "RX-41-A-02", "RX-41-A-03"}
	slices.SortFunc(ids, func(a, b string) int { return strings.Compare(sum(a), sum(b)) })
	sample := "blind_sample, tester, 2026-11-21, 25, " + strings.Join(ids, ", ") + "\n"
	blind := func(id, sha, verdict string) string {
		return id + ", 1, " + sha + ", tester, 2026-11-21, blind_rederive, " + verdict + "\n"
	}
	for _, tc := range []struct{ name, log, want string }{
		{"no sample line", "", "no sample line (stage 03 has not started)"},
		{"a sample of 3, two blind lines, one disagree", sample + blind(ids[0], sum("a"), "disagree") + blind(ids[1], sum("b"), "agree"),
			"1 of 2 (50.0%); sample IDs with no blind line yet: 1; not_blind: 0"},
		{"the first blind line counts", sample + blind(ids[0], sum("a"), "disagree") + blind(ids[0], sum("a"), "agree"),
			"1 of 1 (100.0%); sample IDs with no blind line yet: 2; not_blind: 0"},
		{"a rejected sample ID counts", sample + blind(ids[0], "", "disagree") + blind(ids[1], sum("b"), "agree") + blind(ids[2], sum("c"), "agree"),
			"1 of 3 (33.3%); sample IDs with no blind line yet: 0; not_blind: 0"},
		{"not_blind is counted apart", sample + blind(ids[0], sum("a"), "not_blind") + blind(ids[1], sum("b"), "agree"),
			"0 of 1 (0.0%); sample IDs with no blind line yet: 1; not_blind: 1"},
		{"none judged yet", sample, "0 of 0; sample IDs with no blind line yet: 3; not_blind: 0"},
		{"a malformed sample line", "blind_sample, tester\n", "not computed (registry/verify.log doesn't parse)"},
		{"a log that doesn't parse", sample + "x\n", "not computed (registry/verify.log doesn't parse)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := rate(t, tc.log); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// The report never changes the exit code, and follows C6 ok when there is
// nothing else (as there can't be until plan step 20).
func TestReportNeverFails(t *testing.T) {
	root := corpus(t, map[string]string{"registry/verify.log": "x\n"})
	code, vs, report := complete(t, root)
	if code != 1 || !slices.Contains(vs, logP+"line 1: "+notLine) {
		t.Fatalf("exit %d, lines %q", code, vs)
	}
	if !strings.HasSuffix(report[2], "not computed (registry/verify.log doesn't parse)") {
		t.Errorf("report %q", report)
	}
}
