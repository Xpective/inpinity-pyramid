"""Read-only separation of stored evidence from synthetic economy scenarios."""
import http.client
import json
from . import chain_events

def read(port,path):
    conn=http.client.HTTPConnection("127.0.0.1",port,timeout=5)
    try:
        conn.request("GET",path)
        res=conn.getresponse();raw=res.read(2*1024*1024+1)
        if res.status!=200 or len(raw)>2*1024*1024:raise ValueError("economic observation unavailable")
        return json.loads(raw)
    finally:conn.close()

def run(port=8001):
    if type(port) is not int or not 1<=port<=65535:raise ValueError("invalid port")
    events=chain_events.observe(read(port,"/api/v1/events"))
    economy=read(port,"/api/v1/tokenomics/advanced")
    creator=read(port,"/api/v1/creator/security/demo")
    rarity=read(port,"/api/v1/rarity/census")
    if (economy.get("schema")!="inpinity.advanced-economy.study.v1" or economy.get("status")!="SYNTHETIC_OFFLINE_ONLY"
        or economy.get("live_execution") is not False or creator.get("status")!="SYNTHETIC_OFFLINE_ONLY"
        or creator.get("authenticated") is not False or creator.get("automatic_sanction") is not False):
        raise ValueError("unexpected evidence classification")
    return {"kind":"inpinity-economic-observation","stored_event_observation":events,
            "synthetic_economy":{"shares":economy["shares"],"creator_window_end":economy["creator_window_end"]},
            "synthetic_creator_review":{"project":creator["project"],"checks":creator["checks"]},
            "rarity_rpc_observation":rarity,"rarity_independently_verified":False,
            "live_market_volume":None,"learning_mutated":False,"reward_reserved":False,
            "consensus_mutated":False,"automatic_sanction":False}
