package check

import (
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// The rules, by the names the spec's C6 list gives them (ADR 0021,
// decision 1), each printed at the start of its lines.
const (
	ruleSchema     = "C6 schema"
	ruleQuotes     = "C6 quotes"
	ruleValues     = "C6 values"
	ruleLeadIns    = "C6 lead-ins"
	ruleHashes     = "C6 hashes"
	ruleState      = "C6 registry-state"
	ruleReferences = "C6 references"
	ruleDuplicates = "C6 duplicates"
	ruleCoverage   = "C6 coverage"
	ruleReviewed   = "C6 reviewed"
	ruleTopics     = "C6 topics"
	ruleExtraction = "C6 extraction"
)

// issue is one row of check's problem table (ADR 0021, "Problem codes"):
// a code, the rule it fails, and its text, declared together, so a
// Violation, built only from one (violation, staged), can't pair them
// wrongly. A text ending "(the error follows)", "(the reason follows)" or
// "(the refusal follows, …)" is printed with ": " and that detail after
// it, quoted (Violation.Detail).
type issue struct{ code, rule, text string }

// issues is check's table, in the order the declarations run; a sync test
// holds it equal to ADR 0021's Q, V, L, H, G, X, D, K and T rows.
var issues []issue

func problem(code, rule, text string) issue {
	i := issue{code, rule, text}
	issues = append(issues, i)
	return i
}

var (
	qNoCite   = problem("Q01", ruleQuotes, "a cited field with no cite")
	qNoText   = problem("Q02", ruleQuotes, "a cited field with no text")
	qShort    = problem("Q03", ruleQuotes, "a quote under 4 words")
	qInvalid  = problem("Q04", ruleQuotes, "a quote that isn't valid text")
	qNoAnchor = problem("Q05", ruleQuotes, "a cite naming no anchor")
	qNotFound = problem("Q06", ruleQuotes, "a quote not found at its anchors (a quote crosses a join only between anchors consecutive in the document)")

	vAmount     = problem("V01", ruleValues, "amount is not a number read in the term's quote")
	vSaturdays  = problem("V02", ruleValues, `excluding_weekends_holidays, but the quote lacks the word "Saturdays"`)
	vCalendar   = problem("V03", ruleValues, "calendar, but day_type_cite isn't 1024-31-day")
	vQualAmount = problem("V04", ruleValues, "qualitative, but it has an amount")

	lLeadIn = problem("L01", ruleLeadIns, "cites an anchor under a conditional lead-in the record doesn't cite")

	hNoEntry  = problem("H01", ruleHashes, "no verification.source_hashes entry for this anchor")
	hStale    = problem("H02", ruleHashes, "its source_hashes entry is not the anchor's sha256 (its text changed since verification)")
	hExtra    = problem("H03", ruleHashes, "source_hashes holds an entry for an anchor the record doesn't cite")
	hL0       = problem("H04", ruleHashes, "an L0 source refuses (the refusal follows, quoted as regcorpus text prints it)")
	hCopy     = problem("H05", ruleHashes, "the copy of the tree's sources/ refuses this entry (the reason follows)")
	gBelow    = problem("G01", ruleState, "below text-verified; registry/ holds only verified records")
	gMissing  = problem("G02", ruleState, "missing (incomplete verification)")
	gPrompt   = problem("G03", ruleState, "no prompt_version")
	gNotFetch = problem("G04", ruleState, "a staged record not at fetched")
	gDisagree = problem("G05", ruleState, "the verify.log line for this file disagrees with the record's rev or verification")
	gUnlogged = problem("G06", ruleState, "no matching verify.log line")
	gNoLog    = problem("G07", ruleState, "no matching verify.log line (registry/verify.log is missing)")
	gMismatch = problem("G08", ruleState, "sha256 mismatch: file is <sha256>; verify.log has <sha256s> for <ID>")
	gRecords  = problem("G09", ruleState, "registry/records/ holds only record files, each a regular file named for its record ID and .yaml (e.g. RX-41-A-01.yaml)")
	gLayout   = problem("G10", ruleState, "not in the registry layout: records/RX-*.yaml, verify.log, topics.yaml, inventory/*.yaml (names are case-sensitive)")
	gASCII    = problem("G11", ruleState, "top-level name is not ASCII; a checkout could fold it into registry/, staging/ or sources/")
	gKind     = problem("G12", ruleState, "is a <kind>; registry/ holds only regular files")
	gFolds    = problem("G13", ruleState, "top-level name folds to registry, staging or sources but isn't it")
	gStaging  = problem("G14", ruleState, "staging is not a real directory; it is read only as one")
	gRead     = problem("G15", ruleState, "cannot read (the error follows)")
	gDecided  = problem("G16", ruleState, "a staged record whose ID and rev a verify.log line already names (decided; a re-proposal is refused in phase 1)")
	gWant     = problem("G17", ruleState, "is a <kind>; the registry layout needs a <want> here")

	xNoRecord   = problem("X01", ruleReferences, "applies_to names no record in registry/")
	xAnchorRule = problem("X02", ruleReferences, "applies_to names an anchor rule")
	xNoSuper    = problem("X03", ruleReferences, "superseded_by names no record in registry/")
	xSuperseded = problem("X04", ruleReferences, "superseded with no superseded_by")
	xStem       = problem("X05", ruleReferences, "id is not the file's name")
	xOperative  = problem("X06", ruleReferences, "names no operative anchor of its section")
	xInventory  = problem("X07", ruleReferences, "an inventory file of no inventoried section")

	dDuplicate = problem("D01", ruleDuplicates, "the same action cite and quote as another staged record")

	kNeither   = problem("K01", ruleCoverage, "neither cited by an active record nor na")
	kNoEntry   = problem("K02", ruleReviewed, "no inventory entry")
	kUnseen    = problem("K03", ruleReviewed, "not reviewed")
	kNoFile    = problem("K04", ruleReviewed, "inventory file missing; a person runs regcorpus inventory --init")
	kRefused   = problem("K05", ruleCoverage, "not judged while L0 or this inventory file refuses (another line says why)")
	kRefusedRv = issue{kRefused.code, ruleReviewed, kRefused.text} // K05, printed under each rule

	tNotBuilt = problem("T01", ruleTopics, "not checked: topics.yaml's schema and the topic rules arrive in plan step 20")

	uNotUnit   = problem("U01", ruleExtraction, "a units.yaml entry that doesn't resolve, isn't a valid unit root, or holds no anchor")
	uUncovered = problem("U02", ruleExtraction, "an operative anchor of an inventoried section or its comments in no unit's content")
	uTwice     = problem("U03", ruleExtraction, "an anchor in two units' content")
	uXref      = problem("U04", ruleExtraction, "an xrefs ID that names no anchor, or one in the unit's own content")
	uSchema    = problem("U05", ruleExtraction, "units.yaml missing or not in the schema")
	mSchema    = problem("M01", ruleExtraction, "the manifest missing or not in the schema (either line form)")
	mNoLine    = problem("M02", ruleExtraction, "a unit with no manifest line")
	mBadLine   = problem("M03", ruleExtraction, "a manifest line for no unit, or two for one")
	mUnlisted  = problem("M04", ruleExtraction, "a staged record whose prompt_version isn't manual, listed under no manifest line")
	mListed    = problem("M05", ruleExtraction, "an ID listed twice in the manifest, under two lines or under one")
)

// unitsCodes are units/'s codes for units.yaml and the manifest, by code.
var unitsCodes = map[string]issue{
	"U01": uNotUnit, "U02": uUncovered, "U03": uTwice, "U04": uXref, "U05": uSchema,
	"M01": mSchema, "M02": mNoLine, "M03": mBadLine, "M04": mUnlisted, "M05": mListed,
}

// Text is the text of the code a line printed, and whether there is one:
// a row of check's table, a coarse code, or a row of internal/registry's.
// A writer that prints a closed line (extract --stage's repair turn; ADR
// 0023) prints the rule's text with it; the table's text holds no value.
func Text(code string) (string, bool) {
	for _, i := range issues {
		if i.code == code {
			return i.text, true
		}
	}
	for _, c := range coarses {
		if c.code == code {
			return c.text, true
		}
	}
	return registry.Text(code)
}

// A coarse code (ADR 0021, decision 4): what a fine code whose condition
// names an enum value prints as on a staged record, with the rule it
// prints under and where.
type coarse struct {
	code, rule, text string
	members          []string
	at               func(path string) string
}

// coarses are W01 to W04, the staged codes no single enum value defines.
var coarses = []coarse{
	{"W01", ruleSchema, "a key this record's kind, status, modality, day type or combine needs is missing, or one it doesn't allow is there",
		[]string{"S12", "S13", "S36", "S37", "S40", "S41", "S45", "S46", "S47", "X04"}, enclosing},
	{"W02", ruleValues, "the day type and the term's text or fields disagree",
		[]string{"V01", "V02", "V03", "V04"}, func(p string) string { return p }},
	{"W03", ruleReferences, "an applies_to entry names no obligation record",
		[]string{"X01", "X02"}, func(p string) string { return p }},
	{"W04", ruleState, "the level, or a verification field, doesn't fit a staged record",
		[]string{"G04", "E09", "S39"}, func(string) string { return "verification" }},
}

// staged is what a problem of fine code code, at closed path path, prints
// as on a staged record: its staged code, the rule that code prints under
// (rule, the fine code's, unless a coarse code takes it), and its path
// (stagedPath). It is the only route from a problem to a staged line.
func staged(code, rule, path string) (string, string, string) {
	for _, c := range coarses {
		for _, m := range c.members {
			if m == code {
				return c.code, c.rule, c.at(path)
			}
		}
	}
	return code, rule, path
}

// enclosing is path without its last key and any index after it, or
// registry.Document when nothing is left: deadline.parts[1].when is
// deadline.parts[1], deadline.amount deadline, action <document>.
func enclosing(path string) string {
	i := strings.LastIndexByte(path, '.')
	if i < 0 {
		return registry.Document
	}
	return path[:i]
}
