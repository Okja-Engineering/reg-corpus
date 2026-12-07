package extract

import "fmt"

// template prints a skeleton for a record a person writes (Main's usage).
func (c *cmd) template(anchors []string) int {
	fmt.Fprintln(c.stderr, "regcorpus extract: --template is not built yet")
	return 2
}
