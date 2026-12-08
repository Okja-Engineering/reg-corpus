// Helpers for extract's command tests: a corpus root holding the committed
// L0 and units.yaml, the fixture goldens (testdata/golden, staged as stage
// 02 stages them before the first call), and a fixture prompt; running Main
// on it; and the bytes of every file under it, to show nothing was written.
package extract_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/extract"
	"github.com/okja-engineering/reg-corpus/internal/units"
)

const (
	repo     = "../.."
	goMod    = "module github.com/okja-engineering/reg-corpus\n\ngo 1.27\n"
	prompt   = "A fixture system prompt.\n"
	goldenD  = "RX-41-D-01" // the fixture golden obligation, its action at 1024-41-d
	goldenB3 = "RX-41-B3-01"
)

// goldens is the fixture goldens, by file name.
var goldens = func() map[string]string {
	ents, err := os.ReadDir(filepath.Join("testdata", "golden"))
	if err != nil {
		panic(err)
	}
	out := map[string]string{}
	for _, e := range ents {
		b, err := os.ReadFile(filepath.Join("testdata", "golden", e.Name()))
		if err != nil {
			panic(err)
		}
		out[e.Name()] = string(b)
	}
	return out
}()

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

// fixture is a corpus root: go.mod, stages/, this checkout's sources/ and
// units.yaml, the fixture goldens in stages/02-extract/golden/ and staged,
// and a fixture prompts/extract-v1.md; then files, by slash path.
func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "sources"), os.DirFS(filepath.Join(repo, "sources"))); err != nil {
		t.Fatal(err)
	}
	u, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(units.UnitsPath)))
	if err != nil {
		t.Fatal(err)
	}
	base := map[string]string{
		"go.mod":                            goMod,
		"stages/01-fetch-parse/CONTRACT.md": "x\n",
		units.UnitsPath:                     string(u),
		"prompts/extract-v1.md":             prompt,
		"staging/.gitkeep":                  "",
	}
	for name, body := range goldens {
		base["stages/02-extract/golden/"+name] = body
		base["staging/"+name] = body
	}
	write(t, root, base)
	write(t, root, files)
	return root
}

// run runs extract's Main in root with args.
func run(t *testing.T, root string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = extract.Main(ecfr.Corpus, root, args, &out, &errb)
	return code, out.String(), errb.String()
}

// files is every regular file under root but sources/, by slash path.
func files(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == "sources" {
			return filepath.SkipDir
		}
		if d.Type().IsRegular() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			out[rel] = string(b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// unchanged fails t unless root's files are before's.
func unchanged(t *testing.T, root string, before map[string]string) {
	t.Helper()
	after := files(t, root)
	for p, b := range before {
		if a, ok := after[p]; !ok || a != b {
			t.Errorf("%s changed or removed", p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			t.Errorf("%s written", p)
		}
	}
}
