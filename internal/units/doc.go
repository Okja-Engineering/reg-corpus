// Package units reads stage 02's two manifests (R2a; plan step 16, ADR
// 0023): stages/02-extract/units.yaml, the extraction units a person
// approves, and stages/02-extract/extracted.yaml, the manifest
// `regcorpus extract --stage` writes a line to per unit. It is the one
// reader of both, shared by C6 (internal/check's C6 extraction) and the
// extraction commands (internal/extract), which asks C6 about the tree it
// would write, so neither can import the other's copy.
//
//   - ParseUnits reads units.yaml: a list of {unit, xrefs}. A Layout, built
//     from the inventoried sections' derived trees (lookup.Index.Trees),
//     resolves a unit and checks the list's invariants (Check, U01 to
//     U04): every entry resolves to a valid unit root and holds an anchor;
//     every operative anchor of an inventoried section and its comments
//     is in exactly one unit's content, and no anchor in two; every xrefs
//     ID resolves and lies outside its unit. A unit is a regulation
//     anchor with its subtree, a comment with its sub-items, or a
//     paragraph's ID and "-interp", every comment on that paragraph; a
//     unit root's anchor ancestors are not operative. The Layout gives an
//     extraction call its context: the unit's ancestors, the comments on
//     a regulation unit's paragraphs, or the paragraph a comment unit
//     interprets, with its subtree (ADR 0023, decision 2).
//   - ParseManifest reads extracted.yaml: a model line (unit, prompt,
//     prompt_sha256, inputs, model, model_usage, cli, on, ids, unplaced) or a
//     hand_written line (unit, hand_written: true). Line.Marshal is its
//     one writer.
//
// Every Problem is a closed field and a code (ADR 0021, decision 4, as
// ADR 0023 extends it to the two manifests): an index, a key of the
// schema, an anchor ID or a unit ID, never a value read from the file, so
// a line about the manifest, which lists staged IDs and unplaced codes,
// shows nothing of a proposal. The codes' texts are internal/check's.
package units
