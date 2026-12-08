// Command regcorpus is the corpus CLI (decision 6: CLI only; R5: the gate
// needs a binary). Plan step 1 builds two subcommands: check (C6, R5) and
// verify (R2a, terminal requirement only); plan step 2 adds fetch (R1); plan
// step 3 adds meta set (ADR 0010); plan step 5 adds parse (R1, R1a; ADR 0013);
// plan step 6 adds fetch --verify and --latest (R1, R1b; ADR 0014); plan
// step 7 adds text (R8; ADR 0015); plan step 14 adds inventory --init (R3;
// ADR 0022); plan step 15 adds show, with --staging and --json (R8; ADR
// 0022); plan step 16 adds extract --input, --stage, --template, --pending
// and --total (R2a; ADR 0023). The rest of the plan's command list (upgrade, release, topics,
// version) arrives in later plan steps. Every line it writes goes through
// internal/sink.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/sink"
	"github.com/okja-engineering/reg-corpus/internal/verify"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// commands are the commands given nothing but their arguments and the two
// sinks: run calls each at one place, so none can be given a file to write
// past the sink (worklist round 4, §1).
var commands = map[string]func(args []string, stdout, stderr io.Writer) int{
	"check":     ecfr.CheckMain,
	"extract":   ecfr.ExtractMain,
	"fetch":     ecfr.Main,
	"inventory": ecfr.InventoryMain,
	"meta":      ecfr.MetaMain,
	"parse":     ecfr.ParseMain,
	"show":      ecfr.ShowMain,
	"text":      ecfr.TextMain,
}

// run dispatches args and returns the exit code: the command's own, 0 for
// help, 2 for a missing or unknown command; and 2, whatever that code, when
// stdout's sink kept a write error (sink.Writer.Err), with a line on
// stderr saying so: exit 0 means the output was written, decided here once
// for every command (round 1 of PR #11, §3). Every command, and run
// itself, writes through the sink (internal/sink), never to stdout or
// stderr: the output is saved as evidence, and no byte in it may forge a
// line or move a terminal (worklist round 3, §1). verify is given the
// stdin and stdout files only to test them for a terminal; it writes to its
// stderr sink.
func run(args []string, stdin, stdoutFile, stderrFile *os.File) int {
	stdout, stderr := sink.New(stdoutFile), sink.New(stderrFile)
	code := dispatch(args, stdin, stdoutFile, stdout, stderr)
	if err := stdout.Err(); err != nil {
		fmt.Fprintf(stderr, "regcorpus: writing stdout: %v\n", err)
		return 2
	}
	return code
}

// dispatch runs the command args name, given the sinks (and verify the
// stdin and stdout files), and returns its exit code.
func dispatch(args []string, stdin, stdoutFile *os.File, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		sink.Print(stderr, usage)
		return 2
	}
	if cmd, ok := commands[args[0]]; ok {
		return cmd(args[1:], stdout, stderr)
	}
	switch args[0] {
	case "verify":
		return verify.Main(args[1:], stdin, stdoutFile, stderr)
	case "-h", "--help", "help":
		sink.Print(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "regcorpus: unknown command %q\n", args[0])
		sink.Print(stderr, usage)
		return 2
	}
}

const usage = `usage: regcorpus <command> [flags]

commands:
  check --corpus [--complete] [--root DIR] [--tree TREE-ISH]
        run the per-commit corpus check (C6); --complete adds every
        operative anchor cited or na and reviewed, topics, and a report
  check --staging [--root DIR] [--tree TREE-ISH]
        run the check that ends stage 02 on staging/'s proposals (C6, R2a)
  extract --input <unit>
  extract --stage <unit> --attempt <n> --inputs <sha256>[,<sha256>...]
          --model <id> --cli <version> --from <file>
  extract --template <anchor> [<anchor> ...]
  extract --pending --model <id> [<unit> ...]
  extract --total
        stage 02's extraction tools, from the corpus root (R2a): print a
        unit of stages/02-extract/units.yaml's user message; write one
        model call's proposals to staging/ and its line to
        stages/02-extract/extracted.yaml, only when check --staging's rules
        pass on them; print a skeleton for a record a person writes,
        numbered from 51; print the units a run calls the model for, once
        the run's state is checked; print the records total, only once
        every unit has a line. None calls a model
        (stages/02-extract/run.sh does)
  fetch [--date YYYY-MM-DD | --verify | --latest] [section ...]
        store eCFR's latest raw XML for 1024.41, supplement-i/41 (Supplement
        I, whole), 1024.30, 1024.31 under sources/ (R1), or with --date a
        point-in-time copy under .cache/, from the corpus root;
        --verify: compare each stored section with a fresh fetch and the
        govinfo 2026 edition, and set verified_on, with
        verified_sha256_text, in its meta.yaml (R1);
        --latest: exit 1 when eCFR's latest version of any stored section is
        newer or older than the stored one, or removed the section (R1b), or
        a stored section's raw XML isn't one well-formed document with its
        root element, TYPE and N; for supplement-i/41, a newer latest
        version that removed nothing exits 1 when it is dated after the date
        eCFR is up to date as of; else it is fetched, and exits 1 when its
        fetched XML doesn't build or its 41() slice has another sha256_text
        than the stored one, and is information when that slice has the
        stored one; writing nothing
  inventory --init
        write registry/inventory/1024.41.yaml, an empty entry per operative
        anchor of 1024.41 and of its Supplement I comments, for a person to
        sign off (R3), from the corpus root; never overwrites one: a person
        runs it
  meta set <section> version_effective_date YYYY-MM-DD
  meta set <section> version_fr_citations "<vol> FR <page>" ...
        set one of these two fields in a stored source's meta.yaml (R1),
        keeping the rest but a verified_on date not bound to sha256_text,
        which becomes null, and a verified_sha256_text beside it or beside
        no date, which is removed; the raw XML must be one well-formed
        document with the section's root element, TYPE and N, and each
        citation must be in its <CITA>
  parse <section> ...
        write a stored source's tree.json and text.md and set sha256_text
        in its meta.yaml, offline, from its raw XML (R1, R1a); a new
        sha256_text sets verified_on, if present, to null, as does a date
        not bound to it, and a verified_sha256_text beside a date set to
        null, or beside no date, is removed
  show [--staging] [--json] <ID>[@rev]
        print one record of registry/records/, the own text of every anchor
        it cites and every active anchor rule that applies to it, offline,
        from the corpus root (R8); --staging reads staging/'s proposal
        instead, only once every blind-sample ID in registry/verify.log has
        its blind_rederive line (stage 03)
  text [--json] <anchor>
        print one anchor's own text, verbatim, its sha256, its children's
        anchor IDs, a paragraph's comment IDs and its source's meta.yaml,
        offline, from the corpus root (R8); <anchor> is an exact ID, e.g.
        1024-41-b-2-i-B, or a comment's, 1024-41-b-2-i-interp-1
  verify <ID>
        move a staged record into registry/ (a person, in a terminal; R2a);
        not implemented yet (plan step 19)

"regcorpus check -h", "regcorpus extract -h", "regcorpus fetch -h",
"regcorpus inventory -h", "regcorpus meta -h", "regcorpus parse -h",
"regcorpus show -h" and "regcorpus text -h" show their flags and their
exit codes, which are the authority. In short: 0 ok, 1 violations, a
command a stored file refuses (a conflict with it), registry/ locked by
another writer (inventory --init), a record show can't print (no such
record, or the blind-sample gate of --staging), extract's refusals of a
model's output (proposals that fail their checks, which it writes none
of), an anchor text can't print (no such anchor), or a
finding of fetch --verify or --latest, which writes nothing (the one exit
1 that writes is fetch --verify's govinfo mismatch, which writes
verified_on: null and removes verified_sha256_text), 2 anything that
stops the command (usage, network, eCFR, govinfo, an argument that names
no source, not the corpus root, a file it can't read or write, or a write
to stdout that fails, whatever the command's own code), 3 extract's
stops: the corpus's or the run's state, which no model call fixes
(stages/02-extract/run.sh stops on it; a unit or golden record that
fails its checks, a pin or the manifest, staging/'s other files), 4
extract's refusal of a call that failed (not a success the pinned model
answered with structured output; one fixed line, which run.sh shows when
a unit fails twice). A missing or unknown command exits 2. regcorpus handles no signal:
a reader that closes the pipe before it writes ends it by SIGPIPE (141
in a shell), and a stdout closed with >&- is /dev/null to Go's runtime
(exit 0).
verify exits 2 without an interactive terminal and 1 until it is built
(plan step 19).
`
