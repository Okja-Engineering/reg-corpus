//go:build unix

// What Replace refuses at the file itself, as StoreOnce does (ADR 0022):
// a named pipe exists only on unix.
package l0

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// TestReplaceRefusesWhatIsNotTheFile: Replace never writes over an entry
// that isn't the exact name asked for, or that isn't a regular file: a
// name in another case (which a case-insensitive filesystem such as APFS
// would write as p, over it), a symlink (even to a regular file), a
// directory or a named pipe. Each is an error naming p, not a *Conflict
// (TestReplaceIsNeverAConflict), that says nothing was written; what is
// there is left as it was, and nothing is written beside it. A missing file
// is created, and a regular file replaced.
func TestReplaceRefusesWhatIsNotTheFile(t *testing.T) {
	const p = "registry/verify.log"
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, root string)
		after func(t *testing.T, root string)
	}{
		{"a name in another case", func(t *testing.T, root string) {
			mkfile(t, filepath.Join(root, "registry", "VERIFY.LOG"), "theirs")
		}, func(t *testing.T, root string) {
			if b, err := os.ReadFile(filepath.Join(root, "registry", "VERIFY.LOG")); err != nil || string(b) != "theirs" {
				t.Errorf("VERIFY.LOG holds %q, %v; want theirs, untouched", b, err)
			}
		}},
		{"a symlink to a regular file", func(t *testing.T, root string) {
			mkfile(t, filepath.Join(root, "other"), "theirs")
			mkdir(t, filepath.Join(root, "registry"))
			if err := os.Symlink(filepath.Join(root, "other"), filepath.Join(root, "registry", "verify.log")); err != nil {
				t.Fatal(err)
			}
		}, func(t *testing.T, root string) {
			if fi, err := os.Lstat(filepath.Join(root, "registry", "verify.log")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Errorf("the symlink was replaced (%v)", err)
			}
			if b, err := os.ReadFile(filepath.Join(root, "other")); err != nil || string(b) != "theirs" {
				t.Errorf("the link's target holds %q, %v; want theirs", b, err)
			}
		}},
		{"a directory", func(t *testing.T, root string) {
			mkdir(t, filepath.Join(root, "registry", "verify.log"))
		}, func(t *testing.T, root string) {
			if fi, err := os.Lstat(filepath.Join(root, "registry", "verify.log")); err != nil || !fi.IsDir() {
				t.Errorf("the directory was replaced (%v)", err)
			}
		}},
		{"a named pipe", func(t *testing.T, root string) {
			mkdir(t, filepath.Join(root, "registry"))
			if err := syscall.Mkfifo(filepath.Join(root, "registry", "verify.log"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, func(t *testing.T, root string) {
			if fi, err := os.Lstat(filepath.Join(root, "registry", "verify.log")); err != nil || fi.Mode()&os.ModeNamedPipe == 0 {
				t.Errorf("the named pipe was replaced (%v)", err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			tc.setup(t, root)
			before := names(t, filepath.Join(root, "registry"))
			_, err := Replace(root, p, []byte("ours"))
			var c *Conflict
			if err == nil || errors.As(err, &c) || !strings.Contains(err.Error(), p) {
				t.Errorf("Replace: %v; want an error naming %s that is not a conflict", err, p)
			}
			tc.after(t, root)
			if after := names(t, filepath.Join(root, "registry")); !slices.Equal(after, before) {
				t.Errorf("registry/ holds %q; want %q, as it was", after, before)
			}
		})
	}
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "registry"))
	for _, body := range []string{"first", "second"} { // missing, then a regular file
		if _, err := Replace(root, p, []byte(body)); err != nil {
			t.Fatalf("Replace %s: %v", body, err)
		}
		if b, err := os.ReadFile(filepath.Join(root, "registry", "verify.log")); err != nil || string(b) != body {
			t.Errorf("verify.log holds %q, %v; want %q", b, err, body)
		}
	}
}

// names is the names of dir's entries, sorted.
func names(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}
