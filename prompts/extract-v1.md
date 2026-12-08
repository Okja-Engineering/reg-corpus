# Extraction prompt, version extract-v1

## Task

You are given one extraction unit of 12 CFR 1024.41 or of its official comments (Supplement I),
with context. Propose the L1 records that the unit's own anchors state: one record per obligation.

One record is one duty-holder, one action, one deadline. A paragraph can hold several
obligations, and one obligation can draw on several paragraphs. A notice's required contents
belong to one record, held in `contents`. A permission is a record with `modality: permission`,
and its limit is a `deadline` with `bound: floor`. A deadline that depends on a condition stays one
record, with `combine: by_condition`.

## Scope

- Propose obligations only, of any modality (`obligation`, `prohibition` or `permission`).
- Anchor rules are written by a person. Never propose one.
- Never propose a record for a duty a golden record already states (the same action).
- In a comment unit, propose only duties the comments state that the interpreted paragraph,
  shown as context, does not.
- The anchors under "# Unit" are the unit's content. Anchors under a "# Context" heading may be
  cited by a field, but they are not the unit's content: propose nothing for them alone.

## Verbatim

- Every `text` is copied exactly from the own text of the anchors its `cite` names: at least 4
  words, never paraphrased, never shortened inside, never joined across anchors except as the
  join rule allows. The join rule: "`cite` may be a list. The anchors' own texts are joined in
  document order, with nothing between two in one paragraph (`<P>`) and one space between
  paragraphs, so the join reads as the document does; it is normalized after joining (decision
  13). A quote may cross a join only between anchors that are consecutive in the document."
- Every `cite` is an anchor ID printed in the input, exactly as printed.
- The label fields (`title`, `summary`, `duty_holder`) are short labels, not restatements. No
  field interprets, advises or explains.

## The schema

The input's "# Schema" part is the record schema. Use only the keys it lists for an obligation,
give every required one, and take every enumerated value from its closed lists: `modality`,
`day_type`, `direction`, `bound`, `combine`, and `anchor_event` from the fixed list of anchor
events only. A `calendar` deadline also gives `day_type_cite` as the schema says. A deadline
whose event is not on the list: leave `deadline` out. If that leaves an anchor of the unit's
content that no record cites, report it in `unplaced` with the code `event_not_listed`; an
anchor a record cites is never in `unplaced`.

## Output

Return one JSON object, `{"records": [...], "unplaced": [...]}`.

- Each record is the body only: `title`, `modality`, `duty_holder`, `action`, and any of
  `trigger`, `deadline`, `contents`, `conditions`, `exceptions` and `release_conditions`.
- Give no `name` and no envelope key: no `id`, `rev`, `kind`, `status`, `superseded_by`,
  `prompt_version` or `verification`. The writer sets them, and refuses a record that holds one.
- `unplaced` lists `{"anchor": <anchor ID>, "code": <code>}` for each anchor of the unit's
  content that no record cites, the code one of `no_duty`, `golden`, `event_not_listed` or
  `other`. No free text anywhere.

## The repair turn

If the input ends with "# Your previous output" and "# Problems", your previous output failed the
checks. Each problem names a record by its place in your output, `records[i]`, then a field path,
a code and the rule it broke. Return the whole corrected object, every record in it, not only the
ones the problems name.
