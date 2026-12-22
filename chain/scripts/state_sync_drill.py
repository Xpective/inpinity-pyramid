#!/usr/bin/env python3
"""Real disposable CometBFT/SDK snapshot state-sync drill.
Never accepts an operator home, RPC address, or validator key."""
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess as sp
import sys
import tempfile
import time
import tomllib

import node_restore as restore
from block_evidence import ROOT,number,require,block_record,digest

def update(path,section,values):
    # Only update the exact TOML section, not other "enable" settings.
    raw=path.read_text()
    m=re.search(r"(?m)^\["+re.escape(section)+r"\]\s*$",raw)
    require(m is not None,"missing config section "+section)
    next_section=re.search(r"(?m)^\[",raw[m.end():])
    end=m.end()+next_section.start() if next_section else len(raw)
    body=raw[m.end():end]
    for key,value in values.items():
        body,n=re.subn(r"(?m)^"+re.escape(key)+r"\s*=.*$",key+" = "+value,body)
        require(n==1,"missing/ambiguous config key "+key)
    output=raw[:m.end()]+body+raw[end:]
    parsed=tomllib.loads(output)[section]
    expected=tomllib.loads("".join(k+" = "+v+"\n" for k,v in values.items()))
    require(all(parsed[k]==v for k,v in expected.items()),"config roundtrip")
    path.write_text(output)

def snapshot_heights(home,tip,minimum=20):
    """Filesystem readiness only, not a proof of valid snapshot contents."""
    root=home/"data/snapshots"
    found=set()
    for path in root.glob("*/*/*"):
        if path.is_file() and path.stat().st_size>0 and path.parent.parent.name.isdigit():
            h=int(path.parent.parent.name)
            if h>=minimum and h+2<tip:found.add(h)
    return found

def wait_common_snapshot(sources,timeout=60):
    # Both providers must have a common retained snapshot after the
    # trusted anchor. Actual restoration and AppHash checks still required.
    deadline=time.monotonic()+timeout
    while time.monotonic()<deadline:
        heights=[snapshot_heights(home,number(rpc("status")["sync_info"]["latest_block_height"])) for home,rpc in sources]
        common=set.intersection(*heights)
        if common:return max(common)
        time.sleep(.25)
    raise ValueError("No common retained snapshot above trust anchor")

def wait_snapshot(home,log,rpc):
    deadline=time.monotonic()+40
    while time.monotonic()<deadline:
        tip=number(rpc("status")["sync_info"]["latest_block_height"])
        # Snapshot store layout is height/format/chunk. Require a completed
        # snapshot directory with at least one nonempty chunk and a successor.
        heights=snapshot_heights(home,tip,minimum=10)
        if heights:
            return max(heights)
        time.sleep(.25)
    raise restore.startup_error(home,"running",log,"Provider did not produce snapshot chunks")

def drill(tmp):
    binary=tmp/"chaind"
    sp.run(["go","build","-mod=readonly","-o",binary,"./cmd/chaind"],cwd=restore.CHAIN,
           check=True,env=dict(os.environ,GOMAXPROCS="2"))
    env={"HOME":str(tmp),"TMPDIR":str(tmp),"PATH":os.environ["PATH"]}
    network="inpinity-state-sync-"+secrets.token_hex(6)
    source,witness,target=(tmp/name for name in ("provider","witness","snapshot-follower"))
    with (tmp/"private-setup.log").open("wb") as log:
        def cli(home,*args):
            sp.run([binary,*args,"--home",home],cwd=tmp,env=env,stdout=log,stderr=log,
                   check=True,timeout=60)
        cli(source,"init","snapshot-provider","--chain-id",network)
        key=["--keyring-backend","test"]
        cli(source,"keys","add","validator",*key)
        cli(source,"genesis","add-genesis-account","validator","100000000stake",*key)
        cli(source,"genesis","gentx","validator","100000000stake","--chain-id",network,*key)
        cli(source,"genesis","collect-gentxs")
        genesis=source/"config/genesis.json";draft=tmp/"genesis.json"
        sp.run([sys.executable,"-B",restore.CHAIN.parent/"scripts/build_production_genesis.py",
                "--input",genesis,"--output",draft],check=True,stdout=log)
        draft.replace(genesis)
        cli(source,"genesis","validate")
        for home in (witness,target):
            cli(home,"init",home.name,"--chain-id",network)
            shutil.copyfile(genesis,home/"config/genesis.json")
        for home in (source,witness,target):
            restore.configure(home)
            # All three are independently keyed processes on one loopback IP.
            # CometBFT's default duplicate-IP guard otherwise prevents the
            # already connected providers from accepting the third peer.
            update(home/"config/config.toml","p2p",{"allow_duplicate_ip":"true"})
        for home in (source,witness):
            update(home/"config/app.toml","state-sync",{"snapshot-interval":"10","snapshot-keep-recent":"0"})
        with tempfile.TemporaryFile(dir=tmp) as source_log, tempfile.TemporaryFile(dir=tmp) as witness_log, restore.run_node(binary,source,env,network,31,source_log,snapshot_provider=True,snapshot_keep_recent=0) as (rpc,first,p2p,port):
            provider=f'{first["node_info"]["id"]}@127.0.0.1:{p2p}'
            source_snapshot=wait_snapshot(source,source_log,rpc)
            with restore.run_node(binary,witness,env,network,40,witness_log,provider,snapshot_provider=True,snapshot_keep_recent=0) as (other,second,witness_p2p,port2):
                witness_snapshot=wait_snapshot(witness,witness_log,other)
                # Accelerated blocks can rotate a five-snapshot window
                # during discovery/chunk download. In this disposable,
                # time-bounded test only, retain all generated snapshots.
                # The actual failure cause was not conclusively diagnosed.
                common=wait_common_snapshot([(source,rpc),(witness,other)])
                print("Snapshot chunk presence",{"provider":source_snapshot,"witness":witness_snapshot,
                      "common_retained_height":common,"keep_recent":0},flush=True)
                anchor=block_record(rpc,20,network=network)
                require(anchor==block_record(other,20,network=network),"trusted anchor disagreement")
                require(first["node_info"]["id"]!=second["node_info"]["id"] and port!=port2,"distinct RPC witnesses required")
                update(target/"config/config.toml","statesync",{"enable":"true","rpc_servers":json.dumps(f"http://127.0.0.1:{port},http://127.0.0.1:{port2}"),
                    "trust_height":"20","trust_hash":json.dumps(anchor["block_hash"].upper()),
                    "trust_period":'"1h"',"discovery_time":'"5s"',"chunk_request_timeout":'"10s"',"max_snapshot_chunks":"1024"})
                # Dedicated output for this new node only. Never print raw logs.
                witness_peer=f'{second["node_info"]["id"]}@127.0.0.1:{witness_p2p}'
                with tempfile.TemporaryFile(dir=tmp) as snapshot_log:
                    with restore.run_node(binary,target,env,network,40,snapshot_log,provider+","+witness_peer,probe_http=True) as (synced,status,_,_):
                        require(number(status["validator_info"].get("voting_power",0))==0,"snapshot target unexpectedly signs")
                        peers=synced("net_info")["peers"]
                        connected={v["node_info"]["id"] for v in peers}
                        require(connected.intersection({first["node_info"]["id"],second["node_info"]["id"]}),"no snapshot provider peer")
                        print("State-sync connected provider count",len(connected.intersection({first["node_info"]["id"],second["node_info"]["id"]})),flush=True)
                        require(status["node_info"]["id"] not in (first["node_info"]["id"],second["node_info"]["id"]),"target identity collision")
                        earliest=number(status["sync_info"]["earliest_block_height"])
                        snapshot_log.flush()
                        snapshot_log.seek(0)
                        raw=snapshot_log.read(8*1024*1024+1)
                        require(len(raw)<=8*1024*1024 and b"Snapshot restored" in raw,"snapshot restore marker missing")
                        require(earliest>1,"block history not truncated; possible full block replay")
                        info=synced("abci_info")["response"];height=number(info["last_block_height"])
                        app_hash=base64.b64decode(info["last_block_app_hash"],validate=True).hex()
                        deadline=time.monotonic()+30
                        while min(number(node("status")["sync_info"]["latest_block_height"]) for node in (rpc,other))<=height+1:
                            require(time.monotonic()<deadline,"missing historical successor")
                            time.sleep(.2)
                        a,b=(block_record(node,height+1,network=network) for node in (rpc,other))
                        require(a==b and a["prior_app_hash"]==app_hash,"state-synced AppHash mismatch")
                        body={"schema":"inpinity.state-sync-drill.v1","network":network,"genesis_root":ROOT,
                              "trust_height":20,"trust_hash":anchor["block_hash"],"earliest_block_height":earliest,
                              "common_retained_snapshot_height":common,"temporary_keep_recent":0,
                              "verified_height":height,"app_hash":app_hash,"two_rpc_agreement":True,
                              "snapshot_restore_marker":True,"state_sync_verified_disposable":True,
                              "independent_operators_authenticated":False,"production_authorized":False,"existing_chain_mutated":False}
                    # run_node also independently probes the restored Pyramid HTTP API.
                return {"body":body,"report_sha256":digest(body)}

if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="inpinity-state-sync-") as folder:
        print(json.dumps(drill(Path(folder)),indent=2,sort_keys=True),flush=True)
