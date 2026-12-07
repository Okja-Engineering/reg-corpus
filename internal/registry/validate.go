package registry

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Validate checks a record against the schema's rules (spec "L1 record",
// "Anchor rules"; ADR 0020): its required fields, the rules between
// fields, and the form of every ID, anchor ID, date, hash, prompt version
// and piece of free text a Go value can hold. It returns nil, a
// *SchemaError, or for a nil record an error of its own. ParseRecord calls
// it; a record built in Go needs it before it is trusted.
//
// The states the spec's C6 list names pass, so C6 reports each under its
// own rule: a cited field without cite or text, a qualitative term with an
// amount, a calendar term without day_type_cite, a superseded record with
// no superseded_by, no prompt_version, and a registry record's incomplete
// verification. A missing verification or verification level, and a
// missing action, effect or by_condition when, are refused here,
// deliberately (ADR 0020).
//
// A rule that turns on an enum (superseded_by on the status,
// release_conditions on the modality, what a term needs on its day type,
// when on the combine, a substitution's two events on its from) is judged
// only when that enum is there and a value of its set; else only the
// enum's own problem is reported.
func Validate(r *Record) error {
	if r == nil {
		return errors.New("registry: nil record")
	}
	return schemaError(validate(r))
}

// The rules' messages, each with its code (ADR 0021). None repeats a value
// (design 3.7). A key required only for a kind of record, unless the
// deadline is qualitative, or in a by_condition part has its own code
// (S45 to S47), so a staged record's line, which prints the code, says
// which; every other required key is S32.
var (
	msgUTF8       = problem("S30", "not valid UTF-8")
	msgTwiceCite  = problem("S34", "given twice in this cite")
	msgSelf       = problem("S35", "the record's own ID")
	msgSuperseded = problem("S36", "only on a superseded record")
	msgProhib     = problem("S37", "only on a prohibition")
	msgSameEvent  = problem("S38", "the same event as from")
	msgFetched    = problem("S39", "not at level fetched")
	msgCalendar   = problem("S40", "only on a calendar deadline")
	msgWhenOnly   = problem("S41", "only in a by_condition part")
	msgParts      = problem("S42", "two or more parts")
	msgNilDL      = problem("S43", "a nil deadline (leave Deadline nil for none)")
	msgNotDL      = problem("S44", "not a simple or compound deadline")
	msgKindReq    = problem("S45", "required for this kind of record")
	msgQualReq    = problem("S46", "required unless the deadline is qualitative")
	msgWhenReq    = problem("S47", "required in a by_condition part")
	msgName       = problem("S48", "not a name: letters, marks, ASCII digits, . ' or -, one space between words, 1 to 80 in all")
)

// checker collects a record's problems, each with its path and no
// position; ParseRecord places them.
type checker struct {
	ps []Problem
	id ID // the record's own, for the rules that refuse it
}

func (c *checker) add(path string, msg issue) { c.ps = append(c.ps, msg.at(path, 0, 0)) }

// validate checks the envelope and the body's own rules, then every cited
// field and every simple term through the record's walks (CitedFields,
// Terms), so a field the walks yield is checked wherever it sits.
func validate(r *Record) []Problem {
	c := &checker{id: r.ID}
	c.form("id", string(r.ID), idForm.MatchString, msgID, msgRequired)
	switch {
	case r.Rev == 0:
		c.add("rev", msgRequired)
	case r.Rev < 0:
		c.add("rev", msgInt)
	}
	c.form("prompt_version", string(r.PromptVersion), promptForm.MatchString, msgPrompt, issue{})
	required(c, statuses, "status", r.Status, msgRequired)
	if len(r.SupersededBy) > 0 && statuses.has(r.Status) && r.Status != statusSuperseded {
		c.add("superseded_by", msgSuperseded)
	}
	c.ids("superseded_by", r.SupersededBy)
	c.label("title", r.Title, ruleLabel, msgRequired)
	c.verification(r.Verification)
	switch b := r.Body.(type) {
	case *Obligation:
		if b == nil {
			c.add("kind", msgRequired)
			break
		}
		c.obligation(b)
	case *AnchorRule:
		if b == nil {
			c.add("kind", msgRequired)
			break
		}
		c.anchorRule(b)
	default:
		c.add("kind", msgRequired)
	}
	for path, x := range r.CitedFields() {
		c.cited(path, x)
	}
	for path, t := range r.Terms() {
		c.term(path, t)
	}
	return c.ps
}

// required checks that e is a value of t's set; the zero value is absent,
// refused with need (msgRequired, or a conditioned requirement's).
func required[E enum](c *checker, t table[E], path string, e E, need issue) {
	var zero E
	if e == zero {
		c.add(path, need)
	} else if !t.has(e) {
		c.add(path, t.msg())
	}
}

// optional checks that e, when present, is a value of t's set.
func optional[E enum](c *checker, t table[E], path string, e E) {
	var zero E
	if e != zero && !t.has(e) {
		c.add(path, t.msg())
	}
}

// form checks s against valid; "" is absent, refused with need unless need
// is the zero issue (optional).
func (c *checker) form(path, s string, valid func(string) bool, msg, need issue) {
	switch {
	case s == "" && need.code != "":
		c.add(path, need)
	case s != "" && !valid(s):
		c.add(path, msg)
	}
}

// textRule is what a piece of free text must hold beyond valid UTF-8.
type textRule int

const (
	ruleQuote textRule = iota // text: verbatim, so nothing more; C6 quotes judges it
	ruleLabel                 // title, summary, duty_holder, na: not blank
	ruleName                  // by, a person's: not blank, and a name (validName)
)

// freeText is the one rule for free text (ADR 0020), what the decoder
// holds a file's text to and Validate holds a record or inventory built in
// Go to: valid UTF-8; a label or name, when there, has a visible character
// (visible), so white space, controls, format characters,
// default-ignorable characters and U+2800 alone are blank; and a name has
// a name's form. It returns the problem, or the zero issue.
func freeText(s string, rule textRule) issue {
	switch {
	case !utf8.ValidString(s):
		return msgUTF8
	case rule == ruleQuote:
	case !strings.ContainsFunc(s, visible):
		return msgBlank
	case rule == ruleName && !ValidName(s):
		return msgName
	}
	return issue{}
}

// ValidName reports whether s has a person's name's form, the one rule for
// verification.by, reviewed.by and verify.log's by field (round 2): 1 to
// 80 characters, each a visible letter or mark, an ASCII digit, ".", "'"
// or "-", with one space between words and none at either end. So no
// comma, which splits a verify.log line, and no control reaches the log.
// It is exported so verify can check a person's name before it writes one
// (ADR 0021).
func ValidName(s string) bool {
	n, prev := 0, ' '
	for _, r := range s {
		n++
		if r == ' ' && prev == ' ' || r != ' ' && !nameRune(r) {
			return false
		}
		prev = r
	}
	return n <= 80 && prev != ' '
}

func nameRune(r rune) bool {
	return visible(r) && (unicode.In(r, unicode.L, unicode.M) || '0' <= r && r <= '9' || r == '.' || r == '\'' || r == '-')
}

// visible reports whether r shows: a letter, mark, number, punctuation or
// symbol that is not default-ignorable and not U+2800 BRAILLE PATTERN
// BLANK, a symbol with no dots, which shows nothing. Unicode's
// Default_Ignorable_Code_Point runes in those categories are exactly its
// Other_Default_Ignorable_Code_Point and Variation_Selector ones (U+034F,
// the variation selectors, the Hangul fillers); its others are format
// characters, which the categories leave out already.
func visible(r rune) bool {
	return r != '\u2800' && unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S) &&
		!unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// label checks a label or name by rule: "" is absent in Go, refused when
// needed (with need; the zero issue when optional); one that is there
// follows freeText.
func (c *checker) label(path, s string, rule textRule, need issue) {
	if s == "" {
		if need.code != "" {
			c.add(path, need)
		}
		return
	}
	if msg := freeText(s, rule); msg.code != "" {
		c.add(path, msg)
	}
}

// ids checks a list of record IDs: each an ID, given once, not the record's
// own.
func (c *checker) ids(path string, ids []ID) {
	twice := repeats(len(ids), keysOf(ids))
	for i, id := range ids {
		p := index(path, i)
		switch {
		case !idForm.MatchString(string(id)):
			c.add(p, msgID)
		case id == c.id:
			c.add(p, msgSelf)
		case twice[i]:
			c.add(p, msgTwice)
		}
	}
}

// repeats reports, for each of n keys in turn, whether an earlier one is
// equal: the one repeat check of a record's lists (ids, cited). It reads
// key i only through at(i), each once, into a set, so its work grows with
// n, not with n squared (B3; round 2, item 4).
func repeats[K comparable](n int, at func(int) K) []bool {
	seen := make(map[K]bool, n)
	twice := make([]bool, n)
	for i := range n {
		k := at(i)
		twice[i] = seen[k]
		seen[k] = true
	}
	return twice
}

// keysOf is xs as repeats reads it, a key at a time. Each read calls
// keyRead, which does nothing but in TestValidateIsLinear, where it counts
// the reads: the work counted, not timed, since a clock on a shared machine
// can't tell linear work from pairwise.
func keysOf[K any](xs []K) func(int) K {
	return func(i int) K {
		keyRead()
		return xs[i]
	}
}

var keyRead = func() {}

func (c *checker) verification(v *Verification) {
	const p = "verification"
	if v == nil {
		c.add(p, msgRequired)
		return
	}
	required(c, levels, p+".level", v.Level, msgRequired)
	// Each other field records a person's review. At fetched (staging only,
	// no review: decision 2; F6) one can't exist yet; at a registry level,
	// one that is there has its form. A missing one there is C6
	// registry-state's.
	review := func(key string, there bool, check func(path string)) {
		switch {
		case !there:
		case v.Level == levelFetched:
			c.add(p+"."+key, msgFetched)
		default:
			check(p + "." + key)
		}
	}
	review("by", v.By != "", func(path string) { c.label(path, v.By, ruleName, issue{}) })
	review("on", v.On != "", func(path string) {
		if !validDate(v.On) {
			c.add(path, msgDate)
		}
	})
	review("method", v.Method != (Method{}), func(path string) { optional(c, methods, path, v.Method) })
	review("source_hashes", len(v.SourceHashes) > 0, func(path string) {
		for _, a := range slices.Sorted(maps.Keys(v.SourceHashes)) {
			if !validSHA256(v.SourceHashes[a]) {
				c.add(path, msgSHA256)
			}
			if !anchorIDForm.MatchString(string(a)) {
				c.add(path, msgAnchorID)
			}
		}
	})
}

// cited checks a cited field's cite, each an anchor ID given once, and its
// quote's form. Either part missing is C6 quotes', not the schema's.
func (c *checker) cited(path string, x *Cited) {
	twice := repeats(len(x.Cite), keysOf(x.Cite))
	for i, a := range x.Cite {
		p := index(path+".cite", i)
		switch {
		case !anchorIDForm.MatchString(string(a)):
			c.add(p, msgAnchorID)
		case twice[i]:
			c.add(p, msgTwiceCite)
		}
	}
	if msg := freeText(x.Text, ruleQuote); msg.code != "" {
		c.add(path+".text", msg)
	}
}

// labeled checks a labeled field (action, effect), which its kind of
// record requires: there, with a summary. Its cite and quote are checked
// with every cited field's.
func (c *checker) labeled(path string, l *Labeled) {
	if l == nil {
		c.add(path, msgKindReq)
		return
	}
	c.label(path+".summary", l.Summary, ruleLabel, msgRequired)
}

func (c *checker) obligation(o *Obligation) {
	required(c, modalities, "modality", o.Modality, msgKindReq)
	c.label("duty_holder", o.DutyHolder, ruleLabel, msgKindReq)
	c.labeled("action", o.Action)
	switch d := o.Deadline.(type) {
	case nil:
	case *Term:
		if d == nil {
			c.add("deadline", msgNilDL)
		}
	case *Compound:
		if d == nil {
			c.add("deadline", msgNilDL)
			break
		}
		c.compound(d)
	default: // another package's type embedding *Term or *Compound
		c.add("deadline", msgNotDL)
	}
	if len(o.ReleaseConditions) > 0 && modalities.has(o.Modality) && o.Modality != modalityProhibition {
		c.add("release_conditions", msgProhib)
	}
}

// term checks a simple deadline. Its day type decides what else it needs,
// so with none, or one outside its set, only that is reported.
func (c *checker) term(path string, t *Term) {
	required(c, dayTypes, path+".day_type", t.DayType, msgRequired)
	required(c, events, path+".anchor_event", t.AnchorEvent, msgRequired)
	if t.Amount < 0 {
		c.add(path+".amount", msgInt)
	}
	optional(c, directions, path+".direction", t.Direction)
	optional(c, bounds, path+".bound", t.Bound)
	c.form(path+".day_type_cite", string(t.DayTypeCite), anchorIDForm.MatchString, msgAnchorID, issue{})
	if !dayTypes.has(t.DayType) {
		return
	}
	if t.DayTypeCite != "" && t.DayType != dayCalendar {
		c.add(path+".day_type_cite", msgCalendar)
	}
	if t.DayType == dayQualitative {
		return // amount, direction, bound and inclusive are optional (F5, D)
	}
	if t.Amount == 0 {
		c.add(path+".amount", msgQualReq)
	}
	if t.Direction == (Direction{}) {
		c.add(path+".direction", msgQualReq)
	}
	if t.Bound == (Bound{}) {
		c.add(path+".bound", msgQualReq)
	}
	if t.Inclusive == nil {
		c.add(path+".inclusive", msgQualReq)
	}
}

// compound checks what a compound adds to its parts' terms: its combine,
// two or more parts, and when exactly on a by_condition part, which is
// judged only by a combine of the set.
func (c *checker) compound(x *Compound) {
	const path = "deadline"
	required(c, combines, path+".combine", x.Combine, msgRequired)
	switch len(x.Parts) {
	case 0:
		c.add(path+".parts", msgRequired)
	case 1:
		c.add(path+".parts", msgParts)
	}
	for i, part := range x.Parts {
		p := index(path+".parts", i)
		switch {
		case !combines.has(x.Combine):
		case x.Combine == combineByCondition && part.When == nil:
			c.add(p+".when", msgWhenReq)
		case x.Combine != combineByCondition && part.When != nil:
			c.add(p+".when", msgWhenOnly)
		}
	}
}

func (c *checker) anchorRule(a *AnchorRule) {
	c.labeled("effect", a.Effect)
	if s := a.Substitution; s != nil {
		required(c, events, "substitution.from", s.From, msgRequired)
		required(c, events, "substitution.to", s.To, msgRequired)
		if events.has(s.From) && s.From == s.To {
			c.add("substitution.to", msgSameEvent)
		}
	}
	if len(a.AppliesTo) == 0 {
		c.add("applies_to", msgKindReq)
	}
	c.ids("applies_to", a.AppliesTo)
}
