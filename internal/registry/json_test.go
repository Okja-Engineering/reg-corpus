// Tests for a record's JSON form (design 3.5, hunt M3), what `show --json`
// and `show --staging --json` (plan step 15) print: the YAML file's keys, in
// the spec block's order, kind included, absent fields omitted, never null;
// and, JSON being YAML flow syntax, ParseRecord reads it back as the record.
package registry_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

func TestJSONRoundTripsEveryGolden(t *testing.T) {
	for _, g := range goldens() {
		t.Run(g.file, func(t *testing.T) {
			b, err := json.Marshal(g.want)
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			s := string(b)
			if !strings.Contains(s, `"kind":"`+g.want.Kind().String()+`"`) {
				t.Errorf("no kind in %s", s)
			}
			if strings.Contains(s, "null") {
				t.Errorf("null in %s", s)
			}
			back, err := registry.ParseRecord(b)
			if err != nil {
				t.Fatalf("ParseRecord(json): %v\n%s", err, s)
			}
			if !reflect.DeepEqual(back, g.want) {
				t.Errorf("round trip =\n%#v\nwant\n%#v", back, g.want)
			}
			// A Record value encodes as its pointer does.
			if bv, err := json.Marshal(*g.want); err != nil || string(bv) != s {
				t.Errorf("json.Marshal(value) = %s, %v", bv, err)
			}
		})
	}
}

// TestJSONKeyOrder pins the order: the spec block's, kind at its place, a
// part's term keys then when, verification last.
func TestJSONKeyOrder(t *testing.T) {
	enc := func(file string) string {
		for _, g := range goldens() {
			if g.file == file {
				b, err := json.Marshal(g.want)
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
		}
		t.Fatalf("no golden %s", file)
		return ""
	}
	if got, want := enc("notice.yaml"), `{"id":"RX-41-TEST-01","rev":1,"prompt_version":"extract-v1","kind":"obligation",`+
		`"status":"active","title":"Test notice","modality":"obligation","duty_holder":"test party",`+
		`"action":{"summary":"test action","cite":["9999-99-a-1"],"text":"alpha bravo charlie delta echo"},`+
		`"trigger":{"cite":["9999-99-a-1"],"text":"foxtrot golf hotel india"},`+
		`"deadline":{"amount":11,"day_type":"excluding_weekends_holidays","anchor_event":"application_received",`+
		`"direction":"after","bound":"ceiling","inclusive":true,"cite":["9999-99-a-1"],"text":"juliet kilo lima mike"},`+
		`"contents":[{"cite":["9999-99-a-2-i"],"text":"november oscar papa quebec"},`+
		`{"cite":["9999-99-a-interp-1"],"text":"romeo sierra tango uniform"}],`+
		`"verification":{"level":"text-verified","by":"Test Person","on":"2026-12-01","method":"proposal_review",`+
		`"source_hashes":{"9999-99-a-1":"`+string(hash('0'))+`","9999-99-a-2-i":"`+string(hash('1'))+
		`","9999-99-a-interp-1":"`+string(hash('2'))+`"}}}`; got != want {
		t.Errorf("notice:\n got %s\nwant %s", got, want)
	}
	if got, want := enc("anchor-rule-substitution.yaml"), `{"id":"RX-41-TESTRULE-01","rev":1,"prompt_version":"manual",`+
		`"kind":"anchor_rule","status":"active","title":"Test rule with substitution",`+
		`"effect":{"summary":"test effect","cite":["9999-99-a-1"],"text":"alpha bravo charlie delta"},`+
		`"substitution":{"from":"application_complete","to":"application_facially_complete"},`+
		`"applies_to":["RX-41-TEST-01","RX-41-TEST-02"],"verification":{"level":"fetched"}}`; got != want {
		t.Errorf("anchor rule:\n got %s\nwant %s", got, want)
	}
	by := enc("by-condition.yaml")
	for _, frag := range []string{
		`"deadline":{"combine":"by_condition","parts":[{"amount":47,"day_type":"calendar","day_type_cite":"9999-99-day",` +
			`"anchor_event":"foreclosure_sale_date","direction":"before","bound":"ceiling","inclusive":false,` +
			`"cite":["9999-99-a-2-i"],"text":"echo foxtrot golf hotel","when":{"cite":["9999-99-a-2-i"],"text":"india juliet kilo lima"}},`,
		`],"cite":["9999-99-a-2-i"],"text":"uniform victor whiskey xray"},"verification":{"level":"fetched"}}`,
	} {
		if !strings.Contains(by, frag) {
			t.Errorf("by-condition: no %s in\n%s", frag, by)
		}
	}
	if got := enc("qualitative.yaml"); !strings.Contains(got,
		`"deadline":{"day_type":"qualitative","anchor_event":"application_complete","cite":["9999-99-a-1"],"text":"echo foxtrot golf hotel"}`) {
		t.Errorf("qualitative: %s", got)
	}
	if got := enc("blind.yaml"); !strings.Contains(got, `"method":"blind_rederive","source_hashes":{`) {
		t.Errorf("blind: %s", got)
	}
}

// TestJSONReadsBackTextYAMLWouldFold: a quote holding characters a YAML
// reader takes as a line break or refuses raw (NEL, C1 controls, DEL,
// U+FFFE) still reads back as itself.
func TestJSONReadsBackTextYAMLWouldFold(t *testing.T) {
	src := with(oblBase, "text: alpha bravo charlie delta}", `text: "alpha\Nbravo\x7fcharlie\x85\x9fdelta\U0000FFFE\U0000FEFFecho\U00002028\U00002029"}`)
	r, err := registry.ParseRecord([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	back, err := registry.ParseRecord(b)
	if err != nil {
		t.Fatalf("ParseRecord(json): %v\n%s", err, b)
	}
	if !reflect.DeepEqual(back, r) {
		t.Errorf("text %q read back as %q", r.Body.(*registry.Obligation).Action.Text, back.Body.(*registry.Obligation).Action.Text)
	}
}

// TestJSONRefusesAnInvalidRecord: a record Validate refuses, a zero required
// enum among them, has no JSON form; a valid one always has.
func TestJSONRefusesAnInvalidRecord(t *testing.T) {
	for name, edit := range map[string]func(r *registry.Record){
		"zero status":        func(r *registry.Record) { r.Status = registry.Status{} },
		"zero modality":      func(r *registry.Record) { r.Body.(*registry.Obligation).Modality = registry.Modality{} },
		"nil body":           func(r *registry.Record) { r.Body = nil },
		"typed-nil deadline": func(r *registry.Record) { r.Body.(*registry.Obligation).Deadline = (*registry.Term)(nil) },
	} {
		r := valid()
		edit(r)
		if b, err := json.Marshal(r); err == nil {
			t.Errorf("%s: encoded %s", name, b)
		}
	}
	if _, err := json.Marshal(valid()); err != nil {
		t.Errorf("valid: %v", err)
	}
}

// roundTrip: r's JSON has no null and reads back as want.
func roundTrip(t *testing.T, name string, r, want *registry.Record) {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Errorf("%s: json.Marshal: %v", name, err)
		return
	}
	if strings.Contains(string(b), "null") {
		t.Errorf("%s: null in %s", name, b)
	}
	// No field a record can hold is "" but an absent one, which is omitted.
	if strings.Contains(string(b), `""`) {
		t.Errorf(`%s: "" in %s`, name, b)
	}
	back, err := registry.ParseRecord(b)
	if err != nil {
		t.Errorf("%s: ParseRecord(json): %v\n%s", name, err, b)
		return
	}
	if !reflect.DeepEqual(back, want) {
		t.Errorf("%s: round trip =\n%#v\nwant\n%#v", name, back, want)
	}
}

// TestJSONRoundTripsEveryC6State: each state the spec's C6 list names, a
// cited field without cite or text among them, is a record ParseRecord
// accepts, so its JSON has no null and reads back as it (C3).
func TestJSONRoundTripsEveryC6State(t *testing.T) {
	for _, s := range c6States() {
		r, err := registry.ParseRecord([]byte(s.src))
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		roundTrip(t, s.name, r, r)
	}
}

// TestJSONOfEmptyCollections: an empty but non-nil list or map, which
// Validate accepts, writes as nil does, so it reads back nil (A5): the
// round trip holds for records Validate accepts, empty collections read
// back as absent.
func TestJSONOfEmptyCollections(t *testing.T) {
	empty := func(r *registry.Record) {
		o := r.Body.(*registry.Obligation)
		r.SupersededBy = []registry.ID{}
		o.Action.Cite = []registry.AnchorID{}
		o.Trigger = &registry.Cited{Cite: []registry.AnchorID{}}
		o.Contents, o.Conditions = []registry.Cited{}, []registry.Cited{}
		o.Exceptions, o.ReleaseConditions = []registry.Cited{}, []registry.Cited{}
		r.Verification.SourceHashes = map[registry.AnchorID]meta.SHA256{}
	}
	none := func(r *registry.Record) {
		o := r.Body.(*registry.Obligation)
		o.Action.Cite = nil
		o.Trigger = &registry.Cited{}
	}
	r, want := valid(), valid()
	empty(r)
	none(want)
	if err := registry.Validate(r); err != nil {
		t.Fatalf("Validate = %v", err)
	}
	a, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Errorf("empty collections write\n%s\nnil ones\n%s", a, b)
	}
	roundTrip(t, "empty collections", r, want)
}

// TestYAMLSafeBoundaries: in a quote, each character at the edge of what
// a YAML reader takes back as itself is escaped exactly when it must be
// (DEL, the C1 controls, U+FFFE, U+FFFF), written raw otherwise, and reads
// back as itself (C4 L4).
func TestYAMLSafeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		r       rune
		escaped bool
	}{
		{0x7e, false}, {0x7f, true}, {0x80, true}, {0x85, true}, {0x9f, true}, {0xa0, false},
		{0xfffd, false}, {0xfffe, true}, {0xffff, true}, {0x10000, false},
	} {
		r := valid()
		r.Body.(*registry.Obligation).Action.Text = "alpha" + string(tc.r) + "bravo"
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatalf("U+%04X: %v", tc.r, err)
		}
		esc := fmt.Sprintf(`alpha\u%04x`, tc.r)
		if got := strings.Contains(string(b), esc); got != tc.escaped {
			t.Errorf("U+%04X: escaped %v, want %v: %s", tc.r, got, tc.escaped, b)
		}
		if !tc.escaped && !strings.Contains(string(b), "alpha"+string(tc.r)+"bravo") {
			t.Errorf("U+%04X: not written raw: %s", tc.r, b)
		}
		roundTrip(t, fmt.Sprintf("U+%04X", tc.r), r, r)
	}
}
