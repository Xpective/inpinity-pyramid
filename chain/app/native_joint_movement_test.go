//go:build rarity_service

package app

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// One bounded proof for the short rehearsal. Covers selected principal
// ports and sponsor credits, not arbitrary bank writes or fee distribution.
const jointMovementStore = "joint_movement_review"

type jointMovement struct {
	Height int64
	Source, From, To, Units, Tx string
}

type jointMovements struct {
	key *storetypes.KVStoreKey
	owner, peer sdk.AccAddress
	creator *creatorClaimFixture
	vault *jointVaultFixture
	unit, fee string
	success map[int64]map[int]string
	lastHeight int64
	lastValue []byte
}

func (j *jointMovements) recordResults(height int64, txs [][]byte, results []*abci.ExecTxResult) {
	if height < 110 {
		return
	}
	j.success[height] = make(map[int]string)
	for i, result := range results {
		if result.Code == 0 {
			j.success[height][i] = vaultTxPin(txs[i])
		}
	}
}

// Install before the payment observers. A later rejection must discard
// this write along with the owning record and the underlying transfer.
func (j *jointMovements) install(a *App) {
	c, v := j.creator, j.vault
	principal := escrow.NativeVault(j.owner)
	rarity := authtypes.NewModuleAddress(money.ModuleName + "_rarity")
	hybrid := nativeFixtureAddress("joint-hybrid")
	a.BankKeeper.AppendSendRestriction(func(call context.Context, from, to sdk.AccAddress, coins sdk.Coins) (sdk.AccAddress, error) {
		var source string
		switch {
		case from.Equals(hybrid) || to.Equals(hybrid):
			source = "liquidity"
		case from.Equals(principal) || to.Equals(principal):
			source = "citizen"
		case from.Equals(rarity) && (to.Equals(j.owner) || to.Equals(j.peer)):
			source = "rarity"
		case from.Equals(c.sponsor) && to.Equals(c.custody):
			source = "creator-fee-credit"
		case from.Equals(v.sponsor) && to.Equals(v.account):
			source = "vault-fee-credit"
		case to.Equals(c.custody) || (from.Equals(c.custody) && to.Equals(c.recipient)):
			source = "creator"
		case to.Equals(v.account) || (from.Equals(v.account) && to.Equals(v.depositor)):
			source = "vault"
		default:
			return to, nil
		}
		ctx := sdk.UnwrapSDKContext(call)
		if len(coins) != 1 || coins[0].Denom != "uinpi" || !coins[0].Amount.IsPositive() {
			return nil, fmt.Errorf("joint movement denomination")
		}
		row := jointMovement{Height: ctx.BlockHeight(), Source: source, From: hex.EncodeToString(from),
			To: hex.EncodeToString(to), Units: coins[0].Amount.String()}
		if len(ctx.TxBytes()) > 0 {
			row.Tx = vaultTxPin(ctx.TxBytes())
		}
		key := []byte("movements")
		store := ctx.KVStore(j.key)
		var rows []jointMovement
		if raw := store.Get(key); raw != nil {
			if len(raw) > 32768 || json.Unmarshal(raw, &rows) != nil || len(rows) == 0 || len(rows) >= 64 {
				return nil, fmt.Errorf("invalid joint movement prefix")
			}
			canonical, err := json.Marshal(rows)
			if err != nil || !bytes.Equal(raw, canonical) || rows[len(rows)-1].Height > row.Height {
				return nil, fmt.Errorf("noncanonical joint movement prefix")
			}
		}
		raw, err := json.Marshal(append(rows, row))
		if err != nil || len(raw) > 32768 {
			return nil, fmt.Errorf("joint movement bound")
		}
		store.Set(key, raw)
		return to, nil
	})
}

// Expected positions come from the signed block schedule and successful
// delivery results, independently of the observer and stored journal.
func (j *jointMovements) verify(t *testing.T, a *App, id monetary.NativeCheckpointIdentity) {
	t.Helper()
	c, v := j.creator, j.vault
	var expected []jointMovement
	add := func(h int64, pos int, source string, from, to sdk.AccAddress, units string) {
		t.Helper()
		if h > id.StateHeight {
			return
		}
		var tx string
		if pos >= 0 {
			tx = j.success[h][pos]
			require.NotEmpty(t, tx, "missing successful tx H%d/%d", h, pos)
		}
		expected = append(expected, jointMovement{h, source, hex.EncodeToString(from), hex.EncodeToString(to), units, tx})
	}
	add(108, -1, "liquidity", nativeFixtureAddress("joint-validators"), nativeFixtureAddress("joint-hybrid"), "20")
	add(108, -1, "creator", j.owner, c.custody, "20")
	add(108, -1, "citizen", j.owner, escrow.NativeVault(j.owner), escrow.NativeDeposit().Amount.String())
	add(110, 1, "vault", v.depositor, v.account, "11")
	add(112, 1, "creator-fee-credit", c.sponsor, c.custody, j.fee)
	rarity := authtypes.NewModuleAddress(money.ModuleName + "_rarity")
	add(113, 0, "rarity", rarity, j.peer, j.unit)
	add(113, 1, "vault-fee-credit", v.sponsor, v.account, j.fee)
	add(113, 2, "vault", v.account, v.depositor, "4")
	add(113, 3, "creator-fee-credit", c.sponsor, c.custody, j.fee)
	add(113, 4, "creator", c.custody, c.recipient, "5")
	add(114, 0, "rarity", rarity, j.owner, j.unit)
	add(114, 1, "vault-fee-credit", v.sponsor, v.account, j.fee)
	add(114, 3, "creator-fee-credit", c.sponsor, c.custody, j.fee)
	add(114, 5, "creator", c.custody, c.recipient, "7")
	add(115, 1, "vault-fee-credit", v.sponsor, v.account, j.fee)
	add(115, 3, "vault", v.account, v.depositor, "7")
	add(115, 4, "creator-fee-credit", c.sponsor, c.custody, j.fee)

	key := []byte("movements")
	q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+jointMovementStore+"/key",
		Height: id.StateHeight, Data: key, Prove: true})
	require.NoError(t, err)
	require.Zero(t, q.Code, q.Log)
	require.Equal(t, id.StateHeight, q.Height)
	root, err := hex.DecodeString(id.AppHash)
	require.NoError(t, err)
	row := money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}
	require.NoError(t, money.VerifyReviewMembership(root, jointMovementStore, key, row))
	var got []jointMovement
	require.NoError(t, json.Unmarshal(q.Value, &got))
	require.Equal(t, expected, got)
	raw, err := json.Marshal(expected)
	require.NoError(t, err)
	require.Equal(t, raw, q.Value)
	if j.lastHeight == id.StateHeight {
		require.Equal(t, j.lastValue, q.Value)
	}
	j.lastHeight, j.lastValue = id.StateHeight, bytes.Clone(q.Value)
	row.Value = append(bytes.Clone(q.Value), ' ')
	require.Error(t, money.VerifyReviewMembership(root, jointMovementStore, key, row))
	t.Logf("joint bank journal H%d: %d committed movements", id.StateHeight, len(got))
}
