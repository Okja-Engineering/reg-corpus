// Tests for verify.log's reader and writers (ADR 0021, decision 10): the
// grammar, the sample line and its state, each problem P01 to P09, and the
// round trip of LogLine.Format and Sample.Format through ParseLog.
package registry_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// sortedIDs returns RX-41-LOG-01 to RX-41-LOG-n, ascending by the sha256 of
// the ID string, as a blind sample lists them.
func sortedIDs(n int) []registry.ID {
	var ids []registry.ID
	for i := 1; i <= n; i++ {
		ids = append(ids, registry.ID(fmt.Sprintf("RX-41-LOG-%02d", i)))
	}
	slices.SortFunc(ids, func(a, b registry.ID) int { return strings.Compare(idHash(a), idHash(b)) })
	return ids
}

func idHash(id registry.ID) string {
	h := sha256.Sum256([]byte(id))
	return hex.EncodeToString(h[:])
}

func join(ids []registry.ID) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = string(id)
	}
	return strings.Join(s, ", ")
}

var h1 = string(hash('1'))

func review(id registry.ID, sha string) string {
	return string(id) + ", 1, " + sha + ", Test Person, 2026-12-01, proposal_review\n"
}

func blind(id registry.ID, sha, verdict string) string {
	return string(id) + ", 1, " + sha + ", Test Person, 2026-12-01, blind_rederive, " + verdict + "\n"
}

func TestParseLogGoldens(t *testing.T) {
	ids := sortedIDs(3)
	sample := "blind_sample, Test Person, 2026-12-01, 25, " + join(ids) + "\n"
	for _, tc := range []struct {
		name string
		src  string
		want registry.Log
	}{
		{"empty", "", registry.Log{State: registry.SampleNone}},
		{"one review line", review("RX-41-TEST-01", h1), registry.Log{State: registry.SampleNone, Lines: []registry.LogLine{
			{Line: 1, ID: "RX-41-TEST-01", Rev: 1, SHA256: meta.SHA256(h1), By: "Test Person", On: "2026-12-01",
				Method: registry.MethodProposalReview},
		}}},
		{"no final line feed, extra spaces", "RX-41-TEST-01 ,1,  " + h1 + " ,Test Person,2026-12-01,  proposal_review",
			registry.Log{State: registry.SampleNone, Lines: []registry.LogLine{
				{Line: 1, ID: "RX-41-TEST-01", Rev: 1, SHA256: meta.SHA256(h1), By: "Test Person", On: "2026-12-01",
					Method: registry.MethodProposalReview},
			}}},
		{"a rejected proposal's review line", review("RX-41-TEST-01", ""), registry.Log{State: registry.SampleNone,
			Lines: []registry.LogLine{{Line: 1, ID: "RX-41-TEST-01", Rev: 1, By: "Test Person", On: "2026-12-01",
				Method: registry.MethodProposalReview}}}},
		{"a sample and its blind lines", review("RX-41-TEST-01", h1) + sample + blind(ids[0], h1, "agree") +
			blind(ids[1], "", "disagree") + blind(ids[2], h1, "not_blind") + review(ids[0], h1),
			registry.Log{State: registry.SampleOK,
				Sample: &registry.Sample{Line: 2, By: "Test Person", On: "2026-12-01", SetSize: 25, IDs: ids},
				Lines: []registry.LogLine{
					{Line: 1, ID: "RX-41-TEST-01", Rev: 1, SHA256: meta.SHA256(h1), By: "Test Person", On: "2026-12-01",
						Method: registry.MethodProposalReview},
					{Line: 3, ID: ids[0], Rev: 1, SHA256: meta.SHA256(h1), By: "Test Person", On: "2026-12-01",
						Method: registry.MethodBlindRederive, Verdict: registry.VerdictAgree},
					{Line: 4, ID: ids[1], Rev: 1, By: "Test Person", On: "2026-12-01",
						Method: registry.MethodBlindRederive, Verdict: registry.VerdictDisagree},
					{Line: 5, ID: ids[2], Rev: 1, SHA256: meta.SHA256(h1), By: "Test Person", On: "2026-12-01",
						Method: registry.MethodBlindRederive, Verdict: registry.VerdictNotBlind},
					{Line: 6, ID: ids[0], Rev: 1, SHA256: meta.SHA256(h1), By: "Test Person", On: "2026-12-01",
						Method: registry.MethodProposalReview},
				}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := registry.ParseLog([]byte(tc.src))
			if err != nil {
				t.Fatalf("ParseLog: %v", err)
			}
			if !reflect.DeepEqual(*got, tc.want) {
				t.Errorf("ParseLog =\n%+v\nwant\n%+v", *got, tc.want)
			}
		})
	}
}

// logProblem is one expected problem: its line and code.
type logProblem struct {
	line int
	code string
}

func logProblems(t *testing.T, err error) []logProblem {
	t.Helper()
	if err == nil {
		return nil
	}
	var out []logProblem
	for _, p := range schemaProblems(t, err) {
		if p.Path != "" || p.Column != 0 {
			t.Errorf("problem %+v has a path or column", p)
		}
		out = append(out, logProblem{p.Line, codeOf(t, p.Msg)})
	}
	return out
}

// codeOf is the code of the table entry whose message is msg.
func codeOf(t *testing.T, msg string) string {
	t.Helper()
	for _, p := range registry.Issues() {
		if p.Msg == msg {
			return p.Code
		}
	}
	t.Fatalf("no table entry says %q", msg)
	return ""
}

func TestParseLogRefuses(t *testing.T) {
	ids := sortedIDs(3)
	sample := func(n string, ids ...registry.ID) string {
		return "blind_sample, Test Person, 2026-12-01, " + n + ", " + join(ids) + "\n"
	}
	good := sample("25", ids...)
	r1 := review("RX-41-TEST-01", h1)
	type row struct {
		name  string
		src   string
		want  []logProblem
		state registry.SampleState
	}
	rows := []row{
		{"five fields", "RX-41-TEST-01, 1, " + h1 + ", Test Person, 2026-12-01\n", []logProblem{{1, "P01"}}, registry.SampleNone},
		{"eight fields", strings.TrimSuffix(blind("RX-41-TEST-01", h1, "agree"), "\n") + ", x\n", []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a blank by", "RX-41-TEST-01, 1, " + h1 + ", , 2026-12-01, proposal_review\n", []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a rev of 0", strings.Replace(r1, ", 1,", ", 0,", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a rev of 01", strings.Replace(r1, ", 1,", ", 01,", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a bad ID", strings.Replace(r1, "RX-41-TEST-01", "rx-41-test-01", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a bad sha256", strings.Replace(r1, h1, strings.ToUpper(h1), 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a bad date", strings.Replace(r1, "2026-12-01", "2026-13-01", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a bad method", strings.Replace(r1, "proposal_review", "review", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a verdict on proposal_review", strings.TrimSuffix(r1, "\n") + ", agree\n", []logProblem{{1, "P01"}}, registry.SampleNone},
		{"no verdict on blind_rederive", strings.Replace(r1, "proposal_review", "blind_rederive", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a bad verdict", blind("RX-41-TEST-01", h1, "maybe"), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a blank line mid-file", r1 + "\n" + r1, []logProblem{{2, "P01"}}, registry.SampleNone},
		{"two final line feeds", r1 + "\n", []logProblem{{2, "P01"}}, registry.SampleNone},
		{"CRLF", strings.Replace(r1, "\n", "\r\n", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a control character", strings.Replace(r1, "Test Person", "Test\x07Person", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a by with a comma", strings.Replace(r1, "Test Person", "Person, Test", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"a by the name rule refuses", strings.Replace(r1, "Test Person", "Test  Person", 1), []logProblem{{1, "P01"}}, registry.SampleNone},
		{"two sample lines", good + sample("25", ids...), []logProblem{{2, "P02"}}, registry.SampleOK},
		{"no sample line, a blind line", blind(ids[0], h1, "agree"), []logProblem{{1, "P03"}}, registry.SampleNone},
		{"a blind line before the sample line", blind(ids[0], h1, "agree") + good, []logProblem{{1, "P03"}}, registry.SampleOK},
		{"a blind line for an ID not in the sample", good + blind("RX-41-TEST-99", h1, "agree"), []logProblem{{2, "P04"}}, registry.SampleOK},
		{"sample IDs repeated", sample("25", ids[0], ids[0], ids[1]), []logProblem{{1, "P05"}}, registry.SampleOK},
		{"sample IDs out of hash order", sample("25", ids[1], ids[0], ids[2]), []logProblem{{1, "P06"}}, registry.SampleOK},
		{"not ceil(N/10) IDs", sample("31", ids...), []logProblem{{1, "P07"}}, registry.SampleOK},
		{"a sample ID reviewed before the sample line", review(ids[1], h1) + good, []logProblem{{1, "P09"}}, registry.SampleOK},
		{"a sample ID reviewed after the sample line", good + review(ids[1], h1) + blind(ids[1], h1, "agree"), []logProblem{{2, "P09"}}, registry.SampleOK},
	}
	for _, bad := range []struct{ name, line string }{
		{"N of 0", "blind_sample, Test Person, 2026-12-01, 0, " + join(ids) + "\n"},
		{"N of 07", "blind_sample, Test Person, 2026-12-01, 07, " + join(ids) + "\n"},
		{"N of x", "blind_sample, Test Person, 2026-12-01, x, " + join(ids) + "\n"},
		{"N of -1", "blind_sample, Test Person, 2026-12-01, -1, " + join(ids) + "\n"},
		{"N that overflows", "blind_sample, Test Person, 2026-12-01, 99999999999999999999, " + join(ids) + "\n"},
		{"no ID", "blind_sample, Test Person, 2026-12-01, 25\n"},
		{"a blank by", "blind_sample, , 2026-12-01, 25, " + join(ids) + "\n"},
		{"a bad date", "blind_sample, Test Person, 2026-02-30, 25, " + join(ids) + "\n"},
		{"a field that isn't an ID", "blind_sample, Test Person, 2026-12-01, 25, " + join(ids[:2]) + ", junk\n"},
		// A control character anywhere in it still makes it the sample line.
		{"a TAB in the by", "blind_sample, Test\tPerson, 2026-12-01, 25, " + join(ids) + "\n"},
		{"a TAB after the last ID", "blind_sample, Test Person, 2026-12-01, 25, " + join(ids) + "\t\n"},
		{"a CR before the LF", "blind_sample, Test Person, 2026-12-01, 25, " + join(ids) + "\r\n"},
		{"a BEL in the date field", "blind_sample, Test Person, 2026-12-01\x07, 25, " + join(ids) + "\n"},
	} {
		// A malformed first sample line: P08, no sample taken; a later sample
		// line is still P02; the rules that need a sample are skipped.
		rows = append(rows, row{"a malformed sample line: " + bad.name,
			bad.line + good + blind("RX-41-TEST-99", h1, "agree") + review(ids[0], h1),
			[]logProblem{{1, "P08"}, {2, "P02"}}, registry.SampleMalformed})
	}
	for _, tc := range rows {
		t.Run(tc.name, func(t *testing.T) {
			log, err := registry.ParseLog([]byte(tc.src))
			if log == nil {
				t.Fatal("no log")
			}
			if got := logProblems(t, err); !slices.Equal(got, tc.want) {
				t.Errorf("problems %v, want %v\n%s", got, tc.want, tc.src)
			}
			if log.State != tc.state || (log.State == registry.SampleOK) != (log.Sample != nil) {
				t.Errorf("state %v, sample %v; want state %v", log.State, log.Sample, tc.state)
			}
		})
	}
	t.Run("a rejected review line is no problem", func(t *testing.T) {
		if _, err := registry.ParseLog([]byte(review("RX-41-TEST-01", ""))); err != nil {
			t.Errorf("ParseLog: %v", err)
		}
	})
}

func TestFormat(t *testing.T) {
	ids := sortedIDs(3)
	line := registry.LogLine{ID: "RX-41-TEST-01", Rev: 2, SHA256: meta.SHA256(h1), By: "Zoë O'Neil", On: "2026-12-01",
		Method: registry.MethodBlindRederive, Verdict: registry.VerdictDisagree}
	if s, err := line.Format(); err != nil || s != "RX-41-TEST-01, 2, "+h1+", Zoë O'Neil, 2026-12-01, blind_rederive, disagree" {
		t.Errorf("Format = %q, %v", s, err)
	}
	rejected := registry.LogLine{ID: "RX-41-TEST-01", Rev: 1, By: "Test Person", On: "2026-12-01", Method: registry.MethodProposalReview}
	if s, err := rejected.Format(); err != nil || s != "RX-41-TEST-01, 1, , Test Person, 2026-12-01, proposal_review" {
		t.Errorf("Format = %q, %v", s, err)
	}
	s := registry.Sample{By: "Test Person", On: "2026-12-01", SetSize: 25, IDs: ids}
	if got, err := s.Format(); err != nil || got != "blind_sample, Test Person, 2026-12-01, 25, "+join(ids) {
		t.Errorf("Sample.Format = %q, %v", got, err)
	}
	for name, bad := range map[string]registry.LogLine{
		"a by with a comma":            {ID: "RX-41-TEST-01", Rev: 1, By: "Person, Test", On: "2026-12-01", Method: registry.MethodProposalReview},
		"a verdict on proposal_review": {ID: "RX-41-TEST-01", Rev: 1, By: "Test Person", On: "2026-12-01", Method: registry.MethodProposalReview, Verdict: registry.VerdictAgree},
		"no verdict on blind_rederive": {ID: "RX-41-TEST-01", Rev: 1, By: "Test Person", On: "2026-12-01", Method: registry.MethodBlindRederive},
		"no method":                    {ID: "RX-41-TEST-01", Rev: 1, By: "Test Person", On: "2026-12-01"},
		"rev 0":                        {ID: "RX-41-TEST-01", By: "Test Person", On: "2026-12-01", Method: registry.MethodProposalReview},
		"a bad ID":                     {ID: "RX-1", Rev: 1, By: "Test Person", On: "2026-12-01", Method: registry.MethodProposalReview},
		"a bad sha256":                 {ID: "RX-41-TEST-01", Rev: 1, SHA256: "x", By: "Test Person", On: "2026-12-01", Method: registry.MethodProposalReview},
		"a bad date":                   {ID: "RX-41-TEST-01", Rev: 1, By: "Test Person", On: "2026-02-30", Method: registry.MethodProposalReview},
	} {
		if s, err := bad.Format(); err == nil {
			t.Errorf("%s: Format = %q", name, s)
		}
	}
	for name, bad := range map[string]registry.Sample{
		"too few IDs":       {By: "Test Person", On: "2026-12-01", SetSize: 25, IDs: ids[:2]},
		"no IDs":            {By: "Test Person", On: "2026-12-01", SetSize: 25},
		"IDs out of order":  {By: "Test Person", On: "2026-12-01", SetSize: 25, IDs: []registry.ID{ids[1], ids[0], ids[2]}},
		"an ID twice":       {By: "Test Person", On: "2026-12-01", SetSize: 25, IDs: []registry.ID{ids[0], ids[0], ids[1]}},
		"a set size of 0":   {By: "Test Person", On: "2026-12-01", IDs: ids[:1]},
		"a bad by":          {By: "Test,Person", On: "2026-12-01", SetSize: 25, IDs: ids},
		"a bad date":        {By: "Test Person", On: "x", SetSize: 25, IDs: ids},
		"a bad ID":          {By: "Test Person", On: "2026-12-01", SetSize: 5, IDs: []registry.ID{"junk"}},
		"a negative set":    {By: "Test Person", On: "2026-12-01", SetSize: -5, IDs: ids[:1]},
		"a malformed by ID": {By: "", On: "2026-12-01", SetSize: 25, IDs: ids},
	} {
		if s, err := bad.Format(); err == nil {
			t.Errorf("%s: Format = %q", name, s)
		}
	}
}

// logRoundTrip holds every line of a log ParseLog accepts equal after
// formatting and reading back, and Sample likewise unless parsing it found a
// problem on the sample's line (P05 to P07), which Format refuses too.
func logRoundTrip(t *testing.T, log *registry.Log, perr error) {
	t.Helper()
	for _, l := range log.Lines {
		s, err := l.Format()
		if err != nil {
			t.Fatalf("Format(%+v): %v", l, err)
		}
		back, err := registry.ParseLog([]byte(s + "\n"))
		if err != nil && l.Method != registry.MethodBlindRederive {
			t.Fatalf("ParseLog(%q): %v", s, err)
		}
		l.Line = 1
		if len(back.Lines) != 1 || !reflect.DeepEqual(back.Lines[0], l) {
			t.Fatalf("round trip of %q: %+v, want %+v", s, back.Lines, l)
		}
	}
	if log.Sample != nil {
		s, err := log.Sample.Format()
		if se, ok := perr.(*registry.SchemaError); ok && slices.ContainsFunc(se.Problems,
			func(p registry.Problem) bool { return p.Line == log.Sample.Line }) {
			if err == nil {
				t.Fatalf("Sample.Format(%+v) = %q, though ParseLog refused its line", log.Sample, s)
			}
			return
		}
		if err != nil {
			t.Fatalf("Sample.Format(%+v): %v", log.Sample, err)
		}
		back, err := registry.ParseLog([]byte(s))
		want := *log.Sample
		want.Line = 1
		if err != nil || back.Sample == nil || !reflect.DeepEqual(*back.Sample, want) {
			t.Fatalf("round trip of %q: %+v, %v; want %+v", s, back.Sample, err, want)
		}
	}
}

func logSeeds() []string {
	ids := sortedIDs(3)
	sample := "blind_sample, Test Person, 2026-12-01, 25, " + join(ids) + "\n"
	return []string{
		"",
		review("RX-41-TEST-01", h1),
		review("RX-41-TEST-01", "") + review("RX-41-TEST-02", h1),
		review("RX-41-TEST-01", h1) + sample + blind(ids[0], h1, "agree") + blind(ids[1], "", "disagree") +
			blind(ids[2], h1, "not_blind"),
		sample + sample,
		blind(ids[0], h1, "agree"),
		"blind_sample, Test Person, 2026-12-01, 0, RX-41-TEST-01\n",
		"x\n\n",
	}
}

func TestFormatRoundTrip(t *testing.T) {
	for _, src := range logSeeds() {
		log, err := registry.ParseLog([]byte(src))
		logRoundTrip(t, log, err)
	}
}

// FuzzParseLog: ParseLog never panics, returns a log with an error or
// without, its state and sample agree, every problem has a line and a code,
// and everything it read formats and reads back equal.
func FuzzParseLog(f *testing.F) {
	for _, s := range logSeeds() {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		log, err := registry.ParseLog(data)
		if log == nil {
			t.Fatal("no log")
		}
		if (log.State == registry.SampleOK) != (log.Sample != nil) {
			t.Fatalf("state %v, sample %v", log.State, log.Sample)
		}
		if err != nil {
			for _, p := range schemaProblems(t, err) {
				if p.Line < 1 {
					t.Fatalf("problem %+v has no line", p)
				}
			}
		}
		logRoundTrip(t, log, err)
	})
}
