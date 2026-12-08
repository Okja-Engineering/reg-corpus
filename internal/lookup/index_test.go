// Tests for Index (plan step 13; ADR 0021, decision 6): the corpus loaded
// once, a refusal per source, every anchor resolved as Anchor resolves it,
// the conditional lead-ins above an anchor, the operative anchors of an
// inventoried section and its comments, and which sections are
// inventoried. On corpus roots in t.TempDir() holding the committed files
// (read, never written).
package lookup_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// storedEvery makes a corpus root holding the committed files of all four
// sources.
func storedEvery(t *testing.T) string {
	t.Helper()
	root := storedAll(t)
	for _, p := range []string{srcSupp.RawPath(committedSupp(t).SourceVersionDate), metaSupp, treeSupp, textSupp} {
		put(t, root, p, committed(t, p))
	}
	return root
}

// anchorIDs is every anchor ID of the committed tree at slash path p.
func anchorIDs(t *testing.T, p string) []string {
	t.Helper()
	tr := parseTree(t, p)
	var out []string
	for _, n := range anchors.NewDocument(tr).Nodes() {
		if n.Kind.Anchor() {
			out = append(out, anchors.ID(tr.AnchorSection(), n.Path))
		}
	}
	return out
}

func parseTree(t *testing.T, p string) *parse.Tree {
	t.Helper()
	var tr parse.Tree
	if err := json.Unmarshal(committed(t, p), &tr); err != nil {
		t.Fatal(err)
	}
	return &tr
}

// TestIndexResolvesAsAnchorDoes: on the committed corpus nothing is
// refused, and every anchor of every source resolves to the node Anchor
// prints, its text and sha256, in its source, with the document it is in.
func TestIndexResolvesAsAnchorDoes(t *testing.T) {
	c := withComments(storedEvery(t))
	ix := c.Index()
	if r := ix.Refused(); len(r) != 0 {
		t.Fatalf("Refused() = %v", r)
	}
	n := 0
	for _, src := range []struct{ name, tree string }{
		{"1024.41", treePath}, {"supplement-i/41", treeSupp},
		{"1024.30", src30.TreePath()}, {"1024.31", src31.TreePath()},
	} {
		for _, id := range anchorIDs(t, src.tree) {
			n++
			want, err := c.Anchor(id)
			if err != nil {
				t.Fatalf("Anchor(%s): %v", id, err)
			}
			got, err := ix.Resolve(id)
			if err != nil {
				t.Fatalf("Resolve(%s): %v", id, err)
			}
			if got.ID != id || got.Node.Text != want.Text || got.Node.SHA256 != want.SHA256 || got.Source != src.name {
				t.Errorf("Resolve(%s) = %s, %q, %s in %s; Anchor %q, %s", id, got.ID, got.Node.Text, got.Node.SHA256, got.Source, want.Text, want.SHA256)
			}
			if _, err := got.Doc.Runs([]*parse.Node{got.Node}); err != nil {
				t.Errorf("Resolve(%s): the node is not in its document: %v", id, err)
			}
		}
	}
	if n < 200 {
		t.Errorf("only %d anchors", n)
	}
}

// TestIndexMisses: an ID that names no source, a section's own ID, an ID
// the tree doesn't hold (another case included) and a comment's ID under
// a section with no comments are refused as Anchor refuses them.
func TestIndexMisses(t *testing.T) {
	c := withComments(storedEvery(t))
	ix := c.Index()
	for id, kind := range map[string]error{
		"1024-99-a":          lookup.ErrNoSource,
		"1024-41":            lookup.ErrNoAnchor,
		"1024-41-zz":         lookup.ErrNoAnchor,
		"1024-41-B":          lookup.ErrNoAnchor,
		"1024-30-a-interp-1": lookup.ErrNoAnchor,
		"1024-41-b-interp-9": lookup.ErrNoAnchor,
	} {
		_, err := ix.Resolve(id)
		_, aerr := c.Anchor(id)
		if !errors.Is(err, kind) || errors.Is(err, lookup.ErrRefused) || err.Error() != aerr.Error() {
			t.Errorf("Resolve(%s) = %v; want %v as Anchor's %v", id, err, kind, aerr)
		}
	}
}

// TestIndexRefusesPerSource: each source's refusal is kept on its own, with
// the error Anchor gives for an anchor of it; an anchor of a refused
// source is ErrRefused, wrapping that error; a refusal of the comments
// alone leaves the section resolvable; a refused section refuses its
// comments, which resolve against it; a root that isn't the corpus root
// refuses every source.
func TestIndexRefusesPerSource(t *testing.T) {
	unbound := func(t *testing.T, root string) {
		m := committedMeta(t)
		m.VerifiedOn = &meta.NullDate{Date: "2026-01-01", Valid: true}
		m.VerifiedSHA256Text = ""
		putMeta(t, root, m)
	}
	for _, tc := range []struct {
		name     string
		edit     func(t *testing.T, root string)
		refused  []string // the sources refused, in table order
		as       []string // an anchor of each, whose Anchor error its refusal is
		resolves []string // anchors that still resolve
	}{
		{"a stale tree.json of supplement-i/41", func(t *testing.T, root string) { put(t, root, treeSupp, []byte("{}\n")) },
			[]string{"supplement-i/41"}, []string{"1024-41-b-2-i-interp-1"}, []string{"1024-41-b-2-i", "1024-30-a"}},
		{"no meta.yaml of supplement-i/41", func(t *testing.T, root string) { remove(t, root, metaSupp) },
			[]string{"supplement-i/41"}, []string{"1024-41-b-2-i-interp-1"}, []string{"1024-41-a"}},
		{"a stale tree.json of 1024.41", func(t *testing.T, root string) { put(t, root, treePath, []byte("{}\n")) },
			[]string{"1024.41", "supplement-i/41"}, []string{"1024-41-a", "1024-41-b-2-i-interp-1"}, []string{"1024-30-a", "1024-31-day"}},
		{"an unbound verified_on of 1024.41", unbound,
			[]string{"1024.41"}, []string{"1024-41-a"}, []string{"1024-41-b-2-i-interp-1", "1024-31-day"}},
		{"no 1024.30", func(t *testing.T, root string) { remove(t, root, src30.MetaPath()) },
			[]string{"1024.30"}, []string{"1024-30-a"}, []string{"1024-41-a", "1024-31-day"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := storedEvery(t)
			tc.edit(t, root)
			c := withComments(root)
			ix := c.Index()
			var names []string
			for _, r := range ix.Refused() {
				names = append(names, r.Source)
			}
			if !slices.Equal(names, tc.refused) {
				t.Fatalf("Refused() = %v, want %v", ix.Refused(), tc.refused)
			}
			for i, r := range ix.Refused() {
				_, aerr := c.Anchor(tc.as[i])
				if r.Err == nil || aerr == nil || r.Err.Error() != aerr.Error() {
					t.Errorf("%s: refused with %v; Anchor(%s) says %v", r.Source, r.Err, tc.as[i], aerr)
				}
				if !strings.HasPrefix(r.Dir, sourcesDir+"/") {
					t.Errorf("%s: dir %q", r.Source, r.Dir)
				}
				_, err := ix.Resolve(tc.as[i])
				if !errors.Is(err, lookup.ErrRefused) || !errors.Is(err, r.Err) {
					t.Errorf("Resolve(%s) = %v; want ErrRefused wrapping %v", tc.as[i], err, r.Err)
				}
			}
			for _, id := range tc.resolves {
				if _, err := ix.Resolve(id); err != nil {
					t.Errorf("Resolve(%s): %v", id, err)
				}
			}
		})
	}
	t.Run("not the corpus root", func(t *testing.T) {
		ix := withComments(t.TempDir()).Index()
		if len(ix.Refused()) != 4 {
			t.Fatalf("Refused() = %v", ix.Refused())
		}
		for _, r := range ix.Refused() {
			if !errors.Is(r.Err, lookup.ErrNotRoot) {
				t.Errorf("%s: %v", r.Source, r.Err)
			}
		}
		if _, err := ix.Resolve("1024-41-a"); !errors.Is(err, lookup.ErrRefused) || !errors.Is(err, lookup.ErrNotRoot) {
			t.Errorf("Resolve = %v", err)
		}
	})
}

// TestIndexLeadIns: an anchor's conditional-lead-in ancestors in its own
// source's tree, nearest first ((c)(3)(i) opens "Except as provided"; its
// grandchild (D)(1) is under it through (D), which is no lead-in).
func TestIndexLeadIns(t *testing.T) {
	ix := withComments(storedEvery(t)).Index()
	for id, want := range map[string][]string{
		"1024-41-c-3-i-D-1":        {"1024-41-c-3-i"},
		"1024-41-c-3-i-D":          {"1024-41-c-3-i"},
		"1024-41-c-3-i":            nil,
		"1024-41-a":                nil,
		"1024-41-c-4-i-interp-1-i": {"1024-41-c-4-i-interp-1"},
		"1024-31-day":              nil,
	} {
		got, err := ix.Resolve(id)
		if err != nil || !slices.Equal(got.LeadIns, want) {
			t.Errorf("Resolve(%s).LeadIns = %q, %v; want %q", id, got.LeadIns, err, want)
		}
	}
	t.Run("nearest first", func(t *testing.T) {
		root := built(t, section("(a) If a thing happens, a party shall:", "(1) Unless told, the party shall:", "(i) Act now."))
		got, err := corpus(root).Index().Resolve("1024-41-a-1-i")
		if err != nil || !slices.Equal(got.LeadIns, []string{"1024-41-a-1", "1024-41-a"}) {
			t.Errorf("LeadIns = %q, %v", got.LeadIns, err)
		}
	})
}

// TestIndexOperative: the operative anchors of an inventoried section,
// then of its comments, in document order; a cite-only section has none to
// list; a refused source refuses the list.
func TestIndexOperative(t *testing.T) {
	var want []string
	for _, p := range []string{treePath, treeSupp} {
		tr := parseTree(t, p)
		for _, n := range anchors.NewDocument(tr).Nodes() {
			if !n.Kind.Anchor() {
				continue
			}
			if ok, err := anchors.Operative(n); err != nil || ok {
				want = append(want, anchors.ID(tr.AnchorSection(), n.Path))
			}
		}
	}
	root := storedEvery(t)
	ix := withComments(root).Index()
	got, err := ix.Operative("1024.41")
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Operative(1024.41) = %d anchors, %v; want %d", len(got), err, len(want))
	}
	if !slices.Contains(got, "1024-41-b-2-i-interp-1") || slices.Contains(got, "1024-41-b") {
		t.Errorf("Operative(1024.41) = %v", got)
	}
	if _, err := ix.Operative("1024.30"); !errors.Is(err, lookup.ErrCiteOnly) {
		t.Errorf("Operative(1024.30) = %v", err)
	}
	if _, err := ix.Operative("supplement-i/41"); !errors.Is(err, lookup.ErrNoSource) {
		t.Errorf("Operative(supplement-i/41) = %v", err)
	}
	remove(t, root, metaSupp)
	if got, err := withComments(root).Index().Operative("1024.41"); got != nil || !errors.Is(err, lookup.ErrRefused) {
		t.Errorf("Operative with supplement-i/41 refused = %v, %v", got, err)
	}
	if got := ix.Inventoried(); !slices.Equal(got, []string{"1024.41"}) {
		t.Errorf("Inventoried() = %v", got)
	}
}

// TestIndexTrees: a section's derived tree and its comments' (plan step
// 16's units), the committed trees; a cite-only section has no comments
// tree; a name not in the table is ErrNoSource; a refusal of either source
// is ErrRefused, and no trees.
func TestIndexTrees(t *testing.T) {
	root := storedEvery(t)
	ix := withComments(root).Index()
	sec, com, err := ix.Trees("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		got  *parse.Tree
		path string
	}{{sec, treePath}, {com, treeSupp}} {
		want, _ := json.Marshal(parseTree(t, tc.path))
		if got, _ := json.Marshal(tc.got); string(got) != string(want) {
			t.Errorf("Trees(1024.41): the tree of %s differs from the committed one", tc.path)
		}
	}
	// The trees are the caller's: changing one changes nothing the index
	// holds, so a second call returns the committed trees again.
	sec.Children[0].Text, sec.Children[0].Path[0] = "changed", "changed"
	com.Children = nil
	again, againCom, err := ix.Trees("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		got  *parse.Tree
		path string
	}{{again, treePath}, {againCom, treeSupp}} {
		want, _ := json.Marshal(parseTree(t, tc.path))
		if got, _ := json.Marshal(tc.got); string(got) != string(want) {
			t.Errorf("Trees(1024.41) after a caller changed its trees: the tree of %s changed", tc.path)
		}
	}
	if sec, com, err := ix.Trees("1024.30"); err != nil || sec == nil || com != nil {
		t.Errorf("Trees(1024.30) = %v, %v, %v", sec, com, err)
	}
	if _, _, err := ix.Trees("supplement-i/41"); !errors.Is(err, lookup.ErrNoSource) {
		t.Errorf("Trees(supplement-i/41) = %v", err)
	}
	remove(t, root, metaSupp)
	if sec, com, err := withComments(root).Index().Trees("1024.41"); sec != nil || com != nil || !errors.Is(err, lookup.ErrRefused) {
		t.Errorf("Trees with supplement-i/41 refused = %v, %v, %v", sec, com, err)
	}
}
