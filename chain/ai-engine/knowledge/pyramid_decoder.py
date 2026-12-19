"""Exact local dictionary decoding of explicitly selected Genesis slots."""
from contextlib import closing
from itertools import product
from pathlib import Path
import re

from knowledge import numeric_index as ni, indexed_pyramid as ip, pyramid_lab as lab, research
from knowledge.pyramid_word_context import letters
from pyramid_language import commitment, load_genesis

LANGUAGES=("de","en","la","he","el","grc","ru")
DEFAULT_LANGUAGES=("de","grc","he")
MODES=("pi","phi","hybrid")
MAX_SLOTS=32
MAX_BRANCHES=12
DISPLAY=8
CHUNK=200


def parse_slots(value):
    if not isinstance(value,str) or len(value)>MAX_SLOTS*8 or not re.fullmatch(r"[1-9][0-9]{0,6}(,[1-9][0-9]{0,6})*",value):
        raise ValueError("invalid slot list")
    return [int(s) for s in value.split(",")]


def validate(slots,rows,mode,languages):
    if (type(rows) is not int or not 1<=rows<=1000 or not isinstance(slots,(list,tuple))
            or not 1<=len(slots)<=MAX_SLOTS or
            any(type(s) is not int or not 1<=s<=rows**2 for s in slots)
            or len(set(slots))!=len(slots)):
        raise ValueError("select 1 to 32 distinct Genesis slots")
    if mode not in MODES:
        raise ValueError("invalid source mode")
    if (not isinstance(languages,(list,tuple)) or not 1<=len(languages)<=3 or
            any(l not in LANGUAGES for l in languages) or len(set(languages))!=len(languages)):
        raise ValueError("invalid decoder languages")


def candidates(pi,phi,slots,mode):
    choices=[]
    for s in slots:
        a,b=pi[s-1],phi[s-1]
        if a not in "0123456789" or b not in "0123456789":
            raise ValueError("invalid Genesis digit")
        choices.append((a,) if mode=="pi" else (b,) if mode=="phi" else tuple(sorted({a,b})))
    branches=sum(len(c)>1 for c in choices)
    if branches>MAX_BRANCHES:
        raise ValueError("hybrid selection exceeds 12 differing slots; shorten path or use Pi/Phi only")
    return sorted("".join(c) for c in product(*choices))


def sample(pi,phi,slots,code,mode,reverse):
    sources=[]
    for s,d in zip(slots,code):
        a=mode!="phi" and pi[s-1]==d
        b=mode!="pi" and phi[s-1]==d
        if not (a or b):
            raise ValueError("invalid decoder match")
        sources.append("both" if a and b else "pi" if a else "phi")
    return dict(slots=list(slots),sources=sources,target=code,mode="manual",reverse=reverse,
                coordinates=[dict(lab.coordinate(s),pi=int(pi[s-1]),phi=int(phi[s-1])) for s in slots])


def lookup_codes(index,source,codes):
    found=[]
    for start in range(0,len(codes),CHUNK):
        chunk=codes[start:start+CHUNK]
        sql="SELECT DISTINCT digits FROM codes WHERE source=? AND digits IN ("+",".join("?" for _ in chunk)+") ORDER BY digits"
        found.extend(row[0] for row in index.execute(sql,(source,*chunk)))
    return sorted(found)


def build(dictionary,index,pi,phi,slots,mode="hybrid",languages=DEFAULT_LANGUAGES,rows=1000):
    validate(slots,rows,mode,languages)
    if min(len(pi),len(phi))<rows**2:
        raise ValueError("incomplete Genesis board")
    codes=candidates(pi,phi,slots,mode)
    groups=[]
    for language in languages:
        row=dictionary.execute("SELECT id FROM dictionary_sources WHERE language=? ORDER BY id LIMIT 1",(language,)).fetchone()
        if row is None:
            groups.append(dict(language=language,available=False,reason="no_dictionary_source"))
            continue
        info=ni.source_info(dictionary,language,row[0])
        state=ni.progress(index,info)
        if not state["initialized"]:
            groups.append(dict(language=language,available=False,reason="index_not_built"))
            continue
        directions=[]
        for reverse in (False,True):
            order=list(reversed(slots)) if reverse else list(slots)
            targets=sorted(c[::-1] for c in codes) if reverse else codes
            hits=lookup_codes(index,info["source"],targets)
            results=[]
            for code in hits[:DISPLAY]:
                words,truncated=ip.references(dictionary,index,info,code)
                if not words:
                    raise ValueError("indexed match unavailable")
                results.append(dict(code=code,words=[dict(w,letters=letters(w["word"],w["encoding"])) for w in words],
                                    references_truncated=truncated,sample=sample(pi,phi,order,code,mode,reverse)))
            directions.append(dict(reverse=reverse,matched_codes=len(hits),results=results,truncated=len(hits)>DISPLAY))
        groups.append(dict(info,available=True,index_progress=state,directions=directions))
    report=dict(schema=1,kind="inpinity-pyramid-decoder",rows=rows,slots=list(slots),source_mode=mode,
                selected_coordinates=[dict(lab.coordinate(s),pi=int(pi[s-1]),phi=int(phi[s-1])) for s in slots],
                candidate_codes_per_direction=len(codes),groups=groups,
                prefix_sha256=commitment([pi[:rows**2],phi[:rows**2]]),
                path_scope="manual ordered selection; not a geometric or statistical inference",
                local_only=True,learning_mutated=False,consensus_mutated=False,reward_reserved=False,
                semantic_evidence=False,real_payment=False,source_verified=False)
    return dict(report,report_sha256=commitment(report))


def run(home,slots,mode="hybrid",languages=DEFAULT_LANGUAGES):
    validate(slots,1000,mode,languages)
    pi,phi=load_genesis()
    if commitment([pi[:900],phi[:900]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    home=Path(home)
    with closing(ni.readonly(home/"dictionaries.sqlite")) as d, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as i:
        return build(d,i,pi,phi,slots,mode,languages)
