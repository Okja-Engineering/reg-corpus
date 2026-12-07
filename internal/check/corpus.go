package check

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/okja-engineering/reg-corpus/internal/lookup"
	"github.com/okja-engineering/reg-corpus/internal/registry"
)

// record is one record file, a registry record or a staged one, parsed
// once: its path, the ID its name holds, its bytes and their sha256, and
// the Record, or the schema's problems (F16: a file the schema refuses
// still gets the byte-level rules).
type record struct {
	path string
	id   registry.ID
	body []byte
	sha  string
	r    *registry.Record // nil when the schema refuses it, or it can't be read
	ps   []registry.Problem
	err  error // it couldn't be read
}

// corpusData is what the rules read, parsed once by prepare: the L0 index,
// the registry's records (registry/records/<ID>.yaml regular files), the
// staged records (what registry.StagedIDs accepts), the inventory files,
// and verify.log.
type corpusData struct {
	ix          *lookup.Index
	records     []*record
	byID        map[registry.ID]*record // registry records by the ID their name holds
	staged      []*record
	stagedByID  map[registry.ID]*record
	stagingErrs []registry.Problem // entries StagedIDs refuses
	inventories map[string]*inventoryFile
	log         *registry.Log
	logErr      *registry.SchemaError
	logMissing  bool // no registry/verify.log entry at all
}

// inventoryFile is one registry/inventory/*.yaml regular file, parsed.
type inventoryFile struct {
	inv *registry.Inventory // nil when the schema refuses it
	ps  []registry.Problem
}

func newRecord(p string, id registry.ID, e entry) *record {
	rec := &record{path: p, id: id, body: e.body, err: e.err}
	if e.err != nil {
		return rec
	}
	h := sha256.Sum256(e.body)
	rec.sha = hex.EncodeToString(h[:])
	r, err := registry.ParseRecord(e.body)
	var se *registry.SchemaError
	switch {
	case err == nil:
		rec.r = r
	case errors.As(err, &se):
		rec.ps = se.Problems
	}
	return rec
}

// prepare gives the snapshot the source table and the mode, and parses
// what the rules read.
func (s *Snapshot) prepare(corpus func(string) lookup.Corpus, mode Mode) {
	s.corpus, s.mode = corpus, mode
	c := &corpusData{byID: map[registry.ID]*record{}, stagedByID: map[registry.ID]*record{}, inventories: map[string]*inventoryFile{}}
	c.ix = corpus(s.l0Root).Index()
	for _, p := range slices.Sorted(maps.Keys(s.registry)) {
		e := s.registry[p]
		switch {
		case e.kind != regular:
		case path.Dir(p) == recordsDir:
			if id, ok := registry.RecordFileID(path.Base(p)); ok {
				rec := newRecord(p, id, e)
				c.records = append(c.records, rec)
				c.byID[id] = rec
			}
		case path.Dir(p) == inventoryDir && strings.HasSuffix(p, ".yaml") && e.err == nil:
			f := &inventoryFile{}
			inv, err := registry.ParseInventory(e.body)
			var se *registry.SchemaError
			switch {
			case err == nil:
				f.inv = inv
			case errors.As(err, &se):
				f.ps = se.Problems
			}
			c.inventories[p] = f
		}
	}
	if e, ok := s.registry[verifyLog]; !ok {
		c.logMissing = true
		c.log = &registry.Log{}
	} else {
		var body []byte
		if e.kind == regular && e.err == nil {
			body = e.body
		}
		log, err := registry.ParseLog(body)
		c.log = log
		errors.As(err, &c.logErr)
	}
	if s.staging != nil {
		ents := make([]fs.DirEntry, len(s.staging))
		for i, n := range s.staging {
			ents[i] = dirEntry{n}
		}
		ids, err := registry.StagedIDs(ents)
		var se *registry.SchemaError
		if errors.As(err, &se) {
			c.stagingErrs = se.Problems
		}
		for _, id := range ids {
			for _, n := range s.staging {
				if n.name == string(id)+".yaml" {
					rec := newRecord(stagingDir+"/"+n.name, id, n.entry)
					c.staged = append(c.staged, rec)
					c.stagedByID[id] = rec
				}
			}
		}
	}
	s.parsed = c
}
