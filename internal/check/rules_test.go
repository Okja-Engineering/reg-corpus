// Tests for C6's rules on records, staging/ and L0 (ADR 0021, decisions 2
// to 10, 12, 14 and 15): each rule's lines about a registry record (the
// problem's text) and a staged one (the closed form), and which mode runs
// which rule. The records quote the committed L0.
package check

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// Quotes from the committed L0.
const (
	quote30d  = "A confirmed successor in interest shall be considered a borrower"
	quoteB2iB = "within 5 days (excluding legal public holidays, Saturdays, and Sundays) after receiving the loss mitigation application"
	quoteB2i  = "If a servicer receives a loss mitigation application 45 days or more before a foreclosure sale"
	action30  = "action:\n  summary: test action\n  cite: 1024-30-d\n  text: \"" + quote30d + "\"\n"
	// trigger41 cites 1024-41-b-2-i, the conditional lead-in over
	// 1024-41-b-2-i-B.
	trigger41 = "trigger:\n  cite: 1024-41-b-2-i\n  text: \"" + quoteB2i + "\"\n"
)

var idLine = regexp.MustCompile(`(?m)^id: (\S+)$`)

// obligation is an active obligation record id, its body lines after the
// envelope, without verification.
func obligation(id, body string) string {
	return "id: " + id + "\nrev: 1\nprompt_version: manual\nkind: obligation\nstatus: active\ntitle: Test record\n" +
		"modality: obligation\nduty_holder: test party\n" + body
}

// anchorRule is an active anchor rule id applying to targets, without
// verification.
func anchorRule(id string, targets ...string) string {
	return "id: " + id + "\nrev: 1\nprompt_version: manual\nkind: anchor_rule\nstatus: active\ntitle: Test rule\n" +
		"effect:\n  summary: test effect\n  cite: 1024-30-d\n  text: \"" + quote30d + "\"\n" +
		"applies_to: [" + strings.Join(targets, ", ") + "]\n"
}

// proposal is body as extraction proposes it: at fetched.
func proposal(body string) string { return body + "verification:\n  level: fetched\n" }

// committedIndex is the committed L0's index.
var committedIndex = table(filepath.Join("..", "..")).Index()

// verified is body text-verified as the gate fixture is, with a
// source_hashes entry, the committed L0's sha256, for each anchor.
func verified(t *testing.T, body string, anchors ...string) string {
	t.Helper()
	s := body + "verification:\n  level: text-verified\n  by: tester\n  on: 2026-11-21\n  method: proposal_review\n  source_hashes:\n"
	for _, a := range anchors {
		res, err := committedIndex.Resolve(a)
		if err != nil {
			t.Fatal(err)
		}
		s += "    " + a + ": " + res.Node.SHA256 + "\n"
	}
	return s
}

// registered is the registry files holding each body as a record, each
// with its verify.log line.
func registered(bodies ...string) map[string]string {
	files := map[string]string{}
	log := ""
	for _, b := range bodies {
		id := idLine.FindStringSubmatch(b)[1]
		files["registry/records/"+id+".yaml"] = b
		log += logLine(id, sum(b))
	}
	files["registry/verify.log"] = log
	return files
}

// stagedFiles is staging/ holding each body under its ID.
func stagedFiles(bodies ...string) map[string]string {
	files := map[string]string{}
	for _, b := range bodies {
		files["staging/"+idLine.FindStringSubmatch(b)[1]+".yaml"] = b
	}
	return files
}

func merge(ms ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, m := range ms {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// sp is the start of a staged line: rule and the staged file of id.
func sp(rule, id string) string { return rule + ": staging/" + id + ".yaml: " }

// rp is the start of a registry line: rule and the record file of id.
func rp(rule, id string) string { return rule + ": registry/records/" + id + ".yaml: " }

const (
	id1 = "RX-41-TEST-01"
	id2 = "RX-41-TEST-02"
	id9 = "RX-41-TEST-09"
)

// deadline41 is an obligation to notify within 5 days, cited with its
// lead-in, whose deadline row is term.
func deadline41(id, term string) string {
	return obligation(id, "action:\n  summary: test action\n  cite: 1024-41-b-2-i-B\n  text: \"Notify the borrower in writing within 5 days\"\n"+
		trigger41+"deadline: "+term+"\n")
}

const goodTerm = "{amount: 5, day_type: excluding_weekends_holidays, anchor_event: application_received, direction: after, " +
	"bound: ceiling, inclusive: true, cite: 1024-41-b-2-i-B, text: \"" + quoteB2iB + "\"}"

func TestQuotes(t *testing.T) {
	for _, tc := range []struct {
		name, trigger string
		code, field   string
		text          string
	}{
		{"a quote found at its anchor", "{cite: 1024-41-b-2-i, text: \"" + quoteB2i + "\"}", "", "", ""},
		{"a quote across a join of consecutive anchors", "{cite: [1024-41-c-1, 1024-41-c-1-i], text: \"a servicer shall: (i) Evaluate the borrower\"}", "", "", ""},
		{"curly quotes and spacing normalize", "{cite: 1024-41-b-2-i, text: \"If a  servicer receives a loss mitigation application\"}", "", "", ""},
		{"no cite", "{text: \"" + quoteB2i + "\"}", "Q01", "trigger.cite", "a cited field with no cite"},
		{"no text", "{cite: 1024-41-b-2-i}", "Q02", "trigger.text", "a cited field with no text"},
		{"under 4 words", "{cite: 1024-41-b-2-i, text: \"If a servicer\"}", "Q03", "trigger.text", "a quote under 4 words"},
		{"an anchor of no source", "{cite: 9999-99-a-1, text: \"" + quoteB2i + "\"}", "Q05", "trigger.cite[0]", "a cite naming no anchor"},
		{"no such anchor", "{cite: [1024-41-b-2-i, 1024-41-zz], text: \"" + quoteB2i + "\"}", "Q05", "trigger.cite[1]", "a cite naming no anchor"},
		{"not found", "{cite: 1024-41-b-2-i, text: \"a servicer shall never do this thing\"}", "Q06", "trigger.text",
			"a quote not found at its anchors (a quote crosses a join only between anchors consecutive in the document)"},
		{"case-sensitive", "{cite: 1024-41-b-2-i, text: \"if a servicer receives a loss mitigation application\"}", "Q06", "trigger.text",
			"a quote not found at its anchors (a quote crosses a join only between anchors consecutive in the document)"},
		{"no join across anchors not consecutive", "{cite: [1024-41-c-1, 1024-41-c-1-ii], text: \"a servicer shall: (ii) Provide\"}", "Q06", "trigger.text",
			"a quote not found at its anchors (a quote crosses a join only between anchors consecutive in the document)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := obligation(id1, action30+"trigger: "+tc.trigger+"\n")
			root := corpus(t, stagedFiles(proposal(body)))
			if tc.code == "" {
				check(t, root, stagingFlags, 0)
			} else {
				check(t, root, stagingFlags, 1, sp("C6 quotes", id1)+tc.field+": "+tc.code)
			}
			// The same on a registry record prints the text; --corpus doesn't
			// judge a proposal's quotes.
			cites := []string{"1024-30-d"}
			for _, a := range regexp.MustCompile(`1024-41-[a-z0-9-]+`).FindAllString(tc.trigger, -1) {
				if _, err := committedIndex.Resolve(a); err == nil {
					cites = append(cites, a)
				}
			}
			root = corpus(t, registered(verified(t, body, cites...)))
			if tc.code == "" {
				check(t, root, corpusFlags, 0)
			} else {
				check(t, root, corpusFlags, 1, rp("C6 quotes", id1)+tc.field+": "+tc.text)
			}
		})
	}
}

// A day_type_cite is a cite too: one naming no anchor is Q05, so the rules
// that skip an anchor that doesn't resolve (lead-ins, hashes) skip only
// what a line reports. The committed 1024.31 defines "day", so this L0 is
// it with invented text: the term renamed, 1024-31-day gone.
func TestDayTypeCiteNamingNoAnchor(t *testing.T) {
	term := strings.Replace(goodTerm, "day_type: excluding_weekends_holidays", "day_type: calendar, day_type_cite: 1024-31-day", 1)
	body := deadline41(id1, term)
	for _, tc := range []struct {
		name  string
		files map[string]string
		flags []string
		line  string
	}{
		{"registry", registered(verified(t, body, "1024-41-b-2-i-B", "1024-41-b-2-i", "1024-31-day")), corpusFlags,
			rp("C6 quotes", id1) + "deadline.day_type_cite: a cite naming no anchor"},
		{"staged", stagedFiles(proposal(body)), stagingFlags, sp("C6 quotes", id1) + "deadline.day_type_cite: Q05"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpus(t, tc.files)
			check(t, root, tc.flags, 0)
			rewriteRaw(t, root, src31, "<I>Day</I> means calendar day.", "<I>Daytime</I> means calendar day.")
			if _, err := table(root).Index().Resolve("1024-31-day"); err == nil {
				t.Fatal("1024-31-day still resolves")
			}
			check(t, root, tc.flags, 1, tc.line)
		})
	}
}

// Q04 (a quote that isn't valid UTF-8) can't come from a file, which the
// schema refuses first (S04), only from a record built in Go.
func TestQuoteThatIsNotValidText(t *testing.T) {
	r := &registry.Record{Body: &registry.Obligation{Action: &registry.Labeled{Summary: "x",
		Cited: registry.Cited{Cite: []registry.AnchorID{"1024-30-d"}, Text: "a\xffb c d e"}}}}
	c := &corpusData{ix: committedIndex}
	got := quotes(c, []*record{{path: "registry/records/RX-41-TEST-01.yaml", r: r}})
	if len(got) != 1 || got[0].String() != rp("C6 quotes", id1)+"action.text: a quote that isn't valid text" {
		t.Fatalf("got %v", got)
	}
}

func TestValues(t *testing.T) {
	for _, tc := range []struct {
		name, term, text string
	}{
		{"an amount read in the quote", goodTerm, ""},
		{"an amount not in the quote", strings.Replace(goodTerm, "amount: 5", "amount: 6", 1),
			"amount is not a number read in the term's quote"},
		// V01 holds for every day type with an amount, not one.
		{"an amount not in the quote, calendar", strings.Replace(goodTerm, "amount: 5, day_type: excluding_weekends_holidays", "amount: 6, day_type: calendar, day_type_cite: 1024-31-day", 1),
			"amount is not a number read in the term's quote"},
		{"an amount not in the quote, entity_business_day", strings.Replace(goodTerm, "amount: 5, day_type: excluding_weekends_holidays", "amount: 6, day_type: entity_business_day", 1),
			"amount is not a number read in the term's quote"},
		{"an amount in the quote, calendar", strings.Replace(goodTerm, "day_type: excluding_weekends_holidays", "day_type: calendar, day_type_cite: 1024-31-day", 1), ""},
		{"an amount in the quote, entity_business_day", strings.Replace(goodTerm, "day_type: excluding_weekends_holidays", "day_type: entity_business_day", 1), ""},
		{"excluding_weekends_holidays without Saturdays", strings.Replace(goodTerm, quoteB2iB, "Notify the borrower in writing within 5 days", 1),
			`excluding_weekends_holidays, but the quote lacks the word "Saturdays"`},
		{"calendar with another day_type_cite", strings.Replace(goodTerm, "day_type: excluding_weekends_holidays", "day_type: calendar, day_type_cite: 1024-30-d", 1),
			"calendar, but day_type_cite isn't 1024-31-day"},
		{"qualitative with an amount", strings.Replace(goodTerm, "day_type: excluding_weekends_holidays", "day_type: qualitative", 1),
			"qualitative, but it has an amount"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := deadline41(id1, tc.term)
			root := corpus(t, stagedFiles(proposal(body)))
			if tc.text == "" {
				check(t, root, stagingFlags, 0)
			} else {
				check(t, root, stagingFlags, 1, sp("C6 values", id1)+"deadline: W02")
			}
			anchors := []string{"1024-41-b-2-i-B", "1024-41-b-2-i"}
			if m := regexp.MustCompile(`day_type_cite: ([^,]+),`).FindStringSubmatch(tc.term); m != nil {
				anchors = append(anchors, m[1])
			}
			root = corpus(t, registered(verified(t, body, anchors...)))
			if tc.text == "" {
				check(t, root, corpusFlags, 0)
			} else {
				check(t, root, corpusFlags, 1, rp("C6 values", id1)+"deadline: "+tc.text)
			}
		})
	}
}

func TestNumbersReadInAQuote(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want []int
	}{
		{"within 5 days", []int{5}},
		{"the 47th day", []int{47}},
		{"a 120-day period", []int{120}},
		{"147 days", []int{147}},
		{"paragraph (b)(2) of this section", nil},
		{"under (2) and 2", []int{2}},
		{"(12)", nil},
		{"forty-seven days", []int{47}},
		{"Forty five days", []int{45}},
		{"seventeen days", []int{17}},
		{"one hundred twenty days", []int{120}},
		{"two thousand five", []int{2005}},
		{"seven or ten", []int{7, 10}},
		{"someone tendered", nil},
	} {
		got := numbers(tc.q)
		if !slices.Equal(got, tc.want) {
			t.Errorf("numbers(%q) = %v, want %v", tc.q, got, tc.want)
		}
	}
}

func TestLeadIns(t *testing.T) {
	action := "action:\n  summary: test action\n  cite: 1024-41-b-2-i-B\n  text: \"Notify the borrower in writing within 5 days\"\n"
	without := obligation(id1, action)
	with := obligation(id1, action+trigger41)
	// 1024-41-b-2-i-B-interp-1 is a comment on an anchor under a
	// conditional lead-in: the comment's own ancestors are judged, not its
	// paragraph's.
	t.Run("staged", func(t *testing.T) {
		check(t, corpus(t, stagedFiles(proposal(with))), stagingFlags, 0)
		check(t, corpus(t, stagedFiles(proposal(without))), stagingFlags, 1, sp("C6 lead-ins", id1)+"action.cite[0]: L01")
	})
	t.Run("registry", func(t *testing.T) {
		check(t, corpus(t, registered(verified(t, with, "1024-41-b-2-i-B", "1024-41-b-2-i"))), corpusFlags, 0)
		check(t, corpus(t, registered(verified(t, without, "1024-41-b-2-i-B"))), corpusFlags, 1,
			rp("C6 lead-ins", id1)+"action.cite[0]: cites an anchor under a conditional lead-in the record doesn't cite")
	})
	// No committed anchor is under two conditional lead-ins, so this L0 is
	// the committed one with invented text: (c)(3)(i)(D) made conditional
	// ("if applicable"), over (D)(1), whose other conditional ancestor is
	// (c)(3)(i). Citing (D)(1) alone is one L01 line, not one per lead-in.
	t.Run("an anchor under two uncited conditional lead-ins is one line", func(t *testing.T) {
		const d1 = "1024-41-c-3-i-D-1"
		root := corpus(t, stagedFiles(proposal(obligation(id1,
			"action:\n  summary: test action\n  cite: "+d1+"\n  text: \"the servicer has not made the first notice or filing\"\n"))))
		rewriteRaw(t, root, src41, "and, as applicable, either:", "and, if applicable, either:")
		if r, err := table(root).Index().Resolve(d1); err != nil || len(r.LeadIns) != 2 {
			t.Fatalf("Resolve(%s) = %v, %v; want two lead-ins", d1, r.LeadIns, err)
		}
		check(t, root, stagingFlags, 1, sp("C6 lead-ins", id1)+"action.cite[0]: L01")
	})
}

// rewriteRaw replaces from with to in source s's raw XML under root, as
// invented text, and derives its stored files again (regcorpus parse's
// anchors.Write), so the source passes its stored check.
func rewriteRaw(t *testing.T, root string, s l0.Source, from, to string) {
	t.Helper()
	m, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(s.MetaPath())))
	if err != nil {
		t.Fatal(err)
	}
	date := regexp.MustCompile(`(?m)^source_version_date: "([0-9-]+)"$`).FindSubmatch(m)
	if date == nil {
		t.Fatal("no source_version_date")
	}
	p := filepath.Join(root, filepath.FromSlash(s.RawPath(meta.Date(date[1]))))
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(raw), from, to, 1)
	if edited == string(raw) {
		t.Fatalf("%q is not in %s", from, p)
	}
	m = regexp.MustCompile(`(?m)^sha256_raw: "[0-9a-f]{64}"$`).ReplaceAll(m, []byte(`sha256_raw: "`+l0.SHA256Hex([]byte(edited))+`"`))
	write(t, root, map[string]string{s.RawPath(meta.Date(date[1])): edited, s.MetaPath(): string(m)})
	if _, err := anchors.Write(root, s); err != nil {
		t.Fatal(err)
	}
}

func TestHashesOnRecords(t *testing.T) {
	body := obligation(id1, action30+trigger41)
	good := verified(t, body, "1024-30-d", "1024-41-b-2-i")
	stale := strings.Replace(good, gateHash, strings.Repeat("0", 64), 1)
	missing := verified(t, body, "1024-41-b-2-i")
	extra := verified(t, body, "1024-30-d", "1024-41-b-2-i", "1024-41-a")
	for _, tc := range []struct {
		name, body string
		lines      []string
	}{
		{"every cited anchor has its sha256", good, nil},
		{"a stale entry", stale, []string{rp("C6 hashes", id1) + "action.cite[0]: its source_hashes entry is not the anchor's sha256 (its text changed since verification)"}},
		{"a missing entry", missing, []string{rp("C6 hashes", id1) + "action.cite[0]: no verification.source_hashes entry for this anchor"}},
		{"an entry for an anchor not cited", extra, []string{rp("C6 hashes", id1) + "verification.source_hashes: source_hashes holds an entry for an anchor the record doesn't cite"}},
		{"two entries for anchors not cited are one line", verified(t, body, "1024-30-d", "1024-41-b-2-i", "1024-41-a", "1024-41-d"),
			[]string{rp("C6 hashes", id1) + "verification.source_hashes: source_hashes holds an entry for an anchor the record doesn't cite"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := 1
			if tc.lines == nil {
				code = 0
			}
			check(t, corpus(t, registered(tc.body)), corpusFlags, code, tc.lines...)
		})
	}
}

// gateHash is 1024-30-d's sha256, which the gate fixture records.
const gateHash = "c9c17c1f9c30b4c9c77c4d9987524a25a84c7ee40d0294d4d093cb82bbffc073"

func TestL0Refusals(t *testing.T) {
	t.Run("no sources/: one H04 line per source, at its directory", func(t *testing.T) {
		root := corpus(t, nil)
		if err := os.RemoveAll(filepath.Join(root, "sources")); err != nil {
			t.Fatal(err)
		}
		var wantLines []string
		for _, r := range table(root).Index().Refused() {
			wantLines = append(wantLines, "C6 hashes: "+r.Dir+": an L0 source refuses (the refusal follows, quoted as regcorpus text prints it): "+strconv.Quote(r.Err.Error()))
		}
		if len(wantLines) < 4 {
			t.Fatalf("refusals %v; want one per source", wantLines)
		}
		slices.Sort(wantLines)
		for _, flags := range [][]string{corpusFlags, stagingFlags} {
			check(t, root, flags, 1, wantLines...)
		}
	})
	t.Run("an edited tree.json refuses its source", func(t *testing.T) {
		root := corpus(t, nil)
		p := filepath.Join(root, "sources", "ecfr", "title-12", "1024.30", "text.md")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		write(t, root, map[string]string{"sources/ecfr/title-12/1024.30/text.md": string(b) + "x\n"})
		code, got := lines(t, "--corpus", "--root", root)
		if code != 1 || len(got) != 1 || !strings.HasPrefix(got[0], "C6 hashes: sources/ecfr/title-12/1024.30: an L0 source refuses") {
			t.Fatalf("exit %d, lines %q; want one H04 line for 1024.30", code, got)
		}
	})
	t.Run("a tree's sources/ is read as committed", func(t *testing.T) {
		root := repo(t, logged())
		write(t, root, map[string]string{"sources/ecfr/title-12/1024.30/text.md": "edited\n"})
		check(t, root, []string{"--corpus", "--tree", "HEAD"}, 0)
	})
	// l0 reads a source's raw/ unfiltered: an entry there that isn't a
	// regular file, of any such kind a tree holds, refuses the source,
	// copied as a dangling symlink and never followed.
	for _, tc := range []struct{ kind, mode string }{{"symlink", "120000"}, {"gitlink", "160000"}} {
		t.Run("a "+tc.kind+" in a tree's raw/ refuses its source", func(t *testing.T) {
			root := repo(t, nil)
			oid := gitT(t, root, "hash-object", "-w", "go.mod")
			if tc.kind == "gitlink" {
				oid = gitT(t, root, "rev-parse", "HEAD")
			}
			gitT(t, root, "update-index", "--add", "--cacheinfo", tc.mode+","+oid+","+srcDir+"/1024.30/raw/extra")
			code, got := lines(t, "--corpus", "--root", root, "--tree", gitT(t, root, "write-tree"))
			if code != 1 || len(got) != 1 || !strings.HasPrefix(got[0], "C6 hashes: "+srcDir+"/1024.30: an L0 source refuses") {
				t.Fatalf("exit %d, lines %q; want one H04 line for 1024.30", code, got)
			}
		})
	}
	t.Run("a tree's sources/ entry the copy refuses is H05", func(t *testing.T) {
		root := repo(t, nil)
		blob := gitT(t, root, "hash-object", "-w", "go.mod")
		gitT(t, root, "update-index", "--add", "--cacheinfo", "120000,"+blob+",sources/ecfr/title-12/link")
		gitT(t, root, "update-index", "--add", "--cacheinfo", "100644,"+blob+",sources/ecfr/title-12/1024.30/Text.md")
		code, got := lines(t, "--corpus", "--root", root, "--tree", gitT(t, root, "write-tree"))
		if code != 1 {
			t.Fatalf("exit %d, lines %q", code, got)
		}
		joined := strings.Join(got, "\n")
		if !strings.Contains(joined, "C6 hashes: sources/ecfr/title-12/") {
			t.Fatalf("lines %q; want a C6 hashes line in sources/", got)
		}
		for _, l := range got {
			printable(t, l)
		}
	})
}

// On a case-insensitive filesystem, two tree entries that fold together
// can't both be copied: the second is H05, never merged into the first.
func TestTreeCopyRefusesAFoldedName(t *testing.T) {
	root := repo(t, nil)
	probe := filepath.Join(root, "Probe")
	write(t, root, map[string]string{"Probe": "x"})
	if _, err := os.Stat(filepath.Join(root, "probe")); err != nil {
		t.Skip("a case-sensitive filesystem holds both names")
	}
	os.Remove(probe)
	blob := gitT(t, root, "hash-object", "-w", "go.mod")
	gitT(t, root, "update-index", "--add", "--cacheinfo", "100644,"+blob+",sources/ecfr/title-12/1024.30/TEXT.md")
	code, got := lines(t, "--corpus", "--root", root, "--tree", gitT(t, root, "write-tree"))
	if code != 1 || !slices.ContainsFunc(got, func(l string) bool {
		return strings.HasPrefix(l, "C6 hashes: sources/ecfr/title-12/1024.30/") &&
			strings.Contains(l, "the copy of the tree's sources/ refuses this entry (the reason follows): ")
	}) {
		t.Fatalf("exit %d, lines %q; want an H05 line", code, got)
	}
}

func TestTopLevelNames(t *testing.T) {
	root := corpus(t, map[string]string{"Staging/x": "x", "SOURCES.md": "x", "café/x": "x", "notes.txt": "x"})
	for _, flags := range [][]string{corpusFlags, stagingFlags} {
		checkReaders(t, root, flags, 1,
			"C6 registry-state: Staging: "+folds,
			"C6 registry-state: café: "+nonASCII,
		)
	}
	// Each name the readers read, in another ASCII case and under full case
	// folding (ſ, long s, folds to s), committed beside the real sources/
	// (a case-folding filesystem can't hold both): G13, in every mode. A
	// Registry/ is also walked as a registry under --corpus.
	for _, n := range []string{"registry", "staging", "sources"} {
		for _, v := range []string{strings.ToUpper(n[:1]) + n[1:], strings.Replace(n, "s", "ſ", 1)} {
			t.Run(v, func(t *testing.T) {
				root := repo(t, nil)
				blob := gitT(t, root, "hash-object", "-w", "go.mod")
				gitT(t, root, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+v+"/x")
				tree := gitT(t, root, "write-tree")
				g13 := "C6 registry-state: " + v + ": " + folds
				if isRegistry(v) {
					check(t, root, []string{"--corpus", "--tree", tree}, 1, g13, "C6 registry-state: "+v+"/x: "+layout)
				} else {
					check(t, root, []string{"--corpus", "--tree", tree}, 1, g13)
				}
				check(t, root, []string{"--staging", "--tree", tree}, 1, g13)
			})
		}
	}
}

func TestStagingStructure(t *testing.T) {
	good := proposal(obligation(id1, action30))
	textVerified := strings.Replace(good, "level: fetched", "level: text-verified", 1)
	reviewed := good + "  by: tester\n"
	badLevel := strings.Replace(good, "level: fetched", "level: approved", 1)
	for _, tc := range []struct {
		name  string
		files map[string]string
		lines []string
	}{
		{name: "a proposal at fetched", files: stagedFiles(good)},
		{name: "a .gitkeep", files: merge(stagedFiles(good), map[string]string{"staging/.gitkeep": ""})},
		{name: "another file", files: map[string]string{"staging/notes.txt": "x"},
			lines: []string{"C6 registry-state: staging: notes.txt: Z01"}},
		{name: "a name a line can't print", files: map[string]string{"staging/a b.yaml": "x"},
			lines: []string{"C6 registry-state: staging: <entry 1>: Z01"}},
		{name: "a lowercase id or .yml", files: map[string]string{"staging/rx-41-test-01.yaml": good, "staging/RX-41-TEST-01.yml": good},
			lines: []string{"C6 registry-state: staging: RX-41-TEST-01.yml: Z01", "C6 registry-state: staging: rx-41-test-01.yaml: Z01"}},
		{name: "a directory", files: map[string]string{"staging/RX-41-TEST-03.yaml/x": "x"},
			lines: []string{"C6 registry-state: staging: RX-41-TEST-03.yaml: Z01"}},
		{name: "a .gitkeep directory", files: map[string]string{"staging/.gitkeep/x": "x"},
			lines: []string{"C6 registry-state: staging: .gitkeep: Z02"}},
		{name: "staging as a file", files: map[string]string{"staging": "x"},
			lines: []string{"C6 registry-state: staging: <document>: G14"}},
		{name: "a proposal at text-verified", files: stagedFiles(textVerified),
			lines: []string{sp("C6 registry-state", id1) + "verification: W04"}},
		{name: "a proposal at fetched with a review field", files: stagedFiles(reviewed),
			lines: []string{sp("C6 registry-state", id1) + "verification: W04"}},
		{name: "a proposal at no level", files: stagedFiles(badLevel),
			lines: []string{sp("C6 registry-state", id1) + "verification: W04"}},
		{name: "an id that isn't the file's name", files: map[string]string{"staging/RX-41-TEST-02.yaml": good},
			lines: []string{sp("C6 references", id2) + "id: X05"}},
		{name: "a proposal a rejected verify.log line has decided",
			files: merge(stagedFiles(good), map[string]string{"registry/verify.log": logLine(id1, "")}),
			lines: []string{sp("C6 registry-state", id1) + "<document>: G16"}},
		{name: "a proposal an accepted verify.log line has decided",
			files: merge(stagedFiles(good), map[string]string{"registry/verify.log": logLine(id1, sum("accepted"))}),
			lines: []string{sp("C6 registry-state", id1) + "<document>: G16"}},
		{name: "a proposal two verify.log lines have decided is one line",
			files: merge(stagedFiles(good), map[string]string{"registry/verify.log": logLine(id1, "") + logLine(id1, sum("accepted"))}),
			lines: []string{sp("C6 registry-state", id1) + "<document>: G16"}},
		{name: "a proposal's next rev isn't decided",
			files: merge(stagedFiles(strings.Replace(good, "rev: 1", "rev: 2", 1)), map[string]string{"registry/verify.log": logLine(id1, "")})},
		{name: "a schema problem prints its code at its closed path", files: stagedFiles(good + "bogus: Qzxwv\n"),
			lines: []string{sp("C6 schema", id1) + "<key 11>: S11"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpus(t, tc.files)
			code := 1
			if tc.lines == nil {
				code = 0
			}
			for _, flags := range [][]string{corpusFlags, stagingFlags} {
				checkReaders(t, root, flags, code, tc.lines...)
			}
		})
	}
}

func TestStagingSymlinkIsNotFollowed(t *testing.T) {
	elsewhere := t.TempDir()
	write(t, elsewhere, map[string]string{"notes.txt": "x"})
	root := corpus(t, nil)
	mklink(t, elsewhere, filepath.Join(root, "staging"))
	for _, flags := range [][]string{corpusFlags, stagingFlags} {
		checkReaders(t, root, flags, 1, "C6 registry-state: staging: <document>: G14")
	}
}

func TestUnreadableProposal(t *testing.T) {
	root := corpus(t, stagedFiles(proposal(obligation(id1, action30))))
	f := filepath.Join(root, "staging", id1+".yaml")
	if err := os.Chmod(f, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(f, 0o644) })
	if _, err := os.ReadFile(f); err == nil {
		t.Skip("running with privileges that read a mode-0 file")
	}
	check(t, root, stagingFlags, 1, sp("C6 registry-state", id1)+"<document>: G15")
}

// --corpus judges a proposal's structure only; --staging its content too,
// and nothing on registry/ but its real directories.
func TestModesSplitTheRules(t *testing.T) {
	noPrompt := strings.Replace(proposal(obligation(id1, action30+"trigger: {cite: 1024-41-b-2-i, text: \"not in the text at all\"}\n")), "prompt_version: manual\n", "", 1)
	files := merge(stagedFiles(noPrompt), map[string]string{"registry/records/RX-41-TEST-05.yaml": recordAs("RX-41-TEST-05")})
	root := corpus(t, files)
	check(t, root, corpusFlags, 1, "C6 registry-state: registry/records/RX-41-TEST-05.yaml: no matching verify.log line (registry/verify.log is missing)")
	check(t, root, stagingFlags, 1,
		sp("C6 quotes", id1)+"trigger.text: Q06",
		sp("C6 registry-state", id1)+"prompt_version: G03")

	t.Run("registry/ and records/ are real directories under --staging", func(t *testing.T) {
		root := corpus(t, map[string]string{"registry/records": "x"})
		check(t, root, stagingFlags, 1, "C6 registry-state: registry/records: "+needsDir)
		root = corpus(t, nil)
		mklink(t, t.TempDir(), filepath.Join(root, "registry"))
		check(t, root, stagingFlags, 1, "C6 registry-state: registry: is a symlink; registry/ holds only regular files")
	})
}

func TestReferences(t *testing.T) {
	obl := func(id string) string { return obligation(id, action30) }
	superseded := func(id, by string) string {
		s := strings.Replace(obl(id), "status: active\n", "status: superseded\n", 1)
		if by != "" {
			s += "superseded_by: [" + by + "]\n"
		}
		return s
	}
	t.Run("registry", func(t *testing.T) {
		v := func(body string) string { return verified(t, body, "1024-30-d") }
		for _, tc := range []struct {
			name   string
			bodies []string
			lines  []string
		}{
			{"an anchor rule applying to an obligation", []string{v(obl(id1)), v(anchorRule(id9, id1))}, nil},
			{"applies_to names no record", []string{v(anchorRule(id9, id1))},
				[]string{rp("C6 references", id9) + "applies_to[0]: applies_to names no record in registry/"}},
			{"applies_to names an anchor rule", []string{v(anchorRule("RX-41-TEST-08", id1)), v(obl(id1)), v(anchorRule(id9, id1, "RX-41-TEST-08"))},
				[]string{rp("C6 references", id9) + "applies_to[1]: applies_to names an anchor rule"}},
			{"superseded_by names no record", []string{v(superseded(id1, id2))},
				[]string{rp("C6 references", id1) + "superseded_by[0]: superseded_by names no record in registry/"}},
			{"superseded with no superseded_by", []string{v(superseded(id1, ""))},
				[]string{rp("C6 references", id1) + "superseded_by: superseded with no superseded_by"}},
			{"superseded by a record", []string{v(superseded(id1, id2)), v(obl(id2))}, nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				code := 1
				if tc.lines == nil {
					code = 0
				}
				check(t, corpus(t, registered(tc.bodies...)), corpusFlags, code, tc.lines...)
			})
		}
		t.Run("id is not the file's name", func(t *testing.T) {
			body := v(obl(id1))
			files := map[string]string{"registry/records/RX-41-TEST-02.yaml": body, "registry/verify.log": logLine(id2, sum(body))}
			check(t, corpus(t, files), corpusFlags, 1, rp("C6 references", id2)+"id: id is not the file's name")
		})
		// A registry record names registry records only: each reference to a
		// record only staging/ holds names none.
		for _, tc := range []struct{ name, body, line string }{
			{"applies_to", anchorRule(id9, id2), rp("C6 references", id9) + "applies_to[0]: applies_to names no record in registry/"},
			{"superseded_by", superseded(id9, id2), rp("C6 references", id9) + "superseded_by[0]: superseded_by names no record in registry/"},
		} {
			t.Run(tc.name+" names a record only staging/ holds", func(t *testing.T) {
				files := merge(registered(v(tc.body)), stagedFiles(proposal(obl(id2))))
				check(t, corpus(t, files), corpusFlags, 1, tc.line)
			})
		}
	})
	t.Run("staged", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			registry []string
			staged   []string
			lines    []string
		}{
			{"applies_to a staged obligation", nil, []string{proposal(obl(id1)), proposal(anchorRule(id9, id1))}, nil},
			{"applies_to a registry obligation", []string{verified(t, obl(id1), "1024-30-d")}, []string{proposal(anchorRule(id9, id1))}, nil},
			{"applies_to names no record", nil, []string{proposal(anchorRule(id9, id1))},
				[]string{sp("C6 references", id9) + "applies_to[0]: W03"}},
			{"applies_to names an anchor rule", nil, []string{proposal(anchorRule("RX-41-TEST-08", id1)), proposal(obl(id1)), proposal(anchorRule(id9, "RX-41-TEST-08"))},
				[]string{sp("C6 references", id9) + "applies_to[0]: W03"}},
			{"superseded_by names no record", nil, []string{proposal(superseded(id1, id2))},
				[]string{sp("C6 references", id1) + "superseded_by[0]: X03"}},
			{"superseded with no superseded_by", nil, []string{proposal(superseded(id1, ""))},
				[]string{sp("C6 schema", id1) + "<document>: W01"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				code := 1
				if tc.lines == nil {
					code = 0
				}
				files := stagedFiles(tc.staged...)
				if tc.registry != nil {
					files = merge(files, registered(tc.registry...))
				}
				check(t, corpus(t, files), stagingFlags, code, tc.lines...)
			})
		}
	})
}

func TestInventoryReferences(t *testing.T) {
	root := corpus(t, map[string]string{
		"registry/inventory/1024.41.yaml": "1024-41-a: {}\n1024-41-zz: {}\n1024-30-d: {}\n",
		"registry/inventory/1024.30.yaml": emptyInv,
	})
	check(t, root, corpusFlags, 1,
		"C6 references: registry/inventory/1024.30.yaml: an inventory file of no inventoried section",
		"C6 references: registry/inventory/1024.41.yaml: 1024-41-zz: names no operative anchor of its section",
		"C6 references: registry/inventory/1024.41.yaml: 1024-30-d: names no operative anchor of its section",
	)
	root = corpus(t, map[string]string{"registry/inventory/1024.41.yaml": "1024-41-a: {reviewed: {by: Test Person}}\n"})
	check(t, root, corpusFlags, 1, "C6 schema: registry/inventory/1024.41.yaml: line 1, column 23: [0].reviewed.on: required")
}

func TestDuplicates(t *testing.T) {
	a := proposal(obligation(id1, action30))
	b := proposal(obligation(id2, strings.Replace(action30, "test action", "another summary", 1)))
	spaced := proposal(obligation(id2, strings.Replace(action30, "confirmed successor", "confirmed  successor", 1)))
	other := proposal(obligation(id2, "action:\n  summary: test action\n  cite: 1024-30-d\n  text: \"successor in interest shall be considered a borrower\"\n"))
	// The same quote under another cite set: a group is cite and quote both.
	const quoteC1 = "if a servicer receives a complete loss mitigation application"
	onC1 := func(id, cite string) string {
		return proposal(obligation(id, "action:\n  summary: test action\n  cite: "+cite+"\n  text: \""+quoteC1+"\"\n"))
	}
	pair := []string{sp("C6 duplicates", id1) + "action: D01", sp("C6 duplicates", id2) + "action: D01"}
	for _, tc := range []struct {
		name   string
		bodies []string
		lines  []string
	}{
		{"the same cite and quote", []string{a, b}, pair},
		{"the same cite and a quote that normalizes the same", []string{a, spaced}, pair},
		{"the same cite and another quote", []string{a, other}, nil},
		{"the same quote and another cite", []string{onC1(id1, "1024-41-c-1"), onC1(id2, "[1024-41-c-1, 1024-41-c-1-i]")}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := 1
			if tc.lines == nil {
				code = 0
			}
			root := corpus(t, stagedFiles(tc.bodies...))
			checkReaders(t, root, stagingFlags, code, tc.lines...)
			check(t, root, corpusFlags, 0) // --corpus doesn't judge duplicates
		})
	}
}

// A proposal's schema problems print as staged codes, which name no
// value; a fine code a coarse code takes prints the coarse one, at its
// place.
func TestStagedSchemaLines(t *testing.T) {
	base := obligation(id1, action30)
	for _, tc := range []struct {
		name, body string
		lines      []string
	}{
		{"a key of another kind", proposal(base + "effect: {summary: x, cite: 1024-30-d, text: \"" + quote30d + "\"}\n"),
			[]string{sp("C6 schema", id1) + "<document>: W01"}},
		{"a deadline row missing a key qualitative may omit", proposal(deadline41(id1, strings.Replace(goodTerm, "bound: ceiling, ", "", 1))),
			[]string{sp("C6 schema", id1) + "deadline: W01"}},
		{"a deadline row's unknown enum word", proposal(deadline41(id1, strings.Replace(goodTerm, "direction: after", "direction: sideways", 1))),
			[]string{sp("C6 schema", id1) + "deadline.direction: E06"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check(t, corpus(t, stagedFiles(tc.body)), stagingFlags, 1, tc.lines...)
		})
	}
}

// table is the shape check.Main takes.
var _ func(string) lookup.Corpus = table

// A compound deadline's parts are each a term: values judges each at its
// path.
func TestValuesInACompoundPart(t *testing.T) {
	compound := func(second string) string {
		return proposal(deadline41(id1, "{combine: earliest_of, cite: 1024-41-b-2-i-B, text: \""+quoteB2iB+"\", parts: ["+goodTerm+", "+second+"]}"))
	}
	check(t, corpus(t, stagedFiles(compound(goodTerm))), stagingFlags, 0)
	check(t, corpus(t, stagedFiles(compound(strings.Replace(goodTerm, "amount: 5", "amount: 6", 1)))), stagingFlags, 1,
		sp("C6 values", id1)+"deadline.parts[1]: W02")
}

// A calendar term's day_type_cite is cited for hashes: it needs its entry,
// at its own path.
func TestHashesOnADayTypeCite(t *testing.T) {
	term := strings.Replace(goodTerm, "day_type: excluding_weekends_holidays", "day_type: calendar, day_type_cite: 1024-31-day", 1)
	body := deadline41(id1, term)
	check(t, corpus(t, registered(verified(t, body, "1024-41-b-2-i-B", "1024-41-b-2-i", "1024-31-day"))), corpusFlags, 0)
	check(t, corpus(t, registered(verified(t, body, "1024-41-b-2-i-B", "1024-41-b-2-i"))), corpusFlags, 1,
		rp("C6 hashes", id1)+"deadline.day_type_cite: no verification.source_hashes entry for this anchor")
}

// Duplicates group by the action's cite set, in any order written: a group
// of three is three lines.
func TestDuplicatesByCiteSet(t *testing.T) {
	act := func(id, cite string) string {
		return proposal(obligation(id, "action:\n  summary: test action\n  cite: "+cite+"\n  text: \"a servicer shall: (i) Evaluate the borrower\"\n"))
	}
	files := stagedFiles(act(id1, "[1024-41-c-1, 1024-41-c-1-i]"), act(id2, "[1024-41-c-1-i, 1024-41-c-1]"), act("RX-41-TEST-03", "[1024-41-c-1, 1024-41-c-1-i]"))
	check(t, corpus(t, files), stagingFlags, 1,
		sp("C6 duplicates", id1)+"action: D01", sp("C6 duplicates", id2)+"action: D01", sp("C6 duplicates", "RX-41-TEST-03")+"action: D01")
}
