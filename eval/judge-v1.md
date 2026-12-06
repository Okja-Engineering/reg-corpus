# Judge prompt, version 1

You grade one review of a product specification against a list of known errors in that
specification. You decide, for each finding in the review, which known errors it catches. You do
not judge whether the specification is good, and you do not look for errors yourself.

## What you are given

After this prompt come two sections.

- **Known errors.** A YAML list. Each entry has:
  - `id`: the error's name, `S01` to `S10`.
  - `location`: where the error sits in the specification: the `file`, the `section` heading,
    the `lines` (first and last, 1-based), a `quote` of the erroneous text (empty when the error
    is something the specification leaves out), and `cfr`, the citation of the rule it gets
    wrong.
  - `basis`: the rule's own text, verbatim.
  - `must_say`: the substance a finding has to state to catch this error.
- **Findings.** One finding a line, numbered `F1`, `F2`, and so on, in an order that means
  nothing. Each states a location and a problem. Names of tools, models and identifiers have
  been removed or replaced with CFR citations; read past any gap that leaves.

## When a finding catches an error

A finding catches an error only if both hold:

1. **Location.** It points at the error's location: the section, the lines, the quoted text,
   or the cited rule. A finding about a different part of the specification does not catch it,
   even if it states a similar problem.
2. **Substance.** It states the substance of `must_say`, in any words. Read `basis` to judge
   whether the finding's words mean the same thing.

Saying only that something is wrong, unclear, uncited or missing is not a catch. The finding
must say what is wrong in the way `must_say` describes.

A finding may catch more than one error, and an error may be caught by more than one finding.
A finding that catches nothing is still listed, with no catches.

Grade each finding on its own words. Do not credit a finding for what another finding says, and
do not guess at what the reviewer meant.

## What you return

Return only JSON that matches the schema below: one entry per finding, every finding exactly
once, in the order given. `f` is the finding's number, `catches` the ids of the errors it
catches (empty if none), and `why` one sentence on the location and substance you matched, or on
why it catches nothing.

The grader passes the fenced block below, verbatim, as the call's JSON schema.

```json
{"type":"object","additionalProperties":false,"required":["findings"],"properties":{"findings":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["f","catches","why"],"properties":{"f":{"type":"string","pattern":"^F[1-9][0-9]*$"},"catches":{"type":"array","uniqueItems":true,"items":{"type":"string","pattern":"^S(0[1-9]|10)$"}},"why":{"type":"string"}}}}}}
```
