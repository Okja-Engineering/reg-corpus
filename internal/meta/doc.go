// Package meta owns an L0 source's meta.yaml schema (spec "L0 meta.yaml";
// R1): its fourteen fields, their names, order, types and how each value is
// written (ADR 0010). Every command that writes a meta.yaml builds
// a Meta and writes what Marshal returns, and reads one only through Parse.
// It does no file I/O: internal/l0 stores, checks and replaces the file.
//
//   - Marshal writes one "key: value" line per field present, in the spec's
//     order. Enum words (tier, role, source), the bool and verified_on's
//     null are plain, as in the spec; every other value is double-quoted
//     (strconv.Quote's form, without a \x escape, which YAML reads as
//     another character than Go does), so no YAML reader types a date or a
//     hash as anything but a string; version_fr_citations is a flow list of
//     quoted "<vol> FR <page>", each once (ParseCitations).
//     Rendered with the standard library only, as the owner decided on
//     issue #5 (ADR 0010).
//   - JSON writes the fields Marshal writes as one compact JSON object,
//     keyed and ordered as there, each value as its type is (official a
//     boolean, version_fr_citations an array, verified_on null when null),
//     for `regcorpus text --json` (plan step 7, ADR 0015). Marshal and JSON
//     make one walk of the schema, so JSON refuses what Marshal refuses.
//   - Parse reads a file only when it is exactly what Marshal writes: known
//     keys, in the spec's order, each once, each value of its type and
//     written the one way. So parsing, setting a field and marshalling
//     changes that field's line and no other byte.
//   - Every meta.yaml has the fields `regcorpus fetch` writes when it creates
//     one (plan step 2): cfr, tier, role, source, official,
//     source_version_date, retrieved_at, ecfr_up_to_date_as_of, sha256_raw.
//     The others are absent until the plan step that owns them sets them:
//     version_effective_date and version_fr_citations (plan step 3,
//     `regcorpus meta set`), sha256_text (plan step 5, `regcorpus parse`,
//     internal/anchors), verified_on (plan step 6, `fetch --verify`) and
//     verified_sha256_text (`fetch --verify`, ADR 0018), the sha256_text
//     the match that set verified_on checked, the last field.
//   - Dated, Verified, Binding and Unbind read and clear that binding:
//     Verified is a verified_on date bound to sha256_text (the hash equal
//     to it); Binding is an error for a date not so bound and nil for any
//     other pairing, a hash beside no date included; Unbind sets a date or
//     null to null and removes the hash. Parse and Marshal take every
//     pairing, so no pairing stops parse or fetch --verify before the
//     write that repairs it; neither repairs one in a source whose stored
//     files refuse, and --verify writes nothing on a finding (ADR 0018,
//     Consequences).
//
// Which command writes which field, and the checks each makes, live with the
// command (internal/ecfr: fetch and meta set; internal/anchors: parse) and
// with internal/l0 (the stored-state check). This package
// checks only that each value is well-typed; it holds no rule content.
package meta
