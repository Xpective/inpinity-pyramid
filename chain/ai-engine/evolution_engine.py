"""Compare immutable baseline reports with higher-order character models."""
import argparse
import json
import math
import sqlite3
from collections import Counter, defaultdict
from pathlib import Path
from learning_baseline import Bigram, split_words
from learning_cycle import persist
from pyramid_language import commitment

class NGram:
    def __init__(self,order):
        if order not in (2,3,4):
            raise ValueError("unsupported order")
        self.order=order
        self.rows=defaultdict(Counter)
        self.vocab=set()

    def fit(self,words):
        self.rows.clear()
        self.vocab={"<END>","<UNK>"}
        for word in words:
            self.vocab.update(word)
            seq=["<START>"]*(self.order-1)+list(word)+["<END>"]
            for i in range(self.order-1,len(seq)):
                for n in range(1,self.order):
                    self.rows[tuple(seq[i-n:i])][seq[i]]+=1
        return self

    def score(self,words):
        loss=0.0
        count=0
        for word in words:
            seq=["<START>"]*(self.order-1)+[c if c in self.vocab else "<UNK>" for c in word]+["<END>"]
            for i in range(self.order-1,len(seq)):
                row={}
                for n in range(self.order-1,0,-1):
                    row=self.rows.get(tuple(seq[i-n:i]),{})
                    if row:
                        break
                loss-=math.log((row.get(seq[i],0)+1)/(sum(row.values())+len(self.vocab)))
                count+=1
        if not count:
            raise ValueError("empty evaluation")
        return {"tokens":count,"cross_entropy":loss/count,"perplexity":math.exp(loss/count)}

    def artifact(self):
        return {"schema":2,"order":self.order,"vocab":sorted(self.vocab),"rows":[[list(k),dict(v)] for k,v in sorted(self.rows.items())]}

def evolve(words,baseline,order):
    if commitment(words)!=baseline["words_sha256"]:
        raise ValueError("baseline corpus mismatch")
    train,test=split_words(words)
    old=Bigram().fit(train)
    if commitment(old.artifact())!=baseline["model_sha256"] or commitment(baseline["artifact"])!=baseline["model_sha256"]:
        raise ValueError("baseline artifact mismatch")
    reference=old.score(test)
    model=NGram(order).fit(train)
    evaluation=model.score(test)
    artifact=model.artifact()
    return {"schema":2,"generation":2,"language":baseline["language"],"parent_report":commitment(baseline),"words_sha256":commitment(words),"train_sha256":commitment(train),"test_sha256":commitment(test),"train_words":len(train),"test_words":len(test),"reference":reference,"evaluation":evaluation,"improved_on_benchmark":evaluation["perplexity"]<reference["perplexity"],"artifact":artifact,"model_sha256":commitment(artifact)}

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--models",required=True)
    p.add_argument("--output",required=True)
    p.add_argument("--order",type=int,choices=[2,3,4],default=3)
    a=p.parse_args()
    db=sqlite3.connect(Path(a.db).resolve().as_uri()+"?mode=ro",uri=True)
    try:
        db.execute("BEGIN")
        for path in sorted(Path(a.models).glob("*.json")):
            baseline=json.loads(path.read_text(encoding="utf-8"))
            if path.stem!=commitment(baseline):
                raise ValueError("report filename mismatch")
            if baseline["artifact"]["schema"]!=1:
                continue
            lang=baseline["language"]
            limit=baseline["word_limit"]
            if not 100<=limit<=200000:
                raise ValueError("invalid baseline limit")
            words=[r[0] for r in db.execute("SELECT DISTINCT e.normalized FROM dictionary_entries e JOIN dictionary_sources s ON s.id=e.source WHERE s.language=? ORDER BY e.normalized LIMIT ?",(lang,limit))]
            report=evolve(words,baseline,a.order)
            digest=persist(a.output,report)
            print(json.dumps({k:report[k] for k in ("language","reference","evaluation","improved_on_benchmark")}|{"report_sha256":digest}),flush=True)
    finally:
        db.close()

if __name__=="__main__":
    main()
