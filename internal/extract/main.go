package extract

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

const usage = `usage: regcorpus extract --input <unit>
       regcorpus extract --stage <unit> --attempt <n> --inputs <sha256>[,<sha256>...]
                         --model <id> --cli <version> --from <file>
       regcorpus extract --template <anchor> [<anchor> ...]
       regcorpus extract --pending --model <id> [<unit> ...]
       regcorpus extract --total

Stage 02's extraction tools (R2a; plan step 16, ADR 0023), run from the
corpus root. None calls a model: stages/02-extract/run.sh does, one call
per unit of stages/02-extract/units.yaml.

--input <unit> prints the unit's user message: "# Schema", the spec's L1
record and Anchor rules blocks; "# Golden records", each file of
stages/02-extract/golden/ verbatim in a yaml fence, an anchor rule
marked as written by a person; "# Unit <unit>", each anchor of the unit's
content, its ID then its own text, as regcorpus text prints it; then,
where the unit has them,
"# Context: ancestors", "# Context: cross-references" (its xrefs in
units.yaml), and "# Context: comments on this unit" (a regulation unit:
every comment on a paragraph of it) or "# Context: the paragraph these
comments interpret" (a comment unit: that paragraph's whole subtree). The
same files give the same bytes. It writes nothing.

--stage <unit> writes one call's proposals. It takes staging/'s lock
(waiting while another --stage holds it), removes leftover .fetch-* files
in staging/ and stages/02-extract/, and checks the run's state (below:
a stop). It reads <file>, the claude CLI's --output-format json result: a
success (subtype success, is_error false) whose modelUsage names --model,
with structured_output {"records": [...], "unplaced": [...]}. A record
holding name or an envelope key (id, rev, prompt_version, kind, status,
superseded_by, verification) is refused (Y01), as is one whose action's
first cite is no anchor of 1024.41 or its comments (Y02), or whose name,
from that anchor (RX-41-<name>-NN), already has a record in
registry/records/ or a line in registry/verify.log (Y03). Every anchor of
the unit's content is cited by a record or listed once in unplaced, which
holds no other anchor (Y07, Y08). Each other record gets the envelope: id
RX-41-<name>-NN, NN the next number below 51 past the name's staged and
manifest-listed IDs, and the output's earlier records (Y09 when none is
left); rev 1; kind obligation; status active; prompt_version
extract-v1; verification {level: fetched}. It then runs check --staging's
rules on staging/ and stages/02-extract/extracted.yaml as they would be,
the unit's manifest line added (prompt, its sha256, the --inputs hashes,
one per attempt, model, cli, today's date, the IDs and the unplaced
anchors' codes). On any problem it writes nothing: a problem of the
model's output prints on stderr as "records[i]: <field>: <code>: <rule
text>" by the record's place in the output, or as a manifest line, never
a staged path, an ID or a value (exit 1). Else it stores each record in
staging/, never overwriting, then the manifest, and prints "staged N
records". --model and prompts/extract-v1.md's sha256 must be those of the
manifest's earlier lines: one extraction uses one model and one prompt;
--cli is recorded, not pinned.

--template <anchor> ... prints a skeleton for a record a person writes
(prompt_version: manual): the envelope, its id from the first anchor
(which must be of 1024.41 or its comments) numbered from 51, past any
number of 51 or more of its name in staging/, registry/records/ or
registry/verify.log, whatever else is staged; every key of an obligation,
the closed word lists and the anchor events as comments; then each
anchor's own text as a comment. No field of the body is filled. It writes
nothing.

--pending --model <id> [<unit> ...] checks the run's state for <id>, as
--stage does before a call, and prints each <unit>, or with none, every
unit of units.yaml with no manifest line, in its order, one per line.
stages/02-extract/run.sh calls the model for these.

--total prints how many records the manifest's lines list, once every
unit of units.yaml has a line, and nothing before (a total over some units
is a unit's count by subtraction). Nothing either when there is no
manifest.

Exit 0: printed, or staged. Exit 1: --stage's refusal of the model's
output, a record or unplaced list with a problem; run.sh makes one repair
call and never shows the problems. Exit 1 too: an anchor that names
none. Exit 4: --stage's refusal of a call that failed: a result that
isn't JSON of type result, isn't a success (it names is_error and the
subtype, one the CLI documents or "another"), has no modelUsage key
--model, or has no structured_output; one fixed line, which run.sh makes
one more call on and shows the person when both fail. Exit 3: a stop,
the corpus's or the run's state, which no model call fixes; run.sh
stops. It prints the reason, never a staged path, ID, value or a field
of the manifest: a unit not in units.yaml, or one that already has a
manifest line (M03); units.yaml failing its invariants (C6 extraction's
U codes); an earlier manifest line that doesn't parse (M01), or another
model or prompt sha256; no prompt; a golden record that doesn't parse,
isn't manual, isn't at fetched, isn't named for its ID, or fails C6's
content rules, no golden record, or one not in staging/ byte for byte; a
stored source that refuses; a C6 problem in staging/ or the manifest
that no record of the output causes; a stored file that refuses the
write. Exit 2: usage, not the corpus root, or a file that can't be read
or written. -h or --help prints this.
`

// refusal is a command refused for what it was given, the model's output
// or an anchor: exit 1, each line on stderr. For --stage, a repair call
// may fix it.
type refusal struct{ lines []string }

func (r *refusal) Error() string { return strings.Join(r.lines, "\n") }

func refused(format string, a ...any) error { return &refusal{[]string{fmt.Sprintf(format, a...)}} }

// failure is --stage refused for the call's result: not a success the
// --model answered with structured output. Exit 4, one fixed line that
// holds nothing of the output, so stages/02-extract/run.sh may show it to
// the person; a repair call may fix it.
type failure struct{ line string }

func (f *failure) Error() string { return f.line }

// stop is a command refused for the corpus's state, which no model call
// fixes: exit 3, each line on stderr, naming no proposal's ID or value.
// stages/02-extract/run.sh stops the run on it.
type stop struct{ lines []string }

func (s *stop) Error() string { return strings.Join(s.lines, "\n") }

func stopped(format string, a ...any) error { return &stop{[]string{fmt.Sprintf(format, a...)}} }

// cmd is one run: the source table under a root, the root, the sinks.
type cmd struct {
	corpus         func(string) lookup.Corpus
	root           string
	stdout, stderr io.Writer
}

// fail prints err's lines and returns its exit code: 1 for a refusal or
// an anchor that names none; 4 for a call that failed; 3 for a stop, a
// stored file that refuses (*l0.Conflict) or a source that refuses; 2
// otherwise (not the corpus root, a file that can't be read or written).
func (c *cmd) fail(err error) int {
	var r *refusal
	var f *failure
	var s *stop
	var conflict *l0.Conflict
	lines, code := []string{err.Error()}, 2
	switch {
	case errors.As(err, &r):
		lines, code = r.lines, 1
	case errors.As(err, &f):
		code = 4
	case errors.As(err, &s):
		lines, code = s.lines, 3
	case errors.As(err, &conflict), errors.Is(err, lookup.ErrRefused):
		code = 3
	case errors.Is(err, lookup.ErrNoAnchor):
		code = 1
	}
	for _, l := range lines {
		fmt.Fprintf(c.stderr, "regcorpus extract: %s\n", l)
	}
	return code
}

var sha256Form = regexp.MustCompile(`^[0-9a-f]{64}$`)

// stageArgs is --stage's arguments.
type stageArgs struct {
	unit, model, cli, from string
	attempt                int
	inputs                 []string
}

// Main runs `regcorpus extract` in the corpus root root with args
// (excluding the command name) and returns the exit code (usage). corpus
// is the source table under a root (ecfr.Corpus). Every line goes through
// the sinks, stdout and stderr.
func Main(corpus func(string) lookup.Corpus, root string, args []string, stdout, stderr io.Writer) int {
	c := &cmd{corpus: corpus, root: root, stdout: stdout, stderr: stderr}
	fl := flag.NewFlagSet("regcorpus extract", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	input := fl.String("input", "", "")
	var s stageArgs
	fl.StringVar(&s.unit, "stage", "", "")
	fl.Bool("template", false, "")
	fl.Bool("pending", false, "")
	fl.Bool("total", false, "")
	fl.IntVar(&s.attempt, "attempt", 0, "")
	inputs := fl.String("inputs", "", "")
	fl.StringVar(&s.model, "model", "", "")
	fl.StringVar(&s.cli, "cli", "", "")
	fl.StringVar(&s.from, "from", "", "")
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "regcorpus extract: "+format+"\n", a...)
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
	set := map[string]bool{}
	fl.Visit(func(f *flag.Flag) { set[f.Name] = true })
	// Each mode, the other flags it takes (all of them required) and
	// whether it takes arguments.
	modes := []struct {
		name  string
		flags []string
		args  bool
	}{
		{"input", nil, false},
		{"stage", []string{"attempt", "inputs", "model", "cli", "from"}, false},
		{"template", nil, true},
		{"pending", []string{"model"}, true},
		{"total", nil, false},
	}
	mode := -1
	for i, m := range modes {
		if set[m.name] {
			if mode >= 0 {
				return usageError("--input, --stage, --template, --pending and --total are five modes; name one")
			}
			mode = i
		}
	}
	if mode < 0 {
		return usageError("name --input, --stage, --template, --pending or --total")
	}
	m := modes[mode]
	for _, f := range []string{"attempt", "inputs", "model", "cli", "from"} {
		switch takes := slices.Contains(m.flags, f); {
		case takes && !set[f]:
			return usageError("--%s needs --%s", m.name, f)
		case !takes && set[f]:
			return usageError("--%s is not --%s's", f, m.name)
		}
	}
	if !m.args && fl.NArg() > 0 {
		return usageError("unexpected argument %q; --%s takes none", fl.Arg(0), m.name)
	}
	switch m.name {
	case "input":
		if *input == "" {
			return usageError("--input names no unit")
		}
		return c.input(*input)
	case "stage":
		s.inputs = strings.Split(*inputs, ",")
		switch {
		case s.unit == "":
			return usageError("--stage names no unit")
		case s.attempt < 1:
			return usageError("--attempt is a number from 1")
		case len(s.inputs) != s.attempt:
			return usageError("--inputs holds %d hashes; attempt %d needs one per attempt", len(s.inputs), s.attempt)
		case s.model == "" || s.cli == "" || s.from == "":
			return usageError("--model, --cli and --from are each required")
		}
		for _, h := range s.inputs {
			if !sha256Form.MatchString(h) {
				return usageError("--inputs holds a hash that isn't a sha256 (64 lowercase hex digits)")
			}
		}
		return c.stage(s)
	case "template":
		if fl.NArg() == 0 {
			return usageError("--template names no anchor")
		}
		return c.template(fl.Args())
	case "pending":
		if s.model == "" {
			return usageError("--model names no model")
		}
		return c.pending(s.model, fl.Args())
	}
	return c.total()
}
