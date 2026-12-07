package units

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// The two manifests, by slash path from the corpus root.
const (
	UnitsPath    = "stages/02-extract/units.yaml"
	ManifestPath = "stages/02-extract/extracted.yaml"
)

// Entry is one entry of units.yaml: a unit's ID, and the anchors whose own
// text its text cites (xrefs), which the person approving the file may
// edit.
type Entry struct {
	Unit  string
	Xrefs []string
}

// interpSuffix ends a unit ID that names every comment on one paragraph:
// the paragraph's anchor ID and "-interp", with no number, so it is no
// anchor's ID (a comment's always has a number after "interp").
const interpSuffix = "-" + parse.Interp

// ParseUnits reads units.yaml: a sequence of mappings, each with exactly
// the keys unit (a non-empty string) and xrefs (a sequence of non-empty
// strings, empty allowed). Its problems are U05, at "<document>" when the
// file isn't one such sequence, else at the entry or its key.
func ParseUnits(b []byte) ([]Entry, []Problem) {
	items, ok := list(b)
	if !ok {
		return nil, []Problem{{document, "U05"}}
	}
	var es []Entry
	var ps []Problem
	for i, it := range items {
		m, ok := mapping(it)
		if !ok || !only(m, "unit", "xrefs") {
			ps = append(ps, Problem{at(i, ""), "U05"})
			continue
		}
		e := Entry{}
		if e.Unit, ok = str(m["unit"]); !ok {
			ps = append(ps, Problem{at(i, "unit"), "U05"})
		}
		xs, xps, ok := strs(m["xrefs"], at(i, "xrefs"), "U05", nil)
		if !ok {
			ps = append(ps, Problem{at(i, "xrefs"), "U05"})
		}
		ps = append(ps, xps...)
		e.Xrefs = xs
		es = append(es, e)
	}
	return es, ps
}

// only reports whether every key of m is one of keys.
func only(m map[string]*yaml.Node, keys ...string) bool {
	for k := range m {
		if !slices.Contains(keys, k) {
			return false
		}
	}
	return true
}

// Unit is one extraction unit as a Layout resolves it: its ID; whether it
// is a comment unit, and then the paragraph its comments interpret; and
// its content, the anchors it covers, in document order.
type Unit struct {
	ID        string
	Comment   bool
	Paragraph string
	Content   []string
}

// Layout is the inventoried sections' derived trees and their comments'
// as a unit is read against them: every anchor by ID, each node's parent,
// which anchors are operative, and each comment heading by the paragraph
// it names. Anchors of other sources (cite-only) are reached through the
// index, for xrefs.
type Layout struct {
	ix        *lookup.Index
	sections  []string                    // the inventoried sections' anchor IDs, e.g. "1024-41"
	nodes     map[string]*parse.Node      // every anchor of those trees, by ID
	ids       map[*parse.Node]string      // and the reverse
	parents   map[*parse.Node]*parse.Node // each node's parent; nil at the top
	operative map[string]bool             // each anchor's verdict
	order     []string                    // every anchor, regulation then comments, each tree in document order
	headings  map[string]*parse.Node      // each comment heading, by the ID of the paragraph it names
	headingOf map[*parse.Node]string      // and the reverse
	headOrder []string                    // those paragraph IDs, in the comments' document order
}

// NewLayout reads the trees of every inventoried section of ix and of its
// comments (Index.Trees), or returns the index's refusal.
func NewLayout(ix *lookup.Index) (*Layout, error) {
	l := &Layout{
		ix: ix, nodes: map[string]*parse.Node{}, ids: map[*parse.Node]string{},
		parents: map[*parse.Node]*parse.Node{}, operative: map[string]bool{}, headings: map[string]*parse.Node{},
		headingOf: map[*parse.Node]string{},
	}
	for _, name := range ix.Inventoried() {
		sec, com, err := ix.Trees(name)
		if err != nil {
			return nil, err
		}
		l.sections = append(l.sections, anchors.ID(sec.AnchorSection(), nil))
		for _, t := range []*parse.Tree{sec, com} {
			if t == nil {
				continue
			}
			if err := l.add(t); err != nil {
				return nil, err
			}
		}
	}
	return l, nil
}

func (l *Layout) add(t *parse.Tree) error {
	var walk func(parent *parse.Node, ns []*parse.Node) error
	walk = func(parent *parse.Node, ns []*parse.Node) error {
		for _, n := range ns {
			l.parents[n] = parent
			id := anchors.ID(t.AnchorSection(), n.Path)
			switch {
			case n.Kind == parse.Heading:
				l.headings[id], l.headingOf[n] = n, id
				l.headOrder = append(l.headOrder, id)
			case n.Kind.Anchor():
				op, err := anchors.Operative(n)
				if err != nil {
					return err
				}
				l.nodes[id], l.ids[n], l.operative[id] = n, id, op
				l.order = append(l.order, id)
			}
			if err := walk(n, n.Children); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(nil, t.Children)
}

// Node is the anchor id of an inventoried section or its comments, nil if
// none.
func (l *Layout) Node(id string) *parse.Node { return l.nodes[id] }

// Operative is every operative anchor of the inventoried sections and their
// comments, in document order.
func (l *Layout) Operative() []string {
	var out []string
	for _, id := range l.order {
		if l.operative[id] {
			out = append(out, id)
		}
	}
	return out
}

// Unit resolves id: a regulation anchor with its subtree, a comment with
// its sub-items, or a paragraph's ID and "-interp", every comment on it.
// It is no unit when it names no anchor or no paragraph with a comment
// heading, when it isn't of an inventoried section, when an anchor above
// its root is operative (an operative node is never split from its
// children), or when it holds no anchor (a heading with no comment).
func (l *Layout) Unit(id string) (Unit, error) {
	if !slices.ContainsFunc(l.sections, func(s string) bool { return strings.HasPrefix(id, s+"-") }) {
		if _, err := l.ix.Resolve(id); err == nil {
			return Unit{}, fmt.Errorf("%q is not of an inventoried section", id)
		}
		return Unit{}, fmt.Errorf("%q names no anchor", id)
	}
	if para, ok := strings.CutSuffix(id, interpSuffix); ok {
		h := l.headings[para]
		if h == nil {
			return Unit{}, fmt.Errorf("%q names no paragraph with comments", id)
		}
		u := Unit{ID: id, Comment: true, Paragraph: para}
		for _, c := range h.Children {
			u.Content = append(u.Content, l.subtree(c)...)
		}
		if len(u.Content) == 0 {
			return Unit{}, fmt.Errorf("%q holds no anchor: no comment is on its paragraph", id)
		}
		return u, nil
	}
	n := l.nodes[id]
	if n == nil {
		return Unit{}, fmt.Errorf("%q names no anchor", id)
	}
	for p := l.parents[n]; p != nil; p = l.parents[p] {
		if pid, ok := l.ids[p]; ok && l.operative[pid] {
			return Unit{}, fmt.Errorf("%q is under an operative anchor, %s, which is never split from its children", id, pid)
		}
	}
	u := Unit{ID: id, Content: l.subtree(n)}
	if h := l.heading(n); h != "" {
		u.Comment, u.Paragraph = true, h
	}
	return u, nil
}

// heading is, for a comment or sub-item, the ID of the paragraph its
// comment heading names; "" for a regulation anchor.
func (l *Layout) heading(n *parse.Node) string {
	for p := l.parents[n]; p != nil; p = l.parents[p] {
		if p.Kind == parse.Heading {
			return l.headingOf[p]
		}
	}
	return ""
}

// subtree is the anchors of n's subtree, n first, in document order.
func (l *Layout) subtree(n *parse.Node) []string {
	var out []string
	if id, ok := l.ids[n]; ok {
		out = append(out, id)
	}
	for _, c := range n.Children {
		out = append(out, l.subtree(c)...)
	}
	return out
}

// Ancestors is the anchors above u's root, top first: for a comment
// unit, those above the paragraph it interprets.
func (l *Layout) Ancestors(u Unit) []string {
	root := u.ID
	if u.Comment {
		root = u.Paragraph
	}
	var out []string
	for p := l.parents[l.nodes[root]]; p != nil; p = l.parents[p] {
		if id, ok := l.ids[p]; ok {
			out = append(out, id)
		}
	}
	slices.Reverse(out)
	return out
}

// CommentsOn is, for a regulation unit, every comment, with its
// sub-items, on a paragraph of its content, in the comments' document
// order (ADR 0023, decision 2); none for a comment unit.
func (l *Layout) CommentsOn(u Unit) []string {
	if u.Comment {
		return nil
	}
	var out []string
	for _, para := range l.headOrder {
		if slices.Contains(u.Content, para) {
			for _, c := range l.headings[para].Children {
				out = append(out, l.subtree(c)...)
			}
		}
	}
	return out
}

// Interpreted is, for a comment unit, the paragraph its comments
// interpret with its whole subtree (ADR 0023, decision 2); none for a
// regulation unit.
func (l *Layout) Interpreted(u Unit) []string {
	if !u.Comment {
		return nil
	}
	return l.subtree(l.nodes[u.Paragraph])
}

// Check holds es to units.yaml's invariants (ADR 0023, decision 1): an
// entry that isn't a unit (U01, at the entry); an operative anchor in no
// unit's content (U02) and any anchor in two (U03), at the anchor, in
// document order; an xrefs ID that names no anchor, or one in the unit's
// own content (U04, at the ID's place). nil when they hold.
func (l *Layout) Check(es []Entry) []Problem {
	var ps []Problem
	in := map[string]int{} // anchor → how many units hold it
	for i, e := range es {
		u, err := l.Unit(e.Unit)
		if err != nil {
			ps = append(ps, Problem{at(i, ""), "U01"})
		}
		for _, a := range u.Content {
			in[a]++
		}
		for j, x := range e.Xrefs {
			if _, err := l.ix.Resolve(x); err != nil || slices.Contains(u.Content, x) {
				ps = append(ps, Problem{at(i, "xrefs") + "[" + strconv.Itoa(j) + "]", "U04"})
			}
		}
	}
	for _, a := range l.order {
		switch {
		case in[a] == 0 && l.operative[a]:
			ps = append(ps, Problem{a, "U02"})
		case in[a] > 1:
			ps = append(ps, Problem{a, "U03"})
		}
	}
	slices.SortStableFunc(ps, func(a, b Problem) int { return order(a) - order(b) })
	return ps
}

// order puts problems at entries before problems at anchors, each kind as
// found.
func order(p Problem) int {
	if strings.HasPrefix(p.Field, "[") {
		return 0
	}
	return 1
}
