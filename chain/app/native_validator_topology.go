package app

import(
 "bytes"
 "context"
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "net"
 "net/netip"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"

 abci "github.com/cometbft/cometbft/abci/types"
 cmtcfg "github.com/cometbft/cometbft/config"
 "github.com/cometbft/cometbft/p2p"
)

type privateValidatorNode struct{
 recoveryOperator
 IP string `json:"private_ipv4"`
 Port int `json:"p2p_port"`
 Listen string `json:"proposed_p2p_listen"`
 Peers []string `json:"proposed_persistent_peers"`
 RPC string `json:"rpc_listen"`
 GRPC string `json:"grpc_listen"`
 API string `json:"api_listen"`
 PEX bool `json:"pex"`
 DuplicateIP bool `json:"allow_duplicate_ip"`
 PublicRPC bool `json:"public_rpc"`
}
type privateTopologyBody struct{
 Schema string `json:"schema"`
 Network string `json:"chain_id"`
 Manifest string `json:"manifest_sha256"`
 Roster string `json:"roster_sha256"`
 Genesis string `json:"genesis_sha256"`
 Binary string `json:"binary_sha256"`
 Nodes []privateValidatorNode `json:"nodes"`
 Probe bool `json:"network_probe_performed"`
 Firewall bool `json:"firewall_verified"`
 Independent bool `json:"independent_operators_authenticated"`
 Deploy bool `json:"deployment_authorized"`
 Production bool `json:"production_authorized"`
}
type privateTopologyEnvelope struct{
 Body privateTopologyBody `json:"body"`
 Pin string `json:"plan_sha256"`
}
type topologyAck struct{
 Statement map[string]any `json:"statement"`
 Signature string `json:"signature"`
}
var peerIDPattern=regexp.MustCompile("^[a-f0-9]{40}$")
var privateRanges=[]netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"),netip.MustParsePrefix("172.16.0.0/12"),netip.MustParsePrefix("192.168.0.0/16")}

func privateIPv4(s string)bool{
 a,e:=netip.ParseAddr(s)
 if e!=nil||!a.Is4()||a.String()!=s{return false}
 for _,p:=range privateRanges{if p.Contains(a){return true}}
 return false
}
func canonicalTopologyInput(raw []byte,out any)([]byte,error){
 if len(raw)==0||len(raw)>65536{return nil,fmt.Errorf("topology input size")}
 var generic any
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.UseNumber()
 if e:=dec.Decode(&generic);e!=nil{return nil,e}
 canonical,e:=json.Marshal(generic);if e!=nil{return nil,e}
 if !bytes.Equal(canonical,bytes.TrimSpace(raw)){return nil,fmt.Errorf("canonical topology JSON required")}
 typed:=json.NewDecoder(bytes.NewReader(canonical));typed.DisallowUnknownFields()
 if e=typed.Decode(out);e!=nil{return nil,e}
 return canonical,nil
}

// Verify all four review-key acknowledgements against the exact
// enrolled Genesis and local node roster. The two roster digests are
// distinct: operator enrollment is canonical JSON; local roster is bytes.
func verifyPrivateTopology(raw,acksRaw []byte,pin string,b LocalValidatorBinding,local []LocalValidatorIdentity,policy ValidatorRecoveryPolicy)(privateValidatorNode,[]privateValidatorNode,error){
 var zero privateValidatorNode
 fail:=func(s string)(privateValidatorNode,[]privateValidatorNode,error){return zero,nil,fmt.Errorf("private topology: %s",s)}
 var plan privateTopologyEnvelope
 canonical,e:=canonicalTopologyInput(raw,&plan);if e!=nil{return zero,nil,e}
 var envelope map[string]json.RawMessage
 if e=json.Unmarshal(canonical,&envelope);e!=nil{return zero,nil,e}
 v:=plan.Body
 if !localPinPattern.MatchString(pin)||plan.Pin!=pin||reviewSHA(envelope["body"])!=pin||
  v.Schema!="inpinity.testnet.private-topology.v1"||v.Network!=b.Network||v.Genesis!=b.GenesisSHA256||v.Binary!=b.Identity.BinarySHA256||
  v.Manifest!=policy.ManifestSHA256||v.Roster!=policy.OperatorRosterSHA256||v.Probe||v.Firewall||v.Independent||v.Deploy||v.Production||
  len(v.Nodes)!=4||len(local)!=4{return fail("plan identity or scope")}
 ids:=map[string]LocalValidatorIdentity{};consensus:=map[string]bool{}
 for _,row:=range local{ids[strings.ToUpper(row.ValidatorAddress)]=row;consensus[row.ConsensusKey]=true}
 seenIP,seenKey,seenLabel,seenDomain:=map[string]bool{},map[string]bool{},map[string]bool{},map[string]bool{}
 operators:=make([]map[string]any,0,4)
 var self privateValidatorNode
 prev:=""
 for _,n:=range v.Nodes{
  row,ok:=ids[n.Address]
  if !ok||n.Address<=prev||n.NodeID!=row.NodeID||!peerIDPattern.MatchString(n.NodeID)||
   !localPinPattern.MatchString(n.ReviewKey)||consensus[n.ReviewKey]||seenKey[n.ReviewKey]||
   !recoveryLabel.MatchString(n.Label)||!recoveryLabel.MatchString(n.Domain)||seenLabel[n.Label]||seenDomain[n.Domain]||
   !privateIPv4(n.IP)||seenIP[n.IP]||n.Port<1024||n.Port>65535||
   n.Listen!=fmt.Sprintf("tcp://%s:%d",n.IP,n.Port)||n.RPC!="disabled"||n.GRPC!="disabled"||n.API!="disabled"||n.PEX||n.DuplicateIP||n.PublicRPC{return fail("node inventory")}
  seenIP[n.IP]=true;seenKey[n.ReviewKey]=true;seenLabel[n.Label]=true;seenDomain[n.Domain]=true;prev=n.Address
  operators=append(operators,map[string]any{"validator_address":n.Address,"node_id":n.NodeID,"review_key":n.ReviewKey,"operator_label":n.Label,"failure_domain":n.Domain})
  if row==b.Identity{self=n}
 }
 if self.NodeID!=b.Identity.NodeID||self.ReviewKey!=policy.ReviewKey{return fail("local review key or node identity")}
 roster,e:=json.Marshal(map[string]any{"schema":"inpinity.testnet.operator-roster.v1","manifest_sha256":v.Manifest,"chain_id":v.Network,"operators":operators})
 if e!=nil||reviewSHA(roster)!=v.Roster{return fail("operator roster digest")}
 for _,n:=range v.Nodes{
  expected:=[]string{}
  for _,peer:=range v.Nodes{if peer.Address!=n.Address{expected=append(expected,fmt.Sprintf("%s@%s:%d",peer.NodeID,peer.IP,peer.Port))}}
  if len(n.Peers)!=3||strings.Join(n.Peers,",")!=strings.Join(expected,","){return fail("peer list")}
 }
 var acks []topologyAck
 if _,e=canonicalTopologyInput(acksRaw,&acks);e!=nil{return zero,nil,e}
 if len(acks)!=4{return fail("four acknowledgments required")}
 seen:=map[string]bool{}
 for _,ack:=range acks{
  addr,ok:=ack.Statement["validator_address"].(string);if !ok||seen[addr]{return fail("acknowledgment identity")}
  var n privateValidatorNode
  for _,p:=range v.Nodes{if p.Address==addr{n=p;break}}
  if n.Address==""{return fail("unknown acknowledgment")}
  want:=map[string]any{"schema":"inpinity.testnet.private-topology-ack.v1","plan_sha256":pin,"validator_address":addr,"node_id":n.NodeID,"deployment_authorized":false}
  data,e:=json.Marshal(ack.Statement);if e!=nil{return zero,nil,e}
  w,e:=json.Marshal(want);if e!=nil||!bytes.Equal(data,w){return fail("acknowledgment scope")}
  pk,e:=hex.DecodeString(n.ReviewKey);if e!=nil||len(pk)!=32{return fail("review key")}
  sig,e:=hex.DecodeString(ack.Signature);if e!=nil||len(sig)!=64||hex.EncodeToString(sig)!=ack.Signature||!ed25519.Verify(pk,append([]byte("inpinity.testnet.private-topology.v1\x00"),data...),sig){return fail("acknowledgment signature")}
  seen[addr]=true
 }
 return self,v.Nodes,nil
}

func loadTopologyFile(path string)([]byte,error){
 if e:=localCheckPath(path,false);e!=nil{return nil,e}
 return boundedReviewRead(path,65536)
}
type validatorPeerPolicy struct{
 byID map[string]string
 private bool
 pin string
}
func configureValidatorPeers(home string,cfg *cmtcfg.Config,b LocalValidatorBinding,roster []LocalValidatorIdentity,start ValidatorRecoveryStart)(validatorPeerPolicy,error){
 out:=validatorPeerPolicy{byID:map[string]string{},pin:b.RosterSHA256}
 raw,e:=loadTopologyFile(filepath.Join(home,"recovery-policy.json"));if e!=nil{return out,e}
 if !localPinPattern.MatchString(start.PolicyPin)||reviewSHA(raw)!=start.PolicyPin{return out,fmt.Errorf("recovery policy pin")}
 var policy ValidatorRecoveryPolicy
 if e=json.Unmarshal(raw,&policy);e!=nil{return out,e}
 if policy.TopologySHA256==""{
  for _,name:=range []string{"private-topology.json","private-topology-acks.json"}{if _,e=os.Lstat(filepath.Join(home,name));!os.IsNotExist(e){return out,fmt.Errorf("unbound private topology file")}}
  for _,row:=range roster{if row.Slot!=b.Identity.Slot{out.byID[row.NodeID]="127.0.0.1"}}
 }else{
  plan,e:=loadTopologyFile(filepath.Join(home,"private-topology.json"));if e!=nil{return out,e}
  acks,e:=loadTopologyFile(filepath.Join(home,"private-topology-acks.json"));if e!=nil{return out,e}
  self,nodes,e:=verifyPrivateTopology(plan,acks,policy.TopologySHA256,b,roster,policy);if e!=nil{return out,e}
  // Fail before consuming the first-start marker if the intended
  // interface address is absent. Never bind a wildcard/public address.
  addrs,e:=net.InterfaceAddrs();if e!=nil{return out,e}
  found:=false
  for _,addr:=range addrs{if ip,_,e:=net.ParseCIDR(addr.String());e==nil&&ip.String()==self.IP{found=true}}
  if !found{return out,fmt.Errorf("private listen address not assigned to this host")}
  cfg.P2P.ListenAddress=self.Listen
  cfg.P2P.PersistentPeers=strings.Join(self.Peers,",")
  cfg.P2P.AllowDuplicateIP=false
  cfg.P2P.AddrBookStrict=false
  out.private=true;out.pin=policy.TopologySHA256
  for _,n:=range nodes{if n.NodeID!=self.NodeID{out.byID[n.NodeID]=n.IP}}
 }
 cfg.FilterPeers=true
 cfg.P2P.PexReactor=false
 cfg.P2P.Seeds=""
 cfg.P2P.MaxNumInboundPeers=3
 cfg.P2P.MaxNumOutboundPeers=3
 return out,nil
}

// Comet's transport asks for address admission before handshake and
// cryptographic NodeID admission after handshake. These are separate
// allowlists; the exact ID/IP pairing is checked in the peer snapshot.
type validatorFilteredABCI struct{abci.Application;policy validatorPeerPolicy}
func(f validatorFilteredABCI) Query(ctx context.Context,q *abci.RequestQuery)(*abci.ResponseQuery,error){
 if q==nil{return nil,fmt.Errorf("nil ABCI query")}
 if !strings.HasPrefix(q.Path,"/p2p/filter/"){return f.Application.Query(ctx,q)}
 allowed:=false
 if q.Height==0&&!q.Prove&&len(q.Data)==0{
  switch{
  case strings.HasPrefix(q.Path,"/p2p/filter/id/"):
   _,allowed=f.policy.byID[strings.TrimPrefix(q.Path,"/p2p/filter/id/")]
  case strings.HasPrefix(q.Path,"/p2p/filter/addr/"):
   ip,_,e:=net.SplitHostPort(strings.TrimPrefix(q.Path,"/p2p/filter/addr/"))
   if e==nil{for _,want:=range f.policy.byID{if net.ParseIP(ip)!=nil&&net.ParseIP(ip).Equal(net.ParseIP(want)){allowed=true;break}}}
  }
 }
 if !allowed{return &abci.ResponseQuery{Code:1,Log:"validator peer not enrolled"},nil}
 return &abci.ResponseQuery{},nil
}

type ValidatorPeerObservation struct{
 NodeID,RemoteIP string
 Outbound,IdentityAndAddressMatch bool
}
func observeValidatorPeers(sw p2p.Switcher,policy validatorPeerPolicy)[]ValidatorPeerObservation{
 rows:=[]ValidatorPeerObservation{}
 for _,peer:=range sw.Peers().Copy(){
  id:=string(peer.ID())
  ip,_,e:=net.SplitHostPort(peer.RemoteAddr().String())
  want,known:=policy.byID[id]
  match:=e==nil&&known&&net.ParseIP(ip)!=nil&&net.ParseIP(ip).Equal(net.ParseIP(want))
  rows=append(rows,ValidatorPeerObservation{id,ip,peer.IsOutbound(),match})
  if !match{sw.StopPeerForError(peer,fmt.Errorf("validator peer identity/address mismatch"))}
 }
 sort.Slice(rows,func(i,j int)bool{return rows[i].NodeID<rows[j].NodeID})
 return rows
}

// missingValidatorRepairPeers selects only absent configured endpoints that
// match the already verified identity/IP allowlist. The lower NodeID owns
// each repair dial; simultaneous retries from both ends are unnecessary.
// This is a local/private review-profile liveness aid, not new peer admission.
func missingValidatorRepairPeers(local,persistent string,policy validatorPeerPolicy,observed []ValidatorPeerObservation)[]string{
 present:=map[string]bool{}
 for _,p:=range observed{
  if p.IdentityAndAddressMatch{present[p.NodeID]=true}
 }
 targets:=[]string{}
 seen:=map[string]bool{}
 for _,endpoint:=range strings.Split(persistent,","){
  id,address,ok:=strings.Cut(endpoint,"@")
  if !ok||local>=id||present[id]||seen[id]{continue}
  want,known:=policy.byID[id]
  ip,_,e:=net.SplitHostPort(address)
  if !known||e!=nil||net.ParseIP(ip)==nil||!net.ParseIP(ip).Equal(net.ParseIP(want)){continue}
  seen[id]=true
  targets=append(targets,endpoint)
 }
 sort.Strings(targets)
 return targets
}
