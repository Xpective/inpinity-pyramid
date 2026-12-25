package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// Only mounted in the disposable signed SDK fixture. Proves writes
// through the two narrow send ports, not arbitrary bank store mutations.
const sendReviewStore = "native_send_review_fixture"

type sendReviewBank struct {
	escrow.NativeBank
	key *storetypes.KVStoreKey
	chain, purpose string
}

type sendReviewRow struct {
	Sequence uint64
	Previous, Chain, Purpose, TxHash string
	Height, Unix int64
	TxIndex, MsgIndex int
	Move monetary.EVMNativeTransfer
	BeforeFrom, AfterFrom, BeforeTo, AfterTo, Supply string
}

type sendReviewHead struct {
	Sequence uint64
	Digest string
}

func reviewRowKey(seq uint64) []byte {
	return []byte(fmt.Sprintf("send/%020d", seq))
}

func reviewRowDigest(raw []byte) string {
	sum := sha256.Sum256(append([]byte("inpinity.native-send.review.v1\x00"), raw...))
	return hex.EncodeToString(sum[:])
}

func (b sendReviewBank) head(ctx sdk.Context) (sendReviewHead, error) {
	var h sendReviewHead
	kv := ctx.KVStore(b.key)
	raw := kv.Get([]byte("head"))
	if raw == nil {
		if kv.Has(reviewRowKey(1)) {
			return h, fmt.Errorf("missing send head")
		}
		return h, nil
	}
	if len(raw) > 256 || json.Unmarshal(raw, &h) != nil || h.Sequence == 0 {
		return h, fmt.Errorf("invalid send head")
	}
	canonical, err := json.Marshal(h)
	last := kv.Get(reviewRowKey(h.Sequence))
	if err != nil || !bytes.Equal(raw, canonical) || len(last) == 0 || len(last) > 2048 || reviewRowDigest(last) != h.Digest {
		return h, fmt.Errorf("send head mismatch")
	}
	if h.Sequence%sendSegment == 0 && last[0] == reviewCompact && !bytes.Equal(kv.Get(sendSealKey(h.Sequence)), raw) {
		return h, fmt.Errorf("send segment mismatch")
	}
	return h, nil
}

const sendSegment = 256

// A suffix orders each seal immediately after its final row during replay.
func sendSealKey(n uint64) []byte { return append(reviewRowKey(n), '~') }

// Caller supplies the checked head and publishes the cache only on success.
func (b sendReviewBank) appendSend(ctx sdk.Context, h sendReviewHead, row sendReviewRow) error {
	kv := ctx.KVStore(b.key)
	if h.Sequence == ^uint64(0) || row.Sequence != h.Sequence+1 || row.Previous != h.Digest ||
		row.Chain != ctx.ChainID() || kv.Has(reviewRowKey(row.Sequence)) ||
		(row.Sequence%sendSegment == 0 && kv.Has(sendSealKey(row.Sequence))) {
		return fmt.Errorf("send sequence unavailable")
	}
	raw, err := compactSend(row)
	if err != nil {
		return err
	}
	head, err := json.Marshal(sendReviewHead{Sequence: row.Sequence, Digest: reviewRowDigest(raw)})
	if err != nil {
		return err
	}
	kv.Set(reviewRowKey(row.Sequence), raw)
	if row.Sequence%sendSegment == 0 {
		kv.Set(sendSealKey(row.Sequence), head)
	}
	kv.Set([]byte("head"), head)
	return nil
}

func (b sendReviewBank) SendCoins(c context.Context, from, to sdk.AccAddress, coins sdk.Coins) error {
	ctx := sdk.UnwrapSDKContext(c)
	if b.key == nil || b.key.Name() != sendReviewStore || ctx.ChainID() != b.chain ||
		ctx.ExecMode() != sdk.ExecModeFinalize || ctx.BlockHeight() < 1 ||
		ctx.TxIndex() < 0 || ctx.MsgIndex() < 0 || len(ctx.TxBytes()) == 0 || len(ctx.TxBytes()) > 65536 ||
		from.Equals(to) || len(coins) != 1 || coins[0].Denom != lock.NativeDenom || !coins[0].Amount.IsPositive() {
		return fmt.Errorf("invalid review send scope")
	}
	switch b.purpose {
	case "creator":
		if len(from) != 20 || len(to) != 20 {
			return fmt.Errorf("creator payment scope")
		}
	case "citizen":
		if !coins[0].Amount.Equal(escrow.NativeDeposit().Amount) ||
			!((len(from) == 20 && to.Equals(escrow.NativeVault(from))) ||
				(len(to) == 20 && from.Equals(escrow.NativeVault(to)))) {
			return fmt.Errorf("Citizen transfer scope")
		}
	default:
		return fmt.Errorf("unexpected review domain")
	}
	cache, publish := ctx.CacheContext()
	h, err := b.head(cache)
	if err != nil {
		return err
	}
	src := b.GetBalance(cache, from, lock.NativeDenom).Amount
	dst := b.GetBalance(cache, to, lock.NativeDenom).Amount
	supply := b.GetSupply(cache, lock.NativeDenom).Amount
	if err = b.NativeBank.SendCoins(cache, from, to, coins); err != nil {
		return err
	}
	srcEnd := b.GetBalance(cache, from, lock.NativeDenom).Amount
	dstEnd := b.GetBalance(cache, to, lock.NativeDenom).Amount
	if !src.Sub(srcEnd).Equal(coins[0].Amount) || !dstEnd.Sub(dst).Equal(coins[0].Amount) ||
		!supply.Equal(b.GetSupply(cache, lock.NativeDenom).Amount) {
		return fmt.Errorf("unexpected bank write delta")
	}
	tx := sha256.Sum256(ctx.TxBytes())
	row := sendReviewRow{
		Sequence: h.Sequence+1, Previous: h.Digest, Chain: b.chain, Purpose: b.purpose,
		Height: ctx.BlockHeight(), Unix: ctx.BlockTime().Unix(), TxIndex: ctx.TxIndex(), MsgIndex: int(ctx.MsgIndex()), TxHash: hex.EncodeToString(tx[:]),
		Move: monetary.EVMNativeTransfer{From: hex.EncodeToString(from), To: hex.EncodeToString(to), Amount: coins[0].Amount.String()},
		BeforeFrom: src.String(), AfterFrom: srcEnd.String(), BeforeTo: dst.String(), AfterTo: dstEnd.String(), Supply: supply.String(),
	}
	if err := b.appendSend(cache, h, row); err != nil {
		return err
	}
	publish()
	return nil
}

// Walk the complete dedicated store, not just the head. Compare against
// the separately retained sequence and digest when reopening a snapshot.
func (b sendReviewBank) audit(ctx sdk.Context, expected sendReviewHead) (result error) {
	h, err := b.head(ctx)
	if err != nil || h != expected {
		return fmt.Errorf("send anchor mismatch")
	}
	it := ctx.KVStore(b.key).Iterator(nil, nil)
	defer func() {
		if err := it.Close(); result == nil {
			result = err
		}
	}()
	var seal []byte
	var compact bool
	var n uint64
	var prev string
	var height int64
	for ; it.Valid(); it.Next() {
		if bytes.Equal(it.Key(), []byte("head")) {
			continue
		}
		if seal != nil {
			if !bytes.Equal(it.Key(), sendSealKey(n)) || !bytes.Equal(it.Value(), seal) {
				return fmt.Errorf("missing or changed send seal")
			}
			seal = nil
			continue
		}
		if n >= h.Sequence {
			return fmt.Errorf("extra send key")
		}
		n++
		var row sendReviewRow
		raw := it.Value()
		if n > h.Sequence || !bytes.Equal(it.Key(), reviewRowKey(n)) || decodeSend(raw, &row) != nil || (compact && raw[0] != reviewCompact) {
			return fmt.Errorf("unexpected send row")
		}
		compact = raw[0] == reviewCompact
		if row.Sequence != n || row.Previous != prev || row.Chain != ctx.ChainID() ||
			row.Height < 1 || row.Height < height || row.Height > ctx.BlockHeight() {
			return fmt.Errorf("send continuity")
		}
		prev, height = reviewRowDigest(raw), row.Height
		if compact && n%sendSegment == 0 {
			seal, err = json.Marshal(sendReviewHead{Sequence: n, Digest: prev})
			if err != nil {
				return err
			}
		}
	}
	if seal != nil || n != h.Sequence || prev != h.Digest {
		return fmt.Errorf("send history truncated")
	}
	return nil
}

func checkReviewSend(t *testing.T, b sendReviewBank, ctx sdk.Context, previous sendReviewHead,
	tx []byte, purpose string, move monetary.EVMNativeTransfer, before, after monetary.EVMNativeSnapshot) sendReviewHead {
	t.Helper()
	h, err := b.head(ctx)
	require.NoError(t, err)
	require.Equal(t, previous.Sequence+1, h.Sequence)
	require.NoError(t, b.audit(ctx, h))
	raw := ctx.KVStore(b.key).Get(reviewRowKey(h.Sequence))
	var row sendReviewRow
	require.NoError(t, decodeSend(raw, &row))
	legacy, err := json.Marshal(row)
	require.NoError(t, err)
	require.Less(t, len(raw), len(legacy))
	t.Logf("send storage height=%d compact=%d json=%d", row.Height, len(raw), len(legacy))
	hash := sha256.Sum256(tx)
	value := func(bank monetary.EVMNativeSnapshot, addr string) string {
		if v, ok := bank.Balances[addr]; ok {
			return v
		}
		return "0"
	}
	require.Equal(t, sendReviewRow{
		Sequence: h.Sequence, Previous: previous.Digest, Chain: ctx.ChainID(), Purpose: purpose, Height: ctx.BlockHeight(), Unix: ctx.BlockTime().Unix(),
		TxHash: hex.EncodeToString(hash[:]), Move: move, Supply: before.Supply,
		BeforeFrom: value(before, move.From), AfterFrom: value(after, move.From),
		BeforeTo: value(before, move.To), AfterTo: value(after, move.To),
	}, row)
	require.NoError(t, monetary.ReviewEVMNativeConservation(before, after, []monetary.EVMNativeTransfer{move}))
	return h
}
