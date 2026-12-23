"""Conservative delegated private admission review; never signs or broadcasts.

Use fresh Go-verified policy and private-head reports only. This local
restriction is narrower than the consensus authority model: a delegate
must already be eligible at the projected next height and have a safety
margin before expiry. The actual SDK decision is made again on delivery.
"""
import json
import re
import subprocess

import knowledge_policy_observation as policy
import private_genome_cycle as cycle
from knowledge import continuity as c

SCHEMA="inpinity.private-knowledge-scoped-admission-review.v1"
EVIDENCE=SCHEMA+".policy-evidence"
CHARSET="qpzry9x8gf2tvdw0s3jn54khce6mua7l"
require=cycle.require


def address_hex(address):
    # Canonical lowercase Bech32 SDK addresses, not Bech32m.
    require(isinstance(address,str) and re.fullmatch(r"inpi1["+CHARSET+r"]{38,58}",address),
            "canonical Inpinity address required")
    values=[CHARSET.index(ch) for ch in address[5:]]
    check=1
    for v in [ord(ch)>>5 for ch in "inpi"]+[0]+[ord(ch)&31 for ch in "inpi"]+values:
        top=check>>25
        check=((check&0x1ffffff)<<5)^v
        for bit,g in enumerate((0x3b6a57b2,0x26508e6d,0x1ea119fa,0x3d4233dd,0x2a1462b3)):
            if (top>>bit)&1:check^=g
    require(check==1,"address checksum")
    acc=bits=0;raw=bytearray()
    for v in values[:-6]:
        acc=(acc<<5)|v;bits+=5
        while bits>=8:
            bits-=8;raw.append((acc>>bits)&255)
        acc&=(1<<bits)-1
    require(bits<5 and acc==0 and len(raw) in (20,32),"address encoding")
    return raw.hex()


def run_verifier(mode,evidence,*args):
    require(mode=="--policy-head","policy verifier mode")
    raw=cycle.cp.canonical(evidence)
    require(len(raw)<=cycle.cp.MAX_EVIDENCE,"policy evidence size")
    result=subprocess.run(["go","run","-mod=readonly","./cmd/checkpointverify",mode,*map(str,args)],
                          input=raw,cwd=cycle.cp.CHAIN,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=120)
    require(result.returncode==0 and 0<len(result.stdout)<=cycle.MAX_WORK,"policy verifier rejected evidence")
    return json.loads(result.stdout,object_pairs_hook=cycle.local.unique)


def verify(evidence,*,network,authority,anchor,anchor_height,last_height,as_of,trusting_seconds):
    require(type(anchor_height) is int and type(last_height) is int and
            0<anchor_height<last_height<2**63 and last_height-anchor_height<=128,
            "policy observation range")
    require(isinstance(evidence,list) and len(evidence)==2,"two policy proofs required")
    for e in evidence:
        require(isinstance(e,dict) and isinstance(e.get("entries"),list) and
                len(e["entries"])==last_height-anchor_height+1 and
                str(e["entries"][0]["commit"]["signed_header"]["header"]["height"])==str(anchor_height),
                "policy evidence range")
    return policy.verify_pair(evidence,run_verifier,anchor=anchor,network=network,
               genesis=cycle.opening.GENESIS,principal=address_hex(authority),as_of=as_of,
               trusting_seconds=trusting_seconds,last_height=last_height,empty=False)


def prepare(report,private,request,operator,minimum_remaining):
    """Pure check of freshly verified observations and validated work."""
    policy.same_state(report,private)
    require(report["policy_head_verified_relative_to_anchor"] is True and
            report["latest_policy_transition_verified"] is True and
            report["policy_namespace_empty_verified_relative_to_anchor"] is False,
            "configured policy proof required")
    require(type(minimum_remaining) is int and minimum_remaining>=12,"minimum policy margin")
    principal=address_hex(request["authority"]);signer=address_hex(operator)
    require(signer!=principal and report["principal_hex"]==principal,"delegated operator required")
    require(report["network"]==request["chain_id"] and
            report["expected_genesis_root"]==request["genesis_root"],"policy work identity")
    r=report["record"];s=r["State"];g=s["Grant"]
    require(c.hash_ok(r["SHA256"]) and s["Identity"]=={"ChainID":request["chain_id"],
            "GenesisRoot":request["genesis_root"],"Principal":principal},"policy record identity")
    revision=s["Revision"];target=int(request["window_end"]);h=int(report["verified_through_height"])
    require(type(revision) is int and 0<revision<2**64 and type(s["ChangedAt"]) is int and
            0<s["ChangedAt"]<=h-1 and s["Paused"] is False,"policy paused or invalid")
    require(0<target<=2**63-101 and target%100==0 and target<h and
            type(g["Scope"]) is int and g["Scope"] in (2,3) and
            g["Operator"]==signer and type(g["Window"]) is int and g["Window"]==target,
            "operator, scope or window mismatch")
    start,end=g["FromHeight"],g["ThroughHeight"]
    require(type(start) is int and type(end) is int and
            max(target+1,s["ChangedAt"])<=start<=h+1<=end<=target+100 and end-start<100,
            "grant not eligible at projected next height")
    remaining=end-h
    require(remaining>=minimum_remaining,"insufficient operator lease margin")
    require(c.hash_ok(request["commitment_sha256"]) and
            (request["expected_previous_record_sha256"]=="" or c.hash_ok(request["expected_previous_record_sha256"])),
            "invalid commitment request")
    message={"@type":"/inpinity.ai.v1.MsgSubmitScopedPrivateGenome","signer":operator,
             "expected_revision":str(revision),"window_end":request["window_end"],
             "expected_previous_record_sha256":request["expected_previous_record_sha256"],
             "commitment_sha256":request["commitment_sha256"]}
    return {"operator":operator,"operator_hex":signer,"policy_principal_hex":principal,
            "policy_revision":str(revision),"policy_sha256":r["SHA256"],
            "policy_from_height":start,"policy_through_height":end,
            "policy_remaining_blocks_at_observation":remaining,"same_state_policy_verified":True,
            "projected_next_height":h+1,"unsigned_message_sha256":c.pin(SCHEMA+".message",message)},message
