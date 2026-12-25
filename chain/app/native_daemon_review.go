package app

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "time"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtcfg "github.com/cometbft/cometbft/config"
 cmtlog "github.com/cometbft/cometbft/libs/log"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 cmtnode "github.com/cometbft/cometbft/node"
 "github.com/cometbft/cometbft/p2p"
 "github.com/cometbft/cometbft/privval"
 "github.com/cometbft/cometbft/proxy"
 cmtlocal "github.com/cometbft/cometbft/rpc/client/local"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/cosmos/cosmos-sdk/server"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 pyramid "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

type nativeDaemonPoint struct{
 Height int64
 BlockHash,FollowingBlockHash,AppHash,ArchivePin,GenesisRoot string
 Settlement money.BlockSettlement
 MonetaryMembershipsVerified int
 IBC nativeDaemonIBCPoint
}

type NativeDaemonReview struct{
 Schema,Network,GenesisSHA256,AppStateSHA256,ValidatorAddress,NodeID string
 Before,After nativeDaemonPoint
 HistoricalCheckpointReverified bool
 SeparateIndependentOperators,PublicDaemonStarted,ProductionAuthorized bool
}

func reviewSHA(raw []byte)string{
 sum:=sha256.Sum256(raw);return hex.EncodeToString(sum[:])
}

func boundedReviewRead(path string,limit int64)([]byte,error){
 f,err:=os.Open(path);if err!=nil{return nil,err};defer f.Close()
 raw,err:=io.ReadAll(io.LimitReader(f,limit+1))
 if err!=nil{return nil,err};if len(raw)==0||int64(len(raw))>limit{return nil,fmt.Errorf("review artifact size: %s",path)}
 return raw,nil
}

// Reuse the canonical artifact encoding and the existing full Genesis
// validation. Only public digit artifacts are read; no user node home.
func nativeDaemonPyramid()(*pyramid.GenesisState,error){
 return nativeDaemonPyramidAt(filepath.Join("..","artifacts","genesis"))
}

func nativeDaemonPyramidAt(dir string)(*pyramid.GenesisState,error){
 raw,err:=boundedReviewRead(filepath.Join(dir,"manifest.json"),65536);if err!=nil{return nil,err}
 var manifest struct{
  SchemaVersion uint32 `json:"schema_version"`
  N uint64 `json:"N"`
  Rows uint64 `json:"genesis_complete_rows"`
  Slots uint64 `json:"genesis_slot_count"`
  Pi string `json:"pi_dec_sha256"`
  Phi string `json:"phi_dec_sha256"`
 }
 if err=json.Unmarshal(raw,&manifest);err!=nil{return nil,err}
 if manifest.SchemaVersion!=1||manifest.N!=1000000||manifest.Rows!=1000||manifest.Slots!=1000000{
  return nil,fmt.Errorf("native daemon Genesis artifact identity")
 }
 pi,err:=boundedReviewRead(filepath.Join(dir,"pi_dec.bin.gz"),int64(pyramid.MaxGenesisCompressedBytes));if err!=nil{return nil,err}
 phi,err:=boundedReviewRead(filepath.Join(dir,"phi_dec.bin.gz"),int64(pyramid.MaxGenesisCompressedBytes));if err!=nil{return nil,err}
 ph,err:=hex.DecodeString(manifest.Pi);if err!=nil{return nil,err}
 fh,err:=hex.DecodeString(manifest.Phi);if err!=nil{return nil,err}
 root,err:=hex.DecodeString(money.GenesisRoot);if err!=nil{return nil,err}
 state:=&pyramid.GenesisState{SchemaVersion:1,PiIntegerPart:"3",PhiIntegerPart:"1",
  GenesisCompleteRows:1000,GenesisSlotCount:1000000,PiDigitsGzip:pi,PhiDigitsGzip:phi,
  PiDigitsUncompressedLength:manifest.N,PhiDigitsUncompressedLength:manifest.N,
  PiDigitsSha256:ph,PhiDigitsSha256:fh,GenesisSlotRoot:root}
 if _,err=pyramid.ValidateGenesisState(state);err!=nil{return nil,err}
 return state,nil
}

func nativeDaemonGenesis(pub cmttypes.GenesisValidator)([]byte,error){
 return nativeDaemonGenesisSet([]cmttypes.GenesisValidator{pub},filepath.Join("..","artifacts","genesis"))
}

func nativeDaemonGenesisSet(validators []cmttypes.GenesisValidator,artifacts string)([]byte,error){
 return nativeDaemonGenesisWithOwner(validators,artifacts,secp256k1.GenPrivKey())
}

// Private fixture constructor. The signed IBC transaction rehearsal retains
// its newly generated funded test key; no external key input or live home.
func nativeDaemonGenesisWithOwner(validators []cmttypes.GenesisValidator,artifacts string,key *secp256k1.PrivKey)([]byte,error){
 if key==nil{return nil,fmt.Errorf("native review owner key required")}
 owner:=sdk.AccAddress(key.PubKey().Address())
 return nativeDaemonGenesisWithAccounts(validators,artifacts,[]authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,key.PubKey(),0,0)},nil)
}
func nativeDaemonGenesisWithAccounts(validators []cmttypes.GenesisValidator,artifacts string,accounts []authtypes.GenesisAccount,delegators map[string]string)([]byte,error){
 if len(accounts)==0{return nil,fmt.Errorf("native review accounts required")}
 if len(validators)!=1&&len(validators)!=4{return nil,fmt.Errorf("native review validator count")}
 list:=make([]*cmttypes.Validator,0,len(validators));seen:=map[string]bool{}
 for _,v:=range validators{
  if v.PubKey==nil||v.Power!=1||seen[string(v.PubKey.Address())]{return nil,fmt.Errorf("native review validator identity")}
  seen[string(v.PubKey.Address())]=true;list=append(list,cmttypes.NewValidator(v.PubKey,v.Power))
 }
 p,err:=nativeDaemonPyramidAt(artifacts);if err!=nil{return nil,err}
 var raw []byte
 err=withNativeRelease(func(a *App)error{
  unit:=sdkmath.NewInt(1000000000000000000)
  coins:=func(n int64)sdk.Coins{return sdk.NewCoins(sdk.NewCoin("uinpi",unit.MulRaw(n)))}
  vals:=cmttypes.NewValidatorSet(list)
  balances:=make([]banktypes.Balance,0,len(accounts))
  for _,acc:=range accounts{balances=append(balances,banktypes.Balance{Address:acc.GetAddress().String(),Coins:coins(10)})}
  state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,accounts,balances...)
  if err!=nil{return err}
  if delegators!=nil{
   var st stakingtypes.GenesisState
   if err=a.AppCodec().UnmarshalJSON(state[stakingtypes.ModuleName],&st);err!=nil{return err}
   for idx,delegation:=range st.Delegations{
    owner,ok:=delegators[delegation.ValidatorAddress];if !ok{return fmt.Errorf("missing candidate delegation owner")}
    st.Delegations[idx].DelegatorAddress=owner
   }
   state[stakingtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&st)
  }
  // The SDK simulation helper adds supply for every delegation but
  // only one bonded unit in the pool balance. Correct the fixture
  // balance for four equal-power validators, not the bank keeper.
  var bg banktypes.GenesisState
  if err=a.AppCodec().UnmarshalJSON(state[banktypes.ModuleName],&bg);err!=nil{return err}
  found:=false
  for i,b:=range bg.Balances{
   if b.Address==authtypes.NewModuleAddress(stakingtypes.BondedPoolName).String(){
    bg.Balances[i].Coins=coins(int64(len(validators)));found=true
   }
  }
  if !found{return fmt.Errorf("native bonded pool missing")}
  state[banktypes.ModuleName]=a.AppCodec().MustMarshalJSON(&bg)
  var mg minttypes.GenesisState
  if err=a.AppCodec().UnmarshalJSON(state[minttypes.ModuleName],&mg);err!=nil{return err}
  mg.Params.MintDenom="uinpi";state[minttypes.ModuleName]=a.AppCodec().MustMarshalJSON(&mg)
  var gg govv1.GenesisState
  if err=a.AppCodec().UnmarshalJSON(state[govtypes.ModuleName],&gg);err!=nil{return err}
  gg.Params.MinDeposit=coins(1);gg.Params.ExpeditedMinDeposit=coins(4)
  state[govtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&gg)
  var sg slashingtypes.GenesisState
  if err=a.AppCodec().UnmarshalJSON(state[slashingtypes.ModuleName],&sg);err!=nil{return err}
  sg.SigningInfos=nil
  for _,v:=range vals.Validators{
   cons:=sdk.ConsAddress(v.Address)
   sg.SigningInfos=append(sg.SigningInfos,slashingtypes.SigningInfo{Address:cons.String(),
    ValidatorSigningInfo:slashingtypes.NewValidatorSigningInfo(cons,1,0,time.Unix(0,0).UTC(),false,0)})
  }
  state[slashingtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&sg)
  state["pyramid"]=a.AppCodec().MustMarshalJSON(p)
  if _,err=a.nativeGenesisAccounts(state,validators);err!=nil{return err}
  raw,err=json.Marshal(state);if err!=nil{return err}
  return a.validateNativeReviewGenesis(&abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,AppStateBytes:raw})
 })
 return raw,err
}

func reviewNodeConfig(home string)*cmtcfg.Config{
 cfg:=cmtcfg.DefaultConfig().SetRoot(home)
 cfg.Moniker="disposable-native-review"
 cfg.DBBackend="goleveldb"
 cfg.RPC.ListenAddress="";cfg.RPC.GRPCListenAddress="";cfg.RPC.PprofListenAddress="";cfg.RPC.Unsafe=false
 cfg.P2P.ListenAddress="tcp://127.0.0.1:0";cfg.P2P.ExternalAddress=""
 cfg.P2P.PexReactor=false;cfg.P2P.Seeds="";cfg.P2P.PersistentPeers=""
 cfg.Instrumentation.Prometheus=false;cfg.StateSync.Enable=false
 cfg.TxIndex.Indexer="null"
 cfg.Consensus.CreateEmptyBlocks=true;cfg.Consensus.TimeoutCommit=500*time.Millisecond
 cfg.Consensus.SkipTimeoutCommit=false
 return cfg
}

// Capture a historical SDK state and the actual H/H+1 signed CometBFT
// headers. H+1 commits the AppHash after H. The validator set is pinned
// to the disposable Genesis public key, not an independently operated network.
func daemonPoint(ctx context.Context,a *App,rpc *cmtlocal.Local,h int64,vals *cmttypes.ValidatorSet,export ...*money.LocalNativeProof)(nativeDaemonPoint,error){
 var out nativeDaemonPoint
 network:=a.nativeRelease.network
 commits:=make([]*cmttypes.SignedHeader,0,2)
 for _,height:=range []int64{h,h+1}{
  c,err:=rpc.Commit(ctx,&height);if err!=nil{return out,err}
  sh:=c.SignedHeader
  if sh.Header==nil||sh.Commit==nil||sh.Height!=height||sh.ChainID!=network||
   !bytes.Equal(sh.ValidatorsHash,vals.Hash())||!bytes.Equal(sh.NextValidatorsHash,vals.Hash())||
   !bytes.Equal(sh.Hash(),sh.Commit.BlockID.Hash){return out,fmt.Errorf("signed header identity")}
  if err=vals.VerifyCommit(network,sh.Commit.BlockID,height,sh.Commit);err!=nil{return out,err}
  commits=append(commits,&sh)
 }
 first,following:=commits[0],commits[1]
 if !bytes.Equal(following.LastBlockID.Hash,first.Hash())||len(following.AppHash)!=32{
  return out,fmt.Errorf("native adjacent header mismatch")
 }
 q,err:=a.CreateQueryContext(h,false);if err!=nil{return out,err}
 q=q.WithChainID(network)
 k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());if err!=nil{return out,err}
 s,err:=k.VerifyBlockSettlement(q);if err!=nil{return out,err}
 // Historical schema is selected from the actual committed version map,
 // not from an untrusted proof key or the current binary's version.
 versions,err:=a.UpgradeKeeper.GetModuleVersionMap(q);if err!=nil{return out,err}
 version:=versions[money.ModuleName]
 lk,sk,rk,err:=money.NativeMonetaryProofKeysVersion(version);if err!=nil{return out,err}
 read:=func(store string,key []byte)(money.MonetaryStateValue,error){
  var value money.MonetaryStateValue
  r,err:=a.Query(ctx,&abci.RequestQuery{Path:"/store/"+store+"/key",Data:key,Height:h,Prove:true})
  if err!=nil{return value,err}
  if r.Code!=0||r.Height!=h||!bytes.Equal(r.Key,key){return value,fmt.Errorf("historical membership unavailable")}
  return money.MonetaryStateValue{Key:r.Key,Value:r.Value,Proof:r.ProofOps},nil
 }
 ledger,err:=read(money.ModuleName,lk);if err!=nil{return out,err}
 supply,err:=read(banktypes.StoreKey,sk);if err!=nil{return out,err}
 reserve,err:=read(banktypes.StoreKey,rk);if err!=nil{return out,err}
 proofs:=money.MonetaryStateProof{Ledger:ledger,Supply:supply,Rarity:reserve}
 verified,err:=money.VerifyNativeMonetaryMembershipsVersion(following.AppHash,a.nativeRelease.monetaryConfig(),h,version,proofs)
 if err!=nil{return out,err}
 if verified.Ordinal!=s.Ordinal||!verified.Gross.Equal(s.Gross)||!verified.Net.Equal(s.Net)||
  !verified.RegularBurned.Equal(s.RegularBurned)||!verified.ExternalBurned.Equal(s.ExternalBurned)||
  !verified.RarityReserve.Equal(s.RarityReserve){return out,fmt.Errorf("proof and SDK settlement disagree")}
 wrongRoot:=bytes.Clone(following.AppHash);wrongRoot[0]^=1
 if _,err=money.VerifyNativeMonetaryMembershipsVersion(wrongRoot,a.nativeRelease.monetaryConfig(),h,version,proofs);err==nil{return out,fmt.Errorf("foreign AppHash accepted")}
 bad:=proofs;bad.Supply.Value=append(bytes.Clone(proofs.Supply.Value),0)
 if _,err=money.VerifyNativeMonetaryMembershipsVersion(following.AppHash,a.nativeRelease.monetaryConfig(),h,version,bad);err==nil{return out,fmt.Errorf("mutated supply accepted")}
 _,pin,err:=k.ExportStore(q);if err!=nil{return out,err}
 p,err:=a.PyramidKeeper.ReadSlotSnapshot(q);if err!=nil{return out,err}
 wrongVersion:=uint64(1);if version==1{wrongVersion=2}
 if _,err=money.VerifyNativeMonetaryMembershipsVersion(following.AppHash,a.nativeRelease.monetaryConfig(),h,wrongVersion,proofs);err==nil{return out,fmt.Errorf("wrong monetary proof version accepted")}
 // Read-only reward proof parity at the actual signed historical height.
 // Capacity values are diagnostic inputs, not an activated funding policy.
 for _,capacity:=range []sdkmath.Int{sdkmath.ZeroInt(),sdkmath.NewInt(11),sdkmath.NewInt(3000000000000000000)}{
  direct,e:=k.ReviewLiquidityReward(q,capacity);if e!=nil{return out,e}
  proven,e:=money.ReviewLiquidityRewardProof(following.AppHash,a.nativeRelease.monetaryConfig(),h,version,proofs,capacity);if e!=nil{return out,e}
  aJSON,e:=json.Marshal(direct);if e!=nil{return out,e}
  bJSON,e:=json.Marshal(proven);if e!=nil{return out,e}
  if !bytes.Equal(aJSON,bJSON){return out,fmt.Errorf("reward proof and SDK review disagree")}
  if _,e=money.ReviewLiquidityRewardProof(wrongRoot,a.nativeRelease.monetaryConfig(),h,version,proofs,capacity);e==nil{return out,fmt.Errorf("reward proof accepted foreign root")}
  if _,e=money.ReviewLiquidityRewardProof(following.AppHash,a.nativeRelease.monetaryConfig(),h,wrongVersion,proofs,capacity);e==nil{return out,fmt.Errorf("reward proof accepted wrong schema")}
 }
 ibc,err:=verifyNativeDaemonIBC(a,q,first,following,vals,proofs);if err!=nil{return out,err}
 if len(export)>1{return out,fmt.Errorf("one proof export allowed")}
 if len(export)==1&&export[0]!=nil{
  if version!=1{return out,fmt.Errorf("portable local proof v1 cannot export V2")}
  f,err:=cmtjson.Marshal(first);if err!=nil{return out,err}
  n,err:=cmtjson.Marshal(following);if err!=nil{return out,err}
  export[0].Schema="inpinity.local-native-proof.v1";export[0].First=f;export[0].Following=n;export[0].Memberships=proofs
 }
 return nativeDaemonPoint{h,hex.EncodeToString(first.Hash()),hex.EncodeToString(following.Hash()),
  hex.EncodeToString(following.AppHash),pin,hex.EncodeToString(p.Root[:]),s,3,ibc},nil
}

func waitNativeHeight(ctx context.Context,rpc *cmtlocal.Local,h int64,network ...string)error{
 expected:=nativeReleaseNetwork
 if len(network)==1{expected=network[0]}
 ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop()
 for{
  s,err:=rpc.Status(ctx)
  if err!=nil{return err}
  if s.NodeInfo.Network!=expected{return fmt.Errorf("unexpected native review chain")}
  if s.SyncInfo.LatestBlockHeight>=h&&!s.SyncInfo.CatchingUp{return nil}
  select{case <-ctx.Done():return ctx.Err();case <-ticker.C:}
 }
}

// RunNativeDaemonReview is a bounded, single-validator CometBFT rehearsal.
// It takes no home, configuration, key, network or RPC input. The entire
// directory is fresh and deleted on return. No regular daemon start API.
func RunNativeDaemonReview()(NativeDaemonReview,error){
 var report NativeDaemonReview
 home,err:=os.MkdirTemp("","inpinity-native-daemon-review-");if err!=nil{return report,err}
 defer os.RemoveAll(home)
 cfg:=reviewNodeConfig(home);cmtcfg.EnsureRoot(home)
 if err=cfg.ValidateBasic();err!=nil{return report,err}
 pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
 pub,err:=pv.GetPubKey();if err!=nil{return report,err}
 nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());if err!=nil{return report,err}
 val:=cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1}
 raw,err:=nativeDaemonGenesis(val);if err!=nil{return report,err}
 doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:nativeReleaseNetwork,InitialHeight:1,
  ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:[]cmttypes.GenesisValidator{val},AppState:raw}
 if err=doc.ValidateAndComplete();err!=nil{return report,err}
 if err=doc.SaveAs(cfg.GenesisFile());err!=nil{return report,err}
 if err=os.Chmod(cfg.GenesisFile(),0600);err!=nil{return report,err}
 genesisBytes,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);if err!=nil{return report,err}
 saved,err:=cmttypes.GenesisDocFromJSON(genesisBytes);if err!=nil{return report,err}
 pin:=reviewSHA(saved.AppState)
 report=NativeDaemonReview{Schema:"inpinity.native-daemon-review.v1",Network:nativeReleaseNetwork,
  GenesisSHA256:reviewSHA(genesisBytes),AppStateSHA256:pin,ValidatorAddress:hex.EncodeToString(pub.Address()),NodeID:string(nk.ID())}
 vals:=cmttypes.NewValidatorSet([]*cmttypes.Validator{cmttypes.NewValidator(pub,1)})
 // DBs share only the newly created disposable home. Real consensus
 // persists its private-validator last-sign state across the restart.
 run:=func(target int64,prior *nativeDaemonPoint)(point nativeDaemonPoint,retErr error){
  cfg=reviewNodeConfig(home)
  now,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024)
  if err!=nil||!bytes.Equal(now,genesisBytes){return point,fmt.Errorf("native Genesis changed")}
  signer:=privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile())
  key,err:=signer.GetPubKey();if err!=nil||!bytes.Equal(key.Address(),pub.Address()){return point,fmt.Errorf("native signer changed")}
  nodeKey,err:=p2p.LoadNodeKey(cfg.NodeKeyFile());if err!=nil||nodeKey.ID()!=nk.ID(){return point,fmt.Errorf("native node key changed")}
  db,err:=dbm.NewGoLevelDB("application",filepath.Join(home,"data"),nil);if err!=nil{return point,err}
  defer db.Close()
  n,err:=newNativeReleaseOptions(home);if err!=nil{return point,err};n.genesisPin=pin
  err=withNativeReviewOptions(n,db,func(a *App)(retErr error){
   ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
   node,err:=cmtnode.NewNodeWithContext(ctx,cfg,signer,nodeKey,
    proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),cmtnode.DefaultGenesisDocProviderFunc(cfg),
    cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
   if err!=nil{return err}
   if err=node.Start();err!=nil{return err}
   defer func(){if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}()
   rpc:=cmtlocal.New(node)
   if err=waitNativeHeight(ctx,rpc,target+2);err!=nil{return err}
   if prior!=nil{
    p,err:=daemonPoint(ctx,a,rpc,prior.Height,vals);if err!=nil{return err}
    // Compare canonical JSON including every exact amount and archive pin.
    x,_:=json.Marshal(p);y,_:=json.Marshal(prior)
    if !bytes.Equal(x,y){return fmt.Errorf("native historical checkpoint changed after restart")}
   }
   point,err=daemonPoint(ctx,a,rpc,target,vals);return err
  })
  return point,err
 }
 report.Before,err=run(2,nil);if err!=nil{return report,err}
 report.After,err=run(7,&report.Before);if err!=nil{return report,err}
 unit:=sdkmath.NewInt(1000000000000000000)
 if report.Before.GenesisRoot!=money.GenesisRoot||report.After.GenesisRoot!=money.GenesisRoot||
  report.Before.Settlement.Ordinal!=1||report.After.Settlement.Ordinal!=6||
  !report.After.Settlement.Gross.Sub(report.Before.Settlement.Gross).Equal(unit.MulRaw(500))||
  !report.After.Settlement.Net.Sub(report.Before.Settlement.Net).Equal(unit.MulRaw(450)){
  return report,fmt.Errorf("native signed-block settlement mismatch")
 }
 report.HistoricalCheckpointReverified=true
 return report,nil
}
