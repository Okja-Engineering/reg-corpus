package registry

import "testing"

// CountKeyReads counts, until t ends, each key Validate's repeat checks
// read (keysOf), for TestValidateIsLinear, and returns the count.
func CountKeyReads(t testing.TB) *int {
	n := new(int)
	was := keyRead
	keyRead = func() { *n++ }
	t.Cleanup(func() { keyRead = was })
	return n
}

// Keys is the keys of every object the decoder reads, from the fields it
// reads them by, for the spec-sync test (spec_test.go): a record's
// envelope, an obligation's and an anchor rule's own keys, verification, a
// simple term, a compound, a part, a labeled field (action, effect), a
// cited field, a substitution, and an inventory entry and its sign-off.
func Keys() map[string][]string { return keyLists() }

// Issue is one row of the problem table, for the sync test (codes_test.go).
type Issue struct{ Code, Msg string }

// Issues is the problem table, every row the package declares.
func Issues() []Issue {
	out := make([]Issue, len(issues))
	for i, p := range issues {
		out[i] = Issue{p.code, p.msg}
	}
	return out
}

// EnumFields maps each enum's E code to the field ADR 0021's row names it
// by ("not one of the `kind` words").
func EnumFields() map[string]string {
	out := map[string]string{}
	for _, t := range []interface{ field() (string, string) }{
		kinds, statuses, modalities, dayTypes, events, directions, bounds, combines, levels, methods,
	} {
		code, field := t.field()
		out[code] = field
	}
	return out
}
