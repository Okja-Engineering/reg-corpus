package lookup

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

const showUsage = `usage: regcorpus show [--staging] [--json] <ID>[@rev]

Prints one L1 record, the verbatim own text of every anchor it cites, and
every anchor rule that applies to it, each with its anchors' text (R8; plan
step 15, ADR 0022), offline, run from the corpus root. <ID> is one record
ID, matched exactly and case-sensitively, e.g. RX-41-ACK-01; <ID>@rev, e.g.
RX-41-ACK-01@1, prints it only if its file holds that revision (the corpus
keeps one revision of a record; an earlier one is in git history or a
release). It reads registry/records/<ID>.yaml; --staging reads
staging/<ID>.yaml instead, a proposal at fetched, and only once the blind
phase of stage 03 has ended (below).

It prints, a block per record, blocks separated by an empty line:
  <ID>@<rev> and the record file's path
  the record as canonical YAML (registry.MarshalRecord): the schema's keys
  in its order, derived from the parsed record, so no comment or layout of
  the file is printed
  then, for each anchor the record cites (every cited field's cite and
  each term's day_type_cite, each once, sorted): an empty line, the anchor
  ID, its own text, verbatim, as regcorpus text prints it, and "sha256: "
  and its sha256
then an empty line and "anchor rules: " and the IDs of the anchor rules that
apply, space-separated, in ID order, or none; and each one's block. An
anchor rule applies when its status is active and its applies_to lists
<ID>; a superseded or withdrawn rule no longer applies. Without --staging
they are found in registry/records/; with it, in the staging view: every
file in staging/ and every file in registry/records/ whose ID has no
staged file.
--json prints one line instead: a JSON object with the keys path, record
(the record's JSON form), anchors (an array of objects with the keys
anchor, text and sha256) and anchor_rules (an array, empty when none
apply, of objects with the keys path, record and anchors). Every line goes
through the sink: a control character, U+2028 or U+2029 in a text is
written escaped, as \xNN or \uNNNN, or in --json as a JSON escape. --json
and --staging are boolean flags as Go's flag package reads one, given
before <ID>. -h or --help prints this and exits 0.

--staging prints nothing from a staged file until registry/verify.log
holds the blind-sample line and every ID it lists has its blind_rederive
line (any verdict); until then it exits 1 saying how many have none, and
reads no staged file (stages 02 and 03). The sample is the line's, never
drawn again. staging/ holds only .gitkeep and regular files named
<ID>.yaml; anything else refuses, as regcorpus check does.

It reads the sources as regcorpus text does, registry/records/ and, with
--staging, registry/verify.log and staging/; it reads nothing from the
network and writes nothing. Every record file in the store it searches for
anchor rules is parsed, since one skipped could hold a rule that applies.

Exit 0: printed. Exit 1, with nothing printed: no such record (without
--staging nothing in staging/ is read, so the message says nothing of a
staged file); a record of another revision than @rev; a record file in the
store that doesn't parse, isn't a regular file, or whose id isn't its
file's name; an anchor a record cites that doesn't resolve, or whose
source refuses, as regcorpus text would refuse it; registry/,
registry/records/ or staging/ a symlink or a file, or named in another
case beside such an entry; with --staging, the gate above, a
registry/verify.log that isn't a regular file or doesn't parse, or an
entry of staging/ the rule above refuses. Exit 2: a usage error (no ID,
more than one, an argument that is neither <ID> nor <ID>@rev, a flag but
--staging, --json and -h), no sources/ecfr/title-12/ (not the corpus
root), a file that can't be read, or a write to stdout that fails.
`

// Where show reads records: the registry and staging/ (stages 02 and 03),
// by slash path from the corpus root.
const (
	recordsDir = "registry/records"
	stagingDir = "staging"
	logPath    = "registry/verify.log"
)

// ShowMain runs `regcorpus show [--staging] [--json] <ID>[@rev]` in c with
// args (excluding the command name) and returns the exit code: 0 printed;
// 1 a record show can't print (a *l0.Conflict: no such record, another
// revision, a file that refuses, an anchor that doesn't resolve, the
// blind-sample gate); 2 usage, not the corpus root, or a file it can't
// read. It reads and renders everything before it prints, so on an error
// stdout holds nothing; each line it prints is one Write, --json's one line
// one Write. A write to stdout that fails is cmd/regcorpus's to decide, from
// the sink (exit 2).
func ShowMain(c Corpus, args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("regcorpus show", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	staging := fl.Bool("staging", false, "")
	asJSON := fl.Bool("json", false, "")
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "regcorpus show: "+format+"\n", a...)
		sink.Print(stderr, showUsage)
		return 2
	}
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			sink.Print(stdout, showUsage)
			return 0
		}
		return usageError("%v", err)
	}
	switch fl.NArg() {
	case 0:
		return usageError("no ID; name one record, e.g. RX-41-ACK-01 or RX-41-ACK-01@1")
	case 1:
	default:
		return usageError("%d arguments; show takes one record ID, after any flag", fl.NArg())
	}
	ref, ok := parseShowArg(fl.Arg(0))
	if !ok {
		return usageError("%q is neither a record ID nor ID@rev (rev a number from 1, no leading zero), e.g. RX-41-ACK-01 or RX-41-ACK-01@1", fl.Arg(0))
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "regcorpus show: %v\n", err)
		var conflict *l0.Conflict
		if errors.As(err, &conflict) {
			return 1
		}
		return 2
	}
	if err := l0.CorpusRoot(c.Root, c.Dir, "regcorpus show"); err != nil {
		return fail(err)
	}
	st, err := openStore(c.Root, *staging)
	if err != nil {
		return fail(err)
	}
	rec, rules, err := st.records(ref)
	if err != nil {
		return fail(err)
	}
	ix := c.Index()
	if err := rec.resolve(ix); err != nil {
		return fail(err)
	}
	for _, r := range rules {
		if err := r.resolve(ix); err != nil {
			return fail(err)
		}
	}
	if *asJSON {
		if err := writeShowJSON(stdout, rec, rules); err != nil {
			return fail(err)
		}
		return 0
	}
	out, err := showLines(rec, rules)
	if err != nil {
		return fail(err)
	}
	for _, l := range out {
		io.WriteString(stdout, l)
	}
	return 0
}

// parseShowArg reads show's argument: a record ID (registry.ParseID), its
// Ref's Rev 0, or ID@rev (registry.ParseRef).
func parseShowArg(s string) (registry.Ref, bool) {
	if strings.Contains(s, "@") {
		ref, err := registry.ParseRef(s)
		return ref, err == nil
	}
	id, err := registry.ParseID(s)
	return registry.Ref{ID: id}, err == nil
}

// store is where show looks for the record asked for, and the records it
// searches for the anchor rules that apply (ADR 0022, F11): registry mode,
// registry/records/; --staging, the staging view, every file in staging/
// and every file in registry/records/ whose ID has no staged file. files
// maps each ID to its file's slash path and entry, and ids lists each ID
// once, in the order its directory listed it first (registry/records/, then
// staging/, each in name order), so nothing depends on a map's order. The
// record asked for is read from staging/ with --staging, else from
// registry/records/.
type store struct {
	root    string
	staging bool
	files   map[registry.ID]storeFile
	ids     []registry.ID
}

type storeFile struct {
	path string
	ent  fs.DirEntry
}

// add puts f, id's file, in the store: a staged file replaces a registry
// file of its ID (it shadows it), which keeps its place in ids.
func (st *store) add(id registry.ID, f storeFile) {
	if _, ok := st.files[id]; !ok {
		st.ids = append(st.ids, id)
	}
	st.files[id] = f
}

// openStore reads the store's directories, each through l0.RealDirs (a
// symlink or a file on the way, or a name in another case beside it, is a
// *l0.Conflict; a missing directory is an empty one). Registry mode never
// reads staging/ or verify.log. With staging, the blind-sample gate comes
// first (gate), and staging/ is read only once it is open, every entry by
// the staged-file rule (registry.StagedIDs).
func openStore(root string, staging bool) (*store, error) {
	if err := l0.RealDirs(root, recordsDir); err != nil {
		return nil, err
	}
	st := &store{root: root, staging: staging, files: map[registry.ID]storeFile{}}
	ents, err := readDir(root, recordsDir)
	if err != nil {
		return nil, err
	}
	for _, e := range ents {
		if id, ok := registry.RecordFileID(e.Name()); ok {
			st.add(id, storeFile{path.Join(recordsDir, e.Name()), e})
		}
	}
	if !staging {
		return st, nil
	}
	if err := gate(root); err != nil {
		return nil, err
	}
	if err := l0.RealDirs(root, stagingDir); err != nil {
		return nil, err
	}
	if ents, err = readDir(root, stagingDir); err != nil {
		return nil, err
	}
	if _, err := registry.StagedIDs(ents); err != nil {
		return nil, l0.Conflictf("staging/ holds an entry other than .gitkeep and regular <ID>.yaml files: %v; run regcorpus check", err)
	}
	for _, e := range ents {
		if id, ok := registry.RecordFileID(e.Name()); ok {
			st.add(id, storeFile{path.Join(stagingDir, e.Name()), e})
		}
	}
	return st, nil
}

// gate is the blind-sample gate of --staging (ADR 0022, decision 7; F8,
// M3, M4): nil only when registry/verify.log holds the sample line and
// every ID it lists has a blind_rederive line, of any verdict; else a
// *l0.Conflict naming counts only, nothing of a staged record. The sample
// is the line's (registry.ParseLog), never drawn again, so a proposal
// staged after it never enters it. A verify.log that doesn't parse
// refuses: its sample can't be trusted.
func gate(root string) error {
	const until = "show --staging prints no staged record until every blind-sample ID has its blind_rederive line"
	ents, err := readDir(root, path.Dir(logPath))
	if err != nil {
		return err
	}
	i := slices.IndexFunc(ents, func(e fs.DirEntry) bool { return e.Name() == path.Base(logPath) })
	if i < 0 {
		return l0.Conflictf("withheld: %s has no blind-sample line yet (stage 03 has not started); %s (stages 02 and 03)", logPath, until)
	}
	if !ents[i].Type().IsRegular() {
		return l0.Conflictf("%s is not a regular file; run regcorpus check", logPath)
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(logPath)))
	if err != nil {
		return err
	}
	log, err := registry.ParseLog(b)
	switch {
	case err != nil:
		return l0.Conflictf("%s doesn't parse; run regcorpus check", logPath)
	case log.State != registry.SampleOK:
		return l0.Conflictf("withheld: %s has no blind-sample line yet (stage 03 has not started); %s (stages 02 and 03)", logPath, until)
	}
	logged := map[registry.ID]bool{}
	for _, l := range log.Lines {
		if l.Method == registry.MethodBlindRederive {
			logged[l.ID] = true
		}
	}
	missing := 0
	for _, id := range log.Sample.IDs {
		if !logged[id] {
			missing++
		}
	}
	if missing > 0 {
		return l0.Conflictf("withheld: %d of %d blind-sample IDs have no blind_rederive line in %s; show --staging prints no staged record until every one has (stage 03)", missing, len(log.Sample.IDs), logPath)
	}
	return nil
}

// shownRecord is one record as show prints it: its file's path, the
// record, and its anchors as the index resolves them (resolve).
type shownRecord struct {
	path    string
	rec     *registry.Record
	anchors []shownAnchor
}

// shownAnchor is one anchor a record cites, as --json prints it.
type shownAnchor struct {
	Anchor string `json:"anchor"`
	Text   string `json:"text"`
	SHA256 string `json:"sha256"`
}

// records finds the record ref names in the store and the anchor rules that
// apply to it, in ID order: every anchor rule of the store whose status is
// active and whose applies_to lists ref.ID. Every record file of the store
// is parsed, since skipping one could drop a rule that applies; each must
// be a regular file whose id is its file's name. The messages name a file
// and the revision asked for, never a record's content.
func (st *store) records(ref registry.Ref) (*shownRecord, []*shownRecord, error) {
	f, ok := st.files[ref.ID]
	if !ok || st.staging != strings.HasPrefix(f.path, stagingDir+"/") {
		if st.staging {
			return nil, nil, l0.Conflictf("no staged record %s in staging/; a verified record is read without --staging", ref.ID)
		}
		return nil, nil, l0.Conflictf("no record %s in registry/records/; a staged record is read with --staging", ref.ID)
	}
	rec, err := st.read(ref.ID, f)
	var unparsed *parseError
	if errors.As(err, &unparsed) {
		return nil, nil, l0.Conflictf("%s doesn't parse: %v; run regcorpus check", f.path, unparsed.err)
	}
	if err != nil {
		return nil, nil, err
	}
	if ref.Rev != 0 && rec.rec.Rev != ref.Rev {
		return nil, nil, l0.Conflictf("%s holds another revision than %d; the corpus keeps one revision of a record, and an earlier one is in git history or a release", f.path, ref.Rev)
	}
	var rules []*shownRecord
	slices.Sort(st.ids)
	for _, id := range st.ids {
		if id == ref.ID {
			continue
		}
		r, err := st.read(id, st.files[id])
		var conflict *l0.Conflict
		switch {
		case errors.As(err, &unparsed):
			// Its problems are left out: they concern a record not asked for.
			return nil, nil, l0.Conflictf("cannot list the anchor rules that apply: %s doesn't parse; run regcorpus check", st.files[id].path)
		case errors.As(err, &conflict):
			return nil, nil, l0.Conflictf("cannot list the anchor rules that apply: %v", err)
		case err != nil:
			return nil, nil, err
		}
		if applies(r.rec, ref.ID) {
			rules = append(rules, r)
		}
	}
	return rec, rules, nil
}

// parseError is a record file registry.ParseRecord refuses, with its
// value-free problems; records names it, with them for the record asked
// for and without them for another.
type parseError struct{ err error }

func (e *parseError) Error() string { return e.err.Error() }

// read reads and parses the record file f of id: a regular file (else a
// *l0.Conflict), which registry.ParseRecord accepts (else a *parseError),
// whose id is id (else a *l0.Conflict).
func (st *store) read(id registry.ID, f storeFile) (*shownRecord, error) {
	if !f.ent.Type().IsRegular() {
		return nil, l0.Conflictf("%s is not a regular file; run regcorpus check", f.path)
	}
	b, err := os.ReadFile(filepath.Join(st.root, filepath.FromSlash(f.path)))
	if err != nil {
		return nil, err
	}
	r, err := registry.ParseRecord(b)
	if err != nil {
		return nil, &parseError{err}
	}
	if r.ID != id {
		return nil, l0.Conflictf("%s: its id is not %s, its file's name; run regcorpus check", f.path, id)
	}
	return &shownRecord{path: f.path, rec: r}, nil
}

// applies reports whether r is an anchor rule that applies to id: active,
// and its applies_to lists id (spec "Superseded vs withdrawn").
func applies(r *registry.Record, id registry.ID) bool {
	ar, ok := r.Body.(*registry.AnchorRule)
	return ok && r.Status == registry.StatusActive && slices.Contains(ar.AppliesTo, id)
}

// resolve resolves each anchor s's record cites (Record.Anchors) through
// ix, as Anchor resolves it: any error, a miss or a refusing source, is a
// *l0.Conflict naming the record's file and the anchor, since the anchor
// comes from a record, not from the person's argument.
func (s *shownRecord) resolve(ix *Index) error {
	s.anchors = []shownAnchor{}
	for _, a := range s.rec.Anchors() {
		r, err := ix.Resolve(string(a))
		if err != nil {
			return l0.Conflictf("%s: anchor %s: %v", s.path, a, err)
		}
		s.anchors = append(s.anchors, shownAnchor{string(a), r.Node.Text, r.Node.SHA256})
	}
	return nil
}

// lines is s's plain block, one string per line, each ending in an LF: its
// ID@rev and path, the record as registry.MarshalRecord renders it, then for
// each anchor an empty line, its ID, its own text and "sha256: " and its
// sha256.
func (s *shownRecord) lines() ([]string, error) {
	y, err := registry.MarshalRecord(*s.rec)
	if err != nil {
		return nil, err
	}
	out := []string{fmt.Sprintf("%s@%d %s\n", s.rec.ID, s.rec.Rev, s.path)}
	for l := range strings.Lines(string(y)) {
		out = append(out, l)
	}
	for _, a := range s.anchors {
		out = append(out, "\n", a.Anchor+"\n", a.Text+"\n", "sha256: "+a.SHA256+"\n")
	}
	return out, nil
}

// showLines is show's plain output: rec's block, an empty line, "anchor
// rules: " and the rules' IDs or none, then each rule's block after an empty
// line.
func showLines(rec *shownRecord, rules []*shownRecord) ([]string, error) {
	out, err := rec.lines()
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, r := range rules {
		ids = append(ids, string(r.rec.ID))
	}
	if len(ids) == 0 {
		ids = []string{"none"}
	}
	out = append(out, "\n", "anchor rules: "+strings.Join(ids, " ")+"\n")
	for _, r := range rules {
		ls, err := r.lines()
		if err != nil {
			return nil, err
		}
		out = append(append(out, "\n"), ls...)
	}
	return out, nil
}

// showJSON is --json's object: the record's path, its JSON form
// (Record.MarshalJSON) and its anchors, then the anchor rules that apply.
type showJSON struct {
	Path    string         `json:"path"`
	Record  jsonRecord     `json:"record"`
	Anchors []shownAnchor  `json:"anchors"`
	Rules   []showJSONRule `json:"anchor_rules"`
}

type showJSONRule struct {
	Path    string        `json:"path"`
	Record  jsonRecord    `json:"record"`
	Anchors []shownAnchor `json:"anchors"`
}

// jsonRecord is a record printed in its JSON form.
type jsonRecord struct{ r *registry.Record }

func (j jsonRecord) MarshalJSON() ([]byte, error) { return j.r.MarshalJSON() }

// writeShowJSON writes --json's one line through sink.JSON: the object
// {path, record, anchors, anchor_rules}, anchor_rules [] when none apply. An
// error encoding it is returned, and nothing is written.
func writeShowJSON(w io.Writer, rec *shownRecord, rules []*shownRecord) error {
	rs := []showJSONRule{}
	for _, r := range rules {
		rs = append(rs, showJSONRule{r.path, jsonRecord{r.rec}, r.anchors})
	}
	return sink.JSON(w, showJSON{rec.path, jsonRecord{rec.rec}, rec.anchors, rs})
}

// readDir is the entries of the directory at slash path dir under root;
// none when it is missing (a missing store is an empty one).
func readDir(root, dir string) ([]fs.DirEntry, error) {
	ents, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return ents, err
}
