//go:build inpinity_evm_candidate

package app

import(
 "encoding/hex"
 "math/big"
 "testing"

 "github.com/ethereum/go-ethereum/common"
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

// Real VM hooks, but disposable in-memory state only. The observed journal
// has no bank authority and does not register a new runtime or precompile.
func TestNativeEVMNestedJournalCandidate(t *testing.T){
 owner:=common.HexToAddress("0x1111111111111111111111111111111111111111")
 parent:=common.HexToAddress("0x2222222222222222222222222222222222222222")
 child:=common.HexToAddress("0x3333333333333333333333333333333333333333")
 address:=func(a common.Address)string{return hex.EncodeToString(a.Bytes())}
 word:=func(h common.Hash)string{return hex.EncodeToString(h.Bytes())}
 slot:=common.Hash{}
 for _,childRevert:=range []bool{false,true}{
  for _,rootRevert:=range []bool{false,true}{
   db,e:=state.New(ethtypes.EmptyRootHash,state.NewDatabaseForTesting());require.NoError(t,e)
   db.SetBalance(owner,uint256.NewInt(10),tracing.BalanceChangeUnspecified)
   // CALL child with no value; ignore returned status, write and emit LOG0.
   code:=append([]byte{0x60,0,0x60,0,0x60,0,0x60,0,0x60,0,0x73},child.Bytes()...)
   code=append(code,0x5a,0xf1,0x50,0x60,42,0x60,0,0x55,0x60,0,0x60,0,0xa0)
   callee:=[]byte{0x60,7,0x60,0,0x55,0x60,0,0x60,0,0xa0}
   finish:=func(code []byte,revert bool)[]byte{if revert{return append(code,0x60,0,0x60,0,0xfd)};return append(code,0)}
   db.SetCode(parent,finish(code,rootRevert),tracing.CodeChangeUnspecified)
   db.SetCode(child,finish(callee,childRevert),tracing.CodeChangeUnspecified)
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
   result,e:=monetary.ReviewEVMStorageJournal([]string{address(parent),address(child)},nil,ops);require.NoError(t,e)
   require.Equal(t,rootRevert,result.Reverted)
   cells:=map[string]string{}
   for _,c:=range result.Cells{cells[c.Address+c.Slot]=c.Value}
   for _,a:=range []common.Address{parent,child}{
    actual:=db.GetState(a,slot)
    got:=cells[address(a)+word(slot)]
    if actual==(common.Hash{}){require.Empty(t,got)}else{require.Equal(t,word(actual),got)}
   }
   if rootRevert{require.Empty(t,result.Cells);require.Empty(t,result.Events)}else{
    require.Equal(t,common.BytesToHash([]byte{42}),db.GetState(parent,slot))
    if childRevert{require.Equal(t,common.Hash{},db.GetState(child,slot));require.Len(t,result.Events,1)}else{
     require.Equal(t,common.BytesToHash([]byte{7}),db.GetState(child,slot));require.Len(t,result.Events,2)
    }
   }
   logs:=db.Logs();require.Len(t,logs,len(result.Events))
   for i,l:=range logs{require.Equal(t,address(l.Address),result.Events[i].Address);require.Equal(t,hex.EncodeToString(l.Data),result.Events[i].Data)}
   require.Equal(t,uint64(10),db.GetBalance(owner).Uint64())
  }
 }
}
