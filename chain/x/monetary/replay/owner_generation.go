package replay

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const OwnerGenerationOperationLimit = 8192
const ownerGenerationBytes = 64 * 1024 * 1024

// A detached signature proves possession of this key, not its historical
// authorization. The host must authenticate the registered key and intent
// semantics before publication. Raw is the original signed intent bytes.
type OwnerSignedOperation struct{ Raw, PublicKey, Signature []byte }
type OwnerGenerationAnchor struct {
	Seal, Manifest, Root Hash
	Count                uint64
}
type OwnerGeneration struct {
	Scope          OwnerHistoryScope
	Previous       OwnerGenerationAnchor
	Manifest, Root Hash
	Count          uint64
	Operations     []OwnerSignedOperation
}

func ownerGenerationName(seal Hash) string {
	return "owner-generation-" + hex.EncodeToString(seal[:]) + ".json"
}
func ownerGenerationRaw(g OwnerGeneration) ([]byte, Hash, error) {
	if !ownerHistoryScope(g.Scope) || g.Manifest == (Hash{}) || g.Root == (Hash{}) || g.Count > CompactArchiveLimit || g.Operations == nil || len(g.Operations) > OwnerGenerationOperationLimit {
		return nil, Hash{}, errors.New("owner generation scope")
	}
	if g.Previous != (OwnerGenerationAnchor{}) && (g.Previous.Seal == (Hash{}) || g.Previous.Manifest == (Hash{}) || g.Previous.Root == (Hash{}) || g.Previous.Count >= g.Count) {
		return nil, Hash{}, errors.New("owner generation predecessor")
	}
	raw, e := json.Marshal(g)
	if e != nil {
		return nil, Hash{}, e
	}
	if len(raw) > ownerGenerationBytes {
		return nil, Hash{}, errors.New("owner generation size")
	}
	return raw, sha256.Sum256(append([]byte("inpinity.owner-generation.v1\x00"), raw...)), nil
}
func sameOwnerScope(a, b OwnerHistoryScope) bool {
	return a.Chain == b.Chain && a.Genesis == b.Genesis && bytes.Equal(a.Custody, b.Custody)
}
func verifyOwnerSignedOperations(scope OwnerHistoryScope, a *CompactArchive, ops []OwnerSignedOperation) error {
	if ops == nil || len(ops) > OwnerGenerationOperationLimit {
		return errors.New("owner signed operation bound")
	}
	expected := map[Hash]Record{}
	for _, l := range a.leaves {
		if l.record.Kind == "hybrid-owner-operation" {
			if len(expected) >= OwnerGenerationOperationLimit {
				return errors.New("owner operation roster bound")
			}
			expected[l.record.ID] = l.record
		}
	}
	if len(expected) != len(ops) {
		return errors.New("owner signed operation roster")
	}
	var last Hash
	for i, op := range ops {
		if len(op.Raw) == 0 || len(op.Raw) > OwnerPayloadRowBytes || len(op.PublicKey) != ed25519.PublicKeySize || len(op.Signature) != ed25519.SignatureSize || !ed25519.Verify(op.PublicKey, op.Raw, op.Signature) {
			return errors.New("owner operation signature")
		}
		h := sha256.Sum256(op.Raw)
		if i > 0 && bytes.Compare(last[:], h[:]) >= 0 {
			return errors.New("owner operation order")
		}
		last = h
		r, e := OwnerOperationRecord(scope, h)
		if e != nil || expected[r.ID] != r {
			return errors.New("owner operation digest")
		}
		delete(expected, r.ID)
	}
	return nil
}

// Open only a host-retained seal. A page manifest alone is not a complete
// generation; it may have been published before a crash. No latest pointer
// discovery, key registration, or historical pruning is performed here.
func OpenOwnerGeneration(dir string, scope OwnerHistoryScope, anchor OwnerGenerationAnchor) (OwnerGeneration, *CompactArchive, []OwnerPayload, error) {
	var empty OwnerGeneration
	fail := func(e error) (OwnerGeneration, *CompactArchive, []OwnerPayload, error) { return empty, nil, nil, e }
	if e := privateArchiveDir(dir); e != nil {
		return fail(e)
	}
	if anchor.Seal == (Hash{}) {
		return fail(errors.New("missing generation seal"))
	}
	raw, e := readArchiveFile(filepath.Join(dir, ownerGenerationName(anchor.Seal)), ownerGenerationBytes)
	if e != nil {
		return fail(e)
	}
	var g OwnerGeneration
	if e = json.Unmarshal(raw, &g); e != nil {
		return fail(e)
	}
	canonical, seal, e := ownerGenerationRaw(g)
	if e != nil || !bytes.Equal(raw, canonical) || seal != anchor.Seal || !sameOwnerScope(scope, g.Scope) || g.Manifest != anchor.Manifest || g.Root != anchor.Root || g.Count != anchor.Count {
		return fail(errors.New("owner generation anchor"))
	}
	a, m, e := OpenPagedArchive(dir, g.Manifest, g.Root, g.Count)
	if e != nil {
		return fail(e)
	}
	if m.Parent != g.Previous.Manifest {
		return fail(errors.New("owner generation parent"))
	}
	rows, e := OpenOwnerPayloads(dir, scope, a, g.Root)
	if e != nil {
		return fail(e)
	}
	if e = verifyOwnerSignedOperations(scope, a, g.Operations); e != nil {
		return fail(e)
	}
	return g, a, rows, nil
}

// Publish only an append-only, complete generation. Full old identities,
// evidence and signed envelopes must remain unchanged. The seal is LAST;
// interrupted page or payload writes may resume only with matching bytes.
// A trusted coordinator must persist the returned seal independently.
func PublishOwnerGeneration(dir string, scope OwnerHistoryScope, previous OwnerGenerationAnchor, a *CompactArchive, rows []OwnerPayload, ops []OwnerSignedOperation) (OwnerGenerationAnchor, error) {
	var empty OwnerGenerationAnchor
	if e := privateArchiveDir(dir); e != nil {
		return empty, e
	}
	if a == nil {
		return empty, errors.New("nil generation archive")
	}
	if e := VerifyOwnerPayloads(scope, a, a.Root(), rows); e != nil {
		return empty, e
	}
	if e := verifyOwnerSignedOperations(scope, a, ops); e != nil {
		return empty, e
	}
	m, e := a.Manifest(previous.Manifest)
	if e != nil {
		return empty, e
	}
	pin, e := ManifestPin(m)
	if e != nil {
		return empty, e
	}
	if previous != (OwnerGenerationAnchor{}) {
		old, oldArchive, _, e := OpenOwnerGeneration(dir, scope, previous)
		if e != nil {
			return empty, e
		}
		if e = ReviewArchiveExtension(oldArchive, a, previous.Manifest, m); e != nil {
			return empty, e
		}
		next := map[Hash]OwnerSignedOperation{}
		for _, op := range ops {
			next[sha256.Sum256(op.Raw)] = op
		}
		for _, op := range old.Operations {
			n, ok := next[sha256.Sum256(op.Raw)]
			if !ok || !bytes.Equal(n.Raw, op.Raw) || !bytes.Equal(n.PublicKey, op.PublicKey) || !bytes.Equal(n.Signature, op.Signature) {
				return empty, errors.New("historical operation envelope changed")
			}
		}
	}
	g := OwnerGeneration{Scope: scope, Previous: previous, Manifest: pin, Root: a.Root(), Count: m.Count, Operations: ops}
	raw, seal, e := ownerGenerationRaw(g)
	if e != nil {
		return empty, e
	}
	anchor := OwnerGenerationAnchor{seal, pin, a.Root(), m.Count}
	// Reuse already committed components only after their exact independent
	// verification. No overwrite or automatic repair of damaged components.
	if _, e = os.Lstat(filepath.Join(archiveDir(dir, pin), manifestName)); os.IsNotExist(e) {
		if _, e = SavePagedArchive(dir, a, previous.Manifest, nil); e != nil {
			return empty, e
		}
	} else if e != nil {
		return empty, e
	}
	if _, _, e = OpenPagedArchive(dir, pin, a.Root(), m.Count); e != nil {
		return empty, e
	}
	if _, e = os.Lstat(filepath.Join(dir, ownerPayloadName(a.Root()))); os.IsNotExist(e) {
		if e = SaveOwnerPayloads(dir, scope, a, a.Root(), rows); e != nil {
			return empty, e
		}
	} else if e != nil {
		return empty, e
	}
	if _, e = OpenOwnerPayloads(dir, scope, a, a.Root()); e != nil {
		return empty, e
	}
	if e = publishArchiveFile(dir, ownerGenerationName(seal), raw); e != nil {
		return empty, e
	}
	return anchor, nil
}
