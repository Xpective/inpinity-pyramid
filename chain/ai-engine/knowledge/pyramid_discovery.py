"""Bounded full-Genesis dictionary code discovery, read-only and resumable by cursor."""
from array import array
from contextlib import closing
from pathlib import Path

from knowledge import numeric_index as ni, indexed_pyramid as ip
from knowledge import pyramid_scan as ps, pyramid_lab as lab, pyramid_patterns as pp, research
from knowledge.pyramid_word_context import letters
from knowledge_search import paths
from pyramid_language import commitment, load_genesis

PAGE=64
MIN_CODE=4
MAX_CODE=128
POLICY="full-pyramid-discovery-v1"


def start_mask(spans,width,size):
    """Build allowed-start bitset in linear space without huge per-slot integers."""
    buf=bytearray((size+7)//8)
    for start,length in spans:
        end=start+length-width+1
        if end<=start:
            continue
        first,last=(start+7)//8,end//8
        if first>=last:
            for i in range(start,end):
                buf[i//8]|=1<<(i%8)
        else:
            if start%8:
                buf[start//8]|=(255<<(start%8))&255
            buf[first:last]=b"\xff"*(last-first)
            if end%8:
                buf[last]|=(1<<(end%8))-1
    return int.from_bytes(buf,"little")


def packed(pi,phi,rows,mode):
    size=rows**2
    order=array("I")
    spans=[]
    seen=bytearray(size)
    a=[bytearray((size+7)//8) for _ in range(10)]
    b=[bytearray((size+7)//8) for _ in range(10)]
    chains=pp.zigzag_paths(rows,mode) if mode in pp.ZIGZAG else paths(rows,mode)
    for chain in chains:
        spans.append((len(order),len(chain)))
        for slot in chain:
            if not 0<=slot<size or seen[slot]:
                raise ValueError("invalid layout partition")
            seen[slot]=1
            byte,bit=divmod(len(order),8)
            mask=1<<bit
            a[pi[slot]-48][byte]|=mask
            b[phi[slot]-48][byte]|=mask
            order.append(slot)
    if len(order)!=size:
        raise ValueError("incomplete layout")
    p,f=([int.from_bytes(v,"little") for v in group] for group in (a,b))
    return order,spans,(p,f,[x|y for x,y in zip(p,f)])


def match_bits(table,digits,starts):
    for i,d in enumerate(digits):
        starts &= table[d]>>i
        if not starts:
            break
    return starts


def batch(pi,phi,codes,rows=1000):
    if type(rows) is not int or not 1<=rows<=1000:
        raise ValueError("invalid rows")
    size=rows**2
    if any(not isinstance(s,str) or len(s)<size or not s[:size].isascii()
           or not s[:size].isdigit() for s in (pi,phi)):
        raise ValueError("invalid board")
    if len(codes)>PAGE or len(set(codes))!=len(codes) or any(
        not ip.valid_code(c,MIN_CODE,MAX_CODE) for c in codes):
        raise ValueError("invalid code batch")
    results={c:[] for c in codes}
    if not codes:
        return results
    p,f=pi[:size].encode("ascii"),phi[:size].encode("ascii")
    widths=sorted({len(c) for c in codes})
    for mode in ps.MODES:
        order,spans,tables=packed(p,f,rows,mode)
        starts={w:start_mask(spans,w,size) for w in widths}
        windows={w:starts[w].bit_count() for w in widths}
        for code in codes:
            for reverse in (False,True):
                digits=tuple(map(int,code[::-1] if reverse else code))
                for i,source in enumerate(ps.SOURCES):
                    hits=match_bits(tables[i],digits,starts[len(code)])
                    sample=[]
                    if hits:
                        offset=(hits&-hits).bit_length()-1
                        section=order[offset:offset+len(code)]
                        if reverse:
                            section=section[::-1]
                        choices=[]
                        for slot,d in zip(section,code):
                            a=source!="phi" and pi[slot]==d
                            b=source!="pi" and phi[slot]==d
                            if not (a or b):
                                raise ValueError("sample mismatch")
                            choices.append("both" if a and b else "pi" if a else "phi")
                        sample=[dict(slots=[s+1 for s in section],sources=choices,
                                     target=code,mode=mode,reverse=reverse,
                                     coordinates=[dict(lab.coordinate(s+1),pi=int(pi[s]),phi=int(phi[s]))
                                                  for s in section])]
                    results[code].append(dict(mode=mode,source=source,reverse=reverse,
                                               hits=hits.bit_count(),windows=windows[len(code)],sample=sample))
        del order,spans,tables,starts,windows
    return results


def scope(index,info,pi,phi,rows=1000):
    state=ni.progress(index,info)
    if not state["initialized"]:
        raise ValueError("build numeric index first")
    prefix=commitment([pi[:rows**2],phi[:rows**2]])
    binding=commitment([POLICY,info,state,prefix,rows,MIN_CODE,MAX_CODE,PAGE])
    return state,prefix,binding


def build(dictionary,index,info,pi,phi,after_code="",snapshot=None,rows=1000):
    if type(rows) is not int or not 1<=rows<=1000:
        raise ValueError("invalid rows")
    if after_code!="" and not ip.valid_code(after_code,MIN_CODE,MAX_CODE):
        raise ValueError("invalid cursor")
    state,prefix,binding=scope(index,info,pi,phi,rows)
    if (after_code and snapshot is None) or (snapshot is not None and snapshot!=binding):
        raise ValueError("index progress or source changed; restart discovery")
    page=index.execute(
        "SELECT digits,count(*) FROM codes WHERE source=? AND digits>? AND length(digits) BETWEEN ? AND ? GROUP BY digits ORDER BY digits LIMIT ?",
        (info["source"],after_code,MIN_CODE,MAX_CODE,PAGE+1)).fetchall()
    more=len(page)>PAGE
    page=page[:PAGE]
    matches=batch(pi,phi,[c for c,_ in page],rows)
    found=[]
    for code,n in page:
        positive=[q for q in matches[code] if q["hits"]]
        if not positive:
            continue
        words,truncated=ip.references(dictionary,index,info,code)
        words=[dict(w,letters=letters(w["word"],w["encoding"])) for w in words]
        # Prefer pure source examples; overlapping query counts are not unique paths.
        best=min(positive,key=lambda q:(q["source"]=="hybrid",ps.MODES.index(q["mode"]),q["reverse"],q["source"]))
        found.append(dict(code=code,indexed_entries=n,words=words,references_truncated=truncated,
                          positive_queries=len(positive),sample=best["sample"][0],
                          paths=[{k:v for k,v in q.items() if k!="sample"} for q in positive]))
    found.sort(key=lambda r:(-len(r["code"]),r["code"]))
    report=dict(info,schema=1,kind="inpinity-pyramid-discovery",research_policy=POLICY,
                rows=rows,slots=rows**2,index_progress=state,index_snapshot=binding,prefix_sha256=prefix,
                after_code=after_code,next_after_code=page[-1][0] if more else None,
                scanned_codes=len(page),matched_codes=len(found),
                matched_index_entries=sum(r["indexed_entries"] for r in found),
                path_queries=len(page)*42,code_length_range=[MIN_CODE,MAX_CODE],
                results=found,selection="lexicographic page; matches displayed longest first",
                path_scope="one representative sample per matched code; query counts may overlap",
                statistical_control="not_run; descriptive screening only",
                local_only=True,learning_mutated=False,consensus_mutated=False,
                reward_reserved=False,semantic_evidence=False,source_verified=False)
    return dict(report,report_sha256=commitment(report))


def run(home,language,source=None,after_code="",snapshot=None):
    pi,phi=load_genesis()
    if commitment([pi[:900],phi[:900]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    home=Path(home)
    with closing(ni.readonly(home/"dictionaries.sqlite")) as dictionary, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as index:
        return build(dictionary,index,ni.source_info(dictionary,language,source),
                     pi,phi,after_code,snapshot)
