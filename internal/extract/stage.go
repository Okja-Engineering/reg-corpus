package extract

import "fmt"

// stage writes one call's proposals (Main's usage).
func (c *cmd) stage(s stageArgs) int {
	fmt.Fprintln(c.stderr, "regcorpus extract: --stage is not built yet")
	return 2
}
