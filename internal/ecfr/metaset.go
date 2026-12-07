package ecfr

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

const metaUsage = `usage: regcorpus meta set <section> version_effective_date YYYY-MM-DD
       regcorpus meta set <section> version_fr_citations "<vol> FR <page>" ...

Sets one of plan step 3's two fields in a stored source's meta.yaml,
sources/ecfr/title-12/<section>/meta.yaml, run from the corpus root (R1).
<section> is 1024.41, supplement-i/41, 1024.30 or 1024.31. meta.yaml is
rewritten through internal/meta and internal/l0, under the source's lock:
the field named is set and every other field is kept as it is, but that
the write sets a verified_on date not bound to sha256_text to null and
removes a verified_sha256_text beside it or beside no date, as every
write of meta.yaml does (ADR 0018). The line then says what that changed:
"verified_on: null" and why, or that a verified_sha256_text beside no
date was removed; one beside the date set to null goes with the date and
is not named. Setting the value a field already has writes nothing unless
it clears such a date or hash. Every other field is written by the
command that computes it (fetch, and the commands of later plan steps),
never by meta set.

Before setting either field, meta set checks what is stored, as fetch does:
meta.yaml is in the spec's schema and names the section as the source table
does (cfr, tier, role, source, official), and raw/ holds exactly
raw/<source_version_date>.xml, a regular file with sha256_raw's bytes;
and that raw file is one well-formed XML document whose root element is
the section's (<DIV8 TYPE="SECTION" N="<section>">, or for
supplement-i/41 <DIV9 TYPE="APPENDIX" N="Supplement I to Part 1024">),
the check fetch makes before storing a body (ADR 0018).

  version_effective_date YYYY-MM-DD
        the effective date of the change that produced this version, as
        given; only its form is checked
  version_fr_citations "<vol> FR <page>" ...
        replaces the list with the citations given, in that order, each once.
        Each must be cited in a citation note (<CITA>) of that raw XML. This
        checks only that the note cites it, not which amendment it is.

Exit 0: set, or already that value. Exit 1: refused by what is stored: no
meta.yaml (run regcorpus fetch first), or one not in the spec's schema or
naming another source; raw/ not holding exactly the raw file meta.yaml
describes, with its bytes; a symlink or a file in place of meta.yaml, the
raw file or a directory on the way; a name that differs only in case from
meta.yaml, tree.json, text.md or overrides.yaml, or from a directory on the
way; raw XML that is not well-formed or whose root element isn't the
section's (the check fetch makes before storing a body), or, when setting
citations, a citation the note doesn't cite. Nothing is written.
Exit 2: a usage error (no such section, any other field, a flag, a value not
of its field's type, a citation given twice), no sources/ecfr/title-12/ (not
the corpus root), a file that can't be read or written, or a platform
without the lock (darwin and linux have it).
`

// The fields meta set writes (plan step 3). The command is the chief of
// staff's choice for setting them through the one writer (ADR 0010).
const (
	keyEffective = "version_effective_date"
	keyCitations = "version_fr_citations"
)

// MetaMain runs `regcorpus meta` with args (excluding the command name) in the
// current directory and returns the exit code: 0 ok, 1 refused by what is
// stored, 2 usage or a file it can't read or write.
func MetaMain(args []string, stdout, stderr io.Writer) int {
	return metaMain(".", args, stdout, stderr)
}

func metaMain(root string, args []string, stdout, stderr io.Writer) int {
	usageError := func(err error) int {
		fmt.Fprintf(stderr, "regcorpus meta: %v\n", err)
		sink.Print(stderr, metaUsage)
		return 2
	}
	isHelp := func(a string) bool { return a == "-h" || a == "-help" || a == "--help" }
	switch {
	case len(args) > 0 && isHelp(args[0]), len(args) > 1 && args[0] == "set" && isHelp(args[1]):
		sink.Print(stdout, metaUsage)
		return 0
	case len(args) == 0:
		return usageError(errors.New("no subcommand"))
	case args[0] != "set":
		return usageError(fmt.Errorf("unknown subcommand %q", args[0]))
	case len(args) < 3:
		return usageError(errors.New("set takes a section, a field and its value"))
	}
	for _, a := range args[1:] {
		if strings.HasPrefix(a, "-") {
			return usageError(fmt.Errorf("%q: meta set takes no flags", a))
		}
	}
	s, ok := sourceNamed(args[1])
	if !ok {
		fmt.Fprintf(stderr, "regcorpus meta: unknown section %q (known: %s)\n", args[1], strings.Join(names(), ", "))
		return 2
	}
	st, err := parseSetting(args[2], args[3:])
	if err != nil {
		return usageError(err)
	}
	if err := checkRoot(root, "meta set"); err != nil {
		fmt.Fprintf(stderr, "regcorpus meta: %v\n", err)
		return exitCode(err)
	}
	line, err := st.apply(root, s)
	if line != "" {
		fmt.Fprintln(stdout, s.Name+": "+line)
	}
	if err != nil {
		fmt.Fprintf(stderr, "regcorpus meta: %s: %v\n", s.Name, err)
		return exitCode(err)
	}
	return 0
}

// setting is one meta set: the field, and set, which puts its value in m
// after checking it against raw, the raw XML m describes, at slash path
// rawPath.
type setting struct {
	key string
	set func(m *meta.Meta, raw []byte, rawPath string) error
}

// parseSetting reads the field and the values given for it. Only step 3's
// two fields are set here; a value not of its field's type is an error.
func parseSetting(key string, vals []string) (setting, error) {
	switch key {
	case keyEffective:
		if len(vals) != 1 {
			return setting{}, fmt.Errorf("%s takes one date, YYYY-MM-DD; got %d values", key, len(vals))
		}
		d, err := meta.ParseDate(vals[0])
		if err != nil {
			return setting{}, fmt.Errorf("%s: %w", key, err)
		}
		return setting{key, func(m *meta.Meta, _ []byte, _ string) error {
			m.VersionEffectiveDate = d
			return nil
		}}, nil
	case keyCitations:
		cites, err := meta.ParseCitations(vals)
		if err != nil {
			return setting{}, fmt.Errorf(`%s takes one or more citations, "<vol> FR <page>", each once: %w`, key, err)
		}
		return setting{key, func(m *meta.Meta, raw []byte, rawPath string) error {
			if err := anchors.Cited(raw, rawPath, cites); err != nil {
				return err
			}
			m.VersionFRCitations = cites
			return nil
		}}, nil
	}
	if slices.Contains(meta.Fields(), key) {
		return setting{}, fmt.Errorf("meta set sets only %s and %s, not %s: every other field is written by the command that computes it", keyEffective, keyCitations, key)
	}
	return setting{}, fmt.Errorf("unknown field %q; meta set sets %s or %s", key, keyEffective, keyCitations)
}

// apply sets st's field in s's meta.yaml under root through l0.Update, which
// checks what is stored first, then the raw root (storedRoot), and keeps
// every other field but an unbound date, set to null with any hash beside it
// removed, or a stray hash, removed, and returns the line to print: "wrote"
// or, when meta.yaml already says it, "unchanged", with the field's line,
// then the date set to null or the stray hash removed, not a hash removed
// with its date (ruleTail; ADR 0018). The line is "wrote" beside an error
// too when meta.yaml landed and only its directory's sync failed
// (l0.Said), and "" when nothing was written.
func (st setting) apply(root string, s Source) (string, error) {
	b, w, err := update(root, s.stored(), func(m *meta.Meta, raw []byte, _ l0.State) (*l0.Derived, error) {
		rawPath := s.stored().RawPath(m.SourceVersionDate)
		if err := storedRoot(s, rawPath, raw); err != nil {
			return nil, err
		}
		return nil, st.set(m, raw, rawPath)
	})
	verb, ok := l0.Said(w.Meta, err, "wrote")
	if !ok {
		return "", err
	}
	return verb + " " + s.stored().MetaPath() + ": " + fieldLine(b, st.key) + ruleTail(w), err
}

// ruleTail is what every command that writes meta.yaml through l0.Update
// (meta set, parse) ends its meta.yaml line with when the writer's rule
// changed what the command left (w): a verified_on date it set to null, with
// the rule that did (a new sha256_text, ADR 0015, or a date not bound to
// sha256_text), or a verified_sha256_text beside no date it removed (ADR
// 0018); else "". meta set never changes sha256_text.
func ruleTail(w l0.Wrote) string {
	switch {
	case w.Nulled == l0.NewText:
		return "; verified_on: null (sha256_text changed; ADR 0015)"
	case w.Nulled == l0.Unbound:
		return "; verified_on: null (it was a date not bound to sha256_text; ADR 0018)"
	case w.Removed:
		return "; verified_sha256_text removed (it stood beside no verified_on date; ADR 0018)"
	}
	return ""
}

// verifiedFields is verified_on's line in b, a meta.yaml Marshal wrote (or
// "verified_on absent"), then, when b has one, verified_sha256_text's: the
// pair fetch --verify writes (ADR 0018).
func verifiedFields(b []byte) string {
	line := fieldLine(b, "verified_on")
	if h, ok := field(b, "verified_sha256_text"); ok {
		line += ", " + h
	}
	return line
}

// fieldLine is key's line in b, a meta.yaml Marshal wrote, or "<key>
// absent".
func fieldLine(b []byte, key string) string {
	if l, ok := field(b, key); ok {
		return l
	}
	return key + " absent"
}

// field is key's line in b, a meta.yaml Marshal wrote, and whether b has
// one.
func field(b []byte, key string) (string, bool) {
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, key+": ") {
			return l, true
		}
	}
	return "", false
}
