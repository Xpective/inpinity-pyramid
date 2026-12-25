//go:build p0_integration && migration_binary && inpinity_evm_candidate

package app

import(
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "math/big"
 "testing"

 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/ethereum/go-ethereum/common"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

const migrationExecutableEnabled=true

// Deliberately public fixture scalar. Never an operator key, never
// accepted outside the existing private migration overlay.
const migrationEVMTestScalar="0000000000000000000000000000000000000000000000000000000000000001"

func migrationEVMSender(t *testing.T)sdk.AccAddress{
 t.Helper()
 secret,e:=crypto.HexToECDSA(migrationEVMTestScalar);require.NoError(t,e)
 return sdk.AccAddress(crypto.PubkeyToAddress(secret.PublicKey).Bytes())
}
func migrationEVMRaw(t *testing.T,to *common.Address,data []byte,nonce uint64)[]byte{
 t.Helper()
 secret,e:=crypto.HexToECDSA(migrationEVMTestScalar);require.NoError(t,e)
 id:=big.NewInt(nativeEVMCandidateChainID)
 tx:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:nonce,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(5),Gas:150000,To:to,Data:data})
 signed,e:=ethtypes.SignTx(tx,ethtypes.LatestSignerForChainID(id),secret);require.NoError(t,e)
 raw,e:=signed.MarshalBinary();require.NoError(t,e);return raw
}
// Actual observed execution, not an authenticated SDK-envelope receipt.
type migrationEVMObservation struct{
 TxHash,CodeHash,Slot,Fee string
 Height int64
 Nonce,Gas uint64
}
func observeMigrationEVM(t *testing.T,a *App,ctx sdk.Context,key *storetypes.KVStoreKey,addr common.Address,raw []byte,nonce uint64,beforeGas uint64,beforeBank monetary.EVMNativeSnapshot){
 t.Helper()
 sender:=migrationEVMSender(t)
 require.Equal(t,nonce+1,a.AuthKeeper.GetAccount(ctx,sender).GetSequence())
 gas,e:=readCandidateBlockGas(ctx,key);require.NoError(t,e);require.Greater(t,gas.Used,beforeGas)
 var tx ethtypes.Transaction;require.NoError(t,tx.UnmarshalBinary(raw))
 require.Equal(t,nonce,tx.Nonce())
 used:=gas.Used-beforeGas
 base,e:=candidateStoredBaseFee(ctx,key);require.NoError(t,e)
 quote,e:=monetary.ReviewEVMDynamicFee(tx.Gas(),used,tx.GasFeeCap().String(),tx.GasTipCap().String(),base);require.NoError(t,e)
 fee:=authtypes.NewModuleAddress(authtypes.FeeCollectorName)
 require.NoError(t,monetary.ReviewEVMNativeConservation(beforeBank,candidateDeliveryInventory(a,ctx),[]monetary.EVMNativeTransfer{{From:hex.EncodeToString(sender),To:hex.EncodeToString(fee),Amount:quote.Charged}}))
 code,slot,e:=readCandidateContract(ctx,key,addr);require.NoError(t,e)
 require.Equal(t,candidateRuntime(false),code)
 r:=migrationEVMObservation{TxHash:hex.EncodeToString(tx.Hash().Bytes()),CodeHash:hex.EncodeToString(crypto.Keccak256(code)),Slot:hex.EncodeToString(slot.Bytes()),Fee:quote.Charged,Height:ctx.BlockHeight(),Nonce:nonce,Gas:used}
 k:=binary.BigEndian.AppendUint64([]byte{8},nonce)
 require.False(t,ctx.KVStore(key).Has(k))
 b,e:=json.Marshal(r);require.NoError(t,e);ctx.KVStore(key).Set(k,b)
}
func prepareExecutableMigrationEVM(t *testing.T,a *App,ctx sdk.Context,key *storetypes.KVStoreKey,funder sdk.AccAddress){
 t.Helper()
 sender:=migrationEVMSender(t);require.NotEqual(t,funder,sender)
 require.NoError(t,a.BankKeeper.SendCoins(ctx,funder,sender,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,10000000))))
 require.Zero(t,a.AuthKeeper.GetAccount(ctx,sender).GetSequence())
 parent:=binary.BigEndian.AppendUint64(nil,uint64(ctx.BlockHeight()-1))
 for _,n:=range []uint64{1,100,200}{parent=binary.BigEndian.AppendUint64(parent,n)}
 ctx.KVStore(key).Set([]byte{0},parent)
 writeCandidateBlockGas(ctx,key,monetary.EVMBlockGas{Height:ctx.BlockHeight(),Limit:1000000})
 before:=candidateDeliveryInventory(a,ctx)
 raw:=migrationEVMRaw(t,nil,candidateInit(candidateRuntime(false)),0)
 addr,e:=deployCandidateContract(a,ctx,key,raw,sender);require.NoError(t,e)
 require.Equal(t,crypto.CreateAddress(common.BytesToAddress(sender),0),addr)
 observeMigrationEVM(t,a,ctx,key,addr,raw,0,0,before)
 gas,e:=readCandidateBlockGas(ctx,key);require.NoError(t,e)
 before=candidateDeliveryInventory(a,ctx)
 raw=migrationEVMRaw(t,&addr,nil,1)
 reverted,used,e:=executeEVMCandidate(a,ctx,raw,sender,nil,key);require.NoError(t,e);require.False(t,reverted);require.Positive(t,used)
 observeMigrationEVM(t,a,ctx,key,addr,raw,1,gas.Used,before)
}
func resumeExecutableMigrationEVM(t *testing.T,a *App,ctx sdk.Context,key *storetypes.KVStoreKey){
 t.Helper()
 sender:=migrationEVMSender(t)
 addr:=crypto.CreateAddress(common.BytesToAddress(sender),0)
 require.Equal(t,uint64(2),a.AuthKeeper.GetAccount(ctx,sender).GetSequence())
 records:=[][]byte{}
 for n:=uint64(0);n<2;n++{records=append(records,append([]byte(nil),ctx.KVStore(key).Get(binary.BigEndian.AppendUint64([]byte{8},n))...))}
 rawGas:=ctx.KVStore(key).Get([]byte{3});require.Len(t,rawGas,24)
 old:=int64(binary.BigEndian.Uint64(rawGas[:8]));require.Less(t,old,ctx.BlockHeight())
 at:=ctx.WithBlockHeight(old)
 for at.BlockHeight()<ctx.BlockHeight(){next,e:=advanceCandidateGasBlock(at,key);require.NoError(t,e);at=next}
 prior,e:=readCandidateBlockGas(ctx,key);require.NoError(t,e);require.Zero(t,prior.Used)
 before:=candidateDeliveryInventory(a,ctx)
 replay:=migrationEVMRaw(t,&addr,nil,1)
 _,_,e=executeEVMCandidate(a,ctx,replay,sender,nil,key);require.Error(t,e)
 require.NoError(t,monetary.ReviewEVMNativeConservation(before,candidateDeliveryInventory(a,ctx),nil))
 raw:=migrationEVMRaw(t,&addr,nil,2)
 reverted,used,e:=executeEVMCandidate(a,ctx,raw,sender,nil,key);require.NoError(t,e);require.False(t,reverted);require.Positive(t,used)
 observeMigrationEVM(t,a,ctx,key,addr,raw,2,prior.Used,before)
 for n,r:=range records{require.Equal(t,r,ctx.KVStore(key).Get(binary.BigEndian.AppendUint64([]byte{8},uint64(n))))}
}
func reviewExecutableMigrationEVM(t *testing.T,a *App,ctx sdk.Context,key *storetypes.KVStoreKey)string{
 t.Helper()
 sender:=migrationEVMSender(t)
 addr:=crypto.CreateAddress(common.BytesToAddress(sender),0)
 acc:=a.AuthKeeper.GetAccount(ctx,sender);require.NotNil(t,acc);nonce:=acc.GetSequence()
 require.Contains(t,[]uint64{2,3},nonce)
 code,slot,e:=readCandidateContract(ctx,key,addr);require.NoError(t,e);require.Equal(t,candidateRuntime(false),code);require.Equal(t,common.BytesToHash([]byte{42}),slot)
 for n:=uint64(0);n<nonce;n++{
  var r migrationEVMObservation
  require.NoError(t,json.Unmarshal(ctx.KVStore(key).Get(binary.BigEndian.AppendUint64([]byte{8},n)),&r))
  require.Equal(t,n,r.Nonce);require.Positive(t,r.Gas)
  require.Equal(t,hex.EncodeToString(crypto.Keccak256(code)),r.CodeHash)
  var raw []byte
  if n==0{raw=migrationEVMRaw(t,nil,candidateInit(code),n);require.Equal(t,hex.EncodeToString(make([]byte,32)),r.Slot)}else{raw=migrationEVMRaw(t,&addr,nil,n);require.Equal(t,hex.EncodeToString(slot.Bytes()),r.Slot)}
  require.Equal(t,hex.EncodeToString(crypto.Keccak256(raw)),r.TxHash)
 }
 h:=sha256.New();h.Write([]byte("inpinity.evm-executed-upgrade-fixture.v1"))
 appendField:=func(b []byte){h.Write(binary.BigEndian.AppendUint64(nil,uint64(len(b))));h.Write(b)}
 appendField(sender);appendField(binary.BigEndian.AppendUint64(nil,nonce))
 appendField([]byte(a.BankKeeper.GetBalance(ctx,sender,lock.NativeDenom).Amount.String()))
 appendField([]byte(a.BankKeeper.GetBalance(ctx,sdk.AccAddress(addr.Bytes()),lock.NativeDenom).Amount.String()))
 it:=ctx.KVStore(key).Iterator(nil,nil);defer func(){require.NoError(t,it.Close())}()
 count:=0
 for ;it.Valid();it.Next(){require.NoError(t,it.Error());count++;require.LessOrEqual(t,count,7);appendField(it.Key());appendField(it.Value())}
 require.NoError(t,it.Error());require.Equal(t,4+int(nonce),count)
 return hex.EncodeToString(h.Sum(nil))
}
