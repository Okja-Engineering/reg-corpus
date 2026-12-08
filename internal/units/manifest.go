package units

import (
	"errors"
	"slices"
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// Line is one line of the extraction manifest (ADR 0023, decision 5): a
// model line, which `regcorpus extract --stage` writes when it stages a
// unit's proposals, or a hand_written line (HandWritten set, every other
// field empty), which a person's word adds for a unit that failed twice
// and whose records the person wrote.
type Line struct {
	Unit         string
	HandWritten  bool
	Prompt       string        // extract-v<N>
	PromptSHA256 string        // the prompt file's sha256
	Inputs       []string      // one sha256 per attempt: each attempt's user message
	Model        string        // the model ID
	ModelUsage   []string      // every model the call's result names (its modelUsage keys), in order
	CLI          string        // the claude CLI's --version
	On           string        // the UTC date it was staged, YYYY-MM-DD
	IDs          []registry.ID // the records staged; may be none
	Unplaced     []Unplaced    // each content anchor no record cites, with its code
}

// Unplaced is one content anchor no proposal cites, and why, by code.
type Unplaced struct {
	Anchor string
	Code   string
}

// UnplacedCodes are the codes the prompt allows for an unplaced anchor.
var UnplacedCodes = []string{"no_duty", "golden", "event_not_listed", "other"}

// modelKeys are a model line's keys, in the order Marshal writes them.
var modelKeys = []string{"unit", "prompt", "prompt_sha256", "inputs", "model", "model_usage", "cli", "on", "ids", "unplaced"}

// ParseManifest reads the extraction manifest: a sequence of lines, each a
// model line (every key of modelKeys, none other) or a hand_written line
// (unit and hand_written: true, none other). Its problems are M01, at
// "<document>" when the file isn't one such sequence, else at the line or
// its key.
func ParseManifest(b []byte) ([]Line, []Problem) {
	items, ok := list(b)
	if !ok {
		return nil, []Problem{{document, "M01"}}
	}
	var ls []Line
	var ps []Problem
	for i, it := range items {
		l, lps := line(i, it)
		ps = append(ps, lps...)
		ls = append(ls, l)
	}
	return ls, ps
}

func line(i int, it *yaml.Node) (Line, []Problem) {
	var ps []Problem
	bad := func(key string) { ps = append(ps, Problem{at(i, key), "M01"}) }
	m, ok := mapping(it)
	if !ok {
		bad("")
		return Line{}, ps
	}
	l := Line{}
	if l.Unit, ok = str(m["unit"]); !ok {
		bad("unit")
	}
	if hw, isHand := m["hand_written"]; isHand {
		if !only(m, "unit", "hand_written") {
			bad("")
			return l, ps
		}
		if !plain(hw) || hw.Kind != yaml.ScalarNode || hw.ShortTag() != "!!bool" || hw.Value != "true" {
			bad("hand_written")
		}
		l.HandWritten = true
		return l, ps
	}
	if !only(m, modelKeys...) {
		bad("")
		return l, ps
	}
	field := func(key string, check func(string) bool) string {
		s, ok := str(m[key])
		if !ok || (check != nil && !check(s)) {
			bad(key)
		}
		return s
	}
	isSHA := func(s string) bool { _, err := meta.ParseSHA256(s); return err == nil }
	l.Prompt = field("prompt", func(s string) bool {
		v, err := registry.ParsePromptVersion(s)
		return err == nil && v != "manual"
	})
	l.PromptSHA256 = field("prompt_sha256", isSHA)
	l.Model = field("model", nil)
	l.CLI = field("cli", nil)
	l.On = field("on", func(s string) bool { _, err := meta.ParseDate(s); return err == nil })
	ins, ips, ok := strs(m["inputs"], at(i, "inputs"), "M01", isSHA)
	if !ok || len(m["inputs"].Content) == 0 {
		bad("inputs")
	}
	ps = append(ps, ips...)
	l.Inputs = ins
	mu, ips, ok := strs(m["model_usage"], at(i, "model_usage"), "M01", nil)
	if !ok || len(m["model_usage"].Content) == 0 {
		bad("model_usage")
	}
	ps = append(ps, ips...)
	l.ModelUsage = mu
	ids, ips, ok := strs(m["ids"], at(i, "ids"), "M01", func(s string) bool { _, err := registry.ParseID(s); return err == nil })
	if !ok {
		bad("ids")
	}
	ps = append(ps, ips...)
	for _, id := range ids {
		l.IDs = append(l.IDs, registry.ID(id))
	}
	un := m["unplaced"]
	if un == nil || !plain(un) || un.Kind != yaml.SequenceNode {
		bad("unplaced")
		return l, ps
	}
	for j, u := range un.Content {
		f := at(i, "unplaced") + "[" + strconv.Itoa(j) + "]"
		um, ok := mapping(u)
		if !ok || !only(um, "anchor", "code") {
			ps = append(ps, Problem{f, "M01"})
			continue
		}
		a, okA := str(um["anchor"])
		if _, err := registry.ParseAnchorID(a); !okA || err != nil {
			ps = append(ps, Problem{f + ".anchor", "M01"})
		}
		c, okC := str(um["code"])
		if !okC || !slices.Contains(UnplacedCodes, c) {
			ps = append(ps, Problem{f + ".code", "M01"})
		}
		l.Unplaced = append(l.Unplaced, Unplaced{a, c})
	}
	return l, ps
}

// Marshal returns l as one item of the manifest's sequence, "- unit: …"
// and its keys, the lists in flow style, ending in an LF, which
// ParseManifest reads back as l. A line that is neither form (a
// hand_written line with any other field, or a model line missing a
// field) has no bytes.
func (l Line) Marshal() ([]byte, error) {
	m := &yaml.Node{Kind: yaml.MappingNode}
	add := func(k string, v *yaml.Node) { m.Content = append(m.Content, scalar(k), v) }
	add("unit", scalar(l.Unit))
	switch {
	case l.HandWritten:
		if l.Prompt != "" || l.PromptSHA256 != "" || l.Inputs != nil || l.Model != "" || l.ModelUsage != nil || l.CLI != "" || l.On != "" || l.IDs != nil || l.Unplaced != nil {
			return nil, errors.New("units: a hand_written line holds only its unit")
		}
		add("hand_written", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
	case l.Unit == "" || l.Prompt == "" || l.PromptSHA256 == "" || len(l.Inputs) == 0 || l.Model == "" || len(l.ModelUsage) == 0 || l.CLI == "" || l.On == "":
		return nil, errors.New("units: a model line needs every field but ids and unplaced")
	default:
		add("prompt", scalar(l.Prompt))
		add("prompt_sha256", scalar(l.PromptSHA256))
		var ins, mu, ids, un []*yaml.Node
		for _, s := range l.Inputs {
			ins = append(ins, scalar(s))
		}
		add("inputs", flow(ins...))
		add("model", scalar(l.Model))
		for _, s := range l.ModelUsage {
			mu = append(mu, scalar(s))
		}
		add("model_usage", flow(mu...))
		add("cli", scalar(l.CLI))
		add("on", scalar(l.On))
		for _, id := range l.IDs {
			ids = append(ids, scalar(string(id)))
		}
		add("ids", flow(ids...))
		for _, u := range l.Unplaced {
			un = append(un, &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
				scalar("anchor"), scalar(u.Anchor), scalar("code"), scalar(u.Code),
			}})
		}
		add("unplaced", flow(un...))
	}
	return encode(&yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{m}})
}
