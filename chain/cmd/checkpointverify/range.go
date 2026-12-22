package main
import(
 "encoding/json"
 "fmt"
 "io"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rangestore"
)
type rangeEvidence struct{
 Network string
 StateHeight int64
 Slot uint64
 Store string
 FollowingCommit json.RawMessage
 FollowingValidators []json.RawMessage
 Index,Segment json.RawMessage
}
func runRange(in io.Reader,out io.Writer,expected string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("range evidence too large")}
 var e rangeEvidence
 if err=json.Unmarshal(raw,&e);err!=nil{return err}
 h,_,_,err:=verifySigned(e.Network,e.FollowingCommit,e.FollowingValidators)
 if err!=nil{return err}
 if e.StateHeight<1||h.Height-1!=e.StateHeight||hx(h.Hash())!=expected{return fmt.Errorf("trusted successor block mismatch")}
 var i,v rangestore.StateValue
 if err=cmtjson.Unmarshal(e.Index,&i);err!=nil{return err}
 if err=cmtjson.Unmarshal(e.Segment,&v);err!=nil{return err}
 result,err:=rangestore.VerifyStateRange(h.AppHash,e.Store,e.Slot,i,v)
 if err!=nil{return err}
 return json.NewEncoder(out).Encode(map[string]any{"schema":"inpinity.range-state-proof.study.v1",
 "network":e.Network,"state_height":e.StateHeight,"following_block":expected,"app_hash":hx(h.AppHash),
 "result":result,"state_and_score_verified_relative_to_anchor":true,"independent_anchor_authenticated":false,"economic_rights":false})
}
