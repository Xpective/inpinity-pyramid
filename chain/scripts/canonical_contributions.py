"""Read-only verified mathematical contributions plus explicit local archive import.

Ed25519 authenticates possession of a roster key, not human identity,
independent hardware, work performed by that person or reward eligibility.
All submitted arithmetic is independently recomputed by the verifier.
"""
import argparse,json,os,re,stat
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey,Ed25519PublicKey
from cryptography.hazmat.primitives import serialization
from cryptography.exceptions import InvalidSignature
import canonical_work as w
from block_evidence import ROOT,require,digest

DOMAIN=b"inpinity.constant-contribution.v1\x00"
def hexkey(s):return isinstance(s,str) and re.fullmatch(r"[a-f0-9]{64}",s) is not None
def roster(plan_pin,keys):
    require(hexkey(plan_pin) and type(keys) is list and 1<=len(keys)<=64 and all(hexkey(k) for k in keys)
            and keys==sorted(set(keys)),"worker roster")
    return {"schema":"inpinity.constant-worker-roster.v1","plan_sha256":plan_pin,"genesis_root":ROOT,"keys":keys}
def load_roster(path,job_pin,pin):
    body=w.read(path,65536)
    require(body==roster(job_pin,body["keys"]) and digest(body)==pin,"worker roster pin mismatch")
    return body
def public(key):
    return key.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw).hex()
def make_key(path):
    key=Ed25519PrivateKey.generate()
    seed=key.private_bytes(serialization.Encoding.Raw,serialization.PrivateFormat.Raw,serialization.NoEncryption())
    # Exclusive publication. Never overwrite, print or archive the seed.
    fd=os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
    with os.fdopen(fd,"wb") as f:f.write(seed);f.flush();os.fsync(f.fileno())
    return public(key)
def read_key(path):
    info=path.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_mode&0o077==0 and info.st_size==32,"private key file permissions or size")
    return Ed25519PrivateKey.from_private_bytes(path.read_bytes())
def statement(job,registry,part,key):
    b=part["body"]
    return {"schema":"inpinity.constant-contribution.statement.v1","genesis_root":ROOT,
            "plan_sha256":digest(job),"roster_sha256":digest(registry),"worker_public_key":key,
            "index":b["index"],"range":b["range"],"part_sha256":part["part_sha256"]}
def sign(job,registry,part,key):
    pub=public(key);require(pub in registry["keys"],"unregistered worker")
    i=part["body"]["index"];require(type(i) is int and 0<=i<len(job["ranges"]),"worker index")
    w.check_part(job,i,part,True)
    body=statement(job,registry,part,pub)
    return {"statement":body,"part":part,"signature":key.sign(DOMAIN+w.canonical(body)).hex()}
def verify(job,registry,envelope):
    require(set(envelope)=={"statement","part","signature"},"contribution fields")
    body=envelope["statement"];part=envelope["part"];key=body["worker_public_key"]
    i=part["body"]["index"]
    require(type(i) is int and 0<=i<len(job["ranges"]),"worker index")
    require(key in registry["keys"] and body==statement(job,registry,part,key),"contribution binding")
    sig=envelope["signature"]
    require(isinstance(sig,str) and re.fullmatch(r"[a-f0-9]{128}",sig),"signature encoding")
    try:Ed25519PublicKey.from_public_bytes(bytes.fromhex(key)).verify(bytes.fromhex(sig),DOMAIN+w.canonical(body))
    except InvalidSignature as exc:raise ValueError("invalid worker signature") from exc
    w.check_part(job,i,part,True)
    return {"index":i,"range":body["range"],"worker_public_key":key,"part_sha256":body["part_sha256"],
            "contribution_sha256":digest(envelope)}
def name(i):return "contribution-%04d.json"%i
def records(archive,job,registry):
    w.folder(archive)
    expected={name(i):i for i in range(len(job["ranges"]))}
    seen=[];total=0
    # Ignore no arbitrary paths or additional files, including stale temp files.
    for path in sorted(archive.iterdir()):
        require(path.name in expected,"unexpected contribution archive entry")
        total+=path.lstat().st_size;require(total<=w.MAX_TOTAL,"contribution archive budget")
        item=w.read(path,w.MAX_PART);v=verify(job,registry,item)
        require(v["index"]==expected[path.name],"contribution filename mismatch")
        seen.append(v)
    return seen,total
def accept(archive,job,registry,external):
    envelope=w.read(external,w.MAX_PART);item=verify(job,registry,envelope)
    existing,total=records(archive,job,registry)
    require(item["index"] not in {x["index"] for x in existing},"interval already credited")
    require(total+len(w.canonical(envelope))<=w.MAX_TOTAL,"contribution archive budget")
    w.write_new(archive/name(item["index"]),envelope)
    return item
def review(job_path,job_pin,roster_path,roster_pin,archive):
    job=w.load(job_path,job_pin);registry=load_roster(roster_path,job_pin,roster_pin)
    contributions,_=records(archive,job,registry)
    require(bool(contributions),"no reviewed contributions")
    counts={}
    for x in contributions:counts[x["worker_public_key"]]=counts.get(x["worker_public_key"],0)+1
    complete=len(contributions)==len(job["ranges"])
    body={"schema":"inpinity.constant-contribution.review.v1","genesis_root":ROOT,"plan_sha256":job_pin,"roster_sha256":roster_pin,
          "target_digits":job["digits"],"reviewed_intervals":len(contributions),"total_intervals":len(job["ranges"]),
          "all_intervals_covered":complete,"contributions":contributions,"interval_counts_by_key":counts,
          "signatures_verified":True,"each_interval_recomputed":True,"final_prefix_verified":False,
          "worker_human_identity_authenticated":False,"independent_hardware_authenticated":False,
          "economic_rights":False,"learning_mutated":False,"onchain_registered":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}
def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest="action",required=True)
    key=sub.add_parser("keygen");key.add_argument("--key",type=Path,required=True)
    reg=sub.add_parser("roster");reg.add_argument("--plan-pin",required=True);reg.add_argument("--public-key",action="append",required=True);reg.add_argument("--output",type=Path,required=True)
    for action in ("sign","accept","review"):
        q=sub.add_parser(action);q.add_argument("--job",type=Path,required=True);q.add_argument("--pin",required=True)
        q.add_argument("--roster",type=Path,required=True);q.add_argument("--roster-pin",required=True)
        if action=="sign":
            q.add_argument("--part",type=Path,required=True);q.add_argument("--key",type=Path,required=True);q.add_argument("--output",type=Path,required=True)
        else:
            q.add_argument("--archive",type=Path,required=True)
            if action=="accept":q.add_argument("--input",type=Path,required=True)
    a=p.parse_args()
    if a.action=="keygen":out={"worker_public_key":make_key(a.key)}
    elif a.action=="roster":
        v=roster(a.plan_pin,sorted(a.public_key));w.write_new(a.output,v);out={"roster_sha256":digest(v)}
    elif a.action=="review":out=review(a.job.absolute(),a.pin,a.roster,a.roster_pin,a.archive.absolute())
    else:
        job=w.load(a.job.absolute(),a.pin);reg=load_roster(a.roster,a.pin,a.roster_pin)
        if a.action=="sign":
            v=sign(job,reg,w.read(a.part,w.MAX_PART),read_key(a.key));w.write_new(a.output,v);out={"contribution_sha256":digest(v)}
        else:out=accept(a.archive.absolute(),job,reg,a.input)
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
