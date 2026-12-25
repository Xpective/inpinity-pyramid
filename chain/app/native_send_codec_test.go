package app

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

const reviewCompact byte = 1

// Version, five unsigned varints, then length-prefixed fields in fixed order.
// Historical JSON is read in place. Digest inputs are always original bytes.
func compactSend(r sendReviewRow) ([]byte, error) {
	if r.Sequence == 0 || r.Height < 1 || r.Unix < 0 || r.TxIndex < 0 || r.MsgIndex < 0 ||
		len(r.Chain) == 0 || len(r.Chain) > 255 || !utf8.ValidString(r.Chain) ||
		(r.Purpose != "creator" && r.Purpose != "citizen") ||
		(r.Sequence == 1) != (r.Previous == "") || (r.Previous != "" && len(r.Previous) != 64) ||
		len(r.TxHash) != 64 || r.Move.From == r.Move.To {
		return nil, fmt.Errorf("invalid send metadata")
	}
	raw := []byte{reviewCompact}
	for _, n := range []uint64{r.Sequence, uint64(r.Height), uint64(r.Unix), uint64(r.TxIndex), uint64(r.MsgIndex)} {
		raw = binary.AppendUvarint(raw, n)
	}
	put := func(v []byte) { raw = append(append(raw, byte(len(v))), v...) }
	put([]byte(r.Chain))
	put([]byte(r.Purpose))
	for i, s := range []string{r.Previous, r.TxHash, r.Move.From, r.Move.To} {
		if i >= 2 && len(s) != 40 && len(s) != 64 {
			return nil, fmt.Errorf("invalid address length")
		}
		v, err := hex.DecodeString(s)
		if err != nil || hex.EncodeToString(v) != s {
			return nil, fmt.Errorf("invalid send hex")
		}
		put(v)
	}
	var a [6]big.Int
	for i, s := range []string{r.Move.Amount, r.BeforeFrom, r.AfterFrom, r.BeforeTo, r.AfterTo, r.Supply} {
		if len(s) > 78 {
			return nil, fmt.Errorf("oversized send integer")
		}
		n, ok := a[i].SetString(s, 10)
		if !ok || n.Sign() < 0 || n.BitLen() > 256 || n.String() != s {
			return nil, fmt.Errorf("invalid send integer")
		}
		put(n.Bytes())
	}
	if a[0].Sign() == 0 || new(big.Int).Sub(&a[1], &a[2]).Cmp(&a[0]) != 0 ||
		new(big.Int).Sub(&a[4], &a[3]).Cmp(&a[0]) != 0 || new(big.Int).Add(&a[1], &a[3]).Cmp(&a[5]) > 0 {
		return nil, fmt.Errorf("invalid send balances")
	}
	return raw, nil
}

func decodeSend(raw []byte, out *sendReviewRow) error {
	var r sendReviewRow
	if len(raw) == 0 || len(raw) > 2048 {
		return fmt.Errorf("invalid send size")
	}
	switch raw[0] {
	case '{':
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		canonical, err := json.Marshal(r)
		if err != nil || !bytes.Equal(raw, canonical) {
			return fmt.Errorf("noncanonical historical send")
		}
		if _, err := compactSend(r); err != nil {
			return err
		}
	case reviewCompact:
		p := raw[1:]
		var nums [5]uint64
		for i := range nums {
			v, n := binary.Uvarint(p)
			if n <= 0 {
				return fmt.Errorf("invalid send varint")
			}
			nums[i], p = v, p[n:]
		}
		r.Sequence, r.Height, r.Unix = nums[0], int64(nums[1]), int64(nums[2])
		r.TxIndex, r.MsgIndex = int(nums[3]), int(nums[4])
		for i, field := range []*string{&r.Chain, &r.Purpose, &r.Previous, &r.TxHash, &r.Move.From, &r.Move.To,
			&r.Move.Amount, &r.BeforeFrom, &r.AfterFrom, &r.BeforeTo, &r.AfterTo, &r.Supply} {
			if len(p) == 0 || int(p[0]) >= len(p) {
				return fmt.Errorf("short send field")
			}
			v := p[1:1+int(p[0])]
			p = p[1+len(v):]
			switch {
			case i < 2:
				*field = string(v)
			case i < 6:
				*field = hex.EncodeToString(v)
			default:
				if len(v) > 32 {
					return fmt.Errorf("oversized balance")
				}
				*field = new(big.Int).SetBytes(v).String()
			}
		}
		canonical, err := compactSend(r)
		if err != nil || !bytes.Equal(raw, canonical) {
			return fmt.Errorf("noncanonical compact send")
		}
	default:
		return fmt.Errorf("unknown send format")
	}
	*out = r
	return nil
}

// Synthetic storage load only. Seed from a signed payment, alternate the
// direction, and never publish this branch to the signed chain.
func checkSendSegments(t *testing.T, b sendReviewBank, parent sdk.Context, first sendReviewHead) {
	t.Helper()
	ctx, _ := parent.CacheContext()
	kv := ctx.KVStore(b.key)
	raw := kv.Get(reviewRowKey(1))
	var row sendReviewRow
	require.NoError(t, decodeSend(raw, &row))
	for i := 0; i < len(raw); i++ {
		require.Error(t, decodeSend(raw[:i], &sendReviewRow{}))
	}
	for _, bad := range [][]byte{{2}, append(bytes.Clone(raw), 0), append([]byte{reviewCompact, 0x81, 0}, raw[2:]...)} {
		require.Error(t, decodeSend(bad, &sendReviewRow{}))
	}
	invalid := row
	invalid.Move.Amount = "01"
	_, err := compactSend(invalid)
	require.Error(t, err)
	invalid.AfterTo = invalid.BeforeTo
	invalid.Move.Amount = row.Move.Amount
	_, err = compactSend(invalid)
	require.Error(t, err)

	// Recreate the legacy head, then extend without rewriting its bytes.
	legacy, err := json.Marshal(row)
	require.NoError(t, err)
	require.Error(t, decodeSend(append(bytes.Clone(legacy), ' '), &sendReviewRow{}))
	h := sendReviewHead{Sequence: 1, Digest: reviewRowDigest(legacy)}
	head, err := json.Marshal(h)
	require.NoError(t, err)
	kv.Set(reviewRowKey(1), legacy)
	kv.Set([]byte("head"), head)
	require.NoError(t, b.audit(ctx, h))
	require.Error(t, b.audit(ctx, first))
	var compactBytes, jsonBytes, sealBytes int
	for i := 2; i <= 4097; i++ {
		row.Sequence, row.Previous, row.TxIndex = uint64(i), h.Digest, i-1
		row.TxHash = fmt.Sprintf("%064x", i)
		row.Move.From, row.Move.To = row.Move.To, row.Move.From
		row.BeforeFrom, row.AfterFrom, row.BeforeTo, row.AfterTo = row.AfterTo, row.BeforeTo, row.AfterFrom, row.BeforeFrom
		if i == 4096 {
			branch, _ := ctx.CacheContext()
			require.NoError(t, b.appendSend(branch, h, row))
			require.Error(t, b.appendSend(branch, h, row))
			branch.KVStore(b.key).Delete(sendSealKey(4096))
			_, err := b.head(branch)
			require.Error(t, err)
			require.False(t, kv.Has(sendSealKey(4096)))
			require.False(t, kv.Has(reviewRowKey(4096)))
		}
		start := ctx.GasMeter().GasConsumed()
		current, err := b.head(ctx)
		require.NoError(t, err)
		require.Equal(t, h, current)
		require.NoError(t, b.appendSend(ctx, current, row))
		gas := ctx.GasMeter().GasConsumed() - start
		if i == 2 || i == 4095 || i >= 4096 {
			t.Logf("send append n=%d sdk_gas=%d", i, gas)
		}
		stored := kv.Get(reviewRowKey(row.Sequence))
		h = sendReviewHead{Sequence: row.Sequence, Digest: reviewRowDigest(stored)}
		old, err := json.Marshal(row)
		require.NoError(t, err)
		jsonBytes += len(old)
		compactBytes += len(stored)
		if i%sendSegment == 0 {
			sealBytes += len(sendSealKey(row.Sequence)) + len(kv.Get(sendSealKey(row.Sequence)))
		}
	}
	require.Equal(t, legacy, kv.Get(reviewRowKey(1)))
	require.Less(t, compactBytes+sealBytes, jsonBytes)
	require.NoError(t, b.audit(ctx, h))
	for _, n := range []uint64{256, 4096} {
		branch, _ := ctx.CacheContext()
		branch.KVStore(b.key).Delete(sendSealKey(n))
		require.Error(t, b.audit(branch, h))
		branch.KVStore(b.key).Set(sendSealKey(n), kv.Get(sendSealKey(512)))
		require.Error(t, b.audit(branch, h))
	}
	require.NoError(t, b.audit(parent, first))
	t.Logf("send replay n=4097 compact=%d seals=%d json=%d (4096 new values)", compactBytes, sealBytes, jsonBytes)
}
