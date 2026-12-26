//go:build inpinity_evm_candidate

package app

import(
 "encoding/hex"
 "fmt"
 "testing"

 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
)

// Same message cache as the existing signed EVM execution. Receipt
// admission is after all keeper/BankKeeper checks. A later SDK message
// failure discards receipt, bank movement and replay head together.
// Never mounted by the daemon or exposed as a new transaction service.
func stageNativeEVMReplay(ctx sdk.Context,receiptKey,replayKey *storetypes.KVStoreKey,genesis,encoded string)error{
 raw,err:=hex.DecodeString(encoded);if err!=nil{return err}
 var tx ethtypes.Transaction
 if err=tx.UnmarshalBinary(raw);err!=nil{return err}
 receipt:=ctx.KVStore(receiptKey).Get(candidateReceiptKey(tx.Hash()))
 r,err:=monetary.DecodeEVMReceipt(receipt);if err!=nil{return err}
 if r.Height!=ctx.BlockHeight()||r.TxHash!=hex.EncodeToString(tx.Hash().Bytes()){return fmt.Errorf("EVM replay receipt identity")}
 record,err:=replay.EVMReceiptRecord(ctx.ChainID(),genesis,receipt);if err!=nil{return err}
 kv:=ctx.KVStore(replayKey)
 if kv.Get(replay.CompactRootProofKey())==nil{
  empty,err:=candidateStoreEmpty(ctx,replayKey);if err!=nil{return err}
  if !empty{return fmt.Errorf("partial EVM replay store")}
  if err=replay.InitCompactStore(kv);err!=nil{return err}
 }
 root,count,err:=replay.CompactStoreRoot(kv);if err!=nil{return err}
 _,_,_,err=replay.StageCompactInsertBounded(kv,root,count,record,replay.CompactStructuralLimit())
 return err
}
func verifyNativeEVMReplayRoster(t *testing.T,ctx sdk.Context,key *storetypes.KVStoreKey,records []replay.Record){
 t.Helper()
 archive,err:=replay.BuildCompactArchive(records);require.NoError(t,err)
 kv:=ctx.KVStore(key)
 root,count,err:=replay.CompactStoreRoot(kv);require.NoError(t,err)
 require.Equal(t,archive.Root(),root);require.EqualValues(t,len(records),count)
 visit:=func(f func([]byte,[]byte)error)error{
  it:=kv.Iterator(nil,nil);defer it.Close()
  for ;it.Valid();it.Next(){if err:=f(it.Key(),it.Value());err!=nil{return err}}
  return nil
 }
 require.NoError(t,replay.ReviewCompactStore(kv,root,records,visit))
 for _,r:=range records{p,err:=replay.CompactStoreProof(kv,root,r);require.NoError(t,err);require.True(t,replay.Verify(root,r,p))}
}
