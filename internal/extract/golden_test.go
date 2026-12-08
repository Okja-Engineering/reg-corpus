// The golden records (ADR 0023, decision 6; design 5, 13.1 #7): the
// committed stages/02-extract/golden/ passes Goldens' checks (each parses,
// is manual, at fetched, named for its ID, and passes C6's staged content
// rules on the committed L0) and together holds the six shapes R2a names,
// shapes only, never content. The person commits the six files; until
// then TestGoldens skips. TestStagedAnchorRules holds the committed
// staging/ to the anchor-rule rule (H3): until its turn in verify, a staged
// anchor rule's applies_to names only golden records.
package extract_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/extract"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// The six shapes of R2a's golden records.
const (
	shapeContents   = "a notice with contents"
	shapeEarliestOf = "an earliest_of deadline"
	shapeByCond     = "a by_condition deadline"
	shapeFloor      = "a floor"
	shapeRelease    = "a prohibition with release_conditions"
	shapeAnchorRule = "an anchor rule with effect"
)

var allShapes = []string{shapeContents, shapeEarliestOf, shapeByCond, shapeFloor, shapeRelease, shapeAnchorRule}

// shapes is the shapes rs hold, in allShapes' order.
func shapes(rs []*registry.Record) []string {
	has := map[string]bool{}
	floor := func(t registry.Term) bool { return t.Bound == registry.BoundFloor }
	for _, r := range rs {
		switch b := r.Body.(type) {
		case *registry.AnchorRule:
			has[shapeAnchorRule] = has[shapeAnchorRule] || b.Effect != nil
		case *registry.Obligation:
			has[shapeContents] = has[shapeContents] || len(b.Contents) > 0
			has[shapeRelease] = has[shapeRelease] || b.Modality == registry.ModalityProhibition && len(b.ReleaseConditions) > 0
			switch d := b.Deadline.(type) {
			case *registry.Term:
				has[shapeFloor] = has[shapeFloor] || floor(*d)
			case *registry.Compound:
				has[shapeEarliestOf] = has[shapeEarliestOf] || d.Combine == registry.CombineEarliestOf
				has[shapeByCond] = has[shapeByCond] || d.Combine == registry.CombineByCondition
				for _, p := range d.Parts {
					has[shapeFloor] = has[shapeFloor] || floor(p.Term)
				}
			}
		}
	}
	var out []string
	for _, s := range allShapes {
		if has[s] {
			out = append(out, s)
		}
	}
	return out
}

// noGolden reports whether ents, golden/'s entries, hold no golden yet:
// none but .gitkeep. Any other entry, however named, is Goldens' to judge.
func noGolden(ents []os.DirEntry) bool {
	return !slices.ContainsFunc(ents, func(e os.DirEntry) bool { return e.Name() != ".gitkeep" })
}

func TestGoldens(t *testing.T) {
	ents, err := os.ReadDir(filepath.Join(repo, "stages", "02-extract", "golden"))
	if err != nil {
		t.Fatal(err)
	}
	if noGolden(ents) {
		t.Skip("stages/02-extract/golden/ holds no record yet: the person writes and commits the six (stage 02)")
	}
	gs, err := extract.Goldens(ecfr.Corpus, repo)
	if err != nil {
		t.Fatal(err)
	}
	var rs []*registry.Record
	for _, g := range gs {
		rs = append(rs, g.Record)
	}
	if got := shapes(rs); !slices.Equal(got, allShapes) {
		t.Errorf("the goldens hold %q; R2a's six are %q", got, allShapes)
	}
}

// TestGoldensFixture runs Goldens and shapes on the fixture goldens.
func TestGoldensFixture(t *testing.T) {
	gs, err := extract.Goldens(ecfr.Corpus, fixture(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	var rs []*registry.Record
	for _, g := range gs {
		names = append(names, g.Name)
		rs = append(rs, g.Record)
	}
	if want := []string{goldenB3 + ".yaml", goldenD + ".yaml"}; !slices.Equal(names, want) {
		t.Errorf("goldens %q, want %q", names, want)
	}
	if got, want := shapes(rs), []string{shapeContents, shapeAnchorRule}; !slices.Equal(got, want) {
		t.Errorf("shapes %q, want %q", got, want)
	}
	// A golden is held to C6's content rules only, never its staged
	// copy's state: a verify.log line naming it (G16, C6 registry-state)
	// refuses no golden.
	logged := fixture(t, map[string]string{"registry/verify.log": goldenD + ", 1, , tester, 2026-11-21, proposal_review\n"})
	if _, err := extract.Goldens(ecfr.Corpus, logged); err != nil {
		t.Errorf("a golden a verify.log line names: %v", err)
	}
}

// TestGoldensSkip: TestGoldens skips only while golden/ holds no entry
// but .gitkeep; a misnamed file is a golden it then refuses.
func TestGoldensSkip(t *testing.T) {
	for _, tc := range []struct {
		names []string
		skip  bool
	}{
		{nil, true}, {[]string{".gitkeep"}, true},
		{[]string{".gitkeep", "RX-41-D-51.yml"}, false}, {[]string{"notes.txt"}, false}, {[]string{"RX-41-D-51.yaml"}, false},
	} {
		dir := t.TempDir()
		for _, n := range tc.names {
			write(t, dir, map[string]string{n: "x\n"})
		}
		ents, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := noGolden(ents); got != tc.skip {
			t.Errorf("%q: skip %v, want %v", tc.names, got, tc.skip)
		}
	}
}

// staleAnchorRules is, for each staged anchor rule of root whose
// applies_to names an ID no golden has, "staging/<file>: applies_to[i]".
func staleAnchorRules(t *testing.T, root string) []string {
	t.Helper()
	golden := map[registry.ID]bool{}
	gents, err := os.ReadDir(filepath.Join(root, "stages", "02-extract", "golden"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range gents {
		if id, ok := registry.RecordFileID(e.Name()); ok {
			golden[id] = true
		}
	}
	sents, err := os.ReadDir(filepath.Join(root, "staging"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range sents {
		if _, ok := registry.RecordFileID(e.Name()); !ok {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, "staging", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		r, err := registry.ParseRecord(b)
		if err != nil {
			continue // C6 schema's, under check --staging
		}
		if ar, ok := r.Body.(*registry.AnchorRule); ok {
			for i, id := range ar.AppliesTo {
				if !golden[id] {
					out = append(out, "staging/"+e.Name()+": applies_to["+strconv.Itoa(i)+"]")
				}
			}
		}
	}
	return out
}

func TestStagedAnchorRules(t *testing.T) {
	if got := staleAnchorRules(t, repo); got != nil {
		t.Errorf("a staged anchor rule names a record that isn't a golden before its turn in verify (stage 02): %q", got)
	}
	rule := strings.Replace(goldens[goldenB3+".yaml"], "id: RX-41-B3-01", "id: RX-41-B3-02", 1)
	rule = strings.Replace(rule, "applies_to: [RX-41-D-01]", "applies_to: [RX-41-D-01, RX-41-G-01]", 1)
	root := fixture(t, map[string]string{"staging/RX-41-B3-02.yaml": rule})
	if got, want := staleAnchorRules(t, root), []string{"staging/RX-41-B3-02.yaml: applies_to[1]"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}
