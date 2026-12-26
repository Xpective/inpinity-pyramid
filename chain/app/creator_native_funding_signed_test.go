package app

import(
 "crypto/sha256"
 "encoding/binary"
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
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/fundingproof"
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
 var shift time.Duration
 // Keep the accepted first-launch budget. The expanded fixture exercises
 // multiple full Creator/index reconciliations with additional projects.
 // The higher ceiling is a TEST bound, not a production gas schedule.
 const firstLaunchGasBudget uint64=1000000
 const multiLaunchGasBudget uint64=5000000
 gasBudget:=firstLaunchGasBudget
 principal:=escrow.NativeDeposit()
 vault:=escrow.NativeVault(owner)
 var factoryStoreKey *storetypes.KVStoreKey
 var reviewBank sendReviewBank
 supplyProfile:=false
 open:=func(db dbm.DB)(*App,creator.Keeper,factory.Keeper,escrow.Keeper){
  t.Helper()
  t.Cleanup(func(){require.NoError(t,db.Close())})
  claims:=creator.Keeper{Store:creator.Store{Key:storetypes.NewKVStoreKey(creator.ModuleName)}}
  factoryKey:=storetypes.NewKVStoreKey(factory.ModuleName)
  factoryStoreKey=factoryKey
  reviewKey:=storetypes.NewKVStoreKey(sendReviewStore)
  citizenKey:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  options:=simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()}
  mount:=func(b *baseapp.BaseApp){b.MountStores(claims.Store.Key,factoryKey,citizenKey,reviewKey)}
  var a *App
  if supplyProfile{
   a=newAppWithConfig(log.NewNopLogger(),db,true,options,publicSupplyFixtureConfig(),baseapp.SetChainID(restoreChain),mount)
  }else{
   a=New(log.NewNopLogger(),db,true,options,baseapp.SetChainID(restoreChain),mount)
  }
  reviewBank=sendReviewBank{NativeBank:a.BankKeeper,key:reviewKey,chain:restoreChain,purpose:"citizen"}
  creatorBank:=reviewBank;creatorBank.purpose="creator"
  deposits,e:=escrow.NewNativeFixture(citizenKey,reviewBank,restoreChain);require.NoError(t,e)
  var factoryBank factory.Bank=a.BankKeeper
  if supplyProfile{factoryBank=newPublicSupplyFixtureBank(a,hex.EncodeToString(owner))}
  tokens,e:=factory.New(factoryKey,factoryBank,claims,deposits,restoreChain);require.NoError(t,e)
  if a.LastBlockHeight()>0{a.BankKeeper.AppendSendRestriction(deposits.Observe)}
  fixtureServer{deposits,claims}.registerWithLifecycle(a,func(ctx sdk.Context,addr sdk.AccAddress,name,units string)error{
   _,e:=claims.FundDraftFromSDK(ctx,creatorBank,cfg,addr,name,units);return e
  },func(ctx sdk.Context,addr sdk.AccAddress,intent access.LaunchIntent,funding,approval creator.SignedLaunchEvidence)error{
   _,e:=tokens.RegisterSignedPublicFixture(ctx,claims.Store,cfg,addr,intent,authorities,funding,approval);return e
  },func(ctx sdk.Context,addr sdk.AccAddress,denom,action,units string)error{
   if supplyProfile{
    _,e:=tokens.ExecuteSignedPublicSupplyFixture(ctx,claims.Store,addr,denom,action,units);return e
   }
   _,e:=tokens.ExecuteSignedPublicStatusFixture(ctx,claims.Store,addr,denom,action,units);return e
  })
  return a,claims,tokens,deposits
 }
 db:=dbm.NewMemDB()
 a,claims,tokens,deposits:=open(db)
 startup:=simtestutil.DefaultStartUpConfig();defer startup.DB.Close()
 vals,e:=startup.ValidatorSet();require.NoError(t,e)
 native:=func(n int64)sdk.Coin{return sdk.NewInt64Coin(lock.NativeDenom,n)}
 state,e:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
  []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,ownerKey.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
  banktypes.Balance{Address:owner.String(),Coins:sdk.NewCoins(principal.Add(native(1000)))},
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
  last=start.Add(time.Duration(h)*time.Second+shift)
  res,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:last,NextValidatorsHash:vals.Hash(),Txs:txs})
  require.NoError(t,e);require.Len(t,res.TxResults,len(txs))
  for i,out:=range res.TxResults{
   t.Logf("public launch fixture: height=%d tx=%d code=%d gas_used=%d gas_wanted=%d",h,i,out.Code,out.GasUsed,out.GasWanted)
   if out.Code==0{
    require.Positive(t,out.GasWanted)
    require.LessOrEqual(t,out.GasUsed,out.GasWanted)
   }
  }
  _,e=a.Commit();require.NoError(t,e);assertBankSupply(t,a);return res.TxResults
 }
 step(1)
 require.NoError(t,deposits.InitNativeFixture(view()))
 a.BankKeeper.AppendSendRestriction(deposits.Observe)
 mod:=creator.AppModule{Store:claims.Store};mod.InitGenesis(view(),nil,mod.DefaultGenesis(nil))
 supply:=a.BankKeeper.GetSupply(view(),lock.NativeDenom)
 check:=func(o,p int64){
  t.Helper();require.Equal(t,principal.Add(native(o)),a.BankKeeper.GetBalance(view(),owner,lock.NativeDenom))
  require.Equal(t,native(p),a.BankKeeper.GetBalance(view(),peer,lock.NativeDenom))
  require.Equal(t,supply,a.BankKeeper.GetSupply(view(),lock.NativeDenom))
 }
 sign:=func(key *secp256k1.PrivKey,addr sdk.AccAddress,msgs ...sdk.Msg)[]byte{
  t.Helper()
  acc:=a.AuthKeeper.GetAccount(view(),addr);require.NotNil(t,acc)
  tx,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)),a.TxConfig(),msgs,nil,gasBudget,restoreChain,
   []uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key);require.NoError(t,e)
  bz,e:=a.TxConfig().TxEncoder()(tx);require.NoError(t,e);return bz
 }
 tx:=func(msgs ...sdk.Msg)[]byte{return sign(ownerKey,owner,msgs...)}
 draft:=&MsgStartCreatorProject{Owner:owner.String(),Name:"pitrone"}
 fund:=&MsgFundCreatorDraft{Owner:owner.String(),Name:"pitrone",Units:"100"}
 success:=func(h int64,bz []byte)*abci.ExecTxResult{t.Helper();out:=step(h,bz)[0];require.Zero(t,out.Code,out.Log);return out}
 fail:=func(h int64,bz []byte)*abci.ExecTxResult{
  t.Helper()
  out:=step(h,bz)[0]
  require.NotZero(t,out.Code)
  require.NotContains(t,out.Log,"out of gas","expected an admission/transaction rejection, not an exhausted gas meter")
  return out
 }
 success(2,tx(draft))
 sourcePin,e:=tokens.ReviewLaunchIndexSource(view());require.NoError(t,e)
 require.NoError(t,tokens.InstallLaunchIndex(view(),2,sourcePin))
 executionPin,e:=tokens.ReviewExecutionPointSource(view());require.NoError(t,e)
 require.NoError(t,tokens.InstallExecutionPoints(view(),2,executionPin))
 initial,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 fail(3,sign(peerKey,owner,fund));check(1000,1)
 bad:=*fund;bad.Units=principal.Add(native(1001)).Amount.String();fail(4,tx(&bad));check(1000,1)
 bad=*fund;bad.Units="99";fail(5,tx(&bad));check(1000,1)
 // First message transfers funds and records evidence, second fails.
 // SDK transaction rollback must discard both; ante sequence can advance.
 _,preFailureBank,_:=provenFixtureInventory(t,a,view(),cfg.GenesisHash)
 fail(6,tx(fund,draft));check(1000,1)
 fundingStart,unpaidBank,unpaidProof:=provenFixtureInventory(t,a,view(),cfg.GenesisHash)
 require.Equal(t,preFailureBank,unpaidBank)
 require.NoError(t,reviewBank.audit(view(),sendReviewHead{}))
 after,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,initial,after)
 fundingPoint:=func(id monetary.NativeCheckpointIdentity,bank monetary.EVMNativeSnapshot)monetary.NativeCheckpointReview{
  t.Helper()
  ctx:=view()
  require.Equal(t,id.StateHeight,ctx.BlockHeight())
  rows,err:=deposits.ReviewNativeLiabilities(ctx,nil);require.NoError(t,err);require.Empty(t,rows)
  historyPin:=sha256.Sum256(ctx.KVStore(deposits.Key).Get(owner))
  return monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,Claims:rows,ModuleStateHash:hex.EncodeToString(historyPin[:])}}
 }
 startPoint:=fundingPoint(fundingStart,unpaidBank)
 signed:=tx(fund)
 paidResult:=success(7,signed);check(900,101)
 fundingEnd,paidBank,paidProof:=provenFixtureInventory(t,a,view(),cfg.GenesisHash)
 firstSend:=checkReviewSend(t,reviewBank,view(),sendReviewHead{},signed,"creator",monetary.EVMNativeTransfer{From:hex.EncodeToString(owner),To:hex.EncodeToString(peer),Amount:"100"},unpaidBank,paidBank)
 checkSendSegments(t,reviewBank,view(),firstSend)
 origin,e:=claims.Store.ReviewProjectOrigin(view(),owner,"pitrone",access.OriginPublic,cfg.GenesisHash);require.NoError(t,e)
 hash:=sha256.Sum256(signed)
 allocation:=access.NativeFundingAllocation{ChainID:restoreChain,GenesisHash:cfg.GenesisHash,TxHash:hex.EncodeToString(hash[:]),MsgIndex:0,TransferIndex:0,
  Source:hex.EncodeToString(owner),Destination:hex.EncodeToString(peer),Denom:lock.NativeDenom,Units:"100",Height:7}
 id,e:=access.FundingAllocationID(allocation);require.NoError(t,e)
 _,e=claims.Store.ReviewDraftFunding(view(),cfg,owner,"pitrone",id);require.Error(t,e)
 paidPoint:=fundingPoint(fundingEnd,paidBank)
 retryResult:=fail(8,signed);check(900,101)
 retryEnd,retryBank,retryProof:=provenFixtureInventory(t,a,view(),cfg.GenesisHash)
 require.Equal(t,paidBank,retryBank)
 require.NoError(t,reviewBank.audit(view(),firstSend))
 record,e:=claims.Store.ReviewDraftFunding(view(),cfg,owner,"pitrone",id);require.NoError(t,e)
 require.Equal(t,origin,record.Origin);require.Equal(t,allocation,record.Allocation)
 require.NoError(t,fundingproof.VerifyDraftBankStep(fundingStart,fundingEnd,unpaidProof,paidProof,record.Allocation,id,signed))
 require.Error(t,fundingproof.VerifyDraftBankStep(fundingStart,fundingEnd,unpaidProof,paidProof,record.Allocation,id,append([]byte{1},signed...)))
 require.Error(t,fundingproof.VerifyDraftBankStep(fundingEnd,retryEnd,paidProof,retryProof,record.Allocation,id,signed))
 changedAllocation:=record.Allocation
 changedAllocation.Units="101"
 changedID,e:=access.FundingAllocationID(changedAllocation);require.NoError(t,e)
 require.Error(t,fundingproof.VerifyDraftBankStep(fundingStart,fundingEnd,unpaidProof,paidProof,changedAllocation,changedID,signed))
 require.Error(t,fundingproof.VerifyDraftBankStep(fundingStart,fundingEnd,paidProof,unpaidProof,record.Allocation,id,signed))
 t.Log("Creator funding verified against committed uinpi supply and all positive balance proofs")
 _,e=claims.Store.ReviewDraftFunding(view(),cfg,peer,"pitrone",id);require.Error(t,e)
 other:=cfg;other.GenesisHash=hex.EncodeToString(make([]byte,32))
 _,e=claims.Store.ReviewDraftFunding(view(),other,owner,"pitrone",id);require.Error(t,e)
 // A plain bank transfer does not create dedicated project evidence.
 retryPoint:=fundingPoint(retryEnd,retryBank)
 ordinaryResult:=success(9,tx(banktypes.NewMsgSend(owner,peer,sdk.NewCoins(native(10)))));check(890,111)
 ordinaryEnd,ordinaryBank,_:=provenFixtureInventory(t,a,view(),cfg.GenesisHash)
 replayFundingSegments(t,[]monetary.NativeCheckpointReview{startPoint,paidPoint,retryPoint,fundingPoint(ordinaryEnd,ordinaryBank)},
  []*abci.ExecTxResult{paidResult,retryResult,ordinaryResult},[][]monetary.EVMNativeTransfer{
   {{From:record.Allocation.Source,To:record.Allocation.Destination,Amount:record.Allocation.Units}},
   nil,
   {{From:hex.EncodeToString(owner),To:hex.EncodeToString(peer),Amount:"10"}},
  })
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
 a,claims,tokens,deposits=open(restored)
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
 pointReceipt,e:=tokens.ReviewExecutionByHash(view(),position.TxHash,position.MsgIndex);require.NoError(t,e);require.Equal(t,receipt,pointReceipt)
 pointReceipt,e=tokens.ReviewExecutionAt(view(),position.Height,position.TxIndex,position.MsgIndex);require.NoError(t,e);require.Equal(t,receipt,pointReceipt)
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
 a,claims,tokens,deposits=open(finalDB)
 require.EqualValues(t,19,a.LastBlockHeight());check(890,111)
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 actual,e:=tokens.State(view(),denom);require.NoError(t,e);require.Equal(t,registered,actual)
 historical,e:=tokens.Operation(view(),intent.Terms.Operation);require.NoError(t,e);require.Equal(t,receipt,historical)
 pointReceipt,e=tokens.ReviewExecutionByHash(view(),position.TxHash,position.MsgIndex);require.NoError(t,e);require.Equal(t,receipt,pointReceipt)
 require.NoError(t,tokens.AuditExecutionPoints(view()))
 recovered,e=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,committed,recovered)
 history,e=tokens.ReviewLaunchHistory(view(),owner);require.NoError(t,e);require.Len(t,history.Registrations,1)
 require.Error(t,tokens.ReviewNextLaunch(view(),owner,true,true))
 require.True(t,a.BankKeeper.GetSupply(view(),denom).IsZero())
 // CI at 619c13e exhausted the 1M meter during the second registration
 // (ReadPerByte, gasUsed=1000008). Retain all maturity, rejection, rollback
 // and recovery assertions; use a finite larger test budget for this phase
 // and record actual ABCI gas in CI. Scalable point indexes remain P0.
 gasBudget=multiLaunchGasBudget
 // Two new public drafts, each with a separate dedicated bank transfer
 // and independently signed approval. Existing first launch stays valid.
 novaDraft:=&MsgStartCreatorProject{Owner:owner.String(),Name:"nova"}
 orbitDraft:=&MsgStartCreatorProject{Owner:owner.String(),Name:"orbit"}
 success(20,tx(novaDraft,orbitDraft))
 novaFunds:=tx(&MsgFundCreatorDraft{Owner:owner.String(),Name:"nova",Units:"100"})
 success(21,novaFunds)
 orbitFunds:=tx(&MsgFundCreatorDraft{Owner:owner.String(),Name:"orbit",Units:"100"})
 success(22,orbitFunds)
 step(23)
 makeLaunch:=func(name string,bz []byte,height uint64,op,approvalRef string)(*MsgRegisterPublicProject,access.LaunchIntent){
  t.Helper()
  o,e:=claims.Store.ReviewProjectOrigin(view(),owner,name,access.OriginPublic,cfg.GenesisHash);require.NoError(t,e)
  hash:=sha256.Sum256(bz)
  a:=access.NativeFundingAllocation{ChainID:restoreChain,GenesisHash:cfg.GenesisHash,TxHash:hex.EncodeToString(hash[:]),MsgIndex:0,TransferIndex:0,
   Source:o.Owner,Destination:hex.EncodeToString(peer),Denom:lock.NativeDenom,Units:"100",Height:height}
  ref,e:=access.FundingAllocationID(a);require.NoError(t,e)
  row,e:=claims.Store.ReviewDraftFunding(view(),cfg,owner,name,ref);require.NoError(t,e);require.Equal(t,a,row.Allocation)
  i:=access.LaunchIntent{Terms:access.LaunchTerms{Origin:o,Subdenom:name,Denom:"factory/"+o.Owner+"/"+name,Cap:"1000000",Decimals:6,Operation:op,ValidUntilHeight:40},FundingRef:ref,ApprovalRef:approvalRef}
  pin,e:=access.LaunchTermsPin(i.Terms);require.NoError(t,e)
  proof:=func(key *secp256k1.PrivKey,role,reference string)creator.SignedLaunchEvidence{
   stmt:=creator.LaunchEvidenceStatement{Domain:creator.LaunchEvidenceVersion,Role:role,TermsPin:pin,Reference:reference,ObservedHeight:23}
   raw,e:=stmt.SignBytes();require.NoError(t,e)
   sig,e:=key.Sign(raw);require.NoError(t,e)
   return creator.SignedLaunchEvidence{Statement:stmt,PublicKey:key.PubKey().Bytes(),Signature:sig}
  }
  return &MsgRegisterPublicProject{Owner:owner.String(),IntentJson:encode(i),FundingJson:encode(proof(fundingKey,creator.LaunchFundingRole,ref)),ApprovalJson:encode(proof(approvalKey,creator.LaunchApprovalRole,approvalRef))},i
 }
 nova,novaIntent:=makeLaunch("nova",novaFunds,21,strings.Repeat("1",64),strings.Repeat("2",64))
 orbit,orbitIntent:=makeLaunch("orbit",orbitFunds,22,strings.Repeat("3",64),strings.Repeat("4",64))
 checkCitizen:=func(locked bool,count int){
  t.Helper()
  liquid,held:=principal.Add(native(690)),native(0)
  if locked{liquid,held=native(690),principal}
  require.Equal(t,liquid,a.BankKeeper.GetBalance(view(),owner,lock.NativeDenom))
  require.Equal(t,held,a.BankKeeper.GetBalance(view(),vault,lock.NativeDenom))
  require.Equal(t,native(311),a.BankKeeper.GetBalance(view(),peer,lock.NativeDenom))
  require.Equal(t,supply,a.BankKeeper.GetSupply(view(),lock.NativeDenom))
  hist,e:=tokens.ReviewLaunchHistory(view(),owner);require.NoError(t,e);require.Len(t,hist.Registrations,count)
  require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
  for _,i:=range []access.LaunchIntent{intent,novaIntent,orbitIntent}{require.True(t,a.BankKeeper.GetSupply(view(),i.Terms.Denom).IsZero())}
 }
 absent:=func(i access.LaunchIntent){
  t.Helper()
  _,e:=tokens.State(view(),i.Terms.Denom);require.Error(t,e)
  _,e=tokens.Operation(view(),i.Terms.Operation);require.Error(t,e)
 }
 denyCitizen:=func(height int64,m *MsgRegisterPublicProject){
  t.Helper()
  out:=step(height,tx(m))[0];require.NotZero(t,out.Code)
  require.Contains(t,out.Log,"native citizen not mature or underfunded")
 }
 denyCitizen(24,nova);checkCitizen(false,1);absent(novaIntent)
 deposit:=&MsgLockNativeCitizen{Owner:owner.String()}
 refund:=&MsgReleaseCitizen{Owner:owner.String()}
 // Compare real committed BankKeeper inventories and all Citizen
 // liabilities across signed Creator transactions. The digest covers
 // this selected owner's escrow history, not the entire Creator store.
 var principalWindow principalWindowFixture
 captureCustody:=func()(monetary.NativeCheckpointReview,string){
  t.Helper()
  ctx:=view()
  id,inventory,_:=provenFixtureInventory(t,a,ctx,cfg.GenesisHash)
  rows,err:=deposits.ReviewNativeLiabilities(ctx,nil);require.NoError(t,err)
  historyPin:=sha256.Sum256(ctx.KVStore(deposits.Key).Get(owner))
  state:=monetary.NativePrecompileSnapshot{Bank:inventory,Claims:rows,ModuleStateHash:hex.EncodeToString(historyPin[:])}
  point:=monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:state}
  digest,err:=monetary.NativeCheckpointPin(point);require.NoError(t,err)
  // The other four reports are explicit empty controls in this
  // principal-only fixture. Their production completeness is not asserted.
  reports:=[]monetary.NativeCustodySource{{Identity:id,Module:"citizen",Claims:rows}}
  for _,name:=range []string{"vault","rarity","liquidity","creator"}{
   reports=append(reports,monetary.NativeCustodySource{Identity:id,Module:name})
  }
  verified,err:=deposits.ReviewEconomicCustody(ctx,id,inventory,reports,state.ModuleStateHash,digest)
  require.NoError(t,err);require.ElementsMatch(t,rows,verified.State.Claims)
  if len(rows)>0{
   missing:=point;missing.State.Claims=nil
   missingPin,err:=monetary.NativeCheckpointPin(missing);require.NoError(t,err)
   reports[0].Claims=nil
   _,err=deposits.ReviewEconomicCustody(ctx,id,inventory,reports,state.ModuleStateHash,missingPin)
   require.ErrorContains(t,err,"incomplete Citizen claim roster")
   altered:=rows[0];altered.Units="1"
   missing.State.Claims=[]monetary.NativeCustodyClaim{altered};reports[0].Claims=missing.State.Claims
   alteredPin,err:=monetary.NativeCheckpointPin(missing);require.NoError(t,err)
   _,err=deposits.ReviewEconomicCustody(ctx,id,inventory,reports,state.ModuleStateHash,alteredPin)
   require.ErrorContains(t,err,"Citizen claim differs from keeper")
  }
  if id.StateHeight>=25{principalWindow.capture(point,digest,ctx.BlockTime().Unix())}
  return point,digest
 }
 who:=hex.EncodeToString(owner)
 obligation:=monetary.NativeCustodyClaim{ID:"citizen/"+who,Module:"citizen",Owner:who,Custody:hex.EncodeToString(vault),Units:principal.Amount.String()}
 beforeLock,lockPin:=captureCustody()
 priorSend,e:=reviewBank.head(view());require.NoError(t,e);require.EqualValues(t,3,priorSend.Sequence)
 depositTx:=tx(deposit)
 success(25,depositTx);checkCitizen(true,1)
 lockedPoint,lockedPin:=captureCustody()
 lockMove:=monetary.EVMNativeTransfer{From:who,To:obligation.Custody,Amount:obligation.Units}
 lockedHead:=checkReviewSend(t,reviewBank,view(),priorSend,depositTx,"citizen",lockMove,beforeLock.State.Bank,lockedPoint.State.Bank)
 require.NoError(t,monetary.ReviewNativePrincipalStep(beforeLock,lockedPoint,lockPin,lockedPin,obligation,1))
 require.Error(t,monetary.ReviewNativePrincipalStep(beforeLock,lockedPoint,lockPin,lockedPin,obligation,0))
 short:=lockedPoint.State.Bank
 short.Balances=map[string]string{obligation.Owner:native(691).Amount.String(),obligation.Custody:principal.Amount.SubRaw(1).String(),hex.EncodeToString(peer):native(311).Amount.String()}
 require.ErrorContains(t,monetary.ReviewNativeCustodyCoverage(short,lockedPoint.State.Claims),"combined custody underfunded")
 matureAt:=last.Add(time.Duration(lock.Year)*time.Second)
 shift=time.Duration(lock.Year)*time.Second-2*time.Second
 denyCitizen(26,nova);captureCustody();require.Equal(t,matureAt.Add(-time.Second),last)
 checkCitizen(true,1);absent(novaIntent)
 signedNova:=tx(nova)
 success(27,signedNova);require.Equal(t,matureAt,last);checkCitizen(true,2)
 _,e=deposits.Eligible(view(),owner);require.NoError(t,e)
 nr,e:=tokens.Operation(view(),novaIntent.Terms.Operation);require.NoError(t,e)
 require.NotNil(t,nr.Funding);require.NotNil(t,nr.Funding.Registration)
 nh:=sha256.Sum256(signedNova);require.Equal(t,hex.EncodeToString(nh[:]),nr.Funding.Registration.TxHash)
 require.EqualValues(t,27,nr.Height)
 require.Nil(t,receipt.Funding.Citizen)
 require.NotNil(t,nr.Funding.Citizen)
 require.EqualValues(t,1,nr.Funding.Citizen.PriorLaunches)
 require.Equal(t,matureAt.Unix(),nr.Funding.Citizen.At)
 require.Equal(t,principal.Amount.String(),nr.Funding.Citizen.VaultUnits)
 require.Len(t,nr.Funding.Citizen.History.Events,1)
 // A refund preceding a third launch in the same SDK transaction must
 // invalidate current qualification and roll the refund back too.
 priorFailure,priorFailurePin:=captureCustody()
 mixed:=step(28,tx(refund,orbit))[0]
 require.NotZero(t,mixed.Code);require.Contains(t,mixed.Log,"native citizen not mature or underfunded")
 checkCitizen(true,2);absent(orbitIntent)
 _,e=deposits.Eligible(view(),owner);require.NoError(t,e)
 rolledBack,rollbackPin:=captureCustody()
 require.NoError(t,reviewBank.audit(view(),lockedHead))
 require.NoError(t,monetary.ReviewNativePrincipalStep(priorFailure,rolledBack,priorFailurePin,rollbackPin,obligation,0))
 require.Error(t,monetary.ReviewNativePrincipalStep(priorFailure,rolledBack,priorFailurePin,rollbackPin,obligation,-1))
 refundTx:=tx(refund)
 success(29,refundTx);checkCitizen(false,2)
 refunded,refundPin:=captureCustody()
 refundMove:=monetary.EVMNativeTransfer{From:obligation.Custody,To:who,Amount:obligation.Units}
 refundHead:=checkReviewSend(t,reviewBank,view(),lockedHead,refundTx,"citizen",refundMove,rolledBack.State.Bank,refunded.State.Bank)
 require.NoError(t,monetary.ReviewNativePrincipalStep(rolledBack,refunded,rollbackPin,refundPin,obligation,-1))
 require.Error(t,monetary.ReviewNativePrincipalStep(priorFailure,refunded,priorFailurePin,refundPin,obligation,-1))
 t.Log("Committed Citizen custody reconciled across signed lock, failed refund-plus-launch and refund")
 denyCitizen(30,orbit);captureCustody();checkCitizen(false,2);absent(orbitIntent)
 require.NoError(t,reviewBank.audit(view(),refundHead))
 relockTx:=tx(deposit)
 success(31,relockTx);checkCitizen(true,2)
 relocked,_:=captureCustody()
 relockHead:=checkReviewSend(t,reviewBank,view(),refundHead,relockTx,"citizen",lockMove,refunded.State.Bank,relocked.State.Bank)
 denyCitizen(32,orbit);checkCitizen(true,2);absent(orbitIntent)
 captureCustody();principalWindow.verify(t,a,owner,peer,beforeLock,lockPin)
 principalWindow.verifySources(t,a,view(),owner,cfg,claims.Store,relockHead,beforeLock,lockPin)
 // Restart with the new lock still immature. Neither the old mature
 // history nor two historical registrations grants a third launch.
 multiImage:=recoveryImage(t,finalDB)
 multiDB,e:=restoreImage(multiImage,sha256.Sum256(multiImage));require.NoError(t,e)
 a,claims,tokens,deposits=open(multiDB)
 require.EqualValues(t,32,a.LastBlockHeight());checkCitizen(true,2)
 principalWindow.verify(t,a,owner,peer,beforeLock,lockPin)
 principalWindow.verifySources(t,a,view(),owner,cfg,claims.Store,relockHead,beforeLock,lockPin)
 require.NoError(t,reviewBank.audit(view(),relockHead))
 require.Error(t,reviewBank.audit(view(),refundHead))
 damagedReview,_:=view().CacheContext()
 damagedReview.KVStore(reviewBank.key).Delete(reviewRowKey(2))
 require.Error(t,reviewBank.audit(damagedReview,relockHead))
 changedReview,_:=view().CacheContext()
 changedReview.KVStore(reviewBank.key).Set(reviewRowKey(2),changedReview.KVStore(reviewBank.key).Get(reviewRowKey(1)))
 require.Error(t,reviewBank.audit(changedReview,relockHead))
 require.NoError(t,reviewBank.audit(view(),relockHead))
 t.Log("SDK cached send journal: six committed sends, failed funding and refund rolled back, snapshot restored")
 _,e=deposits.Eligible(view(),owner);require.Error(t,e)
 denyCitizen(33,orbit);checkCitizen(true,2);absent(orbitIntent)
 oldReceipt,e:=tokens.Operation(view(),intent.Terms.Operation);require.NoError(t,e);require.Equal(t,receipt,oldReceipt)
 newReceipt,e:=tokens.Operation(view(),novaIntent.Terms.Operation);require.NoError(t,e);require.Equal(t,nr,newReceipt)
 // A valid-shaped but altered original deposit timestamp must not be
 // accepted as the original qualifying history. Fault stays in a cache.
 corrupted,_:=view().CacheContext()
 rawHistory:=append([]byte(nil),corrupted.KVStore(deposits.Key).Get(owner)...)
 require.Len(t,rawHistory,24)
 binary.BigEndian.PutUint64(rawHistory[:8],binary.BigEndian.Uint64(rawHistory[:8])-1)
 corrupted.KVStore(deposits.Key).Set(owner,rawHistory)
 require.ErrorContains(t,tokens.AuditPublicRegistrations(corrupted,claims.Store),"history prefix mismatch")
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 portfolio,e:=claims.Store.InstalledUnifiedPortfolio(view());require.NoError(t,e)
 require.Len(t,portfolio.Rows,2);require.Len(t,portfolio.LiveByOwner[hex.EncodeToString(owner)],2)
 require.Empty(t,portfolio.BySlot)
 // Read-only public lifecycle candidate, on actual recovered signed
 // registrations with current Citizen relock still immature. No mint
 // authority or bank mutation is enabled by these reviews.
 beforeLifecycle,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 lifeOp:=strings.Repeat("5",64)
 for _,i:=range []access.LaunchIntent{intent,novaIntent}{
  plan,e:=tokens.ReviewPublicLifecycle(view(),claims.Store,owner,lifeOp,i.Terms.Denom,"mint","100");require.NoError(t,e)
  require.Equal(t,i.Terms.Operation,plan.RegistrationOperation)
  pin,e:=access.LaunchIntentPin(i);require.NoError(t,e);require.Equal(t,pin,plan.IntentPin)
  require.Equal(t,"100",plan.Plan.SupplyAfter);require.Equal(t,"0",plan.Plan.SupplyBefore)
  _,e=tokens.ReviewPublicLifecycle(view(),claims.Store,peer,lifeOp,i.Terms.Denom,"mint","1");require.Error(t,e)
  _,e=tokens.ReviewPublicLifecycle(view(),claims.Store,owner,lifeOp,i.Terms.Denom,"mint","1000001");require.Error(t,e)
  _,e=tokens.ReviewPublicLifecycle(view(),claims.Store,peer,lifeOp,i.Terms.Denom,"burn","1");require.Error(t,e)
  pause,e:=tokens.ReviewPublicLifecycle(view(),claims.Store,owner,lifeOp,i.Terms.Denom,"pause","");require.NoError(t,e)
  require.Equal(t,"paused",pause.Plan.StatusAfter)
  closePlan,e:=tokens.ReviewPublicLifecycle(view(),claims.Store,owner,lifeOp,i.Terms.Denom,"close","");require.NoError(t,e)
  require.True(t,closePlan.Plan.Next.MintClosed)
  _,e=tokens.ReviewPublicLifecycle(view(),claims.Store,owner,lifeOp,i.Terms.Denom,"archive","");require.Error(t,e)
  _,e=tokens.ReviewPublicLifecycle(view(),claims.Store,owner,i.Terms.Operation,i.Terms.Denom,"mint","1");require.Error(t,e)
  _,e=tokens.Execute(view(),owner,lifeOp,i.Terms.Denom,"mint","100");require.Error(t,e)
  _,e=tokens.Operation(view(),lifeOp);require.Error(t,e)
  state,e:=tokens.State(view(),i.Terms.Denom);require.NoError(t,e);require.Equal(t,"0",state.Record.GrossMinted);require.False(t,state.Record.MintClosed)
 }
 afterLifecycle,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,beforeLifecycle,afterLifecycle)
 checkCitizen(true,2)
 // Preserve active registered PITRONE in an independent disposable
 // fork for actual BankKeeper mint/burn, leaving the ordinary fixture
 // and its existing signed status/recovery tests unchanged.
 activeSupplyImage:=recoveryImage(t,multiDB)
 // Host-only atomic status/closure execution against the actual signed
 // project in the ordinary BankKeeper app. No mint module permission is
 // installed here. Real BankKeeper issuance is a separate next gate.
 life:=func(n string)string{return strings.Repeat(n,64)}
 execute:=func(ctx sdk.Context,id,action,units string)(factory.Receipt,error){
  return tokens.ExecutePublicFixture(ctx,claims.Store,owner,id,denom,action,units)
 }
 abandonedLife,_:=view().CacheContext()
 p1,e:=execute(abandonedLife,life("5"),"pause","");require.NoError(t,e)
 require.NoError(t,tokens.AuditPublicRegistrations(abandonedLife,claims.Store))
 _,e=tokens.Operation(view(),life("5"));require.Error(t,e)
 initialLifecycleState,e:=tokens.State(view(),denom);require.NoError(t,e);require.Nil(t,initialLifecycleState.Lifecycle)
 p2,e:=execute(view(),life("5"),"pause","");require.NoError(t,e);require.Equal(t,p1,p2)
 _,e=execute(view(),life("6"),"mint","1");require.Error(t,e)
 _,e=execute(view(),life("6"),"archive","");require.Error(t,e)
 resumed,e:=execute(view(),life("6"),"resume","");require.NoError(t,e)
 require.Equal(t,"active",resumed.Lifecycle.StatusAfter)
 _,e=execute(view(),life("7"),"close","");require.NoError(t,e)
 _,e=execute(view(),life("8"),"mint","1");require.Error(t,e)
 _,e=execute(view(),life("8"),"pause","");require.NoError(t,e)
 retired,e:=execute(view(),life("9"),"archive","");require.NoError(t,e)
 require.EqualValues(t,5,retired.Lifecycle.Sequence)
 _,e=execute(view(),life("a"),"resume","");require.Error(t,e)
 _,e=tokens.ExecutePublicFixture(view(),claims.Store,peer,life("a"),denom,"mint","1");require.Error(t,e)
 _,e=tokens.ExecutePublicFixture(view(),claims.Store,owner,life("a"),lock.NativeDenom,"mint","1");require.Error(t,e)
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 stateFinal,e:=tokens.State(view(),denom);require.NoError(t,e)
 require.True(t,stateFinal.Record.MintClosed);require.Equal(t,"archived",stateFinal.Lifecycle.Status)
 checkCitizen(true,2)
 step(34)
 lifeImage:=recoveryImage(t,multiDB)
 lifeDB,e:=restoreImage(lifeImage,sha256.Sum256(lifeImage));require.NoError(t,e)
 a,claims,tokens,deposits=open(lifeDB)
 require.EqualValues(t,34,a.LastBlockHeight());checkCitizen(true,2)
 restoredLife,e:=tokens.State(view(),denom);require.NoError(t,e);require.Equal(t,stateFinal,restoredLife)
 restoredReceipt,e:=tokens.Operation(view(),life("9"));require.NoError(t,e);require.Equal(t,retired,restoredReceipt)
 originalReceipt,e:=tokens.Operation(view(),intent.Terms.Operation);require.NoError(t,e);require.Equal(t,receipt,originalReceipt)
 finalPortfolio,e:=claims.Store.InstalledUnifiedPortfolio(view());require.NoError(t,e)
 require.Len(t,finalPortfolio.Rows,2);require.Len(t,finalPortfolio.LiveByOwner[hex.EncodeToString(owner)],1)
 require.Equal(t,"archived",finalPortfolio.Rows[finalPortfolio.ByDenom[denom]].Public.Status)
 // Fault injection into the actual recovered factory store, never into
 // the parent. Deletion or mutation of a lifecycle receipt must fail
 // independent replay, even when original registration remains intact.
 for _,op:=range []string{life("5"),life("6"),life("7"),life("8"),life("9")}{
  broken,_:=view().CacheContext()
  broken.KVStore(factoryStoreKey).Delete([]byte("receipt/"+op))
  require.Error(t,tokens.AuditPublicRegistrations(broken,claims.Store))
 }
 broken,_:=view().CacheContext()
 alteredReceipt:=retired
 alteredEvidence:=*retired.Lifecycle;alteredEvidence.PreviousOperation=life("5")
 alteredReceipt.Lifecycle=&alteredEvidence
 rawLife,e:=json.Marshal(alteredReceipt);require.NoError(t,e)
 broken.KVStore(factoryStoreKey).Set([]byte("receipt/"+life("9")),rawLife)
 require.Error(t,tokens.AuditPublicRegistrations(broken,claims.Store))
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 // Signed status/closure on the independently registered NOVA project.
 // The signed adapter derives the operation ID from actual SDK bytes;
 // supply-changing messages fail closed until real bank scope is ready.
 statusMsg:=func(action string)*MsgPublicLifecycle{return &MsgPublicLifecycle{Owner:owner.String(),Denom:novaIntent.Terms.Denom,Action:action}}
 fail(35,sign(peerKey,owner,statusMsg("pause")))
 foreignLife:=statusMsg("pause");foreignLife.Owner=peer.String()
 fail(36,sign(peerKey,peer,foreignLife))
 mintLife:=statusMsg("mint");mintLife.Units="1"
 fail(37,tx(mintLife))
 mintLife.Denom=lock.NativeDenom
 fail(38,tx(mintLife))
 mixedLife:=step(39,tx(statusMsg("pause"),novaDraft))[0]
 require.NotZero(t,mixedLife.Code);require.Contains(t,mixedLife.Log,"draft already exists")
 unchangedNova,e:=tokens.State(view(),novaIntent.Terms.Denom);require.NoError(t,e);require.Nil(t,unchangedNova.Lifecycle)
 signedStatus:=tx(statusMsg("pause"))
 success(40,signedStatus)
 digest:=sha256.Sum256(signedStatus)
 op,e:=factory.SignedLifecycleOperationID(restoreChain,hex.EncodeToString(digest[:]),0);require.NoError(t,e)
 signedReceipt,e:=tokens.Operation(view(),op);require.NoError(t,e)
 require.Equal(t,"paused",signedReceipt.Lifecycle.StatusAfter)
 require.EqualValues(t,40,signedReceipt.Height)
 fail(41,signedStatus)
 signedLifecycleReceipts:=[]factory.Receipt{signedReceipt}
 for i,action:=range []string{"resume","close","pause","archive"}{
  height:=int64(42+i)
  signedBytes:=tx(statusMsg(action))
  success(height,signedBytes)
  signedHash:=sha256.Sum256(signedBytes)
  signedID,err:=factory.SignedLifecycleOperationID(restoreChain,hex.EncodeToString(signedHash[:]),0);require.NoError(t,err)
  recorded,err:=tokens.Operation(view(),signedID);require.NoError(t,err)
  require.Equal(t,action,recorded.Action)
  require.Equal(t,height,recorded.Height)
  require.NotNil(t,recorded.Lifecycle)
  require.EqualValues(t,i+2,recorded.Lifecycle.Sequence)
  require.Equal(t,signedLifecycleReceipts[len(signedLifecycleReceipts)-1].Operation,recorded.Lifecycle.PreviousOperation)
  signedLifecycleReceipts=append(signedLifecycleReceipts,recorded)
 }
 checkCitizen(true,2)
 finalNova,e:=tokens.State(view(),novaIntent.Terms.Denom);require.NoError(t,e)
 require.True(t,finalNova.Record.MintClosed);require.Equal(t,"archived",finalNova.Lifecycle.Status)
 require.EqualValues(t,5,finalNova.Lifecycle.Sequence)
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 // The signed lifecycle transactions are committed at their own heights.
 // Restart from the actual database image and verify all five original
 // tx-derived IDs, receipt contents and both archived projects.
 signedLifecycleExport,err:=claims.Store.ExportGenesis(view());require.NoError(t,err)
 signedLifecycleImage:=recoveryImage(t,lifeDB)
 signedLifecycleDB,err:=restoreImage(signedLifecycleImage,sha256.Sum256(signedLifecycleImage));require.NoError(t,err)
 a,claims,tokens,deposits=open(signedLifecycleDB)
 require.EqualValues(t,45,a.LastBlockHeight());checkCitizen(true,2)
 restoredNovaState,err:=tokens.State(view(),novaIntent.Terms.Denom);require.NoError(t,err);require.Equal(t,finalNova,restoredNovaState)
 restoredPitState,err:=tokens.State(view(),denom);require.NoError(t,err);require.Equal(t,stateFinal,restoredPitState)
 for _,expectedReceipt:=range signedLifecycleReceipts{
  observed,err:=tokens.Operation(view(),expectedReceipt.Operation);require.NoError(t,err);require.Equal(t,expectedReceipt,observed)
 }
 recoveredLifecycleExport,err:=claims.Store.ExportGenesis(view());require.NoError(t,err);require.Equal(t,signedLifecycleExport,recoveredLifecycleExport)
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 pyramid,_:=exportPyramidGenesis(t,a);assertProductionGenesisEquivalent(t,expected,pyramid)
 // Private actual BankKeeper supply fixture. No ordinary New() profile
 // or productive chain state is altered. Restore the earlier active
 // registration in an isolated DB and explicitly select the test config.
 require.NotContains(t,GetMaccPerms(),factory.ModuleName)
 supplyProfile=true
 supplyDB,err:=restoreImage(activeSupplyImage,sha256.Sum256(activeSupplyImage));require.NoError(t,err)
 last=start.Add(33*time.Second+shift)
 a,claims,tokens,deposits=open(supplyDB)
 require.EqualValues(t,33,a.LastBlockHeight());checkCitizen(true,2)
 scopedBank:=newPublicSupplyFixtureBank(a,hex.EncodeToString(owner))
 deniedBank,_:=view().CacheContext()
 require.Error(t,scopedBank.MintCoins(deniedBank,factory.ModuleName,sdk.NewCoins(native(1))))
 require.Error(t,scopedBank.BurnCoins(deniedBank,factory.ModuleName,sdk.NewCoins(native(1))))
 require.Error(t,scopedBank.MintCoins(deniedBank,"mint",sdk.NewCoins(sdk.NewInt64Coin(denom,1))))
 pitMsg:=func(addr sdk.AccAddress,action,units string)*MsgPublicLifecycle{return &MsgPublicLifecycle{Owner:addr.String(),Denom:denom,Action:action,Units:units}}
 pitCoin:=func(n int64)sdk.Coin{return sdk.NewInt64Coin(denom,n)}
 pitModule:=authtypes.NewModuleAddress(factory.ModuleName)
 checkPit:=func(ownerUnits,peerUnits int64){
  t.Helper()
  require.Equal(t,pitCoin(ownerUnits),a.BankKeeper.GetBalance(view(),owner,denom))
  require.Equal(t,pitCoin(peerUnits),a.BankKeeper.GetBalance(view(),peer,denom))
  require.Equal(t,pitCoin(ownerUnits+peerUnits),a.BankKeeper.GetSupply(view(),denom))
  require.True(t,a.BankKeeper.GetBalance(view(),pitModule,denom).IsZero())
  require.Equal(t,native(690),a.BankKeeper.GetBalance(view(),owner,lock.NativeDenom))
  require.Equal(t,native(311),a.BankKeeper.GetBalance(view(),peer,lock.NativeDenom))
  require.Equal(t,principal,a.BankKeeper.GetBalance(view(),vault,lock.NativeDenom))
  require.Equal(t,supply,a.BankKeeper.GetSupply(view(),lock.NativeDenom))
  require.True(t,a.BankKeeper.GetBalance(view(),pitModule,lock.NativeDenom).IsZero())
  require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 }
 fail(34,sign(peerKey,peer,pitMsg(peer,"mint","1")))
 fail(35,tx(pitMsg(owner,"mint","1000001")))
 nativeAttempt:=pitMsg(owner,"mint","1");nativeAttempt.Denom=lock.NativeDenom
 fail(36,tx(nativeAttempt))
 rolledMint:=step(37,tx(pitMsg(owner,"mint","1000000"),draft))[0]
 require.NotZero(t,rolledMint.Code);require.Contains(t,rolledMint.Log,"draft already exists")
 checkPit(0,0)
 pitReceipts:=[]factory.Receipt{}
 signedPit:=func(height int64,key *secp256k1.PrivKey,addr sdk.AccAddress,action,units string){
  t.Helper()
  bz:=sign(key,addr,pitMsg(addr,action,units))
  success(height,bz)
  hash:=sha256.Sum256(bz)
  id,err:=factory.SignedLifecycleOperationID(restoreChain,hex.EncodeToString(hash[:]),0);require.NoError(t,err)
  rec,err:=tokens.Operation(view(),id);require.NoError(t,err)
  require.NotNil(t,rec.Lifecycle);require.NotNil(t,rec.Lifecycle.Position)
  p:=rec.Lifecycle.Position
  require.Equal(t,hex.EncodeToString(hash[:]),p.TxHash);require.Equal(t,hex.EncodeToString(addr),p.Actor)
  point,err:=tokens.ReviewExecutionByHash(view(),p.TxHash,p.MsgIndex);require.NoError(t,err);require.Equal(t,rec,point)
  require.EqualValues(t,height,p.Height);require.Zero(t,p.TxIndex);require.Zero(t,p.MsgIndex)
  pin,err:=access.LaunchIntentPin(intent);require.NoError(t,err);require.Equal(t,pin,p.IntentPin)
  require.EqualValues(t,len(pitReceipts)+1,rec.Lifecycle.Sequence)
  pitReceipts=append(pitReceipts,rec)
 }
 signedPit(38,ownerKey,owner,"mint","1000000");checkPit(1000000,0)
 moduleAccount:=a.AuthKeeper.GetModuleAccount(view(),factory.ModuleName);require.NotNil(t,moduleAccount)
 require.True(t,moduleAccount.HasPermission(authtypes.Minter));require.True(t,moduleAccount.HasPermission(authtypes.Burner))
 success(39,tx(&banktypes.MsgSend{FromAddress:owner.String(),ToAddress:peer.String(),Amount:sdk.NewCoins(pitCoin(250000))}))
 checkPit(750000,250000)
 // Actual bank-backed read-only candidate reserve observation, no LP
 // account or pool installation. Peer is merely a separate candidate.
 backing,err:=tokens.ReviewProjectLiquidityBacking(view(),claims.Store,denom,peer,"250000","311");require.NoError(t,err)
 require.Equal(t,"250000",backing.ProjectReserve);require.Equal(t,"311",backing.NativeReserve)
 require.False(t,backing.PoolIdentityVerified);require.False(t,backing.LPCustodyVerified);require.False(t,backing.ExecutionAuthorized)
 _,err=tokens.ReviewProjectLiquidityBacking(view(),claims.Store,denom,peer,"250001","311");require.Error(t,err)
 _,err=tokens.ReviewProjectLiquidityBacking(view(),claims.Store,denom,owner,"750000","690");require.Error(t,err)
 fail(40,tx(&banktypes.MsgSend{FromAddress:owner.String(),ToAddress:pitModule.String(),Amount:sdk.NewCoins(pitCoin(1))}))
 fail(41,sign(peerKey,peer,pitMsg(peer,"burn","250001")))
 signedPit(42,peerKey,peer,"burn","100000");checkPit(750000,150000)
 fail(43,tx(pitMsg(owner,"mint","1")))
 signedPit(44,ownerKey,owner,"close","")
 signedPit(45,ownerKey,owner,"pause","")
 signedPit(46,ownerKey,owner,"archive","")
 signedPit(47,peerKey,peer,"burn","50000");checkPit(750000,100000)
 fail(48,tx(pitMsg(owner,"resume","")))
 finalPit,err:=tokens.State(view(),denom);require.NoError(t,err)
 require.Equal(t,"1000000",finalPit.Record.GrossMinted);require.Equal(t,"150000",finalPit.Record.Burned)
 require.True(t,finalPit.Record.MintClosed);require.Equal(t,"archived",finalPit.Lifecycle.Status)
 require.EqualValues(t,6,finalPit.Lifecycle.Sequence)
 executionRecovery,err:=tokens.ReviewExecutionRecovery(view());require.NoError(t,err)
 imageSupply:=recoveryImage(t,supplyDB)
 restoredSupplyDB,err:=restoreImage(imageSupply,sha256.Sum256(imageSupply));require.NoError(t,err)
 a,claims,tokens,deposits=open(restoredSupplyDB)
 require.EqualValues(t,48,a.LastBlockHeight());checkPit(750000,100000)
 require.NoError(t,tokens.VerifyExecutionRecovery(view(),executionRecovery))
 wrongRecovery:=executionRecovery;wrongRecovery.Height--
 require.Error(t,tokens.VerifyExecutionRecovery(view(),wrongRecovery))
 recoveredPit,err:=tokens.State(view(),denom);require.NoError(t,err);require.Equal(t,finalPit,recoveredPit)
 for _,receipt:=range pitReceipts{
  observed,err:=tokens.Operation(view(),receipt.Operation);require.NoError(t,err);require.Equal(t,receipt,observed)
 }
 require.NoError(t,tokens.AuditExecutionPoints(view()))
 lastPoint:=pitReceipts[0].Lifecycle.Position
 damagedPoints,_:=view().CacheContext()
 damagedPoints.KVStore(factoryStoreKey).Delete([]byte("execution-index/v1/point/tx/hash/"+lastPoint.TxHash))
 _,err=tokens.ReviewExecutionByHash(damagedPoints,lastPoint.TxHash,lastPoint.MsgIndex);require.Error(t,err)
 require.Error(t,tokens.AuditExecutionPoints(damagedPoints))
 require.Error(t,tokens.VerifyExecutionRecovery(damagedPoints,executionRecovery))
 require.NoError(t,tokens.AuditExecutionPoints(view()))
 // Alter a signed execution position without changing the operation ID.
 badPosition,_:=view().CacheContext()
 badReceipt:=pitReceipts[0];badLife:=*badReceipt.Lifecycle;badPos:=*badLife.Position
 badPos.TxHash=strings.Repeat("a",64);badLife.Position=&badPos;badReceipt.Lifecycle=&badLife
 badRaw,err:=json.Marshal(badReceipt);require.NoError(t,err)
 badPosition.KVStore(factoryStoreKey).Set([]byte("receipt/"+badReceipt.Operation),badRaw)
 require.Error(t,tokens.AuditPublicRegistrations(badPosition,claims.Store))
 require.NoError(t,tokens.AuditPublicRegistrations(view(),claims.Store))
 report,err:=tokens.ReviewProjectSupply(view(),claims.Store);require.NoError(t,err)
 require.Len(t,report.Projects,2);require.False(t,report.ProductionAuthorized)
 inventory:=sdk.NewCoins()
 a.BankKeeper.IterateTotalSupply(view(),func(c sdk.Coin)bool{inventory=inventory.Add(c);return false})
 require.NoError(t,factory.VerifyProjectSupplyInventory(report,inventory))
 for _,row:=range report.Projects{
  if row.Denom==denom{require.Equal(t,"850000",row.Supply);require.Equal(t,"archived",row.Status);require.EqualValues(t,6,row.LifecycleSequence)}
 }
 _,err=tokens.ReviewProjectLiquidityBacking(view(),claims.Store,denom,peer,"100000","311");require.Error(t,err)
 rawReport,err:=json.Marshal(report);require.NoError(t,err);t.Logf("project supply report fixture: %s",rawReport)
 require.NotContains(t,GetMaccPerms(),factory.ModuleName)
 pyramid,_=exportPyramidGenesis(t,a);assertProductionGenesisEquivalent(t,expected,pyramid)
}
