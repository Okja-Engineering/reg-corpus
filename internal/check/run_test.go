// Tests for Run (ADR 0021, decision 11; plan step 19's writers): a mode on
// the working tree with an overlay applied, writing nothing.
package check

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func runLines(t *testing.T, root string, mode Mode, o Overlay) []string {
	t.Helper()
	vs, err := Run(root, table, mode, o)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, v := range vs {
		out = append(out, v.String())
	}
	return out
}

// tree lists every file under root with its bytes, to show Run writes
// nothing.
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		b := []byte(nil)
		if d.Type().IsRegular() {
			b, err = os.ReadFile(p)
		}
		out[p] = d.Type().String() + string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRunAppliesAnOverlay(t *testing.T) {
	root := corpus(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": gate, "registry/verify.log": ""})
	before := tree(t, root)
	if got := runLines(t, root, ModeCorpus, Overlay{}); !slices.Equal(got, []string{unlogged}) {
		t.Fatalf("bare tree: %q", got)
	}
	logged := Overlay{Write: map[string][]byte{"registry/verify.log": []byte(logLine(id1, sum(gate)))}}
	if got := runLines(t, root, ModeCorpus, logged); got != nil {
		t.Fatalf("with the log line: %q", got)
	}
	moved := Overlay{
		Write:  map[string][]byte{"registry/records/RX-41-TEST-02.yaml": []byte(recordAs(id2))},
		Remove: []string{"registry/records/RX-41-TEST-01.yaml"},
	}
	if got := runLines(t, root, ModeCorpus, moved); !slices.Equal(got, []string{rp("C6 registry-state", id2) + "no matching verify.log line"}) {
		t.Fatalf("moved: %q", got)
	}
	if after := tree(t, root); len(after) != len(before) {
		t.Fatalf("Run wrote to the tree")
	}
	for p, b := range before {
		if tree(t, root)[p] != b {
			t.Fatalf("Run changed %s", p)
		}
	}
}

func TestRunOverlaysStaging(t *testing.T) {
	bad := proposal(obligation(id1, action30+"trigger: {cite: 1024-41-b-2-i, text: \"not in the regulation at all\"}\n"))
	root := corpus(t, stagedFiles(bad))
	if got := runLines(t, root, ModeStaging, Overlay{}); !slices.Equal(got, []string{sp("C6 quotes", id1) + "trigger.text: Q06"}) {
		t.Fatalf("bare: %q", got)
	}
	if got := runLines(t, root, ModeStaging, Overlay{Remove: []string{"staging/RX-41-TEST-01.yaml"}}); got != nil {
		t.Fatalf("removed: %q", got)
	}
	// staging/ need not exist for a proposal to be written into it.
	root = corpus(t, nil)
	if got := runLines(t, root, ModeStaging, Overlay{Write: map[string][]byte{"staging/RX-41-TEST-01.yaml": []byte(bad)}}); !slices.Equal(got, []string{sp("C6 quotes", id1) + "trigger.text: Q06"}) {
		t.Fatalf("written: %q", got)
	}
	// The manifests may be written, and C6 extraction reads what is written
	// (plan step 16; ADR 0023), or that one is removed.
	if got := runLines(t, root, ModeStaging, Overlay{Write: map[string][]byte{unitsFile: []byte("x"), extractedLog: []byte("x")}}); !slices.Equal(got, []string{
		"C6 extraction: stages/02-extract/extracted.yaml: <document>: M01",
		"C6 extraction: stages/02-extract/units.yaml: <document>: U05",
	}) {
		t.Fatalf("manifests: %q", got)
	}
	if got := runLines(t, root, ModeStaging, Overlay{Remove: []string{extractedLog}}); !slices.Equal(got, []string{
		"C6 extraction: stages/02-extract/extracted.yaml: <document>: M01",
	}) {
		t.Fatalf("the manifest removed: %q", got)
	}
}

func TestRunRefusesAnOverlayPath(t *testing.T) {
	root := corpus(t, nil)
	for _, p := range []string{"", "../x", "/abs/registry/x", "registry/../x", "registry//x", "registry\\x", "./registry/x",
		"sources/ecfr/title-12/1024.41/text.md", "sources", "notes.txt", "stages/02-extract/other.yaml", "staging/sub/x.yaml"} {
		for _, o := range []Overlay{{Write: map[string][]byte{p: nil}}, {Remove: []string{p}}} {
			if _, err := Run(root, table, ModeCorpus, o); err == nil {
				t.Errorf("%q: no error", p)
			}
		}
	}
	if _, err := Run(t.TempDir(), table, ModeCorpus, Overlay{}); err == nil || !strings.Contains(err.Error(), "is not a corpus root") {
		t.Errorf("not a corpus: %v", err)
	}
}

// The real tree's kinds still decide the real-directory and top-level
// rules: an overlay under a symlinked registry/ adds nothing.
func TestRunKeepsTheRealTreesKinds(t *testing.T) {
	root := corpus(t, nil)
	mklink(t, t.TempDir(), filepath.Join(root, "registry"))
	o := Overlay{Write: map[string][]byte{"registry/records/RX-41-TEST-01.yaml": []byte(gate)}}
	want := []string{"C6 registry-state: registry: is a symlink; registry/ holds only regular files"}
	for _, mode := range []Mode{ModeCorpus, ModeStaging} {
		if got := runLines(t, root, mode, o); !slices.Equal(got, want) {
			t.Errorf("mode %d: %q", mode, got)
		}
	}
	root = corpus(t, map[string]string{"staging": "x"})
	if got := runLines(t, root, ModeStaging, Overlay{Write: map[string][]byte{"staging/RX-41-TEST-01.yaml": []byte(gate)}}); !slices.Equal(got, []string{"C6 registry-state: staging: <document>: G14"}) {
		t.Errorf("staging a file: %q", got)
	}
}

// Run(root, o) is what a run on root reports after a writer does o, so an
// overlay respects what is already at a path: a writer's write follows a
// symlink and fails on a directory, and its remove (os.Remove) takes a
// symlink or file itself and refuses a directory with anything in it.
// Writing over anything but a regular file, or removing a directory, is an
// error, never a regular file conjured in its place.
func TestRunRespectsWhatIsAtAPath(t *testing.T) {
	rec := "registry/records/RX-41-TEST-01.yaml"
	staged := "staging/RX-41-TEST-01.yaml"
	linked := func(t *testing.T, p string) string {
		root := corpus(t, map[string]string{"registry/verify.log": ""})
		target := filepath.Join(t.TempDir(), "elsewhere.yaml")
		write(t, filepath.Dir(target), map[string]string{"elsewhere.yaml": gate})
		os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755)
		os.Remove(filepath.Join(root, filepath.FromSlash(p))) // the manifest the corpus holds
		mklink(t, target, filepath.Join(root, filepath.FromSlash(p)))
		return root
	}
	dir := func(t *testing.T, p string) string {
		root := corpus(t, map[string]string{"registry/verify.log": ""})
		os.Remove(filepath.Join(root, filepath.FromSlash(p))) // the manifest the corpus holds
		write(t, root, map[string]string{p + "/x": "x"})
		return root
	}
	for _, tc := range []struct {
		name string
		root func(*testing.T, string) string
		at   string
		o    Overlay
	}{
		{"a write over a symlinked record", linked, rec, Overlay{Write: map[string][]byte{rec: []byte(gate)}}},
		{"a write over a symlinked staged file", linked, staged, Overlay{Write: map[string][]byte{staged: []byte(gate)}}},
		{"a write over a symlinked manifest", linked, unitsFile, Overlay{Write: map[string][]byte{unitsFile: []byte("x")}}},
		{"a write over a directory in records/", dir, rec, Overlay{Write: map[string][]byte{rec: []byte(gate)}}},
		{"a write over a directory in staging/", dir, staged, Overlay{Write: map[string][]byte{staged: []byte(gate)}}},
		{"a write over a manifest that is a directory", dir, unitsFile, Overlay{Write: map[string][]byte{unitsFile: []byte("x")}}},
		{"a remove of records/", dir, rec, Overlay{Remove: []string{"registry/records"}}},
		{"a remove of a directory in staging/", dir, staged, Overlay{Remove: []string{staged}}},
		{"a remove of a manifest that is a directory", dir, unitsFile, Overlay{Remove: []string{unitsFile}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := tc.root(t, tc.at)
			before := tree(t, root)
			if _, err := Run(root, table, ModeCorpus, tc.o); err == nil {
				t.Errorf("no error; want one, as the writer's own call would give or the kind kept")
			}
			if !maps.Equal(tree(t, root), before) {
				t.Errorf("Run wrote to the tree")
			}
		})
	}
	// A symlink removed is gone, as os.Remove takes the link itself.
	root := linked(t, rec)
	if got := runLines(t, root, ModeCorpus, Overlay{}); !slices.Equal(got, []string{p1 + "is a symlink; registry/ holds only regular files"}) {
		t.Fatalf("bare: %q", got)
	}
	if got := runLines(t, root, ModeCorpus, Overlay{Remove: []string{rec}}); got != nil {
		t.Fatalf("the symlink removed: %q", got)
	}
}

// Main and Run with an empty overlay print the same lines.
func TestMainIsRunWithNoOverlay(t *testing.T) {
	root := corpus(t, merge(map[string]string{"registry/records/RX-41-TEST-01.yaml": gate, "Staging/x": "x"},
		stagedFiles(proposal(obligation(id2, action30)))))
	for _, tc := range []struct {
		mode  Mode
		flags []string
	}{{ModeCorpus, corpusFlags}, {ModeStaging, stagingFlags}, {ModeComplete, completeFlags}} {
		var out, errb bytes.Buffer
		Main(table, append(tc.flags, "--root", root), &out, &errb)
		var main []string
		for _, l := range strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n") {
			if !strings.HasPrefix(l, "C6 report: ") && l != "C6 ok" {
				main = append(main, l)
			}
		}
		if got := runLines(t, root, tc.mode, Overlay{}); !slices.Equal(got, main) {
			t.Errorf("%q: Run %q, Main %q", tc.flags, got, main)
		}
	}
}
