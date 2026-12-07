package registry

import (
	"bytes"
	"strings"

	"go.yaml.in/yaml/v3"
)

// The YAML renderers (ADR 0020, item 11; ADR 0022, decision 4): each builds
// a yaml.Node tree and encodes it through go.yaml.in/yaml/v3, so quoting is
// the library's, but for one rule (encode): a string holding NEL, LS or PS
// is written double-quoted, the character escaped (\N, \L, \P), since the
// library would write it raw in another style and a file holding one raw is
// refused (decode.go's encoding; ADR 0020). So each renderer's output reads
// back through its parser as the value it was given.

// MarshalInventory returns inv as an inventory file's bytes: one line per
// entry, in inv's order, "<anchor>: {}" for an empty entry (the form
// `inventory --init` writes; plan step 14), else a flow mapping of its na
// and reviewed; "{}" for no entries. UTF-8 with no byte order mark, LF line
// ends, one final LF. An inventory Validate refuses has no bytes, and its
// error is Validate's. ParseInventory reads the output back as inv, entry
// for entry.
func MarshalInventory(inv *Inventory) ([]byte, error) {
	if err := inv.Validate(); err != nil {
		return nil, err
	}
	root := &yaml.Node{Kind: yaml.MappingNode}
	for _, e := range inv.Entries {
		v := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
		if e.NA != "" {
			v.Content = append(v.Content, str("na"), str(e.NA))
		}
		if s := e.Reviewed; s != nil {
			r := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
			r.Content = append(r.Content, str("by"), str(s.By), str("on"), str(string(s.On)))
			v.Content = append(v.Content, str("reviewed"), r)
		}
		root.Content = append(root.Content, str(string(e.Anchor)), v)
	}
	return encode(root)
}

// MarshalRecord returns r as canonical block YAML (plan step 15, `show`;
// ADR 0022, F7): its JSON form (MarshalJSON, which validates first) read
// as a node tree, JSON being YAML, every node's style cleared, then
// encoded, so the keys are in the JSON form's order, the spec block's, and
// no comment or layout of the file it was read from reaches the output.
// The library quotes a string whose plain form would read as another type
// (a title "true", a date-shaped summary). A record Validate refuses has
// no bytes, and its error is Validate's. ParseRecord reads the output back
// as r, but for an empty, non-nil list or map, which reads back nil, as
// MarshalJSON's does.
func MarshalRecord(r Record) ([]byte, error) {
	j, err := r.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(j, &doc); err != nil {
		return nil, err
	}
	clearStyle(&doc)
	return encode(&doc)
}

func clearStyle(n *yaml.Node) {
	n.Style = 0
	for _, c := range n.Content {
		clearStyle(c)
	}
}

// str is a string scalar, quoted only as the library judges it needs.
func str(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }

// breaks are the characters YAML reads as a line break or folds into a
// space unless they are escaped in a double-quoted string.
const breaks = "\u0085\u2028\u2029"

// encode writes n, a document's root, in block style but for the flow
// collections n marks, indented two spaces, each string scalar holding a
// character of breaks double-quoted first.
func encode(n *yaml.Node) ([]byte, error) {
	escapeBreaks(n)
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

func escapeBreaks(n *yaml.Node) {
	if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" && strings.ContainsAny(n.Value, breaks) {
		n.Style = yaml.DoubleQuotedStyle
	}
	for _, c := range n.Content {
		escapeBreaks(c)
	}
}
