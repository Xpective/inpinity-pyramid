"""Streaming inclusion proofs compatible with ordered-v1 roots."""
from knowledge.merkle import leaf,parent

def prove(records,index):
    if type(index) is not int or index<0:
        raise ValueError("invalid index")
    peaks=[]
    proof=[]
    selected=None
    count=0
    def merge(a,b):
        x,hit=a
        y,other=b
        if hit:
            proof.append(["right",y.hex()])
        if other:
            proof.append(["left",x.hex()])
        return parent(x,y),hit or other
    for i,record in enumerate(records):
        hit=i==index
        if hit:
            selected=record
        node=(leaf(record),hit)
        level=0
        while level<len(peaks) and peaks[level] is not None:
            node=merge(peaks[level],node)
            peaks[level]=None
            level+=1
        if level==len(peaks):
            peaks.append(node)
        else:
            peaks[level]=node
        count+=1
    if index>=count:
        raise ValueError("index outside tree")
    node=None
    for peak in peaks:
        if peak is not None:
            node=peak if node is None else merge(peak,node)
    return {"record":selected,"index":index,"count":count,"siblings":proof,"root":node[0].hex()}

def verify(proof,root):
    try:
        index,count=proof["index"],proof["count"]
        if type(index) is not int or type(count) is not int or not 0<=index<count:
            return False
        directions=[]
        while count>1:
            k=1<<((count-1).bit_length()-1)
            if index<k:
                directions.append("right")
                count=k
            else:
                directions.append("left")
                index-=k
                count-=k
        if [s[0] for s in proof["siblings"]]!=directions[::-1]:
            return False
        node=leaf(proof["record"])
        for side,digest in proof["siblings"]:
            sibling=bytes.fromhex(digest)
            if len(sibling)!=32:
                return False
            node=parent(sibling,node) if side=="left" else parent(node,sibling)
        return node.hex()==root==proof["root"]
    except (ValueError,TypeError,KeyError,IndexError):
        return False

def dictionary_records(db):
    for row in db.execute("SELECT id,digest,language,attribution FROM dictionary_sources ORDER BY id"):
        yield ["source",*row]
    for row in db.execute("SELECT source,line,word,normalized,payload FROM dictionary_entries ORDER BY source,line"):
        yield ["entry",*row]
