//go:build p0_integration && burn_runtime

package app

import(
 "bytes"
 "context"
 "crypto/sha256"
 "testing"
 "time"

 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmtversionproto "github.com/cometbft/cometbft/proto/tendermint/version"
 cmttypes "github.com/cometbft/cometbft/types"
 cmtversion "github.com/cometbft/cometbft/version"
 sdk "github.com/cosmos/cosmos-sdk/types"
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

// Real connection/channel state transitions and membership proofs between
// the two disposable SDK stores. Initial client roots explicitly trusted;
// subsequent adjacent headers use the actual fixture validator signature
// and committed SDK roots. Other header fields synthetic. Direct keeper
// calls and channel Msg handlers, not signed SDK txs or a real relayer.
// No direct SetConnection/SetChannel or fixture-installed open channels.
func rehearseIBCHandshake(t *testing.T,a,b *App,ka,kb money.Keeper,chainA,chainB string,
 start time.Time,vals *cmttypes.ValidatorSet,signer cmttypes.PrivValidator,owner,peer sdk.AccAddress){
 require.NotEqual(t,chainA,chainB)
 type side struct{
  app *App
  chain,client string
  trusted clienttypes.Height // remote client's latest trusted height
  ctx sdk.Context
  signedTime time.Time // timestamp associated with local latest root
 }
 clock:=start.Add(time.Minute)
 view:=func(s *side)sdk.Context{
  return s.app.NewUncachedContext(false,cmtproto.Header{ChainID:s.chain,
   Height:s.app.LastBlockHeight(),Time:clock})
 }
 x,y:=&side{app:a,chain:chainA},&side{app:b,chain:chainB}
 for _,s:=range []*side{x,y}{
  s.signedTime=clock.Add(-time.Second)
  s.ctx=view(s)
 }
 beforeA,err:=ka.VerifyBlockSettlement(x.ctx);require.NoError(t,err)
 beforeB,err:=kb.VerifyBlockSettlement(y.ctx);require.NoError(t,err)
 escrowA:=a.TransferKeeper.GetTotalEscrowForDenom(x.ctx,p0Denom)
 escrowB:=b.TransferKeeper.GetTotalEscrowForDenom(y.ctx,p0Denom)
 hash:=vals.Hash()
 heightOf:=func(s *side)clienttypes.Height{
  return clienttypes.NewHeight(clienttypes.ParseChainID(s.chain),uint64(s.app.LastBlockHeight())+1)
 }
 rootOf:=func(s *side)commitmenttypes.MerkleRoot{
  return commitmenttypes.NewMerkleRoot(bytes.Clone(s.app.LastCommitID().Hash))
 }
 for _,pair:=range [][2]*side{{x,y},{y,x}}{
  dst,src:=pair[0],pair[1]
  dst.trusted=heightOf(src)
  root:=rootOf(src);require.Len(t,root.Hash,32)
  cs:=ibctm.NewClientState(src.chain,ibctm.Fraction{Numerator:1,Denominator:3},
   time.Hour,24*time.Hour,time.Minute,dst.trusted,commitmenttypes.GetSDKSpecs(),nil)
  consensus:=ibctm.NewConsensusState(src.signedTime,root,hash)
  dst.client,err=dst.app.IBCKeeper.ClientKeeper.CreateClient(dst.ctx,ibcexported.Tendermint,
   dst.app.AppCodec().MustMarshal(cs),dst.app.AppCodec().MustMarshal(consensus))
  require.NoError(t,err)
 }
 placeholder:=sha256.Sum256([]byte("inpinity-disposable-ibc-handshake-metadata"))
 bid:=func(hash []byte)cmttypes.BlockID{return cmttypes.BlockID{Hash:hash,
  PartSetHeader:cmttypes.PartSetHeader{Total:1,Hash:placeholder[:]}}}
 // Persist one side's transition, then advance the opposite light client
 // by exactly one signed header and extract the historical state proof.
 relay:=func(src,dst *side,key []byte)([]byte,clienttypes.Height){
  t.Helper()
  clock=clock.Add(2*time.Second)
  h:=src.app.LastBlockHeight()+1
  _,err:=src.app.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:clock,NextValidatorsHash:hash})
  require.NoError(t,err);_,err=src.app.Commit();require.NoError(t,err)
  require.Equal(t,h,src.app.LastBlockHeight())
  root,height:=rootOf(src),heightOf(src)
  require.Equal(t,dst.trusted.RevisionHeight+1,height.RevisionHeight)
  src.signedTime=clock.Add(time.Second)
  header:=cmttypes.Header{
   Version:cmtversionproto.Consensus{Block:cmtversion.BlockProtocol,App:2},
   ChainID:src.chain,Height:int64(height.RevisionHeight),Time:src.signedTime,
   LastBlockID:bid(placeholder[:]),LastCommitHash:placeholder[:],DataHash:placeholder[:],
   ValidatorsHash:hash,NextValidatorsHash:hash,ConsensusHash:placeholder[:],
   AppHash:root.Hash,LastResultsHash:placeholder[:],EvidenceHash:placeholder[:],
   ProposerAddress:vals.Proposer.Address,
  }
  votes:=cmttypes.NewVoteSet(header.ChainID,header.Height,1,cmtproto.PrecommitType,vals)
  commit,err:=cmttypes.MakeExtCommit(bid(header.Hash()),header.Height,1,votes,
   []cmttypes.PrivValidator{signer},header.Time,false)
  require.NoError(t,err)
  pv,err:=vals.ToProto();require.NoError(t,err);pv.TotalVotingPower=vals.TotalVotingPower()
  update:=&ibctm.Header{SignedHeader:&cmtproto.SignedHeader{Header:header.ToProto(),Commit:commit.ToCommit().ToProto()},
   ValidatorSet:pv,TrustedHeight:dst.trusted,TrustedValidators:pv}
  require.NoError(t,update.ValidateBasic())
  clock=clock.Add(2*time.Second)
  src.ctx=view(src)
  dst.ctx=dst.ctx.WithBlockTime(clock)
  require.NoError(t,dst.app.IBCKeeper.ClientKeeper.UpdateClient(dst.ctx,dst.client,update))
  dst.trusted=height
  require.Equal(t,height,dst.app.IBCKeeper.ClientKeeper.GetClientLatestHeight(dst.ctx,dst.client))
  res,err:=src.app.Query(context.Background(),&abci.RequestQuery{Path:"store/ibc/key",Height:h,Data:key,Prove:true})
  require.NoError(t,err);require.Zero(t,res.Code,res.Log);require.Equal(t,h,res.Height)
  require.Equal(t,key,res.Key);require.NotEmpty(t,res.Value)
  require.Len(t,res.ProofOps.GetOps(),2)
  mp,err:=commitmenttypes.ConvertProofs(res.ProofOps);require.NoError(t,err)
  path:=commitmenttypes.NewMerklePath([]byte(ibcexported.StoreKey),key)
  require.NoError(t,mp.VerifyMembership(commitmenttypes.GetSDKSpecs(),root,path,res.Value))
  proof,err:=src.app.AppCodec().Marshal(&mp);require.NoError(t,err)
  return proof,height
 }
 prefix:=commitmenttypes.NewMerklePrefix([]byte(ibcexported.StoreKey))
 ckA,ckB:=a.IBCKeeper.ConnectionKeeper,b.IBCKeeper.ConnectionKeeper
 connA,err:=ckA.ConnOpenInit(x.ctx,x.client,connectiontypes.NewCounterparty(y.client,"",prefix),nil,0)
 require.NoError(t,err)
 init,found:=ckA.GetConnection(x.ctx,connA);require.True(t,found);require.Equal(t,connectiontypes.INIT,init.State)
 p,h:=relay(x,y,host.ConnectionKey(connA))
 // A proof for an incorrect counterparty path must not open a connection.
 trial,_:=y.ctx.CacheContext()
 _,err=ckB.ConnOpenTry(trial,connectiontypes.NewCounterparty(x.client,"connection-999",prefix),0,y.client,init.Versions,p,h)
 require.Error(t,err)
 connB,err:=ckB.ConnOpenTry(y.ctx,connectiontypes.NewCounterparty(x.client,connA,prefix),0,y.client,init.Versions,p,h)
 require.NoError(t,err)
 tried,found:=ckB.GetConnection(y.ctx,connB);require.True(t,found);require.Equal(t,connectiontypes.TRYOPEN,tried.State)
 require.Len(t,tried.Versions,1)
 p,h=relay(y,x,host.ConnectionKey(connB))
 require.NoError(t,ckA.ConnOpenAck(x.ctx,connA,tried.Versions[0],connB,p,h))
 require.Error(t,ckA.ConnOpenAck(x.ctx,connA,tried.Versions[0],connB,p,h))
 p,h=relay(x,y,host.ConnectionKey(connA))
 require.NoError(t,ckB.ConnOpenConfirm(y.ctx,connB,p,h))
 require.Error(t,ckB.ConnOpenConfirm(y.ctx,connB,p,h))
 p,h=relay(y,x,host.ConnectionKey(connB))
 for _,pair:=range []struct{s *side;id,remote string}{{x,connA,connB},{y,connB,connA}}{
  c,found:=pair.s.app.IBCKeeper.ConnectionKeeper.GetConnection(pair.s.ctx,pair.id)
  require.True(t,found);require.Equal(t,connectiontypes.OPEN,c.State);require.Equal(t,pair.remote,c.Counterparty.ConnectionId)
 }
 // Channel Msg handlers also execute the actual transfer module's
 // handshake callbacks; no channel state is installed manually.
 const port="transfer"
 request:=&channeltypes.MsgChannelOpenInit{PortId:port,Signer:owner.String(),
  Channel:channeltypes.NewChannel(channeltypes.INIT,channeltypes.UNORDERED,
   channeltypes.NewCounterparty(port,""),[]string{connA},transfertypes.V1)}
 opened,err:=a.IBCKeeper.ChannelOpenInit(x.ctx,request);require.NoError(t,err)
 chA:=opened.ChannelId
 require.Equal(t,transfertypes.V1,opened.Version)
 p,h=relay(x,y,host.ChannelKey(port,chA))
 try:=&channeltypes.MsgChannelOpenTry{PortId:port,Signer:peer.String(),
  Channel:channeltypes.NewChannel(channeltypes.TRYOPEN,channeltypes.UNORDERED,
   channeltypes.NewCounterparty(port,chA),[]string{connB},transfertypes.V1),
  CounterpartyVersion:transfertypes.V1,ProofInit:p,ProofHeight:h}
 bad:=*try;bad.CounterpartyVersion="wrong-version"
 trial,_=y.ctx.CacheContext()
 _,err=b.IBCKeeper.ChannelOpenTry(trial,&bad);require.Error(t,err)
 accepted,err:=b.IBCKeeper.ChannelOpenTry(y.ctx,try);require.NoError(t,err)
 chB:=accepted.ChannelId
 require.Equal(t,transfertypes.V1,accepted.Version)
 p,h=relay(y,x,host.ChannelKey(port,chB))
 ack:=&channeltypes.MsgChannelOpenAck{PortId:port,ChannelId:chA,CounterpartyChannelId:chB,
  CounterpartyVersion:transfertypes.V1,ProofTry:p,ProofHeight:h,Signer:owner.String()}
 _,err=a.IBCKeeper.ChannelOpenAck(x.ctx,ack);require.NoError(t,err)
 _,err=a.IBCKeeper.ChannelOpenAck(x.ctx,ack);require.Error(t,err)
 p,h=relay(x,y,host.ChannelKey(port,chA))
 confirm:=&channeltypes.MsgChannelOpenConfirm{PortId:port,ChannelId:chB,ProofAck:p,ProofHeight:h,Signer:peer.String()}
 _,err=b.IBCKeeper.ChannelOpenConfirm(y.ctx,confirm);require.NoError(t,err)
 _,err=b.IBCKeeper.ChannelOpenConfirm(y.ctx,confirm);require.Error(t,err)
 _,_=relay(y,x,host.ChannelKey(port,chB))
 for _,pair:=range []struct{s *side;id,remote,conn string}{{x,chA,chB,connA},{y,chB,chA,connB}}{
  ch,found:=pair.s.app.IBCKeeper.ChannelKeeper.GetChannel(pair.s.ctx,port,pair.id)
  require.True(t,found);require.Equal(t,channeltypes.OPEN,ch.State)
  require.Equal(t,channeltypes.UNORDERED,ch.Ordering)
  require.Equal(t,transfertypes.V1,ch.Version);require.Equal(t,pair.remote,ch.Counterparty.ChannelId)
  require.Equal(t,[]string{pair.conn},ch.ConnectionHops)
  seq,found:=pair.s.app.IBCKeeper.ChannelKeeper.GetNextSequenceSend(pair.s.ctx,port,pair.id)
  require.True(t,found);require.Equal(t,uint64(1),seq)
 }
 for _,v:=range []struct{s *side;k money.Keeper;before money.BlockSettlement}{{x,ka,beforeA},{y,kb,beforeB}}{
  after,err:=v.k.VerifyBlockSettlement(v.s.ctx);require.NoError(t,err)
  blocks:=int64(after.Ordinal-v.before.Ordinal)
  require.Positive(t,blocks)
  require.Equal(t,v.before.Gross.Add(p0Amount(t,"100").MulRaw(blocks)),after.Gross)
  require.Equal(t,v.before.ActualSupply.Add(p0Amount(t,"90").MulRaw(blocks)),after.ActualSupply)
  require.Equal(t,v.before.ExternalBurned,after.ExternalBurned)
 }
 require.Equal(t,escrowA,a.TransferKeeper.GetTotalEscrowForDenom(x.ctx,p0Denom))
 require.Equal(t,escrowB,b.TransferKeeper.GetTotalEscrowForDenom(y.ctx,p0Denom))
 t.Log("PASS bilateral IBC connection and ICS-20 channel INIT/TRYOPEN/ACK/CONFIRM using signed adjacent SDK-root updates and committed memberships; wrong path/version and replay rejected")
}
