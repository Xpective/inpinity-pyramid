package replay

import (
	"encoding/binary"
	"errors"
)

// SourceCheckpoint must come from the host's independently authenticated
// header/checkpoint. A digest alone does not establish finality or membership.
type SourceCheckpoint struct {
	Chain            string
	Genesis, AppHash Hash
	Height           int64
}

func (c SourceCheckpoint) valid() bool {
	return len(c.Chain) > 0 && len(c.Chain) <= 128 && c.Genesis != (Hash{}) && c.AppHash != (Hash{}) && c.Height > 0
}

// sourceRecord is private: adapters must verify owning-store membership and
// interpret the value before calling it. It binds the evidence to a source
// checkpoint; the replay path still uses the stable source operation ID.
func sourceRecord(c SourceCheckpoint, kind string, id Hash, sourceValue Hash) (Record, error) {
	if !c.valid() || sourceValue == (Hash{}) {
		return Record{}, errors.New("source checkpoint or value")
	}
	var height [8]byte
	binary.BigEndian.PutUint64(height[:], uint64(c.Height))
	r := Record{Kind: kind, ID: id, Evidence: digest(6, []byte(c.Chain), c.Genesis[:], c.AppHash[:], height[:], []byte(kind), id[:], sourceValue[:])}
	if _, err := key(r); err != nil {
		return Record{}, err
	}
	return r, nil
}

// A closure receipt has two stable identities. Both must be registered
// together. The same receipt is bound once so a mixed pair fails closed.
func sourceClosure(c SourceCheckpoint, keeper, journal, receipt Hash) ([2]Record, error) {
	var out [2]Record
	if !c.valid() || keeper == (Hash{}) || journal == (Hash{}) || receipt == (Hash{}) || keeper == journal {
		return out, errors.New("closure source identity")
	}
	var height [8]byte
	binary.BigEndian.PutUint64(height[:], uint64(c.Height))
	evidence := digest(7, []byte(c.Chain), c.Genesis[:], c.AppHash[:], height[:], keeper[:], journal[:], receipt[:])
	out = [2]Record{{Kind: "claim-keeper-close", ID: keeper, Evidence: evidence}, {Kind: "claim-journal-close", ID: journal, Evidence: evidence}}
	return out, nil
}
