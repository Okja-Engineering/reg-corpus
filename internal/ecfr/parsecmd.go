package ecfr

import (
	"fmt"
	"io"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

const parseUsage = `usage: regcorpus parse <section> ...

Writes each named section's derived L0 files from its stored raw XML,
offline, run from the corpus root (R1, R1a; plan step 5, ADR 0013).
<section> is 1024.41, supplement-i/41, 1024.30 or 1024.31; name at least
one. In sources/ecfr/title-12/<section>/ it writes:
  tree.json   the parsed tree (internal/parse), each anchor's node with
              the sha256 of its normalized own text (a Supplement I
              comment heading, or 1024.31's introductory paragraph, no
              anchor, has none)
  text.md     the section, or supplement-i/41's slice, as it reads,
              generated from the tree: its heading (a section's HEAD, or
              the heading that opens the slice), each paragraph and a
              section's citation note, verbatim, with no markup but the
              "# " that starts its heading line
and sets sha256_text in meta.yaml (the sha256 of that heading and the
paragraphs, normalized as one string, a section's citation note left
out) through internal/l0, under the source's lock, keeping every other
field but verified_on and verified_sha256_text: when sha256_text changes,
or verified_on is a date not bound to sha256_text (verified_sha256_text
absent or another), verified_on, if present, is set to null in the same
write, since it vouches for no text this sha256_text names (only fetch
--verify sets a date); and a verified_sha256_text beside a date so set to
null, or beside no date, is removed (ADR 0018).
A file that already holds what would be written is left as it is, so a
re-run changes nothing. Each file it writes is printed ("wrote"), and
each it leaves ("unchanged"); meta.yaml's line gives its sha256_text and,
when it has one, its verified_on and verified_sha256_text, but a
verified_on date the write set to null: the line ends instead with
"verified_on: null" and the rule that set it, "sha256_text changed" or
"it was a date not bound to sha256_text". When the write removed a
verified_sha256_text beside no date, the line ends by saying so. meta
set's line ends in the same words.

supplement-i/41 is Supplement I's official comments on 1024.41 (plan step
8, ADR 0016). Its raw XML is the whole appendix, whose form is checked;
parse keeps the slice from the heading element that opens the comments on
1024.41 ("§ 1024.41—Loss Mitigation Procedures") to the next one that
opens the comments on another section of part 1024 ("§ 1024.42—…",
"Section 1024.38—…") or on an appendix ("Appendix MS …"), or to the
appendix's end. Inside it, an XREF and any other heading element, one
naming 1024.41 among them, are refused. Outside it, before or after,
parse also refuses any other heading element that starts by naming
1024.41 ("§" or "Section", one White_Space character and 1024.41, with no
letter or digit right after it), such as "§ 1024.41(k)(5) continued" or a
second one that opens the comments on 1024.41, and a <P>, heading element
or XREF in the form of a 41() comment heading, starting "41(" or
"Paragraph 41(". A comment on 1024.41 outside the slice, under no form
parse refuses, is neither read nor refused. Each comment heading in the
slice ("41(b)(2)(i) Requirements.", "Paragraph 41(b)(2)(i)(B).")
must name one paragraph of 1024.41's stored tree, checked as text checks
it, each after the one before in its order. A heading is a node of
tree.json with no ID or sha256 of its own (it counts in text.md and
sha256_text); the comments under it are its children, each numbered "1."
and anchored <paragraph>-interp-<n> (1024-41-b-2-i-interp-1), with
sub-items "i." anchored <paragraph>-interp-<n>-<roman>. The slice's
heading is the one that opens it, and it has no citation note. In one of
Supplement I's heading elements, the last LF and up to 12 spaces after it
are layout, not text, when nothing but spaces follows that LF, the LF and
each of those spaces are written as themselves, and no CR, so written,
comes right before the LF; a CR is never layout, and a section's HEAD has
no layout.

1024.31 is read as definitions, as the source table says (plan step 9,
ADR 0017); every other section refuses a paragraph that doesn't start
with a label. Its first <P> must be its introductory paragraph, with no
<I>, starting "For purposes of " and ending ":", or 1024.31 is refused:
a node of tree.json with no ID or sha256 of its own (it counts in
text.md and sha256_text). Each other unlabeled <P> is a definition: one
<I> opening it holds the whole term, ASCII letters and single spaces
only, then one space and "means " or "has the meaning ". It is anchored
by the term in lowercase, a hyphen for each space (1024-31-day), and a
labeled <P> after it is under it, anchored by that ID and its labels
(1024-31-successor-in-interest-1); a letter label there is refused. A
term holding the word "or" or "interp", or with another term's ID, is
refused.

Before writing, parse checks what is stored, as fetch --verify and text
check it (internal/anchors): meta.yaml is in the spec's schema and names
the section as the source table does (cfr, tier, role, source, official),
raw/ holds exactly raw/<source_version_date>.xml, a regular file with
sha256_raw's bytes, there is no overrides.yaml, for supplement-i/41 the
stored 1024.41 passes the check text makes of it, the raw XML parses as
the kind and form the source table says (a section only from <DIV8
TYPE="SECTION">, 1024.31 as definitions and every other section as
labeled paragraphs, supplement-i/41 only from <DIV9 TYPE="APPENDIX">), it
is the section's (its root's N) and interprets the section the table says
(none but for supplement-i/41, whose comments interpret 1024.41), and its
citation note (<CITA>) cites each of version_fr_citations, as meta set
checks a citation. It reads nothing from the network.

Exit 0: written, or already so. Exit 1: refused, with nothing written for
that section: the check above refuses, for supplement-i/41 its check of
1024.41 among it (no meta.yaml: run regcorpus fetch first); the raw XML
doesn't parse, another kind's root among it (the message gives the
parser's line and column), or holds a heading, a paragraph or a citation
note to go in text.md (for supplement-i/41, only the slice's heading and
paragraphs) that text.md can't show as it reads, on one line of its own:
one with a line break in it (in the citation note, anywhere but one LF
ending it), or one that shows as an empty line (nothing but whitespace);
the raw XML is another section's, or interprets another; a citation in
version_fr_citations its citation note doesn't cite; the source directory
holds an overrides.yaml (applying overrides isn't built yet, R1a); a
symlink, a directory or another non-regular file is where tree.json,
text.md, meta.yaml or the raw file goes, or where a directory on the way
should be; or a name differs only in case from meta.yaml, tree.json,
text.md or overrides.yaml, or from a directory on the way.
Exit 2: a usage error (no section, an unknown one, a flag), no
sources/ecfr/title-12/ (not the corpus root), a file that can't be read or
written, or a platform without the lock (darwin and linux have it). A
failure part-way through writing a section may leave the files before it
written; they are printed ("wrote"), and a re-run writes the rest. Each
section is parsed whatever another's outcome; when they fail differently
the larger code wins (2 over 1).
`

// ParseMain runs `regcorpus parse` with args (excluding the command name) in
// the current directory and returns the exit code: 0 ok, 1 a section
// refused, with nothing written for that section, 2 usage or a file it
// can't read or write; the larger code when sections fail differently.
func ParseMain(args []string, stdout, stderr io.Writer) int {
	return parseMain(".", args, stdout, stderr)
}

// parseMain is ParseMain in root. The command is the chief of staff's
// choice (ADR 0013, F7): plan step 5 derives tree.json, text.md and
// sha256_text offline from committed raw XML, and fetch needs the network.
// Its handler is here, as meta set's is, because the source table is; the
// work is internal/anchors', which takes an l0.Source and never imports this
// package, so plan step 6's fetch --verify, here, can call it.
func parseMain(root string, args []string, stdout, stderr io.Writer) int {
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "regcorpus parse: "+format+"\n", a...)
		sink.Print(stderr, parseUsage)
		return 2
	}
	if len(args) > 0 && (args[0] == "-h" || args[0] == "-help" || args[0] == "--help") {
		sink.Print(stdout, parseUsage)
		return 0
	}
	if len(args) == 0 {
		return usageError("no section; name one or more of %s", strings.Join(names(), ", "))
	}
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			return usageError("%q: parse takes no flags", a)
		}
	}
	srcs, err := selectSources(args)
	if err != nil {
		fmt.Fprintf(stderr, "regcorpus parse: %v\n", err)
		return 2
	}
	if err := checkRoot(root, "parse"); err != nil {
		fmt.Fprintf(stderr, "regcorpus parse: %v\n", err)
		return exitCode(err)
	}
	code := 0
	for _, s := range srcs {
		w, err := parseSource(root, s)
		st := s.stored()
		for _, f := range []struct {
			changed bool
			path    string
		}{
			{w.Tree, st.TreePath()},
			{w.Text, st.TextPath()},
			{w.Meta, st.MetaPath() + ": " + parsedFields(w)},
		} {
			switch {
			case f.changed:
				fmt.Fprintf(stdout, "%s: wrote %s\n", s.Name, f.path)
			case err == nil:
				fmt.Fprintf(stdout, "%s: unchanged %s\n", s.Name, f.path)
			}
		}
		if err != nil {
			fmt.Fprintf(stderr, "regcorpus parse: %s: %v\n", s.Name, err)
			code = max(code, exitCode(err))
		}
	}
	return code
}

// parsedFields is what parse prints of w.MetaYAML, the meta.yaml it left:
// its sha256_text and, when it has one, its verified_on and
// verified_sha256_text (verifiedFields), but a date the writer's rule set
// to null, then what that rule changed, in the words meta set ends its
// line with (ruleTail): a date it set to null, with the rule that did (a
// new sha256_text: the owner's call Q5, 2026-11-28, on the chief of
// staff's round-2 ruling §1, ADR 0015; or a date not bound to sha256_text,
// ADR 0018), or a verified_sha256_text beside no date it removed (ADR
// 0018). A verified_sha256_text beside a date set to null goes with the
// date, and the line doesn't name it.
func parsedFields(w anchors.Written) string {
	line := fieldLine(w.MetaYAML, "sha256_text")
	if _, ok := field(w.MetaYAML, "verified_on"); ok && w.Nulled == l0.NotNulled {
		line += ", " + verifiedFields(w.MetaYAML)
	}
	return line + ruleTail(w.Wrote)
}

// parseSource writes s's derived files under root (anchors.Write). On an
// error, the files written before it are in what it returns.
func parseSource(root string, s Source) (anchors.Written, error) {
	return anchors.Write(root, s.stored())
}
