"""Run one or several lexical probes without changing existing artifacts."""
import argparse
from contextlib import ExitStack, closing
import json
from pathlib import Path
import sqlite3

from knowledge import gloss_bridge, word_dna
from learning_cycle import persist
from pyramid_language import commitment


def run(db, historical, output, probe, *, v2=False):
    word = probe["word"]
    dna = word_dna.build(db, word, probe["language"], probe["targets"],
                         historical=historical, queries=probe.get("queries", []))
    digest = commitment(dna)
    if "expected" in probe and digest != probe["expected"]:
        raise ValueError(f"{word}: expected DNA mismatch, computed {digest}")
    path = output / "word-dna" / (digest + ".json")
    replayed = path.exists()
    if replayed and commitment(json.loads(path.read_text(encoding="utf-8"))) != digest:
        raise ValueError(f"{word}: existing DNA artifact mismatch")
    baseline = gloss_bridge.build(db, dna)
    baseline_id = commitment(baseline)
    if probe.get("bridge_v1", baseline_id) != baseline_id:
        raise ValueError(f"{word}: V1 bridge mismatch, computed {baseline_id}")
    report = gloss_bridge.build(db, dna, version=2) if v2 else baseline
    extra = {}
    if v2:
        old = {p["term"] for p in baseline["pivots"]}
        extra = {"bridge_v1": baseline_id,
                 "new_search_terms": [p["term"] for p in report["pivots"] if p["term"] not in old],
                 **gloss_bridge.coverage_summary(report)}
    persist(output / "word-dna", dna)
    directory = output / "gloss-bridges"
    extra["matched_existing_bridge"] = (directory / (commitment(report) + ".json")).exists()
    bridge = persist(directory, report)
    diagnostics = dna["layers"]["diagnostics"]
    return {"word": word, "dna": digest, "matched_existing": replayed,
            "bridge": bridge, "fields": [e["field"] for e in diagnostics["entries"]],
            "more_source_entries": diagnostics["more_entries"],
            "direct_relations": len(dna["layers"]["relations"]["relations"]),
            **extra, **gloss_bridge.summary(report)}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    parser.add_argument("--probes", required=True, type=Path)
    parser.add_argument("--v2", action="store_true")
    args = parser.parse_args()
    probes = json.loads(args.probes.read_text(encoding="utf-8"))
    if not isinstance(probes, list) or not 1 <= len(probes) <= 20:
        parser.error("expected 1 to 20 probes")
    with ExitStack() as stack:
        def connect(name):
            uri = (args.home / name).resolve().as_uri() + "?mode=ro"
            db = stack.enter_context(closing(sqlite3.connect(uri, uri=True)))
            db.execute("BEGIN")
            return db

        db = connect("dictionaries.sqlite")
        historical = connect("historical.sqlite") if any(p.get("queries") for p in probes) else None
        for probe in probes:
            print(json.dumps(run(db, historical, args.home, probe, v2=args.v2), ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
