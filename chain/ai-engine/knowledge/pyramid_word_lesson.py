"""Explicit operator transfer of one source-listed POS lesson into the existing core."""
from pathlib import Path
from knowledge import learning_core, links, immune
from knowledge import pyramid_word_answers as wa, pyramid_word_review as rv
from knowledge import pyramid_word_preflight as pf, pyramid_word_dna as dna
from knowledge.pyramid_word_questions import reference
from knowledge.pyramid_archive import checked, hash_id
from pyramid_language import commitment


def proposal(answer,review,report,sentence):
    checked(review,"review_sha256")
    if review["decision"]!="accepted_proposal" or review["origin"]!="local_operator_attestation":
        raise ValueError("accepted human review required")
    current=pf.assess(answer,report)
    rv.validate_preflight(current,answer)
    if current!=review["preflight"]:
        raise ValueError("reviewed research report changed")
    q=answer["question"]
    if q["kind"]!="lexical_context" or len(q["words"])!=1:
        raise ValueError("only lexical context questions are supported in POS transfer V1")
    profiles=[p for p in report["profiles"] if reference(p)==q["words"][0]]
    if len(profiles)!=1:
        raise ValueError("missing exact reviewed profile")
    p=profiles[0]
    records=p["source_records"]
    labels={r.get("pos") for r in records}
    if len(labels)!=1 or None in labels or "" in labels:
        raise ValueError("missing or ambiguous archived part of speech")
    # Require the explicit example from the accepted answer, not a generated sentence.
    learning_core.checked(sentence,1024)
    if sentence not in answer["answer"]:
        raise ValueError("example sentence must occur verbatim in the reviewed answer")
    origin="pyramid-word-review:"+review["review_sha256"]
    item=dict(id=origin,task="pos",language=p["language"],word=p["word"],
              sentence=sentence,label=next(iter(labels)),source=origin)
    learning_core.validate(item)
    evidence=[{k:r[k] for k in ("source","line","source_sha256","payload_sha256","pos")} for r in records]
    return item,evidence


def preview(core,graph,answer,review,report,sentence):
    item,evidence=proposal(answer,review,report,sentence)
    candidate=immune.envelope("lesson",item)
    check=immune.assess(core,graph,candidate,candidate["sha256"])
    key=learning_core.lesson_key(item)
    if check["decision"]=="duplicate":
        status="already_recorded"
    elif (check["decision"]!="quarantine_for_review"
          or set(check["flags"]) & {"prospective_conflict","same_source_revision"}
          or core.labels(key)):
        # No additional weight for a context already in the ledger.
        status="blocked_existing_context_or_conflict"
    else:
        status="ready_for_explicit_operator_confirmation"
    r=dict(schema=1,kind="inpinity-pyramid-word-lesson-preview",status=status,
           review_sha256=review["review_sha256"],answer_sha256=answer["answer_sha256"],
           question_id=answer["question_id"],report_sha256=report["report_sha256"],
           candidate=candidate,source_evidence=evidence,immune=check,
           lesson_head=core.head,link_head=graph.head,
           source_verified=False,requires_explicit_confirmation=True,
           local_only=True,learning_mutated=False,consensus_mutated=False,
           reward_reserved=False,real_payment=False)
    return dict(r,preview_sha256=commitment(r))


def run(home,action,qid,answer_id,review_id,language,word,sentence,
        related=None,related_language=None,expected=None,preview_id=None,confirm=False):
    if action not in ("preview","apply"):
        raise ValueError("invalid lesson action")
    for value in (qid,answer_id,review_id):
        hash_id(value)
    if action=="apply":
        hash_id(expected)
        hash_id(preview_id)
        if confirm is not True:
            raise ValueError("explicit lesson confirmation required")
    elif preview_id is not None or confirm:
        raise ValueError("write fields not allowed for preview")
    home=Path(home)
    answer=wa.run(home,"status",qid=qid)["answer_record"]
    if answer is None or answer["answer_sha256"]!=answer_id:
        raise ValueError("stored answer missing or changed")
    review=rv.run(home,"status",qid,answer_id)["review_record"]
    if review is None or review["review_sha256"]!=review_id:
        raise ValueError("stored human review missing or changed")
    report=dna.run(home,language,word,related,related_language)
    path=home/"learning-core"/"lessons.sqlite"
    core=learning_core.transact(path,expected=expected)[0]
    graph=links.load(path.with_name("links.sqlite"))
    pre=preview(core,graph,answer,review,report,sentence)
    if action=="preview":
        return pre
    if pre["preview_sha256"]!=preview_id or pre["status"]!="ready_for_explicit_operator_confirmation":
        raise ValueError("lesson preview changed or blocked; review again")
    # The existing core serializes writes and rechecks the expected head in its transaction.
    after,changes=learning_core.transact(path,[pre["candidate"]["payload"]],expected=core.head)
    return dict(schema=1,kind="inpinity-pyramid-word-lesson-result",
                preview_sha256=preview_id,review_sha256=review_id,
                lesson=pre["candidate"]["payload"],state=after.state(),
                added=not changes[0]["replayed"],learning_mutated=not changes[0]["replayed"],
                local_only=True,source_verified=False,consensus_mutated=False,
                reward_reserved=False,real_payment=False)
