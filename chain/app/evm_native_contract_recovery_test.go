//go:build inpinity_evm_candidate

package app

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "math/big"
 "testing"

 "cosmossdk.io/log/v2"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/ethereum/go-ethereum/common"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// Disposable application DB commit and image reopen. Candidate calls
// are direct fixture operations before an empty ABCI block, not delivered
// consensus transactions. No production module or RPC is registered.
func TestNativeEVMStoredContractRecovery(t *testing.T){
 runNativeCitizenCustodyBankFixture(t,nil,func(t *testing.T,a *App,db dbm.DB,ctx sdk.Context,funder sdk.AccAddress,key *storetypes.KVStoreKey,validators []byte){
  parent:=binary.BigEndian.AppendUint64(nil,uint64(ctx.BlockHeight()-1))
  for _,n:=range []uint64{1,100,200}{parent=binary.BigEndian.AppendUint64(parent,n)}
  ctx.KVStore(key).Set([]byte{0},parent)
  writeCandidateBlockGas(ctx,key,monetary.EVMBlockGas{Height:ctx.BlockHeight(),Limit:1000000})
  secret,e:=crypto.GenerateKey();require.NoError(t,e)
  sender:=sdk.AccAddress(crypto.PubkeyToAddress(secret.PublicKey).Bytes())
  cosmosKey:=&secp256k1.PubKey{Key:crypto.CompressPubkey(&secret.PublicKey)}
  alias:=sdk.AccAddress(cosmosKey.Address())
  require.False(t,bytes.Equal(alias,sender),"address derivations must not be conflated")
  require.NoError(t,a.BankKeeper.SendCoins(ctx,funder,sender,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,10000000))))
  require.NoError(t,a.BankKeeper.SendCoins(ctx,funder,alias,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,1))))
  aliasBefore:=a.BankKeeper.GetBalance(ctx,alias,lock.NativeDenom)
  aliasSequence:=a.AuthKeeper.GetAccount(ctx,alias).GetSequence()
  sign:=func(to *common.Address,data []byte,nonce uint64)[]byte{
   id:=big.NewInt(nativeEVMCandidateChainID)
   tx:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:nonce,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(5),Gas:150000,To:to,Data:data})
   signed,e:=ethtypes.SignTx(tx,ethtypes.LatestSignerForChainID(id),secret);require.NoError(t,e)
   raw,e:=signed.MarshalBinary();require.NoError(t,e);return raw
  }
  nonce:=a.AuthKeeper.GetAccount(ctx,sender).GetSequence()
  raw:=sign(nil,candidateInit(candidateRuntime(false)),nonce)
  _,e=deployCandidateContract(a,ctx,key,raw,alias);require.Error(t,e)
  require.Equal(t,aliasBefore,a.BankKeeper.GetBalance(ctx,alias,lock.NativeDenom))
  require.Equal(t,aliasSequence,a.AuthKeeper.GetAccount(ctx,alias).GetSequence())
  addr,e:=deployCandidateContract(a,ctx,key,raw,sender);require.NoError(t,e)
  raw=sign(&addr,nil,nonce+1)
  reverted,used,e:=executeEVMCandidate(a,ctx,raw,sender,nil,key);require.NoError(t,e);require.False(t,reverted)
  require.Greater(t,used,uint64(0))
  expectedCode,expectedSlot,e:=readCandidateContract(ctx,key,addr);require.NoError(t,e)
  require.Equal(t,common.BytesToHash([]byte{42}),expectedSlot)
  expectedGas,e:=readCandidateBlockGas(ctx,key);require.NoError(t,e)
  require.Greater(t,expectedGas.Used,used)
  expectedNonce:=a.AuthKeeper.GetAccount(ctx,sender).GetSequence()
  expectedSupply:=a.BankKeeper.GetSupply(ctx,lock.NativeDenom)
  res,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:ctx.BlockHeight(),Time:ctx.BlockTime(),NextValidatorsHash:validators})
  require.NoError(t,e)
  _,e=a.Commit();require.NoError(t,e)
  require.Equal(t,res.AppHash,a.LastCommitID().Hash)
  header:=cmtproto.Header{ChainID:restoreChain,Height:ctx.BlockHeight(),Time:ctx.BlockTime()}
  committed:=a.NewUncachedContext(false,header)
  inventory:=func(app *App,c sdk.Context)monetary.EVMNativeSnapshot{
   out:=monetary.EVMNativeSnapshot{Supply:app.BankKeeper.GetSupply(c,lock.NativeDenom).Amount.String(),Balances:map[string]string{}}
   app.BankKeeper.IterateAllBalances(c,func(addr sdk.AccAddress,coin sdk.Coin)bool{
    if coin.Denom==lock.NativeDenom&&coin.Amount.IsPositive(){out.Balances[common.Bytes2Hex(addr)]=coin.Amount.String()}
    return false
   })
   return out
  }
  require.Equal(t,expectedSupply,a.BankKeeper.GetSupply(committed,lock.NativeDenom))
  before:=inventory(a,committed)
  image:=recoveryImage(t,db)
  pin:=sha256.Sum256(image)
  damaged:=append([]byte(nil),image...);damaged[0]^=1
  rejected,e:=restoreImage(damaged,pin);require.Error(t,e);require.Nil(t,rejected)
  restored,e:=restoreImage(image,pin);require.NoError(t,e);defer restored.Close()
  restoredKey:=storetypes.NewKVStoreKey("evm_contract_candidate_fixture")
  citizenKey:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  reopened:=New(log.NewNopLogger(),restored,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(citizenKey,restoredKey)})
  require.Equal(t,a.LastCommitID(),reopened.LastCommitID())
  view:=reopened.NewUncachedContext(false,header)
  code,slot,e:=readCandidateContract(view,restoredKey,addr);require.NoError(t,e);require.Equal(t,expectedCode,code);require.Equal(t,expectedSlot,slot)
  gas,e:=readCandidateBlockGas(view,restoredKey);require.NoError(t,e);require.Equal(t,expectedGas,gas)
  require.Equal(t,expectedNonce,reopened.AuthKeeper.GetAccount(view,sender).GetSequence())
  require.NoError(t,monetary.ReviewEVMNativeConservation(before,inventory(reopened,view),nil))
  require.Equal(t,a.BankKeeper.GetBalance(committed,authtypes.NewModuleAddress(authtypes.FeeCollectorName),lock.NativeDenom),reopened.BankKeeper.GetBalance(view,authtypes.NewModuleAddress(authtypes.FeeCollectorName),lock.NativeDenom))
  _,_,e=executeEVMCandidate(reopened,view,raw,sender,nil,restoredKey);require.Error(t,e)
  require.NoError(t,monetary.ReviewEVMNativeConservation(before,inventory(reopened,view),nil))
 })
}
