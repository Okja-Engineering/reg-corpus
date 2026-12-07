// extract --template (ADR 0023, decision 6; design 5): a skeleton for a
// record a person writes: the envelope, its ID from the first anchor and a
// number from 51 no record of its name holds, every key with the closed
// word lists as comments, the anchors' own texts as comments, no body
// field filled; a source that refuses is the corpus's state (exit 3).
package extract_test

import (
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func TestTemplate(t *testing.T) {
	root := fixture(t, nil)
	before := files(t, root)
	code, out, errOut := run(t, root, "--template", "1024-41-d", "1024-31-day")
	if code != 0 || errOut != "" {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	unchanged(t, root, before)
	for _, l := range []string{
		"id: RX-41-D-51", "rev: 1", "prompt_version: manual", "kind: obligation", "status: active",
		"title:", "modality:", "duty_holder:", "action:", "  summary:", "  cite:", "  text:", "trigger:",
		"deadline:", "  amount:", "  day_type:", "  anchor_event:", "  direction:", "  bound:", "  inclusive:",
		"contents: []", "conditions: []", "exceptions: []", "release_conditions: []", "verification:", "  level: fetched",
		"# 1024-41-d", "# 1024-31-day",
	} {
		if !hasLine(out, l) {
			t.Errorf("no line starting %q", l)
		}
	}
	for _, s := range []string{"(d) Denial of loan modification options.", "earliest_of | by_condition"} {
		if !strings.Contains(out, s) {
			t.Errorf("no %q", s)
		}
	}
	for _, e := range registry.EventValues() {
		if !strings.Contains(out, e.String()) {
			t.Errorf("no anchor event %s", e)
		}
	}
	for _, m := range registry.ModalityValues() {
		if !strings.Contains(out, m.String()) {
			t.Errorf("no modality %s", m)
		}
	}
	for _, l := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok && !strings.HasPrefix(k, "#") && !strings.HasPrefix(strings.TrimSpace(k), "#") {
			v, _, _ = strings.Cut(v, "#")
			switch v = strings.TrimSpace(v); {
			case v == "", v == "[]":
			case slicesContain([]string{"id", "rev", "prompt_version", "kind", "status", "  level"}, k):
			default:
				t.Errorf("a body field filled: %q", l)
			}
		}
	}
}

// TestTemplateNumbers: a person's record is numbered from 51, past every
// such number for its name in staging/, registry/records/ and
// registry/verify.log, so it reuses no ID; and its number says nothing of
// the proposals: the skeleton is the same bytes whatever staging/ holds
// below 51 (spec decision 22's blind phase).
func TestTemplateNumbers(t *testing.T) {
	proposal := func(id string) string {
		return strings.Replace(strings.Replace(goldens[goldenD+".yaml"], "id: "+goldenD, "id: "+id, 1), "prompt_version: manual", "prompt_version: extract-v1", 1)
	}
	skeleton := func(files map[string]string) string {
		t.Helper()
		code, out, errOut := run(t, fixture(t, files), "--template", "1024-41-d")
		if code != 0 {
			t.Fatalf("exit %d, %q", code, errOut)
		}
		return out
	}
	bare := skeleton(nil)
	if !hasLine(bare, "id: RX-41-D-51") {
		t.Fatalf("no id: RX-41-D-51 in %q", bare)
	}
	if got := skeleton(map[string]string{"staging/RX-41-D-02.yaml": proposal("RX-41-D-02"), "staging/RX-41-D-03.yaml": proposal("RX-41-D-03")}); got != bare {
		t.Error("the skeleton differs with two proposals staged for its name")
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"a person's staged record", map[string]string{"staging/RX-41-D-51.yaml": "x\n"}, "id: RX-41-D-52"},
		{"a registry record", map[string]string{"staging/RX-41-D-51.yaml": "x\n", "registry/records/RX-41-D-52.yaml": "x\n"}, "id: RX-41-D-53"},
		{"a verify.log line", map[string]string{"registry/verify.log": "RX-41-D-53, 1, , tester, 2026-11-21, proposal_review\n"}, "id: RX-41-D-54"},
		{"another name's", map[string]string{"staging/RX-41-G-51.yaml": "x\n"}, "id: RX-41-D-51"},
	} {
		if out := skeleton(tc.files); !hasLine(out, tc.want) {
			t.Errorf("%s: no %q", tc.name, tc.want)
		}
	}
}

func hasLine(out, prefix string) bool {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, prefix) {
			return true
		}
	}
	return false
}

func slicesContain(s []string, x string) bool {
	for _, y := range s {
		if y == x {
			return true
		}
	}
	return false
}

func TestTemplateRefuses(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		say  string
	}{
		{[]string{"1024-30-d"}, 1, "not an anchor of 1024.41"},
		{[]string{"1024-41-zz"}, 1, "1024-41-zz"},
		{[]string{"1024-41-d", "1024-41-zz"}, 1, "1024-41-zz"},
		{[]string{"1024-41-d", "1024-31-day"}, 3, "1024.31"}, // a source that refuses: the corpus's state
	} {
		files := map[string]string(nil)
		if tc.code == 3 {
			files = map[string]string{"sources/ecfr/title-12/1024.31/text.md": "changed\n"}
		}
		root := fixture(t, files)
		code, out, errOut := run(t, root, append([]string{"--template"}, tc.args...)...)
		if code != tc.code || out != "" || !strings.Contains(errOut, tc.say) {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", tc.args, code, out, errOut)
		}
	}
}
