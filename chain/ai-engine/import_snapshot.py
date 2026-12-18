import argparse
import json
import sys
from pathlib import Path
from dictionaries.registry import Registry
from importers.split_snapshot import LANGUAGES

def ingest_snapshot(directory,db):
    directory=Path(directory)
    m=json.loads((directory/"manifest.json").read_text(encoding="utf-8"))
    if m["schema"]!=1:
        raise ValueError("unsupported manifest")
    results={}
    for s in m["subsets"]:
        lang=s["language"]
        if lang not in LANGUAGES or s["file"]!=lang+".jsonl":
            raise ValueError("invalid subset")
        if s["count"]==0:
            continue
        source="wiktextract-"+lang+"-"+m["original_sha256"]
        print(f"{lang}: checking {s['count']} records",file=sys.stderr,flush=True)
        count=db.ingest(directory/s["file"],source,lang,s["sha256"],m["attribution"]+" | "+m["source_url"],expected_count=s["count"])
        print(f"{lang}: {count} valid, {s['count']-count} rejected",file=sys.stderr,flush=True)
        results[lang]=count
    return results

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--snapshot",required=True)
    p.add_argument("--db",required=True)
    a=p.parse_args()
    db=Registry(a.db)
    try:
        print(json.dumps(ingest_snapshot(a.snapshot,db),indent=2))
    finally:
        db.close()

if __name__=="__main__":
    main()
