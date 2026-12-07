package ecfr

import (
	"io"

	"github.com/okja-engineering/reg-corpus/internal/lookup"
)

// ShowMain runs `regcorpus show [--staging] [--json] <ID>[@rev]` (R8; plan
// step 15, ADR 0022) in the current directory and returns the exit code
// (lookup.ShowMain gives them). Its handler is here, as text's is, because
// the source table is (the chief of staff's F7).
func ShowMain(args []string, stdout, stderr io.Writer) int {
	return showMain(".", args, stdout, stderr)
}

func showMain(root string, args []string, stdout, stderr io.Writer) int {
	return lookup.ShowMain(Corpus(root), args, stdout, stderr)
}
