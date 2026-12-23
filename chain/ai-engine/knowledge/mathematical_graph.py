"""Reverified local mathematical evidence graph. All relations are typed,
computed from certified inputs, and bounded. No invented semantic edges."""
from fractions import Fraction
from pathlib import Path
import sys
from knowledge import mathematical_evidence as evidence

MAX_SELECTION=12
FIELDS={"task","task_pin","authority","authority_pin","certificate_pin","sources"}

def _scripts():
    path=str(Path(__file__).resolve().parents[2]/"scripts")
    if path not in sys.path:sys.path.insert(0,path)
    import research_protocol as p
    return p

def rational(v):
    return [str(v.numerator),str(v.denominator)]

def interval(subject,lower,upper):
    if not lower<upper:raise ValueError("invalid mathematical interval")
    return {"subject":subject,"lower":rational(lower),"upper":rational(upper),"strict":True}

def build(home,selection,selection_pin):
    p=_scripts();require=p.require;digest=p.digest
    require(type(selection) is list and 1<=len(selection)<=MAX_SELECTION and digest(selection)==selection_pin,"math selection pin")
    require(all(type(row) is dict and set(row)==FIELDS for row in selection),"math selection fields")
    ids=[row["task_pin"] for row in selection]
    require(all(p.c.hexkey(x) for x in ids) and ids==sorted(set(ids)),"math selection order")
    verified=[]
    for row in selection:
        require(all(p.c.hexkey(row[k]) for k in ("task_pin","authority_pin","certificate_pin")),"math selection pins")
        require(all(type(row[k]) is str and 0<len(row[k])<=4096 for k in ("task","authority"))
                and (row["sources"] is None or type(row["sources"]) is str and 0<len(row["sources"])<=4096),"math selection paths")
        tp=row["task_pin"]
        checked=evidence.run(home,"read",Path(row["task"]),tp,Path(row["authority"]),row["authority_pin"],None,row["certificate_pin"],
                             None if row["sources"] is None else Path(row["sources"]))
        verified.append((row,checked["verified_result"]))
    return derive(verified,selection_pin)


def derive(verified,selection_pin):
    # Internal pure derivation; callers must first replay every certificate.
    p=_scripts();require=p.require;digest=p.digest
    nodes=[];edges=[];bounds=[];fib=[];primes=[];records=[]
    def add(task,kind,value):
        node={"task_sha256":task,"kind":kind,"value":value}
        key=digest(node);nodes.append({"id":key,**node});return key
    def add_bound(task,subject,lo,hi):
        row=interval(subject,lo,hi);key=add(task,"strict-interval",row)
        bounds.append((key,subject,lo,hi));return key
    for row,report in verified:
        tp=row["task_pin"];v=report["result"];kind=report["kind"]
        records.append({"task_sha256":tp,"authority_sha256":row["authority_pin"],"certificate_sha256":row["certificate_pin"],"result_sha256":digest(report)})
        key=add(tp,kind,v)
        if kind=="fibonacci-v1":
            n=v["n"];a,b=int(v["value"]),int(v["next_value"])
            fib.append((key,n,a))
            if n>=2:
                # The two consecutive ratios straddle phi, the positive
                # root of x^2-x-1. Verify the signs exactly, not numerically.
                x,y=Fraction(b,a),Fraction(a+b,b)
                lo,hi=sorted((x,y))
                require(lo*lo-lo-1<0<hi*hi-hi-1,"Fibonacci phi bracket")
                k=add_bound(tp,"phi",lo,hi)
                edges.append({"from":key,"relation":"bounds-phi-by-consecutive-ratios","to":k,
                              "evidence":{"polynomial_residual":str(b*b-a*b-a*a)}})
        elif kind=="prime-list-v1":
            primes.append((key,v["primes"]))
        elif kind in ("sqrt2-prefix-v1","e-prefix-v1"):
            a,s=int(v["scaled_floor"]),int(v["scale"])
            k=add_bound(tp,"sqrt2" if kind=="sqrt2-prefix-v1" else "e",Fraction(a,s),Fraction(a+1,s))
            edges.append({"from":key,"relation":"establishes-strict-decimal-interval","to":k})
        elif kind=="pi-phi-prefix-v1":
            # Certificate contains hashes of full prefixes. Recompute a
            # small, exact prefix independently for numeric relations.
            import canonical_digits as d
            n=min(v["digits"],30)
            a,b=d.integer_prefix(n)
            require((a,b)==d.mpmath_prefix(n),"graph prefix comparison")
            scale=10**n
            x=3*scale+int(a);y=scale+int(b)
            pi=add_bound(tp,"pi",Fraction(x,scale),Fraction(x+1,scale))
            phi=add_bound(tp,"phi",Fraction(y,scale),Fraction(y+1,scale))
            for k in (pi,phi):
                edges.append({"from":key,"relation":"recomputed-short-prefix-interval","to":k,"digits":n})
        else:raise ValueError("unsupported graph result")
    for f,n,value in fib:
        if value==0:continue
        for prime,items in primes:
            divisors=[q for q in items if value%q==0]
            if divisors:
                edges.append({"from":prime,"relation":"listed-primes-dividing-fibonacci","to":f,"evidence":{"n":n,"divisors":divisors,"complete_factorization":False}})
    for i,(a,x,lo,hi) in enumerate(bounds):
        for b,y,l,h in bounds[i+1:]:
            if x==y:continue
            if hi<=l:edges.append({"from":a,"relation":"strictly-less-than-by-disjoint-bounds","to":b})
            elif h<=lo:edges.append({"from":b,"relation":"strictly-less-than-by-disjoint-bounds","to":a})
    nodes.sort(key=lambda x:x["id"]);edges.sort(key=digest)
    require(len(nodes)<=36 and len(edges)<=700,"graph budget")
    body={"schema":"inpinity.mathematical-graph.v1","genesis_root":p.ROOT,"selection_sha256":selection_pin,
          "certificates":records,"nodes":nodes,"edges":edges,"all_selected_certificates_recomputed":True,
          "inferred_unverified_relations":False,"model_weights_mutated":False,"economic_rights":False,"production_authorized":False}
    return {"body":body,"graph_sha256":digest(body)}

def run(home,selection_path,selection_pin):
    p=_scripts()
    return build(home,p.w.read(selection_path,65536),selection_pin)
