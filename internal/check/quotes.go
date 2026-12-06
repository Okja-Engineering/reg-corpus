package check

import (
	"errors"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/parse"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// schemaRecords is one C6 schema violation per problem of each record the
// schema refuses.
func schemaRecords(recs []*record) []Violation {
	var out []Violation
	for _, rec := range recs {
		for _, p := range rec.ps {
			out = append(out, schemaViolation(rec.path, p))
		}
	}
	return out
}

// schemaInventories is one C6 schema violation per problem of each
// inventory file the schema refuses.
func schemaInventories(_ *Snapshot, c *corpusData) []Violation {
	var out []Violation
	for _, p := range sortedKeys(c.inventories) {
		for _, pr := range c.inventories[p].ps {
			out = append(out, schemaViolation(p, pr))
		}
	}
	return out
}

// quotes is C6 quotes (ADR 0021, decision 7) on each record that parses,
// for each cited field: a cite (Q01) and a text (Q02); a quote that
// normalizes (Q04) to 4 words or more (Q03); each anchor of the cite
// resolving (Q05 at the cite entry that names none); and the quote, a
// case-sensitive substring of one run of the cite's anchors, joined and
// normalized, runs taken per source document (Q06). A field citing an
// anchor of a source L0 refuses is skipped: its source's C6 hashes line
// says why. A term's day_type_cite is a cite too (Q05). So every anchor a
// record cites (Record.Anchors) either resolves, is reported here, or is
// in a refused source, which is what lets lead-ins and hashes skip one
// that doesn't resolve.
func quotes(c *corpusData, recs []*record) []Violation {
	var out []Violation
	for _, rec := range recs {
		if rec.r == nil {
			continue
		}
		for p, x := range rec.r.CitedFields() {
			if len(x.Cite) == 0 {
				out = append(out, violation(qNoCite, rec.path, p+".cite", ""))
			}
			if x.Text == "" {
				out = append(out, violation(qNoText, rec.path, p+".text", ""))
				continue
			}
			q, err := anchors.Normalize(x.Text)
			switch {
			case err != nil:
				out = append(out, violation(qInvalid, rec.path, p+".text", ""))
				continue
			case len(strings.Fields(q)) < 4:
				out = append(out, violation(qShort, rec.path, p+".text", ""))
				continue
			case len(x.Cite) == 0:
				continue
			}
			docs, ok, vs := resolveCite(c.ix, rec.path, p, x.Cite)
			out = append(out, vs...)
			if !ok {
				continue
			}
			if !found(q, docs) {
				out = append(out, violation(qNotFound, rec.path, p+".text", ""))
			}
		}
		for p, t := range rec.r.Terms() {
			if a := t.DayTypeCite; a != "" {
				if _, err := c.ix.Resolve(string(a)); err != nil && !errors.Is(err, lookup.ErrRefused) {
					out = append(out, violation(qNoAnchor, rec.path, p+".day_type_cite", ""))
				}
			}
		}
	}
	return out
}

// citeDoc is one source document a cite names anchors of, and those
// anchors.
type citeDoc struct {
	doc   *anchors.Document
	nodes []*parse.Node
}

// resolveCite resolves each anchor of cite, field p of the record at path:
// the documents its anchors are in, in the cite's order of first mention,
// and whether every anchor resolved; an anchor that names none is a Q05
// violation at its entry; one of a refused source makes the cite
// unjudgeable, with no violation.
func resolveCite(ix *lookup.Index, path, p string, cite []registry.AnchorID) ([]citeDoc, bool, []Violation) {
	var docs []citeDoc
	var vs []Violation
	ok := true
	for i, a := range cite {
		res, err := ix.Resolve(string(a))
		switch {
		case errors.Is(err, lookup.ErrRefused):
			ok = false
			continue
		case err != nil: // ErrNoSource or ErrNoAnchor, Resolve's only others
			vs = append(vs, violation(qNoAnchor, path, p+".cite["+strconv.Itoa(i)+"]", ""))
			ok = false
			continue
		}
		j := 0
		for j < len(docs) && docs[j].doc != res.Doc {
			j++
		}
		if j == len(docs) {
			docs = append(docs, citeDoc{doc: res.Doc})
		}
		docs[j].nodes = append(docs[j].nodes, res.Node)
	}
	return docs, ok, vs
}

// found reports whether q, a normalized quote, is in one run of one
// document's cited anchors, joined (anchors.Document.Join) and normalized
// as one string (ADR 0013, N6).
func found(q string, docs []citeDoc) bool {
	for _, d := range docs {
		runs, err := d.doc.Join(d.nodes)
		if err != nil {
			continue
		}
		for _, r := range runs {
			if n, err := anchors.Normalize(r); err == nil && strings.Contains(n, q) {
				return true
			}
		}
	}
	return false
}

// citePaths maps each anchor r cites to the first path citing it: a cited
// field's cite entry, in CitedFields' order, else a term's day_type_cite.
func citePaths(r *registry.Record) map[registry.AnchorID]string {
	at := map[registry.AnchorID]string{}
	for p, x := range r.CitedFields() {
		for i, a := range x.Cite {
			if _, ok := at[a]; !ok {
				at[a] = p + ".cite[" + strconv.Itoa(i) + "]"
			}
		}
	}
	for p, t := range r.Terms() {
		if a := t.DayTypeCite; a != "" {
			if _, ok := at[a]; !ok {
				at[a] = p + ".day_type_cite"
			}
		}
	}
	return at
}
