// A source whose form and Interprets don't go together (plan step 9, ADR
// 0017; the chief of staff's M2 ruling, as the F1 ruling refines it): no
// command can be handed one, since commands take sources by name from the
// table (TestTheCheckReadsOnlyWhatTheTableSays), so each case is tried on
// the function a command runs for one source. Each is refused, exit 1,
// with nothing written and no panic.
package ecfr

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// commentsWithNoTree is ParseAs's refusal of the comments form with no
// section's tree.
const commentsWithNoTree = "the comments form is read against a section's tree, and none was given"

// TestParseAndVerifyRefuseACommentsSectionWithNoInterprets: 1024.41's row
// in the comments form, with no Interprets (stored() then has none, since
// interpreted finds no section named ""), is refused by parseSource and by
// fetcher.verify: a conflict, exit 1, naming the raw file, with no file
// changed and no request made.
func TestParseAndVerifyRefuseACommentsSectionWithNoInterprets(t *testing.T) {
	s := section("1024.41", meta.RoleInventoried, l0.FormComments, "")
	if st := s.stored(); st.Interprets != nil || st.Form != l0.FormComments {
		t.Fatalf("stored() = %+v; want the comments form and no Interprets", st)
	}
	for _, run := range []struct {
		name string
		call func(root string, c *Client) error
	}{
		{"parseSource", func(root string, _ *Client) error { _, err := parseSource(root, s); return err }},
		{"fetcher.verify", func(root string, c *Client) error {
			f := fetcher{root: root, client: c, now: func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) }}
			_, err := f.verify(context.Background(), s)
			return err
		}},
	} {
		fake, c := verifyFake(t)
		root := corpusRoot(t)
		stored41(t, root, &meta.NullDate{Date: "2026-11-20", Valid: true})
		before := tree(t, root)
		err := run.call(root, c)
		var conflict *l0.Conflict
		if !errors.As(err, &conflict) || !strings.Contains(err.Error(), rawPath("1024.41")+": ") || !strings.Contains(err.Error(), commentsWithNoTree) {
			t.Errorf("%s = %v (exit %d); want a conflict naming %s and %q", run.name, err, exitCode(err), rawPath("1024.41"), commentsWithNoTree)
		}
		if !equalTrees(before, tree(t, root)) {
			t.Errorf("%s: files changed", run.name)
		}
		if len(fake.requests()) != 0 {
			t.Errorf("%s: asked %d requests, want none", run.name, len(fake.requests()))
		}
	}
}

// TestAFreshCopyBuiltInAnInconsistentFormIsAFinding: freshVersion and
// latestSlice rebuild eCFR's fresh XML as the stored version was read
// (Derived.As). Handed one in the comments form with no section's tree,
// which no command can hand them (storedVersion and CheckStored build with
// the same As first, and refuse it), freshVersion returns a *Finding (exit
// 1) and latestSlice reports the slice changed (a finding, exit 1), each
// saying the fresh XML doesn't build, with no panic.
func TestAFreshCopyBuiltInAnInconsistentFormIsAFinding(t *testing.T) {
	inconsistent := &anchors.Derived{As: parse.As{Form: parse.Comments}}

	_, c := verifyFake(t)
	f := fetcher{root: corpusRoot(t), client: c, now: time.Now}
	s, _ := sourceNamed("1024.41")
	m, err := meta.Parse(repoFile(t, metaPath("1024.41")))
	if err != nil {
		t.Fatal(err)
	}
	d41, err := anchors.Build(repoFile(t, rawPath("1024.41")))
	if err != nil {
		t.Fatal(err)
	}
	sd := &anchors.Derived{Tree: d41.Tree, As: inconsistent.As}
	err = f.freshVersion(context.Background(), s, &m, sd, func(string, ...any) {})
	var finding *Finding
	if !errors.As(err, &finding) || exitCode(err) != 1 || !strings.Contains(err.Error(), "doesn't build as regcorpus parse builds the stored version") || !strings.Contains(err.Error(), commentsWithNoTree) {
		t.Errorf("freshVersion = %v (exit %d); want a finding that the fresh XML doesn't build, %q", err, exitCode(err), commentsWithNoTree)
	}

	_, c = suppFake(t)
	f = fetcher{root: corpusRoot(t), client: c, now: time.Now}
	supp, _ := sourceNamed("supplement-i/41")
	ms, err := meta.Parse(repoFile(t, metaPath("supplement-i/41")))
	if err != nil {
		t.Fatal(err)
	}
	line, changed, err := f.latestSlice(context.Background(), supp, "2025-07-15", inconsistent, &ms)
	if err != nil || !changed || !strings.Contains(line, "don't build as regcorpus parse builds the stored version") || !strings.Contains(line, commentsWithNoTree) {
		t.Errorf("latestSlice = %q, changed %v, %v; want it changed: the comments don't build, %q", line, changed, err, commentsWithNoTree)
	}
}
