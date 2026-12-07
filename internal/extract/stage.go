package extract

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/check"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

const (
	// promptVersion is the prompt a staged record names, and promptPath
	// its file: once approved, a change is a new file and version (R2a).
	promptVersion = "extract-v1"
	promptPath    = "prompts/" + promptVersion + ".md"
	stagingDir    = "staging"
	// manifestHeader opens a manifest --stage creates.
	manifestHeader = "# Stage 02's extraction manifest (R2a; ADR 0023): a line per unit of units.yaml,\n" +
		"# written by regcorpus extract --stage, or hand_written on the person's word.\n"
)

// The writer's refusal codes (ADR 0023, decision 7): closed, value-free,
// in no C6 table (Y is a prefix no table uses). verify's Y04 to Y06 are
// plan step 19's.
var yTexts = map[string]string{
	"Y01": "the model's output holds name or an envelope key (kind included); the writer sets them",
	"Y02": "the action's first cite is not an anchor of 1024.41 or its comments",
	"Y03": "the action's name already has a record in registry/records/ or a line in registry/verify.log (phase 1 has no re-proposal)",
}

// refusedKeys are the keys a proposal may not hold: the envelope's but
// title, which is a body field, and name, which the writer derives (Y01).
var refusedKeys = append(slices.DeleteFunc(registry.EnvelopeKeys(), func(k string) bool { return k == "title" }), "name")

// problem is one line of --stage's refusal: at records[i] (i ≥ 0) or on
// the manifest (i < 0), a closed field path, a code.
type problem struct {
	i           int
	field, code string
}

func (p problem) String() string {
	text, ok := yTexts[p.code]
	if !ok {
		text, _ = check.Text(p.code)
	}
	if p.field == "" {
		p.field = registry.Document
	}
	at := units.ManifestPath
	if p.i >= 0 {
		at = "records[" + strconv.Itoa(p.i) + "]"
	}
	return at + ": " + p.field + ": " + p.code + ": " + text
}

// modelOutput is the structured output the prompt asks for and
// stages/02-extract/output.schema.json checks the shape of.
type modelOutput struct {
	Records  *[]json.RawMessage `json:"records"`
	Unplaced *[]struct {
		Anchor string `json:"anchor"`
		Code   string `json:"code"`
	} `json:"unplaced"`
}

// readOutput reads the claude CLI's --output-format json result at file,
// the structured output in it, or a refusal that repeats none of it.
func readOutput(file string) (*modelOutput, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var res struct {
		StructuredOutput json.RawMessage `json:"structured_output"`
	}
	var out modelOutput
	if json.Unmarshal(b, &res) != nil || len(res.StructuredOutput) == 0 ||
		json.Unmarshal(res.StructuredOutput, &out) != nil || out.Records == nil || out.Unplaced == nil {
		return nil, refused("--from is not the claude CLI's JSON result with a structured_output of records and unplaced lists; nothing is written")
	}
	return &out, nil
}

// actionAnchor is the first cite of a proposal's action, "" if it has
// none: action.cite is an anchor ID or a list of them.
func actionAnchor(obj map[string]json.RawMessage) string {
	var action map[string]json.RawMessage
	if json.Unmarshal(obj["action"], &action) != nil {
		return ""
	}
	var one string
	if json.Unmarshal(action["cite"], &one) == nil {
		return one
	}
	var many []string
	if json.Unmarshal(action["cite"], &many) == nil && len(many) > 0 {
		return many[0]
	}
	return ""
}

// nameOf is the name in a record ID, RX-41-<name>-NN, and its number.
func nameOf(id registry.ID) (string, int) {
	s := strings.TrimPrefix(string(id), "RX-41-")
	i := strings.LastIndexByte(s, '-')
	n, _ := strconv.Atoi(s[i+1:])
	return s[:i], n
}

// stagedNumbers is the highest number staging/ holds for each name.
func stagedNumbers(root string) (map[string]int, error) {
	ents, err := os.ReadDir(filepath.Join(root, stagingDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	ids, _ := registry.StagedIDs(ents) // its other entries are C6's
	top := map[string]int{}
	for _, id := range ids {
		name, n := nameOf(id)
		top[name] = max(top[name], n)
	}
	return top, nil
}

// decidedNames is every name registry/records/ holds a record of or
// registry/verify.log has a line for (Y03).
func decidedNames(root string) (map[string]bool, error) {
	out := map[string]bool{}
	ents, err := os.ReadDir(filepath.Join(root, "registry", "records"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, e := range ents {
		if id, ok := registry.RecordFileID(e.Name()); ok {
			name, _ := nameOf(id)
			out[name] = true
		}
	}
	b, err := os.ReadFile(filepath.Join(root, "registry", "verify.log"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	log, _ := registry.ParseLog(b) // every line of the grammar; its problems are C6's
	for _, l := range log.Lines {
		name, _ := nameOf(l.ID)
		out[name] = true
	}
	return out, nil
}

// removeLeftovers removes the temporary files an interrupted writer left
// in staging/ and stages/02-extract/ (l0.TempPattern).
func removeLeftovers(root string) error {
	for _, dir := range []string{stagingDir, path.Dir(units.ManifestPath)} {
		ms, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), l0.TempPattern))
		if err != nil {
			return err
		}
		for _, m := range ms {
			if err := os.Remove(m); err != nil {
				return err
			}
		}
	}
	return nil
}

// clock is the time --stage dates a manifest line by, and lockDir how it
// takes a directory's lock; tests set them (export_test.go).
var (
	clock   = time.Now
	lockDir = l0.Lock
)

// lockStaging creates staging/ under root if it is missing, a real
// directory, and takes its lock, waiting while another holder has it.
func lockStaging(root string) (func(), error) {
	if err := l0.RealDirs(root, stagingDir); err != nil {
		return nil, err
	}
	dir := filepath.Join(root, stagingDir)
	if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	return lockDir(dir)
}

// stage writes one call's proposals (Main's usage).
func (c *cmd) stage(s stageArgs) int {
	n, err := c.staged(s)
	if err != nil {
		return c.fail(err)
	}
	noun := "records"
	if n == 1 {
		noun = "record"
	}
	fmt.Fprintf(c.stdout, "staged %d %s\n", n, noun)
	return 0
}

// staged is stage's work: how many records it stored, or why none.
func (c *cmd) staged(s stageArgs) (int, error) {
	corp := c.corpus(c.root)
	if err := l0.CorpusRoot(c.root, corp.Dir, "regcorpus extract"); err != nil {
		return 0, err
	}
	unlock, err := lockStaging(c.root)
	if err != nil {
		return 0, err
	}
	defer unlock()
	if err := removeLeftovers(c.root); err != nil {
		return 0, err
	}
	ix := corp.Index()
	if _, _, err := c.unitsIn(ix, s.unit); err != nil {
		return 0, err
	}
	pb, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(promptPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return 0, refused("%s is missing: the approved prompt is committed before extraction (stage 02)", promptPath)
	}
	if err != nil {
		return 0, err
	}
	ph := sha256.Sum256(pb)
	promptSHA := hex.EncodeToString(ph[:])
	old, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(units.ManifestPath)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return 0, err
	}
	lines, ps := units.ParseManifest(old)
	if old == nil {
		lines, ps = nil, nil
	}
	if ps == nil {
		if err := pinned(lines, s, promptSHA); err != nil {
			return 0, err
		}
	}
	out, err := readOutput(s.from)
	if err != nil {
		return 0, err
	}
	top, err := stagedNumbers(c.root)
	if err != nil {
		return 0, err
	}
	decided, err := decidedNames(c.root)
	if err != nil {
		return 0, err
	}
	var probs []problem
	o := check.Overlay{Write: map[string][]byte{}}
	place := map[string]int{} // a would-be staged path → its record's place
	var paths []string
	line := units.Line{
		Unit: s.unit, Prompt: promptVersion, PromptSHA256: promptSHA, Inputs: s.inputs,
		Model: s.model, CLI: s.cli, On: clock().UTC().Format("2006-01-02"), IDs: []registry.ID{}, Unplaced: []units.Unplaced{},
	}
	for i, raw := range *out.Records {
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) != nil {
			probs = append(probs, problem{i, "", "S07"})
			continue
		}
		var mine []problem
		for _, k := range refusedKeys {
			if _, ok := obj[k]; ok {
				mine = append(mine, problem{i, k, "Y01"})
			}
		}
		anchor := actionAnchor(obj)
		name, err := NameFor(anchor)
		if _, rerr := ix.Resolve(anchor); err != nil || rerr != nil {
			mine = append(mine, problem{i, "action.cite", "Y02"})
		} else if decided[name] {
			mine = append(mine, problem{i, "action.cite", "Y03"})
		}
		if mine != nil {
			probs = append(probs, mine...)
			continue
		}
		top[name]++
		id := registry.ID(fmt.Sprintf("RX-41-%s-%02d", name, top[name]))
		p := stagingDir + "/" + string(id) + ".yaml"
		o.Write[p], err = recordFile(id, raw)
		if err != nil {
			return 0, err
		}
		place[p] = i
		paths = append(paths, p)
		line.IDs = append(line.IDs, id)
	}
	for _, u := range *out.Unplaced {
		line.Unplaced = append(line.Unplaced, units.Unplaced{Anchor: u.Anchor, Code: u.Code})
	}
	lb, err := line.Marshal()
	if err != nil {
		return 0, err
	}
	manifest := []byte(manifestHeader)
	if old != nil {
		manifest = old
		if len(old) > 0 && old[len(old)-1] != '\n' {
			manifest = append(slices.Clone(old), '\n')
		}
	}
	manifest = append(slices.Clone(manifest), lb...)
	o.Write[units.ManifestPath] = manifest
	vs, err := check.Run(c.root, c.corpus, check.ModeStaging, o)
	if err != nil {
		return 0, err
	}
	mine := "[" + strconv.Itoa(len(lines)) + "]"
	for _, v := range vs {
		if i, ok := place[v.Path]; ok {
			probs = append(probs, problem{i, v.Field, v.Code})
		}
		if v.Path == units.ManifestPath && (v.Code == "M01" || (v.Code == "M03" || v.Code == "M05") &&
			(v.Field == mine || strings.HasPrefix(v.Field, mine+"."))) {
			probs = append(probs, problem{-1, v.Field, v.Code})
		}
	}
	if probs != nil {
		slices.SortStableFunc(probs, func(a, b problem) int {
			return cmp.Compare(uint(a.i), uint(b.i)) // records in order, then the manifest's
		})
		r := &refusal{}
		for _, p := range probs {
			r.lines = append(r.lines, p.String())
		}
		r.lines = append(r.lines, "nothing is written")
		return 0, r
	}
	for _, p := range paths {
		if _, err := l0.StoreOnce(c.root, p, o.Write[p]); err != nil {
			return 0, err
		}
	}
	if _, err := l0.Replace(c.root, units.ManifestPath, manifest); err != nil {
		return 0, err
	}
	return len(paths), nil
}

// pinned refuses a run whose model, CLI or prompt isn't the manifest's
// earlier model lines': one extraction uses one of each (ADR 0023,
// decision 4), so a staged record traces to one prompt and model.
func pinned(lines []units.Line, s stageArgs, promptSHA string) error {
	for _, l := range lines {
		switch {
		case l.HandWritten:
		case l.Model != s.model:
			return refused("--model is not the model the manifest's earlier lines were run with; one extraction uses one model")
		case l.CLI != s.cli:
			return refused("--cli is not the claude CLI version the manifest's earlier lines were run with; one extraction uses one")
		case l.Prompt == promptVersion && l.PromptSHA256 != promptSHA:
			return refused("%s is not the file the manifest's earlier lines were run with (its sha256 differs); a changed prompt is a new version (R2a)", promptPath)
		}
	}
	return nil
}

// recordFile is the staged file for proposal raw, given id: the envelope
// (id, rev 1, prompt_version, kind obligation, status active,
// verification at fetched) and the proposal's body, as MarshalRecord
// renders it; or, when it doesn't parse, as JSON, which C6 reads as YAML
// and reports by closed path.
func recordFile(id registry.ID, raw json.RawMessage) ([]byte, error) {
	var body bytes.Buffer
	if err := json.Compact(&body, raw); err != nil {
		return nil, err
	}
	env := `{"id":"` + string(id) + `","rev":1,"prompt_version":"` + promptVersion +
		`","kind":"obligation","status":"active","verification":{"level":"fetched"}`
	rest := body.String()[1:] // past its "{"
	if rest != "}" {
		env += ","
	}
	j := []byte(env + rest)
	r, err := registry.ParseRecord(j)
	if err != nil {
		return j, nil
	}
	return registry.MarshalRecord(*r)
}
