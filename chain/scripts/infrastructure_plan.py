#!/usr/bin/env python3
"""Integer capacity scenarios, not measurements or provider recommendations."""
import argparse
import json
from pathlib import Path
from block_evidence import require,digest
YEAR=365*86400
SCENARIOS={"low":1,"medium":10,"high":100}
def project(years,tps,*,block_seconds=6,header_bytes=2048,tx_bytes=300,index_bytes=200,group=100,helper_bytes=64,replicas=3,retention_days=30):
    for v,lo,hi in ((years,1,1000),(tps,0,10000),(block_seconds,1,60),(header_bytes,1,1000000),(tx_bytes,1,1000000),(index_bytes,0,1000000),(group,1,10000),(helper_bytes,0,1000000),(replicas,1,20),(retention_days,1,3650)):
        require(type(v) is int and lo<=v<=hi,"model bound")
    blocks=years*YEAR//block_seconds;per_block=tps*block_seconds
    tx=blocks*per_block;occupied=(per_block+group-1)//group
    raw_per_block=header_bytes+per_block*tx_bytes
    index_per_block=per_block*index_bytes+occupied*helper_bytes
    raw=blocks*raw_per_block;index=blocks*index_per_block
    hot=min(blocks,retention_days*86400//block_seconds)*(raw_per_block+index_per_block)
    return {"years":years,"tps":tps,"blocks":str(blocks),"transactions":str(tx),
            "raw_archive_bytes":str(raw),"derived_index_bytes":str(index),
            "replicated_archive_bytes":str(replicas*(raw+index)),
            "hot_retention_bytes":str(hot),"hot_disk_with_30pct_free_bytes":str((hot*10+6)//7),
            "raw_payload_floor_bits_per_second":str((8*raw_per_block+block_seconds-1)//block_seconds),
            "occupied_groups_per_block":occupied,"replicas":replicas,
            "assumptions":{"block_seconds":block_seconds,"calendar_days":365,"header_bytes":header_bytes,"transaction_bytes":tx_bytes,
                           "index_bytes_per_tx":index_bytes,"group_size":group,"group_overhead_bytes":helper_bytes,"hot_retention_days":retention_days}}
def build():
    body={"schema":"inpinity.infrastructure-plan.study.v1","scenarios":{k:[project(y,v) for y in (4,20,250,1000)] for k,v in SCENARIOS.items()},
          "provider_candidates":["Hetzner","Netcup","Contabo","OVHcloud","Scaleway","IONOS"],
          "required_measurements":["actual SDK database growth and compaction","validator CPU/RAM and consensus latency under load","RPC/Explorer query concurrency","snapshot restore bandwidth and time","independent failure domains and provider limits"],
          "state_size_included":False,"compression_included":False,"consensus_network_overhead_included":False,
          "provider_verified":False,"production_sizing_approved":False}
    return {"body":body,"report_sha256":digest(body)}
def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output",type=Path)
    args=parser.parse_args()
    report=build()
    if args.output:
        with args.output.open("x") as f:json.dump(report,f,indent=2,sort_keys=True)
    print(json.dumps(report,indent=2,sort_keys=True))
if __name__=="__main__":main()
