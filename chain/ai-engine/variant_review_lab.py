"""Replay the private audit before evaluating spelling variants."""
import argparse
from contextlib import closing
import json
from pathlib import Path

from evidence_audit_lab import connect
from knowledge import evidence_audit, variant_review
from knowledge.alignment_numbers import BATCH, verify_batch, read_artifact
from learning_cycle import persist
from pyramid_language import commitment

AUDIT = "6ba24d04d8ba4cf122c3a5c07f343fa62cea32c60b51f261cf791febc696270c"


def run(home, groups, batch, digest):
    verify_batch(home / "sense-alignments", batch, groups)
    audit = read_artifact(home / "evidence-audits", digest)
    with closing(connect(home / "dictionaries.sqlite")) as db, closing(
            connect(home / "historical.sqlite")) as history:
        db.execute("BEGIN")
        history.execute("BEGIN")
        if commitment(evidence_audit.build(db, history, groups, batch)) != digest:
            raise ValueError("evidence audit replay mismatch")
        report = variant_review.build(db, history, groups, audit)
    output = home / "variant-reviews"
    result = variant_review.summary(report)
    result["matched_existing"] = (output / (result["sha256"] + ".json")).exists()
    persist(output, report)
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    groups = json.loads((Path(__file__).parent / "datasets" / "sense_groups.json").read_text(
        encoding="utf-8"))
    print(json.dumps(run(parser.parse_args().home, groups, BATCH, AUDIT), ensure_ascii=False, indent=2))
