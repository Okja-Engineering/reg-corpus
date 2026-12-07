// Tests for `regcorpus show`'s handler (R8; plan step 15, ADR 0022) on the
// committed corpus, read in place and never written: it passes the source
// table to internal/lookup, whose tests cover what show prints and refuses.
package ecfr

import (
	"strings"
	"testing"
)

// TestShowOnTheCommittedCorpus: an ID no record will have is missing, exit
// 1, in either store (with --staging, whether the blind-sample gate or the
// missing file says so); nothing on stdout.
func TestShowOnTheCommittedCorpus(t *testing.T) {
	const id = "RX-41-NOSUCHRECORD-99"
	for _, tc := range []struct {
		args []string
		say  string
	}{
		{[]string{id}, "regcorpus show: no record " + id + " in registry/records/"},
		{[]string{"--staging", id}, "regcorpus show: "},
	} {
		var out, errw strings.Builder
		code := showMain(repoRoot, tc.args, &out, &errw)
		if code != 1 || out.String() != "" || !strings.HasPrefix(errw.String(), tc.say) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want 1, %q", tc.args, code, out.String(), errw.String(), tc.say)
		}
	}
}
