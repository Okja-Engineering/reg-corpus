// Package extract is `regcorpus extract` (R2a; plan step 16, ADR 0023):
// the inputs and the writer of stage 02's extraction, never a model call.
//
//   - --input <unit> prints a unit's user message: the spec's schema
//     blocks, the golden records verbatim (each in a yaml fence), the
//     unit's anchors' own text and its context's (ancestors,
//     cross-references, and the comments on it or the paragraph it
//     interprets), from L0 and units.yaml only.
//   - --stage <unit> ... reads one call's output, names and numbers each
//     proposed record from its action's anchor (NameFor), adds the
//     envelope, asks C6 about the would-be staging/ and manifest
//     (check.Run), and writes them only when C6 has nothing to say; else it
//     prints each problem by the record's place in the output, with no
//     staged path, ID or field value, for the driver's one repair turn
//     (exit 1). The corpus's or the run's state, which no call fixes, is a
//     stop (exit 3): ready checks it under staging/'s lock before the
//     output is read.
//   - --template <anchor> ... prints a skeleton for a record a person
//     writes: the envelope, numbered from 51, every key, the closed word
//     lists and the anchors' own texts, as comments; no field filled.
//   - --pending and --total: the units the driver calls the model for,
//     once ready passes; the records total, once every unit has a line.
//
// Goldens checks stages/02-extract/golden/, which --input gives every
// call. units.yaml and the manifest are internal/units' (C6 extraction
// reads them too); the driver is stages/02-extract/run.sh.
package extract
