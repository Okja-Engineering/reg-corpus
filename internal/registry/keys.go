package registry

import "slices"

// keyLists is the keys of every object the decoder reads, from the fields
// it reads them by: a record's envelope, an obligation's and an anchor
// rule's own keys, verification, a simple term, a compound, a part, a
// labeled field (action, effect), a cited field, a substitution, and an
// inventory entry and its sign-off. The spec-sync test holds each to the
// spec's blocks.
func keyLists() map[string][]string {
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

// keyNames is KeyNames' list, sorted, built once.
var keyNames = func() []string {
	var out []string
	for _, ks := range keyLists() {
		out = append(out, ks...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}()

// EnvelopeKeys returns the keys every record has, kind among them, in the
// spec block's order, in a fresh slice: what extract --stage refuses in a
// model's output, title aside, since the writer sets them (ADR 0023).
func EnvelopeKeys() []string { return keys(newDecoder().envelopeFields(&Record{})) }

// KeyNames returns every key the decoder reads, in any object, sorted,
// each once, in a fresh slice: the alphabet of a staged record's closed
// path (ADR 0021, decision 4), exactly the keys the decoder accepts.
func KeyNames() []string { return slices.Clone(keyNames) }
