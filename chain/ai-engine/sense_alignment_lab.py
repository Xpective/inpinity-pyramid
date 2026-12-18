"""Run proposed word groups in one read-only dictionary snapshot."""
import argparse
from contextlib import closing
import json
from pathlib import Path
import sqlite3

from knowledge.sense_alignment import build, summary
from learning_cycle import persist


def run(home, groups):
    if not isinstance(groups, list) or not 1 <= len(groups) <= 30:
        raise ValueError("expected 1 to 30 groups")
    uri = (home / "dictionaries.sqlite").resolve().as_uri() + "?mode=ro"
    with closing(sqlite3.connect(uri, uri=True)) as db:
        db.execute("BEGIN")
        reports = [build(db, group) for group in groups]
    rows = [summary(report) for report in reports]
    output = home / "sense-alignments"
    ids = [row["sha256"] for row in rows]
    if len(set(ids)) != len(ids):
        raise ValueError("duplicate group")
    existing = sum((output / (digest + ".json")).exists() for digest in ids)
    for report in reports:
        persist(output, report)
    manifest = {"schema": 1, "kind": "sense-alignment-batch", "reports": ids}
    return {"groups": rows, "matched_existing": existing, "batch": persist(output, manifest)}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    parser.add_argument("--groups", type=Path,
                        default=Path(__file__).parent / "datasets" / "sense_groups.json")
    args = parser.parse_args()
    groups = json.loads(args.groups.read_text(encoding="utf-8"))
    print(json.dumps(run(args.home, groups), ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
