package ecfr

import (
	"net/url"
	"path"
	"strconv"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// Kind is how eCFR selects a source within part 1024: the query key of the
// versioner API, which also names the source in its version list.
type Kind string

// KindSection selects a CFR section, KindAppendix an appendix: eCFR versions
// whole sections and whole appendices (spec "Granularity"). Supplement I is
// an appendix, fetched whole (plan step 8).
const (
	KindSection  Kind = "section"
	KindAppendix Kind = "appendix"
)

// rootElement is the root element of eCFR's full XML for one source: the
// element name and its TYPE and N attributes, e.g. <DIV8 TYPE="SECTION"
// N="1024.41">.
type rootElement struct{ Name, Type, N string }

// String writes the root element as a message names it: its name as
// parse.Qualified gives it and each value quoted (strconv.Quote), since a
// served root's are eCFR's (worklist round 2, §3).
func (r rootElement) String() string {
	s := "<" + r.Name
	if r.Type != "" {
		s += " TYPE=" + strconv.Quote(r.Type)
	}
	if r.N != "" {
		s += " N=" + strconv.Quote(r.N)
	}
	return s + ">"
}

// kindRoots is the root element eCFR serves for each kind, its N being the
// source's Identifier (as in the committed raw XML): for an appendix
// <DIV9 TYPE="APPENDIX">, as eCFR served Supplement I on 2026-11-22 and
// 2026-11-29 (plan step 8).
var kindRoots = map[Kind]rootElement{
	KindSection:  {Name: "DIV8", Type: "SECTION"},
	KindAppendix: {Name: "DIV9", Type: "APPENDIX"},
}

const (
	title = "12"
	part  = "1024"
	// sourcesDir holds every eCFR source directory, by slash path from the
	// corpus root (stage 01 Outputs).
	sourcesDir = "sources/ecfr/title-12"
	// cacheDir holds exploratory point-in-time fetches (`fetch --date`);
	// git ignores .cache/ (stage 01 Outputs).
	cacheDir = ".cache/ecfr/title-12"
)

// Source is one L0 source fetched from eCFR: the name `regcorpus fetch` takes,
// where it is stored, how eCFR selects it, the tier and role its meta.yaml
// records, the form its raw XML is read in and, for a slice of Supplement I,
// the section it interprets.
type Source struct {
	Name       string // the command-line name, e.g. "1024.41"
	Dir        string // slash path under sources/ecfr/title-12/
	CFR        string // meta.yaml cfr, e.g. "12 CFR 1024.41"
	Tier       meta.Tier
	Role       meta.Role
	Kind       Kind
	Identifier string // eCFR's identifier for Kind, e.g. "1024.41"
	// Form is how internal/anchors reads the source's raw XML: a section of
	// labeled paragraphs (the zero value), 1024.31's definitions, or a
	// slice of Supplement I's comments. The table gives it, never the XML
	// (ADR 0017), and stored passes it on.
	Form l0.Form
	// Goldens is the plan step that adds the source's parser goldens, empty
	// once they are in. Until then `regcorpus parse` refuses the source and
	// writes none of its derived files (stage 01: until a source's goldens
	// exist, make test says nothing about R1a for it; ADR 0013).
	Goldens string
	// Interprets is, for a slice of Supplement I, the section whose official
	// comments it keeps, e.g. "1024.41": its comment headings resolve against
	// that section's stored tree (the chief of staff's F8), and its anchor
	// IDs are under it (1024-41-b-2-i-interp-1). Empty for a section. A
	// section's comments are the source whose Interprets is its Identifier
	// (commentsOn); the corpus keeps the 41() comments only, so 1024.30 and
	// 1024.31 have none (plan step 8, ADR 0016).
	Interprets string
}

// sources is the fixed source table, in fetch order (R1; spec "Upstream" and
// "Granularity"). Supplement I to Part 1024 is an appendix, fetched whole,
// whose 41() slice is kept (plan step 8; ADR 0016, the chief of staff's F13):
// named for its directory, supplement-i/41, as each section is.
var sources = []Source{
	section("1024.41", meta.RoleInventoried, l0.FormLabeled, ""),
	{
		Name: "supplement-i/41", Dir: "supplement-i/41", CFR: "12 CFR Part 1024, Supplement I, Section 1024.41",
		Tier: meta.TierRegulatorInterpretation, Role: meta.RoleInventoried,
		Kind: KindAppendix, Identifier: "Supplement I to Part 1024",
		Form: l0.FormComments, Interprets: "1024.41",
	},
	section("1024.30", meta.RoleCiteOnly, l0.FormLabeled, "plan step 9"),
	section("1024.31", meta.RoleCiteOnly, l0.FormDefinitions, "plan step 9"),
}

func section(id string, role meta.Role, form l0.Form, goldens string) Source {
	return Source{
		Name: id, Dir: id, CFR: "12 CFR " + id,
		Tier: meta.TierLaw, Role: role, Kind: KindSection, Identifier: id,
		Form: form, Goldens: goldens,
	}
}

// isSlice reports whether s is a slice of Supplement I, the comments on
// the section it Interprets, rather than a section: its Form is the
// comments form. It is the one test of it that every command makes (its
// govinfo granule's URL and its reader, --latest's slice clause, how text
// reaches it, and, through interpreted, the section stored resolves its
// headings against), so they never disagree (PR #13's round 1, §8, N5b).
// eCFR's query key and root are its Kind's; the table's identity test
// checks that its Kind, Form and Interprets agree.
func (s Source) isSlice() bool { return s.Form == l0.FormComments }

// commentsOn is the source holding Supplement I's comments on s's
// paragraphs (its Interprets is s's Identifier), if the table has one.
func commentsOn(s Source) (Source, bool) {
	for _, c := range sources {
		if c.isSlice() && c.Interprets == s.Identifier {
			return c, true
		}
	}
	return Source{}, false
}

// interpreted is the section s's comments interpret, if s is a slice of
// Supplement I.
func interpreted(s Source) (Source, bool) {
	if !s.isSlice() {
		return Source{}, false
	}
	return sourceNamed(s.Interprets)
}

// sourceNamed returns the source named name.
func sourceNamed(name string) (Source, bool) {
	for _, s := range sources {
		if s.Name == name {
			return s, true
		}
	}
	return Source{}, false
}

// names lists the source names in table order.
func names() []string {
	out := make([]string, len(sources))
	for i, s := range sources {
		out[i] = s.Name
	}
	return out
}

// query is the versioner API selector for s, e.g. part=1024&section=1024.41.
func (s Source) query() url.Values {
	return url.Values{"part": {part}, string(s.Kind): {s.Identifier}}
}

// dir is s's source directory, by slash path from the corpus root.
func (s Source) dir() string { return path.Join(sourcesDir, s.Dir) }

// stored is s as internal/l0 reads and writes it: its directory, the cfr,
// tier and role its meta.yaml must name, the N its raw XML's root must have
// (its Identifier), its name, its Form, which says how anchors' check reads
// its raw XML (a slice's only as an appendix's, never a section's; PR #13's
// round 3, §1; ADR 0017), and, for a slice of Supplement I, the stored
// section its comment headings resolve against (Interprets). The root
// parse reads is root's.
func (s Source) stored() l0.Source {
	st := l0.Source{Dir: s.dir(), CFR: s.CFR, Tier: s.Tier, Role: s.Role, Section: s.Identifier, Name: s.Name, Form: s.Form}
	if on, ok := interpreted(s); ok {
		reg := on.stored()
		st.Interprets = &reg
	}
	return st
}

// root is the root element of s's full XML. A kind with no entry in kindRoots
// has an empty name, which no element matches, so its XML is refused.
func (s Source) root() rootElement {
	r := kindRoots[s.Kind]
	r.N = s.Identifier
	return r
}
