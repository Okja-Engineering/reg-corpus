// A source whose anchors the index can't judge is refused (ADR 0021,
// decision 6): Resolve and Operative give only ErrNoSource, ErrNoAnchor,
// ErrCiteOnly or ErrRefused, never a predicate's raw error, so a C6 rule
// skips an anchor only for a refusal its C6 hashes line already reports.
// The committed L0 can't reach this, so the tree is built in Go, with
// invented text.
package lookup

import (
	"errors"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

func TestAnAnchorTheIndexCantJudgeRefusesItsSource(t *testing.T) {
	// (a)'s own text isn't valid UTF-8, so neither anchors.Operative nor
	// anchors.ConditionalLeadIn can judge it; (b) and (a)(1) are plain.
	tree := func() *parse.Tree {
		return &parse.Tree{Section: "9999.1", Children: []*parse.Node{
			{Path: []string{"a"}, Kind: parse.Letter, Text: "(a) If \xff a lead-in:", Children: []*parse.Node{
				{Path: []string{"a", "1"}, Kind: parse.Number, Text: "(1) An invented item."},
			}},
			{Path: []string{"b"}, Kind: parse.Letter, Text: "(b) An invented paragraph."},
		}}
	}
	src := Source{Name: "9999.1", Stored: l0.Source{Dir: "sources/test/9999.1", Role: meta.RoleInventoried, Name: "9999.1"}}
	ix := &Index{c: Corpus{Sources: []Source{src}}}
	ix.addLoaded(src, &loaded{s: src, d: &anchors.Derived{Tree: tree()}, m: &meta.Meta{}}, nil)

	refused := ix.Refused()
	if len(refused) != 1 || refused[0].Source != "9999.1" {
		t.Errorf("Refused() = %v; want 9999.1, whose anchor (a) can't be judged", refused)
	}
	for _, id := range []string{"9999-1-a-1", "9999-1-b"} {
		if _, err := ix.Resolve(id); !errors.Is(err, ErrRefused) {
			t.Errorf("Resolve(%s) = %v; want ErrRefused", id, err)
		}
	}
	if _, err := ix.Operative("9999.1"); !errors.Is(err, ErrRefused) {
		t.Errorf("Operative(9999.1) = %v; want ErrRefused", err)
	}

	// The same tree with (a)'s text valid: nothing refused, and (a)(1)'s
	// lead-in is (a).
	ok := tree()
	ok.Children[0].Text = "(a) If a lead-in:"
	ix = &Index{c: Corpus{Sources: []Source{src}}}
	ix.addLoaded(src, &loaded{s: src, d: &anchors.Derived{Tree: ok}, m: &meta.Meta{}}, nil)
	if r, err := ix.Resolve("9999-1-a-1"); err != nil || len(r.LeadIns) != 1 || r.LeadIns[0] != "9999-1-a" {
		t.Errorf("Resolve(9999-1-a-1) = %v, %v; want lead-in 9999-1-a", r.LeadIns, err)
	}
	if got, err := ix.Operative("9999.1"); err != nil || len(got) != 3 {
		t.Errorf("Operative(9999.1) = %v, %v; want (a), (a)(1) and (b)", got, err)
	}
}
