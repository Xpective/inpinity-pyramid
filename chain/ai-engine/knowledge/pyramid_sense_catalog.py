"""Read-only inventory of contrasting source glosses in saved word discoveries."""
from contextlib import closing
from pathlib import Path
from knowledge import numeric_index as ni, pyramid_discovery as pd, pyramid_register as pr
from knowledge import pyramid_word_network as nw, pyramid_word_dna as dna
from knowledge import pyramid_word_senses as ws, research
from pyramid_language import commitment, load_genesis

DISPLAY=8


def catalog(db,reports,pi,phi,rows=1000):
    if type(rows) is not int or not 1<=rows<=1000 or len(reports)>nw.MAX_PAGES:
        raise ValueError("invalid catalog scope")
    if min(len(pi),len(phi))<rows**2:
        raise ValueError("incomplete board")
    prefix=commitment([pi[:rows**2],phi[:rows**2]])
    items=[]
    seen=set()
    examined=0
    for r in reports:
        if (r["rows"]!=rows or r["slots"]!=rows**2 or r["prefix_sha256"]!=prefix
                or len(r["results"])!=r["matched_codes"] or len(r["results"])>pd.PAGE):
            raise ValueError("incompatible archived report")
        for hit in r["results"]:
            n=nw.node(r,hit,pi,phi)
            for w in n["words"]:
                identity=(n["language"],n["source"],n["code"],w["word"])
                if identity in seen:
                    raise ValueError("duplicate archived word")
                seen.add(identity)
                examined+=1
                lines=w["entry_lines"]
                if not lines or len(lines)>dna.LIMIT+1:
                    raise ValueError("invalid archived reference count")
                records=[dna.source_record(db,n,w,line,r["source_sha256"]) for line in lines]
                senses=ws.inventory(db,dict(word=w["word"],language=n["language"],source_records=records))
                # Distinct text excerpts are review candidates, not proof of distinct meanings.
                groups={}
                for s in senses[:ws.DISPLAY]:
                    if not s["excerpt_truncated"]:
                        key=tuple(" ".join(g.casefold().split()) for g in s["glosses"])
                        groups.setdefault(key,s)
                if len(groups)>=2:
                    items.append(dict(word=w["word"],language=n["language"],code=n["code"],
                        sample=n["sample"],report_sha256=n["report_sha256"],
                        index_snapshot=n["index_snapshot"],sense_count=len(senses),
                        distinct_complete_excerpt_count=len(groups),
                        examples=list(groups.values())[:3]))
    items.sort(key=lambda i:(-i["distinct_complete_excerpt_count"],i["word"],i["code"]))
    return dict(examined_words=examined,matching_words=len(items),
                display_truncated=len(items)>DISPLAY,items=items[:DISPLAY])


def run(home,languages=None):
    languages=tuple(languages or nw.DEFAULT_LANGUAGES)
    if not 1<=len(languages)<=nw.MAX_LANGUAGES or len(set(languages))!=len(languages) or any(
            l not in nw.LANGUAGES for l in languages):
        raise ValueError("invalid catalog languages")
    home=Path(home)
    pi,phi=load_genesis()
    if commitment([pi[:900],phi[:900]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    groups=[]
    with closing(ni.readonly(home/"dictionaries.sqlite")) as db, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as index, \
         closing(ni.readonly(home/"pyramid-discoveries"/"register.sqlite")) as reg:
        for language in languages:
            info=ni.source_info(db,language)
            state,_,binding=pd.scope(index,info,pi,phi)
            pages=pr.catalog(reg,binding,language,info["source"])
            reports=[pr.load(reg,binding,p["after_code"],language,info["source"])
                     for p in pages[:nw.MAX_PAGES]]
            if any(r["source_sha256"]!=info["source_sha256"] for r in reports):
                raise ValueError("archive source digest mismatch")
            groups.append(dict(language=language,source=info["source"],index_snapshot=binding,
                index_complete=state["complete"],saved_pages=len(pages),
                examined_pages=len(reports),**catalog(db,reports,pi,phi)))
    r=dict(schema=1,kind="inpinity-pyramid-sense-catalog",groups=groups,
           scope="first two saved pages per current dictionary snapshot; bounded source excerpts",
           interpretation="different source gloss texts are candidates for human disambiguation, not verified distinct senses",
           local_only=True,learning_mutated=False,consensus_mutated=False,
           source_verified=False,semantic_evidence=False,reward_reserved=False,real_payment=False)
    return dict(r,report_sha256=commitment(r))
