package anchors

import (
	"errors"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// derive is the one derivation of a stored source (round 2 of PR #11,
// §2): s's raw XML, which l0's Stored check has just read (its identity
// and raw file: step 1), derived as regcorpus parse derives it, refusing,
// in this order, each refusal an *l0.Conflict, with nothing written (derive
// writes nothing, and its callers write nothing after a refusal):
//  2. an overrides.yaml in s's directory, whatever it is, as Read found it
//     (l0.State.Overrides), since applying overrides isn't built (R1a) and
//     a text built without one would drop a reviewed fix;
//  3. raw XML that BuildAs refuses, read in s's form (s.Form, mapped by
//     parseForm; an unknown one is refused too, naming the raw file),
//     named with the raw file and BuildAs's error (the parser's location,
//     or where text.md would break a line or show an empty one), another
//     kind's root than s's among it: a section, labeled or definitions, is
//     read only as <DIV8 TYPE="SECTION">, a slice only as <DIV9
//     TYPE="APPENDIX"> (parse.ParseAs; PR #13's round 3, §1; ADR 0017);
//  4. raw XML of another section than s's (s.Section, the root's N), or a
//     tree that interprets another section than s does (s.Interprets'
//     Section; nothing, for a section), whatever section's check on is;
//  5. a version_fr_citations its citation note doesn't cite (Cited, the
//     check meta set makes, ADR 0011).
//
// For a slice of Supplement I (s.Interprets), step 3 builds the raw XML
// against the section it interprets as this check vouches for that
// section (CheckStored, the chief of staff's F8; plan step 8, ADR 0016):
// a refusal of that section is a refusal of s, naming both. on is that
// check when the caller has just made it (CheckStoredOn: a regcorpus text
// call's comments line alone, so that a call checks the section once; PR
// #13's round 1, §9); nil, and derive makes it. An on with no tree, which
// only CheckStoredOn can be handed, is a check of nothing, so s's tree
// would interpret nothing: step 4's refusal, made before anything is
// built (the chief of staff's M-B ruling, ADR 0017).
//
// The form and the tree it builds with come from two fields: the form
// from s.Form, the tree from s.Interprets. derive checks neither against
// the other: ParseAs refuses a form and a tree that don't go together (the
// comments form with no tree, or another form with one), and that is step
// 3's refusal, a conflict like any other (the chief of staff's M2 ruling).
//
// Write, regcorpus parse's writer, is its write half; Check, step 6, is
// its check half. end is how the caller ends refusals 2 and 3, so each
// command keeps its own words (round 3 of PR #11, §1), but for those of
// the section a slice interprets, which always end as CheckStored's do
// (checkEnding).
func derive(root string, s l0.Source, st l0.State, raw []byte, end ending, on *Derived) (*Derived, error) {
	if st.Overrides() {
		return nil, l0.Conflictf("%s exists, and applying overrides isn't built yet: the first source that needs a reviewed override builds it%s", s.OverridesPath(), end.overrides)
	}
	rawPath := s.RawPath(st.Meta.SourceVersionDate)
	form, ok := parseForm(s.Form)
	if !ok {
		return nil, l0.Conflictf("%s: unknown form %d%s", rawPath, int(s.Form), end.build)
	}
	var tree *parse.Tree
	interprets := ""
	if s.Interprets != nil {
		interprets = s.Interprets.Section
		if on == nil {
			reg, _, err := CheckStored(root, *s.Interprets, s.Name+"'s comment headings resolve only against what it derives again")
			var c *l0.Conflict
			if errors.As(err, &c) {
				return nil, l0.Conflictf("%s's comment headings resolve against %s, which refuses: %v", s.Name, s.Interprets.Name, err)
			}
			if err != nil {
				return nil, err
			}
			on = reg
		}
		if on.Tree == nil {
			return nil, l0.Conflictf("%s is read as %s, but its tree interprets %q, not %q; nothing is written (R1)", rawPath, s.Name, "", interprets)
		}
		tree = on.Tree
	}
	d, err := BuildAs(raw, parse.As{Form: form, On: tree})
	if err != nil {
		return nil, l0.Conflictf("%s: %v%s", rawPath, err, end.build)
	}
	if d.Tree.Section != s.Section {
		return nil, l0.Conflictf("%s is section %q's raw XML, not %s's; nothing is written (R1)", rawPath, d.Tree.Section, s.Section)
	}
	if d.Tree.Interprets != interprets {
		return nil, l0.Conflictf("%s is read as %s, but its tree interprets %q, not %q; nothing is written (R1)", rawPath, s.Name, d.Tree.Interprets, interprets)
	}
	if err := Cited(raw, rawPath, st.Meta.VersionFRCitations); err != nil {
		return nil, err
	}
	return d, nil
}

// parseForm is the parse.Form f names: the one mapping from the source
// table's form (l0.Form, which internal/l0 defines and never reads) to the
// parser's, each by its name, so internal/l0 imports nothing for it (ADR
// 0010; ADR 0017). ok is false for any other value.
func parseForm(f l0.Form) (parse.Form, bool) {
	switch f {
	case l0.FormLabeled:
		return parse.Labeled, true
	case l0.FormDefinitions:
		return parse.Definitions, true
	case l0.FormComments:
		return parse.Comments, true
	}
	return 0, false
}

// ending is how a caller of derive ends its overrides refusal (after "the
// first source that needs a reviewed override builds it") and its BuildAs
// refusal (after the raw file and BuildAs's error).
type ending struct{ overrides, build string }

var (
	// parseEnding is regcorpus parse's, its words before round 2.
	parseEnding = ending{
		overrides: " (R1a). Parsing as if it weren't there would drop its fixes, so nothing is written",
	}
	// checkEnding is fetch --verify's, its words before round 2, which
	// regcorpus text uses too, and fetch --latest on a slice of Supplement
	// I, and the check of the section a slice interprets (derive), whatever
	// the command.
	checkEnding = ending{
		overrides: ", and fetch --verify then lists them (R1a); nothing is written",
		build:     "; nothing is written",
	}
)

// Check is the one check of a stored source before fetch --verify vouches
// for it (internal/ecfr, inside l0.Update, whose Stored check is step 1)
// and, through CheckStored, before regcorpus text prints from it (its
// comments line through CheckStoredOn), before fetch --latest compares a
// slice of Supplement I, and before derive resolves a slice's headings
// against the section it interprets. Given
// what l0.Read found (st) and the raw XML l0.State.Stored returned, it
// derives the source (derive: steps 2 to 5), then, step 6, refuses unless
// the stored tree.json, text.md and sha256_text are what that derives
// (Derived.Stale), naming each that isn't, and that regcorpus parse
// regenerates them; use says what the caller does only with what it
// derives again, as the refusal reads ("fetch --verify vouches only for
// what it derives again"). It returns what it derived. Every refusal is an
// *l0.Conflict; a derived file it can't read is an error as is, and so is
// any file or directory of the section a slice interprets that derive's
// check of it can't read.
func Check(root string, s l0.Source, st l0.State, raw []byte, use string) (*Derived, error) {
	return check(root, s, st, raw, use, nil)
}

// check is Check with on, what derive's section check would make, when
// the caller holds it (CheckStoredOn), else nil.
func check(root string, s l0.Source, st l0.State, raw []byte, use string, on *Derived) (*Derived, error) {
	d, err := derive(root, s, st, raw, checkEnding, on)
	if err != nil {
		return nil, err
	}
	stale, err := d.Stale(root, s, st)
	if err != nil {
		return nil, err
	}
	if len(stale) > 0 {
		return nil, l0.Conflictf("%s: missing, or not what regcorpus parse derives from %s, and %s: run regcorpus parse %s to regenerate them; nothing is written (R1)",
			strings.Join(stale, ", "), s.RawPath(st.Meta.SourceVersionDate), use, s.Name)
	}
	return d, nil
}

// CheckStored is Check for a caller that reads s outside l0.Update; it
// takes no lock of s and writes nothing itself (derive's caller may hold
// the lock of a slice that interprets s, and write that slice's files): it
// reads s under root (l0.Read) and makes the Stored check (step
// 1: meta.yaml names s, and raw/ holds exactly the raw file it describes,
// with sha256_raw's bytes), then Check. It returns what it derived and the
// meta.yaml it read. Every writer replaces a whole file by rename, so a
// file it reads is never half written, and one replaced between two reads
// differs from what it derives, and is refused.
func CheckStored(root string, s l0.Source, use string) (*Derived, *meta.Meta, error) {
	return checkStored(root, s, use, nil)
}

// CheckStoredOn is CheckStored for a slice of Supplement I, s, when the
// caller has just checked the section it interprets: on is what
// CheckStored of s.Interprets returned, and s's comment headings resolve
// against on's tree, so the caller's one check of that section serves both
// (regcorpus text on a paragraph of 1024.41 and its comments line; PR
// #13's round 1, §9).
func CheckStoredOn(root string, s l0.Source, on *Derived, use string) (*Derived, *meta.Meta, error) {
	return checkStored(root, s, use, on)
}

func checkStored(root string, s l0.Source, use string, on *Derived) (*Derived, *meta.Meta, error) {
	st, err := l0.Read(root, s)
	if err != nil {
		return nil, nil, err
	}
	raw, err := st.Stored(root, s)
	if err != nil {
		return nil, nil, err
	}
	d, err := check(root, s, st, raw, use, on)
	if err != nil {
		return nil, nil, err
	}
	return d, st.Meta, nil
}
