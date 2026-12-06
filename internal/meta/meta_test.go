// Tests for meta.yaml's one writer (spec "L0 meta.yaml"; R1; ADR 0010): the
// fourteen fields in the spec's order, each value well-typed and written one
// way, a file parsed only when it is exactly what Marshal writes, and the
// fields a later plan step owns absent until it sets them.
package meta

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

const (
	rawSum  = "3b69726d99fb64837c2f0767f257cff830a1d3602f16a9749615c31f9ace840b"
	textSum = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

// created is what fetch writes when it creates a meta.yaml (plan step 2).
func created() Meta {
	return Meta{
		CFR: "12 CFR 1024.41", Tier: TierLaw, Role: RoleInventoried, Source: SourceECFR, Official: false,
		SourceVersionDate: "2025-07-15", RetrievedAt: "2026-11-22", ECFRUpToDateAsOf: "2026-11-19",
		SHA256Raw: rawSum,
	}
}

const createdYAML = `cfr: "12 CFR 1024.41"
tier: law
role: inventoried
source: ecfr
official: false
source_version_date: "2025-07-15"
retrieved_at: "2026-11-22"
ecfr_up_to_date_as_of: "2026-11-19"
sha256_raw: "` + rawSum + `"
`

// full has every field set, the later steps' too.
func full() Meta {
	m := created()
	m.VersionEffectiveDate = "2025-07-15"
	m.VersionFRCitations = []Citation{"90 FR 20792", "86 FR 34899"}
	m.VerifiedOn = &NullDate{Date: "2026-11-23", Valid: true}
	m.SHA256Text = textSum
	m.VerifiedSHA256Text = textSum
	return m
}

const fullYAML = `cfr: "12 CFR 1024.41"
tier: law
role: inventoried
source: ecfr
official: false
source_version_date: "2025-07-15"
version_effective_date: "2025-07-15"
version_fr_citations: ["90 FR 20792", "86 FR 34899"]
retrieved_at: "2026-11-22"
ecfr_up_to_date_as_of: "2026-11-19"
verified_on: "2026-11-23"
sha256_raw: "` + rawSum + `"
sha256_text: "` + textSum + `"
verified_sha256_text: "` + textSum + `"
`

// TestMarshalAndParseAreInverses: Marshal writes the spec's fields in its
// order, absent fields left out; Parse reads that file back to the same
// value. So an update that parses, sets a field and marshals keeps every
// other field byte for byte.
func TestMarshalAndParseAreInverses(t *testing.T) {
	step3 := created()
	step3.VersionEffectiveDate = "2025-07-15"
	step3.VersionFRCitations = []Citation{"90 FR 20792"}
	nullVerified := full()
	nullVerified.VerifiedOn = &NullDate{}
	for _, tc := range []struct {
		name string
		m    Meta
		yaml string
	}{
		{"as fetch creates it", created(), createdYAML},
		{"with step 3's fields", step3, strings.Replace(createdYAML, "retrieved_at:",
			"version_effective_date: \"2025-07-15\"\nversion_fr_citations: [\"90 FR 20792\"]\nretrieved_at:", 1)},
		{"every field", full(), fullYAML},
		{"verified_on null", nullVerified, strings.Replace(fullYAML, `verified_on: "2026-11-23"`, "verified_on: null", 1)},
		{"an effective date before the version date", func() Meta {
			m := full()
			m.VersionEffectiveDate = "2018-04-19"
			return m
		}(), strings.Replace(fullYAML, `version_effective_date: "2025-07-15"`, `version_effective_date: "2018-04-19"`, 1)},
		{"an effective date after the version date", func() Meta {
			m := full()
			m.VersionEffectiveDate = "2025-07-16"
			return m
		}(), strings.Replace(fullYAML, `version_effective_date: "2025-07-15"`, `version_effective_date: "2025-07-16"`, 1)},
		{"a cfr with a backslash before an x", func() Meta {
			m := created()
			m.CFR = `12 CFR 1024.41\x`
			return m
		}(), strings.Replace(createdYAML, `cfr: "12 CFR 1024.41"`, `cfr: "12 CFR 1024.41\\x"`, 1)},
		{"a cfr with an escape YAML reads the same", func() Meta {
			m := created()
			m.CFR = "12 CFR \"1024.41\""
			return m
		}(), strings.Replace(createdYAML, `cfr: "12 CFR 1024.41"`, `cfr: "12 CFR \"1024.41\""`, 1)},
		{"another tier and role", func() Meta {
			m := created()
			m.Tier, m.Role = TierRegulatorInterpretation, RoleCiteOnly
			return m
		}(), strings.Replace(strings.Replace(createdYAML, "tier: law", "tier: regulator_interpretation", 1), "role: inventoried", "role: cite_only", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := Marshal(tc.m)
			if err != nil || string(b) != tc.yaml {
				t.Fatalf("Marshal: %v\n%s\nwant:\n%s", err, b, tc.yaml)
			}
			m, err := Parse([]byte(tc.yaml))
			if err != nil || !reflect.DeepEqual(m, tc.m) {
				t.Fatalf("Parse: %+v, %v; want %+v", m, err, tc.m)
			}
		})
	}
}

// TestJSONWritesWhatMarshalWrites: JSON is the fields Marshal writes, keyed
// and ordered as there, as one compact JSON object: each value as its type
// is (a string for a text or word field, a boolean for official, an array
// of strings for version_fr_citations), verified_on null when null, absent
// fields left out, and nothing HTML-escaped (`regcorpus text --json`, plan
// step 7, ADR 0015).
func TestJSONWritesWhatMarshalWrites(t *testing.T) {
	nullVerified := full()
	nullVerified.VerifiedOn = &NullDate{}
	createdJSON := `{"cfr":"12 CFR 1024.41","tier":"law","role":"inventoried","source":"ecfr","official":false,` +
		`"source_version_date":"2025-07-15","retrieved_at":"2026-11-22","ecfr_up_to_date_as_of":"2026-11-19",` +
		`"sha256_raw":"` + rawSum + `"}`
	fullJSON := `{"cfr":"12 CFR 1024.41","tier":"law","role":"inventoried","source":"ecfr","official":false,` +
		`"source_version_date":"2025-07-15","version_effective_date":"2025-07-15",` +
		`"version_fr_citations":["90 FR 20792","86 FR 34899"],"retrieved_at":"2026-11-22",` +
		`"ecfr_up_to_date_as_of":"2026-11-19","verified_on":"2026-11-23","sha256_raw":"` + rawSum + `",` +
		`"sha256_text":"` + textSum + `","verified_sha256_text":"` + textSum + `"}`
	for _, tc := range []struct {
		name string
		m    Meta
		want string
	}{
		{"as fetch creates it", created(), createdJSON},
		{"every field", full(), fullJSON},
		{"verified_on null", nullVerified, strings.Replace(fullJSON, `"verified_on":"2026-11-23"`, `"verified_on":null`, 1)},
		{"official true", func() Meta { m := created(); m.Official = true; return m }(),
			strings.Replace(createdJSON, `"official":false`, `"official":true`, 1)},
		{"a cfr with HTML characters and a quote", func() Meta { m := created(); m.CFR = `12 CFR <1024.41> & "x"`; return m }(),
			strings.Replace(createdJSON, `"cfr":"12 CFR 1024.41"`, `"cfr":"12 CFR <1024.41> & \"x\""`, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := JSON(tc.m)
			if err != nil || string(b) != tc.want {
				t.Fatalf("JSON: %v\n%s\nwant:\n%s", err, b, tc.want)
			}
		})
	}
}

// TestParseRefusesAnythingMarshalWouldNotWrite: known keys only, in the
// spec's order, each once, each value of its type and written one way, and
// every field fetch writes present. Each error names the field or line.
func TestParseRefusesAnythingMarshalWouldNotWrite(t *testing.T) {
	line := func(old, new string) string {
		if !strings.Contains(fullYAML, old) {
			t.Fatalf("fixture lacks %q", old)
		}
		return strings.Replace(fullYAML, old, new, 1)
	}
	for _, tc := range []struct {
		name, yaml string
		want       []string // in the error
	}{
		// Layout.
		{"no final newline", strings.TrimSuffix(fullYAML, "\n"), []string{"newline"}},
		{"a blank line", line("tier: law\n", "tier: law\n\n"), []string{"line 3"}},
		{"a comment", line("tier: law\n", "tier: law\n# note\n"), []string{"line 3", "# note"}},
		{"CRLF", strings.ReplaceAll(fullYAML, "\n", "\r\n"), []string{"line 1", "cfr"}},
		{"two spaces after the colon", line(`cfr: "12`, `cfr:  "12`), []string{"line 1", "cfr"}},
		{"no space after the colon", line(`cfr: "12`, `cfr:"12`), []string{"line 1"}},
		{"an unknown key", line("tier: law\n", "tier: law\nnote: \"x\"\n"), []string{"line 3", `"note"`}},
		{"a key in another case", line("tier: law", "Tier: law"), []string{"line 2", `"Tier"`}},
		{"a key twice", fullYAML + "sha256_text: \"" + textSum + "\"\n", []string{"line 15", "sha256_text", "twice"}},
		{"keys out of the spec's order", line("tier: law\nrole: inventoried\n", "role: inventoried\ntier: law\n"),
			[]string{"line 3", "tier", "role"}},
		{"a later field before an earlier one", line("retrieved_at: \"2026-11-22\"\n", "") + "retrieved_at: \"2026-11-22\"\n",
			[]string{"line 14", "retrieved_at"}},
		// Presence: every field fetch writes.
		{"empty", "", []string{"no cfr", "no source_version_date", "no sha256_raw"}},
		{"no sha256_raw", line("sha256_raw: \""+rawSum+"\"\n", ""), []string{"no sha256_raw"}},
		{"no official", line("official: false\n", ""), []string{"no official"}},
		// Values.
		{"an empty cfr", line(`cfr: "12 CFR 1024.41"`, `cfr: ""`), []string{"cfr"}},
		{"an unquoted cfr", line(`cfr: "12 CFR 1024.41"`, `cfr: 12 CFR 1024.41`), []string{"cfr"}},
		{"a tier the spec doesn't name", line("tier: law", "tier: statute"), []string{"tier", "statute"}},
		{"a quoted tier", line("tier: law", `tier: "law"`), []string{"tier"}},
		{"a role the spec doesn't name", line("role: inventoried", "role: cited"), []string{"role", "cited"}},
		{"a source the spec doesn't name", line("source: ecfr", "source: govinfo"), []string{"source", "govinfo"}},
		{"official not a bool", line("official: false", "official: no"), []string{"official", "no"}},
		{"official quoted", line("official: false", `official: "false"`), []string{"official"}},
		{"an unquoted date", line(`source_version_date: "2025-07-15"`, `source_version_date: 2025-07-15`), []string{"source_version_date"}},
		{"a single-quoted date", line(`source_version_date: "2025-07-15"`, `source_version_date: '2025-07-15'`), []string{"source_version_date"}},
		{"a date that isn't one", line(`source_version_date: "2025-07-15"`, `source_version_date: "2025-02-30"`), []string{"source_version_date", "2025-02-30"}},
		{"a date with an escape", line(`retrieved_at: "2026-11-22"`, `retrieved_at: "2026`+`\`+`u002d11-22"`), []string{"retrieved_at"}},
		{"verified_on quoted null", line(`verified_on: "2026-11-23"`, `verified_on: "null"`), []string{"verified_on"}},
		{"verified_on empty", line(`verified_on: "2026-11-23"`, `verified_on: `), []string{"verified_on"}},
		{"a short hash", line(`sha256_raw: "`+rawSum+`"`, `sha256_raw: "deadbeef"`), []string{"sha256_raw", "deadbeef"}},
		{"an upper-case hash", line(`sha256_text: "`+textSum+`"`, `sha256_text: "`+strings.ToUpper(textSum)+`"`), []string{"sha256_text"}},
		{"an unquoted verified_sha256_text", line(`verified_sha256_text: "`+textSum+`"`, `verified_sha256_text: `+textSum), []string{"verified_sha256_text"}},
		{"a verified_sha256_text of 63 digits", line(`verified_sha256_text: "`+textSum+`"`, `verified_sha256_text: "`+textSum[1:]+`"`), []string{"verified_sha256_text"}},
		{"an upper-case verified_sha256_text", line(`verified_sha256_text: "`+textSum+`"`, `verified_sha256_text: "`+strings.ToUpper(textSum)+`"`), []string{"verified_sha256_text"}},
		{"verified_sha256_text before sha256_text", line("sha256_text: \""+textSum+"\"\nverified_sha256_text: \""+textSum+"\"\n", "verified_sha256_text: \""+textSum+"\"\nsha256_text: \""+textSum+"\"\n"),
			[]string{"line 14", "sha256_text", "verified_sha256_text"}},
		// version_fr_citations: a list of "<vol> FR <page>", written one way.
		{"citations not a list", line(`version_fr_citations: ["90 FR 20792", "86 FR 34899"]`, `version_fr_citations: "90 FR 20792"`),
			[]string{"version_fr_citations"}},
		{"an empty citation list", line(`["90 FR 20792", "86 FR 34899"]`, `[]`), []string{"version_fr_citations", "empty"}},
		{"citations without the space", line(`["90 FR 20792", "86 FR 34899"]`, `["90 FR 20792","86 FR 34899"]`), []string{"version_fr_citations"}},
		{"spaces inside the brackets", line(`["90 FR 20792", "86 FR 34899"]`, `[ "90 FR 20792", "86 FR 34899" ]`), []string{"version_fr_citations"}},
		{"a block list", line(`version_fr_citations: ["90 FR 20792", "86 FR 34899"]`, "version_fr_citations:\n  - \"90 FR 20792\""),
			[]string{"version_fr_citations"}},
		{"an unquoted citation", line(`["90 FR 20792", "86 FR 34899"]`, `[90 FR 20792]`), []string{"version_fr_citations"}},
		{"a citation without its page", line(`["90 FR 20792", "86 FR 34899"]`, `["90 FR"]`), []string{"version_fr_citations", "90 FR"}},
		{"a citation as F.R.", line(`["90 FR 20792", "86 FR 34899"]`, `["90 F.R. 20792"]`), []string{"version_fr_citations"}},
		{"a citation with a leading zero", line(`["90 FR 20792", "86 FR 34899"]`, `["90 FR 020792"]`), []string{"version_fr_citations"}},
		{"a citation with two spaces", line(`["90 FR 20792", "86 FR 34899"]`, `["90  FR 20792"]`), []string{"version_fr_citations"}},
		{"a citation with a date", line(`["90 FR 20792", "86 FR 34899"]`, `["90 FR 20792, May 16, 2025"]`), []string{"version_fr_citations"}},
		{"citations in braces", line(`["90 FR 20792", "86 FR 34899"]`, `{"90 FR 20792", "86 FR 34899"}`), []string{"version_fr_citations"}},
		{"citations in parentheses", line(`["90 FR 20792", "86 FR 34899"]`, `("90 FR 20792", "86 FR 34899")`), []string{"version_fr_citations"}},
		{"a list without its opening bracket", line(`["90 FR 20792", "86 FR 34899"]`, `"90 FR 20792", "86 FR 34899"]`), []string{"version_fr_citations"}},
		{"a list without its closing bracket", line(`["90 FR 20792", "86 FR 34899"]`, `["90 FR 20792", "86 FR 34899"`), []string{"version_fr_citations"}},
		{"a citation twice", line(`["90 FR 20792", "86 FR 34899"]`, `["90 FR 20792", "86 FR 34899", "90 FR 20792"]`),
			[]string{"version_fr_citations", `"90 FR 20792"`, "twice"}},
		// Escapes: only those Go and YAML read the same way. Go reads \xe9 as
		// the byte 0xe9, YAML as U+00E9.
		{"a \\x escape YAML reads as another character", line(`cfr: "12 CFR 1024.41"`, `cfr: "12 CFR 1024.41\xe9"`), []string{"line 1", "cfr", `\x`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := Parse([]byte(tc.yaml))
			if err == nil {
				t.Fatalf("Parse succeeded: %+v; want an error", m)
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
		})
	}
}

// TestMarshalRefusesWhatParseWouldRefuse: Marshal never writes a file Parse
// would refuse, so no writer can leave a meta.yaml the next one can't read.
func TestMarshalRefusesWhatParseWouldRefuse(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*Meta)
		want string
	}{
		{"no cfr", func(m *Meta) { m.CFR = "" }, "no cfr"},
		{"no tier", func(m *Meta) { m.Tier = "" }, "no tier"},
		{"no source_version_date", func(m *Meta) { m.SourceVersionDate = "" }, "no source_version_date"},
		{"no sha256_raw", func(m *Meta) { m.SHA256Raw = "" }, "no sha256_raw"},
		{"a cfr with a newline", func(m *Meta) { m.CFR = "12 CFR\n1024.41" }, "cfr"},
		{"an unknown tier", func(m *Meta) { m.Tier = "statute" }, "tier"},
		{"an unknown role", func(m *Meta) { m.Role = "cited" }, "role"},
		{"an unknown source", func(m *Meta) { m.Source = "govinfo" }, "source"},
		{"a bad date", func(m *Meta) { m.RetrievedAt = "2026-13-01" }, "retrieved_at"},
		{"a bad effective date", func(m *Meta) { m.VersionEffectiveDate = "July 15, 2025" }, "version_effective_date"},
		{"an empty citation list", func(m *Meta) { m.VersionFRCitations = []Citation{} }, "version_fr_citations"},
		{"a bad citation", func(m *Meta) { m.VersionFRCitations = []Citation{"90 FR 20792", "90 FR"} }, "version_fr_citations"},
		{"a bad verified_on", func(m *Meta) { m.VerifiedOn = &NullDate{Date: "soon", Valid: true} }, "verified_on"},
		{"a null verified_on with a date", func(m *Meta) { m.VerifiedOn = &NullDate{Date: "2026-11-23"} }, "verified_on"},
		{"a bad hash", func(m *Meta) { m.SHA256Text = "deadbeef" }, "sha256_text"},
		{"a bad verified_sha256_text", func(m *Meta) { m.VerifiedSHA256Text = "deadbeef" }, "verified_sha256_text"},
		{"a citation twice", func(m *Meta) { m.VersionFRCitations = []Citation{"90 FR 20792", "90 FR 20792"} }, "twice"},
		{"a cfr that isn't UTF-8", func(m *Meta) { m.CFR = "12 CFR 1024.41\xe9" }, "cfr"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := full()
			tc.set(&m)
			b, err := Marshal(m)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Marshal: %q, %v; want an error naming %q", b, err, tc.want)
			}
			if j, err := JSON(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("JSON: %q, %v; want an error naming %q, as Marshal refuses", j, err, tc.want)
			}
		})
	}
}

func TestParseCitation(t *testing.T) {
	for _, s := range []string{"90 FR 20792", "1 FR 1", "81 FR 72370"} {
		if c, err := ParseCitation(s); err != nil || string(c) != s {
			t.Errorf("ParseCitation(%q) = %q, %v; want it back", s, c, err)
		}
	}
	for _, s := range []string{"", "90 FR", "FR 20792", "90 FR 20792 ", " 90 FR 20792", "90 fr 20792", "90 F.R. 20792",
		"0 FR 1", "90 FR 0", "90 FR 020792", "90\tFR 20792", "90 FR 20792-20795", "90 FR 20,792"} {
		if c, err := ParseCitation(s); err == nil {
			t.Errorf("ParseCitation(%q) = %q; want an error", s, c)
		}
	}
}

func TestParseDateTakesOnlyRealCalendarDates(t *testing.T) {
	for _, s := range []string{"2025-07-15", "2024-02-29"} {
		if d, err := ParseDate(s); err != nil || string(d) != s {
			t.Errorf("ParseDate(%q) = %q, %v; want it back", s, d, err)
		}
	}
	for _, s := range []string{"", "2025-7-15", "2025-02-29", "2025-07-15T00:00:00Z", "20250715"} {
		if d, err := ParseDate(s); err == nil || !strings.Contains(err.Error(), `"`+s+`"`) {
			t.Errorf("ParseDate(%q) = %q, %v; want an error quoting it", s, d, err)
		}
	}
}

// TestParseSHA256TakesOnly64LowercaseHexDigits: the one sha256 form, which
// internal/registry reads too (ADR 0020, F15).
func TestParseSHA256TakesOnly64LowercaseHexDigits(t *testing.T) {
	h := strings.Repeat("0123456789abcdef", 4)
	if got, err := ParseSHA256(h); err != nil || string(got) != h {
		t.Errorf("ParseSHA256(%q) = %q, %v; want it back", h, got, err)
	}
	for _, s := range []string{"", h[1:], h + "0", strings.ToUpper(h), "g" + h[1:], " " + h[1:], h[1:] + "\n"} {
		if got, err := ParseSHA256(s); err == nil || !strings.Contains(err.Error(), strconv.Quote(s)) {
			t.Errorf("ParseSHA256(%q) = %q, %v; want an error quoting it", s, got, err)
		}
	}
}

// TestFieldsAreTheSpecsInItsOrder: the fourteen keys of spec "L0 meta.yaml",
// in its order, verified_sha256_text last (ADR 0018, the owner's Q10).
func TestFieldsAreTheSpecsInItsOrder(t *testing.T) {
	want := []string{"cfr", "tier", "role", "source", "official", "source_version_date", "version_effective_date",
		"version_fr_citations", "retrieved_at", "ecfr_up_to_date_as_of", "verified_on", "sha256_raw", "sha256_text",
		"verified_sha256_text"}
	if got := Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields() = %q, want %q", got, want)
	}
}

// otherSum is a sha256_text other than textSum.
const otherSum = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"

// bindingStates are the seven pairings of verified_on (V),
// verified_sha256_text (H) and sha256_text (T) (ADR 0018), S2 and S3 also
// with T absent: each a meta.yaml Parse reads and Marshal writes, whatever
// the writer's rule makes of it.
func bindingStates() []struct {
	name string
	m    Meta
} {
	with := func(v *NullDate, h, text SHA256) Meta {
		m := full()
		m.VerifiedOn, m.VerifiedSHA256Text, m.SHA256Text = v, h, text
		return m
	}
	date := &NullDate{Date: "2026-11-26", Valid: true}
	return []struct {
		name string
		m    Meta
	}{
		{"S1 a date bound to sha256_text", with(date, textSum, textSum)},
		{"S2 a date with no hash", with(date, "", textSum)},
		{"S2 a date with no hash, sha256_text absent", with(date, "", "")},
		{"S3 a date bound to another sha256_text", with(date, otherSum, textSum)},
		{"S3 a date bound to a hash, sha256_text absent", with(date, textSum, "")},
		{"S4 null, no hash", with(&NullDate{}, "", textSum)},
		{"S5 null beside a hash", with(&NullDate{}, textSum, textSum)},
		{"S6 absent beside a hash", with(nil, textSum, textSum)},
		{"S7 absent, no hash", with(nil, "", textSum)},
	}
}

// TestParseAcceptsEveryBindingState: Parse reads each pairing of
// verified_on and verified_sha256_text, and Marshal writes it back byte for
// byte, so no pairing stops a command that reads a meta.yaml before the
// write that repairs it (ADR 0018).
func TestParseAcceptsEveryBindingState(t *testing.T) {
	for _, tc := range bindingStates() {
		b, err := Marshal(tc.m)
		if err != nil {
			t.Fatalf("%s: Marshal: %v", tc.name, err)
		}
		if h := tc.m.VerifiedSHA256Text; h != "" && !strings.HasSuffix(string(b), "verified_sha256_text: \""+string(h)+"\"\n") {
			t.Errorf("%s: verified_sha256_text isn't the last line:\n%s", tc.name, b)
		}
		m, err := Parse(b)
		if err != nil || !reflect.DeepEqual(m, tc.m) {
			t.Errorf("%s: Parse: %+v, %v; want %+v", tc.name, m, err, tc.m)
			continue
		}
		if again, err := Marshal(m); err != nil || string(again) != string(b) {
			t.Errorf("%s: Marshal again: %v\n%s\nwant\n%s", tc.name, err, again, b)
		}
	}
}

// TestBinding (ADR 0018): Dated is a verified_on date; Verified a date
// bound to a present sha256_text, verified_sha256_text equal to it (S1; no
// hash beside no sha256_text binds nothing); Binding an error for a date
// not so bound (S2, S3) and nil for every other state, a hash beside no
// date included (the owner's Q8); Unbind sets a date or null to null,
// leaves an absent verified_on absent, and removes the hash.
func TestBinding(t *testing.T) {
	want := map[string]struct {
		dated, verified bool
		binding         string // the error's text, "" for nil
	}{
		"S1 a date bound to sha256_text": {true, true, ""},
		"S2 a date with no hash": {true, false,
			`verified_on "2026-11-26" has no verified_sha256_text, so it names no text a fetch --verify match checked`},
		"S2 a date with no hash, sha256_text absent": {true, false,
			`verified_on "2026-11-26" has no verified_sha256_text, so it names no text a fetch --verify match checked`},
		"S3 a date bound to another sha256_text": {true, false,
			`verified_on "2026-11-26" is bound to verified_sha256_text "` + otherSum + `", not to sha256_text "` + textSum + `"`},
		"S3 a date bound to a hash, sha256_text absent": {true, false,
			`verified_on "2026-11-26" is bound to verified_sha256_text "` + textSum + `", not to sha256_text ""`},
		"S4 null, no hash":        {false, false, ""},
		"S5 null beside a hash":   {false, false, ""},
		"S6 absent beside a hash": {false, false, ""},
		"S7 absent, no hash":      {false, false, ""},
	}
	for _, tc := range bindingStates() {
		w := want[tc.name]
		var got string
		if err := tc.m.Binding(); err != nil {
			got = err.Error()
		}
		if tc.m.Dated() != w.dated || tc.m.Verified() != w.verified || got != w.binding {
			t.Errorf("%s: Dated %t, Verified %t, Binding %q; want %t, %t, %q", tc.name, tc.m.Dated(), tc.m.Verified(), got, w.dated, w.verified, w.binding)
		}
		m := tc.m
		m.Unbind()
		wantV := &NullDate{}
		if tc.m.VerifiedOn == nil {
			wantV = nil
		}
		if !reflect.DeepEqual(m.VerifiedOn, wantV) || m.VerifiedSHA256Text != "" || m.SHA256Text != tc.m.SHA256Text {
			t.Errorf("%s: Unbind: verified_on %+v, verified_sha256_text %q, sha256_text %q; want %+v, none, %q",
				tc.name, m.VerifiedOn, m.VerifiedSHA256Text, m.SHA256Text, wantV, tc.m.SHA256Text)
		}
		if m.Binding() != nil || m.Verified() {
			t.Errorf("%s: unbound, Binding %v, Verified %t; want nil and false", tc.name, m.Binding(), m.Verified())
		}
	}
}
