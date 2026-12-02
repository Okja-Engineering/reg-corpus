// The form a stored source is read in (plan step 9, ADR 0017): the source
// table's l0.Form, mapped to parse's, says how its raw XML is read; an
// unknown form, and a form and an Interprets that don't go together, are
// refused, as a conflict naming the raw file, with nothing written (the
// chief of staff's M2 ruling).
package anchors_test

import (
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// storedWith41 is stored, for the source at dir, in a root that also holds
// 1024.41's committed raw XML, meta.yaml and derived files, so a slice's
// check of the section it interprets passes.
func storedWith41(t *testing.T, dir, raw string) (root string, metaYAML []byte) {
	t.Helper()
	root, metaYAML = stored(t, dir, raw)
	for _, f := range []string{raw41, meta41, tree41, text41} {
		put(t, root, f, readRepo(t, f))
	}
	return root, metaYAML
}

// TestEachFormIsReadAsItsName: each l0.Form is read as the parse.Form of
// the same name. Write derives each source in its form, and CheckStored's
// Derived.As is that form, with a section's tree only for the comments.
func TestEachFormIsReadAsItsName(t *testing.T) {
	for _, tc := range []struct {
		src      l0.Source
		dir, raw string
		want     parse.Form
	}{
		{src41, dir41, raw41, parse.Labeled},
		{src31, dir31, raw31, parse.Definitions},
		{srcSupp, dirSupp, rawSupp, parse.Comments},
	} {
		t.Run(tc.src.Name, func(t *testing.T) {
			root, _ := storedWith41(t, tc.dir, tc.raw)
			if _, err := anchors.Write(root, tc.src); err != nil {
				t.Fatal(err)
			}
			d, _, err := anchors.CheckStored(root, tc.src, "a test reads only what it derives again")
			if err != nil {
				t.Fatal(err)
			}
			if d.As.Form != tc.want || (d.As.On != nil) != (tc.want == parse.Comments) {
				t.Errorf("%s (l0 form %d) is read as %+v, want the %s form", tc.src.Name, tc.src.Form, d.As, tc.want)
			}
		})
	}
}

// TestAnInconsistentSourceIsRefused: a source whose form is unknown, or
// whose form and Interprets don't go together, is refused by Write and by
// CheckStored, each a conflict naming the raw file, with nothing written
// and no panic: an unknown form by derive (parseForm), the others by
// ParseAs. Only a source built by hand can be one; the source table's
// identity test (internal/ecfr) shows the table's are not.
func TestAnInconsistentSourceIsRefused(t *testing.T) {
	labeledSlice := srcSupp
	labeledSlice.Form = l0.FormLabeled
	commentsSection := src41
	commentsSection.Form = l0.FormComments
	unknown := src41
	unknown.Form = l0.Form(3)
	for _, tc := range []struct {
		name     string
		src      l0.Source
		dir, raw string
		want     string
	}{
		{"a labeled source with an Interprets", labeledSlice, dirSupp, rawSupp, "only the comments form is read against a section's tree, and the labeled form was given one"},
		{"a comments source with no Interprets", commentsSection, dir41, raw41, "the comments form is read against a section's tree, and none was given"},
		{"an unknown form", unknown, dir41, raw41, "unknown form 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, call := range []struct {
				name string
				run  func(root string) error
			}{
				{"Write", func(root string) error { _, err := anchors.Write(root, tc.src); return err }},
				{"CheckStored", func(root string) error {
					d, _, err := anchors.CheckStored(root, tc.src, "a test reads only what it derives again")
					if d != nil {
						t.Errorf("CheckStored vouched for it")
					}
					return err
				}},
			} {
				root, before := stored(t, tc.dir, tc.raw)
				if tc.dir == dirSupp {
					root, before = storedWith41(t, tc.dir, tc.raw)
				}
				err := call.run(root)
				if !isConflict(err) || !strings.Contains(err.Error(), tc.raw+": ") || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("%s = %v; want a conflict naming %s and %q", call.name, err, tc.raw, tc.want)
				}
				unchanged(t, root, tc.dir, before)
			}
		})
	}
}
