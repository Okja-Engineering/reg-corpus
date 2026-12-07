package registry

import "errors"

// MarshalRecord is not built yet (plan step 15).
func MarshalRecord(r Record) ([]byte, error) {
	return nil, errors.New("registry: MarshalRecord: not built yet (plan step 15)")
}

// BlindSample is not built yet (plan step 15).
func BlindSample(rs []*Record) Sample { return Sample{} }
