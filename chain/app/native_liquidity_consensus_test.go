//go:build native_liquidity_consensus_review

package app

// Private disposable SDK/Comet rehearsal. The ordinary SDK profile supplies
// synthetic assets. No changes to native Genesis, production app wiring,
// Msg registry, or uinpi issuance. The post handler is a TEST ONLY bridge.
import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/big"
 "math/rand"
 "os"
 "sort"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtcfg "github.com/cometbft/cometbft/config"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 cmtlog "github.com/cometbft/cometbft/libs/log"
 cmtnode "github.com/cometbft/cometbft/node"
 "github.com/cometbft/cometbft/p2p"
 "github.com/cometbft/cometbft/privval"
 "github.com/cometbft/cometbft/proxy"
 cmtlocal "github.com/cometbft/cometbft/rpc/client/local"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/cosmos/cosmos-sdk/server"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/liquidityproof"
)

const liquidityConsensusNetwork="inpinity-liquidity-consensus-review"

type liquiditySDKLink struct{
 Network,TxSHA256,OrderID,Owner string
 Height int64
 Index int
}

// The signed SDK MsgSend pays the exact input to an address derived from
// the detached order hash. That binds the SDK signature to all signed order
// terms without a custom Msg. The escrow is refunded inside the SAME SDK
// transaction cache, then the existing exact bank settlement consumes it.
// This private test bridge is not a production escrow or public router.
func liquidityFixturePost(k nativeFixtureLedger,owner sdk.AccAddress,p monetary.LiquidityBudgetPolicy,
 order monetary.LiquidityOrder,sig,orderID string)sdk.PostHandler{
 escrow:=nativeFixtureAddress("liquidity-order/"+orderID)
 return func(ctx sdk.Context,tx sdk.Tx,simulate,success bool)(sdk.Context,error){
  if simulate||!success||ctx.ExecMode()!=sdk.ExecModeFinalize{return ctx,nil}
  msgs:=tx.GetMsgs()
  touches:=false
  for _,m:=range msgs{if send,ok:=m.(*banktypes.MsgSend);ok&&send.ToAddress==escrow.String(){touches=true}}
  if !touches{return ctx,nil}
  reject:=func()(sdk.Context,error){return ctx,fmt.Errorf("invalid signed liquidity fixture payment")}
  if len(msgs)!=1||ctx.ChainID()!=order.Identity.ChainID||ctx.BlockHeight()<2||ctx.TxIndex()<0||len(ctx.TxBytes())==0{return reject()}
  send,ok:=msgs[0].(*banktypes.MsgSend)
  if !ok||send.FromAddress!=owner.String()||send.ToAddress!=escrow.String()||
   !send.Amount.Equal(reviewCoin(reviewQuoteDenom,reviewAmount(order.Input))){return reject()}
  signed,ok:=tx.(authsigning.SigVerifiableTx);if !ok{return reject()}
  signers,err:=signed.GetSigners()
  if err!=nil||len(signers)!=1||!bytes.Equal(signers[0],owner){return reject()}
  if reviewBalance(ctx,k,escrow,reviewQuoteDenom).String()!=order.Input{return reject()}
  cache,write:=ctx.CacheContext()
  if err=k.Bank.SendCoins(cache,escrow,owner,send.Amount);err!=nil{return ctx,err}
  result,err:=executeSignedFixtureBuy(cache,k,owner,p,order,sig,true,false)
  if err!=nil{return ctx,err}
  if result.Rate==0||!reviewBalance(cache,k,escrow,reviewQuoteDenom).IsZero(){return reject()}
  var lp liquidityproof.Record
  if err=nativeFixtureRead(cache,k.Key,[]byte(liquidityproof.LPKey),&lp);err!=nil{return ctx,err}
  lp.Identity.StateHeight=ctx.BlockHeight()
  if err=nativeFixtureWrite(cache,k.Key,[]byte(liquidityproof.LPKey),lp);err!=nil{return ctx,err}
  link:=liquiditySDKLink{Network:ctx.ChainID(),TxSHA256:reviewSHA(ctx.TxBytes()),OrderID:orderID,
   Owner:hex.EncodeToString(owner),Height:ctx.BlockHeight(),Index:ctx.TxIndex()}
  if err=nativeFixtureWrite(cache,k.Key,[]byte("liquidity/order-sdk-tx/"+orderID),link);err!=nil{return ctx,err}
  write();return ctx,nil
 }
}

func fixtureLiquidityRisk(t *testing.T,id liquidityproof.Identity,pool monetary.LiquidityPoolSnapshot) (
 monetary.LiquidityRiskReview,monetary.LiquidityObservationRoster,map[string]ed25519.PrivateKey,string){
 t.Helper()
 keys:=map[string]ed25519.PrivateKey{}
 roster:=monetary.LiquidityObservationRoster{Threshold:2}
 for i:=byte(1);i<=3;i++{
  key:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{i},32))
  pub:=hex.EncodeToString(key.Public().(ed25519.PublicKey))
  keys[pub]=key;roster.Keys=append(roster.Keys,pub)
 }
 sort.Strings(roster.Keys)
 rosterPin,err:=monetary.LiquidityRosterPin(roster);require.NoError(t,err)
 pin,err:=monetary.LiquiditySnapshotPin(pool);require.NoError(t,err)
 risk:=monetary.LiquidityRiskReview{}
 // Explicit model-only historical warmup. Real consensus proof is tested
 // for the next observation below, not falsely attributed to these windows.
 for end:=uint64(100);end<id.Ordinal;end+=100{
  c:=monetary.LiquidityObservationContext{ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:id.PolicyHash,
   PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,SnapshotHash:pin,RosterHash:rosterPin,EndOrdinal:end}
  o:=monetary.LiquidityObservation{Context:c,EvidenceHash:pin,QuoteReserve:pool.QuoteReserve,TradeNotional:"1000000000",ActivityOK:true,OwnershipOK:true}
  risk,err=risk.Admit(o,signLiquidityFixtureObservation(t,o,roster,keys),roster,rosterPin,c,pool);require.NoError(t,err)
 }
 return risk,roster,keys,rosterPin
}
func signLiquidityFixtureObservation(t *testing.T,o monetary.LiquidityObservation,roster monetary.LiquidityObservationRoster,
 keys map[string]ed25519.PrivateKey)[]monetary.LiquidityObservationSignature{
 t.Helper()
 raw,err:=json.Marshal(o);require.NoError(t,err)
 raw=append([]byte("inpinity.liquidity.observation.review.v1\x00"),raw...)
 var sigs []monetary.LiquidityObservationSignature
 for _,pub:=range roster.Keys[:roster.Threshold]{
  sigs=append(sigs,monetary.LiquidityObservationSignature{PublicKey:pub,Signature:hex.EncodeToString(ed25519.Sign(keys[pub],raw))})
 }
 return sigs
}
func fixtureLiquidityHash(t *testing.T,domain string,v any)string{
 t.Helper();raw,err:=json.Marshal(v);require.NoError(t,err)
 return reviewSHA(append([]byte(domain+"\x00"),raw...))
}

// CometBFT hash methods return either HexBytes or []byte. Compare the
// canonical 32-byte values, not the dynamic Go types; empty or truncated
// commitments must never satisfy the test.
func requireLiquidityFixtureHash(t *testing.T,expected,actual []byte){
 t.Helper()
 require.Len(t,expected,sha256.Size)
 require.Len(t,actual,sha256.Size)
 require.Equal(t,expected,actual)
}

func TestNativeLiquidityConsensusReview(t *testing.T){
 home:=t.TempDir();cfg:=reviewNodeConfig(home);cmtcfg.EnsureRoot(home)
 pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
 pub,err:=pv.GetPubKey();require.NoError(t,err)
 nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
 val:=cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1}
 vals:=cmttypes.NewValidatorSet([]*cmttypes.Validator{cmttypes.NewValidator(pub,1)})
 wallet:=secp256k1.GenPrivKey();owner:=sdk.AccAddress(wallet.PubKey().Address())
 db:=dbm.NewMemDB();defer db.Close()
 key:=storetypes.NewKVStoreKey(liquidityproof.Store)
 a:=New(log.NewNopLogger(),db,false,simtestutil.AppOptionsMap{flags.FlagHome:home},
  baseapp.SetChainID(liquidityConsensusNetwork),func(b *baseapp.BaseApp){b.MountStores(key)})
 require.False(t,a.IsSealed())
 k:=nativeFixtureLedger{key,a.BankKeeper}
 initial:=reviewAmount("40000000000000000000000000")
 quote:=sdkmath.NewInt(22000000000)
 feeDenom:=sdk.DefaultBondDenom
 genesis,_:=loadProductionGenesis(t)
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
  []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,wallet.PubKey(),0,0)},
  banktypes.Balance{Address:owner.String(),Coins:sdk.NewCoins(sdk.NewCoin(feeDenom,sdkmath.NewInt(1000000000000)),
   sdk.NewCoin(nativeFixtureDenom,initial),sdk.NewCoin(reviewQuoteDenom,quote))})
 require.NoError(t,err)
 state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 var sg slashingtypes.GenesisState
 a.AppCodec().MustUnmarshalJSON(state[slashingtypes.ModuleName],&sg)
 cons:=sdk.ConsAddress(pub.Address())
 sg.SigningInfos=[]slashingtypes.SigningInfo{{Address:cons.String(),
  ValidatorSigningInfo:slashingtypes.NewValidatorSigningInfo(cons,1,0,time.Unix(0,0).UTC(),false,0)}}
 state[slashingtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&sg)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:liquidityConsensusNetwork,InitialHeight:1,
  ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:[]cmttypes.GenesisValidator{val},AppState:raw}
 require.NoError(t,doc.ValidateAndComplete());require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
 saved,err:=cmttypes.GenesisDocFromFile(cfg.GenesisFile());require.NoError(t,err)
 genesisBytes,err:=os.ReadFile(cfg.GenesisFile());require.NoError(t,err)
 const ordinal uint64=14000
 policy:=monetary.LiquidityBudgetPolicy{Burst:"6480000000000000000000",PerTx:"6480000000000000000000"}
 policyRaw,err:=json.Marshal(policy);require.NoError(t,err)
 id:=liquidityproof.Identity{ChainID:liquidityConsensusNetwork,GenesisHash:reviewSHA(genesisBytes),PolicyHash:reviewSHA(policyRaw),StateHeight:1,Ordinal:ordinal}
 snapshot:=monetary.LiquidityPoolSnapshot{BaseReserve:initial.String(),QuoteReserve:"20000000000",Shares:"100000",LockedShares:"100000"}
 risk,roster,keys,rosterPin:=fixtureLiquidityRisk(t,id,snapshot)
 lp:=liquidityproof.Record{Identity:id,PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,Shares:snapshot.Shares,LockedShares:snapshot.LockedShares}
 orderKey:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{9},32))
 registered:=hex.EncodeToString(orderKey.Public().(ed25519.PublicKey))
 order:=monetary.LiquidityOrder{Identity:monetary.LiquidityOrderIdentity{ChainID:id.ChainID,GenesisHash:id.GenesisHash,
  PolicyHash:id.PolicyHash,PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,Owner:hex.EncodeToString(owner)},
  Nonce:1,ValidFrom:ordinal,Deadline:ordinal+10,Input:"1000000000",MinimumOutput:"1",MaxRate:3141,AllowNormalFallback:false}
 orderRaw,err:=monetary.LiquidityOrderBytes(order);require.NoError(t,err)
 orderID:=reviewSHA(orderRaw);sig:=hex.EncodeToString(ed25519.Sign(orderKey,orderRaw))
 pool:=liquidityproof.PoolAddress()
 a.SetInitChainer(func(ctx sdk.Context,req *abci.RequestInitChain)(*abci.ResponseInitChain,error){
  if req.ChainId!=id.ChainID||reviewSHA(req.AppStateBytes)!=reviewSHA(saved.AppState){return nil,fmt.Errorf("fixture genesis identity")}
  if e:=a.UpgradeKeeper.SetModuleVersionMap(ctx,a.ModuleManager.GetVersionMap());e!=nil{return nil,e}
  res,e:=a.App.InitChainer(ctx,req);if e!=nil{return nil,e}
  ctx=ctx.WithChainID(id.ChainID)
  if e=k.init(ctx,initial);e!=nil{return nil,e}
  if e=k.Bank.SendCoins(ctx,owner,pool,reviewCoin(nativeFixtureDenom,initial));e!=nil{return nil,e}
  if e=k.Bank.SendCoins(ctx,owner,pool,reviewCoin(reviewQuoteDenom,reviewAmount(snapshot.QuoteReserve)));e!=nil{return nil,e}
  // Synthetic grouped reward model in the isolated ordinary SDK only.
  if e=k.emit(ctx,1,ordinal);e!=nil{return nil,e}
  v:=monetary.Split(monetary.Reward(1))["validators"]
  l:=new(big.Int).Quo(new(big.Int).Mul(v,big.NewInt(5)),big.NewInt(100))
  h:=new(big.Int).Quo(new(big.Int).Mul(l,big.NewInt(20)),big.NewInt(100))
  m:=new(big.Int).Quo(new(big.Int).Mul(l,big.NewInt(10)),big.NewInt(100))
  reserve:=new(big.Int).Sub(new(big.Int).Sub(l,h),m)
  budget:=monetary.NewLiquidityBudget()
  for i:=uint64(1);i<=ordinal;i++{budget,e=budget.Fund(policy,i,h.String());if e!=nil{return nil,e}}
  for _,b:=range []struct{name string;amount *big.Int}{{"long-vault",reserve},{"hybrid-vault",h},{"matching-vault",m}}{
   amount:=nativeFixtureAmount(new(big.Int).Mul(b.amount,new(big.Int).SetUint64(ordinal)))
   if e=k.Bank.SendCoins(ctx,nativeFixtureAddress("validators"),nativeFixtureAddress(b.name),reviewCoin(nativeFixtureDenom,amount));e!=nil{return nil,e}
  }
  for _,row:=range []struct{key string;value any}{
   {"liquidity/budget",budget},{liquidityproof.LPKey,lp},{"liquidity/risk",risk},
   {"liquidity/order-key/"+order.Identity.Owner,registered},{"liquidity/order-nonce/"+order.Identity.Owner,uint64(1)},
  }{if e=nativeFixtureWrite(ctx,k.Key,[]byte(row.key),row.value);e!=nil{return nil,e}}
  return res,nil
 })
 a.SetPostHandler(liquidityFixturePost(k,owner,policy,order,sig,orderID))
 require.NoError(t,a.LoadLatestVersion())
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 node,err:=cmtnode.NewNodeWithContext(ctx,cfg,pv,nk,proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),
  cmtnode.DefaultGenesisDocProviderFunc(cfg),cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
 require.NoError(t,err);require.NoError(t,node.Start())
 stopped:=false;defer func(){if !stopped{_ = node.Stop()}}()
 rpc:=cmtlocal.New(node)
 wait:=func(height int64){
  t.Helper();require.NoError(t,waitNativeHeight(ctx,rpc,height,id.ChainID))
  for{info,e:=rpc.ABCIInfo(ctx);require.NoError(t,e);if info.Response.LastBlockHeight>=height{return}
   select{case <-ctx.Done():t.Fatal(ctx.Err());case <-time.After(100*time.Millisecond):}}
 }
 wait(2)
 q,err:=a.CreateQueryContext(2,false);require.NoError(t,err)
 acc:=a.AuthKeeper.GetAccount(q,owner);require.NotNil(t,acc)
 escrow:=nativeFixtureAddress("liquidity-order/"+orderID)
 payment:=banktypes.NewMsgSend(owner,escrow,reviewCoin(reviewQuoteDenom,reviewAmount(order.Input)))
 tx,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),a.TxConfig(),[]sdk.Msg{payment},
  sdk.NewCoins(sdk.NewCoin(feeDenom,sdkmath.NewInt(10000))),10000000,id.ChainID,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},wallet)
 require.NoError(t,err)
 txRaw,err:=a.TxConfig().TxEncoder()(tx);require.NoError(t,err)
 txResult,err:=rpc.BroadcastTxCommit(ctx,cmttypes.Tx(txRaw));require.NoError(t,err)
 require.Zero(t,txResult.CheckTx.Code,txResult.CheckTx.Log);require.Zero(t,txResult.TxResult.Code,txResult.TxResult.Log)
 hgt:=txResult.Height;require.GreaterOrEqual(t,hgt,int64(3));wait(hgt+2)
 successor:=hgt+1
 first,err:=rpc.Commit(ctx,&hgt);require.NoError(t,err)
 following,err:=rpc.Commit(ctx,&successor);require.NoError(t,err)
 for _,sh:=range []cmttypes.SignedHeader{first.SignedHeader,following.SignedHeader}{
  require.Equal(t,id.ChainID,sh.ChainID);requireLiquidityFixtureHash(t,vals.Hash(),sh.ValidatorsHash)
  require.NoError(t,sh.ValidateBasic(id.ChainID))
  require.NoError(t,vals.VerifyCommit(id.ChainID,sh.Commit.BlockID,sh.Height,sh.Commit))
 }
 require.Equal(t,hgt,first.SignedHeader.Height);require.Equal(t,successor,following.SignedHeader.Height)
 require.True(t,following.SignedHeader.LastBlockID.Equals(first.SignedHeader.Commit.BlockID))
 requireLiquidityFixtureHash(t,first.SignedHeader.Commit.Hash(),following.SignedHeader.LastCommitHash)
 block,err:=rpc.Block(ctx,&hgt);require.NoError(t,err)
 require.Len(t,block.Block.Data.Txs,1)
 require.Equal(t,txRaw,[]byte(block.Block.Data.Txs[0]))
 requireLiquidityFixtureHash(t,cmttypes.Txs{cmttypes.Tx(txRaw)}.Hash(),first.SignedHeader.DataHash)
 results,err:=rpc.BlockResults(ctx,&hgt);require.NoError(t,err);require.Len(t,results.TxsResults,1)
 require.Zero(t,results.TxsResults[0].Code)
 requireLiquidityFixtureHash(t,cmttypes.NewResults(results.TxsResults).Hash(),following.SignedHeader.LastResultsHash)
 root:=bytes.Clone(following.SignedHeader.AppHash);require.Len(t,root,32)
 id.StateHeight=hgt
 proof:=readLiquidityFixtureProofs(t,a,id)
 actual,err:=liquidityproof.Verify(root,id,proof);require.NoError(t,err)
 require.Equal(t,"38106364386067772965578904",actual.BaseReserve)
 require.Equal(t,"20999500000",actual.QuoteReserve)
 qc,err:=a.CreateQueryContext(hgt,false);require.NoError(t,err)
 var receipt monetary.LiquidityBuyReview
 require.NoError(t,nativeFixtureRead(qc,key,[]byte("liquidity/receipt/"+orderID),&receipt))
 require.Equal(t,"5683336394010047066735",receipt.VaultOutput)
 require.Equal(t,"616663605989952933265",receipt.Budget.Balance)
 require.Equal(t,actual.BaseReserve,receipt.BaseAfter);require.Equal(t,actual.QuoteReserve,receipt.QuoteAfter)
 var link liquiditySDKLink
 require.NoError(t,nativeFixtureRead(qc,key,[]byte("liquidity/order-sdk-tx/"+orderID),&link))
 require.Equal(t,reviewSHA(txRaw),link.TxSHA256);require.Equal(t,hgt,link.Height);require.Zero(t,link.Index)
 require.Equal(t,orderID,link.OrderID)
 read:=func(name string)liquidityproof.Value{
  r,e:=a.Query(ctx,&abci.RequestQuery{Path:"/store/"+liquidityproof.Store+"/key",Data:[]byte(name),Height:hgt,Prove:true})
  require.NoError(t,e);require.Zero(t,r.Code,r.Log);require.Equal(t,hgt,r.Height)
  return liquidityproof.Value{Key:r.Key,Value:r.Value,Proof:r.ProofOps}
 }
 oe:=liquidityproof.OrderEvidence{Order:read("liquidity/order/"+orderID),Signature:read("liquidity/order-signature/"+orderID),
  Receipt:read("liquidity/receipt/"+orderID),NextNonce:read("liquidity/order-nonce/"+order.Identity.Owner)}
 verified,err:=liquidityproof.VerifyOrder(root,order.Identity,registered,orderID,1,ordinal,oe);require.NoError(t,err);require.Equal(t,receipt,verified)
 // The H header authenticates state H-1. The H+1 header authenticates
 // state H. Both signatures and the single successful TX were checked above.
 readHybrid:=func(host *App,height int64)liquidityproof.HybridPoint{
  t.Helper()
  readAt:=func(store string,key []byte)liquidityproof.Value{
   r,e:=host.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+store+"/key",Data:key,Height:height,Prove:true})
   require.NoError(t,e);require.Zero(t,r.Code,r.Log);require.Equal(t,height,r.Height)
   return liquidityproof.Value{Key:r.Key,Value:r.Value,Proof:r.ProofOps}
  }
  vk,e:=liquidityproof.HybridVaultKey();require.NoError(t,e)
  bk,e:=liquidityproof.BankKey(liquidityproof.Base);require.NoError(t,e)
  qk,e:=liquidityproof.BankKey(liquidityproof.Quote);require.NoError(t,e)
  return liquidityproof.HybridPoint{Budget:readAt(liquidityproof.Store,[]byte("liquidity/budget")),Vault:readAt(banktypes.StoreKey,vk),
   PoolBase:readAt(banktypes.StoreKey,bk),PoolQuote:readAt(banktypes.StoreKey,qk)}
 }
 verifyHybrid:=func(prior,current liquidityproof.HybridPoint,pol monetary.LiquidityBudgetPolicy)error{
  return liquidityproof.VerifyHybridStep(first.SignedHeader.AppHash,root,prior,current,pol,order.Identity,registered,orderID,1,ordinal,oe)
 }
 priorPoint,currentPoint:=readHybrid(a,hgt-1),readHybrid(a,hgt)
 require.NoError(t,verifyHybrid(priorPoint,currentPoint,policy))
 require.Error(t,verifyHybrid(currentPoint,priorPoint,policy))
 changedPolicy:=policy;changedPolicy.PerTx="1"
 require.Error(t,verifyHybrid(priorPoint,currentPoint,changedPolicy))
 wrong:=currentPoint;wrong.Vault=priorPoint.Vault
 require.Error(t,verifyHybrid(priorPoint,wrong,policy))
 wrong=currentPoint;wrong.Budget=priorPoint.Budget
 require.Error(t,verifyHybrid(priorPoint,wrong,policy))
 wrong=currentPoint;wrong.PoolBase=currentPoint.Vault
 require.Error(t,verifyHybrid(priorPoint,wrong,policy))
 wrong=currentPoint;wrong.PoolQuote.Value=[]byte("1")
 require.Error(t,verifyHybrid(priorPoint,wrong,policy))
 // Actual signed successor directly anchors the next risk observation.
 // The prior warmup and external market hash remain synthetic.
 priorPin:=fixtureLiquidityHash(t,"inpinity.liquidity.prior-risk.review.v1",risk)
 marketPin:=reviewSHA([]byte("synthetic market review, not an oracle"))
 successorPin:=hex.EncodeToString(following.SignedHeader.Hash())
 evPin:=fixtureLiquidityHash(t,"inpinity.liquidity.signed-state.review.v1",struct{
  Identity liquidityproof.Identity
  Successor,AppHash,MarketEvidenceHash,PreviousRiskHash string
 }{id,successorPin,hex.EncodeToString(root),marketPin,priorPin})
 snapPin,err:=monetary.LiquiditySnapshotPin(actual);require.NoError(t,err)
 o:=monetary.LiquidityObservation{Context:monetary.LiquidityObservationContext{ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:id.PolicyHash,
  PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,SnapshotHash:snapPin,RosterHash:rosterPin,EndOrdinal:ordinal},
  EvidenceHash:evPin,QuoteReserve:actual.QuoteReserve,TradeNotional:"1000000000",ActivityOK:true,OwnershipOK:true}
 sigs:=signLiquidityFixtureObservation(t,o,roster,keys)
 next,err:=liquidityproof.Admit(root,id,proof,risk,o,sigs,roster,rosterPin);require.NoError(t,err)
 require.Equal(t,ordinal,next.Cursor.EndOrdinal);require.Equal(t,uint32(3141),next.Rate)
 _,err=liquidityproof.Admit(root,id,proof,next,o,sigs,roster,rosterPin);require.Error(t,err)
 // A fresh SDK sequence cannot authorize a repeated detached order.
 // A failed DeliverTx may still consume the SDK fee and sequence.
 account:=a.AuthKeeper.GetAccount(qc,owner);require.NotNil(t,account)
 quoteBefore:=reviewBalance(qc,k,owner,reviewQuoteDenom)
 replay,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(43)),a.TxConfig(),[]sdk.Msg{payment},
  sdk.NewCoins(sdk.NewCoin(feeDenom,sdkmath.NewInt(10000))),10000000,id.ChainID,[]uint64{account.GetAccountNumber()},[]uint64{account.GetSequence()},wallet)
 require.NoError(t,err)
 replayRaw,err:=a.TxConfig().TxEncoder()(replay);require.NoError(t,err)
 rejected,err:=rpc.BroadcastTxCommit(ctx,cmttypes.Tx(replayRaw));require.NoError(t,err)
 require.Zero(t,rejected.CheckTx.Code,rejected.CheckTx.Log);require.NotZero(t,rejected.TxResult.Code)
 wait(rejected.Height+1)
 replayCtx,err:=a.CreateQueryContext(rejected.Height,false);require.NoError(t,err)
 require.Equal(t,quoteBefore,reviewBalance(replayCtx,k,owner,reviewQuoteDenom))
 require.True(t,reviewBalance(replayCtx,k,escrow,reviewQuoteDenom).IsZero())
 require.Equal(t,receipt.Budget.Balance,k.balance(replayCtx,"hybrid-vault").String())
 require.Equal(t,receipt.BaseAfter,reviewBalance(replayCtx,k,pool,nativeFixtureDenom).String())
 require.Equal(t,receipt.QuoteAfter,reviewBalance(replayCtx,k,pool,reviewQuoteDenom).String())
 var replayNonce uint64
 require.NoError(t,nativeFixtureRead(replayCtx,key,[]byte("liquidity/order-nonce/"+order.Identity.Owner),&replayNonce))
 require.Equal(t,uint64(2),replayNonce)
 if path:=os.Getenv("INPINITY_LIQUIDITY_CONSENSUS_EVIDENCE");path!=""{
  commitJSON,e:=cmtjson.Marshal(following);require.NoError(t,e)
  validatorJSON,e:=cmtjson.Marshal(vals.Validators[0]);require.NoError(t,e)
  stateJSON,e:=cmtjson.Marshal(proof);require.NoError(t,e)
  envelope:=map[string]any{"Following":map[string]any{"commit":json.RawMessage(commitJSON),"validators":[]json.RawMessage{validatorJSON}},
   "State":json.RawMessage(stateJSON),"Previous":risk,"Observation":o,"Signatures":sigs,"Roster":roster,"MarketEvidenceHash":marketPin}
  firstJSON,e:=cmtjson.Marshal(first);require.NoError(t,e)
  headerJSON,e:=cmtjson.Marshal(first.SignedHeader.Header);require.NoError(t,e)
  resultsJSON,e:=cmtjson.Marshal(results);require.NoError(t,e)
  txEvidence:=map[string]any{"Headers":map[string]any{"network":id.ChainID,
   "headers":[]json.RawMessage{headerJSON},"results":[]json.RawMessage{resultsJSON},
   "commit":json.RawMessage(firstJSON),"following_commit":json.RawMessage(commitJSON),
   "validators":[]json.RawMessage{validatorJSON},"following_validators":[]json.RawMessage{validatorJSON}},"Tx":txRaw}
  report,e:=json.Marshal(map[string]any{"args":[]string{successorPin,id.ChainID,fmt.Sprint(hgt),id.GenesisHash,id.PolicyHash,fmt.Sprint(ordinal),rosterPin,priorPin},
   "evidence":envelope,"tx_evidence":txEvidence,"tx_sha256":reviewSHA(txRaw),
   "replay_rejected":true,"production_authorized":false});require.NoError(t,e)
  f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);require.NoError(t,e)
  _,e=f.Write(report);require.NoError(t,e);require.NoError(t,f.Close())
 }
 require.NoError(t,node.Stop());stopped=true
 image:=recoveryImage(t,db);restoredDB,err:=restoreImage(image,sha256.Sum256(image));require.NoError(t,err);defer restoredDB.Close()
 restoredKey:=storetypes.NewKVStoreKey(liquidityproof.Store)
 restored:=New(log.NewNopLogger(),restoredDB,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(id.ChainID),
  func(b *baseapp.BaseApp){b.MountStores(restoredKey)})
 rq,err:=restored.CreateQueryContext(hgt,false);require.NoError(t,err)
 var nonce uint64
 require.NoError(t,nativeFixtureRead(rq,restoredKey,[]byte("liquidity/order-nonce/"+order.Identity.Owner),&nonce));require.Equal(t,uint64(2),nonce)
 require.Equal(t,actual,verifyLiquidityFixtureProofs(t,restored,root,id))
 require.NoError(t,verifyHybrid(readHybrid(restored,hgt-1),readHybrid(restored,hgt),policy))
 t.Log("Hybrid vault and pool deltas reverified against adjacent signed roots after database restore")
 var savedReceipt monetary.LiquidityBuyReview
 require.NoError(t,nativeFixtureRead(rq,restoredKey,[]byte("liquidity/receipt/"+orderID),&savedReceipt));require.Equal(t,receipt,savedReceipt)
}
