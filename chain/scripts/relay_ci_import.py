#!/usr/bin/env python3
"""Import pinned disposable IBC CI evidence, not an independent proof verifier."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import tempfile

import relay_journal as j

REPORT_LIMIT=16*1024*1024
ARTIFACT_LIMIT=512*1024
TRANSITIONS={"packet_send":"send","packet_recv":"receive_success","packet_ack":"ack_success",
             "timeout_send":"send","timeout_refund":"timeout","error_ack_send":"send",
             "error_ack_recv":"receive_error","error_ack_refund":"ack_error"}

def require(ok,message):
    j.require(ok,message)

def hash_bytes(raw):
    return hashlib.sha256(raw).hexdigest()

def hex_bytes(value,limit):
    require(type(value) is str and len(value)<=2*limit,"hex size")
    raw=bytes.fromhex(value)
    require(raw.hex()==value,"noncanonical hex")
    return raw

def b64(value,limit):
    require(type(value) is str and len(value)<=4*((limit+2)//3),"base64 size")
    raw=base64.b64decode(value,validate=True)
    require(len(raw)<=limit and base64.b64encode(raw).decode()==value,"base64 canonical form")
    return raw

def read_report(path,expected):
    j.sha(expected)
    require(path.is_file() and not path.is_symlink(),"report file required")
    with path.open("rb") as f:
        raw=f.read(REPORT_LIMIT+1)
    require(len(raw)<=REPORT_LIMIT and hash_bytes(raw)==expected,"report pin mismatch or size")
    doc=json.loads(raw,object_pairs_hook=j.unique)
    require(doc["schema"]=="inpinity.native-ibc-process-review.v1","report schema")
    j.sha(doc["test_binary_sha256"])
    require(doc["separate_os_processes"] is True and doc["packet_relay_completed"] is True and
            doc["relay_transport"]=="loopback_http_jsonrpc","fixture scope")
    for flag in ("production_authorized","public_rpc_enabled","external_relayer","independent_operators_authenticated"):
        require(doc[flag] is False,"unexpected authorization or transport")
    require(len(set(doc["worker_pids"]+[doc["controller_pid"]]))==3 and len(doc["worker_pids"])==2,"worker identities")
    directions=doc["directions"];pins=doc["genesis_sha256"];hs=doc["handshake"]
    require(len(directions)==2 and len(pins)==2,"route count")
    networks=[directions[0]["Source"],directions[0]["Destination"]]
    require(directions[1]["Source"]==networks[1] and directions[1]["Destination"]==networks[0],"route direction")
    require(hs["BothConnectionsOpen"] is True and hs["BothChannelsOpen"] is True,"open route required")
    p=j.profile({side:{"network":networks[i],"genesis_sha256":pins[i],"port":"transfer","channel":hs["Channel"+side.upper()]}
                 for i,side in enumerate(("a","b"))})
    transfers=hs["Transfers"];receipts=transfers["Receipts"];artifacts=transfers["JournalArtifacts"]
    require(len(receipts)==len(artifacts)==19,"packet observation count")
    require(transfers["PacketsSettled"]==3 and transfers["TimeoutsSettled"]==2 and transfers["ErrorAcksSettled"]==2,"packet outcome count")
    return p,receipts,artifacts

def decode_observation(p,receipt,encoded):
    raw=b64(encoded,ARTIFACT_LIMIT)
    artifact=json.loads(raw,object_pairs_hook=j.unique)
    j.fields(artifact,"action receipt proofs packet data_hex ack_hex")
    j.fields(receipt,"Network Transition TxSHA256 FollowingBlockHash Height")
    require(artifact["receipt"]==receipt,"receipt identity")
    action=artifact["action"];v=artifact["packet"]
    require(TRANSITIONS.get(receipt["Transition"])==action,"transition identity")
    j.packet(p,v)
    require(hash_bytes(hex_bytes(artifact["data_hex"],4096))==v["data_sha256"],"packet payload digest")
    ack=hex_bytes(artifact["ack_hex"],4096)
    if action.startswith(("ack_","receive_")):
        body=json.loads(ack,object_pairs_hook=j.unique)
        if action.endswith("_success"):
            require(body=={"result":"AQ=="},"unexpected success acknowledgement")
        else:
            require(type(body) is dict and set(body)=={"error"} and type(body["error"]) is str and body["error"],"error acknowledgement")
    else:
        require(not ack,"unexpected acknowledgement")
    src=v["source"];dst=j.other(src)
    side=dst if action.startswith("receive_") else src
    require(receipt["Network"]==p[side]["network"],"receipt network")
    height=j.uint(receipt["Height"],1,2**63-2)
    tx=j.sha(receipt["TxSHA256"]);following=j.sha(receipt["FollowingBlockHash"])
    seq=v["sequence"]
    def key(kind,s):
        route=p[s]
        return f"{kind}/ports/{route['port']}/channels/{route['channel']}/sequences/{seq}".encode().hex()
    commitment=v["commitment"]
    if action=="send":
        expected=[(src,key("commitments",src),commitment)]
    elif action.startswith("receive_"):
        expected=[(dst,key("receipts",dst),"01"),(dst,key("acks",dst),hash_bytes(ack))]
    elif action.startswith("ack_"):
        expected=[(src,key("commitments",src),""),(dst,key("acks",dst),hash_bytes(ack))]
    else:
        expected=[(src,key("commitments",src),""),(dst,key("receipts",dst),"")]
    proofs=artifact["proofs"]
    require(type(proofs) is list and len(proofs)==len(expected),"proof count")
    for i,(proof,(s,k,value)) in enumerate(zip(proofs,expected)):
        j.fields(proof,"network height app_hash following_block_hash timestamp_ns key_hex value_hex proof signed_header")
        require(proof["network"]==p[s]["network"] and proof["key_hex"]==k and proof["value_hex"]==value,"proof identity/value")
        j.uint(proof["height"],1,2**63-2);j.uint(proof["timestamp_ns"],1)
        j.sha(proof["app_hash"]);j.sha(proof["following_block_hash"])
        require(bool(b64(proof["proof"],1024*1024)),"missing proof bytes")
        require(type(proof["signed_header"]) is dict and set(proof["signed_header"])=={"header","commit"},"missing signed header")
        if i==0:
            require(proof["height"]==height and proof["following_block_hash"]==following,"receipt proof anchor")
        elif action.startswith("receive_"):
            require(all(proof[k]==proofs[0][k] for k in ("height","app_hash","following_block_hash","timestamp_ns")),"receive proof anchor")
    ev={"network":receipt["Network"],"tx_sha256":tx,"height":height,"app_hash":proofs[0]["app_hash"],"artifact_sha256":hash_bytes(raw)}
    if ack:
        ev["ack_sha256"]=hash_bytes(ack)
    if action=="timeout":
        ev.update(proof_revision=j.revision(p[dst]["network"]),proof_height=proofs[1]["height"]+1,
                  proof_timestamp_ns=proofs[1]["timestamp_ns"])
    return {"packet":v,"action":action,"evidence":ev}

def import_report(report,expected,database):
    require(not database.exists() and not database.is_symlink(),"journal already exists")
    p,receipts,artifacts=read_report(report,expected)
    rows=[decode_observation(p,r,a) for r,a in zip(receipts,artifacts)]
    # Independently replay the closed journal state machine before
    # publishing; this does not authenticate the supplied proof bytes.
    states={}
    for row in rows:
        j.apply(p,states,row)
    counts={stage:sum(s["stage"]==stage for s in states.values()) for stage in j.TERMINAL}
    require(counts=={"acknowledged_success":3,"acknowledged_error":2,"timed_out":2} and len(states)==7,"terminal lifecycle mismatch")
    with tempfile.TemporaryDirectory(dir=database.parent) as tmp:
        staged=Path(tmp)/"journal.sqlite"
        head=j.init(staged,p)
        for row in rows:
            result=j.append(staged,head,row)
            require(result["inserted"],"duplicate observation")
            head=result["head"]
        status=j.status(staged,head)
        require(status["records"]==19,"journal count")
        os.link(staged,database)
    return {"schema":"inpinity.relay-ci-import.v1","report_sha256":expected,"head":head,
            "records":19,"packets":7,"outcomes":counts,"fixture_evidence_imported":True,
            "evidence_authenticated":False,"transaction_inclusion_independently_verified":False,
            "broadcast_enabled":False,"production_authorized":False}

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--report",required=True,type=Path)
    parser.add_argument("--expect-report",required=True)
    parser.add_argument("--database",required=True,type=Path)
    args=parser.parse_args()
    print(json.dumps(import_report(args.report,args.expect_report,args.database),sort_keys=True,indent=2))

if __name__=="__main__":
    main()
