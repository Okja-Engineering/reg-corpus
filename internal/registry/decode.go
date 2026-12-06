package registry

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"slices"
	"strconv"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// The decoder's messages. None repeats a value from the file (design 3.7).
const (
	msgNotYAML   = "not valid YAML"
	msgEmpty     = "an empty document"
	msgSecond    = "a second document; a file holds one"
	msgNotList   = "not a list"
	msgNotString = "not a string"
	msgKeyString = "not a string key"
	msgUnknown   = "unknown key"
	msgAlias     = "an alias; write the value out"
	msgAnchor    = "an anchor; anchors and aliases are not allowed"
	msgMerge     = "a merge key; write the keys out"
	msgTag       = "an explicit tag; tags are not allowed"
	msgNull      = "null; omit it instead"
	msgBool      = "not true or false"
	msgCite      = "not an anchor ID or a list of them"
	msgCompound  = "not a key of a compound deadline"
	msgNest      = "not a key of a part; parts don't nest"
	msgNotUTF8   = "not UTF-8; write UTF-8 without a byte order mark"
	msgBOM       = "a byte order mark; write UTF-8 without one"
	msgBreak     = `a raw NEL, LS or PS line break; write it escaped (\N, \L or \P) in a double-quoted string`
)

// ParseRecord reads one record file's bytes (spec "L1 record", "Anchor
// rules"; ADR 0020) into a Record that Validate accepts, or returns a
// *SchemaError. Decoding comes first and reports every problem of form it
// finds (keys, scalar types, enum words, syntax); only a record that decodes
// cleanly is validated (required keys and the rules between fields), so a
// field that failed to decode is never also reported missing. Either
// phase's problems are all reported, sorted by line, column and path;
// Validate's are placed at the key they name, or for a missing key at the
// mapping that lacks it.
func ParseRecord(data []byte) (*Record, error) {
	root, ps := document(data)
	if ps != nil {
		return nil, schemaError(ps)
	}
	d := newDecoder()
	r := d.record(root)
	if len(d.problems) > 0 {
		return nil, schemaError(d.problems)
	}
	ps = validate(r)
	for i := range ps {
		ps[i].Line, ps[i].Column = d.place(ps[i].Path)
	}
	if err := schemaError(ps); err != nil {
		return nil, err
	}
	return r, nil
}

// document parses data as one YAML document and returns its root node, or
// the one problem that stops it: no document, a second one, or an error
// from the YAML library, whose text is never passed on, since it can repeat
// the file's (design 3.7, rule 3).
func document(data []byte) (*yaml.Node, []Problem) {
	if p, ok := encoding(data); !ok {
		return nil, []Problem{p}
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, []Problem{{Msg: msgEmpty}}
		}
		return nil, []Problem{libraryProblem(err)}
	}
	var next yaml.Node
	switch err := dec.Decode(&next); {
	case errors.Is(err, io.EOF):
	case err != nil:
		return nil, []Problem{libraryProblem(err)}
	default:
		return nil, []Problem{{Line: next.Line, Column: next.Column, Msg: msgSecond}}
	}
	if len(doc.Content) == 0 {
		return nil, []Problem{{Msg: msgEmpty}}
	}
	root := doc.Content[0]
	if root.Kind == yaml.ScalarNode && root.Tag == "!!null" && root.Value == "" && root.Style == 0 {
		return nil, []Problem{{Msg: msgEmpty}}
	}
	if root.Kind != yaml.MappingNode {
		return nil, []Problem{{Line: root.Line, Column: root.Column, Msg: msgNotMapping}}
	}
	return root, nil
}

// encoding checks that data is UTF-8 with no byte order mark, so a file has
// one byte form and its sha256 (verify.log's) one meaning, and that it
// holds no raw NEL, LS or PS, which the YAML library reads as a line break
// or folds into a space, so a quote would not read back as written (ADR
// 0020). It returns the first problem, where it is.
func encoding(data []byte) (Problem, bool) {
	if bytes.HasPrefix(data, []byte("\uFEFF")) {
		return Problem{Line: 1, Column: 1, Msg: msgBOM}, false
	}
	p := Problem{Line: 1, Column: 1}
	for i := 0; i < len(data); {
		r, n := utf8.DecodeRune(data[i:])
		switch {
		case r == utf8.RuneError && n == 1:
			p.Msg = msgNotUTF8
			return p, false
		case r == '\u0085' || r == '\u2028' || r == '\u2029':
			p.Msg = msgBreak
			return p, false
		case r == '\n' || (r == '\r' && (i+1 == len(data) || data[i+1] != '\n')):
			p.Line, p.Column = p.Line+1, 1
		case r != '\r':
			p.Column++
		}
		i += n
	}
	return Problem{}, true
}

var libraryLine = regexp.MustCompile(`\bline ([0-9]+)\b`)

// libraryProblem is a YAML library error as one problem: "not valid YAML",
// with the line its message gives, if any.
func libraryProblem(err error) Problem {
	p := Problem{Msg: msgNotYAML}
	if m := libraryLine.FindStringSubmatch(err.Error()); m != nil {
		p.Line, _ = strconv.Atoi(m[1])
	}
	return p
}

// position is where a node starts.
type position struct{ line, column int }

func at(n *yaml.Node) position { return position{n.Line, n.Column} }

// decoder walks a node tree into Go values, collecting problems, and keeps
// where each path is so Validate's problems can be placed.
type decoder struct {
	problems []Problem
	keys     map[string]position // a key's path: the key; a list item's: the item
	mappings map[string]position // a mapping's path: the mapping
}

func newDecoder() *decoder {
	return &decoder{keys: map[string]position{}, mappings: map[string]position{}}
}

func (d *decoder) add(path string, n *yaml.Node, msg string) { d.addAt(path, at(n), msg) }

func (d *decoder) addAt(path string, p position, msg string) {
	d.problems = append(d.problems, Problem{Path: path, Line: p.line, Column: p.column, Msg: msg})
}

// place is where a problem at path goes: path's key or item, or else the
// nearest mapping that holds it (a missing key's, the mapping that lacks
// it); the zero position when neither is known.
func (d *decoder) place(path string) (int, int) {
	if p, ok := d.keys[path]; ok {
		return p.line, p.column
	}
	for {
		if p, ok := d.mappings[path]; ok {
			return p.line, p.column
		}
		if path == "" {
			return 0, 0
		}
		path = parent(path)
	}
}

// parent is the path that holds path: "a.b[2]" is in "a.b", "a.b" in "a",
// "a" in "".
func parent(path string) string {
	if n := len(path); n > 0 && path[n-1] == ']' {
		return path[:bytes.LastIndexByte([]byte(path), '[')]
	}
	if i := bytes.LastIndexByte([]byte(path), '.'); i >= 0 {
		return path[:i]
	}
	return ""
}

func child(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// value reports whether n may hold a value at all: not an alias, an anchor,
// an explicit tag or null.
func (d *decoder) value(path string, n *yaml.Node) bool {
	switch {
	case n.Kind == yaml.AliasNode:
		d.add(path, n, msgAlias)
	case n.Anchor != "":
		d.add(path, n, msgAnchor)
	case n.Style&yaml.TaggedStyle != 0:
		d.add(path, n, msgTag)
	case n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null":
		d.add(path, n, msgNull)
	default:
		return true
	}
	return false
}

// mapping reports whether n is a mapping that may hold a value, and keeps
// where it is.
func (d *decoder) mapping(path string, n *yaml.Node) bool {
	if !d.value(path, n) {
		return false
	}
	if n.Kind != yaml.MappingNode {
		d.add(path, n, msgNotMapping)
		return false
	}
	d.mappings[path] = at(n)
	return true
}

// pairs calls each for every key of mapping n that is a scalar, untagged and
// given once, with the key's path, refusing the others. A key is judged by
// its text, as a word is, whatever type YAML would give it: a key YAML reads
// as a number or a bool is an unknown key, or a malformed anchor ID, not a
// different kind of problem. keyPath
// names the i'th key k: an object's key by its name, a map's entry (an
// inventory's anchor, a source_hashes key) by its index, so no path
// repeats a value.
func (d *decoder) pairs(path string, n *yaml.Node, keyPath func(i int, k *yaml.Node) string, each func(kpath string, k, v *yaml.Node)) {
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		kpath := keyPath(i/2, k)
		switch {
		case k.Kind == yaml.AliasNode:
			d.add(path, k, msgAlias)
		case k.Kind != yaml.ScalarNode:
			d.add(path, k, msgKeyString)
		case k.Tag == "!!merge":
			d.add(kpath, k, msgMerge)
		case k.Anchor != "":
			d.add(kpath, k, msgAnchor)
		case k.Style&yaml.TaggedStyle != 0:
			d.add(kpath, k, msgTag)
		case seen[k.Value]:
			d.add(kpath, k, msgTwice)
		default:
			seen[k.Value] = true
			each(kpath, k, v)
		}
	}
}

// keyName is the form of a key a path may name: every schema key has it.
var keyName = regexp.MustCompile(`^[a-z_]{1,40}$`)

// byName names an object's i'th key k by its text when that has a schema
// key's form, and otherwise as "<key N>", its 1-based place in the mapping,
// whatever is wrong with it: a key a file invents may be a quote, any
// length, or hold control characters, and a path must carry none of them
// (ADR 0020).
func byName(path string) func(int, *yaml.Node) string {
	return func(i int, k *yaml.Node) string {
		if k.Kind == yaml.ScalarNode && keyName.MatchString(k.Value) {
			return child(path, k.Value)
		}
		return child(path, "<key "+strconv.Itoa(i+1)+">")
	}
}

func byIndex(path string) func(int, *yaml.Node) string {
	return func(i int, _ *yaml.Node) string { return index(path, i) }
}

// field is one key of an object: its name and how its value decodes.
type field struct {
	key    string
	decode func(path string, v *yaml.Node)
}

// object decodes mapping n by fields. A key not among them is refused with
// other(key), or "unknown key" when other is nil or returns "".
func (d *decoder) object(path string, n *yaml.Node, fields []field, other func(key string) string) {
	if !d.mapping(path, n) {
		return
	}
	d.pairs(path, n, byName(path), func(kpath string, k, v *yaml.Node) {
		i := slices.IndexFunc(fields, func(f field) bool { return f.key == k.Value })
		if i < 0 {
			msg := ""
			if other != nil {
				msg = other(k.Value)
			}
			if msg == "" {
				msg = msgUnknown
			}
			d.add(kpath, k, msg)
			return
		}
		d.keys[kpath] = at(k)
		fields[i].decode(kpath, v)
	})
}

// list decodes sequence n, calling each with every item's path; [] is
// absent (each is never called).
func (d *decoder) list(path string, n *yaml.Node, each func(path string, item *yaml.Node)) {
	if !d.value(path, n) {
		return
	}
	if n.Kind != yaml.SequenceNode {
		d.add(path, n, msgNotList)
		return
	}
	d.items(path, n, each)
}

// items calls each with every item of sequence n and its path.
func (d *decoder) items(path string, n *yaml.Node, each func(path string, item *yaml.Node)) {
	for i, item := range n.Content {
		ipath := index(path, i)
		d.keys[ipath] = at(item)
		each(ipath, item)
	}
}

// scalar returns n's value when n is a scalar that may hold one, any style
// but tagged; else it reports msg. Words, IDs, dates and hashes are read so,
// their form checked exactly, never trimmed.
func (d *decoder) scalar(path string, n *yaml.Node, msg string) (string, bool) {
	if !d.value(path, n) {
		return "", false
	}
	if n.Kind != yaml.ScalarNode {
		d.add(path, n, msg)
		return "", false
	}
	return n.Value, true
}

// text is free text: a scalar YAML reads as a string, so true, 5 or a date
// must be quoted. It is a quote's form, where "" is absent; a label is
// read by label.
func (d *decoder) text(path string, n *yaml.Node) string {
	s, _ := d.str(path, n)
	return s
}

// label is a label or name (title, summary, duty_holder, by, na): free
// text that, being there, must pass freeText's rule for it, a label's or
// a name's, so "" and blank are refused at its key, and a name not of a
// name's form. Only text and cite read "" as absent.
func (d *decoder) label(path string, n *yaml.Node, rule textRule) string {
	s, ok := d.str(path, n)
	if ok {
		if msg := freeText(s, rule); msg != "" {
			d.addAt(path, d.keys[path], msg)
		}
	}
	return s
}

// str is a scalar YAML reads as a string.
func (d *decoder) str(path string, n *yaml.Node) (string, bool) {
	if !d.value(path, n) {
		return "", false
	}
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!str" {
		d.add(path, n, msgNotString)
		return "", false
	}
	return n.Value, true
}

// integer is rev or amount: a plain YAML integer from 1, without sign or
// leading zeros.
func (d *decoder) integer(path string, n *yaml.Node) int {
	if !d.value(path, n) {
		return 0
	}
	if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!int" && n.Style == 0 {
		if v, ok := parseRev(n.Value); ok {
			return v
		}
	}
	d.add(path, n, msgInt)
	return 0
}

// boolean is inclusive: a plain true or false.
func (d *decoder) boolean(path string, n *yaml.Node) *bool {
	if !d.value(path, n) {
		return nil
	}
	if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!bool" && n.Style == 0 && (n.Value == "true" || n.Value == "false") {
		v := n.Value == "true"
		return &v
	}
	d.add(path, n, msgBool)
	return nil
}

// form is a scalar that must match check exactly.
func (d *decoder) form(path string, n *yaml.Node, check func(string) bool, msg string) (string, bool) {
	s, ok := d.scalar(path, n, msg)
	if !ok {
		return "", false
	}
	if !check(s) {
		d.add(path, n, msg)
		return "", false
	}
	return s, true
}

func enumOf[E enum](d *decoder, t table[E], path string, n *yaml.Node) E {
	s, ok := d.scalar(path, n, t.msg().msg)
	if !ok {
		var zero E
		return zero
	}
	e, ok := t.parse(s)
	if !ok {
		d.add(path, n, t.msg().msg)
	}
	return e
}

func (d *decoder) id(path string, n *yaml.Node) ID {
	s, _ := d.form(path, n, idForm.MatchString, msgID)
	return ID(s)
}

func (d *decoder) anchorID(path string, n *yaml.Node) AnchorID {
	s, _ := d.form(path, n, anchorIDForm.MatchString, msgAnchorID)
	return AnchorID(s)
}

func (d *decoder) date(path string, n *yaml.Node) meta.Date {
	s, _ := d.form(path, n, func(s string) bool { return validDate(meta.Date(s)) }, msgDate)
	return meta.Date(s)
}

func (d *decoder) ids(path string, n *yaml.Node) []ID {
	var out []ID
	d.list(path, n, func(ipath string, item *yaml.Node) { out = append(out, d.id(ipath, item)) })
	return out
}

// cite is one anchor ID written as a scalar, or a list of them; "" and []
// are absent.
func (d *decoder) cite(path string, n *yaml.Node) []AnchorID {
	if !d.value(path, n) {
		return nil
	}
	switch n.Kind {
	case yaml.SequenceNode:
		var out []AnchorID
		d.items(path, n, func(ipath string, item *yaml.Node) { out = append(out, d.anchorID(ipath, item)) })
		return out
	case yaml.ScalarNode:
		if n.Value == "" { // quoted: a plain empty value is null, refused above
			return nil
		}
		return []AnchorID{d.anchorID(path, n)}
	}
	d.add(path, n, msgCite)
	return nil
}

// citedFields are a cited field's cite and text, into c.
func (d *decoder) citedFields(c *Cited) []field {
	return []field{
		{"cite", func(p string, v *yaml.Node) { c.Cite = d.cite(p, v) }},
		{"text", func(p string, v *yaml.Node) { c.Text = d.text(p, v) }},
	}
}

func (d *decoder) cited(path string, n *yaml.Node) Cited {
	var c Cited
	d.object(path, n, d.citedFields(&c), nil)
	return c
}

func (d *decoder) citedPtr(path string, n *yaml.Node) *Cited {
	c := d.cited(path, n)
	return &c
}

func (d *decoder) citedList(path string, n *yaml.Node) []Cited {
	var out []Cited
	d.list(path, n, func(ipath string, item *yaml.Node) { out = append(out, d.cited(ipath, item)) })
	return out
}

func (d *decoder) labeled(path string, n *yaml.Node) *Labeled {
	l := &Labeled{}
	d.object(path, n, d.labeledFields(l), nil)
	return l
}

// labeledFields are action's and effect's: a summary, and a cited field's.
func (d *decoder) labeledFields(l *Labeled) []field {
	return append([]field{{"summary", func(p string, v *yaml.Node) { l.Summary = d.label(p, v, ruleLabel) }}}, d.citedFields(&l.Cited)...)
}

// record decodes a record's root mapping. Its kind is read first, since it
// decides which body keys belong. With kind missing or not a word of the
// set, that is the one problem reported for it, the envelope is decoded as
// usual, and any other key is judged only by whether either kind has it: a
// key of neither is unknown, a key of either is not decoded (design 3.7,
// rule 2).
func (d *decoder) record(n *yaml.Node) *Record {
	r := &Record{}
	if !d.mapping("", n) {
		return r
	}
	var kind Kind
	if v := lookup(n, "kind"); v == nil {
		d.add("kind", n, msgRequired)
	} else {
		kind = enumOf(d, kinds, "kind", v)
	}
	fields := d.envelopeFields(r)
	var other func(string) string
	switch kind {
	case kindObligation:
		o := &Obligation{}
		r.Body = o
		fields = append(fields, d.obligationFields(o)...)
		other = notAKeyOf(d.anchorRuleFields(&AnchorRule{}), "not a key of an obligation record")
	case kindAnchorRule:
		a := &AnchorRule{}
		r.Body = a
		fields = append(fields, d.anchorRuleFields(a)...)
		other = notAKeyOf(d.obligationFields(&Obligation{}), "not a key of an anchor_rule record")
	default:
		for _, f := range append(d.obligationFields(&Obligation{}), d.anchorRuleFields(&AnchorRule{})...) {
			if !slices.ContainsFunc(fields, func(g field) bool { return g.key == f.key }) {
				fields = append(fields, field{f.key, func(string, *yaml.Node) {}})
			}
		}
	}
	d.object("", n, fields, other)
	return r
}

// The fields of each object, in the spec block's order (spec "L1 record",
// "Anchor rules", "Inventory"; ADR 0020), are the one list of its keys:
// the decoder reads by them, refuses another object's keys by them, and
// the spec-sync test compares them with the spec's blocks.

// envelopeFields are the keys every record has, kind among them (read
// first, by record).
func (d *decoder) envelopeFields(r *Record) []field {
	return []field{
		{"id", func(p string, v *yaml.Node) { r.ID = d.id(p, v) }},
		{"rev", func(p string, v *yaml.Node) { r.Rev = d.integer(p, v) }},
		{"prompt_version", func(p string, v *yaml.Node) {
			s, _ := d.form(p, v, promptForm.MatchString, msgPrompt)
			r.PromptVersion = PromptVersion(s)
		}},
		{"kind", func(string, *yaml.Node) {}},
		{"status", func(p string, v *yaml.Node) { r.Status = enumOf(d, statuses, p, v) }},
		{"superseded_by", func(p string, v *yaml.Node) { r.SupersededBy = d.ids(p, v) }},
		{"title", func(p string, v *yaml.Node) { r.Title = d.label(p, v, ruleLabel) }},
		{"verification", func(p string, v *yaml.Node) { r.Verification = d.verification(p, v) }},
	}
}

// keys is the keys of fs, in order.
func keys(fs []field) []string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = f.key
	}
	return out
}

// notAKeyOf refuses a key of fs with msg.
func notAKeyOf(fs []field, msg string) func(string) string {
	return func(k string) string {
		if slices.Contains(keys(fs), k) {
			return msg
		}
		return ""
	}
}

// lookup returns the value of mapping n's first scalar key named key.
func lookup(n *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if k := n.Content[i]; k.Kind == yaml.ScalarNode && k.Tag != "!!merge" && k.Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func (d *decoder) obligationFields(o *Obligation) []field {
	return []field{
		{"modality", func(p string, v *yaml.Node) { o.Modality = enumOf(d, modalities, p, v) }},
		{"duty_holder", func(p string, v *yaml.Node) { o.DutyHolder = d.label(p, v, ruleLabel) }},
		{"action", func(p string, v *yaml.Node) { o.Action = d.labeled(p, v) }},
		{"trigger", func(p string, v *yaml.Node) { o.Trigger = d.citedPtr(p, v) }},
		{"deadline", func(p string, v *yaml.Node) { o.Deadline = d.deadline(p, v) }},
		{"contents", func(p string, v *yaml.Node) { o.Contents = d.citedList(p, v) }},
		{"conditions", func(p string, v *yaml.Node) { o.Conditions = d.citedList(p, v) }},
		{"exceptions", func(p string, v *yaml.Node) { o.Exceptions = d.citedList(p, v) }},
		{"release_conditions", func(p string, v *yaml.Node) { o.ReleaseConditions = d.citedList(p, v) }},
	}
}

func (d *decoder) anchorRuleFields(a *AnchorRule) []field {
	return []field{
		{"effect", func(p string, v *yaml.Node) { a.Effect = d.labeled(p, v) }},
		{"substitution", func(p string, v *yaml.Node) {
			s := &Substitution{}
			d.object(p, v, d.substitutionFields(s), nil)
			a.Substitution = s
		}},
		{"applies_to", func(p string, v *yaml.Node) { a.AppliesTo = d.ids(p, v) }},
		{"conditions", func(p string, v *yaml.Node) { a.Conditions = d.citedList(p, v) }},
	}
}

func (d *decoder) substitutionFields(s *Substitution) []field {
	return []field{
		{"from", func(p string, v *yaml.Node) { s.From = enumOf(d, events, p, v) }},
		{"to", func(p string, v *yaml.Node) { s.To = enumOf(d, events, p, v) }},
	}
}

// deadline decodes a simple term, or, when the mapping has combine or
// parts, a compound: then a simple term's own keys are refused beside them.
func (d *decoder) deadline(path string, n *yaml.Node) Deadline {
	if n.Kind != yaml.MappingNode || (lookup(n, "combine") == nil && lookup(n, "parts") == nil) {
		t := &Term{}
		d.object(path, n, d.termFields(t), nil)
		return t
	}
	c := &Compound{}
	d.object(path, n, d.compoundFields(c), notAKeyOf(d.termFields(&Term{}), msgCompound))
	return c
}

func (d *decoder) compoundFields(c *Compound) []field {
	return append([]field{
		{"combine", func(p string, v *yaml.Node) { c.Combine = enumOf(d, combines, p, v) }},
		{"parts", func(p string, v *yaml.Node) {
			d.list(p, v, func(ipath string, item *yaml.Node) { c.Parts = append(c.Parts, d.part(ipath, item)) })
		}},
	}, d.citedFields(&c.Cited)...)
}

func (d *decoder) part(path string, n *yaml.Node) Part {
	var p Part
	d.object(path, n, d.partFields(&p), notAKeyOf(d.compoundFields(&Compound{}), msgNest))
	return p
}

// partFields are a simple term's, and when.
func (d *decoder) partFields(p *Part) []field {
	return append(d.termFields(&p.Term), field{"when", func(path string, v *yaml.Node) { p.When = d.citedPtr(path, v) }})
}

func (d *decoder) termFields(t *Term) []field {
	return append([]field{
		{"amount", func(p string, v *yaml.Node) { t.Amount = d.integer(p, v) }},
		{"day_type", func(p string, v *yaml.Node) { t.DayType = enumOf(d, dayTypes, p, v) }},
		{"day_type_cite", func(p string, v *yaml.Node) { t.DayTypeCite = d.anchorID(p, v) }},
		{"anchor_event", func(p string, v *yaml.Node) { t.AnchorEvent = enumOf(d, events, p, v) }},
		{"direction", func(p string, v *yaml.Node) { t.Direction = enumOf(d, directions, p, v) }},
		{"bound", func(p string, v *yaml.Node) { t.Bound = enumOf(d, bounds, p, v) }},
		{"inclusive", func(p string, v *yaml.Node) { t.Inclusive = d.boolean(p, v) }},
	}, d.citedFields(&t.Cited)...)
}

func (d *decoder) verification(path string, n *yaml.Node) *Verification {
	v := &Verification{}
	d.object(path, n, d.verificationFields(v), nil)
	return v
}

func (d *decoder) verificationFields(v *Verification) []field {
	return []field{
		{"level", func(p string, n *yaml.Node) { v.Level = enumOf(d, levels, p, n) }},
		{"by", func(p string, n *yaml.Node) { v.By = d.label(p, n, ruleName) }},
		{"on", func(p string, n *yaml.Node) { v.On = d.date(p, n) }},
		{"method", func(p string, n *yaml.Node) { v.Method = enumOf(d, methods, p, n) }},
		{"source_hashes", func(p string, n *yaml.Node) { v.SourceHashes = d.sourceHashes(p, n) }},
	}
}

// sourceHashes decodes anchor ID to sha256; {} is absent. An entry's path
// is its index in the file, not its key, so no path repeats a value.
func (d *decoder) sourceHashes(path string, n *yaml.Node) map[AnchorID]meta.SHA256 {
	if !d.mapping(path, n) {
		return nil
	}
	var out map[AnchorID]meta.SHA256
	d.pairs(path, n, byIndex(path), func(epath string, k, v *yaml.Node) {
		a, ok := d.form(epath, k, anchorIDForm.MatchString, msgAnchorID)
		h, ok2 := d.form(epath, v, func(s string) bool { return validSHA256(meta.SHA256(s)) }, msgSHA256)
		if ok && ok2 {
			if out == nil {
				out = map[AnchorID]meta.SHA256{}
			}
			out[AnchorID(a)] = meta.SHA256(h)
		}
	})
	return out
}
