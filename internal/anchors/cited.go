package anchors

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// Cited returns a *l0.Conflict unless each of cites is cited in a citation
// note (<CITA>) of raw, the raw XML at rawPath that meta.yaml describes
// (l0 has checked it is). It is the one check of a citation: meta set
// (internal/ecfr) makes it on the citations it is given, and Check and
// Write on a stored meta.yaml's version_fr_citations (round 2 of PR #11,
// §2). The chief of staff's choice (ADR 0011): a value that must be in the
// stored L0 can't be mistyped or taken from elsewhere, and anyone can
// re-check it there. It checks membership only: that the note cites the
// page, not that it is the amendment that produced the version. No cites
// pass.
func Cited(raw []byte, rawPath string, cites []meta.Citation) error {
	if len(cites) == 0 {
		return nil
	}
	note, err := citationNote(raw)
	if err != nil {
		return l0.Conflictf("%s: %v", rawPath, err)
	}
	var missing []string
	for _, c := range cites {
		if !slices.Contains(note, c) {
			missing = append(missing, strconv.Quote(string(c)))
		}
	}
	if len(missing) == 0 {
		return nil
	}
	verb := "is"
	if len(missing) > 1 {
		verb = "are"
	}
	which := "no Federal Register citation"
	if len(note) > 0 {
		which = joinCitations(note)
	}
	return l0.Conflictf("%s %s not cited in the citation note (<CITA>) of %s, the raw file meta.yaml describes, which cites %s; version_fr_citations records only citations that note cites (R1, ADR 0011)",
		strings.Join(missing, ", "), verb, rawPath, which)
}

// space is the whitespace between a citation's parts: Go's \s, which holds
// the line breaks, and the no-break space.
const space = `[\s\x{A0}]`

// frCitation is a Federal Register citation in a note's text, "<vol> FR
// <page>", its parts separated by space.
var frCitation = regexp.MustCompile(`\b([0-9]+)` + space + `+FR` + space + `+([0-9]+)`)

// shorthand is one shorthand page eCFR writes after a citation (", <page>",
// as in "78 FR 63004, 63005"). It is looked for only between a citation and
// the next, so the volume of a citation that follows ("78 FR 6856, 81 FR
// 72370") is never read as a page.
var shorthand = regexp.MustCompile(`^,` + space + `*([0-9]+)`)

// citationNote returns the "<vol> FR <page>" citations of body's citation
// notes (<CITA> elements, eCFR XML), in order, each once. A citation lies
// within one run of a note's text: text in two notes, or on either side of
// an element inside a note, never joins into one. Text outside the notes
// (an XREF's amendment link, the rule text) is not read. If body fails
// parse.WellFormed, the check of form fetch makes before storing a body, that
// is the error, and no citation is read from it.
func citationNote(body []byte) ([]meta.Citation, error) {
	if err := parse.WellFormed(body, nil); err != nil {
		return nil, err
	}
	d := xml.NewDecoder(bytes.NewReader(body)) // a byte-order mark is text outside every note
	d.Strict = true
	var runs []string
	var run strings.Builder
	depth := 0 // > 0 inside a CITA element
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		// Not reached: WellFormed has decoded body after one leading BOM, if
		// any, and this decoder reads that BOM as text (U+FEFF, a legal XML
		// character), then the same bytes.
		if err != nil {
			return nil, fmt.Errorf("not well-formed XML: %w", err)
		}
		if t, ok := tok.(xml.CharData); ok {
			if depth > 0 {
				run.Write(t)
			}
			continue
		}
		if run.Len() > 0 { // any other token ends a run of text
			runs = append(runs, run.String())
			run.Reset()
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth > 0 || t.Name.Local == "CITA" {
				depth++
			}
		case xml.EndElement:
			if depth > 0 {
				depth--
			}
		}
	}
	var out []meta.Citation
	for _, r := range runs {
		ms := frCitation.FindAllStringSubmatchIndex(r, -1)
		for i, m := range ms {
			pages := []string{r[m[4]:m[5]]}
			next := len(r)
			if i+1 < len(ms) {
				next = ms[i+1][0]
			}
			for rest := r[m[1]:next]; ; {
				p := shorthand.FindStringSubmatchIndex(rest)
				if p == nil {
					break
				}
				pages, rest = append(pages, rest[p[2]:p[3]]), rest[p[1]:]
			}
			for _, page := range pages {
				if c := meta.Citation(r[m[2]:m[3]] + " FR " + page); !slices.Contains(out, c) {
					out = append(out, c)
				}
			}
		}
	}
	return out, nil
}

func joinCitations(cs []meta.Citation) string {
	s := make([]string, len(cs))
	for i, c := range cs {
		s[i] = string(c)
	}
	return strings.Join(s, ", ")
}
