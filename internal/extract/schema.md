### L1 record
```yaml
id: RX-41-ACK-01
rev: 1
prompt_version: extract-v1         # or `manual`; extract-v<N> (decision 20)
kind: obligation                   # obligation | anchor_rule
status: active                     # active | superseded | withdrawn
superseded_by: []                  # one or more IDs; required when superseded
title: Acknowledge receipt of a loss mitigation application
modality: obligation               # obligation | prohibition | permission
duty_holder: servicer
action:  { summary: <label>, cite: <anchor>, text: "<verbatim>" }
trigger: { cite: <anchor>, text: "<verbatim>" }   # optional (decision 20)
deadline:                          # optional: omit when the text sets no time
  amount: 5
  day_type: excluding_weekends_holidays   # calendar | excluding_weekends_holidays | entity_business_day | qualitative
  # day_type_cite: <anchor>        # on a calendar deadline only, and required there: 1024-31-day (decision 20)
  anchor_event: application_received
  direction: after                 # after | before
  bound: ceiling                   # ceiling ("within", "no later than") | floor ("no earlier than", "at least")
  inclusive: true                  # false for "more than" / "less than"
  cite: <anchor>
  text: "<verbatim>"
# compound form, used instead of the above:
#   deadline: { combine: earliest_of | by_condition, parts: [<deadline>, …], cite: <anchor>, text: "<verbatim>" }
#   parts: two or more simple deadlines, never compound (decision 20)
#   each by_condition part adds `when: { cite: <anchor>, text: "<verbatim>" }`
contents: []                       # required contents of a notice; each { cite, text }
conditions: []
exceptions: []
release_conditions: []             # prohibitions: what ends them; each { cite, text }
verification:                      # at fetched: level only (decision 20)
  level: text-verified             # text-verified | second-reviewed (registry); fetched (staging only)
  by: <name>
  on: <YYYY-MM-DD>
  method: proposal_review          # proposal_review | blind_rederive
  source_hashes: { <anchor>: <node sha256> }   # every anchor the record cites, day_type_cite included (decision 20)
```

**Anchor events (fixed list; adding one takes a spec change):**
- `application_received`
- `application_complete`
- `application_facially_complete`
- `acknowledgment_notice_provided`
- `determination_notice_provided`
- `offer_provided`
- `appeal_made`
- `foreclosure_sale_date`
- `first_notice_or_filing`
- `delinquency_start`
- `servicing_transfer_date`

**Qualitative deadlines** ("promptly", "reasonable date") use `day_type: qualitative` with no amount; `direction`, `bound` and `inclusive` are optional on them (decision 20).

**Anchor rules:**
```yaml
id: RX-41-FACIAL-01
kind: anchor_rule
effect: { summary: <label>, cite: <anchor>, text: "<verbatim>" }
substitution: { from: application_complete, to: application_facially_complete }   # optional; pure event swaps only
applies_to: [<record IDs>]
conditions: [{ cite: <anchor>, text: "<verbatim>" }]
```
