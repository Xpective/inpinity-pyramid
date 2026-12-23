"""Detached signed peer observations and common historical checkpoint review.

A Comet connection observation is a claim of the reporting process.
The review-key signatures bind those claims; checkpointverify independently
checks consensus and state proofs. Neither proves operator independence,
current connectivity, or a firewall. No network contact in this tool.
"""
import argparse,json,re
from pathlib import Path
from block_evidence import digest,require
import native_genesis_candidate as candidate
import testnet_private_topology as topology
import testnet_operator_review as operator
import testnet_recovery_checkpoint as recovery
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from cryptography.exceptions import InvalidSignature

DOMAIN=b"inpinity.testnet.peer-observation.v1\x00"

def build(manifest,mp,rows,rp,enrollment,hosts,plan_pin,acks,challenge,observations,verify):
    b=candidate.validate_manifest(manifest,mp)
    plan=topology.build(manifest,mp,rows,rp,enrollment,hosts)
    topology.verify(plan,plan_pin,acks)
    require(candidate.pin(challenge),"externally selected challenge required")
    require(type(observations) is list and len(observations)==4,"four observation snapshots")
    expected={n["node_id"]:n for n in plan["body"]["nodes"]};seen=set();statements=[];common=None
    for o in observations:
        require(type(o) is dict and o["NodeID"] in expected and o["NodeID"] not in seen,"observation identity")
        n=expected[o["NodeID"]];seen.add(o["NodeID"])
        require(o["Schema"]=="inpinity.local-validator-observation.v1" and o["Network"]==b["chain_id"] and o["GenesisSHA256"]==b["genesis_sha256"]
                and o["ValidatorAddress"]==n["validator_address"].lower() and o["PeerPolicySHA256"]==plan_pin
                and o["PrivateTopology"] is True and o["Running"] is True and o["CatchingUp"] is False
                and all(o[k] is False for k in ("ProductionAuthorized","IndependentOperatorsAuthenticated","PublicRPCEnabled")),"observation scope")
        require(type(o["Slot"]) is int and 1<=o["Slot"]<=4 and candidate.pin(o["RosterSHA256"]),"local roster or slot")
        peers={p["node_id"]:p["private_ipv4"] for p in expected.values() if p!=n}
        reported=o["AuthenticatedPeers"]
        require(type(reported) is list and len(reported)==3,"three peer observations")
        found={}
        for p in reported:
            require(set(p)=={"NodeID","RemoteIP","Outbound","IdentityAndAddressMatch"} and p["NodeID"] not in found
                    and p["IdentityAndAddressMatch"] is True and type(p["Outbound"]) is bool,"peer observation fields")
            found[p["NodeID"]]=p["RemoteIP"]
        require(found==peers,"peer identity/address mismatch")
        v=verify(o["Proof"])
        point=o["Point"]
        require(v["Schema"]=="inpinity.four-native-verified.v1" and v["Network"]==b["chain_id"] and v["GenesisSHA256"]==b["genesis_sha256"]
                and v["MembershipsVerified"]==3 and v["ProductionAuthorized"] is False and type(v["Height"]) is int
                and 2<=v["Height"]<=o["LatestHeight"]-2 and all(v[k]==point[k] for k in ("Height","BlockHash","FollowingBlockHash","AppHash"))
                and all(candidate.pin(v[k]) for k in ("BlockHash","FollowingBlockHash","AppHash")),"historical proof mismatch")
        checkpoint={k:v[k] for k in ("Height","BlockHash","FollowingBlockHash","AppHash")}
        if common is None:common=checkpoint
        require(checkpoint==common,"no common historical checkpoint")
        statements.append({"schema":"inpinity.testnet.peer-observation.statement.v1","manifest_sha256":mp,"topology_sha256":plan_pin,
                           "challenge":challenge,"validator_address":n["validator_address"],"node_id":n["node_id"],"observation_sha256":digest(o),
                           "checkpoint":checkpoint,"peer_claims":sorted(reported,key=lambda p:p["NodeID"]),"production_authorized":False})
    require(len({o["Slot"] for o in observations})==4 and len({o["RosterSHA256"] for o in observations})==1,"local roster consistency")
    return sorted(statements,key=lambda s:s["validator_address"])

def signed_review(statements,rows,signatures):
    require(type(statements) is list and len(statements)==4 and type(signatures) is list and len(signatures)==4,"four signed observations")
    keys={r["validator_address"]:r["review_key"] for r in rows}
    expected={s["validator_address"]:s for s in statements}
    seen=set()
    for entry in signatures:
        require(set(entry)=={"statement","signature"},"observation signature fields")
        s=entry["statement"];addr=s["validator_address"]
        require(addr in expected and addr not in seen and s==expected[addr],"observation statement mismatch")
        sig=entry["signature"];require(type(sig) is str and re.fullmatch(r"[a-f0-9]{128}",sig),"signature encoding")
        try:Ed25519PublicKey.from_public_bytes(bytes.fromhex(keys[addr])).verify(bytes.fromhex(sig),DOMAIN+operator.canonical(s))
        except InvalidSignature as exc:raise ValueError("invalid peer review signature") from exc
        seen.add(addr)
    body={"schema":"inpinity.testnet.peer-evidence.review.v1","challenge":statements[0]["challenge"],
          "topology_sha256":statements[0]["topology_sha256"],"common_checkpoint":statements[0]["checkpoint"],
          "signed_observations":4,"reported_authenticated_peer_links":12,
          "operator_signatures_verified":True,"historical_checkpoint_reverified":True,
          "live_peer_connections_independently_verified":False,"freshness_verified":False,
          "independent_operators_authenticated":False,"firewall_verified":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("manifest","roster","enrollment","hosts","acks","observations","genesis","verifier"):p.add_argument("--"+n,type=Path,required=True)
    for n in ("manifest-pin","roster-pin","topology-pin","challenge","verifier-pin"):p.add_argument("--"+n,required=True)
    p.add_argument("--signatures",type=Path)
    a=p.parse_args()
    def load(f,limit=4*1024*1024):return json.loads(candidate.read(f,limit),object_pairs_hook=candidate.release.unique)
    manifest=load(a.manifest);b=candidate.validate_manifest(manifest,a.manifest_pin);rows=load(a.roster)
    verify=lambda proof:recovery.verify_proof(a.genesis,proof,b,a.verifier,a.verifier_pin)
    statements=build(manifest,a.manifest_pin,rows,a.roster_pin,load(a.enrollment),load(a.hosts),a.topology_pin,load(a.acks),a.challenge,load(a.observations,8*1024*1024),verify)
    out={"statements":statements,"signature_domain_hex":DOMAIN.hex(),"production_authorized":False}
    if a.signatures is not None:out["review"]=signed_review(statements,rows,load(a.signatures))
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
