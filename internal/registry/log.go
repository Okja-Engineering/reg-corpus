package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// registry/verify.log (spec R2a; stage 03; ADR 0021, decision 10): one line
// a verification, written by `regcorpus verify` only, read by C6 and by
// --complete's blind-sample report. ParseLog is the one reader; LogLine's
// and Sample's Format the one writer, and each refuses what ParseLog does.

// The log's messages, each with its code. A problem is at a line, never a
// field, and repeats nothing from it.
var (
	msgLogLine     = problem("P01", "not a verification line (ID, rev, sha256, by, on, method[, verdict]; the sha256 empty only on a rejected proposal's line, of either method)")
	msgSecondSamp  = problem("P02", "a second blind_sample line")
	msgNoSample    = problem("P03", "a blind_rederive line with no blind_sample line before it")
	msgNotSampled  = problem("P04", "a blind_rederive line for an ID the blind sample doesn't list")
	msgSampleTwice = problem("P05", "the blind sample lists an ID twice")
	msgSampleOrder = problem("P06", "the blind sample's IDs are not ascending by sha256")
	msgSampleSize  = problem("P07", "the blind sample doesn't list ceil(N/10) IDs")
	msgSampleLine  = problem("P08", "not a blind_sample line (blind_sample, by, on, N, ID, …, N from 1 with no leading zero); no sample is taken")
	msgSampleFirst = problem("P09", "a blind-sample ID whose first line isn't its blind_rederive line")
)

// Verdict is a blind re-derivation's outcome: agree or disagree with the
// proposal, or not_blind, a re-derivation the person saw the proposal
// before making, which the blind rate counts apart (ADR 0021, decision
// 13). The zero value is a proposal_review line's: none.
type Verdict struct{ verdict string }

// The verdicts.
var (
	VerdictAgree    = Verdict{"agree"}
	VerdictDisagree = Verdict{"disagree"}
	VerdictNotBlind = Verdict{"not_blind"}
)

var verdicts = []Verdict{VerdictAgree, VerdictDisagree, VerdictNotBlind}

// String returns the log's word, or "" for none.
func (v Verdict) String() string { return v.verdict }

// LogLine is one verification line: `ID, rev, sha256, by, on,
// proposal_review` or `ID, rev, sha256, by, on, blind_rederive, verdict`.
// SHA256 is "" on a rejected proposal's line, of either method: the
// proposal the person refused, which no record file holds.
type LogLine struct {
	Line    int // 1-based, in the file it was read from; 0 for one built in Go
	ID      ID
	Rev     int
	SHA256  meta.SHA256
	By      string
	On      meta.Date
	Method  Method
	Verdict Verdict
}

// Sample is the blind sample's line, `blind_sample, by, on, N, ID, …`: the
// IDs drawn from a set of N proposals, ceil(N/10) of them, each once,
// ascending by the sha256 of the ID (stage 03).
type Sample struct {
	Line    int // as LogLine's
	By      string
	On      meta.Date
	SetSize int
	IDs     []ID
}

// SampleState is what the log's first blind_sample line is: none, a
// sample, or a line that isn't one, so no sample is taken.
type SampleState int

const (
	SampleNone SampleState = iota
	SampleOK
	SampleMalformed
)

// Log is verify.log as read: its sample's state, the sample when it is
// SampleOK, and every verification line of the grammar, in file order.
type Log struct {
	State  SampleState
	Sample *Sample
	Lines  []LogLine
}

var setSizeForm = regexp.MustCompile(`^[1-9][0-9]*$`)

// ParseLog reads verify.log's bytes. Lines end in LF, the last one
// optionally; fields are split on commas and trimmed of spaces. It always
// returns a Log, holding every line of the grammar and the first sample
// line when it is one; with it, a *SchemaError listing every problem, each
// at its line (P01 to P09), or nil.
//
// A line that isn't of the grammar (a blank line mid-file, a CR, a control
// character, a field of the wrong form, a name the name rule refuses) is
// P01, unless its first field is blind_sample. The sample line is the first
// line whose first field is blind_sample, whatever else it holds, so a
// later one is never promoted in its place: malformed (a control character
// included), it is P08, no sample is taken, and the rules that need one (P03 to P07, P09)
// are skipped; a later sample line is always P02. With no sample line,
// every blind_rederive line is P03; with one, a blind_rederive line before
// it is P03, and after it, one for an ID it doesn't list P04. The sample
// line is P05, P06 and P07 when it lists an ID twice, out of order, or
// other than ceil(N/10) IDs; and each sample ID's first line in the file,
// wherever it is, must be its blind_rederive line (P09, at that line).
func ParseLog(data []byte) (*Log, error) {
	log := &Log{}
	var ps []Problem
	add := func(line int, msg issue) { ps = append(ps, msg.at("", line, 0)) }
	lines := strings.Split(string(data), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i, text := range lines {
		n := i + 1
		fields := strings.Split(text, ",")
		for j := range fields {
			fields[j] = strings.Trim(fields[j], " ")
		}
		control := strings.ContainsFunc(text, isControl)
		if fields[0] == "blind_sample" {
			if log.State != SampleNone {
				add(n, msgSecondSamp)
				continue
			}
			s, ok := parseSample(fields)
			if !ok || control {
				log.State = SampleMalformed
				add(n, msgSampleLine)
				continue
			}
			s.Line = n
			log.State, log.Sample = SampleOK, s
			continue
		}
		l, ok := parseLogLine(fields)
		if !ok || control {
			add(n, msgLogLine)
			continue
		}
		l.Line = n
		log.Lines = append(log.Lines, l)
	}
	switch s := log.Sample; log.State {
	case SampleNone:
		for _, l := range log.Lines {
			if l.Method == MethodBlindRederive {
				add(l.Line, msgNoSample)
			}
		}
	case SampleOK:
		for _, msg := range s.problems() {
			add(s.Line, msg)
		}
		first := map[ID]bool{}
		for _, l := range log.Lines {
			listed := slices.Contains(s.IDs, l.ID)
			if listed && !first[l.ID] {
				first[l.ID] = true
				if l.Method != MethodBlindRederive {
					add(l.Line, msgSampleFirst)
				}
			}
			switch {
			case l.Method != MethodBlindRederive:
			case l.Line < s.Line:
				add(l.Line, msgNoSample)
			case !listed:
				add(l.Line, msgNotSampled)
			}
		}
	}
	return log, schemaError(ps)
}

// isControl reports a C0 or C1 control character or DEL: never in a line
// of the log, which carries no tab and no CR.
func isControl(r rune) bool { return r < 0x20 || 0x7f <= r && r < 0xa0 }

// parseLogLine reads a verification line's trimmed fields.
func parseLogLine(f []string) (LogLine, bool) {
	if len(f) != 6 && len(f) != 7 {
		return LogLine{}, false
	}
	rev, ok := parseRev(f[1])
	method, mok := methods.parse(f[5])
	l := LogLine{ID: ID(f[0]), Rev: rev, SHA256: meta.SHA256(f[2]), By: f[3], On: meta.Date(f[4]), Method: method}
	if len(f) == 7 {
		l.Verdict = Verdict{f[6]}
	}
	if !ok || !mok || l.check() != nil {
		return LogLine{}, false
	}
	return l, true
}

// check is the grammar of a verification line, for ParseLog and Format.
func (l LogLine) check() error {
	verdict := l.Verdict != Verdict{}
	switch {
	case !idForm.MatchString(string(l.ID)):
		return errors.New("registry: log line: " + msgID.msg)
	case l.Rev < 1:
		return errors.New("registry: log line: " + msgInt.msg)
	case l.SHA256 != "" && !validSHA256(l.SHA256):
		return errors.New("registry: log line: " + msgSHA256.msg)
	case !ValidName(l.By):
		return errors.New("registry: log line: " + msgName.msg)
	case !validDate(l.On):
		return errors.New("registry: log line: " + msgDate.msg)
	case !methods.has(l.Method):
		return errors.New("registry: log line: " + methods.msg().msg)
	case (l.Method == MethodBlindRederive) != verdict:
		return errors.New("registry: log line: a verdict only and always on blind_rederive")
	case verdict && !slices.Contains(verdicts, l.Verdict):
		return errors.New("registry: log line: not one of agree, disagree, not_blind")
	}
	return nil
}

// Format returns l as verify.log's line, without its line feed, or an error
// when ParseLog would refuse it.
func (l LogLine) Format() (string, error) {
	if err := l.check(); err != nil {
		return "", err
	}
	s := string(l.ID) + ", " + strconv.Itoa(l.Rev) + ", " + string(l.SHA256) + ", " + l.By + ", " + string(l.On) + ", " + l.Method.String()
	if l.Verdict != (Verdict{}) {
		s += ", " + l.Verdict.String()
	}
	return s, nil
}

// parseSample reads a sample line's trimmed fields, or reports it is none
// (P08): its by, on and N of their forms, and one or more IDs.
func parseSample(f []string) (*Sample, bool) {
	if len(f) < 5 || !ValidName(f[1]) || !validDate(meta.Date(f[2])) || !setSizeForm.MatchString(f[3]) {
		return nil, false
	}
	n, err := strconv.Atoi(f[3])
	if err != nil {
		return nil, false
	}
	s := &Sample{By: f[1], On: meta.Date(f[2]), SetSize: n}
	for _, id := range f[4:] {
		if !idForm.MatchString(id) {
			return nil, false
		}
		s.IDs = append(s.IDs, ID(id))
	}
	return s, true
}

// problems is what is wrong with a sample of the grammar: an ID twice
// (P05), IDs not ascending by sha256 (P06), other than ceil(N/10) IDs
// (P07). Each adjacent pair is compared non-strictly, so a repeat is P05
// only.
func (s Sample) problems() []issue {
	var out []issue
	seen := map[ID]bool{}
	twice, order := false, false
	for i, id := range s.IDs {
		twice = twice || seen[id]
		seen[id] = true
		if i > 0 && idSHA256(s.IDs[i-1]) > idSHA256(id) {
			order = true
		}
	}
	if twice {
		out = append(out, msgSampleTwice)
	}
	if order {
		out = append(out, msgSampleOrder)
	}
	want := s.SetSize / 10
	if s.SetSize%10 != 0 {
		want++
	}
	if len(s.IDs) != want {
		out = append(out, msgSampleSize)
	}
	return out
}

// idSHA256 is the sha256 of an ID's string, in lowercase hex, which orders
// the blind sample (stage 03).
func idSHA256(id ID) string {
	h := sha256.Sum256([]byte(id))
	return hex.EncodeToString(h[:])
}

// Format returns s as verify.log's sample line, without its line feed, or
// an error when ParseLog would refuse it or find a problem on it (P05 to
// P07).
func (s Sample) Format() (string, error) {
	f := []string{"blind_sample", s.By, string(s.On), strconv.Itoa(s.SetSize)}
	for _, id := range s.IDs {
		f = append(f, string(id))
	}
	if _, ok := parseSample(f); !ok || s.SetSize < 1 {
		return "", errors.New("registry: " + msgSampleLine.msg)
	}
	if ps := s.problems(); len(ps) > 0 {
		return "", errors.New("registry: " + ps[0].msg)
	}
	return strings.Join(f, ", "), nil
}
