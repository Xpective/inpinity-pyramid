"""Bind existing lexical DNA to exact archived Genesis word references."""
from contextlib import closing
import json
from pathlib import Path

from dictionaries.normalization import normalize
from knowledge import numeric_index as ni, pyramid_discovery as pd, pyramid_register as pr
from knowledge import pyramid_word_network as nw, research, word_dna, word_dna_view, pyramid_word_questions
from linguistics.numeral_systems import encode
from pyramid_language import commitment, load_genesis

LIMIT=12
TEXT_LIMIT=600


def short(value):
    return value[:TEXT_LIMIT] if isinstance(value,str) else None


def archived_encoding(node,word):
    """Resolve the existing language policy without rewriting archived encodings."""
    system=ni.SYSTEMS.get(node["language"])
    if system is None:
        raise ValueError("unsupported archived language")
    stored=word["encoding"]
    if ("system" in stored and stored["system"]!=system
            or "system" not in stored and system not in ("he","gr")):
        raise ValueError("archived encoding system mismatch")
    numeric=encode(word["word"],system)
    if (numeric["digits"]!=node["code"] or numeric["sum"]!=stored["sum"]
            or any(k in stored and stored[k]!=numeric.get(k)
                   for k in ("digits","values","letters"))):
        raise ValueError("archived encoding changed")
    # The presentation layer requires a system label even for additive scripts.
    return dict(numeric,system=system)


def source_record(db,node,word,line,digest):
    row=db.execute("""SELECT e.word,e.payload,s.language,s.digest,s.attribution
                      FROM dictionary_entries e JOIN dictionary_sources s ON s.id=e.source
                      WHERE e.source=? AND e.line=?""",(node["source"],line)).fetchone()
    if row is None:
        raise ValueError("archived dictionary reference missing")
    spelling,payload,language,actual_digest,attribution=row
    entry=json.loads(payload)
    if (spelling!=word["word"] or entry["word"]!=spelling or language!=node["language"]
            or actual_digest!=digest):
        raise ValueError("archived dictionary reference changed")
    archived_encoding(node,word)
    senses=[]
    for i,sense in enumerate(entry.get("senses") or []):
        if not isinstance(sense,dict):
            continue
        senses.append(dict(index=i,glosses=[short(g) for g in sense.get("glosses",[]) if isinstance(g,str)][:LIMIT],
                           form_of=[short(t["word"]) for t in sense.get("form_of",[])
                                    if isinstance(t,dict) and isinstance(t.get("word"),str)][:LIMIT]))
        if len(senses)>=LIMIT:
            break
    forms=[short(f["form"]) for f in entry.get("forms",[]) if isinstance(f,dict) and isinstance(f.get("form"),str)]
    translations=[dict(language=t["code"],word=short(t["word"]),sense=short(t.get("sense")))
                  for t in entry.get("translations",[]) if isinstance(t,dict) and
                  isinstance(t.get("code"),str) and isinstance(t.get("word"),str)]
    return dict(source=node["source"],line=line,source_sha256=digest,attribution=attribution,
                word=spelling,language=language,pos=short(entry.get("pos")),
                senses=senses,forms=forms[:LIMIT],translations=translations[:LIMIT],
                etymology=short(entry.get("etymology_text")),payload_sha256=commitment(entry),
                status="source assertion; not independently verified",
                preview_limits=dict(items=LIMIT,characters=TEXT_LIMIT))


def profile(db,node,word,digest):
    lines=word["entry_lines"]
    if not lines or len(lines)>LIMIT+1:
        raise ValueError("invalid archived reference count")
    records=[source_record(db,node,word,line,digest) for line in lines]
    targets=[l for l in nw.LANGUAGES if l!=node["language"]]
    dna=word_dna.build(db,word["word"],node["language"],targets)
    return dict(word=word["word"],language=node["language"],code=node["code"],
                encoding=word["encoding"],letters=word["letters"],sample=node["sample"],
                report_sha256=node["report_sha256"],index_snapshot=node["index_snapshot"],
                source_records=records,dna_sha256=commitment(dna),layer_sha256=dna["layer_sha256"],
                layer_view=word_dna_view.build(dna,archived_encoding(node,word)),
                dna_scope="existing normalized lexical lookup, up to 20 entries; may include other sources",
                context_suggestion=dna["layers"]["context"]["suggestion"])


def compare(first,second):
    """Only direct source-listed references, never inferred equivalence."""
    links=[]
    for a,b in ((first,second),(second,first)):
        for record in a["source_records"]:
            matches=[]
            if a["language"]==b["language"]:
                for s in record["senses"]:
                    if any(normalize(t)==normalize(b["word"]) for t in s["form_of"]):
                        matches.append(dict(kind="form_of",sense_index=s["index"]))
                if any(normalize(t)==normalize(b["word"]) for t in record["forms"]):
                    matches.append(dict(kind="listed_form"))
            else:
                for t in record["translations"]:
                    if t["language"]==b["language"] and normalize(t["word"])==normalize(b["word"]):
                        matches.append(dict(kind="listed_translation",sense=t["sense"]))
            for match in matches:
                links.append(dict(match,first=a["word"],first_language=a["language"],
                                  second=b["word"],second_language=b["language"],
                                  source=record["source"],line=record["line"],
                                  source_sha256=record["source_sha256"],
                                  status="source-listed; sense alignment and ancestry unverified"))
    return links


def find(dictionary,index,register,pi,phi,language,word):
    info=ni.source_info(dictionary,language)
    state,_,binding=pd.scope(index,info,pi,phi)
    pages=pr.catalog(register,binding,language,info["source"])
    matches=[]
    for page in nw.selected_pages(pages,info,word):
        r=pr.load(register,binding,page["after_code"],language,info["source"])
        if r["source_sha256"]!=info["source_sha256"]:
            raise ValueError("archive source digest mismatch")
        for hit in r["results"]:
            for w in hit["words"]:
                if normalize(w["word"])==normalize(word):
                    matches.append((nw.node(r,hit,pi,phi),w))
    # Prefer exact spelling; never silently pick from multiple case variants.
    exact=[pair for pair in matches if pair[1]["word"]==word]
    candidates=exact or matches
    if len(candidates)!=1:
        raise ValueError("word missing or ambiguous in archived code window; use exact spelling")
    node,w=candidates[0]
    return node,profile(dictionary,node,w,info["source_sha256"]),dict(
        language=language,index_snapshot=binding,index_progress=state,
        saved_pages=len(pages),examined_pages=min(len(pages),nw.MAX_PAGES))


def validate(language,word):
    if (language not in nw.LANGUAGES or not isinstance(word,str) or not word.strip()
            or len(word)>64 or not word.isprintable()):
        raise ValueError("invalid lexical query")


def run(home,language,word,related=None,related_language=None):
    validate(language,word)
    if related is None and related_language is not None:
        raise ValueError("related language requires related word")
    other=related_language or language
    if related is not None:
        validate(other,related)
    home=Path(home)
    pi,phi=load_genesis()
    if commitment([pi[:900],phi[:900]])!=research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    with closing(ni.readonly(home/"dictionaries.sqlite")) as d, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as i, \
         closing(ni.readonly(home/"pyramid-discoveries"/"register.sqlite")) as reg:
        a,first,scope=find(d,i,reg,pi,phi,language,word)
        profiles=[first]
        scopes=[scope]
        math=None
        links=[]
        if related is not None:
            b,second,scope2=find(d,i,reg,pi,phi,other,related)
            if (first["language"],first["word"])==(second["language"],second["word"]):
                raise ValueError("choose two distinct words")
            profiles.append(second)
            scopes.append(scope2)
            math=nw.relation(a,b)
            links=compare(first,second)
    report=dict(schema=1,kind="inpinity-pyramid-word-dna",profiles=profiles,scopes=scopes,
                numeric_relation=math,source_listed_relations=links,
                research_questions=pyramid_word_questions.build(profiles,math,links),
                source_verified=False,semantic_evidence=False,
                local_only=True,learning_mutated=False,consensus_mutated=False,
                reward_reserved=False,real_payment=False,
                scope="first two saved pages per current dictionary snapshot; bounded lexical previews",
                interpretation="numeric geometry and source-listed linguistic claims are separate")
    return dict(report,report_sha256=commitment(report))
