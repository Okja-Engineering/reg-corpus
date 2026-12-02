package lookup

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

// Source is one L0 source as a lookup reads it, from the source table
// (internal/ecfr, sources.go), which passes it in: its name, how it is
// stored, the plan step that builds its anchors, if they aren't built, and
// the source of the Supplement I comments on it, if the corpus keeps any.
type Source struct {
	Name    string    // a section's, e.g. "1024.41", whose anchor IDs start with anchors.ID(Name, nil), "1024-41"; or, as a section's Comments, "supplement-i/41"
	Stored  l0.Source // how internal/l0 and internal/anchors read and check it: its directory, and what its meta.yaml and raw XML must say it is
	Pending string    // the plan step that builds its anchors (the table's Goldens), "" once they are built
	// Comments is the source holding Supplement I's comments on its
	// paragraphs (supplement-i/41 for 1024.41; plan step 8, ADR 0016), nil
	// when the slice the corpus keeps has none on it, so an "interp"
	// segment under it is no anchor. Its anchor IDs are under this
	// source's section: 1024-41-b-2-i-interp-1.
	Comments *Source
}

// Corpus is the L0 a lookup reads: the corpus root, the slash path from it
// that every source is under (without which the root is not the corpus
// root), and the source table's sections, each slice of Supplement I as its
// section's Comments.
type Corpus struct {
	Root    string
	Dir     string // e.g. sources/ecfr/title-12
	Sources []Source
}

// Anchor is one resolved anchor: what `regcorpus text` prints. Every value
// is what regcorpus parse derives from the stored raw XML, which the stored
// files are, byte for byte (Corpus.Anchor).
type Anchor struct {
	ID       string   // the anchor ID asked for, e.g. 1024-41-b-2-i-B
	Text     string   // its own text, verbatim, as tree.json holds it
	SHA256   string   // its own text's sha256, as tree.json holds it
	Children []string // its children's anchor IDs, in document order
	// Comments is, for a paragraph of a section whose comments the corpus
	// keeps and are built (Source.Comments set and not pending; today
	// 1024.41), the IDs of the official comments on it, in document order,
	// empty when none (the owner's F14 call; plan step 8, ADR 0016). It is
	// nil for a comment, which has none, and for a paragraph of a section
	// with no Comments, or pending ones, so "none" is never said where the
	// corpus keeps no comments (PR #13's round 1, §6).
	Comments []string
	MetaPath string    // its source's meta.yaml, by slash path from the corpus root
	Meta     meta.Meta // that meta.yaml
}

// The errors a lookup can't resolve an anchor ID with, by kind (errors.Is),
// each meaning the same to every caller: the root isn't the corpus root
// (ErrNotRoot, l0.ErrNotRoot); the ID names no source in the table
// (ErrNoSource); its anchor is one a later plan step builds (ErrNotBuilt);
// it names a source but no anchor, in that source or, for a comment's ID,
// in its Comments (ErrNoAnchor). Each error that
// wraps one says which ID, or which root. A stored file that refuses is an
// *l0.Conflict, and a file that can't be read an error as is.
var (
	ErrNotRoot  = l0.ErrNotRoot
	ErrNoSource = errors.New("lookup: an anchor ID that names no source")
	ErrNotBuilt = errors.New("lookup: an anchor a later plan step builds")
	ErrNoAnchor = errors.New("lookup: no such anchor")
)

// miss is an error of one of the kinds above, with its own message.
type miss struct {
	kind error
	msg  string
}

func (m *miss) Error() string { return m.msg }
func (m *miss) Unwrap() error { return m.kind }

func missf(kind error, format string, a ...any) error {
	return &miss{kind, fmt.Sprintf(format, a...)}
}

// Anchor resolves id, an anchor ID matched exactly and case-sensitively
// (the owner's F3 call), to the own text regcorpus parse derives for that
// label path from its source's stored raw XML, byte for byte, with the
// meta.yaml that describes it (the chief of staff's round-1 ruling, §1).
// The source of an ID with an "interp" segment, a Supplement I comment's,
// is the Comments of the section the ID names; any other ID's is that
// section. It reads the meta.yaml, raw XML, tree.json and text.md of each
// source it checks, under c.Root, offline; nothing under registry/ or
// staging/. For a comment those are its source and the section that source
// interprets; for a paragraph, its section and, where that has Comments
// that aren't pending, them too: 1024.41 and supplement-i/41 for either,
// today.
//
// In order, the first that fails returns:
//   - c.Root is the corpus root (l0.CorpusRoot; ErrNotRoot, or a
//     *l0.Conflict for a symlink or a file on the way).
//   - By id and the source table alone: the section ID of a source in
//     c.Sources (anchors.ID of its name and no path, 1024-41) is id, or
//     starts it and a "-", else ErrNoSource; id is not that section ID,
//     which is no anchor (ErrNoAnchor). Then, for an ID with an "interp"
//     segment, the section has Comments, else ErrNoAnchor, and their
//     anchors are built (Comments.Pending, else ErrNotBuilt), whatever the
//     section's Pending; for any other ID, the section's anchors are built
//     (Pending, else ErrNotBuilt).
//   - The stored files of id's source, through anchors.CheckStored, the one
//     check of a stored source, which regcorpus parse (its derivation),
//     fetch --verify and, on a slice of Supplement I, fetch --latest make
//     too (round 2 of PR #11, §2), each refusal a *l0.Conflict: meta.yaml
//     names the source (cfr, tier, role, source, official, as the table
//     does), and raw/ holds exactly the raw file it describes, with
//     sha256_raw's bytes (l0.Read, l0.State.Stored); no overrides.yaml; for
//     a comments source, the section it interprets passes this check too,
//     and its raw XML builds against that section; the raw XML builds
//     (anchors.BuildAs, as regcorpus parse builds it), in the source's form
//     (Stored.Form) and as the source's kind alone; it is the source's
//     section, the root's N (Stored.Section), and interprets what the
//     source does (Stored.Interprets); its citation
//     note cites each of version_fr_citations (as meta set checks one); and
//     tree.json, text.md and meta.yaml's sha256_text are what it builds
//     (anchors.Derived.Stale). It takes no lock: it writes nothing,
//     and every writer replaces a whole file by rename. meta.yaml's other
//     fields (version_effective_date, retrieved_at, ecfr_up_to_date_as_of,
//     verified_on) are printed as stored: nothing stored checks them, and
//     only fetch --verify vouches for verified_on.
//   - id is the anchor ID (anchors.ID) of a node in that tree that is an
//     anchor (not a comment heading or 1024.31's introductory paragraph),
//     else ErrNoAnchor.
//   - For an ID with no "interp" segment, where the section has Comments
//     that aren't pending: their stored files, checked as above against the
//     check of the section just made (anchors.CheckStoredOn). So a
//     paragraph the section holds fails when its comments source refuses,
//     and one it doesn't hold fails without reading that source.
func (c Corpus) Anchor(id string) (*Anchor, error) {
	if err := l0.CorpusRoot(c.Root, c.Dir, "regcorpus"); err != nil {
		return nil, err
	}
	s, err := c.source(id)
	if err != nil {
		return nil, err
	}
	comment := slices.Contains(strings.Split(id, "-"), parse.Interp)
	switch {
	case id == anchors.ID(s.Name, nil):
		return nil, missf(ErrNoAnchor, "no anchor %q in %s: a section's own ID is no anchor", id, s.Name)
	case comment && s.Comments == nil:
		return nil, missf(ErrNoAnchor, "no anchor %q in %s: Supplement I's comments the corpus keeps are on no paragraph of it", id, s.Name)
	case comment && s.Comments.Pending != "":
		return nil, missf(ErrNotBuilt, "%q is a comment anchor: Supplement I comment anchors are %s's", id, s.Comments.Pending)
	case !comment && s.Pending != "":
		return nil, missf(ErrNotBuilt, "%q: anchors for %s are %s's", id, s.Name, s.Pending)
	}
	from := s
	if comment {
		from = *s.Comments
	}
	d, m, err := anchors.CheckStored(c.Root, from.Stored, checkUse)
	if err != nil {
		return nil, err
	}
	n := find(d.Tree, id)
	if n == nil {
		return nil, missf(ErrNoAnchor, "no anchor %q in %s", id, from.Name)
	}
	a := &Anchor{ID: id, Text: n.Text, SHA256: n.SHA256, Children: []string{}, MetaPath: from.Stored.MetaPath(), Meta: *m}
	for _, ch := range n.Children {
		a.Children = append(a.Children, anchors.ID(d.Tree.AnchorSection(), ch.Path))
	}
	if !comment {
		if a.Comments, err = c.comments(s, id, d); err != nil {
			return nil, err
		}
	}
	return a, nil
}

// checkUse is what text does only with what it derives again, as a
// refusal of a stored file reads.
const checkUse = "regcorpus text prints only what it derives again"

// find is the anchor of t whose ID is id: any node but one that is no
// anchor (parse.Kind.Anchor: a comment heading, the owner's F5, or
// 1024.31's introductory paragraph, the owner's F3); nil if none.
func find(t *parse.Tree, id string) *parse.Node {
	for _, n := range anchors.NewDocument(t).Nodes() {
		if n.Kind.Anchor() && anchors.ID(t.AnchorSection(), n.Path) == id {
			return n
		}
	}
	return nil
}

// comments is the IDs of the official comments on the paragraph id of s,
// in document order (the owner's F14 call, "Add a comments: line"): the
// comments under the comment heading that names it, in s's Comments,
// checked as any source text prints from is, against on, s's check the
// call has just made (anchors.CheckStoredOn: s is checked once a call; PR
// #13's round 1, §9), so a paragraph prints nothing while they refuse.
// Empty, not nil, when no heading names the paragraph, or the one that
// does has no comments under it, as 8 of the 35 stored ones don't (those
// on (b)(2), (c), (c)(2), (c)(3), (c)(4), (h), (k)(1) and (k)(2)): text
// prints "comments: none", which says only that the stored slice has no
// comments on the paragraph itself.
// Sub-items are not listed: they are a comment's children. nil,
// and text prints no comments line, where none can be listed: s has no
// Comments, the corpus keeping none on its section, or they are a later
// plan step's (Pending) (PR #13's round 1, §6).
func (c Corpus) comments(s Source, id string, on *anchors.Derived) ([]string, error) {
	if s.Comments == nil || s.Comments.Pending != "" {
		return nil, nil
	}
	d, _, err := anchors.CheckStoredOn(c.Root, s.Comments.Stored, on, checkUse)
	if err != nil {
		return nil, err
	}
	out := []string{}
	t := d.Tree
	for _, h := range t.Children {
		if h.Kind != parse.Heading || anchors.ID(t.AnchorSection(), h.Path) != id {
			continue
		}
		for _, ch := range h.Children {
			out = append(out, anchors.ID(t.AnchorSection(), ch.Path))
		}
	}
	return out, nil
}

// source is the source id names: the one whose section ID is id, or
// starts it and a "-".
func (c Corpus) source(id string) (Source, error) {
	var ids []string
	for _, s := range c.Sources {
		p := anchors.ID(s.Name, nil)
		if id == p || strings.HasPrefix(id, p+"-") {
			return s, nil
		}
		ids = append(ids, p)
	}
	return Source{}, missf(ErrNoSource, "%q names no source: an anchor ID is its section's (%s) and a label path, e.g. 1024-41-b-2-i-B",
		id, strings.Join(ids, ", "))
}

// lines is a's plain output, one string per line, each ending in an LF:
// the anchor ID; its own text; an empty line; "sha256: " and its sha256;
// "children: " and its children's IDs, space-separated, or "none"; for a
// paragraph of a section whose comments the corpus keeps and are built
// (Comments not nil), "comments: " and the IDs of the comments on it, or "none";
// "meta.yaml: " and its source's meta.yaml path; then each line of
// that meta.yaml as meta.Marshal writes it, which is the stored file's
// bytes, since meta.Parse reads only what Marshal writes.
func (a *Anchor) lines() ([]string, error) {
	mb, err := meta.Marshal(a.Meta)
	if err != nil {
		return nil, err
	}
	ids := func(s []string) string {
		if len(s) == 0 {
			return "none"
		}
		return strings.Join(s, " ")
	}
	out := []string{a.ID + "\n", a.Text + "\n", "\n", "sha256: " + a.SHA256 + "\n", "children: " + ids(a.Children) + "\n"}
	if a.Comments != nil {
		out = append(out, "comments: "+ids(a.Comments)+"\n")
	}
	out = append(out, "meta.yaml: "+a.MetaPath+"\n")
	for l := range strings.Lines(string(mb)) {
		out = append(out, l)
	}
	return out, nil
}

// writeJSON writes a's --json output to w as one line (sink.JSON): a JSON
// object with the keys anchor, text, sha256, children (an array, empty for
// a leaf), for a paragraph of a section whose comments the corpus keeps and
// are built (Comments not nil) comments (an array, empty when none),
// meta_path and meta (meta.JSON), in that order. Through the sink the line
// is JSON that decodes to the stored text. An error rendering meta.yaml or
// encoding the object is returned, and nothing is written.
func (a *Anchor) writeJSON(w io.Writer) error {
	mj, err := meta.JSON(a.Meta)
	if err != nil {
		return err
	}
	// Absent, where a.Comments is nil: for a comment, and for a paragraph of
	// a section that has no Comments, or whose Comments are pending.
	var comments *[]string
	if a.Comments != nil {
		comments = &a.Comments
	}
	return sink.JSON(w, struct {
		Anchor   string          `json:"anchor"`
		Text     string          `json:"text"`
		SHA256   string          `json:"sha256"`
		Children []string        `json:"children"`
		Comments *[]string       `json:"comments,omitempty"`
		MetaPath string          `json:"meta_path"`
		Meta     json.RawMessage `json:"meta"`
	}{a.ID, a.Text, a.SHA256, a.Children, comments, a.MetaPath, mj})
}
