package verify

import (
	"fmt"
	"io"

	"github.com/okja-engineering/reg-corpus/internal/lookup"
)

// InventoryMain is not built yet (plan step 14).
func InventoryMain(c lookup.Corpus, args []string, stdout, stderr io.Writer) int {
	fmt.Fprintln(stderr, "regcorpus inventory: not built yet (plan step 14)")
	return 1
}
