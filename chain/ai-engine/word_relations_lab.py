import sys
import argparse
import json
import sqlite3
from pathlib import Path
from knowledge.word_relations import build, diagnostics
from learning_cycle import persist

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--diagnose",action="store_true")
    p.add_argument("--word",required=True)
    p.add_argument("--language",required=True)
    p.add_argument("--target",action="append",required=True)
    p.add_argument("--limit",type=int,default=20)
    p.add_argument("--output",required=True)
    a=p.parse_args()
    db=sqlite3.connect(Path(a.db).resolve().as_uri()+"?mode=ro",uri=True)
    try:
        db.execute("BEGIN")
        report=build(db,a.word,a.language,a.target,a.limit)
        if a.diagnose:
            print(json.dumps(diagnostics(db,a.word,a.language,a.target,a.limit),ensure_ascii=False,indent=2),file=sys.stderr)
    finally:
        db.close()
    print(json.dumps({"sha256":persist(a.output,report),**report},ensure_ascii=False,indent=2))

if __name__=="__main__":
    main()
