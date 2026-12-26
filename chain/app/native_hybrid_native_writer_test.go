package app

import (
 "context"
 "bytes"
 "sort"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "strings"
 "reflect"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
)

type nativeHybridWriterState = money.NativeHybridOwnerState

// Disposable normal SDK app with actual uinpi bank balances funded by a
// genesis account, NOT the native Monetary emission/validator profile.
// Source authority and LP evidence are synthetic fixture inputs. No
// new daemon module, real funding authorization or spend route.
func TestNativeHybridUINPIAtomicWriter(t *testing.T){
 genesis,_:=loadProductionGenesis(t)
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,err:=cfg.ValidatorSet();require.NoError(t,err)
 owner:=cfg.GenesisAccounts[0]
 db:=dbm.NewMemDB();defer db.Close()
 key:=storetypes.NewKVStoreKey(money.NativeHybridOwnerReviewStore)
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key)})
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,[]authtypes.GenesisAccount{owner.GenesisAccount},
  banktypes.Balance{Address:owner.GetAddress().String(),Coins:owner.Coins.Add(sdk.NewCoins(sdk.NewCoin("uinpi",sdkmath.NewInt(2100)))...)})
 require.NoError(t,err)
 state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC();params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,err)
 step:=func(){t.Helper();h:=a.LastBlockHeight()+1;_,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),NextValidatorsHash:vals.Hash()});require.NoError(t,e);_,e=a.Commit();require.NoError(t,e)}
 step()
 view:=func()sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:a.LastBlockHeight()})}
 validators,long,hybrid,matching:=nativeFixtureAddress("writer-validators"),nativeFixtureAddress("writer-long"),nativeFixtureAddress("writer-hybrid"),nativeFixtureAddress("writer-matching")
 addr:=func(x sdk.AccAddress)string{return hex.EncodeToString(x)}
 accounts:=monetary.NativeVaultAccounts{Validators:addr(validators),LongTerm:addr(long),Hybrid:addr(hybrid),Matching:addr(matching)}
 sum:=sha256.Sum256(raw);genesisPin:=hex.EncodeToString(sum[:])
 identity:=monetary.LiquidityPolicyIdentity{ChainID:restoreChain,GenesisHash:genesisPin,EngineHash:strings.Repeat("4",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"quote",LPDenom:"lp",LPCustody:addr(nativeFixtureAddress("writer-lp")),RosterHash:strings.Repeat("5",64)}
 policy,err:=monetary.BuildLiquidityPolicyManifest(identity,monetary.LiquidityBudgetPolicy{Burst:"12",PerTx:"10"},"100");require.NoError(t,err)
 pp,err:=monetary.LiquidityPolicyManifestPin(policy);require.NoError(t,err)
 funding,err:=monetary.NewLiquidityFundingState("100");require.NoError(t,err)
 rowKey:=money.NativeHybridOwnerReviewKey()
 initial:=nativeHybridWriterState{Book:monetary.NewHybridOwnerBook(pp,accounts.Hybrid),Funding:funding,Nonce:1}
 transfer:=func(ctx sdk.Context,from,to sdk.AccAddress,n string)error{return a.BankKeeper.SendCoins(ctx,from,to,reviewCoin("uinpi",reviewAmount(n)))}
 require.NoError(t,transfer(view(),owner.GetAddress(),validators,"2000"))
 require.NoError(t,nativeFixtureWrite(view(),key,rowKey,initial));step()
 // Independently query every positive bank account and the exact owning
 // state key at the committed local AppHash. Not a signed remote header.
 point:=func()(monetary.NativeCheckpointReview,string,nativeHybridWriterState){
  t.Helper();ctx:=view();id,bank,bankEvidence:=provenFixtureInventory(t,a,ctx,genesisPin)
  var s nativeHybridWriterState
  require.NoError(t,nativeFixtureRead(ctx,key,rowKey,&s))
  q,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+key.Name()+"/key",Data:rowKey,Height:id.StateHeight,Prove:true});require.NoError(t,e);require.Zero(t,q.Code,q.Log);require.Equal(t,id.StateHeight,q.Height)
  root,e:=hex.DecodeString(id.AppHash);require.NoError(t,e)
  require.NoError(t,money.VerifyReviewMembership(root,key.Name(),rowKey,money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps}))
  want,e:=json.Marshal(s);require.NoError(t,e);require.Equal(t,want,q.Value)
  balance:=bank.Balances[accounts.Hybrid];if balance==""{balance="0"}
  claims,e:=monetary.ReviewHybridOwnerBook(s.Book,pp,accounts.Hybrid,policy.Budget,s.Funding.Budget,balance);require.NoError(t,e)
  h:=sha256.Sum256(q.Value)
  p:=monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,Claims:claims,ModuleStateHash:hex.EncodeToString(h[:])}}
  pin,e:=monetary.NativeCheckpointPin(p);require.NoError(t,e)
  // Reconstruct the exact owning source from independently authenticated
  // bank and complete owning-state memberships, not a caller roster.
  row:=money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps}
  review,e:=money.VerifyNativeHybridOwnerMembership(id,bankEvidence,row,policy,pp,accounts,s.Funding.Budget.Ordinal);require.NoError(t,e)
  require.Equal(t,s,review.State);require.Equal(t,p,review.Checkpoint);require.Equal(t,pin,review.Pin)
  require.Equal(t,monetary.NativeCustodySource{Identity:id,Module:"liquidity",Claims:claims},review.Liquidity)
  bad:=row;bad.Value=append(bytes.Clone(row.Value),' ')
  failed,e:=money.VerifyNativeHybridOwnerMembership(id,bankEvidence,bad,policy,pp,accounts,s.Funding.Budget.Ordinal);require.Error(t,e);require.Empty(t,failed)
  _,e=money.VerifyNativeHybridOwnerMembership(id,bankEvidence,row,policy,pp,accounts,s.Funding.Budget.Ordinal+1);require.Error(t,e)
  wrongAccounts:=accounts;wrongAccounts.Hybrid=accounts.LongTerm
  _,e=money.VerifyNativeHybridOwnerMembership(id,bankEvidence,row,policy,pp,wrongAccounts,s.Funding.Budget.Ordinal);require.Error(t,e)
  return p,pin,s
 }
 before,beforePin,_:=point()
 // Simulate the existing approved funding split from real fixture coins;
 // this is not evidence that these coins came from validator rewards.
 cache,write:=view().CacheContext()
 for _,r:=range []struct{to sdk.AccAddress;n string}{{long,"70"},{hybrid,"20"},{matching,"10"}}{require.NoError(t,transfer(cache,validators,r.to,r.n))}
 fBefore:=monetary.LiquidityFundingBalances{Validators:"2000",LongTerm:"0",Hybrid:"0",Matching:"0",Supply:before.State.Bank.Supply}
 fAfter:=monetary.LiquidityFundingBalances{Validators:"1900",LongTerm:"70",Hybrid:"20",Matching:"10",Supply:before.State.Bank.Supply}
 funded,err:=monetary.ReconcileLiquidityFunding(policy.Budget,funding,1,"2000",fBefore,fAfter);require.NoError(t,err)
 initial.Funding=funded;require.NoError(t,nativeFixtureWrite(cache,key,rowKey,initial));write();step()
 after,afterPin,s:=point()
 verified,err:=monetary.ReviewNativeVaultFundingTransition(before,after,beforePin,afterPin,policy,pp,accounts,funding,1,"2000");require.NoError(t,err);require.Equal(t,funded,verified)
 admission:=ed25519.NewKeyFromSeed([]byte(strings.Repeat("a",32)));ownerKey:=ed25519.NewKeyFromSeed([]byte(strings.Repeat("b",32)))
 sourcePin:=strings.Repeat("6",64)
 lp:=monetary.LiquidityPoolSnapshot{BaseReserve:"40000000000000000000000000",QuoteReserve:"20000000000",Shares:"100000",LockedShares:"100000"}
 claim:=monetary.NativeCustodyClaim{ID:"liquidity/native-writer-fixture",Module:"liquidity",Custody:accounts.Hybrid,Owner:addr(owner.GetAddress()),Units:"7"}
 var accepted []replay.OwnerSignedOperation
 run:=func(kind string,c monetary.NativeCustodyClaim,units string){
  t.Helper()
  role,signer:="owner",ownerKey;if kind=="reserve"{role,signer="admission",admission}
  o:=monetary.HybridOwnerIntent{ChainID:restoreChain,GenesisHash:genesisPin,PolicyPin:pp,BeforePin:afterPin,SourcePin:sourcePin,Role:role,Nonce:s.Nonce,Ordinal:1,Kind:kind,Claim:c,Units:units}
  msg,e:=monetary.HybridOwnerIntentBytes(o);require.NoError(t,e)
  sig:=hex.EncodeToString(ed25519.Sign(signer,msg));registered:=hex.EncodeToString(signer.Public().(ed25519.PublicKey))
  apply:=func(signature string,late bool)error{
   ctx,publish:=view().CacheContext()
   var stored nativeHybridWriterState
   if e:=nativeFixtureRead(ctx,key,rowKey,&stored);e!=nil{return e}
   action,e:=monetary.VerifyHybridOwnerIntentPreflight(after,afterPin,pp,stored.Funding.Budget.Ordinal,o,signature,registered,sourcePin,stored.Nonce);if e!=nil{return e}
   if !reflect.DeepEqual(stored,s){return fmt.Errorf("writer prior owning state mismatch")}
   vaultBefore:=a.BankKeeper.GetBalance(ctx,hybrid,"uinpi").Amount
   ownerBefore:=a.BankKeeper.GetBalance(ctx,owner.GetAddress(),"uinpi").Amount
   supply:=a.BankKeeper.GetSupply(ctx,"uinpi").Amount
   book,budget,e:=monetary.PlanHybridOwnerAction(stored.Book,pp,accounts.Hybrid,policy.Budget,stored.Funding.Budget,vaultBefore.String(),action);if e!=nil{return e}
   if kind=="settle"{if e=transfer(ctx,hybrid,owner.GetAddress(),units);e!=nil{return e};ownerBefore=ownerBefore.Add(reviewAmount(units))}
   if !a.BankKeeper.GetBalance(ctx,owner.GetAddress(),"uinpi").Amount.Equal(ownerBefore)||!a.BankKeeper.GetSupply(ctx,"uinpi").Amount.Equal(supply){return fmt.Errorf("writer bank delta")}
   if _,e=monetary.ReviewHybridOwnerBook(book,pp,accounts.Hybrid,policy.Budget,budget,a.BankKeeper.GetBalance(ctx,hybrid,"uinpi").Amount.String());e!=nil{return e}
   stored.Book=book;stored.Funding.Budget=budget;stored.Nonce++
   if e=nativeFixtureWrite(ctx,key,rowKey,stored);e!=nil{return e}
   if late{return fmt.Errorf("injected late writer failure")}
   publish();return nil
  }
  bankBefore:=a.BankKeeper.GetBalance(view(),hybrid,"uinpi").Amount
  ownerBefore:=a.BankKeeper.GetBalance(view(),owner.GetAddress(),"uinpi").Amount
  require.Error(t,apply(strings.Repeat("0",128),false))
  require.Error(t,apply(sig,true))
  var unchanged nativeHybridWriterState;require.NoError(t,nativeFixtureRead(view(),key,rowKey,&unchanged));require.Equal(t,s,unchanged)
  require.Equal(t,bankBefore,a.BankKeeper.GetBalance(view(),hybrid,"uinpi").Amount);require.Equal(t,ownerBefore,a.BankKeeper.GetBalance(view(),owner.GetAddress(),"uinpi").Amount)
  require.NoError(t,apply(sig,false))
  require.Error(t,apply(sig,false),"same committed intent nonce cannot replay")
  step()
  next,nextPin,actual:=point()
  book,f,n,e:=monetary.ReviewAuthorizedHybridOwnerTransition(s.Book,s.Funding,after,next,afterPin,nextPin,policy,pp,accounts,o,sig,registered,sourcePin,s.Nonce,lp,"100000","100000");require.NoError(t,e)
  require.Equal(t,nativeHybridWriterState{Book:book,Funding:f,Nonce:n},actual)
  accepted=append(accepted,replay.OwnerSignedOperation{Raw:bytes.Clone(msg),PublicKey:bytes.Clone(signer.Public().(ed25519.PublicKey)),Signature:ed25519.Sign(signer,msg)})
  after,afterPin,s=next,nextPin,actual
 }
 scope:=replay.OwnerHistoryScope{Chain:restoreChain,Genesis:sum,Custody:hybrid}
 generationDir:=t.TempDir();require.NoError(t,os.Chmod(generationDir,0700))
 run("reserve",claim,"7")
 openHistory,e:=replay.ExportHybridOwnerHistory(replay.OwnerHistoryScope{Chain:restoreChain,Genesis:sum,Custody:hybrid},s.Book,pp,policy.Budget,s.Funding.Budget,s.Funding.Budget.Balance);require.NoError(t,e);require.Len(t,openHistory,1);require.Equal(t,"hybrid-owner-operation",openHistory[0].Kind)
 initialRecords,initialRows,e:=replay.ExportHybridOwnerPayloads(scope,s.Book,pp,policy.Budget,s.Funding.Budget,s.Funding.Budget.Balance);require.NoError(t,e);require.Empty(t,initialRows);require.Equal(t,openHistory,initialRecords)
 initialArchive,e:=replay.BuildCompactArchive(initialRecords);require.NoError(t,e)
 generation,e:=replay.PublishOwnerGeneration(generationDir,scope,replay.OwnerGenerationAnchor{},initialArchive,initialRows,accepted);require.NoError(t,e)
 run("settle",claim,"4")
 claim.Units="3";run("settle",claim,"3")
 require.Equal(t,"paid",s.Book.Rows[0].Status);require.Equal(t,"7",s.Funding.Budget.Spent);require.Equal(t,"13",s.Funding.Budget.Balance);require.EqualValues(t,4,s.Nonce)
 require.Empty(t,after.State.Claims)
 records,e:=replay.ExportHybridOwnerHistory(scope,s.Book,pp,policy.Budget,s.Funding.Budget,s.Funding.Budget.Balance);require.NoError(t,e);require.Len(t,records,4)
 history,e:=replay.BuildCompactArchive(records);require.NoError(t,e)
 for _,record:=range records{proof,e:=history.Prove(record);require.NoError(t,e);require.True(t,replay.Verify(history.Root(),record,proof))}
 require.Len(t,s.Book.Rows,1);require.Len(t,s.Book.Operations,3) // no pruning
 fullRecords,payloads,e:=replay.ExportHybridOwnerPayloads(scope,s.Book,pp,policy.Budget,s.Funding.Budget,s.Funding.Budget.Balance);require.NoError(t,e);require.Equal(t,records,fullRecords)
 dir:=t.TempDir();require.NoError(t,os.Chmod(dir,0700))
 require.NoError(t,replay.SaveOwnerPayloads(dir,scope,history,history.Root(),payloads))
 restored,e:=replay.OpenOwnerPayloads(dir,scope,history,history.Root());require.NoError(t,e)
 recovered,e:=replay.RestoreClosedHybridOwnerHistory(scope,history,history.Root(),restored,pp,policy.Budget,s.Funding.Budget,s.Funding.Budget.Balance);require.NoError(t,e);require.Equal(t,s.Book,recovered)
 sort.Slice(accepted,func(i,j int)bool{x,y:=sha256.Sum256(accepted[i].Raw),sha256.Sum256(accepted[j].Raw);return bytes.Compare(x[:],y[:])<0})
 nextGeneration,e:=replay.PublishOwnerGeneration(generationDir,scope,generation,history,payloads,accepted);require.NoError(t,e)
 sealed,reopened,completeRows,e:=replay.RecoverOwnerGenerationChain(generationDir,scope,[]replay.OwnerGenerationAnchor{generation,nextGeneration},generation,nextGeneration);require.NoError(t,e)
 require.Equal(t,generation,sealed.Previous);require.Equal(t,accepted,sealed.Operations)
 complete,e:=replay.RestoreClosedHybridOwnerHistory(scope,reopened,nextGeneration.Root,completeRows,pp,policy.Budget,s.Funding.Budget,s.Funding.Budget.Balance);require.NoError(t,e);require.Equal(t,s.Book,complete)
 // Recreate both generations in a different private directory from
 // authenticated retained bytes. The SDK checkpoint below is a synthetic
 // same-height upgrade expectation, NOT an executed application upgrade.
 migratedDir:=t.TempDir();require.NoError(t,os.Chmod(migratedDir,0700))
 oldSeal,oldArchive,oldRows,e:=replay.OpenOwnerGeneration(generationDir,scope,generation);require.NoError(t,e)
 copiedFirst,e:=replay.PublishOwnerGeneration(migratedDir,scope,replay.OwnerGenerationAnchor{},oldArchive,oldRows,oldSeal.Operations);require.NoError(t,e);require.Equal(t,generation,copiedFirst)
 copiedLatest,e:=replay.PublishOwnerGeneration(migratedDir,scope,copiedFirst,reopened,completeRows,sealed.Operations);require.NoError(t,e);require.Equal(t,nextGeneration,copiedLatest)
 successor:=after
 successor.BankIdentity.AppHash=reviewSHA([]byte(after.BankIdentity.AppHash+"/synthetic-migration"))
 successor.ClaimsIdentity=successor.BankIdentity
 successor.State.ModuleStateHash=reviewSHA([]byte(after.State.ModuleStateHash+"/synthetic-migration"))
 successorPin,e:=monetary.NativeCheckpointPin(successor);require.NoError(t,e)
 oldCaps,newCaps:=reviewSHA([]byte("old-review-capabilities")),reviewSHA([]byte("new-review-capabilities"))
 expected:=monetary.NativeUpgradeExpectation{Source:after.BankIdentity,Successor:successor.BankIdentity,SourcePin:afterPin,SuccessorPin:successorPin,SourceCapabilities:oldCaps,SuccessorCapabilities:newCaps}
 sourceBinding:=replay.OwnerArchiveCheckpoint{CheckpointPin:afterPin,Scope:scope,First:generation,Latest:nextGeneration}
 successorBinding:=sourceBinding;successorBinding.CheckpointPin=successorPin
 sourceSeal,e:=replay.OwnerArchiveCheckpointPin(after,sourceBinding);require.NoError(t,e)
 successorSeal,e:=replay.OwnerArchiveCheckpointPin(successor,successorBinding);require.NoError(t,e)
 anchors:=[]replay.OwnerGenerationAnchor{generation,nextGeneration}
 require.NoError(t,replay.ReviewOwnerArchiveMigration(generationDir,migratedDir,after,successor,expected,oldCaps,newCaps,sourceBinding,successorBinding,sourceSeal,successorSeal,anchors))
 require.Error(t,replay.ReviewOwnerArchiveMigration(generationDir,migratedDir,after,successor,expected,oldCaps,newCaps,sourceBinding,successorBinding,sourceSeal,sourceSeal,anchors))
 require.Error(t,replay.ReviewOwnerArchiveMigration(generationDir,migratedDir,after,successor,expected,oldCaps,newCaps,sourceBinding,successorBinding,sourceSeal,successorSeal,anchors[1:]))
 // Store a commitment to the PRIOR root, then authenticate its actual
 // IAVL membership at the next committed SDK height. No circular hash.
 commitment,e:=replay.OwnerArchiveCommitmentBytes(after,sourceBinding);require.NoError(t,e)
 view().KVStore(key).Set(replay.OwnerArchiveCommitmentKey(),commitment);step()
 nextPoint,_,unchanged:=point();require.Equal(t,s,unchanged)
 q,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+key.Name()+"/key",Data:replay.OwnerArchiveCommitmentKey(),Height:nextPoint.BankIdentity.StateHeight,Prove:true});require.NoError(t,e);require.Zero(t,q.Code,q.Log);require.Equal(t,nextPoint.BankIdentity.StateHeight,q.Height)
 row:=money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps}
 require.NoError(t,replay.VerifyOwnerArchiveCommitmentAtState(after,sourceBinding,nextPoint.BankIdentity,row))
 wrong:=sourceBinding;wrong.Latest=generation
 require.Error(t,replay.VerifyOwnerArchiveCommitmentAtState(after,wrong,nextPoint.BankIdentity,row))
 require.Error(t,replay.VerifyOwnerArchiveCommitmentAtState(after,sourceBinding,after.BankIdentity,row))
 changed:=row;changed.Value=append(bytes.Clone(row.Value),' ')
 require.Error(t,replay.VerifyOwnerArchiveCommitmentAtState(after,sourceBinding,nextPoint.BankIdentity,changed))
 reviewSignedOwnerArchiveMembership(t,after,sourceBinding,nextPoint.BankIdentity,row)
}
