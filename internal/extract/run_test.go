// stages/02-extract/run.sh, the driver (ADR 0023, decision 4; design 4.2,
// 13.1 #6), run with a fake CLAUDE_BIN that records its arguments, working
// directory, environment and stdin and replies with a canned result: a
// clean run (with no argument, the units extract --pending lists); a
// repair (attempt 2's message is attempt 1's, the previous output and the
// problems; both hashes recorded); two failures (no line; the unit's ID
// reported); output that holds totals only, a records count only once
// every unit has a line; a run-state stop, before any call or after one,
// with --stage's reason and no repair call; a CLI that fails with no
// result, or times out, or a run.sh that gets SIGTERM: the CLI's process
// group killed, exit 2; exit 2 for a missing CLI or schema or a failed
// --version; the nested call's environment a whitelist; and no raw output
// left behind. And output.schema.json: the shape of the output the prompt
// asks for, its keys the schema's.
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
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/registry"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

const (
	runSh      = "stages/02-extract/run.sh"
	schemaJSON = "stages/02-extract/output.schema.json"
	// fakeClaude records each call in FAKEDIR (written in when the fake is
	// made: run.sh passes the nested call no variable of its caller's) and
	// replies with FAKEDIR/reply-<n>. Files there steer it: version-fails;
	// hook-<n>, a script it runs; hang-<n>, a call that never ends (it
	// starts a child, notes both PIDs, and waits); ignore-term-<n>, a call
	// and child that ignore SIGTERM; exit-<n>, an exit code with no reply.
	fakeClaude = `#!/bin/sh
d=FAKEDIR
if [ "$1" = "--version" ]; then
  [ -f "$d/version-fails" ] && exit 1
  echo "9.9.9 (Claude Code)"; exit 0
fi
n=$(( $(cat "$d/count" 2>/dev/null || echo 0) + 1 ))
echo "$n" > "$d/count"
printf '%s\n' "$@" > "$d/args-$n"
pwd > "$d/pwd-$n"
ls -A > "$d/ls-$n"
env > "$d/env-$n"
cat > "$d/stdin-$n"
echo "a CLI warning naming NONCE7f3a9c" >&2
[ -f "$d/hook-$n" ] && sh "$d/hook-$n"
[ -f "$d/ignore-term-$n" ] && trap '' TERM
if [ -f "$d/hang-$n" ]; then
  sleep 300 &
  echo $! > "$d/child-$n"; echo $$ > "$d/pid-$n"; : > "$d/started-$n"
  wait
fi
[ -f "$d/exit-$n" ] && exit "$(cat "$d/exit-$n")"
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

// prepare is a fixture root holding files, run.sh and the schema, and
// regcorpus built; and the fake CLI's directory, the fake replying
// replies in turn.
func prepare(t *testing.T, files map[string]string, replies []string) (root, fake string) {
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
	write(t, fake, map[string]string{"claude": strings.Replace(fakeClaude, "FAKEDIR", "'"+fake+"'", 1)})
	if err := os.Chmod(filepath.Join(fake, "claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	for i, r := range replies {
		write(t, fake, map[string]string{"reply-" + strconv.Itoa(i+1): r})
	}
	return root, fake
}

// command is run.sh in root with args, CLAUDE_BIN the fake, CLAUDECODE
// and env set too; run from outside root (run.sh finds the root from its
// own path). A process run.sh leaves behind holding its output fails the
// wait (WaitDelay) rather than hanging the test.
func command(t *testing.T, root, fake string, env []string, args ...string) *exec.Cmd {
	cmd := exec.Command(filepath.Join(root, filepath.FromSlash(runSh)), args...)
	cmd.WaitDelay = 10 * time.Second
	cmd.Dir = t.TempDir()
	cmd.Env = append(append(os.Environ(), "CLAUDE_BIN="+filepath.Join(fake, "claude"), "CLAUDECODE=1"), env...)
	return cmd
}

// drive runs command and returns its exit code and output.
func drive(t *testing.T, cmd *exec.Cmd) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, out.String(), errb.String()
}

// driver runs run.sh with args in a fixture root holding files, the fake
// CLI replying replies in turn; it returns the root, the fake's directory,
// the exit code and the output.
func driver(t *testing.T, files map[string]string, replies []string, args ...string) (root, fake string, code int, stdout, stderr string) {
	t.Helper()
	root, fake = prepare(t, files, replies)
	code, stdout, stderr = drive(t, command(t, root, fake, nil, args...))
	return root, fake, code, stdout, stderr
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

// calls is how many calls the fake CLI took.
func calls(t *testing.T, fake string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fake, "count"))
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

// totalsOnly fails t if the driver's output holds anything but totals and
// unit IDs: a record ID, a field, a code, a value from the model's output.
func totalsOnly(t *testing.T, out string) {
	t.Helper()
	for _, s := range []string{"RX-41-", nonce, "records[", "unplaced", "no_duty", "Q06", "action.", "action:", "staged 1", "fixture"} {
		if strings.Contains(out, s) {
			t.Errorf("output %q holds %q", out, s)
		}
	}
}

// noRawOutput fails t if a call's temporary directory, which held the
// model's raw output, is left.
func noRawOutput(t *testing.T, fake string) {
	t.Helper()
	for n := 1; n <= calls(t, fake); n++ {
		dir := strings.TrimSpace(read(t, filepath.Join(fake, "pwd-"+strconv.Itoa(n))))
		if _, err := os.Lstat(dir); err == nil {
			t.Errorf("call %d's directory %s is left", n, dir)
		}
	}
}

// gone fails t unless the process whose PID file p names has ended.
func gone(t *testing.T, p string) {
	t.Helper()
	pid, err := strconv.Atoi(strings.TrimSpace(read(t, p)))
	if err != nil {
		t.Fatal(err)
	}
	for range 50 { // an orphan is reaped by init, soon
		if syscall.Kill(pid, 0) != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Errorf("process %d (%s) still runs", pid, filepath.Base(p))
}

// everyUnitBut is a manifest with a hand_written line for every unit of
// units.yaml but unit.
func everyUnitBut(t *testing.T, unit string) string {
	t.Helper()
	var b strings.Builder
	for _, u := range unitList(t) {
		if u != unit {
			b.WriteString("- unit: " + u + "\n  hand_written: true\n")
		}
	}
	return b.String()
}

func TestRunClean(t *testing.T) {
	root, fake, code, out, errOut := driver(t, map[string]string{units.ManifestPath: everyUnitBut(t, "1024-41-d")},
		[]string{output(`[]`, body)})
	// The last unit staged: the records count is over the whole set.
	if code != 0 || out != "units run: 1; units staged: 1; records staged in all: 1\n" || errOut != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	totalsOnly(t, out+errOut)
	noRawOutput(t, fake)
	if calls(t, fake) != 1 {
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

// TestRunEnvironment: the nested call gets PATH, HOME, a few of the
// login's variables, ANTHROPIC_API_KEY when set, and DISABLE_AUTOUPDATER;
// no other variable of the caller's (CLAUDECODE, CLAUDE_*, another
// ANTHROPIC_*).
func TestRunEnvironment(t *testing.T) {
	root, fake := prepare(t, map[string]string{units.ManifestPath: everyUnitBut(t, "1024-41-d")}, []string{output(`[]`, body)})
	cmd := command(t, root, fake, []string{"CLAUDE_CONFIG_DIR=/nowhere", "ANTHROPIC_BASE_URL=http://example.invalid", "ANTHROPIC_API_KEY=k", "OTHER_VAR=x"})
	if code, out, errOut := drive(t, cmd); code != 0 {
		t.Fatalf("exit %d, %q, %q", code, out, errOut)
	}
	got := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(read(t, filepath.Join(fake, "env-1"))), "\n") {
		if k, v, ok := strings.Cut(l, "="); ok {
			got[k] = v
		}
	}
	for k := range got {
		if !slices.Contains([]string{"PATH", "HOME", "USER", "LOGNAME", "TMPDIR", "LANG", "ANTHROPIC_API_KEY", "DISABLE_AUTOUPDATER", "PWD", "SHLVL", "_", "OLDPWD"}, k) {
			t.Errorf("%s reached the nested CLI", k)
		}
	}
	if got["DISABLE_AUTOUPDATER"] != "1" || got["ANTHROPIC_API_KEY"] != "k" || got["PATH"] == "" || got["HOME"] == "" {
		t.Errorf("environment %v", got)
	}
}

// TestRunPendingFromTheCLI: with no argument, the units come from extract
// --pending: a comment in units.yaml and a flow-style hand_written line
// are YAML, so the one unit left is the one called.
func TestRunPendingFromTheCLI(t *testing.T) {
	all := unitList(t)
	manifest := "- {unit: " + all[0] + ", hand_written: true}\n" + everyUnitBut(t, "1024-41-d")[len("- unit: "+all[0]+"\n  hand_written: true\n"):]
	u := strings.Replace(read(t, filepath.Join(repo, filepath.FromSlash(units.UnitsPath))), "- unit: 1024-41-d\n", "- unit: 1024-41-d # a note\n", 1)
	root, fake, code, out, errOut := driver(t, map[string]string{units.ManifestPath: manifest, units.UnitsPath: u}, []string{output(`[]`, body)})
	if code != 0 || out != "units run: 1; units staged: 1; records staged in all: 1\n" || calls(t, fake) != 1 {
		t.Fatalf("exit %d, stdout %q, stderr %q, %d calls", code, out, errOut, calls(t, fake))
	}
	if _, msg, _ := run(t, root, "--input", "1024-41-d"); read(t, filepath.Join(fake, "stdin-1")) != msg {
		t.Error("the call was not 1024-41-d's")
	}
}

func TestRunRepair(t *testing.T) {
	bad := strings.Replace(body, "not evaluated on other", "never evaluated on other", 1)
	root, fake, code, out, errOut := driver(t, nil, []string{output(`[]`, bad), output(`[]`, body)}, "1024-41-d")
	// Other units have no line: no records count (one unit's would be a
	// per-unit count).
	if code != 0 || out != "units run: 1; units staged: 1\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	totalsOnly(t, out+errOut)
	noRawOutput(t, fake)
	in1, in2 := read(t, filepath.Join(fake, "stdin-1")), read(t, filepath.Join(fake, "stdin-2"))
	prefix := in1 + "\n# Your previous output\n" + output(`[]`, bad) + "\n# Problems\n"
	if !strings.HasPrefix(in2, prefix) || !strings.Contains(in2[len(prefix):], "records[0]: action.text: Q06: ") {
		t.Errorf("attempt 2's message %q", in2)
	}
	if ls := manifest(t, root); !slices.Equal(ls[0].Inputs, []string{sum(in1), sum(in2)}) {
		t.Errorf("inputs %q", ls[0].Inputs)
	}
}

// TestRunTwoUnits: each unit's call has its own directory, removed when
// the unit is done.
func TestRunTwoUnits(t *testing.T) {
	root, fake, code, out, errOut := driver(t, nil, []string{output(`[]`, body), output(gUnplaced, gRecord)}, "1024-41-d", "1024-41-g")
	if code != 0 || out != "units run: 2; units staged: 2\n" || calls(t, fake) != 2 {
		t.Fatalf("exit %d, stdout %q, stderr %q, %d calls", code, out, errOut, calls(t, fake))
	}
	noRawOutput(t, fake)
	if ls := manifest(t, root); len(ls) != 2 || ls[0].Unit != "1024-41-d" || ls[1].Unit != "1024-41-g" {
		t.Errorf("lines %+v", ls)
	}
}

// TestRunTwoFailures: a unit that fails twice is named, with why its second
// attempt failed: the call's fixed reason (is_error and subtype, a model
// not pinned, no structured output), or only that the output was refused,
// never its problems (records[i] and codes count a unit's records).
func TestRunTwoFailures(t *testing.T) {
	bad := strings.Replace(body, "not evaluated on other", "never evaluated on other", 1)
	errored := result(`"subtype":"error_during_execution","is_error":true,"modelUsage":{"`+model+`":{}}`, `[]`)
	unpinned := result(`"subtype":"success","is_error":false,"modelUsage":{"claude-other-1":{}}`, `[]`, body)
	for _, tc := range []struct {
		replies []string
		why     string
	}{
		{[]string{output(`[]`, bad), output(`[]`, bad)}, "its output failed --stage's checks (the problems aren't shown)"},
		{[]string{errored, errored}, "regcorpus extract: --from is the result of a call that failed (is_error true, subtype error_during_execution); nothing is written"},
		{[]string{output(`[]`, bad), unpinned}, "regcorpus extract: --from's modelUsage doesn't name --model: another model answered, or none is named; nothing is written"},
	} {
		root, fake, code, out, errOut := driver(t, nil, tc.replies, "1024-41-d")
		if want := "units run: 1; units staged: 0\nunits that failed twice: 1024-41-d\n1024-41-d: " + tc.why + "\n"; code != 1 || out != want || calls(t, fake) != 2 {
			t.Fatalf("exit %d, stdout %q, stderr %q, %d calls; want 1, stdout %q, 2 calls", code, out, errOut, calls(t, fake), want)
		}
		totalsOnly(t, out+errOut)
		noRawOutput(t, fake)
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(units.ManifestPath))); err == nil {
			t.Error("a manifest written")
		}
		if _, err := os.Stat(filepath.Join(root, "staging", "RX-41-D-02.yaml")); err == nil {
			t.Error("a record staged")
		}
	}
}

// TestRunStops: the run's state stops the run (exit 2) with --stage's or
// --pending's value-free reason, and no repair call: before any call, or,
// when it changes during one, after it.
func TestRunStops(t *testing.T) {
	t.Run("before any call", func(t *testing.T) {
		_, fake, code, out, errOut := driver(t, map[string]string{units.ManifestPath: "- unit: 1024-41-d\n  hand_written: true\n"}, nil, "1024-41-d")
		if code != 2 || out != "" || !strings.Contains(errOut, "M03") || calls(t, fake) != 0 {
			t.Errorf("exit %d, stdout %q, stderr %q, %d calls", code, out, errOut, calls(t, fake))
		}
	})
	t.Run("during a call", func(t *testing.T) {
		root, fake := prepare(t, nil, []string{output(`[]`, body)})
		write(t, fake, map[string]string{"hook-1": "rm '" + filepath.Join(root, "prompts", "extract-v1.md") + "'\n"})
		code, out, errOut := drive(t, command(t, root, fake, nil, "1024-41-d"))
		if code != 2 || out != "" || !strings.Contains(errOut, "prompts/extract-v1.md is missing") || calls(t, fake) != 1 {
			t.Errorf("exit %d, stdout %q, stderr %q, %d calls", code, out, errOut, calls(t, fake))
		}
		totalsOnly(t, out+errOut)
		noRawOutput(t, fake)
	})
	// The state checked before each call: a line for the next unit,
	// written while the first unit's call runs, stops the run before the
	// next call is paid for.
	t.Run("between calls", func(t *testing.T) {
		root, fake := prepare(t, nil, []string{output(`[]`, body), output(gUnplaced, gRecord)})
		write(t, fake, map[string]string{"hook-1": "printf '%s' '" + modelLine("1024-41-g") + "' >> '" + filepath.Join(root, filepath.FromSlash(units.ManifestPath)) + "'\n"})
		code, out, errOut := drive(t, command(t, root, fake, nil, "1024-41-d", "1024-41-g"))
		if code != 2 || out != "" || !strings.Contains(errOut, "M03") || calls(t, fake) != 1 {
			t.Errorf("exit %d, stdout %q, stderr %q, %d calls", code, out, errOut, calls(t, fake))
		}
		noRawOutput(t, fake)
	})
}

// TestRunCLIFails: a CLI that exits non-zero with no result (a refused
// flag, say) stops the run, said apart from a refused output, with no
// repair call.
func TestRunCLIFails(t *testing.T) {
	root, fake := prepare(t, nil, nil)
	write(t, fake, map[string]string{"exit-1": "7"})
	code, out, errOut := drive(t, command(t, root, fake, nil, "1024-41-d"))
	if code != 2 || out != "" || errOut != "run.sh: the claude CLI exited 7 with no result on unit 1024-41-d (attempt 1): a refused flag, or a call that failed; nothing more is run\n" || calls(t, fake) != 1 {
		t.Errorf("exit %d, stdout %q, stderr %q, %d calls", code, out, errOut, calls(t, fake))
	}
	totalsOnly(t, out+errOut)
	noRawOutput(t, fake)
}

// hangs makes the fake's first call hang: honoring TERM, or, with
// ignoreTerm, a call and child that ignore it, so only KILL ends them.
func hangs(t *testing.T, fake string, ignoreTerm bool) {
	write(t, fake, map[string]string{"hang-1": ""})
	if ignoreTerm {
		write(t, fake, map[string]string{"ignore-term-1": ""})
	}
}

// within waits for cmd, started. If it still runs after limit, a call
// nothing killed, it fails t and kills the fake's call and child itself,
// so the test ends.
func within(t *testing.T, cmd *exec.Cmd, fake string, limit time.Duration) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(limit):
		t.Errorf("run.sh still runs after %v: the call was never killed", limit)
		for _, f := range []string{"pid-1", "child-1"} {
			if pid, err := strconv.Atoi(strings.TrimSpace(read(t, filepath.Join(fake, f)))); err == nil {
				syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		return <-done
	}
}

// TestRunTimesOut: a call past CALL_TIMEOUT seconds gets TERM, then, if any
// of its process group is left after a short grace, KILL; the run stops.
func TestRunTimesOut(t *testing.T) {
	for _, ignoreTerm := range []bool{false, true} {
		t.Run("ignores TERM "+strconv.FormatBool(ignoreTerm), func(t *testing.T) {
			root, fake := prepare(t, nil, nil)
			hangs(t, fake, ignoreTerm)
			cmd := command(t, root, fake, []string{"CALL_TIMEOUT=1"}, "1024-41-d")
			var out, errb strings.Builder
			cmd.Stdout, cmd.Stderr = &out, &errb
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			err := within(t, cmd, fake, 30*time.Second)
			if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 2 || out.String() != "" ||
				errb.String() != "run.sh: the claude CLI timed out after 1 s on unit 1024-41-d (attempt 1); nothing more is run\n" || calls(t, fake) != 1 {
				t.Errorf("wait: %v, stdout %q, stderr %q, %d calls", err, out.String(), errb.String(), calls(t, fake))
			}
			gone(t, filepath.Join(fake, "pid-1"))
			gone(t, filepath.Join(fake, "child-1"))
			noRawOutput(t, fake)
		})
	}
}

// TestRunTerminated: SIGTERM to run.sh ends the call's process group (TERM,
// then KILL after a short grace), removes the call's directory and exits 2.
func TestRunTerminated(t *testing.T) {
	for _, ignoreTerm := range []bool{false, true} {
		t.Run("ignores TERM "+strconv.FormatBool(ignoreTerm), func(t *testing.T) {
			root, fake := prepare(t, nil, nil)
			hangs(t, fake, ignoreTerm)
			cmd := command(t, root, fake, nil, "1024-41-d")
			var out, errb strings.Builder
			cmd.Stdout, cmd.Stderr = &out, &errb
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			for i := 0; ; i++ {
				if _, err := os.Stat(filepath.Join(fake, "started-1")); err == nil {
					break
				}
				if i == 300 {
					cmd.Process.Kill()
					t.Fatal("the call never started")
				}
				time.Sleep(100 * time.Millisecond)
			}
			if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			err := within(t, cmd, fake, 30*time.Second)
			if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 2 || out.String() != "" || errb.String() != "" {
				t.Errorf("wait: %v; want exit 2, no output (stdout %q, stderr %q)", err, out.String(), errb.String())
			}
			gone(t, filepath.Join(fake, "pid-1"))
			gone(t, filepath.Join(fake, "child-1"))
			noRawOutput(t, fake)
		})
	}
}

// TestRunToolsMissing: run.sh exits 2, with no call, when it can't start:
// no CLI, no schema, or a CLI whose --version fails.
func TestRunToolsMissing(t *testing.T) {
	// A sha256 tool that fails: a command nothing in run.sh guards.
	stubs := t.TempDir()
	for _, n := range []string{"shasum", "sha256sum"} {
		write(t, stubs, map[string]string{n: "#!/bin/sh\necho 'no sha256 here' >&2\nexit 1\n"})
		if err := os.Chmod(filepath.Join(stubs, n), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name string
		set  func(root, fake string)
		env  []string
		say  string
	}{
		{"no CLI", nil, []string{"CLAUDE_BIN=/nonexistent/claude"}, "no claude CLI"},
		{"no schema", func(root, _ string) { os.Remove(filepath.Join(root, filepath.FromSlash(schemaJSON))) }, nil, "output.schema.json"},
		{"--version fails", func(_, fake string) { write(t, fake, map[string]string{"version-fails": ""}) }, nil, "--version"},
		// A command nothing guards fails: still 2, never 1 (a unit that
		// failed twice).
		{"a tool that fails", nil, []string{"PATH=" + stubs + ":" + os.Getenv("PATH")}, "no sha256 here"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, fake := prepare(t, nil, nil)
			if tc.set != nil {
				tc.set(root, fake)
			}
			code, out, errOut := drive(t, command(t, root, fake, tc.env, "1024-41-d"))
			if code != 2 || out != "" || !strings.Contains(errOut, tc.say) || calls(t, fake) != 0 {
				t.Errorf("exit %d, stdout %q, stderr %q, %d calls", code, out, errOut, calls(t, fake))
			}
		})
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
