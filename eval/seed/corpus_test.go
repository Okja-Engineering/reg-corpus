// Tests for the corpus the seed tool reads (plan step 10; ADR 0019,
// "drawn_against"): what a draw records it drew against is what its
// anchors were read from.
package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
)

// copyCorpus copies the committed sources/ into a new corpus root.
func copyCorpus(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join(repoRoot, "sources")
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(repoRoot, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(root, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(root, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// TestDrawnAgainstIsWhatTheAnchorsWereReadFrom (the chief of staff's Round
// 13): the sha256_text drawn_against records for 1024.41 and
// supplement-i/41 is the one in the meta.yaml the anchors were read with,
// taken from that read: a stored file that changes or goes after the
// corpus is read is not read again. The cite-only 1024.30 and 1024.31,
// which no anchor is read from, are each read once.
func TestDrawnAgainstIsWhatTheAnchorsWereReadFrom(t *testing.T) {
	root := copyCorpus(t)
	k, err := loadCorpus(ecfr.Corpus(root))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, a := range k.anchors {
		want[a.MetaPath] = string(a.Meta.SHA256Text)
	}
	if len(want) != 2 {
		t.Fatalf("the anchors were read from %d meta.yaml files; want 1024.41's and supplement-i/41's", len(want))
	}
	for p := range want {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(p))); err != nil {
			t.Fatal(err)
		}
	}
	srcs, err := k.sources()
	if err != nil {
		t.Fatalf("sources read 1024.41 or supplement-i/41 again: %v", err)
	}
	got := map[string]string{}
	for _, s := range srcs {
		got[s.Name] = s.SHA256Text
	}
	check := func(s lookup.Source) {
		if w, ok := want[s.Stored.MetaPath()]; ok && got[s.Name] != w {
			t.Errorf("%s: drawn_against %q; the anchors were read with %q", s.Name, got[s.Name], w)
		}
	}
	for _, s := range k.src.Sources {
		check(s)
		if s.Comments != nil {
			check(*s.Comments)
		}
	}
	if len(srcs) != 4 || got["1024.30"] == "" || got["1024.31"] == "" {
		t.Errorf("drawn_against %v; want the four sources, 1024.30 and 1024.31 read once", srcs)
	}

	// A cite-only source that refuses is still an error.
	if err := os.Remove(filepath.Join(root, "sources", "ecfr", "title-12", "1024.31", "meta.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, err := k.sources(); err == nil {
		t.Error("sources: no error with 1024.31's meta.yaml gone")
	}
}
