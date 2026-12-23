"""Versioned bounded mathematical tasks and threshold review attestations.

No network consensus, arbitrary code execution, token entitlement or
automatic learning. Each verifier explicitly recomputes the same task.
"""
import argparse,json
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from cryptography.exceptions import InvalidSignature
import canonical_work as w
import canonical_contributions as c
import research_history as history
import research_arithmetic as arithmetic
from block_evidence import ROOT,require,digest

DOMAIN=b"inpinity.research-review-attestation.v1\x00"
PINS=("plan_sha256","roster_sha256","assignment_sha256","history_head")
MAX_REPORT=512*1024

def task(kind,parameters):
    require(type(parameters) is dict,"task parameters")
    if kind=="fibonacci-v1":
        require(set(parameters)=={"n"} and type(parameters["n"]) is int and 0<=parameters["n"]<=10000,"Fibonacci budget")
    elif kind=="pi-phi-prefix-v1":
        require(set(parameters)==set(PINS) and all(c.hexkey(parameters[x]) for x in PINS),"prefix source pins")
    elif kind in arithmetic.KINDS:
        arithmetic.parameters(kind,parameters)
    else:raise ValueError("unsupported research task")
    return {"schema":"inpinity.research-task.v1","genesis_root":ROOT,"kind":kind,"parameters":parameters}

def validate_task(t,pin):
    require(t==task(t["kind"],t["parameters"]) and digest(t)==pin,"task pin mismatch")

def fib_pair(n):
    if n==0:return 0,1
    a,b=fib_pair(n//2)
    x=a*(2*b-a);y=a*a+b*b
    return (y,x+y) if n%2 else (x,y)

def evaluate(t,pin,sources=None):
    validate_task(t,pin);p=t["parameters"]
    if t["kind"]=="fibonacci-v1":
        require(sources is None,"Fibonacci has no external inputs")
        a,b=0,1
        for _ in range(p["n"]):a,b=b,a+b
        require(fib_pair(p["n"])==(a,b),"Fibonacci disagreement")
        result={"n":p["n"],"value":str(a),"next_value":str(b)}
        methods=["exact-iteration-v1","exact-fast-doubling-v1"]
    elif t["kind"] in arithmetic.KINDS:
        require(sources is None,"arithmetic task has no external inputs")
        result,methods=arithmetic.evaluate(t["kind"],p)
    else:
        require(type(sources) is dict and set(sources)=={"job","roster","assignment","archive","history"}
                and all(isinstance(v,str) and 0<len(v)<=4096 for v in sources.values()),"explicit prefix source paths")
        paths={k:Path(v).absolute() for k,v in sources.items()}
        job,reg,assignment=history.inputs(paths["job"],p["plan_sha256"],paths["roster"],p["roster_sha256"],paths["assignment"],p["assignment_sha256"])
        context=history.context(job,reg,assignment,paths["archive"],paths["history"],p["history_head"])
        review=context["body"]["review"]
        require(review["all_intervals_covered"],"signed assigned intervals incomplete")
        final=w.finalize(paths["job"],p["plan_sha256"])
        f=final["body"]
        require(f["all_parts_recomputed"] is True and f["separate_implementation_agreement"] is True
                and f["parts"]==[x["part_sha256"] for x in review["contributions"]],"final assembly differs from reviewed contributions")
        result={"digits":f["digits"],"pi_sha256":f["pi_sha256"],"phi_sha256":f["phi_sha256"],
                "genesis_prefix_checked":f["genesis_prefix_checked"],"work_review_sha256":final["report_sha256"],
                "research_context_sha256":context["report_sha256"],"worker_keys":reg["keys"]}
        methods=["chudnovsky-exact-isqrt-v1","mpmath-v1"]
    return {"schema":"inpinity.research-result.v1","task_sha256":pin,"kind":t["kind"],"result":result,
            "methods":methods,"arithmetic_recomputed":True,"separate_algorithm_agreement":True,
            "economic_rights":False,"consensus_authorized":False,"production_authorized":False}

def authority(task_pin,keys,threshold):
    require(c.hexkey(task_pin) and type(keys) is list and 2<=len(keys)<=16 and all(c.hexkey(x) for x in keys)
            and keys==sorted(set(keys)) and type(threshold) is int and 2<=threshold<=len(keys),"review authority")
    return {"schema":"inpinity.research-review-authority.v1","genesis_root":ROOT,"task_sha256":task_pin,
            "keys":keys,"threshold":threshold}

def validate_authority(a,ap,tp,result):
    require(a==authority(tp,a["keys"],a["threshold"]) and digest(a)==ap,"review authority pin")
    require(not set(a["keys"])&set(result["result"].get("worker_keys",[])),"reviewer overlaps worker roster")

def statement(tp,ap,result,key):
    return {"schema":"inpinity.research-attestation.v1","task_sha256":tp,"authority_sha256":ap,
            "result_sha256":digest(result),"reviewer_public_key":key}

def attest(t,tp,a,ap,key,sources=None):
    result=evaluate(t,tp,sources)
    validate_authority(a,ap,tp,result)
    pub=c.public(key);require(pub in a["keys"],"unregistered reviewer")
    body=statement(tp,ap,result,pub)
    return {"statement":body,"signature":key.sign(DOMAIN+w.canonical(body)).hex()}

def verify_attestations(result,tp,a,ap,attestations):
    validate_authority(a,ap,tp,result)
    require(type(attestations) is list and a["threshold"]<=len(attestations)<=len(a["keys"]),"review quorum")
    seen=set()
    for item in attestations:
        require(set(item)=={"statement","signature"},"attestation fields")
        key=item["statement"]["reviewer_public_key"]
        require(key in a["keys"] and key not in seen and item["statement"]==statement(tp,ap,result,key),"reviewer or result mismatch")
        sig=item["signature"]
        require(isinstance(sig,str) and len(sig)==128 and sig==sig.lower() and all(x in "0123456789abcdef" for x in sig),"signature encoding")
        try:Ed25519PublicKey.from_public_bytes(bytes.fromhex(key)).verify(bytes.fromhex(sig),DOMAIN+w.canonical(item["statement"]))
        except InvalidSignature as exc:raise ValueError("invalid review signature") from exc
        seen.add(key)
    return sorted(seen)

def certify(t,tp,a,ap,attestations,sources=None):
    result=evaluate(t,tp,sources)
    keys=verify_attestations(result,tp,a,ap,attestations)
    body={"schema":"inpinity.research-certificate.v1","task":t,"task_sha256":tp,"authority":a,"authority_sha256":ap,
          "result":result,"attestations":sorted(attestations,key=lambda x:x["statement"]["reviewer_public_key"]),
          "reviewer_keys":keys,"threshold_verified":True,"independent_operators_authenticated":False,
          "economic_rights":False,"consensus_authorized":False,"production_authorized":False}
    return {"body":body,"certificate_sha256":digest(body)}

def verify_certificate(cert,t,tp,a,ap,sources=None):
    # Recompute, never accept a self-declared result or threshold flag.
    require(cert==certify(t,tp,a,ap,cert["body"]["attestations"],sources),"research certificate mismatch")
    return cert

def main():
    parser=argparse.ArgumentParser(description=__doc__);sub=parser.add_subparsers(dest="action",required=True)
    q=sub.add_parser("task");q.add_argument("--kind",choices=("fibonacci-v1","pi-phi-prefix-v1")+arithmetic.KINDS,required=True);q.add_argument("--parameters",type=Path,required=True);q.add_argument("--output",type=Path,required=True)
    q=sub.add_parser("authority");q.add_argument("--task-pin",required=True);q.add_argument("--public-key",action="append",required=True);q.add_argument("--threshold",type=int,required=True);q.add_argument("--output",type=Path,required=True)
    for action in ("evaluate","attest","certify"):
        q=sub.add_parser(action);q.add_argument("--task",type=Path,required=True);q.add_argument("--task-pin",required=True);q.add_argument("--sources",type=Path)
        if action!="evaluate":
            q.add_argument("--authority",type=Path,required=True);q.add_argument("--authority-pin",required=True);q.add_argument("--output",type=Path,required=True)
            if action=="attest":q.add_argument("--key",type=Path,required=True)
            else:q.add_argument("--attestation",type=Path,action="append",required=True)
    args=parser.parse_args()
    if args.action=="task":
        v=task(args.kind,w.read(args.parameters,65536));w.write_new(args.output,v);out={"task_sha256":digest(v)}
    elif args.action=="authority":
        v=authority(args.task_pin,sorted(args.public_key),args.threshold);w.write_new(args.output,v);out={"authority_sha256":digest(v)}
    else:
        t=w.read(args.task,65536);tp=args.task_pin;src=None if args.sources is None else w.read(args.sources,65536)
        if args.action=="evaluate":out=evaluate(t,tp,src)
        else:
            a=w.read(args.authority,65536);ap=args.authority_pin
            if args.action=="attest":v=attest(t,tp,a,ap,c.read_key(args.key),src)
            else:
                require(len(args.attestation)<=16,"attestation inventory")
                v=certify(t,tp,a,ap,[w.read(p,65536) for p in args.attestation],src)
            w.write_new(args.output,v);out={"artifact_sha256":digest(v)}
            if args.action=="certify":out["certificate_sha256"]=v["certificate_sha256"]
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
