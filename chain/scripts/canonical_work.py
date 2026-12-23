"""Pinned local arithmetic jobs. No network service, automatic registry append or consensus writes."""
import argparse,base64,concurrent.futures as cf,hashlib,json,os,re,stat,tempfile
from pathlib import Path
import gmpy2 as g
import canonical_digits as d
import pyramid_range_study as r
from block_evidence import ROOT,require,digest

MAX_DIGITS=2_000_000
MAX_PART=8*1024*1024
MAX_TOTAL=128*1024*1024
def canonical(v):return json.dumps(v,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()
def plan(n,batch):
    require(type(n) is int and 3<=n<=MAX_DIGITS,"digit budget")
    terms=(n+40)//14+4
    require(type(batch) is int and 1<=batch<=32768 and (terms+batch-1)//batch<=256,"term partition budget")
    return {"schema":"inpinity.constant-work-plan.v1","algorithm":"chudnovsky-exact-v1","genesis_root":ROOT,
            "digits":n,"batch":batch,"ranges":[[a,min(a+batch,terms)] for a in range(0,terms,batch)]}
def read(path,limit):
    require(stat.S_ISREG(path.lstat().st_mode),"regular checkpoint file required")
    with path.open("rb") as f:raw=f.read(limit+1)
    require(0<len(raw)<=limit,"checkpoint file size")
    v=json.loads(raw)
    require(canonical(v)==raw,"noncanonical checkpoint bytes")
    return v
def write_new(path,value):
    raw=canonical(value)
    require(len(raw)<=MAX_PART,"checkpoint output size")
    fd,tmp=tempfile.mkstemp(prefix=".part-",dir=path.parent)
    try:
        with os.fdopen(fd,"wb") as f:f.write(raw);f.flush();os.fsync(f.fileno())
        os.link(tmp,path)
    finally:os.unlink(tmp)
def folder(path):
    require(path.is_absolute() and path.resolve()==path and stat.S_ISDIR(path.lstat().st_mode),"canonical job directory required")
def initialize(path,n,batch):
    job=plan(n,batch)
    require(path.is_absolute() and path.parent.resolve()==path.parent,"canonical parent")
    path.mkdir(mode=0o700)
    write_new(path/"plan.json",job)
    return digest(job)
def load(path,pin):
    folder(path);job=read(path/"plan.json",65536)
    require(job==plan(job["digits"],job["batch"]) and digest(job)==pin,"work plan pin mismatch")
    return job
def part_name(index):return "part-%04d.json"%index
def task(job,index):
    require(type(index) is int and 0<=index<len(job["ranges"]),"worker index")
    a,b=job["ranges"][index]
    triple=d.chudnovsky_split(a,b)
    body={"schema":"inpinity.constant-work-part.v1","plan_sha256":digest(job),"index":index,"range":[a,b],
          "triple":[base64.b64encode(g.to_binary(x)).decode("ascii") for x in triple]}
    return {"body":body,"part_sha256":digest(body)}
def check_part(job,index,part,recompute):
    body=part["body"]
    require(set(part)=={"body","part_sha256"} and digest(body)==part["part_sha256"]
            and set(body)=={"schema","plan_sha256","index","range","triple"}
            and body["schema"]=="inpinity.constant-work-part.v1" and body["plan_sha256"]==digest(job)
            and body["index"]==index and body["range"]==job["ranges"][index]
            and type(body["triple"]) is list and len(body["triple"])==3,"part identity")
    values=[]
    for encoded in body["triple"]:
        raw=base64.b64decode(encoded,validate=True)
        require(0<len(raw)<=MAX_PART//2,"integer encoding budget")
        x=g.from_binary(raw)
        require(type(x) is g.mpz and g.to_binary(x)==raw,"canonical integer encoding")
        values.append(x)
    require(values[0]>0 and values[1]>0,"invalid Chudnovsky triple")
    if recompute:require(tuple(values)==d.chudnovsky_split(*job["ranges"][index]),"worker arithmetic mismatch")
    return tuple(values)
def inventory(path,job):
    found={}
    total=0
    for i in range(len(job["ranges"])):
        p=path/part_name(i)
        if not os.path.lexists(p):continue
        info=p.lstat();total+=info.st_size
        require(total<=MAX_TOTAL,"checkpoint storage budget")
        v=read(p,MAX_PART);check_part(job,i,v,False);found[i]=v
    return found
def resume(path,pin,max_new=8,workers=1):
    job=load(path,pin);found=inventory(path,job)
    require(type(max_new) is int and 1<=max_new<=32 and type(workers) is int and 1<=workers<=4,"worker budget")
    missing=[i for i in range(len(job["ranges"])) if i not in found][:max_new]
    # Each worker computes only one assigned interval, with no filesystem
    # access required. Coordinator alone publishes validated bytes.
    total=sum(len(canonical(v)) for v in found.values())
    def publish(i,v):
        nonlocal total
        size=len(canonical(v))
        require(total+size<=MAX_TOTAL,"checkpoint storage budget")
        write_new(path/part_name(i),v);total+=size
    if workers==1:
        for i in missing:publish(i,task(job,i))
    else:
        with cf.ProcessPoolExecutor(max_workers=workers) as pool:
            jobs={pool.submit(task,job,i):i for i in missing}
            for f in cf.as_completed(jobs):
                i=jobs[f];v=f.result();check_part(job,i,v,True);publish(i,v)
    found=inventory(path,job)
    return {"plan_sha256":pin,"completed":len(found),"total":len(job["ranges"]),"complete":len(found)==len(job["ranges"]),
            "new_parts":len(missing),"final_arithmetic_verified":False}
def accept(path,pin,external):
    job=load(path,pin);part=read(external,MAX_PART);i=part["body"]["index"]
    require(type(i) is int and 0<=i<len(job["ranges"]),"worker index")
    check_part(job,i,part,True)
    found=inventory(path,job);require(i not in found,"part already present")
    require(sum((path/part_name(k)).stat().st_size for k in found)+len(canonical(part))<=MAX_TOTAL,"checkpoint storage budget")
    write_new(path/part_name(i),part)
    return i
def finalize(path,pin):
    job=load(path,pin);found=inventory(path,job)
    require(len(found)==len(job["ranges"]),"incomplete work plan")
    values={tuple(job["ranges"][i]):check_part(job,i,found[i],True) for i in found}
    a,b=d._integer_prefix(job["digits"],MAX_DIGITS,job["batch"],provider=lambda x,y:values[(x,y)])
    require((a,b)==d._mpmath_prefix(job["digits"],MAX_DIGITS),"final independent arithmetic mismatch")
    genesis_checked=False
    if job["digits"]>=1_000_000:
        artifacts=r.merkle.load_genesis_artifacts(r.merkle.DEFAULT_GENESIS_DIR)
        require(r.merkle.compute_genesis_root(artifacts).hex()==ROOT,"original Genesis root")
        require(a[:len(artifacts.pi_digits)]==artifacts.pi_digits and b[:len(artifacts.phi_digits)]==artifacts.phi_digits,"Genesis prefix mismatch")
        genesis_checked=True
    body={"schema":"inpinity.constant-work-review.v1","plan_sha256":pin,"digits":job["digits"],
          "parts":[found[i]["part_sha256"] for i in range(len(found))],"pi_sha256":hashlib.sha256(a).hexdigest(),
          "phi_sha256":hashlib.sha256(b).hexdigest(),"all_parts_recomputed":True,"separate_implementation_agreement":True,
          "genesis_prefix_checked":genesis_checked,"registry_limit_changed":False,"onchain_registered":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}
def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest="action",required=True)
    for action in ("init","resume","worker","accept","finalize"):
        q=sub.add_parser(action);q.add_argument("--job",type=Path,required=True)
        if action=="init":q.add_argument("--digits",type=int,required=True);q.add_argument("--batch",type=int,default=4096)
        else:q.add_argument("--pin",required=True)
        if action=="resume":q.add_argument("--max-new",type=int,default=8);q.add_argument("--workers",type=int,default=1)
        if action=="worker":q.add_argument("--index",type=int,required=True);q.add_argument("--output",type=Path,required=True)
        if action=="accept":q.add_argument("--input",type=Path,required=True)
    a=p.parse_args();path=a.job.absolute()
    if a.action=="init":out={"plan_sha256":initialize(path,a.digits,a.batch)}
    elif a.action=="resume":out=resume(path,a.pin,a.max_new,a.workers)
    elif a.action=="worker":
        v=task(load(path,a.pin),a.index);write_new(a.output.absolute(),v);out={"part_sha256":v["part_sha256"]}
    elif a.action=="accept":out={"accepted":accept(path,a.pin,a.input)}
    else:out=finalize(path,a.pin)
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
