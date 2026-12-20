package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	cmt "github.com/cometbft/cometbft/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	pyramid "github.com/xpective/inpinity-pyramid/chain/x/pyramid/module"
)

// The Python observer and the pinned Go dependencies must agree on the
// draft leaf encoding and the exact fields committed by consensus_hash.
func TestRuleWindowVectors(t *testing.T) {
	var fixture struct {
		Module   uint64 `json:"pyramid_module_version"`
		Version  int    `json:"manifest_version"`
		Manifest string `json:"manifest_sha256"`
		Leaf     string `json:"leaf_encoding_version"`
		Leaves   []struct {
			Input  [4]uint64
			SHA256 string
		}
		Params []struct {
			Bytes int64 `json:"max_bytes"`
			Gas   int64 `json:"max_gas"`
			Hash  string
		}
	}
	raw, err := os.ReadFile("testdata/rules_v1.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &fixture))
	require.Equal(t, pyramid.AppModule{}.ConsensusVersion(), fixture.Module)
	require.Equal(t, "inpinity.slot.v1", fixture.Leaf)
	manifest, err := os.ReadFile("../../artifacts/genesis/manifest.json")
	require.NoError(t, err)
	var m struct {
		Schema int `json:"schema_version"`
	}
	require.NoError(t, json.Unmarshal(manifest, &m))
	require.Equal(t, 1, m.Schema)
	require.Equal(t, m.Schema, fixture.Version)
	hash := sha256.Sum256(manifest)
	require.Equal(t, fixture.Manifest, hex.EncodeToString(hash[:]))
	require.Len(t, fixture.Leaves, 3)
	for _, v := range fixture.Leaves {
		a := v.Input
		require.LessOrEqual(t, a[2], uint64(9))
		require.LessOrEqual(t, a[3], uint64(9))
		got, err := merkle.SlotLeafHash(a[0], a[1], byte(a[2]), byte(a[3]))
		require.NoError(t, err)
		require.Equal(t, v.SHA256, hex.EncodeToString(got[:]))
	}
	require.Len(t, fixture.Params, 4)
	for _, v := range fixture.Params {
		var params cmt.ConsensusParams
		params.Block.MaxBytes, params.Block.MaxGas = v.Bytes, v.Gas
		require.Equal(t, v.Hash, hex.EncodeToString(params.Hash()))
	}
}
