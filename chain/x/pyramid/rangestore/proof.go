package rangestore

import(
 "encoding/hex"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
)
type SlotProof struct{
 Manifest Manifest
 ManifestPin string
 Slot uint64
 Pi,Phi byte
 Siblings []string
 Score uint32
}
func decodeHash(s string)(merkle.Hash,error){
 var h merkle.Hash
 if !hashOK(s){return h,fmt.Errorf("invalid proof hash")}
 b,_:=hex.DecodeString(s);copy(h[:],b);return h,nil
}
// Proof returns membership and a separately evaluated store-derived score.
// The path authenticates only the digit pair, not the score or AppHash.
func(k Keeper) Proof(ctx sdk.Context,slot uint64)(SlotProof,error){
 if slot<=1000000{return SlotProof{},fmt.Errorf("outside extension")}
 row,_:=geometry.FromGlobalIndex(slot-1)
 s,err:=k.Row(ctx,row);if err!=nil{return SlotProof{},err}
 m:=s.Manifest
 if slot<m.First||slot>m.Last{return SlotProof{},fmt.Errorf("outside range")}
 root,err:=decodeHash(m.RangeRoot);if err!=nil{return SlotProof{},err}
 leaves:=make([]merkle.Hash,m.Count)
 for i:=uint64(0);i<m.Count;i++{
  row,pos:=geometry.FromGlobalIndex(m.First+i-1)
  leaves[i],err=merkle.SlotLeafHash(row,pos,s.Pi[i]-'0',s.Phi[i]-'0');if err!=nil{return SlotProof{},err}
 }
 i:=slot-m.First
 siblings,err:=merkle.LeafPath(leaves,i,root);if err!=nil{return SlotProof{},err}
 score,err:=k.Score(ctx,slot);if err!=nil{return SlotProof{},err}
 out:=SlotProof{Manifest:m,ManifestPin:s.Pin,Slot:slot,Pi:s.Pi[i]-'0',Phi:s.Phi[i]-'0',Score:score,Siblings:make([]string,0,len(siblings))}
 for _,h:=range siblings{out.Siblings=append(out.Siblings,hex.EncodeToString(h[:]))}
 return out,nil
}
// VerifyProof authenticates slot membership relative to a retained manifest
// pin. It does NOT validate the claimed score (needs full row evidence).
func VerifyProof(p SlotProof,expectedManifestPin string)error{
 m:=p.Manifest
 if !hashOK(expectedManifestPin)||m.Pin()!=expectedManifestPin||p.ManifestPin!=expectedManifestPin||
 m.GenesisRoot!=Root||m.Schema!="inpinity.pyramid-range.study.v1"||m.First<=1000000||m.Last<m.First||
 m.Last-m.First>=MaxRange||m.Count!=m.Last-m.First+1||p.Slot<m.First||p.Slot>m.Last{return fmt.Errorf("manifest or slot mismatch")}
 root,err:=decodeHash(m.RangeRoot);if err!=nil{return err}
 if len(p.Siblings)>17{return fmt.Errorf("oversized path")}
 row,pos:=geometry.FromGlobalIndex(p.Slot-1)
 leaf,err:=merkle.SlotLeafHash(row,pos,p.Pi,p.Phi);if err!=nil{return err}
 path:=make([]merkle.Hash,len(p.Siblings))
 for i,s:=range p.Siblings{path[i],err=decodeHash(s);if err!=nil{return err}}
 return merkle.VerifyLeafPath(leaf,p.Slot-m.First,m.Count,path,root)
}
