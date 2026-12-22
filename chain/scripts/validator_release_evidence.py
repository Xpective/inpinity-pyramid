"""Release-bound validator evidence; local RPC observations, not operator proof."""
import base64
import hashlib
import re
from block_evidence import ROOT, digest, hash32, number, require, block_record
import recovery_checkpoint as cp
from validator_window import address

SCHEMA = "inpinity.validator-release-evidence.study.v1"


def fingerprint(binary, genesis):
    with binary.open("rb") as stream:
        return {"binary_sha256": hashlib.file_digest(stream, "sha256").hexdigest(),
                "genesis_sha256": hashlib.sha256(genesis).hexdigest(), "genesis_root": ROOT}


def identity(network, release, statuses, ids, weights):
    require(type(network) is str and 0<len(network)<=128, "network identity")
    require(set(release)=={"binary_sha256","genesis_sha256","genesis_root"} and release["genesis_root"]==ROOT
            and all(hash32(v)==v for v in release.values()), "release identity")
    require(len(statuses)==len(ids)==len(weights)==4 and len(set(ids))==4
            and all(type(i) is str and re.fullmatch(r"[a-f0-9]{40}",i) for i in ids)
            and all(type(p) is int and p>0 for p in weights)
            and sum(weights)<=(2**63-1)//8, "validator inventory")
    nodes=[]
    for status,node_id,power in zip(statuses,ids,weights):
        n=status["node_info"]; v=status["validator_info"]
        require(n["network"]==network and n["id"]==node_id and number(v["voting_power"])==power,
                "validator node or power mismatch")
        pub=v["pub_key"]
        key=base64.b64decode(pub["value"],validate=True)
        require(pub["type"]=="tendermint/PubKeyEd25519" and len(key)==32
                and address(v["address"])==hashlib.sha256(key).digest()[:20].hex().upper(),
                "consensus public key/address mismatch")
        nodes.append({"node_id":node_id,"address":address(v["address"]),"power":power,
                      "public_key_base64":base64.b64encode(key).decode("ascii")})
    require(len({n["address"] for n in nodes})==4, "duplicate consensus identity")
    return {"schema":SCHEMA,"network":network,"release":dict(release),
            "validators":nodes,"independent_operators_authenticated":False}


def quorum(manifest, offline):
    nodes=manifest["validators"]
    require(type(offline) is list and all(type(i) is int and 0<=i<len(nodes) for i in offline)
            and len(set(offline))==len(offline), "offline inventory")
    total=sum(n["power"] for n in nodes)
    active=total-sum(nodes[i]["power"] for i in offline)
    minimum=2*total//3+1
    return {"offline":sorted(offline),"active_power":active,"total_power":total,
            "required_power":minimum,"margin":active-minimum,"quorum_possible":active>=minimum}


def verify_peer(rpc, manifest, node_index, h, expected_block, verifier=cp.verify_headers):
    node=manifest["validators"][node_index]
    network=manifest["network"]
    def check_status():
        s=rpc("status")
        require(s["node_info"]["id"]==node["node_id"] and s["node_info"]["network"]==network
                and s["sync_info"]["catching_up"] is False
                and number(s["sync_info"]["latest_block_height"])>h+1
                and address(s["validator_info"]["address"])==node["address"]
                and number(s["validator_info"]["voting_power"])==node["power"],
                "peer changed or not caught up")
    check_status()
    record=block_record(rpc,h,network=network)
    evidence=cp.capture(rpc,network,[record])
    expected={n["address"]:(n["power"],n["public_key_base64"]) for n in manifest["validators"]}
    for name in ("validators","following_validators"):
        actual={}
        for v in evidence[name]:
            addr=address(v["address"]);pub=v["pub_key"]
            require(addr not in actual and pub["type"]=="tendermint/PubKeyEd25519","duplicate or unsupported public key")
            actual[addr]=(number(v["voting_power"]),pub["value"])
        require(actual==expected,"signed validator inventory differs")
    v=verifier(evidence)
    require(v["network"]==network and v["height"]==h and v["following_height"]==h+1
            and v["block"]==record["block_hash"]==expected_block
            and v["total_power"]==sum(n["power"] for n in manifest["validators"])
            and v["total_power"]>=v["signed_power"]>2*v["total_power"]//3,
            "verified peer anchor or quorum mismatch")
    check_status()
    return {"node_id":node["node_id"],"height":h,"block":v["block"],
            "following_block":v["following_block"],"app_hash":v["app_hash_after_h"],
            "validator_set_hash":v["validator_set_hash"],
            "following_validator_set_hash":v["following_validator_set_hash"],
            "signed_power":v["signed_power"],"total_power":v["total_power"],
            "evidence_sha256":digest(evidence)}


def agreement(manifest, manifest_pin, reports, anchors):
    require(digest(manifest)==manifest_pin,"validator identity pin mismatch")
    require(type(anchors) is dict and len(anchors)==2
            and all(type(h) is int and h>1 and hash32(b)==b for h,b in anchors.items()),"anchor inventory")
    ids={n["node_id"] for n in manifest["validators"]}
    require(len(ids)==4 and len(reports)==len(ids)*len(anchors),"incomplete peer evidence")
    groups={};seen=set()
    fields=("block","following_block","app_hash","validator_set_hash","following_validator_set_hash")
    total=sum(n["power"] for n in manifest["validators"])
    for row in reports:
        key=(row["height"],row["node_id"])
        require(key[0] in anchors and key[1] in ids and key not in seen,"duplicate or foreign peer checkpoint")
        seen.add(key)
        require(row["block"]==anchors[key[0]] and row["total_power"]==total
                and total>=row["signed_power"]>2*total//3,"peer anchor or quorum mismatch")
        require(all(hash32(row[k])==row[k] for k in fields+("evidence_sha256",)),"invalid peer hash")
        point={k:row[k] for k in fields}
        require(groups.setdefault(key[0],point)==point,"historical peer AppHash or header divergence")
    body={"schema":"inpinity.validator-peer-agreement.study.v1","identity_sha256":manifest_pin,
          "checkpoints":[{"height":h,**groups[h]} for h in sorted(groups)],
          "reports":sorted(reports,key=lambda r:(r["height"],r["node_id"])),
          "scope":"verified observations from supplied local RPCs and pinned anchor",
          "independent_operators_authenticated":False,"state_replay_verified":False,
          "production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}
