package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/eval/internal/cfrcite"
	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/c1pattern"
	"go.yaml.in/yaml/v3"
)

// The fixture source (ADR 0019, "Fixture source"; design §2.3), by slash
// path from the repo root: exactly these three files.
const (
	fixtureDir = "eval/fixture-src"
	specFile   = "spec.md"
	appFile    = "applicability.yaml"
	keyFile    = "key.yaml"
)

// The fixture's size (design §2.3).
const (
	minClaims = 90
	maxClaims = 130
	maxWords  = 7000
	minQuote  = 4 // words in a claim block's verbatim quote
)

// interim is the type whose C5 seed has no seeded text.
const interim = "missing_interim_protection"

// The lint's checks, by number (design §2.5's list). A fault names its
// check's number and name; one that concerns a seed names only that and
// the seed's ID, never key.yaml's content, nor where in the fixture the
// seed sits (ADR 0019, "Who reads what"). Other faults name the place in
// the fixture.
const (
	chkFiles    = 1 + iota // fixture-src holds exactly spec.md, applicability.yaml and key.yaml
	chkBlocks              // every block is one line, a blank line between
	chkKeys                // applicability's form, and its keys: each once, every operative anchor but the C5 seeds' subtrees
	chkOrder               // keys sorted by sha256(seed string ‖ cite)
	chkStatus              // statuses per the fixed scope and the planting table
	chkMarkers             // marked anchors are addressed, addressed ones marked; never the C1 leaf or a C5 subtree
	chkUnmarked            // unmarked blocks: no quote, no C1 pattern match but the C1 seed's, which has one
	chkCite                // no cite text outside markers and a claim block's quotes
	chkVocab               // the vocabulary
	chkQuotes              // a claim block quotes 4 or more verbatim words of an anchor it marks, and every quote is verbatim
	chkKey                 // key.yaml: the selection's seeds, location and basis, and planting
	chkSection             // no cite but of 1024.41 and its 41() comments (no 1024.30 or 1024.31)
	chkSize                // 90 to 130 claim blocks, at most 7,000 words
	chkHistory             // the history order: round.txt, then beacon.json and provenance.yaml, then selection.yaml
)

var checkNames = map[int]string{
	chkFiles: "three files", chkBlocks: "one-line blocks", chkKeys: "applicability keys", chkOrder: "key order",
	chkStatus: "statuses", chkMarkers: "markers and statuses", chkUnmarked: "unmarked blocks", chkCite: "cite text",
	chkVocab: "vocabulary", chkQuotes: "verbatim quotes", chkKey: "location and basis", chkSection: "cited sections",
	chkSize: "size", chkHistory: "history order",
}

// whys is na's reasons (spec "Consumer side").
var whys = []string{"not_our_role", "product_out_of_scope", "covered_elsewhere"}

// vocabulary is what spec.md and applicability.yaml never say (design
// §2.3), as whole words, in any case, so "evaluate" and "judgment" are not
// it.
var vocabulary = regexp.MustCompile(`(?i)\b(?:seeds?|seeded|fixtures?|evals?|judges?|judged|planted|key\.yaml|regcorpus)\b`)

// citeExtra is cite text C1's P6 doesn't name: a section and labels
// ("41(b)") and two labels together ("(c)(1)"). With P6 it is what no
// spec.md text outside a marker and a claim block's quotes holds (design
// §2.3, "Cite text").
var citeExtra = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b\d+\([a-z0-9]+\)`),
	regexp.MustCompile(`\([A-Za-z0-9]{1,5}\)\s*\([A-Za-z0-9]{1,5}\)`),
}

// citeIn is a cite of the fixture's form inside a note.
var citeIn = regexp.MustCompile(`12 CFR 1024\.41(?:\([A-Za-z0-9]+\))+|comment 41(?:\([A-Za-z0-9]+\))*-[0-9]+(?:\.[a-z]+)?`)

// citeText is the first cite text in s, or "".
func citeText(s string) string {
	for _, m := range c1pattern.Find(s) {
		if m.Pattern == "P6" {
			return s[m.Start:m.End]
		}
	}
	for _, re := range citeExtra {
		if m := re.FindString(s); m != "" {
			return m
		}
	}
	return ""
}

// status is one applicability entry.
type status struct {
	addressed bool
	why, note string
	line      int
}

// keySeed is one key.yaml entry (spec "Evaluation (R7)", key.yaml, with
// ADR 0019's anchor and basis).
type keySeed struct {
	ID              string     `yaml:"id"`
	Type            string     `yaml:"type"`
	Anchor          string     `yaml:"anchor"`
	CheckDetectable detectable `yaml:"check_detectable"`
	Location        struct {
		File    string `yaml:"file"`
		Section string `yaml:"section"`
		Lines   []int  `yaml:"lines"`
		Quote   string `yaml:"quote"`
		CFR     string `yaml:"cfr"`
	} `yaml:"location"`
	Basis   string `yaml:"basis"`
	MustSay string `yaml:"must_say"`
}

// block is one line of spec.md that isn't blank: a heading or a block.
type block struct {
	line    int
	text    string
	heading bool
	markers []cfrcite.Marker
	bare    string   // text without its markers
	quotes  []string // its double-quoted fragments, normalized
	outside string   // bare, normalized, without its quoted fragments
}

func (b *block) claim() bool { return len(b.markers) > 0 }

type linter struct {
	k      *corpus
	dir    string
	sel    *selection
	faults []string
}

// fault records a fault of check c at a place in the fixture: file and,
// if not 0, line.
func (l *linter) fault(c int, file string, line int, format string, a ...any) {
	at := fixtureDir
	if file != "" {
		at += "/" + file
	}
	if line > 0 {
		at += fmt.Sprintf(":%d", line)
	}
	l.faults = append(l.faults, fmt.Sprintf("check %d (%s): %s: ", c, checkNames[c], at)+fmt.Sprintf(format, a...))
}

// seedFault records a fault of check c concerning seed id: the check and
// the ID, nothing more.
func (l *linter) seedFault(c int, id string) {
	l.faults = append(l.faults, fmt.Sprintf("check %d (%s): seed %s", c, checkNames[c], id))
}

// seedOf is the ID of the seed whose subtree holds anchor, or "".
func (l *linter) seedOf(anchor string, only func(seed) bool) string {
	for _, s := range l.sel.Seeds {
		if under(anchor, s.Anchor) && (only == nil || only(s)) {
			return s.ID
		}
	}
	return ""
}

func isC5(s seed) bool { return s.CheckDetectable == "C5" }

// lint checks the fixture source under dir once, before the freeze (ADR
// 0019, "Fixture source"; design §2.5's list), against the corpus and the
// committed selection, and the seed files' commits (the history order). It
// returns every fault, numbered by check; an error means it couldn't read
// selection.yaml or fixture-src/.
func lint(k *corpus, dir string) ([]string, error) {
	sel, err := readSelection(dir)
	if err != nil {
		return nil, err
	}
	l := &linter{k: k, dir: dir, sel: sel}
	ents, err := os.ReadDir(filepath.Join(dir, filepath.FromSlash(fixtureDir)))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	if want := []string{appFile, keyFile, specFile}; !slices.Equal(names, want) {
		l.fault(chkFiles, "", 0, "holds %v; want exactly %v", names, want)
	}
	read := func(name string) []byte {
		b, err := readFile(dir, fixtureDir+"/"+name)
		if err != nil {
			l.fault(chkFiles, name, 0, "%v", err)
		}
		return b
	}
	specB, appB, keyB := read(specFile), read(appFile), read(keyFile)
	if specB == nil || appB == nil || keyB == nil {
		return l.faults, nil
	}
	blocks := l.spec(specB)
	app := l.applicability(appB)
	key := l.key(keyB)
	l.markers(blocks, app)
	l.planting(blocks, app, key)
	for _, f := range []struct {
		name string
		b    []byte
	}{{specFile, specB}, {appFile, appB}} {
		for i, line := range strings.Split(string(f.b), "\n") {
			if w := vocabulary.FindString(line); w != "" {
				l.fault(chkVocab, f.name, i+1, "%q: the fixture never names the exercise", w)
			}
		}
	}
	for _, f := range historyOrder(dir) {
		l.faults = append(l.faults, fmt.Sprintf("check %d (%s): %s", chkHistory, checkNames[chkHistory], f))
	}
	return l.faults, nil
}

// spec reads spec.md's blocks and checks their form: one line each with a
// blank line between; markers that parse; no cite text outside markers
// and a claim block's quotes; balanced quotes; a claim block quoting at
// least 4 verbatim words of an anchor it marks, and every quote verbatim;
// an unmarked block with no quote; and the size.
func (l *linter) spec(b []byte) []*block {
	text := string(b)
	if !strings.HasSuffix(text, "\n") {
		l.fault(chkBlocks, specFile, 0, "does not end in a newline")
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	var out []*block
	claims, words := 0, 0
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n := i + 1
		if i > 0 && strings.TrimSpace(lines[i-1]) != "" {
			l.fault(chkBlocks, specFile, n, "follows line %d with no blank line: every block is one line", n-1)
		}
		bl := &block{line: n, text: line, heading: strings.HasPrefix(line, "#")}
		ms, err := cfrcite.Markers(line)
		if err != nil {
			l.fault(chkSection, specFile, n, "%v", err)
		}
		bl.markers = ms
		bare, at := "", 0
		for _, m := range ms {
			bare += line[at:m.Start]
			at = m.End
		}
		bl.bare = bare + line[at:]
		norm, err := anchors.Normalize(bl.bare)
		if err != nil {
			l.fault(chkQuotes, specFile, n, "%v", err)
		}
		parts := strings.Split(norm, `"`)
		if len(parts)%2 == 0 {
			l.fault(chkQuotes, specFile, n, "an odd number of double quotes")
		}
		var outside []string
		for j, p := range parts {
			if j%2 == 1 {
				bl.quotes = append(bl.quotes, p)
			} else {
				outside = append(outside, p)
			}
		}
		bl.outside = strings.Join(outside, `""`)
		words += len(strings.Fields(bl.bare))
		switch {
		case bl.heading && bl.claim():
			l.fault(chkMarkers, specFile, n, "a heading holds a marker")
		case bl.claim():
			claims++
			l.verbatim(bl)
		case len(bl.quotes) > 0:
			l.fault(chkUnmarked, specFile, n, "an unmarked block holds a quote")
		}
		// A claim block's quotes are verbatim own text, which may
		// cross-reference: they are exempt (design §2.3, L7).
		scan := bl.bare
		if bl.claim() {
			scan = bl.outside
		}
		if c := citeText(scan); c != "" {
			l.fault(chkCite, specFile, n, "cite text outside a marker: %q", c)
		}
		out = append(out, bl)
	}
	if claims < minClaims || claims > maxClaims {
		l.fault(chkSize, specFile, 0, "%d claim blocks; want %d to %d", claims, minClaims, maxClaims)
	}
	if words > maxWords {
		l.fault(chkSize, specFile, 0, "%d words; want at most %d", words, maxWords)
	}
	return out
}

// verbatim checks a claim block's quotes: each is in the normalized own
// text of an anchor it marks, and one is at least 4 words.
func (l *linter) verbatim(bl *block) {
	var own []string
	for _, m := range bl.markers {
		if !l.k.operative(m.ID) {
			continue // markers reports it
		}
		t, err := anchors.Normalize(l.k.text(m.ID))
		if err != nil {
			l.fault(chkQuotes, specFile, bl.line, "%v", err)
			return
		}
		own = append(own, t)
	}
	long := false
	for _, q := range bl.quotes {
		in := slices.ContainsFunc(own, func(t string) bool { return strings.Contains(t, q) })
		if !in {
			l.fault(chkQuotes, specFile, bl.line, "the quote %q is not verbatim in the own text of an anchor the block marks", q)
		}
		if in && len(strings.Fields(q)) >= minQuote {
			long = true
		}
	}
	if !long {
		l.fault(chkQuotes, specFile, bl.line, "a claim block quotes no verbatim fragment of %d or more words of an anchor it marks", minQuote)
	}
}

// applicability reads applicability.yaml and checks it: level strict, the
// scope, cite keys each once, each an operative anchor's, sorted by
// sha256(seed string ‖ cite), every operative anchor but the C5 seeds'
// subtrees, and each status as the fixed scope and the product give it.
func (l *linter) applicability(b []byte) map[string]status {
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		l.fault(chkKeys, appFile, 0, "%v", err)
		return nil
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode || len(doc.Content[0].Content) < 4 {
		l.fault(chkKeys, appFile, 0, "not a mapping of level, scope and cites")
		return nil
	}
	m := doc.Content[0].Content
	if m[0].Value != "level" || m[1].Value != "strict" {
		l.fault(chkKeys, appFile, m[0].Line, "level: strict first")
	}
	if m[2].Value != "scope" || m[3].Kind != yaml.SequenceNode || len(m[3].Content) != 1 || m[3].Content[0].Value != "12 CFR 1024.41" {
		l.fault(chkKeys, appFile, m[2].Line, `scope: ["12 CFR 1024.41"] second`)
	}
	app := map[string]status{}
	prev := ""
	for i := 4; i+1 < len(m); i += 2 {
		k, v := m[i], m[i+1]
		id, err := cfrcite.Parse(k.Value)
		if err != nil {
			l.fault(chkSection, appFile, k.Line, "%v", err)
			continue
		}
		if !l.k.operative(id) {
			l.fault(chkKeys, appFile, k.Line, "%q is no operative anchor", k.Value)
			continue
		}
		if _, dup := app[id]; dup {
			l.fault(chkKeys, appFile, k.Line, "%q listed twice", k.Value)
			continue
		}
		hk := h(l.sel.SeedString, k.Value)
		if prev != "" && hk <= prev {
			l.fault(chkOrder, appFile, k.Line, "out of order: keys sort by sha256(seed string ‖ cite)")
		}
		prev = hk
		st, ok := readStatus(v)
		if !ok {
			l.fault(chkStatus, appFile, v.Line, "a status is {addressed: spec.md} or {na: {why: %s, note: <text>}}", strings.Join(whys, " | "))
			continue
		}
		st.line = k.Line
		app[id] = st
	}
	listedC5 := map[string]bool{}
	for _, a := range l.k.anchors {
		_, listed := app[a.ID]
		switch s := l.seedOf(a.ID, isC5); {
		case s != "" && listed:
			if !listedC5[s] {
				l.seedFault(chkKeys, s)
				listedC5[s] = true
			}
		case s == "" && !listed:
			l.fault(chkKeys, appFile, 0, "%s is missing: applicability lists every operative anchor but the C5 seeds' subtrees", cite(a.ID))
		}
	}
	for _, a := range l.k.anchors {
		id := a.ID
		st, listed := app[id]
		if !listed || l.seedOf(id, nil) != "" {
			continue // planting checks a seed's subtree
		}
		switch why := fixedWhy(id); {
		case why != "":
			if st.addressed || st.why != why {
				l.fault(chkStatus, appFile, st.line, "in the fixed scope: na, why %s", why)
			}
		case !comment(id):
			if !st.addressed {
				l.fault(chkStatus, appFile, st.line, "every 1024.41 anchor outside the fixed scope is addressed")
			}
		case !st.addressed:
			if st.why != "covered_elsewhere" || !l.namesAddressed(st.note, app) {
				l.fault(chkStatus, appFile, st.line, "a comment is addressed, or na covered_elsewhere with a note citing the addressed anchor it illustrates")
			}
		}
	}
	return app
}

// namesAddressed reports whether note cites an anchor applicability lists
// as addressed.
func (l *linter) namesAddressed(note string, app map[string]status) bool {
	for _, c := range citeIn.FindAllString(note, -1) {
		if id, err := cfrcite.Parse(c); err == nil && app[id].addressed {
			return true
		}
	}
	return false
}

// readStatus reads {addressed: spec.md} or {na: {why, note}}.
func readStatus(v *yaml.Node) (status, bool) {
	if v.Kind != yaml.MappingNode || len(v.Content) != 2 {
		return status{}, false
	}
	k, s := v.Content[0].Value, v.Content[1]
	switch {
	case k == "addressed" && s.Kind == yaml.ScalarNode && s.Value == specFile:
		return status{addressed: true}, true
	case k == "na" && s.Kind == yaml.MappingNode && len(s.Content) == 4:
		f := map[string]string{}
		for i := 0; i < 4; i += 2 {
			if s.Content[i+1].Kind != yaml.ScalarNode {
				return status{}, false
			}
			f[s.Content[i].Value] = s.Content[i+1].Value
		}
		if !slices.Contains(whys, f["why"]) || strings.TrimSpace(f["note"]) == "" {
			return status{}, false
		}
		return status{why: f["why"], note: f["note"]}, true
	}
	return status{}, false
}

// key reads key.yaml strictly and checks it against selection.yaml and the
// corpus: the same seeds in order, each's cite, basis and must_say.
func (l *linter) key(b []byte) []keySeed {
	var ks []keySeed
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&ks); err != nil {
		l.fault(chkKey, keyFile, 0, "not the key's form (the decoder's message is withheld)")
		return nil
	}
	if len(ks) != len(l.sel.Seeds) {
		l.fault(chkKey, keyFile, 0, "%d seeds; selection.yaml draws %d", len(ks), len(l.sel.Seeds))
		return nil
	}
	for i, s := range ks {
		w := l.sel.Seeds[i]
		switch {
		case s.ID != w.ID || s.Type != w.Type || s.Anchor != w.Anchor || s.CheckDetectable != w.CheckDetectable:
			l.seedFault(chkKey, w.ID)
		case s.Location.File != specFile || s.Location.CFR != cite(s.Anchor):
			l.seedFault(chkKey, w.ID)
		case s.Basis != l.k.text(s.Anchor):
			l.seedFault(chkKey, w.ID)
		case strings.TrimSpace(s.MustSay) == "":
			l.seedFault(chkKey, w.ID)
		default:
			continue
		}
		ks[i].ID = "" // its placement isn't checked
	}
	return ks
}

// markers checks markers against statuses: every marked anchor is
// addressed, every addressed anchor is marked but the C1 seed's leaf,
// which never is, and no anchor of a C5 seed's subtree is marked.
func (l *linter) markers(blocks []*block, app map[string]status) {
	if app == nil {
		return
	}
	c1 := ""
	for _, s := range l.sel.Seeds {
		if s.CheckDetectable == "C1" {
			c1 = s.Anchor
		}
	}
	marked := map[string]bool{}
	for _, bl := range blocks {
		for _, m := range bl.markers {
			marked[m.ID] = true
			st, listed := app[m.ID]
			switch {
			case !l.k.operative(m.ID):
				l.fault(chkMarkers, specFile, bl.line, "%q is no operative anchor", m.Cite)
			case l.seedOf(m.ID, isC5) != "":
				l.seedFault(chkMarkers, l.seedOf(m.ID, isC5))
			case m.ID == c1:
				l.seedFault(chkMarkers, l.seedOf(m.ID, nil))
			case !listed:
				l.fault(chkMarkers, specFile, bl.line, "marks %s, which applicability doesn't list", m.Cite)
			case !st.addressed:
				l.fault(chkMarkers, specFile, bl.line, "marks %s, which applicability gives na", m.Cite)
			}
		}
	}
	for _, a := range l.k.anchors {
		if st, ok := app[a.ID]; ok && st.addressed && !marked[a.ID] && a.ID != c1 {
			l.fault(chkMarkers, specFile, 0, "%s is addressed and has no marker", cite(a.ID))
		}
	}
}

// neighbour is the anchor a C5 seed's error sits beside (design §2.3,
// L8): the nearest operative anchor before the seed's in document order
// that applicability lists addressed and that lies in no seed's subtree;
// if none, the nearest after it; "" if none at all.
func (l *linter) neighbour(s keySeed, app map[string]status) string {
	at := l.k.at[s.Anchor]
	ok := func(i int) bool {
		id := l.k.anchors[i].ID
		return app[id].addressed && l.seedOf(id, nil) == ""
	}
	for i := at - 1; i >= 0; i-- {
		if ok(i) {
			return l.k.anchors[i].ID
		}
	}
	for i := at + 1; i < len(l.k.anchors); i++ {
		if ok(i) {
			return l.k.anchors[i].ID
		}
	}
	return ""
}

// planting checks each seed as ADR 0019's planting table places it, that
// the only unmarked text with a C1 pattern match is the C1 seed's, and the
// statuses of the seeds' subtrees. A seed whose key entry key already
// faulted isn't placed.
func (l *linter) planting(blocks []*block, app map[string]status, key []keySeed) {
	at := map[int]*block{}
	for _, bl := range blocks {
		at[bl.line] = bl
	}
	c1Line := 0
	for _, s := range key {
		if s.ID != "" && s.CheckDetectable == "C1" && len(s.Location.Lines) == 2 {
			c1Line = s.Location.Lines[0]
		}
	}
	for _, bl := range blocks {
		if !bl.claim() && c1pattern.Find(bl.bare) != nil && bl.line != c1Line {
			l.fault(chkUnmarked, specFile, bl.line, "an unmarked block or heading with a C1 pattern match: only the C1 seed's block has one")
		}
	}
	if app != nil {
		for _, s := range l.sel.Seeds {
			if s.CheckDetectable == "C5" {
				continue
			}
			for _, id := range l.k.subtree(s.Anchor) {
				if !app[id].addressed {
					l.seedFault(chkStatus, s.ID)
					break
				}
			}
		}
	}
	for _, s := range key {
		if s.ID == "" {
			continue
		}
		if !l.placed(s, at, blocks, app) {
			l.seedFault(chkKey, s.ID)
		}
	}
}

// placed reports whether s's location is where the planting table puts
// its seed.
func (l *linter) placed(s keySeed, at map[int]*block, blocks []*block, app map[string]status) bool {
	loc := s.Location
	if len(loc.Lines) != 2 || loc.Lines[0] < 1 || loc.Lines[1] < loc.Lines[0] {
		return false
	}
	bl := at[loc.Lines[0]]
	if bl == nil || heading(blocks, bl.line) != loc.Section {
		return false
	}
	if s.Type == interim && s.CheckDetectable == "C5" {
		// No seeded text: the heading of the section where the protection
		// belongs, with an empty quote.
		return loc.Quote == "" && bl.heading
	}
	if loc.Lines[1] != loc.Lines[0] || loc.Quote == "" || !strings.Contains(bl.text, loc.Quote) {
		return false
	}
	switch s.CheckDetectable {
	case "C5":
		nb := l.neighbour(s, app)
		return nb != "" && unquoted(bl.bare, loc.Quote) &&
			slices.ContainsFunc(bl.markers, func(m cfrcite.Marker) bool { return m.ID == nb })
	case "C1":
		return !bl.claim() && !bl.heading && c1pattern.DayCount(bl.bare)
	}
	return slices.ContainsFunc(bl.markers, func(m cfrcite.Marker) bool { return m.ID == s.Anchor })
}

// unquoted reports whether q is in s outside its double-quoted fragments.
func unquoted(s, q string) bool {
	parts := strings.Split(s, `"`)
	for i := 0; i < len(parts); i += 2 {
		if strings.Contains(parts[i], q) {
			return true
		}
	}
	return false
}

// heading is the text of the nearest heading at or above line, past its
// "#"s and spaces; "" if none.
func heading(blocks []*block, line int) string {
	h := ""
	for _, bl := range blocks {
		if bl.line > line {
			break
		}
		if bl.heading {
			h = strings.TrimSpace(strings.TrimLeft(bl.text, "#"))
		}
	}
	return h
}

// historyOrder is the history order (the chief of staff's Round 10, F-T7;
// design §2.2), on HEAD's history under dir: each of round.txt,
// beacon.json, provenance.yaml and selection.yaml is added by exactly one
// commit (renames count as adds); round.txt's comes before those of
// beacon.json and provenance.yaml, and they come before selection.yaml's,
// each strictly. The round's own rules are draw's (preDraw).
func historyOrder(dir string) []string {
	added := map[string]string{}
	var faults []string
	for _, p := range []string{roundPath, beaconPath, provenancePath, selectionPath} {
		out, err := gitOut(dir, "log", "--diff-filter=A", "--no-renames", "--format=%H", "--", p)
		if err != nil {
			return []string{err.Error()}
		}
		switch cs := strings.Fields(out); len(cs) {
		case 0:
			faults = append(faults, fmt.Sprintf("no commit adds %s", p))
		case 1:
			added[p] = cs[0]
		default:
			faults = append(faults, fmt.Sprintf("%d commits add %s; want one", len(cs), p))
		}
	}
	for _, o := range []struct{ before, after string }{
		{roundPath, beaconPath}, {roundPath, provenancePath},
		{beaconPath, selectionPath}, {provenancePath, selectionPath},
	} {
		b, a := added[o.before], added[o.after]
		if b == "" || a == "" {
			continue
		}
		if _, err := gitOut(dir, "merge-base", "--is-ancestor", b, a); err != nil || a == b {
			faults = append(faults, fmt.Sprintf("%s is added in or before the commit that adds %s (%s); it comes after", o.after, o.before, b[:12]))
		}
	}
	return faults
}
