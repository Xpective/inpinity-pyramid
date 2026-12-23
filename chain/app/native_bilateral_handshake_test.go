//go:build native_ibc_review

package app

import(
 "encoding/hex"
 "testing"

 cmttypes "github.com/cometbft/cometbft/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 transfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 connectiontypes "github.com/cosmos/ibc-go/v11/modules/core/03-connection/types"
 channeltypes "github.com/cosmos/ibc-go/v11/modules/core/04-channel/types"
 commitmenttypes "github.com/cosmos/ibc-go/v11/modules/core/23-commitment/types"
 host "github.com/cosmos/ibc-go/v11/modules/core/24-host"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 ibctm "github.com/cosmos/ibc-go/v11/modules/light-clients/07-tendermint"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type liveIBCHandshakeReceipt struct{
 Network,Transition,TxSHA256,FollowingBlockHash string
 Height int64
}
type liveIBCHandshakeEvidence struct{
 ConnectionA,ConnectionB,ChannelA,ChannelB string
 Receipts []liveIBCHandshakeReceipt
 ClientUpdates,StateMemberships int
 NonMemberships int
 BothConnectionsOpen,BothChannelsOpen,WrongConnectionPathRejected,WrongChannelVersionRejected,ReplayRejected bool
 PacketRelayCompleted,ProductionAuthorized bool
 Transfers liveIBCTransferEvidence
}

// Both clients already exist in the actual committed stores. Every
// handshake transition and client advancement is a signed SDK tx sent
// through the same two running CometBFT engines. Source proofs are
// obtained at the transition height and checked against its signed
// successor. No direct keeper writes, synthetic headers, or external
// relayer; a fixed Genesis validator set is used on each fixture chain.
func rehearseLiveIBCHandshake(t *testing.T,a,b *liveIBCSide,
 send func(*liveIBCSide,sdk.Msg,bool)(int64,string),
 wait func(*liveIBCSide,int64),
 header func(*liveIBCSide,int64)*cmttypes.SignedHeader,
 query func(*liveIBCSide,int64)sdk.Context,
 proof func(*liveIBCSide,int64,string,[]byte,[]byte)([]byte,[]byte),
)liveIBCHandshakeEvidence{
 t.Helper()
 const client="07-tendermint-0"
 const conn="connection-0"
 const channel="channel-0"
 const port="transfer"
 out:=liveIBCHandshakeEvidence{ConnectionA:conn,ConnectionB:conn,ChannelA:channel,ChannelB:channel}
 signer:=func(s *liveIBCSide)string{return sdk.AccAddress(s.owner.PubKey().Address()).String()}
 // Bilateral test previously admitted height 3 into each actual client.
 // Track the last successful destination transaction, not wall-clock
 // time or a query to the moving tip, for deterministic client reads.
 trusted:=map[*liveIBCSide]clienttypes.Height{
  a:clienttypes.NewHeight(clienttypes.ParseChainID(b.network),3),
  b:clienttypes.NewHeight(clienttypes.ParseChainID(a.network),3),
 }
 initial:=map[*liveIBCSide]money.BlockSettlement{}
 // Height 2 predates any handshake or IBC transfer. Supply conservation
 // after all transactions must still account for only ordinary issuance.
 for _,s:=range []*liveIBCSide{a,b}{
  k,err:=money.New(s.options.key,s.app.BankKeeper,s.options.monetaryConfig());require.NoError(t,err)
  report,err:=k.VerifyBlockSettlement(query(s,2));require.NoError(t,err)
  initial[s]=report
 }
 transition:=func(s *liveIBCSide,label string,msg sdk.Msg)int64{
  t.Helper()
  h,tx:=send(s,msg,true)
  wait(s,h+2)
  sh:=header(s,h+1)
  out.Receipts=append(out.Receipts,liveIBCHandshakeReceipt{s.network,label,tx,hex.EncodeToString(sh.Hash()),h})
  return h
 }
 // For each state transition capture the actual source successor and
 // advance the remote client to that header. Skipping verification is
 // valid for these constant, pinned single-validator sets; no claim of
 // validating arbitrary validator-set changes on an operating network.
 relayState:=func(src,dst *liveIBCSide,h int64,key []byte,absent bool)([]byte,clienttypes.Height){
  t.Helper()
  wait(src,h+2)
  first,next:=header(src,h),header(src,h+1)
  require.Equal(t,[]byte(first.Hash()),[]byte(next.LastBlockID.Hash))
  height:=clienttypes.NewHeight(clienttypes.ParseChainID(src.network),uint64(h+1))
  old:=trusted[dst]
  require.Equal(t,old.RevisionNumber,height.RevisionNumber)
  require.Greater(t,height.RevisionHeight,old.RevisionHeight)
  pv,err:=src.vals.ToProto();require.NoError(t,err);pv.TotalVotingPower=src.vals.TotalVotingPower()
  update:=&ibctm.Header{SignedHeader:&cmtproto.SignedHeader{Header:next.Header.ToProto(),Commit:next.Commit.ToProto()},
   ValidatorSet:pv,TrustedHeight:old,TrustedValidators:pv}
  require.NoError(t,update.ValidateBasic())
  msg,err:=clienttypes.NewMsgUpdateClient(client,update,signer(dst));require.NoError(t,err)
  destHeight,_:=send(dst,msg,true)
  wait(dst,destHeight+2)
  q:=query(dst,destHeight).WithBlockTime(header(dst,destHeight+1).Time)
  ck:=dst.app.IBCKeeper.ClientKeeper
  require.Equal(t,height,ck.GetClientLatestHeight(q,client))
  trusted[dst]=height;out.ClientUpdates++
  value,p:=proof(src,h,ibcexported.StoreKey,key,next.AppHash)
  path:=commitmenttypes.NewMerklePath([]byte(ibcexported.StoreKey),key)
  if absent{
   require.Empty(t,value)
   require.NoError(t,ck.VerifyNonMembership(q,client,height,0,0,p,path))
   out.NonMemberships++
  }else{
   require.NotEmpty(t,value)
   require.NoError(t,ck.VerifyMembership(q,client,height,0,0,p,path,value))
   out.StateMemberships++
  }
  return p,height
 }
 relay:=func(src,dst *liveIBCSide,h int64,key []byte)([]byte,clienttypes.Height){
  return relayState(src,dst,h,key,false)
 }
 relayAbsence:=func(src,dst *liveIBCSide,h int64,key []byte)([]byte,clienttypes.Height){
  return relayState(src,dst,h,key,true)
 }
 prefix:=commitmenttypes.NewMerklePrefix([]byte(ibcexported.StoreKey))
 h:=transition(a,"connection_init",connectiontypes.NewMsgConnectionOpenInit(client,client,prefix,nil,0,signer(a)))
 init,ok:=a.app.IBCKeeper.ConnectionKeeper.GetConnection(query(a,h),conn)
 require.True(t,ok);require.Equal(t,connectiontypes.INIT,init.State)
 p,ph:=relay(a,b,h,host.ConnectionKey(conn))
 bad:=connectiontypes.NewMsgConnectionOpenTry(client,"connection-999",client,prefix,init.Versions,0,p,ph,signer(b))
 send(b,bad,false);out.WrongConnectionPathRejected=true
 h=transition(b,"connection_try",connectiontypes.NewMsgConnectionOpenTry(client,conn,client,prefix,init.Versions,0,p,ph,signer(b)))
 tried,ok:=b.app.IBCKeeper.ConnectionKeeper.GetConnection(query(b,h),conn)
 require.True(t,ok);require.Equal(t,connectiontypes.TRYOPEN,tried.State);require.Len(t,tried.Versions,1)
 p,ph=relay(b,a,h,host.ConnectionKey(conn))
 ack:=connectiontypes.NewMsgConnectionOpenAck(conn,conn,p,ph,tried.Versions[0],signer(a))
 h=transition(a,"connection_ack",ack);send(a,ack,false)
 p,ph=relay(a,b,h,host.ConnectionKey(conn))
 confirm:=connectiontypes.NewMsgConnectionOpenConfirm(conn,p,ph,signer(b))
 h=transition(b,"connection_confirm",confirm);send(b,confirm,false)
 _,_=relay(b,a,h,host.ConnectionKey(conn))
 for _,i:=range []int{2,3}{
  receipt:=out.Receipts[i];s:=a;if i==3{s=b}
  c,ok:=s.app.IBCKeeper.ConnectionKeeper.GetConnection(query(s,receipt.Height),conn)
  require.True(t,ok);require.Equal(t,connectiontypes.OPEN,c.State)
  require.Equal(t,conn,c.Counterparty.ConnectionId);require.Equal(t,client,c.ClientId)
  require.Equal(t,client,c.Counterparty.ClientId)
 }
 out.BothConnectionsOpen=true
 h=transition(a,"channel_init",channeltypes.NewMsgChannelOpenInit(port,transfertypes.V1,channeltypes.UNORDERED,[]string{conn},port,signer(a)))
 ch,ok:=a.app.IBCKeeper.ChannelKeeper.GetChannel(query(a,h),port,channel)
 require.True(t,ok);require.Equal(t,channeltypes.INIT,ch.State)
 p,ph=relay(a,b,h,host.ChannelKey(port,channel))
 wrong:=channeltypes.NewMsgChannelOpenTry(port,transfertypes.V1,channeltypes.UNORDERED,[]string{conn},port,channel,"wrong-version",p,ph,signer(b))
 send(b,wrong,false);out.WrongChannelVersionRejected=true
 h=transition(b,"channel_try",channeltypes.NewMsgChannelOpenTry(port,transfertypes.V1,channeltypes.UNORDERED,[]string{conn},port,channel,transfertypes.V1,p,ph,signer(b)))
 ch,ok=b.app.IBCKeeper.ChannelKeeper.GetChannel(query(b,h),port,channel)
 require.True(t,ok);require.Equal(t,channeltypes.TRYOPEN,ch.State)
 p,ph=relay(b,a,h,host.ChannelKey(port,channel))
 channelAck:=channeltypes.NewMsgChannelOpenAck(port,channel,channel,transfertypes.V1,p,ph,signer(a))
 h=transition(a,"channel_ack",channelAck);send(a,channelAck,false)
 p,ph=relay(a,b,h,host.ChannelKey(port,channel))
 channelConfirm:=channeltypes.NewMsgChannelOpenConfirm(port,channel,p,ph,signer(b))
 h=transition(b,"channel_confirm",channelConfirm);send(b,channelConfirm,false)
 _,_=relay(b,a,h,host.ChannelKey(port,channel))
 for _,i:=range []int{6,7}{
  receipt:=out.Receipts[i];s:=a;if i==7{s=b}
  q:=query(s,receipt.Height)
  ch,ok:=s.app.IBCKeeper.ChannelKeeper.GetChannel(q,port,channel)
  require.True(t,ok);require.Equal(t,channeltypes.OPEN,ch.State)
  require.Equal(t,channeltypes.UNORDERED,ch.Ordering);require.Equal(t,transfertypes.V1,ch.Version)
  require.Equal(t,channel,ch.Counterparty.ChannelId);require.Equal(t,port,ch.Counterparty.PortId)
  require.Equal(t,[]string{conn},ch.ConnectionHops)
  sequence,ok:=s.app.IBCKeeper.ChannelKeeper.GetNextSequenceSend(q,port,channel)
  require.True(t,ok);require.Equal(t,uint64(1),sequence)
  k,err:=money.New(s.options.key,s.app.BankKeeper,s.options.monetaryConfig());require.NoError(t,err)
  after,err:=k.VerifyBlockSettlement(q);require.NoError(t,err)
  before:=initial[s]
  require.Greater(t,after.Ordinal,before.Ordinal)
  blocks:=int64(after.Ordinal-before.Ordinal)
  unit:=sdk.NewInt64Coin("uinpi",1000000000000000000).Amount
  require.Equal(t,before.Gross.Add(unit.MulRaw(100).MulRaw(blocks)),after.Gross)
  require.Equal(t,before.ActualSupply.Add(unit.MulRaw(90).MulRaw(blocks)),after.ActualSupply)
  require.Equal(t,before.ExternalBurned,after.ExternalBurned)
  require.True(t,s.app.TransferKeeper.GetTotalEscrowForDenom(q,"uinpi").Amount.IsZero())
 }
 out.BothChannelsOpen=true;out.ReplayRejected=true
 require.Len(t,out.Receipts,8);require.Equal(t,8,out.ClientUpdates);require.Equal(t,8,out.StateMemberships)
 t.Log("PASS bilateral signed SDK connection and channel handshake, real successor proofs, wrong path/version and repeated transitions rejected")
 out.Transfers=rehearseLiveIBCTransfers(t,a,b,send,query,transition,relay,relayAbsence,
  func(s *liveIBCSide)clienttypes.Height{return trusted[s]},
  out.Receipts[6].Height,out.Receipts[7].Height)
 // The shared transition/relay helpers count actual committed proofs.
 // Preserve a separate evidence section for packet transfers.
 out.Transfers.Receipts=append([]liveIBCHandshakeReceipt(nil),out.Receipts[8:]...)
 out.Transfers.ClientUpdates=out.ClientUpdates-8
 out.Transfers.StateMemberships=out.StateMemberships-8
 out.Transfers.NonMemberships=out.NonMemberships
 require.Len(t,out.Transfers.Receipts,19)
 require.Equal(t,14,out.Transfers.ClientUpdates)
 require.Equal(t,10,out.Transfers.StateMemberships)
 require.Equal(t,4,out.Transfers.NonMemberships)
 out.Receipts=out.Receipts[:8]
 out.ClientUpdates=8;out.StateMemberships=8;out.NonMemberships=0
 out.PacketRelayCompleted=true
 return out
}
