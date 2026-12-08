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
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/check"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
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
	// handFrom is the first number of a record a person writes: --template
	// numbers from it and --stage below it, so a person's record's number
	// counts only records a person wrote (ADR 0023).
	handFrom = 51
)

// The writer's refusal codes (ADR 0023, decision 7): closed, value-free,
// in no C6 table (Y is a prefix no table uses). verify's Y04 to Y06 are
// plan step 19's.
var yTexts = map[string]string{
	"Y01": "the model's output holds name or an envelope key (kind included); the writer sets them",
	"Y02": "the action's first cite is not an anchor of 1024.41 or its comments",
	"Y03": "the action's name already has a record in registry/records/ or a line in registry/verify.log (phase 1 has no re-proposal)",
	"Y07": "an unplaced anchor that isn't one of the unit's content anchors, is listed twice, or is cited by a record",
	"Y08": "a content anchor of the unit that no record cites and unplaced doesn't list",
	"Y09": fmt.Sprintf("the action's name has no number left for a proposal: --stage numbers 01 to %02d, and a person's records from %d", handFrom-1, handFrom),
}

// refusedKeys are the keys a proposal may not hold: the envelope's but
// title, which is a body field, and name, which the writer derives (Y01).
var refusedKeys = append(slices.DeleteFunc(registry.EnvelopeKeys(), func(k string) bool { return k == "title" }), "name")

// problem is one line of --stage's refusal of the model's output: at
// list[i] of the output (list "records" or "unplaced"; i < 0 for the list
// as a whole), or on the would-be manifest line (list ""); a closed field
// path; a code.
type problem struct {
	list        string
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
	at := cmp.Or(p.list, units.ManifestPath)
	if p.list != "" && p.i >= 0 {
		at += "[" + strconv.Itoa(p.i) + "]"
	}
	return at + ": " + p.field + ": " + p.code + ": " + text
}

// rank orders problems: the records', then unplaced's, then the manifest's.
func (p problem) rank() int {
	switch p.list {
	case "records":
		return 0
	case "unplaced":
		return 1
	}
	return 2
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

var notResult = &failure{"--from is not the claude CLI's JSON result with a structured_output of records and unplaced lists; nothing is written"}

// subtypes are the result subtypes the claude CLI documents. A failure
// names one of them or "another", so its line is fixed whatever the file
// holds.
var subtypes = []string{"success", "error_max_turns", "error_during_execution", "error_max_budget_usd", "error_max_structured_output_retries"}

// readOutput reads the claude CLI's --output-format json result at file:
// the structured output of a successful call that model answered (a key of
// its modelUsage), and every model its modelUsage names, in order, which
// the manifest line records (the CLI may use another beside model). Else
// it is a *failure of the call, never staged: not a result, an errored
// call or a subtype other than success, another model, or no structured
// output; its line repeats nothing of the file.
func readOutput(file, model string) (*modelOutput, []string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	var res struct {
		Type             string                     `json:"type"`
		Subtype          string                     `json:"subtype"`
		IsError          bool                       `json:"is_error"`
		ModelUsage       map[string]json.RawMessage `json:"modelUsage"`
		StructuredOutput json.RawMessage            `json:"structured_output"`
	}
	if json.Unmarshal(b, &res) != nil || res.Type != "result" {
		return nil, nil, notResult
	}
	if res.Subtype != "success" || res.IsError {
		subtype := "another"
		if slices.Contains(subtypes, res.Subtype) {
			subtype = res.Subtype
		}
		return nil, nil, &failure{fmt.Sprintf("--from is the result of a call that failed (is_error %t, subtype %s); nothing is written", res.IsError, subtype)}
	}
	if _, ok := res.ModelUsage[model]; !ok {
		return nil, nil, &failure{"--from's modelUsage doesn't name --model: another model answered, or none is named; nothing is written"}
	}
	var out modelOutput
	if len(res.StructuredOutput) == 0 || json.Unmarshal(res.StructuredOutput, &out) != nil || out.Records == nil || out.Unplaced == nil {
		return nil, nil, notResult
	}
	return &out, slices.Sorted(maps.Keys(res.ModelUsage)), nil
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

// cited adds to into every anchor ID a cite or day_type_cite of the
// proposal raw names, at any depth.
func cited(raw json.RawMessage, into map[string]bool) {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return
	}
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, e := range x {
				if k == "cite" || k == "day_type_cite" {
					switch c := e.(type) {
					case string:
						into[c] = true
					case []any:
						for _, s := range c {
							if s, ok := s.(string); ok {
								into[s] = true
							}
						}
					}
				}
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(v)
}

// nameOf is the name in a record ID, RX-41-<name>-NN, and its number.
func nameOf(id registry.ID) (string, int) {
	s := strings.TrimPrefix(string(id), "RX-41-")
	i := strings.LastIndexByte(s, '-')
	n, _ := strconv.Atoi(s[i+1:])
	return s[:i], n
}

// stagedIDs is the record IDs staging/ holds (registry.StagedIDs; its
// other entries are C6's).
func stagedIDs(root string) ([]registry.ID, error) {
	ents, err := os.ReadDir(filepath.Join(root, stagingDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	ids, _ := registry.StagedIDs(ents)
	return ids, nil
}

// registryIDs is every ID registry/records/ holds a record of or
// registry/verify.log has a line for.
func registryIDs(root string) ([]registry.ID, error) {
	var out []registry.ID
	ents, err := os.ReadDir(filepath.Join(root, "registry", "records"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, e := range ents {
		if id, ok := registry.RecordFileID(e.Name()); ok {
			out = append(out, id)
		}
	}
	b, err := os.ReadFile(filepath.Join(root, "registry", "verify.log"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	log, _ := registry.ParseLog(b) // every line of the grammar; its problems are C6's
	for _, l := range log.Lines {
		out = append(out, l.ID)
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

// run is the state an extraction call is checked against (ready).
type run struct {
	ix        *lookup.Index
	layout    *units.Layout
	entries   []units.Entry
	promptSHA string
	lines     []units.Line // the manifest's lines; none when there is no manifest
}

// ready checks, under staging/'s lock, the run's state, which no model
// call fixes, for model: units.yaml holds its invariants; the prompt is
// there; the manifest parses, and its model lines were run with model and
// this prompt; the goldens pass Goldens and are in staging/ byte for
// byte; and check --staging finds nothing on the tree as it is but units
// with no line (M02), a missing manifest read as an empty one, so L0, the
// staged files and the manifest are as a write needs them. It first
// removes leftover temporary files. Each refusal is a *stop.
func (c *cmd) ready(model string) (*run, error) {
	if err := removeLeftovers(c.root); err != nil {
		return nil, err
	}
	ix := c.corpus(c.root).Index()
	layout, es, err := c.unitsOf(ix)
	if err != nil {
		return nil, err
	}
	pb, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(promptPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, stopped("%s is missing: the approved prompt is committed before extraction (stage 02)", promptPath)
	}
	if err != nil {
		return nil, err
	}
	ph := sha256.Sum256(pb)
	r := &run{ix: ix, layout: layout, entries: es, promptSHA: hex.EncodeToString(ph[:])}
	old, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(units.ManifestPath)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if old != nil {
		var ps []units.Problem
		if r.lines, ps = units.ParseManifest(old); ps != nil {
			var lines []string
			for _, p := range ps {
				lines = append(lines, heldLine(units.ManifestPath, p.Code))
			}
			return nil, newStop(lines)
		}
	}
	if err := pinned(r.lines, model, r.promptSHA); err != nil {
		return nil, err
	}
	if err := c.goldensStaged(); err != nil {
		return nil, err
	}
	o := check.Overlay{}
	if old == nil {
		o.Write = map[string][]byte{units.ManifestPath: []byte("[]\n")}
	}
	vs, err := check.Run(c.root, c.corpus, check.ModeStaging, o)
	if err != nil {
		return nil, err
	}
	if err := stateStop(vs); err != nil {
		return nil, err
	}
	return r, nil
}

// unit is the unit of units.yaml named id, which has no manifest line yet,
// or a *stop.
func (r *run) unit(id string) (units.Unit, error) {
	if !slices.ContainsFunc(r.entries, func(e units.Entry) bool { return e.Unit == id }) {
		return units.Unit{}, stopped("%q is not a unit of %s", id, units.UnitsPath)
	}
	if slices.ContainsFunc(r.lines, func(l units.Line) bool { return l.Unit == id }) {
		return units.Unit{}, stopped("%s already has a line in %s (M03): phase 1 runs a unit once", id, units.ManifestPath)
	}
	return r.layout.Unit(id)
}

// problemsStop is a stop listing ps, problems of units.yaml (at p), each
// by its field, an anchor or unit ID, and code: units.yaml lists no
// proposal.
func problemsStop(p string, ps []units.Problem) error {
	s := &stop{}
	for _, pr := range ps {
		text, _ := check.Text(pr.Code)
		s.lines = append(s.lines, p+": "+pr.Field+": "+pr.Code+": "+text)
	}
	return s
}

// heldLine is a stop's line about a file that holds or lists proposals, a
// staged file or the manifest: where, the code and its text, never a field,
// which would count a unit's records (ids[5]); during the blind phase a
// stop reaches the person (spec, decision 22).
func heldLine(where, code string) string {
	text, _ := check.Text(code)
	return where + ": " + code + ": " + text
}

// newStop is a stop of lines, each said once: how often a line repeats
// would be a count too.
func newStop(lines []string) *stop {
	var once []string
	for _, l := range lines {
		if !slices.Contains(once, l) {
			once = append(once, l)
		}
	}
	return &stop{once}
}

// stateStop is a stop listing each of vs but M02 (a unit with no line,
// which says only that extraction isn't done), nil if none: a staged file
// is named by its rule and code, never its path; the manifest by its path
// and code (heldLine).
func stateStop(vs []check.Violation) error {
	var lines []string
	for _, v := range vs {
		switch {
		case v.Code == "M02":
		case v.Path == stagingDir || strings.HasPrefix(v.Path, stagingDir+"/"):
			lines = append(lines, heldLine(v.Rule+": a staged file", v.Code))
		case v.Path == units.ManifestPath:
			lines = append(lines, heldLine(v.Rule+": "+v.Path, v.Code))
		default:
			lines = append(lines, v.String())
		}
	}
	if lines == nil {
		return nil
	}
	lines = append([]string{"check --staging refuses the run's state, which no call fixes:"}, lines...)
	return newStop(append(lines, "nothing is written"))
}

// goldensStaged checks the goldens (Goldens), and that each is in staging/
// byte for byte, as stage 02 copies them there before extraction (M1).
func (c *cmd) goldensStaged() error {
	gs, err := Goldens(c.corpus, c.root)
	if err != nil {
		return err
	}
	for _, g := range gs {
		b, err := os.ReadFile(filepath.Join(c.root, stagingDir, g.Name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err != nil || !bytes.Equal(b, g.Body) {
			return stopped("%s/%s is not in staging/ byte for byte: stage 02 copies each golden there unchanged before extraction", GoldenDir, g.Name)
		}
	}
	return nil
}

// pinned refuses a run whose model or prompt isn't the manifest's earlier
// model lines': one extraction uses one of each (ADR 0023, decision 4), so
// a staged record traces to one prompt and model. The CLI's version is
// recorded on each line, never pinned: the CLI updates itself.
func pinned(lines []units.Line, model, promptSHA string) error {
	for _, l := range lines {
		switch {
		case l.HandWritten:
		case l.Model != model:
			return stopped("--model is not the model the manifest's earlier lines were run with; one extraction uses one model")
		case l.Prompt == promptVersion && l.PromptSHA256 != promptSHA:
			return stopped("%s is not the file the manifest's earlier lines were run with (its sha256 differs); a changed prompt is a new version (R2a)", promptPath)
		}
	}
	return nil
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

// staged is stage's work: how many records it stored, or why none: a
// *stop for the run's state, checked before the output is read; else a
// *failure of the call, or a *refusal of the model's output.
func (c *cmd) staged(s stageArgs) (int, error) {
	if err := l0.CorpusRoot(c.root, c.corpus(c.root).Dir, "regcorpus extract"); err != nil {
		return 0, err
	}
	unlock, err := lockStaging(c.root)
	if err != nil {
		return 0, err
	}
	defer unlock()
	st, err := c.ready(s.model)
	if err != nil {
		return 0, err
	}
	u, err := st.unit(s.unit)
	if err != nil {
		return 0, err
	}
	out, models, err := readOutput(s.from, s.model)
	if err != nil {
		return 0, err
	}
	top, err := st.numbers(c.root)
	if err != nil {
		return 0, err
	}
	reg, err := registryIDs(c.root)
	if err != nil {
		return 0, err
	}
	decided := map[string]bool{}
	for _, id := range reg {
		name, _ := nameOf(id)
		decided[name] = true
	}
	var probs []problem
	o := check.Overlay{Write: map[string][]byte{}}
	place := map[string]int{} // a would-be staged path → its record's place
	var paths []string
	line := units.Line{
		Unit: s.unit, Prompt: promptVersion, PromptSHA256: st.promptSHA, Inputs: s.inputs,
		Model: s.model, ModelUsage: models, CLI: s.cli, On: clock().UTC().Format("2006-01-02"), IDs: []registry.ID{}, Unplaced: []units.Unplaced{},
	}
	cites := map[string]bool{}
	for i, raw := range *out.Records {
		cited(raw, cites)
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) != nil {
			probs = append(probs, problem{"records", i, "", "S07"})
			continue
		}
		var mine []problem
		for _, k := range refusedKeys {
			if _, ok := obj[k]; ok {
				mine = append(mine, problem{"records", i, k, "Y01"})
			}
		}
		anchor := actionAnchor(obj)
		name, err := NameFor(anchor)
		if _, rerr := st.ix.Resolve(anchor); err != nil || rerr != nil {
			mine = append(mine, problem{"records", i, "action.cite", "Y02"})
		} else if decided[name] {
			mine = append(mine, problem{"records", i, "action.cite", "Y03"})
		}
		if mine != nil {
			probs = append(probs, mine...)
			continue
		}
		if top[name]++; top[name] >= handFrom {
			probs = append(probs, problem{"records", i, "action.cite", "Y09"})
			continue
		}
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
	content := map[string]bool{}
	for _, a := range u.Content {
		content[a] = true
	}
	listed := map[string]bool{}
	for j, e := range *out.Unplaced {
		if !content[e.Anchor] || listed[e.Anchor] || cites[e.Anchor] {
			probs = append(probs, problem{"unplaced", j, "anchor", "Y07"})
		}
		listed[e.Anchor] = true
		line.Unplaced = append(line.Unplaced, units.Unplaced{Anchor: e.Anchor, Code: e.Code})
	}
	for _, a := range u.Content {
		if !cites[a] && !listed[a] {
			probs = append(probs, problem{"unplaced", -1, a, "Y08"})
		}
	}
	// The manifest as its one writer, Line.Marshal, renders it: the header,
	// each earlier line, then this one. Appending to the file's bytes would
	// depend on their YAML form ([] or a flow sequence takes no "- " item).
	manifest := []byte(manifestHeader)
	for _, l := range append(slices.Clone(st.lines), line) {
		b, err := l.Marshal()
		if err != nil {
			return 0, err
		}
		manifest = append(manifest, b...)
	}
	o.Write[units.ManifestPath] = manifest
	vs, err := check.Run(c.root, c.corpus, check.ModeStaging, o)
	if err != nil {
		return 0, err
	}
	// The tree was clean but for units with no line (ready), so what C6
	// finds now is this call's: at a record's path, or on its manifest
	// line. Anything else (a staged golden a record duplicates) follows
	// from those; alone, it is the run's state.
	var other []check.Violation
	for _, v := range vs {
		i, ok := place[v.Path]
		switch {
		case v.Code == "M02":
		case ok:
			probs = append(probs, problem{"records", i, v.Field, v.Code})
		case v.Path == units.ManifestPath:
			probs = append(probs, problem{"", 0, v.Field, v.Code})
		default:
			other = append(other, v)
		}
	}
	if probs != nil {
		slices.SortStableFunc(probs, func(a, b problem) int {
			return cmp.Or(cmp.Compare(a.rank(), b.rank()), cmp.Compare(a.i, b.i))
		})
		r := &refusal{}
		for _, p := range probs {
			r.lines = append(r.lines, p.String())
		}
		r.lines = append(r.lines, "nothing is written")
		return 0, r
	}
	if err := stateStop(other); err != nil {
		return 0, err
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

// numbers is, for each name, the highest number below handFrom that a
// file in staging/ or a manifest line holds: a proposal is numbered past
// it, so no two records share an ID.
func (r *run) numbers(root string) (map[string]int, error) {
	ids, err := stagedIDs(root)
	if err != nil {
		return nil, err
	}
	for _, l := range r.lines {
		ids = append(ids, l.IDs...)
	}
	top := map[string]int{}
	for _, id := range ids {
		if name, n := nameOf(id); n < handFrom {
			top[name] = max(top[name], n)
		}
	}
	return top, nil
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
