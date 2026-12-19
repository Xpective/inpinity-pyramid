"""Read-only source-addressed sense inventory for an archived Pyramid word."""
from contextlib import closing
import json
from pathlib import Path

from knowledge import learning_core, numeric_index as ni
from knowledge import pyramid_word_dna as dna
from knowledge.pyramid_archive import checked
from pyramid_language import commitment

DISPLAY=32
GLOSS_LIMIT=400


def inventory(db,profile):
    """Use exactly the archived source records, not an unrestricted normalized search."""
    candidates=[]
    seen=set()
    for ref in profile["source_records"]:
        row=db.execute("""SELECT e.word,e.payload,s.language,s.digest
            FROM dictionary_entries e JOIN dictionary_sources s ON s.id=e.source
            WHERE e.source=? AND e.line=?""",(ref["source"],ref["line"])).fetchone()
        if row is None:
            raise ValueError("archived sense source missing")
        spelling,payload,language,digest=row
        entry=json.loads(payload)
        if (spelling!=profile["word"] or spelling!=entry["word"] or spelling!=ref["word"]
                or language!=profile["language"] or language!=ref["language"]
                or digest!=ref["source_sha256"] or commitment(entry)!=ref["payload_sha256"]):
            raise ValueError("archived sense source changed")
        origin=dict(source=ref["source"],line=ref["line"],source_sha256=digest,
                    language=language,word=spelling)
        senses=entry.get("senses") or []
        # Preserve original source indices; preview is intentionally bounded.
        for excerpt in ref["senses"]:
            i=excerpt["index"]
            if type(i) is not int or not 0<=i<len(senses) or not isinstance(senses[i],dict):
                raise ValueError("invalid archived sense reference")
            sense=senses[i]
            original=[g for g in sense.get("glosses",[]) if isinstance(g,str)]
            if excerpt["glosses"]!=[dna.short(g) for g in original][:dna.LIMIT]:
                raise ValueError("archived sense excerpt changed")
            glosses=[g for g in original if g.strip()]
            if not glosses:
                continue
            # Same exact commitment as existing sense_graph.graph.
            sid=commitment(dict(origin=origin,index=i,sense=sense))
            if sid in seen:
                raise ValueError("duplicate sense identity")
            seen.add(sid)
            candidates.append(dict(sense_id=sid,origin=origin,index=i,pos=entry.get("pos"),
                glosses=[g[:GLOSS_LIMIT] for g in glosses[:3]],
                excerpt_truncated=len(glosses)>3 or any(len(g)>GLOSS_LIMIT for g in glosses[:3]),
                payload_sha256=ref["payload_sha256"]))
    return candidates


def build(db,core,report,sentence=None):
    checked(report,"report_sha256")
    if (report["kind"]!="inpinity-pyramid-word-dna" or report["schema"]!=1
            or report["local_only"] is not True or len(report["profiles"])!=1
            or any(report.get(k) is not False for k in ("learning_mutated",
                 "consensus_mutated","semantic_evidence","source_verified","real_payment","reward_reserved"))):
        raise ValueError("single archived word report required")
    p=report["profiles"][0]
    candidates=inventory(db,p)
    prediction=None
    if sentence is not None:
        raw=core.predict("sense",p["language"],p["word"],sentence)
        matches=[c for c in candidates if c["sense_id"]==raw["answer"]]
        prediction=dict(answer=raw["answer"],reason=raw["reason"],
            matches_archived_sense=len(matches)==1,
            matched_sense=matches[0] if len(matches)==1 else None,
            support_count=raw["support_count"])
    r=dict(schema=1,kind="inpinity-pyramid-word-senses",word=p["word"],
        language=p["language"],code=p["code"],word_report_sha256=report["report_sha256"],
        candidates=candidates[:DISPLAY],candidate_count=len(candidates),
        display_truncated=len(candidates)>DISPLAY,sentence=sentence,
        memory_prediction=prediction,lesson_head=core.head,
        scope="bounded archived source senses only; not a complete dictionary inventory",
        local_only=True,source_verified=False,semantic_admitted=False,
        semantic_evidence=False,learning_mutated=False,consensus_mutated=False,
        reward_reserved=False,real_payment=False,requires_human_review=True)
    return dict(r,report_sha256=commitment(r))


def run(home,language,word,sentence=None):
    home=Path(home)
    if sentence is not None:
        learning_core.checked(sentence,1024)
    report=dna.run(home,language,word)
    core=learning_core.transact(home/"learning-core"/"lessons.sqlite")[0]
    with closing(ni.readonly(home/"dictionaries.sqlite")) as db:
        return build(db,core,report,sentence)
