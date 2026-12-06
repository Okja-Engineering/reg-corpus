// Tests for the seed command's surface (plan step 10; ADR 0019): the
// operative listing the lists are drafted from, and its exit codes.
package main

import (
	"strings"
	"testing"
)

// TestOperativeListsEveryOperativeAnchor: a line per operative anchor of
// 1024.41 and its 41() comments, 163, in document order: its ID, cite,
// leaf flag, C1-able flag and fixed na why.
func TestOperativeListsEveryOperativeAnchor(t *testing.T) {
	k := testCorpus(t)
	var out, errw strings.Builder
	if code := runIn([]string{"operative"}, k, t.TempDir(), &out, &errw); code != 0 || errw.Len() != 0 {
		t.Fatalf("exit %d, %s", code, errw.String())
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 163 {
		t.Fatalf("%d lines; want 163", len(lines))
	}
	for i, l := range lines {
		if f := strings.Split(l, "\t"); len(f) != 5 || f[0] != k.anchors[i].ID || f[1] != cite(f[0]) {
			t.Errorf("line %d: %q", i+1, l)
		}
	}
	for _, want := range []string{
		"1024-41-a\t12 CFR 1024.41(a)\tleaf\t-\tnot_our_role",
		"1024-41-c-2-v-A-1\t12 CFR 1024.41(c)(2)(v)(A)(1)\tleaf\t",
		"1024-41-b-1-interp-4-i\tcomment 41(b)(1)-4.i\tleaf\t",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no line starting %q", want)
		}
	}
}

// TestUsage: no command, an unknown one, or extra arguments exit 2; lint
// with no selection.yaml to read exits 2, not 1.
func TestUsage(t *testing.T) {
	k := testCorpus(t)
	for _, args := range [][]string{nil, {"x"}, {"operative", "x"}, {"draw", "x"}, {"draw", "-y"}, {"draw", "-check", "-fetch"}, {"draw", "-dry"}, {"draw", "-round", "5"}, {"draw", "-check", "-dry", "-round", "5"}, {"draw", "-dry", "-round", "0"}, {"draw", "-dry", "-round", "x"}, {"lint", "x"}, {"lint"}} {
		var out, errw strings.Builder
		if code := runIn(args, k, t.TempDir(), &out, &errw); code != 2 || errw.Len() == 0 {
			t.Errorf("%v: exit %d, stderr %q; want 2", args, code, errw.String())
		}
	}
}
