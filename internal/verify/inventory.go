package verify

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/sink"
)

const inventoryUsage = `usage: regcorpus inventory --init

Writes one inventory file for each inventoried section of the source
table (today 1024.41, registry/inventory/1024.41.yaml), holding one
empty entry, "<anchor>: {}", per operative anchor of the section, in
document order, then of Supplement I's comments on it (supplement-i/41),
in document order, for a person to sign off by hand with reviewed: {by,
on}, or na: <reason> and reviewed (R3; plan step 14, ADR 0022). Run from
the corpus root, by a person: an agent never runs it (AGENTS.md, R11). It
reads the inventoried section's and its comments' stored sources and
checks them as regcorpus text does before writing anything; a cite-only
section (1024.30, 1024.31) has no inventory, and its source isn't
checked.

It never overwrites an inventory, whose entries a person writes: a file
already there with the same bytes is left as it is ("unchanged"), and one
with other bytes is refused; a person who means to start over deletes it
first. It creates registry/ if missing, takes registry/'s lock, as
regcorpus verify does, and stores each file once, never half-written,
through real directories only, by its exact name.

Exit 0: written, or unchanged; a line on stdout per file, as it is
stored. Exit 1: a file is there with other bytes, a symlink or a
directory is where it goes, a name differs from it only in case, a
symlink or a file is where registry/ or registry/inventory/ should be, a
stored source refuses (run regcorpus text on one of its anchors to see
why), or another regcorpus verify or inventory --init holds registry/'s
lock. A refusing source or a held lock stops it before anything is
written; files are stored one by one, so one refused leaves it as it was
and a file stored before it stored, its line printed. Exit 2: a usage
error (no --init, an argument, a flag but --init and -h), not the corpus
root, a file that can't be read or written (one stored before only its
directory's sync failed has its line printed), or a write to stdout that
fails. -h or --help prints this and exits 0.
`

// never is what follows a refusal of a file inventory --init would write.
const never = "inventory --init never overwrites an inventory, whose entries a person writes (R3); a person who means to start over deletes it first"

// InventoryMain runs `regcorpus inventory --init` (R3; plan step 14, ADR
// 0022) on c, the source table at the corpus root, with args (excluding
// the command name), and returns the exit code: 0 written or unchanged; 1
// a file with other bytes or a path conflict (*l0.Conflict), a stored
// source that refuses, registry/ locked; 2 usage, not the corpus root, a
// file it can't read or write. It renders every inventory file before it
// creates or writes anything, so a refusal leaves registry/ as it was, and
// creates nothing before its arguments are accepted.
func InventoryMain(c lookup.Corpus, args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("regcorpus inventory", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	initFlag := fl.Bool("init", false, "")
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "regcorpus inventory: "+format+"\n", a...)
		sink.Print(stderr, inventoryUsage)
		return 2
	}
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			sink.Print(stdout, inventoryUsage)
			return 0
		}
		return usageError("%v", err)
	}
	switch {
	case fl.NArg() == 1:
		return usageError("1 argument; inventory --init takes none")
	case fl.NArg() > 1:
		return usageError("%d arguments; inventory --init takes none", fl.NArg())
	case !*initFlag:
		return usageError("no --init; inventory takes --init")
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "regcorpus inventory: %v\n", err)
		var conflict *l0.Conflict
		if errors.As(err, &conflict) {
			return 1
		}
		return 2
	}
	if err := l0.CorpusRoot(c.Root, c.Dir, "regcorpus inventory --init"); err != nil {
		return fail(err)
	}
	files, err := inventories(c)
	if err != nil {
		return fail(err)
	}
	unlock, err := lockRegistry(c.Root)
	if errors.Is(err, l0.ErrLocked) {
		fmt.Fprintln(stderr, "regcorpus inventory: another regcorpus verify or inventory --init is running (registry/ is locked); nothing is written")
		return 1
	}
	if err != nil {
		return fail(err)
	}
	defer unlock()
	for _, f := range files {
		stored, err := l0.StoreOnce(c.Root, f.path, f.body)
		switch verb, ok := l0.Said(stored, err, "wrote"); {
		case stored: // with an error too, when only the directory's sync failed
			fmt.Fprintf(stdout, "%s: %s %d entries, every operative anchor of %s, each empty for a person to sign off (R3)\n", f.path, verb, f.n, f.of)
		case ok:
			fmt.Fprintf(stdout, "%s: %s, %d entries\n", f.path, verb, f.n)
		}
		var conflict *l0.Conflict
		switch {
		case errors.As(err, &conflict):
			fmt.Fprintf(stderr, "regcorpus inventory: %v; %s\n", err, never)
			return 1
		case err != nil:
			return fail(err)
		}
	}
	return 0
}

// inventoryFile is one inventory file as --init writes it: its slash path,
// its bytes, its entries' count and what they list.
type inventoryFile struct {
	path string
	body []byte
	n    int
	of   string // "1024.41 and of supplement-i/41"
}

// inventories renders the inventory file of each inventoried section of c
// (lookup.Index.Inventoried), an empty entry per operative anchor of the
// section and its comments (Index.Operative), or returns the first
// refusal: a source the index refused, an *l0.Conflict when its stored
// files refuse.
func inventories(c lookup.Corpus) ([]inventoryFile, error) {
	ix := c.Index()
	var out []inventoryFile
	for _, name := range ix.Inventoried() {
		ops, err := ix.Operative(name)
		if err != nil {
			return nil, err
		}
		inv := &registry.Inventory{}
		for _, id := range ops {
			inv.Entries = append(inv.Entries, registry.InventoryEntry{Anchor: registry.AnchorID(id)})
		}
		body, err := registry.MarshalInventory(inv)
		if err != nil {
			return nil, err
		}
		of := name
		for _, s := range c.Sources {
			if s.Name == name && s.Comments != nil {
				of += " and of " + s.Comments.Name
			}
		}
		out = append(out, inventoryFile{registry.InventoryPath(name), body, len(ops), of})
	}
	return out, nil
}

// lockRegistry creates registry/ under root if it is missing, a real
// directory (l0.RealDirs: a symlink or a file there is an *l0.Conflict),
// and takes its lock without waiting (l0.TryLock; l0.ErrLocked while
// another writer holds it): the lock regcorpus verify takes too (plan step
// 19), so one writer at a time writes under registry/.
func lockRegistry(root string) (unlock func(), err error) {
	if err := l0.RealDirs(root, "registry"); err != nil {
		return nil, err
	}
	dir := filepath.Join(root, "registry")
	if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	return l0.TryLock(dir)
}
