//go:build inpinity_evm_candidate

package app

import (
 "encoding/binary"
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/big"
 "math/rand"
 "reflect"
 "sort"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmtcrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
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
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/liquidityproof"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

func candidateDeliveryInventory(a *App,ctx sdk.Context)monetary.EVMNativeSnapshot{
 out:=monetary.EVMNativeSnapshot{Supply:a.BankKeeper.GetSupply(ctx,lock.NativeDenom).Amount.String(),Balances:map[string]string{}}
 a.BankKeeper.IterateAllBalances(ctx,func(addr sdk.AccAddress,coin sdk.Coin)bool{
  if coin.Denom==lock.NativeDenom&&coin.Amount.IsPositive(){out.Balances[hex.EncodeToString(addr)]=coin.Amount.String()}
  return false
 })
 return out
}

// Bounded inventory for signed fixture execution, counting every coin
// row including non-native denoms. No partial observation is accepted.
// Large production state requires indexed/incremental reconciliation.
const candidateMaxBankRows=monetary.EVMReviewMaxBankRows
func candidateDeliveryInventoryBounded(a *App,ctx sdk.Context)(monetary.EVMNativeSnapshot,error){
 return candidateDeliveryInventoryWithLimit(a,ctx,candidateMaxBankRows)
}
func candidateDeliveryInventoryWithLimit(a *App,ctx sdk.Context,maxRows int)(monetary.EVMNativeSnapshot,error){
 if maxRows<1||maxRows>candidateMaxBankRows{return monetary.EVMNativeSnapshot{},fmt.Errorf("candidate bank inventory limit")}
 out:=monetary.EVMNativeSnapshot{Supply:a.BankKeeper.GetSupply(ctx,lock.NativeDenom).Amount.String(),Balances:map[string]string{}}
 rows:=0
 a.BankKeeper.IterateAllBalances(ctx,func(addr sdk.AccAddress,coin sdk.Coin)bool{
  rows++
  if rows>maxRows{return true}
  if coin.Denom==lock.NativeDenom&&coin.Amount.IsPositive(){out.Balances[hex.EncodeToString(addr)]=coin.Amount.String()}
  return false
 })
 if rows>maxRows{return monetary.EVMNativeSnapshot{},fmt.Errorf("candidate bank inventory row budget")}
 return out,nil
}

func candidateCheckStoreBudget(ctx sdk.Context,key *storetypes.KVStoreKey)(err error){
 it:=ctx.KVStore(key).Iterator(nil,nil)
 defer func(){if e:=it.Close();err==nil&&e!=nil{err=e}}()
 var b monetary.EVMReviewStoreBudget
 for ;it.Valid();it.Next(){
  if e:=it.Error();e!=nil{return e}
  if e:=b.Observe(uint64(len(it.Key())),uint64(len(it.Value())));e!=nil{return e}
 }
 return nil
}

// Review-only outer guard: actual Citizen principal liabilities and known
// protected bank accounts must not change during the bounded EVM operation.
// The canonical fee collector is the only permitted exception, and its
// exact transfer is already reconciled by the inner settlement adapter.
// Not a universal keeper restriction: unknown dynamic custody and other
// module obligations are not proved by these fixture observations.
// The message router receives only this narrowly scoped execution callback;
// no raw BankKeeper/AuthKeeper capability is exported to its caller.
// This is still a fixture binding, not a production keeper DI firewall.
func bindCandidateDelivery(a *App,k escrow.Keeper,key *storetypes.KVStoreKey)(fixtureEVMHandler,error){
 if a==nil||a.nativeRelease!=nil||key==nil||key.Name()!="evm_contract_candidate_fixture"||k.Key==nil||k.Key.Name()!=escrow.NativeFixtureStore{return nil,fmt.Errorf("candidate registration scope")}
 return func(ctx sdk.Context,relay sdk.AccAddress,raw string)error{return deliverCandidateEVM(a,k,key,ctx,relay,raw)},nil
}

func deliverCandidateEVM(a *App,k escrow.Keeper,key *storetypes.KVStoreKey,ctx sdk.Context,relay sdk.AccAddress,encoded string)error{
 if a==nil||a.nativeRelease!=nil{return fmt.Errorf("ordinary candidate scope")}
 return deliverCandidateEVMProfile(a,k,key,ctx,relay,encoded)
}

func deliverCandidateEVMProfile(a *App,k escrow.Keeper,key *storetypes.KVStoreKey,ctx sdk.Context,relay sdk.AccAddress,encoded string)error{
 if !evmFixtureChain(a,ctx)||ctx.ExecMode()!=sdk.ExecModeFinalize||len(encoded)==0||len(encoded)>8192||evmFixtureProtection(a,ctx,relay)!=""{return fmt.Errorf("candidate delivery scope")}
 raw,e:=hex.DecodeString(encoded);if e!=nil||hex.EncodeToString(raw)!=encoded{return fmt.Errorf("candidate canonical envelope")}
 var tx ethtypes.Transaction
 if e=tx.UnmarshalBinary(raw);e!=nil{return e}
 id:=big.NewInt(nativeEVMCandidateChainID)
 if tx.Type()!=ethtypes.DynamicFeeTxType||tx.ChainId().Cmp(id)!=0{return fmt.Errorf("candidate chain or type")}
 recovered,e:=ethtypes.Sender(ethtypes.LatestSignerForChainID(id),&tx);if e!=nil{return e}
 sender:=sdk.AccAddress(recovered.Bytes())
 if sender.Equals(relay){return fmt.Errorf("candidate relayer must be separate")}
 if e=monetary.ReviewEVMRuntimeAdmission(uint64(len(ctx.TxBytes())),uint64(len(raw)),tx.Gas(),uint64(ctx.GasMeter().GasRemaining()));e!=nil{return e}
 cache,write:=ctx.CacheContext()
 if e=candidateCheckStoreBudget(cache,key);e!=nil{return e}
 before,e:=candidateDeliveryInventoryBounded(a,cache);if e!=nil{return e}
 claims,e:=k.ReviewNativeLiabilities(cache,nil);if e!=nil{return e}
 if len(claims)>monetary.EVMReviewMaxClaimRows{return fmt.Errorf("EVM review claim budget")}
 if e=monetary.ReviewNativeCustodyCoverage(before,claims);e!=nil{return e}
 gasBefore,e:=readCandidateBlockGas(cache,key);if e!=nil{return e}
 if e=gasBefore.AdmitCombined(cache.BlockHeight(),tx.Gas(),cache.GasMeter().GasRemaining());e!=nil{return e}
 receiptKey:=candidateReceiptKey(tx.Hash())
 if cache.KVStore(key).Has(receiptKey){return fmt.Errorf("candidate receipt replay")}
 base,e:=candidateStoredBaseFee(cache,key);if e!=nil{return e}
 envelope:=sha256.Sum256(ctx.TxBytes())
 if len(ctx.TxBytes())==0{return fmt.Errorf("missing candidate envelope")}
 r:=monetary.EVMReceiptReview{ChainID:ctx.ChainID(),Height:ctx.BlockHeight(),TxIndex:ctx.TxIndex(),TxHash:hex.EncodeToString(tx.Hash().Bytes()),EnvelopeHash:hex.EncodeToString(envelope[:]),Sender:hex.EncodeToString(sender),Relayer:hex.EncodeToString(relay),Nonce:tx.Nonce(),Kind:"create",Status:"success",GasLimit:tx.Gas(),FeeCap:tx.GasFeeCap().String(),TipCap:tx.GasTipCap().String(),BasePrice:base}
 var addr common.Address
 var previous common.Hash
 if tx.To()==nil{
  addr,e=deployCandidateContract(a,cache,key,raw,sender);if e!=nil{return e}
 }else{
  addr=*tx.To();r.Kind="call"
  // Preserve authentication before accessing the stored code.
  if _,e=authenticateEVMCandidate(a,cache,raw,sender);e!=nil{return e}
  if _,previous,e=readCandidateContract(cache,key,addr);e!=nil{return e}
  reverted,_,err:=executeEVMCandidateRead(a,cache,raw,sender,nil,&k,key);if err!=nil{return err}
  if reverted{r.Status="reverted"}
 }
 code,slot,e:=readCandidateContract(cache,key,addr);if e!=nil{return e}
 // The existing receipt schema describes one slot only. Never expose a
 // two-slot deployment/call under an incomplete signed receipt.
 if candidateMultiCode(code){return fmt.Errorf("candidate receipt requires single-slot code")}
 r.Contract=hex.EncodeToString(addr.Bytes());r.CodeHash=hex.EncodeToString(crypto.Keccak256(code))
 r.SlotBefore=hex.EncodeToString(previous.Bytes());r.SlotAfter=hex.EncodeToString(slot.Bytes())
 gasAfter,e:=readCandidateBlockGas(cache,key);if e!=nil{return e}
 if gasAfter.Used<=gasBefore.Used||gasAfter.Used-gasBefore.Used>tx.Gas(){return fmt.Errorf("candidate delivered gas delta")}
 after,e:=candidateDeliveryInventoryBounded(a,cache);if e!=nil{return e}
 nextClaims,e:=k.ReviewNativeLiabilities(cache,nil);if e!=nil{return e}
 if len(nextClaims)>monetary.EVMReviewMaxClaimRows{return fmt.Errorf("EVM review claim budget")}
 if !reflect.DeepEqual(claims,nextClaims)||before.Supply!=after.Supply{return fmt.Errorf("candidate liability or supply changed")}
 if e=monetary.ReviewNativeCustodyCoverage(after,nextClaims);e!=nil{return e}
 fee:=hex.EncodeToString(authtypes.NewModuleAddress(authtypes.FeeCollectorName))
 check:=func(id string)error{
  addr,e:=hex.DecodeString(id);if e!=nil{return e}
  if id!=fee&&evmFixtureProtection(a,cache,sdk.AccAddress(addr))!=""&&before.Balances[id]!=after.Balances[id]{return fmt.Errorf("candidate protected balance changed")}
  return nil
 }
 ids:=make([]string,0,len(before.Balances)+len(after.Balances))
 for id:=range before.Balances{ids=append(ids,id)}
 for id:=range after.Balances{if _,ok:=before.Balances[id];!ok{ids=append(ids,id)}}
 sort.Strings(ids)
 for _,id:=range ids{if e=check(id);e!=nil{return e}}
 r.GasUsed=gasAfter.Used-gasBefore.Used
 q,e:=monetary.ReviewEVMDynamicFee(r.GasLimit,r.GasUsed,r.FeeCap,r.TipCap,r.BasePrice);if e!=nil{return e}
 r.Fee=q.Charged
 get:=func(m map[string]string)*big.Int{n,ok:=new(big.Int).SetString(m[fee],10);if !ok{return new(big.Int)};return n}
 if new(big.Int).Sub(get(after.Balances),get(before.Balances)).String()!=r.Fee{return fmt.Errorf("candidate receipt fee reconciliation")}
 receipt,e:=monetary.CanonicalEVMReceipt(r);if e!=nil{return e}
 cache.KVStore(key).Set(receiptKey,receipt)
 if e=candidateCheckStoreBudget(cache,key);e!=nil{return e}
 cache.EventManager().EmitEvent(sdk.NewEvent("evm_candidate_receipt",sdk.NewAttribute("tx_hash",r.TxHash),sdk.NewAttribute("status",r.Status),sdk.NewAttribute("gas_used",fmt.Sprint(r.GasUsed))))
 // Charge the measured EVM gas additionally to SDK message gas. The SDK
 // outer ante sequence may advance even for a rejected inner transaction.
 if gasAfter.Used-gasBefore.Used>ctx.GasMeter().GasRemaining(){return fmt.Errorf("EVM SDK gas settlement budget")}
 ctx.GasMeter().ConsumeGas(gasAfter.Used-gasBefore.Used,"fixture measured EVM gas")
 write();return nil
}

// Independent deterministic four-application ABCI replay, not four networked
// validators or a public Ethereum transaction decoder/RPC. The same
// signed SDK envelopes carry the same separately signed Ethereum bytes.
func TestNativeEVMConsensusDeliveryCandidate(t *testing.T){
 relayKey:=secp256k1.GenPrivKey()
 relay:=sdk.AccAddress(relayKey.PubKey().Address())
 secret,e:=crypto.GenerateKey();require.NoError(t,e)
 eth:=crypto.PubkeyToAddress(secret.PublicKey)
 sender:=sdk.AccAddress(eth.Bytes());require.NotEqual(t,relay,sender)
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,e:=cfg.ValidatorSet();require.NoError(t,e)
 at:=time.Unix(1700000000,0).UTC()
 principal:=escrow.NativeDeposit()
 type instance struct{a *App;k escrow.Keeper;key *storetypes.KVStoreKey;db dbm.DB}
 var apps []instance
 var genesisRaw []byte
 for i:=0;i<4;i++{
  db:=dbm.NewMemDB();t.Cleanup(func(){require.NoError(t,db.Close())})
  key:=storetypes.NewKVStoreKey("evm_contract_candidate_fixture")
  citizen:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(citizen,key)})
  k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,restoreChain);require.NoError(t,e)
  _,e=bindCandidateDelivery(a,k,storetypes.NewKVStoreKey("wrong"));require.Error(t,e)
  handler,e:=bindCandidateDelivery(a,k,key);require.NoError(t,e)
  fixtureServer{deposits:k}.registerWithEVM(a,nil,nil,nil,nil,handler)
  if i==0{
   state,e:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
    []authtypes.GenesisAccount{authtypes.NewBaseAccount(relay,relayKey.PubKey(),0,0),authtypes.NewBaseAccount(sender,nil,1,0)},
    banktypes.Balance{Address:relay.String(),Coins:sdk.NewCoins(sdk.NewCoin(lock.NativeDenom,principal.Amount.MulRaw(2)))},
    banktypes.Balance{Address:sender.String(),Coins:sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,10000000))})
   require.NoError(t,e)
   g,_:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(g)
   genesisRaw,e=json.Marshal(state);require.NoError(t,e)
  }
  params:=*simtestutil.DefaultConsensusParams
  _,e=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:at,AppStateBytes:genesisRaw,ConsensusParams:&params});require.NoError(t,e)
  _,e=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:1,Time:at,NextValidatorsHash:vals.Hash()});require.NoError(t,e)
  _,e=a.Commit();require.NoError(t,e)
  ctx:=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:2,Time:at.Add(time.Second)})
  require.NoError(t,k.InitNativeFixture(ctx))
  a.BankKeeper.AppendSendRestriction(k.Observe)
  parent:=binary.BigEndian.AppendUint64(nil,1)
  for _,n:=range []uint64{1,100,200}{parent=binary.BigEndian.AppendUint64(parent,n)}
  ctx.KVStore(key).Set([]byte{0},parent)
  writeCandidateBlockGas(ctx,key,monetary.EVMBlockGas{Height:2,Limit:1000000})
  apps=append(apps,instance{a,k,key,db})
 }
 for _,node:=range apps[1:]{require.Equal(t,apps[0].a.LastCommitID(),node.a.LastCommitID())}
 first:=apps[0].a
 start:=first.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:1,Time:at})
 initial:=candidateDeliveryInventory(first,start)
 sdkAccount:=first.AuthKeeper.GetAccount(start,relay)
 nonce:=first.AuthKeeper.GetAccount(start,sender).GetSequence()
 sign:=func(to *common.Address,data []byte,n uint64)sdk.Msg{
  id:=big.NewInt(nativeEVMCandidateChainID)
  tx:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:n,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(5),Gas:150000,To:to,Data:data})
  signed,e:=ethtypes.SignTx(tx,ethtypes.LatestSignerForChainID(id),secret);require.NoError(t,e)
  raw,e:=signed.MarshalBinary();require.NoError(t,e)
  return &MsgEVMDeliveryFixture{Owner:relay.String(),Raw:hex.EncodeToString(raw)}
 }
 addr:=crypto.CreateAddress(eth,nonce)
 reverting:=crypto.CreateAddress(eth,nonce+2)
 protected:=common.BytesToAddress(liquidityproof.LPCustodyAddress())
 feeAddress:=common.BytesToAddress(authtypes.NewModuleAddress(authtypes.FeeCollectorName))
 create:=sign(nil,candidateInit(candidateRuntime(false)),nonce)
 msgs:=[]sdk.Msg{
  &MsgLockNativeCitizen{Owner:relay.String()},
  create,
  sign(&addr,nil,nonce+1),
  banktypes.NewMsgSend(relay,sender,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,1))),
  create, // inner replay; SDK outer envelope has fresh nonce
  sign(&protected,nil,nonce+2),
  sign(&feeAddress,nil,nonce+2),
  sign(nil,candidateInit(candidateRuntime(true)),nonce+2),
  sign(&reverting,nil,nonce+3),
 }
 txs:=make([][]byte,len(msgs))
 for i,msg:=range msgs{
  signed,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)),first.TxConfig(),[]sdk.Msg{msg},nil,8000000,restoreChain,[]uint64{sdkAccount.GetAccountNumber()},[]uint64{sdkAccount.GetSequence()+uint64(i)},relayKey)
  require.NoError(t,e)
  txs[i],e=first.TxConfig().TxEncoder()(signed);require.NoError(t,e)
 }
 var appHash []byte
 var results []*abci.ExecTxResult
 var observed monetary.EVMNativeSnapshot
 var observedGas monetary.EVMBlockGas
 for i,node:=range apps{
  res,e:=node.a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:2,Time:at.Add(time.Second),NextValidatorsHash:vals.Hash(),Txs:txs})
  require.NoError(t,e);require.Len(t,res.TxResults,len(msgs))
  for j,r:=range res.TxResults{
   if j>=4&&j<=6{require.NotZero(t,r.Code,"rejected inner transaction %d",j)}else{require.Zero(t,r.Code,r.Log)}
  }
  _,e=node.a.Commit();require.NoError(t,e);require.Equal(t,res.AppHash,node.a.LastCommitID().Hash)
  ctx:=node.a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:2,Time:at.Add(time.Second)})
  _,slot,e:=readCandidateContract(ctx,node.key,addr);require.NoError(t,e);require.Equal(t,common.BytesToHash([]byte{42}),slot)
  _,slot,e=readCandidateContract(ctx,node.key,reverting);require.NoError(t,e);require.Equal(t,common.Hash{},slot)
  require.Equal(t,nonce+4,node.a.AuthKeeper.GetAccount(ctx,sender).GetSequence())
  require.Equal(t,principal,node.a.BankKeeper.GetBalance(ctx,escrow.NativeVault(relay),lock.NativeDenom))
  claims,e:=node.k.ReviewNativeLiabilities(ctx,nil);require.NoError(t,e);require.Len(t,claims,1)
  bank:=candidateDeliveryInventory(node.a,ctx)
  require.Equal(t,initial.Supply,bank.Supply)
  require.NoError(t,monetary.ReviewNativeCustodyCoverage(bank,claims))
  gas,e:=readCandidateBlockGas(ctx,node.key);require.NoError(t,e);require.Greater(t,gas.Used,uint64(0))
  require.Equal(t,initial.Balances[hex.EncodeToString(liquidityproof.LPCustodyAddress())],bank.Balances[hex.EncodeToString(liquidityproof.LPCustodyAddress())])
  // The only native changes over the entire mixed SDK/EVM block are
  // principal, ordinary SDK payment and measured EVM fees at base+tip=3.
  charged:=new(big.Int).Mul(new(big.Int).SetUint64(gas.Used),big.NewInt(3)).String()
  require.NoError(t,monetary.ReviewEVMNativeConservation(initial,bank,[]monetary.EVMNativeTransfer{
   {From:hex.EncodeToString(relay),To:hex.EncodeToString(escrow.NativeVault(relay)),Amount:principal.Amount.String()},
   {From:hex.EncodeToString(relay),To:hex.EncodeToString(sender),Amount:"1"},
   {From:hex.EncodeToString(sender),To:hex.EncodeToString(authtypes.NewModuleAddress(authtypes.FeeCollectorName)),Amount:charged},
  }))
  // Receipts are committed at the same root as bank and storage.
  var receiptGas uint64
  for _,j:=range []int{1,2,7,8}{
   raw,e:=hex.DecodeString(msgs[j].(*MsgEVMDeliveryFixture).Raw);require.NoError(t,e)
   var inner ethtypes.Transaction;require.NoError(t,inner.UnmarshalBinary(raw))
   r:=checkCandidateReceiptMembership(t,node.a,node.key,inner.Hash(),2)
   require.Equal(t,j,r.TxIndex);require.Equal(t,uint64(nonce)+uint64(map[int]int{1:0,2:1,7:2,8:3}[j]),r.Nonce)
   digest:=sha256.Sum256(txs[j]);require.Equal(t,hex.EncodeToString(digest[:]),r.EnvelopeHash)
   if j==8{require.Equal(t,"reverted",r.Status)}else{require.Equal(t,"success",r.Status)}
   receiptGas+=r.GasUsed
   if j==2||j==8{
    contract:=common.HexToAddress(r.Contract)
    value:=checkCandidateStoreMembership(t,node.a,node.key,candidateContractKey(2,contract),2)
    require.Equal(t,r.SlotAfter,hex.EncodeToString(value))
    record:=checkCandidateStoreMembership(t,node.a,node.key,candidateContractKey(1,contract),2)
    require.GreaterOrEqual(t,len(record),33);require.Equal(t,r.CodeHash,hex.EncodeToString(record[:32]))
    require.Equal(t,record[:32],crypto.Keccak256(record[32:]))
   }
  }
  require.Equal(t,gas.Used,receiptGas)
  for _,j:=range []int{5,6}{
   raw,e:=hex.DecodeString(msgs[j].(*MsgEVMDeliveryFixture).Raw);require.NoError(t,e)
   var inner ethtypes.Transaction;require.NoError(t,inner.UnmarshalBinary(raw))
   require.False(t,ctx.KVStore(node.key).Has(candidateReceiptKey(inner.Hash())))
  }
  if i==0{appHash=res.AppHash;results=res.TxResults;observed=bank;observedGas=gas}else{
   require.Equal(t,appHash,res.AppHash)
   require.Equal(t,observed,bank);require.Equal(t,observedGas,gas)
   for j,r:=range res.TxResults{require.Equal(t,results[j].Code,r.Code);require.Equal(t,results[j].GasUsed,r.GasUsed);require.Equal(t,results[j].GasWanted,r.GasWanted)}
  }
  if i==3{
   // Reopen a copy of the fourth committed application image, not a
   // network state sync. The same receipt must still have membership.
   image:=recoveryImage(t,node.db)
   restored,e:=restoreImage(image,sha256.Sum256(image));require.NoError(t,e);defer restored.Close()
   restoredKey:=storetypes.NewKVStoreKey("evm_contract_candidate_fixture")
   citizen:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
   reopened:=New(log.NewNopLogger(),restored,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(citizen,restoredKey)})
   require.Equal(t,node.a.LastCommitID(),reopened.LastCommitID())
   var inner ethtypes.Transaction
   raw,e:=hex.DecodeString(msgs[8].(*MsgEVMDeliveryFixture).Raw);require.NoError(t,e);require.NoError(t,inner.UnmarshalBinary(raw))
   receipt:=checkCandidateReceiptMembership(t,reopened,restoredKey,inner.Hash(),2)
   require.Equal(t,"reverted",receipt.Status)
   view:=reopened.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:2,Time:at.Add(time.Second)})
   require.NoError(t,monetary.ReviewEVMNativeConservation(bank,candidateDeliveryInventory(reopened,view),nil))
  }
 }
}

func candidateReceiptKey(hash common.Hash)[]byte{return append([]byte{4},hash.Bytes()...)}

// Local membership only: the caller independently authenticates the
// committed AppHash. This is not a signed-header or freshness verifier.
func verifyCandidateStoreMembership(root []byte,store string,key,value []byte,ops *cmtcrypto.ProofOps)error{
 return money.VerifyEVMFixtureMembership(root,store,key,value,ops)
}

func checkCandidateStoreMembership(t *testing.T,a *App,store *storetypes.KVStoreKey,key []byte,height int64)[]byte{
 t.Helper()
 r,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+store.Name()+"/key",Data:key,Height:height,Prove:true})
 require.NoError(t,e);require.Zero(t,r.Code,r.Log);require.Equal(t,height,r.Height);require.Equal(t,key,r.Key)
 root:=a.LastCommitID().Hash
 require.NoError(t,verifyCandidateStoreMembership(root,store.Name(),key,r.Value,r.ProofOps))
 altered:=bytes.Clone(r.Value);altered[0]^=1
 require.Error(t,verifyCandidateStoreMembership(root,store.Name(),key,altered,r.ProofOps))
 wrong:=bytes.Clone(root);wrong[0]^=1
 require.Error(t,verifyCandidateStoreMembership(wrong,store.Name(),key,r.Value,r.ProofOps))
 return r.Value
}

func checkCandidateReceiptMembership(t *testing.T,a *App,key *storetypes.KVStoreKey,hash common.Hash,height int64)monetary.EVMReceiptReview{
 t.Helper()
 raw:=checkCandidateStoreMembership(t,a,key,candidateReceiptKey(hash),height)
 r,e:=monetary.DecodeEVMReceipt(raw);require.NoError(t,e)
 require.Equal(t,restoreChain,r.ChainID);require.Equal(t,height,r.Height)
 require.Equal(t,hex.EncodeToString(hash.Bytes()),r.TxHash)
 return r
}
