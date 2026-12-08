package units

import (
	"bytes"
	"errors"
	"io"
	"strconv"

	"go.yaml.in/yaml/v3"
)

// Problem is one way units.yaml or the manifest falls outside its schema
// or its rules: where (Field: "<document>", "[i]", "[i].<key>",
// "[i].<key>[j]", "[i].unplaced[j].<key>", or an anchor or unit ID) and
// its code (ADR 0023's U and M rows). It names no value read from the
// file but a resolved ID.
type Problem struct {
	Field string
	Code  string
}

// document is the closed field of a problem about a file as a whole
// (registry.Document's form).
const document = "<document>"

// at is the field of entry i of the list, and of its key, when key isn't "".
func at(i int, key string) string {
	f := "[" + strconv.Itoa(i) + "]"
	if key != "" {
		f += "." + key
	}
	return f
}

// list parses b as one YAML document holding a sequence, and returns its
// items, or false when it isn't one (no document, a second one, a syntax
// error, or a root that isn't a sequence).
func list(b []byte) ([]*yaml.Node, bool) {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		return nil, false
	}
	var next yaml.Node
	if err := dec.Decode(&next); !errors.Is(err, io.EOF) {
		return nil, false
	}
	if len(doc.Content) != 1 || !plain(doc.Content[0]) || doc.Content[0].Kind != yaml.SequenceNode {
		return nil, false
	}
	return doc.Content[0].Content, true
}

// plain reports whether n is neither an alias nor anchored nor
// explicitly tagged: the manifests are read as the plain YAML they are
// written in.
func plain(n *yaml.Node) bool {
	return n.Kind != yaml.AliasNode && n.Anchor == "" && (n.Style&yaml.TaggedStyle) == 0
}

// mapping is item's keys and values, each key once and a plain string
// scalar, or false.
func mapping(item *yaml.Node) (map[string]*yaml.Node, bool) {
	if !plain(item) || item.Kind != yaml.MappingNode {
		return nil, false
	}
	m := map[string]*yaml.Node{}
	for i := 0; i+1 < len(item.Content); i += 2 {
		k := item.Content[i]
		if !plain(k) || k.Kind != yaml.ScalarNode || k.ShortTag() != "!!str" {
			return nil, false
		}
		if _, dup := m[k.Value]; dup {
			return nil, false
		}
		m[k.Value] = item.Content[i+1]
	}
	return m, true
}

// str is n's value, as written, when it is a non-empty scalar YAML reads
// as a string, a date, or a number (a date written plain, 2026-12-09, or a
// sha256 of digits), or false: never a null or a boolean.
func str(n *yaml.Node) (string, bool) {
	if n == nil || !plain(n) || n.Kind != yaml.ScalarNode || n.Value == "" {
		return "", false
	}
	switch n.ShortTag() {
	case "!!str", "!!timestamp", "!!int", "!!float":
		return n.Value, true
	}
	return "", false
}

// strs is n's items as strings, each checked by ok, the problems at
// field[j] for each that fails; false when n isn't a sequence.
func strs(n *yaml.Node, field, code string, ok func(string) bool) ([]string, []Problem, bool) {
	if n == nil || !plain(n) || n.Kind != yaml.SequenceNode {
		return nil, nil, false
	}
	var out []string
	var ps []Problem
	for j, it := range n.Content {
		s, good := str(it)
		if good && ok != nil {
			good = ok(s)
		}
		if !good {
			ps = append(ps, Problem{field + "[" + strconv.Itoa(j) + "]", code})
			continue
		}
		out = append(out, s)
	}
	return out, ps, true
}

// scalar is a string scalar node, quoted only as the library judges it
// needs.
func scalar(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }

// flow is a flow sequence of nodes.
func flow(ns ...*yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: ns}
}

// encode writes n in block style but for the flow collections n marks,
// indented two spaces.
func encode(n *yaml.Node) ([]byte, error) {
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
