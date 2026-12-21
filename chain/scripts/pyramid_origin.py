#!/usr/bin/env python3
"""Proof-of-origin descriptor, not a minted NFT or proof of ownership."""
import argparse
import json
import sys
from block_evidence import ROOT,NETWORK,digest,require
from verify_slot_proof import verify,MAX_JSON
from native_migration_inventory import unique
from recovery_witness import network as network_name

def origin(doc,index,network=NETWORK):
    proof=verify(doc,ROOT,1000000,index)
    identity={"schema":"inpinity.pyramid-origin.study.v1","network":network_name(network),
              "genesis_root":ROOT,"slot_id":str(index+1),"global_index":str(index),
              "pi":proof["pi"],"phi":proof["phi"]}
    return {**identity,"origin_id":digest(identity),"proof_verified":True,
            "network_authenticated_by_proof":False,"ownership_verified":False,"nft_minted":False,"transferable":False,
            "creator_rights":False,"reputation_authenticated":False}

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--index",type=int,required=True)
    p.add_argument("--network",default=NETWORK,help="externally selected profile label, not a proof claim")
    args=p.parse_args()
    raw=sys.stdin.buffer.read(MAX_JSON+1)
    require(len(raw)<=MAX_JSON,"proof too large")
    print(json.dumps(origin(json.loads(raw,object_pairs_hook=unique),args.index,args.network),indent=2))
