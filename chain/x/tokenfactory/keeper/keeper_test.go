package keeper

import (
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "testing"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

const network="factory-fixture-1"
var alice=sdk.AccAddress(bytes.Repeat([]byte{0xaa},20))
var bob=sdk.AccAddress(bytes.Repeat([]byte{0xbb},20))
var denom="factory/"+hex.EncodeToString(alice)+"/pitrone"
func operation(i int)string{return fmt.Sprintf("%064x",i)}

type fixtureAuthority struct{ blocked bool }
func(a *fixtureAuthority) ReviewTokenAuthority(ctx sdk.Context,_ escrow.Keeper,actor sdk.AccAddress,project,d string)(creator.TokenAuthorityReview,error){
 if a.blocked||!actor.Equals(alice)||project!="pitrone"||d!=denom{return creator.TokenAuthorityReview{},fmt.Errorf("no funded charter")}
 return creator.TokenAuthorityReview{ChainID:ctx.ChainID(),Root:creator.AssetRoot,Project:project,Owner:hex.EncodeToString(actor),
  Denom:d,Cap:"1000000000000",Slot:2,Decimals:6,Height:ctx.BlockHeight()},nil
}

// Fake balances use the SAME real SDK cache stores. They are NOT BankKeeper
// execution or a real permission installation.
type fixtureBank struct{ key *storetypes.KVStoreKey; fail,metadata bool }
func(b *fixtureBank) get(ctx context.Context,key string)sdkmath.Int{
 raw:=sdk.UnwrapSDKContext(ctx).KVStore(b.key).Get([]byte(key))
 if raw==nil{return sdkmath.ZeroInt()}
 n,ok:=sdkmath.NewIntFromString(string(raw));if !ok{panic("bad fixture")};return n
}
func(b *fixtureBank) put(ctx context.Context,key string,n sdkmath.Int){
 sdk.UnwrapSDKContext(ctx).KVStore(b.key).Set([]byte(key),[]byte(n.String()))
}
func balanceKey(a sdk.AccAddress,d string)string{return "balance/"+hex.EncodeToString(a)+"/"+d}
func(b *fixtureBank) GetSupply(ctx context.Context,d string)sdk.Coin{return sdk.NewCoin(d,b.get(ctx,"supply/"+d))}
func(b *fixtureBank) GetBalance(ctx context.Context,a sdk.AccAddress,d string)sdk.Coin{return sdk.NewCoin(d,b.get(ctx,balanceKey(a,d)))}
func(b *fixtureBank) SpendableCoins(ctx context.Context,a sdk.AccAddress)sdk.Coins{return sdk.NewCoins(b.GetBalance(ctx,a,denom))}
func(b *fixtureBank) GetDenomMetaData(context.Context,string)(banktypes.Metadata,bool){return banktypes.Metadata{},b.metadata}
func(b *fixtureBank) MintCoins(ctx context.Context,m string,c sdk.Coins)error{
 if m!=ModuleName||len(c)!=1||c[0].Denom!=denom{return fmt.Errorf("wrong fixture mint scope")}
 n:=c[0];key:=balanceKey(authtypes.NewModuleAddress(m),n.Denom)
 b.put(ctx,key,b.get(ctx,key).Add(n.Amount));b.put(ctx,"supply/"+n.Denom,b.GetSupply(ctx,n.Denom).Amount.Add(n.Amount));return nil
}
func(b *fixtureBank) BurnCoins(ctx context.Context,m string,c sdk.Coins)error{
 if m!=ModuleName||len(c)!=1||c[0].Denom!=denom{return fmt.Errorf("wrong fixture burn scope")}
 n:=c[0];key:=balanceKey(authtypes.NewModuleAddress(m),n.Denom)
 if b.get(ctx,key).LT(n.Amount){return fmt.Errorf("short module")}
 b.put(ctx,key,b.get(ctx,key).Sub(n.Amount));b.put(ctx,"supply/"+n.Denom,b.GetSupply(ctx,n.Denom).Amount.Sub(n.Amount));return nil
}
func(b *fixtureBank) move(ctx context.Context,from,to sdk.AccAddress,c sdk.Coins)error{
 if len(c)!=1||c[0].Denom!=denom||from.Equals(to){return fmt.Errorf("wrong fixture transfer")}
 n:=c[0];f,g:=balanceKey(from,n.Denom),balanceKey(to,n.Denom)
 if b.get(ctx,f).LT(n.Amount){return fmt.Errorf("short holder")}
 b.put(ctx,f,b.get(ctx,f).Sub(n.Amount))
 if b.fail{return fmt.Errorf("injected post-debit failure")}
 b.put(ctx,g,b.get(ctx,g).Add(n.Amount));return nil
}
func(b *fixtureBank) SendCoinsFromModuleToAccount(ctx context.Context,m string,to sdk.AccAddress,c sdk.Coins)error{
 if m!=ModuleName{return fmt.Errorf("wrong module")};return b.move(ctx,authtypes.NewModuleAddress(m),to,c)
}
func(b *fixtureBank) SendCoinsFromAccountToModule(ctx context.Context,from sdk.AccAddress,m string,c sdk.Coins)error{
 if m!=ModuleName{return fmt.Errorf("wrong module")};return b.move(ctx,from,authtypes.NewModuleAddress(m),c)
}
func open(t *testing.T,db dbm.DB)(Keeper,*fixtureBank,*fixtureAuthority,sdk.Context,storetypes.CommitMultiStore){
 t.Helper()
 key,bkey:=storetypes.NewKVStoreKey(ModuleName),storetypes.NewKVStoreKey("factory_bank_fixture")
 ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
 ms.MountStoreWithDB(key,storetypes.StoreTypeIAVL,nil);ms.MountStoreWithDB(bkey,storetypes.StoreTypeIAVL,nil)
 require.NoError(t,ms.LoadLatestVersion())
 b,a:=&fixtureBank{key:bkey},&fixtureAuthority{}
 k,e:=New(key,b,a,escrow.Keeper{},network);require.NoError(t,e)
 ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:network,Height:1},false,log.NewNopLogger())
 return k,b,a,ctx,ms
}

func TestFactoryPitroneAtomicLifecycleAndRecovery(t *testing.T){
 dir:=t.TempDir();db,e:=dbm.NewGoLevelDB("factory",dir,nil);require.NoError(t,e)
 k,b,a,ctx,ms:=open(t,db)
 b.put(ctx,"supply/uinpi",sdkmath.NewInt(99))
 b.metadata=true
 _,e=k.Register(ctx,alice,operation(1),"pitrone","pitrone");require.Error(t,e)
 b.metadata=false
 _,e=k.Register(ctx,bob,operation(1),"pitrone","pitrone");require.Error(t,e)
 _,e=k.Register(ctx,alice,operation(1),"pitrone","uinpi");require.Error(t,e)
 s,e:=k.Register(ctx,alice,operation(1),"pitrone","pitrone");require.NoError(t,e)
 require.Equal(t,"1000000000000",s.Record.Cap)
 require.Equal(t,uint8(6),s.Record.Decimals)
 _,e=k.Register(ctx,alice,operation(2),"pitrone","pitrone");require.Error(t,e)
 _,e=k.Execute(ctx,bob,operation(2),denom,"mint","1");require.Error(t,e)
 _,e=k.Execute(ctx,alice,operation(2),"uinpi","mint","1");require.Error(t,e)
 a.blocked=true
 _,e=k.Execute(ctx,alice,operation(2),denom,"mint","1");require.Error(t,e)
 a.blocked=false
 b.fail=true
 _,e=k.Execute(ctx,alice,operation(2),denom,"mint","1000000000000");require.Error(t,e)
 require.True(t,b.GetSupply(ctx,denom).IsZero())
 require.True(t,b.GetBalance(ctx,alice,denom).IsZero())
 _,e=k.Operation(ctx,operation(2));require.Error(t,e)
 restored,e:=k.State(ctx,denom);require.NoError(t,e);require.Equal(t,s,restored)
 b.fail=false
 mint,e:=k.Execute(ctx,alice,operation(2),denom,"mint","1000000000000");require.NoError(t,e)
 require.Equal(t,"1000000000000",mint.SupplyAfter)
 _,e=k.Execute(ctx,alice,operation(2),denom,"mint","1");require.Error(t,e)
 require.NoError(t,b.move(ctx,alice,bob,sdk.NewCoins(sdk.NewInt64Coin(denom,250000000000))))
 require.Equal(t,"250000000000",b.GetBalance(ctx,bob,denom).Amount.String())
 _,e=k.Execute(ctx,bob,operation(3),denom,"burn","250000000001");require.Error(t,e)
 b.fail=true
 _,e=k.Execute(ctx,bob,operation(3),denom,"burn","100000000000");require.Error(t,e)
 require.Equal(t,"250000000000",b.GetBalance(ctx,bob,denom).Amount.String())
 b.fail=false
 burn,e:=k.Execute(ctx,bob,operation(3),denom,"burn","100000000000");require.NoError(t,e)
 require.Equal(t,"900000000000",burn.SupplyAfter)
 _,e=k.Execute(ctx,alice,operation(4),denom,"mint","1");require.Error(t,e)
 _,e=k.Execute(ctx,bob,operation(4),denom,"close","");require.Error(t,e)
 _,e=k.Execute(ctx,alice,operation(4),denom,"close","");require.NoError(t,e)
 state,e:=k.State(ctx,denom);require.NoError(t,e)
 require.True(t,state.Record.MintClosed)
 require.Equal(t,"1000000000000",state.Record.GrossMinted)
 require.Equal(t,"100000000000",state.Record.Burned)
 require.Equal(t,"99",b.GetSupply(ctx,"uinpi").Amount.String())
 id:=ms.Commit();require.NoError(t,db.Close())
 db,e=dbm.NewGoLevelDB("factory",dir,nil);require.NoError(t,e);defer db.Close()
 k,b,a,ctx,ms=open(t,db);require.Equal(t,id,ms.LastCommitID())
 ctx=ctx.WithBlockHeight(2)
 next,e:=k.State(ctx,denom);require.NoError(t,e);require.Equal(t,state,next)
 saved,e:=k.Operation(ctx,operation(3));require.NoError(t,e);require.Equal(t,burn,saved)
 _,e=k.Execute(ctx,bob,operation(3),denom,"burn","1");require.Error(t,e)
 _,e=k.Execute(ctx,alice,operation(5),denom,"mint","1");require.Error(t,e)
 a.blocked=true
 _,e=k.Execute(ctx,bob,operation(5),denom,"burn","1");require.NoError(t,e)
 require.Equal(t,"899999999999",b.GetSupply(ctx,denom).Amount.String())
 require.Equal(t,"99",b.GetSupply(ctx,"uinpi").Amount.String())
 damaged,_:=ctx.CacheContext()
 b.put(damaged,"supply/"+denom,sdkmath.NewInt(1))
 _,e=k.State(damaged,denom);require.Error(t,e)
 _,e=k.State(ctx.WithChainID("wrong"),denom);require.Error(t,e)
}

func TestFactoryCloseBeforeCapAndReceiptCorruption(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,_,ctx,_:=open(t,db)
 _,e:=k.Register(ctx,alice,operation(1),"pitrone","pitrone");require.NoError(t,e)
 minted,e:=k.Execute(ctx,alice,operation(2),denom,"mint","100");require.NoError(t,e)
 _,e=k.Execute(ctx,alice,operation(3),denom,"close","");require.NoError(t,e)
 state,e:=k.State(ctx,denom);require.NoError(t,e)
 require.True(t,state.Record.MintClosed)
 require.Equal(t,"100",state.Record.GrossMinted)
 _,e=k.Execute(ctx,alice,operation(4),denom,"mint","1");require.Error(t,e)
 _,e=k.Operation(ctx,operation(4));require.Error(t,e)
 _,e=k.Execute(ctx,alice,operation(4),denom,"burn","25");require.NoError(t,e)
 require.Equal(t,"75",b.GetSupply(ctx,denom).Amount.String())
 // A historical mint receipt remains valid after a later holder burn.
 got,e:=k.Operation(ctx,operation(2));require.NoError(t,e);require.Equal(t,minted,got)
 for _,mutate:=range []func(*Receipt){
  func(r *Receipt){r.Units="101"},
  func(r *Receipt){r.Units="01"},
  func(r *Receipt){r.Units="0"},
  func(r *Receipt){r.SupplyBefore="101"},
  func(r *Receipt){r.SupplyAfter="1000000000001"},
  func(r *Receipt){r.Actor=hex.EncodeToString(bob)},
  func(r *Receipt){r.Action="unknown"},
  func(r *Receipt){r.Action="register"},
  func(r *Receipt){r.Denom="uinpi"},
  func(r *Receipt){r.Height=2},
 }{
  child,_:=ctx.CacheContext();bad:=minted;mutate(&bad)
  raw,e:=json.Marshal(bad);require.NoError(t,e)
  child.KVStore(k.key).Set(receiptKey(operation(2)),raw)
  _,e=k.Operation(child,operation(2));require.Error(t,e,"corrupt receipt %+v",bad)
 }
 got,e=k.Operation(ctx,operation(2));require.NoError(t,e);require.Equal(t,minted,got)
}
