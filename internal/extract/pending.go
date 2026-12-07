package extract

import "errors"

// pending prints the units a run calls the model for (Main's usage).
func (c *cmd) pending(model string, unitIDs []string) int {
	return c.fail(errors.New("--pending is not built yet"))
}

// total prints the records the manifest lists (Main's usage).
func (c *cmd) total() int {
	return c.fail(errors.New("--total is not built yet"))
}
