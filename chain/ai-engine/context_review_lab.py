"""Read-only review of the historical spellings in a pinned variant report."""
import argparse
from contextlib import closing
import json
from pathlib import Path

from evidence_audit_lab import connect
from knowledge import context_review
from knowledge.alignment_numbers import read_artifact
from learning_cycle import persist
from variant_review_lab import AUDIT

PARENT = "19d468749f43d6b09597943a2f9e235621992ea79ac9e42b2abbe53470798ea5"


def run(home, parent_id, audit_id):
    parent = read_artifact(home / "variant-reviews", parent_id)
    audit = read_artifact(home / "evidence-audits", audit_id)
    with closing(connect(home / "dictionaries.sqlite")) as db, closing(
            connect(home / "historical.sqlite")) as history:
        db.execute("BEGIN")
        history.execute("BEGIN")
        report = context_review.build(db, history, parent, audit)
    result = context_review.summary(report)
    output = home / "context-reviews"
    result["matched_existing"] = (output / (result["sha256"] + ".json")).exists()
    persist(output, report)
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    print(json.dumps(run(parser.parse_args().home, PARENT, AUDIT), ensure_ascii=False, indent=2))
