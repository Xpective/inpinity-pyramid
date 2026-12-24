package keeper

import (
 "fmt"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

const PublicLifecycleHistoryVersion="inpinity.tokenfactory.public-lifecycle.fixture.v1"

// Optional versioned head. Absent for registration-only public state
// and every legacy claim state. Immutable registration pins exclude it.
type PublicLifecycleHead struct{
 Version,Status,LastOperation string
 Sequence uint64
 StartedAt,At,ArchivedAt int64
}

// Stored in the existing operation receipt; no competing supply ledger.
// Sequence and predecessor give an exact order even in the same block.
type PublicLifecycleReceipt struct{
 Version,PreviousOperation,StatusBefore,StatusAfter string
 Sequence uint64
 At int64
 Position *SignedLifecyclePosition `json:",omitempty"`
}

func validatePublicHead(ctx sdk.Context,s State)error{
 h:=s.Lifecycle
 if h==nil||h.Version!=PublicLifecycleHistoryVersion||h.Sequence==0||h.Sequence>LaunchAuditLimit||
  !operationPattern.MatchString(h.LastOperation)||h.StartedAt<=0||h.At<h.StartedAt||h.At>ctx.BlockTime().Unix(){
  return fmt.Errorf("invalid public lifecycle head")
 }
 switch h.Status{
 case "active","paused":if h.ArchivedAt!=0{return fmt.Errorf("unexpected lifecycle archive time")}
 case "archived":if !s.Record.MintClosed||h.ArchivedAt<h.StartedAt||h.ArchivedAt>h.At{return fmt.Errorf("invalid archived lifecycle")}
 default:return fmt.Errorf("invalid lifecycle head status")
 }
 return nil
}

func validatePublicLifecycleReceipt(ctx sdk.Context,s State,r Receipt)error{
 p,h:=r.Lifecycle,s.Lifecycle
 if p==nil||h==nil||r.Funding!=nil||p.Version!=PublicLifecycleHistoryVersion||
  p.Sequence==0||p.Sequence>h.Sequence||!operationPattern.MatchString(p.PreviousOperation)||p.PreviousOperation==r.Operation||
  p.At<h.StartedAt||p.At>h.At||p.At>ctx.BlockTime().Unix(){
  return fmt.Errorf("invalid public lifecycle receipt")
 }
 if p.Position!=nil{if e:=validateSignedLifecyclePosition(r);e!=nil{return e}}
 for _,status:=range []string{p.StatusBefore,p.StatusAfter}{
  switch status{case "active","paused","archived":default:return fmt.Errorf("invalid lifecycle receipt status")}
 }
 return nil
}

// Replay primary operation receipts against original immutable charter.
// Holder spendability at historical execution is not re-proved by replay;
// actual bank deltas and spendability are checked at execution time.
func replayPublicLifecycle(s State,registration Receipt,receipts []Receipt)error{
 if s.Lifecycle==nil{
  if len(receipts)!=0{return fmt.Errorf("orphan public lifecycle receipts")}
  return nil
 }
 if registration.Funding==nil||registration.Funding.Registration==nil||uint64(len(receipts))!=s.Lifecycle.Sequence{
  return fmt.Errorf("incomplete signed public lifecycle history")
 }
 ordered:=append([]Receipt(nil),receipts...)
 sort.Slice(ordered,func(i,j int)bool{return ordered[i].Lifecycle.Sequence<ordered[j].Lifecycle.Sequence})
 r:=s.Record;r.GrossMinted="0";r.Burned="0";r.MintClosed=false
 status,supply,previous:="active","0",registration.Operation
 height,at:=registration.Height,registration.Funding.Intent.Terms.Origin.At
 var started,archived int64
 original:=registration.Funding.Registration
 lastHeight,lastTx,lastMsg:=original.Height,original.TxIndex,original.MsgIndex
 for i,event:=range ordered{
  p:=event.Lifecycle
  if p.Sequence!=uint64(i+1)||p.PreviousOperation!=previous||p.StatusBefore!=status||
   event.Denom!=r.Denom||event.Height<height||p.At<at||event.SupplyBefore!=supply{
   return fmt.Errorf("public lifecycle history sequence mismatch")
  }
  if p.Position!=nil{
   v:=p.Position
   if e:=validateSignedLifecyclePosition(event);e!=nil{return e}
   if v.IntentPin!=original.IntentPin||v.Height<lastHeight||
    (v.Height==lastHeight&&(v.TxIndex<lastTx||(v.TxIndex==lastTx&&v.MsgIndex<=lastMsg))){
    return fmt.Errorf("signed lifecycle order or origin mismatch")
   }
   lastHeight,lastTx,lastMsg=v.Height,v.TxIndex,v.MsgIndex
  }
  units:=event.Units
  if event.Action!="mint"&&event.Action!="burn"{units=""}
  own:="0";if event.Action=="burn"{own=event.Units}
  plan,e:=policy.PreviewPublicLifecycle(r,r.Creator,status,event.Actor,event.Action,units,supply,own)
  if e!=nil||plan.Units!=event.Units||plan.SupplyAfter!=event.SupplyAfter||plan.StatusAfter!=p.StatusAfter{
   return fmt.Errorf("public lifecycle history transition mismatch")
  }
  if i==0{started=p.At}
  if event.Action=="archive"{archived=p.At}
  r,status,supply,previous,height,at=plan.Next,plan.StatusAfter,plan.SupplyAfter,event.Operation,event.Height,p.At
 }
 want:=PublicLifecycleHead{Version:PublicLifecycleHistoryVersion,Status:status,LastOperation:previous,Sequence:uint64(len(ordered)),StartedAt:started,At:at,ArchivedAt:archived}
 if want!=*s.Lifecycle||r!=s.Record{return fmt.Errorf("public lifecycle replay state mismatch")}
 return nil
}
