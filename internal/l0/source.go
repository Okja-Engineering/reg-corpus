package l0

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// Form is how internal/anchors reads a source's raw XML (plan step 9, ADR
// 0017): its caller takes it from the source table (internal/ecfr,
// sources.go), and internal/anchors maps it to internal/parse's form. This
// package never reads it, and imports nothing for it.
type Form int

// The forms: a section of labeled paragraphs, the zero value; 1024.31's
// definitions; and a slice of Supplement I's comments.
const (
	FormLabeled Form = iota
	FormDefinitions
	FormComments
)

// Source is a stored L0 source as its writers see it: its directory, who
// its meta.yaml must say it is, the N its raw XML's root must have, the
// name a command takes it by, the form its raw XML is read in, and, for a
// slice of Supplement I, the section it interprets. Its caller takes CFR,
// Tier, Role, Section, Name, Form and Interprets from the source table
// (internal/ecfr, sources.go).
type Source struct {
	Dir  string // slash path from the corpus root, e.g. sources/ecfr/title-12/1024.41
	CFR  string
	Tier meta.Tier
	Role meta.Role
	// Section is the N its raw XML's root element must have
	// (parse.Tree.Section): a section's number, e.g. 1024.41, or for a slice
	// of Supplement I "Supplement I to Part 1024"; Name is the source table's name
	// for it, which a refusal tells a person to run regcorpus parse with.
	// This package never reads either: internal/anchors checks a source's
	// raw XML against Section and names the source by Name (round 2 of PR
	// #11, §2).
	Section, Name string
	// Form is how its raw XML is read: FormLabeled, the zero value, for a
	// section of labeled paragraphs; FormDefinitions for 1024.31;
	// FormComments for a slice of Supplement I (plan step 9, ADR 0017).
	// This package never reads it either.
	Form Form
	// Interprets is, for a slice of Supplement I (plan step 8, ADR 0016),
	// the stored section whose paragraphs its comment headings resolve
	// against, as internal/anchors checks that section (anchors.CheckStored;
	// the chief of staff's F8); nil for a section. It is also the section
	// its tree must interpret (PR #13's round 3, §1); Form says the kind its
	// raw XML is read as. This package never reads it either.
	Interprets *Source
}

// Identity is the part of s's meta.yaml that names the source: cfr, tier
// and role from the source table; source ecfr and official false, as for
// every L0 source (R1: eCFR is not an official edition).
func (s Source) Identity() meta.Meta {
	return meta.Meta{CFR: s.CFR, Tier: s.Tier, Role: s.Role, Source: meta.SourceECFR, Official: false}
}

// The names of the files a source's directory holds beside raw/ (spec
// "Granularity"). Read finds them by exact name (exactly, which RealDirs
// uses for directories): a name that differs from one only in case is
// refused, since a case-insensitive filesystem (APFS, the default on macOS)
// would read and write it as that file while git records another name.
const (
	metaName      = "meta.yaml"
	treeName      = "tree.json"
	textName      = "text.md"
	overridesName = "overrides.yaml"
)

// MetaPath is s's meta.yaml, by slash path from the corpus root.
func (s Source) MetaPath() string { return path.Join(s.Dir, metaName) }

// RawDir is s's raw/ directory, by slash path from the corpus root.
func (s Source) RawDir() string { return path.Join(s.Dir, "raw") }

// RawPath is s's raw XML for the version dated d, raw/<d>.xml, by slash path
// from the corpus root.
func (s Source) RawPath(d meta.Date) string { return path.Join(s.RawDir(), string(d)+".xml") }

// TreePath, TextPath and OverridesPath are s's tree.json, text.md and
// overrides.yaml, by slash path from the corpus root (spec "Granularity").
func (s Source) TreePath() string      { return path.Join(s.Dir, treeName) }
func (s Source) TextPath() string      { return path.Join(s.Dir, textName) }
func (s Source) OverridesPath() string { return path.Join(s.Dir, overridesName) }

// identity is the comparable form of the fields Identity sets.
type identity struct {
	cfr      string
	tier     meta.Tier
	role     meta.Role
	source   meta.Source
	official bool
}

func identityOf(m meta.Meta) identity {
	return identity{m.CFR, m.Tier, m.Role, m.Source, m.Official}
}

func (id identity) String() string {
	return fmt.Sprintf("cfr %q, tier %s, role %s, source %s, official %t", id.cfr, id.tier, id.role, id.source, id.official)
}

// State is what s's directory holds, read once: every entry in raw/,
// whatever its name or type, its meta.yaml (Meta nil when there is none), and
// which of meta.yaml, tree.json, text.md and overrides.yaml it holds, by
// exact name.
type State struct {
	Raw       []fs.DirEntry
	Meta      *meta.Meta
	metaBytes []byte
	files     map[string]fs.DirEntry
}

// Read reads s's directory under root: its entries, the entries of raw/ and
// meta.yaml, through real directories only, each by its exact name
// (RealDirs). It finds meta.yaml, tree.json, text.md and overrides.yaml by
// exact name among the directory's entries, as Stored finds the raw file,
// and an entry whose name differs from one of them only in case
// ("TREE.JSON"), whatever it is, is a *Conflict: a case-insensitive
// filesystem would read and write it as that file while git records
// another name. A meta.yaml that isn't a regular file in the spec's
// schema (meta.Parse) is a *Conflict: no command replaces one it can't read.
// A directory or file it can't read is an error as is (exit 2).
func Read(root string, s Source) (State, error) {
	if err := RealDirs(root, s.RawDir()); err != nil {
		return State{}, err
	}
	ents, err := readDir(root, s.Dir)
	if err != nil {
		return State{}, err
	}
	st := State{files: map[string]fs.DirEntry{}}
	for _, name := range []string{metaName, treeName, textName, overridesName} {
		e, err := exactly(ents, s.Dir, name)
		if err != nil {
			return State{}, err
		}
		if e != nil {
			st.files[name] = e
		}
	}
	if st.Raw, err = readDir(root, s.RawDir()); err != nil {
		return State{}, err
	}
	e, ok := st.files[metaName]
	switch {
	case !ok:
		return st, nil
	case !e.Type().IsRegular():
		return State{}, Conflictf("%s is not a regular file; meta.yaml is read and written only as one (R1)", s.MetaPath())
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(s.MetaPath())))
	if err != nil {
		return State{}, err
	}
	m, err := meta.Parse(b)
	if err != nil {
		return State{}, Conflictf("%s: %v. It is not a meta.yaml in the spec's schema as internal/meta writes it, and no command replaces one (R1)", s.MetaPath(), err)
	}
	st.Meta, st.metaBytes = &m, b
	return st, nil
}

// names is Stored's first check: st has a meta.yaml (Read has parsed it), and it
// names s (Identity: cfr, tier and role as the source table gives them, source and
// official). Anything else is a *Conflict.
func (st State) names(s Source) error {
	m := st.Meta
	if m == nil {
		return Conflictf("%s does not exist: run regcorpus fetch first; only a meta.yaml fetch wrote is read or changed (R1)", s.MetaPath())
	}
	if have, want := identityOf(*m), identityOf(s.Identity()); have != want {
		return Conflictf("%s says %s, but the source table gives %s: it describes another source, and no command reads it as this one or writes to it (R1)",
			s.MetaPath(), have, want)
	}
	return nil
}

// ErrNotRoot is what CorpusRoot's error for a root that isn't the corpus
// root is (errors.Is), so a caller tells it from a *Conflict on the way and
// from a directory it can't read (round 1 of PR #11, §2).
var ErrNotRoot = errors.New("l0: not the corpus root")

// notRoot is CorpusRoot's error for a root without the directory: its own
// message, and ErrNotRoot to errors.Is.
type notRoot struct{ msg string }

func (e *notRoot) Error() string { return e.msg }
func (e *notRoot) Unwrap() error { return ErrNotRoot }

// CorpusRoot returns nil when root is a corpus root: one with a real
// directory at dir, the slash path every source is under
// (sources/ecfr/title-12), reached through real directories by exact name
// (RealDirs, whose *Conflict it returns, and whose error for a directory it
// can't read it returns as is). Without one the error, ErrNotRoot
// (errors.Is) and not a *Conflict, says so and to run cmd from the corpus
// root.
func CorpusRoot(root, dir, cmd string) error {
	if err := RealDirs(root, dir); err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(dir))); err != nil {
		return &notRoot{fmt.Sprintf("%s is not a corpus root (no %s/ directory); run %s from the corpus root", root, dir, cmd)}
	}
	return nil
}

// Overrides reports whether the source's directory holds an entry named
// exactly overrides.yaml, whatever it is (a file, an empty one, a
// directory, a symlink), as Read found it: the one record of that.
func (st State) Overrides() bool {
	_, ok := st.files[overridesName]
	return ok
}

// readDir is the entries of the directory at slash path dir under root; none
// when it is missing.
func readDir(root, dir string) ([]fs.DirEntry, error) {
	ents, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return ents, err
}

// Stored checks st, and returns the raw XML its meta.yaml describes. The check:
// st has a meta.yaml (Read has parsed it) that names s (names); and raw/
// holds exactly raw/<source_version_date>.xml, a regular file with
// sha256_raw's bytes. Anything else is a *Conflict, but a raw file it
// can't read is an error as is.
func (st State) Stored(root string, s Source) ([]byte, error) {
	if err := st.names(s); err != nil {
		return nil, err
	}
	m := st.Meta
	raw := s.RawPath(m.SourceVersionDate)
	name := path.Base(raw)
	var others []string
	found := false
	for _, e := range st.Raw {
		switch {
		case e.Name() != name:
			others = append(others, path.Join(s.RawDir(), e.Name()))
		case !e.Type().IsRegular():
			return nil, Conflictf("%s is not a regular file; raw XML is read only as one (R1)", raw)
		default:
			found = true
		}
	}
	if !found {
		held := "no raw XML"
		if len(others) > 0 {
			held = strings.Join(others, ", ")
		}
		return nil, Conflictf("%s says source_version_date %q, but %s/ holds %s, not %s, the raw file it describes; if that was deleted, restore it from git (git restore %s) (R1)",
			s.MetaPath(), m.SourceVersionDate, s.RawDir(), held, raw, raw)
	}
	if len(others) > 0 {
		return nil, Conflictf("%s holds %s besides %s, the raw file %s describes: a source keeps one raw file, so nothing is written (R1)",
			s.RawDir()+"/", strings.Join(others, ", "), raw, s.MetaPath())
	}
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(raw)))
	if err != nil {
		return nil, err
	}
	if sum := meta.SHA256(SHA256Hex(body)); sum != m.SHA256Raw {
		return nil, Conflictf("%s has sha256 %s, but %s says sha256_raw %s: it is not the raw file meta.yaml describes (R1)",
			raw, sum, s.MetaPath(), m.SHA256Raw)
	}
	return body, nil
}

// Derived is a source's derived files (plan step 5, ADR 0013), by their
// bytes: what Update writes to its tree.json and text.md.
type Derived struct{ Tree, Text []byte }

// Wrote says which of a source's files Update replaced, and what its rule
// for verified_on changed of what set left in meta.yaml: a date set to null,
// by which rule, or a stray hash removed, not a hash removed with its date
// (ADR 0018), so every command that writes through it can say so in the same
// words. Like Meta, Nulled and Removed say only what was written: each is
// set only once meta.yaml is.
type Wrote struct {
	Tree, Text, Meta bool
	Nulled           NullRule // the rule that set a verified_on date to null, or NotNulled
	Removed          bool     // a verified_sha256_text beside no date was removed
}

// NullRule is the rule of Update's that set a verified_on date to null.
type NullRule uint8

const (
	NotNulled NullRule = iota
	NewText            // the write's sha256_text is not the stored one (ADR 0015)
	Unbound            // the date was not bound to the sha256_text written (ADR 0018)
)

// Update changes s's meta.yaml under root and, when set returns them, writes
// s's derived files: it is how every command that changes an existing
// meta.yaml writes it, and the only writer of tree.json and text.md. It
// first checks that s's directory and every directory on the way are real
// ones, by exact name (RealDirs), so the lock opens nothing else. Then,
// holding s's lock (one Update per source at a time, across processes) from
// before it reads until the last file is replaced, it reads s's directory
// (Read, which checks the way again), checks it (Stored), and lets set
// change the fields its command owns, given the raw XML that check read and
// what Read found (st: whether s holds an overrides.yaml, say), and return
// s's derived files or nil. A sha256_text set leaves other than the stored
// one (NewText), or else a verified_on date not bound to sha256_text
// (meta.Binding; Unbound), sets verified_on, if present, to null and removes
// verified_sha256_text in the same write (Unbind), whatever set did with
// them: verified_on says a matching run saw that sha256_text, the one
// verified_sha256_text names (the owner's call Q5, 2026-11-28, on the chief
// of staff's round-2 ruling §1 of PR #11, from the owner's step 6 calls F1
// and F5; ADR 0015; the owner's Q1, ADR 0018), and only fetch --verify,
// which never changes sha256_text, sets a date. A verified_sha256_text
// beside no date is removed in any write (the owner's Q8). So a set that
// changes nothing else writes meta.yaml when that rule changes it, and Wrote
// says, once meta.yaml is written, what the rule changed: a date it set to
// null, by which rule (Nulled), or a stray hash it removed (Removed), not a
// hash it removed with its date. Before writing anything it checks each
// derived file: missing, or a regular file (anything else is a *Conflict);
// one it can't read is an error, not a difference. Then it replaces, in
// turn, tree.json, text.md and meta.yaml (what meta.Marshal writes), each
// only when its bytes differ, each whole (a temporary file renamed over it).
// So raw XML is never written here, meta.yaml is only what internal/meta
// renders, and a derived file is only s's own tree.json or text.md, from the
// raw XML Stored checked, under s's lock.
//
// It returns that meta.yaml and which files it replaced. Every *Conflict is
// found before the first write, so a *Conflict means nothing was written. An
// error while writing is never a *Conflict, names the file it was writing,
// and the files replaced before it are in Wrote, as is that file when it
// was replaced and only its directory's sync failed (Replace's written; the
// error says so); a re-run writes the rest.
// A missing source directory has no meta.yaml: a *Conflict, as Stored gives
// for one.
func Update(root string, s Source, set func(m *meta.Meta, raw []byte, st State) (*Derived, error)) (b []byte, w Wrote, err error) {
	if err := RealDirs(root, s.Dir); err != nil {
		return nil, w, err
	}
	unlock, err := Lock(filepath.Join(root, filepath.FromSlash(s.Dir)))
	if errors.Is(err, fs.ErrNotExist) {
		_, err = State{}.Stored(root, s)
	}
	if err != nil {
		return nil, w, err
	}
	defer unlock()
	st, err := Read(root, s)
	if err != nil {
		return nil, w, err
	}
	raw, err := st.Stored(root, s)
	if err != nil {
		return nil, w, err
	}
	m := *st.Meta
	d, err := set(&m, raw, st)
	if err != nil {
		return nil, w, err
	}
	var nulled NullRule
	var removed bool
	switch {
	case !m.Dated():
		removed = m.VerifiedSHA256Text != "" // a hash beside no date vouches for nothing (ADR 0018, the owner's Q8)
	case m.SHA256Text != st.Meta.SHA256Text:
		nulled = NewText // a date vouches for the sha256_text a run saw, not this one (ADR 0015)
	case m.Binding() != nil:
		nulled = Unbound // a date not bound to this sha256_text (ADR 0018, the owner's Q1)
	}
	if nulled != NotNulled || removed {
		m.Unbind()
	}
	b, err = meta.Marshal(m)
	if err != nil {
		return nil, w, err
	}
	type file struct {
		name  string
		body  []byte
		wrote *bool
	}
	var todo []file
	if d != nil {
		stale, err := st.Stale(root, s, *d)
		if err != nil {
			return nil, w, err
		}
		for _, f := range []file{{treeName, d.Tree, &w.Tree}, {textName, d.Text, &w.Text}} {
			if slices.Contains(stale, path.Join(s.Dir, f.name)) {
				todo = append(todo, f)
			}
		}
	}
	if !bytes.Equal(b, st.metaBytes) {
		todo = append(todo, file{metaName, b, &w.Meta})
	}
	for _, f := range todo {
		if *f.wrote, err = Replace(root, path.Join(s.Dir, f.name), f.body); err != nil {
			break
		}
	}
	if w.Meta {
		w.Nulled, w.Removed = nulled, removed
	}
	return b, w, err
}

// Stale names, by slash path, each of s's derived files, tree.json then
// text.md, that doesn't hold d's bytes: missing, as Read found it, or a
// regular file with other bytes. It is the one comparison of a source's
// derived files with what is derived from its raw XML: Update writes the
// files it names, and through anchors.Derived.Stale fetch --verify (plan
// step 6, ADR 0014) refuses to vouch, `regcorpus text` (plan step 7, ADR
// 0015) to print, fetch --latest to compare a slice of Supplement I, and
// internal/anchors to derive a slice against the section it interprets
// (plan step 8, ADR 0016), while it names any. Anything else where one goes (a
// symlink, a directory) is a *Conflict; one it can't read is an error as
// is.
func (st State) Stale(root string, s Source, d Derived) ([]string, error) {
	var stale []string
	for _, f := range []struct {
		name string
		body []byte
	}{{treeName, d.Tree}, {textName, d.Text}} {
		p := path.Join(s.Dir, f.name)
		e, ok := st.files[f.name]
		switch {
		case !ok:
			stale = append(stale, p)
			continue
		case !e.Type().IsRegular():
			return nil, Conflictf("%s is not a regular file (a symlink or a directory, say); a derived file is read and written only as one, so nothing is written (R1)", p)
		}
		have, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(have, f.body) {
			stale = append(stale, p)
		}
	}
	return stale, nil
}
