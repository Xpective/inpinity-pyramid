"""Hypothetical batched anchor Merkle format; never used for live publication.
Leaf commits the checkpoint height and pin; batch root also commits profile,
first height, and count. Pin/identity must be trusted independently.
"""
import hashlib
import re
import struct
from block_evidence import require, ROOT
from witness_bitcoin import hexbytes

SCHEMA="inpinity.witness-batch.study.v1"
MAX_COUNT=10000

def h(domain,data):
    return hashlib.sha256(("inpinity.witness-batch.study.v1."+domain).encode()+b"\x00"+data).digest()

def profile(network,fingerprint,first,count):
    require(type(network) is str and re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9._-]{0,49}",network),"invalid network")
    require(type(first) is int and first>0 and first%1000==0 and type(count) is int and 1<=count<=MAX_COUNT
            and first+(count-1)*1000<2**63,"invalid batch coordinates")
    n=network.encode("ascii")
    return bytes([len(n)])+n+hexbytes(ROOT,32)+hexbytes(fingerprint,32)+struct.pack(">QI",first,count)

def leaf(height,pin):
    return h("leaf",struct.pack(">Q",height)+hexbytes(pin,32))

def tree(network,fingerprint,first,pins):
    require(type(pins) is list,"invalid pins")
    meta=profile(network,fingerprint,first,len(pins))
    require(len(set(pins))==len(pins),"duplicate checkpoint pin")
    levels=[[leaf(first+i*1000,p) for i,p in enumerate(pins)]]
    while len(levels[-1])>1:
        row=levels[-1]
        levels.append([h("node",row[i]+row[min(i+1,len(row)-1)]) for i in range(0,len(row),2)])
    return h("root",meta+levels[-1][0]).hex(),levels

def prove(network,fingerprint,first,pins,index):
    root,levels=tree(network,fingerprint,first,pins)
    require(type(index) is int and 0<=index<len(pins),"invalid proof index")
    path=[]
    pos=index
    for row in levels[:-1]:
        path.append(row[min(pos^1,len(row)-1)].hex())
        pos//=2
    return {"schema":SCHEMA,"network":network,"fingerprint":fingerprint,"first":first,
            "count":len(pins),"index":index,"pin":pins[index],"siblings":path,"root":root}

def verify(proof,expected_root,*,network,fingerprint,height,pin):
    hexbytes(expected_root,32)
    require(proof["schema"]==SCHEMA and proof["network"]==network and proof["fingerprint"]==fingerprint
            and proof["pin"]==pin and proof["root"]==expected_root,"batch identity mismatch")
    count=proof["count"];first=proof["first"];index=proof["index"]
    meta=profile(network,fingerprint,first,count)
    require(type(index) is int and 0<=index<count and type(height) is int and height==first+1000*index,"wrong checkpoint height")
    path=proof["siblings"]
    require(type(path) is list and len(path)<=14,"invalid path")
    current=leaf(height,pin)
    used=0
    while count>1:
        require(used<len(path),"short path")
        s=hexbytes(path[used],32)
        duplicate=index==count-1 and count%2==1
        require((s==current)==duplicate,"invalid padding")
        current=h("node",s+current if index%2 else current+s)
        count=(count+1)//2;index//=2;used+=1
    require(used==len(path) and h("root",meta+current).hex()==expected_root,"batch root mismatch")
    return True

def demo(pin):
    pins=[pin,hashlib.sha256(b"synthetic-checkpoint-2").hexdigest(),
          hashlib.sha256(b"synthetic-checkpoint-3").hexdigest()]
    proof=prove("fixture","a"*64,1000,pins,0)
    require(verify(proof,proof["root"],network="fixture",fingerprint="a"*64,height=1000,pin=pin),"batch demo failed")
    return {"mode":"SYNTHETIC_BATCH_ONLY","proof":proof,"membership_verified":True,"published":False}
