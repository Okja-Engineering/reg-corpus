# 0015. `regcorpus text` prints one anchor's own text, its children's IDs and its source's `meta.yaml`

- **Status:** Accepted
- **Date:** 2026-11-26
- **Decided by:** the owner, 2026-11-26 about 10:23 CST, in chat (answers to the chief of staff's questions), quoted on PR #11 (https://github.com/Okja-Engineering/reg-corpus/pull/11#issuecomment-7198137757): (F1) "Own text + child IDs (Recommended)"; (F2) "All of meta.yaml + sha256 (Recommended)"; (F3) "Exact IDs only (Recommended)"; (F8) "ADR 0015 + acceptance (Recommended)"; and the owner, 2026-11-28 about 19:30 CST, in chat (answer to the chief of staff's round-2 question), quoted on PR #11 (https://github.com/Okja-Engineering/reg-corpus/pull/11#issuecomment-7248834887): (Q5) "Writer nulls it (Recommended)". Each call is only what its option text says (Options considered, below). The rest are agents' choices, not the owner's: the chief of staff's rulings (F4, F5, F6, F7; the step's mandate's assumptions 1–13 and its definition of done, which fix among other things the output's form: verbatim, in document order, offline, the plain and JSON shapes; and the round-1 and round-2 review rulings, §1 of round 1 replacing F6's I2 with I3) and the implementer's choices, each marked below.
- **Amended:** 2026-11-29 by ADR 0016. Its F5's "an anchor with an `interp` segment under 1024.41 exits 1", §5's "An `interp` segment names plan step 8 only under 1024.41", the order of checks' "an `interp` segment (step 8 under 1024.41, else no anchor)", and the source table's `Comments` (a plan step), as the implementer's choices and the package docs name it, describe `text` before plan step 8: since then `internal/ecfr`'s source table has no `Comments` (the appendix entry's `Interprets` and `commentsOn` replace it), `lookup.Source.Comments` is the source holding a section's comments (`supplement-i/41` for 1024.41), comment anchors resolve, and a regulation anchor of a section whose comments the corpus keeps (1024.41) also prints `comments:`, the IDs of the comments on it, or `none`, and one of any other section no comments line (`comments` in `--json`; the owner's F14 call, "Add a comments: line (Recommended)"; where it is printed, the chief of staff's round-1 ruling on PR #13, §6), so `text` on a paragraph of 1024.41, or on a comment or sub-item on one, reads and checks both sources, and prints nothing when either refuses. The output's "`children: ` and its children's IDs in document order, space-separated, or `none`; `meta.yaml: ` and the source's `meta.yaml` path" and "the keys `anchor`, `text`, `sha256`, `children` (an array), `meta_path` and `meta`" gain that line and that key, each after `children`. In the order of checks' "then the stored files, through `anchors.CheckStored`" and "then the anchor in the derived tree", a comment's or sub-item's files and tree are Supplement I's, and that check also checks 1024.41's, against which the comment headings resolve. A paragraph that 1024.41's derived tree holds then has Supplement I's files checked, against that tree; an ID it doesn't hold is refused without reading them. Its Context's "Supplement I is not in the source table (step 8)" describes the corpus before plan step 8, which adds it. Its Spec changes' "and every field of its source's `meta.yaml` as stored (`--json`: the same, as one JSON object). It reads" (row 15) and "prints one anchor's own text, verbatim, its `sha256`, its children's anchor IDs and its source's `meta.yaml`" (R8) gain that comments line, row 15's "are what it derives. `version_effective_date`" gains that the other source is checked too, and its "an anchor a later plan step builds (1024.30's and 1024.31's, step 9; Supplement I's comments on 1024.41, step 8)" (row 15) and "1024.41's anchors resolve; 1024.30's and 1024.31's are step 9's, Supplement I's step 8's" (plan step 7) describe `text` before plan step 8, which builds Supplement I's comment anchors and that line. The Consequences' "What a call costs" figures are step 7's, before the comments line: since then a call on a paragraph of 1024.41 also builds Supplement I, about 15 ms of CPU in-process and 20 ms a process (ADR 0016, Consequences). Round 2's §2's "the raw XML's section is the source's", the implementer's choices' "the raw XML's section, its citation note, `Derived.Stale`", "One: the derived tree's `section` is the source's" and "(steps 2 to 5: overrides, `Build`, section, citations)", and its Spec changes' "the raw XML builds and is the source's section" (row 15) give the one check before PR #13's round 3: since then its build reads the raw XML only as the source's kind (a section's root, or Supplement I's appendix root), and its section check also refuses a tree that interprets another section than the source does (the chief of staff's round-3 ruling on PR #13, §1).
- **Amended:** 2026-12-02 by ADR 0017. F5's "1024.30's and 1024.31's anchors exit 1", from the source table's `Goldens`, the resolver's `Pending` and `ErrNotBuilt`, the order of checks' "and `Pending` (step 9)", F4's "one a later step builds names the ID and the plan step", F7's "passes the source table, each source's name, `l0.Source` and `Goldens`", the implementer's choices' "`Pending`, the table's `Goldens`", "`ErrNoSource`, `ErrNotBuilt` and `ErrNoAnchor` name the misses" and "as `parse` checks the root before a source's goldens", its Spec changes' "an anchor a later plan step builds (1024.30's and 1024.31's, step 9; …)" (row 15) and the Consequences' "plan step 9 clears `Goldens` for 1024.30 and 1024.31, and their anchors resolve with no change here but definition anchors (`1024-31-day`), which `internal/anchors` doesn't name yet" describe `text` before plan step 9: since then both sections' anchors resolve, a definition's and a labeled paragraph's under one among them, and `Pending`, `ErrNotBuilt` and the table's `Goldens` are removed (the chief of staff's C5), so no miss names a plan step, `ecfr` passes no `Goldens` to `internal/lookup`, and `parse` has no goldens to check after the root. `find` takes an anchor by `parse.Kind.Anchor()`, so neither a comment heading nor 1024.31's introductory paragraph resolves (the architect's choice); `1024-31` is still a section's own ID, no anchor (row 15's rule, which the owner's F3 call kept). Its Spec changes' copy of stage 01's "nothing written) until plan step 9", in the paragraph on `regcorpus parse`, describes `parse` before plan step 9: since then it writes all four sources' files. These were too broad when written (PR #14's item 5; the owner's call there): "`parse`, `fetch --verify` and `text` check a stored source the same way, through one shared, network-free function", "`parse`, `fetch --verify` and `text` refuse the same stored states, through one check", row 15's "checks them as `regcorpus parse` and `fetch --verify` do, through one check, deriving them again", in its Spec changes, and the copies there of the lines it adds to ADRs 0013 and 0014, as `parse` makes only that function's `anchors.derive` and replaces derived files that differ, where `fetch --verify` and `text` refuse them; "one replaced between two reads differs from what `Build` derives, and is refused", as a `meta.yaml` replaced after it is read and checked isn't read again; and "Any failure exits 1, nothing printed.", as a raw file that can't be read exits 2, as F4 gives "a file that can't be read".
- **Amended:** 2026-12-05 by ADR 0018. Round 2's §1 ("A hand-set `verified_on` … can't be checked offline", with round 3's "nothing binds a date to the text a run saw"), round 3's §2 ("Closing that class needs a binding … the owner's call and not this PR's") and the Consequences' "nothing binds a date to the text a run saw … A binding … would close it" describe `text` before ADR 0018: `verified_sha256_text` binds a date to the `sha256_text` a run checked, the writer nulls an unbound one, and `text` refuses one in the `meta.yaml` it prints and, for a paragraph of 1024.41, in Supplement I's, exit 1 (ADR 0018's Q1, Q5 and Q9). Row 15's "`verified_on` are printed as stored, checked for form only", and round 2's §2's, gain that check, and row 15's "and a stored file that refuses exit 1" and F4's "or a stored file refuses (F6)" gain a date not so bound, which the order of checks refuses last, after "then the anchor in the derived tree" (the architect's choice). Round 2's §2's "`parse`, `fetch --verify` and `text` check a stored source the same way" and the Consequences' "`parse`, `fetch --verify` and `text` refuse the same stored states, through one check" hold for that one check, which accepts every binding state: only `text` refuses an unbound date, which `parse` sets to `null` and a passing `fetch --verify` renews. Q5's option text "a new sha256_text sets verified_on to null in the same write, and an unchanged one keeps it", Decision 5's "and an unchanged one keeps it", round 2's §1's "an unchanged `sha256_text` keeps it, so a matching re-parse changes nothing" and the Consequences' "a parse that changes nothing keeps the date" hold for a date bound to `sha256_text`. The writer's rule they give, with round 2's §1's "`fetch --verify` is unaffected, since it never writes `sha256_text`", the copies in its Spec changes of row 10 ("but a write of a `sha256_text` other than the stored one sets `verified_on`, if present, to `null` in the same write"), row 15 ("which, if present, a write of a new `sha256_text` sets to `null` (decision 10)"), the `meta.yaml` line (", and, if present, when a new sha256_text is written (decision 10)"), plan step 5 ("keeping the other fields but `verified_on`, which, if present, a new `sha256_text` sets to `null`") and stage 01 ("A new `sha256_text` sets `verified_on`, if present,"), and the lines it adds to ADRs 0010, 0013 and 0014, describe the writer before ADR 0018, since which, in every write, a new `sha256_text` (ADR 0015's Q5) or a `verified_on` date not bound to `sha256_text` (the owner's Q1) sets `verified_on`, if present, to `null`, the `verified_sha256_text` beside it removed with it (the architect's `meta.Unbind`), and a `verified_sha256_text` beside no date, a stray hash, is removed (the owner's Q8). The implementer's choice "The reset is `l0.Update`'s" says "`meta set` and `fetch --verify`, which never change `sha256_text`, are untouched", which describes the writer before ADR 0018, whose rule reaches every write, and "`parse`'s `meta.yaml` line gives `sha256_text` and, when there is one, `verified_on`", which since gives `verified_sha256_text` too and, where the write set a date to `null` or removed a stray hash, says so in the words `meta set`'s line ends with, naming for a date the rule that set it to `null` (the ship gate's rounds 1, R4, and 2). Its Context's "a `meta.yaml` with all 13 fields" describes 1024.41 before ADR 0018, whose live run wrote a fourteenth field, `verified_sha256_text` (the owner's Q1 and Q4).

## Context
Plan step 7 builds R8's `text` command:

> 7. `regcorpus text <anchor>`.

R8 said:

> - `regcorpus text <anchor>` prints one anchor's text and its source metadata.
> - …
>
> Output is plain text by default, with `--json` for tools. No command prints more than the records asked for.

(the "…" marks the `topics` line, cut here)

and its acceptance item named `show` and `topics`, not `text`:

> - [ ] **R8:** `regcorpus show RX-41-ACK-01` prints the record with its verbatim anchor text and its anchor rules. `regcorpus topics acknowledgment` prints the ID. An unknown term exits non-zero.

So AGENTS.md's "a tool step ends when … its acceptance command behaves as
the spec says" had no command to run for step 7.

- **"One anchor's text".** The spec defines own text ("an anchor's text
  excluding its children, with its label and heading"), and each node's
  `sha256` in `tree.json` covers its own text alone (decision 13). It
  didn't say whether a lookup also says where an anchor's children are.
  For a lead-in, the own text is often only its heading: `1024-41-b-2`'s
  is "(2) Review of loss mitigation application submission—", and
  `1024-41-c-4-ii-A`'s is "(A)". `text.md` holds no anchor IDs (ADR 0013,
  T1, to keep eval arm (a) text-only), so without them a reader of a
  lookup can only guess a child's ID.
- **Anchor syntax.** The spec's one form is "Definitions", Anchor:
  `1024-41-b-2-i-B`, `1024-41-b-2-i-interp-1`, `1024-31-day`.
  `anchors.ID` makes the first from a node's label path (ADR 0013), case
  sensitive, since a capital is its own level. Nothing parsed an anchor ID
  back to a source and a node: the resolver this step builds is the one
  C6's quote matching (step 13), `inventory --init` (step 14), `show` (step
  15) and `verify` (step 19) need too.
- **What is stored.** 1024.41 has `tree.json` (91 nodes) and a `meta.yaml`
  with all 13 fields. 1024.30 and 1024.31 have no `tree.json` (step 9);
  Supplement I is not in the source table (step 8).
- **Where the source table is.** Unexported, in `internal/ecfr`, beside the
  network client (ADRs 0010, 0013); a command that needs it has its handler
  there and passes an `l0.Source` to a network-free package.

## Options considered
The chief of staff asked the owner four questions, and in round 2 a
fifth (Q5, below). Every question and every option offered, quoted as
offered (PR #11's comments):
- F1, "What prints": "Step 7, `regcorpus text <anchor>`: besides the
  anchor's own verbatim text, what should it print? Example: 1024-41-b-2's
  own text is only its heading \"(2) Review of loss mitigation application
  submission—\", so without more a reader must guess the child IDs."
  - **"Own text + child IDs (Recommended)"**: "Prints the anchor's own text
    plus its children's anchor IDs, with no child text. A reader can walk
    the tree, and no extra rule text is printed." Chosen.
  - **"Own text only"**: "The literal minimum. A reader can find children
    only by guessing their IDs."
  - **"Own text + whole subtree"**: "Reads like the document, but prints
    more than one anchor, and the printed text no longer hashes to the
    printed sha256."
  - **"Child IDs, plus --subtree"**: "Like the first option, plus a
    --subtree flag that prints each descendant's own text under its ID."
- F2, "Metadata": "Step 7, `regcorpus text`: which source metadata should
  print with the anchor text?"
  - **"All of meta.yaml + sha256 (Recommended)"**: "Every field in the
    source's meta.yaml, as stored, plus the node's own sha256. Nothing is
    hidden, and no one has to decide what counts as provenance." Chosen.
  - **"A chosen subset"**: "cfr, tier, role, the version dates and
    verified_on, plus the node's sha256. Shorter."
- F3, "Anchor form": "Step 7, `regcorpus text`: which anchor forms should
  it accept?"
  - **"Exact IDs only (Recommended)"**: "For example `1024-41-b-2-i-B`,
    matched exactly and case-sensitively. It is the spec's one form, and B
    and b are different levels." Chosen.
  - **"Also the CFR form"**: "Also accepts `1024.41(b)(2)(i)(B)` and prints
    the canonical ID. Friendlier, but it is a second syntax to specify and
    test."
  - **"Case-insensitive IDs"**: "Easier to type, but it hides a wrong level
    (B vs b)."
- F8, "Paperwork": "Step 7: R8's acceptance list tests `show` and `topics`
  but not `text`. Should step 7 record your calls in a short ADR 0015 that
  adds a `text` acceptance item to the spec?"
  - **"ADR 0015 + acceptance (Recommended)"**: "Records your calls and adds
    this acceptance item: `regcorpus text 1024-41-b-2-i-B` prints that
    anchor's own text and its source metadata; an unknown anchor exits
    non-zero." Chosen.
  - **"No ADR"**: "Treat the calls as already within R8. The acceptance gap
    stays open."
- Q5, "verified_on" (round 2, 2026-11-28): "Step 7, round 2: in ADR 0010
  you chose \"One shared writer\" for meta.yaml, where \"each step sets
  only its own fields\". To keep a stale verified_on from sitting beside
  new text, round 2 makes that writer set verified_on to null whenever
  parse writes a different sha256_text. That's a write to step 6's field
  during a step 5 write. 1024.41 is unaffected, since its text doesn't
  change. Which do you want?"
  - **"Writer nulls it (Recommended)"**: "As built: a new sha256_text sets
    verified_on to null in the same write, and an unchanged one keeps it.
    ADR 0010 gets an Amended line; your option text stays quoted as given.
    Run fetch --verify again to re-vouch." Chosen.
  - **"parse refuses instead"**: "parse leaves verified_on alone, but
    refuses to write a new sha256_text while verified_on holds a date. The
    only way out is to clear it by hand, so this is clumsier but keeps
    each step to its own fields."
  - **"Print it as stored"**: "No writer change. text and its -h say
    verified_on is printed as stored and may predate the current text. The
    gap the review found stays open."

Ruled by the chief of staff, as the step's mandate drafted them, each
following what `parse` and `fetch` already do (F4 to F7 are the mandate's
question numbers; "F5" alone in this ADR is the mandate's, ADR 0014's F1
and F5 are named as ADR 0014's, and a code confirm's finding by its
round: round 2's code confirm's F5, round 3's code confirm's F3):
- F4, exit codes: within the CLI's 0/1/2 (chosen), or every miss 1, or a
  miss listing the anchors that exist (91 IDs, more than asked for).
- F5, sources not built yet: refuse with the plan step that builds them
  (chosen), or print a section's `meta.yaml` alone (not an anchor).
- F6, checks before printing: I2, check what it reads (chosen, then
  replaced on review, round 1, §1); I1, trust `tree.json`; I3, I2 plus the
  raw XML's hash and a rebuild compared through `State.Stale` (heavier, and
  a read would depend on the parser; chosen in round 1).
- F7, where the code lives: A, the handler in `internal/ecfr` and the
  resolver and printers in `internal/lookup`, which never imports
  `internal/ecfr` (chosen); B, move the source table out (refactors merged
  code and amends ADRs 0010 and 0013 for no step 7 gain); C, everything in
  `internal/ecfr` (the resolver then pulls in the network client).

## Decision
The owner decided, each call only what its option text says:
1. (F1) `regcorpus text` prints an anchor's own text and its children's
   anchor IDs, never a child's text.
2. (F2) It prints every field of the source's `meta.yaml`, as stored, and
   the node's own `sha256`.
3. (F3) It reads anchor IDs only, matched exactly and case-sensitively:
   `1024-41-b-2-i-B` resolves; `1024.41(b)(2)(i)(B)` and `1024-41-B` don't.
4. (F8) This ADR records the calls, and R8's acceptance gains the item
   quoted above.
5. (Q5, 2026-11-28, on round 2's §1) The one writer of `meta.yaml` sets
   `verified_on`, if present, to `null` in the same write when a new
   `sha256_text` is written, and an unchanged one keeps it (an absent
   `verified_on` stays absent: the implementer's reading); ADR 0010 gets an Amended line,
   its option text quoted as given, and `fetch --verify` re-vouches.

The chief of staff ruled (agents' choices), as the step's mandate drafted
them (its assumptions 1–13 and its definition of done; those below are
the ones a reader of this ADR needs):
- **F4.** Exit 0 printed. Exit 1: the ID names a source but no anchor in
  it (an unknown label, another case, a section's own ID such as
  `1024-41`); its source's anchors are a later step's (F5); or a stored
  file refuses (F6). Exit 2: usage (no anchor, more than one, an unknown
  flag); a string that names no source (`1024.41(b)`, `1024-40-a`), as
  `parse` treats an unknown section; not the corpus root; a file that
  can't be read. Nothing goes to stdout on an error. What a miss names,
  as the messages say it (reworded in round 1, §5; F4 as drafted said a
  miss "names the anchor and its source and lists nothing else", which
  over-claimed): no such anchor names the ID and its source ("no anchor
  "1024-41-z" in 1024.41"), with the reason for a section's own ID and
  an `interp` segment where no comments are; one a later step builds
  names the ID and the plan step; a string that names no source names
  it and lists the section IDs it could start with (`1024-41, 1024-30,
  1024-31`) and an example, as `parse` lists the known sections.
- **F5.** 1024.30's and 1024.31's anchors exit 1, "anchors for 1024.31 are
  plan step 9's", from the source table's `Goldens`; an anchor with an
  `interp` segment under 1024.41 exits 1, "Supplement I comment anchors
  are plan step 8's" (under 1024.30 and 1024.31 it is no anchor: round 1,
  §5).
- **F6 (I2, replaced in round 1 by I3, below).** As first ruled, before
  printing, it checked only what it read: `l0.Read` (exact names, case
  variants refused, a strict `meta.yaml`); the `meta.yaml` names the
  source as the source table does; `tree.json` decodes strictly and its
  `section` is the source's; the anchor's `sha256` is `anchors.Hash` of
  its own text; and `anchors.SHA256Text` of the tree is `meta.yaml`'s
  `sha256_text`. It read no raw XML or `text.md`. It never reads
  `.cache/`, `registry/` or `staging/`, or anything from the network.
- **F7 (A).** `ecfr.TextMain` is a thin handler beside `parse`'s; it
  passes the source table, each source's name, `l0.Source` and `Goldens`,
  to `internal/lookup`, which holds the resolver and the printers and
  imports `internal/l0`, `internal/meta`, `internal/parse` (until round 2,
  whose shared check returns its tree through `internal/anchors`),
  `internal/anchors` and `internal/sink`, never `internal/ecfr`; a test
  proves `go list -deps` of it holds no `net/http`.
- **The output** (the mandate's assumptions 4, verbatim, 5, offline, and
  9, through the sink, and its definition of done, the plain and JSON
  shapes; that assumption 5 reads no raw XML and no `text.md` is replaced
  by round 1's §1, below). Plain, a line each:
  the anchor ID; its own text, verbatim, as `parse` derives it and
  `tree.json` holds it (never normalized or wrapped); an empty line; `sha256: ` and the node's
  `sha256`; `children: ` and its children's IDs in document order,
  space-separated, or `none`; `meta.yaml: ` and the source's `meta.yaml`
  path; then each line of that `meta.yaml` as `meta.Marshal` renders it,
  which is the stored file's bytes. `--json`: one line, a JSON object with
  the keys `anchor`, `text`, `sha256`, `children` (an array), `meta_path`
  and `meta` (an object keyed by the `meta.yaml` field names, in schema
  order, absent fields left out, `verified_on` null when null). Every line
  goes through the sink, one Write per line; `--json` is one Write, one
  compact line, `encoding/json` with HTML escaping off (assumption 9).
- **No lock** (assumption 10). `text` writes nothing, and every writer
  replaces a whole file by rename, so a file read is never half written;
  one replaced between two reads differs from what `Build` derives, and is
  refused.

On review of PR #11 (round 1, head 420c5bc), the chief of staff ruled, from
its reconciled worklist of four hunters' reports:
- **§1, I3 replaces F6's I2.** An anchor ID resolves to exactly the own text
  `parse` derives for that label path from the stored raw XML, byte for
  byte, and the `meta.yaml` printed describes that text (made exact in
  round 2, §2: of its fields, `cfr`, `tier`, `role`, `source` and
  `official` must name the source as the source table does,
  `source_version_date` must name the one raw file, `sha256_raw` must be
  its sha256, each of `version_fr_citations` must be cited in its
  citation note, and `sha256_text` must be what `parse` derives from it;
  `version_effective_date`, `retrieved_at`, `ecfr_up_to_date_as_of` and
  `verified_on` are printed as stored, checked for form only, and only
  `fetch --verify` vouches for `verified_on`). Why: I2's checks
  bound only normalized hashes of the decoded tree, not the label paths
  (the IDs), the tree's shape (the children line), the verbatim bytes
  past normalization or the JSON encoding; so a hand-edited `tree.json`
  put another anchor's text, or a text not verbatim, under a real ID with
  exit 0 and verified provenance beside it. C6 (`check --corpus`) doesn't
  catch that, and steps 13, 14, 15 and 19 reuse the resolver. So the
  resolver derives the source again as `fetch --verify`'s first check does
  (ADR 0014): `l0.Read`; `l0.State.Stored` (`meta.yaml` names the source;
  `raw/` holds exactly the raw file, its sha256 `sha256_raw`); no
  `overrides.yaml`; `anchors.Build` of the raw XML; and `tree.json`,
  `text.md` and `sha256_text` must be what it builds (`l0.State.Stale`,
  through `anchors.Derived.Stale`). Any failure exits 1, nothing printed.
  The ad-hoc tree checks this makes redundant go; one stays (below).
- **§2, the resolver owns the root check.** `Corpus.Anchor` checks the
  corpus root (`l0.CorpusRoot`); "not the corpus root" is the typed
  `lookup.ErrNotRoot` (exit 2), so the resolver's errors mean the same to
  every caller; `TextMain` keeps no copy.
- **§3, exit 0 means the output was written.** The sink keeps its first
  write error (`sink.Writer.Err`), and `run` turns a stdout write failure
  into exit 2 with a stderr line ("regcorpus: writing stdout: ..."), for
  every command and help, whatever the command's own code, since its
  output is not what it says. The tests use a stdout open read-only: Go's
  runtime opens `/dev/null` on a closed fd 1 at start, so `>&-` can't
  make a write fail. (What a closed pipe does is round 2's §4, below.)
- **§4, one JSON line through the sink.** `internal/sink` writes a value as
  one JSON line, through the sink, that decodes to the value; `text
  --json` uses it, so `lookup` no longer knows the sink's escape table.
  The DEL tests moved with it.
- **§5, what misses name.** An `interp` segment names plan step 8 only
  under 1024.41 (step 8 slices out only the 41() comments); under 1024.30
  or 1024.31 it is no anchor. A section's own ID, such as `1024-31`, is no
  anchor under any source. The claims about messages are reworded to what
  the messages say (F4, above, and `-h`), not the messages to the claims.
- **§6, test fixtures are built from raw XML.** Tests kill three surviving
  mutants (sorted children, HTML escaping on, NFC-normalized text), and
  with §1 their fixtures need raw XML: each `text` fixture is a raw XML
  file and what `anchors.Build` derives from it; a forgery is a stored
  file edited after, with its hashes recomputed where the class needs it.
  So the payload rows of `cmd/regcorpus`'s sink test hold a tab, DEL and a
  C1 control, characters raw XML can carry: `regcorpus parse`
  (`anchors.Build`) refuses a line break in a text (LF, CR, U+0085,
  U+2028, U+2029) and XML holds no other C0 control, so LF, ESC and U+2028
  can no longer reach `text`'s stdout, and `sink`'s own tests cover them.
- **§7, the flags are the stdlib's, and said so.** Flags come before the
  anchor, as `fetch` takes them before sections: `text 1024-41-a --json`
  is a usage error (two arguments). `--json=false` is taken, the last of
  two `--json` flags wins, and `-h` and `--help` exit 0: the stdlib
  `flag` package's behaviour, which `fetch` shares; `-h` says so, rather
  than refusing it. `-h`'s exit-1 list names a file on the way, not only a
  symlink, and the usage's exit-2 summary names "names no source" and "not
  the corpus root".
- **§8, the record.** This ADR's credits, quotes and links (no change of
  ruling).

On review of PR #11 (round 2, head a6ba3ec), the chief of staff ruled, from
its reconciled worklist of the code and record confirms:
- **§1, `verified_on` vouches for one `sha256_text`.** From the owner's
  step 6 calls (ADR 0014's F1 "Normalized text (Recommended)" and ADR
  0014's F5 "First matching run (Recommended)"): `verified_on` says govinfo's 2026 edition
  matched *this* `sha256_text`, so it must never sit beside a
  `sha256_text` no matching run saw. Whatever writes a `sha256_text` that
  differs from the stored one sets `verified_on`, if present, to `null`
  in the same write, once, in the one writer; an unchanged `sha256_text`
  keeps it, so a matching re-parse changes nothing. `parse` reports the
  reset on its stdout line; `fetch --verify` is unaffected, since it never
  writes `sha256_text`. A hand-set `verified_on` (a forged date or
  `null`) can't be checked offline: `-h` and this ADR say it is printed
  as stored and only `fetch --verify` vouches for it (made exact in round
  3, §2: nothing binds a date to the text a run saw, so a pairing made
  outside the writer, such as a clean git merge of a branch that
  re-parsed into one that ran `fetch --verify`, or a hand-set
  `sha256_text` and then `parse`, can pair a date with text no run saw).
  Why: `parse` (after a raw edit
  with its hash fixed, or any later parser or normalization change)
  carried an old date over to new text, and `text` printed it, exit 0.
  The rule is now the owner's call too: this ruling is its origin, but a
  write to step 6's field during a step 5 write goes past ADR 0010's
  option text ("Each step sets only its own fields through it"), so the
  chief of staff asked, and the owner answered on 2026-11-28 "Writer
  nulls it (Recommended)" (Q5, decision 5 above; quoted on PR #11,
  https://github.com/Okja-Engineering/reg-corpus/pull/11#issuecomment-7248834887),
  which settles the ADR 0010 question.
- **§2, one function checks a stored source.** `parse`, `fetch --verify`
  and `text` check a stored source the same way, through one shared,
  network-free function, in this order: its identity and raw file
  (`Stored`); no `overrides.yaml`; a build; the raw XML's section is the
  source's; the derived files and `sha256_text` (Stale). The citation
  check that `meta set` already ran offline (ADR 0011) joins it, so a
  hand-edited citation is refused wherever the source is checked (where
  in the order it goes, fifth, before Stale, is the implementer's
  choice, below). `parse` uses its write half,
  `fetch --verify` and `text` its check half; `lookup`'s copy goes.
  `fetch --verify`'s output stays byte-identical but where the new checks
  refuse. Which printed fields are checked and which are printed as
  stored is said exactly, in `-h`, round 1's §1 above and row 15. Why:
  `lookup`
  repeated `--verify`'s sequence and added a section check the other two
  lacked, so `parse` wrote 1024.30's tree into 1024.41/ with exit 0, and
  `text`'s advice ("run regcorpus parse") looped.
- **§3, `sink.JSON` refuses invalid UTF-8.** A value holding a byte that
  isn't UTF-8 is an error, and nothing is written, rather than a U+FFFD:
  steps 15 and 20 will reuse `sink.JSON`, and a silent U+FFFD is the
  defect class `Normalize` already refuses.
- **§4, what stdout failures do, said exactly, and SIGPIPE not handled.**
  A write error exits 2; a reader that closes the pipe ends the process by
  SIGPIPE (141 in a shell), as with any Go program; with `>&-`, Go's
  runtime writes to `/dev/null`, exit 0.
- **Round 2's code confirm's F5 (a nit).** `l0.State.Names`, with one caller,
  is unexported.

On review of PR #11 (round 3, head e7a2e25), the chief of staff ruled, from
its reconciled worklist of the code and record confirms, all LOW:
- **§1, `parse` keeps main's words.** Round 2 was to change `parse`'s
  output only where the new section and citation checks refuse, and in
  the `verified_on` report; its overrides and Build refusals had taken
  `fetch --verify`'s words. `parse` keeps main's words for both, through a
  caller phrase as `Check`'s `use` is for the stale refusal, and `fetch
  --verify` keeps its own; the one check stays one function. Both are
  pinned byte for byte against main's text.
- **§2, `verified_on`'s limit, stated exactly.** Through the writer the
  rule holds, but a pairing made outside it (a clean git merge of a
  branch that re-parsed into one that ran `fetch --verify`; a hand-set
  `sha256_text`, then `parse`) survives every command. Closing that class
  needs a binding, such as `meta.yaml` recording which `sha256_text` a run
  matched: a schema change, so the owner's call and not this PR's (the
  chief of staff offers it as a follow-up). `-h` and round 2's §1 above
  state the limit.
- **§3, two test gaps.** `frCitation`'s word boundary is pinned ("a90 FR
  20792" cites no 90 FR 20792), and `text`'s own stale phrase ("prints
  only what it derives again"), byte for byte.
- Deferred, with reasons (Consequences, below): `Cited`'s grammar (round
  3's code confirm's F3) and a TOCTOU between reads (K5).

The implementer's choices (an agent's), each with its reason:
- **The resolver is `lookup.Corpus.Anchor`.** A `lookup.Corpus` is the
  corpus root, the directory every source is under, and the source table
  as `lookup.Source`s (`Name`, `Stored`, `Pending`, the table's `Goldens`,
  and `Comments`, the table's new field naming the step that builds a
  source's Supplement I comment anchors, set for 1024.41 alone, which
  carries §5); `ecfr`'s `corpus` builds it. Why: steps 13, 14, 15 and 19
  resolve anchors too, and the table stays where ADR 0013 put it.
  `lookup.ErrNotRoot` (round 1: it is `l0.ErrNotRoot`, which
  `l0.CorpusRoot`'s error wraps, so `ecfr`'s commands share it),
  `ErrNoSource`, `ErrNotBuilt` and `ErrNoAnchor` name the misses for later
  callers (`errors.Is`); a stored file's refusal stays an `*l0.Conflict`.
- **Which source an ID names.** A source's section ID is `anchors.ID` of
  its name and no path (`1024-41`); an ID names the source whose section ID
  it is, or starts with followed by `-`. So `1024-410-a` names none (exit
  2), and `1024-41-a-` names 1024.41 and no anchor in it (exit 1). The
  checks run in this order: usage; the corpus root (`l0.CorpusRoot`, in
  the resolver since round 1, so outside it every anchor exits 2, as
  `parse` checks the root before a source's goldens); the source; then,
  by the ID alone, before any file is read, the section's own ID (no
  anchor), an `interp` segment (step 8 under 1024.41, else no anchor) and
  `Pending` (step 9); then the stored files, through `anchors.CheckStored`
  (round 2, §2: `l0.Read`, `Stored`, no `overrides.yaml`, `anchors.Build`,
  the raw XML's section, its citation note, `Derived.Stale`); then the
  anchor in the derived tree. So `1024-99-a-interp-1` names no source
  (exit 2), and a source whose stored files refuse refuses an unknown ID
  too.
- **Which of I2's checks stay (round 1).** One: the derived tree's
  `section` is the source's. I3 doesn't bind the raw XML to the source: a
  section's raw XML with its derived files and hashes stored under another
  source's directory is consistent with itself, so `text` checks the
  section `anchors.Build` reads from the raw XML (since round 2, in the
  shared check, before `Derived.Stale`). The rest go, since every
  file they guarded is now compared byte for byte with what `Build`
  derives: strict decoding, the null-node, empty-path and duplicate-ID
  checks (`parse` refuses repeated labels, so a derived tree's IDs are
  unique), the per-node `sha256` check and the `sha256_text`-only check
  (`Derived.Stale` compares `sha256_text`).
- **Which refusals name a command (reworded in round 2 to match the
  messages).** A derived file that is missing or not what `Build` derives
  (`tree.json`, `text.md`, `sha256_text`) says "run regcorpus parse
  <section> to regenerate them". A missing `meta.yaml` says to run
  `regcorpus fetch` first. A missing raw file, and a raw file in another
  case, say to restore it from git (`git restore` and its path). An
  `overrides.yaml` says applying overrides isn't built; from `fetch
  --verify` and `text` it adds that `fetch --verify` will list them,
  which names a command, though not as a remedy, and from `parse` that
  parsing as if it weren't there would drop its fixes. A raw XML that
  `parse` builds nothing from gives `Build`'s error. A raw file not
  `sha256_raw`'s or not alone, a file that is not regular, another name
  in another case, another section's raw XML and an uncited citation say
  what is wrong and name no command. Since round 2 `parse`, `fetch
  --verify` and `text` give the same message for each but two: since
  round 3 `parse` words its overrides and Build refusals as on main,
  `fetch --verify` and `text` as `fetch --verify` does (round 3, §1), and
  `text`'s and `--verify`'s stale message differs only in what the caller
  does with what it derives.
- **`anchors.Derived.Stale` is the one comparison (round 1).** It is
  `l0.State.Stale` of `tree.json` and `text.md` plus `sha256_text`, and
  `ecfr`'s `fetch --verify` (`storedVersion`) now calls it too, with its
  messages unchanged. In round 2 it became step 6 of `anchors.Check`, and
  `Build` and its refusals moved into the shared check. Why: §1 asks for no
  second copy, and the readers can't drift.
- **`meta`'s JSON is `internal/meta`'s.** `meta.JSON` writes the fields
  `meta.Marshal` writes, keyed and ordered as there, each value as its
  type is: a string, `official` a boolean, `version_fr_citations` an array,
  `verified_on` a string or null. Marshal and JSON share one walk of the
  schema, and JSON refuses what Marshal refuses. Why: `internal/meta` owns
  the schema (ADR 0010); a second list of the fields in `internal/lookup`
  would drift.
- **DEL in `--json`, now `sink.JSON`'s (§4).** `encoding/json` escapes
  every C0 control, U+2028 and U+2029, but not DEL (U+007F), which the
  sink would write as a Go escape that is no JSON escape; so `sink.JSON`
  writes DEL as its JSON escape before the line reaches the sink. A C1
  control is left to the sink, whose escape of it is that character's
  JSON escape. So the line the stream holds is JSON that decodes to the
  value; `sink`'s tests pin it over the output hunter's characters (C0,
  DEL, C1, U+2028, U+2029, `<>&` and the rest). `sink.JSON` returns only
  an encoding error: the write's error is the sink's, which `run` reads
  (§3), so a caller checks nothing more. In plain output the sink escapes
  a control character, U+2028 or U+2029 in a text, on its line.
- **`internal/l0` gains what a reader needs, and nothing is copied.**
  `State.Names` was the identity check `Stored` makes first, split out
  (its messages now speak of reading too), and is `names`, unexported,
  since round 2 (round 2's code confirm's F5); `CorpusRoot` is `ecfr`'s `checkRoot`
  moved, which `checkRoot` now calls, and since round 1 its "not the
  corpus root" error wraps `l0.ErrNotRoot`. `State.TreeJSON`, which the
  first resolver read `tree.json` with, is gone in round 1: nothing calls
  it once `text` derives the tree. `ecfr`'s unexported `lookup` is renamed
  `sourceNamed`, since the `internal/lookup` import takes the name.

The implementer's choices in round 2:
- **The reset is `l0.Update`'s (§1).** After the command's `set` and
  before `meta.yaml` is rendered, `Update` sets `verified_on` to `null`
  when the `sha256_text` it is about to write differs from the stored one
  and `meta.yaml` has a `verified_on`; an absent one stays absent (its
  form, the spec's schema, has no third value to give it), and a date
  `set` itself wrote beside a new `sha256_text` is nulled too. Why: it is
  the one writer of `meta.yaml` (ADR 0010), so no caller can write a new
  `sha256_text` without it, and `meta set` and `fetch --verify`, which
  never change `sha256_text`, are untouched. `parse`'s `meta.yaml` line
  gives `sha256_text` and, when there is one, `verified_on`, from the
  bytes written (`anchors.Written.MetaYAML`).
- **The shared check is `internal/anchors`' (§2).** `derive` (steps 2 to
  5: overrides, `Build`, section, citations) is `anchors.Write`'s, inside
  `l0.Update` after its `Stored` check (step 1); `Check` is `derive` then
  `Derived.Stale` (step 6), which `fetch --verify` calls inside its
  `l0.Update`; `CheckStored` is `l0.Read`, `Stored`, then `Check`, which
  `lookup` calls with no lock. `Check` takes a phrase saying what its
  caller does only with what it derives again, so `--verify`'s stale
  message is byte-identical and `text`'s says "regcorpus text prints only
  what it derives again". Why: `internal/anchors` already holds `Build`,
  `Write` and `Derived.Stale`, and imports `internal/l0`; `internal/l0`
  can't import `internal/anchors`.
- **`l0.Source` gains `Section` and `Name`.** `Section` is the section its
  raw XML must hold (the root's `N`, the table's `Identifier`), and `Name`
  the table's name, which the stale message tells a person to run `parse`
  with; `internal/l0` reads neither. Why: the check needs both, and
  `fetch --verify` and `parse` pass an `l0.Source`, not the table's row.
- **The citation check moved, with one addition.** `meta set`'s
  `version_fr_citations` check (ADR 0011) is `anchors.Cited`, moved from
  `internal/ecfr` with its helpers, and `meta set` calls it. Its one
  addition is an early return for no citations (`if len(cites) == 0 {
  return nil }`), so a source that cites none, as the shared check meets
  it, reads no citation note. Why: the shared check needs it, and
  `internal/anchors` can't import `internal/ecfr`.
- **The citation check's place in the order** (round 2's §2 said only
  that it joins): fifth, after the section and before Stale. Why: it
  reads the raw XML, as the section check does, so a refusal of what is
  stored comes before one of what is derived, and the derived files'
  refusal, which says to run `parse`, comes last, once `parse` would
  succeed.
- **`sink.JSON` marshals through `encoding/json/v2` (§3).** It uses Go's
  `encoding/json/v2` with the v1 options (`json.DefaultOptionsV1`), HTML
  escaping off and `jsontext.AllowInvalidUTF8(false)`. Why: in Go 1.27
  `encoding/json`'s `Marshal` writes an invalid byte as U+FFFD with no
  error, and a `json.RawMessage` passes it through, so a scan of the
  output can't tell a replaced byte from a real U+FFFD; v2 refuses it in
  a string, a map key, a raw value and a marshaler's text alike, and with
  the v1 options the line is otherwise as `encoding/json` wrote it, which
  `sink`'s and `lookup`'s existing tests pin.
- **The stdout claims say "before it writes" (§4).** Measured: a reader
  that closes the pipe before `regcorpus` writes gives 141 (ten of ten
  runs), but one that closes it 50 ms later, reading nothing, gives 0
  (ten of ten), since `text`'s output fits in the pipe's buffer; so `-h`,
  the usage and row 15 say "a reader that closes the pipe before it
  writes".

The implementer's choices in round 3:
- **The caller phrase is an `ending` (§1).** `derive` takes the words
  that end its overrides refusal (after "builds it") and its Build
  refusal (after the raw file and Build's error): `parseEnding`, main's
  words for `parse`, which `anchors.Write` passes, and `checkEnding`,
  `fetch --verify`'s, which `Check` passes for `fetch --verify` and
  `text`. Why: the two refusals differ only in their endings, so the
  checks and their order stay in one function, and `text` keeps the
  words it has had since round 2.
- **The word-boundary pin is two rows (§3).** "a90 FR 20792" fails
  without `\b`; "190 FR 20792" is a regression row only (the leftmost
  match reads it as volume 190 with or without `\b`).

## Spec changes
- `docs/03-spec.md`:
  - Decisions-table row 15 is added, this line exactly (its link is
    relative to `docs/`):

    ```
    | 15 | What does `regcorpus text` print, and which anchor forms does it read? | One anchor's own text, verbatim, never normalized or wrapped; its `sha256`; its children's anchor IDs in document order, never their text; and every field of its source's `meta.yaml` as stored (`--json`: the same, as one JSON object). It reads anchor IDs only, matched exactly and case-sensitively, and resolves one only to the own text `regcorpus parse` derives for it from the source's stored raw XML: offline, it reads the source's `meta.yaml`, raw XML, `tree.json` and `text.md` and checks them as `regcorpus parse` and `fetch --verify` do, through one check, deriving them again, so it prints nothing unless `cfr`, `tier`, `role`, `source` and `official` name the source, `source_version_date` names the one raw file and `sha256_raw` is its sha256, there is no `overrides.yaml`, the raw XML builds and is the source's section, its citation note cites each of `version_fr_citations`, and `tree.json`, `text.md` and `sha256_text` are what it derives. `version_effective_date`, `retrieved_at`, `ecfr_up_to_date_as_of` and `verified_on` are printed as stored, checked for form only: only `fetch --verify` vouches for `verified_on`, which, if present, a write of a new `sha256_text` sets to `null` (decision 10). A miss (among them a section's own ID, and an `interp` segment under 1024.30 or 1024.31), an anchor a later plan step builds (1024.30's and 1024.31's, step 9; Supplement I's comments on 1024.41, step 8) and a stored file that refuses exit 1; usage, a string that names no source, not the corpus root and a write to stdout that fails exit 2; a reader that closes the pipe before it writes ends it by SIGPIPE, and a stdout closed with `>&-` is `/dev/null` to Go's runtime, so that run exits 0 (the owner's calls: the children's IDs, all of `meta.yaml` and the node's `sha256`, exact IDs, the acceptance item and `verified_on`'s reset (round 2); the output's form (verbatim, document order, offline, the plain and JSON shapes), the exit codes, the refusals, the checks, deriving the source again (round 1), the one check, the fields printed as stored and what a closed stdout does (round 2) and where the code lives: the chief of staff's rulings). [ADR 0015](adr/0015-text-prints-own-text-and-child-ids.md) |
    ```
  - Decisions-table row 10 (ADR 0010's), its answer: "…, and each plan
    step sets only its own fields through it, keeping the rest.
    `internal/l0` is the writer …" → "…, and each plan step sets only its
    own fields through it, keeping the rest, but a write of a
    `sha256_text` other than the stored one sets `verified_on`, if present,
    to `null` in the same write (the owner's call of 2026-11-28, on the
    chief of staff's ruling; ADR 0015). `internal/l0` is the writer …"
    (round 2, §1; decision 5).
  - L0 `meta.yaml`, the `verified_on` line's comment: "…; null on
    mismatch, the diff in the saved output" → "…; null on mismatch, the
    diff in the saved output, and, if present, when a new sha256_text is
    written (decision 10)" (round 2, §1; "if present": round 3, R3).
  - R8: "- `regcorpus text <anchor>` prints one anchor's text and its
    source metadata." → "- `regcorpus text [--json] <anchor>` prints one
    anchor's own text, verbatim, its `sha256`, its children's anchor IDs
    and its source's `meta.yaml`; `<anchor>` is an anchor ID, matched
    exactly and case-sensitively (decision 15)."
  - Acceptance, R8: "An unknown term exits non-zero." → "An unknown term
    exits non-zero. `regcorpus text 1024-41-b-2-i-B` prints that anchor's
    own text and its source metadata; an unknown anchor exits non-zero."
  - Header "**Amended:** 2026-11-22 by ADRs 0007–0012; 2026-11-24 by ADR
    0013; 2026-11-25 by ADR 0014" → "…; 2026-11-26 by ADR 0015".
- `docs/04-plan.md`:
  - Header "**Amended:** 2026-11-22 by ADRs 0007, 0010, 0011 and 0012;
    2026-11-24 by ADR 0013; 2026-11-25 by ADR 0014" → "…; 2026-11-26 by
    ADR 0015".
  - Files: `internal/ecfr/` "…; fetch (--verify, --latest), meta set and
    parse" → "…; fetch (--verify, --latest), meta set, parse and text's
    handler"; `internal/lookup/` "show, text, topics" → "show, text,
    topics; the anchor resolver (ADR 0015)".
  - Step 5: "   - Set `sha256_text` in `meta.yaml` through `internal/l0`,
    keeping the other fields (ADR 0010)." → "   - Set `sha256_text` in
    `meta.yaml` through `internal/l0`, keeping the other fields but
    `verified_on`, which, if present, a new `sha256_text` sets to `null`
    (ADRs 0010 and 0015)." (round 2, §1; "if present": round 3, R3).
  - Step 7: "7. `regcorpus text <anchor>`." → "7. `regcorpus text [--json]
    <anchor>` (ADR 0015): one anchor's own text, verbatim, its `sha256`,
    its children's anchor IDs and its source's `meta.yaml`, offline, from
    the source's stored files, derived again from its raw XML as `fetch
    --verify` does; exact, case-sensitive anchor IDs. 1024.41's anchors
    resolve; 1024.30's and 1024.31's are step 9's, Supplement I's step
    8's."
  - Proof, R8: the command cell "`regcorpus show RX-41-ACK-01`; `regcorpus
    topics acknowledgment`; `regcorpus topics xyz`" gains "; `regcorpus
    text 1024-41-b-2-i-B`; `regcorpus text 1024-41-z`", and the evidence
    cell "…; the unknown term exits non-zero" gains "; the anchor's own
    text and its source metadata print; the unknown anchor exits
    non-zero".
- `stages/01-fetch-parse/CONTRACT.md`, Outputs, the paragraph on `regcorpus
  parse`: "nothing written) until plan step 9." → "nothing written) until
  plan step 9. A new `sha256_text` sets `verified_on`, if present,\nto
  `null` (ADR 0015)." (round 2, §1; "if present": round 3, R3; `\n` is
  the line break).
- `docs/adr/README.md`, the index, gains the line "| [0015](0015-text-prints-own-text-and-child-ids.md) | `regcorpus text` prints one anchor's own text, its children's IDs and its source's `meta.yaml` | Accepted |".
- Amended lines (round 2), each added to the header, below any there:
  - ADR 0010: "- **Amended:** 2026-11-26 by ADR 0015. The Decision's \"keeping the fields it didn't set; each plan step sets only its own fields through it\", and in its Spec changes row 10's \"each plan step sets only its own fields through it, keeping the rest.\" and the plan step 5 line's \"keeping the other fields (ADR 0010)\", describe the writer before PR #11's round 2: since then `l0.Update` sets `verified_on`, if `meta.yaml` has one, to `null` in the same write when the `sha256_text` it writes differs from the stored one, whatever the step set. The rule was the chief of staff's ruling, from ADR 0014's F1 and F5; the owner then made it their call, 2026-11-28 about 19:30 CST, in chat, quoted on PR #11 (https://github.com/Okja-Engineering/reg-corpus/pull/11#issuecomment-7248834887): \"Writer nulls it (Recommended)\" (ADR 0015, Q5). The owner's call here, option 1's text, is quoted as given."
  - ADR 0013: "- **Amended:** 2026-11-26 by ADR 0015. The Decision's `regcorpus parse` paragraph, \"writes `tree.json` and `text.md` and sets `sha256_text`\" and its list of what exits 1, describes `parse` before PR #11's round 2: since then a new `sha256_text` also sets `verified_on`, if present, to `null` in the same write, and `parse` also refuses (exit 1, nothing written) raw XML of another section and a `version_fr_citations` its citation note doesn't cite, through the one check of a stored source it shares with `fetch --verify` and `text` (`internal/anchors`)."
  - ADR 0014: "- **Amended:** 2026-11-26 by ADR 0015. The Decision's \"`l0.State.Stale` is now the one comparison of a source's derived files, for `parse`'s writes and `--verify`'s refusal\" describes plan step 6: since PR #11 the one comparison is `anchors.Derived.Stale`, which wraps `l0.State.Stale` and adds `sha256_text`, and since its round 2 `--verify`'s check of what is stored is `anchors.Check`, the one check of a stored source `regcorpus parse` and `text` make too, which also refuses raw XML of another section and a `version_fr_citations` its citation note doesn't cite; over the package's fakes its output is otherwise byte-identical. The `verified_on` line its Spec changes give the spec's `meta.yaml`, \"…; null on mismatch, the diff in the saved output\", has since gained \", and, if present, when a new sha256_text is written (decision 10)\": a write of a new `sha256_text` sets `verified_on`, if present, to `null` (the chief of staff's ruling in ADR 0015, from this ADR's F1 and F5, and the owner's call of 2026-11-28, ADR 0015's Q5)."
  (Round 3, R3: ADR 0014's line, as above, gained "if present" twice: in
  "sets `verified_on`, if present, to `null`" and in the quoted spec text.)
- Amended line (round 3, R2), added to the header below the one there:
  - ADR 0012: "- **Amended:** 2026-11-28 by ADR 0015. The Decision's \"meta set's `citationNote` (`internal/ecfr/metaset.go`)\" describes it before PR #11's round 2: since then it is in `internal/anchors/cited.go`, called through `anchors.Cited`, which meta set and the one check of a stored source call; it still runs `WellFormed` on the raw XML it reads citations from."
- Package docs: `internal/lookup/doc.go` says what is built;
  `internal/ecfr/doc.go` (its header names `text`, R8, plan step 7 and
  `textcmd.go`), `internal/l0/doc.go`, `internal/meta/doc.go`,
  `internal/anchors/doc.go` and `internal/sink/doc.go` name `text`'s
  handler and the source table's `Comments`, `Names` (since round 2
  `names`), `CorpusRoot` and `ErrNotRoot`, `JSON`, `Derived.Stale`, and
  `Writer.Err` and `sink.JSON`; in round 2 they name the one check
  (`anchors.Check`, `CheckStored`, `Cited`), `l0.Update`'s reset and
  `sink.JSON`'s refusal.
- No other lines. The intent says nothing about `text`, and the stage
  contracts nothing but stage 01's line above; AGENTS.md's step 7 row
  ("`regcorpus text <anchor>` | agent | R8") stays true, and
  `./regcorpus help` lists the command.

## Consequences
- A lookup is walkable: from `1024-41-b-2`, `children:` names
  `1024-41-b-2-i` and `1024-41-b-2-ii`, and no rule text but the one
  anchor's is printed, so "no command prints more than … asked for" holds
  and the printed text hashes to the printed `sha256`. Eval arms (b) and
  (c) get the index ADR 0013 kept out of arm (a), and arm (b)'s trace rate
  can count exact IDs in `text` calls.
- Every one of 1024.41's 91 anchors prints exactly its own text, and the
  91 printed texts, joined as decision 13 joins them, give `sha256_text`
  (`internal/ecfr`'s tests on the committed corpus).
- `text` reads the working tree. Plan step 25's `make build CORPUS_REF=`
  and `LOOKUP_ONLY=1` change where lookups read from; this step builds no
  seam for that.
- Plan step 8 adds Supplement I to the source table, and the `interp`
  refusal becomes resolution of its comment anchors; plan step 9 clears
  `Goldens` for 1024.30 and 1024.31, and their anchors resolve with no
  change here but definition anchors (`1024-31-day`), which
  `internal/anchors` doesn't name yet.
- The resolver's misses are typed for later callers: C6's quote matching
  (step 13), `inventory --init` (step 14), `show` (step 15) and `verify`
  (step 19). Each gets an anchor's text only as `parse` derives it from
  the stored raw XML (round 1, §1).
- What a call costs, in CPU time (getrusage, user plus system; replacing
  round 1's "about 5 ms, about half of it `anchors.Build`", which no
  measurement on file backed). In-process, `textMain` on
  `1024-41-b-2-i-B` over 2,000 calls after 20 warm-up calls: 3.9 to 4.25
  ms a call since round 2 (four runs), of which `anchors.Build` is 2.6 to
  2.7 ms (63 to 68%) and `anchors.Cited` 0.44 to 0.49 ms (10 to 12%);
  3.25 to 3.55 ms at round 1's head `a6ba3ec` (four runs), `Build` 73 to
  81%; measured on an Apple M5 Pro under a load average of 20 to 50,
  which inflates each figure. A whole process (`RUSAGE_CHILDREN` over 300
  runs of the built binary after 10 warm-up runs, twice each, on file in
  the team's `r3/timing-proc.txt` with its runner `r3/proc.go`, at a load
  average of about 3): 7.9 and 8.0 ms of CPU a run at round 3's green
  `47af69c`, 7.2 and 7.7 ms at `a6ba3ec`; its wall time 7.8 to 8.6 ms a
  run. Round 3's record confirm measured, by its own runner, 8.81 and 8.97 ms
  at `e7a2e25` and 8.01 and 7.84 ms at `a6ba3ec`, wall 9.7 and 8.8 ms; round
  2's code confirm measured 2.8 ms a call in-process at `a6ba3ec` and 1.0 ms
  with I2, `Build` about 75 to 80% of a call.
- A hand edit to `tree.json`, `text.md` or `sha256_text` makes every
  anchor of that source refuse until `regcorpus parse` regenerates them.
  A raw XML edited without its `sha256_raw` makes every command that
  reads the source refuse, `parse` and `fetch` too (`fetch` checks what is
  stored before it stores, and keeps one raw file), `meta set` too. There
  are two ways back: restore the raw file (`git restore`), which brings
  back every stored file as it was; or remove the source's directory and
  `fetch` it again, then `meta set` its two fields and `parse` it, which
  stores eCFR's latest version with a new `retrieved_at` and
  `ecfr_up_to_date_as_of` and no `verified_on` until `fetch --verify`
  matches govinfo (both probed in round 4 on a scratch copy of 1024.41:
  each gave back the same raw XML, `tree.json`, `text.md` and
  `sha256_text`, the second because eCFR's latest is still 2025-07-15). `text` never prints around the stored files.
- An `overrides.yaml` makes `text` refuse, as `parse` and `fetch --verify`
  do, until applying overrides is built (R1a).
- Since round 2, `parse`, `fetch --verify` and `text` refuse the same
  stored states, through one check, with the same messages but `parse`'s
  overrides and Build refusals, which keep main's words (round 3); `parse` no
  longer writes another section's tree into a source, and a
  `version_fr_citations` edited by hand is refused wherever the source is
  checked, not only by `meta set`. `fetch --verify` over the package's
  fakes (round 2's code confirm's 14 cases, each with `verified_on` absent,
  null and a date) prints byte for byte what it printed at `a6ba3ec`.
- Since round 2, a `parse` that writes a new `sha256_text` leaves
  `verified_on`, if present, `null` until `fetch --verify` matches govinfo
  again; a parse that changes nothing keeps the date, and an absent
  `verified_on` stays absent (as at plan step 9's first parse of 1024.30
  and 1024.31). A `verified_on` set by hand can't be checked offline, and
  nothing binds a date to the text a run saw: a clean git merge of a
  branch that re-parsed into one that ran `fetch --verify`, or a hand-set
  `sha256_text` and then `parse`, can pair a date with text no run saw
  (round 3, §2). `text` prints it as stored, and `-h` says so and that
  only `fetch --verify` vouches for it. A binding (`meta.yaml` recording
  which `sha256_text` a run matched) would close it, a schema change and
  the owner's call.
- `sink.JSON` depends on `encoding/json/v2` and `encoding/json/jsontext`,
  in the standard library of Go 1.27, the version `go.mod` names (and CI
  installs), where Go's `jsonv2` experiment is on by default; built with
  `GOEXPERIMENT=nojsonv2`, `internal/sink` doesn't compile.
- Deferred by the chief of staff (round 1), no change: in plain output a
  text holding a backslash sequence and one holding the control character
  the sink escapes to that sequence print alike. That is the sink's design
  since ADR 0014; `-h` says so, and `--json` is the unambiguous form.
  1024.41's stored `text.md` holds no backslash and nothing the sink
  escapes. And no size cap on what `text` reads: no local reader in the
  repo is capped, and the hook and guard are seatbelts, not defences
  against attackers.
- Deferred by the chief of staff (round 3), no change:
  - `Cited`'s grammar (round 3's code confirm's F3) can read a year or a second
    reporter as a page (in "78 FR 6856, 2013", 2013 as a shorthand page).
    It predates this PR, the code having moved verbatim from ADR 0011's
    `meta set`, and is immaterial on eCFR data: the three stored notes
    read correctly. Tightening it risks the shorthand-page case its tests
    pin.
  - A TOCTOU between `text`'s reads (K5): a file replaced between two
    reads can't be tested without a race. Writers replace whole files by
    rename, so a read is never half written, and round 1's 600-run race
    showed no mixed output.

## Requirement IDs
R8 (lookup; its acceptance item); spec "Definitions" (Anchor, Own text);
decisions 6 (CLI only), 10 (`internal/meta` owns `meta.yaml`'s schema;
since round 2, the writer's `verified_on` reset), 11 (the citation check
the shared check makes), 13 (own text, the join, what the hashes cover),
14 (what `verified_on` vouches for) and 15.

## Links
- This ADR's PR, PR #11 (https://github.com/Okja-Engineering/reg-corpus/pull/11),
  with the comment quoting the owner's calls and every option offered
  (https://github.com/Okja-Engineering/reg-corpus/pull/11#issuecomment-7198137757),
  and the comment quoting the owner's round-2 call, Q5, and its options
  (https://github.com/Okja-Engineering/reg-corpus/pull/11#issuecomment-7248834887).
- Commits: `ba6da2d` (the tests against stubs, red); `043273c`
  (`internal/lookup`, `ecfr`'s `TextMain`, `meta.JSON` and `l0`'s
  `Names`, `TreeJSON` and `CorpusRoot`; green); `420c5bc` (this ADR and
  its amendments, record); review round 1: `36c60e4` (the tests for the
  reconciled worklist, red), `f04c5ec` (its fixes, green), `a6ba3ec`
  (round 1 recorded here and in the spec, record); review round 2:
  `b6439d0` (the tests for its worklist, red), `af45cad` (its fixes:
  `l0.Update`'s reset, the one check in `internal/anchors`, `sink.JSON`'s
  refusal, the stdout claims; green), `c89b83c` (round 2 recorded here,
  in the spec, the plan, stage 01 and ADRs 0010, 0013 and 0014, record),
  `e7a2e25` (the owner's 2026-11-28 call, Q5, recorded here, in spec
  rows 10 and 15 and in ADRs 0010 and 0014, record); review round 3:
  `53bb9b1` (the tests for its worklist: each reader's words for its
  refusals, the citation's word boundary; red), `47af69c` (its fixes:
  `parse`'s own words through an ending, the `-h` and package docs' "if
  present", the owner's call and `verified_on`'s limit; green), `2013925`
  (round 3 recorded here, in the spec, the plan, stage 01 and ADRs 0012
  and 0014, and the comment reflow, comments only, in
  `internal/anchors/doc.go` and `write.go`, `internal/ecfr/doc.go` and
  `internal/l0/doc.go`; record); review round 4: the commit that words
  what the round-3 confirm found, comments, docs and `text -h` only
  (record).
- Files:
  - Code: `internal/lookup/anchor.go` and `text.go` (new),
    `internal/ecfr/textcmd.go` (new), `internal/ecfr/fetch.go`
    (`checkRoot` calls `l0.CorpusRoot`), `internal/ecfr/sources.go`
    (`sourceNamed`; in round 1, `Comments`), `internal/ecfr/metaset.go`,
    `internal/l0/source.go`, `internal/meta/meta.go`,
    `cmd/regcorpus/main.go`; in round 1, `internal/anchors/write.go`
    (`Derived.Stale`), `internal/ecfr/verify.go` (calls it) and
    `internal/sink/sink.go` (`Writer.Err`, `JSON`); in round 2,
    `internal/anchors/check.go` and `cited.go` (new; `Cited` moved from
    `internal/ecfr/metaset.go`), `internal/anchors/write.go`,
    `internal/l0/source.go` (`Update`'s reset, `Source.Section` and
    `Name`, `names`), `internal/ecfr/verify.go`, `parsecmd.go`,
    `metaset.go`, `sources.go`, `fetch.go` (`-h`) and `textcmd.go`,
    `internal/lookup/anchor.go` and `text.go`, `internal/sink/sink.go`
    and `cmd/regcorpus/main.go`; in round 3, `internal/anchors/check.go`
    and `write.go`, `internal/ecfr/parsecmd.go`, `internal/l0/source.go`,
    `internal/lookup/text.go` and `cmd/regcorpus/main.go`; in round 4,
    `internal/anchors/check.go` (a comment) and `internal/lookup/text.go`
    (`-h`).
  - Tests: `internal/lookup/text_test.go`, `internal/ecfr/textcmd_test.go`,
    `internal/l0/read_test.go` (new), `internal/meta/meta_test.go`,
    `internal/ecfr/client_test.go` and `granule_test.go` (`sourceNamed`),
    `cmd/regcorpus/main_test.go`; in round 1,
    `internal/anchors/write_test.go` and `internal/sink/sink_test.go`; in
    round 2, `internal/ecfr/stored_test.go` (new),
    `internal/l0/update_test.go`, `internal/ecfr/parsecmd_test.go`,
    `parsecmd_darwin_test.go`, `store_unix_test.go` and `verify_test.go`,
    and again `internal/lookup/text_test.go`,
    `internal/anchors/write_test.go`, `internal/l0/read_test.go`,
    `internal/sink/sink_test.go` and `cmd/regcorpus/main_test.go`; in
    round 3, `internal/ecfr/stored_test.go` and `metaset_test.go`; in
    round 4 (comments), `internal/ecfr/stored_test.go` and
    `parsecmd_test.go`, `internal/l0/update_test.go` and
    `internal/anchors/write_test.go`.
  - Package docs: `internal/lookup/doc.go`, `internal/ecfr/doc.go`,
    `internal/l0/doc.go`, `internal/meta/doc.go`; in round 1,
    `internal/anchors/doc.go` and `internal/sink/doc.go` (each again in
    round 2, but `internal/meta/doc.go`); in round 3,
    `internal/anchors/doc.go`, `internal/ecfr/doc.go` and
    `internal/l0/doc.go`.
  - Spec docs: `docs/03-spec.md`, `docs/04-plan.md`, `docs/adr/README.md`
    and this ADR; in round 2, `stages/01-fetch-parse/CONTRACT.md` and
    ADRs 0010, 0013 and 0014 (their Amended lines); in round 3, the spec,
    the plan, stage 01, ADR 0014's Amended line and ADR 0012 (its Amended
    line).
- ADR 0013, which fixed own text, the per-node `sha256`, `sha256_text` and
  `anchors.ID`; ADR 0010, the `meta.yaml` schema `meta.JSON` renders.
