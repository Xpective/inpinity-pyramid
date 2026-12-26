//go:build p0_integration && burn_runtime

package app

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "strings"
 "math/rand"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 transfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
)

func TestP0NativeBurnRuntime(t *testing.T){
 oldPower,oldDenom:=sdk.DefaultPowerReduction,sdk.DefaultBondDenom
 sdk.DefaultPowerReduction=p0Amount(t,"1");sdk.DefaultBondDenom=p0Denom
 t.Cleanup(func(){sdk.DefaultPowerReduction=oldPower;sdk.DefaultBondDenom=oldDenom})
 require.Empty(t,GetMaccPerms()[minttypes.ModuleName],"isolated overlay required")
 db:=dbm.NewMemDB();defer db.Close()
 key:=storetypes.NewKVStoreKey("p0_monetary_fixture")
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{
  flags.FlagHome:t.TempDir(),"p0-monetary-key":key,"p0-burn-chain":restoreChain},
  baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key)})
 cfg:=money.Config{ChainID:restoreChain,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2}
 k,err:=money.New(key,a.BankKeeper,cfg);require.NoError(t,err)
 gateway,err:=money.NewBurnGateway(key,a.BankKeeper,cfg);require.NoError(t,err)
 // Keep the disposable genesis validator key for signed IBC headers.
 // Never load a live validator key or sign on a production network.
 signer:=cmttypes.NewMockPV()
 validators:=cmttypes.NewValidatorSet([]*cmttypes.Validator{signer.ExtractIntoValidator(1)})
 priv,peerKey:=secp256k1.GenPrivKey(),secp256k1.GenPrivKey()
 owner,peer:=sdk.AccAddress(priv.PubKey().Address()),sdk.AccAddress(peerKey.PubKey().Address())
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),validators,
  []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,priv.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
  banktypes.Balance{Address:owner.String(),Coins:p0Coins(p0Amount(t,"10"))},
  banktypes.Balance{Address:peer.String(),Coins:p0Coins(p0Amount(t,"10"))})
 require.NoError(t,err)
 var mg minttypes.GenesisState
 a.AppCodec().MustUnmarshalJSON(state[minttypes.ModuleName],&mg);mg.Params.MintDenom=p0Denom
 state[minttypes.ModuleName]=a.AppCodec().MustMarshalJSON(&mg)
 var gg govv1.GenesisState
 a.AppCodec().MustUnmarshalJSON(state[govtypes.ModuleName],&gg)
 gg.Params.MinDeposit=p0Coins(p0Amount(t,"1"));gg.Params.ExpeditedMinDeposit=p0Coins(p0Amount(t,"4"))
 gg.Params.MinInitialDepositRatio="0";gg.Params.MinDepositRatio="0"
 gg.Params.ProposalCancelRatio="0.5";gg.Params.ProposalCancelDest=""
 require.NoError(t,gg.Params.ValidateBasic())
 state[govtypes.ModuleName]=a.AppCodec().MustMarshalJSON(&gg)
 genesis,_:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC();params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params})
 require.NoError(t,err)
 view:=func()sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,
  Height:a.LastBlockHeight(),Time:start.Add(time.Duration(a.LastBlockHeight())*time.Second)})}
 step:=func(h int64,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper()
  res,err:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),
   NextValidatorsHash:validators.Hash(),Txs:txs})
  require.NoError(t,err);_,err=a.Commit();require.NoError(t,err)
  assertBankSupply(t,a);return res.TxResults
 }
 step(1);ctx:=view()
 require.NoError(t,k.InitNative(ctx,a.AuthKeeper))
 fee:=p0Amount(t,"0.01")
 sign:=func(key *secp256k1.PrivKey,msg sdk.Msg)[]byte{
  t.Helper()
  acc:=a.AuthKeeper.GetAccount(view(),sdk.AccAddress(key.PubKey().Address()))
  tx,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(11)),a.TxConfig(),[]sdk.Msg{msg},p0Coins(fee),
   3000000,restoreChain,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key)
  require.NoError(t,err);bz,err:=a.TxConfig().TxEncoder()(tx);require.NoError(t,err);return bz
 }
 // Authenticated proposer submits a valid governance message and a real
 // deposit. It is never executed: the proposer will cancel the proposal.
 action:=&banktypes.MsgUpdateParams{Authority:a.GovKeeper.GetAuthority(),Params:a.BankKeeper.GetParams(ctx)}
 proposal,err:=govv1.NewMsgSubmitProposal([]sdk.Msg{action},p0Coins(p0Amount(t,"2")),owner.String(),"",
  "Disposable native burn integration","Test signed cancellation with actual bank accounting",false)
 require.NoError(t,err)
 accepted:=step(2,sign(priv,proposal));require.Len(t,accepted,1);require.Zero(t,accepted[0].Code,accepted[0].Log)
 ctx=view()
 id:=gg.StartingProposalId
 deposited,err:=a.GovKeeper.GetDeposits(ctx,id);require.NoError(t,err);require.Len(t,deposited,1)
 require.Equal(t,p0Coins(p0Amount(t,"2")),sdk.Coins(deposited[0].Amount))
 require.Equal(t,p0Amount(t,"2"),a.BankKeeper.GetBalance(ctx,authtypes.NewModuleAddress(govtypes.ModuleName),p0Denom).Amount)
 // Wrong signer (a real different account) cannot cancel this proposal.
 rejected:=step(3,sign(peerKey,govv1.NewMsgCancelProposal(id,peer.String())))
 require.Len(t,rejected,1);require.NotZero(t,rejected[0].Code)
 ctx=view()
 before,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
 require.True(t,before.ExternalBurned.IsZero())
 seq,err:=gateway.Sequence(ctx);require.NoError(t,err);require.Zero(t,seq)
 ownerBefore:=a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount
 canceled:=step(4,sign(priv,govv1.NewMsgCancelProposal(id,owner.String())))
 require.Len(t,canceled,1);require.Zero(t,canceled[0].Code,canceled[0].Log)
 ctx=view()
 after,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
 require.Equal(t,before.Gross.Add(p0Amount(t,"100")),after.Gross)
 require.Equal(t,before.ActualSupply.Add(p0Amount(t,"90")).Sub(p0Amount(t,"1")),after.ActualSupply)
 require.Equal(t,p0Amount(t,"1"),after.ExternalBurned)
 require.Equal(t,ownerBefore.Add(p0Amount(t,"1")).Sub(fee),a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount)
 require.True(t,a.BankKeeper.GetBalance(ctx,authtypes.NewModuleAddress(govtypes.ModuleName),p0Denom).Amount.IsZero())
 _,err=a.GovKeeper.Proposals.Get(ctx,id);require.Error(t,err)
 deposits,err:=a.GovKeeper.GetDeposits(ctx,id);require.NoError(t,err);require.Empty(t,deposits)
 seq,err=gateway.Sequence(ctx);require.NoError(t,err);require.Equal(t,uint64(1),seq)
 audit,err:=k.AuditBurns(ctx,100);require.NoError(t,err);require.Equal(t,uint64(1),audit.PassportRecords)
 // Exact owning key selected from the complete one-passport fixture.
 // The actual ABCI proofs below are independently queried at H4/H5.
 prefix:=[]byte("external-burn/v1/")
 endPrefix:=append([]byte(nil),prefix...);endPrefix[len(endPrefix)-1]++
 it:=ctx.KVStore(key).Iterator(prefix,endPrefix)
 require.True(t,it.Valid());op:=strings.TrimPrefix(string(it.Key()),string(prefix))
 it.Next();require.False(t,it.Valid());require.NoError(t,it.Close())
 genesisHash:=sha256.Sum256(raw)
 proofAt:=func()(replay.SourceCheckpoint,money.MonetaryStateProof,money.MonetaryStateValue){
  t.Helper()
  commit:=a.LastCommitID()
  var root replay.Hash;require.Len(t,commit.Hash,32);copy(root[:],commit.Hash)
  source:=replay.SourceCheckpoint{Chain:restoreChain,Genesis:genesisHash,AppHash:root,Height:commit.Version}
  read:=func(store string,key []byte)money.MonetaryStateValue{
   r,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+store+"/key",Data:key,Height:commit.Version,Prove:true})
   require.NoError(t,e);require.Zero(t,r.Code,r.Log);require.Equal(t,commit.Version,r.Height)
   return money.MonetaryStateValue{Key:r.Key,Value:r.Value,Proof:r.ProofOps}
  }
  lk,sk,rk,e:=money.NativeMonetaryProofKeysVersion(1);require.NoError(t,e)
  return source,money.MonetaryStateProof{Ledger:read(key.Name(),lk),Supply:read(banktypes.StoreKey,sk),Rarity:read(banktypes.StoreKey,rk)},read(key.Name(),[]byte("external-burn/v1/"+op))
 }
 anchor,ledger,passport:=proofAt()
 record,err:=replay.VerifyBurnSource(anchor,key.Name(),cfg,1,ledger,op,passport);require.NoError(t,err)
 require.Equal(t,op,hex.EncodeToString(record.ID[:]))
 booked,err:=money.VerifyBurnPassportMembership(anchor.AppHash[:],key.Name(),cfg,anchor.Height,1,ledger,op,passport)
 require.NoError(t,err);require.Equal(t,p0Amount(t,"1"),booked.Amount);require.Equal(t,govtypes.ModuleName,booked.Kind)
 wrong:=passport;wrong.Value=append([]byte(nil),passport.Value...);wrong.Value[0]^=1
 _,err=replay.VerifyBurnSource(anchor,key.Name(),cfg,1,ledger,op,wrong);require.Error(t,err)
 _,err=replay.VerifyBurnSource(anchor,key.Name(),cfg,2,ledger,op,passport);require.Error(t,err)
 _,err=replay.VerifyBurnSource(anchor,key.Name(),cfg,1,ledger,strings.Repeat("a",64),passport);require.Error(t,err)
 replayTree:=replay.New();require.NoError(t,replayTree.Add(record))
 // Retry after cancellation must not generate another burn.
 repeated:=step(5,sign(priv,govv1.NewMsgCancelProposal(id,owner.String())))
 require.Len(t,repeated,1);require.NotZero(t,repeated[0].Code)
 ctx=view();seq,err=gateway.Sequence(ctx);require.NoError(t,err);require.Equal(t,uint64(1),seq)
 preSlash,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err);require.Equal(t,after.ExternalBurned,preSlash.ExternalBurned)
 later,laterLedger,laterPassport:=proofAt()
 renewed,err:=replay.VerifyBurnSource(later,key.Name(),cfg,1,laterLedger,op,laterPassport);require.NoError(t,err)
 require.Equal(t,record.ID,renewed.ID);require.NotEqual(t,record.Evidence,renewed.Evidence)
 require.Error(t,replayTree.Add(renewed),"same burn at a later root is still a replay")
 _,err=replay.VerifyBurnSource(later,key.Name(),cfg,1,ledger,op,passport);require.Error(t,err)
 t.Log("Committed signed governance burn passport and historical monetary memberships verified; later root cannot reuse the operation ID")
 // Also test the actual runtime-injected staking keeper (not a manually
 // constructed replacement). No evidence authorization is asserted by
 // this direct privileged call, and its cache is deliberately discarded.
 trial,_:=ctx.WithExecMode(sdk.ExecModeFinalize).CacheContext()
 residual,err:=a.StakingKeeper.Slash(trial,sdk.ConsAddress(validators.Validators[0].Address),
  ctx.BlockHeight(),1,sdkmath.LegacyNewDecWithPrec(1,1))
 require.NoError(t,err);require.Equal(t,p0Amount(t,"0.1"),residual)
 postSlash,err:=k.VerifyBlockSettlement(trial);require.NoError(t,err)
 require.Equal(t,preSlash.ActualSupply.Sub(residual),postSlash.ActualSupply)
 require.Equal(t,preSlash.ExternalBurned.Add(residual),postSlash.ExternalBurned)
 seq,err=gateway.Sequence(trial);require.NoError(t,err);require.Equal(t,uint64(2),seq)
 seq,err=gateway.Sequence(ctx);require.NoError(t,err);require.Equal(t,uint64(1),seq)
 t.Log("PASS runtime-injected SDK governance signed submit/cancel, unauthorized and replay rejected, actual staking slash via DI, raw monetary issuance intact")
 // The actual transfer keeper in the guarded runtime uses the restricted
 // bank port. This is a local SDK accounting test, not a relayed packet.
 ibc,_:=ctx.CacheContext()
 bank:=a.TransferKeeper.BankKeeper
 nativeCoin:=sdk.NewCoin(p0Denom,p0Amount(t,"2"))
 escrow:=transfertypes.GetEscrowAddress("transfer","channel-0")
 ownerStart:=a.BankKeeper.GetBalance(ibc,owner,p0Denom).Amount
 escrowStart:=a.BankKeeper.GetBalance(ibc,escrow,p0Denom).Amount
 totalStart:=a.TransferKeeper.GetTotalEscrowForDenom(ibc,p0Denom).Amount
 require.NoError(t,a.TransferKeeper.EscrowCoin(ibc,owner,escrow,nativeCoin))
 require.Equal(t,ownerStart.Sub(nativeCoin.Amount),a.BankKeeper.GetBalance(ibc,owner,p0Denom).Amount)
 require.Equal(t,escrowStart.Add(nativeCoin.Amount),a.BankKeeper.GetBalance(ibc,escrow,p0Denom).Amount)
 require.Equal(t,totalStart.Add(nativeCoin.Amount),a.TransferKeeper.GetTotalEscrowForDenom(ibc,p0Denom).Amount)
 escrowed,err:=k.VerifyBlockSettlement(ibc);require.NoError(t,err);require.Equal(t,preSlash,escrowed)
 require.NoError(t,a.TransferKeeper.UnescrowCoin(ibc,escrow,owner,nativeCoin))
 require.Equal(t,totalStart,a.TransferKeeper.GetTotalEscrowForDenom(ibc,p0Denom).Amount)
 require.Equal(t,ownerStart,a.BankKeeper.GetBalance(ibc,owner,p0Denom).Amount)
 // Denom separation is checked even when an IBC trace's base is uinpi.
 voucher:=transfertypes.NewDenom(p0Denom,transfertypes.NewHop("transfer","channel-1")).IBCDenom()
 vc:=sdk.NewCoins(sdk.NewInt64Coin(voucher,17))
 require.ErrorContains(t,bank.MintCoins(ibc,transfertypes.ModuleName,p0Coins(sdkmath.OneInt())),"firewall")
 require.ErrorContains(t,bank.BurnCoins(ibc,transfertypes.ModuleName,p0Coins(sdkmath.OneInt())),"firewall")
 require.ErrorContains(t,bank.MintCoins(ibc,govtypes.ModuleName,vc),"firewall")
 require.ErrorContains(t,bank.MintCoins(ibc,transfertypes.ModuleName,sdk.NewCoins(sdk.NewInt64Coin("stake",1))),"firewall")
 require.NoError(t,bank.MintCoins(ibc,transfertypes.ModuleName,vc))
 require.Equal(t,sdkmath.NewInt(17),a.BankKeeper.GetSupply(ibc,voucher).Amount)
 require.NoError(t,bank.SendCoinsFromModuleToAccount(ibc,transfertypes.ModuleName,peer,vc))
 // Enough total voucher supply but no module balance: failed bank burn
 // must leave supply and native accounting unchanged.
 require.Error(t,bank.BurnCoins(ibc,transfertypes.ModuleName,vc))
 require.Equal(t,sdkmath.NewInt(17),a.BankKeeper.GetSupply(ibc,voucher).Amount)
 require.NoError(t,bank.SendCoinsFromAccountToModule(ibc,peer,transfertypes.ModuleName,vc))
 require.NoError(t,bank.BurnCoins(ibc,transfertypes.ModuleName,vc))
 require.True(t,a.BankKeeper.GetSupply(ibc,voucher).Amount.IsZero())
 finalIBC,err:=k.VerifyBlockSettlement(ibc);require.NoError(t,err);require.Equal(t,preSlash,finalIBC)
 seq,err=gateway.Sequence(ibc);require.NoError(t,err);require.Equal(t,uint64(1),seq)
 t.Log("PASS guarded actual IBC transfer keeper native escrow/unescrow, foreign voucher mint/burn, native and cross-module denial, failed burn rollback")
 t.Run("TwoSDKAppsICS20Callbacks",func(t *testing.T){
  rehearseIBCTransferCallbacks(t,a,k,ctx,owner,peer,raw,start,validators,signer)
 })

}
