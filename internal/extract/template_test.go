// extract --template (ADR 0023, decision 6; design 5): a skeleton for a
// record a person writes: the envelope, its ID from the first anchor and
// the next number free in staging/, every key with the closed word lists
// as comments, the anchors' own texts as comments, no body field filled.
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
		"id: RX-41-D-02", "rev: 1", "prompt_version: manual", "kind: obligation", "status: active",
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
	} {
		root := fixture(t, nil)
		code, out, errOut := run(t, root, append([]string{"--template"}, tc.args...)...)
		if code != tc.code || out != "" || !strings.Contains(errOut, tc.say) {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", tc.args, code, out, errOut)
		}
	}
}
