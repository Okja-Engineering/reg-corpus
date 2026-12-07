// Package verify is stage 03's person-run writers, the only code that writes
// under registry/ (plan file map; ADR 0022): `regcorpus verify <ID>`, the
// only path for a record from staging/ into registry/ (R2a), and `regcorpus
// inventory --init` (R3; plan step 14). inventory --init takes registry/'s
// lock (l0.TryLock), which plan step 19's verify will take too, so one
// writer at a time writes there.
//
// verify: a person walks each cited field beside its anchor text; the
// command writes `verification`, moves the record and appends "ID, rev,
// record sha256, by, on, method" to registry/verify.log. A blind
// re-derivation's line adds a seventh field, its verdict, "agree" or
// "disagree", and is appended whether the proposal is accepted or rejected;
// a rejected proposal's line names its staged ID and rev with an empty
// record sha256. `by` is a person's name of the one form internal/registry
// checks, so no field holds a comma (ADR 0020). Requirements: R2a (requires
// an interactive terminal), R11 (a person runs it; agents are blocked by the
// guard). The interactive walk arrives in plan step 19; today only the
// terminal requirement is built.
//
// inventory --init (inventory.go; ADR 0022, decisions 1 to 3): for each
// inventoried section of the source table internal/ecfr passes, an empty
// entry per operative anchor of the section and of its comments
// (lookup.Index.Operative), rendered by registry.MarshalInventory to
// registry.InventoryPath(section), every file rendered before anything is
// created, then stored once through l0.StoreOnce, which never overwrites:
// the same bytes are "unchanged", other bytes a refusal. A person runs it
// (AGENTS.md); the R11 guard blocks the common forms of an agent running
// it, a seatbelt, not a boundary. It needs no terminal: it writes only
// empty entries, mechanically derived, and never touches an existing file,
// so it can't write or erase a sign-off.
package verify
