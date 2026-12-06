package ecfr

import (
	"io"

	"github.com/okja-engineering/reg-corpus/internal/check"
)

// CheckMain runs `regcorpus check` (C6, R5; plan step 13, ADR 0021) and
// returns the exit code (check.Main gives them). Its handler is here, as
// text's is, because the source table is (the chief of staff's F7):
// check reads L0 through Corpus and never imports this package, so it has
// no network code.
func CheckMain(args []string, stdout, stderr io.Writer) int {
	return check.Main(Corpus, args, stdout, stderr)
}
