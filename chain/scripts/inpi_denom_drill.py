#!/usr/bin/env python3
"""Fresh disposable SDK INPI denomination rehearsal. Never uses the operator's home."""
import base64
import http.client
import json
import os
from pathlib import Path
import secrets
import subprocess as sp
import sys
import tempfile
import time

import node_restore as restore
import supply_check as supply

DENOM = "inpi"


def native_probe(port,rpc):
    deadline=time.monotonic()+30
    while True:
        height=restore.number(rpc("abci_info")["response"]["last_block_height"])
        def read(path):
            conn=http.client.HTTPConnection("127.0.0.1",port,timeout=10)
            try:
                conn.request("GET",path,headers={"x-cosmos-block-height":str(height)})
                resp=conn.getresponse()
                raw=resp.read(2*1024*1024+1)
                if resp.status!=200:
                    raise RuntimeError(f"SDK HTTP {resp.status}")
                restore.require(len(raw)<=2*1024*1024,"Oversized SDK response")
                restore.require(resp.getheader("X-Cosmos-Block-Height")==str(height),"Wrong SDK height")
                return json.loads(raw)
            finally:conn.close()
        try:
            state=supply.snapshot(read)
            mint=read("/cosmos/mint/v1beta1/params")["params"]
            old=read("/cosmos/bank/v1beta1/supply/by_denom?denom=stake")["amount"]
            break
        except (OSError,RuntimeError):
            if time.monotonic()>=deadline:raise
            time.sleep(.25)
    restore.require(state["denom"]==mint["mint_denom"]==DENOM,"Wrong native denomination")
    restore.require(old["denom"]=="stake" and restore.number(old["amount"])==0,"Unexpected stake balance")
    restore.require(state["module_balances"]["bonded_tokens_pool"]==100000000,"Bonded fixture changed")
    restore.require(state["supply"]>=100000000,"Supply below fixture")
    print(json.dumps({"status":"PASS_DISPOSABLE_INPI_ONLY","height":height,
                      "sdk":state,"mint_denom":mint["mint_denom"],
                      "legacy_stake_supply":old["amount"],
                      "precision":"base-unit fixture, no display-decimal migration",
                      "existing_chain_mutated":False},sort_keys=True),flush=True)


def drill(tmp):
    binary=tmp/"chaind"
    sp.run(["go","build","-mod=readonly","-o",binary,"./cmd/chaind"],
           cwd=restore.CHAIN,check=True,env=dict(os.environ,GOMAXPROCS="2"))
    env={"HOME":str(tmp),"TMPDIR":str(tmp),"PATH":os.environ["PATH"]}
    home=tmp/"fresh-inpi"
    network="inpinity-inpi-drill-"+secrets.token_hex(6)
    with (tmp/"private.log").open("wb") as log:
        def cli(*args):
            sp.run([binary,*args,"--home",home],cwd=tmp,env=env,
                   stdout=log,stderr=log,check=True,timeout=60)
        cli("init","inpi-drill","--chain-id",network,"--default-denom",DENOM)
        key=["--keyring-backend","test"]
        cli("keys","add","validator",*key)
        cli("genesis","add-genesis-account","validator","100000000inpi",*key)
        cli("genesis","gentx","validator","100000000inpi","--chain-id",network,*key)
        cli("genesis","collect-gentxs")
        genesis=home/"config/genesis.json"
        draft=tmp/"pyramid.json"
        sp.run([sys.executable,"-B",restore.CHAIN.parent/"scripts/build_production_genesis.py",
                "--input",genesis,"--output",draft],check=True,stdout=log)
        draft.replace(genesis)
        state=json.loads(genesis.read_text())["app_state"]
        restore.require(state["staking"]["params"]["bond_denom"]==state["mint"]["params"]["mint_denom"]==DENOM,"Unexpected Genesis denomination")
        gov=state["gov"]["params"]
        restore.require(all(c["denom"]==DENOM for c in gov["min_deposit"]+gov.get("expedited_min_deposit",[])),"Governance denomination mismatch")
        restore.require(base64.b64decode(state["pyramid"]["genesis_slot_root"],validate=True).hex()==restore.ROOT,"Pyramid root changed")
        cli("genesis","validate")
        restore.configure(home)
        with restore.run_node(binary,home,env,network,3,log,probe_http=True,
                              denom=DENOM,native_probe=native_probe) as (rpc,status,_,_):
            restore.require(restore.number(status["validator_info"]["voting_power"])>0,"No validator power")
        print("PASS isolated INPI denom and existing pyramid HTTP suite; no live migration",flush=True)


if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="inpinity-inpi-drill-") as folder:
        drill(Path(folder))
