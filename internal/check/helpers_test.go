// Helpers for check's tests: corpus roots holding the committed L0 (the
// rules read real anchors, so a test record quotes real text), the source
// table as internal/ecfr passes it, records built from the gate fixture,
// and running Main.
package check

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

const (
	goMod    = "module github.com/okja-engineering/reg-corpus\n\ngo 1.27\n"
	notRoot  = "regcorpus check: %s is not a corpus root"
	usageTop = "usage: regcorpus check --corpus [--complete] [--root DIR] [--tree TREE-ISH]"
	srcDir   = "sources/ecfr/title-12"
)

// The source table as ecfr.Corpus builds it (check can't import ecfr,
// which imports check): 1024.41 with Supplement I's comments, and the
// cite-only 1024.30 and 1024.31. cmd/regcorpus's tests run check through
// ecfr.CheckMain on the real table.
var (
	src41   = l0.Source{Dir: srcDir + "/1024.41", CFR: "12 CFR 1024.41", Tier: meta.TierLaw, Role: meta.RoleInventoried, Section: "1024.41", Name: "1024.41"}
	srcSupp = l0.Source{
		Dir: srcDir + "/supplement-i/41", CFR: "12 CFR Part 1024, Supplement I, Section 1024.41", Tier: meta.TierRegulatorInterpretation,
		Role: meta.RoleInventoried, Section: "Supplement I to Part 1024", Name: "supplement-i/41",
		Form: l0.FormComments, Interprets: &src41,
	}
	src30 = l0.Source{Dir: srcDir + "/1024.30", CFR: "12 CFR 1024.30", Tier: meta.TierLaw, Role: meta.RoleCiteOnly, Section: "1024.30", Name: "1024.30"}
	src31 = l0.Source{Dir: srcDir + "/1024.31", CFR: "12 CFR 1024.31", Tier: meta.TierLaw, Role: meta.RoleCiteOnly, Section: "1024.31", Name: "1024.31", Form: l0.FormDefinitions}
)

func table(root string) lookup.Corpus {
	return lookup.Corpus{Root: root, Dir: srcDir, Sources: []lookup.Source{
		{Name: "1024.41", Stored: src41, Comments: &lookup.Source{Name: "supplement-i/41", Stored: srcSupp}},
		{Name: "1024.30", Stored: src30},
		{Name: "1024.31", Stored: src31},
	}}
}

// record is the gate fixture: a text-verified obligation quoting 1024.30's
// committed L0, which C6 passes once verify.log has logLine for it.
var gate = func() string {
	b, err := os.ReadFile(filepath.Join("testdata", "gate", "RX-41-TEST-01.yaml"))
	if err != nil {
		panic(err)
	}
	return string(b)
}()

// recordAs is the gate fixture with id id.
func recordAs(id string) string {
	return strings.Replace(gate, "id: RX-41-TEST-01\n", "id: "+id+"\n", 1)
}

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// logLine is the verify.log line the gate fixture's verification matches.
func logLine(id, hash string) string {
	return id + ", 1, " + hash + ", tester, 2026-11-21, proposal_review\n"
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, body := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// corpus builds a corpus root (go.mod declaring this module, stages/, and
// this checkout's sources/, which holds only committed files) holding
// files, keyed by slash path.
func corpus(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	corpusIn(t, root, files)
	return root
}

// corpusIn makes dir, which must not hold sources/, a corpus root holding
// files, and stage 02's two manifests as an extraction leaves them
// complete (extracted), unless files holds its own.
func corpusIn(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	if err := os.CopyFS(filepath.Join(dir, "sources"), os.DirFS(filepath.Join("..", "..", "sources"))); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"go.mod": goMod, "stages/01-fetch-parse/CONTRACT.md": "x\n"})
	write(t, dir, extracted)
	write(t, dir, files)
}

// committedUnits is the committed units.yaml.
var committedUnits = func() string {
	b, err := os.ReadFile(filepath.Join("..", "..", unitsFile))
	if err != nil {
		panic(err)
	}
	return string(b)
}()

// unitIDs is the committed units.yaml's units, in order.
var unitIDs = func() []string {
	var out []string
	for _, l := range strings.Split(committedUnits, "\n") {
		if u, ok := strings.CutPrefix(l, "- unit: "); ok {
			out = append(out, u)
		}
	}
	return out
}()

// handWritten is a manifest with a hand_written line for each of ids.
func handWritten(ids ...string) string {
	var b strings.Builder
	for _, id := range ids {
		b.WriteString("- unit: " + id + "\n  hand_written: true\n")
	}
	return b.String()
}

// extracted is stage 02's manifests when extraction is complete: the
// committed units.yaml, and a manifest line for each of its units (each
// hand_written, so it lists no staged ID): C6 extraction passes.
var extracted = map[string]string{unitsFile: committedUnits, extractedLog: handWritten(unitIDs...)}

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Main(table, args, &out, &errb)
	return code, out.String(), errb.String()
}

// lines runs check with args and returns exit code and stdout lines; stderr
// must be empty.
func lines(t *testing.T, args ...string) (int, []string) {
	t.Helper()
	code, out, errOut := run(t, args...)
	if errOut != "" {
		t.Fatalf("stderr %q, want empty", errOut)
	}
	ls := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	noteLines(ls)
	return code, ls
}

func want(t *testing.T, gotCode int, got []string, wantCode int, wantLines ...string) {
	t.Helper()
	if wantCode == 0 {
		wantLines = []string{"C6 ok"}
	}
	if gotCode != wantCode || strings.Join(got, "\n") != strings.Join(wantLines, "\n") {
		t.Fatalf("exit %d, stdout:\n%s\nwant exit %d, stdout:\n%s",
			gotCode, strings.Join(got, "\n"), wantCode, strings.Join(wantLines, "\n"))
	}
}

// check runs mode's flags on root and holds the result to code and lines.
func check(t *testing.T, root string, flags []string, code int, wantLines ...string) {
	t.Helper()
	c, got := lines(t, append(flags, "--root", root)...)
	want(t, c, got, code, wantLines...)
}

// checkReaders holds both readers to code and lines under flags: the
// working tree at root (LoadDir), then root committed as a git tree
// (LoadTree), since `check --tree T` is `check` on a clean checkout of T.
// root's every file is committed, so it must hold none git can't add.
func checkReaders(t *testing.T, root string, flags []string, code int, wantLines ...string) {
	t.Helper()
	check(t, root, flags, code, wantLines...)
	if _, err := os.Lstat(filepath.Join(root, ".git")); err != nil {
		gitT(t, root, "init", "-q")
	}
	gitT(t, root, "add", "-A")
	check(t, root, append(append([]string{}, flags...), "--tree", gitT(t, root, "write-tree")), code, wantLines...)
}

var (
	corpusFlags  = []string{"--corpus"}
	stagingFlags = []string{"--staging"}
)

func mklink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

// gitT runs git in dir and returns its trimmed stdout.
func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// repo builds a corpus with files and commits it in a new git repo.
func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := corpus(t, files)
	gitT(t, root, "init", "-q")
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "-m", "base")
	return root
}
