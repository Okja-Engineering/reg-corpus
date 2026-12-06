package check

import (
	"maps"
	"slices"
)

// Stubs (red).
func hashesL0(s *Snapshot, c *corpusData) []Violation      { return nil }
func hashesRecords(_ *Snapshot, c *corpusData) []Violation { return nil }

// sortedKeys is m's keys, sorted.
func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }
