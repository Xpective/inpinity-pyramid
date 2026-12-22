package main

import(
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "strconv"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/stateproof"
)

type privateStateEvidence struct{
 Following adjacentEntry `json:"following"`
 State json.RawMessage `json:"state"`
}

// Verifies the state after the actual inclusion height H against the
// signed successor H+1. The expected successor hash is external trust,
// not an anchor acquired from the submitted evidence.
func runPrivateState(in io.Reader,out io.Writer,args []string)error{
 if len(args)!=8{return fmt.Errorf("knowledge state arguments")}
 successor:=args[0]
 if !knowledgeHash(successor){return fmt.Errorf("invalid successor pin")}
 w,err:=strconv.ParseUint(args[6],10,64)
 if err!=nil||strconv.FormatUint(w,10)!=args[6]{return fmt.Errorf("invalid window")}
 h,err:=strconv.ParseUint(args[7],10,64)
 if err!=nil||strconv.FormatUint(h,10)!=args[7]||h==0||h>=uint64(1<<63-1){return fmt.Errorf("invalid inclusion height")}
 id:=stateproof.PrivateIdentity{Network:args[1],GenesisRoot:args[2],Authority:args[3],CommitmentSHA256:args[4],RecordSHA256:args[5],WindowEnd:w,IncludedHeight:h}
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("knowledge state evidence budget")}
 var e privateStateEvidence
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if err=d.Decode(&e);err!=nil{return err}
 var extra any
 if err=d.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing evidence")}
 next,power,total,err:=verifySigned(id.Network,e.Following.Commit,e.Following.Validators)
 if err!=nil{return err}
 if next.Height!=int64(h)+1||hx(next.Hash())!=successor{return fmt.Errorf("trusted inclusion successor mismatch")}
 var state stateproof.Evidence
 if err=cmtjson.Unmarshal(e.State,&state);err!=nil{return err}
 record,err:=stateproof.VerifyPrivateRecord(next.AppHash,h,id,state)
 if err!=nil{return err}
 return json.NewEncoder(out).Encode(map[string]any{
  "schema":"inpinity.private-genome-state-proof.study.v1","record":record,
  "state_height":h,"following_height":next.Height,"following_block":successor,
  "app_hash":hx(next.AppHash),"signed_power":power,"total_power":total,
  "private_record_verified_relative_to_anchor":true,"private_opening_verified":false,"backup_availability_verified":false,
  "independent_anchor_authenticated":false,"genesis_state_proof_verified":false,
  "first_appearance_verified":false,"transaction_inclusion_verified":false,
  "semantic_replay_verified":false,"knowledge_existed_at_window_verified":false,
  "active_knowledge":false,"full_ai_state":false,
 })
}
