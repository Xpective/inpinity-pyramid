package keeper

import(
 "encoding/hex"
 "fmt"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// AdvanceDynamicTrustCursor verifies two complete consecutive paths from
// the same externally retained anchor. A matching pair advances the
// cursor; a cryptographically valid conflict freezes it WITHOUT error
// so the caller can persist that decision. An invalid peer proof is an
// error and does not freeze. Caller must independently select witnesses,
// time, policy, and latest pin and persist the returned record/pin.
// No peer discovery, fork evidence submission or live IBC mutation.
func AdvanceDynamicTrustCursor(current monetary.NativeTrustCursor,currentPin string,p DynamicHeaderPolicy,target int64,primary,witness []DynamicHeaderStep)(monetary.NativeTrustCursor,string,error){
 fail:=func(err error)(monetary.NativeTrustCursor,string,error){return current,currentPin,err}
 if err:=monetary.VerifyNativeTrustCursor(current,currentPin);err!=nil{return fail(err)}
 if current.Frozen||target<=current.Identity.StateHeight||p.AsOf.UnixNano()<current.ObservedUnixNano||len(primary)!=len(witness){return fail(fmt.Errorf("trust cursor frozen, stale or mismatched window"))}
 anchor:=DynamicHeaderAnchor{ChainID:current.Identity.ChainID,GenesisHash:current.Identity.GenesisHash,HeaderHash:current.HeaderHash,Height:current.Identity.StateHeight+1}
 if p.MinStateHeight<=current.Identity.StateHeight{p.MinStateHeight=current.Identity.StateHeight+1}
 first,err:=VerifyDynamicHeaderWindow(anchor,p,target,primary);if err!=nil{return fail(err)}
 if hex.EncodeToString(primary[0].Header.AppHash)!=current.Identity.AppHash{return fail(fmt.Errorf("trust cursor state anchor mismatch"))}
 _,err=VerifyDynamicHeaderWindow(anchor,p,target,witness);if err!=nil{return fail(err)}
 next:=current;next.Sequence++;next.PreviousPin=currentPin;next.ObservedUnixNano=p.AsOf.UnixNano()
 for i:=1;i<len(primary);i++{
  a,b:=hex.EncodeToString(primary[i].Header.Hash()),hex.EncodeToString(witness[i].Header.Hash())
  if a==b{continue}
  if a>b{a,b=b,a}
  next.Frozen=true;next.ConflictHeight=primary[i].Header.Height;next.ConflictHashes=[2]string{a,b}
  pin,err:=monetary.NativeTrustCursorPin(next);if err!=nil{return fail(err)}
  return next,pin,nil
 }
 next.Identity=first;next.HeaderHash=hex.EncodeToString(primary[len(primary)-1].Header.Hash())
 pin,err:=monetary.NativeTrustCursorPin(next);if err!=nil{return fail(err)}
 return next,pin,nil
}
