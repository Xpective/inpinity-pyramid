"""Explicit human selection of one archived dictionary sense, with no reward path."""
from contextlib import closing
from pathlib import Path
from knowledge import learning_core, links, immune, numeric_index as ni
from knowledge import pyramid_word_answers as wa, pyramid_word_review as rv
from knowledge import pyramid_word_preflight as pf, pyramid_word_dna as dna
from knowledge import pyramid_word_senses as ws
from knowledge.pyramid_word_questions import reference
from knowledge.pyramid_archive import hash_id
from pyramid_language import commitment


def preview(db,core,graph,answer,review,report,sentence,sense_id):
    hash_id(sense_id)
    current=pf.assess(answer,report)
    rv.validate_preflight(current,answer)
    if review["decision"]!="accepted_proposal" or current!=review["preflight"]:
        raise ValueError("matching accepted review required")
    q=answer["question"]
    if (q["kind"]!="lexical_context" or len(q["words"])!=1 or
            len(report["profiles"])!=1 or reference(report["profiles"][0])!=q["words"][0]):
        raise ValueError("single-word reviewed lexical question required")
    learning_core.checked(sentence,1024)
    if sentence not in answer["answer"]:
        raise ValueError("example must occur verbatim in reviewed answer")
    senses=ws.build(db,core,report,sentence)
    matches=[c for c in senses["candidates"] if c["sense_id"]==sense_id]
    if len(matches)!=1 or matches[0]["excerpt_truncated"]:
        raise ValueError("select a displayed sense with complete gloss excerpt")
    selected=matches[0]
    origin="pyramid-sense-review:"+review["review_sha256"]
    item=dict(id=origin,task="sense",language=senses["language"],word=senses["word"],
              sentence=sentence,label=sense_id,source=origin)
    key=learning_core.validate(item)
    candidate=immune.envelope("lesson",item)
    check=immune.assess(core,graph,candidate,candidate["sha256"])
    if check["decision"]=="duplicate" and core.active.get(key,{}).get(origin)==origin and core.labels(key)=={sense_id}:
        status="already_recorded"
    elif (check["decision"]!="quarantine_for_review" or core.labels(key)
          or set(check["flags"]) & {"prospective_conflict","same_source_revision"}):
        status="blocked_existing_context_or_conflict"
    else:
        status="ready_for_explicit_sense_confirmation"
    r=dict(schema=1,kind="inpinity-pyramid-sense-lesson-preview",status=status,
           question_id=answer["question_id"],answer_sha256=answer["answer_sha256"],
           review_sha256=review["review_sha256"],word_report_sha256=report["report_sha256"],
           sense_report_sha256=senses["report_sha256"],selected_sense=selected,
           candidate=candidate,immune=check,lesson_head=core.head,link_head=graph.head,
           requires_explicit_confirmation=True,local_only=True,source_verified=False,
           learning_mutated=False,consensus_mutated=False,reward_reserved=False,
           real_payment=False,additional_reward_eligible=False)
    return dict(r,preview_sha256=commitment(r))


def run(home,action,qid,aid,rid,language,word,sentence,sense_id,
        expected=None,preview_id=None,confirm=False):
    if action not in ("preview","apply"):
        raise ValueError("invalid sense lesson action")
    for value in (qid,aid,rid,sense_id):
        hash_id(value)
    if action=="apply":
        hash_id(expected)
        hash_id(preview_id)
        if confirm is not True:
            raise ValueError("explicit selected sense confirmation required")
    elif preview_id is not None or confirm:
        raise ValueError("write fields not allowed for preview")
    home=Path(home)
    answer=wa.run(home,"status",qid=qid)["answer_record"]
    if answer is None or answer["answer_sha256"]!=aid:
        raise ValueError("stored answer missing or changed")
    review=rv.run(home,"status",qid,aid)["review_record"]
    if review is None or review["review_sha256"]!=rid:
        raise ValueError("stored review missing or changed")
    report=dna.run(home,language,word)
    path=home/"learning-core"/"lessons.sqlite"
    core=learning_core.transact(path,expected=expected)[0]
    graph=links.load(path.with_name("links.sqlite"))
    with closing(ni.readonly(home/"dictionaries.sqlite")) as db:
        pre=preview(db,core,graph,answer,review,report,sentence,sense_id)
    if action=="preview":
        return pre
    if pre["preview_sha256"]!=preview_id or pre["status"]!="ready_for_explicit_sense_confirmation":
        raise ValueError("sense preview changed or blocked")
    after,changes=learning_core.transact(path,[pre["candidate"]["payload"]],expected=core.head)
    return dict(schema=1,kind="inpinity-pyramid-sense-lesson-result",
                preview_sha256=preview_id,review_sha256=rid,
                lesson=pre["candidate"]["payload"],state=after.state(),
                added=not changes[0]["replayed"],learning_mutated=not changes[0]["replayed"],
                local_only=True,source_verified=False,consensus_mutated=False,
                reward_reserved=False,real_payment=False,additional_reward_eligible=False)
