"""Read-only replay of S09 and historical page audit."""
import argparse
from contextlib import closing
import json
from pathlib import Path
import sqlite3

from knowledge.alignment_numbers import BATCH, verify_batch
from knowledge.evidence_audit import build, summary
from learning_cycle import persist


def connect(path):
    return sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)


def run(home, groups, batch):
    verify_batch(home / "sense-alignments", batch, groups)
    with closing(connect(home / "dictionaries.sqlite")) as db, closing(
            connect(home / "historical.sqlite")) as historical:
        db.execute("BEGIN")
        historical.execute("BEGIN")
        report = build(db, historical, groups, batch)
    output = home / "evidence-audits"
    result = summary(report)
    result["matched_existing"] = (output / (result["sha256"] + ".json")).exists()
    persist(output, report)
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    groups = json.loads((Path(__file__).parent / "datasets" / "sense_groups.json").read_text(
        encoding="utf-8"))
    print(json.dumps(run(parser.parse_args().home, groups, BATCH), ensure_ascii=False, indent=2))
