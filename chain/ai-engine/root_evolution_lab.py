"""Read-only lexical and historical root research."""
import argparse
import json
import sqlite3
from pathlib import Path
from knowledge.root_evolution import build
from learning_cycle import persist

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--historical-db",required=True)
    p.add_argument("--word",required=True)
    p.add_argument("--language",required=True)
    p.add_argument("--historical-query",action="append",default=[])
    p.add_argument("--limit",type=int,default=10)
    p.add_argument("--output",required=True)
    a=p.parse_args()
    db=sqlite3.connect(Path(a.db).resolve().as_uri()+"?mode=ro",uri=True)
    try:
        historical=sqlite3.connect(Path(a.historical_db).resolve().as_uri()+"?mode=ro",uri=True)
        try:
            db.execute("BEGIN")
            historical.execute("BEGIN")
            report=build(db,historical,a.word,a.language,a.historical_query,a.limit)
        finally:
            historical.close()
    finally:
        db.close()
    print(json.dumps({"sha256":persist(a.output,report),"entries":report["entries"],
        "historical_matches":[{k:v for k,v in m.items() if k!="text"}
                              for m in report["historical_matches"]]},
        ensure_ascii=False,indent=2))

if __name__=="__main__":
    main()
