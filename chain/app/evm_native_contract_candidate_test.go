//go:build inpinity_evm_candidate

package app

import (
 "bytes"
 "encoding/binary"
 "fmt"
 "math/big"
 "strconv"
 "testing"

 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/ethereum/go-ethereum/common"
 "github.com/ethereum/go-ethereum/core/state"
 "github.com/ethereum/go-ethereum/core/tracing"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/core/vm/runtime"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/ethereum/go-ethereum/params"
 "github.com/holiman/uint256"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// Only a mounted disposable SDK fixture store. Code is immutable after
// creation and slot zero is the entire supported storage surface.
func candidateContractKey(kind byte,addr common.Address)[]byte{
 return append([]byte{kind},addr.Bytes()...)
}

func candidateRuntime(revert bool)[]byte{
 if revert{return []byte{0x60,42,0x60,0,0x55,0x60,0,0x60,0,0xfd}}
 return []byte{0x60,42,0x60,0,0x55,0}
}

// A second explicitly allowed storage slot. Existing single-slot records
// and receipt schema are unchanged. No general StateDB or nested calls.
func candidateMultiRuntime(revert bool)[]byte{
 code:=[]byte{0x60,42,0x60,0,0x55,0x60,7,0x60,1,0x55}
 if revert{return append(code,0x60,0,0x60,0,0xfd)}
 return append(code,0)
}
func candidateMultiCode(code []byte)bool{
 return bytes.Equal(code,candidateMultiRuntime(false))||bytes.Equal(code,candidateMultiRuntime(true))
}
func readCandidateSecondSlot(ctx sdk.Context,key *storetypes.KVStoreKey,addr common.Address,code []byte)(common.Hash,error){
 raw:=ctx.KVStore(key).Get(candidateContractKey(5,addr))
 if !candidateMultiCode(code){
  if raw!=nil{return common.Hash{},fmt.Errorf("unexpected candidate second slot")}
  return common.Hash{},nil
 }
 if len(raw)!=32{return common.Hash{},fmt.Errorf("candidate second slot missing")}
 return common.BytesToHash(raw),nil
}

func candidateInit(code []byte)[]byte{
 return append([]byte{0x60,byte(len(code)),0x60,12,0x60,0,0x39,0x60,byte(len(code)),0x60,0,0xf3},code...)
}

func readCandidateContract(ctx sdk.Context,key *storetypes.KVStoreKey,addr common.Address)([]byte,common.Hash,error){
 kv:=ctx.KVStore(key)
 raw:=kv.Get(candidateContractKey(1,addr))
 if len(raw)<33||len(raw)>96{return nil,common.Hash{},fmt.Errorf("candidate code unavailable")}
 code:=append([]byte(nil),raw[32:]...)
 if !bytes.Equal(raw[:32],crypto.Keccak256(code))||(!bytes.Equal(code,candidateRuntime(false))&&!bytes.Equal(code,candidateRuntime(true))&&!candidateMultiCode(code)&&!candidateReadCode(code)){
  return nil,common.Hash{},fmt.Errorf("candidate code hash or profile")
 }
 slot:=kv.Get(candidateContractKey(2,addr))
 if len(slot)!=32{return nil,common.Hash{},fmt.Errorf("candidate storage missing")}
 if _,e:=readCandidateSecondSlot(ctx,key,addr,code);e!=nil{return nil,common.Hash{},e}
 return code,common.BytesToHash(slot),nil
}

// Parent gas observation is a synthetic fixture input, not a consensus
// header or authenticated production fee oracle. Every tx at one height
// uses the same stored observation; stale parent height is rejected.
func candidateStoredBaseFee(ctx sdk.Context,key *storetypes.KVStoreKey)(string,error){
 raw:=ctx.KVStore(key).Get([]byte{0})
 if len(raw)!=32||ctx.BlockHeight()<2||binary.BigEndian.Uint64(raw[:8])!=uint64(ctx.BlockHeight()-1){
  return "",fmt.Errorf("candidate parent fee observation")
 }
 return monetary.NextEVMBaseFee(strconv.FormatUint(binary.BigEndian.Uint64(raw[8:16]),10),binary.BigEndian.Uint64(raw[16:24]),binary.BigEndian.Uint64(raw[24:32]),"1","100")
}

// Bounded signed creation, zero endowment, exact init code. No EVM module
// registration or general creation semantics; SDK fee and nonce effects
// and the fixture code record commit together or not at all.
func deployCandidateContract(a *App,ctx sdk.Context,key *storetypes.KVStoreKey,raw []byte,sender sdk.AccAddress)(common.Address,error){
 tx,e:=authenticateEVMCandidateProfile(a,ctx,raw,sender,true)
 if e!=nil{return common.Address{},e}
 init:=tx.Data()
 expected:=candidateRuntime(false)
 for _,code:=range [][]byte{candidateRuntime(true),candidateMultiRuntime(false),candidateMultiRuntime(true),candidateNativeReadProgram()}{if bytes.Equal(init,candidateInit(code)){expected=code}}
 if ((candidateMultiCode(expected)||candidateReadCode(expected))&&a.nativeRelease==nil)||!bytes.Equal(init,candidateInit(expected))||tx.Value().Sign()!=0{return common.Address{},fmt.Errorf("candidate creation profile")}
 // EIP-3860 word charge and EIP-2028 calldata costs for the fixed init.
 intrinsic:=uint64(53000+2*((len(init)+31)/32))
 for _,b:=range init{if b==0{intrinsic+=4}else{intrinsic+=16}}
 if tx.Gas()<=intrinsic{return common.Address{},fmt.Errorf("candidate creation gas")}
 owner:=common.BytesToAddress(sender)
 addr:=crypto.CreateAddress(owner,tx.Nonce())
 if addr==owner||evmFixtureProtection(a,ctx,sdk.AccAddress(addr.Bytes()))!=""||a.AuthKeeper.GetAccount(ctx,sdk.AccAddress(addr.Bytes()))!=nil||
  !a.BankKeeper.GetBalance(ctx,sdk.AccAddress(addr.Bytes()),lock.NativeDenom).Amount.IsZero()||
  ctx.KVStore(key).Has(candidateContractKey(1,addr))||ctx.KVStore(key).Has(candidateContractKey(2,addr))||ctx.KVStore(key).Has(candidateContractKey(5,addr)){
  return common.Address{},fmt.Errorf("candidate creation collision")
 }
 base,e:=candidateStoredBaseFee(ctx,key);if e!=nil{return common.Address{},e}
 budget,e:=admitCandidateBlockGas(ctx,key,sender,tx.Gas());if e!=nil{return common.Address{},e}
 q,e:=monetary.ReviewEVMDynamicFee(tx.Gas(),tx.Gas(),tx.GasFeeCap().String(),tx.GasTipCap().String(),base);if e!=nil{return common.Address{},e}
 max,_:=new(big.Int).SetString(q.Maximum,10)
 price,_:=new(big.Int).SetString(q.EffectivePrice,10)
 basePrice,_:=new(big.Int).SetString(base,10)
 start:=a.BankKeeper.GetBalance(ctx,sender,lock.NativeDenom).Amount.BigInt()
 locked:=a.BankKeeper.LockedCoins(ctx,sender).AmountOf(lock.NativeDenom).BigInt()
 if new(big.Int).Sub(start,locked).Cmp(max)<0{return common.Address{},fmt.Errorf("candidate creation funding")}
 db,e:=state.New(ethtypes.EmptyRootHash,state.NewDatabaseForTesting());if e!=nil{return common.Address{},e}
 db.SetBalance(owner,uint256.MustFromBig(new(big.Int).Sub(start,max)),tracing.BalanceChangeUnspecified)
 db.SetNonce(owner,tx.Nonce(),tracing.NonceChangeUnspecified)
 config:=*params.AllDevChainProtocolChanges;config.ChainID=big.NewInt(nativeEVMCandidateChainID)
 gas:=tx.Gas()-intrinsic
 code,actual,left,e:=runtime.Create(init,&runtime.Config{Origin:owner,State:db,ChainConfig:&config,BlockNumber:big.NewInt(ctx.BlockHeight()),Time:uint64(ctx.BlockTime().Unix()),GasLimit:gas,GasPrice:price,BaseFee:basePrice,Value:new(big.Int)})
 if e!=nil{return common.Address{},e}
 if left>gas||actual!=addr||!bytes.Equal(code,expected)||!bytes.Equal(db.GetCode(addr),expected)||db.GetNonce(owner)!=tx.Nonce()+1||
  db.GetBalance(owner).ToBig().Cmp(new(big.Int).Sub(start,max))!=0||!db.GetBalance(addr).IsZero(){return common.Address{},fmt.Errorf("candidate creation result")}
 q,e=monetary.ReviewEVMDynamicFee(tx.Gas(),tx.Gas()-left,tx.GasFeeCap().String(),tx.GasTipCap().String(),base);if e!=nil{return common.Address{},e}
 cache,write:=ctx.CacheContext()
 if e=applyEVMFixtureQuotedTransaction(a,cache,sender,q.Maximum,q.Charged,nil,nil,false);e!=nil{return common.Address{},e}
 account:=a.AuthKeeper.GetAccount(cache,sender)
 if account==nil||account.GetSequence()!=tx.Nonce(){return common.Address{},fmt.Errorf("candidate creation nonce")}
 if e=account.SetSequence(tx.Nonce()+1);e!=nil{return common.Address{},e}
 a.AuthKeeper.SetAccount(cache,account)
 cache.KVStore(key).Set(candidateContractKey(1,addr),append(crypto.Keccak256(code),code...))
 cache.KVStore(key).Set(candidateContractKey(2,addr),make([]byte,32))
 if candidateMultiCode(code){cache.KVStore(key).Set(candidateContractKey(5,addr),make([]byte,32))}
 if _,_,e=readCandidateContract(cache,key,addr);e!=nil{return common.Address{},e}
 next,e:=budget.Record(ctx.BlockHeight(),tx.Gas(),tx.Gas()-left);if e!=nil{return common.Address{},e}
 writeCandidateBlockGas(cache,key,next)
 write();return addr,nil
}

func TestNativeEVMStoredContractCandidate(t *testing.T){
 runNativeCitizenCustodyBankFixture(t,func(t *testing.T,a *App,parent sdk.Context,funder sdk.AccAddress,store *storetypes.KVStoreKey){
  c,_:=parent.CacheContext()
  // Synthetic parent at target+1, previous base=1, next base=2.
  observation:=binary.BigEndian.AppendUint64(nil,uint64(c.BlockHeight()-1))
  for _,n:=range []uint64{1,101,200}{observation=binary.BigEndian.AppendUint64(observation,n)}
  c.KVStore(store).Set([]byte{0},observation)
  writeCandidateBlockGas(c,store,monetary.EVMBlockGas{Height:c.BlockHeight(),Limit:1000000})
  base,e:=candidateStoredBaseFee(c,store);require.NoError(t,e);require.Equal(t,"2",base)
  _,e=candidateStoredBaseFee(c.WithBlockHeight(c.BlockHeight()+1),store);require.Error(t,e)
  key,e:=crypto.GenerateKey();require.NoError(t,e)
  sender:=sdk.AccAddress(crypto.PubkeyToAddress(key.PublicKey).Bytes())
  require.NoError(t,a.BankKeeper.SendCoins(c,funder,sender,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,10000000))))
  supply:=a.BankKeeper.GetSupply(c,lock.NativeDenom)
  fee:=authtypes.NewModuleAddress(authtypes.FeeCollectorName)
  nonce:=func()uint64{return a.AuthKeeper.GetAccount(c,sender).GetSequence()}
  sign:=func(to *common.Address,data []byte,seq uint64)[]byte{
   id:=big.NewInt(nativeEVMCandidateChainID)
   tx:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:seq,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(5),Gas:150000,To:to,Data:data})
   signed,e:=ethtypes.SignTx(tx,ethtypes.LatestSignerForChainID(id),key);require.NoError(t,e)
   raw,e:=signed.MarshalBinary();require.NoError(t,e);return raw
  }
  for _,revert:=range []bool{false,true}{
   seq:=nonce()
   raw:=sign(nil,candidateInit(candidateRuntime(revert)),seq)
   before:=a.BankKeeper.GetBalance(c,sender,lock.NativeDenom).Amount
   fees:=a.BankKeeper.GetBalance(c,fee,lock.NativeDenom).Amount
   addr,e:=deployCandidateContract(a,c,store,raw,sender);require.NoError(t,e)
   require.Equal(t,crypto.CreateAddress(common.BytesToAddress(sender),seq),addr)
   require.Equal(t,seq+1,nonce())
   require.True(t,before.GT(a.BankKeeper.GetBalance(c,sender,lock.NativeDenom).Amount))
   require.Equal(t,before.Sub(a.BankKeeper.GetBalance(c,sender,lock.NativeDenom).Amount),a.BankKeeper.GetBalance(c,fee,lock.NativeDenom).Amount.Sub(fees))
   _,e=deployCandidateContract(a,c,store,raw,sender);require.Error(t,e)
   code,slot,e:=readCandidateContract(c,store,addr);require.NoError(t,e)
   require.Equal(t,candidateRuntime(revert),code);require.Equal(t,common.Hash{},slot)
   // Each call reconstructs the disposable VM from SDK code and storage.
   // First call persists slot 42 (or reverts); second sees that exact slot.
   for i:=0;i<2;i++{
    seq=nonce();raw=sign(&addr,nil,seq)
    fees=a.BankKeeper.GetBalance(c,fee,lock.NativeDenom).Amount
    gasBefore,e:=readCandidateBlockGas(c,store);require.NoError(t,e)
    got,used,e:=executeEVMCandidate(a,c,raw,sender,nil,store)
    require.NoError(t,e);require.Equal(t,revert,got)
    require.Equal(t,fees.AddRaw(int64(used*4)),a.BankKeeper.GetBalance(c,fee,lock.NativeDenom).Amount)
    require.Equal(t,seq+1,nonce())
    gasAfter,e:=readCandidateBlockGas(c,store);require.NoError(t,e);require.Equal(t,gasBefore.Used+used,gasAfter.Used)
    _,slot,e=readCandidateContract(c,store,addr);require.NoError(t,e)
    if revert{require.Equal(t,common.Hash{},slot)}else{require.Equal(t,common.BytesToHash([]byte{42}),slot)}
   }
   // A valid signed call cannot exceed the remaining block budget.
   full,_:=c.CacheContext()
   writeCandidateBlockGas(full,store,monetary.EVMBlockGas{Height:c.BlockHeight(),Limit:200000,Used:100000})
   seq=nonce();feeBefore:=a.BankKeeper.GetBalance(full,fee,lock.NativeDenom)
   _,_,e=executeEVMCandidate(a,full,sign(&addr,nil,seq),sender,nil,store);require.ErrorContains(t,e,"EVM block gas budget")
   require.Equal(t,seq,a.AuthKeeper.GetAccount(full,sender).GetSequence());require.Equal(t,feeBefore,a.BankKeeper.GetBalance(full,fee,lock.NativeDenom))
   // Tampered stored code cannot be executed even with a valid signature.
   broken,_:=c.CacheContext()
   broken.KVStore(store).Set(candidateContractKey(1,addr),append(make([]byte,32),code...))
   _,_,e=executeEVMCandidate(a,broken,sign(&addr,nil,nonce()),sender,nil,store);require.Error(t,e)
   require.False(t,parent.KVStore(store).Has(candidateContractKey(1,addr)))
   require.Equal(t,supply,a.BankKeeper.GetSupply(c,lock.NativeDenom))
  }
  next,e:=advanceCandidateGasBlock(c,store);require.NoError(t,e)
  nextBudget,e:=readCandidateBlockGas(next,store);require.NoError(t,e);require.Zero(t,nextBudget.Used)
  _,e=candidateStoredBaseFee(next,store);require.NoError(t,e)
  require.False(t,parent.KVStore(store).Has([]byte{0}))
  require.Nil(t,a.AuthKeeper.GetAccount(parent,sender))
 })
}

func readCandidateBlockGas(ctx sdk.Context,key *storetypes.KVStoreKey)(monetary.EVMBlockGas,error){
 raw:=ctx.KVStore(key).Get([]byte{3})
 if len(raw)!=24{return monetary.EVMBlockGas{},fmt.Errorf("candidate block gas missing")}
 b:=monetary.EVMBlockGas{Height:int64(binary.BigEndian.Uint64(raw[:8])),Limit:binary.BigEndian.Uint64(raw[8:16]),Used:binary.BigEndian.Uint64(raw[16:])}
 if b.Height!=ctx.BlockHeight()||b.Height<1||b.Limit<2||b.Limit%2!=0||b.Used>b.Limit{return monetary.EVMBlockGas{},fmt.Errorf("candidate block gas identity")}
 return b,nil
}
func writeCandidateBlockGas(ctx sdk.Context,key *storetypes.KVStoreKey,b monetary.EVMBlockGas){
 raw:=binary.BigEndian.AppendUint64(nil,uint64(b.Height))
 raw=binary.BigEndian.AppendUint64(raw,b.Limit)
 raw=binary.BigEndian.AppendUint64(raw,b.Used)
 ctx.KVStore(key).Set([]byte{3},raw)
}
func admitCandidateBlockGas(ctx sdk.Context,key *storetypes.KVStoreKey,sender sdk.AccAddress,limit uint64)(monetary.EVMBlockGas,error){
 if ctx.KVStore(key).Has(candidateContractKey(1,common.BytesToAddress(sender))){return monetary.EVMBlockGas{},fmt.Errorf("candidate contract cannot sign")}
 b,e:=readCandidateBlockGas(ctx,key);if e!=nil{return b,e}
 return b,b.Admit(ctx.BlockHeight(),limit)
}
// Test-only block boundary uses actual recorded candidate gas, not
// CometBFT's total gas across SDK and EVM messages. No BeginBlock hook.
func advanceCandidateGasBlock(ctx sdk.Context,key *storetypes.KVStoreKey)(sdk.Context,error){
 b,e:=readCandidateBlockGas(ctx,key);if e!=nil{return ctx,e}
 base,e:=candidateStoredBaseFee(ctx,key);if e!=nil{return ctx,e}
 n,e:=strconv.ParseUint(base,10,64);if e!=nil||b.Height==int64(1<<63-1){return ctx,fmt.Errorf("candidate next block bound")}
 raw:=binary.BigEndian.AppendUint64(nil,uint64(b.Height))
 for _,v:=range []uint64{n,b.Used,b.Limit}{raw=binary.BigEndian.AppendUint64(raw,v)}
 child,write:=ctx.CacheContext()
 child.KVStore(key).Set([]byte{0},raw)
 next:=child.WithBlockHeight(b.Height+1)
 writeCandidateBlockGas(next,key,monetary.EVMBlockGas{Height:b.Height+1,Limit:b.Limit})
 if _,e=candidateStoredBaseFee(next,key);e!=nil{return ctx,e}
 write();return ctx.WithBlockHeight(b.Height+1),nil
}
