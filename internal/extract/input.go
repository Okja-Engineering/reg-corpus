package extract

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/check"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

// schema is docs/03-spec.md's "L1 record" heading through its Anchor rules
// block, which TestInputSchemaIsTheSpecs holds equal to the spec's.
//
//go:embed schema.md
var schema string

// unitsIn is units.yaml under c's root with its invariants (C6
// extraction's U codes), resolved against ix: its layout, its entries,
// and the entry for unit, or a refusal naming each problem by its closed
// path and code, or unit if no entry names it.
func (c *cmd) unitsIn(ix *lookup.Index, unit string) (*units.Layout, units.Entry, error) {
	b, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(units.UnitsPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, units.Entry{}, unitsRefusal([]units.Problem{{Field: registry.Document, Code: "U05"}})
	}
	if err != nil {
		return nil, units.Entry{}, err
	}
	es, ps := units.ParseUnits(b)
	if ps != nil {
		return nil, units.Entry{}, unitsRefusal(ps)
	}
	l, err := units.NewLayout(ix)
	if err != nil {
		return nil, units.Entry{}, err
	}
	if ps := l.Check(es); ps != nil {
		return nil, units.Entry{}, unitsRefusal(ps)
	}
	for _, e := range es {
		if e.Unit == unit {
			return l, e, nil
		}
	}
	return nil, units.Entry{}, refused("%q is not a unit of %s", unit, units.UnitsPath)
}

func unitsRefusal(ps []units.Problem) error {
	r := &refusal{}
	for _, p := range ps {
		text, _ := check.Text(p.Code)
		r.lines = append(r.lines, units.UnitsPath+": "+p.Field+": "+p.Code+": "+text)
	}
	return r
}

// input prints unit's user message (Main's usage).
func (c *cmd) input(unit string) int {
	lines, err := c.message(unit)
	if err != nil {
		return c.fail(err)
	}
	for _, l := range lines {
		fmt.Fprint(c.stdout, l)
	}
	return 0
}

// message is unit's user message, a line each, or the refusal.
func (c *cmd) message(unit string) ([]string, error) {
	corp := c.corpus(c.root)
	if err := l0.CorpusRoot(c.root, corp.Dir, "regcorpus extract"); err != nil {
		return nil, err
	}
	ix := corp.Index()
	l, e, err := c.unitsIn(ix, unit)
	if err != nil {
		return nil, err
	}
	u, err := l.Unit(unit)
	if err != nil {
		return nil, err // Check passed, so it resolves
	}
	gs, err := Goldens(c.corpus, c.root)
	if err != nil {
		return nil, err
	}
	out := []string{"# Schema\n"}
	out = append(out, splitLines(schema)...)
	out = append(out, "\n", "# Golden records\n")
	for _, g := range gs {
		h := "## " + g.Name
		if g.Record.Kind() == registry.KindAnchorRule {
			h += ": an anchor rule, written by a person; never propose one"
		}
		out = append(out, h+"\n", "```yaml\n") // fenced, so its comments read as the file's
		out = append(out, splitLines(string(g.Body))...)
		out = append(out, "```\n", "\n")
	}
	parts := []struct {
		header string
		ids    []string
	}{
		{"# Unit " + unit, u.Content},
		{"# Context: ancestors", l.Ancestors(u)},
		{"# Context: cross-references", e.Xrefs},
		{"# Context: comments on this unit", l.CommentsOn(u)},
		{"# Context: the paragraph these comments interpret", l.Interpreted(u)},
	}
	for _, p := range parts {
		if len(p.ids) == 0 {
			continue
		}
		out = append(out, p.header+"\n")
		for _, id := range p.ids {
			r, err := ix.Resolve(id)
			if err != nil {
				return nil, err
			}
			out = append(out, id+"\n", r.Node.Text+"\n", "\n")
		}
	}
	return out, nil
}

// splitLines is s's lines, each with its "\n", the last given one if s
// lacks it.
func splitLines(s string) []string {
	var out []string
	for l := range strings.Lines(s) {
		if !strings.HasSuffix(l, "\n") {
			l += "\n"
		}
		out = append(out, l)
	}
	return out
}
