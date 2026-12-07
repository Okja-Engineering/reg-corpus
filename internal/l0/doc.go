// Package l0 is a stored L0 source on disk (R1; ADR 0010): how a file under
// sources/ is stored, read and checked, and the one file-level writer of
// meta.yaml, whose schema internal/meta owns. Every command that writes a
// stored L0 file goes through it: fetch (internal/ecfr), meta set (plan
// step 3), parse (internal/anchors: tree.json, text.md and sha256_text,
// plan step 5) and fetch --verify (verified_on, plan step 6, ADR 0014),
// which compares tree.json and text.md with what is derived from the raw
// XML again through State.Stale (anchors.Check), the comparison Update's
// writes make, and
// then keeps the govinfo granule it compared under .cache/govinfo/
// (StoreOnce), a git-ignored cache. It imports only internal/meta.
//
// Since plan step 14 (ADR 0022) its writers serve the rest of the corpus
// too: StoreOnce is the corpus's one create-once writer, which inventory
// --init stores registry/inventory/<section>.yaml through, and Lock,
// TryLock (ErrLocked) and Replace are exported for the writers under
// registry/: inventory --init takes TryLock on registry/, as plan step 19's
// verify will, which writes verify.log through Replace. StoreOnce and
// Replace sync the directory after the link or rename; when only that sync
// fails, the file is written, StoreOnce's stored and Replace's written say
// so, and so does the error; Said is the one rule every caller prints a
// file's line by, so it says "wrote" or "stored" whenever the file landed,
// then the error (ADR 0022). Their messages name
// a corpus file, not fetch or L0.
//
//   - Every directory on the way must be a real one below the root, not a
//     symlink or a file, reached with no "." or ".." and found by its exact
//     name among its parent's entries; one that differs from its name only
//     in case ("RAW", "TITLE-12") is refused (RealDirs, the one check of
//     the way). "In case" is Unicode simple case folding (strings.EqualFold,
//     so "ſ", U+017F, is "s"); a known limit: APFS folds fully too, so a
//     name APFS takes as another by a fold of one character into two ("ß"
//     and "ss", "ﬁ" and "fi") is not refused. No name the corpus uses holds
//     such a character. StoreOnce stores a file that is not there yet, by hard link,
//     and never overwrites one; one there is compared only as a regular
//     file, never through a symlink: fetch stores raw XML so, and a source's
//     first meta.yaml. It finds that file by exact name too, and refuses a
//     name that differs from it only in case ("2025-07-15.XML"), whatever it
//     is, so what it stores or finds unchanged is the name git records. An
//     existing meta.yaml changes only through Update.
//   - Read reads a source's directory once: its entries, the entries of raw/
//     and its meta.yaml, parsed by internal/meta. It finds meta.yaml,
//     tree.json, text.md and overrides.yaml by exact name, as RealDirs
//     finds directories, and refuses a name that differs from one only in
//     case, whatever it is. Stored is a check Update
//     makes before writing anything: the meta.yaml names the source (cfr,
//     tier and role as the source table gives them, source, official;
//     Source.Identity), and raw/ holds exactly
//     raw/<source_version_date>.xml, a regular file with sha256_raw's bytes.
//     Some readers make Stored's check too (`regcorpus text`, internal/lookup,
//     plan step 7, ADR 0015; fetch --latest on a slice of Supplement I, and
//     internal/anchors on the section a slice interprets, plan step 8, ADR
//     0016), then internal/anchors' check of the raw XML Stored returned
//     (anchors.CheckStored: for example, no overrides.yaml, it builds in
//     the source's form, a slice against the section it interprets, it is
//     Source.Section's and interprets what the source does, it cites
//     version_fr_citations, and the derived files are what it derives,
//     State.Stale), taking no lock of the source they read: Update replaces
//     a file whole.
//     CorpusRoot is the one check that a root is the corpus root (a real
//     sources/ecfr/title-12/; without it ErrNotRoot), which internal/ecfr's
//     commands and internal/lookup's share.
//   - Update is how an existing meta.yaml is changed, and the only writer of
//     a source's derived files (tree.json, text.md): under the source's lock
//     (flock(2) on its directory, so one Update per source at a time, across
//     processes), it reads, checks (Stored), lets the caller set its fields
//     and return the derived files' bytes, built from the raw XML Stored
//     checked, sets verified_on, if present, to null when the caller set
//     another sha256_text than the stored one or left a date not bound to
//     sha256_text by verified_sha256_text (verified_on vouches for one
//     sha256_text: the owner's call Q5, 2026-11-28, on the chief of staff's
//     round-2 ruling §1, which came from the owner's step 6 calls F1 and F5;
//     ADR 0015; and the owner's Q1, ADR 0018), removing a
//     verified_sha256_text beside it (the architect's Unbind, ADR 0018), and
//     removes one beside no date (the owner's Q8), then checks that each
//     derived file is missing or a regular file before writing any, and
//     replaces each file whose bytes differ whole (a temporary file renamed
//     over it), so no update is lost and no reader sees half a file,
//     returning, once meta.yaml is written, what that rule changed: a date
//     it set to null and the rule that did (Wrote.Nulled), or a stray hash
//     it removed (Wrote.Removed), not a hash it removed with its date.
//     StoreOnce, given a path, stores a file that is not there and never
//     replaces one; Replace, which does replace the file at a path its
//     caller names (only a regular file by that exact name, never a name
//     in another case, a symlink or a directory, as StoreOnce checks it:
//     regularAt), is called on sources/ only by Update (since plan step
//     14 it is exported for plan step 19's verify.log, under registry/, a
//     convention its callers keep, not a check), so raw XML is never
//     overwritten, meta.yaml is only what internal/meta renders, and a
//     derived file is only the source's own. A
//     refusal (*Conflict) is found before the first write; an error while
//     writing is not one, names the file it was writing, and Update reports
//     the files it replaced before it.
//
// The source table (cfr, tier, role per source) is unexported, in
// internal/ecfr (sources.go); a caller passes each Source from it. fetch,
// meta set, parse, fetch --verify, fetch --latest and text have their
// handlers in internal/ecfr; parse's passes its Source to internal/anchors,
// which does the work, so the table stays where it is (the chief of
// staff's choice, ADR 0013), and text's passes the table to
// internal/lookup, which reads (ADR 0015). A slice of Supplement I's
// Source carries, as Interprets, the stored section its comment headings
// resolve against, which internal/anchors checks (plan step 8, ADR 0016);
// every Source carries its Form, how internal/anchors reads its raw XML
// (plan step 9, ADR 0017); this package never reads either field. A
// refusal is a *Conflict (exit 1).
// It holds no rule content.
package l0
