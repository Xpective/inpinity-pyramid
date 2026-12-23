"""Read-only, two-peer policy observations for an explicit trusted anchor.

No signer, broadcast, automatic activation, or assertion of live permission.
The same-host fixture cannot establish independent operator trust.
"""
import base64

from block_evidence import require, number
import knowledge_observation as obs
import recovery_checkpoint as cp

PREFIX=b"\x09"
SCHEMA="inpinity.ai.policy-head-observation.study.v1"


def capture(rpc,network,start,last,*,empty=False):
    require(type(start) is int and type(last) is int and
            0<start<last<2**63 and last-start<=128,"policy adjacent budget")
    status=rpc("status")
    require(status["node_info"]["network"]==network and
            status["sync_info"]["catching_up"] is False and
            number(status["sync_info"]["latest_block_height"])>last,
            "policy observation must be historical")
    entries=[];total=0
    for height in range(start,last+1):
        row={"commit":rpc("commit",height=height),"validators":cp.validators(rpc,height)}
        total+=len(cp.canonical(row))
        require(total<=cp.MAX_EVIDENCE,"policy header evidence budget")
        entries.append(row)
    if empty:
        head=obs.state_query(rpc,PREFIX,last-1,allow_absence=True)
        current=previous=None
    else:
        head=obs.state_query(rpc,PREFIX+bytes(8),last-1)
        raw=base64.b64decode(head["Value"],validate=True)
        require(len(raw)==8,"policy pointer length")
        rev=int.from_bytes(raw,"big")
        require(rev>0,"positive policy revision required")
        current=obs.state_query(rpc,PREFIX+raw,last-1)
        previous=obs.state_query(rpc,PREFIX+(rev-1).to_bytes(8,"big"),last-1) if rev>1 else None
    evidence={"entries":entries,"head":head,"current":current,"previous":previous}
    require(len(cp.canonical(evidence))<=cp.MAX_EVIDENCE,"policy evidence budget")
    return evidence


def verify_pair(evidence,verify,*,anchor,network,genesis,principal,as_of,trusting_seconds,last_height,empty):
    """Call a trusted local executable adapter for BOTH raw proof bundles."""
    require(isinstance(evidence,list) and len(evidence)==2 and type(empty) is bool,"two policy proofs required")
    require(type(last_height) is int and 1<last_height<2**63 and
            type(trusting_seconds) is int and 0<trusting_seconds<=14*86400,"policy observation bounds")
    for e in evidence:
        require(isinstance(e,dict) and set(e)=={"entries","head","current","previous"} and
                (e["current"] is None)==empty and
                (not empty or e["previous"] is None) and
                len(cp.canonical(e))<=cp.MAX_EVIDENCE,"policy evidence profile")
    reports=[verify("--policy-head",e,anchor,network,genesis,principal,as_of,trusting_seconds,last_height)
             for e in evidence]
    require(reports[0]==reports[1],"policy peer disagreement")
    r=reports[0]
    require(r["schema"]==SCHEMA and r["anchor"]==anchor and r["network"]==network and
            r["expected_genesis_root"]==genesis and r["principal_hex"]==principal and
            r["verified_through_height"]==str(last_height) and r["state_height"]==str(last_height-1) and
            r["header_lineage_verified_relative_to_anchor"] is True and
            r["policy_head_verified_relative_to_anchor"] is (not empty) and
            r["policy_namespace_empty_verified_relative_to_anchor"] is empty and
            r["latest_policy_transition_verified"] is (not empty) and
            ((r["record"] is None) if empty else isinstance(r["record"],dict)),"policy proof classification")
    for flag in ("independent_anchor_authenticated","latest_network_tip_verified",
                 "full_policy_history_verified","execution_authorized","production_authorized"):
        require(r[flag] is False,"unexpected policy verifier authority")
    return r


def same_state(policy,private):
    """Compare freshly verified observations, never imported report claims.

    This binds observation context for future manual outbox review only.
    It does not evaluate scope, expiry, or authorize a message.
    """
    for field in ("anchor","network","expected_genesis_root","verified_through_height",
                  "state_height","last_block","app_hash"):
        require(policy[field]==private[field],"policy and private observation differ: "+field)
    require(policy["header_lineage_verified_relative_to_anchor"] is True and
            private["header_lineage_verified_relative_to_anchor"] is True and
            policy["execution_authorized"] is False,"unverified observation")
    return {"same_state_observation":True,"state_height":policy["state_height"],
            "app_hash":policy["app_hash"],"execution_authorized":False,
            "latest_network_tip_verified":False}
