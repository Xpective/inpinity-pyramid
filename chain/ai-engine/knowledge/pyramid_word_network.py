"""Read-only relationships among archived representative exact word paths."""
from collections import Counter
from contextlib import closing
from itertools import combinations
from pathlib import Path
import unicodedata

from knowledge import numeric_index as ni, pyramid_discovery as pd, pyramid_register as pr
from knowledge import research
from knowledge.pyramid_relations import shared_segment
from knowledge.indexed_pyramid import valid_code
from pyramid_language import commitment, load_genesis

LANGUAGES=("de","en","la","he","el","grc","ru")
DEFAULT_LANGUAGES=("de","grc","he")
MAX_LANGUAGES=3
MAX_PAGES=2
DISPLAY=48


def node(report,hit,pi,phi):
    code=hit["code"]
    sample=hit["sample"]
    slots=sample["slots"]
    sources=sample["sources"]
    if (not valid_code(code,pd.MIN_CODE,pd.MAX_CODE) or sample["target"]!=code
            or len(slots)!=len(code) or len(sources)!=len(code)
            or len(set(slots))!=len(slots)):
        raise ValueError("invalid registered path")
    for slot,source,digit in zip(slots,sources,code):
        if (type(slot) is not int or not 1<=slot<=report["slots"] or
                source not in ("pi","phi","both") or
                (source!="phi" and pi[slot-1]!=digit) or
                (source!="pi" and phi[slot-1]!=digit)):
            raise ValueError("registered path disagrees with Genesis")
    words=hit["words"]
    if not words or any(w["encoding"]["digits"]!=code for w in words):
        raise ValueError("registered word code mismatch")
    identity=[report["language"],report["source"],code]
    return dict(id=commitment(["pyramid-word-node-v1",identity]),language=report["language"],
                source=report["source"],code=code,words=[dict(word=w["word"],
                entry_lines=w["entry_lines"],encoding=w["encoding"],letters=w["letters"])
                for w in words],sums=sorted({w["encoding"]["sum"] for w in words}),
                report_sha256=report["report_sha256"],index_snapshot=report["index_snapshot"],
                after_code=report["after_code"],sample=sample)


def numeric(a,b):
    if a==b:
        return "identical"
    if a==b[::-1]:
        return "reversed"
    short,long=sorted((a,b),key=len)
    if len(short)<len(long):
        if short in long:
            return "contained"
        if short[::-1] in long:
            return "reverse_contained"
    return None


def relation(a,b):
    x,y=a["sample"]["slots"],b["sample"]["slots"]
    segment=shared_segment(x,y) if len(set(x)&set(y))>=3 else ()
    geometry=None
    if len(segment)>=3:
        # Keep canonical physical order and separately report the actual reading direction.
        forward=(x.index(segment[0])<x.index(segment[-1]))==(y.index(segment[0])<y.index(segment[-1]))
        av={s:d for s,d in zip(x,a["code"])}
        bv={s:d for s,d in zip(y,b["code"])}
        geometry=dict(kind="identical" if len(segment)==len(x)==len(y) else
                      "contained" if len(segment)==min(len(x),len(y)) else "partial",
                      slots=list(segment),length=len(segment),
                      direction="same" if forward else "opposite",
                      equal_digit_slots=sum(av[s]==bv[s] for s in segment),
                      first_digits="".join(av[s] for s in segment),
                      second_digits="".join(bv[s] for s in segment))
    code_relation=numeric(a["code"],b["code"])
    sums=sorted(set(a["sums"])&set(b["sums"]))
    if not (geometry or code_relation or sums):
        return None
    return dict(first=a["id"],second=b["id"],geometry=geometry,
                code_relation=code_relation,shared_sums=sums,
                cross_language=a["language"]!=b["language"],
                semantic_evidence=False)


def build(reports,pi,phi,rows=1000,word=None):
    if type(rows) is not int or not 1<=rows<=1000 or len(reports)>MAX_LANGUAGES*MAX_PAGES:
        raise ValueError("invalid network scope")
    if min(len(pi),len(phi))<rows**2:
        raise ValueError("incomplete board")
    if word is not None and (not isinstance(word,str) or not 1<=len(word)<=64 or not word.isprintable()):
        raise ValueError("invalid word filter")
    prefix=commitment([pi[:rows**2],phi[:rows**2]])
    nodes={}
    for r in reports:
        if (r["rows"]!=rows or r["slots"]!=rows**2 or r["prefix_sha256"]!=prefix
                or len(r["results"])!=r["matched_codes"] or len(r["results"])>pd.PAGE):
            raise ValueError("incompatible archived report")
        for hit in r["results"]:
            n=node(r,hit,pi,phi)
            if n["id"] in nodes:
                raise ValueError("duplicate language/source/code in network scope")
            nodes[n["id"]]=n
    normalize=lambda s:unicodedata.normalize("NFC",s).casefold()
    focus=None if word is None else {n["id"] for n in nodes.values()
                                    if any(normalize(w["word"])==normalize(word) for w in n["words"])}
    counts=Counter()
    edges=[]
    compared=0
    for a,b in combinations(sorted(nodes.values(),key=lambda n:n["id"]),2):
        if focus is not None and a["id"] not in focus and b["id"] not in focus:
            continue
        compared+=1
        e=relation(a,b)
        if e is None:
            continue
        edges.append(e)
        if e["geometry"]:
            counts["geometry_"+e["geometry"]["kind"]]+=1
        if e["code_relation"]:
            counts["code_"+e["code_relation"]]+=1
        if e["shared_sums"]:
            counts["equal_sum"]+=1
        if e["cross_language"]:
            counts["cross_language"]+=1
    edges.sort(key=lambda e:(-(e["geometry"] or {}).get("length",0),
                             e["code_relation"] is None,not e["cross_language"],
                             e["first"],e["second"]))
    selected=edges[:DISPLAY]
    ids={e[k] for e in selected for k in ("first","second")}
    if focus is not None:
        ids.update(sorted(focus)[:DISPLAY])
    return dict(rows=rows,slots=rows**2,prefix_sha256=prefix,word_filter=word,
                focus_nodes=None if focus is None else len(focus),
                examined_nodes=len(nodes),compared_pairs=compared,relation_count=len(edges),
                relation_counts=dict(sorted(counts.items())),display_truncated=len(edges)>DISPLAY,
                nodes=[nodes[k] for k in sorted(ids)],relations=selected)


def selected_pages(pages, info, word):
    """Match the register's exclusive after_code cursor, including exact boundaries."""
    if not word or len(pages) <= MAX_PAGES:
        return pages[:MAX_PAGES]
    try:
        code = ni.encode(word, info["system"])["digits"]
    except (ValueError, KeyError):
        return pages[:MAX_PAGES]
    from bisect import bisect_left
    pos = bisect_left([p["after_code"] for p in pages], code) - 1
    start = max(0, min(pos, len(pages) - MAX_PAGES))
    return pages[start:start + MAX_PAGES]


def run(home,languages=None,word=None):
    languages=tuple(languages or DEFAULT_LANGUAGES)
    if (not 1<=len(languages)<=MAX_LANGUAGES or len(set(languages))!=len(languages)
            or any(l not in LANGUAGES for l in languages)):
        raise ValueError("invalid network languages")
    home=Path(home)
    pi,phi=load_genesis()
    if commitment([pi[:900],phi[:900]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    reports=[]
    scopes=[]
    with closing(ni.readonly(home/"dictionaries.sqlite")) as dictionary, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as index, \
         closing(ni.readonly(home/"pyramid-discoveries"/"register.sqlite")) as register:
        for language in languages:
            info=ni.source_info(dictionary,language)
            state,_,binding=pd.scope(index,info,pi,phi)
            progress=pr.summary(register,binding)
            pages=pr.catalog(register,binding,language,info["source"])
            for p in selected_pages(pages,info,word):
                reports.append(pr.load(register,binding,p["after_code"],language,info["source"]))
            scopes.append(dict(language=language,source=info["source"],index_snapshot=binding,
                               index_progress=state,saved_pages=progress["pages"],
                               examined_pages=min(len(pages),MAX_PAGES),
                               truncated=len(pages)>MAX_PAGES))
    report=dict(build(reports,pi,phi,word=word),schema=1,kind="inpinity-pyramid-word-network",
                scopes=scopes,report_ids=[r["report_sha256"] for r in reports],
                selection="code window of current snapshot" if word else "first two saved pages per selected current index snapshot",
                geometry_scope="one archived representative path per language/source/code; not all hits",
                statistical_control="not_run; descriptive relationships only",
                local_only=True,learning_mutated=False,consensus_mutated=False,
                reward_reserved=False,semantic_evidence=False,real_payment=False)
    return dict(report,report_sha256=commitment(report))
