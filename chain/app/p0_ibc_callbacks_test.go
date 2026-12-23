//go:build p0_integration && burn_runtime

package app

import(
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
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 transfer "github.com/cosmos/ibc-go/v11/modules/apps/transfer"
 transfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 channeltypes "github.com/cosmos/ibc-go/v11/modules/core/04-channel/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Rehearse the actual ICS-20 application callbacks across two independent
// SDK databases and chain IDs, under the existing guarded runtime overlay.
// The fixture directly invokes callbacks; it does NOT establish clients,
// connections or channels, verify packet proofs or exercise core replay
// protection. The two apps use cloned test genesis accounts for convenience.
// No real relayer, trusted header, production packet or live home is used.
func rehearseIBCTransferCallbacks(t *testing.T,a *App,ka money.Keeper,baseA sdk.Context,
 sender,receiver sdk.AccAddress,genesis []byte,start time.Time,validators *cmttypes.ValidatorSet,signer cmttypes.PrivValidator){
 validatorHash:=validators.Hash()
 const chainB="inpinity-ibc-callback-fixture-2"
 require.NotEqual(t,chainB,baseA.ChainID())
 db:=dbm.NewMemDB();defer db.Close()
 key:=storetypes.NewKVStoreKey("p0_monetary_fixture")
 b:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{
  flags.FlagHome:t.TempDir(),"p0-monetary-key":key,"p0-burn-chain":chainB},
  baseapp.SetChainID(chainB),func(app *baseapp.BaseApp){app.MountStores(key)})
 kb,err:=money.New(key,b.BankKeeper,money.Config{ChainID:chainB,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2})
 require.NoError(t,err)
 params:=*simtestutil.DefaultConsensusParams
 _,err=b.InitChain(&abci.RequestInitChain{ChainId:chainB,InitialHeight:1,Time:start,AppStateBytes:genesis,ConsensusParams:&params})
 require.NoError(t,err)
 _,err=b.FinalizeBlock(&abci.RequestFinalizeBlock{Height:1,Time:start.Add(time.Second),NextValidatorsHash:validatorHash})
 require.NoError(t,err);_,err=b.Commit();require.NoError(t,err)
 view:=func()sdk.Context{return b.NewUncachedContext(false,cmtproto.Header{ChainID:chainB,Height:b.LastBlockHeight(),Time:start.Add(time.Duration(b.LastBlockHeight())*time.Second)})}
 require.NoError(t,kb.InitNative(view(),b.AuthKeeper))
 _,err=b.FinalizeBlock(&abci.RequestFinalizeBlock{Height:2,Time:start.Add(2*time.Second),NextValidatorsHash:validatorHash})
 require.NoError(t,err);_,err=b.Commit();require.NoError(t,err)
 // Leave both callback branches uncommitted; application-level callbacks
 // operate on real bank/transfer stores in two separate SDK caches.
 ca,_:=baseA.CacheContext()
 cb,_:=view().CacheContext()
 baseLedgerA,err:=ka.VerifyBlockSettlement(ca);require.NoError(t,err)
 baseLedgerB,err:=kb.VerifyBlockSettlement(cb);require.NoError(t,err)
 baseOwner:=a.BankKeeper.GetBalance(ca,sender,p0Denom).Amount
 baseReceiver:=b.BankKeeper.GetBalance(cb,receiver,p0Denom).Amount
 ma,mb:=transfer.NewIBCModule(a.TransferKeeper),transfer.NewIBCModule(b.TransferKeeper)
 const port="transfer"
 const chA="channel-0"
 const chB="channel-1"
 denom:=transfertypes.NewDenom(p0Denom,transfertypes.NewHop(port,chB))
 voucher:=denom.IBCDenom()
 escrow:=transfertypes.GetEscrowAddress(port,chA)
 require.True(t,a.BankKeeper.GetBalance(ca,escrow,p0Denom).Amount.IsZero())
 require.True(t,a.TransferKeeper.GetTotalEscrowForDenom(ca,p0Denom).Amount.IsZero())
 require.True(t,b.BankKeeper.GetSupply(cb,voucher).Amount.IsZero())

 // At every boundary native ledgers are identical to the starting
 // snapshots. Escrow = outstanding remote vouchers + explicitly pending
 // outbound or returning amount (before receipt or refund).
 check:=func(locked,outstanding,pending int64){
  t.Helper()
  require.Equal(t,locked,outstanding+pending)
  require.Equal(t,sdkmath.NewInt(locked),a.BankKeeper.GetBalance(ca,escrow,p0Denom).Amount)
  require.Equal(t,sdkmath.NewInt(locked),a.TransferKeeper.GetTotalEscrowForDenom(ca,p0Denom).Amount)
  require.Equal(t,baseOwner.SubRaw(locked),a.BankKeeper.GetBalance(ca,sender,p0Denom).Amount)
  require.Equal(t,sdkmath.NewInt(outstanding),b.BankKeeper.GetSupply(cb,voucher).Amount)
  require.Equal(t,sdkmath.NewInt(outstanding),b.BankKeeper.GetBalance(cb,receiver,voucher).Amount)
  require.Equal(t,baseReceiver,b.BankKeeper.GetBalance(cb,receiver,p0Denom).Amount)
  require.True(t,b.TransferKeeper.GetTotalEscrowForDenom(cb,p0Denom).Amount.IsZero())
  sa,err:=ka.VerifyBlockSettlement(ca);require.NoError(t,err);require.Equal(t,baseLedgerA,sa)
  sb,err:=kb.VerifyBlockSettlement(cb);require.NoError(t,err);require.Equal(t,baseLedgerB,sb)
 }
 var seqA,seqB uint64
 packet:=func(returning bool,units int64,badReceiver bool)channeltypes.Packet{
  t.Helper()
  src,dst:=chA,chB
  sourceOwner,destOwner:=sender,receiver
  context:=ca
  keeper:=a.TransferKeeper
  coinDenom:=p0Denom
  seqA++
  seq:=seqA
  if returning{
   seqA--;seqB++;seq=seqB
   src,dst=chB,chA;sourceOwner,destOwner=receiver,sender
   context=cb;keeper=b.TransferKeeper;coinDenom=voucher
  }
  token,err:=keeper.TokenFromCoin(context,sdk.NewInt64Coin(coinDenom,units));require.NoError(t,err)
  require.NoError(t,keeper.SendTransfer(context,port,src,token,sourceOwner))
  to:=destOwner.String();if badReceiver{to="invalid-address"}
  data:=transfertypes.NewFungibleTokenPacketData(token.Denom.Path(),token.Amount,sourceOwner.String(),to,"fixture")
  return channeltypes.NewPacket(data.GetBytes(),seq,port,src,port,dst,clienttypes.NewHeight(0,100),0)
 }
 check(0,0,0)
 outbound:=packet(false,100,false);check(100,0,100)
 ack:=mb.OnRecvPacket(cb,transfertypes.V1,outbound,receiver)
 require.True(t,ack.Success());check(100,100,0)
 require.NoError(t,ma.OnAcknowledgementPacket(ca,transfertypes.V1,outbound,ack.Acknowledgement(),sender))
 traced,err:=b.TransferKeeper.GetDenomFromIBCDenom(cb,voucher);require.NoError(t,err);require.Equal(t,denom,traced)
 check(100,100,0)

 // Return burns vouchers first, then releases the exact native backing.
 returned:=packet(true,30,false);check(100,70,30)
 ack=ma.OnRecvPacket(ca,transfertypes.V1,returned,sender);require.True(t,ack.Success())
 require.NoError(t,mb.OnAcknowledgementPacket(cb,transfertypes.V1,returned,ack.Acknowledgement(),receiver))
 check(70,70,0)

 // A timeout callback refunds a pending native send without minting.
 timed:=packet(false,20,false);check(90,70,20)
 require.NoError(t,ma.OnTimeoutPacket(ca,transfertypes.V1,timed,sender));check(70,70,0)
 // A failed receive produces a real error acknowledgement; the receiving
 // cache is discarded just as the core handler would on failed receive.
 failed:=packet(false,15,true);check(85,70,15)
 failedRecv,_:=cb.CacheContext()
 ack=mb.OnRecvPacket(failedRecv,transfertypes.V1,failed,receiver);require.False(t,ack.Success())
 require.NoError(t,ma.OnAcknowledgementPacket(ca,transfertypes.V1,failed,ack.Acknowledgement(),sender));check(70,70,0)

 // Returning voucher timeout and failed acknowledgement remint only
 // the previously burned vouchers, never native uinpi.
 timeoutReturn:=packet(true,10,false);check(70,60,10)
 require.NoError(t,mb.OnTimeoutPacket(cb,transfertypes.V1,timeoutReturn,receiver));check(70,70,0)
 failedReturn:=packet(true,5,true);check(70,65,5)
 failedRecvA,_:=ca.CacheContext()
 ack=ma.OnRecvPacket(failedRecvA,transfertypes.V1,failedReturn,sender);require.False(t,ack.Success())
 require.NoError(t,mb.OnAcknowledgementPacket(cb,transfertypes.V1,failedReturn,ack.Acknowledgement(),receiver));check(70,70,0)

 last:=packet(true,70,false);check(70,0,70)
 ack=ma.OnRecvPacket(ca,transfertypes.V1,last,sender);require.True(t,ack.Success())
 require.NoError(t,mb.OnAcknowledgementPacket(cb,transfertypes.V1,last,ack.Acknowledgement(),receiver));check(0,0,0)
 t.Log("PASS two SDK app ICS-20 callback lifecycle: native escrow, voucher trace, partial/full return, both-direction timeout and error acknowledgement refunds; native ledgers conserved; no core packet proof or relayer")
 t.Run("CoreProofAndReplay",func(t *testing.T){
  rehearseIBCCoreProofs(t,a,b,ka,kb,baseA,view(),sender,receiver,start,validators,signer)
 })
 t.Run("ConnectionChannelHandshake",func(t *testing.T){
  rehearseIBCHandshake(t,a,b,ka,kb,baseA.ChainID(),chainB,start,validators,signer,sender,receiver)
 })
}
