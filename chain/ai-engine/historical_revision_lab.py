"""Replay the source graph and optionally append one local annotation."""
import argparse
from contextlib import closing
import json
from pathlib import Path

from evidence_audit_lab import connect
from gap_review_lab import PARENT
from knowledge.alignment_numbers import read_artifact
from knowledge.historical_revision import build, revise, summary
from learning_cycle import persist
from pyramid_language import commitment

PLAN = "cb6ed68eb03f2967b883b944027c5fd1082acd6a1613c80feddbd614182ae2d7"


def replay(directory, graph, head):
    root = commitment(graph)
    history = []
    while head != root:
        if len(history) >= 100:
            raise ValueError("annotation replay limit")
        record = read_artifact(directory, head)
        if record.get("kind") != "historical-annotation" or record.get("graph") != root:
            raise ValueError("different revision graph")
        history.append(record)
        head = record["parent"]
    previous = graph
    for record in reversed(history):
        if revise(graph, previous, record["event"]) != record:
            raise ValueError("annotation replay mismatch")
        previous = record
    return previous, len(history)


def run(home, context_id, plan_id, head=None, event=None):
    context = read_artifact(home / "context-reviews", context_id)
    plan = read_artifact(home / "gap-reviews", plan_id)
    with closing(connect(home / "historical.sqlite")) as db:
        db.execute("BEGIN")
        graph = build(db, context, plan)
    result = summary(graph)
    output = home / "historical-revisions"
    result["matched_existing"] = (output / (result["graph"] + ".json")).exists()
    root = persist(output, graph)
    previous, count = replay(output, graph, root if head is None else head)
    if event is not None:
        if count >= 100:
            raise ValueError("annotation replay limit")
        previous = revise(graph, previous, event)
        persist(output, previous)
        count += 1
    return {**result, "head": commitment(previous), "annotations": count}


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    parser.add_argument("--head")
    parser.add_argument("--event", type=Path)
    args = parser.parse_args()
    event = None
    if args.event:
        if args.event.stat().st_size > 64000:
            parser.error("event too large")
        event = json.loads(args.event.read_text(encoding="utf-8"))
        if not isinstance(event, dict):
            parser.error("expected a review object")
    print(json.dumps(run(args.home, PARENT, PLAN, args.head, event), ensure_ascii=False, indent=2))
