"""Persist reproducible per-language model artifacts and evaluation reports."""
import argparse
import json
import sqlite3
from pathlib import Path
from learning_baseline import train_report
from pyramid_language import commitment

def run(db,language,limit):
    if not 100<=limit<=200000:
        raise ValueError("invalid word limit")
    words=[r[0] for r in db.execute("SELECT DISTINCT e.normalized FROM dictionary_entries e JOIN dictionary_sources s ON s.id=e.source WHERE s.language=? ORDER BY e.normalized LIMIT ?",(language,limit))]
    report=train_report(words)
    report.update(language=language,word_limit=limit,words_sha256=commitment(words),model_sha256=commitment(report["artifact"]))
    return report

def persist(output,report):
    output=Path(output)
    output.mkdir(parents=True,exist_ok=True)
    digest=commitment(report)
    path=output/(digest+".json")
    payload=json.dumps(report,ensure_ascii=False,sort_keys=True,indent=2,allow_nan=False)+"\n"
    try:
        with path.open("x",encoding="utf-8") as f:
            f.write(payload)
    except FileExistsError:
        if path.read_text(encoding="utf-8")!=payload:
            raise ValueError("conflicting artifact")
    return digest

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--output",required=True)
    p.add_argument("--limit",type=int,default=20000)
    a=p.parse_args()
    db=sqlite3.connect(Path(a.db).resolve().as_uri()+"?mode=ro",uri=True)
    try:
        db.execute("BEGIN")
        for (lang,) in db.execute("SELECT DISTINCT language FROM dictionary_sources ORDER BY language"):
            try:
                report=run(db,lang,a.limit)
            except ValueError as exc:
                print(json.dumps({"language":lang,"skipped":str(exc)}))
                continue
            digest=persist(a.output,report)
            print(json.dumps({"language":lang,"report_sha256":digest,"evaluation":report["evaluation"],"uniform_perplexity":report["uniform_perplexity"]}),flush=True)
    finally:
        db.close()

if __name__=="__main__":
    main()
