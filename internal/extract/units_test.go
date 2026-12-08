// TestUnits (ADR 0023, decision 1; always run): the committed
// stages/02-extract/units.yaml holds to the invariants, not to the
// generator's output, so a person's edit to xrefs stands: it parses; every
// unit resolves, holds an anchor and has non-operative ancestors; every
// operative anchor of 1024.41 and its comments is in exactly one unit's
// content, and no anchor in two; every xrefs ID resolves and lies outside
// its unit. C6 extraction (check --staging) runs the same checks. Each
// failure is internal/units' tests'.
package extract_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

func TestUnits(t *testing.T) {
	root := filepath.Join("..", "..")
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(units.UnitsPath)))
	if err != nil {
		t.Fatal(err)
	}
	es, ps := units.ParseUnits(b)
	if ps != nil {
		t.Fatalf("%s: %v", units.UnitsPath, ps)
	}
	l, err := units.NewLayout(ecfr.Corpus(root).Index())
	if err != nil {
		t.Fatal(err)
	}
	if ps := l.Check(es); ps != nil {
		t.Fatalf("%s: %v", units.UnitsPath, ps)
	}
	if len(es) == 0 {
		t.Fatalf("%s lists no unit", units.UnitsPath)
	}
}
