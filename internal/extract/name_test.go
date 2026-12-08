// TestNameFor (ADR 0023, decision 16; the rulings' H1): every anchor of
// 1024.41 and its comments in the committed L0, the 163 operative ones
// among them, maps to a distinct name that PR #18's ID rule accepts as
// RX-41-<name>-NN (the design's h1-name-check, kept as a test); the
// design's three examples; and what isn't an anchor of 1024.41 or its
// comments has no name.
package extract_test

import (
	"path/filepath"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/extract"
	"github.com/okja-engineering/reg-corpus/internal/parse"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func TestNameFor(t *testing.T) {
	for anchor, want := range map[string]string{
		"1024-41-c-2-i":          "C2-I",
		"1024-41-c-2-v-A-1":      "C2-V-A1",
		"1024-41-b-1-interp-1-i": "B1-INTERP1-I",
		"1024-41-a":              "A",
	} {
		if got, err := extract.NameFor(anchor); err != nil || got != want {
			t.Errorf("NameFor(%s) = %q, %v; want %q", anchor, got, err, want)
		}
	}
	for _, bad := range []string{"1024-30-d", "1024-41", "1024-41-", "1024-41-1", "1024-41-b--1", "1024-31-day", ""} {
		if got, err := extract.NameFor(bad); err == nil {
			t.Errorf("NameFor(%q) = %q; want an error", bad, got)
		}
	}
	sec, com, err := ecfr.Corpus(filepath.Join("..", "..")).Index().Trees("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	all, operative := 0, 0
	for _, tr := range []*parse.Tree{sec, com} {
		for _, n := range anchors.NewDocument(tr).Nodes() {
			if !n.Kind.Anchor() {
				continue
			}
			id := anchors.ID(tr.AnchorSection(), n.Path)
			all++
			if op, err := anchors.Operative(n); err != nil {
				t.Fatal(err)
			} else if op {
				operative++
			}
			name, err := extract.NameFor(id)
			if err != nil {
				t.Errorf("NameFor(%s): %v", id, err)
				continue
			}
			if _, err := registry.ParseID("RX-41-" + name + "-01"); err != nil {
				t.Errorf("%s -> %s: not an ID's name", id, name)
			}
			if prev, dup := seen[name]; dup {
				t.Errorf("%s and %s -> %s", prev, id, name)
			}
			seen[name] = id
		}
	}
	if all != 182 || operative != 163 || len(seen) != all {
		t.Errorf("%d anchors, %d operative, %d distinct names; want 182, 163, 182", all, operative, len(seen))
	}
}
