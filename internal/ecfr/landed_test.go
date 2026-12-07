// A meta.yaml that lands and whose directory's sync then fails (ADR 0022),
// written by plain fetch, fetch --verify or meta set. No umask reaches it,
// since each command reads that directory first, so update and storeOnce
// are made to report it as l0 reports such a file (l0's
// TestASyncFailureAfterTheFileLandedSaysItIsWritten): written, with an
// error saying so. Each command still prints the file's line and the
// findings it reached first, then the error, and exits 2.
package ecfr

import (
	"fmt"
	"path"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// unsynced ends the error a landed meta.yaml is reported with here.
const unsynced = " is written, but syncing its directory: injected sync failure"

// metaUnsynced makes update and storeOnce, until the test ends, report each
// meta.yaml they land as landed and its directory's sync failed.
func metaUnsynced(t *testing.T) {
	t.Helper()
	u, s := update, storeOnce
	update = func(root string, src l0.Source, set func(*meta.Meta, []byte, l0.State) (*l0.Derived, error)) ([]byte, l0.Wrote, error) {
		b, w, err := u(root, src, set)
		if err == nil && w.Meta {
			err = fmt.Errorf("%s%s", src.MetaPath(), unsynced)
		}
		return b, w, err
	}
	storeOnce = func(root, p string, body []byte) (bool, error) {
		stored, err := s(root, p, body)
		if err == nil && stored && path.Base(p) == "meta.yaml" {
			err = fmt.Errorf("%s%s", p, unsynced)
		}
		return stored, err
	}
	t.Cleanup(func() { update, storeOnce = u, s })
}

// TestPlainFetchReportsAMetaYAMLWhoseSyncFailed: fetch stores the raw XML,
// then writes meta.yaml, which lands; it prints both lines, then the
// error, and exits 2.
func TestPlainFetchReportsAMetaYAMLWhoseSyncFailed(t *testing.T) {
	_, c := newFake(t)
	root := corpusRoot(t)
	metaUnsynced(t)
	code, stdout, stderr := fetchAt(t, root, c, "2026-11-22", "1024.30")
	want := "1024.30 2018-04-19: stored " + rawPath("1024.30") + " (sha256 " + sha(xmlBody("1024.30", latest["1024.30"])) + ")\n" +
		"1024.30 2018-04-19: wrote " + metaPath("1024.30") + "\n"
	said := "regcorpus fetch: 1024.30: " + metaPath("1024.30") + unsynced + "\n"
	if code != 2 || stdout != want || stderr != said {
		t.Errorf("exit %d, stdout %q, stderr %q; want 2, %q, %q", code, stdout, stderr, want, said)
	}
	if got := readFile(t, root, metaPath("1024.30")); got == "" {
		t.Errorf("%s is empty; want the meta.yaml that landed", metaPath("1024.30"))
	}
}

// TestVerifyReportsAMetaYAMLWhoseSyncFailed: --verify writes its verdict
// to meta.yaml, which lands: it prints the "wrote" line with the verdict
// and, on a govinfo mismatch, still reports the mismatch, a finding it
// reached first, beside the error; it exits 2, the larger code.
func TestVerifyReportsAMetaYAMLWhoseSyncFailed(t *testing.T) {
	for _, tc := range []struct {
		name    string
		was     *meta.NullDate // verified_on before the run
		granule string         // a word changed in govinfo's granule, or ""
		verdict string
		finding string
	}{
		{"a match", nil, "", `verified_on: "2026-11-25"` + boundTail(`"2026-11-25"`, text41), ""},
		{"a govinfo mismatch", &meta.NullDate{Date: "2026-11-20", Valid: true}, "application 46 days or more",
			"verified_on: null", "verified_on is null, written"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c := verifyFake(t)
			if tc.granule != "" {
				g := strings.Replace(string(repoFile(t, granule41)), "application 45 days or more", tc.granule, 1)
				f.set(govContent41, reply{body: g})
			}
			root := corpusRoot(t)
			stored41(t, root, tc.was)
			metaUnsynced(t)
			code, stdout, stderr := verifyAt(t, root, c, "2026-11-25", "1024.41")
			line := "1024.41: wrote " + metaPath("1024.41") + ": " + tc.verdict + "\n"
			said := "regcorpus fetch: 1024.41: " + metaPath("1024.41") + unsynced + "\n"
			if code != 2 || !strings.Contains(stdout, line) || !strings.HasSuffix(stderr, said) {
				t.Errorf("exit %d, stdout\n%s\nstderr %q; want 2, %q, and stderr ending %q", code, stdout, stderr, line, said)
			}
			if tc.finding != "" && !strings.Contains(stderr, tc.finding) {
				t.Errorf("stderr %q; want the govinfo mismatch too (%q)", stderr, tc.finding)
			}
		})
	}
}

// TestMetaSetReportsAMetaYAMLWhoseSyncFailed: meta set's meta.yaml lands:
// it prints the "wrote" line with the field, then the error, and exits 2.
func TestMetaSetReportsAMetaYAMLWhoseSyncFailed(t *testing.T) {
	root := citedCorpus(t)
	metaUnsynced(t)
	code, stdout, stderr := metaAt(t, root, "set", "1024.41", "version_effective_date", "2025-07-15")
	want := "1024.41: wrote " + metaPath("1024.41") + `: version_effective_date: "2025-07-15"` + "\n"
	said := "regcorpus meta: 1024.41: " + metaPath("1024.41") + unsynced + "\n"
	if code != 2 || stdout != want || stderr != said {
		t.Errorf("exit %d, stdout %q, stderr %q; want 2, %q, %q", code, stdout, stderr, want, said)
	}
}
