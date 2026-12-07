package extract

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

// pending prints the units a run calls the model for, one per line
// (Main's usage): unitIDs, each a unit with no manifest line, or with
// none named, every unit of units.yaml with no line, in its order; once
// the run's state is checked for model (ready), under staging/'s lock.
func (c *cmd) pending(model string, unitIDs []string) int {
	if err := l0.CorpusRoot(c.root, c.corpus(c.root).Dir, "regcorpus extract"); err != nil {
		return c.fail(err)
	}
	unlock, err := lockStaging(c.root)
	if err != nil {
		return c.fail(err)
	}
	defer unlock()
	st, err := c.ready(model)
	if err != nil {
		return c.fail(err)
	}
	if len(unitIDs) == 0 {
		for _, e := range st.entries {
			if !slices.ContainsFunc(st.lines, func(l units.Line) bool { return l.Unit == e.Unit }) {
				unitIDs = append(unitIDs, e.Unit)
			}
		}
	}
	for _, u := range unitIDs {
		if _, err := st.unit(u); err != nil {
			return c.fail(err)
		}
	}
	for _, u := range unitIDs {
		fmt.Fprintln(c.stdout, u)
	}
	return 0
}

// total prints how many records the manifest's model lines list, once
// every unit of units.yaml has a line, and nothing before (Main's usage):
// a total over some units is a per-unit count by subtraction (spec
// decision 22).
func (c *cmd) total() int {
	if err := l0.CorpusRoot(c.root, c.corpus(c.root).Dir, "regcorpus extract"); err != nil {
		return c.fail(err)
	}
	_, es, err := c.unitsOf(c.corpus(c.root).Index())
	if err != nil {
		return c.fail(err)
	}
	b, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(units.ManifestPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return 0
	}
	if err != nil {
		return c.fail(err)
	}
	lines, ps := units.ParseManifest(b)
	if ps != nil {
		return c.fail(problemsStop(units.ManifestPath, ps))
	}
	n := 0
	for _, l := range lines {
		n += len(l.IDs)
	}
	for _, e := range es {
		if !slices.ContainsFunc(lines, func(l units.Line) bool { return l.Unit == e.Unit }) {
			return 0
		}
	}
	fmt.Fprintln(c.stdout, n)
	return 0
}
