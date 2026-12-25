//go:build inpinity_evm_candidate

package app

import(
 "encoding/hex"
 "bytes"
 "encoding/json"
 "encoding/binary"
 "fmt"
 "crypto/sha256"
 "math/big"
 "testing"

 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "cosmossdk.io/log/v2"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/ethereum/go-ethereum/common"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/ethereum/go-ethereum/core"
 "github.com/ethereum/go-ethereum/core/state"
 "github.com/ethereum/go-ethereum/core/tracing"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/core/vm"
 "github.com/ethereum/go-ethereum/params"
 "github.com/holiman/uint256"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// These addresses and programs are confined to the private fixture.
func nestedJournalAddresses()(common.Address,common.Address,common.Address){
 return common.HexToAddress("0x1111111111111111111111111111111111111111"),common.HexToAddress("0x2222222222222222222222222222222222222222"),common.HexToAddress("0x3333333333333333333333333333333333333333")
}
func nestedJournalPrograms(childRevert,rootRevert bool)([]byte,[]byte){
 _,_,child:=nestedJournalAddresses()
 // CALL with zero value, then increment slot zero and emit LOG0.
 code:=append([]byte{0x60,0,0x60,0,0x60,0,0x60,0,0x60,0,0x73},child.Bytes()...)
 code=append(code,0x5a,0xf1,0x50,0x60,0,0x54,0x60,42,0x01,0x60,0,0x55,0x60,0,0x60,0,0xa0)
 callee:=[]byte{0x60,0,0x54,0x60,7,0x01,0x60,0,0x55,0x60,0,0x60,0,0xa0}
 finish:=func(code []byte,revert bool)[]byte{if revert{return append(code,0x60,0,0x60,0,0xfd)};return append(code,0)}
 return finish(code,rootRevert),finish(callee,childRevert)
}
func TestNativeEVMNestedJournalCandidate(t *testing.T){
 for _,childRevert:=range []bool{false,true}{
  for _,rootRevert:=range []bool{false,true}{
   code,callee:=nestedJournalPrograms(childRevert,rootRevert)
   result:=runNestedJournalVM(t,code,callee,nil,rootRevert)
   if rootRevert{require.Empty(t,result.Cells);require.Empty(t,result.Events)}else if childRevert{require.Len(t,result.Cells,1);require.Len(t,result.Events,1);require.Equal(t,common.BytesToHash([]byte{42}).Hex()[2:],result.Cells[0].Value)}else{
    require.Len(t,result.Cells,2);require.Len(t,result.Events,2)
    require.Equal(t,common.BytesToHash([]byte{42}).Hex()[2:],result.Cells[0].Value)
    require.Equal(t,common.BytesToHash([]byte{7}).Hex()[2:],result.Cells[1].Value)
   }
  }
 }
}
func runNestedJournalVM(t *testing.T,code,callee []byte,initial []monetary.EVMStorageCell,rootRevert bool)monetary.EVMJournalResult{
 t.Helper()
 owner,parent,child:=nestedJournalAddresses()
 address:=func(a common.Address)string{return hex.EncodeToString(a.Bytes())}
 word:=func(h common.Hash)string{return hex.EncodeToString(h.Bytes())}
 slot:=common.Hash{}
 db,e:=state.New(ethtypes.EmptyRootHash,state.NewDatabaseForTesting());require.NoError(t,e)
 db.SetBalance(owner,uint256.NewInt(10),tracing.BalanceChangeUnspecified)
 db.SetCode(parent,code,tracing.CodeChangeUnspecified)
 db.SetCode(child,callee,tracing.CodeChangeUnspecified)
 for _,c:=range initial{db.SetState(common.HexToAddress(c.Address),common.HexToHash(c.Slot),common.HexToHash(c.Value))}
   ops:=[]monetary.EVMJournalOp{}
   depth:=-1
   hooks:=&tracing.Hooks{
    OnEnter:func(d int,typ byte,from,to common.Address,input []byte,gas uint64,value *big.Int){
     require.Equal(t,depth+1,d);depth=d
     ops=append(ops,monetary.EVMJournalOp{Kind:"enter",Depth:d})
    },
    OnExit:func(d int,output []byte,gas uint64,err error,reverted bool){
     require.Equal(t,depth,d);kind:="commit";if reverted||err!=nil{kind="revert"}
     ops=append(ops,monetary.EVMJournalOp{Kind:kind,Depth:d});depth--
    },
    OnStorageChange:func(a common.Address,k,prev,next common.Hash){
     ops=append(ops,monetary.EVMJournalOp{Kind:"write",Depth:depth,Cell:monetary.EVMStorageCell{Address:address(a),Slot:word(k),Value:word(next)}})
    },
    OnLog:func(l *ethtypes.Log){
     v:=monetary.EVMJournalEvent{Address:address(l.Address),Data:hex.EncodeToString(l.Data)}
     for _,h:=range l.Topics{v.Topics=append(v.Topics,word(h))}
     ops=append(ops,monetary.EVMJournalOp{Kind:"log",Depth:depth,Event:v})
    },
   }
   config:=*params.AllDevChainProtocolChanges;config.ChainID=big.NewInt(nativeEVMCandidateChainID)
   random:=common.Hash{}
   block:=vm.BlockContext{CanTransfer:core.CanTransfer,Transfer:core.Transfer,GetHash:func(uint64)common.Hash{return common.Hash{}},GasLimit:200000,BlockNumber:big.NewInt(2),Time:1700000000,Difficulty:new(big.Int),BaseFee:big.NewInt(1),BlobBaseFee:big.NewInt(1),Random:&random}
   hooked:=state.NewHookedState(db,hooks)
   evm:=vm.NewEVM(block,hooked,&config,vm.Config{Tracer:hooks})
   evm.SetTxContext(vm.TxContext{Origin:owner,GasPrice:uint256.NewInt(1)})
   rules:=config.Rules(block.BlockNumber,true,block.Time)
   hooked.Prepare(rules,owner,common.Address{},&parent,vm.ActivePrecompiles(rules),nil)
   _,left,e:=evm.Call(owner,parent,nil,200000,uint256.NewInt(0))
   require.Less(t,left,uint64(200000));require.Equal(t,-1,depth)
   if rootRevert{require.ErrorIs(t,e,vm.ErrExecutionReverted)}else{require.NoError(t,e)}
   result,e:=monetary.ReviewEVMStorageJournal([]string{address(parent),address(child)},initial,ops);require.NoError(t,e)
   require.Equal(t,rootRevert,result.Reverted)
   cells:=map[string]string{}
   for _,c:=range result.Cells{cells[c.Address+c.Slot]=c.Value}
   for _,a:=range []common.Address{parent,child}{
    actual:=db.GetState(a,slot)
    got:=cells[address(a)+word(slot)]
    if actual==(common.Hash{}){require.Empty(t,got)}else{require.Equal(t,word(actual),got)}
   }
   logs:=db.Logs();require.Len(t,logs,len(result.Events))
   for i,l:=range logs{require.Equal(t,address(l.Address),result.Events[i].Address);require.Equal(t,hex.EncodeToString(l.Data),result.Events[i].Data)}
   require.Equal(t,uint64(10),db.GetBalance(owner).Uint64())
 require.True(t,db.GetBalance(parent).IsZero());require.True(t,db.GetBalance(child).IsZero())
 return result
}

// Existing fixture key prefixes 1/2 hold immutable code+hash and slot
// zero. Prefix 6 is an ordered event observation, NOT an EVM receipt.
// No public router, fee settlement, or generalized StateDB is enabled.
func nestedJournalStoreKey(n uint64)[]byte{return binary.BigEndian.AppendUint64([]byte{6},n)}
func seedNestedJournal(t *testing.T,ctx sdk.Context,key *storetypes.KVStoreKey,childRevert,rootRevert bool){
 t.Helper();_,parent,child:=nestedJournalAddresses()
 code,callee:=nestedJournalPrograms(childRevert,rootRevert)
 for i,a:=range []common.Address{parent,child}{
  b:=[][]byte{code,callee}[i]
  kv:=ctx.KVStore(key)
  require.False(t,kv.Has(candidateContractKey(1,a)));require.False(t,kv.Has(candidateContractKey(2,a)))
  kv.Set(candidateContractKey(1,a),append(crypto.Keccak256(b),b...))
  kv.Set(candidateContractKey(2,a),make([]byte,32))
 }
}
func readNestedJournal(ctx sdk.Context,key *storetypes.KVStoreKey)([][]byte,[]monetary.EVMStorageCell,bool,error){
 _,parent,child:=nestedJournalAddresses()
 codes:=[][]byte{};cells:=[]monetary.EVMStorageCell{}
 for _,a:=range []common.Address{parent,child}{
  raw:=ctx.KVStore(key).Get(candidateContractKey(1,a));slot:=ctx.KVStore(key).Get(candidateContractKey(2,a))
  if len(raw)<33||len(raw)>128||len(slot)!=32||!bytes.Equal(raw[:32],crypto.Keccak256(raw[32:])){return nil,nil,false,fmt.Errorf("nested journal store record")}
  codes=append(codes,bytes.Clone(raw[32:]))
  cells=append(cells,monetary.EVMStorageCell{Address:hex.EncodeToString(a.Bytes()),Slot:hex.EncodeToString(make([]byte,32)),Value:hex.EncodeToString(slot)})
 }
 for _,cr:=range []bool{false,true}{for _,rr:=range []bool{false,true}{
  p,c:=nestedJournalPrograms(cr,rr)
  if bytes.Equal(p,codes[0])&&bytes.Equal(c,codes[1]){return codes,cells,rr,nil}
 }}
 return nil,nil,false,fmt.Errorf("nested journal code scope")
}
func applyStoredNestedJournal(t *testing.T,a *App,ctx sdk.Context,key *storetypes.KVStoreKey,ordinal uint64)error{
 t.Helper()
 if !evmFixtureChain(a,ctx)||key==nil||key.Name()!="evm_contract_candidate_fixture"||ordinal==0{return fmt.Errorf("nested journal fixture scope")}
 cache,write:=ctx.CacheContext()
 if cache.KVStore(key).Has(nestedJournalStoreKey(ordinal)){return fmt.Errorf("nested journal duplicate ordinal")}
 if ordinal>1&&!cache.KVStore(key).Has(nestedJournalStoreKey(ordinal-1)){return fmt.Errorf("nested journal missing predecessor")}
 codes,initial,revert,e:=readNestedJournal(cache,key);if e!=nil{return e}
 before:=candidateDeliveryInventory(a,cache)
 _,parent,child:=nestedJournalAddresses()
 for _,addr:=range []common.Address{parent,child}{
  if evmFixtureProtection(a,cache,sdk.AccAddress(addr.Bytes()))!=""||a.AuthKeeper.GetAccount(cache,sdk.AccAddress(addr.Bytes()))!=nil||!a.BankKeeper.GetBalance(cache,sdk.AccAddress(addr.Bytes()),"uinpi").Amount.IsZero(){return fmt.Errorf("nested journal account scope")}
 }
 result:=runNestedJournalVM(t,codes[0],codes[1],initial,revert)
 if result.Reverted{return fmt.Errorf("nested journal root reverted")}
 for _,addr:=range []common.Address{parent,child}{
  value:=make([]byte,32)
  for _,cell:=range result.Cells{
   if cell.Address==hex.EncodeToString(addr.Bytes()){
    if cell.Slot!=hex.EncodeToString(make([]byte,32)){return fmt.Errorf("nested journal slot scope")}
    b,e:=hex.DecodeString(cell.Value);if e!=nil{return e};value=b
   }
  }
  cache.KVStore(key).Set(candidateContractKey(2,addr),value)
 }
 raw,e:=json.Marshal(result.Events);if e!=nil{return e}
 cache.KVStore(key).Set(nestedJournalStoreKey(ordinal),raw)
 if e=monetary.ReviewEVMNativeConservation(before,candidateDeliveryInventory(a,cache),nil);e!=nil{return e}
 write();return nil
}
func TestNativeEVMPersistentJournalCandidate(t *testing.T){
 runNativeCitizenCustodyBankFixture(t,nil,func(t *testing.T,a *App,db dbm.DB,ctx sdk.Context,_ sdk.AccAddress,key *storetypes.KVStoreKey,validators []byte){
  _,parent,child:=nestedJournalAddresses()
  seedNestedJournal(t,ctx,key,false,false)
  before:=candidateDeliveryInventory(a,ctx)
  require.NoError(t,applyStoredNestedJournal(t,a,ctx,key,1))
  require.ErrorContains(t,applyStoredNestedJournal(t,a,ctx,key,1),"duplicate ordinal")
  require.ErrorContains(t,applyStoredNestedJournal(t,a,ctx,key,3),"missing predecessor")
  broken,_:=ctx.CacheContext()
  broken.KVStore(key).Set(candidateContractKey(1,parent),make([]byte,33))
  require.Error(t,applyStoredNestedJournal(t,a,broken,key,2))
  require.False(t,broken.KVStore(key).Has(nestedJournalStoreKey(2)))
  require.Equal(t,common.BytesToHash([]byte{42}).Bytes(),ctx.KVStore(key).Get(candidateContractKey(2,parent)))
  trial,_:=ctx.CacheContext()
  p,c:=nestedJournalPrograms(false,true)
  trial.KVStore(key).Set(candidateContractKey(1,parent),append(crypto.Keccak256(p),p...))
  trial.KVStore(key).Set(candidateContractKey(1,child),append(crypto.Keccak256(c),c...))
  require.ErrorContains(t,applyStoredNestedJournal(t,a,trial,key,2),"root reverted")
  require.False(t,trial.KVStore(key).Has(nestedJournalStoreKey(2)))
  require.Equal(t,common.BytesToHash([]byte{42}).Bytes(),trial.KVStore(key).Get(candidateContractKey(2,parent)))
  require.Equal(t,common.BytesToHash([]byte{7}).Bytes(),trial.KVStore(key).Get(candidateContractKey(2,child)))
  require.NoError(t,applyStoredNestedJournal(t,a,ctx,key,2))
  check:=func(c sdk.Context,k *storetypes.KVStoreKey){
   require.Equal(t,common.BytesToHash([]byte{84}).Bytes(),c.KVStore(k).Get(candidateContractKey(2,parent)))
   require.Equal(t,common.BytesToHash([]byte{14}).Bytes(),c.KVStore(k).Get(candidateContractKey(2,child)))
   for n:=uint64(1);n<=2;n++{var events []monetary.EVMJournalEvent;require.NoError(t,json.Unmarshal(c.KVStore(k).Get(nestedJournalStoreKey(n)),&events));require.Len(t,events,2)}
  }
  check(ctx,key)
  require.NoError(t,monetary.ReviewEVMNativeConservation(before,candidateDeliveryInventory(a,ctx),nil))
  res,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:ctx.BlockHeight(),Time:ctx.BlockTime(),NextValidatorsHash:validators});require.NoError(t,e)
  _,e=a.Commit();require.NoError(t,e);require.Equal(t,res.AppHash,a.LastCommitID().Hash)
  header:=cmtproto.Header{ChainID:restoreChain,Height:ctx.BlockHeight(),Time:ctx.BlockTime()}
  committed:=a.NewUncachedContext(false,header);check(committed,key)
  committedBank:=candidateDeliveryInventory(a,committed)
  image:=recoveryImage(t,db);restored,e:=restoreImage(image,sha256.Sum256(image));require.NoError(t,e);defer restored.Close()
  restoredKey:=storetypes.NewKVStoreKey("evm_contract_candidate_fixture")
  citizen:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  reopened:=New(log.NewNopLogger(),restored,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(citizen,restoredKey)})
  require.Equal(t,a.LastCommitID(),reopened.LastCommitID())
  view:=reopened.NewUncachedContext(false,header);check(view,restoredKey)
  require.NoError(t,monetary.ReviewEVMNativeConservation(committedBank,candidateDeliveryInventory(reopened,view),nil))
 })
}
