//go:build unix

// A write that fails part-way (ADR 0013, §2's contract), forced with the
// file size limit on every unix, Linux CI included: Go ignores SIGXFSZ, so a
// write past RLIMIT_FSIZE returns EFBIG (internal/fsizetest).
package l0

import (
	"errors"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/fsizetest"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// updateOutcome is what Update returned in the child.
type updateOutcome struct {
	Wrote    Wrote
	Err      string
	Conflict bool
}

// TestUpdateReportsWhatItWroteWhenAWriteFails: with the file size limit
// between tree.json's size and text.md's, Update replaces tree.json, then
// fails writing text.md: tree.json is reported written, meta.yaml is not
// written, the error is not a *Conflict (which says nothing was written)
// and names text.md; a re-run, without the limit, writes the rest. The
// stored verified_on is a date, which the new sha256_text sets to null
// (ADR 0015): Wrote says so only once meta.yaml is written, by the re-run.
func TestUpdateReportsWhatItWroteWhenAWriteFails(t *testing.T) {
	const sum = "1111111111111111111111111111111111111111111111111111111111111111"
	text := strings.Repeat("X", 200)
	run := func(root string) any {
		_, w, err := Update(root, testSrc, derivedSum("T", text, sum))
		var c *Conflict
		o := updateOutcome{Wrote: w, Conflict: errors.As(err, &c)}
		if err != nil {
			o.Err = err.Error()
		}
		return o
	}
	root, _ := storedSource(t) // the child's own is never used
	setVerified(t, root, &meta.NullDate{Date: "2025-01-04", Valid: true}, "")
	before := snapshot(t, root)
	var o updateOutcome
	if !fsizetest.Run(t, root, 64, run, &o) {
		return
	}
	if o.Err == "" || o.Conflict || o.Wrote != (Wrote{Tree: true}) || !strings.Contains(o.Err, testSrc.TextPath()) {
		t.Errorf("%+v; want tree.json written, then an error naming %s that is not a conflict", o, testSrc.TextPath())
	}
	if got := changes(before, snapshot(t, root)); len(got) != 1 || got[0] != testSrc.TreePath() {
		t.Errorf("changed %q; want only tree.json", got)
	}
	if _, w, err := Update(root, testSrc, derivedSum("T", text, sum)); err != nil || w != (Wrote{Text: true, Meta: true, Nulled: NewText}) {
		t.Errorf("re-run: %+v, %v; want text.md and meta.yaml written, verified_on set to null for the new sha256_text", w, err)
	}
}

// TestUpdateReportsNoRuleWhenMetaYAMLsWriteFails: the stored verified_on is
// a date with no verified_sha256_text, which the writer's rule sets to null
// (ADR 0018), and set changes nothing else, so meta.yaml is the only file to
// write. With the file size limit below its size, that write fails: the
// error names meta.yaml and is not a *Conflict, nothing changes, and Wrote
// says nothing, not even what the rule would have changed, since it is said
// only once meta.yaml is written. A re-run, without the limit, writes it and
// says so.
func TestUpdateReportsNoRuleWhenMetaYAMLsWriteFails(t *testing.T) {
	keep := func(*meta.Meta, []byte, State) (*Derived, error) { return nil, nil }
	run := func(root string) any {
		_, w, err := Update(root, testSrc, keep)
		var c *Conflict
		o := updateOutcome{Wrote: w, Conflict: errors.As(err, &c)}
		if err != nil {
			o.Err = err.Error()
		}
		return o
	}
	root, _ := storedSource(t) // the child's own is never used
	setVerified(t, root, &meta.NullDate{Date: "2025-01-04", Valid: true}, "")
	before := snapshot(t, root)
	var o updateOutcome
	if !fsizetest.Run(t, root, 64, run, &o) {
		return
	}
	if o.Err == "" || o.Conflict || o.Wrote != (Wrote{}) || !strings.Contains(o.Err, testSrc.MetaPath()) {
		t.Errorf("%+v; want an error naming %s that is not a conflict, nothing written", o, testSrc.MetaPath())
	}
	if got := changes(before, snapshot(t, root)); len(got) > 0 {
		t.Errorf("changed %q", got)
	}
	if _, w, err := Update(root, testSrc, keep); err != nil || w != (Wrote{Meta: true, Nulled: Unbound}) {
		t.Errorf("re-run: %+v, %v; want meta.yaml written, verified_on set to null as a date not bound to sha256_text", w, err)
	}
}
