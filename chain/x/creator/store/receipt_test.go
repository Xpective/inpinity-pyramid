package store

import (
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

func TestReceiptBinding(t *testing.T) {
	key := secp256k1.GenPrivKey()
	pub := key.PubKey().Bytes()
	r := Receipt{"inpinity.claim.receipt.v1", "fixture", strings.Repeat("a", 64),
		hex.EncodeToString(key.PubKey().Address()), 2, 2, 1, 25, 4, 3}
	raw, err := r.SignBytes()
	require.NoError(t, err)
	sig, err := key.Sign(raw)
	require.NoError(t, err)
	require.True(t, r.Verify(r, pub, sig))
	require.False(t, r.Verify(r, pub, sig[:63]))
	require.False(t, r.Verify(r, secp256k1.GenPrivKey().PubKey().Bytes(), sig))
	for _, edit := range []func(*Receipt){
		func(x *Receipt) { x.Height++ }, func(x *Receipt) { x.TxIndex++ },
		func(x *Receipt) { x.MsgIndex++ }, func(x *Receipt) { x.ChainID += "-other" },
		func(x *Receipt) { x.Root = strings.Repeat("b", 64) },
		func(x *Receipt) { x.SlotID, x.Position = 3, 2 },
		func(x *Receipt) { x.Owner = x.Root }, func(x *Receipt) { x.Row++ },
	} {
		changed := r
		edit(&changed)
		require.False(t, changed.Verify(changed, pub, sig))
		require.False(t, r.Verify(changed, pub, sig))
	}
}

func TestClaimBlockCapacity(t *testing.T) {
	var history []registry.ClaimTx
	next := registry.ClaimTx{Height: 8, Owner: "candidate"}
	for i := 0; i < MaxClaimsPerBlock; i++ {
		require.NoError(t, checkBlock(history, next))
		tx := registry.ClaimTx{Height: 8, Owner: fmt.Sprint(i), Messages: []claim.Message{{}}}
		history = append(history, tx)
		require.ErrorContains(t, checkBlock(history, tx), "one claim")
	}
	require.ErrorContains(t, checkBlock(history, next), "limit")
	history[0].Failed = true
	require.NoError(t, checkBlock(history, next))
	next.Height++
	require.NoError(t, checkBlock(history, next))
}
