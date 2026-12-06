// Package verify implements `regcorpus verify <ID>`, the only path for a record
// from staging/ into registry/ (R2a). A person walks each cited field beside its
// anchor text; the command writes `verification`, moves the record and appends
// "ID, rev, record sha256, by, on, method" to registry/verify.log. A blind
// re-derivation's line adds a seventh field, its verdict, "agree" or
// "disagree", and is appended whether the proposal is accepted or rejected; a
// rejected proposal's line names its staged ID and rev with an empty record
// sha256. `by` is a person's name of the one form internal/registry checks, so
// no field holds a comma (ADR 0020).
//
// Requirements: R2a (requires an interactive terminal), R11 (a person runs it;
// agents are blocked by the guard). The interactive walk arrives in plan step
// 19; today only the terminal requirement is built.
package verify
