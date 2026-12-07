// extract --input (ADR 0023, decision 3; design 3.2, 13.1 #3): the user
// message for one unit, its bytes pinned by a golden, the same on a
// re-run; its schema part the spec's, kept in sync; a split paragraph's
// comment unit given that paragraph's whole subtree; and each refusal
// exiting 1 with stdout empty.
package extract_test

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

var updateMessage = flag.Bool("update-message", false, "rewrite testdata/input-1024-41-c-2-ii.txt")

// messageUnit has ancestors, cross-references and comments on it.
const messageUnit = "1024-41-c-2-ii"

func TestInputMessage(t *testing.T) {
	root := fixture(t, nil)
	code, out, errOut := run(t, root, "--input", messageUnit)
	if code != 0 || errOut != "" {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	golden := filepath.Join("testdata", "input-"+messageUnit+".txt")
	if *updateMessage {
		if err := os.WriteFile(golden, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if out != string(want) {
		t.Errorf("message differs from %s (go test -run TestInputMessage -update-message rewrites it)", golden)
	}
	if _, again, _ := run(t, root, "--input", messageUnit); again != out {
		t.Error("a re-run gives other bytes")
	}
	for _, h := range []string{
		"# Unit " + messageUnit + "\n", "# Context: ancestors\n", "# Context: cross-references\n",
		"# Context: comments on this unit\n", "## " + goldenB3 + ".yaml: an anchor rule, written by a person; never propose one\n",
		"## " + goldenD + ".yaml\n",
	} {
		if !strings.Contains(out, h) {
			t.Errorf("no %q", h)
		}
	}
}

// specSchema is docs/03-spec.md from "### L1 record" through the fence
// that closes the Anchor rules block.
func specSchema(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repo, "docs", "03-spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "### L1 record\n")
	j := strings.Index(s, "**Anchor rules:**\n```yaml\n")
	if i < 0 || j < i {
		t.Fatal("the spec has no L1 record heading or Anchor rules block")
	}
	k := strings.Index(s[j+len("**Anchor rules:**\n```yaml\n"):], "```\n")
	if k < 0 {
		t.Fatal("the Anchor rules block isn't closed")
	}
	return s[i : j+len("**Anchor rules:**\n```yaml\n")+k+len("```\n")]
}

func TestInputSchemaIsTheSpecs(t *testing.T) {
	_, out, _ := run(t, fixture(t, nil), "--input", "1024-41-a")
	want := "# Schema\n" + specSchema(t) + "\n# Golden records\n"
	if !strings.HasPrefix(out, want) {
		t.Error("the message's schema part is not the spec's L1 record through Anchor rules blocks")
	}
}

// section is the anchor IDs listed under header in a message.
func section(msg, header string) []string {
	_, rest, ok := strings.Cut(msg, header+"\n")
	if !ok {
		return nil
	}
	if i := strings.Index(rest, "\n# "); i >= 0 {
		rest = rest[:i]
	}
	var ids []string
	for _, block := range strings.Split(strings.TrimSpace(rest), "\n\n") {
		id, _, _ := strings.Cut(block, "\n")
		ids = append(ids, id)
	}
	return ids
}

func TestInputSplitParagraph(t *testing.T) {
	root := fixture(t, nil)
	code, out, _ := run(t, root, "--input", "1024-41-k-interp")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	l, err := units.NewLayout(ecfr.Corpus(root).Index())
	if err != nil {
		t.Fatal(err)
	}
	u, err := l.Unit("1024-41-k-interp")
	if err != nil {
		t.Fatal(err)
	}
	got := section(out, "# Context: the paragraph these comments interpret")
	if want := l.Interpreted(u); !slices.Equal(got, want) || len(want) < 10 {
		t.Errorf("interpreted paragraph lists %v, want %v", got, want)
	}
	if got := section(out, "# Unit 1024-41-k-interp"); !slices.Equal(got, u.Content) {
		t.Errorf("unit lists %v, want %v", got, u.Content)
	}
	if strings.Contains(out, "# Context: comments on this unit") {
		t.Error("a comment unit is given comments on it")
	}
}

func TestInputRefuses(t *testing.T) {
	badQuote := strings.Replace(goldens[goldenD+".yaml"], "a servicer shall state", "a servicer shall never state", 1)
	unitsBroken := "- unit: 1024-41-a\n  xrefs: []\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		rm    []string
		unit  string
		code  int
		say   string
	}{
		{name: "a unit not listed", unit: "1024-41-b-1", code: 3, say: "not a unit of"},
		{name: "units.yaml failing its invariants", files: map[string]string{units.UnitsPath: unitsBroken}, unit: "1024-41-a", code: 3, say: "U02"},
		{name: "units.yaml not in its schema", files: map[string]string{units.UnitsPath: "unit: x\n"}, unit: "1024-41-a", code: 3, say: "U05"},
		{name: "a golden with a bad quote", files: map[string]string{"stages/02-extract/golden/" + goldenD + ".yaml": badQuote}, unit: "1024-41-a", code: 3, say: "Q06"},
		{name: "a golden not manual", files: map[string]string{"stages/02-extract/golden/" + goldenD + ".yaml": strings.Replace(goldens[goldenD+".yaml"], "prompt_version: manual", "prompt_version: extract-v1", 1)}, unit: "1024-41-a", code: 3, say: "not manual"},
		{name: "a golden not at fetched", files: map[string]string{"stages/02-extract/golden/" + goldenD + ".yaml": strings.Replace(goldens[goldenD+".yaml"], "level: fetched", "level: text-verified", 1)}, unit: "1024-41-a", code: 3, say: "not at fetched"},
		{name: "a golden named for another ID", files: map[string]string{"stages/02-extract/golden/RX-41-D-02.yaml": goldens[goldenD+".yaml"]}, unit: "1024-41-a", code: 3, say: "not its file's name"},
		{name: "no golden", rm: []string{"stages/02-extract/golden/" + goldenD + ".yaml", "stages/02-extract/golden/" + goldenB3 + ".yaml"}, unit: "1024-41-a", code: 3, say: "no golden record"},
		{name: "a source that refuses", files: map[string]string{"sources/ecfr/title-12/1024.41/text.md": "changed\n"}, unit: "1024-41-a", code: 3, say: "1024.41"},
		{name: "not the corpus root", rm: []string{"sources"}, unit: "1024-41-a", code: 2, say: "not a corpus root"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t, tc.files)
			for _, p := range tc.rm {
				if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(p))); err != nil {
					t.Fatal(err)
				}
			}
			before := files(t, root)
			code, out, errOut := run(t, root, "--input", tc.unit)
			if code != tc.code || out != "" || !strings.Contains(errOut, tc.say) {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit %d, stdout empty, stderr saying %q", code, out, errOut, tc.code, tc.say)
			}
			unchanged(t, root, before)
		})
	}
}

func TestUsage(t *testing.T) {
	root := fixture(t, nil)
	for _, args := range [][]string{
		nil, {"--input"}, {"--input", "a", "b"}, {"--bogus"}, {"--template"},
		{"--stage", messageUnit}, {"--stage", messageUnit, "--attempt", "2", "--inputs", strings.Repeat("a", 64), "--model", "m", "--cli", "c", "--from", "f"},
		{"--stage", messageUnit, "--attempt", "1", "--inputs", "nothex", "--model", "m", "--cli", "c", "--from", "f"},
		{"--stage", messageUnit, "--attempt", "0", "--inputs", "", "--model", "m", "--cli", "c", "--from", "f"},
	} {
		if code, out, errOut := run(t, root, args...); code != 2 || out != "" || !strings.Contains(errOut, "usage: regcorpus extract") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, out, errOut)
		}
	}
	if code, out, _ := run(t, root, "-h"); code != 0 || !strings.HasPrefix(out, "usage: regcorpus extract") {
		t.Errorf("-h: exit %d, %q", code, out)
	}
}
