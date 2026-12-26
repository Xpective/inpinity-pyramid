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
 t.Run("rarity",func(t *testing.T){runRegularNativeRarityService(t,false)})
 t.Run("combined-citizen-rarity",func(t *testing.T){runRegularNativeRarityService(t,true)})
}

func runRegularNativeRarityService(t *testing.T,combined bool){
 start:=time.Unix(1700000000,0).UTC()
 unit:=sdkmath.NewInt(1000000000000000000);fee:=unit.QuoRaw(100)
 coins:=func(n int64)sdk.Coins{return sdk.NewCoins(sdk.NewCoin("uinpi",unit.MulRaw(n)))}
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,err:=cfg.ValidatorSet();require.NoError(t,err)
 priv,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner,peer:=sdk.AccAddress(priv.PubKey().Address()),sdk.AccAddress(peerKey.PubKey().Address())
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
 var citizenKey *storetypes.KVStoreKey
 open:=func(fn func(*App)error)error{
  if !combined{return withPinnedNativeReviewDB(dir,pin,owner,fn)}
  home:=filepath.Join(parent,"combined-review")
  if err:=os.MkdirAll(home,0700);err!=nil{return err}
  db,err:=dbm.NewGoLevelDB("application",home,nil);if err!=nil{return err};defer db.Close()
  n,err:=newNativeReleaseOptions(filepath.Join(home,"home"));if err!=nil{return err}
  n.genesisPin=pin;n.rarityAuthority=owner
  citizenKey=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  return withNativeReviewOptions(n,db,fn,func(b *baseapp.BaseApp){b.MountStores(citizenKey)})
 }
 var committedHash,archivePin string
 view:=func(a *App)sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{
  ChainID:nativeReleaseNetwork,Height:a.LastBlockHeight(),Time:start.Add(time.Duration(a.LastBlockHeight())*time.Second)})}
 step:=func(a *App,h int64,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper();hash:=sha256.Sum256([]byte(fmt.Sprintf("native-rarity-review/%d",h)))
  req:=&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),
   Hash:hash[:],NextValidatorsHash:vals.Hash(),ProposerAddress:vals.Validators[0].Address,Txs:txs}
  if h>1{req.DecidedLastCommit=abci.CommitInfo{Votes:[]abci.VoteInfo{{
   Validator:abci.Validator{Address:vals.Validators[0].Address,Power:1},BlockIdFlag:cmtproto.BlockIDFlagCommit,
  }}}}
  result,err:=a.FinalizeBlock(req);require.NoError(t,err)
  _,err=a.Commit();require.NoError(t,err)
  require.Len(t,result.TxResults,len(txs))
  return result.TxResults
 }
 sign:=func(a *App,key *secp256k1.PrivKey,m sdk.Msg)[]byte{
  t.Helper();acc:=a.AuthKeeper.GetAccount(view(a),sdk.AccAddress(key.PubKey().Address()))
  tx,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),a.TxConfig(),[]sdk.Msg{m},
   sdk.NewCoins(sdk.NewCoin("uinpi",fee)),30000000,nativeReleaseNetwork,
   []uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key);require.NoError(t,err)
  raw,err:=a.TxConfig().TxEncoder()(tx);require.NoError(t,err);return raw
 }
 // Expected owners and amounts are derived from the signed registration
 // fixture, not from the keeper roster being checked. Bank memberships
 // and the local committed root are collected independently.
 verifyRarity:=func(a *App,k money.Keeper,owners ...sdk.AccAddress){
  t.Helper()
  ctx:=view(a)
  id,bank,_:=provenFixtureInventory(t,a,ctx,pin)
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
  require.NotZero(t,step(a,110,sign(a,priv,register(owner,signatures[:1])))[0].Code)
  require.NotZero(t,step(a,111,sign(a,peerKey,register(peer,signatures)))[0].Code)
  ok:=step(a,112,sign(a,priv,register(owner,[]*msg.ReceiptSignature{signatures[1],signatures[0]})))[0]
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
  if combined{citizen,err:=escrow.NewNativeFixture(citizenKey,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,err);a.BankKeeper.AppendSendRestriction(citizen.Observe)}
  k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  _,p,err:=k.ExportStore(view(a));require.NoError(t,err);require.Equal(t,archivePin,p)
  verifyRarity(a,k,owner,peer)
  var cycles []string
  fundProof:=func()(monetary.NativeCheckpointIdentity,money.MonetaryStateValue){
   t.Helper();commit:=a.LastCommitID()
   id:=monetary.NativeCheckpointIdentity{ChainID:nativeReleaseNetwork,GenesisHash:pin,StateHeight:commit.Version,AppHash:hex.EncodeToString(commit.Hash)}
   q,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+money.ModuleName+"/key",Data:[]byte(fmt.Sprintf("rarity-fund/v1/%020d",108)),Height:commit.Version,Prove:true});require.NoError(t,e);require.Zero(t,q.Code,q.Log);require.Equal(t,commit.Version,q.Height)
   return id,money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps}
  }
  for i,key:=range []*secp256k1.PrivKey{peerKey,priv}{
   addr:=sdk.AccAddress(key.PubKey().Address());before:=a.BankKeeper.GetBalance(view(a),addr,"uinpi").Amount
   priorID,prior:=fundProof()
   paid:=step(a,113+int64(i),sign(a,key,&msg.MsgClaimRarity{Owner:addr.String(),Slot:108}))[0]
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
  require.NotZero(t,step(a,115,sign(a,priv,&msg.MsgClaimRarity{Owner:owner.String(),Slot:108}))[0].Code)
  afterID,after:=fundProof()
  _,err=money.VerifyRarityDisposition(a.nativeRelease.monetaryConfig(),priorID,afterID,108,hex.EncodeToString(owner),"settle",prior,after);require.Error(t,err)
  f,err:=k.RarityFund(view(a),108);require.NoError(t,err);require.True(t,f.Closed)
  verifyRarity(a,k)
  _,err=k.VerifyBlockSettlement(view(a));require.NoError(t,err);assertBankSupply(t,a)
  return nil
 }))
}
