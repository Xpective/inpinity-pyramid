package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

const restoreChain = "inpinity-pyramid-production-genesis-test"

type recoveryEntry struct {
	Key   []byte
	Value []byte
}

// Copy only a quiescent synthetic application DB. No node home or keys.
func recoveryImage(t *testing.T, db dbm.DB) []byte {
	t.Helper()
	it, err := db.Iterator(nil, nil)
	require.NoError(t, err)
	defer func() { require.NoError(t, it.Close()) }()
	var entries []recoveryEntry
	for ; it.Valid(); it.Next() {
		entries = append(entries, recoveryEntry{bytes.Clone(it.Key()), bytes.Clone(it.Value())})
	}
	require.NoError(t, it.Error())
	require.NotEmpty(t, entries)
	raw, err := json.Marshal(entries)
	require.NoError(t, err)
	return raw
}

func restoreImage(raw []byte, expected [32]byte) (dbm.DB, error) {
	if sha256.Sum256(raw) != expected {
		return nil, errors.New("application image digest mismatch")
	}
	var entries []recoveryEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, errors.New("empty application image")
	}
	var last []byte
	for _, entry := range entries {
		if bytes.Compare(entry.Key, last) <= 0 || entry.Value == nil {
			return nil, errors.New("invalid or unordered application entries")
		}
		last = entry.Key
	}
	db := dbm.NewMemDB()
	for _, entry := range entries {
		if err := db.Set(entry.Key, entry.Value); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	return db, nil
}

func TestPyramidRecoveryImageRejectsDamage(t *testing.T) {
	raw := []byte(`[{"Key":"YQ==","Value":"Yg=="}]`)
	for _, data := range [][]byte{raw[:len(raw)-1], bytes.ReplaceAll(raw, []byte("Yg"), []byte("Yw"))} {
		db, err := restoreImage(data, sha256.Sum256(raw))
		require.ErrorContains(t, err, "digest mismatch")
		require.Nil(t, db)
	}
	for _, data := range [][]byte{[]byte("[]"), []byte(`[{"Key":"YQ==","Value":"Yg=="},{"Key":"YQ==","Value":"Yw=="}]`)} {
		db, err := restoreImage(data, sha256.Sum256(data))
		require.Error(t, err)
		require.Nil(t, db)
	}
}

func TestPyramidRecoveryAndIndependentReplay(t *testing.T) {
	genesis, expected := loadProductionGenesis(t)
	first, db := newPyramidGenesisTestApp(t)
	second, _ := newPyramidGenesisTestApp(t)
	config := simtestutil.DefaultStartUpConfig()
	defer func() { require.NoError(t, config.DB.Close()) }()
	validators, err := config.ValidatorSet()
	require.NoError(t, err)
	account := config.GenesisAccounts[0]
	state, err := simtestutil.GenesisStateWithValSet(first.AppCodec(), first.DefaultGenesis(),
		validators, []authtypes.GenesisAccount{account.GenesisAccount},
		banktypes.Balance{Address: account.GetAddress().String(), Coins: account.Coins})
	require.NoError(t, err)
	state[pyramidtypes.ModuleName] = first.AppCodec().MustMarshalJSON(genesis)
	payload, err := json.Marshal(state)
	require.NoError(t, err)
	fixture := readContract(t).Replay
	require.Equal(t, []int64{3, 99, 101, 110}, fixture.Heights)
	invalid, err := hex.DecodeString(fixture.InvalidTx)
	require.NoError(t, err)
	require.NotEmpty(t, invalid)
	codes := make(map[int64]uint32)
	start := time.Unix(fixture.Start, 0).UTC()
	for _, instance := range []*App{first, second} {
		params := *simtestutil.DefaultConsensusParams
		_, err := instance.InitChain(&abci.RequestInitChain{
			ChainId: restoreChain, InitialHeight: 1, Time: start,
			AppStateBytes: bytes.Clone(payload), ConsensusParams: &params,
		})
		require.NoError(t, err)
	}

	step := func(instance *App, height int64) []byte {
		t.Helper()
		var txs [][]byte
		if slices.Contains(fixture.Heights, height) {
			txs = [][]byte{bytes.Clone(invalid)}
		}
		response, err := instance.FinalizeBlock(&abci.RequestFinalizeBlock{
			Height: height, Time: start.Add(time.Duration(height) * time.Second),
			NextValidatorsHash: validators.Hash(),
			Txs:                txs,
		})
		require.NoError(t, err, "finalize height %d", height)
		require.Len(t, response.TxResults, len(txs))
		if len(txs) > 0 {
			code := response.TxResults[0].Code
			require.NotZero(t, code)
			if want, ok := codes[height]; ok {
				require.Equal(t, want, code, "rejection at %d", height)
			}
			codes[height] = code
		}
		hash := bytes.Clone(response.AppHash)
		require.Len(t, hash, sha256.Size)
		_, err = instance.Commit()
		require.NoError(t, err)
		require.Equal(t, height, instance.LastBlockHeight())
		require.Equal(t, hash, instance.LastCommitID().Hash, "commit height %d", height)
		ctx := instance.NewUncachedContext(true, cmtproto.Header{Height: height})
		root, err := instance.PyramidKeeper.GenesisSlotRoot.Get(ctx)
		require.NoError(t, err)
		require.Equal(t, expected.GenesisSlotRoot[:], root)
		assertBankSupply(t, instance)
		return hash
	}
	const checkpoint int64 = 100
	for height := int64(1); height <= checkpoint; height++ {
		require.Equal(t, step(first, height), step(second, height), "first divergence at height %d", height)
	}

	checkCommittedPyramidRoutes(t, first)
	image := recoveryImage(t, db)
	pin := sha256.Sum256(image)
	versions := first.ModuleManager.GetVersionMap()
	t.Logf("checkpoint source=%s height=%d go=%s pyramid=%d genesis=%x image=%x app=%x",
		restoreChain, checkpoint, runtime.Version(), versions[pyramidtypes.ModuleName],
		sha256.Sum256(payload), pin, first.LastCommitID().Hash)
	rehearseCreatorUpgrade(t, image, pin, expected, step)
	path := filepath.Join(t.TempDir(), "application.json")
	require.NoError(t, os.WriteFile(path, image, 0o600))
	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	fresh, err := restoreImage(saved, pin)
	require.NoError(t, err)
	defer func() { require.NoError(t, fresh.Close()) }()
	require.Equal(t, pin, sha256.Sum256(recoveryImage(t, fresh)))
	restored := New(log.NewNopLogger(), fresh, true,
		simtestutil.AppOptionsMap{flags.FlagHome: t.TempDir()}, baseapp.SetChainID(restoreChain))
	require.Equal(t, checkpoint, restored.LastBlockHeight())
	require.Equal(t, first.LastCommitID(), restored.LastCommitID())
	require.Equal(t, versions, restored.ModuleManager.GetVersionMap())
	assertBankSupply(t, restored)
	exported, _ := exportPyramidGenesis(t, restored)
	assertProductionGenesisEquivalent(t, expected, exported)
	for height := checkpoint + 1; height <= checkpoint+10; height++ {
		want := step(first, height)
		require.Equal(t, want, step(second, height), "independent height %d", height)
		require.Equal(t, want, step(restored, height), "restored height %d", height)
	}
	t.Log("PASS idea 212: all account balances match bank supply across both replays and restore")
	t.Log("PASS independent ABCI replay 1..110, image restored at 100, continuation 101..110")
}
