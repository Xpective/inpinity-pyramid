package store

import (
 "encoding/hex"
 "fmt"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
)

// A draft is a project identity and provenance record, not a reserved
// token charter, global name, claim slot, mint authority or funding right.
// Wallet-scoped names allow preparation without locking scarce resources.
const draftLimit=4096 // diagnostic fixture bound, not a product quota

type ProjectDraft struct {
 ChainID, Owner, Name string
 CreatedAt, Height int64
 TxIndex, MsgIndex uint64
}

func draftKey(d ProjectDraft)string{return d.Owner+"/"+d.Name}
func validateDrafts(rows []ProjectDraft,now int64)error{
 if len(rows)>draftLimit{return fmt.Errorf("draft fixture capacity")}
 for i,d:=range rows{
  if len(d.ChainID)==0||len(d.ChainID)>128||!account.MatchString(d.Owner)||!handle.MatchString(d.Name)||d.CreatedAt<=0||d.CreatedAt>now||d.Height<=0||
   (i>0&&draftKey(rows[i-1])>=draftKey(d)){return fmt.Errorf("invalid or duplicate project draft")}
 }
 return nil
}

// StartProjectFromSDK requires the host's authenticated wallet, not a
// Citizen deposit. No bank calls, claims, charter or economic permission.
// The existing creator store owns both drafts and funded charter records.
func(k Keeper) StartProjectFromSDK(ctx sdk.Context,owner sdk.AccAddress,name string)error{
 if len(owner)!=20||ctx.ChainID()==""||ctx.BlockHeight()<=0||ctx.TxIndex()<0||ctx.MsgIndex()<0||!handle.MatchString(name){
  return fmt.Errorf("invalid draft request")
 }
 cache,publish:=ctx.CacheContext()
 g,e:=k.Store.load(cache);if e!=nil{return e}
 at:=ctx.BlockTime().Unix()
 if at<g.Evidence.Now||len(g.Drafts)>=draftLimit{return fmt.Errorf("draft time or capacity")}
 d:=ProjectDraft{ChainID:ctx.ChainID(),Owner:hex.EncodeToString(owner),Name:name,CreatedAt:at,Height:ctx.BlockHeight(),TxIndex:uint64(ctx.TxIndex()),MsgIndex:uint64(ctx.MsgIndex())}
 i:=sort.Search(len(g.Drafts),func(i int)bool{return draftKey(g.Drafts[i])>=draftKey(d)})
 if i<len(g.Drafts)&&draftKey(g.Drafts[i])==draftKey(d){return fmt.Errorf("draft already exists")}
 g.Drafts=append(g.Drafts,ProjectDraft{})
 copy(g.Drafts[i+1:],g.Drafts[i:])
 g.Drafts[i]=d;g.Evidence.Now=at
 if e=k.Store.save(cache,g);e!=nil{return e}
 publish();return nil
}

func(s Store) Draft(ctx sdk.Context,owner sdk.AccAddress,name string)(ProjectDraft,error){
 if len(owner)!=20||!handle.MatchString(name){return ProjectDraft{},fmt.Errorf("invalid draft identity")}
 g,e:=s.load(ctx);if e!=nil{return ProjectDraft{},e}
 key:=hex.EncodeToString(owner)+"/"+name
 i:=sort.Search(len(g.Drafts),func(i int)bool{return draftKey(g.Drafts[i])>=key})
 if i==len(g.Drafts)||draftKey(g.Drafts[i])!=key{return ProjectDraft{},fmt.Errorf("unknown project draft")}
 return g.Drafts[i],nil
}
