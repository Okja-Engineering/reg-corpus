// Every anchor ID the corpus has passes ParseAnchorID (design 6 and section
// 8, test 8): it reads each committed tree.json directly, as JSON, and forms
// each anchor's ID as lookup does, so the syntax gate is wide enough for
// every ID anchors.ID makes. Acceptance only: what an ID names, case
// included, is C6's (decision 15; hunt M1).
package registry_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/parse"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func TestEveryCorpusAnchorIDParses(t *testing.T) {
	total := 0
	for _, src := range []string{"1024.41", "1024.30", "1024.31", "supplement-i/41"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "sources", "ecfr", "title-12", filepath.FromSlash(src), "tree.json"))
		if err != nil {
			t.Fatal(err)
		}
		var tr parse.Tree
		if err := json.Unmarshal(b, &tr); err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		n := 0
		for _, node := range anchors.NewDocument(&tr).Nodes() {
			if !node.Kind.Anchor() {
				continue
			}
			id := anchors.ID(tr.AnchorSection(), node.Path)
			if a, err := registry.ParseAnchorID(id); err != nil || string(a) != id {
				t.Errorf("%s: ParseAnchorID(%q) = %q, %v", src, id, a, err)
			}
			n++
		}
		if n == 0 {
			t.Errorf("%s: no anchors", src)
		}
		total += n
	}
	t.Logf("%d anchor IDs", total)
}

// fixtureAmount is an amount a test writes: amount: N in a YAML fixture or
// inline document, Amount: N in a Go-built record, or a shape's term(N, ...).
var fixtureAmount = regexp.MustCompile(`(?:[Aa]mount: |term\()([0-9]+)\b`)

// TestFixtureAmountsAreNoDayCountOfTheRule: no amount a fixture writes is a
// day count the stored rule text states, so no fixture pairs a real
// deadline with a label (B6; AGENTS.md: no interpretations; round 2, item
// 13). It reads every amount in testdata/ and this package's tests, and
// every day count ("30 days", "30-day", "37 or fewer days") in each source's
// text.md.
func TestFixtureAmountsAreNoDayCountOfTheRule(t *testing.T) {
	amounts := map[string][]string{}
	var files []string
	for _, glob := range []string{"testdata/*/*.yaml", "*_test.go"} {
		m, err := filepath.Glob(glob)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range fixtureAmount.FindAllStringSubmatch(string(b), -1) {
			amounts[m[1]] = append(amounts[m[1]], f)
		}
	}
	if len(amounts) < 5 {
		t.Fatalf("found only the amounts %v", slices.Collect(maps.Keys(amounts)))
	}
	dayCount := regexp.MustCompile(`(?i)\b([0-9]+)(?:-day|(?:\s+[a-z]+){0,2}\s+days?)\b`)
	counts := 0
	for _, src := range []string{"1024.41", "1024.30", "1024.31", "supplement-i/41"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "sources", "ecfr", "title-12", filepath.FromSlash(src), "text.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range dayCount.FindAllStringSubmatch(string(b), -1) {
			counts++
			if fs, ok := amounts[m[1]]; ok {
				t.Errorf("%s states %q, and %v write amount %s", src, m[0], slices.Compact(fs), m[1])
			}
		}
	}
	if counts == 0 {
		t.Fatal("the rule text states no day count")
	}
}
