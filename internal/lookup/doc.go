// Package lookup implements the deterministic read commands: `regcorpus show
// <ID>[@rev]` (with --staging), `regcorpus text <anchor>` and `regcorpus topics
// <term>`. Plain text by default, --json for tools; never prints more than
// the records asked for.
//
// Requirements: R8 (lookup). Built in plan steps 7, 13 (Index, for C6), 15 and 20.
//
// Built (plan step 7; ADR 0015): `regcorpus text [--json] <anchor>` and the
// anchor resolver it is the first caller of.
//   - Corpus.Anchor (anchor.go) resolves an anchor ID, matched exactly and
//     case-sensitively (the owner's F3 call), to the own text regcorpus
//     parse derives for that label path from the source's stored raw XML,
//     byte for byte, and the meta.yaml that describes it (the chief of
//     staff's round-1 ruling, §1, which replaced F6's I2 with I3). It
//     checks the corpus root first (l0.CorpusRoot), then names the source
//     whose section ID (anchors.ID of its name, 1024-41) the ID is or
//     starts with and a "-"; a section's own ID is no anchor, and an
//     "interp" segment names a comment, read from the section's comments
//     source (since plan step 8, below), and is no anchor under a section
//     Supplement I's slice has no comments on (Source.Comments nil);
//     then it checks the source through anchors.CheckStored, the one check
//     regcorpus parse (its derivation), fetch --verify and, on a slice of
//     Supplement I, fetch --latest make too (round 2 of PR #11, §2):
//     l0.Read and l0.State.Stored (meta.yaml names the source; raw/ holds
//     exactly the raw file, with sha256_raw's bytes), no overrides.yaml,
//     anchors.BuildAs of the raw XML in the source's form and as its kind
//     alone, the raw XML the source's section and interpreting what the
//     source does (PR #13's round 3, §1), its citation note citing each of
//     version_fr_citations, and anchors.Derived.Stale (tree.json, text.md
//     and sha256_text are BuildAs's); then it finds the node in the
//     derived tree; and last, after every other check (for a paragraph of
//     1024.41, supplement-i/41's too, below), the verified_on of the
//     meta.yaml it prints, then, for a paragraph of 1024.41,
//     supplement-i/41's, refusing a date not bound to sha256_text
//     (meta.Binding; ADR 0018, the owner's Q5). A comment checks only its
//     own source's date, not that of 1024.41, which it checks to resolve
//     its headings (the owner's Q9). Its errors are typed (ErrNotRoot,
//     ErrNoSource, ErrNoAnchor; errors.Is), a stored file's refusal or an
//     unbound date an *l0.Conflict, so C6's quote matching (plan step 13),
//     inventory --init (14), show (15) and verify (19) can resolve anchors
//     with the same meaning. Its cost: below, at the end of plan step 8's
//     bullets.
//   - TextMain (text.go) prints the anchor ID, its own text, verbatim, its
//     sha256, its children's anchor IDs (the owner's F1 call: never their
//     text), since plan step 8 the IDs of the comments on a paragraph of
//     1024.41 (below), and its source's meta.yaml, its path and every line
//     as meta.Marshal renders it, the stored bytes (F2); --json, one line
//     through sink.JSON, a JSON object whose meta is meta.JSON. It renders
//     everything before printing, so stdout holds nothing on an error, and
//     writes each line in one Write to the sink cmd/regcorpus gives it
//     (internal/sink), which keeps a write's error for cmd/regcorpus to exit
//     2 on. Exit codes: 0 printed; 1 no such anchor, a stored file that
//     refuses, or an unbound date; 2 usage, not the corpus root, an ID that
//     names no source, or a file it can't read (the chief of staff's F4 and
//     F5; round 1, §2 and §5).
//
// Built (plan step 8; ADR 0016): Supplement I's official comments on
// 1024.41.
//   - A comment's anchor ID is under the section it interprets
//     (1024-41-b-2-i-interp-1, a sub-item 1024-41-b-interp-1-ii), so the ID
//     names 1024.41, and Corpus.Anchor resolves it, exactly, in the source
//     Source.Comments names (supplement-i/41), checked through
//     anchors.CheckStored as any source is; that check checks
//     supplement-i/41's own meta.yaml and raw file, and that it has no
//     overrides.yaml, then 1024.41, which the comment headings resolve
//     against (the chief of staff's F8), then builds supplement-i/41's raw
//     XML against it. A comment heading is no anchor (the owner's F5), nor
//     is 1024.31's introductory paragraph (the owner's F3; ADR 0017).
//   - A regulation anchor of a section whose comments the corpus keeps
//     (Source.Comments set; today 1024.41) also gets the IDs of the
//     comments directly on it, in document order (Anchor's Comments; the
//     owner's F14): TextMain prints them as "comments:", or "none" when it
//     has no official comments, and --json as "comments". A regulation
//     anchor of any other section gets no comments line and no "comments"
//     key, so "none" is never printed where the corpus keeps no comments
//     (PR #13's round 1, §6, which amends the implementer's "every
//     regulation anchor prints comments:"). So text on a paragraph 1024.41
//     holds reads and checks supplement-i/41 too, and refuses when it
//     refuses or its verified_on is a date not bound to its sha256_text; a
//     comment checks only supplement-i/41's date (the owner's Q9); the
//     comments line checks it against the check of 1024.41 the call has
//     already made (anchors.CheckStoredOn), so a call checks 1024.41 once
//     (round 1, §9).
//   - What a call costs, in CPU time (getrusage, user plus system; PR #13's
//     round 1, §9, replacing step 7's figures, 3.9 to 4.25 ms a call
//     in-process and 7.9 and 8.0 ms a process run in ADR 0015, which
//     predate the comments line), on an Apple M5 Pro at a load average of
//     about 3.5 to 5, two runs each, at round 1's green f726c02:
//     in-process (textMain over 2,000 calls after 20 warm-up calls), 15.2
//     and 15.7 ms for the paragraph 1024-41-b-2-i, and 15.2 and 15.3 ms
//     for the comment 1024-41-b-2-i-interp-1; a whole process
//     (RUSAGE_CHILDREN over 300 runs of the built binary after 5 warm-up
//     runs), 20.1 and 20.1 ms for the paragraph and 20.1 and 19.4 ms for
//     the comment. Before round 1 (cf85e05), when the comments line checked
//     1024.41 a second time, the paragraph took 18.9 and 18.6 ms
//     in-process and 22.1 and 23.0 ms a process. Most of a call is the
//     stored-source checks: a paragraph's 1024.41 and supplement-i/41
//     builds, a comment's supplement-i/41 build on its check of 1024.41.
//
// Built (plan step 13; ADR 0021, decision 6): Index, the corpus loaded once
// for C6.
//   - Corpus.Index (index.go) checks every source of the table once, through
//     the loader Anchor reads through (load, then bound, last), and keeps
//     each refusal for its own source (Refused), so a refused comments
//     slice leaves its section's anchors resolvable, and a refused section
//     refuses its comments, which resolve against it. Each refusal is the
//     error Anchor gives for an anchor of that source.
//   - Index.Resolve resolves an anchor ID as Anchor does, with Anchor's
//     errors, and ErrRefused for an anchor of a refused source; it returns
//     the node, its document (for the join rule), its source and its
//     conditional-lead-in ancestors (anchors.ConditionalLeadIn), nearest
//     first. Index.Operative lists an inventoried section's operative
//     anchors, then its comments' (ErrCiteOnly for a cite-only section);
//     Index.Inventoried names the inventoried sections, not slices.
//   - Plan step 10's Corpus.Operative reads through the same loader; this
//     step adopts that loader's shape (loaded, load, bound over what a call
//     loaded) so the two land on one.
//
// Built (plan step 15; ADR 0022): `regcorpus show [--staging] [--json]
// <ID>[@rev]` (show.go).
//   - ShowMain prints one record as registry.MarshalRecord renders it, then
//     each anchor it cites (Record.Anchors) with its own text and sha256 as
//     Index.Resolve resolves it (one Index per run, so each source is
//     checked once), then every active anchor rule whose applies_to lists
//     the record, in ID order, each alike; --json one line through
//     sink.JSON, the record in its JSON form. @rev prints the record only
//     when its file holds that revision; the message names the revision
//     asked for, never the stored one.
//   - It reads registry/records/ and, with --staging, registry/verify.log
//     and staging/, each directory through l0.RealDirs and each file by
//     exact name among its directory's entries, and writes nothing.
//     Registry mode never reads staging/, so its "no record" says nothing of
//     a staged file. --staging reads the record from staging/ and searches
//     the staging view for anchor rules (every staged file, and every
//     registry file whose ID has none); first the blind-sample gate: no
//     staged file is read until verify.log holds the sample line and every
//     ID it lists has its blind_rederive line (registry.ParseLog; the sample
//     is the line's, never drawn again), and until then it names counts
//     only. staging/'s entries pass registry.StagedIDs or it refuses.
//   - Every record file of the store it searches is parsed, since a skipped
//     one could hold a rule that applies; a message names a file, never a
//     record's content. Exit codes as TextMain's: 1 a *l0.Conflict (no such
//     record, another revision, a file that refuses, an anchor that doesn't
//     resolve, the gate), 2 usage, not the corpus root, or a read error.
//
// The source table is internal/ecfr's (sources.go), whose TextMain and
// ShowMain pass it in as a Corpus (the chief of staff's F7). This package
// never imports internal/ecfr, so nothing it imports is net/http: it reads
// the working tree, offline, and writes nothing. It reads a source's
// meta.yaml, raw XML, tree.json and text.md, and nothing under .cache/;
// text reads nothing under registry/ or staging/, show reads records and,
// for --staging, verify.log, never writing. It holds no rule content.
//
// Not built here: topics, with exact, case-insensitive term matching and
// no fuzzy search (plan step 20), reading an embedded snapshot (plan step
// 25).
package lookup
