// stages/02-extract/run.sh, the driver (ADR 0023, decision 4; design 4.2,
// 13.1 #6), run with a fake CLAUDE_BIN that records its arguments, working
// directory, environment and stdin and replies with a canned result: a
// clean run (with no argument, the units with no manifest line); a repair
// (attempt 2's message is attempt 1's, the previous output and the
// problems; both hashes recorded); two failures (no line; the unit's ID
// reported); and output that holds totals only. And output.schema.json:
// the shape of the output the prompt asks for, its keys the schema's.
package extract_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

const (
	runSh      = "stages/02-extract/run.sh"
	schemaJSON = "stages/02-extract/output.schema.json"
	// fakeClaude records each call in $FAKE_DIR and replies with
	// $FAKE_DIR/reply-<n>.
	fakeClaude = `#!/bin/sh
if [ "$1" = "--version" ]; then echo "9.9.9 (Claude Code)"; exit 0; fi
d=$FAKE_DIR
n=$(( $(cat "$d/count" 2>/dev/null || echo 0) + 1 ))
echo "$n" > "$d/count"
printf '%s\n' "$@" > "$d/args-$n"
pwd > "$d/pwd-$n"
ls -A > "$d/ls-$n"
env > "$d/env-$n"
cat > "$d/stdin-$n"
echo "a CLI warning naming NONCE7f3a9c" >&2
cat "$d/reply-$n"
`
)

// build builds regcorpus into dir, as make build does into the root.
func build(t *testing.T, dir string) {
	t.Helper()
	out, err := exec.Command("go", "build", "-o", filepath.Join(dir, "regcorpus"), "github.com/okja-engineering/reg-corpus/cmd/regcorpus").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
}

// driver runs run.sh with args in a fixture root holding files, the fake
// CLI replying replies in turn; it returns the root, the fake's directory,
// the exit code and the output.
func driver(t *testing.T, files map[string]string, replies []string, args ...string) (root, fake string, code int, stdout, stderr string) {
	t.Helper()
	root = fixture(t, files)
	for _, p := range []string{runSh, schemaJSON} {
		b, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		write(t, root, map[string]string{p: string(b)})
	}
	if err := os.Chmod(filepath.Join(root, filepath.FromSlash(runSh)), 0o755); err != nil {
		t.Fatal(err)
	}
	build(t, root)
	fake = t.TempDir()
	write(t, fake, map[string]string{"claude": fakeClaude})
	if err := os.Chmod(filepath.Join(fake, "claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	for i, r := range replies {
		write(t, fake, map[string]string{"reply-" + itoa(i+1): r})
	}
	cmd := exec.Command(filepath.Join(root, filepath.FromSlash(runSh)), args...)
	cmd.Dir = t.TempDir() // run.sh finds the root from its own path
	cmd.Env = append(os.Environ(), "CLAUDE_BIN="+filepath.Join(fake, "claude"), "FAKE_DIR="+fake, "CLAUDECODE=1")
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code = 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return root, fake, code, out.String(), errb.String()
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// totalsOnly fails t if the driver's output holds anything but totals and
// unit IDs: a record ID, a field, a code, a value from the model's output.
func totalsOnly(t *testing.T, out string) {
	t.Helper()
	for _, s := range []string{"RX-41-", nonce, "records[", "no_duty", "Q06", "action", "staged 1", "fixture"} {
		if strings.Contains(out, s) {
			t.Errorf("output %q holds %q", out, s)
		}
	}
}

// everyUnitBut is a manifest with a hand_written line for every unit of
// units.yaml but unit.
func everyUnitBut(t *testing.T, unit string) string {
	t.Helper()
	es, ps := units.ParseUnits([]byte(read(t, filepath.Join(repo, filepath.FromSlash(units.UnitsPath)))))
	if ps != nil {
		t.Fatal(ps)
	}
	var b strings.Builder
	for _, e := range es {
		if e.Unit != unit {
			b.WriteString("- unit: " + e.Unit + "\n  hand_written: true\n")
		}
	}
	return b.String()
}

func TestRunClean(t *testing.T) {
	root, fake, code, out, errOut := driver(t, map[string]string{units.ManifestPath: everyUnitBut(t, "1024-41-d")},
		[]string{output(`[]`, body)})
	if code != 0 || out != "units run: 1; units staged: 1; records staged: 1\n" || errOut != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	totalsOnly(t, out+errOut)
	if read(t, filepath.Join(fake, "count")) != "1\n" {
		t.Error("not one call")
	}
	args := strings.Split(strings.TrimSuffix(read(t, filepath.Join(fake, "args-1")), "\n"), "\n")
	want := []string{"-p", "--model", "claude-opus-5-5", "--effort", "high", "--safe-mode", "--tools", "", "--strict-mcp-config",
		"--no-session-persistence", "--system-prompt-file", filepath.Join(root, "prompts", "extract-v1.md"),
		"--output-format", "json", "--json-schema"}
	if len(args) < len(want) || !slices.Equal(args[:len(want)], want) {
		t.Errorf("args %q, want %q then the schema", args, want)
	} else if got := strings.Join(args[len(want):], "\n"); got != strings.TrimSuffix(read(t, filepath.Join(root, filepath.FromSlash(schemaJSON))), "\n") {
		t.Errorf("--json-schema %q", got)
	}
	if strings.Contains(read(t, filepath.Join(fake, "env-1")), "CLAUDECODE=") {
		t.Error("CLAUDECODE reached the nested CLI")
	}
	if pwd := strings.TrimSpace(read(t, filepath.Join(fake, "pwd-1"))); strings.HasPrefix(pwd, root) {
		t.Errorf("the CLI ran in %s, under the root", pwd)
	}
	if ls := read(t, filepath.Join(fake, "ls-1")); ls != "err-1.txt\ninput-1.txt\nout-1.json\n" {
		t.Errorf("the CLI's directory held %q", ls)
	}
	_, msg, _ := run(t, root, "--input", "1024-41-d")
	if read(t, filepath.Join(fake, "stdin-1")) != msg {
		t.Error("the CLI's stdin is not extract --input's message")
	}
	ls := manifest(t, root)
	last := ls[len(ls)-1]
	if last.Unit != "1024-41-d" || !slices.Equal(last.Inputs, []string{sum(msg)}) || last.CLI != "9.9.9 (Claude Code)" || last.Model != "claude-opus-5-5" {
		t.Errorf("line %+v", last)
	}
}

func TestRunRepair(t *testing.T) {
	bad := strings.Replace(body, "not evaluated on other", "never evaluated on other", 1)
	root, fake, code, out, errOut := driver(t, nil, []string{output(`[]`, bad), output(`[]`, body)}, "1024-41-d")
	if code != 0 || out != "units run: 1; units staged: 1; records staged: 1\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	totalsOnly(t, out+errOut)
	in1, in2 := read(t, filepath.Join(fake, "stdin-1")), read(t, filepath.Join(fake, "stdin-2"))
	prefix := in1 + "\n# Your previous output\n" + output(`[]`, bad) + "\n# Problems\n"
	if !strings.HasPrefix(in2, prefix) || !strings.Contains(in2[len(prefix):], "records[0]: action.text: Q06: ") {
		t.Errorf("attempt 2's message %q", in2)
	}
	if ls := manifest(t, root); !slices.Equal(ls[0].Inputs, []string{sum(in1), sum(in2)}) {
		t.Errorf("inputs %q", ls[0].Inputs)
	}
}

func TestRunTwoFailures(t *testing.T) {
	bad := strings.Replace(body, "not evaluated on other", "never evaluated on other", 1)
	root, _, code, out, errOut := driver(t, nil, []string{output(`[]`, bad), output(`[]`, bad)}, "1024-41-d")
	if code != 1 || out != "units run: 1; units staged: 0; records staged: 0\nunits that failed twice: 1024-41-d\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	totalsOnly(t, out+errOut)
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(units.ManifestPath))); err == nil {
		t.Error("a manifest written")
	}
	if _, err := os.Stat(filepath.Join(root, "staging", "RX-41-D-02.yaml")); err == nil {
		t.Error("a record staged")
	}
}

func TestOutputSchema(t *testing.T) {
	var s struct {
		Required   []string
		Properties struct {
			Records struct {
				Items struct {
					Required   []string
					Properties map[string]any
				}
			}
			Unplaced struct {
				Items struct {
					Properties struct {
						Code struct{ Enum []string }
					}
				}
			}
		}
	}
	if err := json.Unmarshal([]byte(read(t, filepath.Join(repo, filepath.FromSlash(schemaJSON)))), &s); err != nil {
		t.Fatal(err)
	}
	keys := []string{"title"}
	ty := reflect.TypeFor[registry.Obligation]()
	for i := range ty.NumField() {
		k, _, _ := strings.Cut(ty.Field(i).Tag.Get("json"), ",")
		keys = append(keys, k)
	}
	var got []string
	for k := range s.Properties.Records.Items.Properties {
		got = append(got, k)
	}
	slices.Sort(got)
	slices.Sort(keys)
	if !slices.Equal(got, keys) {
		t.Errorf("a record's keys %q, want title and an obligation's, %q", got, keys)
	}
	if want := []string{"title", "modality", "duty_holder", "action"}; !slices.Equal(s.Properties.Records.Items.Required, want) {
		t.Errorf("required %q, want %q", s.Properties.Records.Items.Required, want)
	}
	if !slices.Equal(s.Properties.Unplaced.Items.Properties.Code.Enum, units.UnplacedCodes) {
		t.Errorf("unplaced codes %q, want %q", s.Properties.Unplaced.Items.Properties.Code.Enum, units.UnplacedCodes)
	}
	if !slices.Equal(s.Required, []string{"records", "unplaced"}) {
		t.Errorf("required %q", s.Required)
	}
}
