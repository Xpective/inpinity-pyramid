//go:build p0_integration && migration_binary

package app

import (
 "context"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 "github.com/stretchr/testify/require"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

const migrationBinaryHeight int64=5
const migrationBinaryPlan="p0-binary-monetary-v2"

// This deliberately tests separate processes and real SDK Bank/Upgrade
// storage. It is not a CometBFT network, a production daemon, or a live plan.
func TestP0MigrationBinaryBoundary(t *testing.T){
 phase,dir:=os.Getenv("INPINITY_MIGRATION_PHASE"),os.Getenv("INPINITY_MIGRATION_FIXTURE_DIR")
 require.True(t,filepath.IsAbs(dir)&&strings.HasPrefix(filepath.Base(dir),"inpinity-p0-overlay-"))
 require.Contains(t,[]string{"prepare","upgrade","reopen"},phase)
 if phase=="prepare"{require.Equal(t,"source-v1",migrationBinaryRole)}else{require.Equal(t,"successor-v2",migrationBinaryRole)}
 oldPower,oldDenom:=sdk.DefaultPowerReduction,sdk.DefaultBondDenom
 sdk.DefaultPowerReduction=p0Amount(t,"1");sdk.DefaultBondDenom=p0Denom
 t.Cleanup(func(){sdk.DefaultPowerReduction=oldPower;sdk.DefaultBondDenom=oldDenom})
 require.Empty(t,GetMaccPerms()[minttypes.ModuleName],"requires temporary overlay")
 db,err:=dbm.NewGoLevelDB("migration-fixture",dir,nil);require.NoError(t,err);defer db.Close()
 key:=storetypes.NewKVStoreKey("p0_monetary_fixture")
 receipts:=storetypes.NewKVStoreKey("p0_receipt_fixture")
 evmStore:=storetypes.NewKVStoreKey("evm_contract_candidate_fixture")
 executableStore:=storetypes.NewKVStoreKey("evm_upgrade_execution_fixture")
 replayStore:=storetypes.NewKVStoreKey("economic_replay_migration_fixture")
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:filepath.Join(dir,"home"),"p0-monetary-key":key},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key,receipts,evmStore,replayStore);if migrationExecutableEnabled{b.MountStores(executableStore)}})
 k,err:=money.New(key,a.BankKeeper,money.Config{ChainID:restoreChain,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2});require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC()
 view:=func()sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:a.LastBlockHeight(),Time:start.Add(time.Duration(a.LastBlockHeight())*time.Second)})}
 step:=func(h int64,valHash []byte){
  t.Helper()
  _,err:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),NextValidatorsHash:valHash});require.NoError(t,err)
  _,err=a.Commit();require.NoError(t,err);assertBankSupply(t,a)
 }
 type snapshot struct{
  AppHash,ArchivePin,GenesisRoot,ValidatorHash string
  Height int64
  Settlement money.BlockSettlement
  Versions map[string]uint64
  Fund money.RarityFund
  OtherRowsSHA256 string
  EVMRowsSHA256 string
  EVMLiveSHA256 string
  ReplayRoot string
  ReplayCount uint64
 }
 capture:=func(valHash []byte)snapshot{
  t.Helper();ctx:=view()
  s,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
  raw,pin,err:=k.ExportStore(ctx);require.NoError(t,err)
  var archive money.StoreArchive;require.NoError(t,json.Unmarshal(raw,&archive))
  rows:=[]money.ArchiveRow{}
  for _,row:=range archive.Rows{if string(row.Key)!="state/v1"&&string(row.Key)!="state/v2"{rows=append(rows,row)}}
  // The fixture uses no external burn or reward-allocation writes after
  // scheduling, so all non-state monetary rows must remain identical.
  encoded,err:=json.Marshal(rows);require.NoError(t,err);sum:=sha256.Sum256(encoded)
  v,err:=a.UpgradeKeeper.GetModuleVersionMap(ctx);require.NoError(t,err)
  fund,err:=k.RarityFund(ctx,1);require.NoError(t,err)
  pyramid,err:=a.PyramidKeeper.ReadSlotSnapshot(ctx);require.NoError(t,err)
  root,count:=reviewMigrationCompact(t,a,ctx,replayStore)
  return snapshot{hex.EncodeToString(a.LastCommitID().Hash),pin,hex.EncodeToString(pyramid.Root[:]),hex.EncodeToString(valHash),a.LastBlockHeight(),s,v,fund,hex.EncodeToString(sum[:]),reviewMigrationEVMRows(t,ctx,evmStore),reviewExecutableMigrationEVM(t,a,ctx,executableStore),hex.EncodeToString(root[:]),count}
 }
 save:=func(name string,s snapshot){
  raw,err:=json.Marshal(s);require.NoError(t,err);require.NoError(t,os.WriteFile(filepath.Join(dir,name),raw,0600))
 }
 load:=func(name string)snapshot{
  raw,err:=os.ReadFile(filepath.Join(dir,name));require.NoError(t,err);var s snapshot;require.NoError(t,json.Unmarshal(raw,&s));return s
 }
 if phase=="prepare"{
  require.Zero(t,a.LastBlockHeight())
  config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
  vals,err:=config.ValidatorSet();require.NoError(t,err)
  priv:=secp256k1.GenPrivKey();owner:=sdk.AccAddress(priv.PubKey().Address())
  state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
   []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,priv.PubKey(),0,0)},
   banktypes.Balance{Address:owner.String(),Coins:p0Coins(p0Amount(t,"10"))});require.NoError(t,err)
  var mg minttypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[minttypes.ModuleName],&mg);mg.Params.MintDenom=p0Denom
  state[minttypes.ModuleName]=a.AppCodec().MustMarshalJSON(&mg)
  genesis,_:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
  raw,err:=json.Marshal(state);require.NoError(t,err);params:=*simtestutil.DefaultConsensusParams
  _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,err)
  step(1,vals.Hash());ctx:=view()
  for name:=range money.PermissionPlan(){require.NotNil(t,a.AuthKeeper.GetModuleAccount(ctx,name))}
  require.NoError(t,k.Init(ctx,a.BankKeeper.GetSupply(ctx,p0Denom).Amount))
  step(2,vals.Hash());step(3,vals.Hash());ctx=view()
  // Synthetic eligible slot for this boundary test; canonical Rarity and
  // signed bank sends are independently covered by the existing SDK drill.
  f:=eligibility.Fund{Chain:restoreChain,Root:money.GenesisRoot,BlockHash:strings.Repeat("a",64),Policy:rarity.PolicyV1,Height:2,Ordinal:1,Slot:1}
  receipt:=eligibility.Receipt{Fund:f,Owner:hex.EncodeToString(owner),TxHash:strings.Repeat("b",64),TxIndex:0}
  signedBytes,err:=receipt.SignBytes();require.NoError(t,err)
  sig,err:=priv.Sign(signedBytes);require.NoError(t,err)
  resolver:=p0Resolver{195,eligibility.Observed{Receipt:receipt,PaidFee:sdkmath.OneInt(),FeeDenom:p0Denom,SingleAuthenticatedSigner:true}}
  require.NoError(t,k.ReserveRarity(ctx,resolver,f,sdkmath.OneInt(),p0Amount(t,"2"),10,[]eligibility.Signed{{Receipt:receipt,PublicKey:priv.PubKey().Bytes(),Signature:sig}}))
  require.NoError(t,k.ClaimRarity(ctx,1,receipt.Owner))
  versions,err:=a.UpgradeKeeper.GetModuleVersionMap(ctx);require.NoError(t,err);versions[money.ModuleName]=1
  require.NoError(t,a.UpgradeKeeper.SetModuleVersionMap(ctx,versions))
  require.NoError(t,a.UpgradeKeeper.ScheduleUpgrade(ctx,upgradetypes.Plan{Name:migrationBinaryPlan,Height:migrationBinaryHeight}))
  seedMigrationEVMRows(t,ctx,evmStore)
  seedMigrationCompact(t,ctx,replayStore)
  prepareExecutableMigrationEVM(t,a,ctx,executableStore,owner)
  step(4,vals.Hash())
  pre:=capture(vals.Hash());require.Equal(t,int64(4),pre.Height);require.Equal(t,money.GenesisRoot,pre.GenesisRoot)
  require.Error(t,k.RequireStateV2(view()));save("pre.json",pre)
  return
 }
 pre:=load("pre.json")
 valHash,err:=hex.DecodeString(pre.ValidatorHash);require.NoError(t,err)
 require.NoError(t,installBinaryMigration(a,k))
 if phase=="upgrade"{
  require.Equal(t,pre,capture(valHash),"successor source state differs")
  require.Error(t,k.RequireStateV2(view()))
  step(migrationBinaryHeight,valHash)
  post:=capture(valHash);require.NoError(t,k.RequireStateV2(view()))
  require.Equal(t,pre.GenesisRoot,post.GenesisRoot);require.Equal(t,pre.Fund,post.Fund)
  require.Equal(t,pre.OtherRowsSHA256,post.OtherRowsSHA256)
  require.Equal(t,pre.EVMRowsSHA256,post.EVMRowsSHA256)
  require.Equal(t,pre.ReplayRoot,post.ReplayRoot);require.Equal(t,pre.ReplayCount,post.ReplayCount)
  require.Equal(t,pre.EVMLiveSHA256,post.EVMLiveSHA256)
  require.Equal(t,pre.Settlement.Ordinal+1,post.Settlement.Ordinal)
  require.Equal(t,pre.Settlement.Gross.Add(p0Amount(t,"100")),post.Settlement.Gross)
  require.Equal(t,pre.Settlement.Net.Add(p0Amount(t,"90")),post.Settlement.Net)
  require.Equal(t,pre.Settlement.ExternalBurned,post.Settlement.ExternalBurned)
  require.Len(t,post.Versions,len(pre.Versions))
  for name,v:=range pre.Versions{if name==money.ModuleName{require.Equal(t,uint64(2),post.Versions[name])}else{require.Equal(t,v,post.Versions[name])}}
  done,err:=a.UpgradeKeeper.GetDoneHeight(view(),migrationBinaryPlan);require.NoError(t,err);require.Equal(t,migrationBinaryHeight,done)
  require.Error(t,k.ClaimRarity(view(),1,post.Fund.Claims[0].Owner))
  save("post.json",post)
 }else{
  post:=load("post.json");require.Equal(t,post,capture(valHash),"successor restart differs")
  resumeExecutableMigrationEVM(t,a,view(),executableStore)
  step(migrationBinaryHeight+1,valHash)
  final:=capture(valHash);require.Equal(t,post.GenesisRoot,final.GenesisRoot);require.Equal(t,post.Fund,final.Fund)
  require.Equal(t,post.EVMRowsSHA256,final.EVMRowsSHA256)
  require.Equal(t,post.ReplayRoot,final.ReplayRoot);require.Equal(t,post.ReplayCount,final.ReplayCount)
  if migrationExecutableEnabled{require.NotEqual(t,post.EVMLiveSHA256,final.EVMLiveSHA256)}else{require.Equal(t,post.EVMLiveSHA256,final.EVMLiveSHA256)}
  require.Equal(t,post.OtherRowsSHA256,final.OtherRowsSHA256);require.Equal(t,post.Versions,final.Versions)
  require.Equal(t,post.Settlement.Net.Add(p0Amount(t,"90")),final.Settlement.Net)
  save("reopened.json",final)
 }
}

// Synthetic canonical candidate records only: the existing actual SDK
// two-binary scheduled migration must preserve their bytes. This does
// not execute a deployed EVM contract in either migration binary.
func seedMigrationEVMRows(t *testing.T,ctx sdk.Context,key *storetypes.KVStoreKey){
 t.Helper()
 kv:=ctx.KVStore(key)
 address,err:=hex.DecodeString(strings.Repeat("c",40));require.NoError(t,err)
 hash,err:=hex.DecodeString(strings.Repeat("d",64));require.NoError(t,err)
 code:=[]byte{0x60,42,0x60,0,0x55,0}
 zero:=make([]byte,32);value:=make([]byte,32);value[31]=42
 codeHash:=crypto.Keccak256(code)
 r:=monetary.EVMReceiptReview{ChainID:restoreChain,Height:3,TxIndex:0,TxHash:hex.EncodeToString(hash),EnvelopeHash:strings.Repeat("e",64),Sender:strings.Repeat("a",40),Relayer:strings.Repeat("b",40),Contract:hex.EncodeToString(address),Nonce:0,Kind:"call",Status:"success",CodeHash:hex.EncodeToString(codeHash),SlotBefore:hex.EncodeToString(zero),SlotAfter:hex.EncodeToString(value),GasLimit:100000,GasUsed:43106,FeeCap:"5",TipCap:"2",BasePrice:"1",Fee:"129318"}
 raw,err:=monetary.CanonicalEVMReceipt(r);require.NoError(t,err)
 parent:=binary.BigEndian.AppendUint64(nil,2)
 for _,n:=range []uint64{1,100,200}{parent=binary.BigEndian.AppendUint64(parent,n)}
 gas:=binary.BigEndian.AppendUint64(nil,3)
 for _,n:=range []uint64{1000000,43106}{gas=binary.BigEndian.AppendUint64(gas,n)}
 kv.Set([]byte{0},parent)
 kv.Set([]byte{3},gas)
 kv.Set(append([]byte{1},address...),append(codeHash,code...))
 kv.Set(append([]byte{2},address...),value)
 kv.Set(append([]byte{4},hash...),raw)
}
func reviewMigrationEVMRows(t *testing.T,ctx sdk.Context,key *storetypes.KVStoreKey)string{
 t.Helper()
 kv:=ctx.KVStore(key)
 address,err:=hex.DecodeString(strings.Repeat("c",40));require.NoError(t,err)
 hash,err:=hex.DecodeString(strings.Repeat("d",64));require.NoError(t,err)
 code:=kv.Get(append([]byte{1},address...));require.Greater(t,len(code),32)
 require.Equal(t,code[:32],crypto.Keccak256(code[32:]))
 slot:=kv.Get(append([]byte{2},address...));require.Len(t,slot,32)
 receipt,err:=monetary.DecodeEVMReceipt(kv.Get(append([]byte{4},hash...)));require.NoError(t,err)
 require.Equal(t,hex.EncodeToString(hash),receipt.TxHash)
 require.Equal(t,hex.EncodeToString(address),receipt.Contract)
 require.Equal(t,hex.EncodeToString(slot),receipt.SlotAfter)
 require.Equal(t,hex.EncodeToString(code[:32]),receipt.CodeHash)
 require.Len(t,kv.Get([]byte{0}),32);require.Len(t,kv.Get([]byte{3}),24)
 it:=kv.Iterator(nil,nil);defer func(){require.NoError(t,it.Close())}()
 h:=sha256.New();h.Write([]byte("inpinity.evm-candidate-migration-rows.v1"))
 count:=0
 for ;it.Valid();it.Next(){
  require.NoError(t,it.Error());count++;require.LessOrEqual(t,count,5)
  k,v:=it.Key(),it.Value()
  require.LessOrEqual(t,len(k),33);require.LessOrEqual(t,len(v),4096)
  h.Write(binary.BigEndian.AppendUint64(nil,uint64(len(k))));h.Write(k)
  h.Write(binary.BigEndian.AppendUint64(nil,uint64(len(v))));h.Write(v)
 }
 require.Equal(t,5,count)
 return hex.EncodeToString(h.Sum(nil))
}


// Synthetic historical identities for the actual two-binary scheduled SDK
// migration. The separate signed source fixtures verify real payment and
// burn evidence; these records test persistence, not source authorization.
func migrationCompactRoster()[]replay.Record{
 kinds:=[]string{"burn","creator-funding","claim-keeper-close","claim-journal-close"}
 records:=make([]replay.Record,0,len(kinds))
 for _,kind:=range kinds{
  evidence:=sha256.Sum256([]byte("inpinity.migration.fixture/evidence/"+kind))
  if strings.HasPrefix(kind,"claim-"){evidence=sha256.Sum256([]byte("inpinity.migration.fixture/closure-pair"))}
  records=append(records,replay.Record{Kind:kind,ID:sha256.Sum256([]byte("inpinity.migration.fixture/identity/"+kind)),Evidence:evidence})
 }
 return records
}
func seedMigrationCompact(t *testing.T,ctx sdk.Context,key *storetypes.KVStoreKey){
 t.Helper()
 cache,write:=ctx.CacheContext()
 require.NoError(t,replay.InitCompactStore(cache.KVStore(key)))
 root,n:=replay.EmptyRoot(),uint64(0)
 for _,record:=range migrationCompactRoster(){var err error;root,n,err=replay.StageCompactInsert(cache.KVStore(key),root,n,record);require.NoError(t,err)}
 require.EqualValues(t,4,n);write()
}
func reviewMigrationCompact(t *testing.T,a *App,ctx sdk.Context,key *storetypes.KVStoreKey)(replay.Hash,uint64){
 t.Helper()
 roster:=migrationCompactRoster();reference,err:=replay.BuildCompactArchive(roster);require.NoError(t,err)
 root,count,err:=replay.CompactStoreRoot(ctx.KVStore(key));require.NoError(t,err)
 require.Equal(t,reference.Root(),root);require.EqualValues(t,len(roster),count)
 visit:=func(f func([]byte,[]byte)error)error{
  it:=ctx.KVStore(key).Iterator(nil,nil);defer it.Close()
  for ;it.Valid();it.Next(){if err:=f(it.Key(),it.Value());err!=nil{return err}}
  return nil
 }
 require.NoError(t,replay.ReviewCompactStore(ctx.KVStore(key),root,roster,visit))
 commit:=a.LastCommitID();require.Equal(t,ctx.BlockHeight(),commit.Version)
 proofKey:=replay.CompactRootProofKey()
 response,err:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+key.Name()+"/key",Data:proofKey,Height:commit.Version,Prove:true})
 require.NoError(t,err);require.Zero(t,response.Code,response.Log);require.Equal(t,commit.Version,response.Height)
 row:=money.MonetaryStateValue{Key:response.Key,Value:response.Value,Proof:response.ProofOps}
 require.NoError(t,replay.VerifyCompactRootMembership(commit.Hash,key.Name(),root,count,row))
 require.Error(t,replay.VerifyCompactRootMembership(commit.Hash,key.Name(),root,count+1,row))
 stale:=root;stale[0]^=1
 require.Error(t,replay.VerifyCompactRootMembership(commit.Hash,key.Name(),stale,count,row))
 wrongStore:="wrong_replay_fixture"
 require.Error(t,replay.VerifyCompactRootMembership(commit.Hash,wrongStore,root,count,row))
 for _,record:=range roster{
  proof,err:=replay.CompactStoreProof(ctx.KVStore(key),root,record);require.NoError(t,err);require.True(t,replay.Verify(root,record,proof))
  record.Evidence[0]^=1
  child,_:=ctx.CacheContext()
  _,_,err=replay.StageCompactInsert(child.KVStore(key),root,count,record);require.Error(t,err)
 }
 require.NoError(t,replay.ReviewCompactStore(ctx.KVStore(key),root,roster,visit))
 return root,count
}
