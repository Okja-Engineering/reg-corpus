// Tests for BlindSample (stage 03; plan step 15, ADR 0022, decision 6;
// the cross-ruling from plan steps 16 and 19): the ceil(10%) of the
// proposal set's IDs with the lowest sha256 of the ID string, ascending by
// it, records written by hand (prompt_version: manual) left out of the set.
package registry_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func proposals(n int, prompt registry.PromptVersion) []*registry.Record {
	var out []*registry.Record
	for i := range n {
		r := staged(registry.ID(fmt.Sprintf("RX-41-TEST-%02d", i+1)), "Test proposal", nil)
		r.PromptVersion = prompt
		out = append(out, r)
	}
	return out
}

func sum(id registry.ID) string {
	h := sha256.Sum256([]byte(id))
	return hex.EncodeToString(h[:])
}

// TestBlindSampleSize: ceil(N/10) of N proposals, N the set's size.
func TestBlindSampleSize(t *testing.T) {
	for n, want := range map[int]int{0: 0, 1: 1, 10: 1, 11: 2, 20: 2, 21: 3} {
		s := registry.BlindSample(proposals(n, "extract-v1"))
		if s.SetSize != n || len(s.IDs) != want {
			t.Errorf("N = %d: set size %d, %d IDs; want %d, %d", n, s.SetSize, len(s.IDs), n, want)
		}
	}
}

// TestBlindSampleOrder: the IDs are the lowest by the sha256 of the ID
// string (UTF-8, no newline), ascending by it; input order and a repeated
// ID change nothing. RX-41-ACK-01's sha256 is pinned as stage 03 gives the
// command for it (printf %s RX-41-ACK-01 | shasum -a 256).
func TestBlindSampleOrder(t *testing.T) {
	if got := sum("RX-41-ACK-01"); got != "87eba7a77fff2998444b981897627fea47779325345618966f15e6e0318cafba" {
		t.Fatalf("sha256(RX-41-ACK-01) = %s", got)
	}
	rs := proposals(21, "extract-v1")
	var ids []registry.ID
	for _, r := range rs {
		ids = append(ids, r.ID)
	}
	slices.SortFunc(ids, func(a, b registry.ID) int {
		if sum(a) < sum(b) {
			return -1
		}
		return 1
	})
	want := ids[:3]
	got := registry.BlindSample(rs)
	if !slices.Equal(got.IDs, want) || got.SetSize != 21 {
		t.Errorf("sample %v of %d; want %v of 21", got.IDs, got.SetSize, want)
	}
	reversed := slices.Clone(rs)
	slices.Reverse(reversed)
	twice := append(slices.Clone(rs), rs[3], rs[0])
	for name, in := range map[string][]*registry.Record{"reversed": reversed, "with repeats": twice} {
		if s := registry.BlindSample(in); !slices.Equal(s.IDs, want) || s.SetSize != 21 {
			t.Errorf("%s: sample %v of %d; want %v of 21", name, s.IDs, s.SetSize, want)
		}
	}
	// Sample.Format writes it, once verify gives it a by and an on.
	got.By, got.On = "Test Person", "2026-12-06"
	if _, err := got.Format(); err != nil {
		t.Errorf("Format: %v", err)
	}
}

// TestBlindSampleSkipsNil: a nil record in the set is neither drawn nor
// counted.
func TestBlindSampleSkipsNil(t *testing.T) {
	rs := proposals(10, "extract-v1")
	want := registry.BlindSample(rs)
	s := registry.BlindSample(append(append([]*registry.Record{nil}, rs...), nil))
	if s.SetSize != 10 || !slices.Equal(s.IDs, want.IDs) {
		t.Errorf("sample %v of %d; want %v of 10", s.IDs, s.SetSize, want.IDs)
	}
}

// TestBlindSampleLeavesOutManualRecords: a record written by hand is never
// in the sample nor counted in the set, whatever its hash.
func TestBlindSampleLeavesOutManualRecords(t *testing.T) {
	model := proposals(10, "extract-v1")
	manual := proposals(30, "manual")[10:] // RX-41-TEST-11 to -30, written by hand
	s := registry.BlindSample(append(slices.Clone(manual), model...))
	if s.SetSize != 10 || len(s.IDs) != 1 {
		t.Fatalf("sample %v of %d; want 1 of 10", s.IDs, s.SetSize)
	}
	if want := registry.BlindSample(model); !slices.Equal(s.IDs, want.IDs) {
		t.Errorf("sample %v; want the model proposals' %v", s.IDs, want.IDs)
	}
}
