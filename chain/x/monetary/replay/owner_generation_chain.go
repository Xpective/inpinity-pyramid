package replay

import (
	"bytes"
	"crypto/sha256"
	"errors"
)

const OwnerGenerationChainLimit = 16

// RecoverOwnerGenerationChain verifies a bounded complete generation chain
// from independently retained first and latest anchors. It does not choose
// a latest file, authenticate a consensus checkpoint, or grant pruning.
// A single trusted reader must hold the directory stable during recovery.
func RecoverOwnerGenerationChain(dir string, scope OwnerHistoryScope, anchors []OwnerGenerationAnchor, first, latest OwnerGenerationAnchor) (OwnerGeneration, *CompactArchive, []OwnerPayload, error) {
	var empty OwnerGeneration
	fail := func(err error) (OwnerGeneration, *CompactArchive, []OwnerPayload, error) { return empty, nil, nil, err }
	if len(anchors) == 0 || len(anchors) > OwnerGenerationChainLimit || anchors[0] != first || anchors[len(anchors)-1] != latest {
		return fail(errors.New("owner generation chain anchors"))
	}
	var previous OwnerGenerationAnchor
	var prior OwnerGeneration
	var old *CompactArchive
	var rows []OwnerPayload
	for _, anchor := range anchors {
		g, a, payloads, err := OpenOwnerGeneration(dir, scope, anchor)
		if err != nil {
			return fail(err)
		}
		if g.Previous != previous {
			return fail(errors.New("owner generation chain gap"))
		}
		if old != nil {
			manifest, err := a.Manifest(previous.Manifest)
			if err != nil {
				return fail(err)
			}
			if err = ReviewArchiveExtension(old, a, previous.Manifest, manifest); err != nil {
				return fail(err)
			}
			next := map[Hash]OwnerSignedOperation{}
			for _, op := range g.Operations {
				next[sha256.Sum256(op.Raw)] = op
			}
			for _, op := range prior.Operations {
				n, ok := next[sha256.Sum256(op.Raw)]
				if !ok || !bytes.Equal(n.Raw, op.Raw) || !bytes.Equal(n.PublicKey, op.PublicKey) || !bytes.Equal(n.Signature, op.Signature) {
					return fail(errors.New("owner generation historical envelope changed"))
				}
			}
		}
		previous, prior, old, rows = anchor, g, a, payloads
	}
	return prior, old, rows, nil
}
