package app

import(
 "context"
 "encoding/hex"
 "testing"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type committedSupplyFixture struct {
 Point monetary.NativeCheckpointReview
 Pin string
 Proof money.MonetaryStateProof
 Ordinal uint64
}

func captureCommittedSupply(t *testing.T,a *App,ctx sdk.Context,genesis string)committedSupplyFixture{
 t.Helper()
 id,bank,_:=provenFixtureInventory(t,a,ctx,genesis)
 k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
 _,modulePin,err:=k.ExportStore(ctx);require.NoError(t,err)
 claims,err:=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Empty(t,claims)
 p:=monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,Claims:claims,ModuleStateHash:modulePin}}
 pin,err:=monetary.NativeCheckpointPin(p);require.NoError(t,err)
 read:=func(store string,key []byte)money.MonetaryStateValue{
  t.Helper()
  res,err:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+store+"/key",Height:id.StateHeight,Data:key,Prove:true})
  require.NoError(t,err);require.Zero(t,res.Code,res.Log);require.Equal(t,id.StateHeight,res.Height)
  return money.MonetaryStateValue{Key:res.Key,Value:res.Value,Proof:res.ProofOps}
 }
 lk,sk,rk,err:=money.NativeMonetaryProofKeysVersion(1);require.NoError(t,err)
 proof:=money.MonetaryStateProof{Ledger:read(money.ModuleName,lk),Supply:read(banktypes.StoreKey,sk),Rarity:read(banktypes.StoreKey,rk)}
 root,err:=hex.DecodeString(id.AppHash);require.NoError(t,err)
 settlement,err:=money.VerifyNativeMonetaryMemberships(root,a.nativeRelease.monetaryConfig(),id.StateHeight,proof);require.NoError(t,err)
 require.Equal(t,bank.Supply,settlement.ActualSupply.String())
 return committedSupplyFixture{p,pin,proof,settlement.Ordinal}
}

// A committed empty block after fee distribution. The expected operation
// sequence is derived independently from the approved issuance schedule,
// not from the observed final balances. Local SDK roots are not signed
// Comet headers or a remote trust anchor.
func reviewCommittedNativeEmission(t *testing.T,c money.Config,start,end committedSupplyFixture){
 t.Helper()
 j:=monetary.NativeInvariantJournal{Initial:start.Point}
 head:=start.Pin
 amounts:=map[string]sdkmath.Int{}
 for addr,value:=range start.Point.State.Bank.Balances{n,ok:=sdkmath.NewIntFromString(value);require.True(t,ok);amounts[addr]=n}
 get:=func(addr string)sdkmath.Int{if n,ok:=amounts[addr];ok{return n};return sdkmath.ZeroInt()}
 supply,ok:=sdkmath.NewIntFromString(start.Point.State.Bank.Supply);require.True(t,ok)
 appendEntry:=func(e monetary.NativeInvariantEntry){
  t.Helper();e.Sequence=uint64(len(j.Entries)+1);e.Previous=head;e.Supply=supply.String()
  var err error;head,err=monetary.NativeInvariantEntryPin(e);require.NoError(t,err);j.Entries=append(j.Entries,e)
 }
 stage:=hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName))
 // These digests identify the scheduled fixture operations; the separate
 // committed Monetary proof establishes gross issuance and burn totals.
 gross:=monetary.Reward(start.Ordinal+1)
 parts:=monetary.Split(gross)
 n:=sdkmath.NewIntFromBigInt(gross)
 amounts[stage]=get(stage).Add(n);supply=supply.Add(n)
 appendEntry(monetary.NativeInvariantEntry{SupplyChange:&monetary.NativeSupplyChange{Kind:"mint",Account:stage,Units:n.String(),SourcePin:reviewSHA([]byte(start.Pin+"/mint"))},Observed:map[string]string{stage:get(stage).String()}})
 for _,bucket:=range []string{"chain_creator","community","humanity","rarity","token_creator","validators"}{
  n:=sdkmath.NewIntFromBigInt(parts[bucket]);if n.IsZero(){continue}
  addr:=hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName+"_"+bucket))
  amounts[stage]=get(stage).Sub(n);amounts[addr]=get(addr).Add(n)
  appendEntry(monetary.NativeInvariantEntry{Transfers:[]monetary.EVMNativeTransfer{{From:stage,To:addr,Amount:n.String()}},Observed:map[string]string{stage:get(stage).String(),addr:get(addr).String()}})
 }
 n=sdkmath.NewIntFromBigInt(parts["burn"])
 amounts[stage]=get(stage).Sub(n);supply=supply.Sub(n)
 appendEntry(monetary.NativeInvariantEntry{SupplyChange:&monetary.NativeSupplyChange{Kind:"burn",Account:stage,Units:n.String(),SourcePin:reviewSHA([]byte(start.Pin+"/burn"))},Observed:map[string]string{stage:get(stage).String()}})
 require.NoError(t,money.VerifyNativeSupplyJournalSettlement(c,j,end.Point,start.Pin,head,end.Pin,1,1,start.Proof,end.Proof,nil))
 require.Error(t,money.VerifyNativeSupplyJournalSettlement(c,j,end.Point,start.Pin,head,end.Pin,1,1,start.Proof,start.Proof,nil))
 require.Error(t,money.VerifyNativeSupplyJournalSettlement(c,j,end.Point,start.Pin,head,end.Pin,1,2,start.Proof,end.Proof,nil))
 omitted:=j;omitted.Entries=nil
 require.Error(t,money.VerifyNativeSupplyJournalSettlement(c,omitted,end.Point,start.Pin,start.Pin,end.Pin,1,1,start.Proof,end.Proof,nil))
 t.Log("Committed adjacent SDK roots, full bank inventory and scheduled mint/burn totals reconciled")
}
