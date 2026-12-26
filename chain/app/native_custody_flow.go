package app

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// The review store retains new rows by absolute sequence. The existing
// bounded window is still the maximum review interval, not a retention
// limit. No external archive acknowledgement enters consensus.
const nativeFlowWindow = monetary.NativeFlowWindow
const nativeFlowHead = "bank-flow/head"

type nativeFlowRow = monetary.NativeFlowRow

// Legacy ring keys remain untouched after the first durable append.
// A committed head identifies the exact cutover, without proof fallback.
func nativeLegacyFlowKey(seq uint64) []byte {
	return []byte(fmt.Sprintf("bank-flow/row/%03d", seq%nativeFlowWindow))
}

func nativeFlowKey(seq uint64) []byte {
	return []byte(fmt.Sprintf("bank-flow/durable-row/%020d", seq))
}

type nativeFlowHeadState struct {
	cursor, durableFrom uint64
}

func parseNativeFlowHead(raw []byte) (nativeFlowHeadState, error) {
	var h nativeFlowHeadState
	if len(raw) != 8 && len(raw) != 16 {
		return h, fmt.Errorf("invalid bank flow cursor")
	}
	h.cursor = binary.BigEndian.Uint64(raw)
	if len(raw) == 16 {
		h.durableFrom = binary.BigEndian.Uint64(raw[8:])
		if h.durableFrom == 0 || h.durableFrom > h.cursor {
			return nativeFlowHeadState{}, fmt.Errorf("invalid bank flow cutover")
		}
	}
	return h, nil
}

func (h nativeFlowHeadState) key(seq uint64) []byte {
	if h.durableFrom == 0 || seq < h.durableFrom {
		return nativeLegacyFlowKey(seq)
	}
	return nativeFlowKey(seq)
}

func (h nativeFlowHeadState) bytes() []byte {
	return binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64(nil, h.cursor), h.durableFrom)
}

func nativeFlowCursor(raw []byte) (uint64, error) {
	h, err := parseNativeFlowHead(raw)
	return h.cursor, err
}

// Share the SDK cache of each send, including ante fees and module sends.
// Failed delivery rolls back message writes independently of ante writes.
func (s *nativeCustodyStores) observeFlow(call context.Context, from, to sdk.AccAddress, coins sdk.Coins) (sdk.AccAddress, error) {
	n := coins.AmountOf(lock.NativeDenom)
	if !n.IsPositive() {
		return to, nil
	}
	ctx := sdk.UnwrapSDKContext(call)
	store := ctx.KVStore(s.movements)
	var head nativeFlowHeadState
	if raw := store.Get([]byte(nativeFlowHead)); raw != nil {
		var err error
		head, err = parseNativeFlowHead(raw)
		if err != nil || head.cursor == ^uint64(0) {
			return nil, fmt.Errorf("invalid bank flow sequence")
		}
	}
	head.cursor++
	if head.durableFrom == 0 {
		head.durableFrom = head.cursor
	}
	key := head.key(head.cursor)
	if store.Has(key) {
		return nil, fmt.Errorf("bank flow durable row already exists")
	}
	row := nativeFlowRow{Sequence: head.cursor, Height: ctx.BlockHeight(), From: hex.EncodeToString(from),
		To: hex.EncodeToString(to), Units: n.String()}
	if tx := ctx.TxBytes(); len(tx) > 0 {
		hash := sha256.Sum256(tx)
		row.Tx = hex.EncodeToString(hash[:])
	}
	raw, err := json.Marshal(row)
	if err != nil || len(raw) > 2048 {
		return nil, fmt.Errorf("invalid bank flow row")
	}
	store.Set(key, raw)
	store.Set([]byte(nativeFlowHead), head.bytes())
	return to, nil
}

// Compare complete proven inventories at adjacent commits. Mint and
// regular burn bypass sends and are independently checked by Monetary.
// External debits must come from the verified gateway passport interval.
// Matching net deltas cannot rule out compensating unobserved writes.
func reconcileNativeFlow(before, after money.BlockSettlement, old, current map[string]string,
	start, end uint64, rows []nativeFlowRow, burns ...monetary.NativeFlowBurn) error {
	if after.Height != before.Height+1 || after.Ordinal != before.Ordinal+1 ||
		end < start || end-start > nativeFlowWindow || end-start != uint64(len(rows)) {
		return fmt.Errorf("incomplete bank flow window")
	}
	if after.ExternalBurned.LT(before.ExternalBurned) || after.Gross.LT(before.Gross) ||
		after.RegularBurned.LT(before.RegularBurned) {
		return fmt.Errorf("unsupported bank flow issuance transition")
	}
	net := new(big.Int).Sub(after.Gross.BigInt(), before.Gross.BigInt())
	net.Sub(net, new(big.Int).Sub(after.RegularBurned.BigInt(), before.RegularBurned.BigInt()))
	external := new(big.Int).Sub(after.ExternalBurned.BigInt(), before.ExternalBurned.BigInt())
	if new(big.Int).Sub(net, external).Cmp(new(big.Int).Sub(after.ActualSupply.BigInt(), before.ActualSupply.BigInt())) != 0 {
		return fmt.Errorf("bank flow supply mismatch")
	}
	delta := make(map[string]*big.Int, len(old))
	account := func(addr string) *big.Int {
		if delta[addr] == nil {
			delta[addr] = new(big.Int)
		}
		return delta[addr]
	}
	// Consume each parsed amount before the next call. Account balances
	// own their words via Set/Add/Sub and never retain this scratch value.
	var scratch big.Int
	amount := func(raw string) (*big.Int, error) {
		if len(raw) == 0 || len(raw) > 78 {
			return nil, fmt.Errorf("bank flow amount length")
		}
		if raw[0] == '0' {
			return nil, fmt.Errorf("bank flow amount")
		}
		for i := 0; i < len(raw); i++ {
			if raw[i] < '0' || raw[i] > '9' {
				return nil, fmt.Errorf("bank flow amount")
			}
		}
		n, ok := scratch.SetString(raw, 10)
		if !ok || n.BitLen() > 256 {
			return nil, fmt.Errorf("bank flow amount")
		}
		return n, nil
	}
	for addr, raw := range old {
		n, err := amount(raw)
		if err != nil {
			return err
		}
		account(addr).Set(n)
	}
	module := account(hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName)))
	module.Add(module, net)
	for _, burn := range burns {
		n, err := amount(burn.Units)
		if err != nil {
			return err
		}
		src := account(hex.EncodeToString(authtypes.NewModuleAddress(burn.Module)))
		src.Sub(src, n)
		external.Sub(external, n)
	}
	if external.Sign() != 0 {
		return fmt.Errorf("unattributed bank flow burn")
	}
	for i, row := range rows {
		if row.Sequence != start+uint64(i)+1 || row.Height < before.Height || row.Height > after.Height ||
			(row.Height != after.Height && row.Tx != "") || row.From == "" || row.To == "" {
			return fmt.Errorf("bank flow position")
		}
		n, err := amount(row.Units)
		if err != nil {
			return err
		}
		src, dst := account(row.From), account(row.To)
		src.Sub(src, n)
		dst.Add(dst, n)
	}
	for addr, raw := range current {
		n, err := amount(raw)
		if err != nil {
			return err
		}
		v := account(addr)
		v.Sub(v, n)
	}
	for addr, v := range delta {
		if v.Sign() != 0 {
			return fmt.Errorf("bank flow balance mismatch at H%d for %s", after.Height, addr)
		}
	}
	return nil
}

// ArchiveNativeFlow is a post-commit host operation. Never invoke it from
// consensus. The caller supplies verified inventories, journal memberships
// and settlement results for the same two commits, then retains the new
// anchor separately. Return no new head if reconciliation or storage fails.
func ArchiveNativeFlow(dir string, segment monetary.NativeFlowSegment, before, after money.BlockSettlement,
	old, current map[string]string) (monetary.NativeFlowAnchor, error) {
	if len(segment.Burns) != 0 {
		return monetary.NativeFlowAnchor{}, fmt.Errorf("bank flow burn proofs required")
	}
	return archiveCheckedFlow(dir, segment, before, after, old, current)
}

func archiveCheckedFlow(dir string, segment monetary.NativeFlowSegment, before, after money.BlockSettlement,
	old, current map[string]string) (monetary.NativeFlowAnchor, error) {
	if before.Height != segment.Start.State.StateHeight || after.Height != segment.End.StateHeight {
		return monetary.NativeFlowAnchor{}, fmt.Errorf("bank flow settlement height")
	}
	if err := reconcileNativeFlow(before, after, old, current, segment.Start.Cursor, segment.Cursor, segment.Rows, segment.Burns...); err != nil {
		return monetary.NativeFlowAnchor{}, err
	}
	return monetary.SaveNativeFlowSegment(dir, segment)
}
