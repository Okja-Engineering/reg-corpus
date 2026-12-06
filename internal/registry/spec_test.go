// The spec-sync test (F16, as ruled: sets; design section 8, test 7): each
// closed enum equals, as a set, the list docs/03-spec.md gives for it, so a
// spec change to a list can't leave the code behind, nor the reverse; and
// LevelValues is in decision 2's order.
package registry_test

import (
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
	start := slices.Index(lines, "### L1 record")
	if start < 0 {
		t.Fatal(`no "### L1 record" heading in the spec`)
	}
	open := -1
	for i := start + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "```yaml" {
			open = i
			break
		}
	}
	if open < 0 {
		t.Fatal(`no YAML block after "### L1 record"`)
	}
	for i := open + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "```" {
			return lines[open+1 : i]
		}
	}
	t.Fatal(`the YAML block after "### L1 record" doesn't close`)
	return nil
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
