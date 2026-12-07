// Tests for `regcorpus inventory --init` (R3; plan step 14, ADR 0022) on
// corpus roots made in t.TempDir() from this checkout's committed sources/,
// through the source table internal/ecfr passes: what it writes, that it
// never overwrites, what it refuses and with which exit code, and that it
// writes or creates nothing under registry/ when it refuses. It is never run
// on the repository: a person runs it there (AGENTS.md).
package verify_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/verify"
)

const (
	invPath = "registry/inventory/1024.41.yaml"
	tree41  = "sources/ecfr/title-12/1024.41/tree.json"
	// never is what follows a conflict's own message.
	never = "; inventory --init never overwrites an inventory, whose entries a person writes (R3); a person who means to start over deletes it first\n"
)

// corpusRoot is a corpus root holding this checkout's committed sources/.
func corpusRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "sources"), os.DirFS(filepath.Join("..", "..", "sources"))); err != nil {
		t.Fatal(err)
	}
	return root
}

func initAt(t *testing.T, root string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb strings.Builder
	code = verify.InventoryMain(ecfr.Corpus(root), args, &out, &errb)
	t.Logf("regcorpus inventory %s\nexit %d\nstdout:\n%sstderr:\n%s", strings.Join(args, " "), code, out.String(), errb.String())
	return code, out.String(), errb.String()
}

func full(root, slash string) string { return filepath.Join(root, filepath.FromSlash(slash)) }

func readAt(t *testing.T, root, slash string) []byte {
	t.Helper()
	b, err := os.ReadFile(full(root, slash))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func absent(t *testing.T, root, slash string) {
	t.Helper()
	if _, err := os.Lstat(full(root, slash)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s is there (%v); want nothing written or created", slash, err)
	}
}

// operative is 1024.41's operative anchors, then its comments', as
// lookup.Index lists them.
func operative(t *testing.T, root string) []string {
	t.Helper()
	ops, err := ecfr.Corpus(root).Index().Operative("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	return ops
}

// TestInventoryInitWrites: --init writes registry/inventory/1024.41.yaml,
// an empty entry per operative anchor of 1024.41 and of its comments, in
// Operative's order, which ParseInventory reads; checked independently,
// each entry resolves to an operative anchor, some are comments, and none
// is of a cite-only section.
func TestInventoryInitWrites(t *testing.T) {
	root := corpusRoot(t)
	ops := operative(t, root)
	code, stdout, stderr := initAt(t, root, "--init")
	want := fmt.Sprintf("%s: wrote %d entries, every operative anchor of 1024.41 and of supplement-i/41, each empty for a person to sign off (R3)\n", invPath, len(ops))
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q; want 0, %q", code, stdout, stderr, want)
	}
	b := readAt(t, root, invPath)
	inv, err := registry.ParseInventory(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Entries) != len(ops) {
		t.Fatalf("%d entries, want %d", len(inv.Entries), len(ops))
	}
	var lines []string
	for i, e := range inv.Entries {
		if string(e.Anchor) != ops[i] || e.NA != "" || e.Reviewed != nil {
			t.Errorf("entry %d: %+v; want %s: {}", i, e, ops[i])
		}
		lines = append(lines, ops[i]+": {}\n")
	}
	if string(b) != strings.Join(lines, "") {
		t.Errorf("the file is not one line \"<anchor>: {}\" per anchor:\n%s", b)
	}
	ix := ecfr.Corpus(root).Index()
	comments := 0
	for _, e := range inv.Entries {
		id := string(e.Anchor)
		r, err := ix.Resolve(id)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		if op, err := anchors.Operative(r.Node); err != nil || !op {
			t.Errorf("%s: operative %v, %v", id, op, err)
		}
		if strings.Contains(id, "-interp-") {
			comments++
		}
		if strings.HasPrefix(id, "1024-30-") || strings.HasPrefix(id, "1024-31-") {
			t.Errorf("%s: an anchor of a cite-only section", id)
		}
	}
	if comments == 0 || comments == len(inv.Entries) {
		t.Errorf("%d of %d entries are comments; want some, and some paragraphs", comments, len(inv.Entries))
	}
}

// TestInventoryInitRerun: a re-run on the untouched file changes nothing
// and exits 0, "unchanged" (StoreOnce's same-bytes result); once a person
// has written an entry, a re-run exits 1, saying it never overwrites, and
// the file stays byte for byte as the person left it.
func TestInventoryInitRerun(t *testing.T) {
	root := corpusRoot(t)
	if code, _, _ := initAt(t, root, "--init"); code != 0 {
		t.Fatalf("first run: exit %d", code)
	}
	p := full(root, invPath)
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	b := readAt(t, root, invPath)
	n := len(operative(t, root))
	code, stdout, stderr := initAt(t, root, "--init")
	if want := fmt.Sprintf("%s: unchanged, %d entries\n", invPath, n); code != 0 || stdout != want || stderr != "" {
		t.Errorf("re-run: exit %d, stdout %q, stderr %q; want 0, %q", code, stdout, stderr, want)
	}
	if fi, err := os.Stat(p); err != nil || !fi.ModTime().Equal(old) || string(readAt(t, root, invPath)) != string(b) {
		t.Errorf("re-run touched the file (%v)", err)
	}

	first, _, _ := strings.Cut(string(b), "\n")
	edited := strings.Replace(string(b), first, strings.TrimSuffix(first, "{}")+`{reviewed: {by: Test Person, on: "2026-12-06"}}`, 1)
	if err := os.WriteFile(p, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = initAt(t, root, "--init")
	if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "regcorpus inventory: "+invPath+" exists with different bytes") || !strings.HasSuffix(stderr, never) {
		t.Errorf("after an edit: exit %d, stdout %q, stderr %q; want 1, the conflict and %q", code, stdout, stderr, never)
	}
	if got := string(readAt(t, root, invPath)); got != edited {
		t.Errorf("the edited file changed")
	}
}

// TestInventoryInitRefuses: a stored source that refuses (a tree.json that
// isn't what parse derives) exits 1, and registry/ is not created; a
// symlinked registry/, a name in another case beside the file, or a
// symlink where the file goes (to the exact bytes, or to nothing) exit 1,
// with nothing written through the link or beside the name, and what was
// there left as it was.
func TestInventoryInitRefuses(t *testing.T) {
	t.Run("a stored source that refuses", func(t *testing.T) {
		root := corpusRoot(t)
		if err := os.WriteFile(full(root, tree41), append(readAt(t, root, tree41), ' '), 0o644); err != nil {
			t.Fatal(err)
		}
		code, stdout, stderr := initAt(t, root, "--init")
		if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "regcorpus inventory: ") || !strings.Contains(stderr, "tree.json") {
			t.Errorf("exit %d, stdout %q, stderr %q; want 1 naming tree.json", code, stdout, stderr)
		}
		absent(t, root, "registry")
	})
	initBytes := func(t *testing.T) []byte {
		root := corpusRoot(t)
		if code, _, _ := initAt(t, root, "--init"); code != 0 {
			t.Fatal("no --init bytes")
		}
		return readAt(t, root, invPath)
	}(t)
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, root string)
		after func(t *testing.T, root string)
	}{
		{"a symlinked registry/", func(t *testing.T, root string) {
			mkdir(t, full(root, "elsewhere"))
			link(t, "elsewhere", full(root, "registry"))
		}, func(t *testing.T, root string) {
			if ents, _ := os.ReadDir(full(root, "elsewhere")); len(ents) != 0 {
				t.Errorf("written through the link: %v", ents)
			}
		}},
		{"a name in another case", func(t *testing.T, root string) {
			mkdir(t, full(root, "registry/inventory"))
			put(t, full(root, "registry/inventory/1024.41.YAML"), initBytes)
		}, func(t *testing.T, root string) {
			if ents, _ := os.ReadDir(full(root, "registry/inventory")); len(ents) != 1 {
				t.Errorf("registry/inventory holds %v; want the other-case name alone", ents)
			}
		}},
		{"a symlink to the exact bytes", func(t *testing.T, root string) {
			put(t, full(root, "other.yaml"), initBytes)
			mkdir(t, full(root, "registry/inventory"))
			link(t, full(root, "other.yaml"), full(root, invPath))
		}, func(t *testing.T, root string) {
			if fi, err := os.Lstat(full(root, invPath)); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Errorf("the link was replaced (%v)", err)
			}
			if string(readAt(t, root, "other.yaml")) != string(initBytes) {
				t.Errorf("the link's target changed")
			}
		}},
		{"a symlink to nothing", func(t *testing.T, root string) {
			mkdir(t, full(root, "registry/inventory"))
			link(t, full(root, "nothing.yaml"), full(root, invPath))
		}, func(t *testing.T, root string) {
			if fi, err := os.Lstat(full(root, invPath)); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Errorf("the link was replaced (%v)", err)
			}
			absent(t, root, "nothing.yaml")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpusRoot(t)
			tc.setup(t, root)
			code, stdout, stderr := initAt(t, root, "--init")
			if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "regcorpus inventory: ") {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1 and a refusal", code, stdout, stderr)
			}
			tc.after(t, root)
		})
	}
}

// TestCheckCompleteReadsTheInventory (R3 acceptance): `check --corpus
// --complete` on a root with no inventory says the file is missing (K04);
// after --init it reads the file: no K04, no anchor without an entry
// (K02), and each operative anchor is "not reviewed" (K03) until a person
// signs it off.
func TestCheckCompleteReadsTheInventory(t *testing.T) {
	root := corpusRoot(t)
	// What check takes for a corpus root, beside sources/.
	put(t, full(root, "go.mod"), []byte("module github.com/okja-engineering/reg-corpus\n"))
	mkdir(t, full(root, "stages"))
	check := func() (int, string) {
		var out, errb strings.Builder
		args := []string{"--corpus", "--complete", "--root", root}
		code := ecfr.CheckMain(args, &out, &errb)
		t.Logf("regcorpus check %s\nexit %d\nstdout:\n%sstderr:\n%s", strings.Join(args, " "), code, out.String(), errb.String())
		return code, out.String()
	}
	missing := "C6 reviewed: " + invPath + ": inventory file missing; a person runs regcorpus inventory --init\n"
	if code, stdout := check(); code != 1 || !strings.Contains(stdout, missing) || strings.Contains(stdout, ": not reviewed\n") {
		t.Fatalf("before --init: exit %d; want 1 and %q", code, missing)
	}
	if code, _, _ := initAt(t, root, "--init"); code != 0 {
		t.Fatalf("--init: exit %d", code)
	}
	code, stdout := check()
	if code != 1 || strings.Contains(stdout, "inventory file missing") || strings.Contains(stdout, ": no inventory entry\n") {
		t.Errorf("after --init: exit %d; want 1, no K04 and no K02 line", code)
	}
	for _, a := range operative(t, root) {
		if want := "C6 reviewed: " + invPath + ": " + a + ": not reviewed\n"; !strings.Contains(stdout, want) {
			t.Errorf("after --init: no line %q", want)
		}
	}
}

// TestInventoryInitTakesTheLock: while another writer holds registry/'s
// lock (verify, or another inventory --init), --init exits 1 at once,
// writing nothing (the cross-ruling from plan steps 16 and 19).
func TestInventoryInitTakesTheLock(t *testing.T) {
	root := corpusRoot(t)
	mkdir(t, full(root, "registry"))
	unlock, err := l0.Lock(full(root, "registry"))
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	code, stdout, stderr := initAt(t, root, "--init")
	want := "regcorpus inventory: another regcorpus verify or inventory --init is running (registry/ is locked); nothing is written\n"
	if code != 1 || stdout != "" || stderr != want {
		t.Errorf("exit %d, stdout %q, stderr %q; want 1, %q", code, stdout, stderr, want)
	}
	absent(t, root, "registry/inventory")
}

// TestInventoryInitWriteFails: a file that can't be written (here
// registry/inventory/ is read-only, so no temporary file can be made beside
// it) exits 2, naming the file, and is never reported written or
// unchanged.
func TestInventoryInitWriteFails(t *testing.T) {
	root := corpusRoot(t)
	ro := full(root, "registry/inventory")
	mkdir(t, ro)
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(ro, 0o755) })
	if f, err := os.CreateTemp(ro, "probe"); err == nil {
		f.Close()
		t.Skip("a mode 0555 directory is writable (running as root?)")
	}
	code, stdout, stderr := initAt(t, root, "--init")
	if code != 2 || stdout != "" || !strings.HasPrefix(stderr, "regcorpus inventory: storing "+invPath+": ") {
		t.Errorf("exit %d, stdout %q, stderr %q; want 2 and an error storing %s", code, stdout, stderr, invPath)
	}
	absent(t, root, invPath)
}

// TestInventoryUsage: usage errors and not the corpus root exit 2, -h
// prints the usage and exits 0; none of them creates registry/.
func TestInventoryUsage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		root   bool // run in a corpus root
		code   int
		stdout string // a prefix
		stderr string // a prefix
	}{
		{"-h", []string{"-h"}, true, 0, "usage: regcorpus inventory --init\n", ""},
		{"--help", []string{"--help"}, true, 0, "usage: regcorpus inventory --init\n", ""},
		{"no --init", nil, true, 2, "", "regcorpus inventory: no --init; inventory takes --init\nusage: regcorpus inventory --init\n"},
		{"--init=false", []string{"--init=false"}, true, 2, "", "regcorpus inventory: no --init"},
		{"an argument", []string{"--init", "1024.41"}, true, 2, "", "regcorpus inventory: 1 argument; inventory --init takes none\nusage:"},
		{"two arguments", []string{"--init", "1024.41", "1024.30"}, true, 2, "", "regcorpus inventory: 2 arguments; inventory --init takes none\nusage:"},
		{"an unknown flag", []string{"--init", "--all"}, true, 2, "", "regcorpus inventory: flag provided but not defined: -all\nusage:"},
		{"not the corpus root", []string{"--init"}, false, 2, "", "regcorpus inventory: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.root {
				root = corpusRoot(t)
			}
			code, stdout, stderr := initAt(t, root, tc.args...)
			if code != tc.code || !strings.HasPrefix(stdout, tc.stdout) || (tc.stdout == "" && stdout != "") ||
				!strings.HasPrefix(stderr, tc.stderr) || (tc.stderr == "" && stderr != "") {
				t.Errorf("exit %d, stdout %q, stderr %q; want %d, %q…, %q…", code, stdout, stderr, tc.code, tc.stdout, tc.stderr)
			}
			absent(t, root, "registry")
		})
	}
}

func mkdir(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, p string, b []byte) {
	t.Helper()
	mkdir(t, filepath.Dir(p))
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, p string) {
	t.Helper()
	if err := os.Symlink(target, p); err != nil {
		t.Fatal(err)
	}
}
