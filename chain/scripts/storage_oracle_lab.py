"""Offline chunk audit and exact median of supplied independent-source claims."""
import hashlib
import json
from block_evidence import require,digest
from fractions import Fraction

MAX_BYTES=16*1024*1024
CHUNK=65536
def manifest(data):
    require(type(data) is bytes and 0<len(data)<=MAX_BYTES,"data bound")
    return {"schema":"inpinity.storage-manifest.study.v1","size":len(data),"chunk_size":CHUNK,
            "chunks":[hashlib.sha256(data[i:i+CHUNK]).hexdigest() for i in range(0,len(data),CHUNK)],
            "sha256":hashlib.sha256(data).hexdigest()}

def audit(doc,pin,data,challenge):
    require(digest(doc)==pin and manifest(data)==doc,"archive mismatch")
    require(type(challenge) is str and 1<=len(challenge)<=128,"challenge")
    idx=int(hashlib.sha256((pin+":"+challenge).encode()).hexdigest(),16)%len(doc["chunks"])
    return {"manifest_sha256":pin,"sample_index":idx,"sample_hash":doc["chunks"][idx],
            "all_bytes_verified":True,"remote_storage_proven":False,"storage_reward_authorized":False}

def oracle(asset,unit,now,max_age,observations,allowed):
    require(type(asset) is str and 1<=len(asset)<=128 and type(unit) is str and 1<=len(unit)<=64,"asset/unit")
    require(type(now) is int and now>0 and type(max_age) is int and 1<=max_age<=86400 and 3<=len(allowed)<=32,"policy")
    require(len(observations)<=32,"observations")
    seen=set();evidence=set();values=[];stale=[]
    for o in observations:
        require(set(o)=={"source","asset","unit","at","numerator","denominator","evidence"},"fields")
        s=o["source"];require(s in allowed and s not in seen and o["asset"]==asset and o["unit"]==unit,"source/asset replay")
        seen.add(s)
        require(type(o["at"]) is int and 0<o["at"]<=now,"timestamp")
        require(type(o["evidence"]) is str and len(o["evidence"])==64 and bytes.fromhex(o["evidence"]).hex()==o["evidence"],"evidence digest")
        require(o["evidence"] not in evidence,"duplicate evidence")
        evidence.add(o["evidence"])
        for k in ("numerator","denominator"):require(type(o[k]) is int and 0<o[k]<=2**256-1,"rational bound")
        if now-o["at"]>max_age:stale.append(s)
        else:values.append(Fraction(o["numerator"],o["denominator"]))
    values.sort()
    quorum=max(3,2*len(allowed)//3+1)
    median=None
    if len(values)>=quorum:
        n=len(values);median=(values[(n-1)//2]+values[n//2])/2
    return {"status":"CANDIDATE" if median is not None else "INSUFFICIENT_FRESH_SOURCES",
            "median":None if median is None else str(median),"fresh":len(values),"required":quorum,"stale":sorted(stale),
            "source_independence_authenticated":False,"oracle_authenticated":False,"rwa_ownership_verified":False,
            "execution_enabled":False}
