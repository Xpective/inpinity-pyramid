"""Run one or several lexical probes without changing existing artifacts."""
import argparse
from contextlib import ExitStack, closing
import json
from pathlib import Path
import sqlite3

from knowledge import gloss_bridge, word_dna
from learning_cycle import persist
from pyramid_language import commitment


def run(db, historical, output, probe):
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
    report = gloss_bridge.build(db, dna)
    persist(output / "word-dna", dna)
    bridge = persist(output / "gloss-bridges", report)
    diagnostics = dna["layers"]["diagnostics"]
    return {"word": word, "dna": digest, "matched_existing": replayed,
            "bridge": bridge, "fields": [e["field"] for e in diagnostics["entries"]],
            "more_source_entries": diagnostics["more_entries"],
            "direct_relations": len(dna["layers"]["relations"]["relations"]),
            **gloss_bridge.summary(report)}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    parser.add_argument("--probes", required=True, type=Path)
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
            print(json.dumps(run(db, historical, args.home, probe), ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
