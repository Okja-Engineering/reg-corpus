package lookup

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

const textUsage = `usage: regcorpus text [--json] <anchor>

Prints one L0 anchor's own text, verbatim, with its sha256, its children's
anchor IDs, for a paragraph of 1024.41 the IDs of the official comments on
it, and its source's meta.yaml (R8; plan step 7, ADR 0015), offline, run
from the corpus root. <anchor> is one anchor ID, matched exactly and
case-sensitively: the section with "." made "-", then the label path
joined by "-", e.g. 1024-41-b-2-i-B, or 1024-41-c-2-v-A-1 for the italic
level. No other form is read: not 1024.41(b)(2)(i)(B), not 1024-41-B for
1024-41-b. Today 1024.41's anchors resolve, and Supplement I's official
comments on them (plan step 8, ADR 0016): the paragraph's ID, "interp" and
the comment's number, e.g. 1024-41-b-2-i-interp-1, and for a sub-item its
roman numeral, e.g. 1024-41-b-interp-1-ii, read from supplement-i/41. A
comment heading is no anchor. 1024.30's anchors resolve, and 1024.31's
(plan step 9, ADR 0017): a definition's ID is the section's, then its
term's slug, the term in lowercase with a hyphen for each space, e.g.
1024-31-day (never 1024-31-Day), and a labeled paragraph under it adds its
labels, e.g. 1024-31-successor-in-interest-1. 1024.31's introductory
paragraph is no anchor.

It prints, a line each:
  the anchor ID
  its own text as regcorpus parse derives it from the raw XML and
  tree.json holds it: label and heading included, children excluded,
  never normalized or wrapped
  an empty line
  sha256: the sha256 of its normalized own text, as tree.json holds it
  children: its children's anchor IDs in document order, or none (their
  text is not printed: text one of them to read it)
  comments: for a paragraph of a section whose official comments the
  corpus keeps (today 1024.41), the IDs of the comments on it in
  document order, or none; no such line for a comment, or for a
  paragraph of any other section
  meta.yaml: the source's meta.yaml path
  then each line of that meta.yaml, as stored
--json prints one line instead: a JSON object with the keys anchor, text,
sha256, children (an array), comments (an array, only where the comments
line is printed), meta_path and meta (meta.yaml's fields in its
order, each a string but official, a boolean, and version_fr_citations, an
array; verified_on null when null). Every line goes through the sink: a
control character, U+2028 or U+2029 in a text is written escaped, as \xNN
or \uNNNN (so a text's own backslash reads alike: --json is the
unambiguous form), or in --json as a JSON escape. --json is a boolean flag
as Go's flag package reads one: --json=false turns it off, and the last
one given wins. -h or --help prints this and exits 0.

It reads the source's meta.yaml, raw XML (raw/<source_version_date>.xml),
tree.json and text.md, and nothing under registry/ or staging/, nothing
from the network, and writes nothing. Before printing it checks the
source as fetch --verify checks it, deriving it again
from its raw XML, so the anchor ID resolves only to the own text parse
derives for the node it names: meta.yaml is in the spec's schema; there is
no overrides.yaml (applying overrides isn't built yet, R1a); the raw XML
builds as the source's kind (a section, or Supplement I's appendix) and
in its form (1024.31 as definitions, every other section as labeled
paragraphs), is the source's section (its root's N) and interprets what
the source does, each as the source table says; and tree.json and text.md
are, byte for byte, what parse derives from it; and then, as neither of
them does, that a verified_on date is bound to sha256_text (ADR 0018). Of
the meta.yaml it prints, these fields are checked: cfr, tier, role,
source and official name the source as the source table does;
source_version_date names the one raw file raw/ holds; sha256_raw is that
file's sha256; each of version_fr_citations is cited in the raw XML's
citation note (<CITA>), as meta set checks a citation; and sha256_text is
what parse derives from it; and verified_on, if it is a date, is bound to
it: verified_sha256_text, which fetch --verify writes with the date, is
equal to sha256_text (ADR 0018). These are printed as stored, checked for
form only: version_effective_date, retrieved_at and
ecfr_up_to_date_as_of, which fetch and meta set write. verified_on (a
date, null or absent) and verified_sha256_text are printed as stored once
that check passes; only fetch --verify vouches for verified_on, by
comparing govinfo's text. A verified_sha256_text beside no date is
printed as stored; the next write of meta.yaml removes it. A comment is
read from supplement-i/41, checked alike, and 1024.41 with it, against
which its headings resolve; a paragraph's comments line reads and checks
supplement-i/41 too, so a paragraph of 1024.41 prints nothing while
either refuses or holds a verified_on date not bound to its sha256_text;
a comment checks only supplement-i/41's date.

Exit 0: printed. Exit 1, with nothing printed: no such anchor in the
source the ID names or, for a comment's, in supplement-i/41 (an unknown
label, another case, a section's own ID such as 1024-41 or 1024-31, an
"interp" segment under 1024.30 or 1024.31); or a stored file refuses: the
check above refuses (a stored file that isn't what parse derives says to
run regcorpus parse; no meta.yaml, to run regcorpus fetch first), a
symlink, a directory or another non-regular file is where meta.yaml, the
raw file, tree.json or text.md goes, a symlink or a file is where a
directory on the way should be, or a name differs only in case from
meta.yaml, tree.json, text.md or overrides.yaml, or from a directory on
the way; or the meta.yaml it would print, or for a paragraph of 1024.41
supplement-i/41's, holds a verified_on date not bound to its sha256_text
(run regcorpus fetch --verify to renew it, or regcorpus parse to clear
it). Exit 2: a usage error (no anchor, more than one, a flag but
--json and -h), an argument that names no source (an anchor ID starts
with its section's: 1024-41, 1024-30 or 1024-31, which the message
lists), no sources/ecfr/title-12/ (not the corpus root), a file that
can't be read, or a write to stdout that fails. A reader that closes the
pipe before text writes ends the process by SIGPIPE, as with any Go
program (141 in a shell), and a stdout closed with >&- is /dev/null to
Go's runtime, so that run exits 0.
`

// TextMain runs `regcorpus text [--json] <anchor>` in c with args
// (excluding the command name) and returns the exit code: 0 printed; 1 no
// such anchor, a stored file that refuses, or a verified_on date not bound
// to sha256_text (*l0.Conflict); 2 usage, not
// the corpus root, an argument that names no source, or a file it can't
// read (exitCode). It resolves and renders
// everything before it prints, so on an error stdout holds nothing; each
// line it prints is one Write, and --json's one line one Write. A write to
// stdout that fails is cmd/regcorpus's to decide, from the sink: exit 2
// (round 1 of PR #11, §3). It handles no signal: a reader that closes the
// pipe before it writes ends the process by SIGPIPE (exit 141 in a shell),
// and a stdout closed with >&- is /dev/null to Go's runtime, exit 0 (round
// 2, §4).
func TextMain(c Corpus, args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("regcorpus text", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	asJSON := fl.Bool("json", false, "")
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "regcorpus text: "+format+"\n", a...)
		sink.Print(stderr, textUsage)
		return 2
	}
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			sink.Print(stdout, textUsage)
			return 0
		}
		return usageError("%v", err)
	}
	switch fl.NArg() {
	case 0:
		return usageError("no anchor; name one, e.g. 1024-41-b-2-i-B")
	case 1:
	default:
		return usageError("%d arguments; text takes one anchor, after any flag", fl.NArg())
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "regcorpus text: %v\n", err)
		return exitCode(err)
	}
	a, err := c.Anchor(fl.Arg(0))
	if err != nil {
		return fail(err)
	}
	if *asJSON {
		if err := a.writeJSON(stdout); err != nil {
			return fail(err)
		}
		return 0
	}
	out, err := a.lines()
	if err != nil {
		return fail(err)
	}
	for _, l := range out {
		io.WriteString(stdout, l)
	}
	return 0
}

// exitCode is 1 for an anchor a lookup can't print (no such anchor) and
// for a stored file that refuses (*l0.Conflict); 2 for a root that isn't
// the corpus root, an ID that names no source and anything else.
func exitCode(err error) int {
	var c *l0.Conflict
	switch {
	case errors.Is(err, ErrNotRoot), errors.Is(err, ErrNoSource):
		return 2
	case errors.Is(err, ErrNoAnchor), errors.As(err, &c):
		return 1
	}
	return 2
}
