package registry

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"
)

// head is the keys every record has, in the spec block's order, kind at its
// place (spec "L1 record"); verification comes after the body's keys.
type head struct {
	ID            ID            `json:"id"`
	Rev           int           `json:"rev"`
	PromptVersion PromptVersion `json:"prompt_version,omitempty"`
	Kind          Kind          `json:"kind"`
	Status        Status        `json:"status"`
	SupersededBy  []ID          `json:"superseded_by,omitempty"`
	Title         string        `json:"title"`
}

// MarshalJSON returns r as one JSON object with the YAML file's keys, in the
// spec block's order, kind included (derived from Body), absent fields
// omitted, never null, cite always an array, inclusive
// written when set, false included: the form `show --json` prints (R8; plan
// step 15). A record Validate refuses has none. JSON is YAML flow syntax,
// so ParseRecord reads the output of any record Validate accepts back as
// r, but for an empty, non-nil list or map, which is written as nil is (not
// at all) and so reads back nil: absent, as Validate takes it.
func (r Record) MarshalJSON() ([]byte, error) {
	if err := Validate(&r); err != nil {
		return nil, err
	}
	h := head{r.ID, r.Rev, r.PromptVersion, r.Kind(), r.Status, r.SupersededBy, r.Title}
	var v any
	switch b := r.Body.(type) {
	case *Obligation:
		v = struct {
			head
			*Obligation
			Verification *Verification `json:"verification"`
		}{h, b, r.Verification}
	case *AnchorRule:
		v = struct {
			head
			*AnchorRule
			Verification *Verification `json:"verification"`
		}{h, b, r.Verification}
	default: // Validate refuses any other body
		return nil, errors.New("registry: a record with no body has no JSON form")
	}
	out, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return yamlSafe(out), nil
}

// MarshalJSON writes a part as its term's keys, flat, then when.
func (p Part) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Term
		When *Cited `json:"when,omitempty"`
	}{p.Term, p.When})
}

// yamlSafe escapes, in JSON from encoding/json, each character a YAML
// reader would not take back as itself: NEL, which YAML reads as a line
// break, and the characters outside YAML's printable set (DEL, the C1
// controls, U+FFFE, U+FFFF). encoding/json writes them raw; outside a
// string JSON has none, so escaping them changes no value.
func yamlSafe(b []byte) []byte {
	if !bytes.ContainsFunc(b, notYAMLPrintable) {
		return b
	}
	var out bytes.Buffer
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		if notYAMLPrintable(r) {
			fmt.Fprintf(&out, `\u%04x`, r)
		} else {
			out.Write(b[:n])
		}
		b = b[n:]
	}
	return out.Bytes()
}

func notYAMLPrintable(r rune) bool {
	return r == 0x7f || (r >= 0x80 && r <= 0x9f) || r == 0xfffe || r == 0xffff
}
