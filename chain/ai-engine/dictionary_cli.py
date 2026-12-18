import argparse
import json
from dictionaries.registry import Registry

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    sub = p.add_subparsers(dest="action",required=True)
    i = sub.add_parser("import-jsonl")
    for name in ("path","source","language","sha256","attribution"):
        i.add_argument("--"+name,required=True)
    s = sub.add_parser("search")
    s.add_argument("word")
    a = p.parse_args()
    db = Registry(a.db)
    try:
        result = {"imported":db.ingest(a.path,a.source,a.language,a.sha256,a.attribution)} if a.action=="import-jsonl" else db.search(a.word)
        print(json.dumps(result,ensure_ascii=False,indent=2))
    finally:
        db.close()

if __name__=="__main__":
    main()
