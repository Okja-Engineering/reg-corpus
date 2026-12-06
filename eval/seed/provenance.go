package main

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/okja-engineering/reg-corpus/internal/meta"
	"go.yaml.in/yaml/v3"
)

// provenance is provenance.yaml (design §2.2; the chief of staff's Round
// 10, F-T1): the round, the commit that fixed it (A3) and that commit's
// committer time, and the PR comment the chief of staff posted after A3
// was pushed, by URL and GitHub's created_at. An agent writes it in A4
// from `gh api` output; a person checks it against GitHub, where the
// comment is the proof (known limit 9).
type provenance struct {
	Round            uint64 `yaml:"round"`
	A3Commit         string `yaml:"a3_commit"`
	A3CommitterTime  string `yaml:"a3_committer_time"`
	CommentURL       string `yaml:"comment_url"`
	CommentCreatedAt string `yaml:"comment_created_at"`

	a3At, commentAt time.Time
}

// commentMargin is how long before round R's time the provenance comment
// must be posted (Round 10, F-T1): R's time is later than the comment's
// created_at plus this.
const commentMargin = 30 * time.Minute

var (
	commitForm     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	commentURLForm = regexp.MustCompile(`^https://github\.com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/pull/[1-9][0-9]*#issuecomment-[1-9][0-9]*$`)
	provenanceKeys = []string{"round", "a3_commit", "a3_committer_time", "comment_url", "comment_created_at"}
)

// readProvenance reads provenance.yaml under dir, strictly: exactly its
// five keys, in order, each set; A3 a full commit SHA; the comment a PR
// comment's URL; both times RFC 3339 in UTC, as GitHub writes them.
func readProvenance(dir string) (*provenance, error) {
	b, err := readFile(dir, provenancePath)
	if err != nil {
		return nil, drawFault("%v", err)
	}
	fault := func(format string, a ...any) error {
		return drawFault("%s: "+format, append([]any{provenancePath}, a...)...)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fault("%v", err)
	}
	var keys []string
	if doc.Kind == yaml.DocumentNode && len(doc.Content) == 1 && doc.Content[0].Kind == yaml.MappingNode {
		for i, n := range doc.Content[0].Content {
			if i%2 == 0 {
				keys = append(keys, n.Value)
			}
		}
	}
	if !slices.Equal(keys, provenanceKeys) {
		return nil, fault("keys %v; want exactly %v, in that order", keys, provenanceKeys)
	}
	var p provenance
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil {
		return nil, fault("%v", err)
	}
	if p.Round == 0 {
		return nil, fault("round 0 is no quicknet round")
	}
	if !commitForm.MatchString(p.A3Commit) {
		return nil, fault("a3_commit %q is no full commit SHA", p.A3Commit)
	}
	if !commentURLForm.MatchString(p.CommentURL) {
		return nil, fault("comment_url %q is no GitHub PR comment's URL", p.CommentURL)
	}
	for _, f := range []struct {
		key, s string
		t      *time.Time
	}{{"a3_committer_time", p.A3CommitterTime, &p.a3At}, {"comment_created_at", p.CommentCreatedAt, &p.commentAt}} {
		at, err := time.Parse(time.RFC3339, f.s)
		if err != nil || !strings.HasSuffix(f.s, "Z") || at.UTC().Format(time.RFC3339) != f.s {
			return nil, fault("%s %q is no RFC 3339 time in UTC (YYYY-MM-DDThh:mm:ssZ)", f.key, f.s)
		}
		*f.t = at
	}
	return &p, nil
}

// seedFiles is what draw and draw -check read and check without git: the
// lists, the round, the seed string and the round's provenance.
type seedFiles struct {
	lists      [][]string
	round      uint64
	seedString string
	prov       *provenance
}

// readSeedFiles reads and checks the seed files under dir, reading no git
// history and no committer time, so it holds on the branch, on main after
// the squash and in every later PR (Round 10, F-T1): the lists meet the
// no-fail condition (readLists); round.txt and beacon.json agree
// (readSeed); round.txt's round is provenance.yaml's; and the round's
// time is later than the provenance comment's time plus 30 minutes, so it
// was fixed while still in the future, on GitHub's clock.
func readSeedFiles(k *corpus, dir string) (*seedFiles, error) {
	lists, err := readLists(k, dir)
	if err != nil {
		return nil, err
	}
	r, s, err := readSeed(dir)
	if err != nil {
		return nil, err
	}
	p, err := readProvenance(dir)
	if err != nil {
		return nil, err
	}
	if p.Round != r {
		return nil, drawFault("%s names round %d; %s fixes %d", provenancePath, p.Round, roundPath, r)
	}
	if at, by := roundTime(r), p.commentAt.Add(commentMargin); !at.After(by) {
		return nil, drawFault("round %d's time, %s (quicknet: %d + (R-1)×%d s), is not later than %s, 30 minutes after the provenance comment (%s, %s): the round must still be in the future when the comment fixes it on GitHub's clock (ADR 0019)",
			r, at.Format(time.RFC3339), quicknetGenesis, quicknetPeriod, by.Format(time.RFC3339), p.CommentURL, p.CommentCreatedAt)
	}
	return &seedFiles{lists: lists, round: r, seedString: s, prov: p}, nil
}

// preDraw is draw's own checks on the branch's history under dir, before
// it writes selection.yaml (design §2.2; Round 10, F-T1, F-T3, F-T6). It
// refuses unless:
//   - round.txt, eligible.yaml, beacon.json and provenance.yaml in the
//     working tree are HEAD's blobs, so the draw reads what was committed;
//   - round.txt's last change is the commit that added it, and that is
//     provenance's A3, whose committer time provenance records;
//   - eligible.yaml's last change comes before A3, so A3 doesn't touch it;
//   - the L0 the draw reads is the L0 committed with the lists: each
//     source's sha256_text as read equals the one in its meta.yaml at
//     eligible.yaml's last change, so L0 can't move between the owner's
//     approval and the draw;
//   - round R's time is later than A3's committer time. A committer time
//     can be set locally, so this is a seatbelt on the branch only; the
//     binding rule is the comment's, in readSeedFiles.
//
// After A3, the branch is never rebased or amended (stage 05); a rebase
// makes these refuse, and its remedy is to undo it or take a new round.
func preDraw(dir string, f *seedFiles, read []source) error {
	git := func(args ...string) (string, error) {
		out, err := gitOut(dir, args...)
		if err != nil {
			return "", drawFault("draw checks the branch's history, which needs git: %v", err)
		}
		return out, nil
	}
	for _, p := range []string{roundPath, eligiblePath, beaconPath, provenancePath} {
		committed, err := git("cat-file", "blob", "HEAD:"+p)
		if err != nil {
			return err
		}
		if b, err := readFile(dir, p); err != nil || string(b) != committed {
			return drawFault("%s in the working tree is not HEAD's: draw reads only committed seed files", p)
		}
	}
	out, err := git("log", "--no-renames", "--format=%H", "--", roundPath)
	if err != nil {
		return err
	}
	if cs := strings.Fields(out); len(cs) != 1 {
		return drawFault("%d commits change %s; want one, A3, the commit that adds it and nothing after", len(cs), roundPath)
	} else if a3 := cs[0]; a3 != f.prov.A3Commit {
		return drawFault("%s's a3_commit %s is not the commit that adds %s, %s", provenancePath, f.prov.A3Commit, roundPath, a3)
	}
	a3 := f.prov.A3Commit
	ct, err := git("show", "-s", "--format=%ct", a3)
	if err != nil {
		return err
	}
	var unix int64
	if _, err := fmt.Sscan(ct, &unix); err != nil {
		return drawFault("A3 %s's committer time %q: %v", a3[:12], ct, err)
	}
	if at := time.Unix(unix, 0).UTC(); !at.Equal(f.prov.a3At) {
		return drawFault("%s's a3_committer_time %s is not A3 %s's, %s", provenancePath, f.prov.A3CommitterTime, a3[:12], at.Format(time.RFC3339))
	}
	if at := roundTime(f.round); !at.After(f.prov.a3At) {
		return drawFault("round %d's time, %s (quicknet: %d + (R-1)×%d s), is not later than %s, the committer time of A3 %s: a round is fixed while it is still in the future (ADR 0019)",
			f.round, at.Format(time.RFC3339), quicknetGenesis, quicknetPeriod, f.prov.A3CommitterTime, a3[:12])
	}
	lists, err := git("log", "-1", "--no-renames", "--format=%H", "--", eligiblePath)
	if err != nil {
		return err
	}
	lists = strings.TrimSpace(lists)
	if lists == "" || lists == a3 {
		return drawFault("%s's last change is A3 %s or it has none: the lists are committed, and approved, before the round", eligiblePath, a3[:12])
	}
	if _, err := gitOut(dir, "merge-base", "--is-ancestor", lists, a3); err != nil {
		return drawFault("%s's last change, %s, comes after A3 %s: the lists are fixed before the round", eligiblePath, lists[:12], a3[:12])
	}
	for _, s := range read {
		b, err := git("show", lists+":"+s.metaPath)
		if err != nil {
			return err
		}
		m, err := meta.Parse([]byte(b))
		if err != nil {
			return drawFault("%s at the lists' commit %s: %v", s.metaPath, lists[:12], err)
		}
		if string(m.SHA256Text) != s.SHA256Text {
			return drawFault("L0 moved since the lists: %s's sha256_text is %s, but %s at the lists' commit %s says %s; draw only against the L0 the lists were approved on", s.Name, s.SHA256Text, s.metaPath, lists[:12], m.SHA256Text)
		}
	}
	return nil
}
