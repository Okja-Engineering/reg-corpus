package extract

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/okja-engineering/reg-corpus/internal/check"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// GoldenDir is where the person's golden records are, by slash path from
// the corpus root (R2a; ADR 0023, decision 6).
const GoldenDir = "stages/02-extract/golden"

// Golden is one golden record: its file's name, its bytes and the record.
type Golden struct {
	Name   string
	Body   []byte
	Record *registry.Record
}

// contentRules are the C6 rules a golden is held to: a staged record's
// content rules, not its state (a golden is staged as committed, M1) nor
// duplicates (its staged copy is itself).
var contentRules = []string{"C6 schema", "C6 quotes", "C6 values", "C6 lead-ins", "C6 references"}

// Goldens reads GoldenDir under root, in name order, and returns its
// records, or a stop (the corpus's state, exit 3) naming each one that
// fails (design 5): every entry but .gitkeep a regular <ID>.yaml file;
// each parses, its id its file's name, prompt_version manual, at fetched;
// and C6's content rules pass on it as staged, against the committed L0
// (check.Run, the goldens overlaid on staging/). No golden is a stop too:
// every call is given them. corpus is the source table under a root
// (ecfr.Corpus).
func Goldens(corpus func(string) lookup.Corpus, root string) ([]Golden, error) {
	ents, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(GoldenDir)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var gs []Golden
	var bad []string
	o := check.Overlay{Write: map[string][]byte{}}
	at := map[string]string{} // staged path → golden path
	for _, e := range ents {
		name := e.Name()
		if name == ".gitkeep" {
			continue
		}
		p := GoldenDir + "/" + name
		id, ok := registry.RecordFileID(name)
		if !ok || !e.Type().IsRegular() {
			bad = append(bad, p+": not a regular file named for a record ID and .yaml")
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		r, err := registry.ParseRecord(b)
		var se *registry.SchemaError
		switch {
		case errors.As(err, &se):
			for _, pr := range se.Problems {
				bad = append(bad, p+": "+pr.String()+" ("+pr.Code+")")
			}
			continue
		case err != nil:
			return nil, err
		}
		if r.ID != id {
			bad = append(bad, p+": its id is not its file's name")
		}
		if r.PromptVersion != "manual" {
			bad = append(bad, p+": not manual (a golden record is written by a person)")
		}
		if r.Verification.Level != registry.LevelFetched {
			bad = append(bad, p+": not at fetched")
		}
		o.Write["staging/"+name] = b
		at["staging/"+name] = p
		gs = append(gs, Golden{Name: name, Body: b, Record: r})
	}
	if len(gs) == 0 && len(bad) == 0 {
		return nil, stopped("no golden record in %s/; the person writes and commits them before extraction (stage 02)", GoldenDir)
	}
	if len(bad) > 0 {
		return nil, &stop{bad}
	}
	vs, err := check.Run(root, corpus, check.ModeStaging, o)
	if err != nil {
		return nil, err
	}
	for _, v := range vs {
		if p, ok := at[v.Path]; ok && slices.Contains(contentRules, v.Rule) {
			text, _ := check.Text(v.Code)
			bad = append(bad, p+": "+v.Rule+": "+v.Field+": "+v.Code+": "+text)
		}
	}
	if len(bad) > 0 {
		return nil, &stop{bad}
	}
	return gs, nil
}
