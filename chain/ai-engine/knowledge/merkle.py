"""Off-chain ordered Merkle commitments; not the pyramid consensus tree."""
import hashlib
import json

def hash_bytes(data):
    return hashlib.sha256(data).digest()

def leaf(record):
    return hash_bytes(b"\x00"+json.dumps(record,sort_keys=True,ensure_ascii=False,separators=(",",":"),allow_nan=False).encode("utf-8"))

def parent(left,right):
    return hash_bytes(b"\x01"+left+right)

class Accumulator:
    def __init__(self):
        self.peaks=[]
        self.count=0
    def append(self,record):
        node=leaf(record)
        i=0
        while i<len(self.peaks) and self.peaks[i] is not None:
            node=parent(self.peaks[i],node)
            self.peaks[i]=None
            i+=1
        if i==len(self.peaks):
            self.peaks.append(node)
        else:
            self.peaks[i]=node
        self.count+=1
    def root(self):
        node=None
        for peak in self.peaks:
            if peak is not None:
                node=peak if node is None else parent(peak,node)
        return (node if node is not None else hash_bytes(b"")).hex()

def dictionary_root(db):
    acc=Accumulator()
    for row in db.execute("SELECT id,digest,language,attribution FROM dictionary_sources ORDER BY id"):
        acc.append(["source",*row])
    sources=acc.count
    for row in db.execute("SELECT source,line,word,normalized,payload FROM dictionary_entries ORDER BY source,line"):
        acc.append(["entry",*row])
    return {"schema":1,"algorithm":"sha256-ordered-v1","sources":sources,"entries":acc.count-sources,"root":acc.root()}
