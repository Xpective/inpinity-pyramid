package main

import (
 "bytes"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "strconv"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/stateproof"
)

type policyEvidence struct{
 Entries []adjacentEntry `json:"entries"`
 Head json.RawMessage `json:"head"`
 Current json.RawMessage `json:"current"`
 Previous json.RawMessage `json:"previous"`
}

// Same explicit anchor/time/height contract as the private head verifier.
// Principal is the independently configured lowercase hex SDK address.
func runPolicyHead(in io.Reader,out io.Writer,args []string)error{
 if len(args)!=7||!knowledgeHash(args[0])||!knowledgeHash(args[2]){return fmt.Errorf("policy identity")}
 id:=authority.Identity{ChainID:args[1],GenesisRoot:args[2],Principal:args[3]}
 if _,err:=authority.Initial(id,1);err!=nil{return err}
 seconds,err:=strconv.ParseInt(args[5],10,64)
 if err!=nil||seconds<=0||seconds>14*86400||strconv.FormatInt(seconds,10)!=args[5]{return fmt.Errorf("trusting period")}
 height,err:=strconv.ParseInt(args[6],10,64)
 if err!=nil||height<=1||strconv.FormatInt(height,10)!=args[6]{return fmt.Errorf("observation height")}
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("policy observation budget")}
 var e policyEvidence
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if err=d.Decode(&e);err!=nil{return err}
 var extra any
 if err=d.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing evidence")}
 if len(e.Head)==0||len(e.Current)==0||len(e.Previous)==0{return fmt.Errorf("explicit proof fields required")}
 linked,err:=verifyAdjacent(adjacentEvidence{Network:args[1],AsOf:args[4],TrustingSeconds:seconds,Entries:e.Entries},args[0])
 if err!=nil{return err}
 if linked.LastHeight!=height{return fmt.Errorf("observation height mismatch")}
 root,err:=hex.DecodeString(linked.AppHashBeforeLast);if err!=nil{return err}
 var head,current,prev stateproof.Evidence
 if err=cmtjson.Unmarshal(e.Head,&head);err!=nil{return err}
 empty:=bytes.Equal(bytes.TrimSpace(e.Current),[]byte("null"))
 prevNull:=bytes.Equal(bytes.TrimSpace(e.Previous),[]byte("null"))
 var selected any
 if empty{
  if !prevNull{return fmt.Errorf("unexpected empty-policy predecessor")}
  if err=stateproof.VerifyPolicyEmpty(root,uint64(height-1),head);err!=nil{return err}
 }else{
  if err=cmtjson.Unmarshal(e.Current,&current);err!=nil{return err}
  var previous *stateproof.Evidence
  if !prevNull{
   if err=cmtjson.Unmarshal(e.Previous,&prev);err!=nil{return err}
   previous=&prev
  }
  r,e2:=stateproof.VerifyPolicyHead(root,uint64(height-1),id,head,current,previous)
  if e2!=nil{return e2};selected=r
 }
 return json.NewEncoder(out).Encode(map[string]any{
  "schema":"inpinity.ai.policy-head-observation.study.v1",
  "network":id.ChainID,"expected_genesis_root":id.GenesisRoot,"principal_hex":id.Principal,
  "anchor":args[0],"verified_through_height":args[6],"state_height":strconv.FormatInt(height-1,10),
  "last_block":linked.LastBlock,"app_hash":linked.AppHashBeforeLast,"record":selected,
  "header_lineage_verified_relative_to_anchor":true,"policy_head_verified_relative_to_anchor":!empty,
  "policy_namespace_empty_verified_relative_to_anchor":empty,"latest_policy_transition_verified":!empty,
  "full_policy_history_verified":false,"independent_anchor_authenticated":false,
  "latest_network_tip_verified":false,"execution_authorized":false,"production_authorized":false,
 })
}
