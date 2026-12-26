//go:build rarity_service

package app

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/rand"
 "os"
 "path/filepath"
 "testing"
 "strings"
 "time"

 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
 distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 msg "github.com/xpective/inpinity-pyramid/chain/x/monetary/msgserver"
)

func TestRegularNativeRarityService(t *testing.T){
 t.Run("rarity",func(t *testing.T){runRegularNativeRarityService(t,false,false)})
 t.Run("combined-citizen-rarity",func(t *testing.T){runRegularNativeRarityService(t,true,false)})
 t.Run("joint-liquidity-restart",func(t *testing.T){runRegularNativeRarityService(t,true,true)})
}

func runRegularNativeRarityService(t *testing.T,combined,joint bool){
 start:=time.Unix(1700000000,0).UTC()
 unit:=sdkmath.NewInt(1000000000000000000);fee:=unit.QuoRaw(100)
 coins:=func(n int64)sdk.Coins{return sdk.NewCoins(sdk.NewCoin("uinpi",unit.MulRaw(n)))}
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,err:=cfg.ValidatorSet();require.NoError(t,err)
 priv,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner,peer:=sdk.AccAddress(priv.PubKey().Address()),sdk.AccAddress(peerKey.PubKey().Address())
 var proposalID uint64
 var initReq abci.RequestInitChain
 ownerUnits:=int64(10);if combined{ownerUnits+=1000}
 require.NoError(t,withNativeRelease(func(a *App)error{
  require.Nil(t,a.MsgServiceRouter().Handler(&msg.MsgClaimRarity{}))
  state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
   []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,priv.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
   banktypes.Balance{Address:owner.String(),Coins:coins(ownerUnits)},banktypes.Balance{Address:peer.String(),Coins:coins(10)})
  require.NoError(t,err)
  var mg minttypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[minttypes.ModuleName],&mg);mg.Params.MintDenom="uinpi"
  state[minttypes.ModuleName]=a.AppCodec().MustMarshalJSON(&mg)
  var gg govv1.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[govtypes.ModuleName],&gg)
  gg.Params.MinDeposit=coins(1);gg.Params.ExpeditedMinDeposit=coins(4)
  if joint {
   proposalID=gg.StartingProposalId
   gg.Params.MinInitialDepositRatio="0";gg.Params.MinDepositRatio="0"
   gg.Params.ProposalCancelRatio="0.5";gg.Params.ProposalCancelDest=""
   require.NoError(t,gg.Params.ValidateBasic())
  }
  state[govtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&gg)
  var sg slashingtypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[slashingtypes.ModuleName],&sg)
  cons:=sdk.ConsAddress(vals.Validators[0].Address)
  sg.SigningInfos=[]slashingtypes.SigningInfo{{Address:cons.String(),
   ValidatorSigningInfo:slashingtypes.NewValidatorSigningInfo(cons,1,0,time.Unix(0,0).UTC(),false,0)}}
  state[slashingtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&sg)
  genesis,_:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
  raw,err:=json.Marshal(state);require.NoError(t,err)
  params:=*simtestutil.DefaultConsensusParams
  initReq=abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params}
  return nil
 }))
 sum:=sha256.Sum256(initReq.AppStateBytes);pin:=hex.EncodeToString(sum[:])
 // macOS may alias its temporary directory, resolve the private parent first.
 parent,err:=filepath.EvalSymlinks(t.TempDir());require.NoError(t,err)
 dir:=filepath.Join(parent,"native-review")
 // The combined profile is a separate disposable test home, not a
 // change to the pinned Rarity-only DB format or production registration.
 // Separate private store, never mounted in the regular daemon.
 creatorClaims := newCreatorClaimFixture()
 var creatorPin, vaultPin string
 vaultClaims := newJointVaultFixture()
 movements := jointMovements{owner:owner, peer:peer, creator:&creatorClaims, vault:&vaultClaims,
  unit:unit.String(), fee:fee.String(), success:make(map[int64]map[int]string)}
 var hybridKey *storetypes.KVStoreKey
 var reader money.NativeHybridOwningReader
 var obligation, otherObligation monetary.NativeCustodyClaim
 seedLiquidity:=func(a *App,ctx sdk.Context){
  t.Helper()
  cache,commit:=ctx.CacheContext()
  validators,long,hybrid,matching:=nativeFixtureAddress("joint-validators"),nativeFixtureAddress("joint-long"),nativeFixtureAddress("joint-hybrid"),nativeFixtureAddress("joint-matching")
  addr:=func(x sdk.AccAddress)string{return hex.EncodeToString(x)}
  accounts:=monetary.NativeVaultAccounts{Validators:addr(validators),LongTerm:addr(long),Hybrid:addr(hybrid),Matching:addr(matching)}
  identity:=monetary.LiquidityPolicyIdentity{ChainID:nativeReleaseNetwork,GenesisHash:pin,EngineHash:strings.Repeat("4",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"quote",LPDenom:"lp",LPCustody:addr(nativeFixtureAddress("joint-lp")),RosterHash:strings.Repeat("5",64)}
  policy,e:=monetary.BuildLiquidityPolicyManifest(identity,monetary.LiquidityBudgetPolicy{Burst:"12",PerTx:"10"},"100");require.NoError(t,e)
  pp,e:=monetary.LiquidityPolicyManifestPin(policy);require.NoError(t,e)
  funding,e:=monetary.NewLiquidityFundingState("100");require.NoError(t,e)
  transfer:=func(from,to sdk.AccAddress,n int64){
   require.NoError(t,a.BankKeeper.SendCoins(cache,from,to,sdk.NewCoins(sdk.NewCoin("uinpi",sdkmath.NewInt(n)))))
  }
  balances:=func()monetary.LiquidityFundingBalances{
   get:=func(x sdk.AccAddress)string{return a.BankKeeper.GetBalance(cache,x,"uinpi").Amount.String()}
   return monetary.LiquidityFundingBalances{Validators:get(validators),LongTerm:get(long),Hybrid:get(hybrid),Matching:get(matching),Supply:a.BankKeeper.GetSupply(cache,"uinpi").Amount.String()}
  }
  // Existing test coins, small base units, no validator reward attribution.
  transfer(owner,validators,2000)
  before:=balances()
  transfer(validators,long,70);transfer(validators,hybrid,20);transfer(validators,matching,10)
  after:=balances()
  funding,e=monetary.ReconcileLiquidityFunding(policy.Budget,funding,1,"2000",before,after);require.NoError(t,e)
  obligation=monetary.NativeCustodyClaim{ID:"liquidity/joint-fixture",Module:"liquidity",Custody:accounts.Hybrid,Owner:addr(owner),Units:"7"}
  action:=monetary.NativeHybridEntitlementAction{Kind:"reserve",Claim:obligation,Units:"7",EvidencePin:strings.Repeat("6",64)}
  book,budget,e:=monetary.PlanHybridOwnerAction(monetary.NewHybridOwnerBook(pp,accounts.Hybrid),pp,accounts.Hybrid,policy.Budget,funding.Budget,after.Hybrid,action);require.NoError(t,e)
  otherObligation=monetary.NativeCustodyClaim{ID:"liquidity/peer-fixture",Module:"liquidity",Custody:accounts.Hybrid,Owner:addr(peer),Units:"3"}
  otherAction:=monetary.NativeHybridEntitlementAction{Kind:"reserve",Claim:otherObligation,Units:"3",EvidencePin:strings.Repeat("7",64)}
  book,budget,e=monetary.PlanHybridOwnerAction(book,pp,accounts.Hybrid,policy.Budget,budget,after.Hybrid,otherAction);require.NoError(t,e)
  // Each request fits individually, but 7+3+3 exceeds the shared burst of 12.
  excess:=otherAction
  excess.Claim.ID="liquidity/overflow"
  excess.EvidencePin=strings.Repeat("8",64)
  unchanged,unchangedBudget,rejectErr:=monetary.PlanHybridOwnerAction(book,pp,accounts.Hybrid,policy.Budget,budget,after.Hybrid,excess)
  require.ErrorContains(t,rejectErr,"overcommits funded budget")
  require.Equal(t,book,unchanged);require.Equal(t,budget,unchangedBudget)
  funding.Budget=budget
  state:=money.NativeHybridOwnerState{Book:book,Funding:funding,Nonce:3}
  require.NoError(t,nativeFixtureWrite(cache,hybridKey,money.NativeHybridOwnerReviewKey(),state))
  // Neither the reserved amount nor its owning record may escape the
  // transaction cache before publication.
  require.False(t,ctx.KVStore(hybridKey).Has(money.NativeHybridOwnerReviewKey()))
  require.True(t,a.BankKeeper.GetBalance(ctx,hybrid,"uinpi").Amount.IsZero())
  discarded,_:=cache.CacheContext()
  discarded.KVStore(hybridKey).Delete(money.NativeHybridOwnerReviewKey())
  require.NoError(t,a.BankKeeper.SendCoins(discarded,hybrid,owner,sdk.NewCoins(sdk.NewCoin("uinpi",sdkmath.NewInt(7)))))
  require.True(t,cache.KVStore(hybridKey).Has(money.NativeHybridOwnerReviewKey()))
  require.Equal(t,after,balances())
  reader=money.NativeHybridOwningReader{Policy:policy,PolicyPin:pp,Accounts:accounts,Ordinal:1}
  commit()
 }
 var citizenKey *storetypes.KVStoreKey
 open:=func(fn func(*App)error)error{
  if !combined{return withPinnedNativeReviewDB(dir,pin,owner,fn)}
  home:=filepath.Join(parent,"combined-review")
  if err:=os.MkdirAll(home,0700);err!=nil{return err}
  db,err:=dbm.NewGoLevelDB("application",home,nil);if err!=nil{return err};defer db.Close()
  n,err:=newNativeReleaseOptions(filepath.Join(home,"home"));if err!=nil{return err}
  n.genesisPin=pin;n.rarityAuthority=owner
  if joint {
   n.reviewCustody=true
   return withNativeReviewOptions(n,db,func(a *App)error{
    stores:=a.nativeCustody
    require.NotNil(t,stores)
    citizenKey=stores.citizen.Key
    hybridKey,creatorClaims.key,vaultClaims.key,movements.key=stores.hybrid,stores.creator,stores.vault,stores.movements
    return fn(a)
   })
  }
  citizenKey=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  return withNativeReviewOptions(n,db,fn,func(b *baseapp.BaseApp){b.MountStores(citizenKey)})
 }
 var committedHash,archivePin string
 var previousReader money.NativeHybridOwningReader
 var previousHeight int64
 var previousPin string
 var jointHeights []int64
 fees := jointFeeAudit{signers: make(map[string]string), expected: make(map[int64][]jointFeeReceipt)}
 view:=func(a *App)sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{
  ChainID:nativeReleaseNetwork,Height:a.LastBlockHeight(),Time:start.Add(time.Duration(a.LastBlockHeight())*time.Second)})}
 step:=func(a *App,h int64,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper();hash:=sha256.Sum256([]byte(fmt.Sprintf("native-rarity-review/%d",h)))
  req:=&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),
   Hash:hash[:],NextValidatorsHash:vals.Hash(),ProposerAddress:vals.Validators[0].Address,Txs:txs}
  if h>1{req.DecidedLastCommit=abci.CommitInfo{Votes:[]abci.VoteInfo{{
   Validator:abci.Validator{Address:vals.Validators[0].Address,Power:1},BlockIdFlag:cmtproto.BlockIDFlagCommit,
  }}}}
  if joint && h >= 109 {
   fees.before = a.BankKeeper.GetBalance(view(a),authtypes.NewModuleAddress(distrtypes.ModuleName),"uinpi").Amount
  }
  result,err:=a.FinalizeBlock(req);require.NoError(t,err)
  _,err=a.Commit();require.NoError(t,err)
  require.Len(t,result.TxResults,len(txs))
  if joint && h == 108 {
   _,baseline,_:=provenFixtureInventory(t,a,view(a),pin)
   fees.flow.check(t,a,view(a),baseline.Balances,nil)
  }
  if joint && h >= 109 { fees.check(t,a,view(a),pin,fee,txs,result.TxResults,result.Events) }
  if joint { movements.recordResults(h,txs,result.TxResults) }
  return result.TxResults
 }
 sign:=func(a *App,key *secp256k1.PrivKey,m sdk.Msg)[]byte{
  t.Helper();acc:=a.AuthKeeper.GetAccount(view(a),sdk.AccAddress(key.PubKey().Address()))
  tx,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),a.TxConfig(),[]sdk.Msg{m},
   sdk.NewCoins(sdk.NewCoin("uinpi",fee)),30000000,nativeReleaseNetwork,
   []uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key);require.NoError(t,err)
  raw,err:=a.TxConfig().TxEncoder()(tx);require.NoError(t,err)
  if joint { fees.signers[vaultTxPin(raw)] = hex.EncodeToString(key.PubKey().Address()) }
  return raw
 }
 creatorStep := func(a *App, h int64, txs ...[]byte) []*abci.ExecTxResult {
  if joint { return creatorClaims.paymentBlock(t,a,h,txs,fee,sign,step,view) }
  return step(a,h,txs...)
 }
 // Expected owners and amounts are derived from the signed registration
 // fixture, not from the keeper roster being checked. Bank memberships
 // and the local committed root are collected independently.
 verifyRarity:=func(a *App,k money.Keeper,owners ...sdk.AccAddress){
  t.Helper()
  ctx:=view(a)
  id,bank,bankProof:=provenFixtureInventory(t,a,ctx,pin)
  _,moduleHash,err:=k.ExportStore(ctx);require.NoError(t,err)
  custody:=hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName+"_rarity"))
  expected:=[]monetary.NativeCustodyClaim{}
  for _,addr:=range owners{
   who:=hex.EncodeToString(addr)
   expected=append(expected,monetary.NativeCustodyClaim{ID:"rarity/108/"+who,Module:"rarity",Custody:custody,Owner:who,Units:unit.String()})
  }
  point:=monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,Claims:expected,ModuleStateHash:moduleHash}}
  digest,err:=monetary.NativeCheckpointPin(point);require.NoError(t,err)
  require.NoError(t,k.VerifyRarityCustodyAt(ctx,id,point,digest))
  inventory,err:=k.ReviewNativeReserveInventory(ctx,id,point,digest);require.NoError(t,err)
  require.Len(t,inventory.Balances,6);require.Equal(t,unit.MulRaw(int64(len(expected))).String(),inventory.RarityHeld)
  require.Equal(t,a.BankKeeper.GetBalance(ctx,authtypes.NewModuleAddress(money.ModuleName+"_validators"),"uinpi").Amount.String(),inventory.Balances["validators"])
  actual,err:=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.ElementsMatch(t,expected,actual)
  if combined{
   citizen,err:=escrow.NewNativeFixture(citizenKey,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,err)
   who:=hex.EncodeToString(owner)
   principal:=monetary.NativeCustodyClaim{ID:"citizen/"+who,Module:"citizen",Owner:who,Custody:hex.EncodeToString(escrow.NativeVault(owner)),Units:escrow.NativeDeposit().Amount.String()}
   all:=append([]monetary.NativeCustodyClaim{principal},expected...)
   reports:=[]monetary.NativeCustodySource{{Identity:id,Module:"citizen",Claims:[]monetary.NativeCustodyClaim{principal}},{Identity:id,Module:"rarity",Claims:expected}}
   for _,name:=range []string{"creator","vault","liquidity"}{reports=append(reports,monetary.NativeCustodySource{Identity:id,Module:name})}
   full:=point;full.State.Claims=all
   fullPin,err:=monetary.NativeCheckpointPin(full);require.NoError(t,err)
   got,err:=k.ReviewKnownEconomicCustody(ctx,citizen,id,bank,reports,moduleHash,fullPin);require.NoError(t,err);require.ElementsMatch(t,all,got.Checkpoint.State.Claims)
   require.Equal(t,[]string{"citizen","rarity"},got.VerifiedModules)
   require.Equal(t,[]string{"creator","liquidity","vault"},got.UnverifiedModules)
   if joint{
    key:=money.NativeHybridOwnerReviewKey()
    q,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+money.NativeHybridOwnerReviewStore+"/key",Data:key,Height:id.StateHeight,Prove:true})
    require.NoError(t,e);require.Zero(t,q.Code,q.Log);require.Equal(t,id.StateHeight,q.Height)
    r:=reader;r.Bank=bankProof;r.Row=money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps}
    observed,e:=r.ReviewNativeOwningSource(ctx,id);require.NoError(t,e)
    first,second:=obligation,otherObligation
    if id.StateHeight>=113 { first.Units="5" }
    if id.StateHeight>=114 { second.Units="2" }
    require.Equal(t,[]monetary.NativeCustodyClaim{first,second},observed.Claims)
    require.Equal(t,[]string{"20","18","17","17"}[id.StateHeight-112],bank.Balances[reader.Accounts.Hybrid])
    // The independently pinned two-source view must fail when the third
    // reader is supplied, even though its own reduced hash is consistent.
    missing,e:=k.ReviewEconomicCustodyWithLiquidity(ctx,citizen,id,reports,moduleHash,fullPin,r)
    require.ErrorContains(t,e,"incomplete liquidity");require.Empty(t,missing)
    joined:=append([]monetary.NativeCustodySource(nil),reports...)
    joined[4]=observed
    rows,e:=monetary.ComposeNativeCustodyReview(bank,id,[]string{"citizen","rarity","creator","vault","liquidity"},joined);require.NoError(t,e)
    combinedPoint:=full;combinedPoint.State.Claims=rows
    combinedPin,e:=monetary.NativeCheckpointPin(combinedPoint);require.NoError(t,e)
    result,e:=k.ReviewEconomicCustodyWithLiquidity(ctx,citizen,id,joined,moduleHash,combinedPin,r);require.NoError(t,e)
    require.Equal(t,[]string{"citizen","rarity","liquidity"},result.VerifiedModules)
    require.Equal(t,[]string{"creator","vault"},result.UnverifiedModules)
    require.ElementsMatch(t,rows,result.Checkpoint.State.Claims)
    // Keep the three-source gate strict. Independently prove the private
    // Creator journal before combining it with those three sources.
    four := append([]monetary.NativeCustodySource(nil), joined...)
    four[2] = creatorClaims.prove(t, a, id, bank)
    roster, e := monetary.ComposeNativeCustodyReview(bank, id, []string{"citizen","rarity","creator","vault","liquidity"}, four)
    require.NoError(t, e)
    point4 := combinedPoint
    point4.State.Claims = roster
    pin4, e := monetary.NativeCheckpointPin(point4)
    require.NoError(t, e)
    checked, e := k.ReviewEconomicCustodyWithRarity(ctx, citizen, id, bank, four, moduleHash, pin4)
    require.NoError(t, e)
    require.ElementsMatch(t, roster, checked.State.Claims)
    if previousHeight == id.StateHeight { require.Equal(t, creatorPin, pin4) }
    creatorPin = pin4
    pin5 := vaultClaims.check(t, a, ctx, k, citizen, id, bank, four, point4, pin4, creatorClaims, r)
    if previousHeight == id.StateHeight { require.Equal(t, vaultPin, pin5) }
    vaultPin = pin5
    movements.verify(t,a,id)
    if previousHeight == id.StateHeight {
     for h:=int64(109);h<=id.StateHeight;h++ { fees.prove(t,a,h) }
    }
    if len(four[2].Claims) > 0 {
     require.NotEqual(t, combinedPin, pin4)
     _, e = k.ReviewEconomicCustodyWithRarity(ctx, citizen, id, bank, joined, moduleHash, pin4)
     require.Error(t, e)
    }
    // On either database reopen, independently rebuild the full checkpoint.
    // Even when liquidity is unchanged, reject an old
    // membership proof interchangeable with one from the current root.
    if previousHeight == id.StateHeight {
     require.Equal(t, previousPin, combinedPin, "checkpoint changed on reopen")
    } else if previousHeight != 0 {
     require.Equal(t, previousHeight+1, id.StateHeight)
     require.NotEqual(t, previousPin, combinedPin)
     staleBank, staleRow := r, r
     staleBank.Bank = previousReader.Bank
     staleRow.Row = previousReader.Row
     for _, tc := range []struct {
      label string
      input money.NativeHybridOwningReader
      digest string
     }{
      {"previous bank", staleBank, combinedPin},
      {"previous liquidity", staleRow, combinedPin},
      {"previous checkpoint", r, previousPin},
     } {
      rejected, err := k.ReviewEconomicCustodyWithLiquidity(ctx, citizen, id, joined, moduleHash, tc.digest, tc.input)
      require.Error(t, err, tc.label)
      require.Empty(t, rejected, tc.label)
     }
     t.Logf("joint custody rejected stale bank, liquidity and pin at H%d", id.StateHeight)
    }
    previousReader, previousHeight, previousPin = r, id.StateHeight, combinedPin
    jointHeights = append(jointHeights, id.StateHeight)
    broken:=r;broken.Row.Value=append(append([]byte(nil),r.Row.Value...),' ')
    rejected,e:=k.ReviewEconomicCustodyWithLiquidity(ctx,citizen,id,joined,moduleHash,combinedPin,broken)
    require.Error(t,e);require.Empty(t,rejected)
    wrong:=obligation;wrong.Units="6"
    joined[4].Claims=[]monetary.NativeCustodyClaim{wrong,otherObligation}
    _,e=k.ReviewEconomicCustodyWithLiquidity(ctx,citizen,id,joined,moduleHash,combinedPin,r)
    require.ErrorContains(t,e,"liquidity claim mismatch")
    _,e=r.ReviewNativeOwningSource(ctx.WithBlockHeight(id.StateHeight+1),id);require.Error(t,e)
    t.Logf("liquidity-only extension height=%d verified=3 unresolved=2 remaining=%s/%s owners=2",id.StateHeight,first.Units,second.Units)
   }
   // Empty placeholders are explicitly not a complete owning roster.
   incomplete,err:=k.ReviewAllNativeOwningCustody(ctx,citizen,id,bank,reports,moduleHash,fullPin,money.AdditionalNativeOwningSources{})
   require.ErrorContains(t,err,"missing owning liability reader");require.Empty(t,incomplete)
   // Independently re-pin an omitted principal or Rarity roster: neither
   // a valid digest nor sufficient balances justify missing obligations.
   omitted:=append([]monetary.NativeCustodySource(nil),reports...);omitted[0].Claims=nil
   bad,err:=k.ReviewKnownEconomicCustody(ctx,citizen,id,bank,omitted,moduleHash,digest);require.Error(t,err);require.Empty(t,bad)
   if len(expected)>0{
    omitted=append([]monetary.NativeCustodySource(nil),reports...);omitted[1].Claims=nil
    missing:=full;missing.State.Claims=[]monetary.NativeCustodyClaim{principal}
    missingPin,err:=monetary.NativeCheckpointPin(missing);require.NoError(t,err)
    bad,err=k.ReviewKnownEconomicCustody(ctx,citizen,id,bank,omitted,moduleHash,missingPin);require.ErrorContains(t,err,"incomplete Rarity");require.Empty(t,bad)
   }
  }
  if len(expected)>0{
   missing:=point;missing.State.Claims=nil
   missingPin,err:=monetary.NativeCheckpointPin(missing);require.NoError(t,err)
   require.ErrorContains(t,k.VerifyRarityCustodyAt(ctx,id,missing,missingPin),"incomplete Rarity")
   altered:=point;altered.State.Claims=append([]monetary.NativeCustodyClaim(nil),expected...)
   altered.State.Claims[0].Units="1"
   alteredPin,err:=monetary.NativeCheckpointPin(altered);require.NoError(t,err)
   require.ErrorContains(t,k.VerifyRarityCustodyAt(ctx,id,altered,alteredPin),"differs from keeper")
  }
 }
 require.NoError(t,open(func(a *App)error{
  require.NotNil(t,a.MsgServiceRouter().Handler(&msg.MsgClaimRarity{}))
  bad:=initReq;bad.AppStateBytes=append(append([]byte(nil),initReq.AppStateBytes...),' ')
  require.ErrorContains(t,a.validateNativeReviewGenesis(&bad),"pin mismatch")
  _,err:=a.InitChain(&initReq);require.NoError(t,err)
  for h:=int64(1);h<=108;h++{step(a,h)}
  if combined{
   citizen,err:=escrow.NewNativeFixture(citizenKey,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,err)
   if joint{movements.install(a);movements.installFeeAudit(a);seedLiquidity(a,view(a)); creatorClaims.setup(t,a,view(a),owner,fee,true)
    creatorClaims.install(a,fee)
    // Fund the two test signers from existing coins before installing the observer.
    require.NoError(t,a.BankKeeper.SendCoins(view(a),owner,vaultClaims.secondOwner,vaultCoins(fee.AddRaw(13))))
    require.NoError(t,a.BankKeeper.SendCoins(view(a),owner,vaultClaims.depositor,vaultCoins(fee.AddRaw(11))))
    require.NoError(t,a.BankKeeper.SendCoins(view(a),owner,vaultClaims.sponsor,vaultCoins(fee.MulRaw(6))))
    vaultClaims.install(a,fee)
   }
   require.NoError(t,citizen.InitNativeFixture(view(a)))
   a.BankKeeper.AppendSendRestriction(citizen.Observe)
   // Direct isolated keeper deposit, committed in H109; Rarity service
   // registration and payout remain signed SDK transactions.
   require.NoError(t,citizen.LockNative(view(a),owner))
  }
  r:=step(a,109,sign(a,priv,banktypes.NewMsgSend(owner,peer,coins(1))),
                 sign(a,peerKey,banktypes.NewMsgSend(peer,owner,coins(1))))
  for _,row:=range r{require.Zero(t,row.Code,row.Log)}
  signatures:=[]*msg.ReceiptSignature{}
  for i,key:=range []*secp256k1.PrivKey{priv,peerKey}{
   o,err:=eligibility.ReadObserved(view(a),a.nativeRelease.key,109,uint64(i));require.NoError(t,err)
   raw,err:=o.Receipt.SignBytes();require.NoError(t,err)
   sig,err:=key.Sign(raw);require.NoError(t,err)
   signatures=append(signatures,&msg.ReceiptSignature{TxIndex:uint64(i),PublicKey:key.PubKey().Bytes(),Signature:sig})
  }
  register:=func(addr sdk.AccAddress,rows []*msg.ReceiptSignature)sdk.Msg{
   return &msg.MsgRegisterRarityFund{Authority:addr.String(),Slot:108,Receipts:rows}
  }
  openingTxs := [][]byte{sign(a,priv,register(owner,signatures[:1]))}
  if joint {
   raw := sign(a,vaultClaims.depositKey,banktypes.NewMsgSend(vaultClaims.depositor,vaultClaims.account,vaultCoins(sdkmath.NewInt(11))))
   vaultClaims.opening = vaultTxPin(raw)
   openingTxs = append(openingTxs,raw)
  }
  openingResults := step(a,110,openingTxs...)
  require.NotZero(t,openingResults[0].Code)
  if joint {
   require.Zero(t,openingResults[1].Code,openingResults[1].Log)
   require.True(t,a.BankKeeper.GetBalance(view(a),vaultClaims.depositor,"uinpi").Amount.IsZero())
   require.Equal(t,"11",a.BankKeeper.GetBalance(view(a),vaultClaims.account,"uinpi").Amount.String())
  }
  secondTxs := [][]byte{sign(a,peerKey,register(peer,signatures))}
  if joint {
   raw := sign(a,vaultClaims.secondKey,banktypes.NewMsgSend(vaultClaims.secondOwner,vaultClaims.secondAccount,vaultCoins(sdkmath.NewInt(13))))
   vaultClaims.second.Opening = vaultTxPin(raw)
   secondTxs = append(secondTxs,raw)
  }
  secondResults := creatorStep(a,111,secondTxs...)
  require.NotZero(t,secondResults[0].Code)
  if joint {
   require.Zero(t,secondResults[1].Code,secondResults[1].Log)
   require.True(t,a.BankKeeper.GetBalance(view(a),vaultClaims.secondOwner,"uinpi").Amount.IsZero())
  }
  ok:=creatorStep(a,112,sign(a,priv,register(owner,[]*msg.ReceiptSignature{signatures[1],signatures[0]})))[0]
  require.Zero(t,ok.Code,ok.Log)
  k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  f,err:=k.RarityFund(view(a),108);require.NoError(t,err);require.Len(t,f.Claims,2)
  require.Equal(t,unit,f.Claims[0].Amount);require.Equal(t,unit,f.Claims[1].Amount)
  verifyRarity(a,k,owner,peer)
  committedHash=hex.EncodeToString(a.LastCommitID().Hash)
  _,archivePin,err=k.ExportStore(view(a));require.NoError(t,err)
  return nil
 }))
 if !combined{
  deny:=func(*App)error{t.Fatal("mismatched DB opened");return nil}
  require.Error(t,withPinnedNativeReviewDB(dir,pin,peer,deny))
  other:=sha256.Sum256([]byte("other genesis"))
  require.Error(t,withPinnedNativeReviewDB(dir,hex.EncodeToString(other[:]),owner,deny))
 }
 require.NoError(t,open(func(a *App)error{
  require.Equal(t,int64(112),a.LastBlockHeight())
  require.Equal(t,committedHash,hex.EncodeToString(a.LastCommitID().Hash))
  if joint { fees.flow.resumeReopened(t,a,view(a)) }
  if combined{citizen,err:=escrow.NewNativeFixture(citizenKey,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,err);a.BankKeeper.AppendSendRestriction(citizen.Observe)}
  k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  _,p,err:=k.ExportStore(view(a));require.NoError(t,err);require.Equal(t,archivePin,p)
  verifyRarity(a,k,owner,peer)
  if joint { movements.install(a);movements.installFeeAudit(a); vaultClaims.install(a,fee); creatorClaims.install(a,fee) }
  runPayment := func(h int64, tx []byte) *abci.ExecTxResult {
   if joint { return vaultClaims.paymentBlock(t,a,view(a),h,fee,tx,sign,creatorStep,view) }
   return step(a,h,tx)[0]
  }
  var cycles []string
  fundProof:=func()(monetary.NativeCheckpointIdentity,money.MonetaryStateValue){
   t.Helper();commit:=a.LastCommitID()
   id:=monetary.NativeCheckpointIdentity{ChainID:nativeReleaseNetwork,GenesisHash:pin,StateHeight:commit.Version,AppHash:hex.EncodeToString(commit.Hash)}
   q,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+money.ModuleName+"/key",Data:[]byte(fmt.Sprintf("rarity-fund/v1/%020d",108)),Height:commit.Version,Prove:true});require.NoError(t,e);require.Zero(t,q.Code,q.Log);require.Equal(t,commit.Version,q.Height)
   return id,money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps}
  }
  for i,key:=range []*secp256k1.PrivKey{peerKey,priv}{
   if joint {
    next:=view(a).WithBlockHeight(113+int64(i))
    if i==0 { movements.settleHybrid(t,a,next,hybridKey,reader,obligation,owner,2) } else {
     movements.settleHybrid(t,a,next,hybridKey,reader,otherObligation,peer,1)
    }
   }
   addr:=sdk.AccAddress(key.PubKey().Address());before:=a.BankKeeper.GetBalance(view(a),addr,"uinpi").Amount
   priorID,prior:=fundProof()
   paid:=runPayment(113+int64(i),sign(a,key,&msg.MsgClaimRarity{Owner:addr.String(),Slot:108}))
   require.Zero(t,paid.Code,paid.Log)
   require.Equal(t,before.Add(unit).Sub(fee),a.BankKeeper.GetBalance(view(a),addr,"uinpi").Amount)
   afterID,after:=fundProof();who:=hex.EncodeToString(addr)
   review,e:=money.VerifyRarityDisposition(a.nativeRelease.monetaryConfig(),priorID,afterID,108,who,"settle",prior,after);require.NoError(t,e);require.Equal(t,unit.String(),review.Units);cycles=append(cycles,review.KeeperCycle)
   _,e=money.VerifyRarityDisposition(a.nativeRelease.monetaryConfig(),priorID,afterID,108,who,"expire",prior,after);require.Error(t,e)
   _,e=money.VerifyRarityDisposition(a.nativeRelease.monetaryConfig(),priorID,afterID,108,who,"settle",prior,prior);require.Error(t,e)
   wrong:=after;wrong.Value=append([]byte(nil),after.Value...);wrong.Value[0]^=1
   _,e=money.VerifyRarityDisposition(a.nativeRelease.monetaryConfig(),priorID,afterID,108,who,"settle",prior,wrong);require.Error(t,e)
   if i==0{verifyRarity(a,k,owner)}else{verifyRarity(a,k)}
  }
  require.Len(t,cycles,2);require.NotEqual(t,cycles[0],cycles[1])
  priorID,prior:=fundProof()
  if joint { creatorClaims.setup(t,a,view(a),owner,fee,false) }
  require.NotZero(t,runPayment(115,sign(a,priv,&msg.MsgClaimRarity{Owner:owner.String(),Slot:108})).Code)
  afterID,after:=fundProof()
  _,err=money.VerifyRarityDisposition(a.nativeRelease.monetaryConfig(),priorID,afterID,108,hex.EncodeToString(owner),"settle",prior,after);require.Error(t,err)
  f,err:=k.RarityFund(view(a),108);require.NoError(t,err);require.True(t,f.Closed)
  verifyRarity(a,k)
  _,err=k.VerifyBlockSettlement(view(a));require.NoError(t,err);assertBankSupply(t,a)
  return nil
 }))
 if joint {
  // Reopen after both settlements and the rejected duplicate claim.
  require.NoError(t, open(func(a *App) error {
   require.Equal(t, int64(115), a.LastBlockHeight())
   fees.flow.resumeReopened(t,a,view(a))
   k, err := money.New(a.nativeRelease.key, a.BankKeeper, a.nativeRelease.monetaryConfig())
   require.NoError(t, err)
   fund, err := k.RarityFund(view(a), 108)
   require.NoError(t, err)
   require.True(t, fund.Closed)
   verifyRarity(a, k)
   require.EqualValues(t,5,a.AuthKeeper.GetAccount(view(a),creatorClaims.custody).GetSequence())
   require.True(t,a.BankKeeper.GetBalance(view(a),creatorClaims.sponsor,"uinpi").Amount.IsZero())
   require.EqualValues(t,3,a.AuthKeeper.GetAccount(view(a),vaultClaims.account).GetSequence())
   require.True(t,a.BankKeeper.GetBalance(view(a),vaultClaims.sponsor,"uinpi").Amount.IsZero())
   // Drain the final collector balance after the second restart.
   movements.stressRotation(t,view(a))
   step(a,116)
   require.Equal(t,26,fees.paid)
   fees.flow.checkDirectSwap(t,a,view(a),owner,peer)
   movements.installFeeAudit(a)
   action:=&banktypes.MsgUpdateParams{Authority:a.GovKeeper.GetAuthority(),Params:a.BankKeeper.GetParams(view(a))}
   proposal,err:=govv1.NewMsgSubmitProposal([]sdk.Msg{action},coins(2),owner.String(),"",
    "Private flow accounting","Exercise governance cancellation and burn reconciliation",false)
   require.NoError(t,err)
   submitted:=step(a,117,sign(a,priv,proposal))[0]
   require.Zero(t,submitted.Code,submitted.Log)
   canceled:=step(a,118,sign(a,priv,govv1.NewMsgCancelProposal(proposalID,owner.String())))[0]
   require.Zero(t,canceled.Code,canceled.Log)
   require.Equal(t,unit,fees.flow.last.ExternalBurned)
   step(a,119)
   require.Equal(t,28,fees.paid)
   require.Equal(t,unit,fees.flow.last.ExternalBurned)
   require.Equal(t,6,fees.failed)
   require.Equal(t,2,fees.replayed)
   assertBankSupply(t, a)
   return nil
  }))
  require.Equal(t, []int64{112, 112, 113, 114, 115, 115}, jointHeights)
 }
}
