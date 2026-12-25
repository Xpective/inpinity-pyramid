//go:build inpinity_evm_candidate

package app

import(
 "bytes"
 "fmt"
 "math/big"
 "testing"

 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/ethereum/go-ethereum/common"
 "github.com/ethereum/go-ethereum/core"
 "github.com/ethereum/go-ethereum/core/state"
 "github.com/ethereum/go-ethereum/core/tracing"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/core/vm"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/ethereum/go-ethereum/params"
 "github.com/holiman/uint256"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// A disposable read-only capability, containing a fixed snapshot word,
// not a keeper, SDK context, mutable closure or production precompile.
type nativeSupplyReadCandidate struct{
 caller common.Address
 supply [32]byte
}
func (p nativeSupplyReadCandidate) Address()common.Address{return common.HexToAddress("0x0000000000000000000000000000000000000801")}
func (p nativeSupplyReadCandidate) Name()string{return "inpinity-native-supply-fixture"}
func (p nativeSupplyReadCandidate) RequiredGas(_ []byte)uint64{return 5000}
func nativeSupplySelector()[]byte{return crypto.Keccak256([]byte("nativeSupply()"))[:4]}
func (p nativeSupplyReadCandidate) Run(_ *vm.EVM,c *vm.Contract,readonly bool)([]byte,error){
 if c==nil||!readonly||c.Caller()!=p.caller||c.Address()!=p.Address()||c.Value()==nil||!c.Value().IsZero()||!bytes.Equal(c.Input,nativeSupplySelector()){
  return nil,fmt.Errorf("native supply precompile scope")
 }
 return bytes.Clone(p.supply[:]),nil
}
var _ vm.PrecompiledContract=nativeSupplyReadCandidate{}

func TestNativeEVMReadPrecompileCandidate(t *testing.T){
 runNativeCitizenCustodyBankFixture(t,func(t *testing.T,a *App,ctx sdk.Context,_ sdk.AccAddress,_ *storetypes.KVStoreKey){
  before:=candidateDeliveryInventory(a,ctx)
  n:=a.BankKeeper.GetSupply(ctx,lock.NativeDenom).Amount.BigInt()
  require.True(t,n.Sign()>0&&n.BitLen()<=256)
  caller:=common.HexToAddress("0x2222222222222222222222222222222222222222")
  p:=nativeSupplyReadCandidate{caller:caller}
  n.FillBytes(p.supply[:])
  // One per-execution map; no modification of shared fork precompiles.
  db,e:=state.New(ethtypes.EmptyRootHash,state.NewDatabaseForTesting());require.NoError(t,e)
  db.SetBalance(caller,uint256.NewInt(2),tracing.BalanceChangeUnspecified)
  config:=*params.AllDevChainProtocolChanges;config.ChainID=big.NewInt(nativeEVMCandidateChainID)
  random:=common.Hash{}
  block:=vm.BlockContext{CanTransfer:core.CanTransfer,Transfer:core.Transfer,GetHash:func(uint64)common.Hash{return common.Hash{}},GasLimit:100000,BlockNumber:big.NewInt(ctx.BlockHeight()),Time:uint64(ctx.BlockTime().Unix()),Difficulty:new(big.Int),BaseFee:big.NewInt(1),BlobBaseFee:big.NewInt(1),Random:&random}
  machine:=vm.NewEVM(block,db,&config,vm.Config{})
  machine.SetPrecompiles(vm.PrecompiledContracts{p.Address():p})
  machine.SetTxContext(vm.TxContext{Origin:caller,GasPrice:uint256.NewInt(1)})
  rules:=config.Rules(block.BlockNumber,true,block.Time)
  target:=p.Address()
  db.Prepare(rules,caller,common.Address{},&target,[]common.Address{target},nil)
  selector:=nativeSupplySelector()
  raw,left,e:=machine.StaticCall(caller,target,selector,10000);require.NoError(t,e)
  require.Equal(t,uint64(5000),left);require.Equal(t,n,new(big.Int).SetBytes(raw))
  raw[0]^=1
  again,_,e:=machine.StaticCall(caller,target,selector,10000);require.NoError(t,e);require.Equal(t,p.supply[:],again)
  _,_,e=machine.StaticCall(common.HexToAddress("0x3333333333333333333333333333333333333333"),target,selector,10000);require.Error(t,e)
  _,_,e=machine.StaticCall(caller,target,append(bytes.Clone(selector),0),10000);require.Error(t,e)
  _,_,e=machine.StaticCall(caller,target,selector,4999);require.ErrorIs(t,e,vm.ErrOutOfGas)
  _,_,e=machine.Call(caller,target,selector,10000,uint256.NewInt(0));require.Error(t,e)
  _,_,e=machine.Call(caller,target,selector,10000,uint256.NewInt(1));require.Error(t,e)
  require.Equal(t,uint64(2),db.GetBalance(caller).Uint64());require.True(t,db.GetBalance(target).IsZero())
  require.Empty(t,db.Logs())
  require.NoError(t,monetary.ReviewEVMNativeConservation(before,candidateDeliveryInventory(a,ctx),nil))
 })
}
