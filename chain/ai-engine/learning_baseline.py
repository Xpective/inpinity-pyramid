"""Train and evaluate a character bigram language model, off-chain."""
import hashlib
import json
import math
from collections import Counter, defaultdict
from dictionaries.normalization import normalize

def split_words(words):
    train,test=[],[]
    for word in sorted(set(normalize(w) for w in words)):
        if not word:
            continue
        bucket=int(hashlib.sha256(word.encode("utf-8")).hexdigest(),16)%5
        (test if bucket==0 else train).append(word)
    return train,test

class Bigram:
    def __init__(self):
        self.counts=defaultdict(Counter)
        self.vocab=set()
    def fit(self,words):
        self.counts.clear()
        self.vocab={"<END>","<UNK>"}
        for word in words:
            self.vocab.update(word)
            seq=["<START>",*word,"<END>"]
            for a,b in zip(seq,seq[1:]):
                self.counts[a][b]+=1
        return self
    def score(self,words):
        loss,n=0.0,0
        for word in words:
            seq=["<START>",*[c if c in self.vocab else "<UNK>" for c in word],"<END>"]
            for a,b in zip(seq,seq[1:]):
                row=self.counts.get(a,{})
                loss-=math.log((row.get(b,0)+1)/(sum(row.values())+len(self.vocab)))
                n+=1
        if not n:
            raise ValueError("empty evaluation")
        return {"tokens":n,"cross_entropy":loss/n,"perplexity":math.exp(loss/n)}
    def artifact(self):
        return {"schema":1,"vocab":sorted(self.vocab),"counts":{k:dict(v) for k,v in self.counts.items()}}

def train_report(words):
    train,test=split_words(words)
    if not train or not test:
        raise ValueError("insufficient distinct words for split")
    model=Bigram().fit(train)
    artifact=model.artifact()
    return {"train_words":len(train),"test_words":len(test),
            "evaluation":model.score(test),"uniform_perplexity":len(model.vocab),
            "artifact":artifact}

def main():
    import argparse
    import sqlite3
    from pyramid_language import commitment
    p=argparse.ArgumentParser()
    p.add_argument("--db",required=True)
    p.add_argument("--language",required=True)
    p.add_argument("--limit",type=int,default=20000)
    a=p.parse_args()
    if not 100<=a.limit<=200000:
        p.error("limit must be 100..200000")
    with sqlite3.connect("file:"+a.db+"?mode=ro",uri=True) as db:
        words=[r[0] for r in db.execute("SELECT DISTINCT e.normalized FROM dictionary_entries e JOIN dictionary_sources s ON s.id=e.source WHERE s.language=? ORDER BY e.normalized LIMIT ?",(a.language,a.limit))]
    report=train_report(words)
    artifact=report.pop("artifact")
    report.update(language=a.language,word_limit=a.limit,model_sha256=commitment(artifact),words_sha256=commitment(words))
    print(json.dumps(report,indent=2))

if __name__=="__main__":
    main()
