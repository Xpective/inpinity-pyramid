package stateproof

import (
	"bytes"
	"fmt"
	cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
	"github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
	"math"
)

// BundleTimeHead is an independently authenticated H/H+1 observation.
// This accepts only the V23 disposable fixture namespace. It authenticates
// neither the headers, their freshness, use receipts nor the wallet itself.
type BundleTimeHead struct {
	ChainID, GenesisHash                 string
	StateHeight, HeaderHeight, BlockTime int64
	AppHash                              []byte
}

func VerifyBundleTime(h BundleTimeHead, family, publication string, root, selected Evidence) (commitment.BundleRegistration, error) {
	fail := func() (commitment.BundleRegistration, error) {
		return commitment.BundleRegistration{}, fmt.Errorf("invalid bundle time proof")
	}
	if !hashOK(h.GenesisHash) || h.GenesisHash == fmt.Sprintf("%064x", 0) || len(h.AppHash) != 32 || bytes.Equal(h.AppHash, make([]byte, 32)) || h.StateHeight < 1 || h.StateHeight == math.MaxInt64 || h.HeaderHeight != h.StateHeight+1 || h.BlockTime < 1 || !hashOK(family) || !hashOK(publication) {
		return fail()
	}
	for i, v := range []Evidence{root, selected} {
		p := family
		if i == 1 {
			p = publication
		}
		key := []byte("publication/" + p)
		if !bytes.Equal(key, v.Key) || len(v.Value) == 0 || len(v.Value) > 4096 || v.Proof == nil || len(v.Proof.Ops) != 2 {
			return fail()
		}
		if v.Proof.Ops[0].Type != storetypes.ProofOpIAVLCommitment || v.Proof.Ops[1].Type != storetypes.ProofOpSimpleMerkleCommitment {
			return fail()
		}
		for _, op := range v.Proof.Ops {
			if len(op.Data) == 0 || len(op.Data) > 4*1024*1024 {
				return fail()
			}
		}
		path := cmtmerkle.KeyPath{}.AppendKey([]byte("public_bundle_anchor_fixture"), cmtmerkle.KeyEncodingURL).AppendKey(key, cmtmerkle.KeyEncodingHex)
		if rootmulti.DefaultProofRuntime().VerifyValue(v.Proof, h.AppHash, path.String(), v.Value) != nil {
			return fail()
		}
	}
	return commitment.VerifyBundleTimeRecords(root.Value, selected.Value, h.ChainID, family, publication, h.StateHeight, h.BlockTime)
}
