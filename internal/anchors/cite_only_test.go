// 1024.30 and 1024.31, the cite-only sections (R1, R1a; plan step 9, ADR
// 0017): BuildAs hashes each anchor, 1024.31 read as definitions, its
// introductory paragraph no anchor (the owner's F3), with no sha256 of its
// own (the chief of staff's C3) but counted in text.md and sha256_text
// (F3); every hash agrees with an independent oracle's.
package anchors_test

import (
	"bytes"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/meta"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// The oracle's values: testdata/oracle_cite_only.py (Python's standard
// library only: the raw XML read with xml.etree, not the Go parser, and
// decision 13's normalization written there) prints them from the two
// stored raw XML files; its header says how to run it.
const (
	oracle30Text = "93afe8fe8152fdc7b4f174506149d957aaa4fbe63a9bf150faf4e0214dbbe160"
	oracle31Text = "6336413122f16d4c5d048d2e729679d91539106d906cc4f7f2eab07b47954c15"
	// oracle31Intro is the sha256 of 1024.31's introductory paragraph's
	// normalized own text, which tree.json doesn't hold.
	oracle31Intro = "e931071dec97c351c1b6ffb2e16b35af780fc1eb5962208a6fa954e393b850ae"
)

// oracle30 is each of 1024.30's 9 nodes' sha256, by anchor ID.
var oracle30 = map[string]string{
	"1024-30-a":   "f0734b22013c33430a76dc0fbf492ef29b01c024e8c39b610c0fff980aa69e78",
	"1024-30-b":   "d57a6ddff58c0729c3644153e31dc2b973534ffa116c77b4bebd22679285238a",
	"1024-30-b-1": "d656b32633b4ff0c195177144c74b75c71ff0f5ba687cc045cf9ebfc2c1a4da0",
	"1024-30-b-2": "e58ec128ea2e141a06ee19f136184a3e2b32f33341a92d9fa20b0e5f4972c61a",
	"1024-30-b-3": "35dfde5fd9ed05e15957d698ea71f6b346cf757d4c5203fc4094e173eb10a538",
	"1024-30-c":   "b9901bfcc2b8e02ff171f86235d0340aaa370c123c2d5dce1be8f6a0ffe6b044",
	"1024-30-c-1": "e7c1baf562c3d78278bbfc42a7bb6db0adc5f3ec5e1a336b9bd49c3fa827fe46",
	"1024-30-c-2": "517989273210aa4bade9bbaa49c0af06906434264be5c7c6be5560047b9b4dba",
	"1024-30-d":   "c9c17c1f9c30b4c9c77c4d9987524a25a84c7ee40d0294d4d093cb82bbffc073",
}

// oracle31 is each of 1024.31's 23 anchors' sha256, by anchor ID.
var oracle31 = map[string]string{
	"1024-31-confirmed-successor-in-interest": "96b01018a6ba9a4e0fb5305c7fe5fac5a8ba52678d346b92f39c30e4e30f35d9",
	"1024-31-consumer-reporting-agency":       "720874ee1f37ff2d0f6800f0b56bef23e61bf048b573814ee5e723af86c01e82",
	"1024-31-day":                             "f6858bc548238c03c1e8803f9cf28a3b893cfcc76a091805989ba4b08fef679f",
	"1024-31-delinquency":                     "23337ce08a027717543f25b2ac3900779b2a4fea4a2300aeca65493f44195c55",
	"1024-31-hazard-insurance":                "7ee1e17af8c6c53f42547e739e5ef37489885d2df3ba35e0e26a1ed84ff6b20d",
	"1024-31-loss-mitigation-application":     "72c0d877055d3b109fc1aec36c778ec88b570a820617918b1a2d4ee1badf0d2b",
	"1024-31-loss-mitigation-option":          "d6646d92f7cb7714d385e8224f027969cdd7a7be8b02e09eb43b0310f0ed6261",
	"1024-31-master-servicer":                 "a068b3c31800fc4275bc895f78f69e2b8466f4cd15aed4971b3c140ad37d023b",
	"1024-31-mortgage-loan":                   "7432ef45162f111438c2f7db1d475303ae5ec450087dd8c6ac724c9a8f89607d",
	"1024-31-qualified-written-request":       "06d48bfec7896ef3e561704b7b0dd86b65268735afd66e26f904e822394d3d06",
	"1024-31-qualified-written-request-1":     "63ffc94f4cc56176f6b858230155a6bbe0344a6f6dd02b3630a1678a072833f8",
	"1024-31-qualified-written-request-2":     "ed0a04fb5f2c6afd8e9286b6e5f1fb99522b636aece77bc06fae7024e98954c1",
	"1024-31-reverse-mortgage-transaction":    "61fdc0ad57f901fc1828acddce93f2d4deffc5b01ba9bf080b3b5c17da81195c",
	"1024-31-service-provider":                "869a90eb91f03c8a07362a68f280e8d46175422df28ab8e8efb2c624e6351d60",
	"1024-31-subservicer":                     "e64a0e213e9f040d0ba2309bee1ce2576cef5371c30988ede91a3be636f9ffcf",
	"1024-31-successor-in-interest":           "d90546b79a037e3a14bf6a2a96ae16e4d62bf6cff1ae35e3acf86e504fd175c9",
	"1024-31-successor-in-interest-1":         "7e39b3607c6289ae1f578d18241698a33fddd3430c50b894940f4374763f5a09",
	"1024-31-successor-in-interest-2":         "458e03cf942604585549a7250c0faf7c29e2e95f3876638496b4d1236ce8b72d",
	"1024-31-successor-in-interest-3":         "f9f440215f13edf0f4bb8e28fb2aae7bf925dc4f4205074be4ec9b1a121fe723",
	"1024-31-successor-in-interest-4":         "73b065a1865bd2084a5dc931bca2fc126ff5f2d24f8eb828de9a99d4bfed2953",
	"1024-31-successor-in-interest-5":         "e1005238756dda1e1b83413754febf346cd1888350be04870e1cc919642e25f6",
	"1024-31-transferee-servicer":             "8defd11e65366fe4d7554dfee1712921ae23828a7462b94641a1ef00c3017be3",
	"1024-31-transferor-servicer":             "8e2a3c2bea29949d777c2725900a52d338a5d7be64580f55f58977c64851c3d7",
}

// The forms the source table reads the two sections in.
var (
	as30 = parse.As{}
	as31 = parse.As{Form: parse.Definitions}
)

func buildAs(t *testing.T, raw string, as parse.As) *anchors.Derived {
	t.Helper()
	d, err := anchors.BuildAs(readRepo(t, raw), as)
	if err != nil {
		t.Fatalf("BuildAs(%s, %+v): %v", raw, as, err)
	}
	return d
}

// TestCiteOnlyAgreesWithTheOracle: both sections' sha256_text and every
// anchor's sha256 equal the oracle's; 1024.31's introductory paragraph has
// none in the tree, and its own text hashes to the oracle's value.
func TestCiteOnlyAgreesWithTheOracle(t *testing.T) {
	for _, c := range []struct {
		raw    string
		as     parse.As
		text   string
		anchor map[string]string
	}{
		{raw30, as30, oracle30Text, oracle30},
		{raw31, as31, oracle31Text, oracle31},
	} {
		d := buildAs(t, c.raw, c.as)
		if string(d.SHA256Text) != c.text {
			t.Errorf("%s: sha256_text = %s, want the oracle's %s", c.raw, d.SHA256Text, c.text)
		}
		got := map[string]string{}
		for _, n := range walk(d.Tree.Children) {
			if !n.Kind.Anchor() {
				if n.SHA256 != "" {
					t.Errorf("%s: %s has sha256 %q, want none", c.raw, anchors.Name(d.Tree, n), n.SHA256)
				}
				continue
			}
			got[anchors.ID(d.Tree.AnchorSection(), n.Path)] = n.SHA256
		}
		if len(got) != len(c.anchor) {
			t.Errorf("%s: %d anchors, want %d", c.raw, len(got), len(c.anchor))
		}
		for id, want := range c.anchor {
			if got[id] != want {
				t.Errorf("%s sha256 = %q, want the oracle's %s", id, got[id], want)
			}
		}
	}
	intro := buildAs(t, raw31, as31).Tree.Children[0]
	if h, err := anchors.Hash(intro.Text); err != nil || h != oracle31Intro {
		t.Errorf("the introductory paragraph's own text hashes to %s, %v; want the oracle's %s", h, err, oracle31Intro)
	}
}

// TestCiteOnlyOperative: 1024.30 has 9 nodes, 8 of them operative: all but
// (c), a heading then its children. 1024.31's 23 anchors are all
// operative, a definition's lead being its term; its introductory
// paragraph, no anchor, gets no verdict.
func TestCiteOnlyOperative(t *testing.T) {
	for _, c := range []struct {
		raw           string
		as            parse.As
		nodes, anchor int
		not           []string
	}{
		{raw30, as30, 9, 8, []string{"1024-30-c"}},
		{raw31, as31, 24, 23, nil},
	} {
		d := buildAs(t, c.raw, c.as)
		nodes := walk(d.Tree.Children)
		op := 0
		var not []string
		for _, n := range nodes {
			ok, err := anchors.Operative(n)
			switch {
			case !n.Kind.Anchor():
				if err == nil {
					t.Errorf("%s: Operative gave a verdict on %s", c.raw, anchors.Name(d.Tree, n))
				}
			case err != nil:
				t.Errorf("%s: %v", c.raw, err)
			case ok:
				op++
			default:
				not = append(not, anchors.ID(d.Tree.AnchorSection(), n.Path))
			}
		}
		if len(nodes) != c.nodes || op != c.anchor || len(not) != len(c.not) || len(not) > 0 && not[0] != c.not[0] {
			t.Errorf("%s: %d nodes, %d operative, not %v; want %d, %d and %v", c.raw, len(nodes), op, not, c.nodes, c.anchor, c.not)
		}
	}
}

// TestTheIntroductoryParagraph: a message names it "the introductory
// paragraph of 1024.31" (the chief of staff's Q5), and its own text and
// the 23 anchors', joined as decision 13 joins them, hash to sha256_text.
func TestTheIntroductoryParagraph(t *testing.T) {
	d := buildAs(t, raw31, as31)
	intro := d.Tree.Children[0]
	if intro.Kind != parse.Intro || len(intro.Path) != 0 {
		t.Fatalf("the first node is %s %v, want the introductory paragraph", intro.Kind, intro.Path)
	}
	if got := anchors.Name(d.Tree, intro); got != "the introductory paragraph of 1024.31" {
		t.Errorf("Name = %q", got)
	}
	var paras []string
	for _, n := range walk(d.Tree.Children) {
		paras = append(paras, n.Text) // each node of 1024.31 is a <P> of its own
	}
	if h, err := anchors.Hash(anchors.JoinSection(d.Tree.Heading, paras)); err != nil || h != oracle31Text {
		t.Errorf("the introductory paragraph and the anchors joined hash to %s, %v; want sha256_text %s", h, err, oracle31Text)
	}
}

// TestCommittedCiteOnlyFilesAreTheBuild: 1024.30's and 1024.31's committed
// tree.json and text.md are, byte for byte, what BuildAs makes from the
// stored raw XML in the form the source table reads each in, and each
// meta.yaml's sha256_text is BuildAs's (M6).
func TestCommittedCiteOnlyFilesAreTheBuild(t *testing.T) {
	for _, c := range []struct {
		dir, raw string
		as       parse.As
	}{
		{dir30, raw30, as30},
		{dir31, raw31, as31},
	} {
		d := buildAs(t, c.raw, c.as)
		if got := readRepo(t, c.dir+"/tree.json"); !bytes.Equal(got, d.TreeJSON) {
			t.Errorf("%s/tree.json is not what BuildAs makes from %s", c.dir, c.raw)
		}
		if got := readRepo(t, c.dir+"/text.md"); !bytes.Equal(got, d.TextMD) {
			t.Errorf("%s/text.md is not what BuildAs makes from %s", c.dir, c.raw)
		}
		m, err := meta.Parse(readRepo(t, c.dir+"/meta.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if m.SHA256Text != d.SHA256Text {
			t.Errorf("%s/meta.yaml sha256_text = %q, want %q", c.dir, m.SHA256Text, d.SHA256Text)
		}
	}
}

// TestKindAnchor: every kind is an anchor but a comment heading and an
// introductory paragraph.
func TestKindAnchor(t *testing.T) {
	for k := parse.Letter; k <= parse.Intro; k++ {
		if got, want := k.Anchor(), k != parse.Heading && k != parse.Intro; got != want {
			t.Errorf("%s.Anchor() = %v, want %v", k, got, want)
		}
	}
}

// TestNameAndOperativeAgreeWithKindAnchor: parse.Kind.Anchor is the one
// test of an anchor (ADR 0017), and Name and Operative agree with it. For a
// node of every kind, Name gives its anchor ID exactly when its kind is an
// anchor's, and Operative gives a verdict exactly then; a node of another
// kind is named for what it is, a comment heading by the ID of the
// paragraph it names and the introductory paragraph by its section. Every
// node has the path ["b"], the introductory paragraph too, though the
// parser gives it an empty one: with a path, lead's refusal of a node with
// none can't hide whether Operative refuses it for its kind. The test shows
// agreement only: code that lists the same kinds in place of Anchor()
// passes it too.
func TestNameAndOperativeAgreeWithKindAnchor(t *testing.T) {
	tree := &parse.Tree{Section: "1024.31"}
	for k := parse.Letter; k <= parse.Intro; k++ {
		n := &parse.Node{Kind: k, Path: []string{"b"}, Text: k.Label("b") + " Text."}
		if k == parse.Definition {
			n.Heading, n.Text = "Day", "Day means x."
		}
		id := anchors.ID(tree.AnchorSection(), n.Path)
		name := anchors.Name(tree, n)
		_, err := anchors.Operative(n)
		if (name == id) != k.Anchor() || (err == nil) != k.Anchor() {
			t.Errorf("a %s node: Name %q, Operative's error %v; Anchor() %v", k, name, err, k.Anchor())
		}
		switch k {
		case parse.Heading:
			if name != "the heading on "+id {
				t.Errorf("a comment heading's Name = %q", name)
			}
		case parse.Intro:
			if name != "the introductory paragraph of 1024.31" {
				t.Errorf("an introductory paragraph's Name = %q", name)
			}
		}
	}
}

// TestOperativeOfADefinition: a definition, built by hand, is operative
// only when something follows its term and the one space or dash after it
// (spec "Definitions", Operative anchor; ADR 0017), and Operative refuses
// one with no term, or whose own text doesn't start with its term.
func TestOperativeOfADefinition(t *testing.T) {
	def := func(term, text string) *parse.Node {
		return &parse.Node{Kind: parse.Definition, Path: []string{"day"}, Heading: term, Text: text}
	}
	for _, c := range []struct {
		n    *parse.Node
		want bool
	}{
		{def("Day", "Day means calendar day."), true},
		{def("Day", "Day"), false},
		{def("Day", "Day "), false},
		{def("Day", "Day-"), false},
		{def("Day", "Day --"), true},
	} {
		if got, err := anchors.Operative(c.n); err != nil || got != c.want {
			t.Errorf("Operative(term %q, text %q) = %v, %v; want %v", c.n.Heading, c.n.Text, got, err, c.want)
		}
	}
	for _, n := range []*parse.Node{
		def("", "Day means x."),
		def("Night", "Day means x."),
	} {
		if got, err := anchors.Operative(n); err == nil {
			t.Errorf("Operative(term %q, text %q) = %v, nil; want an error", n.Heading, n.Text, got)
		}
	}
}
