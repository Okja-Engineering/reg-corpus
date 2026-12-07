package lookup

import (
	"fmt"
	"io"
)

// ShowMain is not built yet (plan step 15).
func ShowMain(c Corpus, args []string, stdout, stderr io.Writer) int {
	fmt.Fprintln(stderr, "regcorpus show: not built yet (plan step 15)")
	return 1
}
