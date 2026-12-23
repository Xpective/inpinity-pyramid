//go:build native_ibc_process_review

package app

import(
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "strconv"
 "testing"
 "time"

 "cosmossdk.io/collections"
 sdkmath "cosmossdk.io/math"
 cmttypes "github.com/cometbft/cometbft/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 transfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 channeltypes "github.com/cosmos/ibc-go/v11/modules/core/04-channel/types"
 host "github.com/cosmos/ibc-go/v11/modules/core/24-host"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type ibcProcessTransferPoint struct{
 Stage string
 HeightA,HeightB int64
 Escrow,VoucherSupply,Pending string
}
type ibcProcessTransferEvidence struct{
 VoucherDenom string
 Points []ibcProcessTransferPoint
 Receipts []ibcProcessHandshakeReceipt
 JournalArtifacts [][]byte
 PreparedJournal json.RawMessage
 PacketsSettled,TimeoutsSettled,ErrorAcksSettled,ClientUpdates,StateMemberships,NonMemberships,ClientConsensusMemberships,MonetaryMemberships,BalanceProofs int
 PrematureTimeoutRejected,DuplicateTimeoutConserved,ForgedSuccessAckRejected,DuplicateErrorAckConserved bool
 BadPayloadRejected,DuplicateReceiveConserved,DuplicateAckConserved,NativeLedgerConserved,DenomTraceVerified bool
 TimeoutTested,ErrorAckTested,ProductionAuthorized bool
}

// Use actual OPEN channels on two independent child processes, signed
// transactions and committed historical state via restricted HTTP RPC.
// A zero balance is proved by nonmembership or a decoded zero value,
// never inferred from an empty RPC response alone. The parent SDK app
// is an empty codec only. No independent operator trust, external
// relayer or live production authorization.
func rehearseIBCProcessTransfers(t *testing.T,codec *App,a,b *ibcRemoteSide,
 send func(*ibcRemoteSide,sdk.Msg,bool)(int64,string),
 successor func(*ibcRemoteSide,int64)*cmttypes.SignedHeader,
 capture func(*ibcRemoteSide,int64,string,[]byte,[]byte)(money.MonetaryStateValue,[]byte),
 transition func(*ibcRemoteSide,string,sdk.Msg)int64,
 arm func(func(string)),
 lastReceipt func()ibcProcessHandshakeReceipt,
 relay func(*ibcRemoteSide,*ibcRemoteSide,int64,[]byte)([]byte,clienttypes.Height),
 relayAbsence func(*ibcRemoteSide,*ibcRemoteSide,int64,[]byte)([]byte,clienttypes.Height),
 trusted func(*ibcRemoteSide)clienttypes.Height,
 ledger func(*ibcRemoteSide,int64)money.BlockSettlement,
 initial map[*ibcRemoteSide]money.BlockSettlement,
)ibcProcessTransferEvidence{
 t.Helper()
 const port="transfer"
 const ch="channel-0"
 const native="uinpi"
 cdc:=codec.AppCodec()
 trace:=transfertypes.NewDenom(native,transfertypes.NewHop(port,ch))
 voucher:=trace.IBCDenom()
 escrow:=transfertypes.GetEscrowAddress(port,ch)
 owner:=func(s *ibcRemoteSide)sdk.AccAddress{return sdk.AccAddress(s.owner.PubKey().Address())}
 out:=ibcProcessTransferEvidence{VoucherDenom:voucher}
 journal:=newIBCFixtureJournal(t,a,b)
 packetIdentity:=func(src *ibcRemoteSide,packet channeltypes.Packet)map[string]any{
  source:="a";if src==b{source="b"}
  return map[string]any{"source":source,"sequence":packet.Sequence,"data_sha256":reviewSHA(packet.Data),
   "timeout_revision":packet.TimeoutHeight.RevisionNumber,"timeout_height":packet.TimeoutHeight.RevisionHeight,
   "timeout_timestamp_ns":packet.TimeoutTimestamp,"commitment":hex.EncodeToString(channeltypes.CommitPacket(packet))}
 }
 prepare:=func(src *ibcRemoteSide,packet channeltypes.Packet,action string){
  t.Helper()
  identity:=packetIdentity(src,packet)
  arm(func(tx string){journal.prepare(identity,action,tx)})
 }
 bankKey:=func(address sdk.AccAddress,denom string)[]byte{
  t.Helper()
  key,err:=collections.EncodeKeyWithPrefix(banktypes.BalancesPrefix.Bytes(),
   collections.PairKeyCodec(sdk.AccAddressKey,collections.StringKey),collections.Join(address,denom))
  require.NoError(t,err);return key
 }
 supplyKey,err:=collections.EncodeKeyWithPrefix(banktypes.SupplyKey.Bytes(),collections.StringKey,voucher)
 require.NoError(t,err)
 escrowKey:=transfertypes.TotalEscrowForDenomKey(native)
 bankEscrowKey:=bankKey(escrow,native)
 voucherBalanceKey:=bankKey(owner(b),voucher)
 read:=func(s *ibcRemoteSide,h int64,store string,key []byte)[]byte{
  t.Helper()
  v,_:=capture(s,h,store,key,successor(s,h).AppHash)
  return v.Value
 }
 // Export the actual proof bytes, signed successor and transaction
 // reference for each observation. The offline importer checks binding
 // and lifecycle; it is not an independent consensus verifier.
 record:=func(src,dst *ibcRemoteSide,packet channeltypes.Packet,action string,h,remoteH int64,ack []byte){
  t.Helper()
  side:=src
  if action=="receive_success"||action=="receive_error"{side=dst}
  receipt:=lastReceipt()
  require.Equal(t,side.spec.Network,receipt.Network);require.Equal(t,h,receipt.Height)
  sh:=successor(side,h)
  require.Equal(t,receipt.FollowingBlockHash,hex.EncodeToString(sh.Hash()))
  proofs:=[]map[string]any{}
  add:=func(node *ibcRemoteSide,at int64,key,want []byte){
   next:=successor(node,at)
   v,p:=capture(node,at,ibcexported.StoreKey,key,next.AppHash)
   require.True(t,bytes.Equal(want,v.Value))
   proofs=append(proofs,map[string]any{"network":node.spec.Network,"height":at,
    "app_hash":hex.EncodeToString(next.AppHash),"following_block_hash":hex.EncodeToString(next.Hash()),
    "timestamp_ns":next.Time.UnixNano(),"key_hex":hex.EncodeToString(key),"value_hex":hex.EncodeToString(v.Value),
    "proof":p,"signed_header":next})
  }
  commitKey:=host.PacketCommitmentKey(port,ch,packet.Sequence)
  receiptKey:=host.PacketReceiptKey(port,ch,packet.Sequence)
  ackKey:=host.PacketAcknowledgementKey(port,ch,packet.Sequence)
  switch action{
  case "send":
   add(src,h,commitKey,channeltypes.CommitPacket(packet))
  case "receive_success","receive_error":
   add(dst,h,receiptKey,[]byte{1})
   add(dst,h,ackKey,channeltypes.CommitAcknowledgement(ack))
  case "ack_success","ack_error":
   add(src,h,commitKey,nil)
   add(dst,remoteH,ackKey,channeltypes.CommitAcknowledgement(ack))
  case "timeout":
   add(src,h,commitKey,nil)
   add(dst,remoteH,receiptKey,nil)
  default:t.Fatal("unknown journal action")
  }
  raw,err:=json.Marshal(map[string]any{"action":action,"receipt":receipt,"proofs":proofs,
   "packet":packetIdentity(src,packet),
   "data_hex":hex.EncodeToString(packet.Data),"ack_hex":hex.EncodeToString(ack)})
  require.NoError(t,err);require.LessOrEqual(t,len(raw),512*1024)
  journal.observe(receipt,raw)
  out.JournalArtifacts=append(out.JournalArtifacts,raw)
 }
 check:=func(stage string,locked,outstanding,pending int64){
  t.Helper()
  require.Equal(t,locked,outstanding+pending)
  for _,side:=range []*ibcRemoteSide{a,b}{
   h:=side.last
   root:=successor(side,h).AppHash
   amount:=func(store string,key []byte,decode func([]byte)(sdkmath.Int,error),expected int64){
    t.Helper()
    v,_:=capture(side,h,store,key,root)
    out.BalanceProofs++
    n:=sdkmath.ZeroInt()
    if len(v.Value)>0{
     var err error
     n,err=decode(v.Value);require.NoError(t,err)
     require.False(t,n.IsNil())
    }
    require.Equal(t,sdkmath.NewInt(expected),n)
   }
   want:=int64(0);if side==a{want=locked}
   amount(banktypes.StoreKey,bankEscrowKey,banktypes.BalanceValueCodec.Decode,want)
   amount(transfertypes.StoreKey,escrowKey,func(raw []byte)(sdkmath.Int,error){
    var p sdk.IntProto
    err:=cdc.Unmarshal(raw,&p);return p.Int,err
   },want)
   if side==b{
    amount(banktypes.StoreKey,supplyKey,sdk.IntValue.Decode,outstanding)
    amount(banktypes.StoreKey,voucherBalanceKey,banktypes.BalanceValueCodec.Decode,outstanding)
   }
   after,before:=ledger(side,h),initial[side]
   require.GreaterOrEqual(t,after.Ordinal,before.Ordinal)
   blocks:=int64(after.Ordinal-before.Ordinal)
   unit:=sdkmath.NewInt(1000000000000000000)
   require.Equal(t,before.Gross.Add(unit.MulRaw(100).MulRaw(blocks)),after.Gross)
   require.Equal(t,before.ActualSupply.Add(unit.MulRaw(90).MulRaw(blocks)),after.ActualSupply)
   require.Equal(t,before.ExternalBurned,after.ExternalBurned)
  }
  out.Points=append(out.Points,ibcProcessTransferPoint{stage,a.last,b.last,
   sdkmath.NewInt(locked).String(),sdkmath.NewInt(outstanding).String(),sdkmath.NewInt(pending).String()})
 }
 check("initial",0,0,0)
 transfer:=func(src,dst *ibcRemoteSide,denom,path string,seq uint64,units,lockedPending,vouchersPending,lockedAfter,vouchersAfter int64){
  t.Helper()
  seqValue:=read(src,src.last,ibcexported.StoreKey,host.NextSequenceSendKey(port,ch))
  require.Equal(t,sdk.Uint64ToBigEndian(seq),seqValue)
  const memo="native-process-ics20-round-trip"
  timeout:=clienttypes.NewHeight(clienttypes.ParseChainID(dst.spec.Network),1000000)
  coin:=sdk.NewInt64Coin(denom,units)
  msg:=transfertypes.NewMsgTransfer(port,ch,coin,owner(src).String(),owner(dst).String(),timeout,0,memo)
  data:=transfertypes.NewFungibleTokenPacketData(path,coin.Amount.String(),msg.Sender,msg.Receiver,memo)
  packet:=channeltypes.NewPacket(data.GetBytes(),seq,port,ch,port,ch,timeout,0)
  hs:=transition(src,"packet_send",msg)
  key:=host.PacketCommitmentKey(port,ch,seq)
  require.Equal(t,channeltypes.CommitPacket(packet),read(src,hs,ibcexported.StoreKey,key))
  record(src,dst,packet,"send",hs,0,nil)
  check("pending",lockedPending,vouchersPending,units)
  p,ph:=relay(src,dst,hs,key)
  if out.PacketsSettled==0{
   bad:=packet;bad.Data=append(bytes.Clone(packet.Data),byte(' '))
   send(dst,channeltypes.NewMsgRecvPacket(bad,p,ph,owner(dst).String()),false)
   require.Empty(t,read(dst,dst.last,ibcexported.StoreKey,host.PacketReceiptKey(port,ch,seq)))
   check("bad_payload_rejected",lockedPending,vouchersPending,units)
   out.BadPayloadRejected=true
  }
  recv:=channeltypes.NewMsgRecvPacket(packet,p,ph,owner(dst).String())
  prepare(src,packet,"prepare_receive")
  hr:=transition(dst,"packet_recv",recv)
  receiptKey:=host.PacketReceiptKey(port,ch,seq)
  require.Equal(t,[]byte{1},read(dst,hr,ibcexported.StoreKey,receiptKey))
  ack:=channeltypes.NewResultAcknowledgement([]byte{1}).Acknowledgement()
  ackKey:=host.PacketAcknowledgementKey(port,ch,seq)
  require.Equal(t,channeltypes.CommitAcknowledgement(ack),read(dst,hr,ibcexported.StoreKey,ackKey))
  record(src,dst,packet,"receive_success",hr,0,ack)
  check("received",lockedAfter,vouchersAfter,0)
  send(dst,recv,true)
  require.Equal(t,channeltypes.CommitAcknowledgement(ack),read(dst,dst.last,ibcexported.StoreKey,ackKey))
  check("duplicate_receive_noop",lockedAfter,vouchersAfter,0)
  out.DuplicateReceiveConserved=true
  pa,ha:=relay(dst,src,hr,ackKey)
  ackMsg:=channeltypes.NewMsgAcknowledgement(packet,ack,pa,ha,owner(src).String())
  prepare(src,packet,"prepare_ack")
  ht:=transition(src,"packet_ack",ackMsg)
  require.Empty(t,read(src,ht,ibcexported.StoreKey,key))
  record(src,dst,packet,"ack_success",ht,hr,ack)
  check("acknowledged",lockedAfter,vouchersAfter,0)
  send(src,ackMsg,true)
  require.Empty(t,read(src,src.last,ibcexported.StoreKey,key))
  check("duplicate_ack_noop",lockedAfter,vouchersAfter,0)
  out.DuplicateAckConserved=true
  out.PacketsSettled++
 }
 transfer(a,b,native,native,1,100,100,0,100,100)
 traceKey:=append(bytes.Clone(transfertypes.DenomKey),trace.Hash()...)
 var stored transfertypes.Denom
 require.NoError(t,cdc.Unmarshal(read(b,b.last,transfertypes.StoreKey,traceKey),&stored))
 require.Equal(t,trace,stored)
 out.DenomTraceVerified=true
 transfer(b,a,voucher,trace.Path(),1,30,100,70,70,70)
 // Refunds are tested while 70 base units of native escrow back 70
 // vouchers. All zero-state claims use actual nonmembership proofs.
 expire:=func(src,dst *ibcRemoteSide,denom,path string,seq uint64,units,lockedPending,vouchersPending int64){
  t.Helper()
  old:=trusted(src)
  require.Equal(t,clienttypes.ParseChainID(dst.spec.Network),old.RevisionNumber)
  deadline:=clienttypes.NewHeight(old.RevisionNumber,old.RevisionHeight+8)
  require.Equal(t,sdk.Uint64ToBigEndian(seq),read(src,src.last,ibcexported.StoreKey,host.NextSequenceSendKey(port,ch)))
  coin:=sdk.NewInt64Coin(denom,units)
  const memo="native-process-timeout-review"
  msg:=transfertypes.NewMsgTransfer(port,ch,coin,owner(src).String(),owner(dst).String(),deadline,0,memo)
  data:=transfertypes.NewFungibleTokenPacketData(path,coin.Amount.String(),msg.Sender,msg.Receiver,memo)
  packet:=channeltypes.NewPacket(data.GetBytes(),seq,port,ch,port,ch,deadline,0)
  hs:=transition(src,"timeout_send",msg)
  key:=host.PacketCommitmentKey(port,ch,seq)
  require.Equal(t,channeltypes.CommitPacket(packet),read(src,hs,ibcexported.StoreKey,key))
  record(src,dst,packet,"send",hs,0,nil)
  check("timeout_pending",lockedPending,vouchersPending,units)
  receiptKey:=host.PacketReceiptKey(port,ch,seq)
  early,eh:=relayAbsence(dst,src,int64(old.RevisionHeight),receiptKey)
  require.Equal(t,old.RevisionHeight+1,eh.RevisionHeight)
  require.Less(t,eh.RevisionHeight,deadline.RevisionHeight)
  send(src,channeltypes.NewMsgTimeout(packet,1,early,eh,owner(src).String()),false)
  require.Equal(t,channeltypes.CommitPacket(packet),read(src,src.last,ibcexported.StoreKey,key))
  check("premature_timeout_rejected",lockedPending,vouchersPending,units)
  out.PrematureTimeoutRejected=true

  // H+1 authenticates the absence in the store at H. The encoded
  // deadline must be met by the actual signed remote header.
  matured,mh:=relayAbsence(dst,src,int64(deadline.RevisionHeight-1),receiptKey)
  require.Equal(t,deadline,mh)
  require.Empty(t,read(dst,int64(deadline.RevisionHeight-1),ibcexported.StoreKey,receiptKey))
  refund:=channeltypes.NewMsgTimeout(packet,1,matured,mh,owner(src).String())
  prepare(src,packet,"prepare_timeout")
  hr:=transition(src,"timeout_refund",refund)
  require.Empty(t,read(src,hr,ibcexported.StoreKey,key))
  record(src,dst,packet,"timeout",hr,int64(deadline.RevisionHeight-1),nil)
  check("timeout_refunded",70,70,0)
  send(src,refund,true)
  require.Empty(t,read(src,src.last,ibcexported.StoreKey,key))
  check("duplicate_timeout_noop",70,70,0)
  out.DuplicateTimeoutConserved=true
  out.TimeoutsSettled++
 }
 expire(a,b,native,native,2,20,90,70)
 expire(b,a,voucher,trace.Path(),2,10,70,60)
 errorRefund:=func(src,dst *ibcRemoteSide,denom,path string,seq uint64,units,lockedPending,vouchersPending int64){
  t.Helper()
  require.Equal(t,sdk.Uint64ToBigEndian(seq),read(src,src.last,ibcexported.StoreKey,host.NextSequenceSendKey(port,ch)))
  timeout:=clienttypes.NewHeight(clienttypes.ParseChainID(dst.spec.Network),1000000)
  coin:=sdk.NewInt64Coin(denom,units)
  const memo="native-process-error-ack-review"
  msg:=transfertypes.NewMsgTransfer(port,ch,coin,owner(src).String(),"invalid-destination-address",timeout,0,memo)
  data:=transfertypes.NewFungibleTokenPacketData(path,coin.Amount.String(),msg.Sender,msg.Receiver,memo)
  packet:=channeltypes.NewPacket(data.GetBytes(),seq,port,ch,port,ch,timeout,0)
  hs:=transition(src,"error_ack_send",msg)
  key:=host.PacketCommitmentKey(port,ch,seq)
  require.Equal(t,channeltypes.CommitPacket(packet),read(src,hs,ibcexported.StoreKey,key))
  record(src,dst,packet,"send",hs,0,nil)
  check("error_ack_pending",lockedPending,vouchersPending,units)
  p,ph:=relay(src,dst,hs,key)
  prepare(src,packet,"prepare_receive")
  hr:=transition(dst,"error_ack_recv",channeltypes.NewMsgRecvPacket(packet,p,ph,owner(dst).String()))
  require.Equal(t,[]byte{1},read(dst,hr,ibcexported.StoreKey,host.PacketReceiptKey(port,ch,seq)))
  ackKey:=host.PacketAcknowledgementKey(port,ch,seq)
  committed:=read(dst,hr,ibcexported.StoreKey,ackKey)
  // Events carry bytes, not authenticated claims. Only accept the
  // exact packet's ack if it matches the proved on-chain commitment.
  ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
  results,err:=dst.rpc.BlockResults(ctx,&hr);require.NoError(t,err);require.Equal(t,hr,results.Height)
  var ack []byte
  matches:=0
  for _,result:=range results.TxsResults{
   if result==nil||result.Code!=0{continue}
   for _,event:=range result.Events{
    if event.Type!=channeltypes.EventTypeWriteAck{continue}
    attrs:=map[string]string{}
    for _,attr:=range event.Attributes{
     _,duplicate:=attrs[attr.Key];require.False(t,duplicate)
     attrs[attr.Key]=attr.Value
    }
    if attrs[channeltypes.AttributeKeySequence]!=strconv.FormatUint(seq,10)||
     attrs[channeltypes.AttributeKeySrcPort]!=port||attrs[channeltypes.AttributeKeyDstPort]!=port||
     attrs[channeltypes.AttributeKeySrcChannel]!=ch||attrs[channeltypes.AttributeKeyDstChannel]!=ch||
     attrs[channeltypes.AttributeKeyDataHex]!=hex.EncodeToString(packet.Data)||
     attrs[channeltypes.AttributeKeyTimeoutHeight]!=timeout.String()||
     attrs[channeltypes.AttributeKeyTimeoutTimestamp]!="0"{continue}
    encoded:=attrs[channeltypes.AttributeKeyAckHex]
    require.LessOrEqual(t,len(encoded),8192)
    ack,err=hex.DecodeString(encoded);require.NoError(t,err)
    matches++
   }
  }
  require.Equal(t,1,matches);require.NotEmpty(t,ack)
  require.Equal(t,committed,channeltypes.CommitAcknowledgement(ack))
  var decoded channeltypes.Acknowledgement
  require.NoError(t,channeltypes.SubModuleCdc.UnmarshalJSON(ack,&decoded))
  require.NoError(t,decoded.ValidateBasic());require.False(t,decoded.Success())
  record(src,dst,packet,"receive_error",hr,0,ack)
  check("error_ack_received_no_credit",lockedPending,vouchersPending,units)
  pa,ha:=relay(dst,src,hr,ackKey)
  forged:=channeltypes.NewResultAcknowledgement([]byte{1}).Acknowledgement()
  send(src,channeltypes.NewMsgAcknowledgement(packet,forged,pa,ha,owner(src).String()),false)
  require.Equal(t,channeltypes.CommitPacket(packet),read(src,src.last,ibcexported.StoreKey,key))
  check("forged_success_ack_rejected",lockedPending,vouchersPending,units)
  out.ForgedSuccessAckRejected=true
  refund:=channeltypes.NewMsgAcknowledgement(packet,ack,pa,ha,owner(src).String())
  prepare(src,packet,"prepare_ack")
  ht:=transition(src,"error_ack_refund",refund)
  require.Empty(t,read(src,ht,ibcexported.StoreKey,key))
  record(src,dst,packet,"ack_error",ht,hr,ack)
  check("error_ack_refunded",70,70,0)
  send(src,refund,true)
  require.Empty(t,read(src,src.last,ibcexported.StoreKey,key))
  check("duplicate_error_ack_noop",70,70,0)
  out.DuplicateErrorAckConserved=true
  out.ErrorAcksSettled++
 }
 errorRefund(a,b,native,native,3,15,85,70)
 errorRefund(b,a,voucher,trace.Path(),3,5,70,65)
 transfer(b,a,voucher,trace.Path(),4,70,70,0,0,0)
 check("fully_returned",0,0,0)
 require.Equal(t,3,out.PacketsSettled);require.Len(t,out.Points,36)
 require.Len(t,out.JournalArtifacts,19)
 out.PreparedJournal=journal.finish()
 require.Equal(t,2,out.TimeoutsSettled);require.Equal(t,2,out.ErrorAcksSettled)
 out.TimeoutTested=true;out.ErrorAckTested=true
 t.Log("PASS separate-process native and voucher refunds: premature timeout and forged success ack rejected, committed absence and duplicate conservation")
 require.Equal(t,6*len(out.Points),out.BalanceProofs)
 out.NativeLedgerConserved=true
 t.Log("PASS separate-process signed ICS20 round trip: 100 base units, return 30+70, historical escrow/voucher proofs, duplicate no-op and native supply reconciliation")
 return out
}
