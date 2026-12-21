package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	cmtversion "github.com/cometbft/cometbft/version"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
)

type genesisContract struct {
	Schema     string
	Production json.RawMessage
	Versions   map[string]uint64
	Cases      []struct {
		Slots              uint64
		Pi, Phi, Root      string
		PiHash, PhiHash    string
	}
	Replay struct {
		Start     int64
		InvalidTx string
		Heights   []int64
	}
}

func readContract(t *testing.T) genesisContract {
	t.Helper()
	raw, err := os.ReadFile("testdata/genesis_contract_v1.json")
	require.NoError(t, err)
	var contract genesisContract
	require.NoError(t, json.Unmarshal(raw, &contract))
	require.Equal(t, "inpinity.genesis-contract.v1", contract.Schema)
	return contract
}

func TestGenesisContractCorpus(t *testing.T) {
	c := readContract(t)
	manifest, err := os.ReadFile("../../artifacts/genesis/manifest.json")
	require.NoError(t, err)
	require.JSONEq(t, string(manifest), string(c.Production))
	require.Equal(t, map[string]uint64{"genesis": 1, "app": 0, "block": cmtversion.BlockProtocol, "pyramid": 1}, c.Versions)
	require.Len(t, c.Cases, 3)
	for _, v := range c.Cases {
		root, err := merkle.GenesisRoot([]byte(v.Pi), []byte(v.Phi), v.Slots)
		require.NoError(t, err)
		require.Equal(t, v.Root, hex.EncodeToString(root[:]))
		pi := sha256.Sum256([]byte(v.Pi[:v.Slots-1]))
		phi := sha256.Sum256([]byte(v.Phi[:v.Slots-1]))
		require.Equal(t, v.PiHash, hex.EncodeToString(pi[:]))
		require.Equal(t, v.PhiHash, hex.EncodeToString(phi[:]))
	}
}
