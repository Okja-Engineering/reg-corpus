// Tests for units.yaml's reader and the Layout (plan step 16; ADR 0023,
// decision 1), on the committed L0: the schema's problems at closed
// fields; what each form of unit resolves to; the invariants Check holds
// (U01 to U04), each failure on a list made for it; and a unit's context.
package units_test

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

// committed is the layout of the committed L0.
func committed(t *testing.T) *units.Layout {
	t.Helper()
	l, err := units.NewLayout(ecfr.Corpus(filepath.Join("..", "..")).Index())
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func problems(ps []units.Problem) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Field+": "+p.Code)
	}
	return out
}

func TestParseUnits(t *testing.T) {
	es, ps := units.ParseUnits([]byte("# a comment\n- unit: 1024-41-b # its paragraph\n  xrefs: [1024-41-c-1]\n- {unit: 1024-41-b-interp, xrefs: []}\n"))
	if ps != nil || len(es) != 2 || es[0].Unit != "1024-41-b" || !slices.Equal(es[0].Xrefs, []string{"1024-41-c-1"}) ||
		es[1].Unit != "1024-41-b-interp" || len(es[1].Xrefs) != 0 {
		t.Fatalf("ParseUnits = %+v, %v", es, ps)
	}
	for _, tc := range []struct {
		body string
		want []string
	}{
		{"", []string{"<document>: U05"}},
		{"- unit: [\n", []string{"<document>: U05"}},
		{"unit: 1024-41-b\n", []string{"<document>: U05"}},
		{"- unit: a\n  xrefs: []\n---\n- unit: b\n  xrefs: []\n", []string{"<document>: U05"}},
		{"- 1024-41-b\n", []string{"[0]: U05"}},
		{"- xrefs: []\n", []string{"[0].unit: U05"}},
		{"- unit: 1024-41-b\n", []string{"[0].xrefs: U05"}},
		{"- unit: [1024-41-b]\n  xrefs: []\n", []string{"[0].unit: U05"}},
		{"- unit: 1024-41-b\n  xrefs: 1024-41-c\n", []string{"[0].xrefs: U05"}},
		{"- unit: 1024-41-b\n  xrefs: [1024-41-c, [x]]\n", []string{"[0].xrefs[1]: U05"}},
		{"- unit: 1024-41-b\n  xrefs: []\n  note: x\n", []string{"[0]: U05"}},
		{"- unit: 1024-41-b\n  xrefs: []\n  unit: 1024-41-c\n", []string{"[0]: U05"}},
		{"- unit: &a 1024-41-b\n  xrefs: [*a]\n", []string{"[0].unit: U05", "[0].xrefs[0]: U05"}},
		{"- unit: ''\n  xrefs: []\n", []string{"[0].unit: U05"}},
	} {
		if _, ps := units.ParseUnits([]byte(tc.body)); !slices.Equal(problems(ps), tc.want) {
			t.Errorf("%q: %q, want %q", tc.body, problems(ps), tc.want)
		}
	}
}

// b2ii is every comment on 1024.41(b)(2)(ii), with its sub-items.
var b2ii = []string{"1024-41-b-2-ii-interp-1", "1024-41-b-2-ii-interp-2", "1024-41-b-2-ii-interp-2-i", "1024-41-b-2-ii-interp-2-ii",
	"1024-41-b-2-ii-interp-2-iii", "1024-41-b-2-ii-interp-2-iv", "1024-41-b-2-ii-interp-3"}

// Each form of unit resolves to its content, in document order; what
// isn't a unit says why.
func TestLayoutUnit(t *testing.T) {
	l := committed(t)
	for _, tc := range []struct {
		id, para string
		comment  bool
		content  []string
	}{
		{"1024-41-a", "", false, []string{"1024-41-a"}},
		{"1024-41-c-2-v", "", false, []string{"1024-41-c-2-v", "1024-41-c-2-v-A", "1024-41-c-2-v-A-1", "1024-41-c-2-v-A-2", "1024-41-c-2-v-A-3", "1024-41-c-2-v-B"}},
		{"1024-41-b-2-ii-interp", "1024-41-b-2-ii", true, b2ii},
		{"1024-41-b-1-interp-1", "1024-41-b-1", true, []string{"1024-41-b-1-interp-1", "1024-41-b-1-interp-1-i", "1024-41-b-1-interp-1-ii"}},
	} {
		u, err := l.Unit(tc.id)
		if err != nil {
			t.Errorf("Unit(%s): %v", tc.id, err)
			continue
		}
		if u.ID != tc.id || u.Comment != tc.comment || u.Paragraph != tc.para || !slices.Equal(u.Content, tc.content) {
			t.Errorf("Unit(%s) = %+v", tc.id, u)
		}
	}
	for _, tc := range []struct{ id, why string }{
		{"1024-41-zz", "names no anchor"},
		{"1024-30-a", "not of an inventoried section"},
		{"1024-41-c-3-i-A", "under an operative anchor"},
		{"1024-41-b-2-interp", "holds no anchor"},
		{"1024-41-zz-interp", "names no paragraph"},
		{"1024-41-b-1-interp-3-i", "under an operative anchor"},
		{"1024-41-interp", "names no paragraph"},
		{"", "names no anchor"},
	} {
		if _, err := l.Unit(tc.id); err == nil || !strings.Contains(err.Error(), tc.why) {
			t.Errorf("Unit(%q) = %v; want %q", tc.id, err, tc.why)
		}
	}
}

// The context of a regulation unit and of a comment unit (ADR 0023,
// decision 2).
func TestLayoutContext(t *testing.T) {
	l := committed(t)
	reg, _ := l.Unit("1024-41-c-2-v")
	if got := l.Ancestors(reg); !slices.Equal(got, []string{"1024-41-c", "1024-41-c-2"}) {
		t.Errorf("Ancestors(c-2-v) = %v", got)
	}
	if got := l.CommentsOn(reg); len(got) != 0 {
		t.Errorf("CommentsOn(c-2-v) = %v", got)
	}
	reg, _ = l.Unit("1024-41-b-2-ii")
	if got := l.CommentsOn(reg); !slices.Equal(got, b2ii) {
		t.Errorf("CommentsOn(b-2-ii) = %v", got)
	}
	com, _ := l.Unit("1024-41-k-interp")
	if got := l.Ancestors(com); len(got) != 0 {
		t.Errorf("Ancestors(k-interp) = %v", got)
	}
	got := l.Interpreted(com)
	if len(got) < 10 || got[0] != "1024-41-k" || !slices.Contains(got, "1024-41-k-5") || slices.ContainsFunc(got, func(id string) bool { return strings.Contains(id, "interp") }) {
		t.Errorf("Interpreted(k-interp) = %v", got)
	}
	com, _ = l.Unit("1024-41-b-2-i-interp-1")
	if got := l.Ancestors(com); !slices.Equal(got, []string{"1024-41-b", "1024-41-b-2"}) {
		t.Errorf("Ancestors(b-2-i-interp-1) = %v", got)
	}
	if got := l.Interpreted(com); !slices.Equal(got, []string{"1024-41-b-2-i", "1024-41-b-2-i-A", "1024-41-b-2-i-B"}) {
		t.Errorf("Interpreted(b-2-i-interp-1) = %v", got)
	}
	if n := l.Node("1024-41-b-2-i-A"); n == nil || !strings.HasPrefix(n.Text, "(A) ") {
		t.Errorf("Node(b-2-i-A) = %v", n)
	}
}

// cover is a list of entries that covers every operative anchor once:
// each top-level paragraph of 1024.41 a unit, and every comment heading
// that has a comment a group.
func cover(t *testing.T) []units.Entry {
	t.Helper()
	sec, com, err := ecfr.Corpus(filepath.Join("..", "..")).Index().Trees("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	var es []units.Entry
	for _, n := range sec.Children {
		es = append(es, units.Entry{Unit: anchors.ID("1024.41", n.Path)})
	}
	for _, h := range com.Children {
		if len(h.Children) > 0 {
			es = append(es, units.Entry{Unit: anchors.ID("1024.41", h.Path) + "-interp"})
		}
	}
	return es
}

func TestLayoutCheck(t *testing.T) {
	l := committed(t)
	es := cover(t)
	if ps := l.Check(es); ps != nil {
		t.Fatalf("the cover: %q", problems(ps))
	}
	at := func(id string) int {
		i := slices.IndexFunc(es, func(e units.Entry) bool { return e.Unit == id })
		if i < 0 {
			t.Fatalf("no entry %s", id)
		}
		return i
	}
	edit := func(f func(es []units.Entry) []units.Entry) []string {
		return problems(l.Check(f(slices.Clone(es))))
	}
	i := at("1024-41-a")
	for _, tc := range []struct {
		name string
		f    func(es []units.Entry) []units.Entry
		want []string
	}{
		{"an entry that doesn't resolve", func(es []units.Entry) []units.Entry { return append(es, units.Entry{Unit: "1024-41-zz"}) },
			[]string{"[" + itoa(len(es)) + "]: U01"}},
		{"a heading with no comment", func(es []units.Entry) []units.Entry { return append(es, units.Entry{Unit: "1024-41-b-2-interp"}) },
			[]string{"[" + itoa(len(es)) + "]: U01"}},
		{"an anchor in no unit", func(es []units.Entry) []units.Entry { return slices.Delete(es, i, i+1) },
			[]string{"1024-41-a: U02"}},
		{"an anchor in two units", func(es []units.Entry) []units.Entry { return append(es, units.Entry{Unit: "1024-41-a"}) },
			[]string{"1024-41-a: U03"}},
		{"a comment in two units", func(es []units.Entry) []units.Entry {
			return append(es, units.Entry{Unit: "1024-41-b-2-ii-interp-1"})
		}, []string{"1024-41-b-2-ii-interp-1: U03"}},
		{"an xref that names no anchor, and one in its own unit", func(es []units.Entry) []units.Entry {
			es[i].Xrefs = []string{"1024-30-d", "1024-41-zz", "1024-41-a", "1024-31-day"}
			return es
		}, []string{"[" + itoa(i) + "].xrefs[1]: U04", "[" + itoa(i) + "].xrefs[2]: U04"}},
	} {
		if got := edit(tc.f); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func itoa(i int) string { return strconv.Itoa(i) }
