"""Bounded Bitcoin inclusion verifier relative to an independently pinned tip.
Not a full node: no difficulty-transition, UTXO or fork-choice validation.
"""
import hashlib
import re
import struct
from block_evidence import require

MAINNET_LIMIT=0xffff << (8*(0x1d-3))
REGTEST_LIMIT=0x7fffff << (8*(0x20-3))

def hexbytes(s,n=None,maximum=1000000):
    require(type(s) is str and len(s)%2==0 and len(s)<=maximum*2 and re.fullmatch(r"[0-9a-f]*",s),"invalid hex")
    b=bytes.fromhex(s)
    require(n is None or len(b)==n,"wrong byte length")
    return b

def sha2(b):
    return hashlib.sha256(hashlib.sha256(b).digest()).digest()

def op_return(pin):
    return b"\x6a\x20"+hexbytes(pin,32)

class Reader:
    def __init__(self,raw):
        self.raw=raw
        self.i=0
    def take(self,n):
        require(type(n) is int and 0<=n<=len(self.raw)-self.i,"truncated transaction")
        start=self.i
        self.i+=n
        return self.raw[start:self.i]
    def compact(self):
        flag=self.take(1)[0]
        if flag<253:return flag
        n=int.from_bytes(self.take({253:2,254:4,255:8}[flag]),"little")
        require(n>={253:253,254:65536,255:4294967296}[flag],"noncanonical CompactSize")
        return n

def transaction(raw,pin):
    """Parse stripped (non-witness) serialization; never search arbitrary bytes."""
    require(60<=len(raw)<=1000000,"invalid transaction size")
    r=Reader(raw)
    r.take(4)
    count=r.compact()
    require(1<=count<=10000,"invalid inputs or unstripped SegWit transaction")
    for _ in range(count):
        r.take(36);r.take(r.compact());r.take(4)
    count=r.compact()
    require(1<=count<=10000,"invalid outputs")
    matching=[]
    total=0
    for i in range(count):
        value=int.from_bytes(r.take(8),"little")
        total+=value
        require(total<=21000000*100000000,"invalid output value")
        script=r.take(r.compact())
        if script==op_return(pin):
            require(value==0,"anchor output must be zero value")
            matching.append(i)
    r.take(4)
    require(r.i==len(raw) and len(matching)==1,"missing, duplicate or trailing anchor output")
    return sha2(raw),matching[0]

def compact_target(bits,limit):
    exp=bits>>24
    coeff=bits&0x7fffff
    require(not bits&0x800000 and coeff>0 and 1<=exp<=34,"invalid nBits")
    target=coeff << (8*(exp-3)) if exp>=3 else coeff >> (8*(3-exp))
    require(0<target<=limit,"target outside configured PoW limit")
    return target

def merkle(txid,index,count,siblings):
    require(type(index) is int and type(count) is int and 1<=count<=1000000 and 0<=index<count,"invalid Merkle coordinates")
    require(type(siblings) is list and len(siblings)<=20,"invalid branch")
    current=txid
    used=0
    while count>1:
        require(used<len(siblings),"missing sibling")
        s=hexbytes(siblings[used],32)[::-1]
        duplicate=index==count-1 and count%2==1
        require((s==current)==duplicate,"invalid duplicate or padding")
        current=sha2(s+current if index%2 else current+s)
        index//=2
        count=(count+1)//2
        used+=1
    require(used==len(siblings),"extra sibling")
    return current

def verify(proof,pin,*,trusted_tip,network):
    require(network in ("bitcoin-mainnet","bitcoin-regtest-fixture") and proof["network"]==network,"network mismatch")
    hexbytes(trusted_tip,32)
    txid,vout=transaction(hexbytes(proof["stripped_tx"]),pin)
    root=merkle(txid,proof["tx_index"],proof["tx_count"],proof["siblings"])
    headers=proof["headers"]
    require(type(headers) is list and 1<=len(headers)<=2048,"invalid header span")
    limit=MAINNET_LIMIT if network=="bitcoin-mainnet" else REGTEST_LIMIT
    prev=None
    for i,raw in enumerate(headers):
        h=hexbytes(raw,80)
        if i==0:require(h[36:68]==root,"transaction root mismatch")
        else:require(h[4:36]==prev,"broken header ancestry")
        target=compact_target(int.from_bytes(h[72:76],"little"),limit)
        prev=sha2(h)
        require(int.from_bytes(prev,"little")<=target,"invalid proof of work")
    require(prev[::-1].hex()==trusted_tip,"tip not independently pinned")
    return {"network":network,"checkpoint_sha256":pin,"txid":txid[::-1].hex(),"vout":vout,
            "anchor_block":sha2(hexbytes(headers[0],80))[::-1].hex(),"tip":trusted_tip,
            "confirmations_relative_to_tip":len(headers),
            "status":"confirmed_relative_to_trusted_tip" if len(headers)>=6 else "included_relative_to_trusted_tip",
            "canonical_chain_independently_verified":False,"difficulty_rules_verified":False,
            "absolute_finality":False}
