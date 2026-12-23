package app

import(
 "bytes"
 "fmt"
 "time"

 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmttypes "github.com/cometbft/cometbft/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 commitmenttypes "github.com/cosmos/ibc-go/v11/modules/core/23-commitment/types"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 ibctm "github.com/cosmos/ibc-go/v11/modules/light-clients/07-tendermint"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Deterministic local review summary. Source headers are real CometBFT
// consensus output; destination client is a discarded historical cache.
// Neither independently running destination nor release authorization.
type nativeDaemonIBCPoint struct{
 TrustedHeight,VerifiedHeight uint64
 MembershipsVerified int
 LedgerSHA256 string
 HeaderUpdateVerified,InvalidSignatureRejected,AlteredRootRejected,WrongPathRejected,WrongValueRejected bool
 IndependentDestinationChain,ProductionAuthorized bool
}

// Reuse the exact three already captured SDK memberships. Caller has
// verified the two commits against the fixture Genesis validator set and
// reconciled the proofs with the Monetary settlement. The new check
// requires actual 07-tendermint client verification, not just raw ICS23.
func verifyNativeDaemonIBC(a *App,q sdk.Context,first,following *cmttypes.SignedHeader,vals *cmttypes.ValidatorSet,p money.MonetaryStateProof)(nativeDaemonIBCPoint,error){
 var out nativeDaemonIBCPoint
 if first==nil||following==nil||first.Header==nil||following.Header==nil||
  first.Commit==nil||following.Commit==nil||first.Height<2||
  a.nativeRelease==nil||first.ChainID!=a.nativeRelease.network||following.ChainID!=first.ChainID||
  following.Height!=first.Height+1||q.BlockHeight()!=first.Height||
  len(first.AppHash)!=32||len(following.AppHash)!=32||
  !following.Time.After(first.Time)||!bytes.Equal(first.NextValidatorsHash,vals.Hash())||
  !bytes.Equal(following.ValidatorsHash,vals.Hash())||
  !bytes.Equal(following.LastBlockID.Hash,first.Hash()){
  return out,fmt.Errorf("IBC review adjacent header identity")
 }
 trusted:=clienttypes.NewHeight(clienttypes.ParseChainID(first.ChainID),uint64(first.Height))
 next:=clienttypes.NewHeight(trusted.RevisionNumber,uint64(following.Height))
 cache,_:=q.CacheContext()
 cache=cache.WithChainID("inpinity-disposable-ibc-review-destination").WithBlockTime(following.Time.Add(time.Second))
 ck:=a.IBCKeeper.ClientKeeper
 cs:=ibctm.NewClientState(first.ChainID,ibctm.Fraction{Numerator:1,Denominator:3},
  time.Hour,24*time.Hour,time.Minute,trusted,commitmenttypes.GetSDKSpecs(),nil)
 consensus:=ibctm.NewConsensusState(first.Time,commitmenttypes.NewMerkleRoot(first.AppHash),first.NextValidatorsHash)
 id,err:=ck.CreateClient(cache,ibcexported.Tendermint,a.AppCodec().MustMarshal(cs),a.AppCodec().MustMarshal(consensus))
 if err!=nil{return out,fmt.Errorf("IBC review create client: %w",err)}
 pv,err:=vals.ToProto();if err!=nil{return out,err}
 pv.TotalVotingPower=vals.TotalVotingPower()
 update:=&ibctm.Header{SignedHeader:&cmtproto.SignedHeader{Header:following.Header.ToProto(),Commit:following.Commit.ToProto()},
  ValidatorSet:pv,TrustedHeight:trusted,TrustedValidators:pv}
 if err=update.ValidateBasic();err!=nil{return out,err}
 raw,err:=a.AppCodec().Marshal(update);if err!=nil{return out,err}
 reject:=func(mutate func(*ibctm.Header)error)error{
  var altered ibctm.Header
  if err:=a.AppCodec().Unmarshal(raw,&altered);err!=nil{return err}
  if err:=mutate(&altered);err!=nil{return err}
  trial,_:=cache.CacheContext()
  if err:=ck.UpdateClient(trial,id,&altered);err==nil{return fmt.Errorf("IBC review accepted invalid header")}
  if ck.GetClientLatestHeight(trial,id)!=trusted||ck.GetClientLatestHeight(cache,id)!=trusted{
   return fmt.Errorf("IBC review invalid header advanced client")
  }
  return nil
 }
 if err=reject(func(h *ibctm.Header)error{
  // Select the FIRST actual commit vote: VerifyCommitLight can stop
  // after quorum, so tampering an unused late signature is not a
  // meaningful negative test.
  for i,sig:=range following.Commit.Signatures{
   if sig.BlockIDFlag==cmttypes.BlockIDFlagCommit&&len(sig.Signature)>0{
    h.Commit.Signatures[i].Signature[0]^=1;return nil
   }
  }
  return fmt.Errorf("IBC review no commit signature")
 });err!=nil{return out,err}
 out.InvalidSignatureRejected=true
 if err=reject(func(h *ibctm.Header)error{h.Header.AppHash[0]^=1;return nil});err!=nil{return out,err}
 out.AlteredRootRejected=true
 if err=ck.UpdateClient(cache,id,update);err!=nil{return out,fmt.Errorf("IBC review actual signed header: %w",err)}
 if ck.GetClientLatestHeight(cache,id)!=next{return out,fmt.Errorf("IBC review trusted height")}
 out.TrustedHeight=trusted.RevisionHeight;out.VerifiedHeight=next.RevisionHeight;out.HeaderUpdateVerified=true
 versions,err:=a.UpgradeKeeper.GetModuleVersionMap(q);if err!=nil{return out,err}
 lk,sk,rk,err:=money.NativeMonetaryProofKeysVersion(versions[money.ModuleName]);if err!=nil{return out,err}
 for _,v:=range []struct{store string;key []byte;value money.MonetaryStateValue}{
  {money.ModuleName,lk,p.Ledger},{banktypes.StoreKey,sk,p.Supply},{banktypes.StoreKey,rk,p.Rarity},
 }{
  if !bytes.Equal(v.key,v.value.Key)||v.value.Proof==nil||len(v.value.Proof.Ops)!=2||
   len(v.value.Value)==0||len(v.value.Value)>4096{return out,fmt.Errorf("IBC review proof identity")}
  mp,err:=commitmenttypes.ConvertProofs(v.value.Proof);if err!=nil{return out,err}
  proof,err:=a.AppCodec().Marshal(&mp);if err!=nil{return out,err}
  if len(proof)==0||len(proof)>1024*1024{return out,fmt.Errorf("IBC review proof size")}
  path:=commitmenttypes.NewMerklePath([]byte(v.store),v.key)
  if err=ck.VerifyMembership(cache,id,next,0,0,proof,path,v.value.Value);err!=nil{
   return out,fmt.Errorf("IBC review %s membership: %w",v.store,err)
  }
  wrong:=commitmenttypes.NewMerklePath([]byte(v.store),append(bytes.Clone(v.key),0))
  if err=ck.VerifyMembership(cache,id,next,0,0,proof,wrong,v.value.Value);err==nil{return out,fmt.Errorf("IBC review accepted wrong path")}
  changed:=bytes.Clone(v.value.Value);changed[0]^=1
  if err=ck.VerifyMembership(cache,id,next,0,0,proof,path,changed);err==nil{return out,fmt.Errorf("IBC review accepted wrong value")}
  out.MembershipsVerified++
 }
 out.WrongPathRejected=true;out.WrongValueRejected=true;out.LedgerSHA256=reviewSHA(p.Ledger.Value)
 return out,nil
}
