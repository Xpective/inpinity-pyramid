// Package rangestore is an isolated SDK store candidate. It verifies
// complete-row commitments against an explicit admission pin. A pin is
// not mathematical proof or independent source authentication. No Msg,
// module registration, production authority, or reward activation.
package rangestore

import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
const Root="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
const MaxRange=100000
type Manifest struct{
 Schema string `json:"schema"`
 GenesisRoot string `json:"genesis_root"`
 Previous string `json:"previous"`
 First uint64 `json:"first"`
 Last uint64 `json:"last"`
 FirstRow uint64 `json:"first_row"`
 LastRow uint64 `json:"last_row"`
 DigitOffset uint64 `json:"digit_offset"`
 Count uint64 `json:"count"`
 PiSHA256 string `json:"pi_sha256"`
 PhiSHA256 string `json:"phi_sha256"`
 RangeRoot string `json:"range_root"`
 LeafEncoding string `json:"leaf_encoding"`
 RarityPolicy string `json:"rarity_policy"`
 SourceSHA256 string `json:"source_sha256"`
 Context string `json:"context"`
}
type Segment struct{Manifest Manifest;Pi,Phi string;Pin string}
type Cursor struct{Last uint64;Head string;Segments uint64}
type Keeper struct{key *storetypes.KVStoreKey;chain string}
func New(key *storetypes.KVStoreKey,chain string)(Keeper,error){
 if key==nil||chain==""||len(chain)>128{return Keeper{},fmt.Errorf("range configuration")};return Keeper{key,chain},nil
}
func sha(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func hashOK(s string)bool{b,e:=hex.DecodeString(s);return e==nil&&len(b)==32&&hex.EncodeToString(b)==s}
func (m Manifest) Pin()string{
 // All fields ASCII, numbers exact uint64; map keys sorted by encoding/json.
 b,_:=json.Marshal(map[string]any{"schema":m.Schema,"genesis_root":m.GenesisRoot,"previous":m.Previous,
 "first":m.First,"last":m.Last,"first_row":m.FirstRow,"last_row":m.LastRow,"digit_offset":m.DigitOffset,"count":m.Count,
 "pi_sha256":m.PiSHA256,"phi_sha256":m.PhiSHA256,"range_root":m.RangeRoot,"leaf_encoding":m.LeafEncoding,
 "rarity_policy":m.RarityPolicy,"source_sha256":m.SourceSHA256,"context":m.Context})
 return sha(b)
}
func Build(first,last uint64,pi,phi,previous,source string)(Manifest,error){
 fail:=func()(Manifest,error){return Manifest{},fmt.Errorf("invalid complete-row range")}
 if first<=1000000||last<first||last-first>=MaxRange||!hashOK(previous)||!hashOK(source){return fail()}
 count:=last-first+1
 if uint64(len(pi))!=count||uint64(len(phi))!=count{return fail()}
 fr,fp:=geometry.FromGlobalIndex(first-1);lr,lp:=geometry.FromGlobalIndex(last-1)
 width,err:=geometry.PositionCount(lr)
 if err!=nil||fp!=1||lp!=width{return fail()}
 leaves:=make([]merkle.Hash,count)
 for i:=uint64(0);i<count;i++{
  row,pos:=geometry.FromGlobalIndex(first+i-1)
  if pi[i]<'0'||pi[i]>'9'||phi[i]<'0'||phi[i]>'9'{return fail()}
  leaves[i],err=merkle.SlotLeafHash(row,pos,pi[i]-'0',phi[i]-'0');if err!=nil{return fail()}
 }
 root,err:=merkle.MerkleRoot(leaves,count);if err!=nil{return fail()}
 return Manifest{"inpinity.pyramid-range.study.v1",Root,previous,first,last,fr,lr,first-2,count,
 sha([]byte(pi)),sha([]byte(phi)),hex.EncodeToString(root[:]),"inpinity.slot.v1",rarity.PolicyV1,source,"complete_same_row"},nil
}
func(k Keeper) Cursor(ctx sdk.Context)(Cursor,error){
 if ctx.ChainID()!=k.chain{return Cursor{},fmt.Errorf("chain mismatch")}
 raw:=ctx.KVStore(k.key).Get([]byte("cursor/v1"))
 if raw==nil{return Cursor{1000000,Root,0},nil}
 var c Cursor;if err:=json.Unmarshal(raw,&c);err!=nil{return Cursor{},err}
 if c.Last<=1000000||!hashOK(c.Head)||c.Segments==0{return Cursor{},fmt.Errorf("bad cursor")}
 return c,nil
}
func rowKey(row uint64)[]byte{return []byte(fmt.Sprintf("row/%020d",row))}
func segKey(first uint64)[]byte{return []byte(fmt.Sprintf("segment/%020d",first))}
func(k Keeper) Append(ctx sdk.Context,expectedPrior,approvedPin string,s Segment)error{
 cache,write:=ctx.CacheContext();c,err:=k.Cursor(cache);if err!=nil{return err}
 m:=s.Manifest
 if c.Last==^uint64(0)||c.Segments==^uint64(0)||c.Head!=expectedPrior||m.Previous!=c.Head||m.First!=c.Last+1||s.Pin!=approvedPin||m.Pin()!=approvedPin{return fmt.Errorf("range gap, fork or pin mismatch")}
 derived,err:=Build(m.First,m.Last,s.Pi,s.Phi,m.Previous,m.SourceSHA256)
 if err!=nil||derived!=m{return fmt.Errorf("range content mismatch")}
 store:=cache.KVStore(k.key)
 if store.Has(segKey(m.First)){return fmt.Errorf("range replay")}
 raw,err:=json.Marshal(s);if err!=nil{return err}
 for row:=m.FirstRow;row<=m.LastRow;row++{
  if store.Has(rowKey(row)){return fmt.Errorf("row replay")}
  store.Set(rowKey(row),segKey(m.First))
 }
 store.Set(segKey(m.First),raw)
 out,err:=json.Marshal(Cursor{m.Last,s.Pin,c.Segments+1});if err!=nil{return err}
 store.Set([]byte("cursor/v1"),out);write();return nil
}
// Row re-verifies the whole bounded segment including its bytes and root.
// It proves availability relative to the committed store, not a light client.
func(k Keeper) Row(ctx sdk.Context,row uint64)(Segment,error){
 if _,err:=k.Cursor(ctx);err!=nil{return Segment{},err}
 store:=ctx.KVStore(k.key);key:=store.Get(rowKey(row))
 if key==nil{return Segment{},fmt.Errorf("unverified row")}
 raw:=store.Get(key);if len(raw)==0||len(raw)>2*MaxRange+4096{return Segment{},fmt.Errorf("missing segment bytes")}
 var s Segment;if err:=json.Unmarshal(raw,&s);err!=nil{return Segment{},err}
 m:=s.Manifest;derived,err:=Build(m.First,m.Last,s.Pi,s.Phi,m.Previous,m.SourceSHA256)
 if err!=nil||derived!=m||m.Pin()!=s.Pin||row<m.FirstRow||row>m.LastRow||string(key)!=string(segKey(m.First)){return Segment{},fmt.Errorf("corrupt segment")}
 return s,nil
}
func(k Keeper) Score(ctx sdk.Context,slot uint64)(uint32,error){
 if slot<=1000000{return 0,fmt.Errorf("Genesis uses existing Pyramid keeper")}
 row,pos:=geometry.FromGlobalIndex(slot-1)
 s,err:=k.Row(ctx,row);if err!=nil{return 0,err}
 first:=(row-1)*(row-1)+1;width,_:=geometry.PositionCount(row)
 offset:=first-s.Manifest.First
 result,err:=rarity.AnalyzeCompleteRowV1(row,pos,[]byte(s.Pi[offset:offset+width]),[]byte(s.Phi[offset:offset+width]))
 return result.Score,err
}
