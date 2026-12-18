"""Unified read-only lexical and numerical research CLI."""
import argparse
import json
import sqlite3
from pathlib import Path
from contextlib import closing
from knowledge.semantic_bridge import lookup,bridge
from knowledge.historical_index import search
from knowledge.statistical_control import experiment
from knowledge_search import encode_word
from pyramid_language import load_genesis,commitment

def connect(path):
    return sqlite3.connect(Path(path).resolve().as_uri()+"?mode=ro",uri=True)

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--word",required=True)
    p.add_argument("--language",required=True)
    p.add_argument("--target")
    p.add_argument("--historical-db")
    p.add_argument("--numeric",action="store_true")
    p.add_argument("--rows",type=int,default=30)
    p.add_argument("--trials",type=int,default=99)
    a=p.parse_args()
    with closing(connect(a.db)) as db:
        db.execute("BEGIN")
        report={"schema":1,"word":a.word,"language":a.language,"entries":lookup(db,a.word,a.language)}
        if a.target:
            report["translations"]=bridge(db,a.word,a.language,a.target)
    if a.historical_db:
        with closing(connect(a.historical_db)) as db:
            report["historical_literal_matches"]=search(db,a.word,limit=5)
    if a.numeric:
        script={"he":"he","el":"gr","grc":"gr"}.get(a.language)
        if script is None:
            p.error("numeric mode supports he/el/grc")
        encoding=encode_word(a.word,script)
        pi,phi=load_genesis()
        report["encoding"]=encoding
        report["control"]=experiment(pi,phi,encoding["digits"],rows=a.rows,trials=a.trials)
    print(json.dumps({"report":report,"sha256":commitment(report)},ensure_ascii=False,indent=2))

if __name__=="__main__":
    main()
