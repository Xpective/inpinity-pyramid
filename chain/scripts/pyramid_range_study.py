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
    c=coordinate(slot)
    if not ranges:
        require(type(ranges) is list and pin==ROOT,"empty range inventory pin")
        return {"slot":slot,"score":None,"status":"UNVERIFIED","source_authenticated":False}
    verify_chain(ranges,pin)
    start=(c["row"]-1)**2+1;end=c["row"]**2
    for m,pi,phi in ranges:
        if m["first"]<=start<=end<=m["last"]:
            i=start-m["first"];j=end-m["first"]+1
            return {"slot":slot,"score":row_score(c["row"],c["position"],pi[i:j],phi[i:j]),
                    "range_pin":pin,"source_authenticated":False,"status":"PIN_VERIFIED_SUPPLIED_DIGITS"}
    return {"slot":slot,"score":None,"status":"UNVERIFIED","source_authenticated":False}

def cross_vectors():
    """Actual Genesis rows plus explicitly artificial extension rows."""
    artifacts=merkle.load_genesis_artifacts(merkle.DEFAULT_GENESIS_DIR)
    rows=[]
    for row in (1,2,1000,1001,1002):
        width=2*row-1
        if row==1:pi,phi=b"3",b"1"
        elif row<=1000:
            offset=(row-1)**2-1
            pi=artifacts.pi_digits[offset:offset+width];phi=artifacts.phi_digits[offset:offset+width]
        elif row==1001:pi=phi=b"1"*width
        else:
            pi=(b"314159265358979"*width)[:width];phi=(b"161803398874989"*width)[:width]
        samples=sorted({1,min(2,width),row,max(1,width-1),width})
        leaves=(merkle.slot_leaf_hash(row,i+1,p-48,q-48) for i,(p,q) in enumerate(zip(pi,phi)))
        rows.append({"row":row,"pi":pi.decode(),"phi":phi.decode(),"root":merkle.merkle_root(leaves,expected_leaf_count=width).hex(),
                     "scores":[{"position":p,"score":row_score(row,p,pi,phi)} for p in samples],"synthetic":row>1000})
    return rows

CURSOR_SCHEMA="inpinity.range-cursor.study.v1"
def initial_cursor():
    return {"schema":CURSOR_SCHEMA,"genesis_root":ROOT,"last":1000000,"head":ROOT,"segments":0}

def advance(cursor,expected_cursor_pin,manifest,pi,phi,expected_manifest_pin):
    """Bounded append relative to an independently pinned prior cursor.
    The prior cursor must come from verified history, not an unknown peer.
    This is not a trusted on-chain registry or independent digit-source proof.
    """
    require(set(cursor)=={"schema","genesis_root","last","head","segments"} and cursor["schema"]==CURSOR_SCHEMA
            and cursor["genesis_root"]==ROOT and digest(cursor)==hexhash(expected_cursor_pin),"cursor pin")
    last=cursor["last"];c=coordinate(last);hexhash(cursor["head"])
    require(last>=1000000 and c["position"]==c["width"] and type(cursor["segments"]) is int
            and 0<=cursor["segments"]<MAX and (cursor["segments"]!=0 or cursor==initial_cursor()),"cursor bounds")
    require(last<MAX and manifest["first"]==last+1 and manifest["previous"]==cursor["head"],"range gap or fork")
    require(digest(manifest)==hexhash(expected_manifest_pin),"new manifest pin")
    require(make(manifest["first"],manifest["last"],pi,phi,cursor["head"],manifest["source_sha256"])==manifest,"range bytes mismatch")
    return {"schema":CURSOR_SCHEMA,"genesis_root":ROOT,"last":manifest["last"],"head":expected_manifest_pin,"segments":cursor["segments"]+1}

def genesis_score(slot):
    require(type(slot) is int and 1<=slot<=1000000,"Genesis slot")
    artifacts=merkle.load_genesis_artifacts(merkle.DEFAULT_GENESIS_DIR)
    require(merkle.compute_genesis_root(artifacts).hex()==ROOT,"canonical Genesis root")
    c=coordinate(slot);row=c["row"];width=c["width"]
    if row==1:pi,phi=b"3",b"1"
    else:
        offset=(row-1)**2-1
        pi=artifacts.pi_digits[offset:offset+width];phi=artifacts.phi_digits[offset:offset+width]
    return {"slot":slot,"score":row_score(row,c["position"],pi,phi),"range_pin":ROOT,
            "source_authenticated":False,"status":"GENESIS_BYTES_ROOT_VERIFIED"}
