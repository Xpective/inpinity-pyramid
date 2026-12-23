//go:build native_ibc_review

package app

import(
 "bytes"
 "context"
 "encoding/hex"
 "strconv"
 "testing"
 "time"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 transfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 channeltypes "github.com/cosmos/ibc-go/v11/modules/core/04-channel/types"
 host "github.com/cosmos/ibc-go/v11/modules/core/24-host"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type liveIBCTransferPoint struct{
 Stage string
 HeightA,HeightB int64
 Escrow,VoucherSupply string
}
type liveIBCTransferEvidence struct{
 VoucherDenom string
 Points []liveIBCTransferPoint
 Receipts []liveIBCHandshakeReceipt
 PacketsSettled,TimeoutsSettled,ErrorAcksSettled,ClientUpdates,StateMemberships,NonMemberships int
 ForgedSuccessAckRejected,DuplicateErrorAckConserved bool
 PrematureTimeoutRejected,DuplicateTimeoutConserved bool
 BadPayloadRejected,DuplicateReceiveConserved,DuplicateAckConserved bool
 NativeLedgerConserved,TimeoutTested,ProductionAuthorized bool
}

// Use the actual OPEN channel produced by the signed handshake. No
// direct keeper mutations. Each transfer, receive and acknowledgement
// is a signed SDK transaction, with source commitments authenticated by
// the existing signed-header/membership relay. Amounts are base units.
// Duplicate relay Msgs are successful NOOPs in IBC-Go v11, not failures;
// assert their economic effect is zero rather than demanding nonzero code.
func rehearseLiveIBCTransfers(t *testing.T,a,b *liveIBCSide,
 send func(*liveIBCSide,sdk.Msg,bool)(int64,string),
 query func(*liveIBCSide,int64)sdk.Context,
 transition func(*liveIBCSide,string,sdk.Msg)int64,
 relay func(*liveIBCSide,*liveIBCSide,int64,[]byte)([]byte,clienttypes.Height),
 relayAbsence func(*liveIBCSide,*liveIBCSide,int64,[]byte)([]byte,clienttypes.Height),
 trusted func(*liveIBCSide)clienttypes.Height,
 heightA,heightB int64,
)liveIBCTransferEvidence{
 t.Helper()
 const port="transfer"
 const ch="channel-0"
 const native="uinpi"
 owner:=func(s *liveIBCSide)sdk.AccAddress{return sdk.AccAddress(s.owner.PubKey().Address())}
 voucher:=transfertypes.NewDenom(native,transfertypes.NewHop(port,ch)).IBCDenom()
 escrow:=transfertypes.GetEscrowAddress(port,ch)
 out:=liveIBCTransferEvidence{VoucherDenom:voucher}
 h:=map[*liveIBCSide]int64{a:heightA,b:heightB}
 initial:=map[*liveIBCSide]money.BlockSettlement{}
 ledger:=func(s *liveIBCSide,q sdk.Context)money.BlockSettlement{
  t.Helper()
  k,err:=money.New(s.options.key,s.app.BankKeeper,s.options.monetaryConfig());require.NoError(t,err)
  report,err:=k.VerifyBlockSettlement(q);require.NoError(t,err);return report
 }
 for _,s:=range []*liveIBCSide{a,b}{initial[s]=ledger(s,query(s,h[s]))}
 check:=func(stage string,locked,outstanding int64){
  t.Helper()
  qa,qb:=query(a,h[a]),query(b,h[b])
  require.Equal(t,sdkmath.NewInt(locked),a.app.BankKeeper.GetBalance(qa,escrow,native).Amount)
  require.Equal(t,sdkmath.NewInt(locked),a.app.TransferKeeper.GetTotalEscrowForDenom(qa,native).Amount)
  require.Equal(t,sdkmath.NewInt(outstanding),b.app.BankKeeper.GetSupply(qb,voucher).Amount)
  require.Equal(t,sdkmath.NewInt(outstanding),b.app.BankKeeper.GetBalance(qb,owner(b),voucher).Amount)
  require.True(t,b.app.TransferKeeper.GetTotalEscrowForDenom(qb,native).Amount.IsZero())
  require.True(t,b.app.BankKeeper.GetBalance(qb,escrow,native).Amount.IsZero())
  for _,s:=range []*liveIBCSide{a,b}{
   before:=initial[s];after:=ledger(s,query(s,h[s]))
   require.GreaterOrEqual(t,after.Ordinal,before.Ordinal)
   blocks:=int64(after.Ordinal-before.Ordinal)
   unit:=sdkmath.NewInt(1000000000000000000)
   require.Equal(t,before.Gross.Add(unit.MulRaw(100).MulRaw(blocks)),after.Gross)
   require.Equal(t,before.ActualSupply.Add(unit.MulRaw(90).MulRaw(blocks)),after.ActualSupply)
   require.Equal(t,before.ExternalBurned,after.ExternalBurned)
  }
  out.Points=append(out.Points,liveIBCTransferPoint{stage,h[a],h[b],sdkmath.NewInt(locked).String(),sdkmath.NewInt(outstanding).String()})
 }
 check("initial",0,0)
 transfer:=func(src,dst *liveIBCSide,denom string,seq uint64,units int64,lockedBefore,vouchersBefore,lockedPending,vouchersPending,lockedAfter,vouchersAfter int64){
  t.Helper()
  check("before_send",lockedBefore,vouchersBefore)
  q:=query(src,h[src])
  nextSeq,ok:=src.app.IBCKeeper.ChannelKeeper.GetNextSequenceSend(q,port,ch)
  require.True(t,ok);require.Equal(t,seq,nextSeq)
  coin:=sdk.NewInt64Coin(denom,units)
  token,err:=src.app.TransferKeeper.TokenFromCoin(q,coin);require.NoError(t,err)
  const memo="native-bilateral-transfer-review"
  // Fixed distant height, based on the actual destination revision.
  // Timeout-specific proof testing is deliberately separate.
  timeout:=clienttypes.NewHeight(clienttypes.ParseChainID(dst.network),1000000)
  msg:=transfertypes.NewMsgTransfer(port,ch,coin,owner(src).String(),owner(dst).String(),timeout,0,memo)
  data:=transfertypes.NewFungibleTokenPacketData(token.Denom.Path(),token.Amount,msg.Sender,msg.Receiver,memo)
  packet:=channeltypes.NewPacket(data.GetBytes(),seq,port,ch,port,ch,timeout,0)
  hs:=transition(src,"packet_send",msg);h[src]=hs
  commit:=src.app.IBCKeeper.ChannelKeeper.GetPacketCommitment(query(src,hs),port,ch,seq)
  require.Equal(t,channeltypes.CommitPacket(packet),commit,"reconstructed packet must match actual signed send commitment")
  check("pending",lockedPending,vouchersPending)
  p,ph:=relay(src,dst,hs,host.PacketCommitmentKey(port,ch,seq))
  if out.PacketsSettled==0{
   bad:=packet;bad.Data=append(bytes.Clone(packet.Data),byte(' '))
   rejected,_:=send(dst,channeltypes.NewMsgRecvPacket(bad,p,ph,owner(dst).String()),false)
   if rejected>0{h[dst]=rejected}
   check("bad_payload_rejected",lockedPending,vouchersPending)
   out.BadPayloadRejected=true
  }
  recv:=channeltypes.NewMsgRecvPacket(packet,p,ph,owner(dst).String())
  hr:=transition(dst,"packet_recv",recv);h[dst]=hr
  ck:=dst.app.IBCKeeper.ChannelKeeper
  _,found:=ck.GetPacketReceipt(query(dst,hr),port,ch,seq);require.True(t,found)
  ack:=channeltypes.NewResultAcknowledgement([]byte{1}).Acknowledgement()
  actualAck,found:=ck.GetPacketAcknowledgement(query(dst,hr),port,ch,seq)
  require.True(t,found);require.Equal(t,channeltypes.CommitAcknowledgement(ack),actualAck)
  check("received",lockedAfter,vouchersAfter)
  // Replay deliberately submits a freshly signed tx with new account
  // sequence, not merely a duplicate mempool transaction.
  duplicate,_:=send(dst,recv,true);h[dst]=duplicate
  check("duplicate_receive_noop",lockedAfter,vouchersAfter)
  out.DuplicateReceiveConserved=true
  pa,ha:=relay(dst,src,hr,host.PacketAcknowledgementKey(port,ch,seq))
  ackMsg:=channeltypes.NewMsgAcknowledgement(packet,ack,pa,ha,owner(src).String())
  haTx:=transition(src,"packet_ack",ackMsg);h[src]=haTx
  require.False(t,src.app.IBCKeeper.ChannelKeeper.HasPacketCommitment(query(src,haTx),port,ch,seq))
  duplicate,_=send(src,ackMsg,true);h[src]=duplicate
  require.False(t,src.app.IBCKeeper.ChannelKeeper.HasPacketCommitment(query(src,duplicate),port,ch,seq))
  check("acknowledged_and_replayed",lockedAfter,vouchersAfter)
  out.DuplicateAckConserved=true
  out.PacketsSettled++
 }
 transfer(a,b,native,1,100,0,0,100,0,100,100)
 trace,err:=b.app.TransferKeeper.GetDenomFromIBCDenom(query(b,h[b]),voucher)
 require.NoError(t,err);require.Equal(t,transfertypes.NewDenom(native,transfertypes.NewHop(port,ch)),trace)
 transfer(b,a,voucher,1,30,100,100,100,70,70,70)
 // A packet that was never received must be refunded only after the
 // counterparty's signed height reaches its encoded deadline. Prove the
 // same receipt's absence at two distinct historical roots: first
 // before timeout (must fail), then exactly at the deadline (must pass).
 // Neither a wall-clock delay nor an unverified RPC assertion suffices.
 expire:=func(src,dst *liveIBCSide,denom string,seq uint64,units,lockedPending,vouchersPending int64){
  t.Helper()
  old:=trusted(src)
  require.Equal(t,clienttypes.ParseChainID(dst.network),old.RevisionNumber)
  // Eight blocks beyond the currently trusted counterparty height.
  // Historical early proof remains valid even if the actual remote
  // chain has already progressed; source must use the proof's height.
  deadline:=clienttypes.NewHeight(old.RevisionNumber,old.RevisionHeight+8)
  q:=query(src,h[src])
  nextSeq,ok:=src.app.IBCKeeper.ChannelKeeper.GetNextSequenceSend(q,port,ch)
  require.True(t,ok);require.Equal(t,seq,nextSeq)
  coin:=sdk.NewInt64Coin(denom,units)
  token,err:=src.app.TransferKeeper.TokenFromCoin(q,coin);require.NoError(t,err)
  const memo="native-bilateral-timeout-review"
  msg:=transfertypes.NewMsgTransfer(port,ch,coin,owner(src).String(),owner(dst).String(),deadline,0,memo)
  data:=transfertypes.NewFungibleTokenPacketData(token.Denom.Path(),token.Amount,msg.Sender,msg.Receiver,memo)
  packet:=channeltypes.NewPacket(data.GetBytes(),seq,port,ch,port,ch,deadline,0)
  hs:=transition(src,"timeout_send",msg);h[src]=hs
  ck:=src.app.IBCKeeper.ChannelKeeper
  require.Equal(t,channeltypes.CommitPacket(packet),ck.GetPacketCommitment(query(src,hs),port,ch,seq))
  check("timeout_pending",lockedPending,vouchersPending)
  key:=host.PacketReceiptKey(port,ch,seq)
  early,eh:=relayAbsence(dst,src,int64(old.RevisionHeight),key)
  require.Equal(t,old.RevisionHeight+1,eh.RevisionHeight)
  require.Less(t,eh.RevisionHeight,deadline.RevisionHeight)
  bad:=channeltypes.NewMsgTimeout(packet,1,early,eh,owner(src).String())
  rejected,_:=send(src,bad,false)
  if rejected>0{h[src]=rejected}
  require.True(t,ck.HasPacketCommitment(query(src,h[src]),port,ch,seq))
  check("premature_timeout_rejected",lockedPending,vouchersPending)
  out.PrematureTimeoutRejected=true

  // At H+1 the source light client authenticates the absence proof
  // against the committed store at H. Wait for this exact historical
  // state rather than guessing the moving remote tip.
  matured,mh:=relayAbsence(dst,src,int64(deadline.RevisionHeight-1),key)
  require.Equal(t,deadline,mh)
  if h[dst]<int64(deadline.RevisionHeight-1){h[dst]=int64(deadline.RevisionHeight-1)}
  _,received:=dst.app.IBCKeeper.ChannelKeeper.GetPacketReceipt(query(dst,h[dst]),port,ch,seq)
  require.False(t,received)
  refund:=channeltypes.NewMsgTimeout(packet,1,matured,mh,owner(src).String())
  hr:=transition(src,"timeout_refund",refund);h[src]=hr
  require.False(t,ck.HasPacketCommitment(query(src,hr),port,ch,seq))
  check("timeout_refunded",70,70)
  // Repeated timeout is a freshly signed SDK NOOP, not a second refund.
  duplicate,_:=send(src,refund,true);h[src]=duplicate
  require.False(t,ck.HasPacketCommitment(query(src,duplicate),port,ch,seq))
  check("duplicate_timeout_noop",70,70)
  out.DuplicateTimeoutConserved=true
  out.TimeoutsSettled++
 }
 expire(a,b,native,2,20,90,70)
 expire(b,a,voucher,2,10,70,60)
 // Receive failures are application-level errors, not failed core
 // verification. A nonempty invalid destination address is permitted
 // by the sender (addresses are chain-specific), but rejected by the
 // destination transfer callback. The actual error ack is committed.
 errorRefund:=func(src,dst *liveIBCSide,denom string,seq uint64,units,lockedPending,vouchersPending int64){
  t.Helper()
  q:=query(src,h[src])
  nextSeq,ok:=src.app.IBCKeeper.ChannelKeeper.GetNextSequenceSend(q,port,ch)
  require.True(t,ok);require.Equal(t,seq,nextSeq)
  coin:=sdk.NewInt64Coin(denom,units)
  token,err:=src.app.TransferKeeper.TokenFromCoin(q,coin);require.NoError(t,err)
  timeout:=clienttypes.NewHeight(clienttypes.ParseChainID(dst.network),1000000)
  const memo="native-bilateral-error-ack-review"
  msg:=transfertypes.NewMsgTransfer(port,ch,coin,owner(src).String(),"invalid-destination-address",timeout,0,memo)
  data:=transfertypes.NewFungibleTokenPacketData(token.Denom.Path(),token.Amount,msg.Sender,msg.Receiver,memo)
  packet:=channeltypes.NewPacket(data.GetBytes(),seq,port,ch,port,ch,timeout,0)
  hs:=transition(src,"error_ack_send",msg);h[src]=hs
  ck:=src.app.IBCKeeper.ChannelKeeper
  require.Equal(t,channeltypes.CommitPacket(packet),ck.GetPacketCommitment(query(src,hs),port,ch,seq))
  check("error_ack_pending",lockedPending,vouchersPending)
  p,ph:=relay(src,dst,hs,host.PacketCommitmentKey(port,ch,seq))
  recv:=channeltypes.NewMsgRecvPacket(packet,p,ph,owner(dst).String())
  hr:=transition(dst,"error_ack_recv",recv);h[dst]=hr
  remote:=dst.app.IBCKeeper.ChannelKeeper
  _,found:=remote.GetPacketReceipt(query(dst,hr),port,ch,seq);require.True(t,found)
  committed,found:=remote.GetPacketAcknowledgement(query(dst,hr),port,ch,seq);require.True(t,found)
  // Events are only a transport for recovering the opaque ack bytes.
  // Never trust the event as evidence: check exact packet identity and
  // match the bytes to the committed ack and subsequent signed proof.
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
     _,duplicate:=attrs[attr.Key];require.False(t,duplicate,"duplicate ack event attribute")
     attrs[attr.Key]=attr.Value
    }
    if attrs[channeltypes.AttributeKeySequence]!=strconv.FormatUint(seq,10)||
     attrs[channeltypes.AttributeKeySrcPort]!=port||attrs[channeltypes.AttributeKeyDstPort]!=port||
     attrs[channeltypes.AttributeKeySrcChannel]!=ch||attrs[channeltypes.AttributeKeyDstChannel]!=ch||
     attrs[channeltypes.AttributeKeyDataHex]!=hex.EncodeToString(packet.Data)||
     attrs[channeltypes.AttributeKeyTimeoutHeight]!=timeout.String()||
     attrs[channeltypes.AttributeKeyTimeoutTimestamp]!="0"{continue}
    ack,err=hex.DecodeString(attrs[channeltypes.AttributeKeyAckHex]);require.NoError(t,err)
    matches++
   }
  }
  require.Equal(t,1,matches);require.NotEmpty(t,ack);require.LessOrEqual(t,len(ack),4096)
  require.Equal(t,committed,channeltypes.CommitAcknowledgement(ack))
  var decoded channeltypes.Acknowledgement
  require.NoError(t,channeltypes.SubModuleCdc.UnmarshalJSON(ack,&decoded))
  require.NoError(t,decoded.ValidateBasic());require.False(t,decoded.Success())
  check("error_ack_received_no_credit",lockedPending,vouchersPending)
  pa,ha:=relay(dst,src,hr,host.PacketAcknowledgementKey(port,ch,seq))
  // Substituting a success acknowledgement must fail even with a
  // genuine proof for the error acknowledgement at the exact same key.
  forged:=channeltypes.NewResultAcknowledgement([]byte{1}).Acknowledgement()
  rejected,_:=send(src,channeltypes.NewMsgAcknowledgement(packet,forged,pa,ha,owner(src).String()),false)
  if rejected>0{h[src]=rejected}
  require.True(t,ck.HasPacketCommitment(query(src,h[src]),port,ch,seq))
  check("forged_success_ack_rejected",lockedPending,vouchersPending)
  out.ForgedSuccessAckRejected=true
  refund:=channeltypes.NewMsgAcknowledgement(packet,ack,pa,ha,owner(src).String())
  hr=transition(src,"error_ack_refund",refund);h[src]=hr
  require.False(t,ck.HasPacketCommitment(query(src,hr),port,ch,seq))
  check("error_ack_refunded",70,70)
  duplicate,_:=send(src,refund,true);h[src]=duplicate
  require.False(t,ck.HasPacketCommitment(query(src,duplicate),port,ch,seq))
  check("duplicate_error_ack_noop",70,70)
  out.DuplicateErrorAckConserved=true
  out.ErrorAcksSettled++
 }
 errorRefund(a,b,native,3,15,85,70)
 errorRefund(b,a,voucher,3,5,70,65)
 transfer(b,a,voucher,4,70,70,70,70,0,0,0)
 check("fully_returned",0,0)
 require.Equal(t,3,out.PacketsSettled)
 require.Equal(t,2,out.TimeoutsSettled)
 require.Equal(t,2,out.ErrorAcksSettled)
 t.Log("PASS signed native and voucher error acknowledgement refunds: committed error bytes, forged success rejected, duplicate refunds conserved")
 out.TimeoutTested=true
 out.NativeLedgerConserved=true
 t.Log("PASS signed native and voucher timeout refunds: early absence proof rejected, exact signed timeout height accepted, duplicate refund no-op")
 t.Log("PASS signed bilateral ICS-20 send/receive/ack: 100 base units, return 30+70, committed proofs, tampered payload and duplicate relays conserve native supply")
 return out
}
