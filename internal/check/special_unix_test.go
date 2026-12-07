//go:build unix

// A named pipe under registry/ (C6 registry state). Mkfifo exists only on
// unix, so this test builds only there; the rest of the suite builds anywhere.
package check

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// An overlay write over a named pipe is an error, as over any entry that
// isn't a regular file (TestRunRespectsWhatIsAtAPath).
func TestRunRefusesAWriteOverASpecialFile(t *testing.T) {
	for _, p := range []string{"registry/records/RX-41-TEST-01.yaml", "staging/RX-41-TEST-01.yaml", unitsFile} {
		root := corpus(t, map[string]string{"registry/verify.log": ""})
		full := filepath.Join(root, filepath.FromSlash(p))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.Remove(full) // the manifest the corpus holds
		if err := syscall.Mkfifo(full, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Run(root, table, ModeCorpus, Overlay{Write: map[string][]byte{p: []byte(gate)}}); err == nil {
			t.Errorf("%s: no error", p)
		}
	}
}

func TestSpecialFileFails(t *testing.T) {
	root := corpus(t, map[string]string{"registry/verify.log": ""})
	os.MkdirAll(filepath.Join(root, "registry", "records"), 0o755)
	if err := syscall.Mkfifo(filepath.Join(root, "registry", "records", "RX-41-TEST-01.yaml"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, got := lines(t, "--corpus", "--root", root)
	want(t, code, got, 1, p1+"is a special file; registry/ holds only regular files")
}
