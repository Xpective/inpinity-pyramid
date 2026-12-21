package app

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"

	"cosmossdk.io/log/v2"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	"github.com/stretchr/testify/require"
	pyramidmerkle "github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

type productionGenesisManifest struct {
	SchemaVersion      uint32 `json:"schema_version"`
	N                  uint64 `json:"N"`
	CompleteRows       uint64 `json:"genesis_complete_rows"`
	SlotCount          uint64 `json:"genesis_slot_count"`
	PiSHA256           string `json:"pi_dec_sha256"`
	PhiSHA256          string `json:"phi_dec_sha256"`
}

func productionGenesisArtifactsDir(t *testing.T) string {
	t.Helper()

	_, sourceFile, _, ok := goruntime.Caller(0)
	require.True(t, ok, "test source path must be available")

	repositoryRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	return filepath.Join(repositoryRoot, "artifacts", "genesis")
}

func loadProductionGenesis(t *testing.T) (*pyramidtypes.GenesisState, *pyramidtypes.ValidatedGenesis) {
	t.Helper()

	artifactsDir := productionGenesisArtifactsDir(t)

	manifestBytes, err := os.ReadFile(filepath.Join(artifactsDir, "manifest.json"))
	require.NoError(t, err, "read production Genesis manifest")

	var manifest productionGenesisManifest
	require.NoError(t, json.Unmarshal(manifestBytes, &manifest), "decode production Genesis manifest")

	require.Equal(t, uint32(1), manifest.SchemaVersion)
	require.Equal(t, uint64(1_000_000), manifest.N)
	require.Equal(t, uint64(1_000), manifest.CompleteRows)
	require.Equal(t, uint64(1_000_000), manifest.SlotCount)

	piGzip, err := os.ReadFile(filepath.Join(artifactsDir, "pi_dec.bin.gz"))
	require.NoError(t, err, "read compressed Pi artifact")
	phiGzip, err := os.ReadFile(filepath.Join(artifactsDir, "phi_dec.bin.gz"))
	require.NoError(t, err, "read compressed Phi artifact")

	piDigits, err := readProductionDigits(piGzip, manifest.N)
	require.NoError(t, err, "decompress Pi artifact")
	phiDigits, err := readProductionDigits(phiGzip, manifest.N)
	require.NoError(t, err, "decompress Phi artifact")

	require.Equal(t, manifest.N, uint64(len(piDigits)))
	require.Equal(t, manifest.N, uint64(len(phiDigits)))

	piHash := sha256.Sum256(piDigits)
	phiHash := sha256.Sum256(phiDigits)
	require.Equal(t, manifest.PiSHA256, hex.EncodeToString(piHash[:]), "Pi artifact checksum")
	require.Equal(t, manifest.PhiSHA256, hex.EncodeToString(phiHash[:]), "Phi artifact checksum")

	root, err := pyramidmerkle.GenesisRoot(piDigits, phiDigits, manifest.SlotCount)
	require.NoError(t, err, "calculate production Genesis Merkle root")
	// This is the previously cross-checked Python/Go production fixture.
	// It remains a draft test vector and does not freeze the Merkle protocol.
	require.Equal(
		t,
		"ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356",
		hex.EncodeToString(root[:]),
		"production Merkle root must match the recorded cross-language draft fixture",
	)

	genesis := &pyramidtypes.GenesisState{
		SchemaVersion:               manifest.SchemaVersion,
		PiIntegerPart:               "3",
		PhiIntegerPart:              "1",
		GenesisCompleteRows:         manifest.CompleteRows,
		GenesisSlotCount:            manifest.SlotCount,
		PiDigitsGzip:                piGzip,
		PhiDigitsGzip:               phiGzip,
		PiDigitsUncompressedLength:  uint64(len(piDigits)),
		PhiDigitsUncompressedLength: uint64(len(phiDigits)),
		PiDigitsSha256:              piHash[:],
		PhiDigitsSha256:             phiHash[:],
		GenesisSlotRoot:             root[:],
	}

	validated, err := pyramidtypes.ValidateGenesisState(genesis)
	require.NoError(t, err, "validate complete production Genesis payload")

	return genesis, validated
}

func readProductionDigits(compressed []byte, expectedLength uint64) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}

	digits, readErr := io.ReadAll(io.LimitReader(reader, int64(expectedLength)+1))
	closeErr := reader.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return digits, nil
}

func newPyramidGenesisTestApp(t *testing.T) (*App, dbm.DB) {
	t.Helper()

	db := dbm.NewMemDB()
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	appOptions := simtestutil.AppOptionsMap{
		flags.FlagHome: t.TempDir(),
	}
	chainApp := New(
		log.NewNopLogger(),
		db,
		true,
		appOptions,
		baseapp.SetChainID("inpinity-pyramid-production-genesis-test"),
	)

	return chainApp, db
}

func initGenesisAllowEmptyValidatorSet(t *testing.T, chainApp *App, genesisState GenesisState) {
	t.Helper()

	ctx := chainApp.NewContextLegacy(true, cmtproto.Header{Height: 0})
	_, err := chainApp.ModuleManager.InitGenesis(ctx, chainApp.AppCodec(), genesisState)
	if err != nil {
		require.True(
			t,
			strings.Contains(err.Error(), "validator set is empty after InitGenesis"),
			"unexpected application genesis initialization error: %v",
			err,
		)
	}
}

func exportPyramidGenesis(t *testing.T, chainApp *App) (*pyramidtypes.GenesisState, []byte) {
	t.Helper()

	ctx := chainApp.NewContextLegacy(true, cmtproto.Header{Height: 0})
	exportedState, err := chainApp.ModuleManager.ExportGenesisForModules(
		ctx,
		chainApp.AppCodec(),
		[]string{},
	)
	require.NoError(t, err, "export application module genesis")

	pyramidJSON, found := exportedState[pyramidtypes.ModuleName]
	require.True(t, found, "application export must include Pyramid genesis")

	var exported pyramidtypes.GenesisState
	require.NoError(t, chainApp.AppCodec().UnmarshalJSON(pyramidJSON, &exported))
	return &exported, pyramidJSON
}

func assertProductionGenesisEquivalent(
	t *testing.T,
	expected *pyramidtypes.ValidatedGenesis,
	actualGenesis *pyramidtypes.GenesisState,
) {
	t.Helper()

	actual, err := pyramidtypes.ValidateGenesisState(actualGenesis)
	require.NoError(t, err, "exported production Genesis must validate")

	require.Equal(t, expected.PiDigits, actual.PiDigits, "canonical Pi digits")
	require.Equal(t, expected.PhiDigits, actual.PhiDigits, "canonical Phi digits")
	require.Equal(t, expected.GenesisSlotRoot, actual.GenesisSlotRoot, "Genesis Merkle root")
	require.Equal(t, expected.CompleteRows, actual.CompleteRows, "complete row count")
	require.Equal(t, expected.SlotCount, actual.SlotCount, "slot count")
}

func TestAppProductionGenesisImportExportRoundTrip(t *testing.T) {
	productionGenesis, expected := loadProductionGenesis(t)

	firstApp, _ := newPyramidGenesisTestApp(t)
	firstState := firstApp.DefaultGenesis()

	productionJSON, err := firstApp.AppCodec().MarshalJSON(productionGenesis)
	require.NoError(t, err, "marshal production Pyramid genesis with the app codec")
	firstState[pyramidtypes.ModuleName] = productionJSON

	initGenesisAllowEmptyValidatorSet(t, firstApp, firstState)
	firstExport, firstExportJSON := exportPyramidGenesis(t, firstApp)
	assertProductionGenesisEquivalent(t, expected, firstExport)

	// Import the exported Pyramid payload into a fresh application instance.
	secondApp, _ := newPyramidGenesisTestApp(t)
	secondState := secondApp.DefaultGenesis()
	secondState[pyramidtypes.ModuleName] = firstExportJSON

	initGenesisAllowEmptyValidatorSet(t, secondApp, secondState)
	secondExport, secondJSON := exportPyramidGenesis(t, secondApp)
	assertProductionGenesisEquivalent(t, expected, secondExport)
	assertProductionGenesisEquivalent(t, expected, firstExport)

	require.Equal(t, firstExport.GenesisSlotRoot, secondExport.GenesisSlotRoot)
	require.JSONEq(t, string(firstExportJSON), string(secondJSON))
	for _, exported := range []*pyramidtypes.GenesisState{firstExport, secondExport} {
		require.Equal(t, uint64(999999), exported.PiDigitsUncompressedLength)
		require.Equal(t, uint64(999999), exported.PhiDigitsUncompressedLength)
	}
}
