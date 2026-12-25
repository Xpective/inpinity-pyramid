package app

import(
 "context"
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "strings"
 "testing"

 abci "github.com/cometbft/cometbft/abci/types"
 "github.com/stretchr/testify/require"
)

func TestValidatorPeerFilter(t *testing.T){
 id:=strings.Repeat("a",40)
 policy:=validatorPeerPolicy{byID:map[string]string{id:"10.20.0.2"},private:true}
 f:=validatorFilteredABCI{abci.NewBaseApplication(),policy}
 for _,path:=range []string{"/p2p/filter/id/"+id,"/p2p/filter/addr/10.20.0.2:52111","/store/bank/key"}{
  res,err:=f.Query(context.Background(),&abci.RequestQuery{Path:path});require.NoError(t,err);require.Zero(t,res.Code,path)
 }
 for _,path:=range []string{"/p2p/filter/id/"+strings.Repeat("b",40),"/p2p/filter/addr/8.8.8.8:27660","/p2p/filter/addr/10.20.0.3:27660","/p2p/filter/addr/10.20.0.2","/p2p/filter/unknown"}{
  res,err:=f.Query(context.Background(),&abci.RequestQuery{Path:path});require.NoError(t,err);require.NotZero(t,res.Code,path)
 }
 res,err:=f.Query(context.Background(),&abci.RequestQuery{Path:"/p2p/filter/id/"+id,Prove:true});require.NoError(t,err);require.NotZero(t,res.Code)
}

func TestSignedPrivateValidatorTopology(t *testing.T){
 canon:=func(x any)[]byte{raw,e:=json.Marshal(x);require.NoError(t,e);return raw}
 gp,bp,mp:=strings.Repeat("a",64),strings.Repeat("b",64),strings.Repeat("c",64)
 network:="inpinity-testnet-review-abcdef123456"
 ids:=[]LocalValidatorIdentity{};operators:=[]map[string]any{};nodes:=[]map[string]any{}
 keys:=map[string]ed25519.PrivateKey{}
 for i:=1;i<=4;i++{
  addr:=strings.Repeat(fmt.Sprint(i),40)
  id:=LocalValidatorIdentity{Schema:"inpinity.local-validator-identity.v1",Slot:i,ConsensusKey:strings.Repeat(fmt.Sprint(i),64),ValidatorAddress:addr,NodeID:strings.Repeat(fmt.Sprint(i+4),40),BinarySHA256:bp}
  ids=append(ids,id)
  pub,priv,e:=ed25519.GenerateKey(nil);require.NoError(t,e);keys[addr]=priv
  op:=map[string]any{"validator_address":addr,"node_id":id.NodeID,"review_key":hex.EncodeToString(pub),"operator_label":fmt.Sprintf("op-%d",i),"failure_domain":fmt.Sprintf("fd-%d",i)}
  operators=append(operators,op)
  node:=map[string]any{};for k,v:=range op{node[k]=v}
  ip:=fmt.Sprintf("10.20.0.%d",i)
  node["private_ipv4"]=ip;node["p2p_port"]=27660;node["proposed_p2p_listen"]="tcp://"+ip+":27660"
  node["rpc_listen"]="disabled";node["grpc_listen"]="disabled";node["api_listen"]="disabled"
  node["pex"]=false;node["allow_duplicate_ip"]=false;node["public_rpc"]=false
  nodes=append(nodes,node)
 }
 for i,n:=range nodes{
  peers:=[]string{};for j,p:=range nodes{if i!=j{peers=append(peers,fmt.Sprintf("%s@%s:27660",p["node_id"],p["private_ipv4"]))}}
  n["proposed_persistent_peers"]=peers
 }
 rp:=reviewSHA(canon(map[string]any{"schema":"inpinity.testnet.operator-roster.v1","manifest_sha256":mp,"chain_id":network,"operators":operators}))
 body:=map[string]any{"schema":"inpinity.testnet.private-topology.v1","chain_id":network,"manifest_sha256":mp,"roster_sha256":rp,
  "genesis_sha256":gp,"binary_sha256":bp,"nodes":nodes,"network_probe_performed":false,"firewall_verified":false,
  "independent_operators_authenticated":false,"deployment_authorized":false,"production_authorized":false}
 bind:=LocalValidatorBinding{Network:network,GenesisSHA256:gp,Identity:ids[0]}
 policy:=ValidatorRecoveryPolicy{ManifestSHA256:mp,OperatorRosterSHA256:rp,ReviewKey:operators[0]["review_key"].(string)}
 build:=func()([]byte,[]byte,string){
  pin:=reviewSHA(canon(body))
  plan:=canon(map[string]any{"body":body,"plan_sha256":pin})
  acks:=[]map[string]any{}
  for _,n:=range nodes{
   s:=map[string]any{"schema":"inpinity.testnet.private-topology-ack.v1","plan_sha256":pin,"validator_address":n["validator_address"],"node_id":n["node_id"],"deployment_authorized":false}
   sig:=ed25519.Sign(keys[n["validator_address"].(string)],append([]byte("inpinity.testnet.private-topology.v1\x00"),canon(s)...))
   acks=append(acks,map[string]any{"statement":s,"signature":hex.EncodeToString(sig)})
  }
  return plan,canon(acks),pin
 }
 plan,acks,pin:=build()
 self,all,e:=verifyPrivateTopology(plan,acks,pin,bind,ids,policy);require.NoError(t,e);require.Len(t,all,4);require.Equal(t,"10.20.0.1",self.IP)
 _,_,e=verifyPrivateTopology(plan,acks,strings.Repeat("0",64),bind,ids,policy);require.Error(t,e)
 var bad []map[string]any;require.NoError(t,json.Unmarshal(acks,&bad));bad[0]["signature"]=strings.Repeat("0",128)
 _,_,e=verifyPrivateTopology(plan,canon(bad),pin,bind,ids,policy);require.Error(t,e)
 _,_,e=verifyPrivateTopology(plan,canon(bad[:3]),pin,bind,ids,policy);require.Error(t,e)
 wrong:=policy;wrong.ReviewKey=strings.Repeat("e",64)
 _,_,e=verifyPrivateTopology(plan,acks,pin,bind,ids,wrong);require.Error(t,e)
 nodes[0]["private_ipv4"]="8.8.8.8";nodes[0]["proposed_p2p_listen"]="tcp://8.8.8.8:27660"
 plan,acks,pin=build()
 _,_,e=verifyPrivateTopology(plan,acks,pin,bind,ids,policy);require.Error(t,e)
}

func TestMissingValidatorRepairPeers(t *testing.T){
 a,b,c,d:=strings.Repeat("a",40),strings.Repeat("b",40),strings.Repeat("c",40),strings.Repeat("d",40)
 policy:=validatorPeerPolicy{byID:map[string]string{b:"10.20.0.2",c:"10.20.0.3",d:"10.20.0.4"}}
 p:=func(id,ip string)string{return id+"@"+ip+":27660"}
 peers:=strings.Join([]string{p(d,"10.20.0.4"),p(b,"10.20.0.2"),p(c,"10.20.0.3"),p(d,"10.20.0.4"),p(c,"8.8.8.8"),p(strings.Repeat("e",40),"10.20.0.5"),"bad"},",")
 observed:=[]ValidatorPeerObservation{{NodeID:b,RemoteIP:"10.20.0.2",IdentityAndAddressMatch:true},{NodeID:c,RemoteIP:"8.8.8.8",IdentityAndAddressMatch:false}}
 require.Equal(t,[]string{p(c,"10.20.0.3"),p(d,"10.20.0.4")},missingValidatorRepairPeers(a,peers,policy,observed))
 require.Empty(t,missingValidatorRepairPeers(d,peers,policy,nil))
 require.Empty(t,missingValidatorRepairPeers(a,p(c,"8.8.8.8"),policy,nil))
 require.Empty(t,missingValidatorRepairPeers(a,p(a,"10.20.0.1"),policy,nil))
}
