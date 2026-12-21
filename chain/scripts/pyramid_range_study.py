"""Complete-row extension commitments and V1 rarity over pinned supplied digits."""
import hashlib
from block_evidence import ROOT,require,digest
from genesis_guard import reference as merkle
from native_row_economy import coordinate,MAX
from rarity_lab import BASE
import re

SCHEMA="inpinity.pyramid-range.study.v1"
POLICY="v1.0-axis-neutral"
MAX_RANGE=100000
def sha(data):return hashlib.sha256(data).hexdigest()
def hexhash(v):
    require(type(v) is str and re.fullmatch("[a-f0-9]{64}",v),"digest")
    return v
def make(first,last,pi,phi,previous,source):
    a=coordinate(first);b=coordinate(last)
    n=last-first+1
    require(first>1000000 and a["position"]==1 and b["position"]==b["width"] and 1<=n<=MAX_RANGE,"complete extension rows required")
    require(type(pi) is bytes and type(phi) is bytes and len(pi)==len(phi)==n and pi.isdigit() and phi.isdigit(),"range digits")
    hexhash(previous);hexhash(source)
    def leaves():
        for i in range(n):
            c=coordinate(first+i)
            yield merkle.slot_leaf_hash(c["row"],c["position"],pi[i]-48,phi[i]-48)
    return {"schema":SCHEMA,"genesis_root":ROOT,"previous":previous,"first":first,"last":last,
            "first_row":a["row"],"last_row":b["row"],"digit_offset":first-2,"count":n,
            "pi_sha256":sha(pi),"phi_sha256":sha(phi),"range_root":merkle.merkle_root(leaves(),expected_leaf_count=n).hex(),
            "leaf_encoding":"inpinity.slot.v1","rarity_policy":POLICY,"source_sha256":source,"context":"complete_same_row"}

def verify_chain(ranges,pin):
    require(type(ranges) is list and 1<=len(ranges)<=64,"range count")
    previous=ROOT;last=1000000;total=0
    for m,pi,phi in ranges:
        require(m["first"]==last+1 and m["previous"]==previous,"range gap or fork")
        total+=m["count"];require(total<=MAX_RANGE,"verification budget")
        require(make(m["first"],m["last"],pi,phi,previous,m["source_sha256"])==m,"range commitment mismatch")
        previous=digest(m);last=m["last"]
    require(previous==hexhash(pin),"external range pin")
    return last

def row_score(row,position,pi,phi):
    width=2*row-1
    require(type(row) is int and row>0 and type(position) is int and 1<=position<=width
            and type(pi) is bytes and type(phi) is bytes and len(pi)==len(phi)==width and pi.isdigit() and phi.isdigit(),"complete row")
    i=position-1;j=width-1-i
    p,q=pi[i],phi[i]
    neighbors=[k for k in (i-1,i+1) if 0<=k<width]
    features=(i==j,i!=j and pi[j]==p,i!=j and phi[j]==q,p==q,
              0<i<width-1 and (pi[i-1:i+2] in (b"314",b"141",b"618",b"161") or phi[i-1:i+2] in (b"314",b"141",b"618",b"161")),
              row>1 and i in (0,width-1),
              any(pi[k]==p or phi[k]==q for k in neighbors),
              any(pi[k]==q or phi[k]==p for k in neighbors))
    return sum(w//100 for f,w in zip(features,BASE) if f)

def score(slot,ranges,pin):
    verify_chain(ranges,pin)
    c=coordinate(slot);start=(c["row"]-1)**2+1;end=c["row"]**2
    for m,pi,phi in ranges:
        if m["first"]<=start<=end<=m["last"]:
            i=start-m["first"];j=end-m["first"]+1
            return {"slot":slot,"score":row_score(c["row"],c["position"],pi[i:j],phi[i:j]),
                    "range_pin":pin,"source_authenticated":False,"status":"PIN_VERIFIED_SUPPLIED_DIGITS"}
    return {"slot":slot,"score":None,"status":"UNVERIFIED","source_authenticated":False}
