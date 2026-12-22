"""Read-only signed knowledge association using existing CometBFT verification.

The successor hash and index pin must be independently retained.
No proof of historical publication, private knowledge or active AI.
"""
import base64
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile

import recovery_checkpoint as cp
from block_evidence import require,hash32,number,ROOT
from native_migration_inventory import unique

SCHEMA="inpinity.knowledge-anchor.study.v1"


def verify(evidence,successor,index,network,genesis,window):
    raw=cp.canonical(evidence)
    require(len(raw)<=cp.MAX_EVIDENCE,"knowledge anchor evidence budget")
    cmd=["go","run","-mod=readonly","./cmd/checkpointverify","--knowledge-anchor",
         successor,index,network,genesis,str(window)]
    result=subprocess.run(cmd,cwd=cp.CHAIN,input=raw,stdout=subprocess.PIPE,check=True,timeout=120)
    report=json.loads(result.stdout,object_pairs_hook=unique)
    body=report["body"]
    require(body["schema"]==SCHEMA and body["network"]==network and
            body["expected_genesis_root"]==genesis and body["window_end"]==str(window) and
            body["following_block_sha256"]==successor and body["index_sha256"]==index and
            body["membership_verified"] is True and body["signed_headers_verified_relative_to_successor"] is True,
            "knowledge anchor identity")
    for flag in ("independent_anchor_authenticated","genesis_state_proof_verified",
                 "knowledge_state_proof_verified","knowledge_existed_at_window_verified",
                 "semantic_replay_verified","stored_on_chain","active_knowledge"):
        require(body[flag] is False,"unexpected knowledge authority")
    require(report["association_sha256"]==hashlib.sha256(SCHEMA.encode()+b"\x00"+cp.canonical(body)).hexdigest(),
            "knowledge association digest mismatch")
    return report


def exercise(rpc,other,network):
    # Existing disposable cold-restore chain has historical blocks 100/101.
    # This is a relative trust fixture, not a production anchor acquisition.
    with tempfile.TemporaryDirectory() as d:
        path=Path(d)
        subprocess.run([sys.executable,"-B",str(cp.CHAIN/"ai-engine/knowledge_study_vectors.py"),
                        "--output",d,"--network",network,"--genesis",ROOT,"--anchor-only"],
                       check=True,timeout=60)
        proof=json.loads((path/"index_proof.json").read_bytes(),object_pairs_hook=unique)
        expected=json.loads((path/"index_expected.json").read_bytes(),object_pairs_hook=unique)
        index=expected["index_sha256"]
        def capture(source):
            return {"proof":proof,
                    "at_window":{"commit":source("commit",height=100),"validators":cp.validators(source,100)},
                    "following":{"commit":source("commit",height=101),"validators":cp.validators(source,101)}}
        a,b=capture(rpc),capture(other)
        successor=hash32(a["following"]["commit"]["signed_header"]["commit"]["block_id"]["hash"])
        report=verify(a,successor,index,network,ROOT,100)
        require(verify(b,successor,index,network,ROOT,100)==report,"knowledge anchor peer mismatch")
        body=report["body"]
        require(body["passport_sha256"]==expected["passport_sha256"] and
                body["content_sha256"]==expected["content_sha256"] and
                body["app_hash_after_window"]==hash32(a["following"]["commit"]["signed_header"]["header"]["app_hash"]),
                "signed knowledge fixture mismatch")
        bad=deepcopy(a)
        for sig in bad["at_window"]["commit"]["signed_header"]["commit"]["signatures"]:
            if number(sig["block_id_flag"])==2:
                raw=bytearray(base64.b64decode(sig["signature"],validate=True));raw[0]^=1
                sig["signature"]=base64.b64encode(raw).decode()
                break
        else:
            raise ValueError("no signed vote")
        for data,anchor,pin,root,window in (
            (bad,successor,index,ROOT,100),
            (a,"0"*64,index,ROOT,100),
            (a,successor,"0"*64,ROOT,100),
            (a,successor,index,"0"*64,100),
            (a,successor,index,ROOT,200),
            (dict(a,following=a["at_window"]),successor,index,ROOT,100)):
            try:
                verify(data,anchor,pin,network,root,window)
            except subprocess.CalledProcessError:
                pass
            else:
                raise ValueError("invalid signed knowledge association accepted")
        return report
