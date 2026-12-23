"""Read-only pairing of native observation and canonical mathematical review.

The digest identifies these two observations; it is not a consensus
signature, simultaneous snapshot, or proof of extension admission.
"""
from math import isqrt
import re
from block_evidence import ROOT,require,digest

MAX_ROWS=1048
def plan(ordinal,last,lookahead=2):
    require(type(ordinal) is int and 1<=ordinal<2**53,"candidate ordinal")
    require(type(last) is int and 1000000<=last<=MAX_ROWS**2 and isqrt(last)**2==last,"complete mathematical frontier")
    require(type(lookahead) is int and 1<=lookahead<=16,"lookahead budget")
    target=max(1000000,ordinal)
    row=isqrt(target-1)+1
    desired=row+lookahead
    capped=min(desired,MAX_ROWS)
    # Never recommend shrinking an existing verified prefix.
    next_last=max(last,capped*capped)
    return {"candidate_ordinal":str(ordinal),"candidate_required_slot":str(target),
            "reviewed_last_slot":str(last),"lookahead_rows":lookahead,
            "desired_rows":str(desired),"bounded_target_rows":str(isqrt(next_last)),
            "bounded_target_slot":str(next_last),"additional_digits":str(next_last-last),
            "uncovered_candidate_slots":str(max(0,target-last)),
            "budget_exhausted":desired>MAX_ROWS,"current_candidate_outside_budget":target>MAX_ROWS**2,
            "automatic_append":False,"onchain_registered":False}

def pair(native,canonical):
    if native is not None:
        require(native["schema"]=="inpinity.explorer.native-local.v1" and native["production_authorized"] is False
                and type(native["independently_verified"]) is bool and type(native["height"]) is int
                and native["ordinal"]==native["height"]-1
                and re.fullmatch(r"inpinity-local-[a-f0-9]{24}",native["network"])
                and all(re.fullmatch(r"[a-f0-9]{64}",native[k]) for k in ("genesis_sha256","app_hash")),
                "native observation scope")
    if canonical is not None:
        b=canonical["review"]["body"]
        require(canonical["schema"]=="inpinity.canonical-range-context.v1"
                and canonical["evidence"]=="local-mathematical-recomputation"
                and canonical["review"]["report_sha256"]==digest(b)
                and b["schema"]=="inpinity.canonical-prefix-review.v1" and b["genesis_root"]==ROOT
                and b["mathematical_interval_verified"] is True and b["separate_implementation_agreement"] is True
                and all(canonical[k] is False and b[k] is False for k in ("onchain_registered","economic_rights","learning_mutated","production_authorized"))
                and b["external_source_authenticated"] is False,"canonical review scope")
        last=int(b["last_verified_slot"])
        require(str(last)==b["last_verified_slot"] and 1000000<last<=MAX_ROWS**2 and str(isqrt(last))==b["complete_rows"] and isqrt(last)**2==last,"canonical complete rows")
    body={"schema":"inpinity.frontier-pair.study.v1","genesis_root":ROOT,
          "native":native,"canonical":canonical,
          "plan":plan(native["ordinal"],last) if native is not None and canonical is not None else None,
          "atomic_consensus_snapshot":False,"extension_admitted":False,
          "learning_mutated":False,"economic_rights":False,"production_authorized":False}
    return {"body":body,"checkpoint_sha256":digest(body)}
