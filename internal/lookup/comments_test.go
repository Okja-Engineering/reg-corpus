// Tests for Supplement I's comment anchors and the comments line (R8;
// plan step 8, ADR 0016: the owner's F14 call, "Add a comments: line"), on
// corpus roots in t.TempDir() holding the committed files of 1024.41 and,
// but in TestNoCommentsLineWhereTheCorpusKeepsNone, of supplement-i/41
// (read, never written).
package lookup_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

const (
	metaSupp = dirSupp + "/meta.yaml"
	treeSupp = dirSupp + "/tree.json"
	textSupp = dirSupp + "/text.md"
)

// withComments is corpus with Supplement I's comments on 1024.41, as the
// source table has them since plan step 8.
func withComments(root string) lookup.Corpus {
	c := corpus(root)
	c.Sources[0].Comments = &lookup.Source{Name: "supplement-i/41", Stored: srcSupp}
	return c
}

// committedSupp is supplement-i/41's committed meta.yaml, parsed.
func committedSupp(t *testing.T) meta.Meta {
	t.Helper()
	m, err := meta.Parse(committed(t, metaSupp))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// storedBoth makes a corpus root holding the committed files of 1024.41
// and of supplement-i/41.
func storedBoth(t *testing.T) string {
	t.Helper()
	root := stored(t)
	for _, p := range []string{srcSupp.RawPath(committedSupp(t).SourceVersionDate), metaSupp, treeSupp, textSupp} {
		put(t, root, p, committed(t, p))
	}
	return root
}

// suppTree is supplement-i/41's committed tree.json, decoded.
func suppTree(t *testing.T) *parse.Tree {
	t.Helper()
	var tr parse.Tree
	if err := json.Unmarshal(committed(t, treeSupp), &tr); err != nil {
		t.Fatal(err)
	}
	return &tr
}

// suppNode is the comment or sub-item of the slice with anchor ID id.
func suppNode(t *testing.T, id string) *parse.Node {
	t.Helper()
	tr := suppTree(t)
	for _, n := range anchors.NewDocument(tr).Nodes() {
		if n.Kind != parse.Heading && anchors.ID(tr.AnchorSection(), n.Path) == id {
			return n
		}
	}
	t.Fatalf("no comment %s", id)
	return nil
}

// TestTextPrintsAComment: a comment's ID, its paragraph's, "interp" and
// its number, prints its own text, sha256 and sub-items' IDs, and
// supplement-i/41's meta.yaml; no comments line, and in --json no comments
// key, since a comment has none.
func TestTextPrintsAComment(t *testing.T) {
	root := storedBoth(t)
	n := suppNode(t, "1024-41-b-2-i-interp-1")
	want := "1024-41-b-2-i-interp-1\n" + n.Text + "\n\nsha256: " + n.SHA256 + "\nchildren: none\n" +
		"meta.yaml: " + metaSupp + "\n" + string(committed(t, metaSupp))
	code, stdout, stderr, _ := run(withComments(root), "1024-41-b-2-i-interp-1")
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
	if !strings.HasPrefix(n.Text, "1. Foreclosure sale not scheduled. For purposes of § 1024.41(b)(2)(i),") {
		t.Errorf("the comment's text is %q", n.Text)
	}

	code, stdout, _, _ = run(withComments(root), "1024-41-b-interp-1")
	if code != 0 || !strings.Contains(stdout, "\nchildren: 1024-41-b-interp-1-i 1024-41-b-interp-1-ii\n") || strings.Contains(stdout, "\ncomments:") {
		t.Errorf("a comment with sub-items: exit %d, stdout:\n%s", code, stdout)
	}
	sub := suppNode(t, "1024-41-b-interp-1-ii")
	code, stdout, _, _ = run(withComments(root), "1024-41-b-interp-1-ii")
	if code != 0 || !strings.HasPrefix(stdout, "1024-41-b-interp-1-ii\n"+sub.Text+"\n\nsha256: "+sub.SHA256+"\nchildren: none\nmeta.yaml: "+metaSupp+"\n") {
		t.Errorf("a sub-item: exit %d, stdout:\n%s", code, stdout)
	}

	mj, err := meta.JSON(committedSupp(t))
	if err != nil {
		t.Fatal(err)
	}
	text, _ := json.Marshal(n.Text)
	wantJSON := `{"anchor":"1024-41-b-2-i-interp-1","text":` + string(text) + `,"sha256":"` + n.SHA256 + `","children":[],"meta_path":"` + metaSupp + `","meta":` + string(mj) + "}\n"
	if _, stdout, _, _ = run(withComments(root), "--json", "1024-41-b-2-i-interp-1"); stdout != wantJSON {
		t.Errorf("--json:\n%s\nwant:\n%s", stdout, wantJSON)
	}
}

// TestTextPrintsAParagraphsComments: a paragraph of 1024.41 prints, after
// its children, "comments:" and the IDs of the comments under the heading
// that names it, in document order, or none: for a paragraph whose heading
// has no comments, and for one with no heading. In --json, "comments" is
// an array after "children".
func TestTextPrintsAParagraphsComments(t *testing.T) {
	root := storedBoth(t)
	for id, want := range map[string]string{
		"1024-41-b-2-i":   "1024-41-b-2-i-interp-1",
		"1024-41-c-3-i":   "1024-41-c-3-i-interp-1 1024-41-c-3-i-interp-2 1024-41-c-3-i-interp-3",
		"1024-41-b-2-i-B": "1024-41-b-2-i-B-interp-1",
		"1024-41-b-2":     "none", // its heading, "41(b)(2)Review…", has no comments
		"1024-41-b-2-i-A": "none", // no heading names it
		"1024-41-a":       "none",
	} {
		code, stdout, stderr, _ := run(withComments(root), id)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "\nchildren: ") || !strings.Contains(stdout, "\ncomments: "+want+"\nmeta.yaml: "+metaPath+"\n") {
			t.Errorf("%s: exit %d, stderr %q, stdout:\n%s\nwant comments: %s before its meta.yaml line", id, code, stderr, stdout, want)
		}
	}
	_, stdout, _, _ := run(withComments(root), "--json", "1024-41-c-3-i")
	if want := `"children":["1024-41-c-3-i-A","1024-41-c-3-i-B","1024-41-c-3-i-C","1024-41-c-3-i-D","1024-41-c-3-i-E","1024-41-c-3-i-F"],"comments":["1024-41-c-3-i-interp-1","1024-41-c-3-i-interp-2","1024-41-c-3-i-interp-3"],"meta_path":`; !strings.Contains(stdout, want) {
		t.Errorf("--json: %s\nwant it to hold %s", stdout, want)
	}
	if _, stdout, _, _ = run(withComments(root), "--json", "1024-41-a"); !strings.Contains(stdout, `"comments":[],"meta_path":`) {
		t.Errorf("--json, no comments: %s; want comments []", stdout)
	}
}

// TestNoCommentsLineWhereTheCorpusKeepsNone (PR #13's round 1, §6): "none"
// says only that a paragraph has no official comments, so it is never
// printed where the corpus keeps no comments on its section: a paragraph
// of a section with no comments source prints no comments line, and its
// --json no comments key.
func TestNoCommentsLineWhereTheCorpusKeepsNone(t *testing.T) {
	root := stored(t)
	c := corpus(root)
	c.Sources[0].Comments = nil
	for _, id := range []string{"1024-41-a", "1024-41-b-2-i"} {
		a, err := c.Anchor(id)
		if err != nil || a.Comments != nil {
			t.Errorf("Anchor(%s) = %+v, %v; want no comments listed", id, a, err)
		}
		code, stdout, stderr, _ := run(c, id)
		if code != 0 || stderr != "" || strings.Contains(stdout, "\ncomments:") || !strings.Contains(stdout, "\nchildren: ") {
			t.Errorf("%s: exit %d, stderr %q, stdout:\n%s\nwant no comments line", id, code, stderr, stdout)
		}
		if _, stdout, _, _ = run(c, "--json", id); strings.Contains(stdout, `"comments"`) || !strings.Contains(stdout, `"children":`) {
			t.Errorf("%s --json: %s; want no comments key", id, stdout)
		}
	}
}

// TestCommentAnchorsResolveExactly: a comment ID resolves only to a node
// the slice holds. Tried, each no anchor (ErrNoAnchor, exit 1): a number
// past the last, a heading's own path under "interp", a sub-item the
// comment doesn't have, a comment on a paragraph no heading names, and
// "interp" in another case and a number with a leading zero.
func TestCommentAnchorsResolveExactly(t *testing.T) {
	root := storedBoth(t)
	for _, id := range []string{"1024-41-b-2-i-interp-99", "1024-41-b-2-i-interp", "1024-41-b-2-i-interp-1-i", "1024-41-b-2-i-A-interp-1", "1024-41-b-2-i-Interp-1", "1024-41-b-2-i-interp-01"} {
		a, err := withComments(root).Anchor(id)
		if a != nil || !errors.Is(err, lookup.ErrNoAnchor) || !strings.Contains(err.Error(), "no anchor \""+id+"\"") {
			t.Errorf("%s: %+v, %v; want ErrNoAnchor", id, a, err)
		}
		if code, stdout, _, _ := run(withComments(root), id); code != 1 || stdout != "" {
			t.Errorf("%s: exit %d, stdout %q; want 1 and nothing", id, code, stdout)
		}
	}
}

// TestCommentsRefuseWithTheirSource: the comments line reads and checks
// supplement-i/41 (the owner's F14: "refuses if they refuse"), and a
// comment reads it, and 1024.41, against which its headings resolve.
// Tried: for a paragraph, supplement-i/41 with no meta.yaml or a stale
// tree.json, and for a comment, a stale tree.json of 1024.41; each
// refuses, an *l0.Conflict, with nothing printed (exit 1).
func TestCommentsRefuseWithTheirSource(t *testing.T) {
	for _, tc := range []struct {
		name, id, say string
		edit          func(t *testing.T, root string)
	}{
		{"a paragraph, no supplement-i/41", "1024-41-b-2-i", metaSupp + " does not exist",
			func(t *testing.T, root string) { remove(t, root, metaSupp) }},
		{"a paragraph, a stale tree.json of supplement-i/41", "1024-41-b-2-i", treeSupp,
			func(t *testing.T, root string) { put(t, root, treeSupp, []byte("{}\n")) }},
		{"a comment, a stale tree.json of 1024.41", "1024-41-b-2-i-interp-1", "resolve against 1024.41, which refuses",
			func(t *testing.T, root string) { put(t, root, treePath, []byte("{}\n")) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := storedBoth(t)
			tc.edit(t, root)
			_, err := withComments(root).Anchor(tc.id)
			var c *l0.Conflict
			if !errors.As(err, &c) || !strings.Contains(err.Error(), tc.say) {
				t.Errorf("Anchor(%s) = %v; want a conflict saying %q", tc.id, err, tc.say)
			}
			if code, stdout, _, _ := run(withComments(root), tc.id); code != 1 || stdout != "" {
				t.Errorf("exit %d, stdout %q; want 1 and nothing", code, stdout)
			}
		})
	}
}

// TestAMissIsNotReadWithItsComments: an ID that 1024.41's derived tree
// doesn't hold is no anchor (ErrNoAnchor, exit 1), refused without reading
// supplement-i/41, so its refusal, here no meta.yaml, isn't the error.
func TestAMissIsNotReadWithItsComments(t *testing.T) {
	root := storedBoth(t)
	remove(t, root, metaSupp)
	const id = "1024-41-zz"
	a, err := withComments(root).Anchor(id)
	var c *l0.Conflict
	if a != nil || !errors.Is(err, lookup.ErrNoAnchor) || errors.As(err, &c) {
		t.Errorf("Anchor(%s) = %+v, %v; want ErrNoAnchor, not supplement-i/41's refusal", id, a, err)
	}
	if code, stdout, _, _ := run(withComments(root), id); code != 1 || stdout != "" {
		t.Errorf("exit %d, stdout %q; want 1 and nothing", code, stdout)
	}
}
