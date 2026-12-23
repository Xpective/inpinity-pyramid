"""Read-only private testnet installation profile and optional TCP preflight.

Rebuild the signed topology from the enrolled candidate, compare supplied
public artifacts and selected TOML settings. Never writes configs, installs
software, opens listeners, reads signer keys or starts validators. TCP
reachability is not authenticated CometBFT connectivity or firewall proof.
"""
import argparse,json,socket,tomllib
from pathlib import Path
from block_evidence import digest,require
import native_genesis_candidate as candidate
import testnet_private_topology as topology

def profile(plan,pin,acks,addr):
    review=topology.verify(plan,pin,acks)
    b=plan["body"]
    require(b["schema"]=="inpinity.testnet.private-topology.v1" and b["deployment_authorized"] is False
            and b["production_authorized"] is False and review["review_signatures_verified"]==4,"private topology scope")
    selected=[n for n in b["nodes"] if n["validator_address"]==addr]
    require(len(selected)==1,"selected validator")
    n=selected[0]
    peers=[{"node_id":p["node_id"],"ip":p["private_ipv4"],"port":p["p2p_port"]} for p in b["nodes"] if p!=n]
    require(len(peers)==3,"peer inventory")
    # Selected settings only, deliberately not a full executable config.
    cfg={"rpc":{"laddr":"","grpc_laddr":"","pprof_laddr":"","unsafe":False},
         "p2p":{"laddr":n["proposed_p2p_listen"],"external_address":"","seeds":"",
                "persistent_peers":",".join(n["proposed_persistent_peers"]),"pex":False,"allow_duplicate_ip":False},
         "instrumentation":{"prometheus":False},"statesync":{"enable":False}}
    app={"api":{"enable":False,"swagger":False,"enabled-unsafe-cors":False},"grpc":{"enable":False}}
    body={"schema":"inpinity.testnet.private-installation-profile.v1","topology_sha256":pin,
          "manifest_sha256":b["manifest_sha256"],"chain_id":b["chain_id"],"genesis_sha256":b["genesis_sha256"],
          "binary_sha256":b["binary_sha256"],"validator_address":addr,"node_id":n["node_id"],
          "local_private_ipv4":n["private_ipv4"],"peers":peers,"expected_config":cfg,"expected_app":app,
          "required_external_recovery_policy":True,"private_runtime_available_in_source":True,"supplied_binary_runtime_verified":False,
          "installation_authorized":False,"production_authorized":False}
    return {"body":body,"profile_sha256":digest(body)}

def selected_settings(actual,expected):
    require(type(actual) is dict,"configuration object required")
    for section,fields in expected.items():
        require(type(actual.get(section)) is dict,"missing configuration section: "+section)
        for k,v in fields.items():
            a=actual[section].get(k)
            require(type(a) is type(v) and a==v,"configuration mismatch: "+section+"."+k)

def tcp(local,peer,timeout):
    try:
        with socket.create_connection((peer["ip"],peer["port"]),timeout=timeout,source_address=(local,0)):
            return True
    except OSError:
        return False

def preflight(p,pin,genesis,binary,config,app,probe=False,confirm=False,connect=tcp):
    b=p["body"]
    require(candidate.pin(pin) and pin==p["profile_sha256"]==digest(b),"installation profile pin")
    require(b["schema"]=="inpinity.testnet.private-installation-profile.v1" and b["installation_authorized"] is False and b["production_authorized"] is False
            and b["private_runtime_available_in_source"] is True and b["supplied_binary_runtime_verified"] is False,"profile scope")
    require(type(probe) is bool and type(confirm) is bool and probe==confirm,"TCP probe requires explicit confirmation")
    require(candidate.sha(candidate.read(genesis,64*1024*1024))==b["genesis_sha256"],"Genesis bytes mismatch")
    require(not binary.is_symlink() and candidate.binary_hash(binary)[0]==b["binary_sha256"],"binary bytes mismatch")
    cr=candidate.read(config,1024*1024);ar=candidate.read(app,1024*1024)
    selected_settings(tomllib.loads(cr.decode("utf-8")),b["expected_config"])
    selected_settings(tomllib.loads(ar.decode("utf-8")),b["expected_app"])
    # Defend the optional connector even when called with a forged
    # standalone profile. CLI always rebuilds it from signed enrollment.
    import ipaddress
    def private(x):
        a=ipaddress.IPv4Address(x)
        return str(a)==x and any(a in net for net in topology.PRIVATE)
    require(private(b["local_private_ipv4"]) and len(b["peers"])==3,"private peer scope")
    seen=set()
    for peer in b["peers"]:
        require(set(peer)=={"node_id","ip","port"} and private(peer["ip"]) and peer["ip"]!=b["local_private_ipv4"]
                and peer["ip"] not in seen and type(peer["port"]) is int and 1024<=peer["port"]<=65535,"private peer endpoint")
        seen.add(peer["ip"])
    observations=[]
    if probe:
        for peer in b["peers"]:
            reached=connect(b["local_private_ipv4"],peer,2.0)
            require(type(reached) is bool,"TCP result type")
            observations.append({**peer,"tcp_connected":reached})
    body={"schema":"inpinity.testnet.private-preflight.v1","profile_sha256":pin,
          "genesis_sha256":b["genesis_sha256"],"binary_sha256":b["binary_sha256"],
          "config_bytes_sha256":candidate.sha(cr),"app_bytes_sha256":candidate.sha(ar),
          "selected_config_matches":True,"tcp_probe_performed":probe,"tcp_observations":observations,
          "all_three_tcp_connected":len(observations)==3 and all(x["tcp_connected"] for x in observations),
          "peer_identity_authenticated":False,"firewall_verified":False,"running_config_verified":False,
          "independent_operators_authenticated":False,"deployment_authorized":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("manifest","roster","attestations","hosts","acks"):p.add_argument("--"+n,type=Path,required=True)
    for n in ("manifest-pin","roster-pin","topology-pin","validator-address"):p.add_argument("--"+n,required=True)
    for n in ("genesis","binary","config","app"):p.add_argument("--"+n,type=Path)
    p.add_argument("--profile-pin");p.add_argument("--probe",action="store_true");p.add_argument("--confirm",action="store_true")
    a=p.parse_args()
    def load(f):return json.loads(candidate.read(f,4*1024*1024),object_pairs_hook=candidate.release.unique)
    plan=topology.build(load(a.manifest),a.manifest_pin,load(a.roster),a.roster_pin,load(a.attestations),load(a.hosts))
    out=profile(plan,a.topology_pin,load(a.acks),a.validator_address)
    files=(a.genesis,a.binary,a.config,a.app)
    if any(x is not None for x in files):
        require(all(x is not None for x in files),"all four preflight files required")
        out=preflight(out,a.profile_pin,*files,a.probe,a.confirm)
    else:require(a.profile_pin is None and not a.probe and not a.confirm,"profile generation is offline")
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
