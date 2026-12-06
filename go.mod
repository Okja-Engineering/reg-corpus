// Module for the regcorpus CLI (spec decision 6: CLI only; R5: the gate needs a binary).
// golang.org/x/text for NFC (internal/anchors, plan step 5); go.yaml.in/yaml/v3, the
// maintained continuation of gopkg.in/yaml.v3, for records and inventory files
// (internal/registry, plan step 12; ADR 0020).
module github.com/okja-engineering/reg-corpus

go 1.27

require (
	go.yaml.in/yaml/v3 v3.0.5
	golang.org/x/text v0.44.0
)
