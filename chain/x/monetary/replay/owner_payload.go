package replay

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
)

const OwnerPayloadLimit = 4096
const OwnerPayloadRowBytes = 4096
const ownerPayloadFileBytes = 24 * 1024 * 1024

// OwnerPayload preserves the canonical closed row bytes, not just a digest.
// A separately authenticated dedicated owner history archive is mandatory.
type OwnerPayload struct {
	ClaimID string
	Row     []byte
}

// VerifyOwnerPayloads requires exactly one payload per closed identity in
// the dedicated archive. Operation identities do not require row payloads.
// The typed caller validates row semantics before export and after restore.
func VerifyOwnerPayloads(scope OwnerHistoryScope, archive *CompactArchive, root Hash, rows []OwnerPayload) error {
	if !ownerHistoryScope(scope) || archive == nil || archive.Root() != root || len(rows) > OwnerPayloadLimit || rows == nil {
		return errors.New("owner payload scope")
	}
	expected := map[Hash]Record{}
	for _, l := range archive.leaves {
		switch l.record.Kind {
		case "hybrid-owner-close":
			if len(expected) >= OwnerPayloadLimit {
				return errors.New("owner payload count")
			}
			expected[l.record.ID] = l.record
		case "hybrid-owner-operation":
			op, err := OwnerOperationRecord(scope, l.record.Evidence)
			if err != nil || op != l.record {
				return errors.New("owner operation scope")
			}
		default:
			return errors.New("not a dedicated owner archive")
		}
	}
	if len(expected) != len(rows) {
		return errors.New("owner payload roster")
	}
	for i, row := range rows {
		if len(row.Row) == 0 || len(row.Row) > OwnerPayloadRowBytes || (i > 0 && rows[i-1].ClaimID >= row.ClaimID) {
			return errors.New("owner payload ordering or size")
		}
		record, err := OwnerClosedRecord(scope, row.ClaimID, sha256.Sum256(row.Row))
		if err != nil {
			return err
		}
		if expected[record.ID] != record {
			return errors.New("owner payload identity or digest")
		}
		delete(expected, record.ID)
	}
	return nil
}

func ownerPayloadName(root Hash) string {
	return "owner-payloads-" + hex.EncodeToString(root[:]) + ".json"
}

// One bounded immutable payload bundle per independently retained root.
// No pruning, no consensus file IO, and no claim authorization.
func SaveOwnerPayloads(dir string, scope OwnerHistoryScope, archive *CompactArchive, root Hash, rows []OwnerPayload) error {
	if err := privateArchiveDir(dir); err != nil {
		return err
	}
	if err := VerifyOwnerPayloads(scope, archive, root, rows); err != nil {
		return err
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	if len(raw) > ownerPayloadFileBytes {
		return errors.New("owner payload file bound")
	}
	return publishArchiveFile(dir, ownerPayloadName(root), raw)
}

func OpenOwnerPayloads(dir string, scope OwnerHistoryScope, archive *CompactArchive, root Hash) ([]OwnerPayload, error) {
	if err := privateArchiveDir(dir); err != nil {
		return nil, err
	}
	raw, err := readArchiveFile(filepath.Join(dir, ownerPayloadName(root)), ownerPayloadFileBytes)
	if err != nil {
		return nil, err
	}
	var rows []OwnerPayload
	if err = json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	canonical, err := json.Marshal(rows)
	if err != nil || !bytes.Equal(raw, canonical) {
		return nil, errors.New("noncanonical owner payloads")
	}
	if err = VerifyOwnerPayloads(scope, archive, root, rows); err != nil {
		return nil, err
	}
	return rows, nil
}
