"""Read-only Pyramid Lab: existing numeral encodings and canonical slot paths."""
from math import isqrt
from knowledge import learning_core, links, research
from knowledge.alignment_numbers import masks, count, SOURCES, ROWS
from knowledge.alignment_paths import layout, allowed, MODES
from knowledge_search import search
from linguistics.numeral_systems import encode
from pyramid_language import commitment, load_genesis

SYSTEMS = {"de":"latin-ordinal", "en":"latin-ordinal", "la":"latin-ordinal",
           "he":"he", "el":"gr", "grc":"gr", "ru":"russian-ordinal"}
PATHS = (*MODES, "stream")
MAX_WORDS = 24


def coordinate(slot):
    row = isqrt(slot-1)+1
    pos = slot-(row-1)**2
    return {"slot":slot, "row":row, "position":pos, "column":pos-row,
            "mirror_position":2*row-pos, "mirror_slot":(row-1)**2+2*row-pos}


def vocabulary(core, graph):
    """Active uncontested local records, not dictionary-wide or exam mining."""
    items = {}
    def add(language, word):
        if language not in SYSTEMS or not isinstance(word,str) or not 1<=len(word)<=64:
            return
        try:
            enc = encode(word,SYSTEMS[language])
        except (ValueError, KeyError):
            return
        items[(language,word)] = {"language":language,"word":word,
                                 "system":SYSTEMS[language],"encoding":enc}
    for key, sources in core.active.items():
        if len(core.labels(key)) == 1:
            for uid in sources.values():
                item=core.events[uid]
                add(item["language"],item["word"])
    for row in graph.query()["links"]:
        if row["stance"]=="supports" and not row["contested"]:
            add(row["language"],row["subject"])
            if row["predicate"]=="script_form":
                add(row["target_language"],row["value"])
    return [items[k] for k in sorted(items)]


def board(pi,phi,rows):
    pairs=list(zip(map(int,pi[:rows**2]),map(int,phi[:rows**2])))
    if len(pairs)!=rows**2:
        raise ValueError("incomplete board")
    result={}
    for mode in PATHS:
        order,spans=(range(rows**2),((0,rows**2),)) if mode=="stream" else layout(rows,mode)
        result[mode]=(masks(pairs[i] for i in order),spans)
    return result


def examine(pi,phi,rows,tables,term,with_samples=True):
    if not isinstance(term,str) or not 1<=len(term)<=384 or not term.isascii() or not term.isdigit():
        raise ValueError("invalid decimal target")
    results=[]
    for mode,(tables_by_source,spans) in tables.items():
        starts=allowed(spans,len(term))
        windows=sum(max(0,length-len(term)+1) for _,length in spans)
        for reverse in (False,True):
            digits=tuple(map(int,term[::-1] if reverse else term))
            for idx,source in enumerate(SOURCES):
                hits=count(tables_by_source[idx],digits,starts)
                sample=[]
                if hits and with_samples:
                    for m in search(pi,phi,term,rows=rows,mode=mode,source=source,reverse=reverse,limit=1):
                        sample.append(dict(m,coordinates=[dict(coordinate(s),pi=int(pi[s-1]),phi=int(phi[s-1])) for s in m["slots"]]))
                    if not sample:
                        raise ValueError("path count mismatch")
                results.append(dict(mode=mode,source=source,reverse=reverse,hits=hits,windows=windows,sample=sample))
    return results


def build(core,graph,pi,phi,word=None,system=None,digits=None,rows=ROWS):
    if type(rows) is not int or not 1<=rows<=ROWS:
        raise ValueError("invalid row budget")
    if word is not None and digits is not None:
        raise ValueError("choose word or digits")
    if system is not None and word is None:
        raise ValueError("system requires word")
    if word is not None and (not isinstance(word,str) or not 1<=len(word)<=64
                             or system not in set(SYSTEMS.values())):
        raise ValueError("invalid word or numeral system")
    if digits is not None and (not isinstance(digits,str) or not 1<=len(digits)<=384
                               or not digits.isascii() or not digits.isdigit()):
        raise ValueError("invalid decimal target")
    tables=board(pi,phi,rows)
    known=vocabulary(core,graph)
    mode="word" if word is not None else "digits" if digits is not None else "discover"
    if mode=="word":
        candidates=[{"word":word,"system":system,"encoding":encode(word,system)}]
    elif mode=="digits":
        candidates=[item for item in known if digits in
                    (str(item["encoding"]["sum"]),item["encoding"]["digits"])]
    else:
        candidates=known[:MAX_WORDS]
    total_candidates=len(candidates)
    candidates=candidates[:MAX_WORDS]
    targets={}
    for item in candidates:
        enc=item["encoding"]
        for field in ("sum","digits"):
            term=str(enc[field])
            if mode=="digits" and term!=digits:
                continue
            targets.setdefault(term,[]).append({"word":item["word"],"system":item["system"],
                                               "language":item.get("language"),"field":field})
    if mode=="digits":
        targets.setdefault(digits,[])
    results=[]
    for term, origins in sorted(targets.items()):
        paths=examine(pi,phi,rows,tables,term,with_samples=(mode!="discover"))
        if mode=="discover":
            hit=next((p for p in paths if p["hits"]),None)
            if hit:
                m=next(search(pi,phi,term,rows=rows,mode=hit["mode"],source=hit["source"],
                              reverse=hit["reverse"],limit=1))
                hit["sample"]=[dict(m,coordinates=[dict(coordinate(s),pi=int(pi[s-1]),phi=int(phi[s-1])) for s in m["slots"]])]
        results.append({"digits":term,"origins":origins,"paths":paths})
    return {"schema":1,"kind":"inpinity-pyramid-lab","mode":mode,"rows":rows,"slots":rows**2,
            "lesson_head":core.head,"link_head":graph.head,"prefix_sha256":commitment([pi[:rows**2],phi[:rows**2]]),
            "known_vocabulary_count":len(known),"candidate_count":len(candidates),
            "discovery_truncated":(mode=="discover" and len(known)>MAX_WORDS) or total_candidates>MAX_WORDS,
            "words":candidates,"results":results,"source_options":list(SOURCES),
            "path_options":list(PATHS),"statistical_control":"not_run; descriptive counts only",
            "learning_mutated":False,"consensus_mutated":False,"reward_reserved":False,
            "privacy":"local_only; numeric hits are hypotheses, not semantic evidence"}


def run(path,word=None,system=None,digits=None):
    core=learning_core.transact(path)[0]
    graph=links.load(path.with_name("links.sqlite"))
    pi,phi=load_genesis()
    if commitment([pi[:ROWS**2],phi[:ROWS**2]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    result=build(core,graph,pi,phi,word,system,digits)
    learning_core.transact(path,expected=core.head)
    links.load(path.with_name("links.sqlite"),expected=graph.head)
    return dict(result,report_sha256=commitment(result))
