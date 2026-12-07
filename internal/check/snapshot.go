// The corpus as C6 sees it (C6, R5; ADR 0021, decision 3). Two readers
// build it: LoadDir reads a directory (the working tree: `make check`,
// manual runs, and Run), LoadTree reads a git tree object (the commit: the
// pre-commit hook and CI). Both list every directory the corpus's readers
// read, exactly as they read it: no entry is skipped because git ignores
// it, and no symlink is followed, so no rule ever reads outside the
// snapshot. L0 is read by internal/l0's and internal/anchors's readers from
// a directory: the root itself, or for a tree a refusing copy of its
// sources/ (copySources).

package check

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

// modulePath is the module a corpus root's go.mod declares.
const modulePath = "github.com/okja-engineering/reg-corpus"

// The places C6 reads, by slash path from the root.
const (
	registryDir  = "registry"
	recordsDir   = "registry/records"
	verifyLog    = "registry/verify.log"
	topicsFile   = "registry/topics.yaml"
	inventoryDir = "registry/inventory"
	stagingDir   = "staging"
	sourcesName  = "sources"
	// stage 02's two manifests, whose paths internal/units names
	unitsFile    = units.UnitsPath
	extractedLog = units.ManifestPath
)

// manifests are plan step 16's two manifests, which the snapshot reads in
// every mode and an overlay may write (ADR 0021, decision 11); C6's rules
// on them (C6 extraction) are plan step 16's.
var manifests = []string{unitsFile, extractedLog}

type kind int

const (
	regular kind = iota
	directory
	symlink
	gitlink
	irregular // a device, socket or pipe; in a git tree, any other mode
)

func (k kind) String() string {
	switch k {
	case regular:
		return "regular file"
	case directory:
		return "directory"
	case symlink:
		return "symlink"
	case gitlink:
		return "gitlink (submodule)"
	}
	return "special file"
}

// mode is k as an fs.FileMode's type bits, for registry.StagedIDs.
func (k kind) mode() fs.FileMode {
	switch k {
	case regular:
		return 0
	case directory:
		return fs.ModeDir
	case symlink:
		return fs.ModeSymlink
	}
	return fs.ModeIrregular
}

type entry struct {
	kind kind
	body []byte // regular files only
	err  error  // set when the entry could not be read
}

// named is one entry of a listed directory: its name and what it is.
type named struct {
	name string
	entry
}

// dirEntry is a named entry as an fs.DirEntry, for registry.StagedIDs.
type dirEntry struct{ named }

func (d dirEntry) Name() string               { return d.name }
func (d dirEntry) IsDir() bool                { return d.kind == directory }
func (d dirEntry) Type() fs.FileMode          { return d.kind.mode() }
func (d dirEntry) Info() (fs.FileInfo, error) { return info{d.named}, nil }

type info struct{ named }

func (i info) Name() string       { return i.name }
func (i info) Size() int64        { return int64(len(i.body)) }
func (i info) Mode() fs.FileMode  { return i.kind.mode() | 0o644 }
func (i info) ModTime() time.Time { return time.Time{} }
func (i info) IsDir() bool        { return i.kind == directory }
func (i info) Sys() any           { return nil }

// Snapshot is the corpus one run reads: go.mod (when a regular file),
// whether stages/ is a real directory, every top-level entry, every entry
// at or under each registry (isRegistry) by slash path, staging/'s entries
// when it is a real directory, the two manifests, and the directory L0 is
// read from with any refusal copying it. prepare gives it the source table
// and the mode, and Violations runs the rules.
type Snapshot struct {
	goMod     []byte
	stages    bool
	top       []named
	registry  map[string]entry
	staging   []named          // staging/'s entries, sorted by name; nil if not a real directory
	stagingIs *kind            // the kind of the top-level entry named exactly staging; nil if none
	stagedErr error            // staging/ couldn't be listed
	manifests map[string]entry // each manifest that is there, by path, of any kind
	l0Root    string           // the directory L0 is read from
	copyErrs  []Violation      // the copy of a tree's sources/ refusing an entry (H05)
	tmp       string           // the temporary directory holding that copy, removed by Close

	mode   Mode
	corpus func(string) lookup.Corpus
	parsed *corpusData // what the rules read, from prepare
}

// Close removes what the snapshot made (a tree's copy of sources/).
func (s *Snapshot) Close() error {
	if s.tmp == "" {
		return nil
	}
	return os.RemoveAll(s.tmp)
}

// notCorpus says why the snapshot is not a corpus root, or returns "".
func (s *Snapshot) notCorpus() string {
	if !declaresModule(s.goMod) {
		return "no go.mod declaring module " + modulePath
	}
	if !s.stages {
		return "no stages/ directory"
	}
	return ""
}

func declaresModule(goMod []byte) bool {
	for _, line := range strings.Split(string(goMod), "\n") {
		line, _, _ = strings.Cut(line, "//")
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "module" {
			p := f[1]
			if u, err := strconv.Unquote(p); err == nil {
				p = u
			}
			return p == modulePath
		}
	}
	return false
}

// isRegistry reports whether a top-level name is walked as a registry: an
// ASCII name equal to "registry" ignoring case (Registry/ too: one
// directory on a case-insensitive checkout, its entries failing the
// layout rule, its own name the top-level rule's G13).
func isRegistry(name string) bool { return isASCII(name) && strings.EqualFold(name, registryDir) }

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// addTop judges top-level entry name, of kind k, for both readers: go.mod
// and stages/ are corpus markers only as a regular file and a real
// directory; every entry is kept for the top-level name rule; a registry
// is walked; staging is listed only when it is exactly that name and a
// real directory. It reports whether the caller must read this entry's
// bytes as go.mod, walk it as a registry, or list it as staging/.
func (s *Snapshot) addTop(name string, k kind) (goMod, walk, staging bool) {
	s.top = append(s.top, named{name, entry{kind: k}})
	switch {
	case name == "go.mod":
		return k == regular, false, false
	case name == "stages":
		s.stages = k == directory
	case name == stagingDir:
		s.stagingIs = &k
		return false, false, k == directory
	case isRegistry(name):
		s.registry[name] = entry{kind: k}
		return false, k == directory, false
	}
	return false, false, false
}

func newSnapshot() *Snapshot {
	return &Snapshot{registry: map[string]entry{}, manifests: map[string]entry{}}
}

// LoadDir reads the corpus in directory root as it is, files git ignores
// included: the readers C6 agrees with (show, verify) list it so. A root
// that doesn't exist is an empty snapshot (not a corpus); one that can't be
// listed is an error. L0 is read from root itself.
func LoadDir(root string) (*Snapshot, error) {
	s := newSnapshot()
	s.l0Root = root
	top, err := os.ReadDir(root) // Lstat types: a symlink is never followed
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return s, nil
	case err != nil:
		return nil, fmt.Errorf("cannot list %s: %v", root, err)
	}
	for _, d := range top {
		goMod, walk, staging := s.addTop(d.Name(), kindOf(d.Type()))
		if goMod {
			s.goMod, _ = os.ReadFile(filepath.Join(root, "go.mod"))
		}
		if walk {
			if err := s.walk(root, d.Name()); err != nil {
				return nil, err
			}
		}
		if staging {
			s.listStaging(root)
		}
	}
	for _, m := range manifests {
		p := filepath.Join(root, filepath.FromSlash(m))
		if fi, err := os.Lstat(p); err == nil {
			e := entry{kind: kindOf(fi.Mode().Type())}
			if e.kind == regular {
				e.body, e.err = os.ReadFile(p)
			}
			s.manifests[m] = e
		}
	}
	return s, nil
}

// walk adds every entry at or under root/name, keyed by its path from root.
func (s *Snapshot) walk(root, name string) error {
	return filepath.WalkDir(filepath.Join(root, name), func(p string, d fs.DirEntry, err error) error {
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if err != nil { // a directory that can't be listed
			e := s.registry[rel]
			e.err = err
			s.registry[rel] = e
			return nil
		}
		e := entry{kind: kindOf(d.Type())}
		if e.kind == regular {
			e.body, e.err = os.ReadFile(p)
		}
		s.registry[rel] = e
		return nil
	})
}

// listStaging lists root/staging, a real directory, reading each regular
// file.
func (s *Snapshot) listStaging(root string) {
	dir := filepath.Join(root, stagingDir)
	ents, err := os.ReadDir(dir)
	if err != nil {
		s.stagedErr = err
		return
	}
	s.staging = []named{}
	for _, d := range ents {
		e := entry{kind: kindOf(d.Type())}
		if e.kind == regular {
			e.body, e.err = os.ReadFile(filepath.Join(dir, d.Name()))
		}
		s.staging = append(s.staging, named{d.Name(), e})
	}
}

func kindOf(m fs.FileMode) kind {
	switch {
	case m.IsRegular():
		return regular
	case m.IsDir():
		return directory
	case m&fs.ModeSymlink != 0:
		return symlink
	}
	return irregular
}

// LoadTree reads the corpus in git tree-ish treeish of the repository that
// holds dir. It reads raw blobs: no filters, no end-of-line conversion and
// no replace refs. Its sources/ is copied to a temporary directory for L0's
// readers (copySources); Close removes it.
func LoadTree(dir, treeish string) (*Snapshot, error) {
	// Resolve first, then peel: "rev:path^{tree}" would name the path "path^{tree}".
	oid, err := git(dir, "", "rev-parse", "--verify", "--quiet", "--end-of-options", treeish)
	if err == nil {
		oid, err = git(dir, "", "rev-parse", "--verify", "--quiet", strings.TrimSpace(oid)+"^{tree}")
	}
	if err != nil {
		return nil, fmt.Errorf("cannot resolve tree %q in %s: %v", treeish, dir, err)
	}
	top, err := lsTree(dir, strings.TrimSpace(oid), false)
	if err != nil {
		return nil, err
	}
	s := newSnapshot()
	var blobs []treeEntry // regular files whose bytes the rules read
	var sources *treeEntry
	var stagingOID string
	for _, e := range top {
		goMod, walk, staging := s.addTop(e.path, e.kind)
		switch {
		case goMod:
			blobs = append(blobs, e)
		case walk:
			under, err := lsTree(dir, e.oid, true)
			if err != nil {
				return nil, err
			}
			for _, u := range under {
				u.path = path.Join(e.path, u.path)
				s.registry[u.path] = entry{kind: u.kind}
				if u.kind == regular {
					blobs = append(blobs, u)
				}
			}
		case staging:
			stagingOID = e.oid
		case e.path == sourcesName:
			sources = &e
		case e.path == "stages" && e.kind == directory:
			ms, err := lsTree(dir, e.oid, true)
			if err != nil {
				return nil, err
			}
			for _, m := range ms {
				if p := path.Join("stages", m.path); slices.Contains(manifests, p) {
					s.manifests[p] = entry{kind: m.kind}
					if m.kind == regular {
						m.path = p
						blobs = append(blobs, m)
					}
				}
			}
		}
	}
	if stagingOID != "" {
		ents, err := lsTree(dir, stagingOID, false)
		if err != nil {
			return nil, err
		}
		s.staging = []named{}
		for _, e := range ents {
			s.staging = append(s.staging, named{e.path, entry{kind: e.kind}})
			if e.kind == regular {
				blobs = append(blobs, treeEntry{kind: regular, oid: e.oid, path: path.Join(stagingDir, e.path)})
			}
		}
	}
	bodies, err := catFile(dir, blobs)
	if err != nil {
		return nil, err
	}
	for i, b := range blobs {
		switch {
		case b.path == "go.mod":
			s.goMod = bodies[i]
		case slices.Contains(manifests, b.path):
			s.manifests[b.path] = entry{kind: regular, body: bodies[i]}
		case isStaged(b.path):
			for j := range s.staging {
				if path.Join(stagingDir, s.staging[j].name) == b.path {
					s.staging[j].body = bodies[i]
				}
			}
		default:
			s.registry[b.path] = entry{kind: regular, body: bodies[i]}
		}
	}
	if err := s.copySources(dir, sources); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// plainName is a name a line may print: ASCII letters, digits, ".", "_"
// and "-", 80 at most (registry.StagedIDs's rule). Any other is printed as
// "<entry N>".
var plainName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,80}$`)

// copySources copies src, the tree's top-level sources entry (nil when it
// has none), into a fresh temporary directory, which becomes the L0 root
// (ADR 0021, decision 6). The copy refuses and never merges: every name is
// checked before use; writes go through an os.Root on the directory,
// directories by Mkdir, files by an exclusive create, and every other entry
// (a symlink, a gitlink) as a symlink to a path in the temporary directory
// that doesn't exist, so l0's refusals of a non-regular file fire and
// nothing is followed. Every error making an entry, an existing path (two
// names a folding filesystem merges), an invalid name, a name the
// filesystem can't hold, is a C6 hashes violation (H05) naming the tree
// path when every segment is plain, else "<entry N>", N its place in the
// listing; its descendants are skipped. Only failing to make the
// temporary directory is an error.
func (s *Snapshot) copySources(dir string, src *treeEntry) error {
	tmp, err := os.MkdirTemp("", "regcorpus-check-")
	if err != nil {
		return fmt.Errorf("cannot make a temporary directory: %v", err)
	}
	s.tmp = tmp
	s.l0Root = filepath.Join(tmp, "root")
	if err := os.Mkdir(s.l0Root, 0o755); err != nil {
		return fmt.Errorf("cannot make a temporary directory: %v", err)
	}
	if src == nil {
		return nil
	}
	r, err := os.OpenRoot(s.l0Root)
	if err != nil {
		return fmt.Errorf("cannot open a temporary directory: %v", err)
	}
	defer r.Close()
	ents := []treeEntry{{kind: src.kind, oid: src.oid, path: sourcesName}}
	if src.kind == directory {
		under, err := lsTree(dir, src.oid, true)
		if err != nil {
			return err
		}
		for _, u := range under {
			u.path = sourcesName + "/" + u.path
			ents = append(ents, u)
		}
	}
	var blobs []treeEntry
	for _, e := range ents {
		if e.kind == regular {
			blobs = append(blobs, e)
		}
	}
	bodies, err := catFile(dir, blobs)
	if err != nil {
		return err
	}
	body := map[string][]byte{}
	for i, b := range blobs {
		body[b.path] = bodies[i]
	}
	dangling := filepath.Join(tmp, "dangling")
	var refused []string
	for i, e := range ents {
		if slices.ContainsFunc(refused, func(p string) bool { return strings.HasPrefix(e.path, p+"/") }) {
			continue
		}
		fail := func(err error) {
			refused = append(refused, e.path)
			at := e.path
			for _, seg := range strings.Split(e.path, "/") {
				if !plainName.MatchString(seg) {
					at = sourcesName + "/<entry " + strconv.Itoa(i) + ">"
					break
				}
			}
			var pe *fs.PathError
			var le *os.LinkError
			switch {
			case errors.As(err, &pe):
				err = pe.Err
			case errors.As(err, &le):
				err = le.Err
			}
			s.copyErrs = append(s.copyErrs, violation(hCopy, at, "", err.Error()))
		}
		if err := localName(e.path); err != nil {
			fail(err)
			continue
		}
		name := filepath.FromSlash(e.path)
		switch e.kind {
		case directory:
			err = r.Mkdir(name, 0o755)
		case regular:
			var f *os.File
			if f, err = r.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644); err == nil {
				_, err = f.Write(body[e.path])
				if cerr := f.Close(); err == nil {
					err = cerr
				}
			}
		default:
			err = r.Symlink(dangling, name)
		}
		if err != nil {
			fail(err)
		}
	}
	return nil
}

// localName refuses a tree path with a segment a copy can't make as its
// own entry: empty, ".", "..", holding NUL or a backslash, or not local.
func localName(p string) error {
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.ContainsAny(seg, "\x00\\") {
			return errors.New("not a name a directory can hold")
		}
	}
	if !filepath.IsLocal(filepath.FromSlash(p)) {
		return errors.New("not a local name")
	}
	return nil
}

type treeEntry struct {
	kind kind
	oid  string
	path string
}

// lsTree lists tree oid: its direct entries, or with recursive every entry
// below it, directories included, each before what it holds.
func lsTree(dir, oid string, recursive bool) ([]treeEntry, error) {
	args := []string{"ls-tree", "-z", "--full-tree"}
	if recursive {
		args = append(args, "-r", "-t")
	}
	out, err := git(dir, "", append(args, oid)...)
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s: %v", oid, err)
	}
	var es []treeEntry
	for _, rec := range strings.Split(out, "\x00") {
		if rec == "" {
			continue
		}
		meta, p, ok := strings.Cut(rec, "\t")
		f := strings.Fields(meta)
		if !ok || len(f) != 3 {
			return nil, fmt.Errorf("git ls-tree %s: unexpected line %q", oid, rec)
		}
		k := irregular
		switch f[0] {
		case "100644", "100755":
			k = regular
		case "040000":
			k = directory
		case "120000":
			k = symlink
		case "160000":
			k = gitlink
		}
		es = append(es, treeEntry{kind: k, oid: f[2], path: p})
	}
	return es, nil
}

// catFile returns the raw bytes of each blob, in order.
func catFile(dir string, blobs []treeEntry) ([][]byte, error) {
	if len(blobs) == 0 {
		return nil, nil
	}
	var in strings.Builder
	for _, b := range blobs {
		in.WriteString(b.oid + "\n")
	}
	out, err := git(dir, in.String(), "cat-file", "--batch")
	if err != nil {
		return nil, fmt.Errorf("git cat-file: %v", err)
	}
	rest := []byte(out)
	bodies := make([][]byte, len(blobs))
	for i, b := range blobs {
		header, after, ok := bytes.Cut(rest, []byte("\n"))
		f := strings.Fields(string(header))
		if !ok || len(f) != 3 || f[0] != b.oid || f[1] != "blob" {
			return nil, fmt.Errorf("git cat-file: unexpected header %q for %s", header, b.path)
		}
		size, err := strconv.Atoi(f[2])
		if err != nil || size < 0 || len(after) < size+1 {
			return nil, fmt.Errorf("git cat-file: bad size in %q for %s", header, b.path)
		}
		bodies[i] = after[:size]
		rest = after[size+1:]
	}
	return bodies, nil
}

// git runs git in dir with stdin and returns stdout; the error carries
// git's stderr.
func git(dir, stdin string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects", "-C", dir}, args...)...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(errb.String()); msg != "" {
			return "", fmt.Errorf("%v: %s", err, msg)
		}
		return "", err
	}
	return out.String(), nil
}

// apply overlays o on the snapshot's listings and bytes (ADR 0021,
// decision 11), as a writer doing o would leave them: a written path
// becomes a regular file holding its bytes, a removed one is gone. A path
// must be slash, clean and local, and under registry/ or staging/, or one
// of the two manifests; under sources/ or anywhere else it is an error.
// What is already at a path stays what it is: a write over anything but a
// regular file (a writer's would follow a symlink or fail), or a remove of
// a directory, is an error. The real tree's kinds still decide the
// real-directory and top-level rules: nothing is added under a registry
// entry or a staging/ that isn't a real directory.
func (s *Snapshot) apply(o Overlay) error {
	check := func(p string) error {
		switch {
		case p == "" || strings.Contains(p, "\\") || path.Clean(p) != p || !filepath.IsLocal(filepath.FromSlash(p)):
			return fmt.Errorf("overlay path %q is not a clean, local slash path", p)
		case p == sourcesName || strings.HasPrefix(p, sourcesName+"/"):
			return fmt.Errorf("overlay path %q is under sources/; L0 is read from disk", p)
		case strings.HasPrefix(p, registryDir+"/"), strings.HasPrefix(p, stagingDir+"/") && strings.Count(p, "/") == 1,
			slices.Contains(manifests, p):
			return nil
		}
		return fmt.Errorf("overlay path %q is outside registry/, staging/ and the extraction manifests", p)
	}
	for _, p := range o.Remove {
		if err := check(p); err != nil {
			return err
		}
		if e, ok := s.at(p); ok && e.kind == directory {
			return fmt.Errorf("overlay path %q is a directory; an overlay removes only files", p)
		}
		switch {
		case slices.Contains(manifests, p):
			delete(s.manifests, p)
		case isStaged(p):
			s.staging = slices.DeleteFunc(s.staging, func(n named) bool { return path.Join(stagingDir, n.name) == p })
		default:
			delete(s.registry, p)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(o.Write)) {
		if err := check(p); err != nil {
			return err
		}
		if e, ok := s.at(p); ok && e.kind != regular {
			return fmt.Errorf("overlay path %q is a %s; an overlay writes only regular files", p, e.kind)
		}
		b := o.Write[p]
		switch {
		case slices.Contains(manifests, p):
			s.manifests[p] = entry{kind: regular, body: b}
		case isStaged(p):
			if s.stagingIs != nil && *s.stagingIs != directory {
				continue
			}
			if s.staging == nil {
				s.staging = []named{}
			}
			name := path.Base(p)
			s.staging = slices.DeleteFunc(s.staging, func(n named) bool { return n.name == name })
			s.staging = append(s.staging, named{name, entry{kind: regular, body: b}})
			slices.SortFunc(s.staging, func(a, b named) int { return strings.Compare(a.name, b.name) })
		default:
			if !s.addUnder(p) {
				continue
			}
			s.registry[p] = entry{kind: regular, body: b}
		}
	}
	return nil
}

// at is the entry the snapshot holds at overlay path p, if one is there.
func (s *Snapshot) at(p string) (entry, bool) {
	switch {
	case slices.Contains(manifests, p):
		e, ok := s.manifests[p]
		return e, ok
	case isStaged(p):
		for _, n := range s.staging {
			if path.Join(stagingDir, n.name) == p {
				return n.entry, true
			}
		}
		return entry{}, false
	}
	e, ok := s.registry[p]
	return e, ok
}

// addUnder makes p's parent directories under registry/ entries of the
// snapshot where missing, and reports whether p can be added: false when
// an existing parent isn't a directory.
func (s *Snapshot) addUnder(p string) bool {
	parts := strings.Split(p, "/")
	for i := 1; i < len(parts); i++ {
		d := strings.Join(parts[:i], "/")
		e, ok := s.registry[d]
		switch {
		case !ok:
			s.registry[d] = entry{kind: directory}
		case e.kind != directory:
			return false
		}
	}
	return true
}
