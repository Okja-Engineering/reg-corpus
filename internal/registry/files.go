package registry

import (
	"io/fs"
	"regexp"
	"strconv"
	"strings"
)

// The file helpers C6 and the steps 14 and 15 tools share (ADR 0021,
// decision 12): one meaning of a record file's name, of what staging/ may
// hold, and of where an inventoried section's inventory file is.

var (
	msgStagedName = problem("Z01", "staging/ holds only .gitkeep and regular files named <ID>.yaml")
	msgGitkeep    = problem("Z02", ".gitkeep is not a regular file")
)

// plainName is an entry name a problem may print: ASCII letters, digits,
// ".", "_" and "-", 80 at most. Any other is printed as "<entry N>", so no
// control character or quote-like text reaches a printed line.
var plainName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,80}$`)

// RecordFileID returns the ID a record file's name holds: exactly
// "<ID>.yaml", the ID of an ID's form. Any other name (.yml, .YAML, a
// lowercase ID, a suffix after .yaml) holds none.
func RecordFileID(name string) (ID, bool) {
	stem, ok := strings.CutSuffix(name, ".yaml")
	if !ok || !idForm.MatchString(stem) {
		return "", false
	}
	return ID(stem), true
}

// InventoryPath is the slash path, from the repository's root, of an
// inventoried section's inventory file (spec "Inventory"; R3).
func InventoryPath(section string) string {
	return "registry/inventory/" + section + ".yaml"
}

// StagedIDs returns the IDs of the record files among staging/'s entries,
// in entry order, and a *SchemaError for any other entry: staging/ holds
// a regular .gitkeep and regular files RecordFileID names, nothing else
// (Z01; a .gitkeep that isn't a regular file is Z02). A problem's path is
// the entry's name when it is plain, else "<entry N>", its 1-based place
// in ents; its problems are in entry order.
func StagedIDs(ents []fs.DirEntry) ([]ID, error) {
	var ids []ID
	var ps []Problem
	for i, e := range ents {
		name := e.Name()
		path := name
		if !plainName.MatchString(name) {
			path = "<entry " + strconv.Itoa(i+1) + ">"
		}
		regular := e.Type().IsRegular()
		if name == ".gitkeep" {
			if !regular {
				ps = append(ps, msgGitkeep.at(path, 0, 0))
			}
			continue
		}
		if id, ok := RecordFileID(name); ok && regular {
			ids = append(ids, id)
			continue
		}
		ps = append(ps, msgStagedName.at(path, 0, 0))
	}
	if len(ps) > 0 {
		return ids, &SchemaError{Problems: ps}
	}
	return ids, nil
}
