package app

import (
 "encoding/json"
 "crypto/sha256"
 "encoding/hex"
 "math/rand"
 "path/filepath"
 "testing"
 "time"

 authmodulev1 "cosmossdk.io/api/cosmos/auth/module/v1"
 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
 slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 pyramid "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

func TestRegularNativeReleaseProfileIsolated(t *testing.T) {
 beforePerms:=GetMaccPerms()
 beforeBlocked:=BlockedAddresses()
 denom,power:=sdk.DefaultBondDenom,sdk.DefaultPowerReduction
 p,err:=InspectNativeRelease();require.NoError(t,err)
 require.Equal(t,"uinpi",p.Denom)
 require.Equal(t,"1000000000000000000",p.PowerReduction)
 require.Contains(t,p.Architecture.Modules,money.ModuleName)
 require.Contains(t,p.Architecture.StoreProbes,money.ModuleName)
 require.Empty(t,p.Architecture.AccountPermissions["mint"])
 for name,permissions:=range money.PermissionPlan(){
  require.Contains(t,p.Architecture.AccountPermissions,name)
  require.ElementsMatch(t,permissions,p.Architecture.AccountPermissions[name])
 }
 require.True(t,p.ReceiptRecorderEnabled)
 require.False(t,p.LiveStartupEnabled);require.False(t,p.RarityMessagesEnabled);require.False(t,p.ProductionAuthorized)
 require.Equal(t,beforePerms,GetMaccPerms())
 require.Equal(t,beforeBlocked,BlockedAddresses())
 require.Equal(t,denom,sdk.DefaultBondDenom);require.Equal(t,power,sdk.DefaultPowerReduction)
 a,_:=newPyramidGenesisTestApp(t)
 require.NotContains(t,a.ModuleManager.Modules,money.ModuleName)
 require.Nil(t,a.GetKey(money.ModuleName))
}

// Same exact ABCI inputs are applied to a persistent database across a
// close/reopen and to a separate fresh database. Votes/header hashes are
// explicit fixture inputs, NOT CometBFT signed commits.
func TestRegularNativeReleaseBlockLifecycle(t *testing.T){
 home:=t.TempDir()
 replayHome:=t.TempDir()
 unit:=sdkmath.NewInt(1000000000000000000)
 coins:=func(n int64)sdk.Coins{return sdk.NewCoins(sdk.NewCoin("uinpi",unit.MulRaw(n)))}
 start:=time.Unix(1700000000,0).UTC()
 config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
 vals,err:=config.ValidatorSet();require.NoError(t,err);require.Len(t,vals.Validators,1)
 priv,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner:=sdk.AccAddress(priv.PubKey().Address());peer:=sdk.AccAddress(peerKey.PubKey().Address())
 var initReq abci.RequestInitChain
 var tx []byte
 var blockEvents []abci.Event
 type snapshot struct{
  AppHash,ArchivePin,GenesisRoot string
  Height int64
  Settlement money.BlockSettlement
  Receipt eligibility.Observed
 }
 view:=func(a *App)sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{
  ChainID:nativeReleaseNetwork,Height:a.LastBlockHeight(),Time:start.Add(time.Duration(a.LastBlockHeight())*time.Second)})}
 capture:=func(a *App)snapshot{
  t.Helper();ctx:=view(a)
  k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  report,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
  _,pin,err:=k.ExportStore(ctx);require.NoError(t,err)
  p,err:=a.PyramidKeeper.ReadSlotSnapshot(ctx);require.NoError(t,err)
  var receipt eligibility.Observed
  if a.LastBlockHeight()>=2{
   receipt,err=eligibility.ReadObserved(ctx,a.nativeRelease.key,2,0);require.NoError(t,err)
   require.Equal(t,hex.EncodeToString(owner),receipt.Receipt.Owner)
   require.Equal(t,uint64(1),receipt.Receipt.Fund.Ordinal)
   require.Equal(t,unit.QuoRaw(100),receipt.PaidFee)
  }
  assertBankSupply(t,a)
  return snapshot{hex.EncodeToString(a.LastCommitID().Hash),pin,hex.EncodeToString(p.Root[:]),a.LastBlockHeight(),report,receipt}
 }
 step:=func(a *App,h int64,txs ...[]byte)snapshot{
  t.Helper()
  hash:=sha256.Sum256([]byte{0x49,byte(h)})
  req:=&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),
   Hash:hash[:],NextValidatorsHash:vals.Hash(),ProposerAddress:vals.Validators[0].Address,Txs:txs}
  if h>1{req.DecidedLastCommit=abci.CommitInfo{Votes:[]abci.VoteInfo{{
   Validator:abci.Validator{Address:vals.Validators[0].Address,Power:1},BlockIdFlag:cmtproto.BlockIDFlagCommit,
  }}}}
  res,err:=a.FinalizeBlock(req);require.NoError(t,err)
  blockEvents=append([]abci.Event(nil),res.Events...)
  require.Len(t,res.TxResults,len(txs))
  for _,r:=range res.TxResults{require.Zero(t,r.Code,r.Log)}
  _,err=a.Commit();require.NoError(t,err)
  return capture(a)
 }
 open:=func(dir string,fn func(*App)error){
  t.Helper()
  db,err:=dbm.NewGoLevelDB("native-review",dir,nil);require.NoError(t,err);defer db.Close()
  // Only this serial test selects the protected vault account candidate.
  // Normal InspectNativeRelease / daemon permissions remain unchanged.
  n,e:=newNativeReleaseOptions(filepath.Join(dir,"home"));require.NoError(t,e)
  for _,name:=range money.ProtectedVaultModuleNames(){
   n.permissions=append(n.permissions,&authmodulev1.ModuleAccountPermission{Account:name})
   n.blocked=append(n.blocked,name)
  }
  require.NoError(t,withNativeReviewOptions(n,db,fn))
 }
 var initial,first,third,fourth snapshot
 open(home,func(a *App)error{
  state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
   []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,priv.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
   banktypes.Balance{Address:owner.String(),Coins:coins(10)},
   banktypes.Balance{Address:peer.String(),Coins:coins(1)})
  require.NoError(t,err)
  var mg minttypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[minttypes.ModuleName],&mg);mg.Params.MintDenom="uinpi"
  state[minttypes.ModuleName]=a.AppCodec().MustMarshalJSON(&mg)
  var gg govv1.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[govtypes.ModuleName],&gg)
  gg.Params.MinDeposit=coins(1);gg.Params.ExpeditedMinDeposit=coins(4)
  state[govtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&gg)
  // SDK simulation helper imports bonded validators directly, not through
  // gentxs. Populate the matching signing info in the fixture Genesis;
  // do not bypass the real slashing module's BeginBlocker.
  var sg slashingtypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state[slashingtypes.ModuleName],&sg)
  cons:=sdk.ConsAddress(vals.Validators[0].Address)
  sg.SigningInfos=[]slashingtypes.SigningInfo{{Address:cons.String(),
   ValidatorSigningInfo:slashingtypes.NewValidatorSigningInfo(cons,1,0,time.Unix(0,0).UTC(),false,0)}}
  state[slashingtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&sg)
  genesis,_:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
  accounts,err:=a.nativeGenesisAccounts(state,nil);require.NoError(t,err)
  require.Equal(t,unit.MulRaw(12).String(),accounts.Supply);require.Equal(t,unit.String(),accounts.Bonded)
  var bank banktypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state["bank"],&bank)
  origBank:=state["bank"]
  for i,b:=range bank.Balances{if b.Address==authtypes.NewModuleAddress(stakingtypes.BondedPoolName).String(){bank.Balances[i].Coins=coins(2)}}
  bank.Supply=nil;state["bank"]=a.AppCodec().MustMarshalJSON(&bank)
  _,err=a.nativeGenesisAccounts(state,nil);require.ErrorContains(t,err,"bonded pool balance")
  state["bank"]=origBank
  var sgReview stakingtypes.GenesisState
  a.AppCodec().MustUnmarshalJSON(state["staking"],&sgReview);origStaking:=state["staking"]
  sgReview.Delegations[0].Shares=sdkmath.LegacyNewDec(2)
  state["staking"]=a.AppCodec().MustMarshalJSON(&sgReview)
  _,err=a.nativeGenesisAccounts(state,nil);require.ErrorContains(t,err,"share total")
  state["staking"]=origStaking
  origAuth:=state["auth"]
  badAuth:=authtypes.NewGenesisState(authtypes.DefaultParams(),authtypes.GenesisAccounts{
   authtypes.NewBaseAccount(owner,priv.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0),
   authtypes.NewEmptyModuleAccount("mint","minter")})
  state["auth"]=a.AppCodec().MustMarshalJSON(badAuth)
  _,err=a.nativeGenesisAccounts(state,nil);require.ErrorContains(t,err,"module account permission")
  state["auth"]=origAuth
  raw,err:=json.Marshal(state);require.NoError(t,err)
  params:=*simtestutil.DefaultConsensusParams
  initReq=abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params}
  require.NoError(t,a.validateNativeReviewGenesis(&initReq))
  bad:=initReq;bad.ChainId="inpinity-pyramid-1";require.Error(t,a.validateNativeReviewGenesis(&bad))
  bad=initReq;bad.InitialHeight=2;require.Error(t,a.validateNativeReviewGenesis(&bad))
  original:=state["pyramid"];state["pyramid"]=a.AppCodec().MustMarshalJSON(pyramid.DefaultGenesis())
  bad=initReq;bad.AppStateBytes,err=json.Marshal(state);require.NoError(t,err)
  require.ErrorContains(t,a.validateNativeReviewGenesis(&bad),"root or geometry")
  state["pyramid"]=original
  original=state[minttypes.ModuleName];mg.Params.MintDenom="stake"
  state[minttypes.ModuleName]=a.AppCodec().MustMarshalJSON(&mg)
  bad.AppStateBytes,err=json.Marshal(state);require.NoError(t,err)
  require.ErrorContains(t,a.validateNativeReviewGenesis(&bad),"denomination")
  state[minttypes.ModuleName]=original
  _,err=a.InitChain(&initReq);require.NoError(t,err)
  initial=step(a,1);require.Zero(t,initial.Settlement.Ordinal);require.True(t,initial.Settlement.RegularBurned.IsZero())
  acc:=a.AuthKeeper.GetAccount(view(a),owner)
  signed,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),a.TxConfig(),
   []sdk.Msg{banktypes.NewMsgSend(owner,peer,coins(1))},sdk.NewCoins(sdk.NewCoin("uinpi",unit.QuoRaw(100))),
   500000,nativeReleaseNetwork,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},priv)
  require.NoError(t,err);tx,err=a.TxConfig().TxEncoder()(signed);require.NoError(t,err)
  first=step(a,2,tx)
  require.Equal(t,uint64(1),first.Settlement.Ordinal)
  require.Equal(t,initial.Settlement.Gross.Add(unit.MulRaw(100)),first.Settlement.Gross)
  require.Equal(t,initial.Settlement.Net.Add(unit.MulRaw(90)),first.Settlement.Net)
  require.Equal(t,unit.MulRaw(10),first.Settlement.RegularBurned)
  require.Equal(t,unit.MulRaw(2),first.Settlement.RarityReserve)
  require.True(t,first.Settlement.ExternalBurned.IsZero())
  reviewNativeSupplySDKCache(t,a,view(a),owner,reviewSHA(initReq.AppStateBytes))
  reviewNativeF1VaultRoute(t,a,view(a),sdk.ConsAddress(vals.Validators[0].Address))
  // Exercise actual SDK account permissions, not just DI metadata.
  // Cache is never committed, including the deliberate raw-bank bypass.
  ctx:=view(a);cache,_:=ctx.CacheContext()
  for _,p:=range a.nativeRelease.permissions{
   acc:=a.AuthKeeper.GetModuleAccount(cache,p.Account);require.NotNil(t,acc)
   require.ElementsMatch(t,p.Permissions,acc.GetPermissions())
   // The actual AuthKeeper account must bind to the canonical module
   // address, not merely present a matching permissions slice.
   addr:=authtypes.NewModuleAddress(p.Account)
   require.Equal(t,addr,acc.GetAddress())
   stored,ok:=a.AuthKeeper.GetAccount(cache,addr).(sdk.ModuleAccountI)
   require.True(t,ok,"module account identity at canonical address")
   require.Equal(t,p.Account,stored.GetName())
   require.ElementsMatch(t,p.Permissions,stored.GetPermissions())
   _,reserved:=money.PermissionPlan()[p.Account]
   if reserved||p.Account=="mint"{
    require.True(t,a.BankKeeper.BlockedAddr(addr),"protected module recipient: %s",p.Account)
   }
   if p.Account=="mint"||p.Account==money.ModuleName+"_rarity"{
    require.Error(t,a.BankKeeper.MintCoins(cache,p.Account,coins(1)))
    require.Panics(t,func(){_ = a.BankKeeper.BurnCoins(cache,p.Account,coins(1))})
   }
  }
  // Inspect the consumer actually registered by app/ibc.go, rather than
  // constructing a second port that might conceal a DI/wiring regression.
  port:=a.TransferKeeper.BankKeeper
  require.IsType(t,money.IBCTransferBank{},port)
  require.Error(t,port.MintCoins(cache,"transfer",coins(1)))
  require.Error(t,port.BurnCoins(cache,"transfer",coins(1)))
  require.Equal(t,first.Settlement.ActualSupply,a.BankKeeper.GetSupply(cache,"uinpi").Amount)
  require.Error(t,a.BankKeeper.MintCoins(cache,"transfer",coins(1)))
  require.Error(t,a.BankKeeper.MintCoins(cache,money.ModuleName,coins(1)))
  voucher:=sdk.NewCoins(sdk.NewInt64Coin("ibc/AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",7))
  require.Error(t,a.BankKeeper.MintCoins(cache,"transfer",voucher))
  require.NoError(t,port.MintCoins(cache,"transfer",voucher))
  // Check wrong-module and mixed-denom denial with a funded voucher
  // account. Verify actual bank supply and module balances are unchanged.
  transferAddr:=authtypes.NewModuleAddress("transfer")
  monetaryAddr:=authtypes.NewModuleAddress(money.ModuleName)
  voucherDenom:=voucher[0].Denom
  read:=func()[]sdk.Coin{
   return []sdk.Coin{
    a.BankKeeper.GetSupply(cache,"uinpi"),
    a.BankKeeper.GetSupply(cache,voucherDenom),
    a.BankKeeper.GetBalance(cache,transferAddr,"uinpi"),
    a.BankKeeper.GetBalance(cache,transferAddr,voucherDenom),
    a.BankKeeper.GetBalance(cache,monetaryAddr,"uinpi"),
    a.BankKeeper.GetBalance(cache,monetaryAddr,voucherDenom),
   }
  }
  funded:=read()
  require.Equal(t,voucher[0],funded[1])
  require.Equal(t,voucher[0],funded[3])
  mixed:=sdk.NewCoins(coins(1)[0],voucher[0])
  for _,attempt:=range []struct{module string; value sdk.Coins}{
   {money.ModuleName,voucher},
   {"transfer",coins(1)},
   {"transfer",mixed},
  }{
   require.ErrorContains(t,port.MintCoins(cache,attempt.module,attempt.value),"IBC supply firewall")
   require.Equal(t,funded,read())
   require.ErrorContains(t,port.BurnCoins(cache,attempt.module,attempt.value),"IBC supply firewall")
   require.Equal(t,funded,read())
  }
  require.NoError(t,port.BurnCoins(cache,"transfer",voucher))
  require.True(t,a.BankKeeper.GetSupply(cache,voucherDenom).Amount.IsZero())
  require.True(t,a.BankKeeper.GetBalance(cache,transferAddr,voucherDenom).Amount.IsZero())
  // SDK v0.55 key rotation pays a fee to a dedicated pool then
  // burns via the staking consumer port. Exercise that exact bank
  // sequence in a discarded FinalizeBlock cache, not a signed rotation.
  rotation,_:=ctx.WithExecMode(sdk.ExecModeFinalize).CacheContext()
  // Construct scoped ports from the same bank used in the runtime.
  gateway,err:=money.NewBurnGateway(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  stakePort:=gateway.StakingPort()
  fee:=sdk.NewCoins(sdk.NewInt64Coin("uinpi",1000000))
  require.NoError(t,stakePort.SendCoinsFromAccountToModule(rotation,owner,stakingtypes.KeyRotationFeePoolName,fee))
  require.Error(t,gateway.GovernancePort().BurnCoins(rotation,stakingtypes.KeyRotationFeePoolName,fee))
  require.NoError(t,stakePort.BurnCoins(rotation,stakingtypes.KeyRotationFeePoolName,fee))
  ledger,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  rotated,err:=ledger.VerifyBlockSettlement(rotation);require.NoError(t,err)
  require.Equal(t,fee[0].Amount,rotated.ExternalBurned)
  require.Equal(t,first.Settlement.Net.Sub(fee[0].Amount),rotated.Net)
  seq,err:=gateway.Sequence(rotation);require.NoError(t,err);require.Equal(t,uint64(1),seq)
  require.Error(t,stakePort.BurnCoins(rotation,stakingtypes.KeyRotationFeePoolName,fee))
  require.Equal(t,first.Settlement.ActualSupply,a.BankKeeper.GetSupply(ctx,"uinpi").Amount)
  // Raw burn still has no symmetric SDK restriction; discard cache.
  require.NoError(t,a.BankKeeper.BurnCoins(cache,stakingtypes.BondedPoolName,coins(1)))
  k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  _,err=k.VerifyBlockSettlement(cache);require.Error(t,err)
  require.Equal(t,first.Settlement.ActualSupply,a.BankKeeper.GetSupply(ctx,"uinpi").Amount)
  return nil
 })
 open(home,func(a *App)error{
  require.Equal(t,first,capture(a),"persistent restart mismatch")
  feeStart:=captureCommittedSupply(t,a,view(a),reviewSHA(initReq.AppStateBytes))
  feeAccount:=hex.EncodeToString(authtypes.NewModuleAddress(authtypes.FeeCollectorName))
  require.Equal(t,unit.QuoRaw(100).String(),feeStart.Point.State.Bank.Balances[feeAccount],"signed H2 fee available for next-block sweep")
  third=step(a,3)
  feeEnd:=captureCommittedSupply(t,a,view(a),reviewSHA(initReq.AppStateBytes))
  reviewCommittedNativeEmission(t,a.nativeRelease.monetaryConfig(),feeStart,feeEnd,blockEvents)
  require.Equal(t,first.Receipt,third.Receipt)
  require.Equal(t,first.Settlement.Net.Add(unit.MulRaw(90)),third.Settlement.Net)
  k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  roster,err:=k.CompleteRarityReceipts(view(a),first.Receipt.Receipt.Fund,unit.QuoRaw(100));require.NoError(t,err)
  require.Equal(t,[]eligibility.Receipt{first.Receipt.Receipt},roster)
  proofStart:=captureCommittedSupply(t,a,view(a),reviewSHA(initReq.AppStateBytes))
  fourth=step(a,4)
  proofEnd:=captureCommittedSupply(t,a,view(a),reviewSHA(initReq.AppStateBytes))
  reviewCommittedNativeEmission(t,a.nativeRelease.monetaryConfig(),proofStart,proofEnd,blockEvents)
  return nil
 })
 open(replayHome,func(a *App)error{
  require.Zero(t,a.LastBlockHeight())
  _,err:=a.InitChain(&initReq);require.NoError(t,err)
  require.Equal(t,initial,step(a,1),"fresh replay genesis")
  require.Equal(t,first,step(a,2,tx),"fresh replay signed receipt")
  require.Equal(t,third,step(a,3),"fresh replay after restart boundary")
  require.Equal(t,fourth,step(a,4),"fresh replay committed supply boundary")
  return nil
 })
 t.Run("committed-vault-route",func(t *testing.T){reviewCommittedVaultLifecycle(t,initReq,vals.Hash(),vals.Validators[0].Address)})
}
