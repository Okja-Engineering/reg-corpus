package check

import "github.com/okja-engineering/reg-corpus/internal/registry"

// Stubs (red): the schema and quotes rules arrive with the green commits.

func schemaRecords(recs []*record) []Violation                 { return nil }
func schemaInventories(_ *Snapshot, c *corpusData) []Violation { return nil }
func quotes(c *corpusData, recs []*record) []Violation         { return nil }
func citePaths(r *registry.Record) map[registry.AnchorID]string {
	return nil
}
