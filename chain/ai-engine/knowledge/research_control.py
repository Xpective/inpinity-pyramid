"""Read-only, bounded inventory of existing human word research contributions."""
from collections import Counter
from contextlib import ExitStack, closing
from pathlib import Path
from knowledge import numeric_index as ni, learning_core
from knowledge import pyramid_word_answers as wa, pyramid_word_review as rv
from knowledge import pyramid_word_reward as rw
from pyramid_language import commitment

ORDER=("inconsistent","review_pending","lesson_pending","simulation_pending",
       "revision_required","rejected","unsupported_transfer","completed")


def row(answer,review,core,receipt):
    q=answer["question"]
    supported=q["kind"]=="lexical_context" and len(q["words"])==1
    item=None
    active=False
    matched=False
    if review is None:
        stage="review_pending"
    elif review["decision"]=="needs_revision":
        stage="revision_required"
    elif review["decision"]=="rejected":
        stage="rejected"
    elif not supported:
        stage="unsupported_transfer"
    else:
        origin="pyramid-word-review:"+review["review_sha256"]
        item=core.events.get(origin)
        if item is None:
            stage="lesson_pending"
        else:
            word=q["words"][0]
            key=learning_core.lesson_key(item)
            active=(item["task"]=="pos" and item["source"]==origin
                    and item["word"]==word["word"] and item["language"]==word["language"]
                    and item["sentence"] in answer["answer"]
                    and core.active.get(key,{}).get(origin)==origin
                    and core.labels(key)=={item["label"]})
            stage="simulation_pending" if active else "inconsistent"
            if receipt is not None:
                matched=(receipt["answer_sha256"]==answer["answer_sha256"]
                    and receipt["review_sha256"]==review["review_sha256"]
                    and receipt["lesson_sha256"]==commitment(item)
                    and receipt["context_sha256"]==commitment(key))
                stage="completed" if active and matched else "inconsistent"
    if receipt is not None and not matched:
        stage="inconsistent"
    return dict(question_id=q["id"],title=q["title"],question_kind=q["kind"],
                words=[{k:w[k] for k in ("word","language","code")} for w in q["words"]],
                answer_sha256=answer["answer_sha256"],report_sha256=answer["report_sha256"],
                answer=answer["answer"],source=answer["source"],
                review=None if review is None else {k:review[k] for k in ("decision","note","review_sha256")},
                lesson=item,active_uncontested_lesson=active,
                receipt=None if receipt is None else {k:receipt[k] for k in ("seq","day","amount","receipt_sha256")},
                receipt_matches_lesson=matched,stage=stage)


def run(home):
    home=Path(home)
    with ExitStack() as stack:
        def open_if_present(rel):
            path=home/rel
            return stack.enter_context(closing(ni.readonly(path))) if path.exists() else None
        answers=open_if_present("pyramid-word-answers/inbox.sqlite")
        reviews=open_if_present("pyramid-word-reviews/reviews.sqlite")
        rewards=open_if_present("pyramid-word-rewards/simulation.sqlite")
        ids=[]
        if answers is not None:
            if answers.execute("PRAGMA user_version").fetchone()[0]!=1:
                raise ValueError("unexpected answer schema")
            ids=[r[0] for r in answers.execute("SELECT question_id FROM answers ORDER BY question_id LIMIT ?",(wa.CAPACITY+1,))]
            if len(ids)>wa.CAPACITY:
                raise ValueError("answer capacity exceeded")
        if reviews is not None:
            if reviews.execute("PRAGMA user_version").fetchone()[0]!=1:
                raise ValueError("unexpected review schema")
            review_ids=[r[0] for r in reviews.execute("SELECT question_id FROM reviews LIMIT ?",(rv.CAPACITY+1,))]
            if len(review_ids)>rv.CAPACITY or not set(review_ids)<=set(ids):
                raise ValueError("orphaned review or capacity exceeded")
        state=rw.replay(rewards)
        receipts={r["question_id"]:r for r in state["receipts"]}
        if not set(receipts)<=set(ids):
            raise ValueError("orphaned simulation receipt")
        core=learning_core.transact(home/"learning-core"/"lessons.sqlite")[0]
        rows=[]
        for qid in ids:
            answer=wa.load(answers,qid)
            review=rv.load(reviews,answer) if reviews is not None else None
            rows.append(row(answer,review,core,receipts.get(qid)))
    rows.sort(key=lambda r:(ORDER.index(r["stage"]),r["question_id"]))
    counts=Counter(r["stage"] for r in rows)
    result=dict(schema=1,kind="inpinity-research-control",scope="stored_word_answers_only",
                current_sources_rechecked=False,cross_store_atomic=False,
                items=rows,counts={k:counts[k] for k in ORDER},total=len(rows),
                learning=core.state(),vault={k:state[k] for k in ("initial","available","credited","reserved","head")},
                **rw.FLAGS)
    return dict(result,report_sha256=commitment(result))
