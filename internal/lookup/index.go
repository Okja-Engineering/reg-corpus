package lookup

import (
	"fmt"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// Index is the corpus loaded once (plan step 13; ADR 0021, decision 6): every
// source of the table checked as Anchor checks it, through the same loader
// (load, then bound), each refusal kept for its own source, so a refused
// comments slice doesn't hide its section's anchors, and every anchor of
// the sources that pass indexed by its ID. C6 reads the corpus through it:
// each cite resolved, each source's refusal reported once.
type Index struct {
	c       Corpus
	root    error // l0.CorpusRoot's refusal, of every source
	entries []*entry
}

// entry is one source of the index: a section of the table, or its
// comments, as its check left it.
type entry struct {
	s         Source
	l         *loaded // nil when its check refused
	err       error   // the refusal: the check's, bound's, else an anchor addLoaded can't judge
	doc       *anchors.Document
	byID      map[string]*parse.Node      // its anchors
	parents   map[*parse.Node]*parse.Node // each node's parent; nil for a top-level node
	leadIn    map[*parse.Node]bool        // its anchors that are conditional lead-ins
	operative []string                    // its operative anchors' IDs, in document order
}

// Refusal is one source the index's load refused: its name in the table,
// its directory by slash path from the corpus root, and the error Anchor
// gives for an anchor of it.
type Refusal struct {
	Source, Dir string
	Err         error
}

// Resolved is one anchor as the index resolves it: its node in its
// source's derived tree and that tree's document, the source's name, and
// the IDs of its ancestors in that tree that are conditional lead-ins
// (anchors.ConditionalLeadIn), nearest first.
type Resolved struct {
	ID      string
	Node    *parse.Node
	Doc     *anchors.Document
	Source  string
	LeadIns []string
}

// Index loads c: l0.CorpusRoot first, whose refusal is every source's;
// then each section of the table through load, and its comments, if it
// has any, against the section's check (anchors.CheckStoredOn) or, where
// the section refuses, on their own (anchors.CheckStored, which refuses
// them with the section, as Anchor does for a comment); then each that
// passes through bound. So each refusal is the error Anchor gives for an
// anchor of that source, and a source's anchors resolve whatever another
// source's check says.
func (c Corpus) Index() *Index {
	ix := &Index{c: c, root: l0.CorpusRoot(c.Root, c.Dir, "regcorpus")}
	for _, s := range c.Sources {
		sec := ix.add(s, nil)
		if s.Comments != nil {
			ix.add(*s.Comments, sec.l)
		}
	}
	return ix
}

// add loads s, a section or, with on, its comments against on (nil when
// the section refused), and indexes it.
func (ix *Index) add(s Source, on *loaded) *entry {
	if ix.root != nil {
		return ix.addLoaded(s, nil, ix.root)
	}
	l, err := ix.c.load(s, on)
	if err == nil {
		err = bound(l)
	}
	return ix.addLoaded(s, l, err)
}

// addLoaded indexes s as its load left it: refused with err, else l's
// tree: each anchor by ID, each node's parent, and, judged once here, which
// anchors are conditional lead-ins and which are operative. An anchor
// either predicate can't judge refuses the source with anchors's error, as
// a fault in a stored file does, so Resolve and Operative return only
// their own errors and the refusal is reported (Refused) like any other.
func (ix *Index) addLoaded(s Source, l *loaded, err error) *entry {
	e := &entry{s: s, l: l, err: err}
	ix.entries = append(ix.entries, e)
	if err != nil {
		return e
	}
	t := l.d.Tree
	e.doc = anchors.NewDocument(t)
	e.byID = map[string]*parse.Node{}
	e.parents = map[*parse.Node]*parse.Node{}
	e.leadIn = map[*parse.Node]bool{}
	var walk func(parent *parse.Node, ns []*parse.Node)
	walk = func(parent *parse.Node, ns []*parse.Node) {
		for _, n := range ns {
			e.parents[n] = parent
			if n.Kind.Anchor() {
				e.byID[anchors.ID(t.AnchorSection(), n.Path)] = n
			}
			walk(n, n.Children)
		}
	}
	walk(nil, t.Children)
	for _, n := range e.doc.Nodes() {
		if !n.Kind.Anchor() {
			continue
		}
		op, err := anchors.Operative(n)
		if err == nil {
			e.leadIn[n], err = anchors.ConditionalLeadIn(n)
		}
		if err != nil {
			e.err = err
			return e
		}
		if op {
			e.operative = append(e.operative, anchors.ID(t.AnchorSection(), n.Path))
		}
	}
	return e
}

// Refused is every source the index refused, in table order, each section
// before its comments.
func (ix *Index) Refused() []Refusal {
	var out []Refusal
	for _, e := range ix.entries {
		if e.err != nil {
			out = append(out, Refusal{e.s.Name, e.s.Stored.Dir, e.err})
		}
	}
	return out
}

// entryOf is the index's entry for s.
func (ix *Index) entryOf(s Source) *entry {
	for _, e := range ix.entries {
		if e.s.Name == s.Name {
			return e
		}
	}
	return nil
}

// refused is an error of kind ErrRefused for an anchor or a list of
// source s, wrapping its refusal.
func refused(s string, err error) error {
	return fmt.Errorf("%w: %s: %w", ErrRefused, s, err)
}

// Resolve resolves id as Anchor does, exactly and case-sensitively: an ID
// that names no source is ErrNoSource, a section's own ID, an ID its
// source's tree doesn't hold, and a comment's ID under a section with no
// comments ErrNoAnchor, each with Anchor's message; an anchor of a source
// the index refused is ErrRefused, wrapping that source's refusal. It
// returns no other error, so a caller that skips an anchor only on
// ErrRefused skips it only for a refusal Refused reports. A paragraph
// resolves whatever its section's comments' check says.
func (ix *Index) Resolve(id string) (Resolved, error) {
	if ix.root != nil {
		return Resolved{}, refused("every source", ix.root)
	}
	s, err := ix.c.source(id)
	if err != nil {
		return Resolved{}, err
	}
	comment := slices.Contains(strings.Split(id, "-"), parse.Interp)
	switch {
	case id == anchors.ID(s.Name, nil):
		return Resolved{}, missf(ErrNoAnchor, "no anchor %q in %s: a section's own ID is no anchor", id, s.Name)
	case comment && s.Comments == nil:
		return Resolved{}, missf(ErrNoAnchor, "no anchor %q in %s: Supplement I's comments the corpus keeps are on no paragraph of it", id, s.Name)
	}
	from := s
	if comment {
		from = *s.Comments
	}
	e := ix.entryOf(from)
	if e.err != nil {
		return Resolved{}, refused(from.Name, e.err)
	}
	n := e.byID[id]
	if n == nil {
		return Resolved{}, missf(ErrNoAnchor, "no anchor %q in %s", id, from.Name)
	}
	r := Resolved{ID: id, Node: n, Doc: e.doc, Source: from.Name}
	for p := e.parents[n]; p != nil; p = e.parents[p] {
		if e.leadIn[p] {
			r.LeadIns = append(r.LeadIns, anchors.ID(e.l.d.Tree.AnchorSection(), p.Path))
		}
	}
	return r, nil
}

// Operative is the IDs of every operative anchor (anchors.Operative) of the
// section named name, a source's Name in the table, e.g. "1024.41", then
// of its comments, if the table has any: each tree's anchors in document
// order, a node that is no anchor (a comment heading) skipped. A name not
// in the table is ErrNoSource (a slice of Supplement I is reached only
// through its section); a cite-only section ErrCiteOnly; a refusal of the
// section or its comments ErrRefused, and no anchors.
func (ix *Index) Operative(name string) ([]string, error) {
	if ix.root != nil {
		return nil, refused("every source", ix.root)
	}
	s, err := ix.c.section(name)
	if err != nil {
		return nil, err
	}
	if s.Stored.Role == meta.RoleCiteOnly {
		return nil, missf(ErrCiteOnly, "%s is cite-only: records may cite it, but none of its anchors is inventoried, so none is listed as operative (spec \"Cite-only source\")", name)
	}
	srcs := []Source{s}
	if s.Comments != nil {
		srcs = append(srcs, *s.Comments)
	}
	var out []string
	for _, src := range srcs {
		e := ix.entryOf(src)
		if e.err != nil {
			return nil, refused(src.Name, e.err)
		}
		out = append(out, e.operative...)
	}
	return out, nil
}

// Trees is the derived tree of the section named name, a source's Name in
// the table, and its comments' tree, nil when the table has none (plan
// step 16: the extraction units are subtrees of the two; ADR 0023). A
// name not in the table is ErrNoSource (a slice of Supplement I is
// reached only through its section); a refusal of the section or its
// comments ErrRefused, and no trees. The trees are copies, the caller's
// own: changing one changes nothing the index holds.
func (ix *Index) Trees(name string) (section, comments *parse.Tree, err error) {
	if ix.root != nil {
		return nil, nil, refused("every source", ix.root)
	}
	s, err := ix.c.section(name)
	if err != nil {
		return nil, nil, err
	}
	srcs := []Source{s}
	if s.Comments != nil {
		srcs = append(srcs, *s.Comments)
	}
	var trees []*parse.Tree
	for _, src := range srcs {
		e := ix.entryOf(src)
		if e.err != nil {
			return nil, nil, refused(src.Name, e.err)
		}
		trees = append(trees, cloneTree(e.l.d.Tree))
	}
	if len(trees) == 2 {
		comments = trees[1]
	}
	return trees[0], comments, nil
}

// cloneTree is a deep copy of t.
func cloneTree(t *parse.Tree) *parse.Tree {
	c := *t
	if t.Note != nil {
		note := *t.Note
		c.Note = &note
	}
	c.Children = cloneNodes(t.Children)
	return &c
}

func cloneNodes(ns []*parse.Node) []*parse.Node {
	if ns == nil {
		return nil
	}
	out := make([]*parse.Node, len(ns))
	for i, n := range ns {
		c := *n
		c.Path = slices.Clone(n.Path)
		c.Children = cloneNodes(n.Children)
		out[i] = &c
	}
	return out
}

// Inventoried is the names of the table's inventoried sections, in table
// order: sections, not slices (today 1024.41; supplement-i/41 has the role
// too, and its anchors are listed with its section's by Operative).
func (ix *Index) Inventoried() []string {
	var out []string
	for _, s := range ix.c.Sources {
		if s.Stored.Role == meta.RoleInventoried {
			out = append(out, s.Name)
		}
	}
	return out
}

// section is the source of c.Sources named name.
func (c Corpus) section(name string) (Source, error) {
	var names []string
	for _, s := range c.Sources {
		if s.Name == name {
			return s, nil
		}
		names = append(names, s.Name)
	}
	return Source{}, missf(ErrNoSource, "%q names no section of the source table (%s)", name, strings.Join(names, ", "))
}
