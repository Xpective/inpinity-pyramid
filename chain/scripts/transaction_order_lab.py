"""Offline ordering comparison only. Never proposes or executes a block."""
import base64
import hashlib
import math
from block_evidence import require,hash32,digest
from subbatch_archive import data_hash

def compare(archive):
    require(archive["schema"]=="inpinity.isbp.archive.v0" and 1<=len(archive["blocks"])<=1000,"archive")
    reports=[]
    for j,b in enumerate(archive["blocks"]):
        require(b["height"]==archive["blocks"][0]["height"]+j,"height gap")
        tx=[base64.b64decode(v,validate=True) for v in b["txs"]]
        require(len(tx)<=131072 and len(tx)==len(b["codes"]) and data_hash(tx).hex()==hash32(b["data_hash"]),"original data mismatch")
        ids=[hashlib.sha256(t).hexdigest() for t in tx]
        # Synthetic reference assignment only, never slot consumption.
        def key(i):
            index=int(ids[i],16)%1000000
            row=math.isqrt(index)+1
            return row,index-(row-1)**2+1,ids[i],i
        order=sorted(range(len(tx)),key=key)
        reports.append({"height":b["height"],"transactions":len(tx),"original_data_hash":b["data_hash"],
                        "candidate_data_hash":data_hash([tx[i] for i in order]).hex(),
                        "order_changed":order!=list(range(len(tx))),"candidate_original_indices":order})
    return {"schema":"inpinity.transaction-order.study.v1","blocks":len(reports),
            "changed_blocks":sum(r["order_changed"] for r in reports),"report_sha256":digest(reports),
            "reference_mapping":"synthetic_hash_modulo_not_DEC_002","execution_replayed":False,
            "consensus_changed":False,"slot_consumed":False,"rows":reports}
