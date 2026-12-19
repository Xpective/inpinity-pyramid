"""Explicit exact target scan over the full canonical Genesis board."""
import re
from pathlib import Path
from knowledge import pyramid_lab as lab, pyramid_patterns as pp, research
from knowledge import pyramid_word_context as wc, learning_core, links
from knowledge_search import paths
from pyramid_language import commitment, load_genesis

MAX_ROWS=1000
MAX_DIGITS=128
MODES=(*lab.PATHS,*pp.ZIGZAG)
SOURCES=("pi","phi","hybrid")


def validate(target):
    if (not isinstance(target,str) or not 1<=len(target)<=MAX_DIGITS
            or not target.isascii() or not target.isdigit()):
        raise ValueError("exact scan requires 1–128 ASCII digits")


def pattern(target,source):
    """Each byte encodes one ordered pair 10*pi+phi; lookahead counts overlaps."""
    pieces=[]
    for d in map(int,target):
        valid=[10*a+b for a in range(10) for b in range(10)
               if (source!="phi" and a==d) or (source!="pi" and b==d)]
        pieces.append(b"["+b"".join(("\\x%02x"%v).encode("ascii") for v in valid)+b"]")
    return re.compile(b"(?="+b"".join(pieces)+b")")


def scan(pi,phi,target,rows=MAX_ROWS):
    validate(target)
    if type(rows) is not int or not 1<=rows<=MAX_ROWS:
        raise ValueError("invalid row budget")
    size=rows**2
    if any(not isinstance(s,str) or len(s)<size or not s[:size].isascii()
           or not s[:size].isdigit() for s in (pi,phi)):
        raise ValueError("invalid Genesis board")
    board=bytes(10*(a-48)+b-48 for a,b in zip(pi[:size].encode("ascii"),phi[:size].encode("ascii")))
    plans=[(reverse,source,pattern(target[::-1] if reverse else target,source))
           for reverse in (False,True) for source in SOURCES]
    results=[]
    for mode in MODES:
        counts=[0]*len(plans)
        samples=[[] for _ in plans]
        windows=0
        chains=pp.zigzag_paths(rows,mode) if mode in pp.ZIGZAG else paths(rows,mode)
        for chain in chains:
            width=len(target)
            if len(chain)<width:
                continue
            windows+=len(chain)-width+1
            data=bytes(board[i] for i in chain)
            for k,(reverse,source,regex) in enumerate(plans):
                for match in regex.finditer(data):
                    counts[k]+=1
                    if samples[k]:
                        continue
                    section=chain[match.start():match.start()+width]
                    if reverse:
                        section=section[::-1]
                    selected=[]
                    coords=[]
                    for i,d in zip(section,target):
                        a=source!="phi" and pi[i]==d
                        b=source!="pi" and phi[i]==d
                        if not (a or b):
                            raise ValueError("sample mismatch")
                        selected.append("both" if a and b else "pi" if a else "phi")
                        coords.append(dict(lab.coordinate(i+1),pi=int(pi[i]),phi=int(phi[i])))
                    samples[k].append(dict(slots=[i+1 for i in section],sources=selected,
                                           target=target,mode=mode,reverse=reverse,coordinates=coords))
        for k,(reverse,source,_) in enumerate(plans):
            results.append(dict(mode=mode,source=source,reverse=reverse,windows=windows,
                                hits=counts[k],sample=samples[k]))
    return results


def run(home,target):
    validate(target)
    home=Path(home)
    pi,phi=load_genesis()
    if commitment([pi[:30**2],phi[:30**2]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    paths_report=scan(pi,phi,target)
    known=[]
    ledger=home/"learning-core"/"lessons.sqlite"
    graph_path=ledger.with_name("links.sqlite")
    if ledger.is_file() and graph_path.is_file():
        core=learning_core.transact(ledger)[0]
        graph=links.load(graph_path)
        for item in lab.vocabulary(core,graph):
            fields=[f for f in ("digits","sum") if str(item["encoding"][f])==target]
            if fields and len(known)<lab.MAX_WORDS:
                known.append(dict(item,fields=fields))
        learning_core.transact(ledger,expected=core.head)
        links.load(graph_path,expected=graph.head)
    context=None
    if (home/"dictionaries.sqlite").is_file() and (home/"numeric-index"/"index.sqlite").is_file():
        context=wc.run(home,target)
    report=dict(schema=1,kind="inpinity-pyramid-scan",target=target,rows=MAX_ROWS,slots=MAX_ROWS**2,
                prefix_sha256=commitment([pi[:MAX_ROWS**2],phi[:MAX_ROWS**2]]),
                paths=paths_report,query_count=len(paths_report),known_words=known,
                word_context=context,statistical_control="not_run; descriptive screening only",
                local_only=True,learning_mutated=False,consensus_mutated=False,
                reward_reserved=False,semantic_evidence=False)
    return dict(report,report_sha256=commitment(report))
