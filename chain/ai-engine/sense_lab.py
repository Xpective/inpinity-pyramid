"""Persist source-linked sense graphs for later learning and review."""
import argparse
import json
from contextlib import closing
from knowledge_lab import connect
from knowledge.sense_graph import query
from learning_cycle import persist
from pyramid_language import commitment

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--word",required=True)
    p.add_argument("--language",required=True)
    p.add_argument("--output",required=True)
    a=p.parse_args()
    with closing(connect(a.db)) as db:
        db.execute("BEGIN")
        report=query(db,a.word,a.language)
    digest=persist(a.output,report)
    print(json.dumps({"sha256":digest,"nodes":len(report["nodes"]),"edges":len(report["edges"]),"senses":[{"id":n["id"],"glosses":n["sense"].get("glosses",[])} for n in report["nodes"] if n["kind"]=="sense"]},ensure_ascii=False,indent=2))

if __name__=="__main__":
    main()
