package app

import (
	"bytes"
	"context"
 "crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Exercise actual IAVL/multistore membership against the signed custody
// fixture's committed state. This is not a remote light-client test.
func checkCitizenUniqueProof(t *testing.T, a *App, k escrow.Keeper, owner sdk.AccAddress, at time.Time, qualified bool) {
	t.Helper()
	height := a.LastBlockHeight()
	h := escrow.UniqueProofHead{ChainID: restoreChain, GenesisHash: strings.Repeat("a", 64), StateHeight: height, HeaderHeight: height + 1, BlockTime: at.Unix(), AppHash: bytes.Clone(a.LastCommitID().Hash)}
	read := func(store string, key []byte) escrow.UniqueStateValue {
		r, e := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/" + store + "/key", Data: key, Height: height, Prove: true})
		require.NoError(t, e)
		require.Zero(t, r.Code, r.Log)
		require.Equal(t, height, r.Height)
		return escrow.UniqueStateValue{Key: r.Key, Value: r.Value, Proof: r.ProofOps}
	}
	profile, history, binding, vault, supply, e := escrow.UniqueProofKeys(owner)
	require.NoError(t, e)
	p := escrow.UniqueStateProof{Profile: read(escrow.NativeFixtureStore, profile), History: read(escrow.NativeFixtureStore, history), Binding: read(escrow.NativeFixtureStore, binding), Vault: read(banktypes.StoreKey, vault), Supply: read(banktypes.StoreKey, supply)}
	v, e := escrow.VerifyUniqueState(h, owner, p)
	if !qualified {
		require.Error(t, e)
		return
	}
	require.NoError(t, e)
	ctx, e := a.CreateQueryContext(height, false)
	require.NoError(t, e)
	expected, e := k.ReviewUniqueAccess(ctx.WithChainID(restoreChain).WithBlockHeight(height).WithBlockTime(at), owner)
	require.NoError(t, e)
	require.Equal(t, expected, v)
 // Collect the existing bank inventory at the same committed height.
 // Only the Citizen vault/supply and history are proven by these five
 // memberships; the full inventory and digest remain local observations.
 bank:=monetary.EVMNativeSnapshot{Supply:a.BankKeeper.GetSupply(ctx,lock.NativeDenom).Amount.String(),Balances:map[string]string{}}
 a.BankKeeper.IterateAllBalances(ctx,func(addr sdk.AccAddress,coin sdk.Coin)bool{
  if coin.Denom==lock.NativeDenom&&coin.Amount.IsPositive(){bank.Balances[hex.EncodeToString(addr)]=coin.Amount.String()}
  return false
 })
 id:=monetary.NativeCheckpointIdentity{ChainID:h.ChainID,GenesisHash:h.GenesisHash,AppHash:hex.EncodeToString(h.AppHash),StateHeight:h.StateHeight}
 claim:=monetary.NativeCustodyClaim{ID:"citizen/"+v.Owner,Module:"citizen",Custody:hex.EncodeToString(escrow.NativeVault(owner)),Owner:v.Owner,Units:lock.NativeDepositUnits}
 digest:=sha256.Sum256(p.History.Value)
 snap:=monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,Claims:[]monetary.NativeCustodyClaim{claim},ModuleStateHash:hex.EncodeToString(digest[:])}}
 pin,e:=monetary.NativeCheckpointPin(snap);require.NoError(t,e)
 require.NoError(t,escrow.VerifyUniqueCheckpointClaim(h,owner,p,snap,pin))
 bad:=snap;bad.State.Claims=append([]monetary.NativeCustodyClaim(nil),snap.State.Claims...)
 bad.State.Claims[0].Units="1"
 repin,e:=monetary.NativeCheckpointPin(bad);require.NoError(t,e)
 require.Error(t,escrow.VerifyUniqueCheckpointClaim(h,owner,p,bad,repin))
 bad=snap;bad.State.Claims=nil
 repin,e=monetary.NativeCheckpointPin(bad);require.NoError(t,e)
 require.Error(t,escrow.VerifyUniqueCheckpointClaim(h,owner,p,bad,repin))
 bad=snap;bad.BankIdentity.StateHeight++;bad.ClaimsIdentity=bad.BankIdentity
 repin,e=monetary.NativeCheckpointPin(bad);require.NoError(t,e)
 require.Error(t,escrow.VerifyUniqueCheckpointClaim(h,owner,p,bad,repin))

	out, e := escrow.VerifyUniqueGatewayView(h, owner, p)
	require.NoError(t, e)
	require.Len(t, out, 10)
	require.Equal(t, hex.EncodeToString(h.AppHash), out["app_hash"])
	require.Equal(t, true, out["eligible"])
	wrong := h
	wrong.AppHash = bytes.Clone(h.AppHash)
	wrong.AppHash[0] ^= 1
	_, e = escrow.VerifyUniqueState(wrong, owner, p)
	require.Error(t, e)
	wrong = h
	wrong.HeaderHeight = h.StateHeight
	_, e = escrow.VerifyUniqueState(wrong, owner, p)
	require.Error(t, e)
	altered := p
	altered.History.Value = bytes.Clone(p.History.Value)
	altered.History.Value[0] ^= 1
	_, e = escrow.VerifyUniqueState(h, owner, altered)
	require.Error(t, e)
	altered = p
	altered.Vault = p.Supply
	_, e = escrow.VerifyUniqueState(h, owner, altered)
	require.Error(t, e)
}
