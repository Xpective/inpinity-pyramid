package keeper

import(
 "context"
 "encoding/hex"
 "encoding/json"
 "strings"
 "testing"

 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
type vaultBank struct{fixtureBank}
func(b vaultBank) SendCoinsFromModuleToAccount(ctx context.Context,from string,to sdk.AccAddress,coins sdk.Coins)error{
 n:=coins.AmountOf("uinpi");v:=b.read(ctx,bankKey(from))
 if v.LT(n){return errVaultFunds}
 b.write(ctx,bankKey(from),v.Sub(n));key:="balance/"+to.String()
 b.write(ctx,key,b.read(ctx,key).Add(n));return nil
}
func(b vaultBank) SendCoinsFromAccountToModule(ctx context.Context,from sdk.AccAddress,to string,coins sdk.Coins)error{return errVaultFunds}
var errVaultFunds=fmtError("fixture funds")
type fmtError string
func(e fmtError)Error()string{return string(e)}
type vaultResolver map[uint64]eligibility.Observed
func(v vaultResolver)Score(eligibility.Fund)(uint32,error){return 195,nil}
func(v vaultResolver)Transaction(_ eligibility.Fund,i uint64)(eligibility.Observed,error){return v[i],nil}
func TestRarityVaultAtomicLifecycle(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false);k.bank=vaultBank{b}
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 ctx=ctx.WithBlockHeight(3);require.NoError(t,k.EmitBlock(ctx))
 // Synthetic score/receipt resolver; intentionally small ordinal.
 f:=eligibility.Fund{Chain:k.config.ChainID,Root:k.config.Root,BlockHash:strings.Repeat("a",64),Policy:rarity.PolicyV1,Height:2,Ordinal:1,Slot:1}
 resolver:=vaultResolver{}
 claims:=[]eligibility.Signed{}
 for i:=uint64(0);i<2;i++{
  key:=secp256k1.GenPrivKey()
  rec:=eligibility.Receipt{Fund:f,TxHash:strings.Repeat(string(rune('b'+i)),64),Owner:hex.EncodeToString(key.PubKey().Address()),TxIndex:i}
  raw,err:=rec.SignBytes();require.NoError(t,err)
  sig,err:=key.Sign(raw);require.NoError(t,err)
  claims=append(claims,eligibility.Signed{Receipt:rec,PublicKey:key.PubKey().Bytes(),Signature:sig})
  resolver[i]=eligibility.Observed{Receipt:rec,PaidFee:sdkmath.OneInt(),FeeDenom:"uinpi",SingleAuthenticatedSigner:true}
 }
 minimum:=sdkmath.OneInt();budget:=sdkmath.NewInt(11)
 require.Error(t,k.ReserveRarity(ctx,resolver,f,minimum,capAmount(),4,claims))
 // Failure AFTER AdmitOnce must roll back admission keys.
 require.Error(t,k.ReserveRarity(ctx,resolver,f,minimum,sdkmath.OneInt(),4,claims))
 require.NoError(t,k.ReserveRarity(ctx,resolver,f,minimum,budget,4,claims))
 require.Error(t,k.ReserveRarity(ctx,resolver,f,minimum,budget,4,claims))
 held,err:=k.rarityHeld(ctx);require.NoError(t,err);require.Equal(t,budget,held)
 observed,err:=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Len(t,observed,2)
 require.Equal(t,"6",observed[0].Units);require.Equal(t,"5",observed[1].Units)
 require.Equal(t,claims[0].Receipt.Owner,observed[0].Owner)
 trial,_:=ctx.CacheContext();trial.KVStore(k.key).Set([]byte("rarity-held/v1"),[]byte("12"))
 _,err=k.ReviewRarityLiabilities(trial);require.Error(t,err)
 require.Error(t,k.ExpireRarity(ctx,1))
 require.Error(t,k.ClaimRarity(ctx,1,strings.Repeat("f",40)))
 require.NoError(t,k.ClaimRarity(ctx,1,claims[0].Receipt.Owner))
 require.Error(t,k.ClaimRarity(ctx,1,claims[0].Receipt.Owner))
 addr,_:=hex.DecodeString(claims[0].Receipt.Owner)
 require.Equal(t,sdkmath.NewInt(6),b.GetBalance(ctx,sdk.AccAddress(addr),"uinpi").Amount)
 observed,err=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Len(t,observed,1);require.Equal(t,"5",observed[0].Units)
 ctx=ctx.WithBlockHeight(4);require.NoError(t,k.EmitBlock(ctx))
 ctx=ctx.WithBlockHeight(5);require.NoError(t,k.EmitBlock(ctx))
 require.Error(t,k.ClaimRarity(ctx,1,claims[1].Receipt.Owner))
 observed,err=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Len(t,observed,1)
 require.NoError(t,k.ExpireRarity(ctx,1))
 observed,err=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Empty(t,observed);require.Error(t,k.ExpireRarity(ctx,1))
 held,err=k.rarityHeld(ctx);require.NoError(t,err);require.True(t,held.IsZero())
 fund,err:=k.RarityFund(ctx,1);require.NoError(t,err);require.True(t,fund.Closed)
 require.True(t,fund.Claims[0].Claimed);require.False(t,fund.Claims[1].Claimed)
}

func TestCompleteRosterRejectsOmissionsAndPreservesCanonicalShare(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false);k.bank=vaultBank{b}
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 ctx=ctx.WithBlockHeight(3);require.NoError(t,k.EmitBlock(ctx))
 f:=eligibility.Fund{Chain:k.config.ChainID,Root:k.config.Root,BlockHash:strings.Repeat("a",64),Policy:rarity.PolicyV1,Height:2,Ordinal:1,Slot:1}
 keys:=[]*secp256k1.PrivKey{secp256k1.GenPrivKey(),secp256k1.GenPrivKey(),secp256k1.GenPrivKey()}
 signed:=[]eligibility.Signed{}
 for i,owner:=range []int{0,1,0,2}{
  key:=keys[owner]
  receipt:=eligibility.Receipt{Fund:f,Owner:hex.EncodeToString(key.PubKey().Address()),TxIndex:uint64(i),TxHash:strings.Repeat(string(rune('b'+i)),64)}
  raw,err:=receipt.SignBytes();require.NoError(t,err)
  sig,err:=key.Sign(raw);require.NoError(t,err)
  paid:=sdkmath.NewInt(2);if i==3{paid=sdkmath.OneInt()}
  observed,err:=json.Marshal(eligibility.Observed{Receipt:receipt,PaidFee:paid,FeeDenom:"uinpi",SingleAuthenticatedSigner:true});require.NoError(t,err)
  ctx.KVStore(k.key).Set(eligibility.ObservationKey(2,uint64(i)),observed)
  signed=append(signed,eligibility.Signed{Receipt:receipt,PublicKey:key.PubKey().Bytes(),Signature:sig})
 }
 min,budget:=sdkmath.NewInt(2),sdkmath.NewInt(11)
 roster,err:=k.CompleteRarityReceipts(ctx,f,min);require.NoError(t,err)
 require.Equal(t,[]eligibility.Receipt{signed[0].Receipt,signed[1].Receipt},roster)
 score:=func(sdk.Context,eligibility.Fund)(uint32,error){return 195,nil}
 require.ErrorContains(t,k.ReserveCompleteRarity(ctx,score,f,min,budget,4,signed[:1]),"incomplete")
 require.Error(t,k.ReserveCompleteRarity(ctx,score,f,min,budget,4,[]eligibility.Signed{signed[2],signed[1]}))
 require.Error(t,k.ReserveCompleteRarity(ctx,score,f,min,budget,4,[]eligibility.Signed{signed[0],signed[3]}))
 require.NoError(t,k.ReserveCompleteRarity(ctx,score,f,min,budget,4,[]eligibility.Signed{signed[1],signed[0]}))
 fund,err:=k.RarityFund(ctx,1);require.NoError(t,err)
 require.Equal(t,signed[0].Receipt.Owner,fund.Claims[0].Owner)
 require.Equal(t,sdkmath.NewInt(6),fund.Claims[0].Amount)
 require.Equal(t,sdkmath.NewInt(5),fund.Claims[1].Amount)
 require.NoError(t,k.ClaimRarity(ctx,1,signed[1].Receipt.Owner))
 require.NoError(t,k.ClaimRarity(ctx,1,signed[0].Receipt.Owner))
 fund,err=k.RarityFund(ctx,1);require.NoError(t,err);require.True(t,fund.Closed)
 require.True(t,fund.Remaining.IsZero())
}


func TestIndexedExpiryBacklogAndLegacyRebuild(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false);k.bank=vaultBank{b}
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 for h:=int64(2);h<=5;h++{ctx=ctx.WithBlockHeight(h);require.NoError(t,k.EmitBlock(ctx))}
 makeFund:=func(slot,expiry uint64){
  f:=eligibility.Fund{Chain:k.config.ChainID,Root:k.config.Root,BlockHash:strings.Repeat("a",64),Policy:rarity.PolicyV1,Height:slot+1,Ordinal:slot,Slot:slot}
  key:=secp256k1.GenPrivKey()
  rec:=eligibility.Receipt{Fund:f,Owner:hex.EncodeToString(key.PubKey().Address()),TxIndex:0,TxHash:strings.Repeat(string(rune('b'+slot)),64)}
  raw,err:=rec.SignBytes();require.NoError(t,err)
  sig,err:=key.Sign(raw);require.NoError(t,err)
  resolver:=vaultResolver{0:eligibility.Observed{Receipt:rec,PaidFee:sdkmath.OneInt(),FeeDenom:"uinpi",SingleAuthenticatedSigner:true}}
  require.NoError(t,k.ReserveRarity(ctx,resolver,f,sdkmath.OneInt(),sdkmath.NewInt(11),expiry,[]eligibility.Signed{{Receipt:rec,PublicKey:key.PubKey().Bytes(),Signature:sig}}))
 }
 makeFund(1,5);makeFund(2,5);makeFund(3,6)
 liabilities,err:=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Len(t,liabilities,3)
 for _,claim:=range liabilities{require.Equal(t,"11",claim.Units)}
 // Simulate a pre-index store, no changes to fund or admission records.
 store:=ctx.KVStore(k.key);store.Delete([]byte(expiryVersion))
 for _,pair:=range [][2]uint64{{5,1},{5,2},{6,3}}{store.Delete(expiryKey(pair[0],pair[1]))}
 _,err=k.ProcessRarityExpiries(ctx,1);require.ErrorContains(t,err,"explicit migration")
 require.ErrorContains(t,k.RebuildRarityExpiryIndex(ctx,2),"incomplete")
 require.False(t,store.Has([]byte(expiryVersion)))
 require.NoError(t,k.RebuildRarityExpiryIndex(ctx,3))
 require.Error(t,k.RebuildRarityExpiryIndex(ctx,3))
 before,err:=k.ProcessRarityExpiries(ctx,1);require.NoError(t,err);require.Empty(t,before.Slots)
 ctx=ctx.WithBlockHeight(6);require.NoError(t,k.EmitBlock(ctx))
 // Corrupt a later due key: the whole batch must roll back, not release
 // earlier funds and then silently report completion.
 store=ctx.KVStore(k.key);store.Set(expiryKey(5,2),[]byte("bad"))
 _,err=k.ProcessRarityExpiries(ctx,2);require.Error(t,err)
 f,err:=k.RarityFund(ctx,1);require.NoError(t,err);require.False(t,f.Closed)
 store.Set(expiryKey(5,2),[]byte("1"))
 // Failed expiry batch has not discharged the held obligations.
 liabilities,err=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Len(t,liabilities,3)
 supply:=b.GetSupply(ctx,"uinpi").Amount
 reserve:=k.balance(ctx,ModuleName+"_rarity")
 result,err:=k.ProcessRarityExpiries(ctx,1);require.NoError(t,err)
 require.Equal(t,[]uint64{1},result.Slots);require.Equal(t,sdkmath.NewInt(11),result.Released);require.True(t,result.MoreDue)
 liabilities,err=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Len(t,liabilities,2)
 f,err=k.RarityFund(ctx,2);require.NoError(t,err)
 require.Error(t,k.ClaimRarity(ctx,2,f.Claims[0].Owner),"expired backlog cannot pay")
 result,err=k.ProcessRarityExpiries(ctx,1);require.NoError(t,err)
 require.Equal(t,[]uint64{2},result.Slots);require.False(t,result.MoreDue)
 liabilities,err=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Len(t,liabilities,1)
 require.Equal(t,reserve,k.balance(ctx,ModuleName+"_rarity"));require.Equal(t,supply,b.GetSupply(ctx,"uinpi").Amount)
 held,err:=k.rarityHeld(ctx);require.NoError(t,err);require.Equal(t,sdkmath.NewInt(11),held)
 ctx=ctx.WithBlockHeight(7);require.NoError(t,k.EmitBlock(ctx))
 result,err=k.ProcessRarityExpiries(ctx,1);require.NoError(t,err);require.Equal(t,[]uint64{3},result.Slots)
 liabilities,err=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Empty(t,liabilities)
 held,err=k.rarityHeld(ctx);require.NoError(t,err);require.True(t,held.IsZero())
 result,err=k.ProcessRarityExpiries(ctx,1);require.NoError(t,err);require.Empty(t,result.Slots)
 require.False(t,result.MoreDue)
}


func TestHistoricalRarityBudget(t *testing.T){
 zero:=sdkmath.ZeroInt()
 full:=sdkmath.NewInt(2000000000000000000)
 got,err:=RarityBudgetAt(1,zero);require.NoError(t,err);require.Equal(t,full,got)
 got,err=RarityBudgetAt(499343717,zero);require.NoError(t,err);require.Equal(t,full.QuoRaw(2),got)
 got,err=RarityBudgetAt(1,capAmount().SubRaw(100));require.NoError(t,err);require.Equal(t,sdkmath.NewInt(2),got)
 got,err=RarityBudgetAt(2,capAmount().SubRaw(100));require.NoError(t,err);require.True(t,got.IsZero())
 _,err=RarityBudgetAt(0,zero);require.Error(t,err)
}

type noPayoutBank struct{vaultBank}
func(b noPayoutBank) SendCoinsFromModuleToAccount(context.Context,string,sdk.AccAddress,sdk.Coins)error{return nil}

func TestRarityHistoricalCeilingAndPayoutRollback(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false);k.bank=vaultBank{b}
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 ctx=ctx.WithBlockHeight(3);require.NoError(t,k.EmitBlock(ctx))
 f:=eligibility.Fund{Chain:k.config.ChainID,Root:k.config.Root,BlockHash:strings.Repeat("a",64),Policy:rarity.PolicyV1,Height:2,Ordinal:1,Slot:1}
 key:=secp256k1.GenPrivKey()
 receipt:=eligibility.Receipt{Fund:f,Owner:hex.EncodeToString(key.PubKey().Address()),TxHash:strings.Repeat("b",64),TxIndex:0}
 raw,err:=receipt.SignBytes();require.NoError(t,err)
 sig,err:=key.Sign(raw);require.NoError(t,err)
 claims:=[]eligibility.Signed{{Receipt:receipt,PublicKey:key.PubKey().Bytes(),Signature:sig}}
 resolver:=vaultResolver{0:eligibility.Observed{Receipt:receipt,PaidFee:sdkmath.OneInt(),FeeDenom:"uinpi",SingleAuthenticatedSigner:true}}
 budget,err:=RarityBudgetAt(1,sdkmath.ZeroInt());require.NoError(t,err)
 require.ErrorContains(t,k.ReserveRarity(ctx,resolver,f,sdkmath.OneInt(),budget.AddRaw(1),4,claims),"historical slot")
 require.NoError(t,k.ReserveRarity(ctx,resolver,f,sdkmath.OneInt(),budget,4,claims))
 before,err:=k.RarityFund(ctx,1);require.NoError(t,err)
 k.bank=noPayoutBank{vaultBank{b}}
 require.ErrorContains(t,k.ClaimRarity(ctx,1,receipt.Owner),"payout bank delta")
 after,err:=k.RarityFund(ctx,1);require.NoError(t,err);require.Equal(t,before,after)
 held,err:=k.rarityHeld(ctx);require.NoError(t,err);require.Equal(t,budget,held)
 k.bank=vaultBank{b}
 require.NoError(t,k.ClaimRarity(ctx,1,receipt.Owner))
 require.Error(t,k.ClaimRarity(ctx,1,receipt.Owner))
}

func TestRarityEntitlementArithmetic(t *testing.T){
 f:=RarityFund{Fund:eligibility.Fund{Ordinal:1,Slot:1},Expiry:4,Remaining:sdkmath.NewInt(11),
  Claims:[]RarityClaim{{strings.Repeat("a",40),sdkmath.NewInt(6),false},{strings.Repeat("b",40),sdkmath.NewInt(5),false}}}
 total,err:=ValidateRarityEntitlements(f,2);require.NoError(t,err);require.Equal(t,sdkmath.NewInt(11),total)
 for _,mutate:=range []func(*RarityFund){
  func(x *RarityFund){x.Claims[1].Owner=x.Claims[0].Owner},
  func(x *RarityFund){x.Claims[0].Amount=sdkmath.NewInt(5);x.Claims[1].Amount=sdkmath.NewInt(6)},
  func(x *RarityFund){x.Remaining=sdkmath.NewInt(10)},
  func(x *RarityFund){x.Closed=true;x.Remaining=sdkmath.ZeroInt()},
 }{
  x:=f;x.Claims=append([]RarityClaim(nil),f.Claims...);mutate(&x)
  _,err:=ValidateRarityEntitlements(x,2);require.Error(t,err)
 }
 f.Closed=true;f.Remaining=sdkmath.ZeroInt()
 _,err=ValidateRarityEntitlements(f,4);require.NoError(t,err)
}
