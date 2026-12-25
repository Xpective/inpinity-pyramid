//go:build inpinity_evm_candidate

package app

import (
 "bytes"
 "fmt"
 "math/big"
 "testing"

 sdk "github.com/cosmos/cosmos-sdk/types"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/ethereum/go-ethereum/common"
 "github.com/ethereum/go-ethereum/core/state"
 "github.com/ethereum/go-ethereum/core/tracing"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/core/vm"
 "github.com/ethereum/go-ethereum/core/vm/runtime"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/ethereum/go-ethereum/params"
 "github.com/holiman/uint256"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
)

// Candidate only: one bounded dynamic-fee call with empty calldata, no
// access list or creation, signed for a deliberately nonproduction chain.
// Never registered as a message, ante handler, RPC, or consensus runtime.
const nativeEVMCandidateChainID int64 = 31337
const nativeEVMCandidateIntrinsic uint64 = 21000

func authenticateEVMCandidate(a *App,ctx sdk.Context,raw []byte,expected sdk.AccAddress)(*ethtypes.Transaction,error){
 return authenticateEVMCandidateProfile(a,ctx,raw,expected,false)
}

func authenticateEVMCandidateProfile(a *App,ctx sdk.Context,raw []byte,expected sdk.AccAddress,creation bool)(*ethtypes.Transaction,error){
 if !evmFixtureChain(a,ctx)||ctx.BlockHeight()<1||len(raw)==0||len(raw)>4096||len(expected)!=20||evmFixtureProtection(a,ctx,expected)!=""{return nil,fmt.Errorf("candidate scope")}
 var tx ethtypes.Transaction
 if e:=tx.UnmarshalBinary(raw);e!=nil{return nil,e}
 encoded,e:=tx.MarshalBinary()
 if e!=nil||!bytes.Equal(encoded,raw){return nil,fmt.Errorf("noncanonical transaction")}
 id:=big.NewInt(nativeEVMCandidateChainID)
 if tx.Type()!=ethtypes.DynamicFeeTxType||tx.ChainId().Cmp(id)!=0||(tx.To()==nil)!=creation||(!creation&&len(tx.Data())!=0)||len(tx.AccessList())!=0||tx.Gas()<=nativeEVMCandidateIntrinsic||tx.Gas()>500000||tx.Value().Sign()<0||tx.Value().BitLen()>256{return nil,fmt.Errorf("candidate transaction profile")}
 sender,e:=ethtypes.Sender(ethtypes.LatestSignerForChainID(id),&tx)
 if e!=nil||!bytes.Equal(sender.Bytes(),expected){return nil,fmt.Errorf("candidate signature")}
 if !creation{
  recipient:=sdk.AccAddress(tx.To().Bytes())
  if recipient.Equals(expected)||evmFixtureProtection(a,ctx,recipient)!=""{return nil,fmt.Errorf("candidate protected recipient")}
 }
 account:=a.AuthKeeper.GetAccount(ctx,expected)
 if account==nil||account.GetSequence()!=tx.Nonce()||tx.Nonce()==^uint64(0){return nil,fmt.Errorf("candidate nonce")}
 // Ordinary Cosmos pubkeys use a different address derivation. Do not
 // implicitly migrate an existing key binding in this fixture profile.
 if account.GetPubKey()!=nil{return nil,fmt.Errorf("candidate SDK key binding requires explicit mapping")}
 return &tx,nil
}

func executeEVMCandidate(a *App,ctx sdk.Context,raw []byte,sender sdk.AccAddress,code []byte,stores ...*storetypes.KVStoreKey)(bool,uint64,error){
 return executeEVMCandidateRead(a,ctx,raw,sender,code,nil,stores...)
}
func executeEVMCandidateRead(a *App,ctx sdk.Context,raw []byte,sender sdk.AccAddress,code []byte,citizen *escrow.Keeper,stores ...*storetypes.KVStoreKey)(bool,uint64,error){
 tx,e:=authenticateEVMCandidate(a,ctx,raw,sender);if e!=nil{return false,0,e}
 var initialSlot,initialSecond common.Hash
 var budget monetary.EVMBlockGas
 base:="1"
 if len(stores)>1{return false,0,fmt.Errorf("candidate store scope")}
 if len(stores)==1{
  if stores[0]==nil||code!=nil{return false,0,fmt.Errorf("stored candidate requires authoritative code")}
  code,initialSlot,e=readCandidateContract(ctx,stores[0],*tx.To());if e!=nil{return false,0,e}
  initialSecond,e=readCandidateSecondSlot(ctx,stores[0],*tx.To(),code);if e!=nil{return false,0,e}
  base,e=candidateStoredBaseFee(ctx,stores[0]);if e!=nil{return false,0,e}
  budget,e=admitCandidateBlockGas(ctx,stores[0],sender,tx.Gas());if e!=nil{return false,0,e}
 }
 basePrice,_:=new(big.Int).SetString(base,10)
 // Explicit test-only code allowlist, not contract deployment. Both
 // programs store 42, then STOP or REVERT.
 successCode:=[]byte{0x60,42,0x60,0,0x55,0}
 revertCode:=[]byte{0x60,42,0x60,0,0x55,0x60,0,0x60,0,0xfd}
 if !bytes.Equal(code,successCode)&&!bytes.Equal(code,revertCode)&&!(a.nativeRelease!=nil&&len(stores)==1&&(candidateMultiCode(code)||candidateReadCode(code))){return false,0,fmt.Errorf("candidate bytecode scope")}
 q,e:=monetary.ReviewEVMDynamicFee(tx.Gas(),tx.Gas(),tx.GasFeeCap().String(),tx.GasTipCap().String(),base);if e!=nil{return false,0,e}
 max,_:=new(big.Int).SetString(q.Maximum,10)
 price,_:=new(big.Int).SetString(q.EffectivePrice,10)
 owner,contract:=common.BytesToAddress(sender),*tx.To()
 balance:=func(addr common.Address)*big.Int{return a.BankKeeper.GetBalance(ctx,sdk.AccAddress(addr.Bytes()),lock.NativeDenom).Amount.BigInt()}
 start,held:=balance(owner),balance(contract)
 locked:=a.BankKeeper.LockedCoins(ctx,sender).AmountOf(lock.NativeDenom).BigInt()
 available:=new(big.Int).Sub(start,locked)
 if available.Cmp(new(big.Int).Add(max,tx.Value()))<0{return false,0,fmt.Errorf("candidate fee and value not funded")}
 db,e:=state.New(ethtypes.EmptyRootHash,state.NewDatabaseForTesting());if e!=nil{return false,0,e}
 db.SetBalance(owner,uint256.MustFromBig(new(big.Int).Sub(start,max)),tracing.BalanceChangeUnspecified)
 db.SetBalance(contract,uint256.MustFromBig(held),tracing.BalanceChangeUnspecified)
 db.SetCode(contract,code,tracing.CodeChangeUnspecified)
 if initialSlot!=(common.Hash{}){db.SetState(contract,common.Hash{},initialSlot)}
 secondKey:=common.BytesToHash([]byte{1})
 if initialSecond!=(common.Hash{}){db.SetState(contract,secondKey,initialSecond)}
 config:=*params.AllDevChainProtocolChanges
 config.ChainID=big.NewInt(nativeEVMCandidateChainID)
 trace:=[]monetary.EVMNativeTransfer{}
 hooks:=&tracing.Hooks{OnEnter:func(depth int,typ byte,from,to common.Address,input []byte,gas uint64,value *big.Int){
  if typ==byte(vm.CALL)&&value!=nil&&value.Sign()>0{
   trace=append(trace,monetary.EVMNativeTransfer{From:fmt.Sprintf("%x",from.Bytes()),To:fmt.Sprintf("%x",to.Bytes()),Amount:value.String()})
  }
 }}
 gas:=tx.Gas()-nativeEVMCandidateIntrinsic
 var left uint64
 var vmErr error
 expectedSlot:=common.BytesToHash([]byte{42})
 if candidateReadCode(code){
  if citizen==nil||a.nativeRelease==nil||tx.Value().Sign()!=0||len(stores)!=1{return false,0,fmt.Errorf("candidate signed read capability scope")}
  rows,e:=nativeReadRegistry(a,*citizen,ctx,contract);if e!=nil{return false,0,e}
  for _,p:=range rows{if ctx.KVStore(stores[0]).Has(candidateContractKey(1,p.Address()))||ctx.KVStore(stores[0]).Has(candidateContractKey(2,p.Address()))||ctx.KVStore(stores[0]).Has(candidateContractKey(5,p.Address())){return false,0,fmt.Errorf("candidate precompile code collision")}}
  expectedSlot=common.BytesToHash(rows[0].word[:])
  left,vmErr=callCandidateNativeRead(ctx,db,&config,owner,contract,gas,price,basePrice,hooks,rows)
 }else{
  _,left,vmErr=runtime.Call(contract,nil,&runtime.Config{Origin:owner,State:db,ChainConfig:&config,BlockNumber:big.NewInt(ctx.BlockHeight()),Time:uint64(ctx.BlockTime().Unix()),GasLimit:gas,GasPrice:price,BaseFee:basePrice,Value:tx.Value(),EVMConfig:vm.Config{Tracer:hooks}})
 }
 if left>gas{return false,0,fmt.Errorf("candidate gas bound")}
 reverted:=vmErr==vm.ErrExecutionReverted
 if vmErr!=nil&&!reverted{return false,0,vmErr}
 used:=tx.Gas()-left
 q,e=monetary.ReviewEVMDynamicFee(tx.Gas(),used,tx.GasFeeCap().String(),tx.GasTipCap().String(),base);if e!=nil{return false,0,e}
 unused,_:=new(big.Int).SetString(q.Unused,10)
 finalOwner:=new(big.Int).Add(db.GetBalance(owner).ToBig(),unused)
 finalContract:=db.GetBalance(contract).ToBig()
 // Check the actual VM storage change in memory. Persisting contract
 // code/storage and authenticating general VM traces remain separate.
 slot:=db.GetState(contract,common.Hash{})
 second:=db.GetState(contract,secondKey)
 if candidateMultiCode(code){
  if reverted&&second!=initialSecond||!reverted&&second!=common.BytesToHash([]byte{7}){return false,0,fmt.Errorf("candidate second slot effect")}
 }else if second!=(common.Hash{}){return false,0,fmt.Errorf("unexpected second slot")}
 if reverted{
  if slot!=initialSlot{return false,0,fmt.Errorf("candidate storage revert")}
  trace=nil
 }else if slot!=expectedSlot{return false,0,fmt.Errorf("candidate storage effect")}
 targets:=[]evmFixtureTarget{{sender,finalOwner.String()},{sdk.AccAddress(contract.Bytes()),finalContract.String()}}
 cache,write:=ctx.CacheContext()
 if e=applyEVMFixtureQuotedTransaction(a,cache,sender,q.Maximum,q.Charged,targets,trace,reverted);e!=nil{return false,0,e}
 // Persist nonce only within the outer fixture cache, including on an
 // explicit VM revert. Invalid signatures and internal errors consume none.
 account:=a.AuthKeeper.GetAccount(cache,sender)
 if account==nil||account.GetSequence()!=tx.Nonce(){return false,0,fmt.Errorf("candidate changed nonce")}
 if e=account.SetSequence(tx.Nonce()+1);e!=nil{return false,0,e}
 a.AuthKeeper.SetAccount(cache,account)
 if len(stores)==1{
  if !reverted{
   cache.KVStore(stores[0]).Set(candidateContractKey(2,contract),slot.Bytes())
   if candidateMultiCode(code){cache.KVStore(stores[0]).Set(candidateContractKey(5,contract),second.Bytes())}
  }
  next,e:=budget.Record(ctx.BlockHeight(),tx.Gas(),used);if e!=nil{return false,0,e}
  writeCandidateBlockGas(cache,stores[0],next)
 }
 if a.BankKeeper.GetBalance(cache,sender,lock.NativeDenom).Amount.String()!=finalOwner.String()||
  a.BankKeeper.GetBalance(cache,sdk.AccAddress(contract.Bytes()),lock.NativeDenom).Amount.String()!=finalContract.String(){return false,0,fmt.Errorf("candidate final balance")}
 write();return reverted,used,nil
}

func TestNativeEVMBuildCandidate(t *testing.T){
 runNativeCitizenCustodyBankFixture(t,func(t *testing.T,a *App,parent sdk.Context,funder sdk.AccAddress,_ *storetypes.KVStoreKey){
  c,_:=parent.CacheContext()
  key,e:=crypto.GenerateKey();require.NoError(t,e)
  from:=crypto.PubkeyToAddress(key.PublicKey)
  sender:=sdk.AccAddress(from.Bytes())
  contract:=common.HexToAddress("0x2222222222222222222222222222222222222222")
  recipient:=sdk.AccAddress(contract.Bytes())
  require.Empty(t,evmFixtureProtection(a,c,sender));require.Empty(t,evmFixtureProtection(a,c,recipient))
  require.NoError(t,a.BankKeeper.SendCoins(c,funder,sender,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,10000000))))
  require.NotNil(t,a.AuthKeeper.GetAccount(c,sender))
  initial:=a.AuthKeeper.GetAccount(c,sender).GetSequence()
  supply:=a.BankKeeper.GetSupply(c,lock.NativeDenom)
  fee:=authtypes.NewModuleAddress(authtypes.FeeCollectorName)
  sign:=func(chain int64,nonce uint64)[]byte{
   id:=big.NewInt(chain)
   tx:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:nonce,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(5),Gas:100000,To:&contract,Value:big.NewInt(2)})
   signed,e:=ethtypes.SignTx(tx,ethtypes.LatestSignerForChainID(id),key);require.NoError(t,e)
   raw,e:=signed.MarshalBinary();require.NoError(t,e);return raw
  }
  // Invalid requests must preserve actual bank/auth state, not just
  // return an authentication error. None may reach fee settlement.
  assertRejected:=func(raw []byte,who sdk.AccAddress,code []byte){
   t.Helper()
   beforeSender:=a.BankKeeper.GetBalance(c,sender,lock.NativeDenom)
   beforeFee:=a.BankKeeper.GetBalance(c,fee,lock.NativeDenom)
   beforeRecipient:=a.BankKeeper.GetBalance(c,recipient,lock.NativeDenom)
   beforeNonce:=a.AuthKeeper.GetAccount(c,sender).GetSequence()
   _,_,e:=executeEVMCandidate(a,c,raw,who,code);require.Error(t,e)
   require.Equal(t,beforeSender,a.BankKeeper.GetBalance(c,sender,lock.NativeDenom))
   require.Equal(t,beforeFee,a.BankKeeper.GetBalance(c,fee,lock.NativeDenom))
   require.Equal(t,beforeRecipient,a.BankKeeper.GetBalance(c,recipient,lock.NativeDenom))
   require.Equal(t,beforeNonce,a.AuthKeeper.GetAccount(c,sender).GetSequence())
   require.Equal(t,supply,a.BankKeeper.GetSupply(c,lock.NativeDenom))
  }
  goodCode:=[]byte{0x60,42,0x60,0,0x55,0}
  wrong:=sign(nativeEVMCandidateChainID+1,initial)
  _,e=authenticateEVMCandidate(a,c,wrong,sender);require.Error(t,e)
  _,e=authenticateEVMCandidate(a,c,sign(nativeEVMCandidateChainID,initial+1),sender);require.Error(t,e)
  _,e=authenticateEVMCandidate(a,c,sign(nativeEVMCandidateChainID,initial),funder);require.Error(t,e)
  _,e=authenticateEVMCandidate(a,c,[]byte{2,0},sender);require.Error(t,e)
  assertRejected(wrong,sender,goodCode)
  assertRejected(sign(nativeEVMCandidateChainID,initial+1),sender,goodCode)
  assertRejected(sign(nativeEVMCandidateChainID,initial),funder,goodCode)
  assertRejected([]byte{2,0},sender,goodCode)
  assertRejected(sign(nativeEVMCandidateChainID,initial),sender,[]byte{0})
  // Canonically signed transaction, but max fee alone exceeds all funds.
  id:=big.NewInt(nativeEVMCandidateChainID)
  excessive:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:initial,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(10000000),Gas:100000,To:&contract,Value:big.NewInt(2)})
  expensive,e:=ethtypes.SignTx(excessive,ethtypes.LatestSignerForChainID(id),key);require.NoError(t,e)
  expensiveRaw,e:=expensive.MarshalBinary();require.NoError(t,e)
  assertRejected(expensiveRaw,sender,goodCode)

  for i,revert:=range []bool{false,true}{
   raw:=sign(nativeEVMCandidateChainID,initial+uint64(i))
   code:=[]byte{0x60,42,0x60,0,0x55,0}
   if revert{code=[]byte{0x60,42,0x60,0,0x55,0x60,0,0x60,0,0xfd}}
   before:=a.BankKeeper.GetBalance(c,sender,lock.NativeDenom).Amount
   beforeFee:=a.BankKeeper.GetBalance(c,fee,lock.NativeDenom).Amount
   beforeRecipient:=a.BankKeeper.GetBalance(c,recipient,lock.NativeDenom).Amount
   reverted,used,e:=executeEVMCandidate(a,c,raw,sender,code);require.NoError(t,e);require.Equal(t,revert,reverted)
   require.Greater(t,used,nativeEVMCandidateIntrinsic)
   charged:=int64(used*3)
   require.Equal(t,beforeFee.AddRaw(charged),a.BankKeeper.GetBalance(c,fee,lock.NativeDenom).Amount)
   value:=int64(2);if revert{value=0}
   require.Equal(t,before.SubRaw(charged+value),a.BankKeeper.GetBalance(c,sender,lock.NativeDenom).Amount)
   require.Equal(t,beforeRecipient.AddRaw(value),a.BankKeeper.GetBalance(c,recipient,lock.NativeDenom).Amount)
   require.Equal(t,initial+uint64(i)+1,a.AuthKeeper.GetAccount(c,sender).GetSequence())
   require.Equal(t,supply,a.BankKeeper.GetSupply(c,lock.NativeDenom))
   assertRejected(raw,sender,code)
  }
  require.Equal(t,supply,a.BankKeeper.GetSupply(parent,lock.NativeDenom))
  require.Nil(t,a.AuthKeeper.GetAccount(parent,sender))
 })
}
