// Offline fixed-single-validator fixture proof verification. No node, keys,
// RPC, signing, or production trust establishment. Pins are caller inputs.
package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"

 "github.com/cometbft/cometbft/crypto/ed25519"
 cmt "github.com/cometbft/cometbft/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 commitment "github.com/cosmos/ibc-go/v11/modules/core/23-commitment/types"
 host "github.com/cosmos/ibc-go/v11/modules/core/24-host"
)

const reportLimit=16*1024*1024
const source="inpinity-native-release-review"
const destination="inpinity-ibc-review-destination-1"

type anchorEntry struct {
 Network string `json:"network"`
 Genesis string `json:"genesis_sha256"`
 PubKey string `json:"validator_pubkey_hex"`
 SetHash string `json:"validator_set_hash"`
}
type anchorDoc struct{
 Schema string `json:"schema"`
 Networks []anchorEntry `json:"networks"`
}
type receipt struct{
 Network,Transition,TxSHA256,FollowingBlockHash string
 Height int64
}
type packet struct{
 Source string `json:"source"`
 Sequence uint64 `json:"sequence"`
 DataHash string `json:"data_sha256"`
 Revision uint64 `json:"timeout_revision"`
 Height uint64 `json:"timeout_height"`
 Timestamp uint64 `json:"timeout_timestamp_ns"`
 Commitment string `json:"commitment"`
}
type proof struct{
 Network string `json:"network"`
 Height int64 `json:"height"`
 AppHash string `json:"app_hash"`
 Following string `json:"following_block_hash"`
 Timestamp int64 `json:"timestamp_ns"`
 Key string `json:"key_hex"`
 Value string `json:"value_hex"`
 Proof []byte `json:"proof"`
 Signed cmt.SignedHeader `json:"signed_header"`
}
type artifact struct{
 Action string `json:"action"`
 Receipt receipt `json:"receipt"`
 Packet packet `json:"packet"`
 Data string `json:"data_hex"`
 Ack string `json:"ack_hex"`
 Proofs []proof `json:"proofs"`
}
type report struct{
 Schema string `json:"schema"`
 Genesis []string `json:"genesis_sha256"`
 Separate bool `json:"separate_os_processes"`
 Complete bool `json:"packet_relay_completed"`
 Authorized *bool `json:"production_authorized"`
 External *bool `json:"external_relayer"`
 Public *bool `json:"public_rpc_enabled"`
 Handshake struct{
  ChannelA,ChannelB string
  Transfers struct{
   Receipts []receipt
   JournalArtifacts [][]byte
  }
 } `json:"handshake"`
}
type expectedProof struct{ network string; key,value []byte }

func hash(raw []byte)string{h:=sha256.Sum256(raw);return hex.EncodeToString(h[:])}
func unhex(v string,n int)([]byte,error){
 if len(v)>2*n{return nil,fmt.Errorf("hex length")}
 b,e:=hex.DecodeString(v)
 if e!=nil||hex.EncodeToString(b)!=v{return nil,fmt.Errorf("invalid canonical hex")}
 return b,nil
}
func pin(v string)bool{b,e:=unhex(v,32);return e==nil&&len(b)==32}
func readPinned(path,expected string,limit int64)([]byte,error){
 if !pin(expected){return nil,fmt.Errorf("invalid expected pin")}
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
 info,e:=f.Stat();if e!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("regular input required")}
 raw,e:=io.ReadAll(io.LimitReader(f,limit+1))
 if e!=nil||int64(len(raw))>limit||hash(raw)!=expected{return nil,fmt.Errorf("input size or pin mismatch")}
 return raw,nil
}
func anchors(raw []byte)(anchorDoc,map[string]*cmt.ValidatorSet,error){
 var a anchorDoc
 sets:=map[string]*cmt.ValidatorSet{}
 if e:=json.Unmarshal(raw,&a);e!=nil{return a,nil,e}
 if a.Schema!="inpinity.relay-fixture-anchor.v1"||len(a.Networks)!=2{return a,nil,fmt.Errorf("anchor schema/count")}
 for i,x:=range a.Networks{
  if x.Network!=[]string{source,destination}[i]||!pin(x.Genesis)||!pin(x.SetHash){return a,nil,fmt.Errorf("anchor identity")}
  pub,e:=unhex(x.PubKey,ed25519.PubKeySize)
  if e!=nil||len(pub)!=ed25519.PubKeySize||bytes.Equal(pub,make([]byte,ed25519.PubKeySize)){return a,nil,fmt.Errorf("anchor public key")}
  set:=cmt.NewValidatorSet([]*cmt.Validator{cmt.NewValidator(ed25519.PubKey(pub),1)})
  if hex.EncodeToString(set.Hash())!=x.SetHash{return a,nil,fmt.Errorf("anchor validator hash mismatch")}
  sets[x.Network]=set
 }
 if a.Networks[0].Genesis==a.Networks[1].Genesis||a.Networks[0].PubKey==a.Networks[1].PubKey{return a,nil,fmt.Errorf("distinct fixture anchors required")}
 return a,sets,nil
}
func checkProof(p proof,w expectedProof,sets map[string]*cmt.ValidatorSet,seen map[string]string)error{
 set:=sets[w.network];sh:=p.Signed
 if set==nil||p.Network!=w.network||p.Height<2||p.Height>=1<<63-1||sh.Header==nil||sh.Commit==nil{return fmt.Errorf("proof identity")}
 if e:=sh.ValidateBasic(w.network);e!=nil{return e}
 if sh.Height!=p.Height+1||len(sh.AppHash)!=32||hex.EncodeToString(sh.AppHash)!=p.AppHash||
  hex.EncodeToString(sh.Hash())!=p.Following||!bytes.Equal(sh.Hash(),sh.Commit.BlockID.Hash)||
  sh.Time.UnixNano()!=p.Timestamp||p.Timestamp<=0||
  !bytes.Equal(set.Hash(),sh.ValidatorsHash)||!bytes.Equal(set.Hash(),sh.NextValidatorsHash){return fmt.Errorf("signed header binding")}
 if e:=set.VerifyCommit(w.network,sh.Commit.BlockID,sh.Height,sh.Commit);e!=nil{return e}
 id:=fmt.Sprintf("%s/%d",w.network,sh.Height)
 if previous,ok:=seen[id];ok&&previous!=p.Following{return fmt.Errorf("conflicting signed headers")}
 seen[id]=p.Following
 if p.Key!=hex.EncodeToString(w.key)||p.Value!=hex.EncodeToString(w.value)||len(p.Proof)==0||len(p.Proof)>1024*1024{return fmt.Errorf("proof key/value mismatch")}
 var merkle commitment.MerkleProof
 if e:=merkle.Unmarshal(p.Proof);e!=nil{return e}
 if len(merkle.Proofs)!=2{return fmt.Errorf("proof depth")}
 root:=commitment.NewMerkleRoot(sh.AppHash)
 path:=commitment.NewMerklePath([]byte("ibc"),w.key)
 if len(w.value)==0{return merkle.VerifyNonMembership(commitment.GetSDKSpecs(),root,path)}
 return merkle.VerifyMembership(commitment.GetSDKSpecs(),root,path,w.value)
}
func expected(a artifact)([]expectedProof,error){
 p:=a.Packet
 src,dst:=source,destination
 if p.Source=="b"{src,dst=dst,src}else if p.Source!="a"{return nil,fmt.Errorf("packet source")}
 if p.Sequence==0||p.Revision!=clienttypes.ParseChainID(dst)||p.Height==0{return nil,fmt.Errorf("fixture packet timeout")}
 data,e:=unhex(a.Data,4096);if e!=nil||len(data)==0||hash(data)!=p.DataHash{return nil,fmt.Errorf("packet data")}
 ack,e:=unhex(a.Ack,4096);if e!=nil{return nil,e}
 raw:=make([]byte,24)
 binary.BigEndian.PutUint64(raw,p.Timestamp);binary.BigEndian.PutUint64(raw[8:],p.Revision);binary.BigEndian.PutUint64(raw[16:],p.Height)
 dh:=sha256.Sum256(data);ch:=sha256.Sum256(append(raw,dh[:]...))
 if hex.EncodeToString(ch[:])!=p.Commitment{return nil,fmt.Errorf("packet commitment")}
 ah:=sha256.Sum256(ack)
 ck:=host.PacketCommitmentKey("transfer","channel-0",p.Sequence)
 rk:=host.PacketReceiptKey("transfer","channel-0",p.Sequence)
 ak:=host.PacketAcknowledgementKey("transfer","channel-0",p.Sequence)
 switch a.Action{
 case "send":
  if len(ack)==0{return []expectedProof{{src,ck,ch[:]}},nil}
 case "receive_success","receive_error":
  if len(ack)>0{return []expectedProof{{dst,rk,[]byte{1}},{dst,ak,ah[:]}},nil}
 case "ack_success","ack_error":
  if len(ack)>0{return []expectedProof{{src,ck,nil},{dst,ak,ah[:]}},nil}
 case "timeout":
  if len(ack)==0&&len(a.Proofs)==2&&a.Proofs[1].Height>=1&&
   (uint64(a.Proofs[1].Height)+1>=p.Height||(p.Timestamp>0&&a.Proofs[1].Timestamp>0&&uint64(a.Proofs[1].Timestamp)>=p.Timestamp)){
   return []expectedProof{{src,ck,nil},{dst,rk,nil}},nil
  }
 }
 return nil,fmt.Errorf("invalid observation or timeout")
}
func verify(raw,anchorRaw []byte)(map[string]any,error){
 a,sets,e:=anchors(anchorRaw);if e!=nil{return nil,e}
 var r report
 if e=json.Unmarshal(raw,&r);e!=nil{return nil,e}
 if r.Schema!="inpinity.native-ibc-process-review.v1"||!r.Separate||!r.Complete||
  r.Authorized==nil||*r.Authorized||r.External==nil||*r.External||r.Public==nil||*r.Public||
  len(r.Genesis)!=2||r.Genesis[0]!=a.Networks[0].Genesis||r.Genesis[1]!=a.Networks[1].Genesis||
  r.Handshake.ChannelA!="channel-0"||r.Handshake.ChannelB!="channel-0"{return nil,fmt.Errorf("report scope")}
 t:=r.Handshake.Transfers
 if len(t.Receipts)!=19||len(t.JournalArtifacts)!=19{return nil,fmt.Errorf("artifact count")}
 seen:=map[string]string{};txs:=map[string]bool{}
 members,absences:=0,0
 transitions:=map[string]string{"packet_send":"send","packet_recv":"receive_success","packet_ack":"ack_success",
  "timeout_send":"send","timeout_refund":"timeout","error_ack_send":"send","error_ack_recv":"receive_error","error_ack_refund":"ack_error"}
 for i,raw:=range t.JournalArtifacts{
  var item artifact
  if len(raw)==0||len(raw)>512*1024{return nil,fmt.Errorf("artifact size")}
  if e=json.Unmarshal(raw,&item);e!=nil{return nil,e}
  if item.Receipt!=t.Receipts[i]||!pin(item.Receipt.TxSHA256)||txs[item.Receipt.TxSHA256]||
   transitions[item.Receipt.Transition]!=item.Action{return nil,fmt.Errorf("receipt binding")}
  txs[item.Receipt.TxSHA256]=true
  want,e:=expected(item);if e!=nil{return nil,e}
  if len(want)!=len(item.Proofs)||item.Receipt.Network!=want[0].network||
   item.Receipt.Height!=item.Proofs[0].Height||item.Receipt.FollowingBlockHash!=item.Proofs[0].Following{return nil,fmt.Errorf("receipt anchor")}
  for k,p:=range item.Proofs{
   if e=checkProof(p,want[k],sets,seen);e!=nil{return nil,fmt.Errorf("artifact %d proof %d: %w",i,k,e)}
   if len(want[k].value)==0{absences++}else{members++}
  }
 }
 if members!=22||absences!=9{return nil,fmt.Errorf("proof totals %d/%d",members,absences)}
 return map[string]any{"schema":"inpinity.relay-proof-review.v1","report_sha256":hash(raw),"anchor_sha256":hash(anchorRaw),
  "observations":19,"memberships_verified":members,"nonmemberships_verified":absences,"distinct_signed_headers":len(seen),
  "fixture_signatures_verified":true,"independent_chain_trust":false,"transaction_inclusion_verified":false,
  "production_authorized":false,"broadcast_enabled":false},nil
}
func run(args []string,out io.Writer)error{
 if len(args)!=4{return fmt.Errorf("usage: relayverify REPORT REPORT_SHA256 ANCHOR ANCHOR_SHA256")}
 report,e:=readPinned(args[0],args[1],reportLimit);if e!=nil{return e}
 anchor,e:=readPinned(args[2],args[3],8192);if e!=nil{return e}
 result,e:=verify(report,anchor);if e!=nil{return e}
 return json.NewEncoder(out).Encode(result)
}
func main(){if e:=run(os.Args[1:],os.Stdout);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
