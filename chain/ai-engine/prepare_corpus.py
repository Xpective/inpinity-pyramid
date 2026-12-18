"""Import the selected languages using the existing streaming pipeline."""
import argparse
import json
from pathlib import Path
from importers import split_snapshot
import import_snapshot
from dictionaries.registry import Registry

LANGUAGES = {"he":"hebrew","el":"greek","grc":"ancient_greek","ru":"russian","de":"german","en":"english","la":"latin","arc":"aramaic","got":"gothic","goh":"old_high_german","gmh":"middle_high_german"}

def prepare(raw, output, database, source_url, attribution):
    # Both modules share the same language mapping; restore it afterwards.
    original = dict(split_snapshot.LANGUAGES)
    try:
        split_snapshot.LANGUAGES.update(LANGUAGES)
        output = Path(output)
        if not output.exists():
            split_snapshot.split(raw,output,source_url,attribution)
        manifest = json.loads((output/"manifest.json").read_text(encoding="utf-8"))
        if manifest["original_sha256"] != split_snapshot.digest(raw):
            raise ValueError("snapshot does not match raw file")
        if manifest["source_url"] != source_url or manifest["attribution"] != attribution:
            raise ValueError("snapshot metadata mismatch")
        if {s["language"] for s in manifest["subsets"]} != set(LANGUAGES):
            raise ValueError("incomplete language manifest")
        db = Registry(database)
        try:
            return import_snapshot.ingest_snapshot(output,db)
        finally:
            db.close()
    finally:
        split_snapshot.LANGUAGES.clear()
        split_snapshot.LANGUAGES.update(original)

def main():
    p=argparse.ArgumentParser()
    for name in ("raw","output","database","source-url","attribution"):
        p.add_argument("--"+name,required=True)
    a=p.parse_args()
    print(json.dumps(prepare(a.raw,a.output,a.database,a.source_url,a.attribution),indent=2))

if __name__=="__main__":
    main()
