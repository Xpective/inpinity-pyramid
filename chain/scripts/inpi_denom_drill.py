#!/usr/bin/env python3
"""Fresh disposable SDK INPI denomination rehearsal. Never uses the operator's home."""
import argparse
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


def native_probe(port,rpc,denom=DENOM,bonded=100000000,wide=False):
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
    restore.require(state["denom"]==mint["mint_denom"]==denom,"Wrong native denomination")
    restore.require(old["denom"]=="stake" and restore.number(old["amount"])==0,"Unexpected stake balance")
    restore.require(state["module_balances"]["bonded_tokens_pool"]==bonded,"Bonded fixture changed")
    restore.require(state["supply"]>=bonded,"Supply below fixture")
    report={"status":"PASS_DISPOSABLE_INPI_ONLY","height":height,"sdk":state,"mint_denom":mint["mint_denom"],
            "legacy_stake_supply":old["amount"],"precision":"base-unit fixture","existing_chain_mutated":False}
    if wide:
        import validator_profile as profile
        meta=read("/cosmos/bank/v1beta1/denoms_metadata/"+denom)["metadata"]
        restore.require(meta["base"]==denom and meta["display"]=="inpi" and meta["symbol"]=="INPI"
                        and {x["denom"]:int(x["exponent"]) for x in meta["denom_units"]}=={denom:0,"inpi":18},"metadata mismatch")
        gov_response=read("/cosmos/gov/v1/params/deposit")
        gov=gov_response.get("params") or gov_response["deposit_params"]
        restore.require(gov["min_deposit"]==[{"denom":denom,"amount":str(10**18)}],"governance fixture")
        validators=rpc("validators",height=height,page=1,per_page=100)["validators"]
        powers={x["address"].upper():restore.number(x["voting_power"]) for x in validators}
        result=profile.reconcile(read,powers)
        restore.require(len(powers)==1 and sum(powers.values())==bonded//profile.POWER_UNIT,"actual power mismatch")
        report.update(metadata=meta,validator_reconciliation=result,
                      actual_power_reduction=str(profile.POWER_UNIT),candidate_power_reduction=str(10**18),
                      cap_safe_with_actual_reduction=False,f1_claim_replayed=False,
                      production_denom_approved=False)
    print(json.dumps(report,sort_keys=True),flush=True)


def drill(tmp,wide=False):
    denom="uinpi" if wide else DENOM
    bonded=10**18 if wide else 100000000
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
        cli("init","inpi-drill","--chain-id",network,"--default-denom",denom)
        key=["--keyring-backend","test"]
        cli("keys","add","validator",*key)
        allocation=bonded+(2*10**18 if wide else 0)
        cli("genesis","add-genesis-account","validator",str(allocation)+denom,*key)
        cli("genesis","gentx","validator",str(bonded)+denom,"--chain-id",network,*key)
        cli("genesis","collect-gentxs")
        genesis=home/"config/genesis.json"
        draft=tmp/"pyramid.json"
        sp.run([sys.executable,"-B",restore.CHAIN.parent/"scripts/build_production_genesis.py",
                "--input",genesis,"--output",draft],check=True,stdout=log)
        draft.replace(genesis)
        doc=json.loads(genesis.read_text());state=doc["app_state"]
        if wide:
            state["bank"]["denom_metadata"]=[{"description":"Disposable 18-decimal INPI candidate",
                "denom_units":[{"denom":denom,"exponent":0,"aliases":[]},{"denom":"inpi","exponent":18,"aliases":[]}],
                "base":denom,"display":"inpi","name":"Inpinity fixture","symbol":"INPI","uri":"","uri_hash":""}]
            params=state["gov"]["params"]
            params["min_deposit"]=[{"denom":denom,"amount":str(10**18)}]
            params["expedited_min_deposit"]=[{"denom":denom,"amount":str(2*10**18)}]
            genesis.write_text(json.dumps(doc))
        restore.require(state["staking"]["params"]["bond_denom"]==state["mint"]["params"]["mint_denom"]==denom,"Unexpected Genesis denomination")
        gov=state["gov"]["params"]
        restore.require(all(c["denom"]==denom for c in gov["min_deposit"]+gov.get("expedited_min_deposit",[])),"Governance denomination mismatch")
        restore.require(base64.b64decode(state["pyramid"]["genesis_slot_root"],validate=True).hex()==restore.ROOT,"Pyramid root changed")
        cli("genesis","validate")
        restore.configure(home)
        with restore.run_node(binary,home,env,network,3,log,probe_http=True,
                              denom=denom,native_probe=lambda port,rpc:native_probe(port,rpc,denom,bonded,wide)) as (rpc,status,_,_):
            restore.require(restore.number(status["validator_info"]["voting_power"])>0,"No validator power")
        print("PASS isolated INPI denom and existing pyramid HTTP suite; no live migration",flush=True)


if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--wide",action="store_true")
    args=p.parse_args()
    with tempfile.TemporaryDirectory(prefix="inpinity-inpi-drill-") as folder:
        drill(Path(folder),args.wide)
