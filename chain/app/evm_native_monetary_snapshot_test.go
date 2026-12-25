//go:build inpinity_evm_candidate

package app

import (
 "bytes"
 "encoding/binary"
 "math/big"
 "path/filepath"
 "os"
 "testing"
 "time"

 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 "github.com/cosmos/cosmos-sdk/store/v2/snapshots"
 snapshottypes "github.com/cosmos/cosmos-sdk/store/v2/snapshots/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/ethereum/go-ethereum/common"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Direct test-only VM calls on the actual native Monetary review profile.
// No native message registration or production EVM dependency is changed.
// Transfer a real SDK snapshot into a fresh application DB, not a DB copy.
// The root is local committed evidence, not independent validator trust.
func TestNativeEVMMonetarySnapshotCandidate(t *testing.T){runNativeMonetarySnapshotCandidate(t,false)}
func TestNativeEVMFundedMigrationSnapshotCandidate(t *testing.T){runNativeMonetarySnapshotCandidate(t,true)}
func runNativeMonetarySnapshotCandidate(t *testing.T,upgrade bool){
 const upgradeHeight int64=4
 const upgradePlan="private-evm-funded-monetary-schema"
 snapshotHeight:=int64(3);if upgrade{snapshotHeight=5}
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,e:=cfg.ValidatorSet();require.NoError(t,e);require.Len(t,vals.Validators,1)
 v:=vals.Validators[0]
 validators:=[]cmttypes.GenesisValidator{{Address:v.Address,PubKey:v.PubKey,Power:v.VotingPower}}
 secret,e:=crypto.GenerateKey();require.NoError(t,e)
 eth:=crypto.PubkeyToAddress(secret.PublicKey)
 sender:=sdk.AccAddress(eth.Bytes())
 ownerKey:=secp256k1.GenPrivKey()
 owner:=sdk.AccAddress(ownerKey.PubKey().Address())
 genesis,e:=nativeDaemonGenesisWithAccounts(validators,productionGenesisArtifactsDir(t),[]authtypes.GenesisAccount{
  authtypes.NewBaseAccount(owner,ownerKey.PubKey(),0,0),authtypes.NewBaseAccount(sender,nil,1,0),
 },nil);require.NoError(t,e)
 if upgrade{genesis,e=fundedNativeEVMGenesis(genesis,owner,validators);require.NoError(t,e)}
 at:=time.Unix(1700000000,0).UTC()
 header:=func(h int64)cmtproto.Header{return cmtproto.Header{ChainID:nativeReleaseNetwork,Height:h,Time:at.Add(time.Duration(h)*time.Second)}}
 sign:=func(to *common.Address,data []byte,nonce uint64)[]byte{
  id:=big.NewInt(nativeEVMCandidateChainID)
  tx:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:nonce,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(5),Gas:150000,To:to,Data:data})
  signed,e:=ethtypes.SignTx(tx,ethtypes.LatestSignerForChainID(id),secret);require.NoError(t,e)
  raw,e:=signed.MarshalBinary();require.NoError(t,e);return raw
 }
 var citizen *storetypes.KVStoreKey
 open:=func(home string,withSnapshot bool,fn func(*App,*storetypes.KVStoreKey)error){
  t.Helper()
  db,e:=dbm.NewGoLevelDB("application",home,nil);require.NoError(t,e);defer db.Close()
  n,e:=newNativeReleaseOptions(home);require.NoError(t,e);n.genesisPin=reviewSHA(genesis)
  key:=storetypes.NewKVStoreKey("evm_contract_candidate_fixture")
  citizen=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  options:=[]func(*baseapp.BaseApp){func(b *baseapp.BaseApp){b.MountStores(key);if upgrade{b.MountStores(citizen)}}}
  if withSnapshot{
   dir:=filepath.Join(home,"evm-snapshot");require.NoError(t,os.MkdirAll(dir,0700))
   meta,e:=dbm.NewGoLevelDB("metadata",dir,nil);require.NoError(t,e)
   store,e:=snapshots.NewStore(meta,dir);require.NoError(t,e)
   options=append(options,baseapp.SetSnapshot(store,snapshottypes.NewSnapshotOptions(0,0)))
  }
  require.NoError(t,withNativeReviewOptions(n,db,func(a *App)error{
   if withSnapshot{defer a.SnapshotManager().Close()}
   return fn(a,key)
  },options...))
 }
 var root []byte
 var descriptor *abci.Snapshot
 var chunks [][]byte
 var contracts []common.Address
 var expectedGas monetary.EVMBlockGas
 var expectedLedger money.BlockSettlement
 var expectedBank monetary.EVMNativeSnapshot
 var expectedNonce uint64
 gasHeight:=int64(2)
 var expectedClaims []monetary.NativeCustodyClaim
 source,target:=t.TempDir(),t.TempDir()
 open(source,true,func(a *App,key *storetypes.KVStoreKey)error{
  params:=*simtestutil.DefaultConsensusParams
  _,e:=a.InitChain(&abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,Time:at,AppStateBytes:genesis,ConsensusParams:&params});require.NoError(t,e)
  step:=func(h int64){
   req:=&abci.RequestFinalizeBlock{Height:h,Time:header(h).Time,NextValidatorsHash:vals.Hash(),ProposerAddress:v.Address}
   if h>1{req.DecidedLastCommit.Votes=[]abci.VoteInfo{{Validator:abci.Validator{Address:v.Address,Power:v.VotingPower},BlockIdFlag:cmtproto.BlockIDFlagCommit}}}
   res,e:=a.FinalizeBlock(req);require.NoError(t,e);_,e=a.Commit();require.NoError(t,e);require.Equal(t,res.AppHash,a.LastCommitID().Hash)
  }
  step(1);step(2)
  ctx:=a.NewUncachedContext(false,header(2))
  ledger,e:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,e)
  if upgrade{
   k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,e)
   require.NoError(t,k.InitNativeFixture(ctx));a.BankKeeper.AppendSendRestriction(k.Observe)
   require.NoError(t,k.LockNative(ctx,owner))
   expectedClaims,e=k.ReviewNativeLiabilities(ctx,nil);require.NoError(t,e);require.Len(t,expectedClaims,1)
   require.Equal(t,escrow.NativeDeposit(),a.BankKeeper.GetBalance(ctx,escrow.NativeVault(owner),lock.NativeDenom))
   require.NoError(t,monetary.ReviewNativeCustodyCoverage(candidateDeliveryInventory(a,ctx),expectedClaims))
   require.NoError(t,a.UpgradeKeeper.ScheduleUpgrade(ctx,upgradetypes.Plan{Name:upgradePlan,Height:upgradeHeight}))
  }
  before,e:=ledger.VerifyBlockSettlement(ctx);require.NoError(t,e)
  archiveBefore,pinBefore,e:=ledger.ExportStore(ctx);require.NoError(t,e)
  initial:=candidateDeliveryInventory(a,ctx)
  fee:=authtypes.NewModuleAddress(authtypes.FeeCollectorName)
  feeBefore:=a.BankKeeper.GetBalance(ctx,fee,lock.NativeDenom).Amount
  gasParent:=binary.BigEndian.AppendUint64(nil,1)
  for _,n:=range []uint64{1,100,200}{gasParent=binary.BigEndian.AppendUint64(gasParent,n)}
  ctx.KVStore(key).Set([]byte{0},gasParent)
  writeCandidateBlockGas(ctx,key,monetary.EVMBlockGas{Height:2,Limit:1000000})
  nonce:=func()uint64{return a.AuthKeeper.GetAccount(ctx,sender).GetSequence()}
  for _,revert:=range []bool{false,true}{
   addr,e:=deployCandidateContract(a,ctx,key,sign(nil,candidateInit(candidateMultiRuntime(revert)),nonce()),sender);require.NoError(t,e)
   contracts=append(contracts,addr)
   for i:=0;i<2;i++{
    old:=nonce()
    got,used,e:=executeEVMCandidate(a,ctx,sign(&addr,nil,old),sender,nil,key);require.NoError(t,e);require.Equal(t,revert,got);require.Positive(t,used)
    require.Equal(t,old+1,nonce())
    code,first,e:=readCandidateContract(ctx,key,addr);require.NoError(t,e)
    second,e:=readCandidateSecondSlot(ctx,key,addr,code);require.NoError(t,e)
    if revert{require.Equal(t,common.Hash{},first);require.Equal(t,common.Hash{},second)}else{
     require.Equal(t,common.BytesToHash([]byte{42}),first);require.Equal(t,common.BytesToHash([]byte{7}),second)
    }
   }
   broken,_:=ctx.CacheContext()
   broken.KVStore(key).Delete(candidateContractKey(5,addr))
   _,_,e=executeEVMCandidate(a,broken,sign(&addr,nil,nonce()),sender,nil,key);require.ErrorContains(t,e,"second slot missing")
  }
  // Protected native reserve must not be a VM target.
  reserve:=authtypes.NewModuleAddress(money.ModuleName+"_rarity")
  targetAddr:=common.BytesToAddress(reserve)
  old:=nonce()
  _,_,e=executeEVMCandidate(a,ctx,sign(&targetAddr,nil,old),sender,nil,key);require.ErrorContains(t,e,"protected recipient")
  require.Equal(t,old,nonce())
  after,e:=ledger.VerifyBlockSettlement(ctx);require.NoError(t,e);require.Equal(t,before,after)
  archiveAfter,pinAfter,e:=ledger.ExportStore(ctx);require.NoError(t,e)
  require.Equal(t,archiveBefore,archiveAfter);require.Equal(t,pinBefore,pinAfter)
  expectedGas,e=readCandidateBlockGas(ctx,key);require.NoError(t,e)
  charged:=new(big.Int).Mul(new(big.Int).SetUint64(expectedGas.Used),big.NewInt(3)).String()
  require.NoError(t,monetary.ReviewEVMNativeConservation(initial,candidateDeliveryInventory(a,ctx),[]monetary.EVMNativeTransfer{
   {From:common.Bytes2Hex(sender),To:common.Bytes2Hex(fee),Amount:charged},
  }))
  require.Equal(t,charged,a.BankKeeper.GetBalance(ctx,fee,lock.NativeDenom).Amount.Sub(feeBefore).String())
  expectedNonce=nonce()
  // Direct fixture writes are committed with the next empty ABCI block.
  // Normal emission/distribution still runs at height 3.
  if upgrade{
   require.NoError(t,registerPrivateMonetaryMigration(a,ledger,upgradeHeight,upgradePlan,true))
   require.False(t,a.UpgradeKeeper.HasHandler(upgradePlan),"early successor must not register handler")
  }
  step(3)
  if upgrade{
   pre:=a.NewUncachedContext(false,header(3))
   prior,e:=ledger.VerifyBlockSettlement(pre);require.NoError(t,e)
   require.Error(t,ledger.RequireStateV2(pre))
   versions,e:=a.UpgradeKeeper.GetModuleVersionMap(pre);require.NoError(t,e);require.Equal(t,uint64(1),versions[money.ModuleName])
   require.False(t,a.UpgradeKeeper.HasHandler(upgradePlan),"V1 replay must not register handler")
   step(upgradeHeight)
   require.True(t,a.UpgradeKeeper.HasHandler(upgradePlan),"activate only at scheduled height")
   migrated:=a.NewUncachedContext(false,header(upgradeHeight))
   require.NoError(t,ledger.RequireStateV2(migrated))
   next,e:=ledger.VerifyBlockSettlement(migrated);require.NoError(t,e)
   require.Equal(t,prior.Ordinal+1,next.Ordinal)
   require.Equal(t,prior.ExternalBurned,next.ExternalBurned)
   afterVersions,e:=a.UpgradeKeeper.GetModuleVersionMap(migrated);require.NoError(t,e)
   require.Len(t,afterVersions,len(versions))
   for name,v:=range versions{if name==money.ModuleName{require.Equal(t,uint64(2),afterVersions[name])}else{require.Equal(t,v,afterVersions[name])}}
   done,e:=a.UpgradeKeeper.GetDoneHeight(migrated,upgradePlan);require.NoError(t,e);require.Equal(t,upgradeHeight,done)
   require.Equal(t,expectedNonce,a.AuthKeeper.GetAccount(migrated,sender).GetSequence())
   k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,e)
   claims,e:=k.ReviewNativeLiabilities(migrated,nil);require.NoError(t,e);require.Equal(t,expectedClaims,claims)
   require.NoError(t,monetary.ReviewNativeCustodyCoverage(candidateDeliveryInventory(a,migrated),claims))
   require.Equal(t,escrow.NativeDeposit(),a.BankKeeper.GetBalance(migrated,escrow.NativeVault(owner),lock.NativeDenom))
   require.NoError(t,prepareEVMNetworkBlock(migrated,key))
   bankBefore:=candidateDeliveryInventory(a,migrated)
   chargeBefore:=a.BankKeeper.GetBalance(migrated,fee,lock.NativeDenom).Amount
   for i,addr:=range contracts{
    code,first,e:=readCandidateContract(migrated,key,addr);require.NoError(t,e);require.Equal(t,candidateMultiRuntime(i==1),code)
    second,e:=readCandidateSecondSlot(migrated,key,addr,code);require.NoError(t,e)
    if i==0{require.Equal(t,common.BytesToHash([]byte{42}),first);require.Equal(t,common.BytesToHash([]byte{7}),second)}else{require.Equal(t,common.Hash{},first);require.Equal(t,common.Hash{},second)}
    reverted,used,e:=executeEVMCandidate(a,migrated,sign(&addr,nil,expectedNonce),sender,nil,key);require.NoError(t,e);require.Equal(t,i==1,reverted);require.Positive(t,used)
    expectedNonce++
   }
   charge:=a.BankKeeper.GetBalance(migrated,fee,lock.NativeDenom).Amount.Sub(chargeBefore).String()
   require.NoError(t,monetary.ReviewEVMNativeConservation(bankBefore,candidateDeliveryInventory(a,migrated),[]monetary.EVMNativeTransfer{{From:common.Bytes2Hex(sender),To:common.Bytes2Hex(fee),Amount:charge}}))
   // Shadow the existing full oracle with the incremental reviewer. Keep
   // the full before/after inventory and real Citizen claims as the truth.
   index,e:=monetary.NewNativeCustodyReviewIndex(bankBefore,claims);require.NoError(t,e)
   afterBank:=candidateDeliveryInventory(a,migrated)
   touched:=map[string]string{}
   for _,id:=range []string{common.Bytes2Hex(sender),common.Bytes2Hex(fee)}{v:=afterBank.Balances[id];if v==""{v="0"};touched[id]=v}
   require.NoError(t,index.ApplyTransfers(afterBank.Supply,[]monetary.EVMNativeTransfer{{From:common.Bytes2Hex(sender),To:common.Bytes2Hex(fee),Amount:charge}},touched))
   require.NoError(t,index.Reconcile(afterBank,claims))
   // Persist and reopen a bounded diagnostic segment using the actual
   // migration checkpoint and the observed fee delta. Pins here are
   // local test evidence, not an independently authenticated quorum.
   _,modulePin,e:=ledger.ExportStore(migrated);require.NoError(t,e)
   checkpoint:=monetary.NativeCheckpointIdentity{ChainID:nativeReleaseNetwork,GenesisHash:reviewSHA(genesis),AppHash:common.Bytes2Hex(a.LastCommitID().Hash),StateHeight:upgradeHeight}
   initialReview:=monetary.NativeCheckpointReview{BankIdentity:checkpoint,ClaimsIdentity:checkpoint,State:monetary.NativePrecompileSnapshot{Bank:bankBefore,Claims:claims,ModuleStateHash:modulePin}}
   initialPin,e:=monetary.NativeCheckpointPin(initialReview);require.NoError(t,e)
   entry:=monetary.NativeInvariantEntry{Sequence:1,Previous:initialPin,Supply:afterBank.Supply,Transfers:[]monetary.EVMNativeTransfer{{From:common.Bytes2Hex(sender),To:common.Bytes2Hex(fee),Amount:charge}},Observed:touched}
   head,e:=monetary.NativeInvariantEntryPin(entry);require.NoError(t,e)
   journal:=monetary.NativeInvariantJournal{Initial:initialReview,Entries:[]monetary.NativeInvariantEntry{entry}}
   dir:=t.TempDir();require.NoError(t,os.Chmod(dir,0700));path:=filepath.Join(dir,"custody-invariant.json")
   require.NoError(t,monetary.SaveNativeInvariantJournal(path,journal,checkpoint,initialPin,head,afterBank,claims))
   reopened,e:=monetary.OpenNativeInvariantJournal(path,checkpoint,initialPin,head);require.NoError(t,e)
   require.NoError(t,reopened.Reconcile(afterBank,claims))
   require.Equal(t,escrow.NativeDeposit(),a.BankKeeper.GetBalance(migrated,escrow.NativeVault(owner),lock.NativeDenom))
   expectedGas,e=readCandidateBlockGas(migrated,key);require.NoError(t,e);gasHeight=upgradeHeight
   step(snapshotHeight)
  }
  root=bytes.Clone(a.LastCommitID().Hash)
  committed:=a.NewUncachedContext(false,header(snapshotHeight))
  expectedLedger,e=ledger.VerifyBlockSettlement(committed);require.NoError(t,e)
  expectedBank=candidateDeliveryInventory(a,committed)
  require.Equal(t,expectedNonce,a.AuthKeeper.GetAccount(committed,sender).GetSequence())
  _,e=a.SnapshotManager().Create(uint64(snapshotHeight));require.NoError(t,e)
  list,e:=a.ListSnapshots(&abci.RequestListSnapshots{});require.NoError(t,e);require.Len(t,list.Snapshots,1)
  descriptor=list.Snapshots[0];require.Equal(t,uint64(snapshotHeight),descriptor.Height);require.Positive(t,descriptor.Chunks);require.LessOrEqual(t,descriptor.Chunks,uint32(64))
  total:=0
  for i:=uint32(0);i<descriptor.Chunks;i++{
   r,e:=a.LoadSnapshotChunk(&abci.RequestLoadSnapshotChunk{Height:descriptor.Height,Format:descriptor.Format,Chunk:i});require.NoError(t,e)
   require.NotEmpty(t,r.Chunk);total+=len(r.Chunk);require.LessOrEqual(t,total,64*1024*1024);chunks=append(chunks,bytes.Clone(r.Chunk))
  }
  return nil
 })
 verify:=func(a *App,key *storetypes.KVStoreKey){
  t.Helper()
  info,e:=a.Info(&abci.RequestInfo{});require.NoError(t,e);require.Equal(t,snapshotHeight,info.LastBlockHeight);require.Equal(t,root,info.LastBlockAppHash)
  ctx:=a.NewUncachedContext(false,header(snapshotHeight))
  ledger,e:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,e)
  report,e:=ledger.VerifyBlockSettlement(ctx);require.NoError(t,e);require.Equal(t,expectedLedger,report)
  require.NoError(t,monetary.ReviewEVMNativeConservation(expectedBank,candidateDeliveryInventory(a,ctx),nil))
  require.Equal(t,expectedNonce,a.AuthKeeper.GetAccount(ctx,sender).GetSequence())
  gas,e:=readCandidateBlockGas(ctx.WithBlockHeight(gasHeight),key);require.NoError(t,e);require.Equal(t,expectedGas,gas)
  if upgrade{
   require.NoError(t,ledger.RequireStateV2(ctx))
   versions,e:=a.UpgradeKeeper.GetModuleVersionMap(ctx);require.NoError(t,e);require.Equal(t,uint64(2),versions[money.ModuleName])
   done,e:=a.UpgradeKeeper.GetDoneHeight(ctx,upgradePlan);require.NoError(t,e);require.Equal(t,upgradeHeight,done)
   k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,nativeReleaseNetwork);require.NoError(t,e)
   claims,e:=k.ReviewNativeLiabilities(ctx,nil);require.NoError(t,e);require.Equal(t,expectedClaims,claims)
   require.Equal(t,escrow.NativeDeposit(),a.BankKeeper.GetBalance(ctx,escrow.NativeVault(owner),lock.NativeDenom))
   require.NoError(t,monetary.ReviewNativeCustodyCoverage(candidateDeliveryInventory(a,ctx),claims))
   // Two actual owning keepers, on the same restored local committed root.
   // Rarity has no active reservation in this fixture; do not infer a
   // claim from the reserve alone or invent Creator/Vault/LP obligations.
   rarityClaims,e:=ledger.ReviewRarityLiabilities(ctx);require.NoError(t,e);require.Empty(t,rarityClaims)
   claims,e=k.ReviewNativeLiabilities(ctx,rarityClaims);require.NoError(t,e)
   identity:=monetary.NativeCheckpointIdentity{ChainID:nativeReleaseNetwork,GenesisHash:reviewSHA(genesis),AppHash:common.Bytes2Hex(root),StateHeight:snapshotHeight}
   combined,e:=monetary.ComposeNativeCustodyReview(candidateDeliveryInventory(a,ctx),identity,[]string{"citizen","rarity"},[]monetary.NativeCustodySource{{Identity:identity,Module:"citizen",Claims:claims},{Identity:identity,Module:"rarity",Claims:rarityClaims}})
   require.NoError(t,e);require.Equal(t,expectedClaims,combined)
   // Actual Citizen and Rarity readers at the same restored root.
   // The other three reports are explicit empty fixture observations,
   // NOT evidence of their production completeness.
   sources:=[]monetary.NativeCustodySource{
    {Identity:identity,Module:"citizen",Claims:expectedClaims},
    {Identity:identity,Module:"rarity"},
    {Identity:identity,Module:"creator"},
    {Identity:identity,Module:"vault"},
    {Identity:identity,Module:"liquidity"},
   }
   pinned:=monetary.NativeCheckpointReview{BankIdentity:identity,ClaimsIdentity:identity,State:monetary.NativePrecompileSnapshot{Bank:expectedBank,Claims:expectedClaims,ModuleStateHash:identity.AppHash}}
   pin,e:=monetary.NativeCheckpointPin(pinned);require.NoError(t,e)
   reviewed,e:=ledger.ReviewEconomicCustodyWithRarity(ctx,k,identity,candidateDeliveryInventory(a,ctx),sources,identity.AppHash,pin)
   require.NoError(t,e);require.Equal(t,expectedClaims,reviewed.State.Claims)
   // Even a separately pinned fabricated Rarity liability with bank
   // coverage must fail the exact owning keeper comparison.
   var fabricated monetary.NativeCustodyClaim
   for addr:=range expectedBank.Balances{
    if addr!=expectedClaims[0].Custody&&addr!=expectedClaims[0].Owner {
     fabricated=monetary.NativeCustodyClaim{ID:"rarity/fabricated",Module:"rarity",Custody:addr,Owner:expectedClaims[0].Owner,Units:"1"}
     break
    }
   }
   require.NotEmpty(t,fabricated.ID)
   wrong:=append([]monetary.NativeCustodySource(nil),sources...)
   wrong[1].Claims=[]monetary.NativeCustodyClaim{fabricated}
   wrongPinned:=pinned
   wrongPinned.State.Claims=append(append([]monetary.NativeCustodyClaim(nil),expectedClaims...),fabricated)
   wrongPin,e:=monetary.NativeCheckpointPin(wrongPinned);require.NoError(t,e)
   _,e=ledger.ReviewEconomicCustodyWithRarity(ctx,k,identity,candidateDeliveryInventory(a,ctx),wrong,identity.AppHash,wrongPin)
   require.ErrorContains(t,e,"Rarity claim roster")
   // Empty placeholders are explicitly UNKNOWN, not proof of no debt.
   known,e:=ledger.ReviewKnownEconomicCustody(ctx,k,identity,candidateDeliveryInventory(a,ctx),sources,identity.AppHash,pin)
   require.NoError(t,e);require.Equal(t,expectedClaims,known.Checkpoint.State.Claims)
   require.Equal(t,[]string{"citizen","rarity"},known.VerifiedModules)
   require.Equal(t,[]string{"creator","liquidity","vault"},known.UnverifiedModules)
   for i:=2;i<len(sources);i++{
    unknown:=append([]monetary.NativeCustodySource(nil),sources...)
    row:=fabricated;row.Module=sources[i].Module;row.ID=row.Module+"/fabricated"
    unknown[i].Claims=[]monetary.NativeCustodyClaim{row}
    forged:=pinned;forged.State.Claims=append(append([]monetary.NativeCustodyClaim(nil),expectedClaims...),row)
    forgedPin,e:=monetary.NativeCheckpointPin(forged);require.NoError(t,e)
    rejected,e:=ledger.ReviewKnownEconomicCustody(ctx,k,identity,candidateDeliveryInventory(a,ctx),unknown,identity.AppHash,forgedPin)
    require.ErrorContains(t,e,"unverified native liability source");require.Empty(t,rejected)
   }

  }
  for i,addr:=range contracts{
   code,first,e:=readCandidateContract(ctx,key,addr);require.NoError(t,e);require.Equal(t,candidateMultiRuntime(i==1),code)
   second,e:=readCandidateSecondSlot(ctx,key,addr,code);require.NoError(t,e)
   if i==0{require.Equal(t,common.BytesToHash([]byte{42}),first);require.Equal(t,common.BytesToHash([]byte{7}),second)}else{
    require.Equal(t,common.Hash{},first);require.Equal(t,common.Hash{},second)
   }
  }
 }
 open(target,true,func(a *App,key *storetypes.KVStoreKey)error{
  require.Zero(t,a.LastBlockHeight())
  offer,e:=a.OfferSnapshot(&abci.RequestOfferSnapshot{Snapshot:descriptor,AppHash:root});require.NoError(t,e);require.Equal(t,abci.ResponseOfferSnapshot_ACCEPT,offer.Result)
  damaged:=bytes.Clone(chunks[0]);damaged[0]^=1
  retry,e:=a.ApplySnapshotChunk(&abci.RequestApplySnapshotChunk{Index:0,Chunk:damaged,Sender:"invalid"});require.NoError(t,e);require.Equal(t,abci.ResponseApplySnapshotChunk_RETRY,retry.Result)
  for i,b:=range chunks{
   r,e:=a.ApplySnapshotChunk(&abci.RequestApplySnapshotChunk{Index:uint32(i),Chunk:b,Sender:"valid"});require.NoError(t,e);require.Equal(t,abci.ResponseApplySnapshotChunk_ACCEPT,r.Result)
  }
  verify(a,key);return nil
 })
 open(target,false,func(a *App,key *storetypes.KVStoreKey)error{verify(a,key);return nil})
}
