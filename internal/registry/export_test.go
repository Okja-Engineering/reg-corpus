package registry

// Keys is the keys of every object the decoder reads, from the fields it
// reads them by, for the spec-sync test (spec_test.go): a record's
// envelope, an obligation's and an anchor rule's own keys, verification, a
// simple term, a compound, a part, a labeled field (action, effect), a
// cited field, a substitution, and an inventory entry and its sign-off.
func Keys() map[string][]string {
	d := newDecoder()
	return map[string][]string{
		"envelope":     keys(d.envelopeFields(&Record{})),
		"obligation":   keys(d.obligationFields(&Obligation{})),
		"anchor_rule":  keys(d.anchorRuleFields(&AnchorRule{})),
		"verification": keys(d.verificationFields(&Verification{})),
		"term":         keys(d.termFields(&Term{})),
		"compound":     keys(d.compoundFields(&Compound{})),
		"part":         keys(d.partFields(&Part{})),
		"labeled":      keys(d.labeledFields(&Labeled{})),
		"cited":        keys(d.citedFields(&Cited{})),
		"substitution": keys(d.substitutionFields(&Substitution{})),
		"entry":        keys(d.entryFields(&InventoryEntry{})),
		"signoff":      keys(d.signoffFields(&Signoff{})),
	}
}
