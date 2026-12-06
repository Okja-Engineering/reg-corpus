// Tests for `seed draw -fetch` and `draw -dry` (plan step 10; ADR 0019,
// "Seed string, provenance and beacon"; design §2.2; the chief of staff's
// Rounds 12, 14 and 15):
// the round is read from two relays, here fakes, which must agree field
// by field; -fetch writes api.drand.sh's bytes verbatim, and -dry prints
// only the draw's shape. No test reaches a real relay.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// relay is a fake drand relay: path to status and body; every request's
// path is recorded.
type relay struct {
	mu    sync.Mutex
	serve map[string]struct {
		status int
		body   string
	}
	got []string
}

func (f *relay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.got = append(f.got, r.URL.Path)
	s, ok := f.serve[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(s.status)
	fmt.Fprint(w, s.body)
}

func (f *relay) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.got...)
}

// fakeRelays points relays at two fakes for the test, serving round r:
// the first as api.drand.sh orders a beacon's fields, the second as
// drand.cloudflare.com does (signature before randomness), each body
// edited by its edit, if any, and served with status.
func fakeRelays(t *testing.T, r uint64, tag string, status [2]int, edit [2]func(string) string) (api, cf *relay, bodies [2]string) {
	t.Helper()
	js, _ := beacon(r, tag)
	bc, err := parseBeacon([]byte(js))
	if err != nil {
		t.Fatal(err)
	}
	bodies = [2]string{js, fmt.Sprintf(`{"round":%d,"signature":"%s","randomness":"%s"}`, bc.Round, bc.Signature, bc.Randomness)}
	var fakes [2]*relay
	var urls []string
	for i := range fakes {
		body := bodies[i]
		if edit[i] != nil {
			body = edit[i](body)
		}
		bodies[i] = body
		fakes[i] = &relay{serve: map[string]struct {
			status int
			body   string
		}{fmt.Sprintf("/%s/public/%d", quicknetChain, r): {status[i], body}}}
		srv := httptest.NewServer(fakes[i])
		t.Cleanup(srv.Close)
		urls = append(urls, srv.URL)
	}
	old := relays
	relays = urls
	t.Cleanup(func() { relays = old })
	return fakes[0], fakes[1], bodies
}

var ok200 = [2]int{http.StatusOK, http.StatusOK}

// TestDrawFetch (Round 14): -fetch reads round.txt's round from both
// relays, at quicknet's v1 public round endpoint; with both answering that
// round with equal fields, in either key order, it writes api.drand.sh's
// bytes verbatim to beacon.json and prints both raw responses.
func TestDrawFetch(t *testing.T) {
	k := testCorpus(t)
	api, cf, bodies := fakeRelays(t, 1000, "a", ok200, [2]func(string) string{})
	dir := t.TempDir()
	write(t, dir, roundPath, "1000\n")
	code, stdout, stderr := drawIn(t, k, dir, "-fetch")
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d, %s", code, stderr)
	}
	body, cfBody := bodies[0], bodies[1]
	if got := read(t, dir, beaconPath); got != body {
		t.Errorf("beacon.json %q; want api.drand.sh's bytes, %q", got, body)
	}
	if strings.HasSuffix(body, "\n") {
		t.Fatal("the fake's body ends in a newline; api.drand.sh's doesn't")
	}
	if !strings.Contains(stdout, body) || !strings.Contains(stdout, cfBody) || !strings.Contains(stdout, "wrote "+beaconPath) {
		t.Errorf("stdout %q; want both raw responses and the file written", stdout)
	}
	want := "/" + quicknetChain + "/public/1000"
	if a, c := api.requests(), cf.requests(); len(a) != 1 || a[0] != want || len(c) != 1 || c[0] != want {
		t.Errorf("requests %v and %v; want one each of %s", a, c, want)
	}
	if r, _, err := readSeed(dir); err != nil || r != 1000 {
		t.Errorf("readSeed on what -fetch wrote: %d, %v", r, err)
	}
}

// TestDrawFetchRefuses (Round 14): -fetch refuses, writing nothing, on any
// relay error (too early is a 425), a relay that answers another round,
// any field that differs between the relays, a field more or less than
// round, randomness and signature, and a beacon.json already there.
func TestDrawFetchRefuses(t *testing.T) {
	k := testCorpus(t)
	sigFlip := func(s string) string {
		i := strings.Index(s, `"signature":"`) + len(`"signature":"`)
		return s[:i] + map[bool]string{true: "e", false: "f"}[s[i] == 'f'] + s[i+1:]
	}
	for _, tc := range []struct {
		name   string
		status [2]int
		edit   [2]func(string) string
		say    string
	}{
		{"too early at api.drand.sh", [2]int{http.StatusTooEarly, http.StatusOK}, [2]func(string) string{}, "425"},
		{"too early at cloudflare", [2]int{http.StatusOK, http.StatusTooEarly}, [2]func(string) string{}, "425"},
		{"a 500", [2]int{http.StatusOK, http.StatusInternalServerError}, [2]func(string) string{}, "500"},
		{"another round", ok200, [2]func(string) string{nil, func(s string) string { return strings.Replace(s, `"round":1000`, `"round":1001`, 1) }}, "round 1001"},
		{"randomness differs", ok200, [2]func(string) string{nil, func(string) string { js, _ := beacon(1000, "b"); return js }}, "differ"},
		{"a fourth field", ok200, [2]func(string) string{func(s string) string { return strings.Replace(s, "{", `{"previous_signature":"00",`, 1) }, nil}, "previous_signature"},
		{"not JSON", ok200, [2]func(string) string{nil, func(string) string { return "<html>busy</html>" }}, "JSON"},
		{"a randomness not the signature's sha256", ok200, [2]func(string) string{sigFlip, sigFlip}, "randomness"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeRelays(t, 1000, "a", tc.status, tc.edit)
			dir := t.TempDir()
			write(t, dir, roundPath, "1000\n")
			code, _, stderr := drawIn(t, k, dir, "-fetch")
			if code == 0 || !strings.Contains(stderr, tc.say) {
				t.Errorf("exit %d, %q; want a refusal naming %q", code, stderr, tc.say)
			}
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(beaconPath))); !os.IsNotExist(err) {
				t.Errorf("beacon.json written: %v", err)
			}
		})
	}
	api, _, _ := fakeRelays(t, 1000, "a", ok200, [2]func(string) string{})
	dir := t.TempDir()
	write(t, dir, roundPath, "1000\n")
	write(t, dir, beaconPath, "kept")
	if code, _, stderr := drawIn(t, k, dir, "-fetch"); code != 1 || !strings.Contains(stderr, "already exists") || read(t, dir, beaconPath) != "kept" || len(api.requests()) != 0 {
		t.Errorf("beacon.json there: exit %d, %s; want 1, nothing fetched or overwritten", code, stderr)
	}
	if code, _, stderr := drawIn(t, k, t.TempDir(), "-fetch"); code != 1 || !strings.Contains(stderr, roundPath) {
		t.Errorf("no round.txt: exit %d, %s", code, stderr)
	}
}

// TestDrawFetchMismatchNamesTheRule (ADR 0019, "Seed string, provenance
// and beacon"): -fetch doesn't retry a relay mismatch itself; its refusal
// tells the person to re-run it within 24 hours of R's time, after which
// the round is abandoned. -dry, on a past round, names no such rule.
func TestDrawFetchMismatchNamesTheRule(t *testing.T) {
	k := testCorpus(t)
	differ := [2]func(string) string{nil, func(string) string { js, _ := beacon(1000, "b"); return js }}
	fakeRelays(t, 1000, "a", ok200, differ)
	dir := t.TempDir()
	write(t, dir, roundPath, "1000\n")
	code, _, stderr := drawIn(t, k, dir, "-fetch")
	rule := "re-run draw -fetch within 24 hours of round 1000's time (" + roundTime(1000).Format(time.RFC3339) + "); after that, the round is abandoned (see stage 05)"
	if code != 1 || !strings.Contains(stderr, "differ") || !strings.Contains(stderr, rule) {
		t.Errorf("exit %d, %q; want 1 and the mismatch with %q", code, stderr, rule)
	}
	write(t, dir, eligiblePath, eligibleYAML(standardLists(t, k)))
	if code, _, stderr := drawIn(t, k, dir, "-dry", "-round", "1000"); code != 1 || !strings.Contains(stderr, "differ") || strings.Contains(stderr, "abandoned") {
		t.Errorf("-dry on a mismatch: exit %d, %q; want 1, the mismatch and no abandonment rule", code, stderr)
	}
}

// TestDrawDry (design §2.2, the dry run): -dry -round R0 reads a past
// round from both relays into memory, draws from the lists, writes
// nothing and prints only "draw ok" and each type's counts: no anchor and
// no seed string. Lists that break the no-fail condition are refused.
func TestDrawDry(t *testing.T) {
	k := testCorpus(t)
	lists := standardLists(t, k)
	_, _, bodies := fakeRelays(t, 1000, "a", ok200, [2]func(string) string{})
	dir := t.TempDir()
	write(t, dir, eligiblePath, eligibleYAML(lists))
	code, stdout, stderr := drawIn(t, k, dir, "-dry", "-round", "1000")
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d, %s", code, stderr)
	}
	want := "draw ok\n" +
		"missing_trigger: 8 entries; drawn C5 1, false 1; skipped 0\n" +
		"wrong_date_anchor: 8 entries, 4 C1-able; drawn C1 1, false 1; skipped 0\n" +
		"missing_exception: 8 entries; drawn C5 1, false 1; skipped 0\n" +
		"missing_interim_protection: 8 entries; drawn C5 1, false 1; skipped 0\n" +
		"too_narrow_scope: 8 entries; drawn C5 1, false 1; skipped 0\n"
	if stdout != want {
		t.Errorf("stdout %q; want %q", stdout, want)
	}
	bc, _ := parseBeacon([]byte(bodies[0]))
	if strings.Contains(stdout, "1024-") || strings.Contains(stdout, bc.Randomness) {
		t.Error("the dry run prints an anchor or the seed string")
	}
	ents, err := os.ReadDir(filepath.Join(dir, "eval", "seed"))
	if err != nil || len(ents) != 1 {
		t.Errorf("eval/seed holds %v, %v; want only eligible.yaml", ents, err)
	}
	related := [][]string{append(append([]string(nil), lists[0]...), lists[1][0]), lists[1], lists[2], lists[3], lists[4]}
	write(t, dir, eligiblePath, eligibleYAML(related))
	if code, _, stderr := drawIn(t, k, dir, "-dry", "-round", "1000"); code != 1 || !strings.Contains(stderr, "are related") {
		t.Errorf("related lists: exit %d, %s", code, stderr)
	}
}
