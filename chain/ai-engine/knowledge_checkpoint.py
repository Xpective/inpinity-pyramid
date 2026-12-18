import argparse
import json
import sqlite3
from pathlib import Path
from knowledge.merkle import dictionary_root

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    a=p.parse_args()
    db=sqlite3.connect(Path(a.db).resolve().as_uri()+"?mode=ro",uri=True)
    try:
        db.execute("BEGIN")
        print(json.dumps(dictionary_root(db),indent=2))
    finally:
        db.close()

if __name__=="__main__":
    main()
