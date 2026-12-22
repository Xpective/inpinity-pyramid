//go:build p0_integration && migration_binary

package app

import (
 "crypto/sha256"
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
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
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
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:filepath.Join(dir,"home"),"p0-monetary-key":key},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key,receipts)})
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
  return snapshot{hex.EncodeToString(a.LastCommitID().Hash),pin,hex.EncodeToString(pyramid.Root[:]),hex.EncodeToString(valHash),a.LastBlockHeight(),s,v,fund,hex.EncodeToString(sum[:])}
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
  step(migrationBinaryHeight+1,valHash)
  final:=capture(valHash);require.Equal(t,post.GenesisRoot,final.GenesisRoot);require.Equal(t,post.Fund,final.Fund)
  require.Equal(t,post.OtherRowsSHA256,final.OtherRowsSHA256);require.Equal(t,post.Versions,final.Versions)
  require.Equal(t,post.Settlement.Net.Add(p0Amount(t,"90")),final.Settlement.Net)
  save("reopened.json",final)
 }
}
