// Package ecfr is the client for the eCFR versioner API: version lists and
// point-in-time full/{date} XML for 12 CFR 1024.41, Supplement I to Part 1024,
// 1024.30 and 1024.31, and for govinfo's annual-edition granules. It stores
// raw XML untouched and backs `regcorpus fetch --verify` and `regcorpus
// fetch --latest`. It holds the handlers of `regcorpus text` (textcmd.go),
// `regcorpus check` (checkcmd.go), `regcorpus inventory --init`
// (inventorycmd.go; plan step 14, ADR 0022) and `regcorpus show`
// (showcmd.go; plan step 15, ADR 0022), because the source table is here;
// each passes it to the package that does the work.
//
// Requirements: R1 (verbatim storage and source metadata), R1b (newer-version
// check), R8 (text's handler). Built in plan steps 2, 3, 5, 6 and 7, and
// Supplement I in plan step 8 (below).
//
// Who writes meta.yaml (ADR 0010): internal/meta owns its schema and
// internal/l0 the file; every command here reads it through l0.Read
// (meta.Parse) and writes what meta.Marshal returns, through l0. fetch
// creates it with the fetch-time fields (l0.StoreOnce); meta set sets
// version_effective_date and version_fr_citations (plan step 3, l0.Update);
// parse (plan step 5, internal/anchors) sets sha256_text and plan step 6
// (fetch --verify) verified_on and verified_sha256_text, each through
// l0.Update, each keeping the fields it doesn't set, but for one rule of
// l0.Update's: a new sha256_text, or a verified_on date not bound to
// sha256_text by verified_sha256_text, sets verified_on, if present, to null
// in the same write (the owner's call Q5, 2026-11-28, on the chief of staff's
// round-2 ruling §1; ADR 0015; the owner's Q1, ADR 0018), removing a
// verified_sha256_text beside it (the architect's Unbind, ADR 0018), and any
// write removes one beside no date (the owner's Q8). Before writing anything,
// l0.Update checks the stored state (l0's Stored); parse and fetch --verify
// then check the raw XML as text does (internal/anchors' derive).
//
// Built (plan step 2): `regcorpus fetch [--date YYYY-MM-DD] [section ...]`
// for 1024.41, 1024.30 and 1024.31, and since plan step 8 supplement-i/41
// (sources.go holds the fixed source table).
//   - The client (client.go) asks the versioner API (DefaultBaseURL) for a
//     source's version list, title 12's "up to date as of" date
//     (titles.json, refused unless it says eCFR is not mid-import) and the
//     full XML at a date. It sends Accept-Encoding: gzip and a generic
//     User-Agent, follows redirects only within the origin asked, decides on
//     the status before reading, caps what it reads, decodes gzip itself, and
//     returns the body exactly as served, after checking it is valid UTF-8 and
//     one XML document whose root element is the source's (Source.root:
//     <DIV8 TYPE="SECTION" N="<section>"> for a section, <DIV9
//     TYPE="APPENDIX" N="Supplement I to Part 1024"> for
//     supplement-i/41). document() checks the form with
//     parse.WellFormed, the one well-formedness check, which Parse also runs
//     first; storedRoot runs document on the stored raw file for meta set
//     and a section's --latest (ADR 0018), and anchors.Cited runs WellFormed
//     on the raw XML meta set reads citations from (WellFormed's doc says
//     what it checks); document checks the root element itself.
//     WellFormed lives in internal/parse because fetch may import parse but
//     parse must not import this package, which holds the network client. An
//     HTTP error, malformed JSON or a bad body is an error naming the URL;
//     nothing falls back.
//   - Every fetch first reads titles.json, and, without a flag or with
//     --date, fetches no date after the one eCFR is up to date as of.
//   - fetch stores the latest version's XML at
//     sources/ecfr/title-12/<section>/raw/<date>.xml, <date> being the latest
//     date in the version list (meta.yaml's source_version_date). It exits 0
//     only when raw/ then holds exactly one entry, that file, as a regular
//     file with eCFR's bytes, and meta.yaml names its date and sha256. It
//     reads the source directory once; whatever contradicts that (another
//     entry in raw/, or a meta.yaml that lacks its raw file or that the next
//     item's checks refuse) exits 1 and stores nothing. A stored file is
//     never overwritten (l0.StoreOnce, by hard link), and every directory on
//     the way to one, from sources/ down and under .cache/, must be a real
//     directory, not a symlink or a file, found by its exact name
//     (l0.RealDirs, the one check of that; under sources/ exit 1 otherwise,
//     before any request for sources/ecfr/title-12/, and under .cache/ exit
//     2, the cache's failure, below, since ADR 0014). A name that differs
//     only in case from a directory's on the way ("RAW", "TITLE-12"), or
//     from meta.yaml, tree.json, text.md or overrides.yaml in a source's
//     directory (l0.Read),
//     or from the file fetch stores ("2025-07-15.XML"; l0.StoreOnce, which
//     compares only a regular file), exits 1 too, with nothing stored: a
//     case-insensitive filesystem would store under, or report as unchanged,
//     a name git doesn't record. Under .cache/ (--date's file, --verify's
//     granule) the same rules hold, but a file the cache can't keep is the
//     cache's failure (cacheError, exit 2, naming the file as a disposable,
//     git-ignored cache that may be deleted), not a conflict with L0. A
//     root without sources/ecfr/title-12/ is not the corpus root (exit 2).
//   - Beside it, when missing, fetch writes meta.yaml's fetch-owned fields in
//     the spec's order: cfr, tier, role, source, official, source_version_date,
//     retrieved_at (UTC), ecfr_up_to_date_as_of, sha256_raw. When meta.yaml
//     exists, fetch checks the stored state (l0's Read and Stored):
//     it is in the spec's schema, names the source (cfr, tier and role as the
//     source table gives them, source, official), and describes raw/'s one file,
//     raw/<source_version_date>.xml with sha256_raw's bytes; and that file
//     must be eCFR's latest, with eCFR's bytes. It never
//     rewrites meta.yaml, and keeps the fields other steps set.
//   - --date fetches that point in time into .cache/ecfr/title-12/ (git
//     ignores it), never into sources/, and writes no meta.yaml.
//
// Built (plan step 3; ADRs 0010 and 0011): `regcorpus meta set <section>
// <field> <value ...>` (metaset.go) sets version_effective_date or
// version_fr_citations in a stored source's meta.yaml and, but for what
// l0.Update's rule (above) changes, nothing else; every other field is
// refused (exit 2). It refuses a name in another case as fetch does; through
// l0.Update, under the source's lock, it first makes the stored-state check
// fetch makes, then the root check fetch makes of a body (storedRoot, ADR
// 0018), then sets the field and replaces meta.yaml whole; setting the value
// a field has writes nothing unless the write clears an unbound date or a
// stray hash (ADR 0018), which its line then names (ruleTail, from what
// l0.Update says it changed). version_effective_date is set as given; only
// its form is checked (internal/meta). Each citation, each given once, must
// be cited in a citation note (<CITA>) of the raw XML meta.yaml describes
// (anchors.Cited, which parse, fetch --verify and text make on the stored
// citations too, since round 2 of PR #11, and fetch --latest on a slice of
// Supplement I's, since plan step 8; it reads each run of a note's text on
// its own, shorthand pages too), and raw XML that is not well-formed or has
// another root refuses either field (exit 1); that checks membership only,
// not that the page is the amendment that produced the version. The values
// are read from the Federal Register and eCFR outside the tool (plan step
// 3's diff record, in its PR); meta set checks only what L0 itself can
// check.
//
// Built (plan step 5; ADR 0013): `regcorpus parse <section> ...`
// (parsecmd.go), offline, the chief of staff's choice of command. Its
// handler is here because the source table is; it passes each named source
// to internal/anchors' Write, which, through l0.Update, writes tree.json and
// text.md and sets sha256_text from the stored raw XML (and verified_on, if
// present, to null when sha256_text changes or it is a date not bound to
// sha256_text, removing a verified_sha256_text beside a date it sets to null
// or beside no date), printing meta.yaml's sha256_text, verified_on and
// verified_sha256_text, but a date that rule set to null, then what that
// rule changed, in the words meta set ends its line with (ruleTail): a date
// it set to null, and which rule did, or a stray hash it removed, not a hash
// it removed with its date. Sections are named, never defaulted. Every
// source in the table has its parser goldens (stage 01: a source joins the
// table only in the change that adds them; 1024.30 and 1024.31 since plan
// step 9, ADR 0017). A source can be refused for, say, what the stored-state
// check refuses; for a slice of Supplement I, its section's refusal (below);
// an overrides.yaml; a name differing only in case from a source file's or a
// directory's on the way; or raw XML that doesn't parse, is another kind's
// or section's, interprets another, doesn't cite a version_fr_citations, or
// holds a line break or an empty line text.md can't show. A refusal writes
// nothing for that source, and the run exits 1 if nothing else in it exits
// 2. Help aside, any error but a refusal exits 2, say no section, an unknown
// one, a flag, a failed read of a raw file, or a write that fails part-way,
// after printing the files it wrote, its error naming the file it was
// writing.
//
// Built (plan step 6; ADR 0014): `regcorpus fetch --verify` (verify.go,
// R1) and `regcorpus fetch --latest` (newer.go, R1b), flags of fetch that
// exclude each other and --date. Both read titles.json first, as every
// fetch does (exit 2 mid-import).
//   - Under the source's lock (l0.Update), before it asks for the version
//     list, it checks the stored source as text does (anchors.Check, round 2
//     of PR #11, §2): it refuses an overrides.yaml, for a slice of
//     Supplement I a refusal of its section (below), raw XML that doesn't
//     build (another kind's among it), is another section's or interprets
//     another, a version_fr_citations its <CITA> doesn't cite, and stored
//     files that aren't what parse derives, comparing tree.json and
//     text.md (l0.State.Stale) and sha256_text, naming each that differs
//     and regcorpus parse (worklist round 1, §1). Then eCFR:
//     its latest version, read from the version list (standOf, by Latest,
//     the one reading plain fetch shares), must be source_version_date
//     (newer, older or a removal is a *Finding, exit 1, its advice by
//     direction, none for a removal at the stored date); that version's
//     XML, built as parse builds it, must have tree.json's node paths in
//     order with their sha256s (a Supplement I comment heading's, which has
//     none there, worked out; below), and the stored sha256_text (F6: i,
//     T2), else the nodes, or the heading or paragraph that differs outside
//     them, are named; and its citation note (Tree.Note, for a slice the
//     appendix's), normalized by decision 13 alone, must be the stored raw
//     XML's, a note on one side only differing (the owner's Q2 and Q6, ADR
//     0018). The normalized text is the version (F1: A): sha256_raw, fresh
//     and stored, and, when compareTrees finds no change, the nodes whose raw
//     text differs are printed as information only. Then, only if that passes
//     (F4 c), govinfo: Client.Granule asks govinfo's link service for the
//     section's 2026-edition granule (F2: G1), on govinfo's own origin,
//     through the same get as eCFR, an error naming the URL that failed;
//     internal/govinfo reads it (its closed grammar and the layout rule, F3:
//     C1). Its heading and each paragraph, each side normalized by decision
//     13 alone, nothing trimmed, must equal the stored version's, the one
//     derived again, one for one, never the fresh fetch's (worklist round 2,
//     §1), and joined and hashed as sha256_text is (anchors.JoinSection),
//     give the stored sha256_text; what differs is printed by paragraph,
//     aligned (align, a longest common subsequence) so a split, merged, added
//     or removed paragraph shows alone. --verify sets only verified_on and
//     verified_sha256_text: the run's UTC date and the sha256_text it checked
//     on a match, unless a date bound to sha256_text is there already (F5:
//     V-a; ADR 0018); null, the hash removed, on a mismatch, over any date
//     (F4 a), and a *Finding (exit 1 that writes; F8: E-a). The lock is held
//     from the stored-state check through that write. Only after it is
//     released is the granule kept under .cache/govinfo/ by its sha256
//     (l0.StoreOnce): a cache, not evidence, which nothing reads back (§2);
//     if it can't be kept, exit 2 after the verdict is written. Every other
//     refusal or finding writes nothing; a network, eCFR or govinfo error is
//     exit 2.
//   - --latest reads each source's meta.yaml, after the stored-state check
//     and, for a section, the root check (storedRoot, ADR 0018), and its
//     version list, and writes nothing. eCFR's latest is the list's own
//     (standOf): one newer than source_version_date is a *Finding, exit 1
//     (F7: L1, report only; a slice of Supplement I, below); one older (the
//     list ends before it), or one that removed the source, is one too, by
//     the chief of staff's rulings (F8; worklist round 1, §5). An entry for
//     the stored date whose issue_date (Version.IssueDate, read only here)
//     is on or after retrieved_at's day, a possible reissue, or isn't a
//     YYYY-MM-DD date (but not "" or null), is printed as information only,
//     a date as a date and anything else quoted, whatever else --latest
//     finds once it has read the list (reissueNotes; PR #13's round 6, 1b).
//     R1b's Supplement I clause is built in plan step 8 (below).
//   - No upstream byte reaches the output unescaped. The guarantee is the
//     sink (internal/sink; worklist round 3, §1): every line fetch writes,
//     to stdout or stderr, a say line or an error, goes through the Writer
//     cmd/regcorpus gives it, which writes each C0 control but the LF ending
//     the line, DEL, each C1 control, U+2028, U+2029 and each byte that isn't
//     UTF-8 escaped, as \xNN or \uNNNN; so a value or a message, quoted or
//     not, can't forge a line or move the terminal. Its help text is
//     written with sink.Print. Before it, an upstream value printed is
//     validated to its form or quoted, so it reads back (worklist round 2,
//     §3): eCFR's dates and identifiers are checked (Versions, ParseDate);
//     issue_date as above; a root element's name and values (rootElement,
//     parse.Qualified); a URL a redirect led to must be printable ASCII
//     (getFrom); an HTTP status, a DOCTYPE, PI or XML declaration
//     parse.WellFormed refuses, a heading or a paragraph in a diff, a
//     block's text in internal/parse's errors about a slice, and a
//     granule's values in internal/govinfo's errors, and a citation note
//     --verify compares, are quoted.
//     encoding/xml's own messages for XML that is not well-formed are
//     printed as it writes them, and a name there may hold a C1 control or
//     a separator (U+0085, U+2028): the sink escapes it.
//
// Built (plan step 7; ADR 0015): `regcorpus text [--json] <anchor>`
// (textcmd.go). Its handler is here, as parse's is, because the source
// table is (the chief of staff's F7): TextMain passes the table to
// internal/lookup as a lookup.Corpus, each section by its name, its stored
// form and, since plan step 8, the source holding Supplement I's comments
// on it (commentsOn: supplement-i/41 for 1024.41; none for 1024.30 or
// 1024.31), and internal/lookup resolves and prints, offline, checking the
// source as --verify's first check (storedVersion) does, through the one
// check, anchors.Check (round 2 of PR #11, §2). The corpus root check
// every command here makes is l0.CorpusRoot (checkRoot), which
// internal/lookup shares.
//
// Built (plan step 8; ADR 0016): Supplement I's official comments on
// 1024.41, the source supplement-i/41 (the chief of staff's F13), second in
// the source table: Kind appendix (KindAppendix, root <DIV9
// TYPE="APPENDIX">), Identifier "Supplement I to Part 1024", tier
// regulator_interpretation, role inventoried, the comments form, and
// Interprets 1024.41, whose stored source its comment headings resolve
// against (Source.stored gives l0.Source.Interprets). The comments form is
// the one predicate of a slice (Source.isSlice; plan step 9, ADR 0017): it
// alone picks govinfo's URL and reader and every other choice between a
// slice and a section (PR #13's round 1, §8, N5b), while what eCFR is
// asked for and what its XML must be, the query key (Source.query) and the
// root element (Source.root), follow Kind; a test checks that a source's
// Kind, Form and Interprets agree. What a stored raw file is read as
// follows its Form, and the section a slice's headings resolve against its
// Interprets, through the one check (anchors, parse.ParseAs); a test
// checks, for every source, that it reads
// only Source.root's of the roots it lists, among them each element and
// TYPE in lower case, and each upper-case TYPE with one space before it or
// one after it (PR #13's round 3, §1; round 4, N1; round 5, S2).
//   - fetch stores the whole appendix as eCFR serves it, as for a section;
//     with no section named it fetches supplement-i/41 too. meta set sets
//     its version fields as for a section (the owner's F3: the stored
//     appendix version, 2025-07-15 and ["90 FR 20793"]).
//   - parse writes its tree.json, text.md and sha256_text through
//     anchors.Write, which checks its meta.yaml and raw file, and that it
//     has no overrides.yaml, then 1024.41 (the chief of staff's F8), then
//     builds its raw XML against 1024.41's tree.
//   - --verify checks it in the same three steps: the stored source
//     (anchors.Check, its headings resolved against 1024.41 as CheckStored
//     vouches for it); eCFR's latest, fetched and built against the same
//     tree, compareTrees naming a heading by the paragraph it names
//     (anchors.Name) and comparing it by the Hash of its own text, since
//     it has no sha256; then govinfo, Client.Granule asking for Supplement
//     I's granule by its path (govinfo.SupplementIPath, volume 8), never
//     the link service, which has none for an appendix, and
//     govinfo.ReadComments slicing it as parse does (the owner's F1, the
//     chief of staff's F12).
//   - --latest checks its stored files as --verify's first step does
//     (anchors.CheckStored), since sha256_text is what it compares. When
//     eCFR's latest version is newer, removed nothing and is dated no later
//     than the date eCFR is up to date as of (titles.json's, which every
//     fetch reads first), it fetches that version and builds its slice
//     (latestSlice, newer.go): a sha256_text other than the stored one, or
//     fetched XML that doesn't build, is a *Finding, exit 1; the stored one
//     is information, the lines about that version marked so, exit 0 (the
//     owner's F11; PR #13's round 1, §7, N3). A request that fails, or a
//     response that isn't UTF-8, isn't well-formed XML or has another root,
//     is an error, exit 2. Only sha256_text is compared, not the tree, so
//     the line says the comments "hash to the stored sha256_text" (N2). A
//     newer latest version that removed nothing and is dated after that
//     date is a *Finding, exit 1, its XML never asked for (N1). An older
//     latest version, or one that removed the appendix, is a *Finding by
//     the version list alone, as for a section. It is the one source
//     --latest fetches XML for.
//   - text passes each section's comments source to internal/lookup
//     (corpus, textcmd.go); a slice of Supplement I is reached only through
//     the section it interprets, since its anchor IDs are under that
//     section's.
package ecfr
