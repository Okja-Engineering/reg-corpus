package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// quicknetChain is drand quicknet's chain hash (ADR 0019, "Seed string,
// provenance and beacon").
const quicknetChain = "52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971"

// relays is the two drand relays a round is read from (the chief of
// staff's Rounds 12 and 14), api.drand.sh first: beacon.json holds its
// bytes verbatim.
var relays = []string{"https://api.drand.sh", "https://drand.cloudflare.com"}

// client reads the relays.
var client = &http.Client{Timeout: 30 * time.Second}

// maxBeacon bounds a relay's response; a quicknet beacon is about 200
// bytes.
const maxBeacon = 1 << 16

// relayResponse is one relay's answer for a round: its URL and raw bytes.
type relayResponse struct {
	url  string
	body []byte
}

// fetchRound reads round r from every relay, at quicknet's v1 public round
// endpoint, and returns each raw response and the beacon (the chief of
// staff's Round 14). It refuses unless every relay answers 200 (too early
// is a 425), every response parses as a beacon (parseBeacon: exactly
// round, randomness and signature) naming round r, and every field is
// equal across the relays. Agreement is by parsed fields, not bytes: the
// relays order the fields differently (Round 15, F42). It never retries;
// a mismatch's refusal ends with differ, the caller's rule for what to do
// next, if any. A relay that can't be reached is an error (exit 2); a
// response that fails is a fault (exit 1).
func fetchRound(r uint64, differ string) ([]relayResponse, beaconFields, error) {
	var out []relayResponse
	var first beaconFields
	for i, base := range relays {
		u := fmt.Sprintf("%s/%s/public/%d", strings.TrimSuffix(base, "/"), quicknetChain, r)
		resp, err := client.Get(u)
		if err != nil {
			return nil, first, err
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxBeacon))
		resp.Body.Close()
		if err != nil {
			return nil, first, fmt.Errorf("%s: %v", u, err)
		}
		if resp.StatusCode != http.StatusOK {
			return nil, first, drawFault("%s: %s (%q); a round is fetched only after its time (quicknet: %d + (R-1)×%d s)", u, resp.Status, body, quicknetGenesis, quicknetPeriod)
		}
		bc, err := parseBeacon(body)
		if err != nil {
			return nil, first, drawFault("%s: %v", u, err)
		}
		if bc.Round != r {
			return nil, first, drawFault("%s: round %d; asked for %d", u, bc.Round, r)
		}
		if i == 0 {
			first = bc
		} else if bc != first {
			return nil, first, drawFault("the relays differ on round %d: %s says %+v, %s says %+v%s", r, out[0].url, first, u, bc, differ)
		}
		out = append(out, relayResponse{u, body})
	}
	return out, first, nil
}

// fetchCmd is draw -fetch (A4): it reads round.txt's round from the relays
// and writes the first relay's (api.drand.sh's) bytes verbatim to
// beacon.json, never over one already there; its output is both raw
// responses, which go on the PR. No beacon.json is written by hand. On a
// relay mismatch it refuses like any other fault; the retry is the person
// re-running it within 24 hours of R's time, after which the round is
// abandoned (ADR 0019, "Seed string, provenance and beacon"; stage 05).
func fetchCmd(dir string) (string, error) {
	r, err := readRound(dir)
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, filepath.FromSlash(beaconPath))
	if _, err := os.Lstat(p); !errors.Is(err, fs.ErrNotExist) {
		return "", drawFault("%s already exists: it is fetched once (ADR 0019)", beaconPath)
	}
	rule := fmt.Sprintf("; re-run draw -fetch within 24 hours of round %d's time (%s); after that, the round is abandoned (see stage 05)", r, roundTime(r).Format(time.RFC3339))
	resps, _, err := fetchRound(r, rule)
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	if _, err := f.Write(resps[0].body); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, rr := range resps {
		fmt.Fprintf(&b, "%s\n%s\n", rr.url, rr.body)
	}
	fmt.Fprintf(&b, "wrote %s (%s's bytes)\n", beaconPath, resps[0].url)
	return b.String(), nil
}

// dryCmd is draw -dry -round r0 (design §2.2, the dry run): it reads the
// lists under dir (readLists), reads past round r0 from the relays into
// memory, draws, and prints only "draw ok" and each type's counts, never
// an anchor or the seed string. It writes nothing.
func dryCmd(k *corpus, dir string, r0 uint64) (string, error) {
	lists, err := readLists(k, dir)
	if err != nil {
		return "", err
	}
	_, bc, err := fetchRound(r0, "")
	if err != nil {
		return "", err
	}
	td, _, err := drawSeeds(bc.Randomness, lists, k.c1able)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("draw ok\n")
	for i, d := range td {
		n := map[string]int{}
		for _, e := range d.Entries {
			n[e.Outcome]++
		}
		det := "C5"
		size := fmt.Sprintf("%d entries", len(lists[i]))
		if d.Type == wrongDate {
			det = "C1"
			c1 := 0
			for _, id := range lists[i] {
				if k.c1able(id) {
					c1++
				}
			}
			size += fmt.Sprintf(", %d C1-able", c1)
		}
		fmt.Fprintf(&b, "%s: %s; drawn %s %d, false %d; skipped %d\n", d.Type, size, det, n[det], n["false"], n["skipped"])
	}
	return b.String(), nil
}
