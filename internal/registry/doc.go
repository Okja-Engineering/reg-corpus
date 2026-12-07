// Package registry is the spec's "L1 record", "Anchor rules" and "Inventory"
// sections as Go types, and the one parser from a file's bytes to them (R2,
// R2a, R3; ADR 0020). Built in plan step 12.
//
//   - ParseRecord reads one record file into a *Record, and ParseInventory
//     one inventory file into an *Inventory. Validate, and Inventory's
//     Validate method, hold a value built in Go to the same schema; the
//     parsers call them. Any problem is a *SchemaError listing every
//     Problem, each with its path, line and column.
//   - A Record's kind is its Body's (*Obligation or *AnchorRule), and an
//     obligation's deadline is a *Term or a *Compound. Each union's method
//     is unexported, so no other package declares a member of its own, but
//     a type that embeds a member inherits the method; Validate refuses any
//     Body or Deadline but a non-nil value of the package's types. A required
//     object (Verification, Action, Effect) is a pointer, so a missing one
//     (nil) differs from one written {} with every key missing.
//   - CitedFields, Terms and Anchors are the one meaning of "cited field",
//     "simple term" and "anchors a record cites" every later step shares,
//     and Validate checks each cite, quote and term through the first two.
//     Cited.CiteKey is a cite as a set, the same exactly when two cites
//     hold the same anchors (step 13 groups by it), and Cited.SameAs is
//     when two cited fields are the same (step 16's duplicate proposal).
//     Record's JSON form is derived from the types and
//     reads back through YAML as the same record, an empty, non-nil list or
//     map reading back nil.
//   - Enums (Kind, Status, Modality, DayType, Event, Direction, Bound,
//     Combine, Level, Method) are closed, and Go enforces it: each is a
//     struct of one unexported field of its own name, so another package
//     can build only the zero value, which means absent, or copy one of the
//     set's; reflect can't set the field, and no enum converts to another.
//     Only package unsafe gets round that, and Validate still checks each
//     enum against its set. Their named values are exported vars, since Go
//     has no constant structs; another package could reassign one to
//     another value of its type, which no reader does by accident, and
//     nothing here reads them, so a reassigned var can't change what
//     parses. Each type's XValues function lists its words in the spec
//     block's order, LevelValues in decision 2's (fetched, text-verified,
//     second-reviewed).
//   - Every Problem carries its code from ADR 0021's problem table (S, E,
//     Z and P rows), declared once with its message, so a code and its
//     message can't drift apart; a sync test holds the table to the ADR's.
//     ClosedPath is a problem's path from KeyNames, "[i]" and "<key N>"
//     only, which is how C6 prints a line about a staged record (plan step
//     13).
//   - RecordFileID, StagedIDs and InventoryPath are the one meaning of a
//     record file's name, of what staging/ holds, and of where an
//     inventory file is; ParseLog reads registry/verify.log (its grammar,
//     its blind-sample line and P01 to P09), and LogLine's and Sample's
//     Format write a line ParseLog reads back the same. ValidName is the
//     name rule, for verify to check a person's name before it writes it.
//   - BlindSample (blind.go; plan step 15, ADR 0022) draws the blind sample
//     from a proposal set: the ceil(10%) of its IDs with the lowest sha256
//     of the ID, ascending, a record with prompt_version manual neither
//     drawn nor counted. Only verify's first run calls it (plan step 19),
//     writing the Sample once; show and C6 read the sample line.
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
// resolution, quote matching, file I/O, topics, or rule over verify.log
// beyond its grammar and its sample (P01 to P09; whether a line matches a
// record is C6's). Its only hashing is the sha256 of an ID that orders the
// blind sample. Beyond the standard library it imports internal/meta and
// go.yaml.in/yaml/v3 only.
//
// How it writes YAML (marshal.go; ADR 0022, decision 4): MarshalInventory
// (plan step 14) renders an inventory a line per entry, "<anchor>: {}" for
// an empty one, through the library's encoder, so quoting is the
// library's, but that a string holding NEL, LS or PS is double-quoted and
// the character escaped (\N, \L, \P), never written raw (M1). What it
// writes, ParseInventory reads back as the inventory it was given.
// MarshalRecord (plan step 15, for show; F7) renders a record as canonical
// block YAML: its JSON form (MarshalJSON, which validates) read as a node
// tree, every style cleared, then encoded under the same rule, so its keys
// are in the JSON form's order and ParseRecord reads it back as the record.
//
// How it reads YAML: strict on the schema, tolerant of layout. Key order,
// quoting style, flow or block form and comments don't matter. A file is
// UTF-8 with no byte order mark and no raw NEL, LS or PS, which the library
// would fold into a line break or a space. Refused: an unknown key, a key
// given twice, an anchor, alias, merge key or explicit tag (but the
// non-specific "!", which the library drops before the walker sees it, so
// the value reads as plain), a second document, an empty one, null (an
// empty plain scalar, null or ~: omit the key instead), an integer or bool
// not written plainly, and a word not exactly one of its set. Only a quote
// and a cite read "" as absent (text: "", cite: ""). Empty collections ([]
// and a {} source_hashes) are absent, as if the key were omitted; an empty
// object ({}) is present with every key missing. A label or name (title,
// summary, duty_holder, by, na) that is there holds a visible character, a
// letter, mark, number, punctuation or symbol that is not default-ignorable,
// so white space, controls, format and other default-ignorable characters
// (U+034F, the variation selectors, the Hangul fillers) and U+2800 BRAILLE
// PATTERN BLANK alone are blank. A person's name (verification.by,
// reviewed.by) is also 1 to 80 characters, each a visible letter or mark, an ASCII
// digit, ".", "'" or "-", with one space between words and none at either
// end, so verify.log's comma-separated line can carry it. Every text field
// of a value built in Go is valid UTF-8.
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
