"""Offline private-network topology review; no listening sockets or deployment."""
import argparse,ipaddress,json,re
from pathlib import Path
from block_evidence import digest,require
import native_genesis_candidate as candidate
import testnet_operator_review as operator
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from cryptography.exceptions import InvalidSignature

DOMAIN=b"inpinity.testnet.private-topology.v1\x00"
PRIVATE=tuple(ipaddress.ip_network(x) for x in ("10.0.0.0/8","172.16.0.0/12","192.168.0.0/16"))

def build(manifest,mp,rows,rp,attestations,hosts):
    b=candidate.validate_manifest(manifest,mp)
    reg=operator.roster(manifest,mp,rows)
    review=operator.verify(manifest,mp,rows,rp,attestations)
    require(re.fullmatch(r"inpinity-testnet-review-[a-f0-9]{12}",b["chain_id"]) and all(v["power"]=="1" for v in b["validators"])
            and review["body"]["all_single_outages_retain_quorum"],"fixed equal-power private review network")
    require(type(hosts) is list and len(hosts)==4,"four declared hosts")
    lookup={x["validator_address"]:x for x in reg["operators"]};seen=set();ips=set();entries=[]
    for h in hosts:
        require(type(h) is dict and set(h)=={"validator_address","private_ipv4","p2p_port"} and h["validator_address"] in lookup and h["validator_address"] not in seen,"host inventory")
        ip=ipaddress.IPv4Address(h["private_ipv4"])
        require(str(ip)==h["private_ipv4"] and any(ip in n for n in PRIVATE) and ip not in ips
                and type(h["p2p_port"]) is int and 1024<=h["p2p_port"]<=65535,"private endpoint")
        seen.add(h["validator_address"]);ips.add(ip)
        entries.append({**lookup[h["validator_address"]],**h})
    entries.sort(key=lambda h:h["validator_address"])
    nodes=[]
    for h in entries:
        peers=[f'{p["node_id"]}@{p["private_ipv4"]}:{p["p2p_port"]}' for p in entries if p!=h]
        nodes.append({**h,"proposed_p2p_listen":f'tcp://{h["private_ipv4"]}:{h["p2p_port"]}',
                      "proposed_persistent_peers":peers,"rpc_listen":"disabled","grpc_listen":"disabled",
                      "api_listen":"disabled","pex":False,"allow_duplicate_ip":False,"public_rpc":False})
    body={"schema":"inpinity.testnet.private-topology.v1","chain_id":b["chain_id"],"manifest_sha256":mp,"roster_sha256":rp,
          "genesis_sha256":b["genesis_sha256"],"binary_sha256":b["binary_sha256"],"nodes":nodes,
          "network_probe_performed":False,"firewall_verified":False,"independent_operators_authenticated":False,
          "deployment_authorized":False,"production_authorized":False}
    return {"body":body,"plan_sha256":digest(body)}

def statement(plan,node):
    return {"schema":"inpinity.testnet.private-topology-ack.v1","plan_sha256":plan["plan_sha256"],
            "validator_address":node["validator_address"],"node_id":node["node_id"],"deployment_authorized":False}

def verify(plan,pin,acks):
    b=plan["body"]
    require(candidate.pin(pin) and pin==plan["plan_sha256"]==digest(b),"topology plan pin")
    require(type(acks) is list and len(acks)==4,"four topology acknowledgments")
    by={x["validator_address"]:x for x in b["nodes"]};seen=set()
    for a in acks:
        require(set(a)=={"statement","signature"},"topology acknowledgement")
        addr=a["statement"]["validator_address"]
        require(addr in by and addr not in seen and a["statement"]==statement(plan,by[addr]),"topology acknowledgement identity")
        sig=a["signature"];require(type(sig) is str and re.fullmatch(r"[a-f0-9]{128}",sig),"topology signature")
        try:Ed25519PublicKey.from_public_bytes(bytes.fromhex(by[addr]["review_key"])).verify(bytes.fromhex(sig),DOMAIN+operator.canonical(a["statement"]))
        except InvalidSignature as exc:raise ValueError("invalid topology signature") from exc
        seen.add(addr)
    return {"schema":"inpinity.testnet.private-topology-review.v1","plan_sha256":pin,"review_signatures_verified":4,
            "independent_operators_authenticated":False,"network_probe_performed":False,"deployment_authorized":False,"production_authorized":False}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("manifest","roster","attestations","hosts"):p.add_argument("--"+n,type=Path,required=True)
    for n in ("manifest-pin","roster-pin"):p.add_argument("--"+n,required=True)
    p.add_argument("--acks",type=Path);p.add_argument("--plan-pin")
    a=p.parse_args()
    def load(f):return json.loads(candidate.read(f,4*1024*1024),object_pairs_hook=candidate.release.unique)
    plan=build(load(a.manifest),a.manifest_pin,load(a.roster),a.roster_pin,load(a.attestations),load(a.hosts))
    out={"plan":plan,"statements":[statement(plan,n) for n in plan["body"]["nodes"]],"signature_domain_hex":DOMAIN.hex()}
    if a.acks is not None:out["review"]=verify(plan,a.plan_pin,load(a.acks))
    else:require(a.plan_pin is None,"plan pin without acknowledgments")
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
