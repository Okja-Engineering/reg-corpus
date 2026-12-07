// Tests for check's problem table and the closed form (ADR 0021, "Problem
// codes" and decision 4): the table is ADR 0021's Q, V, L, H, G, X, D, K
// and T rows both ways; each fine code's staged code is its ADR column; a
// coarse code's members span two or more enum-value conditions and print
// one triple; every line about a staged file is closed and leaks nothing;
// the gate fixture passes; and the gate tests' sabotage target exists.
package check

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// adrTables reads ADR 0021's problem table (code: text, condition, staged
// code; backticks removed; ranges left out) and its staged-codes table
// (code: rule, text, members).
func adrTables(t *testing.T) (map[string][3]string, map[string][3]string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "adr", "0021-c6-runs-one-rule-table.md"))
	if err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile(`^[A-Z][0-9]{2}$`)
	rows, coarse := map[string][3]string{}, map[string][3]string{}
	for _, l := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(l, "| ") || !strings.HasSuffix(l, " |") {
			continue
		}
		cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(l, "| "), " |"), " | ")
		for i := range cells {
			cells[i] = strings.ReplaceAll(cells[i], "`", "")
		}
		switch {
		case len(cells) == 4 && code.MatchString(cells[0]):
			if _, dup := rows[cells[0]]; dup {
				t.Fatalf("ADR 0021 lists %s twice", cells[0])
			}
			rows[cells[0]] = [3]string{cells[1], cells[2], cells[3]}
		case len(cells) == 5 && strings.HasPrefix(cells[0], "W"):
			coarse[cells[0]] = [3]string{cells[1], cells[2], cells[3]}
		}
	}
	if len(rows) == 0 || len(coarse) == 0 {
		t.Fatal("ADR 0021's tables were not read")
	}
	return rows, coarse
}

// checkPrefixes are the codes check's table declares: since plan step 16
// (ADR 0023), C6 extraction's U and M too.
const checkPrefixes = "QVLHGXDKTUM"

func TestCodeTableIsADR0021s(t *testing.T) {
	rows, _ := adrTables(t)
	want := map[string]string{}
	for c, r := range rows {
		if strings.ContainsAny(c[:1], checkPrefixes) {
			want[c] = r[0]
		}
	}
	got := map[string]string{}
	for _, i := range issues {
		if _, dup := got[i.code]; dup {
			t.Errorf("the table declares %s twice", i.code)
		}
		got[i.code] = i.text
		if i.rule == "" || !strings.HasPrefix(i.rule, "C6 ") {
			t.Errorf("%s: rule %q", i.code, i.rule)
		}
	}
	for c, text := range want {
		switch g, ok := got[c]; {
		case !ok:
			t.Errorf("%s is in ADR 0021 but not in the table", c)
		case g != text:
			t.Errorf("%s: ADR %q, table %q", c, text, g)
		}
	}
	for c := range got {
		if _, ok := want[c]; !ok {
			t.Errorf("%s is in the table but not in ADR 0021", c)
		}
	}
	if len(got) != len(want) {
		t.Errorf("the table has %d rows, ADR 0021 %d", len(got), len(want))
	}
	if kRefusedRv.code != kRefused.code || kRefusedRv.text != kRefused.text || kRefusedRv.rule != ruleReviewed {
		t.Errorf("K05 under C6 reviewed is %+v", kRefusedRv)
	}
}

// TestText (plan step 16; ADR 0023): Text gives each code's text, check's
// own (fine and coarse) and internal/registry's, so a writer can print a
// closed line with the rule it breaks; nothing for an unknown code.
func TestText(t *testing.T) {
	for _, i := range issues {
		if got, ok := Text(i.code); !ok || got != i.text {
			t.Errorf("Text(%s) = %q, %v", i.code, got, ok)
		}
	}
	for _, c := range coarses {
		if got, ok := Text(c.code); !ok || got != c.text {
			t.Errorf("Text(%s) = %q, %v", c.code, got, ok)
		}
	}
	rows, _ := adrTables(t) // registry's rows: its own sync test holds them to its table
	words := regexp.MustCompile(`^not one of the [a-z_.]+ words$`)
	for c, r := range rows {
		if strings.ContainsAny(c[:1], checkPrefixes) {
			continue
		}
		got, ok := Text(c)
		if words.MatchString(r[0]) && ok && strings.HasPrefix(got, "not one of ") {
			continue // registry spells out "the <field> words"
		}
		if !ok || got != r[0] {
			t.Errorf("Text(%s) = %q, %v; ADR %q", c, got, ok, r[0])
		}
	}
	if got, ok := Text("Y01"); ok || got != "" {
		t.Errorf("Text(Y01) = %q, %v", got, ok)
	}
}

func TestNoCodeReadsAsARequirement(t *testing.T) {
	for _, i := range issues {
		if strings.HasPrefix(i.code, "R") || strings.HasPrefix(i.code, "C") {
			t.Errorf("code %s", i.code)
		}
	}
	for _, c := range coarses {
		if strings.HasPrefix(c.code, "R") || strings.HasPrefix(c.code, "C") {
			t.Errorf("code %s", c.code)
		}
	}
}

// Every row's staged code is what staged() prints; the coarse codes are
// ADR 0021's, rule, text and members.
func TestStagedCodesAreADR0021s(t *testing.T) {
	rows, coarse := adrTables(t)
	for c, r := range rows {
		if r[2] == "n/a" {
			continue
		}
		if got, _, _ := staged(c, "", "x"); got != r[2] {
			t.Errorf("%s: staged %s, ADR %s", c, got, r[2])
		}
	}
	if len(coarses) != len(coarse) {
		t.Errorf("%d coarse codes, ADR %d", len(coarses), len(coarse))
	}
	for _, c := range coarses {
		a, ok := coarse[c.code]
		if !ok {
			t.Errorf("%s is not in ADR 0021", c.code)
			continue
		}
		if c.rule != a[0] || c.text != a[1] || strings.Join(c.members, ", ") != a[2] {
			t.Errorf("%s: %q %q %q, ADR %q", c.code, c.rule, c.text, c.members, a)
		}
	}
}

// The coarse-code test (Round 4 F1): a fine code prints as itself only
// when its condition names no enum value; else as a W code whose members'
// conditions name two or more enum values.
func TestCoarseCodesSpanTwoOrMoreValues(t *testing.T) {
	rows, _ := adrTables(t)
	for c, r := range rows {
		cond, st := r[1], r[2]
		switch {
		case st == "n/a":
		case st == c:
			if cond != "—" && !strings.HasPrefix(cond, "— ") {
				t.Errorf("%s prints as itself, conditioned on %q", c, cond)
			}
		case strings.HasPrefix(st, "W"):
			conds := map[string]bool{}
			for m, mr := range rows {
				if mr[2] == st {
					if mr[1] == "—" {
						t.Errorf("%s is a member of %s with no condition", m, st)
					}
					conds[mr[1]] = true
				}
			}
			if len(conds) < 2 {
				t.Errorf("%s's members name %d conditions: %v", st, len(conds), conds)
			}
		default:
			t.Errorf("%s prints as %s", c, st)
		}
	}
}

// The triple test: records that differ in one enum value, each making a
// member's condition true, print the same rule, path and staged code.
func TestCoarseCodesPrintOneTriple(t *testing.T) {
	base := proposal(obligation(id1, action30))
	term := func(from, to string) string {
		return proposal(deadline41(id1, strings.Replace(goodTerm, from, to, 1)))
	}
	for _, tc := range []struct {
		name   string
		line   string
		bodies []string
		extra  map[string]string
	}{
		{"W01: a key a value needs or forbids", sp("C6 schema", id1) + "deadline: W01", []string{
			term("amount: 5, ", ""),                                  // S46: excluding_weekends_holidays needs it
			term("bound: ceiling, ", "day_type_cite: 1024-31-day, "), // S40, and S46
			term("direction: after, ", ""),                           // S46 again, another key
		}, nil},
		{"W01: kind and status", sp("C6 schema", id1) + "<document>: W01", []string{
			proposal(obligation(id1, action30) + "applies_to: [RX-41-TEST-02]\n"),                            // S12
			proposal(strings.Replace(obligation(id1, action30), "kind: obligation", "kind: anchor_rule", 1)), // S13, S45
			proposal(obligation(id1, action30) + "superseded_by: [RX-41-TEST-02]\n"),                         // S36
		}, map[string]string{"staging/RX-41-TEST-02.yaml": proposal(obligation(id2, strings.Replace(action30, "test action", "other", 1)+"trigger: {cite: 1024-41-b-2-i, text: \""+quoteB2i+"\"}\n"))}},
		{"W02: each day type failing its V rule", sp("C6 values", id1) + "deadline: W02", []string{
			term("amount: 5", "amount: 6"),
			term(quoteB2iB, "Notify the borrower in writing within 5 days"),
			term("day_type: excluding_weekends_holidays", "day_type: calendar, day_type_cite: 1024-30-d"),
			term("day_type: excluding_weekends_holidays", "day_type: qualitative"),
		}, nil},
		{"W04: a level or verification field", sp("C6 registry-state", id1) + "verification: W04", []string{
			strings.Replace(base, "level: fetched", "level: text-verified", 1),
			strings.Replace(base, "level: fetched", "level: approved", 1),
			base + "  by: tester\n",
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, b := range tc.bodies {
				root := corpus(t, merge(stagedFiles(b), tc.extra))
				_, got := lines(t, "--staging", "--root", root)
				if !slices.Contains(got, tc.line) {
					t.Errorf("%s\nprints %q; want %q among them", b, got, tc.line)
				}
				for _, l := range got {
					if strings.HasPrefix(l, strings.SplitN(tc.line, ": ", 2)[0]) && strings.Contains(l, "staging/"+id1) &&
						l != tc.line && strings.HasSuffix(tc.line, regexp.MustCompile(`W0[0-9]$`).FindString(l)) {
						t.Errorf("%s\nprints %q beside %q", b, l, tc.line)
					}
				}
			}
		})
	}
	t.Run("W03: applies_to to nothing and to an anchor rule", func(t *testing.T) {
		line := sp("C6 references", id9) + "applies_to[0]: W03"
		for _, files := range []map[string]string{
			stagedFiles(proposal(anchorRule(id9, id1))),
			stagedFiles(proposal(anchorRule(id9, "RX-41-TEST-08")), proposal(anchorRule("RX-41-TEST-08", id9))),
		} {
			_, got := lines(t, "--staging", "--root", corpus(t, files))
			if !slices.Contains(got, line) {
				t.Errorf("prints %q; want %q", got, line)
			}
		}
	})
}

// A registry record's lines keep the fine codes' texts.
func TestRegistryLinesKeepFineTexts(t *testing.T) {
	body := verified(t, strings.Replace(obligation(id1, action30), "status: active", "status: superseded", 1), "1024-30-d")
	check(t, corpus(t, registered(body)), corpusFlags, 1,
		rp("C6 references", id1)+"superseded_by: superseded with no superseded_by")
	textVerified := strings.Replace(proposal(obligation(id1, action30)), "level: fetched", "level: approved", 1)
	code, got := lines(t, "--corpus", "--root", corpus(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": textVerified, "registry/verify.log": ""}))
	if code != 1 || !slices.ContainsFunc(got, func(l string) bool {
		return strings.HasPrefix(l, "C6 schema: registry/records/RX-41-TEST-01.yaml: line ") &&
			strings.HasSuffix(l, "verification.level: not one of fetched, text-verified, second-reviewed")
	}) {
		t.Fatalf("exit %d, lines %q; want the E09 Problem.String() line", code, got)
	}
}

// The leak test (N2): a proposal seeded with a nonce in every value a
// person or model writes, failing a rule of each kind, prints no line
// holding the nonce in any case, or its amount, in either mode.
func TestNoLineLeaksAProposalsValues(t *testing.T) {
	seeded := "id: RX-41-TEST-01\nrev: 1\nprompt_version: manual\nkind: obligation\nstatus: active\n" +
		"title: Qzxwv title\nmodality: qzxwvity\nduty_holder: Qzxwv party\n" +
		"action:\n  summary: Qzxwv summary\n  cite: [1024-41-b-2-i-B, 1024-41-qzxwv]\n  text: \"QZXWV text not in the regulation\"\n" +
		"trigger:\n  cite: 1024-41-b-2-i\n  text: \"qzxwv quote\"\n" +
		"deadline: {amount: 9137, day_type: calendar, anchor_event: application_received, direction: after, bound: ceiling, " +
		"inclusive: true, cite: 1024-41-b-2-i-B, text: \"within 9137 Qzxwv days\"}\n" +
		"qzxwv_key: 1\nQzxwv Key: Qzxwv\nverification:\n  level: text-verified\n  by: Qzxwv Person\n"
	other := strings.Replace(strings.Replace(seeded, "RX-41-TEST-01", "RX-41-TEST-02", 1), "modality: qzxwvity", "modality: obligation", 1)
	other = strings.Replace(other, "qzxwv_key: 1\nQzxwv Key: Qzxwv\n", "", 1)
	rule := proposal(anchorRule(id9, "RX-41-TEST-07")) + "qzxwv_rule: Qzxwv\n"
	root := corpus(t, map[string]string{
		"staging/RX-41-TEST-01.yaml": seeded,
		"staging/RX-41-TEST-02.yaml": other,
		"staging/RX-41-TEST-09.yaml": rule,
		"registry/verify.log":        logLine(id2, ""),
	})
	for _, flags := range [][]string{corpusFlags, stagingFlags} {
		code, got := lines(t, append(flags, "--root", root)...)
		if code != 1 || len(got) < 3 {
			t.Fatalf("%q: exit %d, lines %q; want failures", flags, code, got)
		}
		for _, l := range got {
			if strings.Contains(strings.ToLower(l), "qzxwv") || strings.Contains(l, "9137") {
				t.Errorf("%q: %q leaks a seeded value", flags, l)
			}
		}
	}
}

// seen is every stdout line a test's check run printed, for TestMain's
// closed-form test.
var (
	seenMu sync.Mutex
	seen   []string
)

func noteLines(ls []string) {
	seenMu.Lock()
	defer seenMu.Unlock()
	seen = append(seen, ls...)
}

// closedForm is design 2.2's regex for a line about a staged file.
func closedForm() *regexp.Regexp {
	var names []string
	for _, n := range registry.KeyNames() {
		names = append(names, regexp.QuoteMeta(n))
	}
	seg := `(?:` + strings.Join(names, "|") + `|<key [1-9][0-9]*>)`
	return regexp.MustCompile(`^C6 (schema|quotes|values|lead-ins|hashes|registry-state|references|duplicates|extraction): ` +
		`(staging/RX-41-[A-Z][A-Z0-9]*(-[A-Z][A-Z0-9]*)*-[0-9]{2,}\.yaml: (<document>|` + seg + `(\[[0-9]+\])*(\.` + seg + `(\[[0-9]+\])*)*)` +
		`|staging: ([A-Za-z0-9._-]{1,80}|<entry [1-9][0-9]*>|<document>)): ([A-Z][0-9]{2})$`)
}

// stagedCodes is every code a staged line may print.
func stagedCodes(t *testing.T) map[string]bool {
	rows, _ := adrTables(t)
	out := map[string]bool{}
	for _, r := range rows {
		if r[2] != "n/a" {
			out[r[2]] = true
		}
	}
	return out
}

// checkClosed fails t for each line about a staged file that isn't in the
// closed form with a staged code.
func checkClosed(t *testing.T, ls []string) int {
	re, codes := closedForm(), stagedCodes(t)
	n := 0
	for _, l := range ls {
		_, rest, _ := strings.Cut(l, ": ")
		if !strings.HasPrefix(rest, "staging") || strings.HasPrefix(l, "C6 report: ") {
			continue
		}
		n++
		m := re.FindStringSubmatch(l)
		switch {
		case m == nil:
			t.Errorf("not in the closed form: %q", l)
		case !codes[m[len(m)-1]]:
			t.Errorf("%q: %s is no staged code", l, m[len(m)-1])
		}
	}
	return n
}

// The closed-form test runs over every line the other tests printed (see
// TestMain) and over these, the shapes of PR #18's problems.
func TestClosedFormHoldsOnSchemaProblems(t *testing.T) {
	base := obligation(id1, action30)
	bodies := []string{
		"",
		"x",
		"- a\n",
		"id: RX-41-TEST-01\n",
		proposal(base) + "within_thirty_days_after_receipt: 30\n",
		proposal(base) + "trigger: &a {cite: 1024-41-b-2-i, text: x}\nconditions: [*a]\n",
		proposal(base) + "trigger: !!map {cite: 1024-41-b-2-i, text: \"" + quoteB2i + "\"}\n",
		proposal(base) + "? [a]\n: b\n",
		proposal(base) + "contents: [{cite: [1024-41-a, 1024-41-a], text: \"" + quoteB2i + "\"}]\n",
		strings.Replace(proposal(base), "rev: 1", "rev: 01", 1),
		strings.Replace(proposal(base), "title: Test record", "title: \"\"", 1),
		strings.Replace(proposal(base), "duty_holder: test party", "duty_holder: ~", 1),
		proposal(base) + "release_conditions: [{cite: 1024-41-a, text: \"" + quoteB2i + "\"}]\n",
		proposal(base) + "deadline: {combine: by_condition, parts: [{when: {cite: 1024-41-b-2-i, text: x}, term: " + goodTerm + "}]}\n",
		proposal(base) + "deadline: {combine: earliest_of, parts: [{when: {cite: 1024-41-b-2-i, text: x}, term: " + goodTerm + "}, {term: " + goodTerm + "}]}\n",
		strings.Replace(proposal(base), "level: fetched", "level: fetched\n  source_hashes: {1024-30-d: abc}", 1),
		"\xef\xbb\xbf" + proposal(base),
		proposal(base) + "---\nid: x\n",
	}
	for i, b := range bodies {
		root := corpus(t, map[string]string{"staging/RX-41-TEST-01.yaml": b})
		for _, flags := range [][]string{corpusFlags, stagingFlags} {
			_, got := lines(t, append(flags, "--root", root)...)
			if checkClosed(t, got) == 0 {
				t.Errorf("body %d, %q: no staged line; want at least one (%q)", i, flags, got)
			}
		}
	}
}

// A staged violation always carries a code.
func TestStagedViolationHasACode(t *testing.T) {
	for _, i := range issues {
		v := violation(i, "staging/RX-41-TEST-01.yaml", "action", "detail")
		if v.Code == "" || v.Msg != "" || v.Detail != "" {
			t.Errorf("%s: %+v", i.code, v)
		}
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	// The closed-form test over every line the run printed: only after a
	// full run (-run narrows it to a few, perhaps none about staging/).
	if code == 0 && flag.Lookup("test.run").Value.String() == "" {
		re := closedForm()
		bad, n := 0, 0
		for _, l := range seen {
			_, rest, _ := strings.Cut(l, ": ")
			if !strings.HasPrefix(rest, "staging") || strings.HasPrefix(l, "C6 report: ") {
				continue
			}
			n++
			if !re.MatchString(l) {
				fmt.Fprintf(os.Stderr, "closed form: %q is not in it\n", l)
				bad++
			}
		}
		if n < 50 {
			fmt.Fprintf(os.Stderr, "closed form: the run printed %d lines about staging/; want the negatives' lines\n", n)
			bad++
		}
		if bad > 0 {
			code = 1
		}
	}
	os.Exit(code)
}

// The gate fixture passes C6 once logged, as the gate tests commit it.
func TestGateFixturePasses(t *testing.T) {
	check(t, corpus(t, logged()), corpusFlags, 0)
	check(t, repo(t, logged()), []string{"--corpus", "--tree", "HEAD"}, 0)
	if got := committedHash(t, "1024-30-d"); got != gateHash {
		t.Fatalf("1024-30-d's sha256 is %s; the fixture records %s", got, gateHash)
	}
}

func committedHash(t *testing.T, a string) string {
	t.Helper()
	res, err := committedIndex.Resolve(a)
	if err != nil {
		t.Fatal(err)
	}
	return res.Node.SHA256
}

// The pre-commit hook's and CI's gate tests sabotage the checker by
// editing this statement; it must stay, and be the exit's only input.
func TestSabotageTargetExists(t *testing.T) {
	b, err := os.ReadFile("check.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(regexp.MustCompile(`(?m)vs := s\.Violations\(\)$`).FindAll(b, -1)); n != 1 {
		t.Fatalf("check.go holds `vs := s.Violations()` %d times; the gate tests' sed needs it once", n)
	}
}
