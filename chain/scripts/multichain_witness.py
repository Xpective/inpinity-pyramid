#!/usr/bin/env python3
"""Compare cross-chain anchor candidates with a reverified local checkpoint.
External receipt assertions are never evidence of finality or recoverable state.
"""
import argparse,json
from pathlib import Path
from block_evidence import ROOT,require,digest,hash32
from guardian_attestation import verified_target
from recovery_witness import network,availability,identity
from witness_external import load
from witness_bitcoin import op_return

SCHEMA="inpinity.multichain-witness.study.v1"
CHAINS=("bitcoin","ethereum","osmosis","injective")

def descriptor(target,chain,chain_id):
    require(chain in CHAINS and network(chain_id)==chain_id,"invalid external profile")
    require(target["genesis_root"]==ROOT and target["height"]>0 and target["height"]%1000==0
            and hash32(target["checkpoint_sha256"])==target["checkpoint_sha256"],"invalid checkpoint")
    return {"schema":SCHEMA,"chain":chain,"external_chain_id":chain_id,
            "target":target,"anchor_sha256":target["checkpoint_sha256"],
            "payload_hex":op_return(target["checkpoint_sha256"]).hex() if chain=="bitcoin" else target["checkpoint_sha256"],
            "mode":"UNPUBLISHED_CANDIDATE","external_finality_verified":False}

def compare(target,observations):
    require(type(observations) is list and 0<=len(observations)<=4,"invalid observations")
    seen=set()
    rows=[]
    for o in observations:
        require(set(o)=={"chain","external_chain_id","checkpoint_sha256","reference"},"invalid witness assertion")
        chain=o["chain"]
        require(chain in CHAINS and chain not in seen,"duplicate chain")
        seen.add(chain)
        require(network(o["external_chain_id"])==o["external_chain_id"] and
                hash32(o["reference"])==o["reference"] and
                hash32(o["checkpoint_sha256"])==o["checkpoint_sha256"],"invalid observation")
        rows.append({"chain":chain,"external_chain_id":o["external_chain_id"],"reference":o["reference"],
                     "matches_checkpoint":o["checkpoint_sha256"]==target["checkpoint_sha256"],
                     "external_finality_verified":False})
    return {"schema":SCHEMA,"checkpoint":target,"observations":sorted(rows,key=lambda x:x["chain"]),
            "matching_assertions":sum(x["matches_checkpoint"] for x in rows),
            "divergence_detected":any(not x["matches_checkpoint"] for x in rows),
            "authenticated_external_anchors":0,"state_recovered":False,"consensus_changed":False,
            "required":["independent trusted external headers and finality",
                        "authenticated inclusion of exact checkpoint commitment",
                        "available pinned state export and transaction archives",
                        "independent replay to the committed AppHash"]}

def recover_exports(paths,manifest_pin):
    # Reuse the existing export availability verifier; no chain node is started.
    raw,flags=availability(paths,manifest_pin)
    return {"schema":SCHEMA,"manifest_pin":manifest_pin,"available_copies":flags,
            "export_identity":identity(raw),"export_bytes_reconstructed":True,
            "external_anchor_authenticated":False,"checkpoint_app_hash_replayed":False,
            "state_recovered":False,"consensus_changed":False}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    s=p.add_subparsers(dest="action",required=True)
    c=s.add_parser("checkpoint");c.add_argument("--directory",type=Path,required=True);c.add_argument("--expect",required=True)
    c.add_argument("--observations",type=Path)
    r=s.add_parser("exports");r.add_argument("--expect-manifest",required=True);r.add_argument("paths",type=Path,nargs="+")
    a=p.parse_args()
    if a.action=="exports":out=recover_exports(a.paths,a.expect_manifest)
    else:
        t=verified_target(a.directory,a.expect)
        out=compare(t,load(a.observations) if a.observations else [])
        # Network labels are explicit study labels, not discovered chain IDs.
        out["candidates"]=[descriptor(t,c,c+"-unconfigured") for c in CHAINS]
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
