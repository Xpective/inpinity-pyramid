package app

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "math/rand"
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
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 creatorpolicy "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

// Signed SDK messages and committed ABCI blocks on a disposable ordinary
// app with synthetic uinpi balances; not the native release profile.
func TestSignedNativeCitizenCustodyRecovery(t *testing.T) {
 pk,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner,peer:=sdk.AccAddress(pk.PubKey().Address()),sdk.AccAddress(peerKey.PubKey().Address())
 vault:=escrow.NativeVault(owner)
 principal:=escrow.NativeDeposit()
 funds:=sdk.NewCoin(lock.NativeDenom,principal.Amount.MulRaw(2))
 extra:=sdk.NewInt64Coin(lock.NativeDenom,7)
 foreign:=sdk.NewInt64Coin(sdk.DefaultBondDenom,2000)
 require.NotEqual(t,lock.NativeDenom,foreign.Denom)
 start:=time.Unix(1700000000,0).UTC()
 lastTime:=start
 open:=func(db dbm.DB, restored bool)(*App,escrow.Keeper,creator.Keeper){
  t.Helper()
  t.Cleanup(func(){require.NoError(t,db.Close())})
  key:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
  claims:=creator.Keeper{Store:creator.Store{Key:storetypes.NewKVStoreKey(creator.ModuleName)}}
  a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key,claims.Store.Key)})
  k,e:=escrow.NewNativeFixture(key,a.BankKeeper,restoreChain);require.NoError(t,e)
  fixtureServer{k,claims}.register(a)
  if restored {a.BankKeeper.AppendSendRestriction(k.Observe)}
  return a,k,claims
 }
 db:=dbm.NewMemDB()
 a,k,claims:=open(db,false)
 cfg:=simtestutil.DefaultStartUpConfig();defer cfg.DB.Close()
 vals,e:=cfg.ValidatorSet();require.NoError(t,e)
 state,e:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
  []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,pk.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
  banktypes.Balance{Address:owner.String(),Coins:sdk.NewCoins(funds)},
  banktypes.Balance{Address:peer.String(),Coins:sdk.NewCoins(extra,foreign)})
 require.NoError(t,e)
 genesis,expected:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,e:=json.Marshal(state);require.NoError(t,e)
 params:=*simtestutil.DefaultConsensusParams
 _,e=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,e)
 view:=func()sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:a.LastBlockHeight(),Time:lastTime})}
 step:=func(h int64,at time.Time,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper()
  res,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:at,NextValidatorsHash:vals.Hash(),Txs:txs})
  require.NoError(t,e);require.Len(t,res.TxResults,len(txs))
  _,e=a.Commit();require.NoError(t,e);lastTime=at
  assertBankSupply(t,a)
  return res.TxResults
 }
 step(1,start)
 require.NoError(t,k.InitNativeFixture(view()))
 m:=creator.AppModule{Store:claims.Store};m.InitGenesis(view(),nil,m.DefaultGenesis(nil))
 a.BankKeeper.AppendSendRestriction(k.Observe)
 supply:=a.BankKeeper.GetSupply(view(),lock.NativeDenom)
 balance:=func(addr sdk.AccAddress)sdk.Coin{return a.BankKeeper.GetBalance(view(),addr,lock.NativeDenom)}
 check:=func(o,v sdk.Coin){t.Helper();require.Equal(t,o,balance(owner));require.Equal(t,v,balance(vault));require.Equal(t,supply,a.BankKeeper.GetSupply(view(),lock.NativeDenom))}
 zero:=sdk.NewInt64Coin(lock.NativeDenom,0)
 sign:=func(addr sdk.AccAddress,key *secp256k1.PrivKey,chain string,gas uint64,msgs ...sdk.Msg)[]byte{
  t.Helper()
  acc:=a.AuthKeeper.GetAccount(view(),addr);require.NotNil(t,acc)
  signed,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)),a.TxConfig(),msgs,nil,gas,chain,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key)
  require.NoError(t,e)
  bz,e:=a.TxConfig().TxEncoder()(signed);require.NoError(t,e);return bz
 }
 const gas=1000000
 tx:=func(msgs ...sdk.Msg)[]byte{return sign(owner,pk,restoreChain,gas,msgs...)}
 deposit:=&MsgLockNativeCitizen{Owner:owner.String()}
 refund:=&MsgReleaseCitizen{Owner:owner.String()}
 claim:=&MsgClaimSlot{Owner:owner.String(),Row:2,Position:1}
 fail:=func(h int64,at time.Time,bz []byte){t.Helper();require.NotZero(t,step(h,at,bz)[0].Code)}
 success:=func(h int64,at time.Time,bz []byte){t.Helper();out:=step(h,at,bz)[0];require.Zero(t,out.Code,out.Log)}
 at:=func(n int64)time.Time{return start.Add(time.Duration(n)*time.Second)}
 // A wallet with no Citizen history may start a project immediately.
 peerDraft:=&MsgStartCreatorProject{Owner:peer.String(),Name:"pitrone"}
 outcomes:=step(2,at(2),tx(deposit,deposit),sign(peer,peerKey,restoreChain,gas,peerDraft))
 require.NotZero(t,outcomes[0].Code)
 require.Zero(t,outcomes[1].Code,outcomes[1].Log)
 draft,e:=claims.Store.Draft(view(),peer,"pitrone");require.NoError(t,e)
 require.EqualValues(t,2,draft.Height);require.EqualValues(t,1,draft.TxIndex)
 require.False(t,view().KVStore(k.Key).Has(peer))
 require.Equal(t,extra,balance(peer))
 _,e=claims.Store.Project(view(),"pitrone");require.Error(t,e)
 _,e=claims.ReviewTokenAuthority(view(),k,peer,"pitrone","factory/"+hex.EncodeToString(peer)+"/pitrone");require.Error(t,e)
 check(funds,zero);require.False(t,view().KVStore(k.Key).Has(owner))
 fail(3,at(3),sign(owner,pk,"wrong-chain",gas,deposit))
 fail(4,at(4),sign(owner,peerKey,restoreChain,gas,deposit))
 check(funds,zero)
 peerDeposit:=&MsgLockNativeCitizen{Owner:peer.String()}
 fail(5,at(5),sign(peer,peerKey,restoreChain,gas,peerDeposit))
 require.Equal(t,foreign,a.BankKeeper.GetBalance(view(),peer,foreign.Denom))
 require.False(t,view().KVStore(k.Key).Has(peer))
 success(6,at(6),sign(peer,peerKey,restoreChain,gas,banktypes.NewMsgSend(peer,vault,sdk.NewCoins(extra))))
 check(funds,extra)
 _,e=k.Eligible(view(),owner);require.Error(t,e)
 fail(7,at(7),tx(banktypes.NewMsgSend(owner,vault,sdk.NewCoins(principal))))
 check(funds,extra)
 signed:=tx(deposit)
 success(8,at(8),signed)
 checkCitizenUniqueProof(t,a,k,owner,at(8),false)
 check(funds.Sub(principal),principal.Add(extra))
 fail(9,at(9),signed)
 check(funds.Sub(principal),principal.Add(extra))
 fail(10,at(10),tx(refund))
 image:=recoveryImage(t,db)
 restored,e:=restoreImage(image,sha256.Sum256(image));require.NoError(t,e)
 a,k,claims=open(restored,true)
 require.EqualValues(t,10,a.LastBlockHeight())
 check(funds.Sub(principal),principal.Add(extra))
 mature:=at(8).Add(time.Duration(lock.Year)*time.Second)
 fail(11,mature.Add(-time.Second),tx(claim))
 fail(12,mature,tx(claim,refund))
 check(funds.Sub(principal),principal.Add(extra))
 _,e=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],2);require.Error(t,e)
 success(13,mature.Add(time.Second),tx(claim))
 checkCitizenUniqueProof(t,a,k,owner,mature.Add(time.Second),true)
 receipt,e:=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],2);require.NoError(t,e)
 require.Equal(t,hex.EncodeToString(owner),receipt.Owner);require.EqualValues(t,13,receipt.Height)
 fail(14,mature.Add(2*time.Second),tx(refund,refund))
 check(funds.Sub(principal),principal.Add(extra))
 success(15,mature.Add(3*time.Second),tx(refund))
 checkCitizenUniqueProof(t,a,k,owner,mature.Add(3*time.Second),false)
 check(funds,extra)
 _,e=k.Eligible(view(),owner);require.Error(t,e)
 // The old funded claim remains recorded, but a released Citizen
 // lock cannot authorize a new project even after the claim cooldown.
 require.Error(t,claims.OpenProjectFromSDK(view(),k,owner,creator.OpenProjectRequest{Root:creator.AssetRoot,Name:"pitrone",Creator:"studio",Cap:"1000000",Slot:2,Decimals:6}))
 success(16,mature.Add(4*time.Second),tx(deposit))
 check(funds.Sub(principal),principal.Add(extra))
 laterClaim:=&MsgClaimSlot{Owner:owner.String(),Row:2,Position:2}
 fail(17,mature.Add(5*time.Second),tx(laterClaim))
 saved:=recoveryImage(t,restored)
 finalDB,e:=restoreImage(saved,sha256.Sum256(saved));require.NoError(t,e)
 a,k,claims=open(finalDB,true)
 require.EqualValues(t,17,a.LastBlockHeight())
 check(funds.Sub(principal),principal.Add(extra))
 got,e:=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],2);require.NoError(t,e);require.Equal(t,receipt,got)
 _,e=k.Eligible(view(),owner);require.Error(t,e)
 nextMaturity:=mature.Add(4*time.Second+time.Duration(lock.Year)*time.Second)
 fail(18,nextMaturity.Add(-time.Second),tx(laterClaim))
 success(19,nextMaturity,tx(laterClaim))
 checkCitizenUniqueProof(t,a,k,owner,nextMaturity,true)
 h,e:=k.Eligible(view(),owner);require.NoError(t,e);require.Len(t,h.Events,3)
 final,e:=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],3);require.NoError(t,e)
 require.Equal(t,hex.EncodeToString(owner),final.Owner);require.EqualValues(t,19,final.Height)
 check(funds.Sub(principal),principal.Add(extra))
 // K3.2A extends this already CI-tested lifecycle with a signed
 // project opening. The second claim's own 30-day wait applies.
 openProject:=&MsgOpenCreatorProject{Owner:owner.String(),Root:creator.AssetRoot,Slot:3,Name:"pitrone",Creator:"studio",Cap:"1000000",Decimals:6}
 deadline:=nextMaturity.Add(time.Duration(creatorpolicy.Wait)*time.Second)
 oldRegistry,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 fail(20,deadline.Add(-time.Second),tx(openProject))
 fail(21,deadline,sign(owner,peerKey,restoreChain,gas,openProject))
 bad:=*openProject;bad.Slot=999999
 fail(22,deadline.Add(time.Second),tx(&bad))
 bad=*openProject;bad.Root="wrong"
 fail(23,deadline.Add(2*time.Second),tx(&bad))
 bad=*openProject;bad.Decimals=256
 fail(24,deadline.Add(3*time.Second),tx(&bad))
 // Both message orders must roll back without preserving a charter
 // or refund: current coverage and timestamp history are inseparable.
 peerBefore:=balance(peer)
 payment:=banktypes.NewMsgSend(owner,peer,sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,1)))
 fail(25,deadline.Add(4*time.Second),tx(refund,payment,openProject))
 require.Equal(t,peerBefore,balance(peer))
 check(funds.Sub(principal),principal.Add(extra))
 fail(26,deadline.Add(5*time.Second),tx(openProject,payment,refund))
 require.Equal(t,peerBefore,balance(peer))
 check(funds.Sub(principal),principal.Add(extra))
 unchanged,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,oldRegistry,unchanged)
 _,e=claims.Store.Project(view(),"pitrone");require.Error(t,e)
 signedProject:=tx(openProject)
 success(27,deadline.Add(6*time.Second),signedProject)
 project,e:=claims.Store.Project(view(),"pitrone");require.NoError(t,e)
 require.Equal(t,"pending",project.Project.Status)
 require.Equal(t,"studio",project.Creator)
 require.Equal(t,hex.EncodeToString(owner),project.Controller)
 require.EqualValues(t,3,project.Project.Slot)
 require.Equal(t,"1000000",project.Project.Charter.Cap)
 require.EqualValues(t,6,project.Project.Charter.Decimals)
 require.Equal(t,"factory/"+hex.EncodeToString(owner)+"/pitrone",project.Project.Charter.Denom)
 require.True(t,a.BankKeeper.GetSupply(view(),project.Project.Charter.Denom).IsZero())
 fail(28,deadline.Add(7*time.Second),signedProject)
 second:=*openProject;second.Name="other";second.Slot=2
 fail(29,deadline.Add(8*time.Second),tx(&second))
 check(funds.Sub(principal),principal.Add(extra))
 projectImage:=recoveryImage(t,finalDB)
 projectDB,e:=restoreImage(projectImage,sha256.Sum256(projectImage));require.NoError(t,e)
 a,k,claims=open(projectDB,true)
 require.EqualValues(t,29,a.LastBlockHeight())
 recovered,e:=claims.Store.Project(view(),"pitrone");require.NoError(t,e);require.Equal(t,project,recovered)
 recoveredClaim,e:=claims.ReceiptFor(view(),expected.GenesisSlotRoot[:],3);require.NoError(t,e);require.Equal(t,final,recoveredClaim)
 check(funds.Sub(principal),principal.Add(extra))
 // Pending charter does not confer token authority or mint rights.
 _,e=claims.ReviewTokenAuthority(view(),k,owner,"pitrone",project.Project.Charter.Denom);require.Error(t,e)
 require.True(t,a.BankKeeper.GetSupply(view(),project.Project.Charter.Denom).IsZero())
 // Draft namespaces do not reserve other wallets' project names.
 restoredDraft,e:=claims.Store.Draft(view(),peer,"pitrone");require.NoError(t,e);require.Equal(t,draft,restoredDraft)
 ownerDraft:=&MsgStartCreatorProject{Owner:owner.String(),Name:"pitrone"}
 success(30,deadline.Add(9*time.Second),tx(ownerDraft))
 d2,e:=claims.Store.Draft(view(),owner,"pitrone");require.NoError(t,e);require.NotEqual(t,draft.Owner,d2.Owner)
 fail(31,deadline.Add(10*time.Second),tx(ownerDraft))
 foreignDraft:=&MsgStartCreatorProject{Owner:owner.String(),Name:"foreign"}
 fail(32,deadline.Add(11*time.Second),sign(owner,peerKey,restoreChain,gas,foreignDraft))
 _,e=claims.Store.Draft(view(),owner,"foreign");require.Error(t,e)
 temp:=&MsgStartCreatorProject{Owner:peer.String(),Name:"rollback"}
 fail(33,deadline.Add(12*time.Second),sign(peer,peerKey,restoreChain,gas,temp,peerDraft))
 _,e=claims.Store.Draft(view(),peer,"rollback");require.Error(t,e)
 _,e=k.Eligible(view(),peer);require.Error(t,e)
 check(funds.Sub(principal),principal.Add(extra))
 require.Equal(t,foreign,a.BankKeeper.GetBalance(view(),peer,foreign.Denom))
 // Explicit fixture-only migration on a committed V2 export. The next
 // ABCI block persists both index and reservation version markers.
 pin:=func()string{raw,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);h:=sha256.Sum256(raw);return hex.EncodeToString(h[:])}
 require.NoError(t,claims.Store.InstallPortfolioIndex(view(),33,pin()))
 require.NoError(t,claims.Store.InstallMultiRegistry(view(),33,pin()))
 migrated,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 duplicate:=second;duplicate.Slot=3
 fail(34,deadline.Add(13*time.Second),tx(&duplicate))
 unchanged,e=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,migrated,unchanged)
 success(35,deadline.Add(14*time.Second),tx(&second))
 other,e:=claims.Store.Project(view(),"other");require.NoError(t,e)
 require.EqualValues(t,2,other.Project.Slot)
 require.Equal(t,"pending",other.Project.Status)
 check(funds.Sub(principal),principal.Add(extra))
 manage:=func(name,kind string)*MsgManageCreatorProject{return &MsgManageCreatorProject{Owner:owner.String(),Project:name,Kind:kind}}
 activate:=manage("pitrone","activate")
 fail(36,deadline.Add(15*time.Second),sign(owner,peerKey,restoreChain,gas,activate))
 fail(37,deadline.Add(16*time.Second),tx(activate,manage("missing","activate")))
 first,e:=claims.Store.Project(view(),"pitrone");require.NoError(t,e);require.Equal(t,"pending",first.Project.Status)
 success(38,deadline.Add(17*time.Second),tx(activate,manage("other","activate")))
 review:=func(name,denom string)error{_,e:=claims.ReviewTokenAuthority(view(),k,owner,name,denom);return e}
 require.NoError(t,review("pitrone",project.Project.Charter.Denom))
 require.NoError(t,review("other",other.Project.Charter.Denom))
 require.Error(t,review("other",project.Project.Charter.Denom))
 require.True(t,a.BankKeeper.GetSupply(view(),other.Project.Charter.Denom).IsZero())
 success(39,deadline.Add(18*time.Second),tx(manage("pitrone","pause"),manage("pitrone","archive")))
 require.Error(t,review("pitrone",project.Project.Charter.Denom))
 require.NoError(t,review("other",other.Project.Charter.Denom))
 idx,e:=claims.Store.PortfolioIndex(view());require.NoError(t,e)
 require.Len(t,idx.ByOwner[hex.EncodeToString(owner)],2)
 require.Equal(t,[]string{other.Project.Charter.Denom},idx.LiveByOwner[hex.EncodeToString(owner)])
 committed,e:=claims.Store.ExportGenesis(view());require.NoError(t,e)
 multiImage:=recoveryImage(t,projectDB)
 multiDB,e:=restoreImage(multiImage,sha256.Sum256(multiImage));require.NoError(t,e)
 a,k,claims=open(multiDB,true)
 require.EqualValues(t,39,a.LastBlockHeight())
 recoveredMulti,e:=claims.Store.ExportGenesis(view());require.NoError(t,e);require.Equal(t,committed,recoveredMulti)
 require.NoError(t,review("other",other.Project.Charter.Denom))
 check(funds.Sub(principal),principal.Add(extra))
 success(40,deadline.Add(19*time.Second),tx(refund))
 check(funds,extra)
 require.Error(t,review("other",other.Project.Charter.Denom))
 success(41,deadline.Add(20*time.Second),tx(manage("other","pause")))
 fail(42,deadline.Add(21*time.Second),tx(manage("other","resume")))
 paused,e:=claims.Store.Project(view(),"other");require.NoError(t,e);require.Equal(t,"paused",paused.Project.Status)
 require.True(t,a.BankKeeper.GetSupply(view(),other.Project.Charter.Denom).IsZero())
 require.True(t,a.BankKeeper.GetSupply(view(),project.Project.Charter.Denom).IsZero())
 check(funds,extra)
 pyramid,_:=exportPyramidGenesis(t,a);assertProductionGenesisEquivalent(t,expected,pyramid)
}
