package ecfr

import (
	"io"

	"github.com/okja-engineering/reg-corpus/internal/extract"
)

// ExtractMain runs `regcorpus extract` (R2a; plan step 16, ADR 0023) in
// the current directory and returns the exit code (extract.Main gives
// them). Its handler is here, as text's is, because the source table is
// (the chief of staff's F7); extract reads L0 through Corpus and never
// imports this package, so it has no network code.
func ExtractMain(args []string, stdout, stderr io.Writer) int {
	return extract.Main(Corpus, ".", args, stdout, stderr)
}
