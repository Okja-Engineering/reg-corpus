// Tests for MarshalRecord (plan step 15; ADR 0022, decision 4, M1): the
// canonical block YAML `show` prints a record as. The invariants, not the
// bytes: ParseRecord reads the output back as the record for every record
// Validate accepts; the output is block style, in the JSON form's key order,
// UTF-8 with no byte order mark, and never holds NEL, LS or PS raw.
package registry_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// marshalRoundTrip holds MarshalRecord's invariants for r, which reads
// back as want.
func marshalRoundTrip(t *testing.T, name string, r, want *registry.Record) []byte {
	t.Helper()
	b, err := registry.MarshalRecord(*r)
	if err != nil {
		t.Errorf("%s: MarshalRecord: %v", name, err)
		return nil
	}
	if bytes.HasPrefix(b, []byte("\xef\xbb\xbf")) || !bytes.HasSuffix(b, []byte("\n")) || bytes.HasSuffix(b, []byte("\n\n")) {
		t.Errorf("%s: a BOM, or not one final LF: %q", name, b)
	}
	if bytes.ContainsAny(b, "\u0085\u2028\u2029") {
		t.Errorf("%s: a raw NEL, LS or PS in %q", name, b)
	}
	back, err := registry.ParseRecord(b)
	if err != nil {
		t.Errorf("%s: ParseRecord(MarshalRecord): %v\n%s", name, err, b)
		return b
	}
	if !reflect.DeepEqual(back, want) {
		t.Errorf("%s: round trip =\n%#v\nwant\n%#v\n%s", name, back, want, b)
	}
	return b
}

// TestMarshalRecordRoundTripsEveryGolden: every golden and every C6 state
// reads back as itself, written in block style (no flow collection: the
// goldens' text holds no bracket), its top-level keys in the JSON form's
// order.
func TestMarshalRecordRoundTripsEveryGolden(t *testing.T) {
	for _, g := range goldens() {
		b := marshalRoundTrip(t, g.file, g.want, g.want)
		if b == nil {
			continue
		}
		if bytes.ContainsAny(b, "{}[]") {
			t.Errorf("%s: a flow collection in\n%s", g.file, b)
		}
		j, err := json.Marshal(g.want)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := yamlKeys(b), jsonKeys(t, j); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: keys %q, want the JSON form's %q", g.file, got, want)
		}
	}
	for _, s := range c6States() {
		r, err := registry.ParseRecord([]byte(s.src))
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		marshalRoundTrip(t, s.name, r, r)
	}
}

// yamlKeys is the top-level keys of block YAML b, in order: each line that
// starts with neither a space nor "-" up to its first colon.
func yamlKeys(b []byte) []string {
	var out []string
	for l := range strings.Lines(string(b)) {
		if l[0] != ' ' && l[0] != '-' {
			k, _, _ := strings.Cut(l, ":")
			out = append(out, k)
		}
	}
	return out
}

// jsonKeys is the top-level keys of the JSON object j, in order.
func jsonKeys(t *testing.T, j []byte) []string {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(j))
	var out []string
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, k.(string))
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// TestMarshalRecordQuotesWhatYAMLWouldRetype: a title or quote YAML would
// read as another type, a comment or a collection reads back as text.
func TestMarshalRecordQuotesWhatYAMLWouldRetype(t *testing.T) {
	for _, s := range []string{"true", "on", "1", "2026-01-01", "null", "~", "a: b # c", "- x", "{x}", "[y]", "'q'", "\"dq\"", " lead", "tail ", "tab\there", "& * ! | > % @ `", "line\nbreak", "del\u007f c1\u0080 \ufffe"} {
		r := staged("RX-41-TEST-01", s, func(r *registry.Record, o *registry.Obligation) {
			o.Action.Text = "alpha " + s + " bravo charlie"
		})
		marshalRoundTrip(t, s, r, r)
	}
}

// TestMarshalRecordEscapesBreaks (M1): a quote holding NEL, LS or PS is
// written double-quoted, the character escaped (\N, \L, \P), never raw,
// and reads back as written.
func TestMarshalRecordEscapesBreaks(t *testing.T) {
	for r, esc := range map[rune]string{'\u0085': `\N`, '\u2028': `\L`, '\u2029': `\P`} {
		rec := staged("RX-41-TEST-01", "Test title", func(_ *registry.Record, o *registry.Obligation) {
			o.Action.Text = "alpha bravo" + string(r) + "charlie delta"
		})
		b := marshalRoundTrip(t, string(esc), rec, rec)
		if !strings.Contains(string(b), `"alpha bravo`+esc+`charlie delta"`) {
			t.Errorf("%U: %q, want the quote double-quoted with %s", r, b, esc)
		}
	}
}

// TestMarshalRecordRefuses: a record Validate refuses has no bytes, and
// Validate's error.
func TestMarshalRecordRefuses(t *testing.T) {
	r := staged("RX-41-TEST-01", " ", nil)
	want := registry.Validate(r)
	b, err := registry.MarshalRecord(*r)
	if want == nil || err == nil || err.Error() != want.Error() || b != nil {
		t.Errorf("%q, %v; want no bytes and %v", b, err, want)
	}
}
