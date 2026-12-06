# 0017. 1024.30 and 1024.31 are cite-only L0; 1024.31's definitions are anchored by their terms

- **Status:** Accepted
- **Date:** 2026-12-02
- **Decided by:**
  - The owner, in chat on 2026-12-01: "Start step 9". The clock read 00:14 CST just after the message.
  - The owner, in chat on 2026-12-01, answering the chief of staff's question "Use the recommended answers for all five step 9 choices?" (buttons "Yes, all five" and "One by one"): "Yes, all five". The clock read 22:50 CST just after the message. That answer settles F1, F2, F3, F4 and F5, each as its Recommended option (Options considered).
  - The owner, in chat on 2026-12-01, answering the chief of staff's question "Should 1024.31 be refused if its intro paragraph is missing?" (buttons "Yes, require it" and "No, allow it"): "Yes, require it". The clock read 23:14 CST just after the message. That answer settles Q1.
  - The owner, on PR #14, chose "Next ADR that amends the spec (Recommended)" for that PR's items 4 and 5, between 23:14:44 and 23:15:52 CST on 2026-12-01, quoted in https://github.com/Okja-Engineering/reg-corpus/pull/14#issuecomment-7335778673. The call is where the items go, not their wording. That this ADR is that next ADR is the chief of staff's reading (agent), under F5, not a further call.
  - Each call is only what its option text says. The step 9 calls are quoted on this ADR's PR, https://github.com/Okja-Engineering/reg-corpus/pull/16, in the chief of staff's calls comment: https://github.com/Okja-Engineering/reg-corpus/pull/16#issuecomment-7338676439.
  - The rest are agents' choices, not the owner's, each marked below:
    - the chief of staff's rulings: C1 to C8; Q2 to Q7; the review rulings on the design (round 1: M2, L1d, L1g and L1h; round 2: F1 and F3; round 3: M-A and M-B); and the review rulings on this ADR's PR;
    - the wording of PR #14's items 4 and 5, drafted by PR #14's drafters (agents) and taken by the chief of staff's Q7 ruling;
    - the architect's choices;
    - the implementer's choices.
- **Amended:** 2026-12-05 by ADR 0018. Its Spec changes' row 15, "A miss (among them a section's own ID, and an `interp` segment under 1024.30 or 1024.31) and a stored file that refuses exit 1;", gains a `verified_on` date not bound to `sha256_text`, which `text` refuses too (ADR 0018's Q5), and its row 14, "printing both `sha256_raw` values and, when the tree matches, the nodes whose raw text differs as information only", is followed by the citation note's comparison (ADR 0018's Q2). Its copies of stage 01's `fetch --verify` check, "match a fresh fetch (`sha256_raw` is", which gains that the citation note, normalized, matches too (ADR 0018's Q2), and of its `regcorpus parse` paragraph, "`sha256_text` sets `verified_on`, if present, to `null` (ADR 0015).", describe stage 01 before ADR 0018, whose writer's rule is: a new `sha256_text` (ADR 0015's Q5) or a `verified_on` date not bound to `sha256_text` (ADR 0018's Q1) sets `verified_on`, if present, to `null`, the `verified_sha256_text` beside it removed with it (ADR 0018's architect's `meta.Unbind`), and a `verified_sha256_text` beside no date, a stray hash, is removed (the owner's Q8).

## Context
Plan step 9 read:

> 9. 1024.30 and 1024.31 as cite-only L0. Definitions are anchored by term, with a `1024-31-day` golden.

**1024.30** is stored at `raw/2018-04-19.xml`. It has 8 `<P>`s, (a) to (d), with numbered paragraphs under (b) and (c). Today's parser already reads it: 9 nodes, 8 of them operative. Its goldens and files were left to this step (ADR 0013, F6).

**1024.31** is stored at `raw/2025-07-15.xml`. It has 24 `<P>`s:
- the first is unlabeled and opens no term ("For purposes of this subpart:");
- 16 open with a term in one `<I>`, followed by "means " or "has the meaning ";
- 7 are labeled "(1)"… and follow two of those definitions.

Read as an ordinary section, it fails at line 4, column 4: "unlabeled paragraph". R1a already says what this step must do:

> - **1024.31:** anchors each unlabeled definition paragraph by its defined term (`1024-31-day`), and fails on a definition paragraph with no recognizable term

Until now, `parse`, `text` and `fetch --verify` refused both sections. The refusals came from the source table's `Goldens` (ADR 0013), from `lookup.Source.Pending` and `ErrNotBuilt` (ADR 0015), and from F10 (ADR 0014).

PR #14, plan step 8's follow-up, found that R1b's list of cases is incomplete (its item 4), and that spec rows 14 and 15 and some ADR sentences say more than the code does (its item 5). The owner put both in the next ADR that amends the spec, and this ADR carries them.

## Options considered
**The owner's choices, round 1.** The chief of staff's message to the owner, at about 10:32 CST on 2026-12-01, held this table and the notes below it:

| | Recommended | Alternatives |
|---|---|---|
| **F1: term IDs** | Hyphens: `1024-31-successor-in-interest` | Underscores, or no separator |
| **F2: labeled paragraphs under two definitions** | Give each its own ID, such as `1024-31-successor-in-interest-1` (23 IDs in all). Citing the opening text with an item takes more than one anchor. | Keep them in the definition's text (16 IDs). This departs from the spec's definition of an anchor. |
| **F3: the intro, "For purposes of this subpart:"** | No ID, so records can't cite it, but it's still stored, hashed and verified. An ID can be added later. | `1024-31-intro`, or `1024-31`, which would reverse spec row 15's rule for this section |
| **F4: unlabeled paragraphs accepted** | Check the markup, and require "means " or "has the meaning " after the term and "For purposes of " to open the intro. Any other wording stops 1024.31 until you decide. | Check markup only. An unrelated paragraph that opens in italics could get an ID. |
| **F5: merge order** | Step 9, then integrity, both before step 13. Integrity does the rebase and may have four files to update with live checks instead of two. If any check fails, it can't merge. | Integrity first. Step 9's dates would be tied to their text from the start, but step 9 waits for it and then rebases. |

The notes below the table:
- **F1's limits:** every option allows only ASCII letters and single spaces, and refuses duplicate IDs. With hyphens, a term containing the word "interp" is refused; with the other two, only a term that is exactly "interp" is. I also added a rule refusing the word "or", since it could join two terms. All 16 current terms pass.
- **F5 and PR #14:** PR #14 can go first if it's ready before step 9 asks for your ack, but step 9 won't wait for it. If the integrity design changes to run the full stored-file check in `--latest`, I'll ask you about the order again.

The chief of staff's record of the calls gives, unquoted, the summary the owner was shown just before the answer: F1 hyphens; F2 each labeled paragraph its own ID; F3 no ID for the intro; F4 markup and wording; F5 step 9 first, then integrity, both before step 13.

**The owner's choice, round 2 (Q1).** Just before the question box, the chief of staff's message said: "Your F4 answer says what the intro must look like, but not whether it has to be there. I recommend requiring it, so a 1024.31 file whose first paragraph isn't the intro would be refused. That matches today's source, and no ID changes either way. A refusal can be relaxed later, but an unexpected change would otherwise go through without anyone noticing." The box offered "Yes, require it" and "No, allow it".

**PR #14's items 4 and 5.** PR #14's notes for the owner offered, for item 4 (R1b): put it in the next ADR that amends the spec (recommended); write a short new ADR now; or fix it now without an ADR. For item 5 (the copies in the spec and the ADRs): leave them; put them in the next ADR that amends the spec, changing rows 14 and 15 and adding Amended lines that name the older sentences (recommended); or write one ADR for them now. The owner chose where the items go. The text used here is those notes' recommended drafts, written by PR #14's drafters (agents) and taken by the chief of staff's Q7 ruling: for R1b, "in each of these cases" and a third bullet; for rows 14 and 15, one phrase each.

**The chief of staff's choices.** Each was offered with its options in the step's mandate, section 5:

| # | Question | Options | Taken |
|---|---|---|---|
| C1 | What selects the definitions form? | the source table, or the XML | the table |
| C2 | How does `tree.json` store a term? | the existing `heading`, or a new `term` key | `heading` |
| C3 | Where does the intro go? | a tree node, or a `Tree` field | a node, with no `sha256` |
| C4 | Which levels may follow a definition? | the regulation's levels below the letter, or numbers only | the levels below the letter; a letter fails |
| C5 | Keep the gate code (`Goldens`, `Pending`, `ErrNotBuilt`)? | remove it, or keep refusals that can't happen | remove it, in its own commit |
| C6 | Commit both govinfo granules as test fixtures? | yes, or constructed granules | yes |
| C7 | How far do the goldens go? | only `1024-31-day`, or every ID and the key cases | every ID and the key cases |
| C8 | Which ADR and row number? | claim 0017 and row 17 now, or wait for F5 | under F5, 0017 and row 17 (renumber if another PR takes them first) |

The architect's questions Q2 to Q5 each proposed one answer, which the chief of staff accepted or ruled (below).

**The architect's options.** Of the architect's choices (Decision), two name the options they rejected: one form value, and two node kinds and one predicate. The others name none.

## Decision

### The owner's calls
- **F1: hyphens.** A definition's anchor ID is the section's, then the term in lowercase, with a hyphen for each space: `1024-31-day`, `1024-31-loss-mitigation-application`. A term may hold only ASCII letters and single spaces. A term is refused if it contains the word "or" or the word "interp", or if its slug is another term's.
- **F2: their own IDs.** A labeled paragraph under a definition is an anchor. Its ID is the definition's, a hyphen and its label: `1024-31-successor-in-interest-1`. That gives 23 anchors in 1024.31.
- **F3: no ID for the intro.** It is in `tree.json`, `text.md` and `sha256_text`, and `fetch --verify` checks it, but it is no anchor.
- **F4: markup and wording.**
  - A definition opens with one `<I>` holding the whole term, then one space outside it, then "means " or "has the meaning ".
  - The intro is the first `<P>`. It has no `<I>`, starts "For purposes of " and ends ":", and is followed by a definition.
  - Any other unlabeled paragraph is refused, and every other section still refuses all unlabeled paragraphs.
- **F5: order.** Step 9 merges first, then the L0 integrity work (ADR 0018), both before plan step 13.
- **Q1: the intro is required.** In the definitions form, the first `<P>` must be the intro F4 describes. If it isn't, whatever the paragraph is, parsing fails and nothing is written.
- **PR #14's items 4 and 5** go in the next ADR that amends the spec. What they change, and its wording, are under the chief of staff's rulings (Q7).

### The chief of staff's rulings (agent), 2026-12-01 to 2026-12-05
- **C1:** the source table, never the XML, selects the definitions form.
- **C2:** the term is stored in `tree.json`'s existing `heading` field.
- **C3:** the intro is a tree node, with no `sha256`.
- **C4:** a definition's children use the levels below the letter (number, roman, capital, italic number); a letter fails.
- **C5:** the unused gate code (`Goldens`, `Pending`, `ErrNotBuilt`) is removed, in its own commit.
- **C6:** both govinfo granules are committed as test fixtures.
- **C7:** the goldens cover all 23 of 1024.31's IDs and the key cases in both sections.
- **C8:** this ADR is 0017, with spec row 17. The integrity work takes 0018 and row 18.
- **Q2 (red commit first):** "accepted. The first commit adds the goldens and failure tests, and only those new tests fail, as in step 8. Every later commit passes all six checks. Why: it shows each test failing for the right reason, and the hook runs `regcorpus check`, not `go test`."
- **Q3 (a new failure reason, "unrecognized term"):** "accepted. Why: it tells a term failure apart from a wrong-form failure. It changes only a refusal's wording, not what is accepted, and no ID."
- **Q4 (the live `--verify` that brings in the fixtures):** "the implementer runs it once after commit 4, on this machine, as step 8's build did, with the output saved and quoted on the PR. The final live runs are repeated on the PR head. The owner's "Start step 9" covers the step's own live checks, which stage 01 and ADR 0014 F10 assign to it. If a run fails or finds a mismatch, the implementer stops: no null date is committed, and nothing is worked around."
- **Q5 (naming the intro "the introductory paragraph of 1024.31" in messages):** "accepted. Why: it's a refusal or comparison message, not an ID or a printed field."
- **Q6 (`ErrNoSource`'s hint names only label paths):** "leave it unchanged. Why: it's the hint for an ID that names no source, so nothing printed changes, and `text -h` describes definitions."
- **Q7 (the wording for items 4 and 5):** "use PR #14's recommended drafts: R1b's wording A, and drafts 5a and 5b for rows 15 and 14. Credit the wording to those drafters (agents). The owner chose where the items go. The wording itself is an agent's draft, and the owner sees it in ADR 0017 before the ack. Why: wording A adds no new decision, because row 14 and ADR 0014 already state the older and removed cases." So:
  - R1b names the case it left out: an older latest version or a removed section exits 1 too, as row 14 and ADR 0014 already say.
  - Row 15 no longer says `parse` checks stored files as `fetch --verify` does: `parse` replaces derived files that differ, and doesn't refuse them.
  - Row 14 says the nodes whose raw text differs are printed only when the tree matches.
  - The older ADR sentences stay as written, and Amended lines name them (Spec changes).
- **The design review's rulings, round 1:**
  - **M2:** an inconsistent form and tree given to the parser fail as the code already makes any build failure fail: a conflict or a finding, exit 1, on every path.
  - **L1d:** the parser's `appendix()` stays a method, now reading the form, so the code that reads a section's root is unchanged.
  - **L1g:** a source joins the source table only in the change that adds its goldens. This is a stage 01 rule, and keeps stage 01's goldens-first rule once C5 removes `Goldens`.
  - **L1h:** the top-level usage gains no example.
- **The design review's rulings, round 2:**
  - **F1:** M2's behaviour stands, and nothing may panic. Where a command can be handed an inconsistent form and tree, a command-level test pins it. Where an earlier check refuses first, a function-level test does, and says so.
  - **F3:** ADR 0010's "`internal/l0` imports only `internal/meta`" stays true if a design without an l0 → parse import is no more complex. It is (the architect's choices, below), so ADR 0010 is not amended.
- **The design review's rulings, round 3 (2026-12-02):** behavior doesn't change.
  - **M-A:** after a definition, a `<P>` that starts with "(" but holds no label fails as unplaceable, as in every section.
  - **M-B:** `anchors.CheckStoredOn`, handed an empty `Derived` for a comments source, keeps refusing it, exit 1, without a build being tried first, and the refusal a test pins, `interprets "", not "1024.41"`, is kept. It is one of the ways an inconsistent form and tree can arise.
- **The code review's rulings on this ADR's PR, round 1 (2026-12-05):**
  - **A later `<P>` that starts with an italic "(":** it is read for a label first, as in every section, so it fails with the reason, label, location and detail the labeled form gives it (unplaceable), as M-A and this ADR say, where the code had read it as a term (an unrecognized term). This changes only a refusal's reason: no accepted input, ID or stored text changes, since a term holds only letters and spaces.
  - **M-B's message:** for the committed appendix XML, the refusal is now the interpretation check's, `interprets "", not "1024.41"`; before plan step 9 the build refused it first, `the root element is not <DIV8 TYPE="SECTION">`. It is still a refusal with the same exit, which is accepted. Tests pin both stored shapes.
- **The code review's rulings on this ADR's PR, round 2 (2026-12-05):** behavior doesn't change.
  - **Placing a label under a definition:** row 17 and this ADR state the general rule, not another list: every label that can't be placed under a definition fails as unplaceable, as R1a says of any label it can't place, with the named cases as examples.
- **The code review's rulings on this ADR's PR, round 3 (2026-12-05):** behavior doesn't change.
  - **A label of a shape no section reads:** row 17 and the package doc say it is refused at its paragraph's lead, as step 3 below says.
  - **ADR 0015's Amended line:** its quote of stage 01's copy on `regcorpus parse` is named as describing `parse`, not `text`.
- **Items 4 and 5:** under F5, this ADR is the next one that amends the spec, so it carries them.

### The architect's choices (agent)
- **One form value.**
  - `internal/parse` has `Form` (`Labeled`, the zero value; `Definitions`; `Comments`) and `As{Form, On}`.
  - `ParseAs(raw, as)` and `anchors.BuildAs(raw, as)` replace `ParseOn` and `BuildOn`, and `anchors.Derived.As` replaces `Derived.On`. So `fetch --verify` and `fetch --latest` rebuild a fresh copy with the stored copy's form.
  - `l0.Source` and the ecfr source table carry the form as `l0.Form` (`FormLabeled`, the zero value; `FormDefinitions`; `FormComments`), which `l0` defines and never reads. `ecfr.Source.isSlice` is `Form == l0.FormComments`.
  - `anchors.derive` keys `On` on `Interprets`, as before, and the form on `Form`, mapped to `parse.Form` by one switch. An unknown value is a conflict. So `internal/l0` imports nothing new, and ADR 0010's import rule holds.
  - A caller that leaves the form out gets the labeled form, which refuses 1024.31, so a dropped form fails closed.
  - Rejected:
    - `parse.Form` on `l0.Source`, which adds an l0 → parse import against ADR 0010, and saves only one small type and its mapping;
    - the form type in `internal/meta` or in a new package;
    - a `Definitions` flag beside `Interprets`;
    - a boolean beside `on`;
    - a second entry point;
    - the form on `parse.Tree`.
- **Two node kinds and one predicate.**
  - Kind `definition`: path `[slug]`, `heading` the term as written, own text the whole `<P>`.
  - Kind `intro`: path `[]`, no `heading` or `sha256`.
  - `parse.Kind.Anchor()`, false for a comment heading and the intro, is the one test of an anchor: hashing, `anchors.Name`, `anchors.lead` (so `Operative`), `text`'s lookup and `--verify`'s tree comparison each ask it whether a node is an anchor. `Name` then tells the two kinds that aren't apart by kind, to name each: the intro by its section, a comment heading by the paragraph it names. `--verify` compares the intro by the `sha256` of its own text, as it does a comment heading.
  - Rejected: a list of non-anchor kinds kept apart from the enum.
- **The operative test for a definition:** its lead is its term, with no label and no space before it. A definition is operative when anything follows the term and its one space.
- **The parser's failures in the definitions form, and where each is located.** Each refused input has one reason and one location: the first failure `ParseAs` finds, in this order.
  1. The XML's form, as in a labeled section (malformed).
  2. Each `<P>`'s lead, in document order, the first failure winning.
     - **The first `<P>`** is checked as the intro, whatever its shape (Q1), in the order I1, I2, I3:
       - I1: it starts "For purposes of ", else unlabeled, at its first character, or its `<P>` start tag if it is empty;
       - I2: it holds no `<I>`, else malformed, at the first `<I>`'s start tag;
       - I3: it ends ":", else unlabeled, at its last character's first byte (a character reference at its `&`).

       So a first `<P>` that starts "For purposes of ", holds an `<I>` and doesn't end ":" fails at I2, at its `<I>`.
     - **A later `<P>`** is read for a label first, as in every section (the chief of staff's M-A, and the code review's ruling on an italic "("):
       - one that starts with a label is read as in a labeled section, and a label of a shape no section reads (italic parentheses, partly italic, in two `<I>`s, an italic label that isn't a number, or a token such as `(01)`) fails as unplaceable at the label;
       - one that starts with "(", italic or not, that starts no label fails as unplaceable at that "(";
       - an unlabeled one that an `<I>` opens is a definition, checked as below;
       - any other fails as unlabeled, at its first character, or its `<P>` start tag if it is empty.
     - **A definition** is checked in the order D1 to D9. "Unrecognized term" is the reason Q3 adds.
       - D1: its term is one `<I>`, no other starting inside it or right after it; else malformed, at that `<I>`'s start tag.
       - D2: text follows the term outside its `<I>`; else an unrecognized term, at the `<P>` start tag.
       - D3 and D4, together, byte by byte: the term holds only ASCII letters and spaces, else an unrecognized term at the first other byte; and no space in it is its first byte, follows another or is its last, else an unrecognized term at that space (a leading space, the second space of the first pair, or a trailing space).
       - D5: no word of it is "or" or "interp", in any case; else an unrecognized term, at that word's first byte.
       - D6: exactly one space, U+0020, follows it; else an unrecognized term, at the byte after the term if that isn't a space, or else at the second space.
       - D7: "means " or "has the meaning " follows that space; else an unrecognized term, at the byte after the space, or at the `<P>` start tag if nothing follows it.
       - D8: no `<I>` opens in those words; else malformed, at that `<I>`'s start tag.
       - D9: no earlier definition has its slug; else repeated, at the definition's first character.
  3. Each label's place, in document order. Every label that can't be placed under a definition fails as unplaceable, as R1a says of any label it can't place: for example, a label before the first definition, a letter label, a label whose level isn't open (`(ii)` or `(A)` right after a definition), a chained label that doesn't open the level below (`(1)(2)`), or a label of a shape no section reads. Each fails at the label, a label of a shape no section reads already at its lead (step 2); a label skipped, repeated or out of order under a definition fails as skipped, repeated or out of order, at the label, as in every section. Under a definition, `(i)`, `(v)` and `(x)` are always roman, because no letter level is open there.
  4. Last, a section with no definition fails as malformed, at the root's start tag. So an intro followed only by labels fails at its first label, as unplaceable.
- **IDs are unique once slugs are.**
  - A slug has only letters and hyphens, and a definition's first child level is a number.
  - So every descendant's ID has an all-digit segment right after the slug. No descendant's ID can equal a term's ID or another term's descendant's.
  - No slug is empty or holds `interp`.
- **An independent oracle:**
  - `internal/anchors/testdata/oracle_cite_only.py` (Python's standard library, the XML read with ElementTree) gives both sections' `sha256_text` and every node's `sha256`, which the goldens pin.
  - `oracle.py` stays byte-identical.
- **Fixtures:** each granule is a byte-for-byte copy of the file the live `fetch --verify` kept in `.cache/govinfo/`. Its URL, DATE and sha256 are recorded in the commit and pinned by a test.

### The implementer's choices
- **The M-B refusal comes first.** `anchors.derive` refuses a comments source handed an empty `Derived` before it builds anything, with the message a test pinned before plan step 9, `interprets "", not "1024.41"`, which for the committed appendix XML replaces the build's `the root element is not <DIV8 TYPE="SECTION">` (the code review's ruling, round 1); a source's form and tree that don't go together otherwise fail where the build fails (implementer).
- **`text -h` names a definition's ID by its slug.** It says the term is lowercased with a hyphen for each space (`1024-31-day`, never `1024-31-Day`), and that the own text printed is the one parse derives for the node the ID names, not for a "label path" (implementer, for the design review's L-8).
- **The live run is two runs,** `fetch --verify 1024.30` and then `fetch --verify 1024.31`, one section each, as the chief of staff's build brief asked; both exited 0 on 2026-12-02 (implementer, under Q4).

### Values (from the oracle)
- **1024.30:**
  - `sha256_text` is `93afe8fe8152fdc7b4f174506149d957aaa4fbe63a9bf150faf4e0214dbbe160`.
  - It has 9 nodes, all anchors, and 8 are operative. (c), heading-only, is not.
- **1024.31:**
  - `sha256_text` is `6336413122f16d4c5d048d2e729679d91539106d906cc4f7f2eab07b47954c15`.
  - It has 24 nodes: the intro, then 16 definitions and 7 labeled paragraphs. The 23 anchors are all operative.
  - `1024-31-day`'s `sha256` is `f6858bc548238c03c1e8803f9cf28a3b893cfcc76a091805989ba4b08fef679f`.
  - The 23 IDs, in document order:
    - `confirmed-successor-in-interest`
    - `consumer-reporting-agency`
    - `day`
    - `delinquency`
    - `hazard-insurance`
    - `loss-mitigation-application`
    - `loss-mitigation-option`
    - `master-servicer`
    - `mortgage-loan`
    - `qualified-written-request`, `-1`, `-2`
    - `reverse-mortgage-transaction`
    - `service-provider`
    - `subservicer`
    - `successor-in-interest`, `-1` to `-5`
    - `transferee-servicer`
    - `transferor-servicer`

    Each is prefixed with `1024-31-`.

## Spec changes
- `docs/03-spec.md`:
  - The header's "Amended" line: "…; 2026-11-29 by ADR 0016" → "…; 2026-11-29 by ADR 0016; 2026-12-02 by ADR 0017".
  - Decisions-table row 17 is added, exactly this line (its link is relative to `docs/`):

    ```
    | 17 | How are 1024.30 and 1024.31 stored and parsed, and how are 1024.31's definitions anchored? | 1024.30 and 1024.31 are cite-only sections, stored, parsed, hashed, versioned and verified as 1024.41 is: `parse`, `text` and both halves of `fetch --verify` cover them. The source table, not the stored raw XML, says which form a section is read in: 1024.31 as definitions, every other section as labeled paragraphs, which still fails on any paragraph that doesn't start with a label. In the definitions form the first `<P>` must be its introductory paragraph, or the section fails and nothing is written: it has no `<I>`, starts "For purposes of " and ends ":", and is a node of `tree.json` with no anchor ID or `sha256` of its own, counted in `text.md` and `sha256_text`, compared by `fetch --verify` by the `sha256` of its own text, as a Supplement I comment heading is (decision 16), and named in messages "the introductory paragraph of 1024.31". Each other unlabeled `<P>` is a definition: one `<I>` opening it holds the whole term, ASCII letters and single spaces only, then one space outside it, then "means " or "has the meaning ". Its node's `kind` is `definition`, its `heading` the term as written, its own text the whole `<P>`, and its anchor ID the section's, then the term in lowercase with a hyphen for each space (`1024-31-day`). A labeled `<P>` after a definition is under it, numbered by the regulation's levels below the letter (number, roman, capital, italic number), and its ID is the definition's, a hyphen and its labels (`1024-31-successor-in-interest-1`). A later `<P>` is read for a label first, as in every section, and is a definition only if it is unlabeled and an `<I>` opens it. A first `<P>` that doesn't start "For purposes of " or end ":", and a later `<P>` that starts with neither a label, "(" nor an `<I>`, fail as an unlabeled paragraph; an `<I>` in a first `<P>` that starts "For purposes of ", a term in more than one `<I>`, words after a term in `<I>` and a section with no definition fail as malformed; a term holding anything but ASCII letters and single spaces, or the word "or" or "interp", or not followed outside its `<I>` by one space and "means " or "has the meaning ", fails as an unrecognized term; a term whose ID another term has fails as repeated; a later `<P>` that starts with "(", italic or not, but holds no label fails as unplaceable; and a label skipped, repeated or out of order under a definition fails as in every section. A labeled `<P>`'s lead fails as in a labeled section. Every label that can't be placed under a definition fails as unplaceable, as R1a says of any label it can't place: for example, a label before the first definition, a letter label, a label whose level isn't open (`(ii)` or `(A)` right after a definition), a chained label that doesn't open the level below (`(1)(2)`), or a label of a shape no section reads. A label of a shape no section reads is refused already at its paragraph's lead, before any label is placed. Each refused input fails once, at the first failure found in this order: the XML's form, then each `<P>` in document order (the first's checks, then each later one's, each in the order ADR 0017 gives), then each label's place, and last the check that the section has a definition. A definition has no label: it is operative when anything follows its term and the one space after it. Each section's govinfo granule, from one live `fetch --verify`, is committed as a test fixture (the owner's calls: hyphens, each labeled paragraph its own ID, no ID for the introductory paragraph, markup and wording, step 9 merging before the L0 integrity work, and the introductory paragraph required; the table selecting the form, the term in `heading`, the introductory paragraph a node, the levels below the letter, the gate code removed, the granules as fixtures and the live run that brings them in, the goldens' reach, this number, the "unrecognized term" reason, the introductory paragraph's name in messages and a later "(" with no label unplaceable and a later `<P>` read for a label first: the chief of staff's rulings; the one form value, the node kinds and the one anchor predicate, a definition's operative rule, and the reason each other failure gives and the order the checks run in: the architect's choices). [ADR 0017](adr/0017-cite-only-sections-and-definitions-anchored-by-term.md) |
    ```
  - Decisions-table row 13, its answer: "…, the heading, and the one dash or space that ends the heading (one `-` or one space, read on the whole own text normalized as one string), is non-empty. A multi-anchor cite …" → "…, the heading, and the one dash or space that ends the heading (one `-` or one space, read on the whole own text normalized as one string), is non-empty; a definition has no label, and its heading is its term (decision 17). A multi-anchor cite …".
  - Decisions-table row 13, its answer: "`sha256_text` covers the section heading, one space and every anchor joined, normalized as one string, not the citation note;" → "`sha256_text` covers the section heading, one space and every anchor joined (in 1024.31, its introductory paragraph, no anchor, first; decision 17), normalized as one string, not the citation note;".
  - Decisions-table row 14, its answer: "A version is its date plus its normalized text: the tree's node paths in order, each node's `sha256` (a Supplement I comment heading, which has none, by the `sha256` of its own text; decision 16), and `sha256_text`." → "A version is its date plus its normalized text: the tree's node paths in order, each node's `sha256` (a Supplement I comment heading or 1024.31's introductory paragraph, which have none, by the `sha256` of its own text; decisions 16 and 17), and `sha256_text`."
  - Decisions-table row 14, its answer (PR #14's item 5, C-P3): "printing both `sha256_raw` values and the nodes whose raw text differs as information only" → "printing both `sha256_raw` values and, when the tree matches, the nodes whose raw text differs as information only".
  - Decisions-table row 15, its answer (PR #14's item 5, C-P11): "checks them as `regcorpus parse` and `fetch --verify` do, through one check, deriving them again" → "checks them as `fetch --verify` does, through one check, deriving them again".
  - Decisions-table row 15, its answer: "A miss (among them a section's own ID, and an `interp` segment under 1024.30 or 1024.31), an anchor a later plan step builds (1024.30's and 1024.31's, step 9) and a stored file that refuses exit 1;" → "A miss (among them a section's own ID, and an `interp` segment under 1024.30 or 1024.31) and a stored file that refuses exit 1;".
  - Decisions-table row 16: no change. Its "The source table, not the stored raw XML, says what that XML is read as" is about a section's and the slice's roots. Row 17 states the definitions form's selection by the same table, so row 16 doesn't need it.
  - Definitions, Anchor: "one official comment (`1024-41-b-2-i-interp-1`) or one of its sub-items (`1024-41-b-interp-1-i`), or a definition (`1024-31-day`)." → "one official comment (`1024-41-b-2-i-interp-1`), one of its sub-items (`1024-41-b-interp-1-i`), a definition (`1024-31-day`) or a labeled paragraph under one (`1024-31-successor-in-interest-1`; decision 17)."
  - Definitions, Own text: "an anchor's text excluding its children, with its label and heading." → "an anchor's text excluding its children, with its label and heading (a definition's heading is its term; decision 17)."
  - Definitions, Operative anchor: "where that separator is one `-` or one space after the normalized heading (decision 13). Leaves" → "where that separator is one `-` or one space after the normalized heading (decision 13). A definition has no label and no space before its heading, which is its term (decision 17). Leaves".
  - Definitions, Normalized text: "Each `tree.json` node but a Supplement I comment heading, which is no anchor (decision 16), carries" → "Each `tree.json` node but a Supplement I comment heading or 1024.31's introductory paragraph, neither an anchor (decisions 16 and 17), carries", and "then every anchor's own text joined as a multi-anchor cite joins them, normalized as one string, without the citation note." → "then every anchor's own text (in 1024.31, its introductory paragraph's first; decision 17) joined as a multi-anchor cite joins them, normalized as one string, without the citation note."
  - R1a, the 1024.31 bullet: "- **1024.31:** anchors each unlabeled definition paragraph by its defined term (`1024-31-day`), and fails on a definition paragraph with no recognizable term" → "- **1024.31:** anchors each unlabeled definition paragraph by its defined term (`1024-31-day`) and each labeled paragraph under one by that ID and its labels (`1024-31-successor-in-interest-1`), keeps its introductory paragraph, which must be its first paragraph, as no anchor, and fails on a first paragraph that isn't its introductory paragraph, on a definition paragraph with no recognizable term and on any other unlabeled paragraph; only the source table reads a section so, and every other section fails on any unlabeled paragraph (decision 17)".
  - R1b (PR #14's item 4): "exits non-zero in either case:" → "exits non-zero in each of these cases:", and a bullet is inserted after the first: "decision 16)\n- a freshly fetched Supplement I 41() slice's normalized hash differs from the stored one" → "decision 16)\n- eCFR's latest version of any stored section is dated before its `source_version_date`, or removed the section (decision 14)\n- a freshly fetched Supplement I 41() slice's normalized hash differs from the stored one".
  - Acceptance, R1: "(node paths in order, each node's `sha256`, a Supplement I comment heading's computed from its own text; decision 16)" → "(node paths in order, each node's `sha256`, a Supplement I comment heading's or 1024.31's introductory paragraph's computed from its own text; decisions 16 and 17)".
  - Acceptance, R1a's "the `1024-31-day` definition": no change. The goldens are a superset (decision 17).
  - Granularity, Change detection: "(a Supplement I comment heading, no anchor, has none; decision 16)" → "(a Supplement I comment heading or 1024.31's introductory paragraph, no anchor, has none; decisions 16 and 17)".
  - Upstream, Official-edition check: "a granule may be committed apart from that as a test fixture, as 1024.41's and Supplement I's are (decision 14)." → "a granule may be committed apart from that as a test fixture, as 1024.41's, Supplement I's, 1024.30's and 1024.31's are (decisions 14 and 17)."
- `docs/04-plan.md`:
  - The header's "Amended" line: "…; 2026-11-29 by ADR 0016" → "…; 2026-11-29 by ADR 0016; 2026-12-02 by ADR 0017".
  - Step 5: "   - Normalize the text, and write a per-node `sha256` of normalized own text into `tree.json` (each anchor's node; a Supplement I comment heading has none, ADR 0016)." → "   - Normalize the text, and write a per-node `sha256` of normalized own text into `tree.json` (each anchor's node; a Supplement I comment heading and 1024.31's introductory paragraph have none, ADRs 0016 and 0017)."
  - Step 5: "   - Write 1024.41's files; Supplement I's are step 8's, 1024.30's and 1024.31's step 9's.": no change. It assigns the work, and step 9 does it.
  - Step 6: "(a Supplement I comment heading, which has none, by the `sha256` of its own text; ADR 0016)" → "(a Supplement I comment heading or 1024.31's introductory paragraph, which have none, by the `sha256` of its own text; ADRs 0016 and 0017)".
  - Step 6's "`--verify` covers 1024.41; Supplement I is step 8's, 1024.30 and 1024.31 step 9's." and step 7's "1024.30's and 1024.31's are step 9's": no change, for the same reason.
  - Step 9: "9. 1024.30 and 1024.31 as cite-only L0. Definitions are anchored by term, with a `1024-31-day` golden." → three lines:

    ```
    9. 1024.30 and 1024.31 as cite-only L0 (ADR 0017): `parse`, `text` and both halves of `fetch --verify` cover them. Definitions are anchored by term, with a `1024-31-day` golden.
       - The source table reads 1024.31 as definitions: its first paragraph must be its introductory paragraph, which is in the tree but no anchor; each other unlabeled paragraph is a term in one `<I>`, then "means " or "has the meaning "; a labeled paragraph under a definition is anchored by the definition's ID and its labels.
       - Goldens: all 23 of 1024.31's IDs and 1024.30's tree, hashed by an independent oracle; both govinfo granules committed as test fixtures.
    ```
- `stages/01-fetch-parse/CONTRACT.md`:
  - Outputs, `tree.json`: "- `tree.json`: the parsed tree; each anchor's node carries the `sha256` of its normalized\n  own text (spec decision 13); a Supplement I comment heading, no anchor, has none\n  (ADR 0016)." → "- `tree.json`: the parsed tree; each anchor's node carries the `sha256` of its normalized\n  own text (spec decision 13); a Supplement I comment heading and 1024.31's\n  introductory paragraph, no anchors, have none (ADRs 0016 and 0017)."
  - Outputs, the `regcorpus parse` paragraph: "offline, from the stored raw XML (plan step 5). It writes a source's files only once\nits parser goldens are in: today 1024.41's and Supplement I's (`supplement-i/41`, ADR\n0016). It refuses 1024.30 and 1024.31 (exit 1, nothing written) until plan step 9. A\nnew `sha256_text` sets `verified_on`, if present, to `null` (ADR 0015)." → "offline, from the stored raw XML (plan step 5), for each of the four sources, 1024.31\nread as definitions, as the source table says; it refuses 1024.31 (exit 1, nothing\nwritten) on any failure spec decision 17 lists, among them a first paragraph that\nisn't its introductory paragraph (ADR 0017). A source's parser goldens come first: it\njoins the source table only in the change that adds them (ADR 0017). A new\n`sha256_text` sets `verified_on`, if present, to `null` (ADR 0015)."
  - Outputs, the fixture paragraph ("A test fixture under `internal/*/testdata/`\n(1024.41's govinfo granule, say) is not L0"): no change.
  - Check that ends it, `fetch --verify`: "  latest version is dated `source_version_date`, its tree (node paths in order, each\n  node's `sha256`, a Supplement I comment heading's computed from its own text;\n  ADR 0016) and `sha256_text` match a fresh fetch (`sha256_raw` is\n" → "  latest version is dated `source_version_date`, its tree (node paths in order, each\n  node's `sha256`, a Supplement I comment heading's or 1024.31's introductory\n  paragraph's computed from its own text; ADRs 0016 and 0017) and `sha256_text`\n  match a fresh fetch (`sha256_raw` is\n". Then: "  \"overrides: none\"; one is refused until applying overrides is built, R1a). It covers\n  1024.41 and Supplement I today: 1024.30 and 1024.31 are refused, exit 1, until\n  plan step 9 (ADR 0016). Save the output." → "  \"overrides: none\"; one is refused until applying overrides is built, R1a). It covers\n  all four sources (1024.30 and 1024.31 since plan step 9, ADR 0017). Save the output."
  - Check that ends it, `make test`: "  and `sha256_text` are what `regcorpus parse` makes from its raw XML; from plan step 8,\n  Supplement I's too." → "  and `sha256_text` are what `regcorpus parse` makes from its raw XML; from plan step 8,\n  Supplement I's too; from plan step 9, 1024.30's and 1024.31's too."
- `docs/adr/README.md`: a row is added after 0016's: "| [0017](0017-cite-only-sections-and-definitions-anchored-by-term.md) | 1024.30 and 1024.31 are cite-only L0; 1024.31's definitions are anchored by their terms | Accepted |".
- Older ADRs. An "Amended" line is added to each header, after its last one. ADR 0016 has none yet, so its first goes right after its "Decided by" line. Each ADR's own text is left as it is. The sentences PR #14's item 5 names were too broad when written, and their lines say so. Quotes keep the source's `**` markers:
  - **ADR 0012:** checked, no change. Its "1024.30 and 1024.31 hold no such attribute and no empty `<I>` either" still holds.
  - **ADR 0013:** "- **Amended:** 2026-12-02 by ADR 0017. F6's \"1024.30 builds (a test shows it), but its goldens are plan step 9's\" and \"1024.31 doesn't parse yet (step 9)\", the `regcorpus parse` paragraph's \"a source whose goldens aren't in (1024.30, 1024.31) exits 1\", \"**`regcorpus parse` writes only sources whose goldens are in (PR #9's first review).** Today it writes 1024.41's files and refuses 1024.30 and 1024.31\", \"**The source table's `Goldens`** names, for a source without its goldens, the plan step that adds them: plan step 9 for 1024.30 and 1024.31\" and its Spec changes' copy of stage 01's \"It writes a source's files only once its parser goldens are in: today 1024.41's. It refuses 1024.30 and 1024.31 (exit 1, nothing written) until plan step 9\" describe `parse` before plan step 9: since then it writes all four sources' files, 1024.31's read as definitions, as the source table says, and refused on any failure decision 17 lists, among them a first paragraph that isn't its introductory paragraph (the owner's Q1 call, \"Yes, require it\"), and the table has no `Goldens` (the chief of staff's C5): a source joins the table only in the change that adds its goldens (the chief of staff's ruling, stage 01). Row 13's operative rule, \"minus its label, the one space before its heading, the heading, and the one dash or space that ends the heading\", reads for a definition, which has no label and no space before its heading, as its term and the one space after it (decision 17). So does the implementing agent's \"**`Operative` returns an error** for a node whose own text doesn't start with its label, and one space and its heading if it has one\": a definition's own text must start with its term, and `Operative` also returns an error for a node that is no anchor (`parse.Kind.Anchor`), 1024.31's introductory paragraph as well as a comment heading (decision 17). The line added by ADR 0015, \"through the one check of a stored source it shares with `fetch --verify` and `text` (`internal/anchors`)\", and the line added by ADR 0016, \"through the same check\", were too broad when written: `parse` refuses those states through `anchors.derive`, the part of that check it shares, but doesn't make its last step, the comparison of the derived files with what is stored; it replaces files that differ (PR #14's item 5, C-P11; the owner's call there)."
  - **ADR 0014:** "- **Amended:** 2026-12-02 by ADR 0017. F10's \"`--verify` covers 1024.41 only and refuses 1024.30 and 1024.31 until plan step 9 gives them a tree and `sha256_text`\", the Consequences' \"`fetch --verify` with no section exits 1 until plan steps 8 and 9, since it refuses 1024.30 and 1024.31\" and its Spec changes' copy of stage 01's \"It covers 1024.41 today: 1024.30 and 1024.31 are refused, exit 1, until plan step 9, and Supplement I is plan step 8's\" describe `--verify` before plan step 9: since then it covers all four sources, and with no section exits 0 when all four pass. Its F6 and Spec changes' tree comparison (\"each node's `sha256`\") compares 1024.31's introductory paragraph, which has none (the chief of staff's C3), by the `sha256` of its own text, as ADR 0016 compares a comment heading (the architect's choice); that it has no ID but is still stored, hashed and verified is the owner's F3 call. Its \"as a test fixture, as 1024.41's is\" gains 1024.30's and 1024.31's granules (the chief of staff's C6). Its Spec changes' \"R1b and R6 in the spec are unchanged, since stage 04 holds the release checks\" left R1b's \"in either case\" and its two cases, which were incomplete when written: `fetch --latest` also exits 1 when eCFR's latest version is older than the stored one or removed the section (its F8 and round 1's §5; spec row 14), and ADR 0017 adds that case to R1b (PR #14's item 4: the owner chose where it goes; the wording, A, is PR #14's drafters' (agents), taken by the chief of staff's Q7 ruling). These were too broad when written (PR #14's item 5; the owner's call there): row 14's \"printing both `sha256_raw` values and the nodes whose raw text differs as information only\", in its Spec changes, as they are printed only when the tree matches; the line added by ADR 0015, \"`anchors.Check`, the one check of a stored source `regcorpus parse` and `text` make too\", as `parse` makes only `anchors.derive`, its first part, and replaces derived files that differ; and round 1's §6, \"`issue_date` is read only by `--latest`'s note; one that isn't a date is noted there and fails nothing, and plain `fetch` ignores it\", as the note reads only entries for the stored date, notes a value once, and gives an empty or null one none."
  - **ADR 0015:** "- **Amended:** 2026-12-02 by ADR 0017. F5's \"1024.30's and 1024.31's anchors exit 1\", from the source table's `Goldens`, the resolver's `Pending` and `ErrNotBuilt`, the order of checks' \"and `Pending` (step 9)\", F4's \"one a later step builds names the ID and the plan step\", F7's \"passes the source table, each source's name, `l0.Source` and `Goldens`\", the implementer's choices' \"`Pending`, the table's `Goldens`\", \"`ErrNoSource`, `ErrNotBuilt` and `ErrNoAnchor` name the misses\" and \"as `parse` checks the root before a source's goldens\", its Spec changes' \"an anchor a later plan step builds (1024.30's and 1024.31's, step 9; …)\" (row 15) and the Consequences' \"plan step 9 clears `Goldens` for 1024.30 and 1024.31, and their anchors resolve with no change here but definition anchors (`1024-31-day`), which `internal/anchors` doesn't name yet\" describe `text` before plan step 9: since then both sections' anchors resolve, a definition's and a labeled paragraph's under one among them, and `Pending`, `ErrNotBuilt` and the table's `Goldens` are removed (the chief of staff's C5), so no miss names a plan step, `ecfr` passes no `Goldens` to `internal/lookup`, and `parse` has no goldens to check after the root. `find` takes an anchor by `parse.Kind.Anchor()`, so neither a comment heading nor 1024.31's introductory paragraph resolves (the architect's choice); `1024-31` is still a section's own ID, no anchor (row 15's rule, which the owner's F3 call kept). Its Spec changes' copy of stage 01's \"nothing written) until plan step 9\", in the paragraph on `regcorpus parse`, describes `parse` before plan step 9: since then it writes all four sources' files. These were too broad when written (PR #14's item 5; the owner's call there): \"`parse`, `fetch --verify` and `text` check a stored source the same way, through one shared, network-free function\", \"`parse`, `fetch --verify` and `text` refuse the same stored states, through one check\", row 15's \"checks them as `regcorpus parse` and `fetch --verify` do, through one check, deriving them again\", in its Spec changes, and the copies there of the lines it adds to ADRs 0013 and 0014, as `parse` makes only that function's `anchors.derive` and replaces derived files that differ, where `fetch --verify` and `text` refuse them; \"one replaced between two reads differs from what `Build` derives, and is refused\", as a `meta.yaml` replaced after it is read and checked isn't read again; and \"Any failure exits 1, nothing printed.\", as a raw file that can't be read exits 2, as F4 gives \"a file that can't be read\"."
  - **ADR 0016:** "- **Amended:** 2026-12-02 by ADR 0017. Its \"One parser: `parse.ParseOn(raw, on)`, `Parse` being `ParseOn(raw, nil)`\", the round-3 choice \"`ParseOn`'s `on` alone says the kind: nil, a section; else the appendix\", \"`Derived.On` is the tree the build was given, with no condition\" and \"`ecfr.Source.isSlice` (`Interprets` set) is the one predicate of a slice\" describe the API before plan step 9: since then `parse.ParseAs(raw, as)` reads the form `as.Form` names (labeled, definitions, or comments resolved against `as.On`), `anchors.BuildAs` and `Derived.As` carry it, and `isSlice` is `Form == l0.FormComments`, from the source's `Form`, the table's `Interprets` being what that form needs (the chief of staff's C1; the architect's choice). Its \"`anchors.Name` names a node in a message: its anchor ID, or for a heading\" and `Operative`'s \"refuses a heading, which is no anchor\" name only a comment heading: since plan step 9, `Name`, `Operative` and every other test of an anchor ask `parse.Kind.Anchor()`, false for a comment heading and for 1024.31's introductory paragraph, and `Name` then tells those two apart by kind, to name each (the architect's choice; the introductory paragraph's name, the chief of staff's Q5). Its \"No comments line while the comments are pending (a later plan step's).\" describes `text` before plan step 9: since then nothing is pending (the chief of staff's C5), and `text` prints no comments line only for a comment, or for a paragraph of a section whose comments the corpus doesn't keep. Its Spec changes' \"an anchor a later plan step builds (1024.30's and 1024.31's, step 9)\" (row 15), and stage 01's \"It refuses 1024.30 and 1024.31 (exit 1, nothing written) until plan step 9\" and \"1024.30 and 1024.31 are refused, exit 1, until\", describe the corpus before plan step 9, which covers both sections. Its Spec changes' copy of the line it adds to ADR 0013, \"through the same check\", was too broad when written: `parse` refuses those states through `anchors.derive`, and replaces derived files that differ (PR #14's item 5, C-P11; the owner's call there)."
- AGENTS.md and the intent: no change. AGENTS.md stays at 99 lines.

## Consequences
- **Commands.**
  - `parse`, `text` and both halves of `fetch --verify` cover all four sources, and `fetch --verify` with no section can exit 0.
  - No command prints a new line: `text` prints a definition's own text verbatim, term included.
- **IDs.** The 23 IDs of 1024.31 and the 9 of 1024.30 are permanent once records cite them.
  - Renaming a term changes its ID and its descendants' IDs; adding a term changes no other ID.
  - A new term that breaks F1's rules, or new wording, stops 1024.31's `parse`, `text` and `--verify` until the owner rules.
  - So does a 1024.31 whose first paragraph is no longer the introductory paragraph (Q1). Relaxing that later changes no ID.
- **What the parser can't see.** The terms have no numbering, so a missing definition can't be noticed by the parser, only by `--verify`'s comparison with eCFR and govinfo. Alphabetical order isn't required.
- **Who can cite what.**
  - Records can't cite the introductory paragraph. An ID could be added later (F3's alternatives) without changing any other.
  - Quoting a lead-in together with one of its items takes a multi-anchor cite.
- **The gate is gone.** With the gate code removed, nothing in code stops a source from joining the table before its goldens. The rule now lives in stage 01 and in review.
- **No new import edge.** `internal/l0` still imports only `internal/meta` (ADR 0010). The form is held twice, as `l0.Form` and `parse.Form`, joined by one switch in `internal/anchors` that a test pins.
- **An inconsistent form and tree** given to the parser can't come from the source table, which a test checks. If it did, it would read as a refusal of the stored raw XML, exit 1 (M2). Handed to `anchors.CheckStoredOn` as an empty `Derived` for a comments source, it is refused as a tree that interprets nothing, before any build (M-B).
- **R1b, rows 14 and 15** now say what the code does (PR #14's items 4 and 5). No code changes for them.
- **The integrity work.** It rebases onto this step and rebinds 1024.30's and 1024.31's `verified_on` with live runs (F5). Neither design adds a field the other reads.
- **"first- lien".** It is kept verbatim in 1024.31 (P24). The live `fetch --verify 1024.31` found govinfo's 24 paragraphs, P24 among them, equal to the stored ones; its output is quoted on the PR, in https://github.com/Okja-Engineering/reg-corpus/pull/16#issuecomment-7440628805.

## Requirement IDs
- R1: both sections stored, with `sha256_text` and `verified_on`.
- R1a: the 1024.31 bullet, and the goldens.
- R1b: its list of cases (PR #14's item 4).
- R8: `text` on both sections.
- The spec's "Definitions" (Anchor, Operative anchor, Normalized text) and "Granularity".
- Decisions 13, 14, 15 and 16.

## Links
- This ADR's PR, https://github.com/Okja-Engineering/reg-corpus/pull/16, with the comment quoting the owner's calls and every option offered: https://github.com/Okja-Engineering/reg-corpus/pull/16#issuecomment-7338676439.
- PR #14's comment quoting the owner's calls on items 4 and 5: https://github.com/Okja-Engineering/reg-corpus/pull/14#issuecomment-7335778673.
- The live runs' output, quoted in full on the PR in https://github.com/Okja-Engineering/reg-corpus/pull/16#issuecomment-7440628805: the first `fetch --verify 1024.30` and `fetch --verify 1024.31`, on bccf78a, and the final `fetch --verify` and `fetch --latest`, on 8f0bd92. The final runs are repeated on the PR head put up for the owner's ack (Q4: "The final live runs are repeated on the PR head."), and that repeat's output is posted on the PR the same way.
- The fixtures under `internal/govinfo/testdata/`, named as the live run's URLs name them; the fixture commit's message records each URL, DATE and sha256.
- The commits:
  - red (goldens and failure tests against stubs): d92d812;
  - the form: 6c8e780;
  - the gates lifted and the files written: db600e7;
  - C5 (gate code removed): bccf78a;
  - the fixtures and `verified_on`: 8873da8;
  - the record (this ADR and the documents): 8f0bd92;
  - the code review's round 1: the parser's fix, 139b03f; `anchors`', 4524a21; `lookup`'s, 7952a65; and this record's, 50df7e5;
  - main merged, with PR #14 (a723497): 6251e3b;
  - the code review's round 2: the code, 1bd4517; and this record's, 483468d;
  - the code review's round 3, the record only: the commit after it.
