//go:build native_ibc_process_review

package app

import(
 "bytes"
 "testing"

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
 PacketsSettled,ClientUpdates,StateMemberships,ClientConsensusMemberships,MonetaryMemberships,BalanceProofs int
 BadPayloadRejected,DuplicateReceiveConserved,DuplicateAckConserved,NativeLedgerConserved,DenomTraceVerified bool
 TimeoutTested,ErrorAckTested,ProductionAuthorized bool
}

// Use actual OPEN channels on two independent child processes, signed
// transactions and committed historical state via restricted HTTP RPC.
// A zero balance is proved by nonmembership or a decoded zero value,
// never inferred from an empty RPC response alone. The parent SDK app
// is an empty codec only. No independent operator trust, external
// relayer, timeout/error ack refund or live production authorization.
func rehearseIBCProcessTransfers(t *testing.T,codec *App,a,b *ibcRemoteSide,
 send func(*ibcRemoteSide,sdk.Msg,bool)(int64,string),
 successor func(*ibcRemoteSide,int64)*cmttypes.SignedHeader,
 capture func(*ibcRemoteSide,int64,string,[]byte,[]byte)(money.MonetaryStateValue,[]byte),
 transition func(*ibcRemoteSide,string,sdk.Msg)int64,
 relay func(*ibcRemoteSide,*ibcRemoteSide,int64,[]byte)([]byte,clienttypes.Height),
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
  hr:=transition(dst,"packet_recv",recv)
  receiptKey:=host.PacketReceiptKey(port,ch,seq)
  require.Equal(t,[]byte{1},read(dst,hr,ibcexported.StoreKey,receiptKey))
  ack:=channeltypes.NewResultAcknowledgement([]byte{1}).Acknowledgement()
  ackKey:=host.PacketAcknowledgementKey(port,ch,seq)
  require.Equal(t,channeltypes.CommitAcknowledgement(ack),read(dst,hr,ibcexported.StoreKey,ackKey))
  check("received",lockedAfter,vouchersAfter,0)
  send(dst,recv,true)
  require.Equal(t,channeltypes.CommitAcknowledgement(ack),read(dst,dst.last,ibcexported.StoreKey,ackKey))
  check("duplicate_receive_noop",lockedAfter,vouchersAfter,0)
  out.DuplicateReceiveConserved=true
  pa,ha:=relay(dst,src,hr,ackKey)
  ackMsg:=channeltypes.NewMsgAcknowledgement(packet,ack,pa,ha,owner(src).String())
  ht:=transition(src,"packet_ack",ackMsg)
  require.Empty(t,read(src,ht,ibcexported.StoreKey,key))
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
 transfer(b,a,voucher,trace.Path(),2,70,70,0,0,0)
 check("fully_returned",0,0,0)
 require.Equal(t,3,out.PacketsSettled);require.Len(t,out.Points,18)
 require.Equal(t,6*len(out.Points),out.BalanceProofs)
 out.NativeLedgerConserved=true
 t.Log("PASS separate-process signed ICS20 round trip: 100 base units, return 30+70, historical escrow/voucher proofs, duplicate no-op and native supply reconciliation")
 return out
}
