// Fuzz tests (design section 8, test 13): seeded with the goldens and the
// failure rows. `go test` runs the seeds only; `go test -fuzz` explores.
package registry_test

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func seed(f *testing.F, glob string) {
	files, err := filepath.Glob(glob)
	if err != nil || len(files) == 0 {
		f.Fatalf("no seeds at %s: %v", glob, err)
	}
	for _, p := range files {
		f.Add(fixture(f, p[len("testdata/"):]))
	}
}

// FuzzParseRecord: ParseRecord never panics, and a record it returns is one
// Validate accepts, whose iterators run, and whose JSON reads back as it.
func FuzzParseRecord(f *testing.F) {
	seed(f, "testdata/records/*.yaml")
	for _, row := range failRows() {
		f.Add([]byte(row.src))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		r, err := registry.ParseRecord(data)
		if err != nil {
			if r != nil {
				t.Fatal("a record and an error")
			}
			if _, ok := err.(*registry.SchemaError); !ok {
				t.Fatalf("error %T", err)
			}
			return
		}
		if err := registry.Validate(r); err != nil {
			t.Fatalf("Validate refuses what ParseRecord returned: %v", err)
		}
		for range r.CitedFields() {
		}
		_ = r.Anchors()
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		back, err := registry.ParseRecord(b)
		if err != nil {
			t.Fatalf("ParseRecord(json): %v\n%s", err, b)
		}
		if !reflect.DeepEqual(back, r) {
			t.Fatalf("round trip differs:\n%#v\n%#v", back, r)
		}
		// MarshalRecord's invariant (plan step 15; ADR 0022): its block
		// YAML reads back as the record too.
		y, err := registry.MarshalRecord(*r)
		if err != nil {
			t.Fatalf("MarshalRecord: %v", err)
		}
		if back, err = registry.ParseRecord(y); err != nil {
			t.Fatalf("ParseRecord(MarshalRecord): %v\n%s", err, y)
		}
		if !reflect.DeepEqual(back, r) {
			t.Fatalf("MarshalRecord's round trip differs:\n%#v\n%#v", back, r)
		}
	})
}

// FuzzParseInventory: ParseInventory never panics, and returns an inventory
// or a *SchemaError, never both; an inventory it returns is one Validate
// accepts, and Entry finds each of its entries as written.
func FuzzParseInventory(f *testing.F) {
	seed(f, "testdata/inventory/*.yaml")
	for _, row := range inventoryRows() {
		f.Add([]byte(row.src))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		inv, err := registry.ParseInventory(data)
		if (inv == nil) == (err == nil) {
			t.Fatalf("inventory %v, error %v", inv, err)
		}
		if err != nil {
			if _, ok := err.(*registry.SchemaError); !ok {
				t.Fatalf("error %T", err)
			}
			return
		}
		if err := inv.Validate(); err != nil {
			t.Fatalf("Validate refuses what ParseInventory returned: %v", err)
		}
		for _, e := range inv.Entries {
			if got, ok := inv.Entry(e.Anchor); !ok || !reflect.DeepEqual(got, e) {
				t.Fatalf("Entry(%s) = %+v, %v; want %+v", e.Anchor, got, ok, e)
			}
		}
		// MarshalInventory's invariant (plan step 14; ADR 0022): what it
		// writes reads back as the same inventory.
		b, err := registry.MarshalInventory(inv)
		if err != nil {
			t.Fatalf("MarshalInventory: %v", err)
		}
		back, err := registry.ParseInventory(b)
		if err != nil {
			t.Fatalf("ParseInventory(MarshalInventory): %v\n%s", err, b)
		}
		if !reflect.DeepEqual(back, inv) {
			t.Fatalf("round trip differs:\n%#v\n%#v", back, inv)
		}
	})
}
