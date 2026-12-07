package check

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

// Violation is one failed rule at one path. String renders the line the
// command prints. About a file under staging/ it is the closed form (ADR
// 0021, decision 4), "C6 <rule>: staging/<ID>.yaml: <field>: <code>", Field
// built only from registry.KeyNames, "[i]", "<key N>" or "<document>", and
// Code a staged code, so the line carries nothing from the record. About
// any other file it is "C6 <rule>: <path>: [<field>: ]<msg>[: <detail>]", e.g.
// "C6 registry-state: registry/records/RX-41-TEST-01.yaml: no matching verify.log line".
// The message is a table's text, which holds nothing read from the corpus
// but values the table's own checks bound (an ID, a sha256, a kind), and
// prints as the table writes it. What else the line carries from the
// corpus does not: a path or field that strconv.Quote would escape (a
// newline or other non-printable character, '"' or '\') prints quoted, and
// a detail (an error about a file, or a refusal in another command's
// words) always prints quoted, so every violation is one printable line
// and a reader sees where the table's words end.
type Violation struct {
	Rule   string // e.g. "C6 registry-state"
	Path   string // slash path relative to the corpus root
	Field  string // where in the file, or "" for the file as a whole
	Msg    string // the problem's text; never printed about a staged file
	Detail string // what follows a text ending "(the error follows)" and the like; "" if none
	Code   string // the problem's code; about a staged file, its staged code
}

func (v Violation) String() string {
	if closed(v.Path) {
		field := v.Field
		if field == "" {
			field = registry.Document
		}
		return fmt.Sprintf("%s: %s: %s: %s", v.Rule, quoteIfNeeded(v.Path), quoteIfNeeded(field), v.Code)
	}
	s := v.Rule + ": " + quoteIfNeeded(v.Path) + ": "
	if v.Field != "" {
		s += quoteIfNeeded(v.Field) + ": "
	}
	s += v.Msg
	if v.Detail != "" {
		s += ": " + strconv.Quote(v.Detail)
	}
	return s
}

// isStaged reports whether p is staging/ or under it: a line about it is in
// the closed form.
func isStaged(p string) bool { return p == stagingDir || strings.HasPrefix(p, stagingDir+"/") }

// closed reports whether a line about p is in the closed form: p is
// staging/ or under it, or one of stage 02's manifests, whose manifest
// lists staged IDs and unplaced codes (ADR 0023, decision 5).
func closed(p string) bool { return isStaged(p) || slices.Contains(manifests, p) }

// quoteIfNeeded returns s, or s quoted when strconv.Quote would escape any of it.
func quoteIfNeeded(s string) string {
	if q := strconv.Quote(s); q[1:len(q)-1] != s {
		return q
	}
	return s
}

// violation is a problem of i at path and field, its text and any detail.
// About a staged file it is in the closed form: staged's code, rule and
// path.
func violation(i issue, path, field, detail string) Violation {
	if closed(path) {
		code, rule, at := staged(i.code, i.rule, field)
		return Violation{Rule: rule, Path: path, Field: at, Code: code}
	}
	return Violation{Rule: i.rule, Path: path, Field: field, Msg: i.text, Detail: detail, Code: i.code}
}

// schemaViolation is a registry.Problem of the file at path: about a
// registry or inventory file, Problem.String() as is (ADR 0020's path and
// message); about a staged file, its staged code at its closed path.
func schemaViolation(path string, p registry.Problem) Violation {
	if isStaged(path) {
		code, rule, at := staged(p.Code, ruleSchema, p.ClosedPath())
		return Violation{Rule: rule, Path: path, Field: at, Code: code}
	}
	return Violation{Rule: ruleSchema, Path: path, Msg: p.String(), Code: p.Code}
}

// Mode is what a run checks (ADR 0021, decision 2).
type Mode int

const (
	// ModeCorpus is per-commit (--corpus): the top-level names, L0, every
	// rule on registry/ and the inventory, and a proposal's structure.
	ModeCorpus Mode = iota
	// ModeStaging is the gate that ends stage 02 (--staging): the top-level
	// names, the real-directory rule on registry/ and registry/records/,
	// L0, and every rule on staged records.
	ModeStaging
	// ModeComplete is --corpus --complete: ModeCorpus, the --complete
	// rules and the report.
	ModeComplete
)

// Overlay is files a writer would write or remove (ADR 0021, decision 11):
// regular files under registry/ or staging/, or one of plan step 16's two
// manifests, by slash path from the root.
type Overlay struct {
	Write  map[string][]byte // added or replacing
	Remove []string          // that would be gone
}

// Run returns the violations mode finds in the working tree at root with o
// applied, as Main would print them. Nothing is written. corpus is the
// source table under a root (ecfr.Corpus). An overlay path that isn't
// slash and local, lies under sources/, or is outside registry/, staging/
// and the two manifests is an error, as is a root that can't be read or
// isn't a corpus root.
func Run(root string, corpus func(string) lookup.Corpus, mode Mode, o Overlay) ([]Violation, error) {
	s, err := LoadDir(root)
	if err != nil {
		return nil, err
	}
	defer s.Close()
	if why := s.notCorpus(); why != "" {
		return nil, fmt.Errorf("%s is not a corpus root (%s)", root, why)
	}
	if err := s.apply(o); err != nil {
		return nil, err
	}
	s.prepare(corpus, mode)
	return s.Violations(), nil
}

const usage = `usage: regcorpus check --corpus [--complete] [--root DIR] [--tree TREE-ISH]
       regcorpus check --staging [--root DIR] [--tree TREE-ISH]

Runs the corpus check C6 (R2, R2a, R3, R5; ADR 0021). Exit 0: clean
("C6 ok"). Exit 1: violations, one line each on stdout. Exit 2: a usage
error, or the corpus can't be read (DIR is not a corpus root, TREE-ISH
can't be read, or a temporary directory can't be made).

  --corpus          the per-commit check, which the pre-commit hook and CI
                    run: top-level names, L0, every registry and inventory
                    rule, and the structure of staging/ (schema, file names,
                    id, level fetched, no verify.log line already naming a
                    proposal's ID and rev)
  --complete        with --corpus: also every operative anchor of an
                    inventoried section cited or na (C6 coverage) and
                    reviewed (C6 reviewed), and topics (C6 topics, one line
                    until plan step 20); then a report, which never changes
                    the exit code
  --staging         the gate that ends stage 02 (R2a): top-level names, L0,
                    registry/ and registry/records/ real directories, and
                    every rule on staged records: schema, quotes, values,
                    lead-ins, references, prompt_version, duplicates; and
                    C6 extraction: stages/02-extract/units.yaml covers
                    every operative anchor once, and its manifest,
                    extracted.yaml, has one line per unit, listing every
                    proposal not written by hand (U01-U05, M01-M05)
  --root DIR        the corpus root (default "."); with --tree, any
                    directory in its git repository
  --tree TREE-ISH   check this git tree's committed bytes instead of the
                    working tree; the pre-commit hook passes $(git write-tree)

A line about a file under staging/ is "C6 <rule>: staging/<ID>.yaml:
<path>: <code>", its path keys, indices or <key N> and its code from ADR
0021's table, so it shows nothing of the proposal; a line about
units.yaml or extracted.yaml is closed too, its path an index, a key, or
a unit's or anchor's ID; any other line gives the problem's text. The
working tree is read as it is, files git ignores included (delete stray
files such as .DS_Store before committing).

Not built yet: a topic mapping an ID that doesn't exist (plan step 20); an
ID from the previous release missing (with the release work, after
accept); the skill's 8-word rule (plan step 23); the consumer checks
C1-C5 (plan step 22).
`

// Main runs `regcorpus check` with args (excluding the subcommand name) on
// the source table corpus gives under a root, and returns the exit code: 0
// clean, 1 violations, 2 usage, an unreadable corpus or a temporary
// directory that can't be made.
func Main(corpus func(string) lookup.Corpus, args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("regcorpus check", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	corpusMode := fl.Bool("corpus", false, "")
	staging := fl.Bool("staging", false, "")
	complete := fl.Bool("complete", false, "")
	root := fl.String("root", ".", "")
	tree := fl.String("tree", "", "")
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "regcorpus check: "+format+"\n", a...)
		sink.Print(stderr, usage)
		return 2
	}
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			sink.Print(stdout, usage)
			return 0
		}
		return usageError("%v", err)
	}
	if fl.NArg() != 0 {
		return usageError("unexpected argument %q", fl.Arg(0))
	}
	var mode Mode
	switch {
	case *staging && *corpusMode:
		return usageError("--staging and --corpus are two checks; run one")
	case *complete && !*corpusMode:
		return usageError("--complete is --corpus's; run --corpus --complete")
	case *staging:
		mode = ModeStaging
	case *complete:
		mode = ModeComplete
	case *corpusMode:
		mode = ModeCorpus
	default:
		fmt.Fprintln(stderr, "regcorpus check: name --corpus or --staging; consumer checks C1–C5 arrive in plan step 22")
		return 2
	}
	treeSet := false // an empty --tree is an error, never the working tree
	fl.Visit(func(f *flag.Flag) { treeSet = treeSet || f.Name == "tree" })
	var s *Snapshot
	var err error
	what := *root
	if treeSet {
		what = "tree " + *tree
		s, err = LoadTree(*root, *tree)
	} else {
		s, err = LoadDir(*root)
	}
	if err != nil {
		fmt.Fprintf(stderr, "regcorpus check: %v\n", err)
		return 2
	}
	defer s.Close()
	if why := s.notCorpus(); why != "" {
		fmt.Fprintf(stderr, "regcorpus check: %s is not a corpus root (%s)\n", what, why)
		return 2
	}
	s.prepare(corpus, mode)
	vs := s.Violations()
	if len(vs) == 0 {
		fmt.Fprintln(stdout, "C6 ok")
	}
	for _, v := range vs {
		fmt.Fprintln(stdout, v)
	}
	if mode == ModeComplete {
		for _, l := range s.report() {
			fmt.Fprintln(stdout, "C6 report: "+l)
		}
	}
	if len(vs) == 0 {
		return 0
	}
	return 1
}
