// Tests for `regcorpus text [--json] <anchor>` (R8; plan step 7, ADR 0015;
// plan step 8, ADR 0016; plan step 9, ADR 0017) on the committed corpus,
// read in place and never written: the handler passes the source table to
// internal/lookup, every one of 1024.41's anchors, of Supplement I's
// comment anchors on it and of 1024.30's and 1024.31's anchors prints
// exactly its own text, hashing to its printed sha256, with nothing more,
// a paragraph of 1024.41 the IDs of the comments on it, and the printed
// texts, with the headings and 1024.31's introductory paragraph from
// tree.json, joined as decision 13 joins them, give each source's
// sha256_text. internal/lookup's tests cover the refusals and the sink.
package ecfr

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// repoRoot is the corpus root, from this package's directory.
const repoRoot = "../.."

// The committed meta.yaml files of 1024.41 and supplement-i/41, two of the
// four sources text reads, by slash path from the corpus root; 1024.30's
// and 1024.31's are named where they are read
// (TestTextPrintsTheCiteOnlyAnchors).
const (
	meta41Path   = "sources/ecfr/title-12/1024.41/meta.yaml"
	metaSuppPath = "sources/ecfr/title-12/supplement-i/41/meta.yaml"
)

func textAt(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errw strings.Builder
	code = textMain(repoRoot, args, &out, &errw)
	return code, out.String(), errw.String()
}

// committedTree is the committed tree.json of the source at dir, decoded,
// and its nodes in document order.
func committedTree(t *testing.T, dir string) (*parse.Tree, []*parse.Node) {
	t.Helper()
	var tr parse.Tree
	if err := json.Unmarshal(repoFile(t, "sources/ecfr/title-12/"+dir+"/tree.json"), &tr); err != nil {
		t.Fatal(err)
	}
	return &tr, anchors.NewDocument(&tr).Nodes()
}

// tree41 is 1024.41's committed tree.json, decoded, and its nodes in
// document order.
func tree41(t *testing.T) (*parse.Tree, []*parse.Node) {
	t.Helper()
	return committedTree(t, "1024.41")
}

// commentsByParagraph is, from supplement-i/41's committed tree.json, the
// IDs of the comments under the heading on each paragraph of 1024.41, by
// the paragraph's ID, and every comment and sub-item, the slice's anchors.
func commentsByParagraph(t *testing.T) (by map[string][]string, tr *parse.Tree, comments []*parse.Node) {
	t.Helper()
	tr, nodes := committedTree(t, "supplement-i/41")
	by = map[string][]string{}
	for _, h := range tr.Children {
		if h.Kind != parse.Heading {
			t.Fatalf("a top-level node of kind %v in the slice", h.Kind)
		}
		p := anchors.ID(tr.AnchorSection(), h.Path)
		for _, c := range h.Children {
			by[p] = append(by[p], anchors.ID(tr.AnchorSection(), c.Path))
		}
	}
	for _, n := range nodes {
		if n.Kind != parse.Heading {
			comments = append(comments, n)
		}
	}
	return by, tr, comments
}

// TestTextReadsTheSourceTable: text's corpus is the source table's
// sections, each by its name and stored form, with the source holding
// Supplement I's comments on it, if any (commentsOn: supplement-i/41 for
// 1024.41), under sources/ecfr/title-12. The slice itself is reached
// through 1024.41 only. Corpus is exported for the eval's seed tool
// (plan step 10, ADR 0019), which reads the same table.
func TestTextReadsTheSourceTable(t *testing.T) {
	c := Corpus("r")
	if c.Root != "r" || c.Dir != sourcesDir || len(c.Sources) != len(sources)-1 {
		t.Fatalf("corpus: %+v", c)
	}
	supp, ok := sourceNamed("supplement-i/41")
	if !ok || supp.Interprets != "1024.41" {
		t.Fatalf("supplement-i/41: %+v, %v", supp, ok)
	}
	i := 0
	for _, s := range sources {
		if s.Interprets != "" {
			continue
		}
		want := lookup.Source{Name: s.Name, Stored: s.stored()}
		if s.Name == "1024.41" {
			want.Comments = &lookup.Source{Name: supp.Name, Stored: supp.stored()}
		}
		if !reflect.DeepEqual(c.Sources[i], want) {
			t.Errorf("source %d: %+v; want %+v", i, c.Sources[i], want)
		}
		i++
	}
	if st := supp.stored(); st.Interprets == nil || !reflect.DeepEqual(*st.Interprets, c.Sources[0].Stored) {
		t.Errorf("supplement-i/41 is stored against %+v, not 1024.41's stored form", st.Interprets)
	}
}

// TestTextPrintsEveryAnchor: for each of 1024.41's 91 nodes, text exits 0
// and prints its ID, exactly its own text, an empty line, a sha256 that is
// anchors.Hash of the printed text, its children's IDs in document order
// (or none), the IDs of the comments on it, read from supplement-i/41's
// tree.json (or none), and meta.yaml's path and lines as stored: one text
// line, its own, and nothing else. --json gives the same values, but of
// meta, only the number of fields is checked. Each of
// the 63 comments is listed on exactly one paragraph.
func TestTextPrintsEveryAnchor(t *testing.T) {
	tr, nodes := tree41(t)
	if len(nodes) != 91 {
		t.Fatalf("1024.41 has %d nodes; want 91", len(nodes))
	}
	by, _, _ := commentsByParagraph(t)
	var listed []string
	metaYAML := string(repoFile(t, meta41Path))
	// --json's meta holds the keys the stored meta.yaml holds, whatever
	// they are (the chief of staff's ruling on the Approach check's M4; ADR
	// 0018): a verified_sha256_text beside no date among them, which text
	// prints as stored (the owner's Q8).
	stored, err := meta.Parse([]byte(metaYAML))
	if err != nil {
		t.Fatal(err)
	}
	storedJSON, err := meta.JSON(stored)
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]any
	if err := json.Unmarshal(storedJSON, &keys); err != nil {
		t.Fatal(err)
	}
	for _, n := range nodes {
		id := anchors.ID(tr.Section, n.Path)
		var children []string
		for _, c := range n.Children {
			children = append(children, anchors.ID(tr.Section, c.Path))
		}
		list := func(ids []string) string {
			if len(ids) == 0 {
				return "none"
			}
			return strings.Join(ids, " ")
		}
		listed = append(listed, by[id]...)
		code, stdout, stderr := textAt(t, id)
		if code != 0 || stderr != "" {
			t.Fatalf("%s: exit %d, stderr %q", id, code, stderr)
		}
		lines := strings.SplitN(stdout, "\n", 8)
		if len(lines) != 8 {
			t.Fatalf("%s: %q; want 7 lines and meta.yaml's", id, stdout)
		}
		sum, err := anchors.Hash(lines[1])
		switch {
		case err != nil:
			t.Errorf("%s: %v", id, err)
		case lines[0] != id || lines[1] != n.Text || lines[2] != "":
			t.Errorf("%s: printed %q, %q, %q; want the ID, its own text, an empty line", id, lines[0], lines[1], lines[2])
		case lines[3] != "sha256: "+sum || sum != n.SHA256:
			t.Errorf("%s: %q; the printed text hashes to %s", id, lines[3], sum)
		case lines[4] != "children: "+list(children):
			t.Errorf("%s: %q; want children: %s", id, lines[4], list(children))
		case lines[5] != "comments: "+list(by[id]):
			t.Errorf("%s: %q; want comments: %s", id, lines[5], list(by[id]))
		case lines[6] != "meta.yaml: "+meta41Path || lines[7] != metaYAML:
			t.Errorf("%s: %q then\n%s\nwant meta.yaml's path and its lines as stored", id, lines[6], lines[7])
		}

		code, stdout, stderr = textAt(t, "--json", id)
		var got struct {
			Anchor, Text, SHA256 string
			Children, Comments   []string
			MetaPath             string `json:"meta_path"`
			Meta                 map[string]any
		}
		if err := json.Unmarshal([]byte(stdout), &got); code != 0 || stderr != "" || err != nil || strings.Count(stdout, "\n") != 1 {
			t.Fatalf("%s --json: exit %d, stderr %q, %v: %q", id, code, stderr, err, stdout)
		}
		if got.Anchor != id || got.Text != n.Text || got.SHA256 != n.SHA256 || strings.Join(got.Children, " ") != strings.Join(children, " ") ||
			got.Children == nil || got.Comments == nil || strings.Join(got.Comments, " ") != strings.Join(by[id], " ") ||
			got.MetaPath != meta41Path || !slices.Equal(slices.Sorted(maps.Keys(got.Meta)), slices.Sorted(maps.Keys(keys))) {
			t.Errorf("%s --json: %+v; want meta's keys %q", id, got, slices.Sorted(maps.Keys(keys)))
		}
	}
	_, _, comments := commentsByParagraph(t)
	var all []string
	for _, c := range comments {
		if c.Kind == parse.Comment {
			all = append(all, anchors.ID("1024.41", c.Path))
		}
	}
	if len(all) != 63 || !slices.Equal(listed, all) {
		t.Errorf("the comments lines list %d comments, %q; want the slice's 63 in document order", len(listed), listed)
	}
}

// TestTextPrintsEveryComment: for each of Supplement I's 91 comment anchors
// on 1024.41 (63 comments, 28 sub-items), text exits 0 and prints its ID,
// exactly its own text, an empty line, a sha256 that is anchors.Hash of the
// printed text, its sub-items' IDs (or none), no comments line, and
// supplement-i/41's meta.yaml path and lines as stored. --json exits 0 and
// gives supplement-i/41's meta.yaml path and no comments key; its other
// values are not checked here.
func TestTextPrintsEveryComment(t *testing.T) {
	_, tr, comments := commentsByParagraph(t)
	if len(comments) != 91 {
		t.Fatalf("the slice has %d comment anchors; want 91", len(comments))
	}
	metaYAML := string(repoFile(t, metaSuppPath))
	for _, n := range comments {
		id := anchors.ID(tr.AnchorSection(), n.Path)
		var children []string
		for _, c := range n.Children {
			children = append(children, anchors.ID(tr.AnchorSection(), c.Path))
		}
		list := "none"
		if len(children) > 0 {
			list = strings.Join(children, " ")
		}
		code, stdout, stderr := textAt(t, id)
		if code != 0 || stderr != "" {
			t.Fatalf("%s: exit %d, stderr %q", id, code, stderr)
		}
		lines := strings.SplitN(stdout, "\n", 7)
		if len(lines) != 7 {
			t.Fatalf("%s: %q; want 6 lines and meta.yaml's", id, stdout)
		}
		sum, err := anchors.Hash(lines[1])
		switch {
		case err != nil:
			t.Errorf("%s: %v", id, err)
		case lines[0] != id || lines[1] != n.Text || lines[2] != "":
			t.Errorf("%s: printed %q, %q, %q; want the ID, its own text, an empty line", id, lines[0], lines[1], lines[2])
		case lines[3] != "sha256: "+sum || sum != n.SHA256:
			t.Errorf("%s: %q; the printed text hashes to %s", id, lines[3], sum)
		case lines[4] != "children: "+list:
			t.Errorf("%s: %q; want children: %s", id, lines[4], list)
		case lines[5] != "meta.yaml: "+metaSuppPath || lines[6] != metaYAML:
			t.Errorf("%s: %q then\n%s\nwant supplement-i/41's meta.yaml path and its lines as stored", id, lines[5], lines[6])
		}
		code, stdout, _ = textAt(t, "--json", id)
		if code != 0 || strings.Contains(stdout, `"comments"`) || !strings.Contains(stdout, `"meta_path":"`+metaSuppPath+`"`) {
			t.Errorf("%s --json: exit %d, %s", id, code, stdout)
		}
	}
}

// TestTextPrintsNothingMoreThanAsked: a lead-in's output holds its own text
// and its children's IDs, never a child's text; 1024-41-b-2's lacks (i)'s.
// 1024-41-b-2-i's holds its comment's ID and lacks that comment's heading.
func TestTextPrintsNothingMoreThanAsked(t *testing.T) {
	code, stdout, _ := textAt(t, "1024-41-b-2")
	if code != 0 || strings.Contains(stdout, "(i) Requirements.") || !strings.Contains(stdout, "\nchildren: 1024-41-b-2-i 1024-41-b-2-ii\n") {
		t.Errorf("exit %d, stdout:\n%s", code, stdout)
	}
	code, stdout, _ = textAt(t, "1024-41-b-2-i")
	if code != 0 || strings.Contains(stdout, "Foreclosure sale not scheduled") || !strings.Contains(stdout, "\ncomments: 1024-41-b-2-i-interp-1\n") {
		t.Errorf("exit %d, stdout:\n%s", code, stdout)
	}
	for _, dir := range []string{"1024.41", "supplement-i/41"} {
		tr, nodes := committedTree(t, dir)
		for _, n := range nodes {
			if n.Kind == parse.Heading {
				continue
			}
			_, stdout, _ := textAt(t, anchors.ID(tr.AnchorSection(), n.Path))
			for _, c := range n.Children {
				if strings.Contains(stdout, c.Text) && !strings.Contains(n.Text, c.Text) {
					t.Errorf("%s's output holds its child's text %q", anchors.ID(tr.AnchorSection(), n.Path), c.Text)
				}
			}
		}
	}
}

// TestTextRoundTripsSHA256Text: the 91 printed own texts of 1024.41,
// joined in document order under the section heading as decision 13 joins
// them (anchors.SHA256Text), hash to meta.yaml's sha256_text: nothing is
// missing or doubled. So do Supplement I's: the 91 printed comment and
// sub-item texts, with the 35 comment headings, which are no anchors and
// so are read from tree.json (the owner's F5), under the slice's heading,
// joined as the owner's F4 call joins them, hash to supplement-i/41's
// sha256_text.
func TestTextRoundTripsSHA256Text(t *testing.T) {
	for _, src := range []struct{ dir, meta string }{{"1024.41", meta41Path}, {"supplement-i/41", metaSuppPath}} {
		tr, nodes := committedTree(t, src.dir)
		printed := 0
		for _, n := range nodes {
			if n.Kind == parse.Heading {
				continue
			}
			id := anchors.ID(tr.AnchorSection(), n.Path)
			_, stdout, _ := textAt(t, id)
			lines := strings.SplitN(stdout, "\n", 3)
			if len(lines) < 3 {
				t.Fatalf("%s: %q; want the ID and its text line", id, stdout)
			}
			n.Text = lines[1]
			printed++
		}
		m, err := meta.Parse(repoFile(t, src.meta))
		if err != nil {
			t.Fatal(err)
		}
		if sum, err := anchors.SHA256Text(tr); err != nil || sum != m.SHA256Text || printed != 91 {
			t.Errorf("%s: the %d printed texts give sha256_text %s, %v; meta.yaml says %s", src.dir, printed, sum, err, m.SHA256Text)
		}
	}
}

// TestTextPrintsTheCiteOnlyAnchors (plan step 9, ADR 0017): through the
// source table, for each anchor of 1024.30 and 1024.31 (9 and 23), text
// exits 0 and prints its ID, exactly its own text, an empty line, a sha256
// that is anchors.Hash of the printed text and tree.json's, its children's
// IDs (or none), no comments line (the corpus keeps no comments on either),
// and meta.yaml's path and lines as stored; --json has no comments key.
// The printed texts, with 1024.31's introductory paragraph read from
// tree.json (no anchor, the owner's F3), joined as decision 13 joins them,
// hash to each meta.yaml's sha256_text. Some are also pinned by value:
// 1024-30-c's children, 1024-31-day's own text and sha256,
// 1024-31-successor-in-interest's five children.
func TestTextPrintsTheCiteOnlyAnchors(t *testing.T) {
	for _, src := range []struct {
		dir  string
		want int
	}{{"1024.30", 9}, {"1024.31", 23}} {
		tr, nodes := committedTree(t, src.dir)
		metaPath := "sources/ecfr/title-12/" + src.dir + "/meta.yaml"
		metaYAML := string(repoFile(t, metaPath))
		printed := 0
		for _, n := range nodes {
			if !n.Kind.Anchor() {
				continue
			}
			printed++
			id := anchors.ID(tr.Section, n.Path)
			var children []string
			for _, c := range n.Children {
				children = append(children, anchors.ID(tr.Section, c.Path))
			}
			list := "none"
			if len(children) > 0 {
				list = strings.Join(children, " ")
			}
			code, stdout, stderr := textAt(t, id)
			lines := strings.SplitN(stdout, "\n", 7)
			if code != 0 || stderr != "" || len(lines) != 7 {
				t.Fatalf("%s: exit %d, stderr %q, stdout %q; want 0 and 6 lines and meta.yaml's", id, code, stderr, stdout)
			}
			sum, err := anchors.Hash(lines[1])
			switch {
			case err != nil:
				t.Errorf("%s: %v", id, err)
			case lines[0] != id || lines[1] != n.Text || lines[2] != "":
				t.Errorf("%s: printed %q, %q, %q; want the ID, its own text, an empty line", id, lines[0], lines[1], lines[2])
			case lines[3] != "sha256: "+sum || sum != n.SHA256:
				t.Errorf("%s: %q; the printed text hashes to %s", id, lines[3], sum)
			case lines[4] != "children: "+list:
				t.Errorf("%s: %q; want children: %s", id, lines[4], list)
			case lines[5] != "meta.yaml: "+metaPath || lines[6] != metaYAML:
				t.Errorf("%s: %q then\n%s\nwant meta.yaml's path and its lines as stored, and no comments line", id, lines[5], lines[6])
			}
			n.Text = lines[1]
			code, stdout, _ = textAt(t, "--json", id)
			if code != 0 || strings.Contains(stdout, `"comments"`) || !strings.Contains(stdout, `"meta_path":"`+metaPath+`"`) {
				t.Errorf("%s --json: exit %d, %s", id, code, stdout)
			}
		}
		m, err := meta.Parse(repoFile(t, metaPath))
		if err != nil {
			t.Fatal(err)
		}
		if sum, err := anchors.SHA256Text(tr); err != nil || sum != m.SHA256Text || printed != src.want {
			t.Errorf("%s: the %d printed texts give sha256_text %s, %v; meta.yaml says %s", src.dir, printed, sum, err, m.SHA256Text)
		}
	}
	for _, tc := range []struct{ anchor, want string }{
		{"1024-30-c", "\nchildren: 1024-30-c-1 1024-30-c-2\n"},
		{"1024-30-c-1", "1024-30-c-1\n(1) "},
		{"1024-31-day", "1024-31-day\nDay means calendar day.\n\nsha256: f6858bc548238c03c1e8803f9cf28a3b893cfcc76a091805989ba4b08fef679f\nchildren: none\nmeta.yaml: "},
		{"1024-31-successor-in-interest", "\nchildren: 1024-31-successor-in-interest-1 1024-31-successor-in-interest-2 1024-31-successor-in-interest-3 1024-31-successor-in-interest-4 1024-31-successor-in-interest-5\n"},
	} {
		if code, stdout, stderr := textAt(t, tc.anchor); code != 0 || stderr != "" || !strings.Contains(stdout, tc.want) {
			t.Errorf("%s: exit %d, stderr %q, stdout %q; want 0 and %q", tc.anchor, code, stderr, stdout, tc.want)
		}
	}
}

// TestTextRefusesWhatIsNoAnchor: through the source table, a section's own
// ID, 1024.31's introductory paragraph, which has none, a term in another
// case, a label with no term, an interp segment under 1024.30 or 1024.31,
// where the corpus keeps no comments, a label under a definition that has
// none, and a comment number the slice doesn't hold are no anchor (exit 1;
// round 1, §5); a string that names no source, an ID made from the slice's
// own name (supplement-i-41) among them, exits 2.
func TestTextRefusesWhatIsNoAnchor(t *testing.T) {
	for _, tc := range []struct {
		anchor string
		code   int
		say    string
	}{
		{"1024-41-b-2-i-interp-99", 1, `no anchor "1024-41-b-2-i-interp-99" in supplement-i/41`},
		{"1024-30", 1, `no anchor "1024-30" in 1024.30`},
		{"1024-30-z", 1, `no anchor "1024-30-z" in 1024.30`},
		{"1024-31", 1, `no anchor "1024-31" in 1024.31`},
		{"1024-31-Day", 1, `no anchor "1024-31-Day" in 1024.31`},
		{"1024-31-intro", 1, `no anchor "1024-31-intro" in 1024.31`},
		{"1024-31-1", 1, `no anchor "1024-31-1" in 1024.31`},
		{"1024-31-day-1", 1, `no anchor "1024-31-day-1" in 1024.31`},
		{"1024-41", 1, `no anchor "1024-41" in 1024.41`},
		{"1024-31-interp-1", 1, `no anchor "1024-31-interp-1" in 1024.31`},
		{"1024-30-a-interp-1", 1, `no anchor "1024-30-a-interp-1" in 1024.30`},
		{"1024.41(b)(2)(i)(B)", 2, "names no source"},
		{"supplement-i-41-b-interp-1", 2, "names no source"},
	} {
		code, stdout, stderr := textAt(t, tc.anchor)
		if code != tc.code || stdout != "" || !strings.Contains(stderr, tc.say) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want %d, %q", tc.anchor, code, stdout, stderr, tc.code, tc.say)
		}
	}
}

// TestOperativeOnTheCommittedCorpus (plan step 10, ADR 0019): through the
// source table (Corpus), 1024.41's operative anchors are its committed
// tree's anchors that anchors.Operative calls operative, in document
// order, then supplement-i/41's; 1024.30 and 1024.31 are cite-only and
// refused.
func TestOperativeOnTheCommittedCorpus(t *testing.T) {
	var want []string
	for _, dir := range []string{"1024.41", "supplement-i/41"} {
		tr, nodes := committedTree(t, dir)
		for _, n := range nodes {
			if !n.Kind.Anchor() {
				continue
			}
			if ok, err := anchors.Operative(n); err != nil || ok {
				want = append(want, anchors.ID(tr.AnchorSection(), n.Path))
			}
		}
	}
	got, err := Corpus(repoRoot).Operative("1024.41")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, a := range got {
		ids = append(ids, a.ID)
	}
	if !slices.Equal(ids, want) || len(ids) != wantOperative {
		t.Errorf("Operative(1024.41): %d anchors, %v\nwant the %d of the committed trees, %v", len(ids), ids, wantOperative, want)
	}
	for _, name := range []string{"1024.30", "1024.31"} {
		if got, err := Corpus(repoRoot).Operative(name); got != nil || !errors.Is(err, lookup.ErrCiteOnly) {
			t.Errorf("Operative(%s): %d anchors, %v; want ErrCiteOnly", name, len(got), err)
		}
	}
}

// wantOperative is how many operative anchors 1024.41 and its 41()
// comments hold as committed: the eval draws its seeds from among them.
const wantOperative = 163
