"""Single-hop synthetic ICS20-style route bookkeeping, not IBC verification."""
import hashlib
import re
import json
from dataclasses import dataclass
from block_evidence import require,digest
from crosschain_coverage import Coverage

@dataclass(frozen=True)
class Route:
    source:str
    destination:str
    origin_denom:str
    destination_channel:str

    def descriptor(self):
        for v in (self.source,self.destination):
            require(type(v) is str and re.fullmatch(r"[a-z0-9][a-z0-9.-]{0,63}",v),"chain")
        require(self.source!=self.destination,"loopback")
        require(type(self.origin_denom) is str and re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}",self.origin_denom),"single native denom")
        require(type(self.destination_channel) is str and re.fullmatch(r"channel-(0|[1-9][0-9]{0,19})",self.destination_channel),"channel")
        trace="transfer/"+self.destination_channel+"/"+self.origin_denom
        return {"source":self.source,"destination":self.destination,"origin_denom":self.origin_denom,
                "trace":trace,"voucher":"ibc/"+hashlib.sha256(trace.encode()).hexdigest().upper()}

def replay(routes,supply,events):
    require(1<=len(routes)<=64 and len(events)<=5000,"route bounds")
    descriptors={k:v.descriptor() for k,v in routes.items()}
    keys=[(d["destination"],d["voucher"]) for d in descriptors.values()]
    require(len(keys)==len(set(keys)),"ambiguous destination voucher")
    require(len({(d["source"],d["origin_denom"]) for d in descriptors.values()})==1,"mixed origin assets")
    c=Coverage.open(supply);head=digest({"schema":"inpinity.asset-route.study.v1","routes":descriptors,"supply":str(supply)})
    for e in events:
        require(set(e)=={"id","kind","route","sequence","units"} and e["route"] in routes,"unknown route/event")
        seq=e["sequence"]
        require(type(seq) is int and 0<seq<2**64,"sequence")
        # Error acknowledgements refund in the same model as a timeout.
        kind="timeout" if e["kind"]=="error_ack" else e["kind"]
        c=c.apply(e["id"],kind,e["route"],str(seq),e["units"])
        head=digest([head,e])
    return {"schema":"inpinity.asset-route.study.v1","routes":descriptors,"coverage":c.report(),"head":head,
            "proofs_authenticated":False,"packet_sent":False,"eureka_supported":False,
            "scope":"synthetic single-hop path and sequence; no IBC clients"}

def demo():
    routes={"a":Route("inpinity-pyramid-1","fixture-1","inpi","channel-7")}
    events=[dict(id="e1",kind="send",route="a",sequence=1,units=100),
            dict(id="e2",kind="error_ack",route="a",sequence=1,units=0),
            dict(id="e3",kind="send",route="a",sequence=2,units=70),
            dict(id="e4",kind="ack",route="a",sequence=2,units=0)]
    return replay(routes,1000,events)
if __name__=="__main__":print(json.dumps(demo(),indent=2))
