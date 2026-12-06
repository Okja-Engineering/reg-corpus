// Tests for identifiers (design 3.2; F8; ADR 0020): record IDs, ID@rev
// references (decision 4), anchor IDs (form only; resolution is C6's) and
// prompt versions (R2a).
package registry_test

import (
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func TestParseID(t *testing.T) {
	for _, s := range []string{"RX-41-ACK-01", "RX-41-FACIAL-01", "RX-41-TEST-01", "RX-41-A1-B2-001", "RX-41-X-99", "RX-41-ACK-0001"} {
		if id, err := registry.ParseID(s); err != nil || string(id) != s {
			t.Errorf("ParseID(%q) = %q, %v", s, id, err)
		}
	}
	for _, s := range []string{
		"", "rx-41-ack-01", "RX-41-ack-01", "RX-41-ACK", "RX-41-ACK-1", "RX-42-ACK-01", "RX-41-ACK-01 ", " RX-41-ACK-01",
		"RX-41--01", "RX-41-1A-01", "RX-41-ACK-01@1", "RX-41-ACK--01", "RX-41-ACK-0１",
	} {
		if id, err := registry.ParseID(s); err == nil {
			t.Errorf("ParseID(%q) = %q, want an error", s, id)
		} else if s != "" && strings.Contains(err.Error(), s) {
			t.Errorf("ParseID(%q): error %q repeats it", s, err)
		}
	}
}

func TestParseRef(t *testing.T) {
	for s, want := range map[string]registry.Ref{
		"RX-41-ACK-01@1":  {ID: "RX-41-ACK-01", Rev: 1},
		"RX-41-ACK-01@12": {ID: "RX-41-ACK-01", Rev: 12},
	} {
		got, err := registry.ParseRef(s)
		if err != nil || got != want {
			t.Errorf("ParseRef(%q) = %+v, %v", s, got, err)
		}
		if got.String() != s {
			t.Errorf("%+v.String() = %q, want %q", got, got.String(), s)
		}
	}
	for _, s := range []string{
		"", "RX-41-ACK-01", "RX-41-ACK-01@", "RX-41-ACK-01@0", "RX-41-ACK-01@01", "RX-41-ACK-01@1@2",
		"RX-41-ACK-01@1 ", "RX-41-ACK-01@-1", "RX-41-ACK-01@+1", "rx-41-ack-01@1", "@1",
		"RX-41-ACK-01@99999999999999999999999",
	} {
		if r, err := registry.ParseRef(s); err == nil {
			t.Errorf("ParseRef(%q) = %+v, want an error", s, r)
		}
	}
}

func TestParseAnchorID(t *testing.T) {
	for _, s := range []string{
		"9999-99-a", "9999-99-a-1", "9999-99-a-interp-1-ii", "9999-99-some-term", "9999-99-B-2", "1-2-x",
	} {
		if a, err := registry.ParseAnchorID(s); err != nil || string(a) != s {
			t.Errorf("ParseAnchorID(%q) = %q, %v", s, a, err)
		}
	}
	for _, s := range []string{
		"", "9999.99(a)", "9999-99", "9999-99-a--1", " 9999-99-a", "9999-99-a ", "9999-99-é", "9999-99-a_1",
		"9999-99-", "-9999-99-a", "a-99-b", "9999-99-a.1", "9999-99-a\n", "９９９９-99-a", "9999-9a-b", "9a-99-b",
	} {
		if a, err := registry.ParseAnchorID(s); err == nil {
			t.Errorf("ParseAnchorID(%q) = %q, want an error", s, a)
		}
	}
}

func TestParsePromptVersion(t *testing.T) {
	for _, s := range []string{"manual", "extract-v1", "extract-v2", "extract-v10", "extract-v100"} {
		if v, err := registry.ParsePromptVersion(s); err != nil || string(v) != s {
			t.Errorf("ParsePromptVersion(%q) = %q, %v", s, v, err)
		}
	}
	for _, s := range []string{"", "extract-v0", "Extract-v1", "v1", "extract-v01", "manual ", "Manual", "extract-v", "extract-1"} {
		if v, err := registry.ParsePromptVersion(s); err == nil {
			t.Errorf("ParsePromptVersion(%q) = %q, want an error", s, v)
		}
	}
}
