package check

import (
	"slices"
	"strings"
)

// scope is what a row of the rule table judges; the mode selects scopes
// (ADR 0021, decision 2).
type scope int

const (
	scopeTop             scope = iota // the top-level names
	scopeL0                           // every L0 source, and a tree's copy of sources/
	scopeRegistry                     // registry/: its layout, records and verify.log
	scopeInventory                    // registry/inventory/
	scopeRealDirs                     // registry/ and registry/records/ real directories (--staging)
	scopeStagedStructure              // staging/ and a proposal's schema, file name, id, level and G16
	scopeStagedContent                // everything else on a proposal
	scopeComplete                     // --complete's rules
	scopeExtraction                   // stage 02's manifests, and the staged records they list (--staging)
)

var modeScopes = map[Mode][]scope{
	ModeCorpus:   {scopeTop, scopeL0, scopeRegistry, scopeInventory, scopeStagedStructure},
	ModeStaging:  {scopeTop, scopeRealDirs, scopeL0, scopeStagedStructure, scopeStagedContent, scopeExtraction},
	ModeComplete: {scopeTop, scopeL0, scopeRegistry, scopeInventory, scopeStagedStructure, scopeComplete},
}

// row is one row of the rule table: a rule, what it judges, and how.
type row struct {
	rule  string
	scope scope
	run   func(s *Snapshot, c *corpusData) []Violation
}

// rows is the one rule table (ADR 0021, decision 1), in the order the
// spec's C6 list gives the rules; within a rule, registry before staged.
var rows = []row{
	{ruleSchema, scopeRegistry, func(s *Snapshot, c *corpusData) []Violation { return schemaRecords(c.records) }},
	{ruleSchema, scopeInventory, schemaInventories},
	{ruleSchema, scopeStagedStructure, func(s *Snapshot, c *corpusData) []Violation { return schemaRecords(c.staged) }},
	{ruleQuotes, scopeRegistry, func(s *Snapshot, c *corpusData) []Violation { return quotes(c, c.records) }},
	{ruleQuotes, scopeStagedContent, func(s *Snapshot, c *corpusData) []Violation { return quotes(c, c.staged) }},
	{ruleValues, scopeRegistry, func(s *Snapshot, c *corpusData) []Violation { return values(c.records) }},
	{ruleValues, scopeStagedContent, func(s *Snapshot, c *corpusData) []Violation { return values(c.staged) }},
	{ruleLeadIns, scopeRegistry, func(s *Snapshot, c *corpusData) []Violation { return leadIns(c, c.records) }},
	{ruleLeadIns, scopeStagedContent, func(s *Snapshot, c *corpusData) []Violation { return leadIns(c, c.staged) }},
	{ruleHashes, scopeL0, hashesL0},
	{ruleHashes, scopeRegistry, hashesRecords},
	{ruleState, scopeTop, topLevel},
	{ruleState, scopeRegistry, registryState},
	{ruleState, scopeRealDirs, realDirs},
	{ruleState, scopeStagedStructure, stagingState},
	{ruleState, scopeStagedContent, stagedPrompt},
	{ruleReferences, scopeRegistry, referencesRegistry},
	{ruleReferences, scopeInventory, referencesInventory},
	{ruleReferences, scopeStagedStructure, stagedStem},
	{ruleReferences, scopeStagedContent, referencesStaged},
	{ruleDuplicates, scopeStagedContent, duplicates},
	{ruleCoverage, scopeComplete, coverage},
	{ruleTopics, scopeComplete, topics},
	{ruleExtraction, scopeExtraction, extraction},
}

// Violations runs the rows the snapshot's mode selects and returns their
// violations sorted by path, then by row, then in the order a row found
// them. prepare must have run.
func (s *Snapshot) Violations() []Violation {
	var out []Violation
	for _, r := range rows {
		if slices.Contains(modeScopes[s.mode], r.scope) {
			out = append(out, r.run(s, s.parsed)...)
		}
	}
	slices.SortStableFunc(out, func(a, b Violation) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// filled is i with each "<name>" placeholder in its text replaced, pairs
// of placeholder and value (ADR 0021: "<…> in a text is filled in").
func filled(i issue, pairs ...string) issue {
	i.text = strings.NewReplacer(pairs...).Replace(i.text)
	return i
}
