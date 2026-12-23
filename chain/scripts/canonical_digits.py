#!/usr/bin/env python3
"""Compute real extension rows with independent implementations and exact bounds.
Uses gmpy2 for large integer arithmetic, never overwrites Genesis artifacts.
No source identity, consensus or reward activation."""
import argparse
import json
from pathlib import Path
import tempfile

from block_evidence import ROOT,require,digest
import pyramid_range_study as r
import range_registry as registry

MAX_DIGITS=1100000

def integer_prefix(n):
    return _integer_prefix(n,MAX_DIGITS)

def chudnovsky_split(start,end):
    import gmpy2 as g
    require(type(start) is int and type(end) is int and 0<=start<end<=150000,"term interval")
    C=g.mpz(640320)**3//24
    A=13591409;B=545140134
    def split(a,b):
        if b-a==1:
            if a==0:return g.mpz(1),g.mpz(1),g.mpz(A)
            p=g.mpz(6*a-5)*(2*a-1)*(6*a-1)
            q=g.mpz(a)**3*C
            t=p*(A+B*a)
            return p,q,-t if a%2 else t
        m=(a+b)//2
        p,q,t=split(a,m);p2,q2,t2=split(m,b)
        return p*p2,q*q2,t*q2+p*t2
    return split(start,end)

def _integer_prefix(n,budget,batch=None,record=None,provider=None):
    import gmpy2 as g
    require(type(n) is int and 3<=n<=budget<=2000000,"digit budget")
    # Chudnovsky binary splitting. Alternating terms decrease in magnitude:
    # P(k)/Q(k) < 1e-14 and the linear coefficient ratio <= 42.
    # The exact partial sums with nterms and nterms+1 bound the true sum.
    terms=(n+40)//14+4
    if batch is None:
        require(provider is None,"provider requires partition")
        p,q,t=chudnovsky_split(0,terms)
    else:
        require(type(batch) is int and 1<=batch<=32768 and (terms+batch-1)//batch<=256,"term partition budget")
        parts=[]
        for start in range(0,terms,batch):
            end=min(start+batch,terms)
            triple=chudnovsky_split(start,end) if provider is None else provider(start,end)
            if record is not None:record(start,end,triple)
            parts.append(triple)
        while len(parts)>1:
            combined=[]
            for i in range(0,len(parts),2):
                if i+1==len(parts):combined.append(parts[i]);continue
                p,q,t=parts[i];p2,q2,t2=parts[i+1]
                combined.append((p*p2,q*q2,t*q2+p*t2))
            parts=combined
        p,q,t=parts[0]
    pn,qn,tn=chudnovsky_split(terms,terms+1)
    q2=q*qn;t2=t*qn+p*tn
    scale=g.mpz(10)**n;guard=g.mpz(10)**(n+32)
    sqrt=g.isqrt(10005*guard*guard)
    lower=min(426880*sqrt*scale*q//(guard*t),426880*sqrt*scale*q2//(guard*t2))
    upper=max(426880*(sqrt+1)*scale*q//(guard*t),426880*(sqrt+1)*scale*q2//(guard*t2))
    require(lower==upper,"Pi interval does not determine requested prefix")
    # floor(10^n * phi) = floor((10^n + sqrt(5*10^(2n)))/2).
    phi=(scale+g.isqrt(5*scale*scale))//2
    pi_text=lower.digits(10);phi_text=phi.digits(10)
    require(len(pi_text)==len(phi_text)==n+1 and pi_text[0]=="3" and phi_text[0]=="1","constant prefix")
    return pi_text[1:].encode("ascii"),phi_text[1:].encode("ascii")

def mpmath_prefix(n):
    return _mpmath_prefix(n,MAX_DIGITS)

def _mpmath_prefix(n,budget):
    from mpmath import mp
    require(type(n) is int and 3<=n<=budget<=2000000,"digit budget")
    with mp.workdps(n+40):
        p=mp.nstr(mp.pi,n=n+3,strip_zeros=False)
        q=mp.nstr((1+mp.sqrt(5))/2,n=n+3,strip_zeros=False)
    require(p.startswith("3.") and q.startswith("1."),"mpmath constant prefix")
    return p[2:2+n].encode("ascii"),q[2:2+n].encode("ascii")

def compute(last):
    require(type(last) is int and 1000000<last<=MAX_DIGITS+1,"extension size")
    n=last-1
    a,b=integer_prefix(n);c,d=mpmath_prefix(n)
    require(a==c and b==d,"independent computation mismatch")
    artifacts=r.merkle.load_genesis_artifacts(r.merkle.DEFAULT_GENESIS_DIR)
    require(r.merkle.compute_genesis_root(artifacts).hex()==ROOT,"original Genesis root")
    # Check all archived digits, including the extra decimal not used by Genesis.
    require(a[:len(artifacts.pi_digits)]==artifacts.pi_digits and b[:len(artifacts.phi_digits)]==artifacts.phi_digits,"canonical prefix mismatch")
    return a,b

def build(path,rows):
    require(type(rows) is int and 1001<=rows<=1048,"row budget")
    last=rows**2
    pi,phi=compute(last)
    first=1000001;offset=first-2
    a,b=pi[offset:],phi[offset:]
    report={"schema":"inpinity.canonical-extension.study.v1","genesis_root":ROOT,"first":first,"last":last,
            "prefix_length":last-1,"pi_prefix_sha256":r.sha(pi),"phi_prefix_sha256":r.sha(phi),
            "pi_sha256":r.sha(a),"phi_sha256":r.sha(b),"mathematical_interval_verified":True,
            "independent_implementation_agreement":True,"external_source_authenticated":False}
    observations=[{"source_id":label,"method":method,"evidence_sha256":digest({"algorithm":label,"report":report}),
                   "pi_sha256":r.sha(a),"phi_sha256":r.sha(b)} for label,method in
                   (("integer-chudnovsky-isqrt","exact rational interval and integer square root"),
                    ("mpmath","separate arbitrary precision implementation"))]
    # The two implementations can share mathematical formulae and GMP;
    # neither is an independent institutional source.
    source=registry.source_record(first,last,a,b,observations)
    manifest=r.make(first,last,a,b,ROOT,digest(source))
    require(not path.exists(),"new registry required")
    pin=registry.create(path)
    pin=registry.append(path,pin,manifest,a,b,observations,digest(manifest))
    histogram={};qualifying=[]
    for row in range(1001,rows+1):
        start=(row-1)**2+1;end=row**2
        p=a[start-first:end-first+1];q=b[start-first:end-first+1]
        for position in range(1,2*row):
            s=r.row_score(row,position,p,q)
            histogram[str(s)]=histogram.get(str(s),0)+1
            if s>190:qualifying.append(start+position-1)
    report.update(manifest=manifest,registry=registry.audit(path,pin),score_histogram=histogram,
                  qualifying_slots=qualifying,synthetic=False,policy_activated=False)
    require(sum(histogram.values())==last-first+1,"census size")
    return {"body":report,"report_sha256":digest(report)}

def verify_segments(db,cursor,pi,phi):
    count=0
    for raw,a,b,mp in db.execute("SELECT manifest,pi,phi,manifest_pin FROM segments ORDER BY id"):
        m=json.loads(raw)
        offset=m["digit_offset"];end=offset+m["count"]
        require(a==pi[offset:end] and b==phi[offset:end],"registry digits differ from recomputation")
        require(digest(m)==mp,"manifest pin changed")
        count+=m["count"]
    require(count==cursor["last"]-1000000,"prefix count")

def extend(path,pin,rows):
    """Explicit, pinned append of complete new rows; no automatic execution.
    Recompute the full prefix with both algorithms, including old segments.
    The existing registry append rechecks the old pin under a write lock.
    """
    require(type(rows) is int and 1001<=rows<=1048,"row budget")
    last=rows**2
    db=registry.connect(path,True)
    try:
        db.execute("BEGIN")
        cursor=registry.replay(db,pin)
        require(1000000<=cursor["last"]<last,"strictly growing complete row target required")
        pi,phi=compute(last)
        verify_segments(db,cursor,pi,phi)
    finally:db.close()
    first=cursor["last"]+1;offset=first-2
    a,b=pi[offset:],phi[offset:]
    report={"schema":"inpinity.canonical-append.study.v1","genesis_root":ROOT,
            "prior_cursor_sha256":pin,"first":first,"last":last,"prefix_length":last-1,
            "pi_prefix_sha256":r.sha(pi),"phi_prefix_sha256":r.sha(phi),"pi_sha256":r.sha(a),"phi_sha256":r.sha(b),
            "mathematical_interval_verified":True,"separate_implementation_agreement":True,"external_source_authenticated":False}
    observations=[{"source_id":label,"method":method,"evidence_sha256":digest({"algorithm":label,"report":report}),
                   "pi_sha256":r.sha(a),"phi_sha256":r.sha(b)} for label,method in
                   (("integer-chudnovsky-isqrt","exact rational interval and integer square root"),
                    ("mpmath","separate arbitrary precision implementation"))]
    source=registry.source_record(first,last,a,b,observations)
    manifest=r.make(first,last,a,b,cursor["head"],digest(source))
    new_pin=registry.append(path,pin,manifest,a,b,observations,digest(manifest))
    report.update(manifest=manifest,registry=registry.audit(path,new_pin),onchain_registered=False,
                  economic_rights=False,learning_mutated=False,production_authorized=False)
    return {"body":report,"report_sha256":digest(report)}

def verify_registry(path,pin):
    """Read-only recomputation; never trust a report's self-declared source flags."""
    db=registry.connect(path,True)
    try:
        db.execute("BEGIN")
        cursor=registry.replay(db,pin)
        last=cursor["last"]
        require(1000000<last<=MAX_DIGITS+1,"nonempty bounded extension required")
        # compute() checks the archived Genesis root and every archived
        # decimal, then independently computes both extension prefixes.
        pi,phi=compute(last)
        verify_segments(db,cursor,pi,phi)
        body={"schema":"inpinity.canonical-prefix-review.v1","genesis_root":ROOT,
              "last_verified_slot":str(last),"complete_rows":str(r.coordinate(last)["row"]),
              "cursor_sha256":pin,"manifest_head":cursor["head"],"segments":cursor["segments"],
              "pi_prefix_sha256":r.sha(pi),"phi_prefix_sha256":r.sha(phi),
              "mathematical_interval_verified":True,"separate_implementation_agreement":True,
              "external_source_authenticated":False,"onchain_registered":False,
              "economic_rights":False,"learning_mutated":False,"production_authorized":False}
        return {"body":body,"report_sha256":digest(body)}
    finally:db.close()

def export_vectors(path,report,output):
    body=report["body"];pin=body["registry"]["cursor_sha256"]
    db=registry.connect(path,True)
    try:
        db.execute("BEGIN");registry.replay(db,pin)
        raw,pi,phi,mp=db.execute("SELECT manifest,pi,phi,manifest_pin FROM segments WHERE id=1").fetchone()
        vector={"Segment":{"Manifest":json.loads(raw),"Pi":pi.decode(),"Phi":phi.decode(),"Pin":mp},
                "Scores":body["score_histogram"],"Qualifying":body["qualifying_slots"]}
        with output.open("x") as f:json.dump(vector,f,sort_keys=True)
    finally:db.close()

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--database",required=True,type=Path);p.add_argument("--rows",type=int,default=1002)
    p.add_argument("--vectors",type=Path)
    p.add_argument("--plan-ordinal",type=int,help="read-only bounded lookahead from recomputed registry")
    p.add_argument("--lookahead-rows",type=int,default=2)
    mode=p.add_mutually_exclusive_group()
    mode.add_argument("--verify-existing",metavar="CURSOR_SHA256",help="read-only recompute existing registry; no new DB")
    mode.add_argument("--extend-existing",metavar="CURSOR_SHA256",help="explicit append to pinned local registry to --rows")
    a=p.parse_args()
    require(a.plan_ordinal is None or a.verify_existing is not None,"planning requires pinned existing registry")
    if a.extend_existing:
        require(a.vectors is None,"append does not overwrite vector export")
        report=extend(a.database,a.extend_existing,a.rows)
    elif a.verify_existing:
        require(a.vectors is None,"verification cannot export build vectors")
        report=verify_registry(a.database,a.verify_existing)
        if a.plan_ordinal is not None:
            from frontier_pair import plan
            body={"schema":"inpinity.canonical-lookahead.study.v1","review":report,
                  "plan":plan(a.plan_ordinal,int(report["body"]["last_verified_slot"]),a.lookahead_rows),
                  "learning_mutated":False,"production_authorized":False}
            report={"body":body,"report_sha256":digest(body)}
    else:
        report=build(a.database,a.rows)
        if a.vectors:export_vectors(a.database,report,a.vectors)
    print(json.dumps(report,indent=2,sort_keys=True))
