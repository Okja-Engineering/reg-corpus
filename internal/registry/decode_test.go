// Tests for what ParseRecord refuses (design sections 3.7 and 4; ADR 0020):
// one inline document per row, each with its exact problems (path, line,
// column, message), and no message that repeats a value from the file.
package registry_test

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode"
	"unicode/utf16"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// The messages, as the tests pin them.
const (
	mRequired   = "required"
	mKindReq    = "required for this kind of record"
	mQualReq    = "required unless the deadline is qualitative"
	mWhenReq    = "required in a by_condition part"
	mBlank      = "blank"
	mUnknown    = "unknown key"
	mTwice      = "given twice"
	mTwiceCite  = "given twice in this cite"
	mAlias      = "an alias; write the value out"
	mAnchor     = "an anchor; anchors and aliases are not allowed"
	mMerge      = "a merge key; write the keys out"
	mTag        = "an explicit tag; tags are not allowed"
	mNull       = "null; omit it instead"
	mNotYAML    = "not valid YAML"
	mEmpty      = "an empty document"
	mSecond     = "a second document; a file holds one"
	mNotMapping = "not a mapping"
	mNotList    = "not a list"
	mNotString  = "not a string"
	mKeyString  = "not a string key"
	mInt        = "not a whole number from 1, written plainly"
	mBool       = "not true or false"
	mID         = "not a record ID (RX-41-NAME-NN)"
	mAnchorID   = "not an anchor ID"
	mCite       = "not an anchor ID or a list of them"
	mPrompt     = "not a prompt version (manual or extract-vN)"
	mDate       = "not a date (YYYY-MM-DD)"
	mSHA        = "not a sha256 (64 lowercase hex digits)"
	mOblKey     = "not a key of an obligation record"
	mRuleKey    = "not a key of an anchor_rule record"
	mCompound   = "not a key of a compound deadline"
	mNest       = "not a key of a part; parts don't nest"
	mParts      = "two or more parts"
	mWhenOnly   = "only in a by_condition part"
	mCalendar   = "only on a calendar deadline"
	mSuperseded = "only on a superseded record"
	mSelf       = "the record's own ID"
	mProhib     = "only on a prohibition"
	mSameEvent  = "the same event as from"
	mFetched    = "not at level fetched"
	mNotUTF8    = "not UTF-8; write UTF-8 without a byte order mark"
	mBOM        = "a byte order mark; write UTF-8 without one"
	mBreak      = `a raw NEL, LS or PS line break; write it escaped (\N, \L or \P) in a double-quoted string`
	mUTF8       = "not valid UTF-8"
	mNotDL      = "not a simple or compound deadline"
	mName       = "not a name: letters, marks, ASCII digits, . ' or -, one space between words, 1 to 80 in all"

	mKinds      = "not one of obligation, anchor_rule"
	mStatuses   = "not one of active, superseded, withdrawn"
	mModalities = "not one of obligation, prohibition, permission"
	mDayTypes   = "not one of calendar, excluding_weekends_holidays, entity_business_day, qualitative"
	mEvents     = "not one of application_received, application_complete, application_facially_complete, " +
		"acknowledgment_notice_provided, determination_notice_provided, offer_provided, appeal_made, " +
		"foreclosure_sale_date, first_notice_or_filing, delinquency_start, servicing_transfer_date"
	mDirections = "not one of after, before"
	mBounds     = "not one of ceiling, floor"
	mCombines   = "not one of earliest_of, by_condition"
	mLevels     = "not one of fetched, text-verified, second-reviewed"
	mMethods    = "not one of proposal_review, blind_rederive"
)

const h64 = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// Two parts, for compound rows: partA's and partB's markers are distinct.
const (
	partA = "{amount: 43, day_type: entity_business_day, anchor_event: offer_provided, direction: after, " +
		"bound: ceiling, inclusive: true, cite: 9999-99-a-2-i, text: echo foxtrot golf hotel}"
	partB = "{amount: 13, day_type: entity_business_day, anchor_event: appeal_made, direction: after, " +
		"bound: ceiling, inclusive: true, cite: 9999-99-a-interp-1, text: india juliet kilo lima}"
	whenA = ", when: {cite: 9999-99-a-2-i, text: quebec romeo sierra tango}}"
	whenB = ", when: {cite: 9999-99-a-1, text: uniform victor whiskey xray}}"
)

// utf16LE is s encoded as UTF-16, little-endian, after a byte order mark.
func utf16LE(s string) string {
	b := []byte{0xff, 0xfe}
	for _, u := range utf16.Encode([]rune(s)) {
		b = append(b, byte(u), byte(u>>8))
	}
	return string(b)
}

func compound(combine, parts string) string {
	return oblBase + "deadline: {combine: " + combine + ", parts: [" + parts + "], cite: 9999-99-a-1, text: mike november oscar papa}\n"
}

func deadline(term string) string { return oblBase + "deadline: " + term + "\n" }

// atFetched replaces oblBase's verification line.
func withVerification(line string) string {
	return with(oblBase, "verification: {level: fetched}", line)
}

// failRow is one refused document: its problems, and bad, the offending
// value no message may repeat ("" when the row has none).
type failRow struct {
	name string
	src  string
	want []want
	bad  string
}

func failRows() []failRow {
	enumRow := func(name, src, path, marker, msg, bad string) failRow {
		return failRow{name, src, []want{{path, marker, msg}}, bad}
	}
	rows := []failRow{
		// Each enum: a word outside the set, a case variant, and, for a
		// multi-word enum, the hyphen/underscore swap.
		enumRow("kind outside", with(oblBase, "kind: obligation", "kind: bogus"), "kind", "kind: |bogus", mKinds, "bogus"),
		enumRow("kind case", with(oblBase, "kind: obligation", "kind: Obligation"), "kind", "kind: |Obligation", mKinds, "Obligation"),
		enumRow("kind swap", with(ruleBase, "kind: anchor_rule", "kind: anchor-rule"), "kind", "kind: |anchor-rule", mKinds, "anchor-rule"),
		enumRow("status outside", with(oblBase, "status: active", "status: bogus"), "status", "status: |bogus", mStatuses, "bogus"),
		enumRow("status case", with(oblBase, "status: active", "status: Active"), "status", "status: |Active", mStatuses, "Active"),
		enumRow("modality outside", with(oblBase, "modality: obligation", "modality: bogus"), "modality", "modality: |bogus", mModalities, "bogus"),
		enumRow("modality case", with(oblBase, "modality: obligation", "modality: Prohibition"), "modality", "modality: |Prohibition", mModalities, "Prohibition"),
		enumRow("day_type outside", deadline(with(calTerm, "day_type: calendar", "day_type: bogus")), "deadline.day_type", "day_type: |bogus", mDayTypes, "bogus"),
		enumRow("day_type case", deadline(with(calTerm, "day_type: calendar", "day_type: Calendar")), "deadline.day_type", "day_type: |Calendar", mDayTypes, "Calendar"),
		enumRow("day_type swap", deadline(with(calTerm, "day_type: calendar", "day_type: entity-business-day")), "deadline.day_type", "day_type: |entity-business-day", mDayTypes, "entity-business-day"),
		enumRow("anchor_event outside", deadline(with(calTerm, "anchor_event: application_received", "anchor_event: bogus")), "deadline.anchor_event", "anchor_event: |bogus", mEvents, "bogus"),
		enumRow("anchor_event case", deadline(with(calTerm, "anchor_event: application_received", "anchor_event: Application_received")), "deadline.anchor_event", "anchor_event: |Application_received", mEvents, "Application_received"),
		enumRow("anchor_event swap", deadline(with(calTerm, "anchor_event: application_received", "anchor_event: application-received")), "deadline.anchor_event", "anchor_event: |application-received", mEvents, "application-received"),
		enumRow("direction outside", deadline(with(calTerm, "direction: after", "direction: bogus")), "deadline.direction", "direction: |bogus", mDirections, "bogus"),
		enumRow("direction case", deadline(with(calTerm, "direction: after", "direction: After")), "deadline.direction", "direction: |After", mDirections, "After"),
		enumRow("bound outside", deadline(with(calTerm, "bound: ceiling", "bound: bogus")), "deadline.bound", "bound: |bogus", mBounds, "bogus"),
		enumRow("bound case", deadline(with(calTerm, "bound: ceiling", "bound: Ceiling")), "deadline.bound", "bound: |Ceiling", mBounds, "Ceiling"),
		enumRow("combine outside", compound("bogus", partA+", "+partB), "deadline.combine", "combine: |bogus", mCombines, "bogus"),
		enumRow("combine case", compound("Earliest_of", partA+", "+partB), "deadline.combine", "combine: |Earliest_of", mCombines, "Earliest_of"),
		enumRow("combine swap", compound("earliest-of", partA+", "+partB), "deadline.combine", "combine: |earliest-of", mCombines, "earliest-of"),
		enumRow("level outside", withVerification("verification: {level: bogus}"), "verification.level", "level: |bogus", mLevels, "bogus"),
		enumRow("level case", withVerification("verification: {level: Fetched}"), "verification.level", "level: |Fetched", mLevels, "Fetched"),
		enumRow("level swap", withVerification(with(verified, "text-verified", "text_verified")), "verification.level", "level: |text_verified", mLevels, "text_verified"),
		enumRow("method outside", withVerification(with(verified, "proposal_review", "bogus")), "verification.method", "method: |bogus", mMethods, "bogus"),
		enumRow("method case", withVerification(with(verified, "proposal_review", "Proposal_review")), "verification.method", "method: |Proposal_review", mMethods, "Proposal_review"),
		enumRow("method swap", withVerification(with(verified, "proposal_review", "blind-rederive")), "verification.method", "method: |blind-rederive", mMethods, "blind-rederive"),
		enumRow("substitution from not an event", ruleBase+"substitution: {from: bogus, to: application_complete}\n", "substitution.from", "from: |bogus", mEvents, "bogus"),
		enumRow("an enum given a mapping", with(oblBase, "status: active", "status: {a: 1}"), "status", "status: |{a", mStatuses, ""),

		// Unknown keys, at every level.
		{"unknown key at top level", oblBase + "bogus_key: 1\n", []want{{"bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"unknown key in action", with(oblBase, "delta}", "delta, bogus_key: 1}"), []want{{"action.bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"unknown key in a deadline", deadline(with(calTerm, "text: echo", "bogus_key: 1, text: echo")), []want{{"deadline.bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"when on a simple deadline", deadline(with(calTerm, "text: echo", "when: {}, text: echo")), []want{{"deadline.when", "|when", mUnknown}}, ""},
		{"unknown key in a part", compound("earliest_of", with(partA, "amount: 43", "bogus_key: 1, amount: 43")+", "+partB),
			[]want{{"deadline.parts[0].bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"unknown key in when", compound("by_condition", with(partA, "}", ", when: {bogus_key: 1}}")+", "+with(partB, "}", whenB)),
			[]want{{"deadline.parts[0].when.bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"unknown key in verification", withVerification("verification: {level: fetched, bogus_key: 1}"),
			[]want{{"verification.bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"unknown key in substitution", ruleBase + "substitution: {from: application_complete, to: offer_provided, bogus_key: 1}\n",
			[]want{{"substitution.bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"an obligation's keys on an anchor rule",
			ruleBase + "modality: obligation\nduty_holder: test party\naction: {summary: x}\ntrigger: {}\ndeadline: {}\ncontents: []\nexceptions: []\nrelease_conditions: []\n",
			[]want{
				{"modality", "|modality", mRuleKey}, {"duty_holder", "|duty_holder", mRuleKey},
				{"action", "|action", mRuleKey}, {"trigger", "|trigger", mRuleKey}, {"deadline", "|deadline", mRuleKey},
				{"contents", "|contents", mRuleKey}, {"exceptions", "|exceptions", mRuleKey},
				{"release_conditions", "|release_conditions", mRuleKey},
			}, ""},
		{"an anchor rule's keys on an obligation", oblBase + "effect: {summary: x}\nsubstitution: {}\napplies_to: []\n",
			[]want{{"effect", "|effect", mOblKey}, {"substitution", "|substitution", mOblKey}, {"applies_to", "|applies_to", mOblKey}}, ""},
		{"kind missing: body keys of either kind unchecked, others unknown",
			without(oblBase, "kind: obligation") + "effect: {summary: x}\ntrigger: bogus\nbogus_key: 1\n",
			[]want{{"kind", "|id: RX", mRequired}, {"bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},
		{"kind unknown: body keys of either kind unchecked, others unknown",
			with(oblBase, "kind: obligation", "kind: bogus") + "effect: {summary: x}\napplies_to: bogus\nbogus_key: 1\n",
			[]want{{"kind", "kind: |bogus", mKinds}, {"bogus_key", "|bogus_key", mUnknown}}, "bogus_key"},

		// YAML forms.
		{"duplicate key", oblBase + "rev: 2\n", []want{{"rev", "|rev: 2", mTwice}}, ""},
		{"anchor", with(oblBase, "title: Test record", "title: &t Test record"), []want{{"title", "title: |&t", mAnchor}}, ""},
		{"defined alias", with(oblBase, "title: Test record", "title: &t Test record", "duty_holder: test party", "duty_holder: *t"),
			[]want{{"title", "title: |&t", mAnchor}, {"duty_holder", "duty_holder: |*t", mAlias}}, ""},
		{"undefined alias", with(oblBase, "duty_holder: test party", "duty_holder: *nope"), []want{{"", "@0:0", mNotYAML}}, "nope"},
		{"merge key", with(oblBase, "action: {summary: test action, cite: 9999-99-a-1, text: alpha bravo charlie delta}",
			"action:\n  <<: {summary: test action}\n  cite: 9999-99-a-1\n  text: alpha bravo charlie delta"),
			[]want{{"action.<key 1>", "|<<", mMerge}}, ""},
		{"explicit tag", with(oblBase, "title: Test record", "title: !!str Test record"), []want{{"title", "title: |!!str", mTag}}, ""},
		{"explicit tag on a key", oblBase + "!!str bogus_key: 1\n", []want{{"bogus_key", "|!!str", mTag}}, ""},
		{"a key that isn't a string", oblBase + "? [a]\n: 1\n", []want{{"", "? |[a]", mKeyString}}, ""},
		{"second document", oblBase + "---\nid: RX-41-TEST-02\n", []want{{"", "@10:1", mSecond}}, ""},
		{"zero-byte document", "", []want{{"", "@0:0", mEmpty}}, ""},
		{"comment-only document", "# nothing here\n", []want{{"", "@0:0", mEmpty}}, ""},
		{"document marker only", "---\n", []want{{"", "@0:0", mEmpty}}, ""},
		{"sequence root", "- a\n- b\n", []want{{"", "@1:1", mNotMapping}}, ""},
		{"scalar root", "just words\n", []want{{"", "@1:1", mNotMapping}}, ""},
		{"null value", with(oblBase, "title: Test record", "title: null"), []want{{"title", "title: |null", mNull}}, ""},
		{"~ value", with(oblBase, "title: Test record", "title: ~"), []want{{"title", "title: |~", mNull}}, ""},
		{"empty value", with(oblBase, "title: Test record", "title:"), []want{{"title", "title:|", mNull}}, ""},
		{"null list item", with(oblBase, "cite: 9999-99-a-1,", "cite: [9999-99-a-1, ~],"), []want{{"action.cite[1]", "9999-99-a-1, |~]", mNull}}, ""},
		{"YAML syntax error", oblBase + "\tbogus_key: 1\n", []want{{"", "@10:0", mNotYAML}}, "bogus_key"},
		{"a mapping where a list goes", oblBase + "contents: {cite: 9999-99-a-1}\n", []want{{"contents", "contents: |{", mNotList}}, ""},
		{"a scalar where a mapping goes", with(oblBase, "action: {summary: test action, cite: 9999-99-a-1, text: alpha bravo charlie delta}", "action: test action"),
			[]want{{"action", "action: |test action", mNotMapping}}, "test action"},
		{"a cite that is a mapping", with(oblBase, "cite: 9999-99-a-1,", "cite: {a: 1},"), []want{{"action.cite", "cite: |{a", mCite}}, ""},
		{"text not a string", with(oblBase, "title: Test record", "title: 5"), []want{{"title", "title: |5", mNotString}}, ""},
		{"text a date", with(oblBase, "title: Test record", "title: 2026-12-01"), []want{{"title", "title: |2026", mNotString}}, "2026-12-01"},
		{"text a list", with(oblBase, "title: Test record", "title: [a]"), []want{{"title", "title: |[a]", mNotString}}, ""},
	}

	// Integers and booleans.
	for _, v := range []string{"0", "-1", "1.0", `"1"`, "01", "0x1", "[1]"} {
		rows = append(rows,
			failRow{"rev " + v, with(oblBase, "rev: 1", "rev: "+v), []want{{"rev", "rev: |" + v, mInt}}, ""},
			failRow{"amount " + v, deadline(with(calTerm, "amount: 11", "amount: "+v)), []want{{"deadline.amount", "amount: |" + v, mInt}}, ""},
		)
	}
	for _, v := range []string{"yes", "True", `"true"`, "1", "off", "FALSE", `'false'`, "0"} {
		rows = append(rows,
			failRow{"inclusive " + v, deadline(with(calTerm, "inclusive: true", "inclusive: "+v)),
				[]want{{"deadline.inclusive", "inclusive: |" + v, mBool}}, v},
		)
	}

	// Dates, hashes, IDs, anchor IDs and prompt versions.
	for _, v := range []string{"2026-02-30", "2026-2-3", `"2026-12-01 "`, "[2026-12-01]"} {
		rows = append(rows, failRow{"on " + v, withVerification(with(verified, "on: 2026-12-01", "on: "+v)),
			[]want{{"verification.on", "on: |" + v, mDate}}, strings.Trim(v, `"[]`)})
	}
	for name, v := range map[string]string{
		"upper-case": strings.ToUpper(h64), "63 digits": h64[1:], "65 digits": h64 + "0", "non-hex": "g" + h64[1:], "a list": "[" + h64 + "]",
	} {
		rows = append(rows, failRow{"sha256 " + name, withVerification(with(verified, h64, v)),
			[]want{{"verification.source_hashes[0]", ": |" + v, mSHA}}, strings.Trim(v, "[]")})
	}
	for _, v := range []string{"rx-41-ack-01", "RX-41-ack-01", "RX-41-ACK", "RX-41-ACK-1", "RX-42-ACK-01", `"RX-41-ACK-01 "`, "RX-41--01", "RX-41-1A-01"} {
		rows = append(rows, failRow{"id " + v, with(oblBase, "id: RX-41-TEST-01", "id: "+v),
			[]want{{"id", "id: |" + v, mID}}, strings.Trim(v, `"`)})
	}
	rows = append(rows,
		failRow{"applies_to item not an ID", with(ruleBase, "[RX-41-TEST-01]", "[RX-41-TEST-01, rx-41-test-02]"),
			[]want{{"applies_to[1]", "|rx-41-test-02", mID}}, "rx-41-test-02"},
		failRow{"superseded_by item not an ID", with(oblBase, "status: active", "status: superseded\nsuperseded_by: [RX-41-TEST]"),
			[]want{{"superseded_by[0]", "[|RX-41-TEST]", mID}}, "RX-41-TEST"},
		failRow{"superseded_by a scalar", with(oblBase, "status: active", "status: superseded\nsuperseded_by: RX-41-TEST-02"),
			[]want{{"superseded_by", "superseded_by: |RX", mNotList}}, ""},
	)
	for _, v := range []string{`"9999.99(a)"`, "9999-99", "9999-99-a--1", `" 9999-99-a"`, `"9999-99-é"`, "9999-99-a_1"} {
		rows = append(rows, failRow{"cite " + v, with(oblBase, "cite: 9999-99-a-1,", "cite: "+v+","),
			[]want{{"action.cite", "cite: |" + v, mAnchorID}}, strings.Trim(v, `"`)})
	}
	rows = append(rows,
		failRow{"cite list item", with(oblBase, "cite: 9999-99-a-1,", "cite: [9999-99-a-1, 9999-99],"),
			[]want{{"action.cite[1]", "9999-99-a-1, |9999-99]", mAnchorID}}, ""},
		failRow{"cite list item empty", with(oblBase, "cite: 9999-99-a-1,", `cite: [9999-99-a-1, ""],`),
			[]want{{"action.cite[1]", `9999-99-a-1, |""]`, mAnchorID}}, ""},
		failRow{"source_hashes key", withVerification(with(verified, "{9999-99-a-1:", "{9999.99(a):")),
			[]want{{"verification.source_hashes[0]", "{|9999.99(a)", mAnchorID}}, "9999.99(a)"},
		failRow{"source_hashes key twice", withVerification(with(verified, "}}", ", 9999-99-a-1: "+h64+"}}")),
			[]want{{"verification.source_hashes[1]", ", |9999-99-a-1: " + h64 + "}}", mTwice}}, ""},
		failRow{"source_hashes a list", withVerification(with(verified, "{9999-99-a-1: "+h64+"}", "[]")),
			[]want{{"verification.source_hashes", "source_hashes: |[]", mNotMapping}}, ""},
		failRow{"day_type_cite", deadline(with(calTerm, "day_type_cite: 9999-99-day", "day_type_cite: 9999-99")),
			[]want{{"deadline.day_type_cite", "day_type_cite: |9999-99,", mAnchorID}}, ""},
	)
	for _, v := range []string{"extract-v0", "Extract-v1", "v1", "extract-v01", "manual "} {
		src := with(oblBase, "rev: 1\n", "rev: 1\nprompt_version: \""+v+"\"\n")
		// The message names the forms it expects, so where a value is part
		// of one ("manual "), the row checks the value as written.
		bad := v
		if strings.Contains(mPrompt, v) {
			bad = `"` + v + `"`
		}
		rows = append(rows, failRow{"prompt_version " + v, src,
			[]want{{"prompt_version", "prompt_version: |\"", mPrompt}}, bad})
	}

	// Each required key missing, one row each, and required labels blank.
	rows = append(rows,
		failRow{"id missing", without(oblBase, "id: RX-41-TEST-01"), []want{{"id", "|rev: 1", mRequired}}, ""},
		failRow{"rev missing", without(oblBase, "rev: 1"), []want{{"rev", "|id: RX", mRequired}}, ""},
		failRow{"kind missing", without(oblBase, "kind: obligation"), []want{{"kind", "|id: RX", mRequired}}, ""},
		failRow{"status missing", without(oblBase, "status: active"), []want{{"status", "|id: RX", mRequired}}, ""},
		failRow{"title missing", without(oblBase, "title: Test record"), []want{{"title", "|id: RX", mRequired}}, ""},
		failRow{"title empty", with(oblBase, "title: Test record", `title: ""`), []want{{"title", "|title", mBlank}}, ""},
		failRow{"title blank", with(oblBase, "title: Test record", `title: "  "`), []want{{"title", "|title", mBlank}}, ""},
		failRow{"verification missing", without(oblBase, "verification: {level: fetched}"), []want{{"verification", "|id: RX", mRequired}}, ""},
		failRow{"verification.level missing", withVerification("verification: {}"), []want{{"verification.level", "verification: |{}", mRequired}}, ""},
		failRow{"modality missing", without(oblBase, "modality: obligation"), []want{{"modality", "|id: RX", mKindReq}}, ""},
		failRow{"duty_holder missing", without(oblBase, "duty_holder: test party"), []want{{"duty_holder", "|id: RX", mKindReq}}, ""},
		failRow{"duty_holder blank", with(oblBase, "duty_holder: test party", "duty_holder: ' '"), []want{{"duty_holder", "|duty_holder", mBlank}}, ""},
		failRow{"action missing", without(oblBase, "action: {summary: test action, cite: 9999-99-a-1, text: alpha bravo charlie delta}"),
			[]want{{"action", "|id: RX", mKindReq}}, ""},
		failRow{"action.summary missing", with(oblBase, "summary: test action, ", ""), []want{{"action.summary", "action: |{", mRequired}}, ""},
		failRow{"action.summary blank", with(oblBase, "summary: test action", `summary: " "`), []want{{"action.summary", "|summary", mBlank}}, ""},
		failRow{"action: {}", with(oblBase, "action: {summary: test action, cite: 9999-99-a-1, text: alpha bravo charlie delta}", "action: {}"),
			[]want{{"action.summary", "action: |{}", mRequired}}, ""},
		failRow{"effect missing", without(ruleBase, "effect: {summary: test effect, cite: 9999-99-a-1, text: alpha bravo charlie delta}"),
			[]want{{"effect", "|id: RX", mKindReq}}, ""},
		failRow{"effect.summary missing", with(ruleBase, "summary: test effect, ", ""), []want{{"effect.summary", "effect: |{", mRequired}}, ""},
		failRow{"applies_to missing", without(ruleBase, "applies_to: [RX-41-TEST-01]"), []want{{"applies_to", "|id: RX", mKindReq}}, ""},
		failRow{"applies_to: []", with(ruleBase, "[RX-41-TEST-01]", "[]"), []want{{"applies_to", "|applies_to", mKindReq}}, ""},
		failRow{"substitution.from missing", ruleBase + "substitution: {to: application_complete}\n",
			[]want{{"substitution.from", "substitution: |{", mRequired}}, ""},
		failRow{"substitution.to missing", ruleBase + "substitution: {from: application_complete}\n",
			[]want{{"substitution.to", "substitution: |{", mRequired}}, ""},
		failRow{"substitution: {}", ruleBase + "substitution: {}\n",
			[]want{{"substitution.from", "substitution: |{", mRequired}, {"substitution.to", "substitution: |{", mRequired}}, ""},
		failRow{"day_type missing", deadline(with(calTerm, "day_type: calendar, day_type_cite: 9999-99-day, ", "")),
			[]want{{"deadline.day_type", "deadline: |{", mRequired}}, ""},
		failRow{"anchor_event missing", deadline(with(calTerm, "anchor_event: application_received, ", "")),
			[]want{{"deadline.anchor_event", "deadline: |{", mRequired}}, ""},
		failRow{"deadline: {}", oblBase + "deadline: {}\n",
			[]want{{"deadline.anchor_event", "deadline: |{}", mRequired}, {"deadline.day_type", "deadline: |{}", mRequired}}, ""},
	)
	for _, k := range []string{"amount: 11, ", "direction: after, ", "bound: ceiling, ", "inclusive: true, "} {
		key := k[:strings.Index(k, ":")]
		rows = append(rows, failRow{"non-qualitative term missing " + key, deadline(with(calTerm, k, "")),
			[]want{{"deadline." + key, "deadline: |{", mQualReq}}, ""})
	}
	for _, dt := range []string{"excluding_weekends_holidays", "entity_business_day", "qualitative"} {
		rows = append(rows, failRow{"day_type_cite on " + dt, deadline(with(calTerm, "day_type: calendar", "day_type: "+dt)),
			[]want{{"deadline.day_type_cite", "|day_type_cite", mCalendar}}, ""})
	}

	// Compound deadlines.
	rows = append(rows,
		failRow{"one part", compound("earliest_of", partA), []want{{"deadline.parts", "|parts", mParts}}, ""},
		failRow{"a part with combine", compound("earliest_of", with(partA, "{amount", "{combine: by_condition, amount")+", "+partB),
			[]want{{"deadline.parts[0].combine", "|combine: by_condition", mNest}}, ""},
		failRow{"a part with parts", compound("earliest_of", with(partA, "{amount", "{parts: [], amount")+", "+partB),
			[]want{{"deadline.parts[0].parts", "|parts: []", mNest}}, ""},
		failRow{"combine without parts", oblBase + "deadline: {combine: earliest_of, cite: 9999-99-a-1, text: mike november oscar papa}\n",
			[]want{{"deadline.parts", "deadline: |{", mRequired}}, ""},
		failRow{"parts without combine", oblBase + "deadline: {parts: [" + partA + ", " + partB + "], cite: 9999-99-a-1, text: mike november oscar papa}\n",
			[]want{{"deadline.combine", "deadline: |{", mRequired}}, ""},
		failRow{"parts: []", oblBase + "deadline: {combine: earliest_of, parts: [], cite: 9999-99-a-1, text: mike november oscar papa}\n",
			[]want{{"deadline.parts", "|parts", mRequired}}, ""},
		failRow{"a simple key beside combine", with(compound("earliest_of", partA+", "+partB), "{combine:", "{amount: 11, combine:"),
			[]want{{"deadline.amount", "|amount: 11,", mCompound}}, ""},
		failRow{"a by_condition part without when", compound("by_condition", with(partA, "}", whenA)+", "+partB),
			[]want{{"deadline.parts[1].when", "|{amount: 13", mWhenReq}}, ""},
		failRow{"an earliest_of part with when", compound("earliest_of", with(partA, "}", whenA)+", "+partB),
			[]want{{"deadline.parts[0].when", "|when", mWhenOnly}}, ""},
		failRow{"a part missing its term's keys", compound("earliest_of", "{cite: 9999-99-a-2-i, text: echo foxtrot golf hotel}, "+partB),
			[]want{
				{"deadline.parts[0].anchor_event", "[|{cite: 9999-99-a-2-i", mRequired},
				{"deadline.parts[0].day_type", "[|{cite: 9999-99-a-2-i", mRequired},
			}, ""},
	)

	// The invariants F14 refuses.
	rows = append(rows,
		failRow{"superseded_by on an active record", with(oblBase, "status: active", "status: active\nsuperseded_by: [RX-41-TEST-02]"),
			[]want{{"superseded_by", "|superseded_by", mSuperseded}}, ""},
		failRow{"superseded_by on a withdrawn record", with(oblBase, "status: active", "status: withdrawn\nsuperseded_by: [RX-41-TEST-02]"),
			[]want{{"superseded_by", "|superseded_by", mSuperseded}}, ""},
		failRow{"self in superseded_by", with(oblBase, "status: active", "status: superseded\nsuperseded_by: [RX-41-TEST-01]"),
			[]want{{"superseded_by[0]", "superseded_by: [|RX-41-TEST-01", mSelf}}, ""},
		failRow{"self in applies_to", with(ruleBase, "[RX-41-TEST-01]", "[RX-41-TEST-09]"),
			[]want{{"applies_to[0]", "applies_to: [|RX-41-TEST-09", mSelf}}, ""},
		failRow{"repeat in a cite", with(oblBase, "cite: 9999-99-a-1,", "cite: [9999-99-a-1, 9999-99-a-1],"),
			[]want{{"action.cite[1]", "9999-99-a-1, |9999-99-a-1]", mTwiceCite}}, ""},
		failRow{"repeat in superseded_by", with(oblBase, "status: active", "status: superseded\nsuperseded_by: [RX-41-TEST-02, RX-41-TEST-02]"),
			[]want{{"superseded_by[1]", "RX-41-TEST-02, |RX-41-TEST-02", mTwice}}, ""},
		failRow{"repeat in applies_to", with(ruleBase, "[RX-41-TEST-01]", "[RX-41-TEST-01, RX-41-TEST-01]"),
			[]want{{"applies_to[1]", "RX-41-TEST-01, |RX-41-TEST-01", mTwice}}, ""},
		failRow{"release_conditions on an obligation", oblBase + "release_conditions: [{cite: 9999-99-a-1, text: mike november oscar papa}]\n",
			[]want{{"release_conditions", "|release_conditions", mProhib}}, ""},
		failRow{"release_conditions on a permission",
			with(oblBase, "modality: obligation", "modality: permission") + "release_conditions: [{cite: 9999-99-a-1, text: mike november oscar papa}]\n",
			[]want{{"release_conditions", "|release_conditions", mProhib}}, ""},
		failRow{"substitution from is to", ruleBase + "substitution: {from: application_complete, to: application_complete}\n",
			[]want{{"substitution.to", "|to: application_complete}", mSameEvent}}, ""},
	)

	// At fetched.
	for _, f := range []string{"by: Test Person", "on: 2026-12-01", "method: proposal_review", "source_hashes: {9999-99-a-1: " + h64 + "}"} {
		key := f[:strings.Index(f, ":")]
		rows = append(rows, failRow{"at fetched: " + key, withVerification("verification: {level: fetched, " + f + "}"),
			[]want{{"verification." + key, "fetched, |" + key, mFetched}}, ""})
	}

	// No verdict in the record: a blind re-derivation's verdict is its
	// verify.log line's (ADR 0020), so disagreed is no key.
	rows = append(rows,
		failRow{"disagreed is no key", withVerification(with(verified, "proposal_review", "blind_rederive", "}}", "}, disagreed: true}")),
			[]want{{"verification.disagreed", "|disagreed", mUnknown}}, ""},
		failRow{"disagreed is no key at fetched", withVerification("verification: {level: fetched, disagreed: false}"),
			[]want{{"verification.disagreed", "|disagreed", mUnknown}}, ""},
	)

	// Free text: a label or name that is there has a visible character (a
	// letter, mark, number, punctuation or symbol); only text and cite read
	// "" as absent.
	for name, v := range map[string]string{
		"an empty string": `""`, "a space": `" "`, "a zero-width space": `"\u200b"`, "a soft hyphen": `"\u00ad"`,
		"NUL": `"\0"`, "ESC": `"\e"`, "a tab and a no-break space": `"\t\u00a0"`,
		// Default-ignorable runes that are letters or marks, and U+2800, a
		// symbol that shows no ink, are blank too (round 2, item 5).
		"a combining grapheme joiner": `"\u034f"`, "a variation selector": `"\ufe0f"`, "a Hangul filler": `"\u3164"`,
		"a braille pattern blank": `"\u2800"`, "a halfwidth Hangul filler and a space": `"\uffa0 "`,
	} {
		rows = append(rows,
			failRow{"verification.by " + name, withVerification(with(verified, "by: Test Person", "by: "+v)),
				[]want{{"verification.by", "|by", mBlank}}, ""},
			failRow{"title " + name, with(oblBase, "title: Test record", "title: "+v), []want{{"title", "|title", mBlank}}, ""},
			failRow{"action.summary " + name, with(oblBase, "summary: test action", "summary: "+v),
				[]want{{"action.summary", "|summary", mBlank}}, ""},
		)
	}
	rows = append(rows,
		failRow{"verification.by empty at fetched", withVerification(`verification: {level: fetched, by: ""}`),
			[]want{{"verification.by", "|by", mBlank}}, ""},
	)

	// A name (verification.by, as reviewed.by): not blank, and of a name's
	// form, so verify.log's comma-split line can hold it (round 2, item 1).
	for _, v := range badNames() {
		rows = append(rows, failRow{"verification.by " + v.name, withVerification(with(verified, "by: Test Person", "by: "+v.yaml)),
			[]want{{"verification.by", "|by", mName}}, v.s})
	}
	// Decode judges a name, so a bad one is reported with decode's other
	// problems, not left for Validate, which runs only on a clean decode.
	rows = append(rows, failRow{"verification.by not a name, beside an unknown key",
		withVerification(with(verified, "by: Test Person", `by: "Person, Test"`)) + "bogus_key: 1\n",
		[]want{{"verification.by", "|by: \"Person", mName}, {"bogus_key", "|bogus_key", mUnknown}}, "Person, Test"})

	// Encoding: UTF-8 with no byte order mark, and no raw NEL, LS or PS,
	// which the YAML library folds into a line break or a space.
	rows = append(rows,
		failRow{"a byte order mark", "\ufeff" + oblBase, []want{{"", "@1:1", mBOM}}, ""},
		failRow{"UTF-16 with a byte order mark", utf16LE(oblBase), []want{{"", "@1:1", mNotUTF8}}, ""},
		failRow{"a byte that isn't UTF-8", with(oblBase, "title: Test record", "title: Test \xffrecord"),
			[]want{{"", "title: Test |\xff", mNotUTF8}}, ""},
		failRow{"a raw NEL in a quote", with(oblBase, "text: alpha bravo", "text: alpha\u0085bravo"),
			[]want{{"", "text: alpha|\u0085", mBreak}}, ""},
		failRow{"a raw LS in a comment", oblBase + "# a note\u2028more\n", []want{{"", "# a note|\u2028", mBreak}}, ""},
		failRow{"a raw PS in a key", oblBase + "bogus\u2029key: 1\n", []want{{"", "bogus|\u2029", mBreak}}, ""},
		failRow{"a raw NEL after CR line breaks", strings.ReplaceAll(oblBase, "\n", "\r") + "# \u0085\r", []want{{"", "@10:3", mBreak}}, ""},
	)

	// Several problems: all of one phase, sorted; decode's alone when it has any.
	rows = append(rows,
		failRow{"several decode problems, sorted", with(oblBase, "status: active", "status: bogus", "rev: 1", "rev: 0"),
			[]want{{"rev", "rev: |0", mInt}, {"status", "status: |bogus", mStatuses}}, ""},
		failRow{"several validate problems, sorted by path at one position",
			without(without(oblBase, "title: Test record"), "duty_holder: test party"),
			[]want{{"duty_holder", "|id: RX", mKindReq}, {"title", "|id: RX", mRequired}}, ""},
		failRow{"validate problems sorted by line",
			with(oblBase, "title: Test record", `title: " "`, "duty_holder: test party", `duty_holder: " "`),
			[]want{{"title", "|title", mBlank}, {"duty_holder", "|duty_holder", mBlank}}, ""},
		failRow{"validate problems on one line sorted by column, not path",
			deadline(with(calTerm, "day_type: calendar", "day_type: qualitative", "cite: 9999-99-a-1, text", "cite: [9999-99-a-1, 9999-99-a-1], text")),
			[]want{{"deadline.day_type_cite", "|day_type_cite", mCalendar}, {"deadline.cite[1]", "9999-99-a-1, |9999-99-a-1]", mTwiceCite}}, ""},
		// The library reads the first document cleanly and fails on the
		// second: not valid YAML, not "a second document".
		failRow{"a second document that isn't YAML", oblBase + "---\nbogus_key: [\n", []want{{"", "@11:0", mNotYAML}}, "bogus_key"},
		failRow{"a tagged null root", "!!null\n", []want{{"", "@1:1", mNotMapping}}, ""},
		failRow{"kind under a merge tag is no kind", with(oblBase, "kind: obligation", "!!merge kind: obligation"),
			[]want{{"kind", "|id: RX", mRequired}, {"kind", "|!!merge", mMerge}}, ""},
		failRow{`a root of ""`, "\"\"\n", []want{{"", "@1:1", mNotMapping}}, ""},
		failRow{"a decode problem hides a would-be validate problem", with(without(oblBase, "title: Test record"), "rev: 1", "rev: 0"),
			[]want{{"rev", "rev: |0", mInt}}, ""},
	)
	return append(rows, formRows()...)
}

// formRows: an anchor, an alias, an explicit tag and null are refused at
// every kind of place the decoder reads a value or a key (C2), each where it
// stands. The alias rows anchor the record's id, refused too, so the alias
// has something to name.
func formRows() []failRow {
	type place struct{ name, src, before, value, path, tag string }
	places := []place{
		{"a word", oblBase, "status: ", "active", "status", "!!str"},
		{"a form", withVerification(verified), "on: ", "2026-12-01", "verification.on", "!!str"},
		{"a quote", oblBase, "text: ", "alpha bravo charlie delta", "action.text", "!!str"},
		{"a label", oblBase, "title: ", "Test record", "title", "!!str"},
		{"an integer", oblBase, "rev: ", "1", "rev", "!!int"},
		{"a boolean", deadline(calTerm), "inclusive: ", "true", "deadline.inclusive", "!!bool"},
		{"a cite", oblBase, "cite: ", "9999-99-a-1", "action.cite", "!!str"},
		{"a cite's item", with(oblBase, "cite: 9999-99-a-1", "cite: [9999-99-a-1]"), "cite: [", "9999-99-a-1", "action.cite[0]", "!!str"},
		{"a list", ruleBase, "applies_to: ", "[RX-41-TEST-01]", "applies_to", "!!seq"},
		{"a list's item", ruleBase, "applies_to: [", "RX-41-TEST-01", "applies_to[0]", "!!str"},
		{"a list of cited fields", oblBase + "contents: [{cite: 9999-99-a-2-i, text: echo foxtrot}]\n",
			"contents: ", "[{cite: 9999-99-a-2-i, text: echo foxtrot}]", "contents", "!!seq"},
		{"a mapping", oblBase, "action: ", "{summary: test action, cite: 9999-99-a-1, text: alpha bravo charlie delta}", "action", "!!map"},
		{"a map's value", withVerification(verified), "9999-99-a-1: ", h64, "verification.source_hashes[0]", "!!str"},
	}
	anchored := func(src string) string { return with(src, "id: RX-41-TEST-0", "id: &a RX-41-TEST-0") }
	var rows []failRow
	for _, p := range places {
		at := func(s string) string { return p.before + "|" + s }
		rows = append(rows,
			failRow{"an anchor at " + p.name, with(p.src, p.before+p.value, p.before+"&x "+p.value),
				[]want{{p.path, at("&x"), mAnchor}}, ""},
			failRow{"an alias at " + p.name, with(anchored(p.src), p.before+p.value, p.before+"*a"),
				[]want{{"id", "id: |&a", mAnchor}, {p.path, at("*a"), mAlias}}, ""},
			failRow{"a tag at " + p.name, with(p.src, p.before+p.value, p.before+p.tag+" "+p.value),
				[]want{{p.path, at(p.tag), mTag}}, ""},
			failRow{"null at " + p.name, with(p.src, p.before+p.value, p.before+"~"),
				[]want{{p.path, at("~"), mNull}}, ""},
		)
	}
	// Keys: a key YAML reads as null is judged by its text, as any key is.
	return append(rows,
		failRow{"an anchor at a key", with(oblBase, "title:", "&x title:"), []want{{"title", "|&x title", mAnchor}}, ""},
		failRow{"an anchor at a nested key", with(oblBase, "{summary:", "{&x summary:"), []want{{"action.summary", "{|&x", mAnchor}}, ""},
		failRow{"an alias at a key", anchored(oblBase) + "*a : 1\n", []want{{"id", "id: |&a", mAnchor}, {"", "|*a :", mAlias}}, ""},
		failRow{"an alias at a nested key", with(anchored(oblBase), "{summary:", "{*a : x, summary:"),
			[]want{{"id", "id: |&a", mAnchor}, {"action", "{|*a :", mAlias}}, ""},
		failRow{"a tag at a nested key", with(oblBase, "{summary:", "{!!str summary:"), []want{{"action.summary", "{|!!str", mTag}}, ""},
		failRow{"null at a key", oblBase + "~: 1\n", []want{{"<key 10>", "|~: 1", mUnknown}}, ""},
	)
}

// TestTheNonSpecificTagIsDropped pins what go.yaml.in/yaml/v3 does with the
// non-specific tag "!": it drops it before the walker sees the node, so the
// value is read as if plain (A4; ADR 0020 item 1). A library that kept it
// would fail here, and the carve-out could go.
func TestTheNonSpecificTagIsDropped(t *testing.T) {
	r, err := registry.ParseRecord([]byte(with(oblBase, "title: Test record", "title: ! Test record", "rev: 1", "rev: ! 1")))
	if err != nil {
		t.Fatalf("ParseRecord: %v", err)
	}
	if r.Title != "Test record" || r.Rev != 1 {
		t.Errorf("title %q, rev %d", r.Title, r.Rev)
	}
}

// TestParseRecordRefuses: each row's document is refused with exactly its
// problems.
func TestParseRecordRefuses(t *testing.T) {
	for _, row := range failRows() {
		t.Run(row.name, func(t *testing.T) {
			r, err := registry.ParseRecord([]byte(row.src))
			if r != nil {
				t.Errorf("ParseRecord returned a record with err %v", err)
			}
			if err == nil {
				t.Fatalf("ParseRecord accepted\n%s", row.src)
			}
			got := schemaProblems(t, err)
			if exp := problems(t, row.src, row.want); !reflect.DeepEqual(got, exp) {
				t.Errorf("problems:%s\nwant:%s\nsource:\n%s", showProblems(got), showProblems(exp), row.src)
			}
		})
	}
}

// TestMessagesAreValueFree: no message repeats the offending value, so a
// blind-sample proposal's fields never reach a person through a problem
// (design 3.7).
func TestMessagesAreValueFree(t *testing.T) {
	n := 0
	for _, row := range failRows() {
		if row.bad == "" {
			continue
		}
		n++
		_, err := registry.ParseRecord([]byte(row.src))
		if err == nil {
			t.Errorf("%s: accepted", row.name)
			continue
		}
		se, ok := err.(*registry.SchemaError)
		if !ok {
			t.Errorf("%s: %T", row.name, err)
			continue
		}
		for _, p := range se.Problems {
			if strings.Contains(p.Msg, row.bad) {
				t.Errorf("%s: message %q repeats %q", row.name, p.Msg, row.bad)
			}
		}
	}
	if n < 40 {
		t.Errorf("only %d rows name a value", n)
	}
}

// schemaPath is every path a problem may have: schema key names, indexes,
// and a key named by its 1-based place in its mapping, "<key N>" (ADR 0020).
var schemaPath = regexp.MustCompile(`^((\[[0-9]+\]|[a-z_]{1,40}|<key [0-9]+>)(\.([a-z_]{1,40}|<key [0-9]+>)|\[[0-9]+\])*)?$`)

// printable reports whether s holds no control or format character, so a
// printed problem can't forge a line or a terminal escape.
func printable(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) })
}

// TestPathsAreSchemaShaped: over every refused record and inventory row, no
// problem's path holds anything but schema names, indexes and "<key N>",
// and neither path nor message holds a control character (A2).
func TestPathsAreSchemaShaped(t *testing.T) {
	check := func(name string, err error) {
		se, ok := err.(*registry.SchemaError)
		if !ok {
			t.Errorf("%s: error %v, want a *registry.SchemaError", name, err)
			return
		}
		for _, p := range se.Problems {
			if !schemaPath.MatchString(p.Path) {
				t.Errorf("%s: path %q is not schema-shaped", name, p.Path)
			}
			if !printable(p.Path) || !printable(p.Msg) {
				t.Errorf("%s: %q: %q holds a control character", name, p.Path, p.Msg)
			}
		}
	}
	for _, row := range failRows() {
		_, err := registry.ParseRecord([]byte(row.src))
		check(row.name, err)
	}
	for _, row := range inventoryRows() {
		_, err := registry.ParseInventory([]byte(row.src))
		check(row.name, err)
	}
}

// TestKeyNamesCarryNoFileText: a key is named in a path only when it looks
// like a schema key (lowercase letters and underscores, 1 to 40 of them);
// any other key is "<key N>", its 1-based place in its mapping, whatever the
// problem (unknown, given twice, tagged, anchored), so a quote written as a
// key never reaches a person (stages 02 and 03; A2).
func TestKeyNamesCarryNoFileText(t *testing.T) {
	long := strings.Repeat("a", 2400)
	for _, tc := range []struct {
		name, src string
		want      []want
		bad       string
	}{
		{"a quote written as a key", with(oblBase, "text: alpha bravo charlie delta}", `"alpha bravo charlie delta"}`),
			[]want{{"action.<key 3>", `|"alpha bravo`, mUnknown}}, "alpha bravo"},
		{"a list item with a colon", oblBase + "contents: [alpha bravo: charlie delta]\n",
			[]want{{"contents[0].<key 1>", "[|alpha bravo:", mUnknown}}, "alpha bravo"},
		{"a 2400-character key", oblBase + "? " + long + "\n: 1\n", []want{{"<key 10>", "? |aaa", mUnknown}}, long[:41]},
		{"a terminal escape and a line break in a key", oblBase + `"\e[31mforged\nline 1: id: x": 1` + "\n",
			[]want{{"<key 10>", `|"\e[31m`, mUnknown}}, "forged"},
		{"a capital", oblBase + "Title: x\n", []want{{"<key 10>", "|Title", mUnknown}}, "Title"},
		{"given twice", oblBase + "Alpha Bravo: 1\nAlpha Bravo: 2\n",
			[]want{{"<key 10>", "|Alpha Bravo: 1", mUnknown}, {"<key 11>", "|Alpha Bravo: 2", mTwice}}, "Alpha"},
		{"tagged", oblBase + "!!str Alpha Bravo: 1\n", []want{{"<key 10>", "|!!str", mTag}}, "Alpha"},
		{"anchored", oblBase + "&k Alpha Bravo: 1\n", []want{{"<key 10>", "|&k", mAnchor}}, "Alpha"},
		{"a merge key", oblBase + "<<: {title: x}\n", []want{{"<key 10>", "|<<", mMerge}}, "<<"},
		{"a schema-shaped key keeps its name", oblBase + "bogus_key: 1\n", []want{{"bogus_key", "|bogus_key", mUnknown}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := registry.ParseRecord([]byte(tc.src))
			got := schemaProblems(t, err)
			if exp := problems(t, tc.src, tc.want); !reflect.DeepEqual(got, exp) {
				t.Errorf("problems:%s\nwant:%s", showProblems(got), showProblems(exp))
			}
			for _, p := range got {
				if tc.bad != "" && (strings.Contains(p.Path, tc.bad) || strings.Contains(p.Msg, tc.bad) || strings.Contains(err.Error(), tc.bad)) {
					t.Errorf("%q: %q repeats the key", p.Path, p.Msg)
				}
			}
		})
	}
}

// TestSchemaErrorText: Error() is the first problem, located, and the count
// of the rest.
func TestSchemaErrorText(t *testing.T) {
	for _, tc := range []struct {
		ps   []registry.Problem
		want string
	}{
		{[]registry.Problem{{Path: "rev", Line: 2, Column: 6, Msg: mInt}}, "registry: line 2, column 6: rev: " + mInt},
		{[]registry.Problem{{Path: "rev", Line: 2, Column: 6, Msg: mInt}, {Path: "status", Line: 4, Column: 9, Msg: mStatuses}},
			"registry: line 2, column 6: rev: " + mInt + " (and 1 more)"},
		{[]registry.Problem{{Line: 3, Msg: mNotYAML}}, "registry: line 3: " + mNotYAML},
		// Line 1, column 1: the first of each, which a bound of 1 would drop.
		{[]registry.Problem{{Path: "kind", Line: 1, Column: 1, Msg: mRequired}}, "registry: line 1, column 1: kind: required"},
		{[]registry.Problem{{Msg: mEmpty}}, "registry: " + mEmpty},
		{[]registry.Problem{{Path: "kind", Msg: mRequired}, {Path: "a"}, {Path: "b"}}, "registry: kind: required (and 2 more)"},
		{nil, "registry: schema error"},
	} {
		if got := (&registry.SchemaError{Problems: tc.ps}).Error(); got != tc.want {
			t.Errorf("Error() = %q, want %q", got, tc.want)
		}
	}
}
