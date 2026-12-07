package l0

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Conflict is a command that what is stored refuses: a write that would
// change a stored file (raw XML is never overwritten), or a meta.yaml change
// that the stored meta.yaml or raw XML doesn't support. It is reported,
// nothing is written, and the command exits 1.
type Conflict struct{ msg string }

func (e *Conflict) Error() string { return e.msg }

// Conflictf returns a *Conflict with the formatted message.
func Conflictf(format string, a ...any) error {
	return &Conflict{fmt.Sprintf(format, a...)}
}

// TempPattern names the temporary file StoreOnce and Replace write beside
// their target. .gitignore ignores it under sources/, so an interrupted
// fetch, meta set or parse leaves nothing there that can be committed; one
// left under registry/ (inventory --init, plan step 14; verify, plan step
// 19) is not ignored, and C6's layout rule reports it.
const TempPattern = ".fetch-*"

// StoreOnce writes body to the file at slash path p under root unless a file
// is already there: the corpus's one create-once writer, for fetch's raw XML
// and first meta.yaml and inventory --init's inventory files (ADR 0022).
// Identical bytes are a no-op (stored false); different bytes are a
// *Conflict and the file is left as it was. The body is written to a
// temporary file, synced, and hard-linked into place, which fails if
// anything is at p, then the directory is synced, so a file is never
// overwritten, never seen half-written, and never left short by a crash. So
// the corpus needs a filesystem with hard links (not FAT or exFAT); there is
// no fallback. Every directory on the way to p must be a real one
// (RealDirs), and the file is found by exact name among its directory's
// entries (exactly): an entry whose name differs from p's only in case
// ("2025-07-15.XML"), whatever it is, is a *Conflict and nothing is stored,
// so what StoreOnce reports storing, or finding with the same bytes, is the
// name git records. What is at p is compared only as a regular file: a
// symlink there, even to the same bytes, or a directory, is a *Conflict, so
// nothing is read, or found unchanged, through a link. stored true with an
// error is a file linked into place whose directory's sync then failed
// (landed): p holds body, and the error says so; the caller reports the
// file as stored.
func StoreOnce(root, p string, body []byte) (stored bool, err error) {
	if err := RealDirs(root, path.Dir(p)); err != nil {
		return false, err
	}
	if err := regularAt(root, p); err != nil {
		return false, err
	}
	full := filepath.Join(root, filepath.FromSlash(p))
	have, err := os.ReadFile(full)
	if err == nil {
		return false, compare(p, have, body)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	fullDir := filepath.Dir(full)
	if err := os.MkdirAll(fullDir, 0o755); err != nil {
		return false, err
	}
	tmp, err := writeTemp(fullDir, body)
	if err != nil {
		return false, fmt.Errorf("storing %s: %w", p, err)
	}
	defer os.Remove(tmp)
	return link(tmp, full, p, body)
}

// Replace writes body to the file at slash path p under root, which its
// caller has read as a regular file or found missing under the lock it
// holds, in one step: a temporary file beside it, synced, then renamed over
// it, then the directory synced, so the file is never seen half-written and
// never left short by a crash. Update calls it, under the source's lock, for
// meta.yaml and the source's derived files (raw XML is stored once,
// StoreOnce); plan step 19's verify, under registry/'s lock (TryLock), for
// verify.log. Every directory on the way to p must still be a real one
// (RealDirs), and p itself missing or a regular file, by its exact name
// (regularAt, StoreOnce's check): it never writes over a name in another
// case, a symlink, a directory or another special file. The caller checked
// that before writing anything, so if it no longer holds, what is there
// changed while files were being written, and an earlier file may be
// written. Every error names p ("writing p: ..."), not only the temporary
// file, and is never a *Conflict (which means nothing was written), not
// even RealDirs' or regularAt's. It returns whether p was written: an error
// before the rename is "writing p: ..." and written false; one after it,
// the directory's sync, says p is written (landed), with written true.
func Replace(root, p string, body []byte) (written bool, err error) {
	if err := replaceAt(root, p, body); err != nil {
		return false, fmt.Errorf("writing %s: %v", p, err)
	}
	return true, landed(filepath.Join(root, filepath.FromSlash(p)), p)
}

// replaceAt is Replace up to the rename, its errors as they come.
func replaceAt(root, p string, body []byte) error {
	if err := RealDirs(root, path.Dir(p)); err != nil {
		return err
	}
	if err := regularAt(root, p); err != nil {
		return err
	}
	full := filepath.Join(root, filepath.FromSlash(p))
	tmp, err := writeTemp(filepath.Dir(full), body)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	return os.Rename(tmp, full)
}

// Said is the verb a command prints for one file a write of its returned
// (written, err) for: StoreOnce's stored, Replace's written, or a file of
// Update's Wrote. It is did ("wrote", "stored") whenever the file landed,
// beside an error too, which can then only say its directory's sync failed
// (landed); "unchanged" when nothing was to be written and nothing failed;
// and none (ok false) when the write failed before the file landed, which
// err says. So every caller says a file landed whenever it did, then
// reports err after it, and never calls a file unchanged beside a failure.
func Said(written bool, err error, did string) (verb string, ok bool) {
	switch {
	case written:
		return did, true
	case err == nil:
		return "unchanged", true
	}
	return "", false
}

// landed syncs the directory of full, the file at slash path p just linked
// or renamed into place, so it is on disk before the caller goes on: a
// record before its verify.log line (plan step 19). Its error says p is
// written, since it is, and that a crash may yet lose it: not "writing p",
// which says it isn't.
func landed(full, p string) error {
	if err := syncDir(filepath.Dir(full)); err != nil {
		return fmt.Errorf("%s is written, but %w, so a crash may yet lose it", p, err)
	}
	return nil
}

// syncDirFile syncs an open directory: a variable only so that a test can
// make it fail once a file has landed in the directory, which nothing else
// reaches.
var syncDirFile = (*os.File).Sync

// syncDir syncs the directory dir; any error, opening it included, is
// "syncing dir: ...".
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err == nil {
		err = syncDirFile(d)
		if cerr := d.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		return fmt.Errorf("syncing %s: %w", dir, err)
	}
	return nil
}

// writeTemp writes body, mode 0644 and synced, to a new temporary file in
// dir (TempPattern) and returns its path. The caller removes it.
func writeTemp(dir string, body []byte) (string, error) {
	tmp, err := os.CreateTemp(dir, TempPattern)
	if err != nil {
		return "", err
	}
	_, err = tmp.Write(body)
	if err == nil {
		err = tmp.Chmod(0o644)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

// link places tmp, holding body, at full (slash path p) by a hard link, which
// fails if anything is there. Then (something written since StoreOnce read
// full, or a symlink to nothing) what is there is compared, never replaced:
// the same bytes are a no-op (stored false), others a *Conflict.
func link(tmp, full, p string, body []byte) (stored bool, err error) {
	err = os.Link(tmp, full)
	if err == nil {
		return true, landed(full, p)
	}
	if !errors.Is(err, fs.ErrExist) {
		return false, fmt.Errorf("storing %s: a file is placed by hard link so it never overwrites one, and the link failed (a filesystem without hard links, such as FAT or exFAT, can't hold the corpus): %w", p, err)
	}
	have, err := os.ReadFile(full)
	if err != nil {
		return false, fmt.Errorf("%s exists but can't be read: %w", p, err)
	}
	return false, compare(p, have, body)
}

// regularAt is the one check of the file itself at slash path p under
// root, which StoreOnce and Replace make before they write: found by exact
// name among its directory's entries (exactly), so a name that differs from
// p's only in case, whatever it is, is a *Conflict; and missing, or a
// regular file: a symlink (even to a regular file), a directory or another
// special file there is a *Conflict, so a file is never compared, or
// written, through a link or over anything but a file.
func regularAt(root, p string) error {
	dir := path.Dir(p)
	ents, err := readDir(root, dir)
	if err != nil {
		return err
	}
	e, err := exactly(ents, dir, path.Base(p))
	if err != nil {
		return err
	}
	if e != nil && !e.Type().IsRegular() {
		return Conflictf("%s is not a regular file (a symlink or a directory, say); a file is stored, compared and replaced only as one", p)
	}
	return nil
}

// RealDirs is the one check of the way to a corpus file. It returns a
// *Conflict when an entry on slash path dir under root, dir itself
// included, is anything but a real directory (a symlink, even to a
// directory, or a file), or when an entry beside one differs from its name
// only in case (exactly). A corpus file is read and written only through
// real directories, so nothing stored lands outside the root or behind a link
// git can't see through, and only by the names git records. Each element
// is found by exact name among its parent's entries (ReadDir), as Read
// finds a source's files. A missing entry ends the walk: what StoreOnce
// creates there is real and named as asked. dir must name a
// directory below root: a slash path with no "." or ".." element, no empty
// one and no leading or trailing slash (fs.ValidPath, root itself
// excluded); any other is an error, so no path leaves the root. A
// directory on the way that can't be read is an error as is.
func RealDirs(root, dir string) error {
	if !fs.ValidPath(dir) || dir == "." {
		return fmt.Errorf("l0: %q is not a slash path to a directory below the corpus root", dir)
	}
	parent := ""
	for _, name := range strings.Split(dir, "/") {
		ents, err := readDir(root, parent)
		if err != nil {
			return err
		}
		e, err := exactly(ents, parent, name)
		switch {
		case err != nil:
			return err
		case e == nil:
			return nil
		case !e.IsDir():
			return Conflictf("%s is not a real directory (it is a symlink or a file); regcorpus reads and writes the corpus only through real directories under its root", path.Join(parent, name))
		}
		parent = path.Join(parent, name)
	}
	return nil
}

// exactly is the entry of ents, the entries of slash path dir, named
// exactly name, or nil when there is none. An entry whose name differs from
// name only in case (strings.EqualFold: "TREE.JSON", "RAW", or "ſources",
// whose U+017F folds to "s") is a *Conflict, whatever it is (a file, a
// directory, a symlink), on every filesystem: a case-insensitive one (APFS,
// the default on macOS) would read and write it as name while git records
// the other.
func exactly(ents []fs.DirEntry, dir, name string) (fs.DirEntry, error) {
	var found fs.DirEntry
	for _, e := range ents {
		switch {
		case e.Name() == name:
			found = e
		case strings.EqualFold(e.Name(), name):
			return nil, Conflictf("%s is named %s in another case; a case-insensitive filesystem would read and write it as %s while git records %s",
				path.Join(dir, e.Name()), name, path.Join(dir, name), e.Name())
		}
	}
	return found, nil
}

// compare returns nil when the stored bytes have (at slash path p) equal
// body, and a *Conflict naming p and both hashes when they don't.
func compare(p string, have, body []byte) error {
	if bytes.Equal(have, body) {
		return nil
	}
	return Conflictf("%s exists with different bytes (stored sha256 %s, new sha256 %s); a stored file is never overwritten",
		p, SHA256Hex(have), SHA256Hex(body))
}

// SHA256Hex is b's sha256 as 64 lowercase hex digits.
func SHA256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
