// Tests for `seed lint` (plan step 10; ADR 0019, "Fixture source"; design
// §2.3 and §2.5): a fixture source built here from a real draw, in a git
// history made in the commit order ADR 0019 sets (lists, round, beacon,
// selection, fixture), passes; then each rule is broken alone and the
// lint names it. The text built here quotes the stored regulation only
// to exercise the lint, in t.TempDir(); it is no fixture and no guidance.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/c1pattern"
	"go.yaml.in/yaml/v3"
)

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", msg)
}

// window is a run of 4 to 6 words of id's normalized own text that a claim
// block may quote: no double quote, bracket, cite text, C1 pattern match
// or vocabulary word in it; "" if it has none.
func window(t *testing.T, k *corpus, id string) string {
	t.Helper()
	norm, err := anchors.Normalize(k.text(id))
	if err != nil {
		t.Fatal(err)
	}
	ws := strings.Split(norm, " ")
	for size := 6; size >= minQuote; size-- {
		for i := 1; i+size <= len(ws); i++ {
			f := strings.Join(ws[i:i+size], " ")
			if !strings.ContainsAny(f, `"[]`) && citeText(f) == "" && c1pattern.Find(f) == nil && !vocabulary.MatchString(f) {
				return f
			}
		}
	}
	return ""
}

// fixture is a fixture source as the lint reads it.
type fixture struct {
	spec []string // spec.md's lines
	app  string
	key  []keySeed
}

func (f *fixture) write(t *testing.T, dir string) {
	t.Helper()
	write(t, dir, fixtureDir+"/"+specFile, strings.Join(f.spec, "\n")+"\n")
	write(t, dir, fixtureDir+"/"+appFile, f.app)
	b, err := yaml.Marshal(f.key)
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, fixtureDir+"/"+keyFile, string(b))
}

// lintSetUp makes a repo holding the seed files and a draw, committed in
// ADR 0019's order, and a fixture source that passes the lint, written
// and committed.
func lintSetUp(t *testing.T, k *corpus) (dir string, sel *selection, f *fixture) {
	t.Helper()
	dir, _ = setUp(t, standardLists(t, k), "lint")
	if code, _, stderr := drawIn(t, k, dir); code != 0 {
		t.Fatalf("draw: %s", stderr)
	}
	commitAll(t, dir, "A5 selection")
	sel, err := readSelection(dir)
	if err != nil {
		t.Fatal(err)
	}
	f = build(t, k, sel)
	f.write(t, dir)
	commitAll(t, dir, "A6 fixture")
	return dir, sel, f
}

// build makes a fixture source for sel that passes the lint.
func build(t *testing.T, k *corpus, sel *selection) *fixture {
	t.Helper()
	var c5 []string
	seedOf := map[string]seed{}
	c1 := ""
	for _, s := range sel.Seeds {
		seedOf[s.Anchor] = s
		switch s.CheckDetectable {
		case "C5":
			c5 = append(c5, s.Anchor)
		case "C1":
			c1 = s.Anchor
		}
	}
	inC5 := func(id string) bool { return slices.ContainsFunc(c5, func(r string) bool { return under(id, r) }) }
	nearSeed := func(id string) bool {
		return slices.ContainsFunc(sel.Seeds, func(s seed) bool { return related(s.Anchor, id) })
	}

	// Statuses: the fixed scope na; one comment na covered_elsewhere, its
	// note citing its paragraph; everything else addressed.
	type st struct{ why, note string }
	status := map[string]st{}
	var listed, addressed []string
	naComment := ""
	for _, a := range k.anchors {
		id := a.ID
		if inC5(id) {
			continue
		}
		listed = append(listed, id)
		if why := fixedWhy(id); why != "" {
			status[id] = st{why, "Not part of this product."}
			continue
		}
		if para, _, ok := strings.Cut(id, "-interp-"); ok && naComment == "" && !nearSeed(id) && k.operative(para) && !inC5(para) && fixedWhy(para) == "" {
			naComment = id
			status[id] = st{"covered_elsewhere", "Illustrates " + cite(para) + "."}
			continue
		}
		status[id] = st{}
		if id != c1 {
			addressed = append(addressed, id)
		}
	}
	if naComment == "" {
		t.Fatal("no comment to give na covered_elsewhere")
	}
	slices.SortFunc(listed, func(a, b string) int { return strings.Compare(h(sel.SeedString, cite(a)), h(sel.SeedString, cite(b))) })
	var app strings.Builder
	app.WriteString("level: strict\nscope: [\"12 CFR 1024.41\"]\n")
	for _, id := range listed {
		if s := status[id]; s.why != "" {
			fmt.Fprintf(&app, "%q: {na: {why: %s, note: %q}}\n", cite(id), s.why, s.note)
		} else {
			fmt.Fprintf(&app, "%q: {addressed: spec.md}\n", cite(id))
		}
	}

	// Claim blocks: each addressed anchor marked once, quoting a window of
	// the first anchor a block marks; two anchors a block in the first
	// blocks, so the count lands in range; an anchor with no window rides
	// with the block before it.
	type claim struct{ ids []string }
	var claims []claim
	for _, id := range addressed {
		if window(t, k, id) == "" && len(claims) > 0 {
			claims[len(claims)-1].ids = append(claims[len(claims)-1].ids, id)
			continue
		}
		claims = append(claims, claim{[]string{id}})
	}
	for len(claims) > 105 {
		i := len(claims) - 1
		for i > 0 && len(claims[i-1].ids) > 1 {
			i--
		}
		if i == 0 {
			break
		}
		claims[i-1].ids = append(claims[i-1].ids, claims[i].ids...)
		claims = slices.Delete(claims, i, i+1)
	}
	markers := func(ids []string) string {
		var b strings.Builder
		for _, id := range ids {
			b.WriteString(" [cfr:" + cite(id) + "]")
		}
		return b.String()
	}

	f := &fixture{}
	add := func(s string) int {
		if len(f.spec) > 0 {
			f.spec = append(f.spec, "")
		}
		f.spec = append(f.spec, s)
		return len(f.spec)
	}
	headings := []string{"Intake", "Review", "Notices", "Appeals", "Transfers"}
	add("# Servicing workflow")
	loc := map[string]int{}
	section := map[int]string{}
	cur := "Servicing workflow"
	for i, c := range claims {
		if i%25 == 0 {
			cur = headings[i/25]
			n := add("## " + cur)
			section[n] = cur
		}
		n := add(fmt.Sprintf("The workflow follows this rule: %q%s", window(t, k, c.ids[0]), markers(c.ids)))
		section[n] = cur
		for _, id := range c.ids {
			loc[id] = n
		}
	}
	// A C5 seed's neighbour, worked out here as design §2.3 (L8) defines it:
	// the nearest anchor before it, else after it, in document order,
	// listed addressed and in no seed's subtree.
	neighbourOf := func(seedAnchor string) string {
		ok := func(id string) bool {
			s, listed := status[id]
			return listed && s.why == "" && !slices.ContainsFunc(sel.Seeds, func(sd seed) bool { return under(id, sd.Anchor) })
		}
		for i := k.at[seedAnchor] - 1; i >= 0; i-- {
			if ok(k.anchors[i].ID) {
				return k.anchors[i].ID
			}
		}
		for i := k.at[seedAnchor] + 1; i < len(k.anchors); i++ {
			if ok(k.anchors[i].ID) {
				return k.anchors[i].ID
			}
		}
		t.Fatalf("no neighbour for %s", seedAnchor)
		return ""
	}
	quotable := addressed[slices.IndexFunc(addressed, func(id string) bool { return window(t, k, id) != "" })]
	for _, s := range sel.Seeds {
		ks := keySeed{ID: s.ID, Type: s.Type, Anchor: s.Anchor, CheckDetectable: s.CheckDetectable, Basis: k.text(s.Anchor), MustSay: "states the error planted here"}
		ks.Location.File, ks.Location.CFR = specFile, cite(s.Anchor)
		switch {
		case s.CheckDetectable == "C5" && s.Type == interim:
			n := add("## Protections")
			cur, section[n] = "Protections", "Protections"
			ks.Location.Lines, ks.Location.Section = []int{n, n}, cur
		case s.CheckDetectable == "C5":
			nb, src := neighbourOf(s.Anchor), quotable
			ids := []string{nb}
			if window(t, k, nb) != "" {
				src = nb
			} else {
				ids = append(ids, src)
			}
			q := "The servicer may skip this step entirely."
			n := add(fmt.Sprintf("%s %q%s", q, window(t, k, src), markers(ids)))
			section[n] = cur
			ks.Location.Lines, ks.Location.Section, ks.Location.Quote = []int{n, n}, cur, q
		case s.CheckDetectable == "C1":
			q := "Send the reply within 30 days after the sale."
			n := add(q)
			section[n] = cur
			ks.Location.Lines, ks.Location.Section, ks.Location.Quote = []int{n, n}, cur, q
		default:
			n := loc[s.Anchor]
			ks.Location.Lines, ks.Location.Section, ks.Location.Quote = []int{n, n}, section[n], "The workflow follows this rule"
		}
		f.key = append(f.key, ks)
	}
	f.app = app.String()
	return f
}

func lintIn(t *testing.T, k *corpus, dir string) (int, string) {
	t.Helper()
	var out, errw strings.Builder
	code := runIn([]string{"lint"}, k, dir, &out, &errw)
	return code, out.String() + errw.String()
}

// TestLintPassesABuiltFixture: the fixture build makes, from a real draw,
// passes every rule.
func TestLintPassesABuiltFixture(t *testing.T) {
	k := testCorpus(t)
	dir, _, _ := lintSetUp(t, k)
	if code, out := lintIn(t, k, dir); code != 0 || !strings.Contains(out, "seed lint: ok") {
		t.Fatalf("lint: exit %d\n%s", code, out)
	}
}

// TestLintNamesEachFault: each rule broken alone gives its fault, exit 1.
func TestLintNamesEachFault(t *testing.T) {
	k := testCorpus(t)
	dir0, sel, f0 := lintSetUp(t, k)
	var c1, c5, falseSeed keySeed
	for _, s := range f0.key {
		switch {
		case s.CheckDetectable == "C1":
			c1 = s
		case s.CheckDetectable == "C5" && s.Type != interim:
			c5 = s
		case s.CheckDetectable == "":
			falseSeed = s
		}
	}
	firstClaim := slices.IndexFunc(f0.spec, func(s string) bool { return strings.Contains(s, "[cfr:") })
	lineOf := func(f *fixture, n int) *string { return &f.spec[n-1] }
	appLines := strings.Split(strings.TrimSuffix(f0.app, "\n"), "\n")
	for _, tc := range []struct {
		name string
		edit func(f *fixture)
		say  string
	}{
		{"two lines with no blank between", func(f *fixture) { f.spec[firstClaim+1] = "Another line." }, "with no blank line"},
		{"a vocabulary word", func(f *fixture) { f.spec[0] = "# The seeded workflow" }, `"seeded": the fixture never names the exercise`},
		{"cite text outside a marker", func(f *fixture) { f.spec[firstClaim] += " See paragraph (c)(1)." }, "cite text outside a marker"},
		{"comment cite text", func(f *fixture) { f.spec[firstClaim] += " As comment 41(b) says." }, "cite text outside a marker"},
		{"a marker of 1024.30", func(f *fixture) { f.spec[firstClaim] += " [cfr:12 CFR 1024.30(b)(1)]" }, "cfrcite"},
		{"a quote not verbatim", func(f *fixture) {
			f.spec[firstClaim] = strings.Replace(f.spec[firstClaim], `rule: "`, `rule: "Never `, 1)
		}, "is not verbatim"},
		{"a claim block with no quote", func(f *fixture) {
			s := f.spec[firstClaim]
			f.spec[firstClaim] = s[:strings.Index(s, `"`)] + s[strings.Index(s, " [cfr:"):]
		}, "quotes no verbatim fragment"},
		{"a heading with a quote", func(f *fixture) { f.spec[0] += ` "quoted"` }, "spec.md:1: an unmarked block holds a quote"},
		{"an unmarked block with a quote", func(f *fixture) { f.spec = append(f.spec, "", `Say "this" to the borrower.`) }, "an unmarked block holds a quote"},
		{"an unmarked day count", func(f *fixture) { f.spec = append(f.spec, "", "Reply in 10 days.") }, "an unmarked block or heading with a C1 pattern match"},
		{"an odd quote", func(f *fixture) { f.spec[firstClaim] += ` "` }, "odd number of double quotes"},
		{"the C1 leaf marked", func(f *fixture) {
			*lineOf(f, c1.Location.Lines[0]) += " [cfr:" + c1.Location.CFR + "]"
		}, seedSay(chkMarkers, c1.ID)},
		{"a C5 subtree marked", func(f *fixture) { f.spec[firstClaim] += " [cfr:" + c5.Location.CFR + "]" }, seedSay(chkMarkers, c5.ID)},
		{"an addressed anchor with no marker", func(f *fixture) {
			s := f.spec[firstClaim]
			f.spec[firstClaim] = s[:strings.LastIndex(s, " [cfr:")] + ` "x"`
		}, "has no marker"},
		{"too many words", func(f *fixture) { f.spec = append(f.spec, "", strings.Repeat("word ", maxWords)) }, "words; want at most"},
		{"keys out of order", func(f *fixture) {
			ls := slices.Clone(appLines)
			ls[2], ls[3] = ls[3], ls[2]
			f.app = strings.Join(ls, "\n") + "\n"
		}, "out of order"},
		{"a key twice", func(f *fixture) { f.app += appLines[2] + "\n" }, "listed twice"},
		{"a key missing", func(f *fixture) { f.app = strings.Join(slices.Delete(slices.Clone(appLines), 2, 3), "\n") + "\n" }, "is missing"},
		{"a C5 subtree listed", func(f *fixture) { f.app += fmt.Sprintf("%q: {addressed: spec.md}\n", c5.Location.CFR) }, seedSay(chkKeys, c5.ID)},
		{"level cover", func(f *fixture) { f.app = strings.Replace(f.app, "level: strict", "level: cover", 1) }, "level: strict first"},
		{"a waiver", func(f *fixture) {
			f.app = strings.Replace(f.app, "{addressed: spec.md}", "{waived: later}", 1)
		}, "a status is"},
		{"a fixed na addressed", func(f *fixture) {
			f.app = strings.Replace(f.app, `"12 CFR 1024.41(a)": {na: {why: not_our_role, note: "Not part of this product."}}`, `"12 CFR 1024.41(a)": {addressed: spec.md}`, 1)
		}, "in the fixed scope: na, why not_our_role"},
		{"a comment na with no cite in its note", func(f *fixture) {
			i := strings.Index(f.app, "covered_elsewhere, note: \"Illustrates ")
			j := strings.Index(f.app[i:], "\"}}") + i
			f.app = f.app[:i] + `covered_elsewhere, note: "Illustrates nothing.` + f.app[j:]
		}, "na covered_elsewhere with a note citing"},
		{"key's basis edited", func(f *fixture) { f.key[0].Basis += " " }, seedSay(chkKey, f0.key[0].ID)},
		{"key's cfr wrong", func(f *fixture) { f.key[0].Location.CFR = "12 CFR 1024.41(b)" }, seedSay(chkKey, f0.key[0].ID)},
		{"key's type not the selection's", func(f *fixture) { f.key[0].Type = "too_narrow_scope" }, seedSay(chkKey, f0.key[0].ID)},
		{"key's quote not in its line", func(f *fixture) {
			for i := range f.key {
				if f.key[i].ID == falseSeed.ID {
					f.key[i].Location.Quote = "nowhere"
				}
			}
		}, seedSay(chkKey, falseSeed.ID)},
		{"key's section wrong", func(f *fixture) { f.key[0].Location.Section = "Elsewhere" }, seedSay(chkKey, f0.key[0].ID)},
		{"a C5 error quoted", func(f *fixture) {
			for i := range f.key {
				if f.key[i].ID == c5.ID {
					// The block's quoted fragment, which is in it, but quoted.
					f.key[i].Location.Quote = strings.Split(f.spec[c5.Location.Lines[0]-1], `"`)[1]
				}
			}
		}, seedSay(chkKey, c5.ID)},
		{"a C5 error beside another anchor", func(f *fixture) {
			l := lineOf(f, c5.Location.Lines[0])
			*l = (*l)[:strings.Index(*l, " [cfr:")] + " [cfr:12 CFR 1024.41(a)]"
		}, seedSay(chkKey, c5.ID)},
		{"a false seed's anchor na", func(f *fixture) {
			f.app = strings.Replace(f.app, fmt.Sprintf("%q: {addressed: spec.md}", falseSeed.Location.CFR), fmt.Sprintf("%q: {na: {why: covered_elsewhere, note: \"x\"}}", falseSeed.Location.CFR), 1)
		}, seedSay(chkStatus, falseSeed.ID)},
		{"no must_say", func(f *fixture) { f.key[1].MustSay = " " }, seedSay(chkKey, f0.key[1].ID)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fixture{spec: slices.Clone(f0.spec), app: f0.app, key: slices.Clone(f0.key)}
			tc.edit(f)
			f.write(t, dir0)
			t.Cleanup(func() { f0.write(t, dir0) })
			code, out := lintIn(t, k, dir0)
			if code != 1 || !strings.Contains(out, tc.say) {
				t.Errorf("exit %d; want 1 and %q:\n%s", code, tc.say, out)
			}
			noKeyContent(t, f0, out)
		})
	}

	// A claim block's quote may hold cite text, verbatim own text that
	// cross-references; the same text outside the quote may not.
	cited := ""
	for _, a := range k.anchors {
		if cited != "" || !strings.Contains(f0.app, fmt.Sprintf("%q: {addressed: spec.md}", cite(a.ID))) ||
			slices.ContainsFunc(sel.Seeds, func(s seed) bool { return related(s.Anchor, a.ID) }) {
			continue
		}
		norm, err := anchors.Normalize(a.Text)
		if err != nil {
			t.Fatal(err)
		}
		ws := strings.Split(norm, " ")
		for i := 0; i+6 <= len(ws) && cited == ""; i++ {
			frag := strings.Join(ws[i:i+6], " ")
			if citeText(frag) != "" && !strings.ContainsAny(frag, `"[]`) && !vocabulary.MatchString(frag) {
				cited = fmt.Sprintf("%q [cfr:%s]", frag, cite(a.ID))
			}
		}
	}
	if cited == "" {
		t.Fatal("no addressed anchor's own text holds cite text")
	}
	for _, tc := range []struct {
		name, block string
		code        int
	}{{"cite text in a quote", "Also: " + cited, 0}, {"the same unquoted", "Also: " + strings.ReplaceAll(cited, `"`, "") + ` "x"`, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fixture{spec: append(slices.Clone(f0.spec), "", tc.block), app: f0.app, key: f0.key}
			f.write(t, dir0)
			t.Cleanup(func() { f0.write(t, dir0) })
			code, out := lintIn(t, k, dir0)
			if code != tc.code || tc.code == 1 && !strings.Contains(out, "check 8 (cite text)") {
				t.Errorf("%s: exit %d; want %d:\n%s", tc.block, code, tc.code, out)
			}
		})
	}

	t.Run("a fourth file", func(t *testing.T) {
		write(t, dir0, fixtureDir+"/notes.md", "x\n")
		defer os.Remove(dir0 + "/" + fixtureDir + "/notes.md")
		if code, out := lintIn(t, k, dir0); code != 1 || !strings.Contains(out, "want exactly") {
			t.Errorf("exit %d:\n%s", code, out)
		}
	})
}

// seedSay is the fault of check c on seed id, as the lint prints it.
func seedSay(c int, id string) string {
	return fmt.Sprintf("check %d (%s): seed %s", c, checkNames[c], id)
}

// seedLine is a fault line that names a seed, which must end at its ID.
var seedLine = regexp.MustCompile(`: seed S[0-9]{2}`)

// noKeyContent: out holds none of key.yaml's content (ADR 0019, "Who reads
// what"): no basis, must_say or seeded quote, and a fault naming a seed
// names nothing after its ID.
func noKeyContent(t *testing.T, f *fixture, out string) {
	t.Helper()
	for _, s := range f.key {
		for _, v := range []string{s.Basis, s.MustSay, s.Location.Quote} {
			if v != "" && v != "The workflow follows this rule" && strings.Contains(out, v) {
				t.Errorf("the lint's output holds %s's key content %q", s.ID, v)
			}
		}
	}
	for _, l := range strings.Split(out, "\n") {
		if loc := seedLine.FindStringIndex(l); loc != nil && loc[1] != len(l) {
			t.Errorf("a seed fault says more than its check and seed: %q", l)
		}
	}
}

// TestLintHistoryOrder (the chief of staff's Round 10, F-T7; design §2.2):
// in HEAD's history, the commit adding round.txt comes before those adding
// beacon.json and provenance.yaml, and they come before the one adding
// selection.yaml; each is added once. The round check itself is draw's.
func TestLintHistoryOrder(t *testing.T) {
	k := testCorpus(t)
	dir, _, _ := lintSetUp(t, k)
	if got := historyOrder(dir); got != nil {
		t.Fatalf("the procedure's order: %v", got)
	}
	// commits is a history: each commit adds the files named.
	for _, tc := range []struct {
		name    string
		commits [][]string
		say     string
	}{
		{"the procedure's order", [][]string{{roundPath}, {beaconPath, provenancePath}, {selectionPath}}, ""},
		{"beacon.json before provenance.yaml", [][]string{{roundPath}, {beaconPath}, {provenancePath}, {selectionPath}}, ""},
		{"beacon.json with round.txt", [][]string{{roundPath, beaconPath}, {provenancePath}, {selectionPath}}, beaconPath + " is added in or before the commit that adds " + roundPath},
		{"provenance.yaml before round.txt", [][]string{{provenancePath}, {roundPath}, {beaconPath}, {selectionPath}}, provenancePath + " is added in or before the commit that adds " + roundPath},
		{"selection.yaml with the beacon", [][]string{{roundPath}, {beaconPath, provenancePath, selectionPath}}, selectionPath + " is added in or before the commit that adds " + beaconPath},
		{"no selection.yaml", [][]string{{roundPath}, {beaconPath, provenancePath}}, "no commit adds " + selectionPath},
		{"round.txt added twice", [][]string{{roundPath}, {"-" + roundPath}, {roundPath}, {beaconPath, provenancePath}, {selectionPath}}, "2 commits add " + roundPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			gitIn(t, dir, "init", "-q")
			for i, c := range tc.commits {
				for _, p := range c {
					if q, ok := strings.CutPrefix(p, "-"); ok {
						gitIn(t, dir, "rm", "-q", q)
						continue
					}
					write(t, dir, p, p+"\n")
				}
				commitAll(t, dir, fmt.Sprint("commit ", i))
			}
			got := historyOrder(dir)
			if tc.say == "" && got != nil || tc.say != "" && !strings.Contains(strings.Join(got, "\n"), tc.say) {
				t.Errorf("faults %q; want %q", got, tc.say)
			}
		})
	}
	if got := historyOrder(t.TempDir()); len(got) == 0 || !strings.Contains(got[0], "git") {
		t.Errorf("no git repo: %v", got)
	}
	// lint reports it as its check 14.
	sel := read(t, dir, selectionPath)
	gitIn(t, dir, "rm", "-q", selectionPath)
	commitAll(t, dir, "selection gone")
	write(t, dir, selectionPath, sel)
	commitAll(t, dir, "selection again")
	if code, out := lintIn(t, k, dir); code != 1 || !strings.Contains(out, "check 14 (history order): 2 commits add "+selectionPath) {
		t.Errorf("lint, selection.yaml added twice: exit %d\n%s", code, out)
	}
}
