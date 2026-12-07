// The spec-sync test (F16, as ruled: sets; design section 8, test 7): each
// closed enum equals, as a set, the list docs/03-spec.md gives for it, so a
// spec change to a list can't leave the code behind, nor the reverse; and
// LevelValues is in decision 2's order.
package registry_test

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func specLines(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "03-spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(string(b), "\n")
}

// l1Block is the first fenced YAML block after "### L1 record".
func l1Block(t *testing.T, lines []string) []string {
	t.Helper()
	return yamlBlock(t, lines, "### L1 record")
}

// yamlBlock is the first fenced YAML block after the line heading.
func yamlBlock(t *testing.T, lines []string, heading string) []string {
	t.Helper()
	start := slices.Index(lines, heading)
	if start < 0 {
		t.Fatalf("no %q line in the spec", heading)
	}
	open := -1
	for i := start + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "```yaml" {
			open = i
			break
		}
	}
	if open < 0 {
		t.Fatalf("no YAML block after %q", heading)
	}
	for i := open + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "```" {
			return lines[open+1 : i]
		}
	}
	t.Fatalf("the YAML block after %q doesn't close", heading)
	return nil
}

var blockKey = regexp.MustCompile(`^([a-z_]+):`)

// topKeys is the keys of block's unindented, uncommented lines.
func topKeys(block []string) []string {
	var out []string
	for _, l := range block {
		if m := blockKey.FindStringSubmatch(l); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

// nestedKeys is the keys of the lines indented under block's line key:, a
// key commented out ("# day_type_cite:", kept so the block parses) among
// them.
func nestedKeys(t *testing.T, block []string, key string) []string {
	t.Helper()
	i := slices.IndexFunc(block, func(l string) bool { return strings.HasPrefix(l, key+":") })
	if i < 0 {
		t.Fatalf("no %s: line in the block", key)
	}
	var out []string
	for _, l := range block[i+1:] {
		if !strings.HasPrefix(l, " ") {
			break
		}
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "#"))
		if m := blockKey.FindStringSubmatch(l); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

// flowLine is the flow mapping's keys on the one line of block that starts,
// once trimmed, with prefix: its entry's keys, or a list's entries'.
func flowLine(t *testing.T, block []string, prefix string) []string {
	t.Helper()
	var found []string
	for _, l := range block {
		if strings.HasPrefix(strings.TrimSpace(l), prefix) {
			found = append(found, l)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the block has %d lines starting %q, want 1", len(found), prefix)
	}
	keys := flowKeys(found)[1]
	if len(keys) == 0 {
		t.Fatalf("the %q line has no flow mapping of keys", prefix)
	}
	return keys
}

// partAdds is what the block's "part adds" line writes in backticks: the
// key it adds to a simple deadline, and that key's own keys.
func partAdds(t *testing.T, block []string) (string, []string) {
	t.Helper()
	i := slices.IndexFunc(block, func(l string) bool { return strings.Contains(l, "part adds `") })
	if i < 0 {
		t.Fatal(`no "part adds" line in the L1 record block`)
	}
	m := backticked.FindStringSubmatch(block[i])
	key := topKeys([]string{m[1]})
	if len(key) != 1 {
		t.Fatalf("the part adds %q, want one key", m[1])
	}
	return key[0], flowKeys([]string{m[1]})[1]
}

// flowKeys is the keys at each depth of the flow mappings in the values of
// block's lines: depth 1 is an entry's keys, depth 2 a nested mapping's.
func flowKeys(block []string) map[int][]string {
	out := map[int][]string{}
	for _, l := range block {
		_, v, _ := strings.Cut(l, ": ")
		depth, word := 0, ""
		for _, r := range v {
			switch {
			case r == '{':
				depth++
			case r == '}':
				depth--
			case r >= 'a' && r <= 'z' || r == '_':
				word += string(r)
				continue
			case r == ':' && word != "" && !slices.Contains(out[depth], word):
				out[depth] = append(out[depth], word)
			}
			word = ""
		}
	}
	return out
}

// TestKeysMatchTheSpec: the keys the decoder reads equal, as sets, the
// keys the spec's blocks show (C5; round 2, item 2), for every object it
// reads: the L1 record block's top-level keys (the envelope and an
// obligation's), its verification's, its simple deadline's (the lines under
// deadline:), its compound's (the commented compound line), a part's (a
// simple deadline's, and what the "part adds" line adds), action's, and a
// cited field's (trigger's, and the part's when); the Anchor rules block's
// beside the envelope its bullet names, its effect's, its substitution's
// and its conditions' entries'; and an inventory entry's and sign-off's. A
// key added, renamed or dropped on one side shows.
func TestKeysMatchTheSpec(t *testing.T) {
	lines := specLines(t)
	code := registry.Keys()
	objects := slices.Sorted(maps.Keys(code))
	if want := []string{"anchor_rule", "cited", "compound", "entry", "envelope", "labeled", "obligation", "part",
		"signoff", "substitution", "term", "verification"}; !slices.Equal(objects, want) {
		t.Errorf("Keys() has objects %q, want %q", objects, want)
	}
	l1 := l1Block(t, lines)
	sameSet(t, "L1 record keys", topKeys(l1), append(slices.Clone(code["envelope"]), code["obligation"]...))
	sameSet(t, "verification keys", nestedKeys(t, l1, "verification"), code["verification"])
	term := nestedKeys(t, l1, "deadline")
	sameSet(t, "simple deadline keys", term, code["term"])
	sameSet(t, "compound deadline keys", flowLine(t, l1, "#   deadline:"), code["compound"])
	when, whenKeys := partAdds(t, l1)
	sameSet(t, "part keys", append(slices.Clone(term), when), code["part"])
	sameSet(t, "when keys", whenKeys, code["cited"])
	sameSet(t, "action keys", flowLine(t, l1, "action:"), code["labeled"])
	sameSet(t, "trigger keys", flowLine(t, l1, "trigger:"), code["cited"])

	ruleBlock := yamlBlock(t, lines, "**Anchor rules:**")
	sameSet(t, "effect keys", flowLine(t, ruleBlock, "effect:"), code["labeled"])
	sameSet(t, "substitution keys", flowLine(t, ruleBlock, "substitution:"), code["substitution"])
	sameSet(t, "anchor rule conditions keys", flowLine(t, ruleBlock, "conditions:"), code["cited"])
	rule := topKeys(ruleBlock)
	sameSet(t, "anchor rule keys", slices.DeleteFunc(rule, func(k string) bool { return slices.Contains(code["envelope"], k) }),
		code["anchor_rule"])
	i := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "- An anchor rule also carries the envelope") })
	if i < 0 {
		t.Fatal("no bullet naming an anchor rule's envelope")
	}
	var env []string
	for _, m := range backticked.FindAllStringSubmatch(lines[i], -1) {
		env = append(env, m[1])
	}
	sameSet(t, "envelope keys", env, code["envelope"])

	inv := flowKeys(yamlBlock(t, lines, "### Inventory"))
	sameSet(t, "inventory entry keys", inv[1], code["entry"])
	sameSet(t, "sign-off keys", inv[2], code["signoff"])
}

var parenthesized = regexp.MustCompile(`\([^)]*\)`)

// commentList is the words in the comment of the one line of block whose key
// is key: the text after "#", parenthesized groups deleted, split on "|"
// and ";", trimmed, empty tokens dropped.
func commentList(t *testing.T, block []string, key string) []string {
	t.Helper()
	var found []string
	for _, l := range block {
		if strings.HasPrefix(strings.TrimSpace(l), key+":") {
			found = append(found, l)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the L1 record block has %d %q lines, want 1", len(found), key+":")
	}
	_, comment, ok := strings.Cut(found[0], "#")
	if !ok {
		t.Fatalf("the %q line has no comment", key+":")
	}
	return tokens(parenthesized.ReplaceAllString(comment, ""), "|;")
}

func tokens(s, seps string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(seps, r) }) {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// combineList is the words after "combine:" up to the next "," on the
// block's commented compound line.
func combineList(t *testing.T, block []string) []string {
	t.Helper()
	var found []string
	for _, l := range block {
		if strings.HasPrefix(strings.TrimSpace(l), "#") && strings.Contains(l, "combine:") {
			found = append(found, l)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the L1 record block has %d commented combine: lines, want 1", len(found))
	}
	_, rest, _ := strings.Cut(found[0], "combine:")
	words, _, ok := strings.Cut(rest, ",")
	if !ok {
		t.Fatal(`the combine: line has no "," after its words`)
	}
	return tokens(words, "|")
}

var backticked = regexp.MustCompile("`([^`]*)`")

// eventList is the backticked word of each "- " bullet after the "**Anchor
// events" line, up to the first blank line.
func eventList(t *testing.T, lines []string) []string {
	t.Helper()
	start := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "**Anchor events") })
	if start < 0 {
		t.Fatal(`no "**Anchor events" line in the spec`)
	}
	var out []string
	for _, l := range lines[start+1:] {
		if strings.TrimSpace(l) == "" {
			break
		}
		if !strings.HasPrefix(l, "- ") {
			t.Fatalf("the anchor events list has a line that isn't a bullet: %q", l)
		}
		m := backticked.FindStringSubmatch(l)
		if m == nil {
			t.Fatalf("the anchor events bullet %q has no backticked word", l)
		}
		out = append(out, m[1])
	}
	if len(out) == 0 {
		t.Fatal("the anchor events list is empty")
	}
	return out
}

func words[E interface{ String() string }](vals []E) []string {
	out := make([]string, len(vals))
	for i, v := range vals {
		out[i] = v.String()
	}
	return out
}

func sameSet(t *testing.T, name string, spec, code []string) {
	t.Helper()
	s, c := slices.Clone(spec), slices.Clone(code)
	slices.Sort(s)
	slices.Sort(c)
	if !slices.Equal(s, c) {
		t.Errorf("%s: the spec lists %q, the code %q", name, spec, code)
	}
}

func TestEnumsMatchTheSpec(t *testing.T) {
	lines := specLines(t)
	block := l1Block(t, lines)
	sameSet(t, "kind", commentList(t, block, "kind"), words(registry.KindValues()))
	sameSet(t, "status", commentList(t, block, "status"), words(registry.StatusValues()))
	sameSet(t, "modality", commentList(t, block, "modality"), words(registry.ModalityValues()))
	sameSet(t, "day_type", commentList(t, block, "day_type"), words(registry.DayTypeValues()))
	sameSet(t, "direction", commentList(t, block, "direction"), words(registry.DirectionValues()))
	sameSet(t, "bound", commentList(t, block, "bound"), words(registry.BoundValues()))
	sameSet(t, "level", commentList(t, block, "level"), words(registry.LevelValues()))
	sameSet(t, "method", commentList(t, block, "method"), words(registry.MethodValues()))
	sameSet(t, "combine", combineList(t, block), words(registry.CombineValues()))
	sameSet(t, "anchor_event", eventList(t, lines), words(registry.EventValues()))
}

// placeholders fill the spec block's <...> forms with values of the schema's
// forms; the words are placeholders no regulation contains.
var placeholders = strings.NewReplacer(
	`"<verbatim>"`, `"alpha bravo charlie delta"`,
	"<anchor>", "9999-99-a-1",
	"<label>", "test label",
	"<name>", "Test Person",
	"<YYYY-MM-DD>", "2026-12-01",
	"<node sha256>", h64,
)

// TestTheSpecBlockParses: the spec's "L1 record" block, its placeholders
// filled, is a record ParseRecord accepts, so the spec's canonical example
// doesn't contradict decision 20 (C6 in round 1's worklist).
func TestTheSpecBlockParses(t *testing.T) {
	src := placeholders.Replace(strings.Join(l1Block(t, specLines(t)), "\n") + "\n")
	for _, l := range strings.Split(src, "\n") {
		code, _, _ := strings.Cut(l, "#") // a comment's <N> or <deadline> is prose
		if m := regexp.MustCompile(`<[^>\s]+>`).FindString(code); m != "" {
			t.Fatalf("the block has a placeholder this test doesn't fill: %s", m)
		}
	}
	if _, err := registry.ParseRecord([]byte(src)); err != nil {
		t.Errorf("ParseRecord refuses the spec's block: %v\n%s", err, src)
	}
}

// TestLevelOrderIsDecisionTwos: in decision 2's row, the first backticked
// occurrence of each level word comes in LevelValues' order.
func TestLevelOrderIsDecisionTwos(t *testing.T) {
	row := ""
	for _, l := range specLines(t) {
		if strings.HasPrefix(l, "| 2 |") {
			row = l
			break
		}
	}
	if row == "" {
		t.Fatal("no decision 2 row in the spec")
	}
	lv := words(registry.LevelValues())
	if len(lv) == 0 {
		t.Fatal("LevelValues is empty")
	}
	first := map[string]int{}
	for _, m := range backticked.FindAllStringSubmatchIndex(row, -1) {
		w := row[m[2]:m[3]]
		if _, seen := first[w]; !seen {
			first[w] = m[0]
		}
	}
	order := slices.Clone(lv)
	for _, w := range lv {
		if _, ok := first[w]; !ok {
			t.Fatalf("decision 2's row doesn't name `%s`", w)
		}
	}
	slices.SortFunc(order, func(a, b string) int { return first[a] - first[b] })
	if !slices.Equal(order, lv) {
		t.Errorf("decision 2 orders the levels %q, LevelValues %q", order, lv)
	}
}
