// A directory sync that fails once the file has landed (ADR 0022): the
// caller can tell "not written" from "written, but the directory's sync
// failed". The sync is made to fail through syncDirFile, since nothing else
// reaches it.
package l0

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

const injected = "injected sync failure"

// failDirSync makes every directory sync fail until the test ends.
func failDirSync(t *testing.T) {
	t.Helper()
	was := syncDirFile
	syncDirFile = func(*os.File) error { return errors.New(injected) }
	t.Cleanup(func() { syncDirFile = was })
}

// landedButUnsynced fails t unless err says slash path p is written and its
// directory's sync failed: not "writing p" (which says it wasn't), not a
// *Conflict (which says nothing was written), and with the sync's error.
func landedButUnsynced(t *testing.T, what string, err error, p string) {
	t.Helper()
	var c *Conflict
	if err == nil || errors.As(err, &c) || strings.HasPrefix(err.Error(), "writing ") ||
		!strings.Contains(err.Error(), p+" is written") || !strings.Contains(err.Error(), "syncing ") || !strings.Contains(err.Error(), injected) {
		t.Errorf("%s: %v; want an error saying %s is written but its directory's sync failed", what, err, p)
	}
}

// TestASyncFailureAfterTheFileLandedSaysItIsWritten: when the directory's
// sync fails after the link or the rename, the file holds the new bytes;
// StoreOnce returns stored true and Replace written true, each with an
// error saying the file is written and the sync failed. A failure before
// the file lands (a rename onto a directory) is written false, "writing p".
func TestASyncFailureAfterTheFileLandedSaysItIsWritten(t *testing.T) {
	root := t.TempDir()
	failDirSync(t)
	stored, err := StoreOnce(root, "d/stored.yaml", []byte("ours"))
	if !stored {
		t.Errorf("StoreOnce: stored false; want true, the file linked into place")
	}
	landedButUnsynced(t, "StoreOnce", err, "d/stored.yaml")
	for _, p := range []string{"d/new.yaml", "d/stored.yaml"} { // missing, then a regular file
		written, err := Replace(root, p, []byte("replaced "+p))
		if !written {
			t.Errorf("Replace %s: written false; want true, the file renamed into place", p)
		}
		landedButUnsynced(t, "Replace "+p, err, p)
	}
	for p, want := range map[string]string{"d/stored.yaml": "replaced d/stored.yaml", "d/new.yaml": "replaced d/new.yaml"} {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p))); err != nil || string(b) != want {
			t.Errorf("%s holds %q, %v; want %q", p, b, err, want)
		}
	}
	mkdir(t, filepath.Join(root, "d", "dir.yaml", "x"))
	written, err := Replace(root, "d/dir.yaml", []byte("ours"))
	if written || err == nil || !strings.HasPrefix(err.Error(), "writing d/dir.yaml: ") {
		t.Errorf("Replace onto a directory: written %v, %v; want false, writing d/dir.yaml", written, err)
	}
}

// TestUpdateReportsAFileWhoseSyncFailed: Update's Wrote names a file that
// landed though its directory's sync then failed, and with meta.yaml what
// its rule changed: the stored verified_on is a date with no
// verified_sha256_text, which the rule sets to null (ADR 0018), so
// meta.yaml is the one file written.
func TestUpdateReportsAFileWhoseSyncFailed(t *testing.T) {
	root, _ := storedSource(t)
	setVerified(t, root, &meta.NullDate{Date: "2025-01-04", Valid: true}, "")
	failDirSync(t)
	keep := func(*meta.Meta, []byte, State) (*Derived, error) { return nil, nil }
	_, w, err := Update(root, testSrc, keep)
	if w != (Wrote{Meta: true, Nulled: Unbound}) {
		t.Errorf("Wrote %+v; want meta.yaml written and verified_on set to null (Unbound)", w)
	}
	landedButUnsynced(t, "Update", err, testSrc.MetaPath())
}
