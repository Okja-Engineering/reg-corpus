// Package registry is the spec's "L1 record", "Anchor rules" and "Inventory"
// sections as Go types, and the one parser from a file's bytes to them (R2,
// R2a, R3; ADR 0020). Built in plan step 12.
//
//   - ParseRecord reads one record file into a *Record, and ParseInventory
//     one inventory file into an *Inventory. Validate holds a record built in
//     Go to the same schema; ParseRecord calls it. Any problem is a
//     *SchemaError listing every Problem, each with its path, line and
//     column.
//   - A Record's kind is its Body's (*Obligation or *AnchorRule), and an
//     obligation's deadline is a *Term or a *Compound; both unions are
//     sealed. CitedFields and Anchors are the one meaning of "cited field"
//     and "anchors a record cites" every later step shares. Record's JSON
//     form is derived from the types and reads back through YAML as the
//     same record.
//   - Enums (Kind, Status, Modality, DayType, Event, Direction, Bound,
//     Combine, Level, Method) are closed: a struct no other package can
//     build, whose zero value means absent. Their named values are exported
//     vars, since Go has no constant structs; another package could reassign
//     one, which no reader does by accident, and nothing here reads them, so
//     a reassigned var can't change what parses. Each type's XValues
//     function lists its words in the spec's order.
//
// What it owns: the shape of a record and an inventory file (keys, scalar
// types, enum words, ID and anchor-ID syntax, required keys), the rules
// between fields the spec implies but doesn't list for C6, and the
// definitions above. What it doesn't: any rule in the spec's C6 list, except
// a missing verification level and a missing action, effect or by_condition
// when, which are refused here (ADR 0020). So a cited field with no cite or
// text, a qualitative term with an amount, a calendar term with no
// day_type_cite, a superseded record with no superseded_by, no
// prompt_version, and a registry record's incomplete verification all
// parse, for C6 to report under its own rule (plan step 13). No anchor
// resolution, quote matching, hashing, file I/O, YAML rendering, verify.log
// or topics. Beyond the standard library it imports internal/meta and
// go.yaml.in/yaml/v3 only.
//
// How it reads YAML: strict on the schema, tolerant of layout. Key order,
// quoting style, flow or block form and comments don't matter. Refused: an
// unknown key, a key given twice, an anchor, alias, merge key or explicit
// tag, a second document, an empty one, a null value (omit the key instead),
// an integer or bool not written plainly, and a word not exactly one of its
// set. Empty collections ([] and a {} source_hashes) are absent, as if the
// key were omitted; an empty object ({}) is present with every key missing;
// text: "" is absent.
//
// How it reports: decode collects every problem in the file first; only if
// there are none does Validate run, its problems placed at the key, or for a
// missing key at its enclosing mapping. Each phase's problems are sorted by
// line, column and path. A YAML syntax error is one problem, "not valid
// YAML", at the line the library names, if any. No message repeats a value
// from the file, since check --staging runs on proposals a person may not
// yet see (stages 02 and 03). A path names schema keys and indexes; a key
// the schema doesn't have is named only when it is lowercase letters and
// underscores, 40 at most, and otherwise as "<key N>", its place in its
// mapping, so no path carries a quote or a control character.
package registry
