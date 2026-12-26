//go:build inpinity_evm_candidate

package app

import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/big"
 "math/rand"
 "testing"
 "time"

 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/ethereum/go-ethereum/common"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
)

// Test-only registration to the existing private, pinned native review
// assembly. Never called by chaind or an operator-selectable option.
// The native module remains the issuance authority. The outer cache
// commits only if the existing ledger and Rarity reserve are unchanged
// by this message, in addition to the inner bank/custody/fee checks.
func bindNativeCandidateDelivery(a *App,k escrow.Keeper,key *storetypes.KVStoreKey)(fixtureEVMHandler,error){
 if a==nil||a.nativeRelease==nil||a.nativeRelease.network!=nativeReleaseNetwork||len(a.nativeRelease.genesisPin)!=64||key==nil||key.Name()!=money.EVMReceiptFixtureStore||k.Key==nil||k.Key.Name()!=escrow.NativeFixtureStore{return nil,fmt.Errorf("native candidate registration scope")}
 return func(ctx sdk.Context,relay sdk.AccAddress,raw string)error{
  if ctx.ChainID()!=nativeReleaseNetwork||ctx.ExecMode()!=sdk.ExecModeFinalize{return fmt.Errorf("native candidate message scope")}
  cache,write:=ctx.CacheContext()
  ledger,e:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());if e!=nil{return e}
  before,e:=ledger.VerifyBlockSettlement(cache);if e!=nil{return e}
  archive,pin,e:=ledger.ExportStore(cache);if e!=nil{return e}
  if e=deliverCandidateEVMProfile(a,k,key,cache,relay,raw);e!=nil{return e}
  after,e:=ledger.VerifyBlockSettlement(cache);if e!=nil{return e}
  next,nextPin,e:=ledger.ExportStore(cache);if e!=nil{return e}
  if !bytes.Equal(archive,next)||pin!=nextPin||before.Ordinal!=after.Ordinal||
   !before.ActualSupply.Equal(after.ActualSupply)||!before.RarityHeld.Equal(after.RarityHeld)||!before.RarityReserve.Equal(after.RarityReserve){return fmt.Errorf("native candidate ledger changed")}
  write();return nil
 },nil
}

// Shared private runtime assembly. Mounting the stores and selecting the
// pinned native profile remain the responsibility of the disposable host.
// No daemon or production CLI invokes this constructor.
func registerNativeEVMReview(a *App,citizen,key *storetypes.KVStoreKey,replayKeys ...*storetypes.KVStoreKey)(escrow.Keeper,error){
 if len(replayKeys)>1||(len(replayKeys)==1&&(replayKeys[0]==nil||replayKeys[0].Name()!=replay.NativeEVMReplayFixtureStore)){return escrow.Keeper{},fmt.Errorf("native EVM replay fixture scope")}
 if a==nil||a.nativeRelease==nil||citizen==nil||key==nil||citizen.Name()!=escrow.NativeFixtureStore||key.Name()!=money.EVMReceiptFixtureStore{return escrow.Keeper{},fmt.Errorf("native runtime store scope")}
 k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,nativeReleaseNetwork);if e!=nil{return k,e}
 handler,e:=bindNativeCandidateDelivery(a,k,key);if e!=nil{return k,e}
 fixtureServer{deposits:k}.registerWithEVM(a,nil,nil,nil,nil,func(ctx sdk.Context,relay sdk.AccAddress,raw string)error{
  if ctx.ChainID()!=nativeReleaseNetwork||ctx.ExecMode()!=sdk.ExecModeFinalize{return fmt.Errorf("native runtime delivery scope")}
  child,write:=ctx.CacheContext()
  empty,e:=candidateStoreEmpty(child,citizen);if e!=nil{return e}
  if empty{if e=k.InitNativeFixture(child);e!=nil{return e}}
  if e=prepareEVMNetworkBlock(child,key);e!=nil{return e}
  if e=handler(child,relay,raw);e!=nil{return e}
  if len(replayKeys)==1{if e=stageNativeEVMReplay(child,key,replayKeys[0],a.nativeRelease.genesisPin,raw);e!=nil{return e}}
  write();return nil
 })
 return k,nil
}

// Increase only the disposable Genesis owner's test funding. Reconcile
// the actual declared bank supply and run the existing native Genesis
// validation again. Never mint at runtime or edit production Genesis.
func fundedNativeEVMGenesis(raw []byte,owner sdk.AccAddress,validators []cmttypes.GenesisValidator)([]byte,error){
 var out []byte
 err:=withNativeRelease(func(a *App)error{
  var state GenesisState
  if e:=json.Unmarshal(raw,&state);e!=nil{return e}
  var bank banktypes.GenesisState
  if e:=a.AppCodec().UnmarshalJSON(state[banktypes.ModuleName],&bank);e!=nil{return e}
  found:=false
  total:=sdk.NewCoins()
  for i:=range bank.Balances{
   row:=&bank.Balances[i]
   if row.Address==owner.String(){
    if found{return fmt.Errorf("duplicate funded fixture owner")}
    row.Coins=sdk.NewCoins(sdk.NewCoin(lock.NativeDenom,escrow.NativeDeposit().Amount.MulRaw(2)))
    found=true
   }
   total=total.Add(row.Coins...)
  }
  if !found{return fmt.Errorf("missing funded fixture owner")}
  bank.Supply=total
  state[banktypes.ModuleName]=a.AppCodec().MustMarshalJSON(&bank)
  if _,e:=a.nativeGenesisAccounts(state,validators);e!=nil{return e}
  b,e:=json.Marshal(state);if e!=nil{return e}
  if e=a.validateNativeReviewGenesis(&abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,AppStateBytes:b});e!=nil{return e}
  out=b;return nil
 })
 return out,err
}

// Real signed SDK messages on the private native Monetary profile,
// serial independent applications because the SDK uses process globals.
// No native network worker, public EVM endpoint or new supply policy.
func TestNativeEVMMonetaryDeliveryCandidate(t *testing.T){
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,e:=cfg.ValidatorSet();require.NoError(t,e);require.Len(t,vals.Validators,1)
 v:=vals.Validators[0]
 relayKey:=secp256k1.GenPrivKey();relay:=sdk.AccAddress(relayKey.PubKey().Address())
 secret,e:=crypto.GenerateKey();require.NoError(t,e)
 eth:=crypto.PubkeyToAddress(secret.PublicKey);sender:=sdk.AccAddress(eth.Bytes())
 require.NotEqual(t,relay,sender)
 validators:=[]cmttypes.GenesisValidator{{Address:v.Address,PubKey:v.PubKey,Power:v.VotingPower}}
 raw,e:=nativeDaemonGenesisWithAccounts(validators,productionGenesisArtifactsDir(t),[]authtypes.GenesisAccount{
  authtypes.NewBaseAccount(relay,relayKey.PubKey(),0,0),authtypes.NewBaseAccount(sender,nil,1,0),
 },nil);require.NoError(t,e)
 raw,e=fundedNativeEVMGenesis(raw,relay,validators);require.NoError(t,e)
 at:=time.Unix(1700000000,0).UTC()
 header:=func(h int64)cmtproto.Header{return cmtproto.Header{ChainID:nativeReleaseNetwork,Height:h,Time:at.Add(time.Duration(h)*time.Second)}}
 sign:=func(to *common.Address,data []byte,nonce uint64)*MsgEVMDeliveryFixture{
  id:=big.NewInt(nativeEVMCandidateChainID)
  tx:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:nonce,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(5),Gas:150000,To:to,Data:data})
  signed,e:=ethtypes.SignTx(tx,ethtypes.LatestSignerForChainID(id),secret);require.NoError(t,e)
  b,e:=signed.MarshalBinary();require.NoError(t,e)
  return &MsgEVMDeliveryFixture{Owner:relay.String(),Raw:hex.EncodeToString(b)}
 }
 hashOf:=func(m *MsgEVMDeliveryFixture)common.Hash{
  b,e:=hex.DecodeString(m.Raw);require.NoError(t,e)
  var tx ethtypes.Transaction;require.NoError(t,tx.UnmarshalBinary(b));return tx.Hash()
 }
 var txs [][]byte
 var firstHash []byte
 var firstInventory monetary.EVMNativeSnapshot
 var firstGas monetary.EVMBlockGas
 var firstReceipts []monetary.EVMReceiptReview
 for i:=0;i<2;i++{
  db:=dbm.NewMemDB()
  n,e:=newNativeReleaseOptions(t.TempDir());require.NoError(t,e);n.genesisPin=reviewSHA(raw)
  key:=storetypes.NewKVStoreKey(money.EVMReceiptFixtureStore)
  citizen:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  replayKey:=storetypes.NewKVStoreKey(replay.NativeEVMReplayFixtureStore)
  require.NoError(t,withNativeReviewOptions(n,db,func(a *App)error{
   k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,e)
   _,e=bindCandidateDelivery(a,k,key);require.Error(t,e)
   _,e=bindNativeCandidateDelivery(a,k,storetypes.NewKVStoreKey("wrong"));require.Error(t,e)
   k,e=registerNativeEVMReview(a,citizen,key,replayKey);require.NoError(t,e)
   params:=*simtestutil.DefaultConsensusParams
   _,e=a.InitChain(&abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,Time:at,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,e)
   step:=func(h int64,transactions [][]byte,expected []bool){
    digest:=sha256.Sum256([]byte{0x45,byte(h)})
    req:=&abci.RequestFinalizeBlock{Height:h,Time:header(h).Time,Hash:digest[:],NextValidatorsHash:vals.Hash(),ProposerAddress:v.Address,Txs:transactions}
    if h>1{req.DecidedLastCommit.Votes=[]abci.VoteInfo{{Validator:abci.Validator{Address:v.Address,Power:v.VotingPower},BlockIdFlag:cmtproto.BlockIDFlagCommit}}}
    res,e:=a.FinalizeBlock(req);require.NoError(t,e);require.Len(t,res.TxResults,len(expected))
    for j,r:=range res.TxResults{if expected[j]{require.Zero(t,r.Code,r.Log)}else{require.NotZero(t,r.Code);if j==9{require.Contains(t,r.Log,"candidate receipt replay")};if j==10{require.Contains(t,r.Log,"insufficient funds")};if j==12{require.Contains(t,r.Log,"candidate receipt replay")}}}
    _,e=a.Commit();require.NoError(t,e);require.Equal(t,res.AppHash,a.LastCommitID().Hash)
   }
   step(1,nil,nil)
   ctx:=a.NewUncachedContext(false,header(2))
   require.NoError(t,k.InitNativeFixture(ctx));a.BankKeeper.AppendSendRestriction(k.Observe)
   parent:=binary.BigEndian.AppendUint64(nil,1)
   for _,x:=range []uint64{1,100,200}{parent=binary.BigEndian.AppendUint64(parent,x)}
   ctx.KVStore(key).Set([]byte{0},parent)
   writeCandidateBlockGas(ctx,key,monetary.EVMBlockGas{Height:2,Limit:1000000})
   nonce:=a.AuthKeeper.GetAccount(ctx,sender).GetSequence()
   addr:=crypto.CreateAddress(eth,nonce)
   protected:=common.BytesToAddress(authtypes.NewModuleAddress(money.ModuleName+"_rarity"))
   create:=sign(nil,candidateInit(candidateRuntime(false)),nonce)
   call:=sign(&addr,nil,nonce+1)
   forbidden:=sign(&protected,nil,nonce+2)
   // Multi-slot direct fixtures must not escape through a single-slot receipt.
   incomplete:=sign(nil,candidateInit(candidateMultiRuntime(false)),nonce+2)
   ordinary:=banktypes.NewMsgSend(relay,sender,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,1)))
   readCreate:=sign(nil,candidateInit(candidateNativeReadProgram()),nonce+2)
   readAddress:=crypto.CreateAddress(eth,nonce+2)
   readCall:=sign(&readAddress,nil,nonce+3)
   fresh:=sign(&addr,nil,nonce+4)
   recipient:=sdk.AccAddress(common.HexToAddress("0x4444444444444444444444444444444444444444").Bytes())
   require.Nil(t,a.AuthKeeper.GetAccount(ctx,recipient))
   payment:=func(n int64)sdk.Msg{return banktypes.NewMsgSend(relay,recipient,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,n)))}
   // Native SDK writes and the EVM message use the same signed envelope
   // and message cache. SDK ante fee/sequence effects remain separate.
   fundedCall:=sign(&addr,nil,nonce+5)
   revertCreate:=sign(nil,candidateInit(candidateRuntime(true)),nonce+6)
   revertAddr:=crypto.CreateAddress(eth,nonce+6)
   revertCall:=sign(&revertAddr,nil,nonce+7)
   lockMsg:=&MsgLockNativeCitizen{Owner:relay.String()}
   batches:=[][]sdk.Msg{{create},{call},{create},{forbidden},{incomplete},{ordinary},{readCreate},{readCall},{readCall},
    {payment(3),readCall},{fresh,banktypes.NewMsgSend(relay,recipient,sdk.NewCoins(sdk.NewCoin(lock.NativeDenom,escrow.NativeDeposit().Amount.MulRaw(3))))},{payment(1),fresh},
    {lockMsg,readCall},{lockMsg,fundedCall},{revertCreate},{revertCall}}
   if i==0{
    acc:=a.AuthKeeper.GetAccount(ctx,relay)
    for j,batch:=range batches{
     tx,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),a.TxConfig(),batch,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,1)),8000000,nativeReleaseNetwork,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()+uint64(j)},relayKey);require.NoError(t,e)
     b,e:=a.TxConfig().TxEncoder()(tx);require.NoError(t,e);txs=append(txs,b)
    }
   }
   step(2,txs,[]bool{true,true,false,false,false,true,true,true,false,false,false,true,false,true,true,true})
   view:=a.NewUncachedContext(false,header(2))
   ledger,e:=money.New(n.key,a.BankKeeper,n.monetaryConfig());require.NoError(t,e)
   report,e:=ledger.VerifyBlockSettlement(view);require.NoError(t,e);require.Equal(t,uint64(1),report.Ordinal)
   observed,e:=eligibility.ReadObserved(view,n.key,2,5);require.NoError(t,e);require.Equal(t,hex.EncodeToString(relay),observed.Receipt.Owner)
   require.Equal(t,nonce+8,a.AuthKeeper.GetAccount(view,sender).GetSequence())
   claims,e:=k.ReviewNativeLiabilities(view,nil);require.NoError(t,e);require.Len(t,claims,1)
   require.Equal(t,hex.EncodeToString(relay),claims[0].Owner);require.Equal(t,escrow.NativeDeposit().Amount.String(),claims[0].Units)
   require.Equal(t,escrow.NativeDeposit(),a.BankKeeper.GetBalance(view,escrow.NativeVault(relay),lock.NativeDenom))
   require.NoError(t,monetary.ReviewNativeCustodyCoverage(candidateDeliveryInventory(a,view),claims))
   trial,_:=view.CacheContext()
   vault:=escrow.NativeVault(relay)
   require.Error(t,a.BankKeeper.SendCoins(trial,vault,relay,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,1))))
   require.Equal(t,escrow.NativeDeposit(),a.BankKeeper.GetBalance(trial,vault,lock.NativeDenom))
   require.NoError(t,candidateCheckStoreBudget(view,key))
   require.Equal(t,"1",a.BankKeeper.GetBalance(view,recipient,lock.NativeDenom).Amount.String())
   for _,index:=range []uint64{9,10,11,12,13}{_,e=eligibility.ReadObserved(view,n.key,2,index);require.Error(t,e,"multi-message envelopes are not single-transfer rarity observations")}
   require.False(t,view.KVStore(key).Has(candidateContractKey(5,readAddress)))
   for _,m:=range []*MsgEVMDeliveryFixture{forbidden,incomplete}{require.False(t,view.KVStore(key).Has(candidateReceiptKey(hashOf(m))))}
   var receipts []monetary.EVMReceiptReview
   var memoryRecords []replay.Record
   for j,m:=range []*MsgEVMDeliveryFixture{create,call,readCreate,readCall,fresh,fundedCall,revertCreate,revertCall}{
    value:=checkCandidateStoreMembership(t,a,key,candidateReceiptKey(hashOf(m)),2)
    r,e:=monetary.DecodeEVMReceipt(value);require.NoError(t,e)
    require.Equal(t,nativeReleaseNetwork,r.ChainID);require.Equal(t,[]int{0,1,6,7,11,13,14,15}[j],r.TxIndex);require.Equal(t,nonce+uint64(j),r.Nonce)
    require.Equal(t,hex.EncodeToString(hashOf(m).Bytes()),r.TxHash)
    receipts=append(receipts,r)
    record,e:=replay.EVMReceiptRecord(nativeReleaseNetwork,n.genesisPin,value);require.NoError(t,e);memoryRecords=append(memoryRecords,record)
   }
   require.Equal(t,hex.EncodeToString(common.BytesToHash([]byte{42}).Bytes()),receipts[1].SlotAfter)
   supplyWord:=common.BigToHash(report.ActualSupply.BigInt())
   require.Equal(t,hex.EncodeToString(supplyWord.Bytes()),receipts[3].SlotAfter)
   require.Equal(t,supplyWord.Bytes(),checkCandidateStoreMembership(t,a,key,candidateContractKey(2,readAddress),2))
   require.Equal(t,hex.EncodeToString(crypto.Keccak256(candidateNativeReadProgram())),receipts[3].CodeHash)
   gas,e:=readCandidateBlockGas(view,key);require.NoError(t,e)
   finalEnvelope:=sha256.Sum256(txs[11]);require.Equal(t,hex.EncodeToString(finalEnvelope[:]),receipts[4].EnvelopeHash)
   require.Equal(t,"success",receipts[5].Status);require.Equal(t,"reverted",receipts[7].Status)
   require.Equal(t,common.Hash{}.Hex()[2:],receipts[7].SlotAfter)
   var used uint64
   for _,r:=range receipts{used+=r.GasUsed}
   require.Equal(t,used,gas.Used)
   inventory:=candidateDeliveryInventory(a,view)
   bounded,e:=candidateDeliveryInventoryBounded(a,view);require.NoError(t,e);require.Equal(t,inventory,bounded)
   partial,e:=candidateDeliveryInventoryWithLimit(a,view,1);require.ErrorContains(t,e,"candidate bank inventory row budget");require.Equal(t,monetary.EVMNativeSnapshot{},partial)
   _,e=candidateDeliveryInventoryWithLimit(a,view,0);require.Error(t,e)
   _,e=candidateDeliveryInventoryWithLimit(a,view,candidateMaxBankRows+1);require.Error(t,e)
   if i==0{firstHash=bytes.Clone(a.LastCommitID().Hash);firstInventory=inventory;firstGas=gas;firstReceipts=receipts}else{
    require.Equal(t,firstHash,a.LastCommitID().Hash);require.Equal(t,firstInventory,inventory);require.Equal(t,firstGas,gas);require.Equal(t,firstReceipts,receipts)
   }
   verifyNativeEVMReplayRoster(t,view,replayKey,memoryRecords)
   checkNativeReadRegistry(t,a,k,view)
   return nil
  },func(b *baseapp.BaseApp){b.MountStores(key,citizen,replayKey)}))
  require.NoError(t,db.Close())
 }
}

func candidateStoreEmpty(ctx sdk.Context,key *storetypes.KVStoreKey)(bool,error){
 it:=ctx.KVStore(key).Iterator(nil,nil)
 empty:=!it.Valid()
 return empty,it.Close()
}

// Lazy fixture block roll-forward within the same message cache. Empty
// heights carry zero candidate gas. This is not a consensus BeginBlock
// hook or total SDK gas meter; stale/corrupt state and large gaps fail.
func prepareEVMNetworkBlock(ctx sdk.Context,key *storetypes.KVStoreKey)error{
 h:=ctx.BlockHeight()
 if (ctx.ChainID()!=restoreChain&&ctx.ChainID()!=nativeReleaseNetwork)||h<2{return fmt.Errorf("EVM network block scope")}
 kv:=ctx.KVStore(key)
 raw:=kv.Get([]byte{3})
 if raw==nil{
  empty,e:=candidateStoreEmpty(ctx,key);if e!=nil{return e}
  if !empty{return fmt.Errorf("EVM partial initial store")}
  parent:=binary.BigEndian.AppendUint64(nil,uint64(h-1))
  for _,v:=range []uint64{1,0,1000000}{parent=binary.BigEndian.AppendUint64(parent,v)}
  kv.Set([]byte{0},parent)
  writeCandidateBlockGas(ctx,key,monetary.EVMBlockGas{Height:h,Limit:1000000})
  return nil
 }
 if len(raw)!=24{return fmt.Errorf("EVM network gas record")}
 old:=int64(binary.BigEndian.Uint64(raw[:8]))
 if old<2||old>h||h-old>128{return fmt.Errorf("EVM network gas height")}
 at:=ctx.WithBlockHeight(old)
 for old<h{
  var e error
  at,e=advanceCandidateGasBlock(at,key);if e!=nil{return e}
  old=at.BlockHeight()
 }
 _,e:=readCandidateBlockGas(ctx,key)
 return e
}

