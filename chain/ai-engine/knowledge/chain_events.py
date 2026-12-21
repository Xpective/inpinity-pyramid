"""Read-only consumption of the local derived event journal."""
import http.client
import json
import re

ROOT="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"

def observe(doc):
    p=doc.get("profile",{})
    if (doc.get("schema")!="inpinity.event-index.v1" or p.get("network")!="inpinity-pyramid-1"
        or p.get("genesis_root")!=ROOT or p.get("source") not in ("rpc-observation","checkpoint-verified-relative")
        or doc.get("scope")!="stored_window_not_live_tip" or doc.get("consensus_mutated") is not False
        or doc.get("reward_reserved") is not False or doc.get("independent_chain_trust") is not False
        or not re.fullmatch(r"[a-f0-9]{64}",doc.get("head",""))):
        raise ValueError("unrecognized event observation")
    recent=doc["recent"]
    if not isinstance(recent,list) or not 1<=len(recent)<=20:
        raise ValueError("invalid event window")
    heights=[]
    for r in recent:
        if not re.fullmatch(r"[1-9][0-9]{0,18}",r["height"]):
            raise ValueError("invalid height")
        heights.append(int(r["height"]))
        if any(type(r[k]) is not int or r[k]<0 for k in ("transactions","failed","sub_batches")) or r["failed"]>r["transactions"] or r["sub_batches"]!=(r["transactions"]+15)//16:
            raise ValueError("invalid transaction counts")
    if heights!=list(range(heights[0],heights[0]+len(heights))) or recent[-1]["height"]!=doc["last_height"]:
        raise ValueError("event window gap")
    return {"kind":"inpinity-chain-event-observation","source":p["source"],"journal_head":doc["head"],
            "first_recent_height":recent[0]["height"],"last_height":doc["last_height"],
            "transactions":sum(r["transactions"] for r in recent),"failed":sum(r["failed"] for r in recent),
            "learning_mutated":False,"consensus_mutated":False,"reward_reserved":False,
            "trust":"local derived index; not a current tip or independent finality proof"}

def run(port=8001):
    if type(port) is not int or not 1<=port<=65535:raise ValueError("invalid local port")
    conn=http.client.HTTPConnection("127.0.0.1",port,timeout=5)
    try:
        conn.request("GET","/api/v1/events")
        response=conn.getresponse();raw=response.read(65537)
        if response.status!=200 or len(raw)>65536:raise ValueError("event journal unavailable")
        return observe(json.loads(raw))
    finally:conn.close()
