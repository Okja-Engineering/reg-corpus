//go:build unix

// A file fetch stores whose directory's sync then fails (ADR 0022), forced
// with the umask, which unix has: a directory fetch creates with no read
// permission takes the file, by its temporary and a hard link, but can't be
// opened to sync. fetch still says it stored the file.
package ecfr

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/l0"
)

// unreadableDirs runs run with a umask that leaves read permission off
// every directory it creates under root, then gives them read permission
// back, so the test can read them and remove them.
func unreadableDirs(t *testing.T, root string, run func()) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("running with privileges that open a directory with no read permission")
	}
	old := syscall.Umask(0o444)
	run()
	syscall.Umask(old)
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if d != nil && d.IsDir() {
			os.Chmod(p, 0o755)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// landedInCache reports whether stderr says the cache file at slash path p
// is written and its directory's sync failed, and never that the cache
// can't keep it, which stdout's "stored" would contradict.
func landedInCache(stderr, p string) bool {
	return strings.Contains(stderr, p+" is written, but syncing ") && !strings.Contains(stderr, "can't keep")
}

// TestFetchReportsAFileWhoseSyncFailed: plain fetch's raw XML, --date's
// point-in-time copy and --verify's granule, each stored in a directory
// fetch creates and then can't open to sync, are reported stored on
// stdout; stderr says the file is written but the sync failed, and fetch
// exits 2.
func TestFetchReportsAFileWhoseSyncFailed(t *testing.T) {
	t.Run("raw XML", func(t *testing.T) {
		_, c := newFake(t)
		root := corpusRoot(t)
		var code int
		var stdout, stderr string
		unreadableDirs(t, root, func() { code, stdout, stderr = fetchAt(t, root, c, "2026-11-22", "1024.30") })
		stored := "1024.30 2018-04-19: stored " + rawPath("1024.30") + " (sha256 " + sha(xmlBody("1024.30", latest["1024.30"])) + ")\n"
		said := "regcorpus fetch: 1024.30: " + rawPath("1024.30") + " is written, but syncing "
		if code != 2 || stdout != stored || !strings.HasPrefix(stderr, said) {
			t.Errorf("exit %d, stdout %q, stderr %q; want 2, %q, %q…", code, stdout, stderr, stored, said)
		}
	})
	t.Run("--date", func(t *testing.T) {
		_, c := newFake(t)
		root := corpusRoot(t)
		var code int
		var stdout, stderr string
		unreadableDirs(t, root, func() {
			code, stdout, stderr = fetchAt(t, root, c, "2026-11-22", "--date", "2025-05-15", "1024.41")
		})
		cached := ".cache/ecfr/title-12/1024.41/2025-05-15.xml"
		stored := "1024.41 2025-05-15: stored " + cached + " (sha256 " + sha(xmlBody("1024.41", "2025-05-15")) + ")\n"
		if code != 2 || stdout != stored || !landedInCache(stderr, cached) {
			t.Errorf("exit %d, stdout %q, stderr %q; want 2, %q, and %s written, kept by the cache", code, stdout, stderr, stored, cached)
		}
	})
	t.Run("--verify's granule", func(t *testing.T) {
		f, c := verifyFake(t)
		f.set(govContent41, reply{body: string(repoFile(t, granule41))})
		root := corpusRoot(t)
		stored41(t, root, nil)
		var code int
		var stdout, stderr string
		unreadableDirs(t, root, func() { code, stdout, stderr = verifyAt(t, root, c, "2026-11-25", "1024.41") })
		cached := cache41(l0.SHA256Hex(repoFile(t, granule41)))
		if code != 2 || !strings.HasSuffix(stdout, "1024.41: govinfo: stored "+cached+"\n") || !landedInCache(stderr, cached) {
			t.Errorf("exit %d, stdout %q, stderr %q; want 2, the granule stored, and %s written, kept by the cache", code, stdout, stderr, cached)
		}
	})
}
