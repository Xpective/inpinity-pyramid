package app

import(
 "crypto/sha256"
 "encoding/hex"
 "testing"
 "time"

 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmtversion "github.com/cometbft/cometbft/proto/tendermint/version"
 cmttypes "github.com/cometbft/cometbft/types"
 "github.com/cometbft/cometbft/version"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
)

// Actual committed IAVL roots from the writer fixture, authenticated
// here with synthetic four-validator signatures. Not a real CometBFT
// network, independent witness, live upgrade or production proof.
func reviewSignedOwnerArchiveMembership(t *testing.T,source monetary.NativeCheckpointReview,b replay.OwnerArchiveCheckpoint,next monetary.NativeCheckpointIdentity,row money.MonetaryStateValue){
 t.Helper()
 stamp:=time.Unix(1700000000,0).UTC()
 chain:=source.BankIdentity.ChainID
 keys:=map[string]cmttypes.PrivValidator{};validators:=[]*cmttypes.Validator{}
 for i:=0;i<4;i++{key:=cmttypes.NewMockPV();pub,e:=key.GetPubKey();require.NoError(t,e);keys[string(pub.Address())]=key;validators=append(validators,cmttypes.NewValidator(pub,1))}
 vals:=cmttypes.NewValidatorSet(validators)
 makeStep:=func(id monetary.NativeCheckpointIdentity,at time.Time,prior *cmttypes.SignedHeader)money.DynamicHeaderStep{
  root,e:=hex.DecodeString(id.AppHash);require.NoError(t,e)
  h:=&cmttypes.Header{Version:cmtversion.Consensus{Block:version.BlockProtocol},ChainID:chain,Height:id.StateHeight+1,Time:at,ValidatorsHash:vals.Hash(),NextValidatorsHash:vals.Hash(),AppHash:root,ProposerAddress:vals.Proposer.Address}
  if prior!=nil{h.LastBlockID=prior.Commit.BlockID;h.LastCommitHash=prior.Commit.Hash()}
  part:=sha256.Sum256([]byte(at.String()))
  block:=cmttypes.BlockID{Hash:h.Hash(),PartSetHeader:cmttypes.PartSetHeader{Total:1,Hash:part[:]}}
  votes:=cmttypes.NewVoteSet(chain,h.Height,0,cmtproto.PrecommitType,vals)
  signers:=[]cmttypes.PrivValidator{};for _,v:=range vals.Validators{signers=append(signers,keys[string(v.Address)])}
  commit,e:=cmttypes.MakeExtCommit(block,h.Height,0,votes,signers,at,false);require.NoError(t,e)
  return money.DynamicHeaderStep{Header:&cmttypes.SignedHeader{Header:h,Commit:commit.ToCommit()},Validators:vals.Validators}
 }
 first:=makeStep(source.BankIdentity,stamp,nil)
 last:=makeStep(next,stamp.Add(time.Second),first.Header)
 anchor:=money.DynamicHeaderAnchor{ChainID:chain,GenesisHash:source.BankIdentity.GenesisHash,HeaderHash:hex.EncodeToString(first.Header.Hash()),Height:first.Header.Height}
 policy:=money.DynamicHeaderPolicy{AsOf:stamp.Add(2*time.Second),TrustPeriod:time.Hour,UnbondingPeriod:24*time.Hour,MaxClockDrift:time.Second,MinStateHeight:next.StateHeight}
 got,e:=replay.VerifyDynamicOwnerArchiveCommitment(source,b,anchor,policy,[]money.DynamicHeaderStep{first,last},row);require.NoError(t,e);require.Equal(t,next,got)
 // Even a properly signed alternative root cannot authenticate these
 // exact IAVL bytes. No change to source trust is needed to reject it.
 alternate:=next;h:=sha256.Sum256([]byte("foreign state root"));alternate.AppHash=hex.EncodeToString(h[:])
 foreign:=makeStep(alternate,stamp.Add(time.Second),first.Header)
 _,e=replay.VerifyDynamicOwnerArchiveCommitment(source,b,anchor,policy,[]money.DynamicHeaderStep{first,foreign},row);require.Error(t,e)
}
