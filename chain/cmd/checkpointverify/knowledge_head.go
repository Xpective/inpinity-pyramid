package main

import(
 "bytes"
 "encoding/json"
 "encoding/hex"
 "fmt"
 "io"
 "strconv"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/stateproof"
)

type knowledgeHeadEvidence struct{
 Entries []adjacentEntry `json:"entries"`
 Head json.RawMessage `json:"head"`
 Record json.RawMessage `json:"record"`
 Witness json.RawMessage `json:"witness"`
}

// A retained starting hash, explicit verification time and final height
// are mandatory. Never use a height/hash advertised by the evidence as trust.
func runKnowledgeHead(in io.Reader,out io.Writer,args []string)error{
 if len(args)!=7||!knowledgeHash(args[0])||!knowledgeHash(args[2])||args[3]==""{return fmt.Errorf("knowledge head identity")}
 seconds,err:=strconv.ParseInt(args[5],10,64)
 if err!=nil||seconds<=0||seconds>14*86400||strconv.FormatInt(seconds,10)!=args[5]{return fmt.Errorf("trusting period")}
 height,err:=strconv.ParseInt(args[6],10,64)
 if err!=nil||height<=1||strconv.FormatInt(height,10)!=args[6]{return fmt.Errorf("expected observation height")}
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("knowledge observation budget")}
 var e knowledgeHeadEvidence
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if err=d.Decode(&e);err!=nil{return err}
 var extra any
 if err=d.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing evidence")}
 linked,err:=verifyAdjacent(adjacentEvidence{Network:args[1],AsOf:args[4],TrustingSeconds:seconds,Entries:e.Entries},args[0])
 if err!=nil{return err}
 if linked.LastHeight!=height{return fmt.Errorf("observation height mismatch")}
 var head,record stateproof.Evidence
 if err=cmtjson.Unmarshal(e.Head,&head);err!=nil{return err}
 root,err:=hex.DecodeString(linked.AppHashBeforeLast);if err!=nil{return err}
 empty:=bytes.Equal(bytes.TrimSpace(e.Record),[]byte("null"))&&bytes.Equal(bytes.TrimSpace(e.Witness),[]byte("null"))
 var selected any
 if empty{
  if err=stateproof.VerifyEmpty(root,uint64(height-1),head);err!=nil{return err}
 }else{
  if err=cmtjson.Unmarshal(e.Record,&record);err!=nil{return err}
  r,e2:=stateproof.VerifyHead(root,uint64(height-1),args[1],args[2],args[3],head,record,e.Witness)
  if e2!=nil{return e2}
  selected=r
 }
 return json.NewEncoder(out).Encode(map[string]any{
  "schema":"inpinity.knowledge-head-observation.study.v1",
  "network":args[1],"expected_genesis_root":args[2],"authority":args[3],
  "anchor":args[0],"verified_through_height":strconv.FormatInt(height,10),
  "state_height":strconv.FormatInt(height-1,10),"last_block":linked.LastBlock,
  "app_hash":linked.AppHashBeforeLast,"record":selected,
  "header_lineage_verified_relative_to_anchor":true,"nonempty_head_verified_relative_to_anchor":!empty,
  "checkpoint_prefix_empty_verified_relative_to_anchor":empty,
  "independent_anchor_authenticated":false,"genesis_state_proof_verified":false,
  "latest_network_tip_verified":false,"empty_head_verified":empty,
  "semantic_replay_verified":false,"active_knowledge":false,
 })
}
