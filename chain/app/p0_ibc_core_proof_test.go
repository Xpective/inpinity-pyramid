//go:build p0_integration && burn_runtime

package app

import(
 "context"
 "bytes"
 "crypto/sha256"
 "testing"
 "time"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmtversionproto "github.com/cometbft/cometbft/proto/tendermint/version"
 cmttypes "github.com/cometbft/cometbft/types"
 cmtversion "github.com/cometbft/cometbft/version"
 sdk "github.com/cosmos/cosmos-sdk/types"
 transfer "github.com/cosmos/ibc-go/v11/modules/apps/transfer"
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

// Exercise actual IBC core proof verification relative to a real committed
// SDK root. An earlier SDK commit is explicitly trusted, and a new
// header signed by the actual disposable genesis validator is verified
// by the real 07-tendermint client before the packet proofs are admitted.
// Connection/channel and outbound commitments remain fixture-installed.
// The B-side receive callback is directly invoked. This is not a full
// handshake, independently operating Comet network, or Msg relay.
func rehearseIBCCoreProofs(t *testing.T,a,b *App,ka,kb money.Keeper,baseA,baseB sdk.Context,
 sender,receiver sdk.AccAddress,start time.Time,validators *cmttypes.ValidatorSet,signer cmttypes.PrivValidator){
 validatorHash:=validators.Hash()
 trustedRoot:=commitmenttypes.NewMerkleRoot(bytes.Clone(b.LastCommitID().Hash))
 trustedHeight:=clienttypes.NewHeight(clienttypes.ParseChainID(baseB.ChainID()),uint64(b.LastBlockHeight())+1)
 require.Len(t,trustedRoot.Hash,32)
 const port="transfer"
 const chA="channel-0"
 const chB="channel-1"
 const connID="connection-0"
 ca,_:=baseA.CacheContext()
 cb:=baseB // disposable source app B; commit fixture records below
 beforeA,err:=ka.VerifyBlockSettlement(ca);require.NoError(t,err)
 beforeB,err:=kb.VerifyBlockSettlement(cb);require.NoError(t,err)
 ownerBefore:=a.BankKeeper.GetBalance(ca,sender,p0Denom).Amount
 receiverBefore:=b.BankKeeper.GetBalance(cb,receiver,p0Denom).Amount
 ckA,ckB:=a.IBCKeeper.ChannelKeeper,b.IBCKeeper.ChannelKeeper
 ma,mb:=transfer.NewIBCModule(a.TransferKeeper),transfer.NewIBCModule(b.TransferKeeper)
 packet:=func(fromB bool,seq uint64,units int64,deadline time.Time)channeltypes.Packet{
  t.Helper()
  source,dest:=chA,chB
  owner,target:=sender,receiver
  ctx,keeper:=ca,a.TransferKeeper
  if fromB{source,dest=chB,chA;owner,target=receiver,sender;ctx,keeper=cb,b.TransferKeeper}
  token,err:=keeper.TokenFromCoin(ctx,sdk.NewInt64Coin(p0Denom,units));require.NoError(t,err)
  require.NoError(t,keeper.SendTransfer(ctx,port,source,token,owner))
  data:=transfertypes.NewFungibleTokenPacketData(token.Denom.Path(),token.Amount,owner.String(),target.String(),"core-proof-fixture")
  return channeltypes.NewPacket(data.GetBytes(),seq,port,source,port,dest,clienttypes.ZeroHeight(),uint64(deadline.UnixNano()))
 }
 inbound:=packet(true,1,23,start.Add(time.Hour))
 ckB.SetPacketCommitment(cb,port,chB,inbound.Sequence,channeltypes.CommitPacket(inbound))
 outbound:=packet(false,2,11,start.Add(time.Hour))
 // Fixture source send commitment and B-side application receipt/ack.
 ackB:=mb.OnRecvPacket(cb,transfertypes.V1,outbound,receiver)
 require.True(t,ackB.Success())
 ckB.SetPacketReceipt(cb,port,chB,outbound.Sequence)
 ckB.SetPacketAcknowledgement(cb,port,chB,outbound.Sequence,channeltypes.CommitAcknowledgement(ackB.Acknowledgement()))
 timed:=packet(false,3,7,start.Add(3*time.Second))
 require.Equal(t,receiverBefore.SubRaw(23),b.BankKeeper.GetBalance(cb,receiver,p0Denom).Amount)
 unchangedB,err:=kb.VerifyBlockSettlement(cb);require.NoError(t,err);require.Equal(t,beforeB,unchangedB)
 // Commit the source records through the actual SDK multistore, then
 // obtain IAVL + multistore proofs via the ABCI store-query interface.
 h:=b.LastBlockHeight()+1
 _,err=b.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),NextValidatorsHash:validatorHash})
 require.NoError(t,err);_,err=b.Commit();require.NoError(t,err)
 require.Equal(t,h,b.LastBlockHeight())
 root:=commitmenttypes.NewMerkleRoot(b.LastCommitID().Hash)
 require.Len(t,root.Hash,32)
 height:=clienttypes.NewHeight(clienttypes.ParseChainID(cb.ChainID()),uint64(h)+1)
 proof:=func(key,expected []byte)[]byte{
  t.Helper()
  res,err:=b.Query(context.Background(),&abci.RequestQuery{Path:"store/ibc/key",Height:h,Data:key,Prove:true})
  require.NoError(t,err);require.Zero(t,res.Code,res.Log);require.Equal(t,h,res.Height)
  require.True(t,len(res.ProofOps.GetOps())==2,"expected IAVL and multistore proof")
  mp,err:=commitmenttypes.ConvertProofs(res.ProofOps);require.NoError(t,err)
  path:=commitmenttypes.NewMerklePath([]byte(ibcexported.StoreKey),key)
  if expected==nil{
   require.Empty(t,res.Value)
   require.NoError(t,mp.VerifyNonMembership(commitmenttypes.GetSDKSpecs(),root,path))
  }else{
   require.Equal(t,expected,res.Value)
   require.NoError(t,mp.VerifyMembership(commitmenttypes.GetSDKSpecs(),root,path,expected))
  }
  raw,err:=b.AppCodec().Marshal(&mp);require.NoError(t,err);return raw
 }
 packetProof:=proof(host.PacketCommitmentKey(port,chB,1),channeltypes.CommitPacket(inbound))
 ackProof:=proof(host.PacketAcknowledgementKey(port,chB,2),channeltypes.CommitAcknowledgement(ackB.Acknowledgement()))
 receiptProof:=proof(host.PacketReceiptKey(port,chB,2),[]byte{1})
 absenceProof:=proof(host.PacketReceiptKey(port,chB,3),nil)

 // Explicit initial trust at the earlier committed SDK root. The
 // subsequent H+1 header binds the new root and actual fixture validator
 // set via CometBFT precommit signatures, not a second manual trust pin.
 trustedTime:=start.Add(time.Duration(h)*time.Second)
 signedTime:=start.Add(time.Duration(h+1)*time.Second)
 require.False(t,signedTime.After(ca.BlockTime()))
 require.Equal(t,trustedHeight.RevisionHeight+1,height.RevisionHeight)
 cs:=ibctm.NewClientState(cb.ChainID(),ibctm.Fraction{Numerator:1,Denominator:3},
  time.Hour,24*time.Hour,time.Minute,trustedHeight,commitmenttypes.GetSDKSpecs(),nil)
 consensus:=ibctm.NewConsensusState(trustedTime,trustedRoot,validatorHash)
 clientID,err:=a.IBCKeeper.ClientKeeper.CreateClient(ca,ibcexported.Tendermint,
  a.AppCodec().MustMarshal(cs),a.AppCodec().MustMarshal(consensus));require.NoError(t,err)
 require.Equal(t,trustedHeight,a.IBCKeeper.ClientKeeper.GetClientLatestHeight(ca,clientID))
 // Header metadata outside AppHash, chain identity, heights, timestamps
 // and validator set is synthetic fixture metadata. Actual SDK root and
 // actual genesis test-validator signature are used.
 placeholder:=sha256.Sum256([]byte("inpinity-disposable-ibc-header-fixture"))
 blockID:=func(hash []byte)cmttypes.BlockID{return cmttypes.BlockID{Hash:hash,
  PartSetHeader:cmttypes.PartSetHeader{Total:1,Hash:placeholder[:]}}}
 header:=cmttypes.Header{
  Version:cmtversionproto.Consensus{Block:cmtversion.BlockProtocol,App:2},
  ChainID:cb.ChainID(),Height:int64(height.RevisionHeight),Time:signedTime,
  LastBlockID:blockID(placeholder[:]),LastCommitHash:placeholder[:],DataHash:placeholder[:],
  ValidatorsHash:validatorHash,NextValidatorsHash:validatorHash,ConsensusHash:placeholder[:],
  AppHash:root.Hash,LastResultsHash:placeholder[:],EvidenceHash:placeholder[:],
  ProposerAddress:validators.Proposer.Address,
 }
 votes:=cmttypes.NewVoteSet(header.ChainID,header.Height,1,cmtproto.PrecommitType,validators)
 signedCommit,err:=cmttypes.MakeExtCommit(blockID(header.Hash()),header.Height,1,votes,
  []cmttypes.PrivValidator{signer},header.Time,false)
 require.NoError(t,err)
 protoVals,err:=validators.ToProto();require.NoError(t,err)
 protoVals.TotalVotingPower=validators.TotalVotingPower()
 update:=&ibctm.Header{SignedHeader:&cmtproto.SignedHeader{Header:header.ToProto(),Commit:signedCommit.ToCommit().ToProto()},
  ValidatorSet:protoVals,TrustedHeight:trustedHeight,TrustedValidators:protoVals}
 require.NoError(t,update.ValidateBasic())
 clone:=func()*ibctm.Header{
  t.Helper()
  var h ibctm.Header
  require.NoError(t,a.AppCodec().Unmarshal(a.AppCodec().MustMarshal(update),&h));return &h
 }
 badSig:=clone();badSig.Commit.Signatures[0].Signature[0]^=1
 require.Error(t,a.IBCKeeper.ClientKeeper.UpdateClient(ca,clientID,badSig))
 badRoot:=clone();badRoot.Header.AppHash[0]^=1
 require.Error(t,a.IBCKeeper.ClientKeeper.UpdateClient(ca,clientID,badRoot))
 require.Equal(t,trustedHeight,a.IBCKeeper.ClientKeeper.GetClientLatestHeight(ca,clientID))
 require.NoError(t,a.IBCKeeper.ClientKeeper.UpdateClient(ca,clientID,update))
 require.Equal(t,height,a.IBCKeeper.ClientKeeper.GetClientLatestHeight(ca,clientID))
 t.Log("PASS signed adjacent Tendermint client update from prior SDK commit; invalid signature and altered root rejected")
 connection:=connectiontypes.NewConnectionEnd(connectiontypes.OPEN,clientID,
  connectiontypes.NewCounterparty("07-tendermint-0","connection-0",commitmenttypes.NewMerklePrefix([]byte(ibcexported.StoreKey))),
  connectiontypes.GetCompatibleVersions(),0)
 a.IBCKeeper.ConnectionKeeper.SetConnection(ca,connID,connection)
 ckA.SetChannel(ca,port,chA,channeltypes.NewChannel(channeltypes.OPEN,channeltypes.UNORDERED,
  channeltypes.NewCounterparty(port,chB),[]string{connID},transfertypes.V1))
 ckA.SetPacketCommitment(ca,port,chA,outbound.Sequence,channeltypes.CommitPacket(outbound))
 ckA.SetPacketCommitment(ca,port,chA,timed.Sequence,channeltypes.CommitPacket(timed))

 // Invalid data, wrong path/sequence, wrong proof and wrong height must
 // not install a packet receipt. Real core then admits the exact packet.
 bad:=inbound;bad.Data=append(append([]byte{},inbound.Data...),byte(' '))
 _,err=ckA.RecvPacket(ca,bad,packetProof,height);require.Error(t,err)
 bad=inbound;bad.Sequence=9
 _,err=ckA.RecvPacket(ca,bad,packetProof,height);require.Error(t,err)
 _,err=ckA.RecvPacket(ca,inbound,ackProof,height);require.Error(t,err)
 _,err=ckA.RecvPacket(ca,inbound,packetProof,clienttypes.NewHeight(height.RevisionNumber,height.RevisionHeight+1));require.Error(t,err)
 _,found:=ckA.GetPacketReceipt(ca,port,chA,1);require.False(t,found)
 _,found=ckA.GetPacketReceipt(ca,port,chA,9);require.False(t,found)
 version,err:=ckA.RecvPacket(ca,inbound,packetProof,height);require.NoError(t,err);require.Equal(t,transfertypes.V1,version)
 ackA:=ma.OnRecvPacket(ca,version,inbound,sender);require.True(t,ackA.Success())
 require.NoError(t,ckA.WriteAcknowledgement(ca,inbound,ackA))
 _,err=ckA.RecvPacket(ca,inbound,packetProof,height);require.ErrorIs(t,err,channeltypes.ErrNoOpMsg)
 require.Error(t,ckA.WriteAcknowledgement(ca,inbound,ackA))
 voucherA:=transfertypes.NewDenom(p0Denom,transfertypes.NewHop(port,chA)).IBCDenom()
 require.Equal(t,sdkmath.NewInt(23),a.BankKeeper.GetSupply(ca,voucherA).Amount)
 require.Equal(t,sdkmath.NewInt(23),a.BankKeeper.GetBalance(ca,sender,voucherA).Amount)

 // Exact authenticated acknowledgement deletes source commitment once.
 _,err=ckA.AcknowledgePacket(ca,outbound,ackB.Acknowledgement(),packetProof,height);require.Error(t,err)
 require.True(t,ckA.HasPacketCommitment(ca,port,chA,2))
 version,err=ckA.AcknowledgePacket(ca,outbound,ackB.Acknowledgement(),ackProof,height);require.NoError(t,err)
 require.NoError(t,ma.OnAcknowledgementPacket(ca,version,outbound,ackB.Acknowledgement(),sender))
 require.False(t,ckA.HasPacketCommitment(ca,port,chA,2))
 _,err=ckA.AcknowledgePacket(ca,outbound,ackB.Acknowledgement(),ackProof,height);require.ErrorIs(t,err,channeltypes.ErrNoOpMsg)

 // Timeout needs the trusted counterparty time AND a proof of receipt
 // absence for this exact path. Membership of a different receipt is
 // insufficient. Only the successful core transition permits refund.
 early:=timed;early.TimeoutTimestamp=uint64(start.Add(time.Hour).UnixNano())
 _,err=ckA.TimeoutPacket(ca,early,absenceProof,height,0);require.ErrorContains(t,err,"timeout not reached")
 _,err=ckA.TimeoutPacket(ca,timed,receiptProof,height,0);require.Error(t,err)
 require.True(t,ckA.HasPacketCommitment(ca,port,chA,3))
 version,err=ckA.TimeoutPacket(ca,timed,absenceProof,height,0);require.NoError(t,err)
 require.NoError(t,ma.OnTimeoutPacket(ca,version,timed,sender))
 require.False(t,ckA.HasPacketCommitment(ca,port,chA,3))
 _,err=ckA.TimeoutPacket(ca,timed,absenceProof,height,0);require.ErrorIs(t,err,channeltypes.ErrNoOpMsg)

 afterA,err:=ka.VerifyBlockSettlement(ca);require.NoError(t,err);require.Equal(t,beforeA,afterA)
 require.Equal(t,ownerBefore.SubRaw(11),a.BankKeeper.GetBalance(ca,sender,p0Denom).Amount)
 require.Equal(t,sdkmath.NewInt(11),a.TransferKeeper.GetTotalEscrowForDenom(ca,p0Denom).Amount)
 committedB:=b.NewUncachedContext(false,cmtproto.Header{ChainID:cb.ChainID(),Height:h,Time:start.Add(time.Duration(h)*time.Second)})
 afterB,err:=kb.VerifyBlockSettlement(committedB);require.NoError(t,err)
 require.Equal(t,beforeB.ExternalBurned,afterB.ExternalBurned)
 require.Equal(t,beforeB.Gross.Add(p0Amount(t,"100")),afterB.Gross)
 require.Equal(t,beforeB.ActualSupply.Add(p0Amount(t,"90")),afterB.ActualSupply)
 require.Equal(t,sdkmath.NewInt(23),b.TransferKeeper.GetTotalEscrowForDenom(committedB,p0Denom).Amount)
 voucherB:=transfertypes.NewDenom(p0Denom,transfertypes.NewHop(port,chB)).IBCDenom()
 require.Equal(t,sdkmath.NewInt(11),b.BankKeeper.GetSupply(committedB,voucherB).Amount)
 t.Log("PASS actual IBC core receive/ack/timeout proof and replay regression relative to signed fixture client update; native supply reconciled")
 t.Run("WeightedQuorumAndRotation",func(t *testing.T){
  rehearseIBCWeightedQuorum(t,a,baseA)
 })
}
