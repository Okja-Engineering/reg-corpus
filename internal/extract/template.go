package extract

import (
	"fmt"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// words is an enum's words, "a | b | c".
func words[E fmt.Stringer](vs []E) string {
	var out []string
	for _, v := range vs {
		out = append(out, v.String())
	}
	return strings.Join(out, " | ")
}

// template prints a skeleton for a record a person writes (Main's usage).
func (c *cmd) template(anchors []string) int {
	lines, err := c.skeleton(anchors)
	if err != nil {
		return c.fail(err)
	}
	for _, l := range lines {
		fmt.Fprint(c.stdout, l)
	}
	return 0
}

// skeleton is the template's lines, or why there are none: an anchor that
// names none, or a first anchor not of 1024.41 or its comments.
func (c *cmd) skeleton(anchors []string) ([]string, error) {
	corp := c.corpus(c.root)
	if err := l0.CorpusRoot(c.root, corp.Dir, "regcorpus extract"); err != nil {
		return nil, err
	}
	name, err := NameFor(anchors[0])
	if err != nil {
		return nil, refused("%v; a record's ID is named for its action's anchor", err)
	}
	ix := corp.Index()
	texts := make([]string, len(anchors))
	for i, a := range anchors {
		r, err := ix.Resolve(a)
		if err != nil {
			return nil, err
		}
		texts[i] = r.Node.Text
	}
	// A person's record is numbered from handFrom, past every such number
	// its name has in staging/, registry/records/ or verify.log: only a
	// person's records hold those numbers (--stage numbers below), so the
	// number counts no proposal, and no ID is reused.
	staged, err := stagedIDs(c.root)
	if err != nil {
		return nil, err
	}
	reg, err := registryIDs(c.root)
	if err != nil {
		return nil, err
	}
	n := handFrom
	for _, id := range append(staged, reg...) {
		if nm, k := nameOf(id); nm == name && k >= n {
			n = k + 1
		}
	}
	id := fmt.Sprintf("RX-41-%s-%02d", name, n)
	row := func(key, note string) string {
		if note == "" {
			return key + "\n"
		}
		return fmt.Sprintf("%-36s# %s\n", key, note)
	}
	out := []string{
		"# A skeleton from regcorpus extract --template (ADR 0023) for a record a person\n",
		"# writes. Fill the body from the anchors' text below; leave out what it doesn't set.\n",
		row("id: "+id, ""), row("rev: 1", ""), row("prompt_version: manual", ""),
		row("kind: obligation", "or anchor_rule: the spec's \"Anchor rules\" block"),
		row("status: active", ""), row("title:", "a label"),
		row("modality:", words(registry.ModalityValues())),
		row("duty_holder:", "a label"),
		row("action:", ""), row("  summary:", "a label"), row("  cite:", "an anchor ID, or a list of them"), row("  text:", "verbatim"),
		row("trigger:", "optional"), row("  cite:", ""), row("  text:", ""),
		row("deadline:", "optional: leave it out when the text sets no time"),
		row("  amount:", ""),
		row("  day_type:", words(registry.DayTypeValues())),
		row("  day_type_cite:", "a calendar deadline's only, and required there: 1024-31-day"),
		row("  anchor_event:", words(registry.EventValues())),
		row("  direction:", words(registry.DirectionValues())),
		row("  bound:", words(registry.BoundValues())),
		row("  inclusive:", "true | false"),
		row("  cite:", ""), row("  text:", ""),
		"# a compound deadline instead: { combine: " + words(registry.CombineValues()) + ", parts: [<deadline>, ...], cite, text };\n",
		"# each by_condition part adds when: { cite, text }\n",
		row("contents: []", "a notice's required contents, each { cite, text }"),
		row("conditions: []", "each { cite, text }"),
		row("exceptions: []", "each { cite, text }"),
		row("release_conditions: []", "a prohibition's only: each { cite, text }"),
		row("verification:", ""), row("  level: fetched", ""),
		"#\n", "# The anchors' own text:\n",
	}
	for i, a := range anchors {
		out = append(out, "# "+a+"\n", "# "+texts[i]+"\n")
	}
	return out, nil
}
