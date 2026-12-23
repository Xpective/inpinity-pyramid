//go:build p0_integration && burn_runtime

package app

import(
 "crypto/sha256"
 "testing"
 "time"

 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmtversionproto "github.com/cometbft/cometbft/proto/tendermint/version"
 cmttypes "github.com/cometbft/cometbft/types"
 cmtversion "github.com/cometbft/cometbft/version"
 sdk "github.com/cosmos/cosmos-sdk/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 commitmenttypes "github.com/cosmos/ibc-go/v11/modules/core/23-commitment/types"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 ibctm "github.com/cosmos/ibc-go/v11/modules/light-clients/07-tendermint"
 "github.com/stretchr/testify/require"
)

// Separate, synthetic light-client chain: real CometBFT signatures with
// unequal voting powers, but no claim of an independently running chain.
// Never signs on either of the actual SDK fixture chain IDs. No bank
// mutation or packet callback is performed in this quorum-specific test.
func rehearseIBCWeightedQuorum(t *testing.T,a *App,base sdk.Context){
 const chain="inpinity-ibc-quorum-study-1"
 require.NotEqual(t,chain,base.ChainID())
 ctx,_:=base.CacheContext()
 keys:=make([]cmttypes.MockPV,5)
 for i:=range keys{keys[i]=cmttypes.NewMockPV()}
 old:=cmttypes.NewValidatorSet([]*cmttypes.Validator{
  keys[0].ExtractIntoValidator(5),keys[1].ExtractIntoValidator(3),
  keys[2].ExtractIntoValidator(3),keys[3].ExtractIntoValidator(1)})
 rotated:=cmttypes.NewValidatorSet([]*cmttypes.Validator{
  keys[4].ExtractIntoValidator(5),keys[1].ExtractIntoValidator(3),
  keys[2].ExtractIntoValidator(3),keys[3].ExtractIntoValidator(1)})
 require.Equal(t,int64(12),old.TotalVotingPower())
 require.Equal(t,int64(12),rotated.TotalVotingPower())
 require.NotEqual(t,old.Hash(),rotated.Hash())
 h0:=clienttypes.NewHeight(1,10)
 h1:=clienttypes.NewHeight(1,11)
 h2:=clienttypes.NewHeight(1,12)
 start:=base.BlockTime().Add(-10*time.Second)
 root0:=sha256.Sum256([]byte("inpinity-quorum-study-root-10"))
 root1:=sha256.Sum256([]byte("inpinity-quorum-study-root-11"))
 root2:=sha256.Sum256([]byte("inpinity-quorum-study-root-12"))
 other:=sha256.Sum256([]byte("inpinity-quorum-study-header-metadata"))
 cs:=ibctm.NewClientState(chain,ibctm.Fraction{Numerator:1,Denominator:3},
  time.Hour,24*time.Hour,time.Minute,h0,commitmenttypes.GetSDKSpecs(),nil)
 consensus:=ibctm.NewConsensusState(start,commitmenttypes.NewMerkleRoot(root0[:]),old.Hash())
 client,err:=a.IBCKeeper.ClientKeeper.CreateClient(ctx,ibcexported.Tendermint,
  a.AppCodec().MustMarshal(cs),a.AppCodec().MustMarshal(consensus))
 require.NoError(t,err)
 require.Equal(t,h0,a.IBCKeeper.ClientKeeper.GetClientLatestHeight(ctx,client))

 // Do not use MakeExtCommit here: it requires quorum to construct a
 // commit. Build actual individual signatures in canonical validator
 // index order, explicitly marking nonparticipants absent. This permits
 // the real client to reject an otherwise well-formed subquorum header.
 build:=func(height int64,when time.Time,root []byte,current,next,trusted *cmttypes.ValidatorSet,
  trustHeight clienttypes.Height,indices []int)(*ibctm.Header,int64){
  t.Helper()
  header:=cmttypes.Header{
   Version:cmtversionproto.Consensus{Block:cmtversion.BlockProtocol,App:2},
   ChainID:chain,Height:height,Time:when,
   LastBlockID:cmttypes.BlockID{Hash:other[:],PartSetHeader:cmttypes.PartSetHeader{Total:1,Hash:other[:]}},
   LastCommitHash:other[:],DataHash:other[:],ValidatorsHash:current.Hash(),NextValidatorsHash:next.Hash(),
   ConsensusHash:other[:],AppHash:root,LastResultsHash:other[:],EvidenceHash:other[:],
   ProposerAddress:current.Proposer.Address,
  }
  block:=cmttypes.BlockID{Hash:header.Hash(),PartSetHeader:cmttypes.PartSetHeader{Total:1,Hash:other[:]}}
  selected:=map[string]cmttypes.MockPV{}
  for _,i:=range indices{
   pub,err:=keys[i].GetPubKey();require.NoError(t,err)
   selected[pub.Address().String()]=keys[i]
  }
  commit:=&cmttypes.Commit{Height:height,Round:1,BlockID:block,Signatures:make([]cmttypes.CommitSig,len(current.Validators))}
  var power int64
  for i,val:=range current.Validators{
   key,ok:=selected[val.Address.String()]
   if !ok{commit.Signatures[i]=cmttypes.NewCommitSigAbsent();continue}
   vote:=&cmttypes.Vote{Type:cmtproto.PrecommitType,Height:height,Round:1,BlockID:block,
    Timestamp:when,ValidatorAddress:val.Address,ValidatorIndex:int32(i)}
   protoVote:=vote.ToProto()
   require.NoError(t,key.SignVote(chain,protoVote))
   vote.Signature=protoVote.Signature
   commit.Signatures[i]=vote.CommitSig()
   power+=val.VotingPower
  }
  require.NoError(t,commit.ValidateBasic())
  vs,err:=current.ToProto();require.NoError(t,err);vs.TotalVotingPower=current.TotalVotingPower()
  tvs,err:=trusted.ToProto();require.NoError(t,err);tvs.TotalVotingPower=trusted.TotalVotingPower()
  update:=&ibctm.Header{SignedHeader:&cmtproto.SignedHeader{Header:header.ToProto(),Commit:commit.ToProto()},
   ValidatorSet:vs,TrustedHeight:trustHeight,TrustedValidators:tvs}
  require.NoError(t,update.ValidateBasic())
  return update,power
 }
 reject:=func(h *ibctm.Header,unchanged clienttypes.Height){
  t.Helper()
  trial,_:=ctx.CacheContext()
  require.Error(t,a.IBCKeeper.ClientKeeper.UpdateClient(trial,client,h))
  require.Equal(t,unchanged,a.IBCKeeper.ClientKeeper.GetClientLatestHeight(trial,client))
  require.Equal(t,unchanged,a.IBCKeeper.ClientKeeper.GetClientLatestHeight(ctx,client))
 }
 // Three signers by headcount (3/4) are insufficient if they have only
 // seven of twelve voting power; exactly two thirds (8/12) also fails.
 light,power:=build(11,start.Add(time.Second),root1[:],old,rotated,old,h0,[]int{1,2,3})
 require.Equal(t,int64(7),power);reject(light,h0)
 boundary,power:=build(11,start.Add(time.Second),root1[:],old,rotated,old,h0,[]int{0,1})
 require.Equal(t,int64(8),power);reject(boundary,h0)
 quorum,power:=build(11,start.Add(time.Second),root1[:],old,rotated,old,h0,[]int{0,1,3})
 require.Equal(t,int64(9),power)
 require.NoError(t,a.IBCKeeper.ClientKeeper.UpdateClient(ctx,client,quorum))
 require.Equal(t,h1,a.IBCKeeper.ClientKeeper.GetClientLatestHeight(ctx,client))

 // H=11 committed the next validator hash. Even all old validators
 // signing H=12 cannot override it. The correct rotated set must also
 // supply the trusted-validator set matching the committed next hash.
 retired,power:=build(12,start.Add(2*time.Second),root2[:],old,old,rotated,h1,[]int{0,1,2,3})
 require.Equal(t,int64(12),power);reject(retired,h1)
 wrongTrust,power:=build(12,start.Add(2*time.Second),root2[:],rotated,rotated,old,h1,[]int{4,1,3})
 require.Equal(t,int64(9),power);reject(wrongTrust,h1)
 next,power:=build(12,start.Add(2*time.Second),root2[:],rotated,rotated,rotated,h1,[]int{4,1,3})
 require.Equal(t,int64(9),power)
 require.NoError(t,a.IBCKeeper.ClientKeeper.UpdateClient(ctx,client,next))
 require.Equal(t,h2,a.IBCKeeper.ClientKeeper.GetClientLatestHeight(ctx,client))
 t.Log("PASS weighted IBC light client quorum: 7/12 and 8/12 rejected, 9/12 admitted, retired validators and wrong trusted set rejected, rotated quorum admitted")
}
