"""Offline independent-operator onboarding rehearsal.
Signatures attest possession of separately registered review keys and
self-declared operator/failure-domain labels, not actual independence.
No consensus keys are used for enrollment. No network contact.
"""
import argparse,json,re
from pathlib import Path
from itertools import combinations
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from cryptography.exceptions import InvalidSignature
from block_evidence import digest,require
import native_genesis_candidate as candidate

DOMAIN=b"inpinity.testnet.operator-enrollment.v1\x00"
LABEL=re.compile(r"[a-z0-9][a-z0-9_-]{0,63}")
def canonical(v):return json.dumps(v,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()
def roster(manifest,pin,rows):
    b=candidate.validate_manifest(manifest,pin)
    require(b["chain_id"].startswith("inpinity-testnet-") and len(b["validators"])==4,"four-validator separate testnet candidate required")
    expected={x["address"]:x for x in b["validators"]}
    require(type(rows) is list and len(rows)==4,"operator roster size")
    for x in rows:
        require(type(x) is dict and set(x)=={"validator_address","node_id","review_key","operator_label","failure_domain"}
                and x["validator_address"] in expected and re.fullmatch(r"[a-f0-9]{40}",x["node_id"])
                and candidate.pin(x["review_key"]) and LABEL.fullmatch(x["operator_label"]) and LABEL.fullmatch(x["failure_domain"]),"operator roster entry")
    require(all(len({x[k] for x in rows})==4 for k in rows[0]),"duplicate operator claim, key or failure domain")
    require(not {x["review_key"] for x in rows}&{v["public_key_hex"] for v in expected.values()},"review key must differ from consensus keys")
    return {"schema":"inpinity.testnet.operator-roster.v1","manifest_sha256":pin,"chain_id":b["chain_id"],
            "operators":sorted(rows,key=lambda x:x["validator_address"])}
def statement(roster,row):
    return {"schema":"inpinity.testnet.operator-enrollment.statement.v1","roster_sha256":digest(roster),
            "manifest_sha256":roster["manifest_sha256"],"chain_id":roster["chain_id"],"operator":row}
def verify(manifest,manifest_pin,rows,roster_pin,attestations):
    b=candidate.validate_manifest(manifest,manifest_pin);reg=roster(manifest,manifest_pin,rows)
    require(candidate.pin(roster_pin) and digest(reg)==roster_pin,"operator roster pin mismatch")
    require(type(attestations) is list and len(attestations)==4,"four operator attestations required")
    signatures={}
    for v in attestations:
        require(set(v)=={"statement","signature"},"attestation fields")
        row=v["statement"]["operator"];addr=row["validator_address"]
        require(row in reg["operators"] and addr not in signatures and v["statement"]==statement(reg,row),"operator attestation binding")
        sig=v["signature"]
        require(isinstance(sig,str) and re.fullmatch(r"[a-f0-9]{128}",sig),"signature encoding")
        try:Ed25519PublicKey.from_public_bytes(bytes.fromhex(row["review_key"])).verify(bytes.fromhex(sig),DOMAIN+canonical(v["statement"]))
        except InvalidSignature as exc:raise ValueError("invalid operator signature") from exc
        signatures[addr]=digest(v)
    weights={x["address"]:int(x["power"]) for x in b["validators"]}
    total=sum(weights.values());minimum=2*total//3+1
    require(str(total)==b["total_power"] and str(minimum)==b["required_power"],"manifest power totals")
    scenarios=[]
    for n in range(3):
        for offline in combinations(sorted(weights),n):
            active=total-sum(weights[k] for k in offline)
            scenarios.append({"offline":list(offline),"active_power":str(active),"quorum_possible":active>=minimum})
    body={"schema":"inpinity.testnet.operator-readiness.study.v1","manifest_sha256":manifest_pin,"roster_sha256":roster_pin,
          "operators":reg["operators"],"attestation_sha256":signatures,"total_power":str(total),"required_power":str(minimum),
          "outage_scenarios":scenarios,"all_single_outages_retain_quorum":all(x["quorum_possible"] for x in scenarios if len(x["offline"])==1),
          "review_key_signatures_verified":True,"consensus_key_possession_verified":False,
          "independent_operators_authenticated":False,"failure_domains_authenticated":False,"network_reachable_verified":False,
          "public_testnet_ready":False,"deployment_authorized":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("manifest","roster"):p.add_argument("--"+name,type=Path,required=True)
    p.add_argument("--manifest-pin",required=True);p.add_argument("--roster-pin");p.add_argument("--attestations",type=Path)
    a=p.parse_args()
    def load(path):return json.loads(candidate.read(path,4*1024*1024),object_pairs_hook=candidate.release.unique)
    doc=load(a.manifest);rows=load(a.roster)
    if a.attestations is None:
        require(a.roster_pin is None,"roster draft takes no expected pin")
        reg=roster(doc,a.manifest_pin,rows)
        result={"roster":reg,"roster_sha256":digest(reg),"statements":[statement(reg,x) for x in reg["operators"]]}
    else:result=verify(doc,a.manifest_pin,rows,a.roster_pin,load(a.attestations))
    print(json.dumps(result,indent=2,sort_keys=True))
if __name__=="__main__":main()
