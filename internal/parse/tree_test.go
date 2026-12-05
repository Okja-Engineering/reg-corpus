// The tree's JSON form. internal/parse owns it; each node's sha256 is empty,
// and so absent, until internal/anchors fills it (plan step 5), which
// writes tree.json; a comment heading of Supplement I has none (plan step
// 8, ADR 0016: the owner's F5).
package parse_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/parse"
)

func TestTreeJSON(t *testing.T) {
	data := []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<DIV8 N=\"0.1\" TYPE=\"SECTION\">\n<HEAD>§ 0.1 Head.</HEAD>\n" +
		"<P>(a) <I>Head</I>—(1) <I>Head.</I> (i) Text (<I>2</I>).</P>\n<P>(A)(<I>1</I>) Text.</P>\n<CITA TYPE=\"N\">[Cite]\n</CITA>\n</DIV8>\n")
	tree, err := parse.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(tree)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"section":"0.1","heading":"§ 0.1 Head.","citation":"[Cite]\n","children":[` +
		`{"path":["a"],"kind":"letter","para":1,"heading":"Head","text":"(a) Head—","children":[` +
		`{"path":["a","1"],"kind":"number","para":1,"heading":"Head.","text":"(1) Head. ","children":[` +
		`{"path":["a","1","i"],"kind":"roman","para":1,"text":"(i) Text (2).","children":[` +
		`{"path":["a","1","i","A"],"kind":"capital","para":2,"text":"(A)","children":[` +
		`{"path":["a","1","i","A","1"],"kind":"italic","para":2,"text":"(1) Text."}]}]}]}]}]}`
	if string(got) != want {
		t.Errorf("JSON =\n%s\nwant\n%s", got, want)
	}

	var back parse.Tree
	if err := json.Unmarshal(got, &back); err != nil {
		t.Fatal(err)
	}
	tree.Note = nil // not in tree.json (ADR 0018)
	if !reflect.DeepEqual(&back, tree) {
		t.Errorf("JSON round trip differs")
	}
}

func TestKindText(t *testing.T) {
	for k, name := range map[parse.Kind]string{
		parse.Letter: "letter", parse.Number: "number", parse.Roman: "roman", parse.Capital: "capital", parse.Italic: "italic",
		parse.Heading: "heading", parse.Comment: "comment", parse.SubItem: "subitem",
		parse.Definition: "definition", parse.Intro: "intro",
	} {
		if got := k.String(); got != name {
			t.Errorf("Kind(%d).String() = %q, want %q", int(k), got, name)
		}
	}
	var k parse.Kind
	if err := json.Unmarshal([]byte(`"bold"`), &k); err == nil {
		t.Errorf("unmarshal of an unknown kind succeeded")
	}
	for _, k := range []parse.Kind{-1, 10} {
		if _, err := json.Marshal(k); err == nil {
			t.Errorf("marshal of Kind(%d) succeeded", int(k))
		}
		if got, want := k.String(), fmt.Sprintf("Kind(%d)", int(k)); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}

// TestTreeJSONOmits: a section with no CITA has no "citation", a node
// with no children has no "children", a node with no sha256 no "sha256",
// and a section, which interprets none, no "interprets".
func TestTreeJSONOmits(t *testing.T) {
	tree, err := parse.Parse(section("(a) text."))
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(tree)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"section":"0.1","heading":"Head.","children":[{"path":["a"],"kind":"letter","para":1,"text":"(a) text."}]}`
	if string(got) != want {
		t.Errorf("JSON =\n%s\nwant\n%s", got, want)
	}
}

// TestNoteIsTheCitationNote (ADR 0018): Note is the root's citation note
// (<CITA>) as ParseAs read it, verbatim, for every form: a section's, which
// Citation also holds; 1024.31's in the definitions form; and for a slice
// of Supplement I the whole appendix's one note, which Citation leaves out.
// No note is nil and an empty one "", so the two differ. Note is not in
// tree.json.
func TestNoteIsTheCitationNote(t *testing.T) {
	str := func(n *string) string {
		if n == nil {
			return "nil"
		}
		return fmt.Sprintf("%q", *n)
	}
	withNote := func(note string) []byte {
		return []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<DIV8 N=\"0.1\" TYPE=\"SECTION\">\n<HEAD>Head.</HEAD>\n<P>(a) text.</P>\n" + note + "\n</DIV8>\n")
	}
	parsed := func(data []byte, as parse.As) *parse.Tree {
		t.Helper()
		tree, err := parse.ParseAs(data, as)
		if err != nil {
			t.Fatal(err)
		}
		return tree
	}
	for _, tc := range []struct {
		name     string
		tree     *parse.Tree
		note     string
		citation string
	}{
		{"a section's note", parsed(withNote("<CITA TYPE=\"N\">[Cite]\n</CITA>"), parse.As{}), `"[Cite]\n"`, "[Cite]\n"},
		{"a section with no note", parsed(section("(a) text."), parse.As{}), "nil", ""},
		{"an empty note", parsed(withNote("<CITA></CITA>"), parse.As{}), `""`, ""},
		{"1024.31's note, in the definitions form", parse31(t), str(&parse31(t).Citation), parse31(t).Citation},
		{"the appendix's note, for its slice", must(parseSupp(t, readSupp(t))), `"[78 FR 10887, Feb. 14, 2013, as amended at 78 FR 44717, July 24, 2013; 78 FR 60438, Oct. 1, 2013; 78 FR 63004, 63005, Oct. 23, 2013; 81 FR 72376, Oct. 19, 2016; 82 FR 30948, July 5, 2017; 86 FR 34900, June 30, 2021; 88 FR 16542, Mar. 20, 2023; 90 FR 20793, May 16, 2025]\n"`, ""},
	} {
		if got := str(tc.tree.Note); got != tc.note || tc.tree.Citation != tc.citation {
			t.Errorf("%s: Note %s, Citation %q; want %s and %q", tc.name, got, tc.tree.Citation, tc.note, tc.citation)
		}
		b, err := json.Marshal(tc.tree)
		if err != nil {
			t.Fatal(err)
		}
		var keys map[string]json.RawMessage
		if err := json.Unmarshal(b, &keys); err != nil {
			t.Fatal(err)
		}
		for k := range keys {
			if k != "section" && k != "interprets" && k != "heading" && k != "citation" && k != "children" {
				t.Errorf("%s: tree.json has the key %q", tc.name, k)
			}
		}
	}
	if parse31(t).Citation == "" {
		t.Errorf("1024.31 has no citation note")
	}
}

func must(tree *parse.Tree, err error) *parse.Tree {
	if err != nil {
		panic(err)
	}
	return tree
}
