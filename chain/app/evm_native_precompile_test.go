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
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// A disposable read-only capability, containing a fixed snapshot word,
// not a keeper, SDK context, mutable closure or production precompile.
type nativeReadCandidate struct{
 target,caller common.Address
 selector [4]byte
 name string
 word [32]byte
}
func (p nativeReadCandidate) Address()common.Address{return p.target}
func (p nativeReadCandidate) Name()string{return p.name}
func (p nativeReadCandidate) RequiredGas(_ []byte)uint64{return 5000}
func nativeReadSelector(signature string)[]byte{return crypto.Keccak256([]byte(signature))[:4]}
func makeNativeReadCandidate(target,caller common.Address,signature string,word [32]byte)nativeReadCandidate{
 p:=nativeReadCandidate{target:target,caller:caller,name:signature,word:word}
 copy(p.selector[:],nativeReadSelector(signature));return p
}
func (p nativeReadCandidate) Run(_ *vm.EVM,c *vm.Contract,readonly bool)([]byte,error){
 if c==nil||!readonly||c.Caller()!=p.caller||c.Address()!=p.Address()||c.Value()==nil||!c.Value().IsZero()||!bytes.Equal(c.Input,p.selector[:]){
  return nil,fmt.Errorf("native read precompile scope")
 }
 return bytes.Clone(p.word[:]),nil
}
var _ vm.PrecompiledContract=nativeReadCandidate{}

func TestNativeEVMReadPrecompileCandidate(t *testing.T){
 runNativeCitizenCustodyBankFixture(t,func(t *testing.T,a *App,ctx sdk.Context,_ sdk.AccAddress,_ *storetypes.KVStoreKey){
  before:=candidateDeliveryInventory(a,ctx)
  n:=a.BankKeeper.GetSupply(ctx,lock.NativeDenom).Amount.BigInt()
  require.True(t,n.Sign()>0&&n.BitLen()<=256)
  caller:=common.HexToAddress("0x2222222222222222222222222222222222222222")
  var word [32]byte
  n.FillBytes(word[:])
  p:=makeNativeReadCandidate(common.HexToAddress("0x0000000000000000000000000000000000000801"),caller,"nativeSupply()",word)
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
  selector:=nativeReadSelector("nativeSupply()")
  raw,left,e:=machine.StaticCall(caller,target,selector,10000);require.NoError(t,e)
  require.Equal(t,uint64(5000),left);require.Equal(t,n,new(big.Int).SetBytes(raw))
  raw[0]^=1
  again,_,e:=machine.StaticCall(caller,target,selector,10000);require.NoError(t,e);require.Equal(t,p.word[:],again)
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

// Build a fixed, per-execution read registry from the same native SDK
// context. No mutable closures or keeper references escape. Values are
// observations, not authorizations or proof of a user's entitlement.
// Not registered in the production VM or in signed transaction delivery.
func nativeReadRegistry(a *App,k escrow.Keeper,ctx sdk.Context,caller common.Address)([]nativeReadCandidate,error){
 if a==nil||a.nativeRelease==nil||ctx.ChainID()!=nativeReleaseNetwork||caller==(common.Address{})||evmFixtureProtection(a,ctx,sdk.AccAddress(caller.Bytes()))!=""{return nil,fmt.Errorf("native registry scope")}
 ledger,e:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());if e!=nil{return nil,e}
 report,e:=ledger.VerifyBlockSettlement(ctx);if e!=nil{return nil,e}
 pyramid,e:=a.PyramidKeeper.ReadSlotSnapshot(ctx);if e!=nil{return nil,e}
 claims,e:=k.ReviewNativeLiabilities(ctx,nil);if e!=nil{return nil,e}
 inventory,e:=candidateDeliveryInventoryBounded(a,ctx);if e!=nil{return nil,e}
 if e=monetary.ReviewNativeCustodyCoverage(inventory,claims);e!=nil{return nil,e}
 integers:=[]*big.Int{report.ActualSupply.BigInt(),report.Net.BigInt(),report.RarityReserve.BigInt(),new(big.Int).SetUint64(uint64(len(claims)))}
 var words [5][32]byte
 for i,n:=range integers{if n.Sign()<0||n.BitLen()>256{return nil,fmt.Errorf("native registry uint256")};n.FillBytes(words[i][:])}
 copy(words[4][:],pyramid.Root[:])
 signatures:=[]string{"nativeSupply()","monetaryNetEmission()","rarityReserve()","citizenLiabilityCount()","pyramidGenesisRoot()"}
 out:=make([]nativeReadCandidate,0,len(signatures))
 for i,sig:=range signatures{
  addr:=common.BytesToAddress([]byte{8,byte(i+1)})
  if evmFixtureProtection(a,ctx,sdk.AccAddress(addr.Bytes()))!=""||a.AuthKeeper.GetAccount(ctx,sdk.AccAddress(addr.Bytes()))!=nil||!a.BankKeeper.GetBalance(ctx,sdk.AccAddress(addr.Bytes()),lock.NativeDenom).Amount.IsZero(){return nil,fmt.Errorf("native registry occupied address")}
  out=append(out,makeNativeReadCandidate(addr,caller,sig,words[i]))
 }
 return out,nil
}
func checkNativeReadRegistry(t *testing.T,a *App,k escrow.Keeper,ctx sdk.Context){
 t.Helper()
 before:=candidateDeliveryInventory(a,ctx)
 ledger,e:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,e)
 archive,pin,e:=ledger.ExportStore(ctx);require.NoError(t,e)
 caller:=common.HexToAddress("0x2222222222222222222222222222222222222222")
 rows,e:=nativeReadRegistry(a,k,ctx,caller);require.NoError(t,e);require.Len(t,rows,5)
 // Distinct per-execution map; no global fork table mutation.
 precompiles:=vm.PrecompiledContracts{}
 addresses:=[]common.Address{}
 for _,p:=range rows{require.NotContains(t,precompiles,p.Address());precompiles[p.Address()]=p;addresses=append(addresses,p.Address())}
 db,e:=state.New(ethtypes.EmptyRootHash,state.NewDatabaseForTesting());require.NoError(t,e)
 db.SetBalance(caller,uint256.NewInt(2),tracing.BalanceChangeUnspecified)
 config:=*params.AllDevChainProtocolChanges;config.ChainID=big.NewInt(nativeEVMCandidateChainID)
 random:=common.Hash{}
 block:=vm.BlockContext{CanTransfer:core.CanTransfer,Transfer:core.Transfer,GetHash:func(uint64)common.Hash{return common.Hash{}},GasLimit:100000,BlockNumber:big.NewInt(ctx.BlockHeight()),Time:uint64(ctx.BlockTime().Unix()),Difficulty:new(big.Int),BaseFee:big.NewInt(1),BlobBaseFee:big.NewInt(1),Random:&random}
 machine:=vm.NewEVM(block,db,&config,vm.Config{})
 machine.SetPrecompiles(precompiles)
 machine.SetTxContext(vm.TxContext{Origin:caller,GasPrice:uint256.NewInt(1)})
 rules:=config.Rules(block.BlockNumber,true,block.Time)
 db.Prepare(rules,caller,common.Address{},nil,addresses,nil)
 report,e:=ledger.VerifyBlockSettlement(ctx);require.NoError(t,e)
 claims,e:=k.ReviewNativeLiabilities(ctx,nil);require.NoError(t,e)
 pyramid,e:=a.PyramidKeeper.ReadSlotSnapshot(ctx);require.NoError(t,e)
 expected:=[]*big.Int{report.ActualSupply.BigInt(),report.Net.BigInt(),report.RarityReserve.BigInt(),new(big.Int).SetUint64(uint64(len(claims))),new(big.Int).SetBytes(pyramid.Root[:])}
 for i,p:=range rows{
  selector:=nativeReadSelector(p.Name())
  result,left,e:=machine.StaticCall(caller,p.Address(),selector,10000);require.NoError(t,e);require.Equal(t,uint64(5000),left);require.Len(t,result,32);require.Zero(t,expected[i].Cmp(new(big.Int).SetBytes(result)),"native registry numeric word %d",i)
  _,_,e=machine.StaticCall(caller,p.Address(),nativeReadSelector("unknown()"),10000);require.Error(t,e)
  _,_,e=machine.StaticCall(caller,p.Address(),selector,4999);require.ErrorIs(t,e,vm.ErrOutOfGas)
  _,_,e=machine.StaticCall(common.BytesToAddress([]byte{99}),p.Address(),selector,10000);require.Error(t,e)
  _,_,e=machine.Call(caller,p.Address(),selector,10000,uint256.NewInt(1));require.Error(t,e)
  require.True(t,db.GetBalance(p.Address()).IsZero())
 }
 require.Equal(t,uint64(2),db.GetBalance(caller).Uint64())
 require.Empty(t,db.Logs())
 require.NoError(t,monetary.ReviewEVMNativeConservation(before,candidateDeliveryInventory(a,ctx),nil))
 next,nextPin,e:=ledger.ExportStore(ctx);require.NoError(t,e);require.Equal(t,archive,next);require.Equal(t,pin,nextPin)
}

// Fixed signed-contract program: STATICCALL nativeSupply(), reject failed
// read, persist the returned uint256 in slot zero. No native writes.
func candidateNativeReadProgram()[]byte{
 code:=append([]byte{0x63},nativeReadSelector("nativeSupply()")...)
 code=append(code,0x60,0xe0,0x1b,0x60,0,0x52,0x60,32,0x60,0,0x60,4,0x60,0,0x61,0x08,0x01,0x5a,0xfa,0x15,0x60,0)
 jump:=len(code)-1
 code=append(code,0x57,0x60,0,0x51,0x60,0,0x55,0x00)
 code[jump]=byte(len(code))
 return append(code,0x5b,0x60,0,0x60,0,0xfd)
}
func candidateReadCode(code []byte)bool{return bytes.Equal(code,candidateNativeReadProgram())}

// Same fee and gas meter as the bounded signed adapter; only this
// allowlisted program gets the per-execution native read capabilities.
func callCandidateNativeRead(ctx sdk.Context,db *state.StateDB,config *params.ChainConfig,owner,contract common.Address,gas uint64,price,base *big.Int,hooks *tracing.Hooks,rows []nativeReadCandidate)(uint64,error){
 random:=common.Hash{}
 block:=vm.BlockContext{CanTransfer:core.CanTransfer,Transfer:core.Transfer,GetHash:func(uint64)common.Hash{return common.Hash{}},GasLimit:gas,BlockNumber:big.NewInt(ctx.BlockHeight()),Time:uint64(ctx.BlockTime().Unix()),Difficulty:new(big.Int),BaseFee:base,BlobBaseFee:big.NewInt(1),Random:&random}
 machine:=vm.NewEVM(block,db,config,vm.Config{Tracer:hooks})
 registry:=vm.PrecompiledContracts{}
 addresses:=[]common.Address{}
 for _,p:=range rows{registry[p.Address()]=p;addresses=append(addresses,p.Address())}
 machine.SetPrecompiles(registry)
 machine.SetTxContext(vm.TxContext{Origin:owner,GasPrice:uint256.MustFromBig(price)})
 rules:=config.Rules(block.BlockNumber,true,block.Time)
 db.Prepare(rules,owner,common.Address{},&contract,addresses,nil)
 _,left,e:=machine.Call(owner,contract,nil,gas,uint256.NewInt(0))
 return left,e
}
