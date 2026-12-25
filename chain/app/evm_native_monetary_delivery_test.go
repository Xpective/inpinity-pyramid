//go:build inpinity_evm_candidate

package app

import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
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
func registerNativeEVMReview(a *App,citizen,key *storetypes.KVStoreKey)(escrow.Keeper,error){
 if a==nil||a.nativeRelease==nil||citizen==nil||key==nil||citizen.Name()!=escrow.NativeFixtureStore||key.Name()!=money.EVMReceiptFixtureStore{return escrow.Keeper{},fmt.Errorf("native runtime store scope")}
 k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,nativeReleaseNetwork);if e!=nil{return k,e}
 handler,e:=bindNativeCandidateDelivery(a,k,key);if e!=nil{return k,e}
 fixtureServer{deposits:k}.registerWithEVM(a,nil,nil,nil,nil,handler)
 return k,nil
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
 raw,e:=nativeDaemonGenesisWithAccounts([]cmttypes.GenesisValidator{{Address:v.Address,PubKey:v.PubKey,Power:v.VotingPower}},productionGenesisArtifactsDir(t),[]authtypes.GenesisAccount{
  authtypes.NewBaseAccount(relay,relayKey.PubKey(),0,0),authtypes.NewBaseAccount(sender,nil,1,0),
 },nil);require.NoError(t,e)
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
  require.NoError(t,withNativeReviewOptions(n,db,func(a *App)error{
   k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,e)
   _,e=bindCandidateDelivery(a,k,key);require.Error(t,e)
   _,e=bindNativeCandidateDelivery(a,k,storetypes.NewKVStoreKey("wrong"));require.Error(t,e)
   k,e=registerNativeEVMReview(a,citizen,key);require.NoError(t,e)
   params:=*simtestutil.DefaultConsensusParams
   _,e=a.InitChain(&abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,Time:at,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,e)
   step:=func(h int64,transactions [][]byte,expected []bool){
    digest:=sha256.Sum256([]byte{0x45,byte(h)})
    req:=&abci.RequestFinalizeBlock{Height:h,Time:header(h).Time,Hash:digest[:],NextValidatorsHash:vals.Hash(),ProposerAddress:v.Address,Txs:transactions}
    if h>1{req.DecidedLastCommit.Votes=[]abci.VoteInfo{{Validator:abci.Validator{Address:v.Address,Power:v.VotingPower},BlockIdFlag:cmtproto.BlockIDFlagCommit}}}
    res,e:=a.FinalizeBlock(req);require.NoError(t,e);require.Len(t,res.TxResults,len(expected))
    for j,r:=range res.TxResults{if expected[j]{require.Zero(t,r.Code,r.Log)}else{require.NotZero(t,r.Code)}}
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
   msgs:=[]sdk.Msg{create,call,create,forbidden,incomplete,ordinary,readCreate,readCall,readCall}
   if i==0{
    acc:=a.AuthKeeper.GetAccount(ctx,relay)
    for j,msg:=range msgs{
     tx,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),a.TxConfig(),[]sdk.Msg{msg},sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,1)),8000000,nativeReleaseNetwork,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()+uint64(j)},relayKey);require.NoError(t,e)
     b,e:=a.TxConfig().TxEncoder()(tx);require.NoError(t,e);txs=append(txs,b)
    }
   }
   step(2,txs,[]bool{true,true,false,false,false,true,true,true,false})
   view:=a.NewUncachedContext(false,header(2))
   ledger,e:=money.New(n.key,a.BankKeeper,n.monetaryConfig());require.NoError(t,e)
   report,e:=ledger.VerifyBlockSettlement(view);require.NoError(t,e);require.Equal(t,uint64(1),report.Ordinal)
   observed,e:=eligibility.ReadObserved(view,n.key,2,5);require.NoError(t,e);require.Equal(t,hex.EncodeToString(relay),observed.Receipt.Owner)
   require.Equal(t,nonce+4,a.AuthKeeper.GetAccount(view,sender).GetSequence())
   require.False(t,view.KVStore(key).Has(candidateContractKey(5,readAddress)))
   for _,m:=range []*MsgEVMDeliveryFixture{forbidden,incomplete}{require.False(t,view.KVStore(key).Has(candidateReceiptKey(hashOf(m))))}
   var receipts []monetary.EVMReceiptReview
   for j,m:=range []*MsgEVMDeliveryFixture{create,call,readCreate,readCall}{
    value:=checkCandidateStoreMembership(t,a,key,candidateReceiptKey(hashOf(m)),2)
    r,e:=monetary.DecodeEVMReceipt(value);require.NoError(t,e)
    require.Equal(t,nativeReleaseNetwork,r.ChainID);require.Equal(t,[]int{0,1,6,7}[j],r.TxIndex);require.Equal(t,nonce+uint64(j),r.Nonce)
    require.Equal(t,hex.EncodeToString(hashOf(m).Bytes()),r.TxHash)
    receipts=append(receipts,r)
   }
   require.Equal(t,hex.EncodeToString(common.BytesToHash([]byte{42}).Bytes()),receipts[1].SlotAfter)
   supplyWord:=common.BigToHash(report.ActualSupply.BigInt())
   require.Equal(t,hex.EncodeToString(supplyWord.Bytes()),receipts[3].SlotAfter)
   require.Equal(t,supplyWord.Bytes(),checkCandidateStoreMembership(t,a,key,candidateContractKey(2,readAddress),2))
   require.Equal(t,hex.EncodeToString(crypto.Keccak256(candidateNativeReadProgram())),receipts[3].CodeHash)
   gas,e:=readCandidateBlockGas(view,key);require.NoError(t,e)
   var used uint64
   for _,r:=range receipts{used+=r.GasUsed}
   require.Equal(t,used,gas.Used)
   inventory:=candidateDeliveryInventory(a,view)
   if i==0{firstHash=bytes.Clone(a.LastCommitID().Hash);firstInventory=inventory;firstGas=gas;firstReceipts=receipts}else{
    require.Equal(t,firstHash,a.LastCommitID().Hash);require.Equal(t,firstInventory,inventory);require.Equal(t,firstGas,gas);require.Equal(t,firstReceipts,receipts)
   }
   checkNativeReadRegistry(t,a,k,view)
   return nil
  },func(b *baseapp.BaseApp){b.MountStores(key,citizen)}))
  require.NoError(t,db.Close())
 }
}
