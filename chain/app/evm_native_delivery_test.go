//go:build inpinity_evm_candidate

package app

import (
 "encoding/binary"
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
)

func candidateDeliveryInventory(a *App,ctx sdk.Context)monetary.EVMNativeSnapshot{
 out:=monetary.EVMNativeSnapshot{Supply:a.BankKeeper.GetSupply(ctx,lock.NativeDenom).Amount.String(),Balances:map[string]string{}}
 a.BankKeeper.IterateAllBalances(ctx,func(addr sdk.AccAddress,coin sdk.Coin)bool{
  if coin.Denom==lock.NativeDenom&&coin.Amount.IsPositive(){out.Balances[hex.EncodeToString(addr)]=coin.Amount.String()}
  return false
 })
 return out
}

// Review-only outer guard: actual Citizen principal liabilities and known
// protected bank accounts must not change during the bounded EVM operation.
// The canonical fee collector is the only permitted exception, and its
// exact transfer is already reconciled by the inner settlement adapter.
// Not a universal keeper restriction: unknown dynamic custody and other
// module obligations are not proved by these fixture observations.
func deliverCandidateEVM(a *App,k escrow.Keeper,key *storetypes.KVStoreKey,ctx sdk.Context,relay sdk.AccAddress,encoded string)error{
 if ctx.ChainID()!=restoreChain||ctx.ExecMode()!=sdk.ExecModeFinalize||len(encoded)==0||len(encoded)>8192||evmFixtureProtection(a,ctx,relay)!=""{return fmt.Errorf("candidate delivery scope")}
 raw,e:=hex.DecodeString(encoded);if e!=nil||hex.EncodeToString(raw)!=encoded{return fmt.Errorf("candidate canonical envelope")}
 var tx ethtypes.Transaction
 if e=tx.UnmarshalBinary(raw);e!=nil{return e}
 id:=big.NewInt(nativeEVMCandidateChainID)
 if tx.Type()!=ethtypes.DynamicFeeTxType||tx.ChainId().Cmp(id)!=0{return fmt.Errorf("candidate chain or type")}
 recovered,e:=ethtypes.Sender(ethtypes.LatestSignerForChainID(id),&tx);if e!=nil{return e}
 sender:=sdk.AccAddress(recovered.Bytes())
 if sender.Equals(relay){return fmt.Errorf("candidate relayer must be separate")}
 cache,write:=ctx.CacheContext()
 before:=candidateDeliveryInventory(a,cache)
 claims,e:=k.ReviewNativeLiabilities(cache,nil);if e!=nil{return e}
 if e=monetary.ReviewNativeCustodyCoverage(before,claims);e!=nil{return e}
 gasBefore,e:=readCandidateBlockGas(cache,key);if e!=nil{return e}
 if tx.To()==nil{
  if _,e=deployCandidateContract(a,cache,key,raw,sender);e!=nil{return e}
 }else{
  if _,_,e=executeEVMCandidate(a,cache,raw,sender,nil,key);e!=nil{return e}
 }
 gasAfter,e:=readCandidateBlockGas(cache,key);if e!=nil{return e}
 if gasAfter.Used<=gasBefore.Used||gasAfter.Used-gasBefore.Used>tx.Gas(){return fmt.Errorf("candidate delivered gas delta")}
 after:=candidateDeliveryInventory(a,cache)
 nextClaims,e:=k.ReviewNativeLiabilities(cache,nil);if e!=nil{return e}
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
 // Charge the measured EVM gas additionally to SDK message gas. The SDK
 // outer ante sequence may advance even for a rejected inner transaction.
 ctx.GasMeter().ConsumeGas(gasAfter.Used-gasBefore.Used,"fixture measured EVM gas")
 write();return nil
}

// Independent deterministic ABCI application replay, not four networked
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
 type instance struct{a *App;k escrow.Keeper;key *storetypes.KVStoreKey}
 var apps []instance
 var genesisRaw []byte
 for i:=0;i<2;i++{
  db:=dbm.NewMemDB();t.Cleanup(func(){require.NoError(t,db.Close())})
  key:=storetypes.NewKVStoreKey("evm_contract_candidate_fixture")
  citizen:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(citizen,key)})
  k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,restoreChain);require.NoError(t,e)
  fixtureServer{deposits:k}.registerWithEVM(a,nil,nil,nil,nil,func(c sdk.Context,r sdk.AccAddress,raw string)error{return deliverCandidateEVM(a,k,key,c,r,raw)})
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
  apps=append(apps,instance{a,k,key})
 }
 require.Equal(t,apps[0].a.LastCommitID(),apps[1].a.LastCommitID())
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
  if i==0{appHash=res.AppHash;results=res.TxResults;observed=bank;observedGas=gas}else{
   require.Equal(t,appHash,res.AppHash)
   require.Equal(t,observed,bank);require.Equal(t,observedGas,gas)
   for j,r:=range res.TxResults{require.Equal(t,results[j].Code,r.Code);require.Equal(t,results[j].GasUsed,r.GasUsed);require.Equal(t,results[j].GasWanted,r.GasWanted)}
  }
 }
}
