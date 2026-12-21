"""Counterfactual rarity weights over the existing V1 combination histogram.
No slot data, rarity policy, claims or economic rights are modified.
"""
from collections import Counter
from block_evidence import ROOT,require,number

FEATURES=("AXIS_ANCHOR","PI_MIRROR","PHI_MIRROR","PI_PHI_MATCH","KNOWN_PATTERN","EDGE_SLOT","CONSECUTIVE_MATCH","CROSS_CONSTANT_RUN")
BASE=(0,3000,3000,10000,2500,500,1500,2000) # hundredths of one score point
TIERS=("normal","notable","rare","ultra-rare")

def tier(score):
    return TIERS[3 if score>=10000 else 2 if score>=5000 else 1 if score>=2500 else 0]

def histogram(counts,weights):
    scores=Counter();tiers=dict.fromkeys(TIERS,0)
    for mask,n in counts.items():
        score=sum(w for i,w in enumerate(weights) if mask&(1<<i))
        scores[score]+=n;tiers[tier(score)]+=n
    return dict(sorted(scores.items())),tiers

def compare(doc,weights):
    require(doc["schema"]=="inpinity.pyramid.rarity.v1" and doc["genesis_root"]==ROOT
            and doc["policy"]=="v1.0-axis-neutral" and doc["classification"]=="descriptive_only"
            and doc["economic_rights"] is False and number(doc["genesis_slots"])==1000000,"unexpected baseline")
    require(type(weights) in (tuple,list) and len(weights)==8 and all(type(w) is int and w>=0 for w in weights),"invalid weights")
    require(weights[0]==0 and weights[1]==weights[2],"axis or mirror neutrality violation")
    require(all(abs(w-b)*100<=5*b for w,b in zip(weights,BASE)),"change exceeds five percent of baseline")
    r=doc["result"];raw=r["combination_counts"]
    require(type(raw) is dict and 1<=len(raw)<=256,"invalid masks")
    counts={number(k):number(v) for k,v in raw.items()}
    require(all(0<=k<256 and n>0 for k,n in counts.items()) and sum(counts.values())==number(r["slots"])==1000000,"invalid histogram")
    old,old_tiers=histogram(counts,BASE)
    require(old=={100*number(k):number(v) for k,v in r["score_counts"].items()}
            and old_tiers==r["tiers"],"baseline census mismatch")
    feature_counts={f:sum(n for m,n in counts.items() if m&(1<<i)) for i,f in enumerate(FEATURES)}
    require(feature_counts==r["feature_counts"],"feature census mismatch")
    new,new_tiers=histogram(counts,weights)
    changed=sum(n for m,n in counts.items() if sum(w for i,w in enumerate(weights) if m&(1<<i))!=sum(w for i,w in enumerate(BASE) if m&(1<<i)))
    changed_tiers=sum(n for m,n in counts.items() if tier(sum(w for i,w in enumerate(weights) if m&(1<<i)))!=tier(sum(w for i,w in enumerate(BASE) if m&(1<<i))))
    return {"schema":"inpinity.rarity-lab.study.v1","source":"supplied_rpc_census_not_independently_authenticated",
            "baseline_weights_hundredths":dict(zip(FEATURES,BASE)),"candidate_weights_hundredths":dict(zip(FEATURES,weights)),
            "baseline_tiers":old_tiers,"candidate_tiers":new_tiers,"candidate_score_histogram_hundredths":new,
            "changed_scores":changed,"changed_tiers":changed_tiers,
            "baseline_above_190":sum(n for score,n in old.items() if score>19000),
            "candidate_above_190":sum(n for score,n in new.items() if score>19000),
            "genesis_root":ROOT,"policy_activated":False,"economic_rights_changed":False}
