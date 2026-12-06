// The eval's freeze test (plan step 10; ADR 0019, "Freeze, hash and
// checks"; design §2.5): once the freeze commit writes eval/freeze.sha256,
// it keeps the frozen files as frozen. Checks, by number (its messages name a check and
// a path, never key.yaml's content):
//
//  1. The freeze commit F's eval/freeze.sha256, and the tree's, are the
//     manifest of the frozen set, byte for byte: the five seed files, the
//     three fixture files, eval/judge-v1.md and every non-test .go file now
//     in internal/c1pattern, each line "<sha256>  <path>" (sha256sum's
//     form), sorted by path. A file added to, changed in or removed from
//     that set fails it, c1pattern's included (the cap).
//  2. The fixture hash, sha256 of F's manifest, equals eval/fixture-hash
//     and ADR 0019's "Fixture hash" line.
//
// F is the one commit in HEAD's history that adds eval/freeze.sha256
// (freezeCommit). No add, two adds, or no history fails every check.
//  3. eval/fixture-src/ holds exactly its three files, and no other file
//     under eval/ has a base name that, lowercased, starts with "key.".
//
// Checks 4 to 7 (key.yaml against selection.yaml, markers resolving, draw
// -check, and their retirement once a source moves past drawn_against)
// arrive with the freeze commit, which this scaffold is built for. Until
// any of what the freeze commit writes exists, the test skips on the
// committed tree and checks itself on a scratch one; after, a missing
// manifest fails check 1.
package eval_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The frozen set, by slash path from the repo root; c1pattern's files are
// found at test time.
var frozen = []string{
	"eval/fixture-src/applicability.yaml",
	"eval/fixture-src/key.yaml",
	"eval/fixture-src/spec.md",
	"eval/judge-v1.md",
	"eval/seed/beacon.json",
	"eval/seed/eligible.yaml",
	"eval/seed/provenance.yaml",
	"eval/seed/round.txt",
	"eval/seed/selection.yaml",
}

const (
	manifestPath = "eval/freeze.sha256"
	hashPath     = "eval/fixture-hash"
	c1patternDir = "internal/c1pattern"
)

// adrLine is the one form every reader of the ADR's fixture hash uses.
var adrLine = regexp.MustCompile("(?m)^- \\*\\*Fixture hash:\\*\\* `([0-9a-f]{64})`$")

// frozenSet is the frozen set under root: the fixed files and c1pattern's
// non-test .go files, sorted.
func frozenSet(root string) ([]string, error) {
	ents, err := os.ReadDir(filepath.Join(root, c1patternDir))
	if err != nil {
		return nil, err
	}
	set := slices.Clone(frozen)
	for _, e := range ents {
		if n := e.Name(); strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, "_test.go") {
			set = append(set, path.Join(c1patternDir, n))
		}
	}
	slices.Sort(set)
	return set, nil
}

// manifest is the manifest of the frozen set under root, as the freeze
// commit writes it.
func manifest(root string) ([]byte, error) {
	set, err := frozenSet(root)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	for _, p := range set {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(sum[:]), p)
	}
	return b.Bytes(), nil
}

// freezeCommit is F, the freeze commit, in the git history of root: the
// one commit reachable from HEAD that adds eval/freeze.sha256, a rename
// counting as an add (design §2.4; the chief of staff's Round 15, F50). On
// the branch it is the freeze commit; on main and later PRs, PR A's squash
// commit, which adds the same blob. Without the history (a shallow clone,
// no repo) there is none, and every check fails rather than skips.
func freezeCommit(root string) (string, error) {
	cmd := exec.Command("git", "log", "--diff-filter=A", "--no-renames", "--format=%H", "--", manifestPath)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("no freeze commit: git log: %v (the checks need the full history; CI fetches it)", err)
	}
	switch cs := strings.Fields(string(out)); len(cs) {
	case 1:
		return cs[0], nil
	case 0:
		return "", fmt.Errorf("no freeze commit: no commit adds %s", manifestPath)
	default:
		return "", fmt.Errorf("%d commits add %s; the freeze commit adds it once", len(cs), manifestPath)
	}
}

// diffLines adds check 1's detail: where the manifest got differs from
// want, the frozen set's manifest, line by line, when a line says it.
func diffLines(fault func(int, string, ...any), got, want []byte) {
	gl, wl := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	for _, l := range wl {
		if !slices.Contains(gl, l) {
			fault(1, "%s: the manifest's line for %s is not the file's", manifestPath, l[min(len(l), 66):])
		}
	}
	for _, l := range gl {
		if !slices.Contains(wl, l) && len(l) > 66 && !slices.ContainsFunc(wl, func(w string) bool { return strings.HasSuffix(w, "  "+l[66:]) }) {
			fault(1, "%s lists %s, which is not in the frozen set", manifestPath, l[66:])
		}
	}
}

// checkFrozen is checks 1 to 3 on the tree at root, frozen: each fault,
// numbered. Checks 1 and 2 compare with the freeze commit F's manifest,
// read from git, never with the tree's alone (R11 H4), so a later commit
// that edits a frozen file with the manifest, the hash and the ADR line
// still fails.
func checkFrozen(root string) []string {
	var faults []string
	fault := func(c int, format string, a ...any) {
		faults = append(faults, fmt.Sprintf("check %d: ", c)+fmt.Sprintf(format, a...))
	}
	f, err := freezeCommit(root)
	if err != nil {
		for c := 1; c <= 3; c++ {
			fault(c, "%v", err)
		}
		return faults
	}
	cmd := exec.Command("git", "show", f+":"+manifestPath)
	cmd.Dir = root
	frozenM, err := cmd.Output()
	if err != nil {
		for c := 1; c <= 3; c++ {
			fault(c, "the freeze commit %s's %s: %v", f[:12], manifestPath, err)
		}
		return faults
	}
	want, err := manifest(root)
	if err != nil {
		fault(1, "%v", err)
	} else if !bytes.Equal(frozenM, want) {
		// Any difference is drift, so one manifest certifies one set of
		// bytes.
		fault(1, "the freeze commit's %s is not the frozen set's manifest, byte for byte", manifestPath)
		diffLines(fault, frozenM, want)
	}
	if got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(manifestPath))); err != nil {
		fault(1, "%s: %v", manifestPath, err)
	} else if want != nil && !bytes.Equal(got, want) {
		fault(1, "%s is not the frozen set's manifest, byte for byte", manifestPath)
		diffLines(fault, got, want)
	}

	sum := sha256.Sum256(frozenM)
	h := hex.EncodeToString(sum[:])
	if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(hashPath))); err != nil || string(b) != h+"\n" {
		fault(2, "%s is not the freeze commit's manifest's sha256 and a newline", hashPath)
	}
	adrs, _ := filepath.Glob(filepath.Join(root, "docs", "adr", "0019-*.md"))
	if len(adrs) != 1 {
		fault(2, "no one ADR 0019 in docs/adr")
	} else if b, err := os.ReadFile(adrs[0]); err != nil {
		fault(2, "%v", err)
	} else if m := adrLine.FindAllSubmatch(b, -1); len(m) != 1 || string(m[0][1]) != h {
		fault(2, "ADR 0019's Fixture hash line is not the freeze commit's manifest's sha256")
	}

	ents, err := os.ReadDir(filepath.Join(root, "eval", "fixture-src"))
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	if err != nil || !slices.Equal(names, []string{"applicability.yaml", "key.yaml", "spec.md"}) {
		fault(3, "eval/fixture-src holds %v; want exactly applicability.yaml, key.yaml and spec.md", names)
	}
	filepath.WalkDir(filepath.Join(root, "eval"), func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(root, p)
		if err == nil && !d.IsDir() && strings.HasPrefix(strings.ToLower(d.Name()), "key.") && filepath.ToSlash(rel) != "eval/fixture-src/key.yaml" {
			fault(3, "%s: the only key file under eval/ is eval/fixture-src/key.yaml", filepath.ToSlash(rel))
		}
		return nil
	})
	return faults
}

// freezeCheck is the freeze test on the tree at root: whether it is
// frozen, and if so checks 1 to 3's faults. It is frozen once any of what
// the freeze commit writes exists (the chief of staff's Round 13, F2): the
// manifest, eval/fixture-hash, or ADR 0019's "Fixture hash" line holding a
// hash. So a manifest deleted after the freeze fails check 1, not skips.
func freezeCheck(root string) (frozen bool, faults []string) {
	for _, p := range []string{manifestPath, hashPath} {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p))); err == nil {
			frozen = true
		}
	}
	adrs, _ := filepath.Glob(filepath.Join(root, "docs", "adr", "0019-*.md"))
	for _, a := range adrs {
		if b, err := os.ReadFile(a); err == nil && adrLine.Match(b) {
			frozen = true
		}
	}
	if !frozen {
		return false, nil
	}
	return true, checkFrozen(root)
}

// TestFreeze runs the checks on the committed tree once it is frozen.
func TestFreeze(t *testing.T) {
	frozen, faults := freezeCheck("..")
	if !frozen {
		t.Skipf("not frozen yet: the freeze commit writes %s, %s and ADR 0019's hash line (ADR 0019)", manifestPath, hashPath)
	}
	for _, f := range faults {
		t.Error(f)
	}
}

// TestAMissingManifestFailsOnceFrozen (Round 13, F2): with any freeze
// marker left, a tree with no manifest is frozen and fails check 1; with
// none, as before the freeze commit (the ADR's placeholder line), it isn't
// frozen and the test skips.
func TestAMissingManifestFailsOnceFrozen(t *testing.T) {
	for _, tc := range []struct {
		name   string
		remove []string
		adr    string
		frozen bool
	}{
		{"fixture-hash and the ADR line left", []string{manifestPath}, "", true},
		{"the ADR line left", []string{manifestPath, hashPath}, "", true},
		{"fixture-hash left", []string{manifestPath}, "- **Fixture hash:** `<64 lowercase hex, written by the freeze commit>`\n", true},
		{"none left", []string{manifestPath, hashPath}, "- **Fixture hash:** `<64 lowercase hex, written by the freeze commit>`\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := frozenTree(t)
			for _, p := range tc.remove {
				if err := os.Remove(filepath.Join(root, filepath.FromSlash(p))); err != nil {
					t.Fatal(err)
				}
			}
			if tc.adr != "" {
				if err := os.WriteFile(filepath.Join(root, "docs", "adr", "0019-the-eval-freeze.md"), []byte(tc.adr), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			frozen, faults := freezeCheck(root)
			if frozen != tc.frozen || frozen && !strings.Contains(strings.Join(faults, "\n"), "check 1: "+manifestPath) {
				t.Errorf("frozen %t, faults %q; want frozen %t and, if frozen, check 1 naming %s", frozen, faults, tc.frozen, manifestPath)
			}
		})
	}
}

// frozenTree is a tree made here, frozen as the freeze commit freezes
// one: the frozen set, a c1pattern file and its test, the manifest, the
// fixture hash and ADR 0019's line.
func frozenTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	put := func(p, s string) {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range frozen {
		put(p, "content of "+p+"\n")
	}
	put(c1patternDir+"/c1pattern.go", "package c1pattern\n")
	put(c1patternDir+"/c1pattern_test.go", "package c1pattern_test\n")
	m, err := manifest(root)
	if err != nil {
		t.Fatal(err)
	}
	put(manifestPath, string(m))
	sum := sha256.Sum256(m)
	h := hex.EncodeToString(sum[:])
	put(hashPath, h+"\n")
	put("docs/adr/0019-the-eval-freeze.md", "# 0019\n\n- **Fixture hash:** `"+h+"`\n")
	if err := git(root, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	if err := commitAll(root, "the freeze commit"); err != nil {
		t.Fatal(err)
	}
	return root
}

// git runs git with args in dir, as a test user.
func git(dir string, args ...string) error {
	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %v\n%s", args, err, out)
	}
	return nil
}

// commitAll commits everything in dir.
func commitAll(dir, msg string) error {
	if err := git(dir, "add", "-A"); err != nil {
		return err
	}
	return git(dir, "commit", "-q", "-m", msg)
}

// refreeze writes, as a later commit, the manifest, eval/fixture-hash and
// ADR 0019's line for the tree at root as it is now: a coordinated edit.
func refreeze(root string) error {
	m, err := manifest(root)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(m)
	h := hex.EncodeToString(sum[:])
	for p, s := range map[string]string{manifestPath: string(m), hashPath: h + "\n", "docs/adr/0019-the-eval-freeze.md": "# 0019\n\n- **Fixture hash:** `" + h + "`\n"} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(p)), []byte(s), 0o644); err != nil {
			return err
		}
	}
	return commitAll(root, "refreeze")
}

// TestTheFrozenSet (design §2.4; the chief of staff's Round 15, F50): the
// manifest enumerates the five seed files, provenance.yaml among them, the
// three fixture files, the judge prompt, and every non-test .go file now
// in internal/c1pattern, so an added file is an extra line.
func TestTheFrozenSet(t *testing.T) {
	root := frozenTree(t)
	if err := putIn(root, "internal/c1pattern/more.go"); err != nil {
		t.Fatal(err)
	}
	got, err := frozenSet(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"eval/fixture-src/applicability.yaml", "eval/fixture-src/key.yaml", "eval/fixture-src/spec.md",
		"eval/judge-v1.md",
		"eval/seed/beacon.json", "eval/seed/eligible.yaml", "eval/seed/provenance.yaml", "eval/seed/round.txt", "eval/seed/selection.yaml",
		"internal/c1pattern/c1pattern.go", "internal/c1pattern/more.go",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the frozen set %v; want %v", got, want)
	}
}

// putIn writes an empty file at slash path p under root.
func putIn(root, p string) error {
	full := filepath.Join(root, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, nil, 0o644)
}

// editManifest rewrites the manifest under root, its lines edited by f.
func editManifest(root string, f func([]string) []string) error {
	p := filepath.Join(root, filepath.FromSlash(manifestPath))
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	ls := f(strings.Split(strings.TrimSuffix(string(b), "\n"), "\n"))
	return os.WriteFile(p, []byte(strings.Join(ls, "\n")+"\n"), 0o644)
}

// TestFreezeChecksAScratchTree: on a tree made here, frozen as the freeze
// commit freezes one, the checks pass; then each kind of drift fails its
// check: a frozen file edited, a c1pattern file added, a manifest whose
// bytes differ in any way, a hash line that disagrees, a fourth fixture
// file and any other key file.
func TestFreezeChecksAScratchTree(t *testing.T) {
	if f := checkFrozen(frozenTree(t)); f != nil {
		t.Fatalf("a frozen tree: %v", f)
	}
	for _, tc := range []struct {
		name string
		edit func(root string) error
		say  string
	}{
		{"a frozen file edited", func(r string) error {
			return os.WriteFile(filepath.Join(r, "eval", "judge-v1.md"), []byte("edited\n"), 0o644)
		}, "check 1: eval/freeze.sha256: the manifest's line for eval/judge-v1.md"},
		{"a c1pattern file added", func(r string) error {
			return os.WriteFile(filepath.Join(r, "internal", "c1pattern", "more.go"), []byte("package c1pattern\n"), 0o644)
		}, "internal/c1pattern/more.go"},
		{"a c1pattern file edited", func(r string) error {
			return os.WriteFile(filepath.Join(r, "internal", "c1pattern", "c1pattern.go"), []byte("package c1pattern // new\n"), 0o644)
		}, "internal/c1pattern/c1pattern.go"},
		{"a test file added is not frozen", func(r string) error {
			return os.WriteFile(filepath.Join(r, "internal", "c1pattern", "more_test.go"), []byte("package c1pattern\n"), 0o644)
		}, ""},
		{"fixture-hash disagrees", func(r string) error {
			return os.WriteFile(filepath.Join(r, "eval", "fixture-hash"), []byte(strings.Repeat("0", 64)+"\n"), 0o644)
		}, "check 2: eval/fixture-hash"},
		{"the ADR line disagrees", func(r string) error {
			return os.WriteFile(filepath.Join(r, "docs", "adr", "0019-the-eval-freeze.md"), []byte("- **Fixture hash:** `"+strings.Repeat("0", 64)+"`\n"), 0o644)
		}, "check 2: ADR 0019"},
		{"a fourth fixture file", func(r string) error {
			return os.WriteFile(filepath.Join(r, "eval", "fixture-src", ".gitkeep"), nil, 0o644)
		}, "check 3: eval/fixture-src holds"},
		{"a second key.yaml", func(r string) error {
			if err := os.MkdirAll(filepath.Join(r, "eval", "fixture"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(r, "eval", "fixture", "key.yaml"), nil, 0o644)
		}, "check 3: eval/fixture/key.yaml"},
		// Round 13, F6: any key.* file but the fixture's, in any case.
		{"a KEY.YAML", func(r string) error { return putIn(r, "eval/runs/KEY.YAML") }, "check 3: eval/runs/KEY.YAML"},
		{"a key.yml", func(r string) error { return putIn(r, "eval/key.yml") }, "check 3: eval/key.yml"},
		{"a key.yaml.bak", func(r string) error { return putIn(r, "eval/fixture-src-old/key.yaml.bak") }, "check 3: eval/fixture-src-old/key.yaml.bak"},
		{"a Key.json beside the fixture", func(r string) error { return putIn(r, "eval/seed/Key.json") }, "check 3: eval/seed/Key.json"},
		{"keys.yaml is no key file", func(r string) error { return putIn(r, "eval/seed/keys.yaml") }, ""},
		{"monkey.yaml is no key file", func(r string) error { return putIn(r, "eval/monkey.yaml") }, ""},
		// Round 13, F1: the manifest's bytes, not just its lines.
		{"the manifest's lines reordered", func(r string) error {
			return editManifest(r, func(ls []string) []string { ls[0], ls[1] = ls[1], ls[0]; return ls })
		}, "check 1: eval/freeze.sha256 is not the frozen set's manifest, byte for byte"},
		{"a line twice", func(r string) error {
			return editManifest(r, func(ls []string) []string { return append(ls, ls[0]) })
		}, "check 1: eval/freeze.sha256 is not the frozen set's manifest, byte for byte"},
		{"a comment line", func(r string) error {
			return editManifest(r, func(ls []string) []string { return append([]string{"# frozen"}, ls...) })
		}, "check 1: eval/freeze.sha256 is not the frozen set's manifest, byte for byte"},
		{"a trailing blank line", func(r string) error {
			return editManifest(r, func(ls []string) []string { return append(ls, "") })
		}, "check 1: eval/freeze.sha256 is not the frozen set's manifest, byte for byte"},
		{"a stale second hash", func(r string) error {
			return editManifest(r, func(ls []string) []string {
				return append(ls, strings.Repeat("0", 64)+ls[0][64:])
			})
		}, "check 1: eval/freeze.sha256 is not the frozen set's manifest, byte for byte"},
		{"no manifest", func(r string) error {
			return os.Remove(filepath.Join(r, filepath.FromSlash(manifestPath)))
		}, "check 1: eval/freeze.sha256"},
		// Every check compares with the freeze commit F's values (design
		// §2.4; R11 H4), F found by its one add (the chief of staff's Round
		// 15, F50): a later commit that edits a frozen file together with the
		// manifest, the hash and the ADR line still fails.
		{"a later commit edits a file, the manifest, the hash and the ADR line", func(r string) error {
			if err := os.WriteFile(filepath.Join(r, "eval", "judge-v1.md"), []byte("edited\n"), 0o644); err != nil {
				return err
			}
			return refreeze(r)
		}, "check 1: the freeze commit's eval/freeze.sha256 is not the frozen set's manifest, byte for byte"},
		{"a later commit edits a file, the manifest, the hash and the ADR line: check 2", func(r string) error {
			if err := os.WriteFile(filepath.Join(r, "eval", "judge-v1.md"), []byte("edited\n"), 0o644); err != nil {
				return err
			}
			return refreeze(r)
		}, "check 2: eval/fixture-hash is not the freeze commit's manifest's sha256"},
		{"the manifest deleted and added again", func(r string) error {
			if err := git(r, "rm", "-q", manifestPath); err != nil {
				return err
			}
			if err := commitAll(r, "delete"); err != nil {
				return err
			}
			return refreeze(r)
		}, "check 1: 2 commits add eval/freeze.sha256"},
		{"the manifest renamed and back", func(r string) error {
			if err := git(r, "mv", manifestPath, "eval/freeze.txt"); err != nil {
				return err
			}
			if err := commitAll(r, "rename"); err != nil {
				return err
			}
			if err := git(r, "mv", "eval/freeze.txt", manifestPath); err != nil {
				return err
			}
			return commitAll(r, "rename back")
		}, "check 3: 2 commits add eval/freeze.sha256"},
		{"no history", func(r string) error {
			return os.RemoveAll(filepath.Join(r, ".git"))
		}, "check 2: no freeze commit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := frozenTree(t)
			if err := tc.edit(root); err != nil {
				t.Fatal(err)
			}
			f := checkFrozen(root)
			if tc.say == "" && f != nil || tc.say != "" && !strings.Contains(strings.Join(f, "\n"), tc.say) {
				t.Errorf("faults %q; want one saying %q", f, tc.say)
			}
		})
	}
}
