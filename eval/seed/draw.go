package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// The seed files, by slash path from the repo root (design §2.2).
const (
	eligiblePath   = "eval/seed/eligible.yaml"
	roundPath      = "eval/seed/round.txt"
	beaconPath     = "eval/seed/beacon.json"
	provenancePath = "eval/seed/provenance.yaml"
	selectionPath  = "eval/seed/selection.yaml"
)

// types is the spec's seed types, in the spec's order ("Evaluation (R7)",
// "Seeds"): the keys of eligible.yaml, in this order, and the order the
// draw takes them in.
var types = []string{"missing_trigger", "wrong_date_anchor", "missing_exception", "missing_interim_protection", "too_narrow_scope"}

// wrongDate is the one type whose detectable pick is C1.
const wrongDate = "wrong_date_anchor"

// minList and minC1 are a list's least size, and the least number of
// C1-able IDs wrong date anchor's list holds (ADR 0019, "Lists").
const (
	minList = 6
	minC1   = 3
)

// detectable is key.yaml's and selection.yaml's check_detectable: "C1",
// "C5", or "" for false, which YAML writes as the boolean false (spec
// "Evaluation (R7)": `check_detectable: C1 | C5 | false`).
type detectable string

func (d detectable) String() string {
	if d == "" {
		return "false"
	}
	return string(d)
}

func (d detectable) MarshalYAML() (any, error) {
	if d == "" {
		return false, nil
	}
	return string(d), nil
}

func (d *detectable) UnmarshalYAML(n *yaml.Node) error {
	switch {
	case n.Kind == yaml.ScalarNode && n.Tag == "!!bool" && n.Value == "false":
		*d = ""
	case n.Kind == yaml.ScalarNode && n.Tag == "!!str" && (n.Value == "C1" || n.Value == "C5"):
		*d = detectable(n.Value)
	default:
		return fmt.Errorf("line %d: check_detectable is C1, C5 or false, not %q", n.Line, n.Value)
	}
	return nil
}

// selection is selection.yaml: the round, the seed string, the four
// sources' sha256_text the draw was drawn against, the ten seeds, and
// every type's entries in the order drawn, each with its outcome.
type selection struct {
	Round        uint64     `yaml:"round"`
	SeedString   string     `yaml:"seed_string"`
	DrawnAgainst []source   `yaml:"drawn_against"`
	Seeds        []seed     `yaml:"seeds"`
	Draw         []typeDraw `yaml:"draw"`
}

type source struct {
	Name       string `yaml:"name"`
	SHA256Text string `yaml:"sha256_text"`
	metaPath   string // its meta.yaml, by slash path; not written
}

// seed is one drawn seed: S01..S10 in its anchor's document order.
type seed struct {
	ID              string     `yaml:"id"`
	Type            string     `yaml:"type"`
	Anchor          string     `yaml:"anchor"`
	Cite            string     `yaml:"cite"`
	CheckDetectable detectable `yaml:"check_detectable"`
}

// typeDraw is one type's list in ascending hash.
type typeDraw struct {
	Type    string  `yaml:"type"`
	Entries []entry `yaml:"entries"`
}

// entry is one listed anchor as drawn: its hash; for wrong date anchor,
// whether it is C1-able; its outcome: C1, C5 or false if picked, skipped
// if it overlaps a drawn anchor (the reason names it), else not drawn.
type entry struct {
	Anchor  string `yaml:"anchor"`
	H       string `yaml:"h"`
	C1Able  *bool  `yaml:"c1_able,omitempty"`
	Outcome string `yaml:"outcome"`
	Reason  string `yaml:"reason,omitempty"`
}

// header opens selection.yaml.
const header = "# The eval's seed draw (plan step 10; ADR 0019), written once by\n# `go run ./eval/seed draw`. Never edit it: `draw -check` recomputes it byte for byte.\n"

// h is sha256 of the seed string's bytes, then the anchor ID's, nothing
// between (ADR 0019, "Draw"), in lowercase hex, which sorts as the 32-byte
// value does.
func h(seedString, id string) string {
	s := sha256.Sum256([]byte(seedString + id))
	return hex.EncodeToString(s[:])
}

// errDraw is a fault of the seed files or a failed draw: exit 1.
type errDraw struct{ msgs []string }

func (e *errDraw) Error() string { return strings.Join(e.msgs, "\n") }

func drawFault(format string, a ...any) error { return &errDraw{[]string{fmt.Sprintf(format, a...)}} }

// readFile reads the file at slash path p under dir.
func readFile(dir, p string) ([]byte, error) {
	return os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
}

// readLists reads eligible.yaml: a mapping whose keys are the five types
// in order, each a sequence of anchor IDs, and checks the lists against k
// (ADR 0019, "Lists"): every ID operative, outside the fixed na scope and
// listed once in its list; at least 6 a list; at least 3 of wrong date
// anchor's C1-able; and no two IDs related, in one list or two. That is
// the condition under which no draw from them can skip or fail (the chief
// of staff's Round 10, F-T5), so it is checked here, before any round.
// Every fault is named.
func readLists(k *corpus, dir string) ([][]string, error) {
	b, err := readFile(dir, eligiblePath)
	if err != nil {
		return nil, drawFault("%v", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, drawFault("%s: %v", eligiblePath, err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, drawFault("%s: not a mapping of the five types to lists", eligiblePath)
	}
	m := doc.Content[0]
	var keys []string
	for i := 0; i < len(m.Content); i += 2 {
		keys = append(keys, m.Content[i].Value)
	}
	if !slices.Equal(keys, types) {
		return nil, drawFault("%s: keys %v; want exactly %v, in that order", eligiblePath, keys, types)
	}
	var faults []string
	fault := func(format string, a ...any) {
		faults = append(faults, fmt.Sprintf("%s: ", eligiblePath)+fmt.Sprintf(format, a...))
	}
	lists := make([][]string, len(types))
	type listed struct {
		typ, id string
		line    int
	}
	var all []listed
	for i, typ := range types {
		v := m.Content[2*i+1]
		if v.Kind != yaml.SequenceNode {
			fault("%s (line %d): not a list", typ, v.Line)
			continue
		}
		seen := map[string]bool{}
		c1 := 0
		for _, n := range v.Content {
			if n.Kind != yaml.ScalarNode || n.Tag != "!!str" {
				fault("%s, line %d: not an anchor ID", typ, n.Line)
				continue
			}
			id := n.Value
			for _, o := range all {
				if related(o.id, id) && !(o.typ == typ && o.id == id) {
					fault("%s (%s, line %d) and %s (%s, line %d) are related: the paragraphs they cover (a comment's is the one it glosses) are the same, or one is under the other", o.id, o.typ, o.line, id, typ, n.Line)
				}
			}
			all = append(all, listed{typ, id, n.Line})
			switch {
			case seen[id]:
				fault("%s, line %d: %s listed twice", typ, n.Line, id)
			case !k.operative(id):
				fault("%s, line %d: %q is no operative anchor of 1024.41 or its 41() comments", typ, n.Line, id)
			case fixedWhy(id) != "":
				fault("%s, line %d: %s is in the fixed na scope ((a), (c)(2)(v) and its subtree, (j), and comments on them)", typ, n.Line, id)
			}
			seen[id] = true
			lists[i] = append(lists[i], id)
			if typ == wrongDate && k.operative(id) && k.c1able(id) {
				c1++
			}
		}
		if len(lists[i]) < minList {
			fault("%s: %d IDs; want at least %d", typ, len(lists[i]), minList)
		}
		if typ == wrongDate && c1 < minC1 {
			fault("%s: %d C1-able IDs (a leaf whose own text has a P1 or P2 match); want at least %d", typ, c1, minC1)
		}
	}
	if faults != nil {
		return nil, &errDraw{faults}
	}
	return lists, nil
}

var roundForm = regexp.MustCompile(`^[1-9][0-9]*\n$`)

// readRound reads round.txt under dir: one round number, in decimal, and a
// newline.
func readRound(dir string) (uint64, error) {
	rb, err := readFile(dir, roundPath)
	if err != nil {
		return 0, drawFault("%v", err)
	}
	if !roundForm.Match(rb) {
		return 0, drawFault("%s: %q; want one round number, in decimal, and a newline", roundPath, rb)
	}
	r, err := strconv.ParseUint(strings.TrimSuffix(string(rb), "\n"), 10, 64)
	if err != nil {
		return 0, drawFault("%s: %v", roundPath, err)
	}
	return r, nil
}

// readSeed reads round.txt and beacon.json, which must be that round's
// beacon (parseBeacon). It returns the round and the seed string, the
// beacon's randomness (ADR 0019, "Seed string, provenance and beacon").
func readSeed(dir string) (uint64, string, error) {
	r, err := readRound(dir)
	if err != nil {
		return 0, "", err
	}
	bb, err := readFile(dir, beaconPath)
	if err != nil {
		return 0, "", drawFault("%v", err)
	}
	bc, err := parseBeacon(bb)
	if err != nil {
		return 0, "", drawFault("%s: %v", beaconPath, err)
	}
	if bc.Round != r {
		return 0, "", drawFault("%s: round %d; %s fixes %d", beaconPath, bc.Round, roundPath, r)
	}
	return r, bc.Randomness, nil
}

// beaconFields is a drand beacon's fields, as quicknet's v1 public round
// endpoint returns them: exactly these three.
type beaconFields struct {
	Round      uint64 `json:"round"`
	Randomness string `json:"randomness"`
	Signature  string `json:"signature"`
}

// parseBeacon reads a quicknet beacon as a relay returns it, and as
// beacon.json holds a relay's bytes verbatim (the chief of staff's Round
// 14), strictly: one JSON object with exactly round, randomness and
// signature; the signature lowercase hex; the randomness sha256 of the
// signature's bytes, in lowercase hex, as quicknet's is. It doesn't verify
// the signature (Round 12: two relays agreeing is the trust; known limit
// 10).
func parseBeacon(b []byte) (beaconFields, error) {
	var bc beaconFields
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return bc, fmt.Errorf("not one JSON object: %v", err)
	}
	keys := slices.Sorted(maps.Keys(raw))
	if !slices.Equal(keys, []string{"randomness", "round", "signature"}) {
		return bc, fmt.Errorf("fields %v; want exactly round, randomness and signature", keys)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&bc); err != nil {
		return bc, fmt.Errorf("not drand's JSON: %v", err)
	}
	sig, err := hex.DecodeString(bc.Signature)
	if err != nil || len(sig) == 0 || hex.EncodeToString(sig) != bc.Signature {
		return bc, fmt.Errorf("the signature %q is not lowercase hex", bc.Signature)
	}
	sum := sha256.Sum256(sig)
	if bc.Randomness != hex.EncodeToString(sum[:]) {
		return bc, fmt.Errorf("the randomness %q is not sha256 of the signature's bytes, %x", bc.Randomness, sum)
	}
	return bc, nil
}

// Drand quicknet's genesis (Unix seconds) and period (ADR 0019, "Seed
// string, provenance and beacon"): round r is published at
// quicknetGenesis + (r-1)×quicknetPeriod.
const (
	quicknetGenesis = 1692803367
	quicknetPeriod  = 3
)

// roundTime is round r's published time on drand quicknet.
func roundTime(r uint64) time.Time {
	return time.Unix(quicknetGenesis+int64(r-1)*quicknetPeriod, 0).UTC()
}

// gitOut runs git with args in dir and returns its stdout.
func gitOut(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v", strings.Join(args, " "), err)
	}
	return string(out), nil
}

// drawSeeds draws two seeds a type (ADR 0019, "Draw"): types in order, each
// list's entries in ascending h; an entry equal to, above or under an
// anchor already drawn is skipped. The first pick is the lowest surviving
// entry, for wrong date anchor the lowest surviving C1-able one, and is C1
// there and C5 elsewhere; the second, false, is the lowest entry still
// surviving. A type without both fails the draw, the only ground for a
// redraw.
func drawSeeds(seedString string, lists [][]string, c1able func(string) bool) ([]typeDraw, map[string]seed, error) {
	var drawn []string
	picks := map[string]seed{}
	overlap := func(id string) string {
		i := slices.IndexFunc(drawn, func(d string) bool { return related(d, id) })
		if i < 0 {
			return ""
		}
		return drawn[i]
	}
	var out []typeDraw
	for i, typ := range types {
		es := slices.Clone(lists[i])
		slices.SortFunc(es, func(a, b string) int { return strings.Compare(h(seedString, a), h(seedString, b)) })
		first := slices.IndexFunc(es, func(id string) bool { return overlap(id) == "" && (typ != wrongDate || c1able(id)) })
		if first < 0 {
			if typ == wrongDate {
				return nil, nil, drawFault("the draw fails: %s has no surviving C1-able entry; redraw only with new lists and a new round (ADR 0019)", typ)
			}
			return nil, nil, drawFault("the draw fails: %s has fewer than 2 surviving entries; redraw only with new lists and a new round (ADR 0019)", typ)
		}
		det := detectable("C5")
		if typ == wrongDate {
			det = "C1"
		}
		picks[es[first]] = seed{Type: typ, Anchor: es[first], CheckDetectable: det}
		drawn = append(drawn, es[first])
		second := slices.IndexFunc(es, func(id string) bool { return overlap(id) == "" })
		if second < 0 {
			return nil, nil, drawFault("the draw fails: %s has fewer than 2 surviving entries; redraw only with new lists and a new round (ADR 0019)", typ)
		}
		picks[es[second]] = seed{Type: typ, Anchor: es[second]}
		drawn = append(drawn, es[second])

		td := typeDraw{Type: typ}
		for j, id := range es {
			e := entry{Anchor: id, H: h(seedString, id), Outcome: "not drawn"}
			if typ == wrongDate {
				c := c1able(id)
				e.C1Able = &c
			}
			switch {
			case j == first:
				e.Outcome = string(det)
			case j == second:
				e.Outcome = "false"
			case overlap(id) != "":
				e.Outcome, e.Reason = "skipped", "overlaps "+overlap(id)
			}
			td.Entries = append(td.Entries, e)
		}
		out = append(out, td)
	}
	return out, picks, nil
}

// draw draws from the checked seed files f against k, recording srcs as
// what it drew against: the selection, and selection.yaml's bytes.
func draw(k *corpus, f *seedFiles, srcs []source) (*selection, []byte, error) {
	td, picks, err := drawSeeds(f.seedString, f.lists, k.c1able)
	if err != nil {
		return nil, nil, err
	}
	sel := &selection{Round: f.round, SeedString: f.seedString, DrawnAgainst: srcs, Draw: td}
	for _, a := range k.anchors {
		if p, ok := picks[a.ID]; ok {
			p.ID, p.Cite = fmt.Sprintf("S%02d", len(sel.Seeds)+1), cite(a.ID)
			sel.Seeds = append(sel.Seeds, p)
		}
	}
	var b bytes.Buffer
	b.WriteString(header)
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(sel); err != nil {
		return nil, nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, nil, err
	}
	return sel, b.Bytes(), nil
}

// readSelection reads the committed selection.yaml under dir, strictly.
func readSelection(dir string) (*selection, error) {
	b, err := readFile(dir, selectionPath)
	if err != nil {
		return nil, err
	}
	var s selection
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("%s: %w", selectionPath, err)
	}
	return &s, nil
}

// drawCmd runs draw on the seed files under dir. Both forms check them
// with no git (readSeedFiles). Without check, draw also runs its checks on
// the branch's history (preDraw), then writes selection.yaml, refusing to
// overwrite one; with check, it reads no history and compares the
// committed selection.yaml with a fresh draw, byte for byte, so it holds
// on main after the squash and in every later PR (Round 10, F-T1), as
// freeze check 6.
func drawCmd(k *corpus, dir string, check bool) (string, error) {
	f, err := readSeedFiles(k, dir)
	if err != nil {
		return "", err
	}
	srcs, err := k.sources()
	if err != nil {
		return "", err
	}
	if !check {
		if err := preDraw(dir, f, srcs); err != nil {
			return "", err
		}
	}
	_, b, err := draw(k, f, srcs)
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, filepath.FromSlash(selectionPath))
	if check {
		old, err := os.ReadFile(p)
		if err != nil {
			return "", drawFault("%v", err)
		}
		if !bytes.Equal(old, b) {
			return "", drawFault("%s differs from the draw its committed lists, round and beacon give: it was edited, or the corpus moved (drawn_against)", selectionPath)
		}
		return fmt.Sprintf("%s is the draw\n", selectionPath), nil
	}
	if _, err := os.Lstat(p); !errors.Is(err, fs.ErrNotExist) {
		return "", drawFault("%s already exists: a draw is written once (ADR 0019); run draw -check to compare", selectionPath)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("wrote %s\n", selectionPath), nil
}
