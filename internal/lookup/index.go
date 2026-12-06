package lookup

import (
	"errors"

	"github.com/okja-engineering/reg-corpus/internal/anchors"
	"github.com/okja-engineering/reg-corpus/internal/parse"
)

// Stubs for the red commit: the API the tests use, with no behaviour.

var (
	ErrRefused  = errors.New("lookup: stub")
	ErrCiteOnly = errors.New("lookup: stub")
)

type Refusal struct {
	Source, Dir string
	Err         error
}

type Resolved struct {
	ID      string
	Node    *parse.Node
	Doc     *anchors.Document
	Source  string
	LeadIns []string
}

type Index struct{}

func (c Corpus) Index() *Index { return &Index{} }

func (ix *Index) Refused() []Refusal { return nil }

func (ix *Index) Resolve(id string) (Resolved, error) { return Resolved{}, errors.New("stub") }

func (ix *Index) Operative(name string) ([]string, error) { return nil, nil }

func (ix *Index) Inventoried() []string { return nil }
