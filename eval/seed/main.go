// Command seed draws the eval's seeds and lints its fixture source (plan
// step 10; ADR 0019; design §2.2 and §2.5). Run it from the repo root:
//
//	go run ./eval/seed operative    every operative anchor of 1024.41 and its 41()
//	                                comments, a line each, to draft the eligibility lists
//	go run ./eval/seed draw         check the lists, the round, the beacon, provenance.yaml
//	                                and the branch's history (preDraw), and write
//	                                eval/seed/selection.yaml once
//	go run ./eval/seed draw -check  check the seed files with no git history and recompute
//	                                the draw; it must equal selection.yaml
//	go run ./eval/seed draw -fetch  read round.txt's round from api.drand.sh and
//	                                drand.cloudflare.com, which must agree, and write
//	                                api.drand.sh's bytes to eval/seed/beacon.json once
//	go run ./eval/seed draw -dry -round R0
//	                                draw from the lists with past round R0, in memory;
//	                                print only "draw ok" and each type's counts
//	go run ./eval/seed lint         check eval/fixture-src/ before the freeze, once
//
// It reads L0 through internal/ecfr's source table and lookup.Corpus.Operative,
// checking every stored file it reads, and writes nothing but
// selection.yaml and, with -fetch, beacon.json. Who may run what (ADR 0019, "Who reads what"): builders
// of C1, C5, render and grading never run draw or read its output.
//
// Exit codes: 0 done; 1 a fault of the seed files or the fixture, or a
// failed draw, each named on stderr; 2 a usage error, or the corpus or a
// file that can't be read.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/ecfr"
)

const usage = `usage: go run ./eval/seed operative | draw [-check | -fetch | -dry -round R0] | lint
Run from the repo root. ADR 0019 says what each checks.
`

func main() {
	k, err := loadCorpus(ecfr.Corpus("."))
	if err != nil {
		fmt.Fprintf(os.Stderr, "seed: %v\n", err)
		os.Exit(2)
	}
	os.Exit(runIn(os.Args[1:], k, ".", os.Stdout, os.Stderr))
}

// runIn runs the command args names with the corpus k and the eval files
// under dir, and returns the exit code.
func runIn(args []string, k *corpus, dir string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "seed %s: %v\n", args[0], err)
		var d *errDraw
		if errors.As(err, &d) {
			return 1
		}
		return 2
	}
	switch args[0] {
	case "operative":
		if len(args) != 1 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		fmt.Fprint(stdout, operativeList(k))
		return 0
	case "draw":
		fl := flag.NewFlagSet("draw", flag.ContinueOnError)
		fl.SetOutput(io.Discard)
		check := fl.Bool("check", false, "")
		fetch := fl.Bool("fetch", false, "")
		dry := fl.Bool("dry", false, "")
		round := fl.Uint64("round", 0, "")
		if err := fl.Parse(args[1:]); err != nil || fl.NArg() != 0 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		modes := 0
		for _, m := range []bool{*check, *fetch, *dry} {
			if m {
				modes++
			}
		}
		if modes > 1 || *dry != (*round != 0) {
			fmt.Fprint(stderr, usage)
			return 2
		}
		var out string
		var err error
		switch {
		case *fetch:
			out, err = fetchCmd(dir)
		case *dry:
			out, err = dryCmd(k, dir, *round)
		default:
			out, err = drawCmd(k, dir, *check)
		}
		if err != nil {
			return fail(err)
		}
		fmt.Fprint(stdout, out)
		return 0
	case "lint":
		if len(args) != 1 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		faults, err := lint(k, dir)
		if err != nil {
			return fail(err)
		}
		for _, f := range faults {
			fmt.Fprintln(stdout, f)
		}
		if len(faults) > 0 {
			fmt.Fprintf(stderr, "seed lint: %d faults\n", len(faults))
			return 1
		}
		fmt.Fprintln(stdout, "seed lint: ok")
		return 0
	}
	fmt.Fprint(stderr, usage)
	return 2
}

// operativeList is every operative anchor, in document order, a line each:
// its ID, its cite, "leaf" or "-", "c1-able" or "-", and its fixed na why
// or "-", tab-separated.
func operativeList(k *corpus) string {
	var b strings.Builder
	for _, a := range k.anchors {
		flag := func(ok bool, s string) string {
			if ok {
				return s
			}
			return "-"
		}
		why := fixedWhy(a.ID)
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\n", a.ID, cite(a.ID), flag(k.leaf(a.ID), "leaf"), flag(k.c1able(a.ID), "c1-able"), flag(why != "", why))
	}
	return b.String()
}
