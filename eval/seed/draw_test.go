// Tests for `seed draw [-check]` (plan step 10; ADR 0019, "Lists", "Seed
// string" and "Draw"; design §2.2): the pick rule, checked against the rule
// worked out here from the hashes; skips of overlapping anchors; the only
// failures; the validation of the lists, the round and the beacon; and
// that -check recomputes the committed selection byte for byte. Lists are
// drawn from the committed corpus, read in place; eval files go in
// t.TempDir().
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
)

// repoRoot is the corpus root, from this package's directory.
const repoRoot = "../.."

func testCorpus(t *testing.T) *corpus {
	t.Helper()
	k, err := loadCorpus(ecfr.Corpus(repoRoot))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func write(t *testing.T, dir, slash, s string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(slash))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, slash string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(slash)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// beacon is a quicknet response for round r whose randomness is sha256 of
// its signature's bytes, as drand's is: the signature made here from tag.
func beacon(r uint64, tag string) (json, randomness string) {
	a, b := sha256.Sum256([]byte(tag+"-1")), sha256.Sum256([]byte(tag+"-2"))
	sig := append(a[:], b[:16]...) // 48 bytes, a BLS G1 signature's size
	sum := sha256.Sum256(sig)
	randomness = hex.EncodeToString(sum[:])
	return fmt.Sprintf(`{"round":%d,"randomness":"%s","signature":"%s"}`, r, randomness, hex.EncodeToString(sig)), randomness
}

// eligibleYAML is lists as eligible.yaml holds them, each with a criterion
// comment above it.
func eligibleYAML(lists [][]string) string {
	var b strings.Builder
	for i, typ := range types {
		fmt.Fprintf(&b, "# %s: criterion\n%s:\n", typ, typ)
		for _, id := range lists[i] {
			fmt.Fprintf(&b, "  - %s\n", id)
		}
	}
	return b.String()
}

// Drand quicknet's genesis and period, worked out here from the chain's
// /info (ADR 0019, "Seed string"): round r is published at genesis +
// (r-1)×period, so round 1000 at round1000.
const (
	quicknetGenesisTest = 1692803367
	quicknetPeriodTest  = 3
	round1000           = quicknetGenesisTest + 999*quicknetPeriodTest
)

// commitAt commits everything in dir with committer (and author) time
// unix.
func commitAt(t *testing.T, dir, msg string, unix int64) {
	t.Helper()
	gitIn(t, dir, "add", "-A")
	cmd := exec.Command("git", "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "-m", msg)
	cmd.Dir = dir
	date := fmt.Sprintf("@%d +0000", unix)
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+date, "GIT_AUTHOR_DATE="+date)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
}

// seedRepo writes lists, round 1000 and its beacon made from tag into a
// new git repo, committed at unix, and returns it and the seed string.
func seedRepo(t *testing.T, lists [][]string, tag string, unix int64) (dir, seed string) {
	t.Helper()
	dir = t.TempDir()
	gitIn(t, dir, "init", "-q")
	write(t, dir, eligiblePath, eligibleYAML(lists))
	write(t, dir, roundPath, "1000\n")
	js, seed := beacon(1000, tag)
	write(t, dir, beaconPath, js)
	commitAt(t, dir, "seed files", unix)
	return dir, seed
}

// setUp is seedRepo with round.txt committed a minute before round 1000's
// time, as A3 fixes a round in the future.
func setUp(t *testing.T, lists [][]string, tag string) (dir, seed string) {
	t.Helper()
	return seedRepo(t, lists, tag, round1000-60)
}

// pool is n operative anchors outside the fixed na scope, pairwise
// unrelated and unrelated to skip, either all C1-able or none: leaves
// first, in document order.
func pool(t *testing.T, k *corpus, n int, c1 bool, skip ...string) []string {
	t.Helper()
	var out []string
	byLeaf := slices.Clone(k.anchors)
	slices.SortStableFunc(byLeaf, func(a, b lookup.Anchor) int {
		return map[bool]int{true: 0, false: 1}[k.leaf(a.ID)] - map[bool]int{true: 0, false: 1}[k.leaf(b.ID)]
	})
	for _, a := range byLeaf {
		id := a.ID
		if fixedWhy(id) != "" || k.c1able(id) != c1 || slices.ContainsFunc(append(out, skip...), func(o string) bool { return related(o, id) }) {
			continue
		}
		out = append(out, id)
		if len(out) == n {
			return out
		}
	}
	t.Fatalf("the corpus has fewer than %d such anchors (C1-able %t)", n, c1)
	return nil
}

// standardLists is five disjoint lists of 8 pairwise-unrelated anchors,
// wrong date anchor's 4 C1-able and 4 not, none related to skip.
func standardLists(t *testing.T, k *corpus, skip ...string) [][]string {
	t.Helper()
	c1 := pool(t, k, 4, true, skip...)
	rest := pool(t, k, 36, false, append(slices.Clone(c1), skip...)...)
	return [][]string{rest[0:8], append(slices.Clone(c1), rest[8:12]...), rest[12:20], rest[20:28], rest[28:36]}
}

func hexH(seed, id string) string {
	s := sha256.Sum256([]byte(seed + id))
	return hex.EncodeToString(s[:])
}

// expected works the draw out from the rule as ADR 0019 states it, apart
// from draw's code: types in order, entries by ascending hash; skip an
// entry related to one drawn; the detectable pick first (C1-able for wrong
// date anchor), then the lowest remaining. ok is false if the draw fails.
func expected(k *corpus, seed string, lists [][]string) (picks map[string]string, ok bool) {
	picks = map[string]string{}
	var drawn []string
	free := func(id string) bool {
		return !slices.ContainsFunc(drawn, func(d string) bool { return related(d, id) })
	}
	for i, typ := range types {
		es := slices.Clone(lists[i])
		slices.SortFunc(es, func(a, b string) int { return strings.Compare(hexH(seed, a), hexH(seed, b)) })
		det := slices.IndexFunc(es, func(id string) bool { return free(id) && (typ != "wrong_date_anchor" || k.c1able(id)) })
		if det < 0 {
			return nil, false
		}
		drawn = append(drawn, es[det])
		picks[es[det]] = typ + "/" + map[bool]string{true: "C1", false: "C5"}[typ == "wrong_date_anchor"]
		f := slices.IndexFunc(es, free)
		if f < 0 {
			return nil, false
		}
		drawn = append(drawn, es[f])
		picks[es[f]] = typ + "/false"
	}
	return picks, true
}

func drawIn(t *testing.T, k *corpus, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errw strings.Builder
	code := runIn(append([]string{"draw"}, args...), k, dir, &out, &errw)
	return code, out.String(), errw.String()
}

// checkSelection: the selection draw wrote holds exactly the picks the rule
// gives, ten seeds S01..S10 in document order, each type's entries in
// ascending hash with their outcomes, the round, the seed string and the
// four sources' sha256_text.
func checkSelection(t *testing.T, k *corpus, dir, seed string, lists [][]string) *selection {
	t.Helper()
	want, ok := expected(k, seed, lists)
	if !ok {
		t.Fatal("the rule says this draw fails")
	}
	s, err := readSelection(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Round != 1000 || s.SeedString != seed {
		t.Errorf("round %d, seed %q; want 1000, %q", s.Round, s.SeedString, seed)
	}
	var names []string
	for _, src := range s.DrawnAgainst {
		names = append(names, src.Name)
		if len(src.SHA256Text) != 64 {
			t.Errorf("drawn_against %s: %q", src.Name, src.SHA256Text)
		}
	}
	if !slices.Equal(names, []string{"1024.41", "supplement-i/41", "1024.30", "1024.31"}) {
		t.Errorf("drawn_against: %v", names)
	}
	got := map[string]string{}
	last := -1
	for i, sd := range s.Seeds {
		if sd.ID != fmt.Sprintf("S%02d", i+1) || k.at[sd.Anchor] <= last || sd.Cite != cite(sd.Anchor) {
			t.Errorf("seed %d: %+v; want S%02d, in document order, with its cite", i, sd, i+1)
		}
		last = k.at[sd.Anchor]
		got[sd.Anchor] = sd.Type + "/" + sd.CheckDetectable.String()
	}
	if len(s.Seeds) != 10 || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("picks %v; want %v", got, want)
	}
	if len(s.Draw) != 5 {
		t.Fatalf("%d types drawn", len(s.Draw))
	}
	for i, td := range s.Draw {
		if td.Type != types[i] || len(td.Entries) != len(lists[i]) {
			t.Errorf("type %d: %s, %d entries", i, td.Type, len(td.Entries))
		}
		for j, e := range td.Entries {
			if e.H != hexH(seed, e.Anchor) || j > 0 && td.Entries[j-1].H >= e.H {
				t.Errorf("%s entry %d: %+v not in ascending hash", td.Type, j, e)
			}
			o, picked := strings.CutPrefix(want[e.Anchor], types[i]+"/")
			if picked && e.Outcome != o || !picked && slices.Contains([]string{"C1", "C5", "false"}, e.Outcome) {
				t.Errorf("%s in %s: outcome %q; want %q", e.Anchor, td.Type, e.Outcome, want[e.Anchor])
			}
			if (types[i] == "wrong_date_anchor") != (e.C1Able != nil) || e.C1Able != nil && *e.C1Able != k.c1able(e.Anchor) {
				t.Errorf("%s entry %s: c1_able %v", td.Type, e.Anchor, e.C1Able)
			}
		}
	}
	return s
}

func typeOf(s *selection, anchor string) string {
	for _, sd := range s.Seeds {
		if sd.Anchor == anchor {
			return sd.Type
		}
	}
	return ""
}

// TestDrawPicksByTheRule: on disjoint lists of unrelated anchors, under
// several seed strings, the draw is the rule's; then -check passes, and
// fails on a selection edited by a byte; and a second draw refuses to
// overwrite the selection.
func TestDrawPicksByTheRule(t *testing.T) {
	k := testCorpus(t)
	lists := standardLists(t, k)
	for _, tag := range []string{"a", "b", "c", "d"} {
		dir, seed := setUp(t, lists, tag)
		code, stdout, stderr := drawIn(t, k, dir)
		if code != 0 || stderr != "" || !strings.Contains(stdout, selectionPath) {
			t.Fatalf("draw: exit %d, stdout %q, stderr %q", code, stdout, stderr)
		}
		checkSelection(t, k, dir, seed, lists)
		if code, _, stderr = drawIn(t, k, dir, "-check"); code != 0 {
			t.Errorf("draw -check: exit %d, %s", code, stderr)
		}
		committed := read(t, dir, selectionPath)
		if code, _, stderr = drawIn(t, k, dir); code != 1 || !strings.Contains(stderr, "already") || read(t, dir, selectionPath) != committed {
			t.Errorf("a second draw: exit %d, %s; want 1, nothing overwritten", code, stderr)
		}
		write(t, dir, selectionPath, strings.Replace(committed, "C5", "C1", 1))
		if code, _, stderr = drawIn(t, k, dir, "-check"); code != 1 || !strings.Contains(stderr, "differs") {
			t.Errorf("draw -check on an edited selection: exit %d, %s", code, stderr)
		}
	}
}

// picksOf is drawSeeds' picks as expected gives them: anchor to
// "<type>/<check_detectable>".
func picksOf(picks map[string]seed) map[string]string {
	got := map[string]string{}
	for a, p := range picks {
		got[a] = p.Type + "/" + p.CheckDetectable.String()
	}
	return got
}

// TestDrawSeedsSkipsOverlaps: readLists refuses related lists, so the skip
// rule never fires in a draw; it stays as a seatbelt, tested here on
// drawSeeds directly (the chief of staff's Round 14). Every list holds
// anchors related to others' (a paragraph and its children and comments,
// and each other list's entries), so entries are skipped; the picks are
// still the rule's, no two are related, and every skipped entry names a
// drawn anchor it overlaps.
func TestDrawSeedsSkipsOverlaps(t *testing.T) {
	k := testCorpus(t)
	family := []string{"1024-41-c-1", "1024-41-c-1-i", "1024-41-c-1-ii", "1024-41-b-2-i", "1024-41-b-2-i-A", "1024-41-b-2-i-B", "1024-41-b-2-i-interp-1"}
	base := standardLists(t, k, family...)
	lists := make([][]string, 5)
	for i := range lists {
		lists[i] = slices.Concat(base[i], family)
		if i > 0 {
			lists[i] = append(lists[i], base[i-1][:4]...)
		}
	}
	skips := 0
	for _, tag := range []string{"a", "b", "c", "d", "e", "f"} {
		_, seed := beacon(1000, tag)
		want, ok := expected(k, seed, lists)
		if !ok {
			continue
		}
		td, picks, err := drawSeeds(seed, lists, k.c1able)
		if err != nil {
			t.Fatalf("drawSeeds: %v", err)
		}
		if got := picksOf(picks); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("picks %v; want %v", got, want)
		}
		for a := range picks {
			for b := range picks {
				if a != b && related(a, b) {
					t.Errorf("seeds %s and %s are related", a, b)
				}
			}
		}
		for _, d := range td {
			for _, e := range d.Entries {
				if e.Outcome != "skipped" {
					continue
				}
				skips++
				other, _ := strings.CutPrefix(e.Reason, "overlaps ")
				if _, ok := picks[other]; !ok || !related(other, e.Anchor) {
					t.Errorf("%s skipped for %q", e.Anchor, e.Reason)
				}
			}
		}
	}
	if skips == 0 {
		t.Error("no entry was skipped; the lists overlap nothing")
	}
}

// TestDrawSeedsFails: drawSeeds' only failures (ADR 0019, "Failure"), a
// seatbelt readLists' no-fail condition keeps from firing, tested on
// drawSeeds directly (Round 14): a type with fewer than 2 surviving
// entries, and wrong date anchor with no surviving C1-able entry.
func TestDrawSeedsFails(t *testing.T) {
	k := testCorpus(t)
	same := pool(t, k, 6, true)
	lists := [][]string{same, same, same, same, same}
	_, seed := beacon(1000, "a")
	if _, _, err := drawSeeds(seed, lists, k.c1able); err == nil || !strings.Contains(err.Error(), "fewer than 2 surviving entries") {
		t.Errorf("five lists of the same six: %v", err)
	}

	// The C1-able leaves of wrong date anchor's list are all under the
	// first list's lowest-hash entry, an ancestor of each, so none
	// survives: search for a seed string under which it is lowest.
	var leaves []string
	var parent string
	for _, a := range k.anchors {
		var under []string
		for _, b := range k.subtree(a.ID)[1:] {
			if k.c1able(b) {
				under = append(under, b)
			}
		}
		if fixedWhy(a.ID) == "" && len(under) >= 3 {
			parent, leaves = a.ID, under[:3]
			break
		}
	}
	if parent == "" {
		t.Fatal("no operative anchor has 3 C1-able leaves under it")
	}
	first := append([]string{parent}, pool(t, k, 5, false, parent)...)
	wda := append(slices.Clone(leaves), pool(t, k, 3, false, append([]string{parent}, first...)...)...)
	others := pool(t, k, 24, false, append(slices.Clone(first), wda...)...)
	lists = [][]string{first, wda, others[0:8], others[8:16], others[16:24]}
	for n := 0; ; n++ {
		if n == 200 {
			t.Fatal("no seed string draws the ancestor first")
		}
		_, seed := beacon(1000, fmt.Sprint("search-", n))
		if slices.ContainsFunc(first[1:], func(id string) bool { return hexH(seed, id) < hexH(seed, parent) }) {
			continue
		}
		if _, _, err := drawSeeds(seed, lists, k.c1able); err == nil || !strings.Contains(err.Error(), "no surviving C1-able entry") {
			t.Errorf("wrong date anchor's C1-able entries all overlapped: %v", err)
		}
		break
	}
}

// TestDrawValidates: each fault of the lists, the round or the beacon is
// named, exit 1, and nothing is written.
func TestDrawValidates(t *testing.T) {
	k := testCorpus(t)
	good := standardLists(t, k, "1024-41-c-1", "1024-41-k")
	notOperative := "1024-41-b-2" // a heading-only lead-in
	if k.operative(notOperative) {
		t.Fatalf("%s is operative", notOperative)
	}
	edit := func(i int, f func([]string) []string) [][]string {
		l := slices.Clone(good)
		l[i] = f(slices.Clone(l[i]))
		return l
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		say   string
	}{
		{"a list of 5", map[string]string{eligiblePath: eligibleYAML(edit(0, func(l []string) []string { return l[:5] }))}, "missing_trigger: 5 IDs; want at least 6"},
		{"a repeat", map[string]string{eligiblePath: eligibleYAML(edit(2, func(l []string) []string { return append(l, l[0]) }))}, "listed twice"},
		{"no such anchor", map[string]string{eligiblePath: eligibleYAML(edit(3, func(l []string) []string { return append(l, "1024-41-zz") }))}, `"1024-41-zz" is no operative anchor`},
		{"not operative", map[string]string{eligiblePath: eligibleYAML(edit(3, func(l []string) []string { return append(l, notOperative) }))}, "is no operative anchor"},
		{"a cite-only anchor", map[string]string{eligiblePath: eligibleYAML(edit(3, func(l []string) []string { return append(l, "1024-31-day") }))}, "is no operative anchor"},
		{"(a)", map[string]string{eligiblePath: eligibleYAML(edit(4, func(l []string) []string { return append(l, "1024-41-a") }))}, "fixed na scope"},
		{"under (c)(2)(v)", map[string]string{eligiblePath: eligibleYAML(edit(4, func(l []string) []string { return append(l, "1024-41-c-2-v-A-1") }))}, "fixed na scope"},
		{"too few C1-able", map[string]string{eligiblePath: eligibleYAML(edit(1, func(l []string) []string { return l[2:] }))}, "2 C1-able"},
		// The no-fail condition (R10 F-T5): no two IDs related, in one list
		// or two, under the footprint rule (Round 15, F41).
		{"one anchor in two lists", map[string]string{eligiblePath: eligibleYAML(edit(3, func(l []string) []string { return append(l, good[0][0]) }))}, "are related"},
		{"a paragraph and its child, in two lists", map[string]string{eligiblePath: eligibleYAML(func() [][]string {
			l := edit(0, func(l []string) []string { return append(l, "1024-41-c-1") })
			l[4] = append(slices.Clone(l[4]), "1024-41-c-1-i")
			return l
		}())}, "1024-41-c-1 (missing_trigger, line 11) and 1024-41-c-1-i (too_narrow_scope, line 52) are related"},
		{"a comment and a child of the paragraph it glosses, in two lists", map[string]string{eligiblePath: eligibleYAML(func() [][]string {
			l := edit(0, func(l []string) []string { return append(l, "1024-41-c-1-i") })
			l[4] = append(slices.Clone(l[4]), "1024-41-c-1-interp-2")
			return l
		}())}, "1024-41-c-1-i (missing_trigger, line 11) and 1024-41-c-1-interp-2 (too_narrow_scope, line 52) are related"},
		{"a comment and a child of the paragraph it glosses, in one list", map[string]string{eligiblePath: eligibleYAML(edit(4, func(l []string) []string { return append(l, "1024-41-k-3", "1024-41-k-interp-1") }))}, "1024-41-k-3 (too_narrow_scope, line 51) and 1024-41-k-interp-1 (too_narrow_scope, line 52) are related"},
		{"keys out of order", map[string]string{eligiblePath: strings.Replace(eligibleYAML(good), "\nmissing_trigger:\n", "\nzz:\n", 1)}, "keys"},
		{"a mapping in a list", map[string]string{eligiblePath: strings.Replace(eligibleYAML(good), "  - "+good[0][0]+"\n", "  - {id: x}\n", 1)}, "not an anchor ID"},
		{"not YAML", map[string]string{eligiblePath: "a: [\n"}, eligiblePath},
		{"no round", map[string]string{roundPath: ""}, roundPath},
		{"a round with a leading zero", map[string]string{roundPath: "01000\n"}, roundPath},
		{"a round with no newline", map[string]string{roundPath: "1000"}, roundPath},
		{"another round's beacon", map[string]string{beaconPath: func() string { js, _ := beacon(1001, "a"); return js }()}, "round 1001"},
		{"a randomness not the signature's sha256", map[string]string{beaconPath: strings.Replace(func() string { js, _ := beacon(1000, "a"); return js }(), `"randomness":"`, `"randomness":"00`, 1)}, "randomness"},
		{"a signature not hex", map[string]string{beaconPath: `{"round":1000,"randomness":"` + strings.Repeat("a", 64) + `","signature":"zz"}`}, "signature"},
		{"not JSON", map[string]string{beaconPath: "<html>425 Too Early</html>"}, beaconPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, _ := setUp(t, good, "a")
			for p, s := range tc.files {
				write(t, dir, p, s)
			}
			code, stdout, stderr := drawIn(t, k, dir)
			if code != 1 || stdout != "" || !strings.Contains(stderr, tc.say) {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1 and %q", code, stdout, stderr, tc.say)
			}
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(selectionPath))); !os.IsNotExist(err) {
				t.Error("selection written")
			}
		})
	}
	dir, _ := setUp(t, good, "a")
	if err := os.Remove(filepath.Join(dir, filepath.FromSlash(beaconPath))); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := drawIn(t, k, dir); code != 1 || !strings.Contains(stderr, beaconPath) {
		t.Errorf("no beacon: exit %d, %s", code, stderr)
	}
	if code, _, stderr := drawIn(t, k, dir, "-check"); code != 1 || !bytes.Contains([]byte(stderr), []byte(beaconPath)) {
		t.Errorf("no beacon, -check: exit %d, %s", code, stderr)
	}
}

// TestDrawRefusesARoundFixedLate (the chief of staff's Round 8 ruling on
// D7): draw, and draw -check, refuse unless round R's published time is
// later than the committer time of the commit that adds round.txt, so the
// round was in the future when it was fixed; a round.txt no commit adds is
// refused too. Exit 1, nothing written.
func TestDrawRefusesARoundFixedLate(t *testing.T) {
	k := testCorpus(t)
	lists := standardLists(t, k)
	for _, tc := range []struct {
		name   string
		commit int64
		ok     bool
	}{
		{"a second before the round's time", round1000 - 1, true},
		{"at the round's time", round1000, false},
		{"an hour after it", round1000 + 3600, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, _ := seedRepo(t, lists, "a", tc.commit)
			code, stdout, stderr := drawIn(t, k, dir)
			_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(selectionPath)))
			switch {
			case tc.ok && (code != 0 || err != nil):
				t.Errorf("exit %d, %s; want 0 and a selection", code, stderr)
			case !tc.ok && (code != 1 || stdout != "" || !strings.Contains(stderr, "round 1000's time") || !strings.Contains(stderr, "is not later than") || !os.IsNotExist(err)):
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, nothing written, and the round's time named", code, stdout, stderr)
			}
		})
	}

	early, _ := seedRepo(t, lists, "a", round1000-1)
	if code, _, stderr := drawIn(t, k, early); code != 0 {
		t.Fatalf("draw: %s", stderr)
	}
	late, _ := seedRepo(t, lists, "a", round1000)
	write(t, late, selectionPath, read(t, early, selectionPath))
	if code, stdout, stderr := drawIn(t, k, late, "-check"); code != 1 || stdout != "" || !strings.Contains(stderr, "is not later than") {
		t.Errorf("-check, the round fixed late: exit %d, stdout %q, stderr %q; want 1", code, stdout, stderr)
	}
	if code, _, stderr := drawIn(t, k, early, "-check"); code != 0 {
		t.Errorf("-check, the round fixed in time: exit %d, %s", code, stderr)
	}

	for name, dir := range map[string]string{
		"no repo":   t.TempDir(),
		"untracked": func() string { d := t.TempDir(); gitIn(t, d, "init", "-q"); return d }(),
	} {
		write(t, dir, eligiblePath, eligibleYAML(lists))
		write(t, dir, roundPath, "1000\n")
		js, _ := beacon(1000, "a")
		write(t, dir, beaconPath, js)
		for _, args := range [][]string{nil, {"-check"}} {
			if code, _, stderr := drawIn(t, k, dir, args...); code != 1 || !strings.Contains(stderr, "no commit adds "+roundPath) {
				t.Errorf("%s, draw %v: exit %d, %s; want 1 and no commit adding %s", name, args, code, stderr, roundPath)
			}
		}
	}
}
