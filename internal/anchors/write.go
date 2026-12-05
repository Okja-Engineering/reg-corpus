package anchors

import (
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// Written says which of a source's files Write replaced (l0.Wrote), and
// the meta.yaml l0.Update returned (nil for an error before it starts
// writing): its sha256_text, verified_on and verified_sha256_text.
type Written struct {
	l0.Wrote
	MetaYAML []byte
}

// Stale names, by slash path, each of s's stored derived values under root
// that isn't d's, d being what BuildAs derived from s's stored raw XML: its
// tree.json and text.md as Read found them (st; l0.State.Stale: missing,
// or other bytes), then meta.yaml's sha256_text ("<meta.yaml>'s
// sha256_text", missing or another hash). None means the stored L0 is
// what regcorpus parse writes from that raw XML. It is the one comparison
// a reader of stored L0 makes before vouching for it, step 6 of Check
// (Check's doc names what makes it). What l0.State.Stale
// refuses (a symlink or a directory where a derived file goes, a
// *l0.Conflict) or can't read is its error.
func (d *Derived) Stale(root string, s l0.Source, st l0.State) ([]string, error) {
	stale, err := st.Stale(root, s, l0.Derived{Tree: d.TreeJSON, Text: d.TextMD})
	if err != nil {
		return nil, err
	}
	if st.Meta == nil || st.Meta.SHA256Text != d.SHA256Text {
		stale = append(stale, s.MetaPath()+"'s sha256_text")
	}
	return stale, nil
}

// Write derives s's files under root from its stored raw XML, offline,
// through l0.Update (ADRs 0010, 0013): under s's lock, after the
// stored-state check (l0's Stored), it derives the source from the raw XML
// that check has just read, as Check does, steps 2 to 5 (derive: no
// overrides.yaml, a build in s's form, a slice's against the section it
// interprets, checked too, s's section and what s interprets, the cited
// version_fr_citations), sets sha256_text, and hands Update tree.json's and
// text.md's bytes, which Update alone writes. Update keeps every other field
// of meta.yaml but verified_on and verified_sha256_text: it sets
// verified_on, if present, to null when sha256_text changes or it is a date
// not bound to sha256_text, and removes a verified_sha256_text beside a date
// it sets to null or beside no date (the owner's call Q5, 2026-11-28, on the
// chief of staff's round-2 ruling §1; ADR 0015; ADR 0018). A file that
// already holds what BuildAs makes is left as it is, so a second run changes
// nothing.
//
// Refused (an *l0.Conflict, with nothing written): what Update refuses
// (such as what Stored refuses, a name like meta.yaml, tree.json, text.md or
// overrides.yaml, or like a directory on the way, in another case, anything
// but a regular file where tree.json or text.md goes) and what derive
// refuses, its overrides and BuildAs refusals of s in parse's own words
// (parseEnding; round 3, §1), and those of the section a slice interprets
// in CheckStored's (checkEnding). An error while writing returns, in Written,
// the files replaced before it, and names the file it was writing; a re-run
// writes the rest.
func Write(root string, s l0.Source) (Written, error) {
	b, w, err := l0.Update(root, s, func(m *meta.Meta, raw []byte, st l0.State) (*l0.Derived, error) {
		d, err := derive(root, s, st, raw, parseEnding, nil)
		if err != nil {
			return nil, err
		}
		m.SHA256Text = d.SHA256Text
		return &l0.Derived{Tree: d.TreeJSON, Text: d.TextMD}, nil
	})
	return Written{Wrote: w, MetaYAML: b}, err
}
