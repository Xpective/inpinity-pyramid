"""Read-only join of the local numeric cache and canonical pyramid paths."""
from contextlib import closing
from pathlib import Path

from knowledge import numeric_index as ni, pyramid_lab as lab, dictionary_reverse as dr, research
from linguistics.numeral_systems import encode
from knowledge.pyramid_relations import overlaps
from knowledge_search import search
from pyramid_language import commitment, load_genesis

PAGE = 1000
DISPLAY = 24
REFERENCES = 12


def valid_code(value, minimum=1, maximum=384):
    return isinstance(value,str) and minimum<=len(value)<=maximum and value.isascii() and value.isdigit()


def references(dictionary,index,info,code):
    rows=index.execute("SELECT line,word,total FROM codes WHERE source=? AND digits=? ORDER BY line LIMIT ?",
                       (info["source"],code,REFERENCES+1)).fetchall()
    entries=[]
    for line,word,total in rows[:REFERENCES]:
        original=dictionary.execute("SELECT word FROM dictionary_entries WHERE source=? AND line=?",
                                    (info["source"],line)).fetchone()
        if original!=(word,):
            raise ValueError("indexed dictionary entry changed")
        enc=encode(word,info["system"])
        if enc["digits"]!=code or str(enc["sum"])!=total:
            raise ValueError("indexed encoding mismatch")
        entries.append(dict(line=line,word=word,encoding=enc,code=code,fields=["digits"]))
    return dr.group_entries(entries),len(rows)>REFERENCES


def build(dictionary,index,info,pi,phi,digits=None,after_code="",snapshot=None,rows=30):
    if type(rows) is not int or not 1<=rows<=30:
        raise ValueError("invalid row budget")
    if digits is not None and not valid_code(digits):
        raise ValueError("invalid target")
    if after_code!="" and not valid_code(after_code,dr.MIN_CODE,dr.MAX_CODE):
        raise ValueError("invalid code cursor")
    if digits is not None and after_code:
        raise ValueError("cursor only for discovery")
    state=ni.progress(index,info)
    if not state["initialized"]:
        raise ValueError("build numeric index for this source first")
    prefix=commitment([pi[:rows**2],phi[:rows**2]])
    snapshot_id=commitment([info,state,prefix,"indexed-pyramid-v1"])
    if (after_code and snapshot is None) or (snapshot is not None and snapshot!=snapshot_id):
        raise ValueError("index progress or source changed; restart discovery")
    tables=lab.board(pi,phi,rows)
    report=dict(info,schema=1,kind="inpinity-indexed-pyramid",mode="target" if digits is not None else "discover",
                index_progress=state,index_snapshot=snapshot_id,rows=rows,slots=rows**2,prefix_sha256=prefix,
                learning_mutated=False,consensus_mutated=False,reward_reserved=False,
                source_verified=False,local_only=True,statistical_control="not_run; descriptive screening only")
    if digits is not None:
        lookup=ni.lookup(dictionary,index,info,digits)
        matches=lab.examine(pi,phi,rows,tables,digits)
        # Exact target lookup may return sums as well as full letter codes.
        # Neither match type is treated as semantic evidence.
        report.update(target=digits,dictionary_matches=lookup,paths=matches,
                      geometry=dr.geometry_summary(dr.geometry(pi,phi,rows,digits)))
    else:
        page=index.execute(
            "SELECT digits,count(*) FROM codes WHERE source=? AND digits>? AND length(digits) BETWEEN ? AND ? GROUP BY digits ORDER BY digits LIMIT ?",
            (info["source"],after_code,dr.MIN_CODE,dr.MAX_CODE,PAGE+1)).fetchall()
        more=len(page)>PAGE
        page=page[:PAGE]
        found=[]
        for code,count in page:
            paths=lab.examine(pi,phi,rows,tables,code,with_samples=False)
            positive=[p for p in paths if p["hits"]]
            if positive:
                found.append((code,count,positive))
        examples=[]
        physical={}
        for code,count,positive in sorted(found,key=lambda row:(-len(row[0]),row[0]))[:DISPLAY]:
            p=positive[0]
            m=next(search(pi,phi,code,rows=rows,mode=p["mode"],source=p["source"],
                          reverse=p["reverse"],limit=1))
            sample=dict(m,coordinates=[dict(lab.coordinate(s),pi=int(pi[s-1]),phi=int(phi[s-1]))
                                       for s in m["slots"]])
            refs,truncated=references(dictionary,index,info,code)
            physical[code]=dr.geometry(pi,phi,rows,code)
            examples.append(dict(code=code,indexed_entries=count,words=refs,
                                 references_truncated=truncated,positive_queries=len(positive),
                                 sample=sample,geometry=dr.geometry_summary(physical[code])))
        report.update(after_code=after_code,next_after_code=page[-1][0] if more else None,
                      scanned_codes=len(page),path_queries=30*len(page),matched_codes=len(found),
                      matched_index_entries=sum(row[1] for row in found),
                      display_truncated=len(found)>DISPLAY,results=examples,
                      shared_display_paths=dr.shared_geometry(physical),
                      sample_overlaps=overlaps(examples),
                      overlap_scope="representative displayed paths only; minimum contiguous length three",
                      selection="lexicographic code page; longest matched codes displayed first",
                      geometry_scope="displayed codes only; exact physical chains canonicalized under reversal")
    return dict(report,report_sha256=commitment(report))


def run(home,language,source=None,digits=None,after_code="",snapshot=None):
    pi,phi=load_genesis()
    if commitment([pi[:30**2],phi[:30**2]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    home=Path(home)
    with closing(ni.readonly(home/"dictionaries.sqlite")) as dictionary, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as index:
        info=ni.source_info(dictionary,language,source)
        return build(dictionary,index,info,pi,phi,digits,after_code,snapshot)
