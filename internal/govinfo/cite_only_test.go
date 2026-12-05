// Tests for reading govinfo's CFR 2026 granules of 1024.30 and 1024.31
// (R1; plan step 9, ADR 0017), as granule_test.go reads 1024.41's: the
// bytes as served, the paragraphs they give and the hash those give.
package govinfo_test

import (
	"testing"

	"github.com/okja-engineering/reg-corpus/internal/govinfo"
	"github.com/okja-engineering/reg-corpus/internal/l0"
	"github.com/okja-engineering/reg-corpus/internal/meta"
)

// The committed granules: govinfo's CFR 2026 edition of 12 CFR 1024.30 and
// 1024.31, as govinfo served them on 2026-12-02 (UTC) through
// /link/cfr/12/1024?link-type=xml&sectionnum=30&year=2026 and
// …sectionnum=31…, redirected to /content/pkg/CFR-2026-title12-vol8/xml/
// and the file names below, during plan step 9's live run of
// regcorpus fetch --verify, which cached them; each sha256 pins the bytes
// as served. Each text is the oracle's sha256_text
// (internal/anchors/testdata/oracle_cite_only.py, from the stored eCFR
// raw XML), which is the committed meta.yaml's.
var citeOnly = []struct {
	section, granule, sha256, text string
	paragraphs                     int
}{
	{"1024.30", "testdata/CFR-2026-title12-vol8-sec1024-30.xml",
		"554a6f795518bbb97308f11b41421222d419fb42880b26a4578a5b18f34b4e87",
		"93afe8fe8152fdc7b4f174506149d957aaa4fbe63a9bf150faf4e0214dbbe160", 8},
	{"1024.31", "testdata/CFR-2026-title12-vol8-sec1024-31.xml",
		"5203b85eb06690e1888cedc0c5f7160f31a683bcd58287446e1b931d3aad408c",
		"6336413122f16d4c5d048d2e729679d91539106d906cc4f7f2eab07b47954c15", 24},
}

// TestTheCiteOnlyGranulesGiveTheOraclesSHA256Text: each committed granule
// has its pinned sha256, reads as its section's 2026 edition, gives 8
// paragraphs (1024.30) or 24 (1024.31, its introductory paragraph among
// them), and its heading and paragraphs, joined and hashed as sha256_text
// is, give the oracle's sha256_text, which is the committed meta.yaml's.
func TestTheCiteOnlyGranulesGiveTheOraclesSHA256Text(t *testing.T) {
	for _, c := range citeOnly {
		b := read(t, c.granule)
		if h := l0.SHA256Hex(b); h != c.sha256 {
			t.Fatalf("%s has sha256 %s, want %s, govinfo's bytes", c.granule, h, c.sha256)
		}
		s, err := govinfo.Read(b, c.section, govinfo.EditionDate)
		if err != nil {
			t.Fatalf("%s: %v", c.granule, err)
		}
		if s.Date != "2026-01-01" || len(s.Paragraphs) != c.paragraphs {
			t.Errorf("%s: Date %q, %d paragraphs; want 2026-01-01 and %d", c.granule, s.Date, len(s.Paragraphs), c.paragraphs)
		}
		if got := sectionText(t, s); got != c.text {
			t.Errorf("%s: sha256 of the section text = %s, want the oracle's %s", c.granule, got, c.text)
		}
		m, err := meta.Parse(read(t, "../../sources/ecfr/title-12/"+c.section+"/meta.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if string(m.SHA256Text) != c.text {
			t.Errorf("%s meta.yaml sha256_text = %s, want the oracle's %s", c.section, m.SHA256Text, c.text)
		}
	}
}
