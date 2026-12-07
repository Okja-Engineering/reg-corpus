// Tests for `regcorpus check` (C6, R2, R5; ADR 0021): the command contract
// (modes, exit codes 0/1/2, exact lines, stdout vs stderr), the
// working-tree and git-tree (--tree) snapshots, corpus-root validation, and
// C6 registry-state on registry/.
package check

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

const (
	p1        = "C6 registry-state: registry/records/RX-41-TEST-01.yaml: "
	unlogged  = p1 + "no matching verify.log line"
	noLogFile = p1 + "no matching verify.log line (registry/verify.log is missing)"
	onlyRX    = "registry/records/ holds only record files, each a regular file named for its record ID and .yaml (e.g. RX-41-A-01.yaml)"
	layout    = "not in the registry layout: records/RX-*.yaml, verify.log, topics.yaml, inventory/*.yaml (names are case-sensitive)"
	needsDir  = "is a regular file; the registry layout needs a directory here"
	needsFile = "is a directory; the registry layout needs a regular file here"
	nonASCII  = "top-level name is not ASCII; a checkout could fold it into registry/, staging/ or sources/"
	folds     = "top-level name folds to registry, staging or sources but isn't it"
	cantRead  = "cannot read (the error follows): "
	logP      = "C6 registry-state: registry/verify.log: "
	notLine   = "not a verification line (ID, rev, sha256, by, on, method[, verdict]; the sha256 empty only on a rejected proposal's line, of either method)"
	emptyInv  = "{}\n"
)

// logged is the gate fixture as RX-41-TEST-01 with its verify.log line.
func logged() map[string]string {
	return map[string]string{
		"registry/records/RX-41-TEST-01.yaml": gate,
		"registry/verify.log":                 logLine("RX-41-TEST-01", sum(gate)),
	}
}

func TestRegistryStateRules(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		dirs  []string
		code  int
		lines []string
	}{
		{name: "no registry passes"},
		{name: "empty records passes", dirs: []string{"registry/records"}},
		{name: "other registry files pass", files: map[string]string{
			"registry/topics.yaml": "x\n", "registry/inventory/1024.41.yaml": emptyInv}},
		{
			name:  "unlogged record fails",
			files: map[string]string{"registry/records/RX-41-TEST-01.yaml": gate, "registry/verify.log": ""},
			code:  1, lines: []string{unlogged},
		},
		{
			name:  "missing verify.log fails",
			files: map[string]string{"registry/records/RX-41-TEST-01.yaml": gate},
			code:  1, lines: []string{noLogFile},
		},
		{
			name: "sha256 mismatch fails",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log":                 logLine("RX-41-TEST-01", sum("other")),
			},
			code: 1, lines: []string{p1 + "sha256 mismatch: file is " + sum(gate) +
				"; verify.log has " + sum("other") + " for RX-41-TEST-01"},
		},
		{
			name: "every logged hash is listed on a mismatch",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log":                 logLine("RX-41-TEST-01", sum("a")) + logLine("RX-41-TEST-01", sum("b")),
			},
			code: 1, lines: []string{p1 + "sha256 mismatch: file is " + sum(gate) +
				"; verify.log has " + sum("a") + ", " + sum("b") + " for RX-41-TEST-01"},
		},
		{
			name: "line for another ID does not match",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log":                 logLine("RX-41-TEST-02", sum(gate)),
			},
			code: 1, lines: []string{unlogged},
		},
		{name: "matching line passes", files: logged()},
		{
			name: "loose spacing passes",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log": " RX-41-TEST-01 ,1,  " + sum(gate) +
					" ,tester,2026-11-21 , proposal_review  \n",
			},
		},
		{
			name: "a CRLF line is not a verification line",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log":                 strings.TrimSuffix(logLine("RX-41-TEST-01", sum(gate)), "\n") + "\r\n",
			},
			code: 1, lines: []string{unlogged, logP + "line 1: " + notLine},
		},
		{
			name: "an upper-case hash is not a verification line",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log":                 logLine("RX-41-TEST-01", strings.ToUpper(sum(gate))),
			},
			code: 1, lines: []string{unlogged, logP + "line 1: " + notLine},
		},
		{
			name: "a later line matching the current bytes passes",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log":                 logLine("RX-41-TEST-01", sum("rev 0")) + logLine("RX-41-TEST-01", sum(gate)),
			},
		},
		{
			name: "a line over 64 KiB does not stop the scan",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log":                 strings.Repeat("x", 200_000) + "\n" + logLine("RX-41-TEST-01", sum(gate)),
			},
			code: 1, lines: []string{logP + "line 1: " + notLine},
		},
		{
			name: "only lines of the grammar match; each other line is a line of its own",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log": "\n,,,,,\n,\nRX-41-TEST-01\n" +
					"RX-41-TEST-01, 1, " + sum(gate) + ", tester, 2026-11-21\n" +
					"RX-41-TEST-01, 1, " + sum(gate) + ", tester, 2026-11-21, proposal_review, extra\n" +
					"RX-41-TEST-01, 1, " + sum(gate) + "\n",
			},
			code: 1, lines: []string{unlogged,
				logP + "line 1: " + notLine, logP + "line 2: " + notLine, logP + "line 3: " + notLine,
				logP + "line 4: " + notLine, logP + "line 5: " + notLine, logP + "line 6: " + notLine,
				logP + "line 7: " + notLine},
		},
		{
			name:  "non-RX file fails",
			files: map[string]string{"registry/records/notes.txt": "x", "registry/verify.log": ""},
			code:  1, lines: []string{"C6 registry-state: registry/records/notes.txt: " + onlyRX},
		},
		{
			name: "yaml file without the RX- prefix fails",
			files: map[string]string{
				"registry/records/41-TEST-01.yaml": gate,
				"registry/verify.log":              logLine("41-TEST-01", sum(gate)),
			},
			code: 1, lines: []string{"C6 registry-state: registry/records/41-TEST-01.yaml: " + onlyRX, logP + "line 1: " + notLine},
		},
		{
			name: "RX- file with the wrong extension fails",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yml": gate,
				"registry/verify.log":                logLine("RX-41-TEST-01", sum(gate)),
			},
			code: 1, lines: []string{"C6 registry-state: registry/records/RX-41-TEST-01.yml: " + onlyRX},
		},
		{
			name:  "a directory in records fails",
			files: map[string]string{"registry/verify.log": ""},
			dirs:  []string{"registry/records/RX-41-DIR.yaml"},
			code:  1, lines: []string{"C6 registry-state: registry/records/RX-41-DIR.yaml: " + onlyRX},
		},
		{
			name: "a record under a case variant of records/ is reported, logged or not",
			files: map[string]string{
				"registry/Records/RX-41-TEST-01.yaml": gate,
				"registry/verify.log":                 logLine("RX-41-TEST-01", sum(gate)),
			},
			code: 1, lines: []string{
				"C6 registry-state: registry/Records: " + layout,
				"C6 registry-state: registry/Records/RX-41-TEST-01.yaml: " + layout,
			},
		},
		{
			name:  "a top-level name that folds to registry is the registry, its own name the top-level rule's",
			files: map[string]string{"Registry/records/RX-41-TEST-01.yaml": gate},
			code:  1, lines: []string{
				"C6 registry-state: Registry: " + folds,
				"C6 registry-state: Registry/records: " + layout,
				"C6 registry-state: Registry/records/RX-41-TEST-01.yaml: " + layout,
			},
		},
		{
			name: "files outside records/, verify.log, topics.yaml and inventory/*.yaml are reported",
			files: map[string]string{
				"registry/RX-41-TEST-01.yaml":      gate,
				"registry/notes.txt":               "x\n",
				"registry/inventory/1024.41.yml":   "x\n",
				"registry/inventory/sub/1024.yaml": "x\n",
				"registry/records/sub/RX-1.yaml":   gate,
				"registry/inventory/1024.41.yaml":  emptyInv,
				"registry/topics.yaml":             "x\n",
				"registry/verify.log":              "",
			},
			code: 1, lines: []string{
				"C6 registry-state: registry/RX-41-TEST-01.yaml: " + layout,
				"C6 registry-state: registry/inventory/1024.41.yml: " + layout,
				"C6 registry-state: registry/inventory/sub: " + layout,
				"C6 registry-state: registry/inventory/sub/1024.yaml: " + layout,
				"C6 registry-state: registry/notes.txt: " + layout,
				"C6 registry-state: registry/records/sub: " + onlyRX,
				"C6 registry-state: registry/records/sub/RX-1.yaml: " + layout,
			},
		},
		{
			name: "layout places hold only their own kind of entry",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/topics.yaml/x":              "x\n",
				"registry/inventory/1024.41.yaml/x":   "x\n",
			},
			dirs: []string{"registry/verify.log"},
			code: 1, lines: []string{
				"C6 registry-state: registry/inventory/1024.41.yaml: " + needsFile,
				"C6 registry-state: registry/inventory/1024.41.yaml/x: " + layout,
				unlogged,
				"C6 registry-state: registry/topics.yaml: " + needsFile,
				"C6 registry-state: registry/topics.yaml/x: " + layout,
				"C6 registry-state: registry/verify.log: " + needsFile,
			},
		},
		{
			name:  "records/ and inventory/ as files are reported",
			files: map[string]string{"registry/records": "x\n", "registry/inventory": "x\n"},
			code:  1, lines: []string{
				"C6 registry-state: registry/inventory: " + needsDir,
				"C6 registry-state: registry/records: " + needsDir,
			},
		},
		{
			name:  "registry as a file is reported",
			files: map[string]string{"registry": "x\n"},
			code:  1, lines: []string{"C6 registry-state: registry: " + needsDir},
		},
		{
			name: "a top-level name that isn't ASCII is reported, whatever it holds; one that folds to registry is G13",
			files: map[string]string{
				"regiﬆry/records/RX-41-TEST-01.yaml": gate, // APFS folds ﬆ to st
				"café.md":                            "x\n",
			},
			code: 1, lines: []string{
				"C6 registry-state: café.md: " + nonASCII,
				"C6 registry-state: regiﬆry: " + folds,
			},
		},
		{
			name: "a newline in a name stays on the violation's one line, quoted",
			files: map[string]string{
				"registry/records/RX-41-TEST-01\nC6 ok.yaml": gate,
				"registry/verify.log":                        "",
			},
			code: 1, lines: []string{`C6 registry-state: "registry/records/RX-41-TEST-01\nC6 ok.yaml": ` + onlyRX},
		},
		{
			name: "one line per violation, sorted by path",
			files: map[string]string{
				"registry/records/RX-41-TEST-01.yaml": gate,
				"registry/records/RX-41-TEST-02.yaml": recordAs("RX-41-TEST-02"),
				"registry/records/readme.md":          "x",
				"registry/verify.log":                 logLine("RX-41-TEST-01", sum(gate)),
			},
			code: 1, lines: []string{
				"C6 registry-state: registry/records/RX-41-TEST-02.yaml: no matching verify.log line",
				"C6 registry-state: registry/records/readme.md: " + onlyRX,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := corpus(t, tc.files)
			for _, d := range tc.dirs {
				if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(d)), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			check(t, root, corpusFlags, tc.code, tc.lines...)
		})
	}
}

// registry/ and registry/records/ of the wrong kind print one line, the
// same code in every mode: a regular file where the layout needs a
// directory is G17, which says so; a kind registry/ never holds is G12.
func TestOneConditionOneCodeInEveryMode(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func(t *testing.T, root string)
		line string
	}{
		{"registry a regular file", func(t *testing.T, root string) { write(t, root, map[string]string{"registry": "x\n"}) },
			"C6 registry-state: registry: " + needsDir},
		{"registry/records a regular file", func(t *testing.T, root string) { write(t, root, map[string]string{"registry/records": "x\n"}) },
			"C6 registry-state: registry/records: " + needsDir},
		{"registry a symlink", func(t *testing.T, root string) { mklink(t, t.TempDir(), filepath.Join(root, "registry")) },
			"C6 registry-state: registry: is a symlink; registry/ holds only regular files"},
		{"registry/records a symlink", func(t *testing.T, root string) {
			write(t, root, map[string]string{"registry/verify.log": ""})
			mklink(t, t.TempDir(), filepath.Join(root, "registry", "records"))
		}, "C6 registry-state: registry/records: is a symlink; registry/ holds only regular files"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := corpus(t, nil)
			tc.make(t, root)
			for _, flags := range [][]string{corpusFlags, stagingFlags, {"--corpus", "--complete"}} {
				_, got := lines(t, append(flags, "--root", root)...)
				var state []string
				for _, l := range got {
					if strings.HasPrefix(l, "C6 registry-state: ") {
						state = append(state, l)
					}
				}
				if len(state) != 1 || state[0] != tc.line {
					t.Errorf("%q: registry-state lines %q; want %q", flags, state, tc.line)
				}
			}
		})
	}
}

const disagrees = p1 + "the verify.log line for this file disagrees with the record's rev or verification"

// A record's matching verify.log line agrees with it on rev, by, on and
// method (G05): the line is the gate fixture's, and the record differs in
// each in turn.
func TestLogLineAgreesWithTheRecord(t *testing.T) {
	for _, tc := range []struct{ field, from, to string }{
		{"rev", "rev: 1\n", "rev: 2\n"},
		{"by", "  by: tester\n", "  by: someone else\n"},
		{"on", "  on: 2026-11-21\n", "  on: 2026-11-22\n"},
		{"method", "  method: proposal_review\n", "  method: blind_rederive\n"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			body := strings.Replace(gate, tc.from, tc.to, 1)
			if body == gate {
				t.Fatalf("%q is not in the gate fixture", tc.from)
			}
			root := corpus(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": body, "registry/verify.log": logLine(id1, sum(body))})
			check(t, root, corpusFlags, 1, disagrees)
		})
	}
}

// A record that parses is verified (G01, alone below text-verified), with
// every review field (G02) and a prompt_version (G03).
func TestRegistryRecordsAreVerified(t *testing.T) {
	fetched := strings.Replace(gate, "verification:\n  level: text-verified\n  by: tester\n  on: 2026-11-21\n  method: proposal_review\n",
		"verification:\n  level: fetched\n", 1)
	fetched = fetched[:strings.Index(fetched, "  source_hashes:")]
	noPrompt := strings.Replace(gate, "prompt_version: manual\n", "", 1)
	type tcase struct {
		name, body string
		lines      []string
	}
	cases := []tcase{
		{"below text-verified: G01, not G02 for review fields its level can't hold", fetched, []string{
			disagrees, p1 + "below text-verified; registry/ holds only verified records"}},
		{"no prompt_version", noPrompt, []string{p1 + "prompt_version: no prompt_version"}},
	}
	// Each review field missing: G02 at it, and G05 for the three the
	// verify.log line also holds.
	for _, k := range []string{"by", "on", "method", "source_hashes"} {
		body := regexp.MustCompile(`(?m)^  `+k+`:.*\n(    .*\n)*`).ReplaceAllString(gate, "")
		if body == gate {
			t.Fatalf("the gate fixture has no %s", k)
		}
		missing := p1 + "verification." + k + ": missing (incomplete verification)"
		if k == "source_hashes" {
			cases = append(cases, tcase{"no " + k, body, []string{missing}})
		} else {
			cases = append(cases, tcase{"no " + k, body, []string{disagrees, missing}})
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := corpus(t, map[string]string{
				"registry/records/RX-41-TEST-01.yaml": tc.body,
				"registry/verify.log":                 logLine("RX-41-TEST-01", sum(tc.body)),
			})
			check(t, root, corpusFlags, 1, tc.lines...)
		})
	}
}

func TestNonRegularEntriesFail(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "verify.log")
	write(t, filepath.Dir(outside), map[string]string{"verify.log": logLine("RX-41-TEST-01", sum(gate))})

	t.Run("symlinked verify.log", func(t *testing.T) {
		root := corpus(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": gate})
		mklink(t, outside, filepath.Join(root, "registry", "verify.log"))
		check(t, root, corpusFlags, 1,
			unlogged,
			"C6 registry-state: registry/verify.log: is a symlink; registry/ holds only regular files")
	})
	t.Run("symlinked record", func(t *testing.T) {
		root := corpus(t, map[string]string{"registry/verify.log": "", "registry/records/RX-41-TEST-02.yaml": recordAs("RX-41-TEST-02"), "staged.yaml": gate})
		mklink(t, filepath.Join(root, "staged.yaml"), filepath.Join(root, "registry", "records", "RX-41-TEST-01.yaml"))
		check(t, root, corpusFlags, 1, p1+"is a symlink; registry/ holds only regular files",
			"C6 registry-state: registry/records/RX-41-TEST-02.yaml: no matching verify.log line")
	})
	t.Run("dangling records symlink", func(t *testing.T) {
		root := corpus(t, map[string]string{"registry/verify.log": ""})
		mklink(t, filepath.Join(root, "nowhere"), filepath.Join(root, "registry", "records"))
		check(t, root, corpusFlags, 1, "C6 registry-state: registry/records: is a symlink; registry/ holds only regular files")
	})
	t.Run("symlinked registry", func(t *testing.T) {
		root := corpus(t, nil)
		elsewhere := corpus(t, map[string]string{"registry/verify.log": ""})
		mklink(t, filepath.Join(elsewhere, "registry"), filepath.Join(root, "registry"))
		check(t, root, corpusFlags, 1, "C6 registry-state: registry: is a symlink; registry/ holds only regular files")
	})
}

func TestUnreadableRecordNamesRuleAndFile(t *testing.T) {
	root := corpus(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": gate, "registry/verify.log": ""})
	f := filepath.Join(root, "registry", "records", "RX-41-TEST-01.yaml")
	if err := os.Chmod(f, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(f, 0o644) })
	if _, err := os.ReadFile(f); err == nil {
		t.Skip("running with privileges that read a mode-0 file")
	}
	code, got := lines(t, "--corpus", "--root", root)
	if code != 1 || len(got) != 1 || !strings.HasPrefix(got[0], p1+cantRead) {
		t.Fatalf("exit %d, stdout %q; want 1 and one %q line", code, got, p1+cantRead+"...")
	}
}

// printable fails t unless s is one line of printable characters: no line
// break, no other control character, no invalid UTF-8.
func printable(t *testing.T, s string) {
	t.Helper()
	for _, r := range s {
		if r == utf8.RuneError || !strconv.IsPrint(r) {
			t.Fatalf("%q holds the non-printable %q; a violation is one printable line", s, r)
		}
	}
}

// A message that repeats an unreadable path (an os.PathError) keeps the
// violation on one line, as the path itself does.
func TestUnreadableNameWithNewlineIsOneLine(t *testing.T) {
	name := "RX-41-TEST-01\nC6 ok.yaml"
	root := corpus(t, map[string]string{"registry/records/" + name: gate, "registry/verify.log": ""})
	f := filepath.Join(root, "registry", "records", name)
	if err := os.Chmod(f, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(f, 0o644) })
	if _, err := os.ReadFile(f); err == nil {
		t.Skip("running with privileges that read a mode-0 file")
	}
	code, got := lines(t, "--corpus", "--root", root)
	prefix := `C6 registry-state: "registry/records/RX-41-TEST-01\nC6 ok.yaml": `
	if code != 1 || len(got) != 1 || !strings.HasPrefix(got[0], prefix) || !strings.Contains(got[0], "cannot read") {
		t.Fatalf("exit %d, stdout %q; want 1 and one %q line", code, got, prefix+"...cannot read...")
	}
	printable(t, got[0])
}

// Every violation renders as one printable line, whatever its path, field
// and detail hold; an ordinary one is printed as is.
func TestViolationIsOnePrintableLine(t *testing.T) {
	plain := Violation{Rule: ruleState, Path: "registry/records/RX-41-TEST-01.yaml", Msg: "no matching verify.log line"}
	if got := plain.String(); got != unlogged {
		t.Fatalf("got %q, want %q", got, unlogged)
	}
	for _, odd := range []string{"a\nb", "a\rb", "a\r\nb", "a\x1b[2Kb", "a\vb\fc", "a\x00b", "a b", "a\x85b", "a\xffb"} {
		for _, v := range []Violation{
			{Rule: ruleState, Path: "registry/" + odd, Msg: "is a symlink"},
			{Rule: ruleState, Path: "registry/x", Msg: gRead.text, Detail: "open registry/" + odd + ": permission denied"},
			{Rule: ruleState, Path: "registry/" + odd, Field: odd, Msg: gRead.text, Detail: odd},
			{Rule: ruleState, Path: "staging/" + odd, Field: odd, Code: "G15"},
		} {
			printable(t, v.String())
		}
	}
}

// A line prints its table text as the table declares it, whatever
// characters the text holds (V02's '"', a placeholder's brackets), and the
// detail after it, the text read from the corpus or an error about it,
// quoted, so a reader sees where the table's words end and the corpus's
// begin.
func TestTableTextPrintsVerbatimAndADetailQuoted(t *testing.T) {
	const p = "registry/records/RX-41-TEST-01.yaml"
	for _, i := range issues {
		got := violation(i, p, "", "").String()
		if want := i.rule + ": " + p + ": " + i.text; got != want {
			t.Errorf("%s prints %q; want its table text verbatim, %q", i.code, got, want)
		}
		printable(t, got)
		detail := "open " + p + ": permission denied; nothing is printed (R8)"
		got = violation(i, p, "", detail).String()
		if want := i.rule + ": " + p + ": " + i.text + ": " + strconv.Quote(detail); got != want {
			t.Errorf("%s with a detail prints %q; want %q", i.code, got, want)
		}
	}
}

// S06's instruction prints as the table writes it: the escapes to write
// are \N, \L and \P, not \\N.
func TestSchemaTextPrintsVerbatim(t *testing.T) {
	body := strings.Replace(gate, "title: ", "title: a\u0085b ", 1)
	root := corpus(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": body, "registry/verify.log": ""})
	_, got := lines(t, "--corpus", "--root", root)
	const s06 = `a raw NEL, LS or PS line break; write it escaped (\N, \L or \P) in a double-quoted string`
	if !slices.ContainsFunc(got, func(l string) bool {
		return strings.HasPrefix(l, "C6 schema: registry/records/RX-41-TEST-01.yaml: ") && strings.HasSuffix(l, ": "+s06)
	}) {
		t.Fatalf("lines %q; want an S06 line ending %q", got, s06)
	}
}

func TestUnlistableDirectoryNamesRuleAndPath(t *testing.T) {
	root := corpus(t, map[string]string{"registry/inventory/1024.41.yaml": emptyInv})
	d := filepath.Join(root, "registry", "inventory")
	if err := os.Chmod(d, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(d, 0o755) })
	if _, err := os.ReadDir(d); err == nil {
		t.Skip("running with privileges that list a mode-0 directory")
	}
	code, got := lines(t, "--corpus", "--root", root)
	if code != 1 || len(got) != 1 || !strings.HasPrefix(got[0], "C6 registry-state: registry/inventory: "+cantRead) {
		t.Fatalf("exit %d, stdout %q; want 1 and one cannot-read line for registry/inventory", code, got)
	}
}

func TestRootMustBeACorpus(t *testing.T) {
	good := corpus(t, map[string]string{"internal/check/x.go": "package check\n"})
	otherMod := corpus(t, map[string]string{"go.mod": "module example.com/other\n"})
	noStages := t.TempDir()
	write(t, noStages, map[string]string{"go.mod": goMod})
	quoted := corpus(t, map[string]string{"go.mod": "// c\nmodule \"github.com/okja-engineering/reg-corpus\" // x\n"})
	noMod := "(no go.mod declaring module github.com/okja-engineering/reg-corpus)\n"
	for _, tc := range []struct {
		name, root string
		code       int
		reason     string
	}{
		{"missing directory", filepath.Join(good, "typo"), 2, noMod},
		{"empty directory", t.TempDir(), 2, noMod},
		{"a subdirectory of a corpus", filepath.Join(good, "internal"), 2, noMod},
		{"another module", otherMod, 2, noMod},
		{"no stages/", noStages, 2, "(no stages/ directory)\n"},
		{"a corpus with no registry", good, 0, ""},
		{"quoted module path and comments", quoted, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range [][]string{corpusFlags, stagingFlags, {"--corpus", "--complete"}} {
				code, out, errOut := run(t, append(mode, "--root", tc.root)...)
				if tc.code == 0 && mode[len(mode)-1] == "--complete" {
					continue // --complete can't pass until plan step 20
				}
				if code != tc.code {
					t.Fatalf("%q: exit %d (stdout %q, stderr %q), want %d", mode, code, out, errOut, tc.code)
				}
				if tc.code == 2 {
					want := strings.Replace(notRoot, "%s", tc.root, 1) + " " + tc.reason
					if out != "" || errOut != want {
						t.Fatalf("%q: stdout %q, stderr %q; want nothing on stdout and %q on stderr", mode, out, errOut, want)
					}
				}
			}
		})
	}
}

// The corpus markers are judged without following a symlink, the same way in
// a directory and in a git tree: a regular go.mod and a real stages/.
func TestMarkersAreNotFollowedInEitherMode(t *testing.T) {
	for _, tc := range []struct {
		name, marker, reason string
	}{
		{"symlinked go.mod", "go.mod", "(no go.mod declaring module github.com/okja-engineering/reg-corpus)\n"},
		{"symlinked stages/", "stages", "(no stages/ directory)\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			real := corpus(t, nil)
			root := corpus(t, nil)
			if err := os.RemoveAll(filepath.Join(root, tc.marker)); err != nil {
				t.Fatal(err)
			}
			mklink(t, filepath.Join(real, tc.marker), filepath.Join(root, tc.marker))
			gitT(t, root, "init", "-q")
			gitT(t, root, "add", "-A")
			tree := gitT(t, root, "write-tree")
			for _, args := range [][]string{{"--root", root}, {"--root", root, "--tree", tree}} {
				code, out, errOut := run(t, append([]string{"--corpus"}, args...)...)
				what := root
				if len(args) == 4 {
					what = "tree " + tree
				}
				if want := strings.Replace(notRoot, "%s", what, 1) + " " + tc.reason; code != 2 || out != "" || errOut != want {
					t.Errorf("%q: exit %d, stdout %q, stderr %q; want 2 and %q", args, code, out, errOut, want)
				}
			}
		})
	}
}

// What `make check` reads (the working tree) is read as it is, as show and
// verify read it: a file git ignores is checked like any other (ADR 0021,
// decision 3), so a stray .DS_Store under registry/ fails until deleted. A
// tree is checked as committed.
func TestDirectoryModeReadsWhatGitIgnores(t *testing.T) {
	ignore, err := os.ReadFile(filepath.Join("..", "..", ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	files := logged()
	files[".gitignore"] = string(ignore)
	root := repo(t, files)
	check(t, root, corpusFlags, 0)
	write(t, root, map[string]string{"registry/.DS_Store": "clutter\n", "registry/records/RX-41-TEST-01.yaml~": "clutter\n"})
	check(t, root, corpusFlags, 1,
		"C6 registry-state: registry/.DS_Store: "+layout,
		"C6 registry-state: registry/records/RX-41-TEST-01.yaml~: "+onlyRX)
	check(t, root, []string{"--corpus", "--tree", gitT(t, root, "write-tree")}, 0)
}

func TestUnlistableRootIsUnreadable(t *testing.T) {
	root := corpus(t, map[string]string{"registry/verify.log": ""})
	if err := os.Chmod(root, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(root, 0o755) })
	if _, err := os.ReadDir(root); err == nil {
		t.Skip("running with privileges that list a mode-0300 directory")
	}
	code, out, errOut := run(t, "--corpus", "--root", root)
	if code != 2 || out != "" || !strings.HasPrefix(errOut, "regcorpus check: cannot list "+root+": ") {
		t.Fatalf("exit %d, stdout %q, stderr %q; want 2 and a cannot-list error", code, out, errOut)
	}
}

func TestRootDefaultsToCwd(t *testing.T) {
	root := corpus(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": gate})
	t.Chdir(root)
	code, got := lines(t, "--corpus")
	want(t, code, got, 1, noLogFile)
}

func TestTreeChecksCommittedBytesNotTheWorkingTree(t *testing.T) {
	root := repo(t, logged())
	edited := strings.Replace(gate, "title: Gate test fixture\n", "title: Gate test fixture, edited\n", 1)
	write(t, root, map[string]string{"registry/records/RX-41-TEST-01.yaml": edited})

	check(t, root, []string{"--corpus", "--tree", "HEAD"}, 0)
	check(t, root, corpusFlags, 1, p1+"sha256 mismatch: file is "+sum(edited)+
		"; verify.log has "+sum(gate)+" for RX-41-TEST-01")

	tree := gitT(t, root, "write-tree")
	check(t, filepath.Join(root, "stages"), []string{"--corpus", "--tree", tree}, 0)
}

func TestTreeRules(t *testing.T) {
	t.Run("unlogged committed record", func(t *testing.T) {
		root := repo(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": gate})
		check(t, root, []string{"--corpus", "--tree", "HEAD"}, 1, noLogFile)
	})
	t.Run("executable record is a regular file", func(t *testing.T) {
		root := corpus(t, map[string]string{"registry/verify.log": logLine("RX-41-TEST-01", sum(gate))})
		write(t, root, map[string]string{"registry/records/RX-41-TEST-01.yaml": gate})
		os.Chmod(filepath.Join(root, "registry", "records", "RX-41-TEST-01.yaml"), 0o755)
		gitT(t, root, "init", "-q")
		gitT(t, root, "add", "-A")
		check(t, root, []string{"--corpus", "--tree", gitT(t, root, "write-tree")}, 0)
	})
	t.Run("symlinked verify.log", func(t *testing.T) {
		root := corpus(t, map[string]string{"registry/records/RX-41-TEST-01.yaml": gate})
		mklink(t, "/tmp/elsewhere.log", filepath.Join(root, "registry", "verify.log"))
		gitT(t, root, "init", "-q")
		gitT(t, root, "add", "-A")
		check(t, root, []string{"--corpus", "--tree", gitT(t, root, "write-tree")}, 1, unlogged,
			"C6 registry-state: registry/verify.log: is a symlink; registry/ holds only regular files")
	})
	t.Run("symlinked registry", func(t *testing.T) {
		root := corpus(t, nil)
		mklink(t, "/tmp/elsewhere", filepath.Join(root, "registry"))
		gitT(t, root, "init", "-q")
		gitT(t, root, "add", "-A")
		check(t, root, []string{"--corpus", "--tree", gitT(t, root, "write-tree")}, 1,
			"C6 registry-state: registry: is a symlink; registry/ holds only regular files")
	})
	t.Run("gitlink under registry", func(t *testing.T) {
		root := repo(t, map[string]string{"registry/verify.log": ""})
		head := gitT(t, root, "rev-parse", "HEAD")
		gitT(t, root, "update-index", "--add", "--cacheinfo", "160000,"+head+",registry/inventory")
		check(t, root, []string{"--corpus", "--tree", gitT(t, root, "write-tree")}, 1,
			"C6 registry-state: registry/inventory: is a gitlink (submodule); registry/ holds only regular files")
	})
	t.Run("case variants of registry/ and records/ beside the real ones", func(t *testing.T) {
		root := repo(t, logged())
		blob := gitT(t, root, "rev-parse", "HEAD:registry/records/RX-41-TEST-01.yaml")
		for _, p := range []string{
			"registry/Records/RX-41-TEST-02.yaml",
			"Registry/records/RX-41-TEST-03.yaml",
			"regiſtry/records/RX-41-TEST-04.yaml", // long s: folds to s, as APFS does
			"regiﬆry/records/RX-41-TEST-05.yaml",  // ligature st: APFS folds it to st
		} {
			gitT(t, root, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+p)
		}
		check(t, root, []string{"--corpus", "--tree", gitT(t, root, "write-tree")}, 1,
			"C6 registry-state: Registry: "+folds,
			"C6 registry-state: Registry/records: "+layout,
			"C6 registry-state: Registry/records/RX-41-TEST-03.yaml: "+layout,
			"C6 registry-state: registry/Records: "+layout,
			"C6 registry-state: registry/Records/RX-41-TEST-02.yaml: "+layout,
			"C6 registry-state: regiſtry: "+folds,
			"C6 registry-state: regiﬆry: "+folds,
		)
	})
	t.Run("a directory in records is listed and fails", func(t *testing.T) {
		root := repo(t, map[string]string{
			"registry/verify.log":                       "",
			"registry/records/RX-41-DIR.yaml/RX-1.yaml": gate,
		})
		check(t, root, []string{"--corpus", "--tree", "HEAD"}, 1,
			"C6 registry-state: registry/records/RX-41-DIR.yaml: "+onlyRX,
			"C6 registry-state: registry/records/RX-41-DIR.yaml/RX-1.yaml: "+layout)
	})
	t.Run("replace refs don't change the bytes checked", func(t *testing.T) {
		root := repo(t, map[string]string{
			"registry/records/RX-41-TEST-01.yaml": gate,
			"registry/verify.log":                 logLine("RX-41-TEST-01", sum("logged\n")),
		})
		write(t, root, map[string]string{"logged.txt": "logged\n"})
		logged := gitT(t, root, "hash-object", "-w", "logged.txt")
		gitT(t, root, "replace", gitT(t, root, "rev-parse", "HEAD:registry/records/RX-41-TEST-01.yaml"), logged)
		check(t, root, []string{"--corpus", "--tree", "HEAD"}, 1, p1+"sha256 mismatch: file is "+sum(gate)+
			"; verify.log has "+sum("logged\n")+" for RX-41-TEST-01")
	})
	t.Run("tree that is not a corpus", func(t *testing.T) {
		root := repo(t, nil)
		gitT(t, root, "rm", "-q", "go.mod")
		tree := gitT(t, root, "write-tree")
		code, out, errOut := run(t, "--corpus", "--root", root, "--tree", tree)
		if code != 2 || out != "" || errOut != "regcorpus check: tree "+tree+
			" is not a corpus root (no go.mod declaring module github.com/okja-engineering/reg-corpus)\n" {
			t.Fatalf("exit %d, stdout %q, stderr %q; want 2 and a not-a-corpus message", code, out, errOut)
		}
	})
	t.Run("unknown tree-ish", func(t *testing.T) {
		root := repo(t, nil)
		code, out, errOut := run(t, "--corpus", "--root", root, "--tree", "no-such-ref")
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "regcorpus check: ") {
			t.Fatalf("exit %d, stdout %q, stderr %q; want 2 and an error on stderr", code, out, errOut)
		}
	})
	t.Run("option-like tree-ish", func(t *testing.T) {
		root := repo(t, nil)
		code, _, errOut := run(t, "--corpus", "--root", root, "--tree", "--output=/tmp/x")
		if code != 2 || !strings.HasPrefix(errOut, "regcorpus check: ") {
			t.Fatalf("exit %d, stderr %q; want 2", code, errOut)
		}
	})
	t.Run("empty tree-ish is an error, not the working tree", func(t *testing.T) {
		root := repo(t, nil)
		code, out, errOut := run(t, "--corpus", "--root", root, "--tree", "")
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "regcorpus check: ") {
			t.Fatalf("exit %d, stdout %q, stderr %q; want 2 and an error on stderr", code, out, errOut)
		}
	})
	t.Run("rev:path tree-ish names a subtree", func(t *testing.T) {
		root := t.TempDir()
		corpusIn(t, filepath.Join(root, "sub"), map[string]string{"registry/records/RX-41-TEST-01.yaml": gate})
		gitT(t, root, "init", "-q")
		gitT(t, root, "add", "-A")
		gitT(t, root, "commit", "-q", "-m", "base")
		check(t, root, []string{"--corpus", "--tree", "HEAD:sub"}, 1, noLogFile)
	})
	t.Run("not a git repo", func(t *testing.T) {
		code, _, errOut := run(t, "--corpus", "--root", corpus(t, nil), "--tree", "HEAD")
		if code != 2 || !strings.HasPrefix(errOut, "regcorpus check: ") {
			t.Fatalf("exit %d, stderr %q; want 2", code, errOut)
		}
	})
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"--help"}, {"-help"}} {
		code, out, errOut := run(t, args...)
		if code != 0 || !strings.HasPrefix(out, usageTop) || errOut != "" {
			t.Errorf("%q: exit %d, stdout %q, stderr %q; want 0 and usage on stdout", args, code, out, errOut)
		}
	}
	if code, _, errOut := run(t, "--corpus", "extra"); code != 2 ||
		!strings.HasPrefix(errOut, "regcorpus check: unexpected argument \"extra\"\n"+usageTop) {
		t.Errorf("extra argument: exit %d, stderr %q; want 2 naming \"extra\" then usage", code, errOut)
	}
	for _, tc := range []struct {
		args []string
		msg  string
	}{
		{[]string{"--bogus"}, "flag provided but not defined: -bogus"},
		{[]string{"--corpus", "extra"}, `unexpected argument "extra"`},
		{[]string{"--corpus", "--root"}, "flag needs an argument: -root"},
		{[]string{"--corpus", "--staging"}, "--staging and --corpus are two checks; run one"},
		{[]string{"--complete"}, "--complete is --corpus's; run --corpus --complete"},
		{[]string{"--staging", "--complete"}, "--complete is --corpus's; run --corpus --complete"},
	} {
		code, out, errOut := run(t, tc.args...)
		if code != 2 || out != "" || errOut != "regcorpus check: "+tc.msg+"\n"+usage {
			t.Errorf("%q: exit %d, stdout %q, stderr %q; want 2, %q and usage on stderr", tc.args, code, out, errOut, tc.msg)
		}
	}
	code, out, errOut := run(t)
	if code != 2 || out != "" ||
		errOut != "regcorpus check: name --corpus or --staging; consumer checks C1–C5 arrive in plan step 22\n" {
		t.Errorf("no args: exit %d, stdout %q, stderr %q; want 2 and the plan step 22 message", code, out, errOut)
	}
}
