"""Bounded descriptive relations between canonical pyramid slots."""
from contextlib import closing
from itertools import combinations
from pathlib import Path

from knowledge import numeric_index as ni, pyramid_lab as lab, research
from pyramid_language import commitment, load_genesis

FAMILIES = ("mirror", "horizontal", "vertical")
CHANNELS = (("pi","pi"), ("phi","phi"), ("pi","phi"), ("phi","pi"))
OPERATIONS = ("sum", "difference", "product", "concat", "concat_reverse")


def shared_segment(a,b):
    """Longest common contiguous segment, allowing opposite orientation."""
    best = ()
    for other in (tuple(b),tuple(reversed(b))):
        for i,x in enumerate(a):
            for j,y in enumerate(other):
                if x!=y:
                    continue
                n=0
                while i+n<len(a) and j+n<len(other) and a[i+n]==other[j+n]:
                    n+=1
                segment=tuple(a[i:i+n])
                key=min(segment,segment[::-1])
                if len(key)>len(best) or (len(key)==len(best) and key<best):
                    best=key
    return best


def overlaps(examples):
    """Only representative paths from the displayed page, never all hits."""
    result=[]
    for a,b in combinations(examples,2):
        x,y=a["sample"]["slots"],b["sample"]["slots"]
        segment=shared_segment(x,y)
        if len(segment)<3:
            continue
        result.append(dict(codes=[a["code"],b["code"]],
                           words=[[w["word"] for w in c["words"]] for c in (a,b)],
                           shared_slots=list(segment),length=len(segment),
                           path_lengths=[len(x),len(y)],
                           relation="identical" if len(segment)==len(x)==len(y)
                           else "contained" if len(segment)==min(len(x),len(y)) else "partial",
                           sample_only=True))
    return sorted(result,key=lambda r:(-r["length"],r["codes"]))


def slot(row,pos):
    return (row-1)**2+pos


def pairs(rows,family):
    if family not in FAMILIES:
        raise ValueError("invalid pair family")
    for row in range(1,rows+1):
        for pos in range(1,2*row):
            a=slot(row,pos)
            if family=="mirror" and pos<row:
                yield a,slot(row,2*row-pos)
            elif family=="horizontal" and pos<2*row-1:
                yield a,slot(row,pos+1)
            elif family=="vertical" and row<rows:
                yield a,slot(row+1,pos+1)


def calculate(a,b,operation):
    if operation=="sum":
        return str(a+b)
    if operation=="difference":
        return str(abs(a-b))
    if operation=="product":
        return str(a*b)
    if operation=="concat":
        return f"{a}{b}"
    if operation=="concat_reverse":
        return f"{b}{a}"
    raise ValueError("invalid operation")


def arithmetic(pi,phi,target,rows=30):
    if type(rows) is not int or not 1<=rows<=30:
        raise ValueError("invalid row budget")
    if (not isinstance(target,str) or not 1<=len(target)<=4
            or not target.isascii() or not target.isdigit()):
        raise ValueError("invalid arithmetic target")
    if min(len(pi),len(phi))<rows**2:
        raise ValueError("incomplete board")
    digits={"pi":tuple(map(int,pi[:rows**2])),"phi":tuple(map(int,phi[:rows**2]))}
    queries=[]
    for family in FAMILIES:
        windows=list(pairs(rows,family))
        for channels in CHANNELS:
            for op in OPERATIONS:
                hits=0
                samples=[]
                for x,y in windows:
                    a,b=digits[channels[0]][x-1],digits[channels[1]][y-1]
                    if calculate(a,b,op)!=target:
                        continue
                    hits+=1
                    if len(samples)<3:
                        samples.append(dict(slots=[x,y],values=[a,b],
                                            coordinates=[lab.coordinate(x),lab.coordinate(y)]))
                queries.append(dict(family=family,channels=list(channels),operation=op,
                                    windows=len(windows),hits=hits,samples=samples))
    for channel,values in digits.items():
        hits=0
        samples=[]
        for row in range(1,rows+1):
            start,end=(row-1)**2,row**2
            total=sum(values[start:end])
            if str(total)==target:
                hits+=1
                if len(samples)<3:
                    samples.append(dict(row=row,slots=list(range(start+1,end+1)),
                                        values=list(values[start:end]),total=total))
        queries.append(dict(family="row",channels=[channel],operation="row_sum",
                            windows=rows,hits=hits,samples=samples))
    return queries


def build(dictionary,index,info,pi,phi,target,rows=30):
    queries=arithmetic(pi,phi,target,rows)
    state=ni.progress(index,info)
    lookup=ni.lookup(dictionary,index,info,target)
    report=dict(info,schema=1,kind="inpinity-pyramid-arithmetic",target=target,
                rows=rows,slots=rows**2,prefix_sha256=commitment([pi[:rows**2],phi[:rows**2]]),
                index_progress=state,dictionary_matches=lookup,
                queries=queries,query_count=len(queries),
                positive_queries=sum(q["hits"]>0 for q in queries),
                statistical_control="not_run; descriptive screening only",
                learning_mutated=False,consensus_mutated=False,reward_reserved=False,
                local_only=True,source_verified=False)
    return dict(report,report_sha256=commitment(report))


def run(home,language,target,source=None):
    pi,phi=load_genesis()
    if commitment([pi[:30**2],phi[:30**2]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    home=Path(home)
    with closing(ni.readonly(home/"dictionaries.sqlite")) as dictionary, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as index:
        return build(dictionary,index,ni.source_info(dictionary,language,source),pi,phi,target)
