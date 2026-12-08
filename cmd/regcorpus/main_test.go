// Tests for the regcorpus command line (decision 6: CLI only; R5: the gate
// needs a binary): dispatch, help, usage errors, stdout vs stderr, and the
// exit codes 0/1/2 as a built binary returns them.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/ecfr"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/verify"
)

const usageLine = "usage: regcorpus <command> [flags]"

// files returns stdin (a regular file: not a terminal) and stdout and stderr
// files whose contents read() returns.
func files(t *testing.T) (in, out, errf *os.File) {
	t.Helper()
	dir := t.TempDir()
	open := func(name string) *os.File {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	return open("in"), open("out"), open("err")
}

func read(t *testing.T, f *os.File) string {
	t.Helper()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// corpus returns a corpus root holding this checkout's L0 (sources/, which
// holds only committed files); with unlogged it holds the gate fixture, a
// record C6 passes but for its verify.log line.
func corpus(t *testing.T, unlogged bool) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "sources"), os.DirFS(filepath.Join("..", "..", "sources"))); err != nil {
		t.Fatal(err)
	}
	fs := map[string]string{
		"go.mod":                            "module github.com/okja-engineering/reg-corpus\n",
		"stages/01-fetch-parse/CONTRACT.md": "x\n",
	}
	if unlogged {
		b, err := os.ReadFile(filepath.Join("..", "..", "internal", "check", "testdata", "gate", "RX-41-TEST-01.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		fs["registry/records/RX-41-TEST-01.yaml"] = string(b)
	}
	for p, body := range fs {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// TestUsageGivesEveryCommandsExitCodes: AGENTS.md says `regcorpus help` and
// each command's -h give the exit codes, so help names where every
// command's are, "regcorpus <command> -h" for each command run dispatches
// with the sinks, and states verify's, which has no -h of its own (R10).
func TestUsageGivesEveryCommandsExitCodes(t *testing.T) {
	in, out, errf := files(t)
	run([]string{"help"}, in, out, errf)
	u := read(t, out)
	flat := strings.Join(strings.Fields(u), " ")
	wants := []string{
		"show their flags and their exit codes, which are the authority.",
		"verify exits 2 without an interactive terminal and 1 until it is built",
		"A missing or unknown command exits 2.",
	}
	for cmd := range commands {
		wants = append(wants, `"regcorpus `+cmd+` -h"`)
	}
	for _, want := range wants {
		if !strings.Contains(flat, want) {
			t.Errorf("usage %q lacks %q", u, want)
		}
	}
}

// TestUsagesListTheSourceTable (PR #13's round 4, item 2): the lists of
// sources in help's, fetch's, meta's and parse's usages are the source
// table's, in its order (internal/ecfr's, which is unexported; an unknown
// section's error gives it). A command whose -h takes <section> or [section
// before its first full stop must be one of those four.
func TestUsagesListTheSourceTable(t *testing.T) {
	output := func(args ...string) string {
		in, out, errf := files(t)
		run(args, in, out, errf)
		return strings.Join(strings.Fields(read(t, out)+" "+read(t, errf)), " ")
	}
	between := func(s, start, end string) (string, bool) {
		_, rest, ok := strings.Cut(s, start)
		list, _, found := strings.Cut(rest, end)
		return list, ok && found
	}
	known, ok := between(output("meta", "set", "nosuch", "version_effective_date", "2026-01-01"), "(known: ", ")")
	if !ok || !strings.Contains(known, ", ") {
		t.Fatalf("an unknown section's error lists the sources as %q", known)
	}
	lists := []struct{ cmd, start, end string }{
		{"help", "eCFR's latest raw XML for ", " under sources/"},
		{"fetch", "Fetches each named section (default: all of ", ")"},
		{"meta", "<section> is ", ". meta.yaml is"},
		{"parse", "<section> is ", "; name at least one"},
	}
	listed := map[string]bool{}
	for _, l := range lists {
		listed[l.cmd] = true
		args := []string{l.cmd, "-h"}
		if l.cmd == "help" {
			args = args[:1]
		}
		list, ok := between(output(args...), l.start, l.end)
		if !ok {
			t.Errorf("%v has no list between %q and %q", args, l.start, l.end)
			continue
		}
		list = strings.Replace(list, " (Supplement I, whole)", "", 1)
		if got := strings.Replace(list, " or ", ", ", 1); got != known {
			t.Errorf("%v lists %q, want the source table's %q", args, got, known)
		}
	}
	for cmd := range commands {
		line, _, _ := strings.Cut(output(cmd, "-h"), ".")
		if (strings.Contains(line, "<section>") || strings.Contains(line, "[section")) && !listed[cmd] {
			t.Errorf("%s -h takes a section but is not checked here", cmd)
		}
	}
}

func TestUsageListsCommandsAndWhatIsNotBuilt(t *testing.T) {
	in, out, errf := files(t)
	run([]string{"help"}, in, out, errf)
	u := read(t, out)
	for _, want := range []string{
		"check --corpus [--complete] [--root DIR] [--tree TREE-ISH]",
		"check --staging [--root DIR] [--tree TREE-ISH]",
		"extract --input <unit>",
		"extract --stage <unit> --attempt <n> --inputs <sha256>[,<sha256>...]",
		"extract --template <anchor> [<anchor> ...]",
		"extract --pending --model <id> [<unit> ...]",
		"extract --total",
		"fetch [--date YYYY-MM-DD | --verify | --latest] [section ...]",
		"--verify: compare each stored section with a fresh fetch and the",
		"--latest: exit 1 when eCFR's latest version of any stored",
		"meta set <section> version_effective_date YYYY-MM-DD",
		`meta set <section> version_fr_citations "<vol> FR <page>" ...`,
		"parse <section> ...",
		"inventory --init",
		"show [--staging] [--json] <ID>[@rev]",
		"text [--json] <anchor>",
		"verify <ID>",
		"not implemented yet (plan step 19)",
	} {
		if !strings.Contains(u, want) {
			t.Errorf("usage %q lacks %q", u, want)
		}
	}
	for _, stale := range []string{"plan step 6", "plan step 7"} {
		if strings.Contains(u, stale) {
			t.Errorf("usage %q still says %s builds what it built", u, stale)
		}
	}
	// The exit summary names fetch's findings, the one exit 1 that writes,
	// and govinfo among what stops a command (worklist round 1, L3), read
	// with its line breaks as spaces.
	flat := strings.Join(strings.Fields(u), " ")
	for _, want := range []string{
		// PR #13's round 1, §7 (F2): what --latest does for
		// supplement-i/41, the doesn't-build exit and the date bound too;
		// round 6, C-R2: a newer removal exits 1 as a section's does, and a
		// request that fails is no information.
		// Round 2 of the ship gate, S4: a section's raw root, as fetch
		// checks a body (ADR 0018).
		"section is newer or older than the stored one, or removed the section (R1b), or a stored section's raw XML isn't one well-formed document with its root element, TYPE and N;",
		"for supplement-i/41, a newer latest version that removed nothing exits 1 when it is dated after the date eCFR is up to date as of; else it is fetched, and exits 1 when its fetched XML doesn't build or its 41() slice has another sha256_text than the stored one, and is information when that slice has the stored one; writing nothing",
		"a finding of fetch --verify or --latest",
		"the one exit 1 that writes is fetch --verify's govinfo mismatch, which writes verified_on: null",
		// ADR 0018, and the ship gate's R7 and R8: the binding in each
		// summary that writes verified_on or meta.yaml.
		"govinfo 2026 edition, and set verified_on, with verified_sha256_text, in its meta.yaml (R1);",
		"set one of these two fields in a stored source's meta.yaml (R1), keeping the rest but a verified_on date not bound to sha256_text, which becomes null, and a verified_sha256_text beside it or beside no date, which is removed; the raw XML must be one well-formed document with the section's root element, TYPE and N, and each citation must be in its <CITA>",
		"in its meta.yaml, offline, from its raw XML (R1, R1a); a new sha256_text sets verified_on, if present, to null, as does a date not bound to it, and a verified_sha256_text beside a date set to null, or beside no date, is removed",
		"which writes verified_on: null and removes verified_sha256_text), 2 anything that",
		"2 anything that stops the command (usage, network, eCFR, govinfo,",
		"an anchor text can't print (no such anchor), or a finding",
		// PR #23's gate, item 7: inventory --init's exit 1 when another
		// writer holds registry/'s lock.
		"registry/ locked by another writer (inventory --init)",
		"an argument that names no source, not the corpus root,",
		// PR #25's gate, B.1: extract's stops have their own code.
		"3 extract's stops: the corpus's or the run's state, which no model call fixes (stages/02-extract/run.sh stops on it;",
		// PR #25's confirm, item 1: a call that failed has its own code.
		"4 extract's refusal of a call that failed (not a success the pinned model answered with structured output; one fixed line, which run.sh shows when a unit fails twice)",
		// Round 2 of PR #11, §4: the stdout claims as they are.
		"or a write to stdout that fails, whatever the command's own code)",
		"regcorpus handles no signal: a reader that closes the pipe before it writes ends it by SIGPIPE (141 in a shell), and a stdout closed with >&- is /dev/null to Go's runtime (exit 0)",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("usage lacks %q", want)
		}
	}
}

func TestDispatch(t *testing.T) {
	for _, tc := range []struct {
		name           string
		args           []string
		code           int
		stdout, stderr string // prefixes; "" means empty
	}{
		{"check clean corpus", []string{"check", "--corpus", "--root", corpus(t, false)}, 0, "C6 ok\n", ""},
		{"check violation", []string{"check", "--corpus", "--root", corpus(t, true)}, 1,
			"C6 registry-state: registry/records/RX-41-TEST-01.yaml: no matching verify.log line", ""},
		{"check not a corpus", []string{"check", "--corpus", "--root", t.TempDir()}, 2, "", "regcorpus check: "},
		{"check help", []string{"check", "-h"}, 0, "usage: regcorpus check", ""},
		{"extract help", []string{"extract", "-h"}, 0, "usage: regcorpus extract --input <unit>\n", ""},
		{"extract no mode", []string{"extract"}, 2, "", "regcorpus extract: name --input, --stage, --template, --pending or --total"},
		{"extract not a corpus", []string{"extract", "--input", "1024-41-a"}, 2, "", "regcorpus extract: . is not a corpus root"},
		{"fetch help", []string{"fetch", "-h"}, 0, "usage: regcorpus fetch", ""},
		{"fetch unknown section", []string{"fetch", "1024.99"}, 2, "", `regcorpus fetch: unknown section "1024.99"`},
		{"meta help", []string{"meta", "-h"}, 0, "usage: regcorpus meta set", ""},
		{"meta unknown section", []string{"meta", "set", "1024.99", "version_effective_date", "2025-07-15"}, 2, "",
			`regcorpus meta: unknown section "1024.99"`},
		{"parse help", []string{"parse", "-h"}, 0, "usage: regcorpus parse", ""},
		{"parse unknown section", []string{"parse", "1024.99"}, 2, "", `regcorpus parse: unknown section "1024.99"`},
		{"inventory help", []string{"inventory", "-h"}, 0, "usage: regcorpus inventory --init\n", ""},
		{"inventory no --init", []string{"inventory"}, 2, "", "regcorpus inventory: no --init"},
		{"inventory not a corpus", []string{"inventory", "--init"}, 2, "", "regcorpus inventory: . is not a corpus root"},
		{"show help", []string{"show", "-h"}, 0, "usage: regcorpus show [--staging] [--json] <ID>[@rev]\n", ""},
		{"show no ID", []string{"show"}, 2, "", "regcorpus show: no ID"},
		{"show not a corpus", []string{"show", "RX-41-TEST-01"}, 2, "", "regcorpus show: . is not a corpus root"},
		{"text help", []string{"text", "-h"}, 0, "usage: regcorpus text [--json] <anchor>\n", ""},
		{"text no anchor", []string{"text"}, 2, "", "regcorpus text: no anchor"},
		{"text not a corpus", []string{"text", "1024-41-b-2-i-B"}, 2, "", "regcorpus text: . is not a corpus root"},
		{"verify without a terminal", []string{"verify", "RX-41-TEST-01"}, 2, "",
			"regcorpus verify requires an interactive terminal (R2a); a person runs it\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, out, errf := files(t)
			code := run(tc.args, in, out, errf)
			stdout, stderr := read(t, out), read(t, errf)
			if code != tc.code || !prefixOrEmpty(stdout, tc.stdout) || !prefixOrEmpty(stderr, tc.stderr) {
				t.Fatalf("exit %d, stdout %q, stderr %q; want %d, %q, %q", code, stdout, stderr, tc.code, tc.stdout, tc.stderr)
			}
		})
	}
}

// rawControl says where s, as a stream holds it, has a character that
// could end a line or move a terminal: a C0 control but LF, which ends a
// line there, DEL, a C1 control, U+2028 or U+2029, or a byte that isn't
// UTF-8. It is "" when s has none.
func rawControl(s string) string {
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 || r < 0x20 && r != '\n' || r == 0x7f || 0x80 <= r && r <= 0x9f || r == 0x2028 || r == 0x2029 {
			return fmt.Sprintf("%q at byte %d", s[i:i+n], i)
		}
		i += n
	}
	return ""
}

// forged is how the line fetch --verify writes on a match starts (since ADR
// 0018 it goes on with ", verified_sha256_text: …"): a payload that put it
// at the start of a line of the saved output would forge the verdict.
const forged = `1024.41: wrote sources/ecfr/title-12/1024.41/meta.yaml: verified_on: "2026-11-25"`

// carried is a payload as a command writes it (raw) and as the stream must
// hold it (escaped).
type carried struct{ raw, escaped string }

var (
	// argPayload, given as an argument, would forge a line (an LF, then
	// forged) and move the terminal (an escape sequence, a line separator,
	// and 0x9b, a byte that isn't UTF-8 and a CSI to a terminal reading C1).
	// The sink writes it escaped.
	argPayload = carried{
		"x\n" + forged + "\x1b[2K\u2028\x9b",
		`x\x0a` + forged + `\x1b[2K\u2028\x9b`,
	}
	// quotedPayload is argPayload as a command quotes it (%q) before the
	// sink, which writes it byte for byte.
	quotedPayload = carried{
		`x\n` + strings.ReplaceAll(forged, `"`, `\"`) + `\x1b[2K\u2028\x9b`,
		`x\n` + strings.ReplaceAll(forged, `"`, `\"`) + `\x1b[2K\u2028\x9b`,
	}
	// namePayload is an XML name holding a line separator and a C1 control,
	// which encoding/xml's message for raw XML that isn't well-formed holds
	// as it is (ADR 0014, round 2). The sink writes it escaped.
	namePayload = carried{"HEAD\u2028\u0085x", `HEAD\u2028\u0085x`}
)

// storedSource returns a maker of corpus roots, each holding 1024.41's
// committed meta.yaml and raw XML (read, never written), the raw XML as
// edit returns it, if edit is given, and sha256_raw its sha256.
func storedSource(t *testing.T, edit func(string) string) func(*testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.FromSlash("../../sources/ecfr/title-12/1024.41"))
	if err != nil {
		t.Fatal(err)
	}
	raws, err := filepath.Glob(filepath.Join(dir, "raw", "*.xml"))
	if err != nil || len(raws) != 1 {
		t.Fatalf("1024.41's raw XML: %q, %v; want one file", raws, err)
	}
	raw, err := os.ReadFile(raws[0])
	if err != nil {
		t.Fatal(err)
	}
	m, err := os.ReadFile(filepath.Join(dir, "meta.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	sum := func(b string) string {
		h := sha256.Sum256([]byte(b))
		return hex.EncodeToString(h[:])
	}
	body := string(raw)
	if edit != nil {
		if body = edit(body); body == string(raw) {
			t.Fatal("the edit changes nothing in 1024.41's raw XML")
		}
	}
	if !strings.Contains(string(m), sum(string(raw))) {
		t.Fatal("1024.41's meta.yaml doesn't hold its raw XML's sha256")
	}
	meta := strings.Replace(string(m), sum(string(raw)), sum(body), 1)
	return func(t *testing.T) string {
		t.Helper()
		root := t.TempDir()
		src := filepath.Join(root, filepath.FromSlash("sources/ecfr/title-12/1024.41"))
		if err := os.MkdirAll(filepath.Join(src, "raw"), 0o755); err != nil {
			t.Fatal(err)
		}
		for name, b := range map[string]string{"meta.yaml": meta, filepath.Join("raw", filepath.Base(raws[0])): body} {
			if err := os.WriteFile(filepath.Join(src, name), []byte(b), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return root
	}
}

// derivedSource returns a maker of corpus roots, each a storedSource(t,
// edit) root beside what regcorpus parse derives from its raw XML: its
// tree.json and text.md, and sha256_text in its meta.yaml, verified_on
// null as parse leaves it (ADR 0018), and supplement-i/41's committed
// files (committedComments), so text prints its anchors.
func derivedSource(t *testing.T, edit func(string) string) func(*testing.T) string {
	t.Helper()
	stored := storedSource(t, edit)
	comments := committedComments(t)
	return func(t *testing.T) string {
		t.Helper()
		root := stored(t)
		src := filepath.Join(root, filepath.FromSlash("sources/ecfr/title-12/1024.41"))
		raws, err := filepath.Glob(filepath.Join(src, "raw", "*.xml"))
		if err != nil || len(raws) != 1 {
			t.Fatalf("the raw XML: %q, %v; want one file", raws, err)
		}
		raw, err := os.ReadFile(raws[0])
		if err != nil {
			t.Fatal(err)
		}
		d, err := anchors.Build(raw)
		if err != nil {
			t.Fatal(err)
		}
		mb, err := os.ReadFile(filepath.Join(src, "meta.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		m, err := meta.Parse(mb)
		if err != nil {
			t.Fatal(err)
		}
		m.SHA256Text = d.SHA256Text
		m.Unbind() // the committed date vouched for no text derived here (ADR 0018)
		if mb, err = meta.Marshal(m); err != nil {
			t.Fatal(err)
		}
		for name, b := range map[string][]byte{"tree.json": d.TreeJSON, "text.md": d.TextMD, "meta.yaml": mb} {
			if err := os.WriteFile(filepath.Join(src, name), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for name, b := range comments {
			p := filepath.Join(root, filepath.FromSlash("sources/ecfr/title-12/supplement-i/41"), name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return root
	}
}

// showRecord is a record in registry/records/ for show to print (plan step
// 15): placeholder words, its cite an anchor of 1024.41, which a
// derivedSource root holds.
const showRecord = `id: RX-41-TEST-01
rev: 1
prompt_version: manual
kind: obligation
status: active
title: Show test fixture
modality: obligation
duty_holder: test party
action: { summary: test action, cite: 1024-41-b-2-i, text: "alpha bravo charlie delta" }
verification: { level: text-verified, by: Test Person, on: 2026-12-06, method: proposal_review }
`

// withRecord returns a maker of make's roots, each holding showRecord at
// registry/records/RX-41-TEST-01.yaml.
func withRecord(make func(*testing.T) string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		root := make(t)
		dir := filepath.Join(root, "registry", "records")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "RX-41-TEST-01.yaml"), []byte(showRecord), 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}
}

// committedComments is supplement-i/41's committed files, Supplement I's
// comments on 1024.41 (plan step 8, ADR 0016), by name in its directory:
// a paragraph of 1024.41 prints the IDs of the comments on it, read from
// them, so text reads and checks them too. Their headings resolve against
// 1024.41 as an edit leaves it, which keeps its paths.
func committedComments(t *testing.T) map[string][]byte {
	t.Helper()
	dir, err := filepath.Abs(filepath.FromSlash("../../sources/ecfr/title-12/supplement-i/41"))
	if err != nil {
		t.Fatal(err)
	}
	raws, err := filepath.Glob(filepath.Join(dir, "raw", "*.xml"))
	if err != nil || len(raws) != 1 {
		t.Fatalf("supplement-i/41's raw XML: %q, %v; want one file", raws, err)
	}
	out := map[string][]byte{}
	for _, name := range []string{"meta.yaml", "tree.json", "text.md", filepath.Join("raw", filepath.Base(raws[0]))} {
		if out[name], err = os.ReadFile(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// TestEveryCommandWritesThroughTheSink: for every command run dispatches,
// and for run's own lines, each stream holds byte for byte what the command
// writes, a line per Write, through the sink (worklist round 4, §1). So a
// help text, and a usage error's line and its usage, keep their lines, and
// a payload that reaches a command's output unquoted reaches the stream
// escaped, on its line. A row's want is what the same command writes to
// plain buffers, its payload escaped; a row whose payload doesn't reach
// those buffers fails, so no row passes vacuously.
//
// No payload can reach stdout from check (a Violation quotes its path and
// message), meta or parse (their lines are a source's name, its paths, a
// sha256 and a value checked to its field's form) or, offline, fetch (its
// stdout lines come only after eCFR answers, at a fixed URL). text's can: it
// prints an anchor's own text as regcorpus parse derives it from the raw
// XML, which may hold DEL and a C1 control (XML holds them; parse refuses
// a line break, and XML holds no other C0 control but a tab), so a row
// puts the payload in the raw XML, its files derived from it (textPayload).
// So for each
// command in commands one row puts a fake in its place, which writes the
// payload to stdout and stderr: run's wiring is pinned there. verify writes
// only fixed lines, run quotes an unknown command, and a raw file in place
// of a sink writes a help text and those lines as the sink does: the
// mutants that give them one (round 3's D9, D10 and D11) are equivalent.
func TestEveryCommandWritesThroughTheSink(t *testing.T) {
	// direct is the function each command name runs, as this test reads
	// the dispatch.
	direct := map[string]func(args []string, stdout, stderr io.Writer) int{
		"check":     ecfr.CheckMain,
		"extract":   ecfr.ExtractMain,
		"fetch":     ecfr.Main,
		"inventory": ecfr.InventoryMain,
		"meta":      ecfr.MetaMain,
		"parse":     ecfr.ParseMain,
		"show":      ecfr.ShowMain,
		"text":      ecfr.TextMain,
	}
	fake := func(_ []string, stdout, stderr io.Writer) int {
		fmt.Fprintln(stdout, argPayload.raw)
		fmt.Fprintln(stderr, argPayload.raw)
		return 3
	}
	help := func(stdout, _ io.Writer) int { io.WriteString(stdout, usage); return 0 }
	unknown := func(name string) func(stdout, stderr io.Writer) int {
		return func(_, stderr io.Writer) int {
			fmt.Fprintf(stderr, "regcorpus: unknown command %q\n", name)
			io.WriteString(stderr, usage)
			return 2
		}
	}
	stored := storedSource(t, nil)
	badName := storedSource(t, func(raw string) string {
		return strings.Replace(raw, "<HEAD>", "<"+namePayload.raw+">", 1)
	})
	notRoot := filepath.Join(t.TempDir(), argPayload.raw)
	// textPayload is what of an own text could move a terminal that the
	// raw XML can hold: a tab, DEL, and the C1 control sequence
	// introducer, U+009B, then "2K" (erase the line), each control written
	// from its code point.
	textPayload := carried{
		"\t\x7f" + string(rune(0x9b)) + "2K",
		`\x09\x7f` + `\` + "u009b" + "2K",
	}
	// jsonPayload is what of textPayload reaches the sink raw with --json:
	// U+009B, which encoding/json leaves as it is, and the sink writes as
	// \u009b, a JSON escape of itself; JSON escapes the rest.
	jsonPayload := carried{string(rune(0x9b)), `\` + "u009b"}
	tree := derivedSource(t, nil)
	payloadTree := derivedSource(t, func(raw string) string {
		return strings.Replace(raw, "(B) Notify the borrower", "(B) Notify"+textPayload.raw+" the borrower", 1)
	})
	recorded := withRecord(tree)
	faked := map[string]bool{}
	for _, tc := range []struct {
		name string
		args []string
		root func(*testing.T) string // a corpus root to run in, made afresh for each run
		fake bool                    // the command is replaced by fake
		// own is what run itself writes, for a row whose command isn't in
		// direct.
		own            func(stdout, stderr io.Writer) int
		stdout, stderr carried // the payload each stream carries, if any
		lines          bool    // the command writes stdout lines: none fails
	}{
		{name: "help", args: []string{"help"}, own: help},
		{name: "-h", args: []string{"-h"}, own: help},
		{name: "--help", args: []string{"--help"}, own: help},
		{name: "no command", own: func(_, stderr io.Writer) int { io.WriteString(stderr, usage); return 2 }},
		{name: "an unknown command", args: []string{"bogus"}, own: unknown("bogus")},
		{name: "a command not built yet", args: []string{"topics"}, own: unknown("topics")},
		{name: "an unknown command, quoted", args: []string{argPayload.raw}, own: unknown(argPayload.raw), stderr: quotedPayload},
		{name: "verify without a terminal", args: []string{"verify", "RX-41-TEST-01"},
			own: func(_, stderr io.Writer) int { fmt.Fprintln(stderr, verify.ErrNoTerminal); return 2 }},

		{name: "check -h", args: []string{"check", "-h"}, lines: true},
		{name: "check: a flag it doesn't know", args: []string{"check", "--bogus"}},
		{name: "check: an argument", args: []string{"check", "--corpus", "extra"}},
		{name: "check: no --corpus", args: []string{"check"}},
		{name: "check: a clean corpus", args: []string{"check", "--corpus", "--root", corpus(t, false)}, lines: true},
		{name: "check: a violation", args: []string{"check", "--corpus", "--root", corpus(t, true)}, lines: true},
		{name: "check: a payload flag", args: []string{"check", "-" + argPayload.raw}, stderr: argPayload},
		{name: "check: a payload root", args: []string{"check", "--corpus", "--root", notRoot}, stderr: argPayload},
		{name: "check: the sinks", args: []string{"check"}, fake: true, stdout: argPayload, stderr: argPayload},

		{name: "fetch -h", args: []string{"fetch", "-h"}, lines: true},
		{name: "fetch: a flag it doesn't know", args: []string{"fetch", "--bogus"}},
		{name: "fetch: a flag after a section", args: []string{"fetch", "1024.41", "--verify"}},
		{name: "fetch: two modes", args: []string{"fetch", "--verify", "--latest"}},
		{name: "fetch: an unknown section", args: []string{"fetch", "1024.99"}},
		{name: "fetch: a payload flag", args: []string{"fetch", "-" + argPayload.raw}, stderr: argPayload},
		{name: "fetch: a payload date", args: []string{"fetch", "--date", argPayload.raw}, stderr: quotedPayload},
		{name: "fetch: the sinks", args: []string{"fetch"}, fake: true, stdout: argPayload, stderr: argPayload},

		{name: "inventory -h", args: []string{"inventory", "-h"}, lines: true},
		{name: "inventory: no --init", args: []string{"inventory"}},
		{name: "inventory: an argument", args: []string{"inventory", "--init", "1024.41"}},
		{name: "inventory: a payload flag", args: []string{"inventory", "-" + argPayload.raw}, stderr: argPayload},
		{name: "inventory: not the corpus root", args: []string{"inventory", "--init"}},
		{name: "inventory: --init in a corpus root", args: []string{"inventory", "--init"}, root: tree, lines: true},
		{name: "inventory: the sinks", args: []string{"inventory"}, fake: true, stdout: argPayload, stderr: argPayload},

		{name: "meta -h", args: []string{"meta", "-h"}, lines: true},
		{name: "meta set -h", args: []string{"meta", "set", "-h"}, lines: true},
		{name: "meta: no subcommand", args: []string{"meta"}},
		{name: "meta: an unknown subcommand", args: []string{"meta", "get"}},
		{name: "meta: set alone", args: []string{"meta", "set"}},
		{name: "meta: a value not a date", args: []string{"meta", "set", "1024.41", "version_effective_date", "2025-7-15"}},
		{name: "meta: an unknown section", args: []string{"meta", "set", "1024.99", "version_effective_date", "2025-07-15"}},
		{name: "meta: a payload flag", args: []string{"meta", "set", "-" + argPayload.raw, "x"}, stderr: quotedPayload},
		{name: "meta: a stored field", args: []string{"meta", "set", "1024.41", "version_effective_date", "2025-07-15"}, root: stored, lines: true},
		{name: "meta: a payload name in the raw XML", args: []string{"meta", "set", "1024.41", "version_fr_citations", "90 FR 20792"},
			root: badName, stderr: namePayload},
		{name: "meta: the sinks", args: []string{"meta"}, fake: true, stdout: argPayload, stderr: argPayload},

		{name: "extract -h", args: []string{"extract", "-h"}, lines: true},
		{name: "extract: no mode", args: []string{"extract"}},
		{name: "extract: a payload flag", args: []string{"extract", "-" + argPayload.raw}, stderr: argPayload},
		{name: "extract: not the corpus root", args: []string{"extract", "--template", "1024-41-a"}},
		{name: "extract: the sinks", args: []string{"extract"}, fake: true, stdout: argPayload, stderr: argPayload},

		{name: "parse -h", args: []string{"parse", "-h"}, lines: true},
		{name: "parse: no section", args: []string{"parse"}},
		{name: "parse: a flag", args: []string{"parse", "--all"}},
		{name: "parse: an unknown section", args: []string{"parse", "1024.99"}},
		{name: "parse: a payload flag", args: []string{"parse", "-" + argPayload.raw}, stderr: quotedPayload},
		{name: "parse: a stored source", args: []string{"parse", "1024.41"}, root: stored, lines: true},
		{name: "parse: a payload name in the raw XML", args: []string{"parse", "1024.41"}, root: badName, stderr: namePayload},
		{name: "parse: the sinks", args: []string{"parse"}, fake: true, stdout: argPayload, stderr: argPayload},

		{name: "show -h", args: []string{"show", "-h"}, lines: true},
		{name: "show: no ID", args: []string{"show"}},
		{name: "show: two IDs", args: []string{"show", "RX-41-TEST-01", "RX-41-TEST-02"}},
		{name: "show: a payload flag", args: []string{"show", "-" + argPayload.raw, "RX-41-TEST-01"}, stderr: argPayload},
		{name: "show: a payload ID", args: []string{"show", argPayload.raw}, stderr: quotedPayload},
		{name: "show: not the corpus root", args: []string{"show", "RX-41-TEST-01"}},
		{name: "show: no such record", args: []string{"show", "RX-41-TEST-02"}, root: recorded},
		{name: "show: a record", args: []string{"show", "RX-41-TEST-01"}, root: recorded, lines: true},
		{name: "show: --json", args: []string{"show", "--json", "RX-41-TEST-01"}, root: recorded, lines: true},
		{name: "show: --staging, withheld", args: []string{"show", "--staging", "RX-41-TEST-01"}, root: recorded},
		{name: "show: the sinks", args: []string{"show"}, fake: true, stdout: argPayload, stderr: argPayload},

		{name: "text -h", args: []string{"text", "-h"}, lines: true},
		{name: "text: no anchor", args: []string{"text"}},
		{name: "text: two anchors", args: []string{"text", "1024-41-a", "1024-41-b"}},
		{name: "text: a flag it doesn't know", args: []string{"text", "--bogus", "1024-41-a"}},
		{name: "text: a payload flag", args: []string{"text", "-" + argPayload.raw, "1024-41-a"}, stderr: argPayload},
		{name: "text: not the corpus root", args: []string{"text", "1024-41-b-2-i-B"}},
		{name: "text: a payload anchor", args: []string{"text", argPayload.raw}, root: tree, stderr: quotedPayload},
		{name: "text: an anchor", args: []string{"text", "1024-41-b-2-i-B"}, root: tree, lines: true},
		{name: "text: --json", args: []string{"text", "--json", "1024-41-b-2"}, root: tree, lines: true},
		{name: "text: no such anchor", args: []string{"text", "1024-41-z"}, root: tree},
		{name: "text: an anchor of 1024.31, whose files this root doesn't hold", args: []string{"text", "1024-31-day"}, root: tree},
		{name: "text: a payload in the stored text", args: []string{"text", "1024-41-b-2-i-B"}, root: payloadTree,
			stdout: textPayload, lines: true},
		{name: "text: a payload in the stored text, --json", args: []string{"text", "--json", "1024-41-b-2-i-B"}, root: payloadTree,
			stdout: jsonPayload, lines: true},
		{name: "text: the sinks", args: []string{"text"}, fake: true, stdout: argPayload, stderr: argPayload},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.own
			switch {
			case tc.fake:
				name := tc.args[0]
				orig, ok := commands[name]
				if !ok {
					t.Fatalf("run doesn't call %s from commands, with the sinks", name)
				}
				commands[name] = fake
				t.Cleanup(func() { commands[name] = orig })
				faked[name] = true
				want = func(stdout, stderr io.Writer) int { return fake(tc.args[1:], stdout, stderr) }
			case want == nil:
				cmd, ok := direct[tc.args[0]]
				if !ok {
					t.Fatalf("no function for %q", tc.args)
				}
				want = func(stdout, stderr io.Writer) int { return cmd(tc.args[1:], stdout, stderr) }
			}
			if tc.root != nil {
				t.Chdir(tc.root(t))
			}
			in, out, errf := files(t)
			code := run(tc.args, in, out, errf)
			if tc.root != nil { // afresh: the run may have written in its root
				t.Chdir(tc.root(t))
			}
			var stdout, stderr strings.Builder
			wantCode := want(&stdout, &stderr)
			if code != wantCode {
				t.Errorf("exit %d; want %d", code, wantCode)
			}
			if tc.lines && strings.Count(stdout.String(), "\n") == 0 {
				t.Fatalf("the command writes no stdout line: the row tests nothing")
			}
			for _, s := range []struct {
				name, got, want string
				payload         carried
			}{
				{"stdout", read(t, out), stdout.String(), tc.stdout},
				{"stderr", read(t, errf), stderr.String(), tc.stderr},
			} {
				if s.payload != (carried{}) {
					if !strings.Contains(s.want, s.payload.raw) {
						t.Fatalf("%s: the payload %q doesn't reach the command's output %q", s.name, s.payload.raw, s.want)
					}
					s.want = strings.ReplaceAll(s.want, s.payload.raw, s.payload.escaped)
				}
				if s.got != s.want {
					t.Errorf("%s:\n%q\nwant, a line per line the command writes:\n%q", s.name, s.got, s.want)
				}
				if at := rawControl(s.got); at != "" {
					t.Errorf("%s holds %s, unescaped", s.name, at)
				}
				for _, l := range strings.Split(s.got, "\n") {
					if strings.HasPrefix(l, forged) {
						t.Errorf("%s has a forged line %q", s.name, l)
					}
				}
			}
		})
	}
	for name := range commands {
		if !faked[name] {
			t.Errorf("no row puts a fake in place of %s: run's wiring of it is not pinned", name)
		}
	}
}

// TestAStdoutThatCantBeWrittenExits2: exit 0 means the output was written
// (round 1 of PR #11, §3). run decides it once, for every command and its
// own help, from the stdout sink's first error: a stdout that can't be
// written exits 2, whatever the command's own code, with a line on stderr
// naming the failure; nothing else changes.
func TestAStdoutThatCantBeWrittenExits2(t *testing.T) {
	tree := derivedSource(t, nil)
	for _, tc := range []struct {
		name string
		args []string
		root func(*testing.T) string
		code int // with a stdout that can be written
	}{
		{"help", []string{"help"}, nil, 0},
		{"inventory -h", []string{"inventory", "-h"}, nil, 0},
		{"inventory --init", []string{"inventory", "--init"}, tree, 0},
		{"show -h", []string{"show", "-h"}, nil, 0},
		{"show", []string{"show", "RX-41-TEST-01"}, withRecord(tree), 0},
		{"show --json", []string{"show", "--json", "RX-41-TEST-01"}, withRecord(tree), 0},
		{"text -h", []string{"text", "-h"}, nil, 0},
		{"text", []string{"text", "1024-41-b-2-i-B"}, tree, 0},
		{"text --json", []string{"text", "--json", "1024-41-b-2"}, tree, 0},
		{"check, clean", []string{"check", "--corpus", "--root", corpus(t, false)}, nil, 0},
		{"check, a violation", []string{"check", "--corpus", "--root", corpus(t, true)}, nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.root != nil {
				t.Chdir(tc.root(t))
			}
			in, out, errf := files(t)
			if code := run(tc.args, in, out, errf); code != tc.code || read(t, out) == "" {
				t.Fatalf("a stdout that can be written: exit %d, stdout %q; want %d and output", code, read(t, out), tc.code)
			}
			in, out, errf = files(t)
			out.Close()
			code := run(tc.args, in, out, errf)
			stderr := read(t, errf)
			if code != 2 || !strings.Contains(stderr, "regcorpus: writing stdout: ") {
				t.Errorf("stdout closed: exit %d, stderr %q; want 2 and regcorpus: writing stdout", code, stderr)
			}
		})
	}
}

func prefixOrEmpty(got, want string) bool {
	if want == "" {
		return got == ""
	}
	return strings.HasPrefix(got, want)
}

// TestBuiltBinaryExitCodes builds regcorpus and checks that the exit codes
// and streams reach the caller (the pre-commit hook runs a built binary).
func TestBuiltBinaryExitCodes(t *testing.T) {
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("go is required to build the binary: %v", err)
	}
	bin := filepath.Join(t.TempDir(), "regcorpus")
	if out, err := exec.Command(gobin, "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devnull.Close()
	for _, tc := range []struct {
		name           string
		args           []string
		code           int
		stdout, stderr string
	}{
		{"clean", []string{"check", "--corpus", "--root", corpus(t, false)}, 0, "C6 ok\n", ""},
		{"violation", []string{"check", "--corpus", "--root", corpus(t, true)}, 1, "C6 registry-state: ", ""},
		{"not a corpus", []string{"check", "--corpus", "--root", t.TempDir()}, 2, "", "regcorpus check: "},
		{"no command", nil, 2, "", usageLine},
		{"bad check flag: one message, ours", []string{"check", "--bogus"}, 2, "",
			"regcorpus check: flag provided but not defined: -bogus\nusage: regcorpus check"},
		{"help", []string{"--help"}, 0, usageLine, ""},
		{"fetch unknown section", []string{"fetch", "1024.99"}, 2, "", `regcorpus fetch: unknown section "1024.99"`},
		{"meta unknown section", []string{"meta", "set", "1024.99", "version_effective_date", "2025-07-15"}, 2, "",
			`regcorpus meta: unknown section "1024.99"`},
		{"parse unknown section", []string{"parse", "1024.99"}, 2, "", `regcorpus parse: unknown section "1024.99"`},
		{"text no anchor", []string{"text"}, 2, "", "regcorpus text: no anchor"},
		{"extract no mode", []string{"extract"}, 2, "", "regcorpus extract: name --input, --stage, --template, --pending or --total"},
		{"inventory no --init", []string{"inventory"}, 2, "", "regcorpus inventory: no --init"},
		{"show no ID", []string{"show"}, 2, "", "regcorpus show: no ID"},
		{"verify < /dev/null", []string{"verify", "RX-41-TEST-01"}, 2, "", "regcorpus verify requires an interactive terminal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(bin, tc.args...)
			cmd.Stdin = devnull
			var stdout, stderr strings.Builder
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			code := 0
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				code = exit.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.code || !prefixOrEmpty(stdout.String(), tc.stdout) || !prefixOrEmpty(stderr.String(), tc.stderr) {
				t.Fatalf("exit %d, stdout %q, stderr %q; want %d, %q, %q",
					code, stdout.String(), stderr.String(), tc.code, tc.stdout, tc.stderr)
			}
		})
	}
	// A stdout the binary can't write (a file opened read-only, so each
	// write fails) exits 2, not 0, naming it on stderr (round 1 of PR #11,
	// §3). A closed stdout (>&-) can't be tested so: Go's runtime opens
	// /dev/null in its place at start, and writes there succeed.
	for _, args := range [][]string{{"help"}, {"text", "-h"}} {
		t.Run("stdout read-only: "+strings.Join(args, " "), func(t *testing.T) {
			cmd := exec.Command(bin, args...)
			cmd.Stdin = devnull
			cmd.Stdout = devnull
			var stderr strings.Builder
			cmd.Stderr = &stderr
			var exit *exec.ExitError
			if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.HasPrefix(stderr.String(), "regcorpus: writing stdout: ") {
				t.Errorf("%v, stderr %q; want exit 2 and regcorpus: writing stdout", err, stderr.String())
			}
		})
	}
}
