//go:build native_ibc_process_review

package app

import(
 "bytes"
 "encoding/hex"
 "testing"

 sdkmath "cosmossdk.io/math"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmttypes "github.com/cometbft/cometbft/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 transfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 connectiontypes "github.com/cosmos/ibc-go/v11/modules/core/03-connection/types"
 channeltypes "github.com/cosmos/ibc-go/v11/modules/core/04-channel/types"
 commitmenttypes "github.com/cosmos/ibc-go/v11/modules/core/23-commitment/types"
 host "github.com/cosmos/ibc-go/v11/modules/core/24-host"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 ibctm "github.com/cosmos/ibc-go/v11/modules/light-clients/07-tendermint"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type ibcProcessHandshakeReceipt struct{
 Network,Transition,TxSHA256,FollowingBlockHash string
 Height int64
}
type ibcProcessHandshakeEvidence struct{
 ConnectionA,ConnectionB,ChannelA,ChannelB string
 Receipts []ibcProcessHandshakeReceipt
 ClientUpdates,StateMemberships,ClientConsensusMemberships,MonetaryMemberships,NonMemberships int
 BothConnectionsOpen,BothChannelsOpen,WrongConnectionPathRejected,WrongChannelVersionRejected,ReplayRejected bool
 NativeLedgerConserved,InitialSendSequencesVerified bool
 PacketRelayCompleted,ProductionAuthorized bool
 Transfers ibcProcessTransferEvidence
}

// No connected SDK app in the controller. All state values are obtained
// as RPC memberships against a pinned fixture validator set and real
// successor header. Every state transition enters the remote worker
// through the signed SDK transaction path. Client update and proof
// verification are exercised by the actual receiving node at handshake.
func rehearseIBCProcessHandshake(t *testing.T,codec *App,a,b *ibcRemoteSide,
 send func(*ibcRemoteSide,sdk.Msg,bool)(int64,string),
 wait func(*ibcRemoteSide,int64),
 header func(*ibcRemoteSide,int64)*cmttypes.SignedHeader,
 capture func(*ibcRemoteSide,int64,string,[]byte,[]byte)(money.MonetaryStateValue,[]byte),
 arm func(func(string)),
)ibcProcessHandshakeEvidence{
 t.Helper()
 const client="07-tendermint-0"
 const conn="connection-0"
 const channel="channel-0"
 const port="transfer"
 out:=ibcProcessHandshakeEvidence{ConnectionA:conn,ConnectionB:conn,ChannelA:channel,ChannelB:channel}
 cdc:=codec.AppCodec()
 signer:=func(s *ibcRemoteSide)string{return sdk.AccAddress(s.owner.PubKey().Address()).String()}
 trusted:=map[*ibcRemoteSide]clienttypes.Height{
  a:clienttypes.NewHeight(clienttypes.ParseChainID(b.spec.Network),3),
  b:clienttypes.NewHeight(clienttypes.ParseChainID(a.spec.Network),3),
 }
 // H+1 authenticates the application store at H, not its own block's
 // post-state. Pin both signed headers and check their link.
 successor:=func(s *ibcRemoteSide,h int64)*cmttypes.SignedHeader{
  t.Helper()
  wait(s,h+2)
  first,next:=header(s,h),header(s,h+1)
  require.Equal(t,[]byte(first.Hash()),[]byte(next.LastBlockID.Hash))
  require.Len(t,next.AppHash,32);require.True(t,next.Time.After(first.Time))
  return next
 }
 read:=func(s *ibcRemoteSide,h int64,key []byte)[]byte{
  t.Helper()
  v,_:=capture(s,h,ibcexported.StoreKey,key,successor(s,h).AppHash);require.NotEmpty(t,v.Value);return v.Value
 }
 connection:=func(s *ibcRemoteSide,h int64)connectiontypes.ConnectionEnd{
  t.Helper()
  var state connectiontypes.ConnectionEnd
  require.NoError(t,cdc.Unmarshal(read(s,h,host.ConnectionKey(conn)),&state))
  return state
 }
 chanState:=func(s *ibcRemoteSide,h int64)channeltypes.Channel{
  t.Helper()
  var state channeltypes.Channel
  require.NoError(t,cdc.Unmarshal(read(s,h,host.ChannelKey(port,channel)),&state))
  return state
 }
 ledger:=func(s *ibcRemoteSide,h int64)money.BlockSettlement{
  t.Helper()
  sh:=successor(s,h)
  lk,sk,rk,err:=money.NativeMonetaryProofKeys();require.NoError(t,err)
  l,_:=capture(s,h,money.ModuleName,lk,sh.AppHash)
  supply,_:=capture(s,h,banktypes.StoreKey,sk,sh.AppHash)
  rarity,_:=capture(s,h,banktypes.StoreKey,rk,sh.AppHash)
  report,err:=money.VerifyNativeMonetaryMemberships(sh.AppHash,
   money.Config{ChainID:s.spec.Network,Denom:"uinpi",Root:money.GenesisRoot,StartHeight:2},h,
   money.MonetaryStateProof{Ledger:l,Supply:supply,Rarity:rarity})
  require.NoError(t,err);out.MonetaryMemberships+=3
  return report
 }
 initial:=map[*ibcRemoteSide]money.BlockSettlement{a:ledger(a,2),b:ledger(b,2)}
 transition:=func(s *ibcRemoteSide,label string,msg sdk.Msg)int64{
  t.Helper()
  h,tx:=send(s,msg,true)
  sh:=successor(s,h)
  out.Receipts=append(out.Receipts,ibcProcessHandshakeReceipt{s.spec.Network,label,tx,hex.EncodeToString(sh.Hash()),h})
  return h
 }
 relayState:=func(src,dst *ibcRemoteSide,h int64,key []byte,absent bool)([]byte,clienttypes.Height){
  t.Helper()
  next:=successor(src,h)
  height:=clienttypes.NewHeight(clienttypes.ParseChainID(src.spec.Network),uint64(h+1))
  old:=trusted[dst]
  require.Equal(t,old.RevisionNumber,height.RevisionNumber)
  require.Greater(t,height.RevisionHeight,old.RevisionHeight)
  pv,err:=src.vals.ToProto();require.NoError(t,err);pv.TotalVotingPower=src.vals.TotalVotingPower()
  update:=&ibctm.Header{SignedHeader:&cmtproto.SignedHeader{Header:next.Header.ToProto(),Commit:next.Commit.ToProto()},
   ValidatorSet:pv,TrustedHeight:old,TrustedValidators:pv}
  require.NoError(t,update.ValidateBasic())
  msg,err:=clienttypes.NewMsgUpdateClient(client,update,signer(dst));require.NoError(t,err)
  destHeight,_:=send(dst,msg,true)
  dest:=successor(dst,destHeight)
  v,_:=capture(dst,destHeight,ibcexported.StoreKey,host.FullClientStateKey(client),dest.AppHash)
  state,err:=clienttypes.UnmarshalClientState(cdc,v.Value);require.NoError(t,err)
  tm,ok:=state.(*ibctm.ClientState);require.True(t,ok);require.NotNil(t,tm)
  require.NoError(t,tm.Validate());require.Equal(t,src.spec.Network,tm.ChainId);require.Equal(t,height,tm.LatestHeight)
  v,_=capture(dst,destHeight,ibcexported.StoreKey,host.FullConsensusStateKey(client,height),dest.AppHash)
  consensus,err:=clienttypes.UnmarshalConsensusState(cdc,v.Value);require.NoError(t,err)
  cs,ok:=consensus.(*ibctm.ConsensusState);require.True(t,ok);require.NotNil(t,cs)
  require.Equal(t,[]byte(next.AppHash),cs.Root.Hash);require.True(t,next.Time.Equal(cs.Timestamp))
  require.Equal(t,src.vals.Hash(),[]byte(cs.NextValidatorsHash))
  trusted[dst]=height;out.ClientUpdates++;out.ClientConsensusMemberships+=2
  // The committed destination consensus state pins this exact source
  // root; source membership is also checked inside the receiving Msg.
  stateValue,p:=capture(src,h,ibcexported.StoreKey,key,cs.Root.Hash)
  if absent{
   require.Empty(t,stateValue.Value)
   out.NonMemberships++
  }else{
   require.NotEmpty(t,stateValue.Value)
   out.StateMemberships++
  }
  return p,height
 }
 relay:=func(src,dst *ibcRemoteSide,h int64,key []byte)([]byte,clienttypes.Height){
  return relayState(src,dst,h,key,false)
 }
 relayAbsence:=func(src,dst *ibcRemoteSide,h int64,key []byte)([]byte,clienttypes.Height){
  return relayState(src,dst,h,key,true)
 }
 prefix:=commitmenttypes.NewMerklePrefix([]byte(ibcexported.StoreKey))
 h:=transition(a,"connection_init",connectiontypes.NewMsgConnectionOpenInit(client,client,prefix,nil,0,signer(a)))
 init:=connection(a,h);require.Equal(t,connectiontypes.INIT,init.State)
 p,ph:=relay(a,b,h,host.ConnectionKey(conn))
 send(b,connectiontypes.NewMsgConnectionOpenTry(client,"connection-999",client,prefix,init.Versions,0,p,ph,signer(b)),false)
 out.WrongConnectionPathRejected=true
 h=transition(b,"connection_try",connectiontypes.NewMsgConnectionOpenTry(client,conn,client,prefix,init.Versions,0,p,ph,signer(b)))
 tried:=connection(b,h);require.Equal(t,connectiontypes.TRYOPEN,tried.State);require.Len(t,tried.Versions,1)
 p,ph=relay(b,a,h,host.ConnectionKey(conn))
 ack:=connectiontypes.NewMsgConnectionOpenAck(conn,conn,p,ph,tried.Versions[0],signer(a))
 h=transition(a,"connection_ack",ack);send(a,ack,false)
 p,ph=relay(a,b,h,host.ConnectionKey(conn))
 confirm:=connectiontypes.NewMsgConnectionOpenConfirm(conn,p,ph,signer(b))
 h=transition(b,"connection_confirm",confirm);send(b,confirm,false)
 _,_=relay(b,a,h,host.ConnectionKey(conn))
 for _,s:=range []*ibcRemoteSide{a,b}{
  c:=connection(s,s.last);require.Equal(t,connectiontypes.OPEN,c.State)
  require.Equal(t,conn,c.Counterparty.ConnectionId);require.Equal(t,client,c.ClientId)
  require.Equal(t,client,c.Counterparty.ClientId)
 }
 out.BothConnectionsOpen=true
 h=transition(a,"channel_init",channeltypes.NewMsgChannelOpenInit(port,transfertypes.V1,channeltypes.UNORDERED,[]string{conn},port,signer(a)))
 require.Equal(t,channeltypes.INIT,chanState(a,h).State)
 p,ph=relay(a,b,h,host.ChannelKey(port,channel))
 send(b,channeltypes.NewMsgChannelOpenTry(port,transfertypes.V1,channeltypes.UNORDERED,[]string{conn},port,channel,"wrong-version",p,ph,signer(b)),false)
 out.WrongChannelVersionRejected=true
 h=transition(b,"channel_try",channeltypes.NewMsgChannelOpenTry(port,transfertypes.V1,channeltypes.UNORDERED,[]string{conn},port,channel,transfertypes.V1,p,ph,signer(b)))
 require.Equal(t,channeltypes.TRYOPEN,chanState(b,h).State)
 p,ph=relay(b,a,h,host.ChannelKey(port,channel))
 channelAck:=channeltypes.NewMsgChannelOpenAck(port,channel,channel,transfertypes.V1,p,ph,signer(a))
 h=transition(a,"channel_ack",channelAck);send(a,channelAck,false)
 p,ph=relay(a,b,h,host.ChannelKey(port,channel))
 channelConfirm:=channeltypes.NewMsgChannelOpenConfirm(port,channel,p,ph,signer(b))
 h=transition(b,"channel_confirm",channelConfirm);send(b,channelConfirm,false)
 _,_=relay(b,a,h,host.ChannelKey(port,channel))
 for _,s:=range []*ibcRemoteSide{a,b}{
  ch:=chanState(s,s.last);require.Equal(t,channeltypes.OPEN,ch.State)
  require.Equal(t,channeltypes.UNORDERED,ch.Ordering);require.Equal(t,transfertypes.V1,ch.Version)
  require.Equal(t,channel,ch.Counterparty.ChannelId);require.Equal(t,port,ch.Counterparty.PortId)
  require.Equal(t,[]string{conn},ch.ConnectionHops)
  sequence:=read(s,s.last,host.NextSequenceSendKey(port,channel))
  require.True(t,bytes.Equal(sdk.Uint64ToBigEndian(1),sequence))
  after,before:=ledger(s,s.last),initial[s]
  require.Greater(t,after.Ordinal,before.Ordinal)
  blocks:=int64(after.Ordinal-before.Ordinal)
  unit:=sdkmath.NewInt(1000000000000000000)
  require.Equal(t,before.Gross.Add(unit.MulRaw(100).MulRaw(blocks)),after.Gross)
  require.Equal(t,before.ActualSupply.Add(unit.MulRaw(90).MulRaw(blocks)),after.ActualSupply)
  require.Equal(t,before.ExternalBurned,after.ExternalBurned)
 }
 out.BothChannelsOpen=true;out.ReplayRejected=true;out.InitialSendSequencesVerified=true;out.NativeLedgerConserved=true
 require.Len(t,out.Receipts,8);require.Equal(t,8,out.ClientUpdates);require.Equal(t,8,out.StateMemberships)
 require.Equal(t,16,out.ClientConsensusMemberships);require.Equal(t,12,out.MonetaryMemberships)
 t.Log("PASS separate-process signed IBC connection/channel handshake and committed client/Monetary proofs")
 out.Transfers=rehearseIBCProcessTransfers(t,codec,a,b,send,successor,capture,transition,arm,
  func()ibcProcessHandshakeReceipt{return out.Receipts[len(out.Receipts)-1]},relay,relayAbsence,
  func(s *ibcRemoteSide)clienttypes.Height{return trusted[s]},ledger,initial)
 out.Transfers.Receipts=append([]ibcProcessHandshakeReceipt(nil),out.Receipts[8:]...)
 out.Transfers.ClientUpdates=out.ClientUpdates-8
 out.Transfers.StateMemberships=out.StateMemberships-8
 out.Transfers.ClientConsensusMemberships=out.ClientConsensusMemberships-16
 out.Transfers.MonetaryMemberships=out.MonetaryMemberships-12
 out.Transfers.NonMemberships=out.NonMemberships
 require.Len(t,out.Transfers.Receipts,19)
 require.Equal(t,14,out.Transfers.ClientUpdates);require.Equal(t,10,out.Transfers.StateMemberships)
 require.Equal(t,4,out.Transfers.NonMemberships)
 require.Equal(t,28,out.Transfers.ClientConsensusMemberships)
 require.Equal(t,6*len(out.Transfers.Points),out.Transfers.MonetaryMemberships)
 out.Receipts=out.Receipts[:8];out.ClientUpdates=8;out.StateMemberships=8
 out.ClientConsensusMemberships=16;out.MonetaryMemberships=12;out.NonMemberships=0
 out.PacketRelayCompleted=true
 return out
}
