package ecfr

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/govinfo"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// Finding is what fetch --verify or --latest finds upstream that differs from
// what is stored and that it fails on, such as a latest version other than the
// stored one (but, for --latest, not a newer one of a slice of Supplement I
// whose fetched comments hash to the stored sha256_text: newer), a fresh fetch
// whose tree, sha256_text or citation note differs, a govinfo edition whose
// text differs.
// It is reported and the command exits 1, as for an *l0.Conflict. It writes
// nothing, but for a govinfo mismatch, which writes verified_on: null and
// removes verified_sha256_text (spec "L0 meta.yaml"; ADR 0014, F8: E-a; ADR
// 0018).
type Finding struct{ msg string }

func (e *Finding) Error() string { return e.msg }

func findingf(format string, a ...any) error {
	return &Finding{fmt.Sprintf(format, a...)}
}

// govinfoCache keeps each granule --verify compares, by its sha256, under
// .cache/ (git-ignored, never committed): the same bytes are kept once,
// and other bytes beside them, never over them (storeCache).
const govinfoCache = ".cache/govinfo"

// granule is the govinfo granule --verify compared, kept in the cache at
// path only once verified_on is decided and written: the cache is not
// evidence (worklist round 1, §2).
type granule struct {
	path    string
	body    []byte
	matches bool
}

// verify is `regcorpus fetch --verify` for s (R1; plan step 6, ADR 0014),
// and returns the lines to print. Under s's lock (l0.Update), after the
// stored-state check, it compares, in order, and stops at the first that
// fails: what is stored, derived again from the raw XML that check read
// (storedVersion); eCFR's latest version date, then that version's fresh
// tree, sha256_text and citation note with the stored version's
// (freshVersion); then govinfo's 2026 edition with the stored version
// (edition), never with the fresh fetch, whose bytes may differ from it (F1:
// A): verified_on says what is stored reads as govinfo prints it (worklist
// round 2, §1). It sets only verified_on and verified_sha256_text: the run's
// UTC date and the sha256_text it checked on a match, unless it holds a date
// bound to sha256_text already (F5: V-a; ADR 0018); null, the hash removed,
// on a govinfo mismatch (F4 a), which is also a *Finding. Then, the verdict
// written and the lock released, it keeps the granule in the cache; a cache
// that can't keep it is a *cacheError (exit 2) beside that verdict. A
// meta.yaml that landed but whose directory's sync failed is said written
// (l0.Said), with any mismatch beside the error, and the run stops there.
func (f fetcher) verify(ctx context.Context, s Source) ([]string, error) {
	var lines []string
	say := func(format string, a ...any) { lines = append(lines, s.Name+": "+fmt.Sprintf(format, a...)) }
	today := meta.Date(f.now().UTC().Format(time.DateOnly))
	var g *granule
	b, w, err := update(f.root, s.stored(), func(m *meta.Meta, raw []byte, st l0.State) (*l0.Derived, error) {
		stored, err := storedVersion(f.root, s, raw, st, say)
		if err != nil {
			return nil, err
		}
		if err := f.freshVersion(ctx, s, m, stored, say); err != nil {
			return nil, err
		}
		if g, err = f.edition(ctx, s, m, stored, say); err != nil {
			return nil, err
		}
		switch {
		case !g.matches:
			m.VerifiedOn, m.VerifiedSHA256Text = &meta.NullDate{}, ""
		case !m.Verified():
			m.VerifiedOn, m.VerifiedSHA256Text = &meta.NullDate{Date: today, Valid: true}, m.SHA256Text
		}
		return nil, nil
	})
	verb, ok := l0.Said(w.Meta, err, "wrote")
	if !ok { // nothing written: a refusal, a finding or an error, which says what happened
		return lines, err
	}
	say("%s %s: %s", verb, s.stored().MetaPath(), verifiedFields(b))
	var mismatch error
	if !g.matches {
		mismatch = findingf("the govinfo %s edition's normalized text differs from the stored text, so verified_on is null, written (exit 1)", govinfo.EditionYear)
	}
	if err == nil { // else meta.yaml landed but its directory's sync failed: the run stops there
		var kept bool
		kept, err = storeCache(f.root, g.path, g.body)
		if verb, ok := l0.Said(kept, err, "stored"); ok {
			say("govinfo: %s %s", verb, g.path)
		}
	}
	return lines, errors.Join(mismatch, err) // each reported, the larger code winning (Main)
}

// storedVersion is what --verify compares a fresh fetch with: s's tree
// and sha256_text derived again from raw, the raw XML the
// stored-state check has just read, by anchors.Check, the one check of a
// stored source, whose derivation regcorpus parse writes by and which
// `regcorpus text` and, on a slice of Supplement I, fetch --latest make too
// (round 2 of PR #11, §2). verified_on vouches for the stored L0 as a
// whole, so it vouches only for what it derives again (worklist round 1,
// §1): an overrides.yaml, for a slice a refusal of the section it
// interprets, raw XML BuildAs refuses in s's form (another kind's root
// among it) or of
// another section, or that interprets another, a version_fr_citations its
// <CITA> doesn't cite, and a stored tree.json, text.md or sha256_text that
// isn't what it derives are each refused, an *l0.Conflict before s's
// version list is asked for.
func storedVersion(root string, s Source, raw []byte, st l0.State, say func(string, ...any)) (*anchors.Derived, error) {
	d, err := anchors.Check(root, s.stored(), st, raw, "fetch --verify vouches only for what it derives again")
	if err != nil {
		return nil, err
	}
	say("stored: tree.json, text.md and sha256_text are as regcorpus parse derives them from %s", s.stored().RawPath(st.Meta.SourceVersionDate))
	say("overrides: none")
	return d, nil
}

// freshVersion asks eCFR's version list where the stored version stands
// (standOf): eCFR's latest must be it, dated m's source_version_date. Then
// it fetches that version, builds it as regcorpus parse does
// (anchors.BuildAs, with sd.As: in the stored version's form, and a slice of
// Supplement I against the section its headings resolved against in the
// stored version), and compares it with sd's tree, m's sha256_text (F6: i,
// T2) and sd's citation note (ADR 0018), naming what differs.
// The normalized text is the version (F1: A): raw bytes that differ are
// information only. Any difference is a *Finding.
func (f fetcher) freshVersion(ctx context.Context, s Source, m *meta.Meta, sd *anchors.Derived, say func(string, ...any)) error {
	stored := sd.Tree
	vs, err := f.client.Versions(ctx, s)
	if err != nil {
		return err
	}
	st, err := standOf(vs, m.SourceVersionDate)
	if err != nil {
		return err
	}
	if st.stand != standCurrent {
		say("version: eCFR's latest %s, stored source_version_date %s: %s", st.latestText(), m.SourceVersionDate, st.verdict)
		return findingf("stored source_version_date %s, eCFR's latest %s: %s%s; nothing is written (R1)", m.SourceVersionDate, st.latestText(), st.verdict, st.advice())
	}
	say("version: eCFR's latest %s, stored source_version_date %s: equal", st.latest, m.SourceVersionDate)
	body, err := f.client.XML(ctx, s, st.latest)
	if err != nil {
		return err
	}
	d, err := anchors.BuildAs(body, sd.As)
	if err != nil {
		return findingf("eCFR's fresh XML at %s doesn't build as regcorpus parse builds the stored version: %v; nothing is written", st.latest, err)
	}
	changed, rawOnly, err := compareTrees(stored, d.Tree)
	if err != nil {
		return err
	}
	var differs []string
	if len(changed) == 0 {
		say("tree: equal (%d nodes: the same paths in the same order, each with the same sha256)", len(anchors.NewDocument(stored).Nodes()))
	} else {
		say("tree: differs: %s", strings.Join(changed, ", "))
		differs = append(differs, "tree.json: "+strings.Join(changed, ", "))
	}
	if d.SHA256Text == m.SHA256Text {
		say("sha256_text: equal, %s", m.SHA256Text)
	} else {
		var where string
		if len(changed) == 0 {
			if where, err = outsideNodes(stored, d.Tree); err != nil {
				return err
			}
		}
		say("sha256_text: differs, fresh %s, stored %s%s", d.SHA256Text, m.SHA256Text, where)
		differs = append(differs, fmt.Sprintf("sha256_text: fresh %s, stored %s%s", d.SHA256Text, m.SHA256Text, where))
	}
	sn, err := noteText(stored.Note)
	if err != nil {
		return err
	}
	fn, err := noteText(d.Tree.Note)
	if err != nil {
		return err
	}
	switch {
	case stored.Note == nil && d.Tree.Note == nil:
		say("citation note: none, stored or fresh")
	case sn == fn:
		say("citation note: equal (normalized)")
	default:
		say("citation note: differs: stored %s, fresh %s", sn, fn)
		differs = append(differs, fmt.Sprintf("citation note: stored %s, fresh %s", sn, fn))
	}
	say("sha256_raw: fresh %s, stored %s (information only)", l0.SHA256Hex(body), m.SHA256Raw)
	if len(rawOnly) > 0 {
		say("raw text differs, normalized alike (information only): %s", strings.Join(rawOnly, ", "))
	}
	if len(differs) > 0 {
		return findingf("eCFR's fresh fetch of %s differs from the stored version: %s; nothing is written (R1)", st.latest, strings.Join(differs, "; "))
	}
	return nil
}

// compareTrees compares stored and fresh, two trees of one source, node by
// node in document order (F6: T2): changed names each node, as
// anchors.Name names it, whose sha256 differs ("changed"), that only
// stored has ("removed") or that only fresh has ("added"), or says the
// nodes are the same in another order; it is empty when both have
// the same nodes in the same order with the same sha256s. A node that is
// no anchor, a comment heading of Supplement I or 1024.31's introductory
// paragraph, which has no sha256 of its own (the owner's F5; the chief of
// staff's C3; parse.Kind.Anchor), is compared by the Hash of its own text,
// the sha256 it would have. When changed is empty,
// rawOnly names the nodes whose own text differs while their sha256 is the
// same: raw differences, information only (F1: A). An error is a text
// that Hash refuses.
func compareTrees(stored, fresh *parse.Tree) (changed, rawOnly []string, err error) {
	type node struct{ name, sum, text string }
	nodes := func(t *parse.Tree) ([]node, error) {
		var out []node
		for _, n := range anchors.NewDocument(t).Nodes() {
			sum := n.SHA256
			if !n.Kind.Anchor() {
				if sum, err = anchors.Hash(n.Text); err != nil {
					return nil, err
				}
			}
			out = append(out, node{anchors.Name(t, n), sum, n.Text})
		}
		return out, nil
	}
	sn, err := nodes(stored)
	if err != nil {
		return nil, nil, err
	}
	fn, err := nodes(fresh)
	if err != nil {
		return nil, nil, err
	}
	same := len(sn) == len(fn)
	for i := 0; same && i < len(sn); i++ {
		same = sn[i].name == fn[i].name && sn[i].sum == fn[i].sum
	}
	if same {
		for i, n := range sn {
			if n.text != fn[i].text {
				rawOnly = append(rawOnly, n.name)
			}
		}
		return nil, rawOnly, nil
	}
	byName := func(ns []node) map[string]node {
		out := map[string]node{}
		for _, n := range ns {
			out[n.name] = n
		}
		return out
	}
	sm, fm := byName(sn), byName(fn)
	for _, n := range sn {
		switch f, ok := fm[n.name]; {
		case !ok:
			changed = append(changed, n.name+" removed")
		case f.sum != n.sum:
			changed = append(changed, n.name+" changed")
		}
	}
	for _, n := range fn {
		if _, ok := sm[n.name]; !ok {
			changed = append(changed, n.name+" added")
		}
	}
	if len(changed) == 0 {
		changed = []string{"the same nodes in another order"}
	}
	return changed, nil, nil
}

// outsideNodes says, for two trees of one source whose nodes compareTrees
// finds the same, what else sha256_text covers that differs (F1: "names
// the changed nodes"; worklist round 1, §7): the heading, normalized, and
// which nodes start a <P> (Para), since sha256_text joins the own texts of
// one <P> with nothing between them and two <P>s with a space. It is ""
// when neither differs, and otherwise starts with " (".
func outsideNodes(stored, fresh *parse.Tree) (string, error) {
	var named []string
	sh, err := anchors.Normalize(stored.Heading)
	if err != nil {
		return "", err
	}
	fh, err := anchors.Normalize(fresh.Heading)
	if err != nil {
		return "", err
	}
	if sh != fh {
		named = append(named, fmt.Sprintf("the heading: stored %q, fresh %q", sh, fh))
	}
	sn, fn := anchors.NewDocument(stored).Nodes(), anchors.NewDocument(fresh).Nodes()
	starts := func(ns []*parse.Node, i int) bool { return i == 0 || ns[i].Para != ns[i-1].Para }
	for i := range sn {
		switch s, f := starts(sn, i), starts(fn, i); {
		case f && !s:
			named = append(named, anchors.Name(stored, sn[i])+" starts a paragraph in the fresh fetch, not in the stored version")
		case s && !f:
			named = append(named, anchors.Name(stored, sn[i])+" starts a paragraph in the stored version, not in the fresh fetch")
		}
	}
	if len(named) == 0 {
		return "", nil
	}
	return " (" + strings.Join(named, "; ") + ")", nil
}

// edition fetches s's granule in govinfo's 2026 edition (Client.Granule),
// checks it (govinfo.Read; for a slice of Supplement I, ReadComments,
// which slices it as parse slices eCFR's: plan step 8, ADR 0016) and
// compares it with stored, the stored version storedVersion derived again
// (F3: C1; worklist round 1, §4 d; round 2, §1): it matches when its
// heading and its paragraphs, one for one and as many, equal the stored
// version's, each side normalized by decision 13 alone, nothing trimmed,
// and its text, joined and normalized as sha256_text's is, hashes to m's
// sha256_text. On a mismatch it says what differs (F4 b): the hash, the
// paragraph counts, the heading, and each run of paragraphs between those
// that match (align), so a paragraph split, merged, added or removed shows
// alone. An HTTP error or a granule govinfo refuses is an error (exit 2),
// with nothing written. It returns the granule and its cache path.
func (f fetcher) edition(ctx context.Context, s Source, m *meta.Meta, stored *anchors.Derived, say func(string, ...any)) (*granule, error) {
	from, body, err := f.client.Granule(ctx, s)
	if err != nil {
		return nil, fmt.Errorf("govinfo: %w", err)
	}
	sum := l0.SHA256Hex(body)
	var g *govinfo.Section
	if s.isSlice() { // as Client.Granule picked its URL
		g, err = govinfo.ReadComments(body, s.Interprets, govinfo.EditionDate)
	} else {
		g, err = govinfo.Read(body, s.Identifier, govinfo.EditionDate)
	}
	if err != nil {
		return nil, fmt.Errorf("govinfo: %s (sha256 %s): %w", from, sum, err)
	}
	say("govinfo: %s (DATE %s, sha256 %s)", from, g.Date, sum)
	h, err := anchors.Hash(anchors.JoinSection(g.Heading, g.Paragraphs))
	if err != nil {
		return nil, fmt.Errorf("govinfo: %s: %w", from, err)
	}
	heads, err := normalized([]string{stored.Tree.Heading, g.Heading})
	if err != nil {
		return nil, err
	}
	ours, err := normalized(anchors.NewDocument(stored.Tree).Paragraphs())
	if err != nil {
		return nil, err
	}
	theirs, err := normalized(g.Paragraphs)
	if err != nil {
		return nil, err
	}
	hunks := align(ours, theirs)
	kept := &granule{
		path:    path.Join(govinfoCache, govinfo.EditionYear, "title-"+govinfo.EditionTitle, s.Dir, sum+".xml"),
		body:    body,
		matches: meta.SHA256(h) == m.SHA256Text && heads[0] == heads[1] && len(hunks) == 0,
	}
	year := govinfo.EditionYear
	if kept.matches {
		say("govinfo %s edition: the heading and each of the %d paragraphs equal the stored version's, normalized, and the text hashes to sha256_text", year, len(ours))
		return kept, nil
	}
	if meta.SHA256(h) == m.SHA256Text {
		say("govinfo %s edition: differs: its normalized text hashes to sha256_text, but its heading and paragraphs are not the stored version's one for one", year)
	} else {
		say("govinfo %s edition: differs: its normalized text hashes to %s, not sha256_text %s", year, h, m.SHA256Text)
	}
	if len(theirs) != len(ours) {
		say("govinfo %s edition: %d paragraphs, the stored version's %d", year, len(theirs), len(ours))
	}
	if heads[0] != heads[1] {
		say("govinfo differs at the heading:")
		say("  stored:  %q", heads[0])
		say("  govinfo: %q", heads[1])
	}
	for _, k := range hunks {
		say("govinfo differs at the stored version's %s, govinfo's %s:", span(k.a0, k.a1, len(ours)), span(k.b0, k.b1, len(theirs)))
		for _, side := range []struct {
			who string
			ps  []string
		}{{"stored: ", ours[k.a0:k.a1]}, {"govinfo:", theirs[k.b0:k.b1]}} {
			if len(side.ps) == 0 {
				say("  %s (none)", side.who)
			}
			for _, p := range side.ps {
				say("  %s %q", side.who, p)
			}
		}
	}
	return kept, nil
}

// normalized is each of texts normalized (anchors.Normalize, decision 13).
func normalized(texts []string) ([]string, error) {
	out := make([]string, len(texts))
	for i, t := range texts {
		n, err := anchors.Normalize(t)
		if err != nil {
			return nil, err
		}
		out[i] = n
	}
	return out, nil
}

// hunk is a run of paragraphs that differ, between two that match: a[a0:a1]
// against b[b0:b1], one side possibly empty.
type hunk struct{ a0, a1, b0, b1 int }

// align matches a and b, two sides' paragraphs, by a longest common
// subsequence of equal paragraphs, and returns the runs between the
// matches: none when a and b are equal. So one paragraph split, merged,
// added or removed is one run, and never shifts the rest.
func align(a, b []string) []hunk {
	n, m := len(a), len(b)
	lcs := make([][]int, n+1) // lcs[i][j]: the length of one for a[i:] and b[j:]
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var hunks []hunk
	var open *hunk
	for i, j := 0, 0; i < n || j < m; {
		if i < n && j < m && a[i] == b[j] {
			if open != nil {
				open.a1, open.b1 = i, j
				hunks = append(hunks, *open)
				open = nil
			}
			i, j = i+1, j+1
			continue
		}
		if open == nil {
			open = &hunk{a0: i, b0: j}
		}
		if j == m || i < n && lcs[i+1][j] >= lcs[i][j+1] {
			i++
		} else {
			j++
		}
	}
	if open != nil {
		open.a1, open.b1 = n, m
		hunks = append(hunks, *open)
	}
	return hunks
}

// span names paragraphs [from, to) of total, counted from 1.
func span(from, to, total int) string {
	switch to - from {
	case 0:
		if from == 0 {
			return fmt.Sprintf("no paragraph, before paragraph 1 of %d", total)
		}
		return fmt.Sprintf("no paragraph, after paragraph %d of %d", from, total)
	case 1:
		return fmt.Sprintf("paragraph %d of %d", from+1, total)
	}
	return fmt.Sprintf("paragraphs %d-%d of %d", from+1, to, total)
}

// noteText is a citation note as freshVersion names it: "none" for no note,
// else the note normalized by decision 13 alone (the owner's Q2 and Q6,
// kept on Q12) and quoted, since a fresh note is eCFR's (ADR 0018). Nothing
// is trimmed, so a dropped final line break changes it (the owner's Q6) and
// a second one beside it doesn't (ADR 0018's correction to Q6, the chief of
// staff's).
func noteText(n *string) (string, error) {
	if n == nil {
		return "none", nil
	}
	t, err := anchors.Normalize(*n)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%q", t), nil
}
