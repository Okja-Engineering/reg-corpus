package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/eval/internal/cfrcite"
	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/c1pattern"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// section is the one section the eval draws from and its fixture scopes:
// 1024.41 and, through it, its 41() comments (ADR 0019, "Lists").
const section = "1024.41"

// corpus is the operative anchors of 1024.41 and its 41() comments, as
// lookup.Corpus.Operative lists them, in document order, each by ID.
type corpus struct {
	anchors []lookup.Anchor
	at      map[string]int // an ID's place in document order
	src     lookup.Corpus
}

// loadCorpus lists the operative anchors through c, checking every stored
// file they are read from (lookup.Corpus.Operative).
func loadCorpus(c lookup.Corpus) (*corpus, error) {
	as, err := c.Operative(section)
	if err != nil {
		return nil, err
	}
	k := &corpus{anchors: as, at: map[string]int{}, src: c}
	for i, a := range as {
		k.at[a.ID] = i
	}
	return k, nil
}

func (k *corpus) operative(id string) bool { _, ok := k.at[id]; return ok }

// text is id's own text, verbatim.
func (k *corpus) text(id string) string { return k.anchors[k.at[id]].Text }

// related reports whether a and b are the same anchor, or one is under the
// other: its ID starts with the other's and a "-" (ADR 0019, "Draw"). So a
// paragraph's comments are under it, as are its children.
func related(a, b string) bool {
	return a == b || strings.HasPrefix(a, b+"-") || strings.HasPrefix(b, a+"-")
}

// under reports whether id is root or under it.
func under(id, root string) bool { return id == root || strings.HasPrefix(id, root+"-") }

// subtree is root's operative anchors: root, if operative, and every
// operative anchor under it, comments included, in document order.
func (k *corpus) subtree(root string) []string {
	var out []string
	for _, a := range k.anchors {
		if under(a.ID, root) {
			out = append(out, a.ID)
		}
	}
	return out
}

// leaf reports whether no other operative anchor is under id, comments
// included.
func (k *corpus) leaf(id string) bool { return len(k.subtree(id)) == 1 }

// c1able reports whether id can be the C1 seed: a leaf for which
// c1pattern.DayCount holds on its own text exactly as Corpus.Anchor
// returns it, raw, not normalized (ADR 0019, "Lists" and "Draw").
func (k *corpus) c1able(id string) bool { return k.leaf(id) && c1pattern.DayCount(k.text(id)) }

// fixedNA is the fixture's fixed na scope (design §2.3), by the anchor
// whose subtree it is and its why: no eligibility list holds any of it,
// and applicability gives each anchor of it this why.
var fixedNA = []struct{ root, why string }{
	{"1024-41-a", "not_our_role"},
	{"1024-41-c-2-v", "product_out_of_scope"},
	{"1024-41-j", "product_out_of_scope"},
}

// fixedWhy is the why of id's fixed na entry, or "" outside the fixed
// scope.
func fixedWhy(id string) string {
	for _, f := range fixedNA {
		if under(id, f.root) {
			return f.why
		}
	}
	return ""
}

// comment reports whether id is a 41() comment's or sub-item's.
func comment(id string) bool { return slices.Contains(strings.Split(id, "-"), "interp") }

// cite is id's CFR cite (cfrcite.Format); every operative anchor has one.
func cite(id string) string {
	c, err := cfrcite.Format(id)
	if err != nil {
		panic(fmt.Sprintf("seed: an operative anchor with no cite: %v", err))
	}
	return c
}

// sources is each of the four stored sources' name and sha256_text, in the
// source table's order, a section's comments after it: what a draw is
// drawn against (ADR 0019, "drawn_against"). A source the anchors were
// read from gives the sha256_text of the meta.yaml that read checked (each
// anchor's Meta), so the record is what the draw drew from, never a second
// read of it (the chief of staff's Round 13). A cite-only source, which
// Operative never reads, is read once here, through anchors.CheckStored,
// so a source that refuses is an error.
func (k *corpus) sources() ([]source, error) {
	read := map[string]meta.SHA256{} // by meta.yaml path
	for _, a := range k.anchors {
		read[a.MetaPath] = a.Meta.SHA256Text
	}
	var out []source
	add := func(s lookup.Source) error {
		sum, ok := read[s.Stored.MetaPath()]
		if !ok {
			_, m, err := anchors.CheckStored(k.src.Root, s.Stored, "the eval's draw records only what it derives again")
			if err != nil {
				return err
			}
			sum = m.SHA256Text
		}
		out = append(out, source{Name: s.Name, SHA256Text: string(sum)})
		return nil
	}
	for _, s := range k.src.Sources {
		if err := add(s); err != nil {
			return nil, err
		}
		if s.Comments != nil {
			if err := add(*s.Comments); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}
