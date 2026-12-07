//go:build unix

// inventory --init when its directory's sync fails after the file has
// landed (ADR 0022), forced with the umask, which unix has: a directory
// --init creates with no read permission can take a file, by its temporary
// and a hard link, but can't be opened to sync.
package verify_test

import (
	"os"
	"strings"
	"syscall"
	"testing"
)

// TestInventoryInitReportsAFileWhoseSyncFailed: with a umask that leaves
// read permission off the registry/inventory/ that --init creates, the
// inventory is stored but its directory can't be opened to sync: --init
// exits 2, says on stdout that it wrote the file, and on stderr that the
// file is written but the sync failed.
func TestInventoryInitReportsAFileWhoseSyncFailed(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running with privileges that open a directory with no read permission")
	}
	root := corpusRoot(t)
	mkdir(t, full(root, "registry"))
	t.Cleanup(func() { os.Chmod(full(root, "registry/inventory"), 0o755) })
	old := syscall.Umask(0o444)
	code, stdout, stderr := initAt(t, root, "--init")
	syscall.Umask(old)
	if fi, err := os.Stat(full(root, "registry/inventory")); err != nil || fi.Mode().Perm()&0o400 != 0 {
		t.Fatalf("registry/inventory: %v, %v; want it created with no read permission", fi, err)
	}
	wrote := invPath + ": wrote "
	said := "regcorpus inventory: " + invPath + " is written, but syncing "
	if code != 2 || !strings.HasPrefix(stdout, wrote) || !strings.HasPrefix(stderr, said) {
		t.Errorf("exit %d, stdout %q, stderr %q; want 2, %q…, %q…", code, stdout, stderr, wrote, said)
	}
	if err := os.Chmod(full(root, "registry/inventory"), 0o755); err != nil {
		t.Fatal(err)
	}
	if len(readAt(t, root, invPath)) == 0 {
		t.Errorf("%s is empty", invPath)
	}
}
