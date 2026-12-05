// Every anchor ID the corpus has passes ParseAnchorID (design 6 and section
// 8, test 8): it reads each committed tree.json directly, as JSON, and forms
// each anchor's ID as lookup does, so the syntax gate is wide enough for
// every ID anchors.ID makes. Acceptance only: what an ID names, case
// included, is C6's (decision 15; hunt M1).
package registry_test

import (
	"encoding/json"
	"os"
	"path/filepath"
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
