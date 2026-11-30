package ecfr

import (
	"io"

	"github.com/okja-engineering/reg-corpus/internal/lookup"
)

// TextMain runs `regcorpus text [--json] <anchor>` (R8; plan step 7, ADR
// 0015) in the current directory and returns the exit code (lookup.TextMain
// gives them). Its handler is here, as parse's is, because the source table
// is (the chief of staff's F7); the resolver and the printers are
// internal/lookup's, which never imports this package, so it has no network
// code: it checks each source it reads from its stored raw XML, offline, as
// parse and fetch --verify's first check do (anchors.CheckStored, and
// CheckStoredOn for the comments line).
func TextMain(args []string, stdout, stderr io.Writer) int {
	return textMain(".", args, stdout, stderr)
}

func textMain(root string, args []string, stdout, stderr io.Writer) int {
	return lookup.TextMain(corpus(root), args, stdout, stderr)
}

// corpus is the source table as internal/lookup reads it, under root: each
// section by its name and stored form, its anchors pending until its parser
// goldens are in (Goldens names the plan step that adds them), and the
// source holding Supplement I's comments on it, if the table has one
// (commentsOn: supplement-i/41 for 1024.41; plan step 8, ADR 0016). A slice
// of Supplement I is reached only through the section it interprets, since
// its anchor IDs are under that section's.
func corpus(root string) lookup.Corpus {
	c := lookup.Corpus{Root: root, Dir: sourcesDir}
	for _, s := range sources {
		if s.isSlice() {
			continue
		}
		ls := lookup.Source{Name: s.Name, Stored: s.stored(), Pending: s.Goldens}
		if cs, ok := commentsOn(s); ok {
			ls.Comments = &lookup.Source{Name: cs.Name, Stored: cs.stored(), Pending: cs.Goldens}
		}
		c.Sources = append(c.Sources, ls)
	}
	return c
}
