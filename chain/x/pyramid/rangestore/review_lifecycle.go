package rangestore

import (
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
)

// The review lifecycle is an isolated keeper API, not a public Msg.
// Bootstrap authority and its Genesis hash must be pinned by the caller.
const authorityKey="review-authority/v1/active"
type AuthorityState struct{ Authority ReviewAuthority; Pin string; ActivatedAt int64 }
type ProposalState struct{ Certificate ReviewCertificate; SubmittedAt,ExecutedAt int64 }
func proposalKey(pin,authorityPin string)[]byte{return []byte("review-proposal/v1/"+authorityPin+"/"+pin)}
func authorityHistoryKey(pin string)[]byte{return []byte("review-authority/v1/history/"+pin)}
func(k Keeper) BootstrapReviewAuthority(ctx sdk.Context,a ReviewAuthority,expectedPin,genesisPin string)error{
 pin,err:=a.Pin();if err!=nil{return err}
 if ctx.ChainID()!=k.chain||a.Chain!=k.chain||ctx.BlockHeight()<1||a.Epoch!=1||pin!=expectedPin||a.GenesisSHA256!=genesisPin{return fmt.Errorf("review bootstrap identity")}
 store:=ctx.KVStore(k.key)
 if store.Has([]byte(authorityKey))||store.Has(authorityHistoryKey(pin)){return fmt.Errorf("review authority already initialized")}
 raw,err:=json.Marshal(AuthorityState{a,pin,ctx.BlockHeight()});if err!=nil{return err}
 cache,write:=ctx.CacheContext();cache.KVStore(k.key).Set([]byte(authorityKey),raw);cache.KVStore(k.key).Set(authorityHistoryKey(pin),raw);write()
 return nil
}
func(k Keeper) ActiveReviewAuthority(ctx sdk.Context)(AuthorityState,error){
 var s AuthorityState
 if ctx.ChainID()!=k.chain{return s,fmt.Errorf("review chain")}
 raw:=ctx.KVStore(k.key).Get([]byte(authorityKey))
 if len(raw)==0||len(raw)>8192{return s,fmt.Errorf("review authority unavailable")}
 if err:=json.Unmarshal(raw,&s);err!=nil{return s,err}
 pin,err:=s.Authority.Pin();if err!=nil{return s,err}
 if pin!=s.Pin||s.Authority.Chain!=k.chain||s.ActivatedAt<1||s.ActivatedAt>ctx.BlockHeight(){return s,fmt.Errorf("review authority identity")}
 return s,nil
}
func(k Keeper) StageReviewProposal(ctx sdk.Context,cert ReviewCertificate)error{
 active,err:=k.ActiveReviewAuthority(ctx);if err!=nil{return err}
 a:=cert.Approval
 // Verify the actual signatures against their signed future window;
 // execution must separately recheck the actual activation height.
 h:=ctx.BlockHeight()
 if a.NotBefore<h||a.NotBefore-h>10000||a.Expires<h||a.Expires-h>20000{return fmt.Errorf("proposal window")}
 if err=VerifyReviewCertificate(active.Authority,active.Pin,cert,a.NotBefore);err!=nil{return err}
 c,err:=k.Cursor(ctx);if err!=nil{return err}
 if c.Last==^uint64(0)||a.First!=c.Last+1||a.PriorHead!=c.Head{return fmt.Errorf("proposal prior frontier")}
 store:=ctx.KVStore(k.key)
 key:=proposalKey(a.ManifestPin,active.Pin)
 if store.Has(key){return fmt.Errorf("proposal already exists")}
 raw,err:=json.Marshal(ProposalState{Certificate:cert,SubmittedAt:h});if err!=nil{return err}
 if len(raw)>16384{return fmt.Errorf("proposal size")}
 store.Set(key,raw);return nil
}
func(k Keeper) ReviewProposal(ctx sdk.Context,pin,authorityPin string)(ProposalState,string,error){
 var p ProposalState
 if ctx.ChainID()!=k.chain||!hashOK(pin)||!hashOK(authorityPin){return p,"",fmt.Errorf("proposal identity")}
 raw:=ctx.KVStore(k.key).Get(proposalKey(pin,authorityPin))
 if len(raw)==0||len(raw)>16384{return p,"",fmt.Errorf("proposal unavailable")}
 if err:=json.Unmarshal(raw,&p);err!=nil{return p,"",err}
 a:=p.Certificate.Approval;h:=ctx.BlockHeight()
 if a.ManifestPin!=pin||a.AuthorityPin!=authorityPin||p.SubmittedAt<1||p.SubmittedAt>h||p.ExecutedAt<0||p.ExecutedAt>h{return p,"",fmt.Errorf("proposal history")}
 if p.ExecutedAt!=0{return p,"executed",nil}
 active,err:=k.ActiveReviewAuthority(ctx);if err!=nil{return p,"",err}
 if a.AuthorityPin!=active.Pin{return p,"superseded",nil}
 if h>a.Expires{return p,"expired",nil}
 c,err:=k.Cursor(ctx);if err!=nil{return p,"",err}
 if c.Last==^uint64(0)||a.PriorHead!=c.Head||a.First!=c.Last+1{return p,"stale_frontier",nil}
 if h<a.NotBefore{return p,"pending",nil}
 return p,"ready",nil
}
func(k Keeper) ExecuteReviewProposal(ctx sdk.Context,s Segment)error{
 cache,write:=ctx.CacheContext()
 active,err:=k.ActiveReviewAuthority(cache);if err!=nil{return err}
 p,status,err:=k.ReviewProposal(cache,s.Pin,active.Pin);if err!=nil{return err}
 if status!="ready"{return fmt.Errorf("proposal not ready: %s",status)}
 if err=k.AppendReviewed(cache,active.Authority,active.Pin,p.Certificate,s);err!=nil{return err}
 p.ExecutedAt=ctx.BlockHeight()
 raw,err:=json.Marshal(p);if err!=nil{return err}
 cache.KVStore(k.key).Set(proposalKey(s.Pin,active.Pin),raw);write();return nil
}

// Rotation is signed by BOTH the old and new threshold. No implicit
// rollover, emergency bypass, or election is implemented.
type ReviewRotation struct{PriorPin,NextPin string; Height int64}
func(r ReviewRotation) SignBytes()([]byte,error){
 if !hashOK(r.PriorPin)||!hashOK(r.NextPin)||r.PriorPin==r.NextPin||r.Height<1{return nil,fmt.Errorf("rotation identity")}
 raw,err:=json.Marshal(r);if err!=nil{return nil,err}
 return append([]byte("inpinity.range-rotation.review.v1\x00"),raw...),nil
}
func verifyRotationSignatures(a ReviewAuthority,msg []byte,sigs []ReviewSignature)error{
 if len(sigs)<a.Threshold||len(sigs)>len(a.Keys){return fmt.Errorf("rotation quorum")}
 prior:=-1
 for _,s:=range sigs{
  if s.KeyIndex<=prior||s.KeyIndex<0||s.KeyIndex>=len(a.Keys)||len(s.Signature)!=ed25519.SignatureSize{return fmt.Errorf("rotation signer order")}
  b,err:=hex.DecodeString(a.Keys[s.KeyIndex]);if err!=nil{return err}
  if !ed25519.Verify(ed25519.PublicKey(b),msg,s.Signature){return fmt.Errorf("rotation signature")}
  prior=s.KeyIndex
 }
 return nil
}
func(k Keeper) RotateReviewAuthority(ctx sdk.Context,next ReviewAuthority,rotation ReviewRotation,oldSigs,newSigs []ReviewSignature)error{
 current,err:=k.ActiveReviewAuthority(ctx);if err!=nil{return err}
 pin,err:=next.Pin();if err!=nil{return err}
 if rotation.PriorPin!=current.Pin||rotation.NextPin!=pin||rotation.Height!=ctx.BlockHeight()||
  rotation.Height<=current.ActivatedAt||current.Authority.Epoch==^uint64(0)||next.Epoch!=current.Authority.Epoch+1||
  next.Chain!=current.Authority.Chain||next.GenesisSHA256!=current.Authority.GenesisSHA256{return fmt.Errorf("rotation boundary")}
 msg,err:=rotation.SignBytes();if err!=nil{return err}
 if err=verifyRotationSignatures(current.Authority,msg,oldSigs);err!=nil{return err}
 if err=verifyRotationSignatures(next,msg,newSigs);err!=nil{return err}
 cache,write:=ctx.CacheContext();store:=cache.KVStore(k.key)
 if store.Has(authorityHistoryKey(pin)){return fmt.Errorf("rotation replay")}
 raw,err:=json.Marshal(AuthorityState{next,pin,rotation.Height});if err!=nil{return err}
 receipt,err:=json.Marshal(struct{Rotation ReviewRotation;Old,New []ReviewSignature}{rotation,oldSigs,newSigs});if err!=nil{return err}
 store.Set([]byte(authorityKey),raw);store.Set(authorityHistoryKey(pin),raw);store.Set([]byte("review-rotation/v1/"+pin),receipt);write()
 return nil
}
