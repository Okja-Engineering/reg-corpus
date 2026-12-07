// Package check implements `regcorpus check`: the corpus check C6 (R2, R2a,
// R3, R5) in three modes, and, later, the consumer checks C1–C5 (R4, plan
// step 22). ADR 0021 is its design: one rule table (rules.go), each row a
// spec rule, the scope it judges and how; the mode selects scopes.
//
//   - --corpus (per-commit; the pre-commit hook, CI and `make check`): the
//     top-level names, L0, every rule on registry/ and the inventory, and
//     the structure of staging/ (schema, file names, id, level fetched, and
//     no verify.log line already naming a proposal's ID and rev).
//   - --staging (the check that ends stage 02, R2a): the top-level names,
//     registry/ and registry/records/ as real directories, L0, every rule
//     on staged records: schema, quotes, values, lead-ins, references,
//     prompt_version, duplicates; and, since plan step 16 (ADR 0023),
//     C6 extraction (extraction.go): units.yaml's invariants (U01 to U05,
//     through internal/units) and the manifest's (M01 to M05), so the
//     gate means stage 02 is complete.
//   - --corpus --complete (the decision gate): --corpus, then every
//     operative anchor of an inventoried section cited by an active record or
//     na (C6 coverage) and reviewed (C6 reviewed), C6 topics, and a report
//     that never changes the exit code.
//
// The rules, one file per spec heading: schema and quotes (quotes.go:
// ParseRecord and ParseInventory's problems; each cited field's cite and
// quote, found at one run of its anchors under the join rule), values
// (values.go, numbers.go), lead-ins (leadins.go: anchors.ConditionalLeadIn
// through lookup.Index), hashes (hashes.go: each L0 source as text reads
// it, and a record's source_hashes), registry-state (state.go for
// registry/ and verify.log through registry.ParseLog; toplevel.go for the
// top-level names, which a case-folding checkout could merge into
// registry/, staging/ or sources/; staging.go for staging/ and the
// real-directory rule), references (references.go: applies_to,
// superseded_by, a record's id, and the inventory's files and entries),
// duplicates (references.go) and --complete (complete.go). Each problem is
// a row of codes.go's table, its code and text declared together and held
// to ADR 0021's by a test.
//
// A line about a registry, inventory, verify.log, L0 or top-level path
// gives the problem's text. A line about a file under staging/ is the
// closed form, "C6 <rule>: staging/<ID>.yaml: <path>: <code>", its path
// from registry.KeyNames, indices, "<key N>" or "<document>" and its code a
// staged code (a W code where a fine one would name an enum value), so it
// carries nothing of the proposal. A line about units.yaml or the
// extraction manifest is closed too (ADR 0023): its path an index, a
// key, or a unit's or anchor's ID, and its code; the manifest lists staged
// IDs and unplaced codes. Text gives any code's text, for a writer that
// prints a closed line with it (extract --stage's repair turn).
//
// The corpus is read from a git tree (LoadTree: the commit's raw blobs; the
// pre-commit hook and CI), its sources/ copied, refusing, to a temporary
// directory for L0's readers; or from a directory (LoadDir: the working
// tree, read as it is, files git ignores included, as show and verify read
// it). A root without a regular go.mod declaring this module and a real
// stages/ directory is not a corpus (exit 2). Run checks the working tree
// with an Overlay of files a writer would write or remove (plan step 19's
// verify, plan step 16's extract --stage), writing nothing.
//
// check reads L0 through the source table its caller passes
// (ecfr.CheckMain), so it imports no network code. Main's checker imports
// internal/registry, so the pre-commit hook's build needs go.yaml.in/yaml/v3
// in the module cache or the network: a person runs `go mod download` once.
//
// Not built here: a topic mapping an ID that doesn't exist and an active
// record in no topic (plan step 20; until then --complete prints one C6
// topics line and can't pass); an ID from the previous release missing
// (with the release work, after accept); the skill's 8-word rule (plan step
// 23); the consumer checks C1–C5 (plan step 22).
package check
