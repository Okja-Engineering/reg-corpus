// Tests for the file helpers C6 and the steps 14–15 PR share (ADR 0021,
// decision 12): a record file's name, what staging/ may hold, and where an
// inventoried section's inventory file is.
package registry_test

import (
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func TestRecordFileID(t *testing.T) {
	if id, ok := registry.RecordFileID("RX-41-TEST-01.yaml"); !ok || id != "RX-41-TEST-01" {
		t.Errorf("RecordFileID(RX-41-TEST-01.yaml) = %q, %v", id, ok)
	}
	for _, name := range []string{"RX-41-TEST-01.yml", "RX-41-TEST-01.YAML", "RX-41-TEST-01.Yaml", "rx-41-test-01.yaml",
		"RX-41-TEST-1.yaml", "RX-41-TEST-01.yaml.bak", "RX-41-TEST-01", ".yaml", "notes.txt", "RX-41-TEST-01 .yaml"} {
		if id, ok := registry.RecordFileID(name); ok || id != "" {
			t.Errorf("RecordFileID(%q) = %q, %v", name, id, ok)
		}
	}
}

func TestInventoryPath(t *testing.T) {
	if got := registry.InventoryPath("1024.41"); got != "registry/inventory/1024.41.yaml" {
		t.Errorf("InventoryPath = %q", got)
	}
}

// entries lists a directory of m.
func entries(t *testing.T, m fstest.MapFS) []fs.DirEntry {
	t.Helper()
	ents, err := fs.ReadDir(m, "staging")
	if err != nil {
		t.Fatal(err)
	}
	return ents
}

// TestStagedIDs: staging/ holds a regular .gitkeep and regular files named
// <ID>.yaml; every other entry is refused (Z01), and a .gitkeep that isn't a
// regular file is Z02. An entry is named only when its name is plain.
func TestStagedIDs(t *testing.T) {
	file := &fstest.MapFile{Data: []byte("x\n")}
	link := &fstest.MapFile{Data: []byte("target"), Mode: fs.ModeSymlink}
	t.Run("accepted", func(t *testing.T) {
		ids, err := registry.StagedIDs(entries(t, fstest.MapFS{
			"staging/.gitkeep": file, "staging/RX-41-A-01.yaml": file, "staging/RX-41-B-02.yaml": file,
		}))
		if err != nil || !slices.Equal(ids, []registry.ID{"RX-41-A-01", "RX-41-B-02"}) {
			t.Errorf("StagedIDs = %v, %v", ids, err)
		}
	})
	t.Run("refused", func(t *testing.T) {
		ids, err := registry.StagedIDs(entries(t, fstest.MapFS{
			"staging/RX-41-A-01.yaml":      file,
			"staging/notes.txt":            file,
			"staging/RX-41-A-02.yml":       file,
			"staging/RX-41-A-03.YAML":      file,
			"staging/rx-41-a-04.yaml":      file,
			"staging/RX-41-A-05.yaml/x":    file, // a subdirectory with the name of a record file
			"staging/RX-41-A-06.yaml":      link,
			"staging/\x1b[31mRX-41-A.yaml": file,
		}))
		if !slices.Equal(ids, []registry.ID{"RX-41-A-01"}) {
			t.Errorf("ids %v", ids)
		}
		se, ok := err.(*registry.SchemaError)
		if !ok {
			t.Fatalf("error %v", err)
		}
		var got []string
		for _, p := range se.Problems {
			got = append(got, p.Path+" "+p.Code+" "+p.Msg)
		}
		const z01 = " Z01 staging/ holds only .gitkeep and regular files named <ID>.yaml"
		want := []string{"<entry 1>" + z01, "RX-41-A-02.yml" + z01, "RX-41-A-03.YAML" + z01, "RX-41-A-05.yaml" + z01,
			"RX-41-A-06.yaml" + z01, "notes.txt" + z01, "rx-41-a-04.yaml" + z01}
		if !slices.Equal(got, want) {
			t.Errorf("problems\n%q\nwant\n%q", got, want)
		}
	})
	for name, gitkeep := range map[string]fstest.MapFS{
		"a directory .gitkeep": {"staging/.gitkeep/x": file},
		"a symlink .gitkeep":   {"staging/.gitkeep": link},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := registry.StagedIDs(entries(t, gitkeep))
			se, ok := err.(*registry.SchemaError)
			if !ok || len(se.Problems) != 1 || se.Problems[0].Path != ".gitkeep" || se.Problems[0].Code != "Z02" ||
				se.Problems[0].Msg != ".gitkeep is not a regular file" {
				t.Errorf("error %v", err)
			}
		})
	}
	t.Run("empty", func(t *testing.T) {
		if ids, err := registry.StagedIDs(nil); ids != nil || err != nil {
			t.Errorf("StagedIDs(nil) = %v, %v", ids, err)
		}
	})
}
