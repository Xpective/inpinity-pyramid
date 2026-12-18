"""Versioned off-chain snapshot of verified local knowledge components."""
import argparse
import json
from pathlib import Path
from contextlib import closing
from knowledge_lab import connect
from knowledge.merkle import Accumulator,dictionary_root
from pyramid_language import commitment
from learning_cycle import persist

def model_inventory(directories):
    reports={}
    for directory in directories:
        for path in sorted(Path(directory).glob("*.json")):
            r=json.loads(path.read_text(encoding="utf-8"))
            if commitment(r)!=path.stem or commitment(r["artifact"])!=r["model_sha256"]:
                raise ValueError("invalid model artifact: "+str(path))
            reports[path.stem]=r
    for r in reports.values():
        if "parent_report" in r:
            parent=reports.get(r["parent_report"])
            if parent is None or parent["language"]!=r["language"] or parent["words_sha256"]!=r["words_sha256"]:
                raise ValueError("invalid model lineage")
    return [{"report":k,"language":r["language"],"model":r["model_sha256"],"parent":r.get("parent_report")} for k,r in sorted(reports.items())]

def genome(db,historical,models):
    dictionary=dictionary_root(db)
    rejected=Accumulator()
    for row in db.execute("SELECT source,line,reason,payload FROM dictionary_rejections ORDER BY source,line"):
        rejected.append(list(row))
    pages=Accumulator()
    for row in historical.execute("SELECT pdf,page,source,text,digest FROM historical_pages ORDER BY pdf,page"):
        pages.append(list(row))
    return {"schema":1,"kind":"offchain-knowledge-genome","dictionary":dictionary,"rejections":{"count":rejected.count,"root":rejected.root()},"historical":{"count":pages.count,"root":pages.root()},"models":models}

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--historical-db",required=True)
    p.add_argument("--models",action="append",required=True)
    p.add_argument("--output",required=True)
    a=p.parse_args()
    with closing(connect(a.db)) as db,closing(connect(a.historical_db)) as historical:
        db.execute("BEGIN")
        historical.execute("BEGIN")
        report=genome(db,historical,model_inventory(a.models))
    digest=persist(a.output,report)
    print(json.dumps({"genome_sha256":digest,"dictionary":report["dictionary"],"historical":report["historical"],"rejections":report["rejections"],"models":len(report["models"])},indent=2))

if __name__=="__main__":
    main()
