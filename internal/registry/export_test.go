package registry

// Keys is the keys of each object the decoder reads, from the fields it
// reads them by, for the spec-sync test (spec_test.go): "envelope",
// "obligation", "anchor_rule", "verification", "entry" and "signoff".
func Keys() map[string][]string {
	d := newDecoder()
	return map[string][]string{
		"envelope":     keys(d.envelopeFields(&Record{})),
		"obligation":   keys(d.obligationFields(&Obligation{})),
		"anchor_rule":  keys(d.anchorRuleFields(&AnchorRule{})),
		"verification": keys(d.verificationFields(&Verification{})),
		"entry":        keys(d.entryFields(&InventoryEntry{})),
		"signoff":      keys(d.signoffFields(&Signoff{})),
	}
}
