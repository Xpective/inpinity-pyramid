"""Read-only Word DNA lab. Write only content-addressed local reports."""
import argparse
from contextlib import ExitStack, closing
import json
from pathlib import Path
import sqlite3

from knowledge.word_dna import build, verify, evaluate
from learning_cycle import persist
from pyramid_language import commitment


def main():
    parser = argparse.ArgumentParser()
    for name in ("db", "word", "language", "output"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--target", action="append", required=True)
    parser.add_argument("--claims", type=Path)
    parser.add_argument("--sentence", default="")
    parser.add_argument("--surface")
    parser.add_argument("--historical-db")
    parser.add_argument("--historical-query", action="append", default=[])
    parser.add_argument("--verify", type=Path)
    parser.add_argument("--cases", type=Path)
    a = parser.parse_args()
    claims = []
    if a.claims:
        if a.claims.stat().st_size > 2_000_000:
            parser.error("claims file too large")
        claims = json.loads(a.claims.read_text(encoding="utf-8"))
        if not isinstance(claims, list):
            parser.error("expected a claims array")
    with ExitStack() as stack:
        def connect(path):
            uri = Path(path).resolve().as_uri() + "?mode=ro"
            db = stack.enter_context(closing(sqlite3.connect(uri, uri=True)))
            db.execute("BEGIN")
            return db

        args = (connect(a.db), a.word, a.language, a.target, claims, a.sentence, a.surface,
                connect(a.historical_db) if a.historical_db else None, a.historical_query)
        if a.verify:
            report = json.loads(a.verify.read_text(encoding="utf-8"))
            if a.verify.name != commitment(report) + ".json":
                parser.error("invalid artifact filename")
            verify(report, *args)
        else:
            report = build(*args)
    evaluation = None
    if a.cases:
        if a.cases.stat().st_size > 2_000_000:
            parser.error("cases file too large")
        result = evaluate(report, json.loads(a.cases.read_text(encoding="utf-8")))
        evaluation = {"sha256": persist(a.output, result), "counts": result["counts"]}
    layers = report["layers"]
    print(json.dumps({"sha256": persist(a.output, report), "word": a.word,
                      "evaluation": evaluation, "verified": bool(a.verify), "layer_sha256": report["layer_sha256"],
                      "diagnostics": layers["diagnostics"],
                      "senses": len(layers["inventory"]["sense_ids"]),
                      "etymology_variants": len(layers["inventory"]["etymology_variants"]),
                      "relations": len(layers["relations"]["relations"]),
                      "claims_checked": len(layers["review"]["claims"]),
                      "conflicts": (sum(c["explicit_conflict"] for c in layers["review"]["claims"])
                                    if layers["review"]["claims"] else None),
                      "suggestion": layers["context"]["suggestion"]}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
