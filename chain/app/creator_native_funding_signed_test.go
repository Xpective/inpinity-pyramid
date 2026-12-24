package app

import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "math/rand"
 "strings"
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
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/keeper"
)

// Real signed SDK messages, BankKeeper, ABCI commits and snapshot image;
// disposable ordinary app with synthetic funds, no chaind routes.
func TestSignedNativeDraftFundingRecovery(t *testing.T){
 ownerKey,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner,peer:=sdk.AccAddress(ownerKey.PubKey().Address()),sdk.AccAddress(peerKey.PubKey().Address())
 cfg:=creator.DraftFundingConfig{ChainID:restoreChain,Destination:peer,Minimum:"100"}
 fundingKey,approvalKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 authorities:=creator.LaunchEvidenceAuthorities{FundingReviewer:hex.EncodeToString(fundingKey.PubKey().Address()),ApprovalReviewer:hex.EncodeToString(approvalKey.PubKey().Address())}
 start:=time.Unix(1700000000,0).UTC()
 last:=start
 open:=func(db dbm.DB)(*App,creator.Keeper,factory.Keeper){
  t.Helper()
  t.Cleanup(func(){require.NoError(t,db.Close())})
  claims:=creator.Keeper{Store:creator.Store{Key:storetypes.NewKVStoreKey(creator.ModuleName)}}
  factoryKey:=storetypes.NewKVStoreKey(factory.ModuleName)
  a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(claims.Store.Key,factoryKey)})
  tokens,e:=factory.New(factoryKey,a.BankKeeper,claims,escrow.Keeper{},restoreChain);require.NoError(t,e)
  fixtureServer{escrow.Keeper{},claims}.registerWithLaunch(a,func(ctx sdk.Context,addr sdk.AccAddress,name,units string)error{
   _,e:=claims.FundDraftFromSDK(ctx,a.BankKeeper,cfg,addr,name,units);return e
  },func(ctx sdk.Context,addr sdk.AccAddress,intent access.LaunchIntent,funding,approval creator.SignedLaunchEvidence)error{
   _,e:=tokens.RegisterSignedPublicFixture(ctx,claims.Store,cfg,addr,intent,authorities,funding,approval);return e
  })
  return a,claims,tokens
 }
 db:=dbm.NewMemDB()
 a,claims,tokens:=open(db)
 startup:=simtestutil.DefaultStartUpConfig();defer startup.DB.Close()
 vals,e:=startup.ValidatorSet();require.NoError(t,e)
 native:=func(n int64)sdk.Coin{return sdk.NewInt64Coin(lock.NativeDenom,n)}
 state,e:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
  []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,ownerKey.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
  banktypes.Balance{Address:owner.String(),Coins:sdk.NewCoins(native(1000))},
  banktypes.Balance{Address:peer.String(),Coins:sdk.NewCoins(native(1))})
 require.NoError(t,e)
 genesis,expected:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,e:=json.Marshal(state);require.NoError(t,e)
 pin:=sha256.Sum256(raw);cfg.GenesisHash=hex.EncodeToString(pin[:])
 params:=*simtestutil.DefaultConsensusParams
 _,e=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,e)
 view:=func()sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:a.LastBlockHeight(),Time:last})}
 step:=func(h int64,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper()
  last=start.Add(time.Duration(h)*time.Second)
  res,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:last,NextValidatorsHash:vals.Hash(),Txs:txs})
  require.NoError(t,e);require.Len(t,res.TxResults,len(txs))
  _,e=a.Commit();require.NoError(t,e);assertBankSupply(t,a);return res.TxResults
 }
 step(1)
 mod:=creator.AppModule{Store:claims.Store};mod.InitGenesis(view(),nil,mod.DefaultGenesis(nil))
 supply:=a.BankKeeper.GetSupply(view(),lock.NativeDenom)
 check:=func(o,p int64){
  t.Helper();require.Equal(t,native(o),a.BankKeeper.GetBalance(view(),owner,lock.NativeDenom))
  require.Equal(t,native(p),a.BankKeeper.GetBalance(view(),peer,lock.NativeDenom))
  require.Equal(t,supply,a.BankKeeper.GetSupply(view(),lock.NativeDenom))
 }
 sign:=func(key *secp256k1.PrivKey,addr sdk.AccAddress,msgs ...sdk.Msg)[]byte{
  t.Helper()
  acc:=a.AuthKeeper.GetAccount(view(),addr);require.NotNil(t,acc)
  tx,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)),a.TxConfig(),msgs,nil,1000000,restoreChain,
   []uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key);require.NoError(t,e)
  bz,e:=a.TxConfig().TxEncoder()(tx);require.NoError(t,e);return bz
 }
 tx:=func(msgs ...sdk.Msg)[]byte{return sign(ownerKey,owner,msgs...)}
 draft:=&MsgStartCreatorProject{Owner:owner.String(),Name:"pitrone"}
 fund:=&MsgFundCreatorDraft{Owner:owner.String(),Name:"pitrone",Units:"100"}
 success:=func(h int64,bz []byte){t.Helper();out:=step(h,bz)[0];require.Zero(t,out.Code,out.Log)}
 fail:=func(h int64,bz []byte){t.Helper();require.NotZero(t,step(h,bz)[0].Code)}
 success(2,tx(draft))
 sourcePin,e:=tokens.ReviewLaunchIndexSource(view());require.NoError(t,e)
 require.NoError(t,tokens.InstallLaunchIndex(view(),2,sourcePin))
 initial,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 fail(3,sign(peerKey,owner,fund));check(1000,1)
 bad:=*fund;bad.Units="1001";fail(4,tx(&bad));check(1000,1)
 bad=*fund;bad.Units="99";fail(5,tx(&bad));check(1000,1)
 // First message transfers funds and records evidence, second fails.
 // SDK transaction rollback must discard both; ante sequence can advance.
 fail(6,tx(fund,draft));check(1000,1)
 after,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,initial,after)
 signed:=tx(fund)
 success(7,signed);check(900,101)
 origin,e:=claims.Store.ReviewProjectOrigin(view(),owner,"pitrone",access.OriginPublic,cfg.GenesisHash);require.NoError(t,e)
 hash:=sha256.Sum256(signed)
 allocation:=access.NativeFundingAllocation{ChainID:restoreChain,GenesisHash:cfg.GenesisHash,TxHash:hex.EncodeToString(hash[:]),MsgIndex:0,TransferIndex:0,
  Source:hex.EncodeToString(owner),Destination:hex.EncodeToString(peer),Denom:lock.NativeDenom,Units:"100",Height:7}
 id,e:=access.FundingAllocationID(allocation);require.NoError(t,e)
 _,e=claims.Store.ReviewDraftFunding(view(),cfg,owner,"pitrone",id);require.Error(t,e)
 fail(8,signed);check(900,101)
 record,e:=claims.Store.ReviewDraftFunding(view(),cfg,owner,"pitrone",id);require.NoError(t,e)
 require.Equal(t,origin,record.Origin);require.Equal(t,allocation,record.Allocation)
 _,e=claims.Store.ReviewDraftFunding(view(),cfg,peer,"pitrone",id);require.Error(t,e)
 other:=cfg;other.GenesisHash=hex.EncodeToString(make([]byte,32))
 _,e=claims.Store.ReviewDraftFunding(view(),other,owner,"pitrone",id);require.Error(t,e)
 // A plain bank transfer does not create dedicated project evidence.
 success(9,tx(banktypes.NewMsgSend(owner,peer,sdk.NewCoins(native(10)))));check(890,111)
 exported,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 var g creator.Genesis;require.NoError(t,json.Unmarshal(exported,&g));require.Len(t,g.DraftFunding,1)
 _,e=claims.Store.Project(view(),"pitrone");require.Error(t,e)
 denom:="factory/"+hex.EncodeToString(owner)+"/pitrone"
 require.True(t,a.BankKeeper.GetSupply(view(),denom).IsZero())
 // The public review consumes no state and needs no claim or Citizen.
 intent:=access.LaunchIntent{Terms:access.LaunchTerms{Origin:origin,Subdenom:"pitrone",Denom:denom,Cap:"1000000",Decimals:6,Operation:strings.Repeat("c",64),ValidUntilHeight:18},
  FundingRef:id,ApprovalRef:strings.Repeat("d",64)}
 terms,e:=access.LaunchTermsPin(intent.Terms);require.NoError(t,e)
 attest:=func(key *secp256k1.PrivKey,role,ref string,height uint64)creator.SignedLaunchEvidence{
  t.Helper()
  statement:=creator.LaunchEvidenceStatement{Domain:creator.LaunchEvidenceVersion,Role:role,TermsPin:terms,Reference:ref,ObservedHeight:height}
  raw,e:=statement.SignBytes();require.NoError(t,e)
  sig,e:=key.Sign(raw);require.NoError(t,e)
  return creator.SignedLaunchEvidence{Statement:statement,PublicKey:key.PubKey().Bytes(),Signature:sig}
 }
 funding:=attest(fundingKey,creator.LaunchFundingRole,id,8)
 approval:=attest(approvalKey,creator.LaunchApprovalRole,intent.ApprovalRef,8)
 review:=func()(factory.PublicLaunchReview,error){return tokens.ReviewPublicLaunch(view(),claims.Store,cfg,owner,intent,authorities,funding,approval)}
 ready,e:=review();require.NoError(t,e)
 require.Zero(t,ready.PriorLaunches)
 require.EqualValues(t,4,ready.PortfolioPreview.Version)
 require.Len(t,ready.PortfolioPreview.Rows,1)
 require.Empty(t,ready.PortfolioPreview.BySlot)
 require.Equal(t,denom,ready.PortfolioPreview.ByName["pitrone"])
 projected:=ready.PortfolioPreview.Rows[0]
 require.Nil(t,projected.Pyramid)
 require.NotNil(t,projected.Public)
 require.Equal(t,intent,projected.Public.Intent)
 require.Equal(t,ready.Charter.Record,projected.Charter)
 require.Equal(t,access.OriginPublic,ready.Charter.Origin.Kind)
 require.Zero(t,ready.Charter.Origin.Slot);require.Empty(t,ready.Charter.Origin.PyramidRoot)
 require.Equal(t,record,ready.Charter.Funding)
 require.Equal(t,allocation,ready.Evidence.Allocation)
 require.Equal(t,"0",ready.Charter.Record.GrossMinted)
 for _,change:=range []func(*access.LaunchIntent){
  func(x *access.LaunchIntent){x.Terms.Cap="1000001"},
  func(x *access.LaunchIntent){x.Terms.Decimals++},
  func(x *access.LaunchIntent){x.Terms.Origin.Project="other"},
  func(x *access.LaunchIntent){x.Terms.Origin.GenesisHash=strings.Repeat("e",64)},
  func(x *access.LaunchIntent){x.FundingRef=strings.Repeat("e",64)},
 }{
  candidate:=intent;change(&candidate)
  _,e=tokens.ReviewPublicLaunch(view(),claims.Store,cfg,owner,candidate,authorities,funding,approval);require.Error(t,e)
 }
 _,e=tokens.ReviewPublicLaunch(view(),claims.Store,cfg,peer,intent,authorities,funding,approval);require.Error(t,e)
 early:=attest(fundingKey,creator.LaunchFundingRole,id,6)
 _,e=tokens.ReviewPublicLaunch(view(),claims.Store,cfg,owner,intent,authorities,early,approval);require.Error(t,e)
 _,e=tokens.ReviewPublicLaunch(view(),claims.Store,cfg,owner,intent,authorities,funding,creator.SignedLaunchEvidence{});require.Error(t,e)
 _,e=tokens.ReviewPublicLaunch(view().WithBlockHeight(19),claims.Store,cfg,owner,intent,authorities,funding,approval);require.Error(t,e)
 again,e:=review();require.NoError(t,e);require.Equal(t,ready,again)
 history,e:=tokens.ReviewLaunchHistory(view(),owner);require.NoError(t,e);require.Empty(t,history.Registrations)
 _,e=tokens.Operation(view(),intent.Terms.Operation);require.Error(t,e)
 unchanged,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,exported,unchanged)
 check(890,111)
 image:=recoveryImage(t,db)
 restored,e:=restoreImage(image,sha256.Sum256(image));require.NoError(t,e)
 a,claims,tokens=open(restored)
 require.EqualValues(t,9,a.LastBlockHeight());check(890,111)
 got,e:=claims.Store.ReviewDraftFunding(view(),cfg,owner,"pitrone",id);require.NoError(t,e);require.Equal(t,record,got)
 recovered,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,exported,recovered)
 recoveredReview,e:=review();require.NoError(t,e);require.Equal(t,ready,recoveredReview)
 require.NoError(t,tokens.AuditLaunchIndex(view()))
 // Explicit pinned V3/V4 installation in the disposable host fixture.
 creatorPin:=func()string{t.Helper();raw,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);h:=sha256.Sum256(raw);return hex.EncodeToString(h[:])}
 require.NoError(t,claims.Store.InstallPortfolioIndex(view(),9,creatorPin()))
 require.NoError(t,claims.Store.InstallMultiRegistry(view(),9,creatorPin()))
 require.NoError(t,claims.Store.InstallUnifiedPortfolio(view(),9,creatorPin()))
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 beforeLaunch,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 register:=func(ctx sdk.Context)(factory.State,error){return tokens.RegisterPublicFixture(ctx,claims.Store,cfg,owner,intent,authorities,funding,approval)}
 // Isolated staging without the factory is detected as an orphan.
 orphan,_:=view().CacheContext()
 require.NoError(t,claims.Store.StagePublicCharterFixture(orphan,cfg,owner,intent,authorities,funding,approval))
 require.Error(t,tokens.AuditPublicRegistrations(orphan,claims.Store))
 // Both writes in an outer transaction cache disappear on abandonment.
 abandoned,_:=view().CacheContext()
 staged,e:=register(abandoned);require.NoError(t,e)
 require.NoError(t,tokens.AuditPublicRegistrations(abandoned,claims.Store))
 _,e=tokens.State(view(),denom);require.Error(t,e)
 afterAbandon,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,beforeLaunch,afterAbandon)
 // The actual public registration must now pass the SDK ante handler
 // and be signed by the wallet over the exact intent and attestations.
 encode:=func(v any)string{t.Helper();raw,e:=json.Marshal(v);require.NoError(t,e);return string(raw)}
 launch:=&MsgRegisterPublicProject{Owner:owner.String(),IntentJson:encode(intent),FundingJson:encode(funding),ApprovalJson:encode(approval)}
 assertUnregistered:=func(){
  t.Helper()
  _,e:=tokens.State(view(),denom);require.Error(t,e)
  _,e=tokens.Operation(view(),intent.Terms.Operation);require.Error(t,e)
  rows,e:=claims.Store.PublicCharterRecords(view());require.NoError(t,e);require.Empty(t,rows)
  h,e:=tokens.ReviewLaunchHistory(view(),owner);require.NoError(t,e);require.Empty(t,h.Registrations)
  raw,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,beforeLaunch,raw)
  require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
  check(890,111)
 }
 fail(10,sign(peerKey,owner,launch));assertUnregistered()
 foreign:=*launch;foreign.Owner=peer.String()
 fail(11,sign(peerKey,peer,&foreign));assertUnregistered()
 altered:=intent;altered.Terms.Cap="1000001"
 badLaunch:=*launch;badLaunch.IntentJson=encode(altered)
 fail(12,tx(&badLaunch));assertUnregistered()
 badLaunch=*launch;badLaunch.IntentJson=" "+launch.IntentJson
 fail(13,tx(&badLaunch));assertUnregistered()
 badLaunch=*launch;badLaunch.ApprovalJson=encode(creator.SignedLaunchEvidence{})
 fail(14,tx(&badLaunch));assertUnregistered()
 // A later duplicate draft fails after successful registration handler.
 // Require its error text, not just nonzero code, to establish the
 // registration message reached success before transaction rollback.
 multi:=step(15,tx(launch,draft))[0]
 require.NotZero(t,multi.Code)
 require.Contains(t,multi.Log,"draft already exists")
 assertUnregistered()
 expectedReview,e:=tokens.ReviewPublicLaunch(view().WithBlockHeight(16).WithBlockTime(start.Add(16*time.Second)),claims.Store,cfg,owner,intent,authorities,funding,approval)
 require.NoError(t,e)
 signedLaunch:=tx(launch)
 success(16,signedLaunch)
 registered,e:=tokens.State(view(),denom);require.NoError(t,e);require.Equal(t,staged,registered)
 require.Equal(t,factory.PublicSchema,registered.Schema)
 require.Empty(t,registered.Root);require.Zero(t,registered.Slot)
 require.Equal(t,"0",registered.Record.GrossMinted)
 receipt,e:=tokens.Operation(view(),intent.Terms.Operation);require.NoError(t,e)
 require.NotNil(t,receipt.Funding)
 require.NotNil(t,receipt.Funding.Registration)
 registrationHash:=sha256.Sum256(signedLaunch)
 intentPin,e:=access.LaunchIntentPin(intent);require.NoError(t,e)
 position:=factory.SignedRegistrationPosition{Version:factory.SignedRegistrationVersion,ChainID:restoreChain,GenesisHash:cfg.GenesisHash,
  TxHash:hex.EncodeToString(registrationHash[:]),Actor:hex.EncodeToString(owner),IntentPin:intentPin,Height:16,TxIndex:0,MsgIndex:0}
 expectedEvidence:=ready.Evidence
 expectedEvidence.Registration=&position
 require.Equal(t,&expectedEvidence,receipt.Funding)
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 idx,e:=claims.Store.InstalledUnifiedPortfolio(view());require.NoError(t,e)
 require.Equal(t,expectedReview.PortfolioPreview,idx)
 require.EqualValues(t,16,receipt.Height)
 require.EqualValues(t,16,idx.Rows[idx.ByDenom[denom]].Public.RegisteredHeight)
 fail(17,signedLaunch)
 _,e=register(view());require.Error(t,e)
 _,e=tokens.Execute(view(),owner,strings.Repeat("f",64),denom,"mint","1");require.Error(t,e)
 check(890,111);require.True(t,a.BankKeeper.GetSupply(view(),denom).IsZero())
 // Signed registration is already committed. Advance beyond expiry and
 // verify immutable receipt and both stores after database recovery.
 step(18);step(19)
 committed,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 image=recoveryImage(t,restored)
 finalDB,e:=restoreImage(image,sha256.Sum256(image));require.NoError(t,e)
 a,claims,tokens=open(finalDB)
 require.EqualValues(t,19,a.LastBlockHeight());check(890,111)
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 actual,e:=tokens.State(view(),denom);require.NoError(t,e);require.Equal(t,registered,actual)
 historical,e:=tokens.Operation(view(),intent.Terms.Operation);require.NoError(t,e);require.Equal(t,receipt,historical)
 recovered,e=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,committed,recovered)
 history,e=tokens.ReviewLaunchHistory(view(),owner);require.NoError(t,e);require.Len(t,history.Registrations,1)
 require.Error(t,tokens.ReviewNextLaunch(view(),owner,true,true))
 require.True(t,a.BankKeeper.GetSupply(view(),denom).IsZero())
 pyramid,_:=exportPyramidGenesis(t,a);assertProductionGenesisEquivalent(t,expected,pyramid)
}
