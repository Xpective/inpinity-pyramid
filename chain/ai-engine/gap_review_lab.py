"""Generate historical review tasks from a pinned, immutable context report."""
import argparse
import json
from pathlib import Path

from curriculum import gap_review
from knowledge.alignment_numbers import read_artifact
from learning_cycle import persist

PARENT = "cdddddbe66799c44db39c99ec0eeda1fa6517cb97b66c0d1dd7e439aaec1bd46"


def run(home, digest, answers=None):
    parent = read_artifact(home / "context-reviews", digest)
    plan = gap_review.build(parent)
    result = gap_review.summary(plan)
    directory = home / "gap-reviews"
    result["matched_existing"] = (directory / (result["sha256"] + ".json")).exists()
    persist(directory, plan)
    if answers is not None:
        submission = gap_review.review(plan, answers)
        result["review"] = persist(directory, submission)
        result["unanswered"] = len(submission["unanswered"])
        result["revisit"] = len(submission["revisit"])
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    parser.add_argument("--answers", type=Path)
    args = parser.parse_args()
    answers = None
    if args.answers:
        if args.answers.stat().st_size > 1_000_000:
            parser.error("answer file too large")
        answers = json.loads(args.answers.read_text(encoding="utf-8"))
        if not isinstance(answers, dict):
            parser.error("expected a review object")
    print(json.dumps(run(args.home, PARENT, answers), ensure_ascii=False, indent=2))
