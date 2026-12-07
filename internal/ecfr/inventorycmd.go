package ecfr

import (
	"io"

	"github.com/okja-engineering/reg-corpus/internal/verify"
)

// InventoryMain runs `regcorpus inventory --init` (R3; plan step 14, ADR
// 0022) in the current directory and returns the exit code
// (verify.InventoryMain gives them). Its handler is here, as text's is,
// because the source table is (the chief of staff's F7); the writer is
// internal/verify's, which never imports this package, so it has no
// network code.
func InventoryMain(args []string, stdout, stderr io.Writer) int {
	return verify.InventoryMain(Corpus("."), args, stdout, stderr)
}
