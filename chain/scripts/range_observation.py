"""Read-only local range evidence; no claim of live on-chain registration."""
import json
from block_evidence import ROOT,require,digest
import pyramid_range_study as r
import range_registry as registry
from native_migration_inventory import unique

def inspect_slot(path,pin,slot):
    require(type(slot) is int and 1000000<slot<=r.MAX,"extension slot required")
    c=r.coordinate(slot)
    db=registry.connect(path,True)
    try:
        db.execute("BEGIN");cursor=registry.replay(db,pin)
        out={"schema":"inpinity.range-observation.study.v1","genesis_root":ROOT,
             "slot":str(slot),"row":str(c["row"]),"position":str(c["position"]),
             "last_verified_slot":str(cursor["last"]),"cursor_sha256":pin,
             "onchain_registered":False,"economic_rights":False,"source_authenticated":False,
             "learning_mutated":False,"score":None,"proof":None,"status":"UNVERIFIED"}
        if slot>cursor["last"]:return out
        text=f"{slot:020d}"
        item=db.execute("SELECT manifest,pi,phi,manifest_pin,sources FROM segments WHERE first_slot<=? AND last_slot>=?",(text,text)).fetchone()
        require(item is not None,"missing range")
        raw,pi,phi,mp,src=item;m=json.loads(raw,object_pairs_hook=unique)
        require(digest(m)==mp,"manifest pin")
        nodes=[]
        for i,(pd,fd) in enumerate(zip(pi,phi)):
            at=r.coordinate(m["first"]+i)
            nodes.append(r.merkle.slot_leaf_hash(at["row"],at["position"],pd-48,fd-48))
        size=1<<(len(nodes)-1).bit_length()
        nodes.extend([r.merkle.PADDING_HASH]*(size-len(nodes)))
        i=slot-m["first"];idx=i;path_nodes=[]
        while len(nodes)>1:
            path_nodes.append(nodes[idx^1].hex())
            nodes=[r.merkle.internal_hash(nodes[k],nodes[k+1]) for k in range(0,len(nodes),2)]
            idx//=2
        require(nodes[0].hex()==m["range_root"],"range proof root mismatch")
        start=(c["row"]-1)**2+1;end=c["row"]**2
        score=r.row_score(c["row"],c["position"],pi[start-m["first"]:end-m["first"]+1],phi[start-m["first"]:end-m["first"]+1])
        out.update(status="PIN_VERIFIED_SUPPLIED_DIGITS",score=score,pi=pi[i]-48,phi=phi[i]-48,
                   manifest={k:str(v) if type(v) is int else v for k,v in m.items()},
                   manifest_sha256=mp,proof=path_nodes,score_authenticated_by_path=False,
                   source_methods=[x["method"] for x in json.loads(src,object_pairs_hook=unique)["observations"]])
        return out
    finally:db.close()


def canonical_context(path,pin,slot=None,review=None):
    """Mathematical local research only; no reward, chain or learning writes.
    A cached review is supplied only by the local bridge after recomputation."""
    if review is None:
        from canonical_digits import verify_registry
        review=verify_registry(path,pin)
    body=review["body"]
    cursor=registry.audit(path,pin)["cursor"]
    require(review["report_sha256"]==digest(body) and body["schema"]=="inpinity.canonical-prefix-review.v1"
            and body["genesis_root"]==ROOT and body["cursor_sha256"]==pin
            and body["last_verified_slot"]==str(cursor["last"]) and body["manifest_head"]==cursor["head"]
            and body["segments"]==cursor["segments"] and body["complete_rows"]==str(r.coordinate(cursor["last"])["row"])
            and body["mathematical_interval_verified"] is True and body["separate_implementation_agreement"] is True
            and all(body[key] is False for key in ("external_source_authenticated","onchain_registered","economic_rights","learning_mutated","production_authorized")),
            "canonical context mismatch")
    out={"schema":"inpinity.canonical-range-context.v1","review":review,"evidence":"local-mathematical-recomputation",
         "onchain_registered":False,"economic_rights":False,"learning_mutated":False,"production_authorized":False}
    if slot is not None:
        observation=inspect_slot(path,pin,slot)
        out["slot"]=observation
        out["slot_mathematically_reviewed"]=observation["status"]=="PIN_VERIFIED_SUPPLIED_DIGITS" and slot<=cursor["last"]
    return out
