// Tests for Corpus.Operative (plan step 10, ADR 0019; design §2.1): the
// operative anchors of an inventoried section and of Supplement I's
// comments on it, in document order, each what Anchor resolves for its ID,
// read through the one loader Anchor reads through, so every stored-file
// fault Anchor refuses Operative refuses too. On corpus roots in
// t.TempDir() holding committed files (read, never written).
package lookup_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// operativeIDs is, worked out here from tr alone, the IDs of tr's nodes
// that are anchors and operative (anchors.Operative), in document order.
func operativeIDs(t *testing.T, tr *parse.Tree) []string {
	t.Helper()
	var ids []string
	for _, n := range anchors.NewDocument(tr).Nodes() {
		if !n.Kind.Anchor() {
			continue
		}
		ok, err := anchors.Operative(n)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			ids = append(ids, anchors.ID(tr.AnchorSection(), n.Path))
		}
	}
	return ids
}

func ids(as []lookup.Anchor) []string {
	out := []string{}
	for _, a := range as {
		out = append(out, a.ID)
	}
	return out
}

// TestOperativeListsTheOperativeAnchors: with Supplement I's comments,
// Operative("1024.41") is 1024.41's operative anchors in document order,
// then the slice's, each equal to what Anchor resolves for its ID (text,
// sha256, children, comments and meta.yaml); with none, 1024.41's alone.
// A heading-only lead-in such as 1024-41-b-2 is not listed, and a comment
// heading never is.
func TestOperativeListsTheOperativeAnchors(t *testing.T) {
	root := storedBoth(t)
	want := append(operativeIDs(t, committedTree(t)), operativeIDs(t, suppTree(t))...)
	got, err := withComments(root).Operative("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(got), want) {
		t.Fatalf("Operative: %v\nwant %v", ids(got), want)
	}
	for _, a := range got {
		r, err := withComments(root).Anchor(a.ID)
		if err != nil || !reflect.DeepEqual(*r, a) {
			t.Errorf("%s: Operative gives %+v; Anchor %+v, %v", a.ID, a, r, err)
		}
	}
	listed := map[string]bool{}
	for _, id := range want {
		listed[id] = true
	}
	for id, in := range map[string]bool{"1024-41-a": true, "1024-41-b-2-i": true, "1024-41-b-2-i-interp-1": true, "1024-41-b-interp-1-ii": true, "1024-41-b-2": false} {
		if listed[id] != in {
			t.Errorf("%s listed %t; want %t", id, listed[id], in)
		}
	}

	got, err = corpus(stored(t)).Operative("1024.41")
	if err != nil || !reflect.DeepEqual(ids(got), operativeIDs(t, committedTree(t))) {
		t.Errorf("no comments source: %v, %v; want 1024.41's operative anchors alone", ids(got), err)
	}
}

// TestOperativeRefusesWhatIsNoInventoriedSection: outside the corpus root,
// ErrNotRoot first; a name not in the source table, an anchor ID or the
// slice of Supplement I itself (reached only through its section),
// ErrNoSource; a cite-only section, ErrCiteOnly, before its files are read.
func TestOperativeRefusesWhatIsNoInventoriedSection(t *testing.T) {
	root := storedAll(t)
	for _, tc := range []struct {
		root, name string
		kind       error
	}{
		{t.TempDir(), "1024.41", lookup.ErrNotRoot},
		{t.TempDir(), "x", lookup.ErrNotRoot},
		{root, "1024.40", lookup.ErrNoSource},
		{root, "1024-41", lookup.ErrNoSource},
		{root, "supplement-i/41", lookup.ErrNoSource},
		{root, "1024.30", lookup.ErrCiteOnly},
		{root, "1024.31", lookup.ErrCiteOnly},
		{stored(t), "1024.30", lookup.ErrCiteOnly}, // its files absent
	} {
		got, err := withComments(tc.root).Operative(tc.name)
		if got != nil || !errors.Is(err, tc.kind) {
			t.Errorf("Operative(%s) in %s: %v, %v; want %v", tc.name, tc.root, ids(got), err, tc.kind)
		}
	}
}

// TestOperativeRefusesWhatAnchorRefuses (design §2.1's parity test): for
// every row of TestTextRefuses that has a corpus root, each a stored-file
// fault of 1024.41 or a root that is no corpus root, forgeries() among
// them, Operative("1024.41") refuses with Anchor's error, word for word,
// and of its kind. And with Supplement I's comments, every fault of
// supplement-i/41 that a paragraph refuses on, and a stale 1024.41 that a
// comment refuses on, Operative refuses too, an *l0.Conflict.
func TestOperativeRefusesWhatAnchorRefuses(t *testing.T) {
	n := 0
	for _, tc := range refusals(t) {
		if tc.root == nil {
			continue
		}
		n++
		t.Run(tc.name, func(t *testing.T) {
			c := corpus(tc.root(t))
			_, aerr := c.Anchor(tc.args[len(tc.args)-1])
			got, oerr := c.Operative("1024.41")
			if aerr == nil || got != nil || oerr == nil || oerr.Error() != aerr.Error() {
				t.Fatalf("Operative: %v, %v; Anchor's error %v", ids(got), oerr, aerr)
			}
			var ac, oc *l0.Conflict
			if errors.As(aerr, &ac) != errors.As(oerr, &oc) || errors.Is(aerr, lookup.ErrNotRoot) != errors.Is(oerr, lookup.ErrNotRoot) {
				t.Errorf("Operative's error %v is not of Anchor's kind, %v", oerr, aerr)
			}
		})
	}
	if n < 30 {
		t.Fatalf("%d stored-file faults; want every one TestTextRefuses runs", n)
	}

	for _, tc := range []struct {
		name string
		edit func(t *testing.T, root string)
	}{
		{"no supplement-i/41", func(t *testing.T, root string) { remove(t, root, metaSupp) }},
		{"a stale tree.json of supplement-i/41", func(t *testing.T, root string) { put(t, root, treeSupp, []byte("{}\n")) }},
		{"a stale text.md of supplement-i/41", func(t *testing.T, root string) { put(t, root, textSupp, []byte("x\n")) }},
		{"a stale tree.json of 1024.41", func(t *testing.T, root string) { put(t, root, treePath, []byte("{}\n")) }},
	} {
		t.Run("comments: "+tc.name, func(t *testing.T) {
			root := storedBoth(t)
			tc.edit(t, root)
			for _, id := range []string{"1024-41-b-2-i", "1024-41-b-2-i-interp-1"} {
				if _, err := withComments(root).Anchor(id); err == nil {
					t.Fatalf("Anchor(%s) resolves; the fault is no fault", id)
				}
			}
			got, err := withComments(root).Operative("1024.41")
			var c *l0.Conflict
			if got != nil || !errors.As(err, &c) {
				t.Errorf("Operative: %v, %v; want a conflict", ids(got), err)
			}
		})
	}
}

// unbind gives the meta.yaml at slash under root a verified_on date not
// bound to its sha256_text (no verified_sha256_text; ADR 0018's S2).
func unbind(t *testing.T, root, slash string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(slash)))
	if err != nil {
		t.Fatal(err)
	}
	m, err := meta.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	m.VerifiedOn, m.VerifiedSHA256Text = &meta.NullDate{Date: "2026-11-20", Valid: true}, ""
	if b, err = meta.Marshal(m); err != nil {
		t.Fatal(err)
	}
	put(t, root, slash, b)
}

// TestOperativeRefusesAnUnboundDateAsAnchorDoes (ADR 0018's binding, which
// Anchor checks last; design §2.1's parity): a verified_on date not bound
// to sha256_text in 1024.41's meta.yaml, supplement-i/41's or both,
// Operative("1024.41") refuses with the error Anchor gives a paragraph of
// 1024.41 that has comments, word for word: 1024.41's date first, after
// every other check, so a stale supplement-i/41 is refused for its stale
// file, not the date. Without a comments source, 1024.41's date alone.
func TestOperativeRefusesAnUnboundDateAsAnchorDoes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		unbound []string
		edit    func(t *testing.T, root string)
		want    string
	}{
		{"1024.41's date", []string{metaPath}, nil, metaPath + `: verified_on "2026-11-20"`},
		{"supplement-i/41's date", []string{metaSupp}, nil, metaSupp + `: verified_on "2026-11-20"`},
		{"both dates", []string{metaPath, metaSupp}, nil, metaPath + `: verified_on "2026-11-20"`},
		{"1024.41's date, supplement-i/41 stale", []string{metaPath}, func(t *testing.T, root string) { put(t, root, textSupp, []byte("x\n")) }, textSupp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := storedBoth(t)
			for _, p := range tc.unbound {
				unbind(t, root, p)
			}
			if tc.edit != nil {
				tc.edit(t, root)
			}
			_, aerr := withComments(root).Anchor("1024-41-b-2-i")
			got, oerr := withComments(root).Operative("1024.41")
			var c *l0.Conflict
			if aerr == nil || !strings.Contains(aerr.Error(), tc.want) {
				t.Fatalf("Anchor: %v; want a refusal naming %q", aerr, tc.want)
			}
			if got != nil || oerr == nil || oerr.Error() != aerr.Error() || !errors.As(oerr, &c) {
				t.Errorf("Operative: %d anchors, %v; want none and Anchor's conflict, %v", len(got), oerr, aerr)
			}
		})
	}
	root := stored(t)
	unbind(t, root, metaPath)
	_, aerr := corpus(root).Anchor("1024-41-a")
	got, oerr := corpus(root).Operative("1024.41")
	if aerr == nil || got != nil || oerr == nil || oerr.Error() != aerr.Error() {
		t.Errorf("no comments source: Operative %d anchors, %v; want none and Anchor's error %v", len(got), oerr, aerr)
	}
}
