// Module for the regcorpus CLI (spec decision 6: CLI only; R5: the gate needs a binary).
// golang.org/x/text for NFC (internal/anchors, plan step 5); go.yaml.in/yaml/v3, the
// maintained continuation of gopkg.in/yaml.v3, for the eval's seed lists, selection and
// fixture files (eval/seed, plan step 10; ADR 0019) and, from plan step 12, records and
// inventory files (internal/registry; ADR 0020).
module github.com/okja-engineering/reg-corpus

go 1.27

require (
	go.yaml.in/yaml/v3 v3.0.5
	golang.org/x/text v0.42.0
)
