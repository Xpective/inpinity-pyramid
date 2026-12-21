package app

// Isolated SDK laboratory. This file is excluded from chaind builds.
// It deliberately uses existing SDK mint/gov permissions only inside this
// disposable test. It is not a production authority or an end-block hook.
import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "math/big"
 "sort"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

const nativeFixtureDenom = "nativefixture"
const nativeFixtureRoot = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
var nativeFixtureBuckets = []string{"chain_creator","community","humanity","rarity","token_creator","validators"}

type nativeFixtureBank interface {
 MintCoins(context.Context,string,sdk.Coins) error
 BurnCoins(context.Context,string,sdk.Coins) error
 SendCoinsFromModuleToModule(context.Context,string,string,sdk.Coins) error
 SendCoinsFromModuleToAccount(context.Context,string,sdk.AccAddress,sdk.Coins) error
 SendCoinsFromAccountToModule(context.Context,sdk.AccAddress,string,sdk.Coins) error
 SendCoins(context.Context,sdk.AccAddress,sdk.AccAddress,sdk.Coins) error
 GetBalance(context.Context,sdk.AccAddress,string) sdk.Coin
 GetSupply(context.Context,string) sdk.Coin
}
type nativeFixtureLedger struct {
 Key *storetypes.KVStoreKey
 Bank nativeFixtureBank
}
type nativeFixtureState struct{
 Ordinal uint64
 Genesis,Gross,Burned,Held sdkmath.Int
}
type nativeFixtureFund struct{
 Slot,Expiry uint64
 Amount sdkmath.Int
 Owner string
 Status string
}

func nativeFixtureAddress(name string) sdk.AccAddress {
 h:=sha256.Sum256([]byte("inpinity.native-fixture.v1/"+name))
 return sdk.AccAddress(h[:20])
}
func nativeFixtureAmount(n *big.Int) sdkmath.Int { return sdkmath.NewIntFromBigInt(n) }
func nativeFixtureCoin(n sdkmath.Int) sdk.Coins {return sdk.NewCoins(sdk.NewCoin(nativeFixtureDenom,n))}
func nativeFixtureRead(ctx sdk.Context,key *storetypes.KVStoreKey,k []byte,v any) error {
 raw:=ctx.KVStore(key).Get(k)
 if raw==nil{return fmt.Errorf("missing fixture state")}
 return json.Unmarshal(raw,v)
}
func nativeFixtureWrite(ctx sdk.Context,key *storetypes.KVStoreKey,k []byte,v any) error {
 raw,err:=json.Marshal(v);if err!=nil{return err}
 ctx.KVStore(key).Set(k,raw);return nil
}
func (k nativeFixtureLedger) state(ctx sdk.Context)(nativeFixtureState,error){
 var s nativeFixtureState
 err:=nativeFixtureRead(ctx,k.Key,[]byte("state"),&s)
 return s,err
}
func (k nativeFixtureLedger) balance(ctx sdk.Context,bucket string)sdkmath.Int{
 return k.Bank.GetBalance(ctx,nativeFixtureAddress(bucket),nativeFixtureDenom).Amount
}
func (k nativeFixtureLedger) invariant(ctx sdk.Context,s nativeFixtureState)error{
 capValue,_:=monetary.Parse("100000000000")
 if s.Gross.IsNegative()||s.Burned.IsNegative()||s.Held.IsNegative()||s.Gross.LT(s.Burned)||
 s.Gross.GT(nativeFixtureAmount(capValue))||s.Held.GT(k.balance(ctx,"rarity"))||
 !k.Bank.GetSupply(ctx,nativeFixtureDenom).Amount.Equal(s.Gross.Sub(s.Burned)){
 return fmt.Errorf("native fixture conservation")
 }
 return nil
}
func (k nativeFixtureLedger) init(ctx sdk.Context,genesis sdkmath.Int)error{
 cache,write:=ctx.CacheContext()
 if cache.KVStore(k.Key).Has([]byte("state")){return fmt.Errorf("already initialized")}
 s:=nativeFixtureState{Genesis:genesis,Gross:genesis,Burned:sdkmath.ZeroInt(),Held:sdkmath.ZeroInt()}
 if err:=k.invariant(cache,s);err!=nil{return err}
 if err:=nativeFixtureWrite(cache,k.Key,[]byte("state"),s);err!=nil{return err}
 write();return nil
}
func (k nativeFixtureLedger) emit(ctx sdk.Context,first,last uint64)error{
 cache,write:=ctx.CacheContext()
 s,err:=k.state(cache);if err!=nil{return err}
 if first==0||first!=s.Ordinal+1||last<first{return fmt.Errorf("ordinal gap or replay")}
 if err=k.invariant(cache,s);err!=nil{return err}
 old,next:=monetary.Project(s.Ordinal,s.Genesis.BigInt()),monetary.Project(last,s.Genesis.BigInt())
 if !s.Gross.Equal(nativeFixtureAmount(old.Gross)){return fmt.Errorf("gross counter drift")}
 gross:=nativeFixtureAmount(new(big.Int).Sub(next.Gross,old.Gross))
 if gross.IsPositive(){
  if err=k.Bank.MintCoins(cache,minttypes.ModuleName,nativeFixtureCoin(gross));err!=nil{return err}
  // Stable order; a map iteration order must not affect bank events.
  for _,name:=range nativeFixtureBuckets{
   n:=nativeFixtureAmount(new(big.Int).Sub(next.Buckets[name],old.Buckets[name]))
   if n.IsPositive(){if err=k.Bank.SendCoinsFromModuleToAccount(cache,minttypes.ModuleName,nativeFixtureAddress(name),nativeFixtureCoin(n));err!=nil{return err}}
  }
  burn:=nativeFixtureAmount(new(big.Int).Sub(next.Burned,old.Burned))
  if burn.IsPositive(){
   if err=k.Bank.SendCoinsFromModuleToModule(cache,minttypes.ModuleName,govtypes.ModuleName,nativeFixtureCoin(burn));err!=nil{return err}
   if err=k.Bank.BurnCoins(cache,govtypes.ModuleName,nativeFixtureCoin(burn));err!=nil{return err}
   s.Burned=s.Burned.Add(burn)
  }
 }
 s.Ordinal=last;s.Gross=s.Gross.Add(gross)
 if err=k.invariant(cache,s);err!=nil{return err}
 if err=nativeFixtureWrite(cache,k.Key,[]byte("state"),s);err!=nil{return err}
 write();return nil
}
func nativeFixtureFundKey(slot uint64)[]byte{
 // One candidate fund per global slot. The reference ordinal is the slot.
 return []byte(fmt.Sprintf("fund/%s/%s/v1.0-axis-neutral/%020d/%020d",restoreChain,nativeFixtureRoot,monetary.Epoch(slot),slot))
}
func (k nativeFixtureLedger) reserve(ctx sdk.Context,slot,expiry uint64,owner sdk.AccAddress,n sdkmath.Int,score uint32)error{
 cache,write:=ctx.CacheContext()
 s,err:=k.state(cache);if err!=nil{return err}
 if slot==0||slot!=s.Ordinal||score<=190||score>rarity.MaxScoreV1||expiry<=slot||expiry-slot>10000||!n.IsPositive()||len(owner)!=20||
 cache.KVStore(k.Key).Has(nativeFixtureFundKey(slot))||n.GT(k.balance(cache,"rarity").Sub(s.Held)){return fmt.Errorf("unfunded or invalid fixture reservation")}
 s.Held=s.Held.Add(n)
 if err=k.invariant(cache,s);err!=nil{return err}
 if err=nativeFixtureWrite(cache,k.Key,nativeFixtureFundKey(slot),nativeFixtureFund{slot,expiry,n,owner.String(),"reserved"});err!=nil{return err}
 if err=nativeFixtureWrite(cache,k.Key,[]byte("state"),s);err!=nil{return err}
 write();return nil
}
func (k nativeFixtureLedger) settle(ctx sdk.Context,slot uint64,owner sdk.AccAddress,expire bool)error{
 if slot==0{return fmt.Errorf("zero slot")}
 cache,write:=ctx.CacheContext()
 s,err:=k.state(cache);if err!=nil{return err}
 var f nativeFixtureFund
 if err=nativeFixtureRead(cache,k.Key,nativeFixtureFundKey(slot),&f);err!=nil{return err}
 if f.Slot!=slot||f.Status!="reserved"||!f.Amount.IsPositive()||s.Held.LT(f.Amount){return fmt.Errorf("closed or invalid fund")}
 if expire {
  if s.Ordinal<f.Expiry{return fmt.Errorf("early expiry")}
  f.Status="expired"
 }else{
  if s.Ordinal>=f.Expiry||owner.String()!=f.Owner{return fmt.Errorf("expired or foreign claim")}
  if err=k.Bank.SendCoins(cache,nativeFixtureAddress("rarity"),owner,nativeFixtureCoin(f.Amount));err!=nil{return err}
  f.Status="claimed"
 }
 s.Held=s.Held.Sub(f.Amount)
 if err=k.invariant(cache,s);err!=nil{return err}
 // Terminal fund record stays permanently; never reuse after expiry.
 if err=nativeFixtureWrite(cache,k.Key,nativeFixtureFundKey(slot),f);err!=nil{return err}
 if err=nativeFixtureWrite(cache,k.Key,[]byte("state"),s);err!=nil{return err}
 write();return nil
}
func (k nativeFixtureLedger) help(ctx sdk.Context,id string,recipient sdk.AccAddress,n sdkmath.Int)error{
 cache,write:=ctx.CacheContext()
 s,err:=k.state(cache);if err!=nil{return err}
 key:=[]byte("help/"+id)
 if id==""||len(id)>64||len(recipient)!=20||!n.IsPositive()||cache.KVStore(k.Key).Has(key)||k.balance(cache,"humanity").LT(n){return fmt.Errorf("invalid settlement")}
 burn:=n.QuoRaw(10);pay:=n.Sub(burn)
 if err=k.Bank.SendCoins(cache,nativeFixtureAddress("humanity"),recipient,nativeFixtureCoin(pay));err!=nil{return err}
 if burn.IsPositive(){
  if err=k.Bank.SendCoinsFromAccountToModule(cache,nativeFixtureAddress("humanity"),govtypes.ModuleName,nativeFixtureCoin(burn));err!=nil{return err}
  if err=k.Bank.BurnCoins(cache,govtypes.ModuleName,nativeFixtureCoin(burn));err!=nil{return err}
 }
 s.Burned=s.Burned.Add(burn)
 if err=k.invariant(cache,s);err!=nil{return err}
 cache.KVStore(k.Key).Set(key,[]byte{1})
 if err=nativeFixtureWrite(cache,k.Key,[]byte("state"),s);err!=nil{return err}
 write();return nil
}

type nativeFixtureFailBurn struct{nativeFixtureBank}
func (nativeFixtureFailBurn) BurnCoins(context.Context,string,sdk.Coins)error{return fmt.Errorf("injected late burn failure")}

func TestNativeSDKMonetaryFixture(t *testing.T){
 genesis,expected:=loadProductionGenesis(t)
 config:=simtestutil.DefaultStartUpConfig()
 defer config.DB.Close()
 validators,err:=config.ValidatorSet();require.NoError(t,err)
 owner:=config.GenesisAccounts[0]
 initial,err:=monetary.Parse("100000000");require.NoError(t,err)
 allocation:=nativeFixtureAmount(initial)
 open:=func(db dbm.DB)(*App,nativeFixtureLedger){
  t.Cleanup(func(){require.NoError(t,db.Close())})
  key:=storetypes.NewKVStoreKey("native_monetary_fixture")
  a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key)})
  return a,nativeFixtureLedger{key,a.BankKeeper}
 }
 db:=dbm.NewMemDB();a,k:=open(db)
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),validators,
 []authtypes.GenesisAccount{owner.GenesisAccount},
 banktypes.Balance{Address:owner.GetAddress().String(),Coins:owner.Coins.Add(sdk.NewCoin(nativeFixtureDenom,allocation))})
 require.NoError(t,err)
 state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC()
 params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,err)
 step:=func(a *App,h int64){
  t.Helper()
  _,err:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),NextValidatorsHash:validators.Hash()});require.NoError(t,err)
  _,err=a.Commit();require.NoError(t,err);assertBankSupply(t,a)
 }
 step(a,1)
 view:=func(a *App)sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:a.LastBlockHeight()})}
 ctx:=view(a)
 require.NoError(t,k.init(ctx,allocation))
 fail:=k;fail.Bank=nativeFixtureFailBurn{k.Bank}
 require.ErrorContains(t,fail.emit(ctx,1,1),"injected late burn failure")
 require.Equal(t,allocation,k.Bank.GetSupply(ctx,nativeFixtureDenom).Amount)
 before,err:=k.state(ctx);require.NoError(t,err);require.Zero(t,before.Ordinal)
 for _,name:=range nativeFixtureBuckets{require.True(t,k.balance(ctx,name).IsZero())}
 // Find actual canonical Genesis slots using the existing V1 evaluator.
 slots:=[]uint64{};scores:=map[uint64]uint32{}
 pi,phi:=expected.PiDigits[:999999],expected.PhiDigits[:999999]
 for i:=uint64(0);i<1000000&&len(slots)<2;i++{
  v,err:=rarity.AnalyzeV1(i,pi,phi);require.NoError(t,err)
  if v.Score>190{slots=append(slots,i+1);scores[i+1]=v.Score}
 }
 require.Len(t,slots,2)
 sort.Slice(slots,func(i,j int)bool{return slots[i]<slots[j]})
 first,second:=slots[0],slots[1]
 five,err:=monetary.Parse("5");require.NoError(t,err)
 ten,err:=monetary.Parse("10");require.NoError(t,err)
 beneficiary:=nativeFixtureAddress("recipient")
 require.NoError(t,k.emit(ctx,1,first))
 require.Error(t,k.emit(ctx,1,first))
 require.Error(t,k.reserve(ctx,first,first+2,beneficiary,nativeFixtureAmount(five),190))
 require.NoError(t,k.reserve(ctx,first,first+2,beneficiary,nativeFixtureAmount(five),scores[first]))
 require.Error(t,k.reserve(ctx,first,first+2,beneficiary,nativeFixtureAmount(five),scores[first]))
 require.Error(t,k.settle(ctx,first,owner.GetAddress(),false))
 require.NoError(t,k.settle(ctx,first,beneficiary,false))
 require.Error(t,k.settle(ctx,first,beneficiary,false))
 require.NoError(t,k.emit(ctx,first+1,second))
 require.NoError(t,k.reserve(ctx,second,second+2,beneficiary,nativeFixtureAmount(ten),scores[second]))
 require.Error(t,k.settle(ctx,second,beneficiary,true))
 require.NoError(t,k.emit(ctx,second+1,second+2))
 require.Error(t,k.settle(ctx,second,beneficiary,false))
 require.NoError(t,k.settle(ctx,second,beneficiary,true))
 require.NoError(t,k.help(ctx,"h1",beneficiary,nativeFixtureAmount(ten)))
 require.Error(t,k.help(ctx,"h1",beneficiary,nativeFixtureAmount(ten)))
 require.Equal(t,nativeFixtureAmount(five).Add(nativeFixtureAmount(ten).Sub(nativeFixtureAmount(ten).QuoRaw(10))),k.Bank.GetBalance(ctx,beneficiary,nativeFixtureDenom).Amount)
 // Commit the fixture store and bank state using the existing isolated app.
 step(a,2)
 ctx=view(a)
 saved,err:=k.state(ctx);require.NoError(t,err)
 require.True(t,saved.Held.IsZero())
 image:=recoveryImage(t,db);fresh,err:=restoreImage(image,sha256.Sum256(image));require.NoError(t,err)
 restored,rk:=open(fresh)
 require.Equal(t,a.LastCommitID().Hash,restored.LastCommitID().Hash)
 got,err:=rk.state(view(restored));require.NoError(t,err);require.Equal(t,saved,got)
 require.Error(t,rk.settle(view(restored),first,beneficiary,false))
 require.Error(t,rk.settle(view(restored),second,beneficiary,true))
 // A synthetic score at the distant row boundary is an explicitly
 // artificial eligibility fixture, not an actual future Pi/Phi observation.
 // Keep a funded reservation alive over halving and another restart.
 boundary:=monetary.Boundary(1).Uint64()
 for _,pair:=range []struct{a *App;k nativeFixtureLedger}{{a,k},{restored,rk}}{
  c:=view(pair.a)
  require.NoError(t,pair.k.emit(c,saved.Ordinal+1,boundary))
  require.NoError(t,pair.k.reserve(c,boundary,boundary+4,beneficiary,nativeFixtureAmount(ten),195))
  step(pair.a,3)
  st,err:=pair.k.state(view(pair.a));require.NoError(t,err)
  require.Equal(t,nativeFixtureAmount(ten),st.Held)
 }
 require.Equal(t,a.LastCommitID().Hash,restored.LastCommitID().Hash)
 boundaryImage:=recoveryImage(t,fresh)
 nextDB,err:=restoreImage(boundaryImage,sha256.Sum256(boundaryImage));require.NoError(t,err)
 restarted,nk:=open(nextDB)
 require.Equal(t,a.LastCommitID().Hash,restarted.LastCommitID().Hash)
 for _,pair:=range []struct{a *App;k nativeFixtureLedger}{{a,k},{restarted,nk}}{
  c:=view(pair.a)
  before,err:=pair.k.state(c);require.NoError(t,err)
  require.NoError(t,pair.k.emit(c,boundary+1,boundary+1))
  after,err:=pair.k.state(c);require.NoError(t,err)
  fifty,_:=monetary.Parse("50")
  require.Equal(t,nativeFixtureAmount(fifty),after.Gross.Sub(before.Gross))
  require.Equal(t,before.Held,after.Held)
  require.NoError(t,pair.k.settle(c,boundary,beneficiary,false))
  require.Error(t,pair.k.settle(c,boundary,beneficiary,false))
  step(pair.a,4)
  st,err:=pair.k.state(view(pair.a));require.NoError(t,err)
  require.Equal(t,boundary+1,st.Ordinal)
  require.True(t,st.Held.IsZero())
  require.NoError(t,pair.k.invariant(view(pair.a),st))
 }
 require.Equal(t,a.LastCommitID().Hash,restarted.LastCommitID().Hash)
 t.Log("PASS isolated SDK native fixture mint/burn, late-failure rollback, Genesis rarity claims/expiry, Humanity and persistent reservation across candidate halving")
}

// A separate cap-near Genesis uses an additional fixture denomination. It
// does not modify native stake, staking parameters or mainnet allocation.
func TestNativeSDKCapNoRemintFixture(t *testing.T){
 db:=dbm.NewMemDB();t.Cleanup(func(){require.NoError(t,db.Close())})
 key:=storetypes.NewKVStoreKey("native_cap_fixture")
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key)})
 k:=nativeFixtureLedger{key,a.BankKeeper}
 config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
 validators,err:=config.ValidatorSet();require.NoError(t,err)
 owner:=config.GenesisAccounts[0]
 capValue,_:=monetary.Parse("100000000000")
 capAmount:=nativeFixtureAmount(capValue)
 allocation:=capAmount.SubRaw(101)
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),validators,
 []authtypes.GenesisAccount{owner.GenesisAccount},
 banktypes.Balance{Address:owner.GetAddress().String(),Coins:owner.Coins.Add(sdk.NewCoin(nativeFixtureDenom,allocation))})
 require.NoError(t,err)
 genesis,_:=loadProductionGenesis(t)
 state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC()
 params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,err)
 _,err=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:1,Time:start.Add(time.Second),NextValidatorsHash:validators.Hash()});require.NoError(t,err)
 _,err=a.Commit();require.NoError(t,err)
 ctx:=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:1})
 require.NoError(t,k.init(ctx,allocation))
 require.NoError(t,k.emit(ctx,1,1))
 s,err:=k.state(ctx);require.NoError(t,err)
 require.Equal(t,capAmount,s.Gross)
 require.True(t,s.Burned.IsPositive())
 require.NoError(t,k.help(ctx,"cap-help",nativeFixtureAddress("cap-recipient"),sdkmath.NewInt(10)))
 after,err:=k.state(ctx);require.NoError(t,err)
 require.Equal(t,s.Burned.AddRaw(1),after.Burned)
 require.NoError(t,k.emit(ctx,2,monetary.Boundary(2).Uint64()+1))
 done,err:=k.state(ctx);require.NoError(t,err)
 require.Equal(t,capAmount,done.Gross)
 require.Equal(t,after.Burned,done.Burned)
 require.NoError(t,k.invariant(ctx,done))
 require.Equal(t,capAmount.Sub(done.Burned),k.Bank.GetSupply(ctx,nativeFixtureDenom).Amount)
 assertBankSupply(t,a)
 t.Log("PASS SDK fixture partial cap mint, burn and subsequent zero emission")
}
