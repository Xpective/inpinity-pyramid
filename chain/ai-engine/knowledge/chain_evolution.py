"""Read an independently pinned report; no knowledge, bank or consensus writes."""
import hashlib
import json
import re

ROOT="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"

def observe(doc,expected):
    body=doc["body"]
    pin=hashlib.sha256(json.dumps(body,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()).hexdigest()
    if not re.fullmatch(r"[a-f0-9]{64}",expected) or pin!=expected or doc["report_sha256"]!=pin or body["schema"]!="inpinity.chain-evolution.study.v1" or body["genesis_root"]!=ROOT:
        raise ValueError("evolution report pin mismatch")
    if any(body[k] is not False for k in ("consensus_changed","genesis_changed","reward_reserved","policy_activated")):
        raise ValueError("unsafe report classification")
    w=body["window"];lab=body["rarity_lab"]
    if body["economy"]["source"]!="synthetic_offline_only" or lab["policy_activated"] is not False or body["contribution"]["identity_authenticated"] is not False:
        raise ValueError("unexpected evidence classification")
    if type(w["observed_blocks"]) is not int or not 1<=w["observed_blocks"]<=1000 or w["complete"]!=(w["observed_blocks"]==1000):
        raise ValueError("invalid window coverage")
    return {"kind":"inpinity-chain-evolution-observation","report_sha256":pin,"height":body["height"],
            "observed_blocks":w["observed_blocks"],"complete_window":w["complete"],
            "rarity_candidate_changed_tiers":lab["changed_tiers"],"proposals":body["recommendations"],
            "human_review_required":True,"learning_mutated":False,"reward_reserved":False,
            "consensus_mutated":False,"independent_chain_trust":False}

def run(path,expected):
    with path.open("rb") as f:raw=f.read(8_000_001)
    if len(raw)>8_000_000:raise ValueError("report too large")
    return observe(json.loads(raw),expected)
