package lookup

import (
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// Operative is every operative anchor (spec "Definitions"; anchors.Operative)
// of the section named name, a source's Name in c.Sources, e.g. "1024.41",
// then of the source holding Supplement I's comments on it, if the table
// has one: each tree's anchors in document order, a node that is no anchor
// (a comment heading) skipped. Each is what Anchor resolves for its ID,
// comments line included (plan step 10, ADR 0019; design §2.1): the eval's
// seed draw and fixture lint read it, and inventory --init (plan step 14)
// will.
//
// It reads through the loader Anchor reads through (load), so every
// stored-file fault Anchor refuses it refuses too, with Anchor's error: in
// order, c.Root is the corpus root (ErrNotRoot); name is a section of the
// table (ErrNoSource; the slice of Supplement I is reached only through
// its section); the section is inventoried, not cite-only (ErrCiteOnly),
// before its files are read; the section's stored files pass
// anchors.CheckStored, then its comments source's pass
// anchors.CheckStoredOn against that check; last, as Anchor does for a
// paragraph with comments, the section's verified_on, then its comments
// source's, each bound to its sha256_text (bound; ADR 0018). Any refusal
// returns no
// anchors. An anchor whose own text the operative test can't read (an
// error from anchors.Operative) is an error too, which a derived tree
// never holds.
func (c Corpus) Operative(name string) ([]Anchor, error) {
	if err := l0.CorpusRoot(c.Root, c.Dir, "regcorpus"); err != nil {
		return nil, err
	}
	s, err := c.section(name)
	if err != nil {
		return nil, err
	}
	if s.Stored.Role == meta.RoleCiteOnly {
		return nil, missf(ErrCiteOnly, "%s is cite-only: records may cite it, but none of its anchors is inventoried, so none is listed as operative (spec \"Cite-only source\")", name)
	}
	sec, err := c.load(s, nil)
	if err != nil {
		return nil, err
	}
	var com *loaded
	if s.Comments != nil {
		if com, err = c.load(*s.Comments, sec); err != nil {
			return nil, err
		}
	}
	if err := bound(sec, com); err != nil {
		return nil, err
	}
	out, err := sec.operative(com)
	if err != nil || com == nil {
		return out, err
	}
	more, err := com.operative(nil)
	if err != nil {
		return nil, err
	}
	return append(out, more...), nil
}

// operative is l's operative anchors in document order, each with the IDs
// of the comments on it when comments, l's comments source, is given.
func (l *loaded) operative(comments *loaded) ([]Anchor, error) {
	var out []Anchor
	for _, n := range anchors.NewDocument(l.d.Tree).Nodes() {
		if !n.Kind.Anchor() {
			continue
		}
		ok, err := anchors.Operative(n)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, l.anchor(n, comments))
		}
	}
	return out, nil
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
