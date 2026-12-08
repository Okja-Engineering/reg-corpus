// The units.yaml generator (ADR 0023, decision 1; design 2.1 to 2.3): a
// test helper, not a command, since it runs once and the committed file is
// the approved artifact. `go test ./internal/extract -run TestUnitsDraft
// -update` writes its draft to .cache/extract/units.draft.yaml and the
// citations it could not resolve to .cache/extract/units.draft.report.txt,
// for the person approving the file. TestUnitsDraft holds the generator to
// the size rule's counts on the committed L0, and the citation forms to
// invented sentences. TestUnits (units_test.go) holds the committed file
// to the invariants, not to this output, so a person's edit stands.
package extract_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/parse"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

var update = flag.Bool("update", false, "write the units.yaml draft to .cache/extract/")

// maxWords is the size rule's bound: a subtree of no more words is one unit.
const maxWords = 500

// draft is the generator's output: the units in review order, each with
// its xrefs, and the citations it read but could not resolve.
type draft struct {
	entries    []units.Entry
	unresolved []string // "<unit>: <citation as written>"
}

// tree is a section's or its comments' tree with each node's parent and
// ID, for the generator.
type tree struct {
	t       *parse.Tree
	parents map[*parse.Node]*parse.Node
	ids     map[string]*parse.Node
}

func newTree(t *parse.Tree) *tree {
	tr := &tree{t: t, parents: map[*parse.Node]*parse.Node{}, ids: map[string]*parse.Node{}}
	var walk func(p *parse.Node, ns []*parse.Node)
	walk = func(p *parse.Node, ns []*parse.Node) {
		for _, n := range ns {
			tr.parents[n] = p
			tr.ids[anchors.ID(t.AnchorSection(), n.Path)] = n
			walk(n, n.Children)
		}
	}
	walk(nil, t.Children)
	return tr
}

func (tr *tree) id(n *parse.Node) string { return anchors.ID(tr.t.AnchorSection(), n.Path) }

// words is the number of words in the own texts of n's subtree.
func words(n *parse.Node) int {
	w := len(strings.Fields(n.Text))
	for _, c := range n.Children {
		w += words(c)
	}
	return w
}

func operative(t *testing.T, n *parse.Node) bool {
	t.Helper()
	op, err := anchors.Operative(n)
	if err != nil {
		t.Fatal(err)
	}
	return op
}

// generate drafts units.yaml from the committed L0 (design 2.1 and 2.2):
// 1024.41's top-level paragraphs in document order, each a unit if it is
// operative, has no children, or its subtree totals maxWords words or
// fewer, else each child by the same rule; each regulation unit followed by
// the comment units on paragraphs in its subtree, in Supplement I's order,
// and a split paragraph's own comment units after its subtree's (M6). A
// heading's comments are one unit, <paragraph>-interp, when they total
// maxWords words or fewer, else each comment with its sub-items is one; a
// heading with no comment gets none.
func generate(t *testing.T, ix *lookup.Index) draft {
	t.Helper()
	sec, com, err := ix.Trees("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	reg, cs := newTree(sec), newTree(com)
	commentUnits := func(n *parse.Node) []string { // the comment units on paragraph n
		var out []string
		for _, h := range com.Children {
			if h.Kind != parse.Heading || cs.id(h) != reg.id(n) || len(h.Children) == 0 {
				continue
			}
			total := 0
			for _, c := range h.Children {
				total += words(c)
			}
			if total <= maxWords {
				out = append(out, reg.id(n)+"-interp")
				continue
			}
			for _, c := range h.Children {
				out = append(out, cs.id(c))
			}
		}
		return out
	}
	var order []string
	var subtreeComments func(n *parse.Node)
	subtreeComments = func(n *parse.Node) { // in Supplement I's order
		var paras []string
		var walk func(n *parse.Node)
		walk = func(n *parse.Node) {
			paras = append(paras, reg.id(n))
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(n)
		for _, h := range com.Children {
			if slices.Contains(paras, cs.id(h)) {
				order = append(order, commentUnits(reg.ids[cs.id(h)])...)
			}
		}
	}
	var emit func(n *parse.Node)
	emit = func(n *parse.Node) {
		if operative(t, n) || len(n.Children) == 0 || words(n) <= maxWords {
			order = append(order, reg.id(n))
			subtreeComments(n)
			return
		}
		for _, c := range n.Children {
			emit(c)
		}
		order = append(order, commentUnits(n)...)
	}
	for _, n := range sec.Children {
		emit(n)
	}
	l, err := units.NewLayout(ix)
	if err != nil {
		t.Fatal(err)
	}
	var d draft
	for _, id := range order {
		u, err := l.Unit(id)
		if err != nil {
			t.Fatalf("the generator made %s: %v", id, err)
		}
		e := units.Entry{Unit: id, Xrefs: []string{}}
		// An anchor the input already gives as context is no cross-reference.
		shown := slices.Concat(u.Content, l.Ancestors(u), l.CommentsOn(u), l.Interpreted(u))
		for _, a := range u.Content {
			text, err := anchors.Normalize(l.Node(a).Text)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range citations(text) {
				ids, ok := resolve(ix, reg, c)
				if !ok {
					d.unresolved = append(d.unresolved, id+": "+c.written)
					continue
				}
				for _, x := range ids {
					if !slices.Contains(shown, x) && !slices.Contains(e.Xrefs, x) {
						e.Xrefs = append(e.Xrefs, x)
					}
				}
			}
		}
		d.entries = append(d.entries, e)
	}
	return d
}

// citation is one citation the closed set of forms reads (design 2.3): the
// section it names, its label chains, whether it is a range, a comment's
// number and sub-item, and how it was written.
type citation struct {
	section string     // "1024.41", "1024.30", ... ; "" for a form that is only reported
	chains  [][]string // label values, e.g. [["c","2","iv"], ["c","2","v"]]
	through bool       // chains[0] through chains[1]
	comment string     // "N" or "N.i" for a comment's anchor
	written string
}

var (
	chainRe = `(?:\([A-Za-z0-9]+\))+`
	contRe  = `(?:,\s*(?:and\s+|or\s+)?|\s+(?:and|or|through)\s+)` + chainRe
	// paragraph (x)(y), paragraphs (x) and (y), ... [of this section | of § 1024.NN]
	paraForm = regexp.MustCompile(`\bparagraphs?\s+(` + chainRe + `(?:` + contRe + `)*)(\s+of\s+(?:this\s+section|§\s*1024\.(\d+)))?`)
	// § 1024.NN(x)(y) [and (z)], or § 1024.NN alone
	sectForm = regexp.MustCompile(`§\s*1024\.(\d+)(` + chainRe + `(?:` + contRe + `)*)?(\s*[“"])?`)
	// comment 41(x)(y)-N or -N.i
	commentForm = regexp.MustCompile(`\bcomments?\s+41(` + chainRe + `)-(\d+)(?:\.([ivx]+))?`)
	labelRe     = regexp.MustCompile(`\(([A-Za-z0-9]+)\)`)
	sepRe       = regexp.MustCompile(`(?:,\s*(?:and\s+|or\s+)?|\s+(?:and|or|through)\s+)`)
)

// citations reads text for the closed set of forms, in order of where each
// starts.
func citations(text string) []citation {
	type found struct {
		at int
		c  citation
	}
	var fs []found
	var spans [][2]int // where a paragraph form is, whose "of § 1024.NN" is its own
	for _, m := range paraForm.FindAllStringSubmatchIndex(text, -1) {
		c := chains(text[m[2]:m[3]])
		c.section, c.written = "1024.41", text[m[0]:m[1]]
		if m[6] >= 0 {
			c.section = "1024." + text[m[6]:m[7]]
		}
		fs = append(fs, found{m[0], c})
		spans = append(spans, [2]int{m[0], m[1]})
	}
	for _, m := range sectForm.FindAllStringSubmatchIndex(text, -1) {
		if slices.ContainsFunc(spans, func(s [2]int) bool { return m[0] >= s[0] && m[0] < s[1] }) {
			continue
		}
		c := citation{section: "1024." + text[m[2]:m[3]]}
		if m[4] >= 0 {
			c = chains(text[m[4]:m[5]])
			c.section = "1024." + text[m[2]:m[3]]
		}
		c.written = text[m[0]:m[1]]
		quoted := m[6] >= 0
		switch {
		case c.section == "1024.31" && quoted:
			continue // a definition is cited by day_type_cite only
		case c.section == "1024.41" && c.chains == nil:
			continue // the section itself
		case c.chains == nil:
			c.section = "" // § 1024.30 or § 1024.31 alone: reported
		}
		c.written = strings.TrimRight(c.written, " “\"")
		fs = append(fs, found{m[0], c})
	}
	for _, m := range commentForm.FindAllStringSubmatchIndex(text, -1) {
		c := chains(text[m[2]:m[3]])
		c.section, c.comment, c.written = "1024.41", text[m[4]:m[5]], text[m[0]:m[1]]
		if m[6] >= 0 {
			c.comment += "." + text[m[6]:m[7]]
		}
		fs = append(fs, found{m[0], c})
	}
	slices.SortStableFunc(fs, func(a, b found) int { return a.at - b.at })
	var out []citation
	for _, f := range fs {
		out = append(out, f.c)
	}
	return out
}

// chains splits a run of label chains and their separators; a bare
// continuation takes the chain before it as its prefix at the level it
// names (contPrefix).
func chains(s string) citation {
	var c citation
	parts := sepRe.Split(s, -1)
	seps := sepRe.FindAllString(s, -1)
	for i, p := range parts {
		var labels []string
		for _, m := range labelRe.FindAllStringSubmatch(p, -1) {
			labels = append(labels, m[1])
		}
		if i > 0 && len(c.chains) > 0 {
			labels = contPrefix(c.chains[len(c.chains)-1], labels)
			if strings.Contains(seps[i-1], "through") {
				c.through = true
			}
		}
		c.chains = append(c.chains, labels)
	}
	return c
}

var romanRe = regexp.MustCompile(`^[ivxl]+$`)

// contPrefix is cont, a continuation's labels, with the prefix of prev at
// the level its first label names: a number at prev's last number, a
// capital at its last capital, a roman numeral at prev's roman level (its
// third label) when prev has one, any other lowercase letter at the top.
func contPrefix(prev, cont []string) []string {
	first := cont[0]
	class := func(s string) string {
		switch {
		case s[0] >= '0' && s[0] <= '9':
			return "number"
		case s[0] >= 'A' && s[0] <= 'Z':
			return "capital"
		}
		return "lower"
	}
	level := -1
	switch class(first) {
	case "number", "capital":
		for i, p := range prev {
			if class(p) == class(first) {
				level = i
			}
		}
	default:
		level = 0
		if romanRe.MatchString(first) && len(prev) > 2 && romanRe.MatchString(prev[2]) {
			level = 2
		}
	}
	if level < 0 {
		return cont
	}
	return append(slices.Clone(prev[:level]), cont...)
}

// resolve gives the anchor IDs c names, through the index (1024.41, its
// comments, 1024.30, 1024.31), a range expanded along its siblings in
// 1024.41; false when any of it names no anchor, or the form is one only
// reported.
func resolve(ix *lookup.Index, reg *tree, c citation) ([]string, bool) {
	if c.section == "" || len(c.chains) == 0 {
		return nil, false
	}
	var ids []string
	for _, ch := range c.chains {
		id := anchors.ID(c.section, ch)
		if c.comment != "" {
			id += "-interp-" + strings.ReplaceAll(c.comment, ".", "-")
		}
		if _, err := ix.Resolve(id); err != nil {
			return nil, false
		}
		ids = append(ids, id)
	}
	if c.through && len(ids) == 2 && c.section == "1024.41" {
		a, b := reg.ids[ids[0]], reg.ids[ids[1]]
		if a == nil || b == nil || reg.parents[a] != reg.parents[b] {
			return nil, false
		}
		sibs := reg.t.Children
		if p := reg.parents[a]; p != nil {
			sibs = p.Children
		}
		i, j := slices.Index(sibs, a), slices.Index(sibs, b)
		if i < 0 || j < i {
			return nil, false
		}
		ids = nil
		for _, n := range sibs[i : j+1] {
			ids = append(ids, reg.id(n))
		}
	}
	return ids, true
}

// header opens the draft: what the file is, and the person's approval
// line, to fill in.
const header = `# Extraction units (R2a; ADR 0023): every operative anchor of 1024.41 and its 41() comments
# is in exactly one unit's content. Order is the review order (stage 03). A DRAFT by an agent
# (the generator in internal/extract), awaiting a person's approval: Approved by <person> on <date>.
`

func (d draft) yaml() string {
	var b strings.Builder
	b.WriteString(header)
	for _, e := range d.entries {
		fmt.Fprintf(&b, "- unit: %s\n  xrefs: [%s]\n", e.Unit, strings.Join(e.Xrefs, ", "))
	}
	return b.String()
}

func TestUnitsDraft(t *testing.T) {
	root := filepath.Join("..", "..")
	ix := ecfr.Corpus(root).Index()
	d := generate(t, ix)
	reg, com := 0, 0
	for _, e := range d.entries {
		if strings.Contains(e.Unit, "interp") {
			com++
		} else {
			reg++
		}
	}
	if reg != 22 || com != 47 {
		t.Errorf("%d regulation units and %d comment units; the design counts 22 and 47 at %d words", reg, com, maxWords)
	}
	at := func(id string) int {
		return slices.IndexFunc(d.entries, func(e units.Entry) bool { return e.Unit == id })
	}
	if k, k5 := at("1024-41-k-interp"), at("1024-41-k-5-interp"); k < 0 || k != k5+1 || at("1024-41-k-5") != k5-1 {
		t.Errorf("1024-41-k-interp at %d, 1024-41-k-5-interp at %d, 1024-41-k-5 at %d; want the three in a row, reversed (M6)", k, k5, at("1024-41-k-5"))
	}
	for _, empty := range []string{"b-2", "c", "c-2", "c-3", "c-4", "h", "k-1", "k-2"} {
		if at("1024-41-"+empty+"-interp") >= 0 {
			t.Errorf("a unit for the heading on (%s), which has no comment", empty)
		}
	}
	l, err := units.NewLayout(ix)
	if err != nil {
		t.Fatal(err)
	}
	if ps := l.Check(d.entries); ps != nil {
		t.Errorf("the draft fails the invariants: %v", ps)
	}
	if *update {
		dir := filepath.Join(root, ".cache", "extract")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "units.draft.yaml"), []byte(d.yaml()), 0o644); err != nil {
			t.Fatal(err)
		}
		report := "Citations the generator read but could not resolve, for the person approving units.yaml:\n" + strings.Join(d.unresolved, "\n") + "\n"
		if err := os.WriteFile(filepath.Join(dir, "units.draft.report.txt"), []byte(report), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// The citation forms (design 2.3), on invented sentences.
func TestCitationForms(t *testing.T) {
	ix := ecfr.Corpus(filepath.Join("..", "..")).Index()
	sec, _, err := ix.Trees("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	reg := newTree(sec)
	for _, tc := range []struct {
		text       string
		ids        []string // every resolved ID, in order
		unresolved []string
	}{
		{"Do the thing in paragraph (c)(2)(iv) of this section.", []string{"1024-41-c-2-iv"}, nil},
		{"See paragraphs (e)(2)(ii) and (iii) of this section.", []string{"1024-41-e-2-ii", "1024-41-e-2-iii"}, nil},
		{"Under paragraphs (c)(1) and (4), and paragraph (f)(2) or (g).", []string{"1024-41-c-1", "1024-41-c-4", "1024-41-f-2", "1024-41-g"}, nil},
		{"As in paragraphs (k)(2) through (4) of this section.", []string{"1024-41-k-2", "1024-41-k-3", "1024-41-k-4"}, nil},
		{"Per paragraph (c)(4)(ii)(A)(1) and (2).", []string{"1024-41-c-4-ii-A-1", "1024-41-c-4-ii-A-2"}, nil},
		{"Under § 1024.41(b)(2)(i)(B) a thing.", []string{"1024-41-b-2-i-B"}, nil},
		{"Under § 1024.30(d), a thing.", []string{"1024-30-d"}, nil},
		{"As § 1024.31 “Day” means.", nil, nil},
		{"As § 1024.41 says.", nil, nil},
		{"Subject to § 1024.30 generally.", nil, []string{"§ 1024.30"}},
		{"Under § 1024.38(b)(4), a thing.", nil, []string{"§ 1024.38(b)(4)"}},
		{"See paragraph (a) of § 1024.39.", nil, []string{"paragraph (a) of § 1024.39"}},
		{"See comment 41(b)(1)-4.iii and comment 41(b)(2)(i)-1.", []string{"1024-41-b-1-interp-4-iii", "1024-41-b-2-i-interp-1"}, nil},
		{"See paragraph (z)(9).", nil, []string{"paragraph (z)(9)"}},
	} {
		var ids, unresolved []string
		for _, c := range citations(tc.text) {
			got, ok := resolve(ix, reg, c)
			if !ok {
				unresolved = append(unresolved, c.written)
			}
			ids = append(ids, got...)
		}
		if !slices.Equal(ids, tc.ids) || !slices.Equal(unresolved, tc.unresolved) {
			t.Errorf("%q: %q, unresolved %q; want %q, %q", tc.text, ids, unresolved, tc.ids, tc.unresolved)
		}
	}
}
