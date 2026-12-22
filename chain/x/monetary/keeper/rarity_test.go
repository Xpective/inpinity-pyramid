package keeper

import(
 "context"
 "encoding/hex"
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
 require.Error(t,k.ExpireRarity(ctx,1))
 require.Error(t,k.ClaimRarity(ctx,1,strings.Repeat("f",40)))
 require.NoError(t,k.ClaimRarity(ctx,1,claims[0].Receipt.Owner))
 require.Error(t,k.ClaimRarity(ctx,1,claims[0].Receipt.Owner))
 addr,_:=hex.DecodeString(claims[0].Receipt.Owner)
 require.Equal(t,sdkmath.NewInt(6),b.GetBalance(ctx,sdk.AccAddress(addr),"uinpi").Amount)
 ctx=ctx.WithBlockHeight(4);require.NoError(t,k.EmitBlock(ctx))
 ctx=ctx.WithBlockHeight(5);require.NoError(t,k.EmitBlock(ctx))
 require.Error(t,k.ClaimRarity(ctx,1,claims[1].Receipt.Owner))
 require.NoError(t,k.ExpireRarity(ctx,1));require.Error(t,k.ExpireRarity(ctx,1))
 held,err=k.rarityHeld(ctx);require.NoError(t,err);require.True(t,held.IsZero())
 fund,err:=k.RarityFund(ctx,1);require.NoError(t,err);require.True(t,fund.Closed)
 require.True(t,fund.Claims[0].Claimed);require.False(t,fund.Claims[1].Claimed)
}
