#!/usr/bin/env python3
"""Actual SDK import of an already-disposable source export.
Internal cold-restore fixture only; no operator paths or live migration."""
import json
from fractions import Fraction
from pathlib import Path
import time
import shutil
import subprocess as sp
import tempfile
from urllib.parse import urlencode

from block_evidence import ROOT,number,require,digest,block_record
from recovery_checkpoint import capture
from native_migration_draft import draft
from native_migration_plan import balances,normalize
from p0_sdk_overlay import replace_once, insert_private_app_guard
from native_network_drill import sdk_reader
from validator_profile import paged,integer
import node_restore as restore
import supply_check

def build(tmp,home,network):
    src=restore.CHAIN/"app/app.go";config=restore.CHAIN/"app/config.go"
    app=src.read_text()
    app=replace_once(app,'"context"','"context"\n\t"fmt"\n\t"path/filepath"')
    app=insert_private_app_guard(app,'''
    rawHome,ok:=appOpts.Get("home").(string)
    clean,err:=filepath.Abs(rawHome)
    if !ok||err!=nil||clean!='''+json.dumps(str(home))+'''{panic("disposable migration home required")}
''')
    app=replace_once(app,'appOpts, // supply app options','''appOpts, // supply app options
                mintkeeper.MintFn(func(ctx sdk.Context,_ *mintkeeper.Keeper)error{
                    if ctx.ChainID()!='''+json.dumps(network)+'''{return fmt.Errorf("disposable migration chain required")}
                    return nil
                }),''')
    cfg=replace_once(config.read_text(),'import sdk "github.com/cosmos/cosmos-sdk/types"','import sdk "github.com/cosmos/cosmos-sdk/types"\nimport sdkmath "cosmossdk.io/math"')
    cfg=replace_once(cfg,'sdk.DefaultBondDenom = "stake"','sdk.DefaultBondDenom = "uinpi"\n\tsdk.DefaultPowerReduction = sdkmath.NewInt(1000000000000000000)')
    folder=tmp/"migration-overlay";folder.mkdir()
    (folder/"app.go").write_text(app);(folder/"config.go").write_text(cfg)
    overlay=folder/"overlay.json"
    overlay.write_text(json.dumps({"Replace":{str(src):str(folder/"app.go"),str(config):str(folder/"config.go")}}))
    binary=tmp/"chaind-migration-fixture"
    sp.run(["go","build","-mod=readonly","-overlay="+str(overlay),"-o",binary,"./cmd/chaind"],
           cwd=restore.CHAIN,check=True,timeout=180)
    return binary

def exercise(tmp,source,env,network,stopped,cli,pyramid,signed):
    # Caller is the existing disposable restore drill. Enforce containment;
    # do not accept arbitrary source node paths or operator key material.
    tmp=tmp.resolve();stopped=stopped.resolve()
    require(stopped.is_relative_to(tmp) and stopped!=tmp and Path(env["HOME"]).resolve()==tmp
            and network.startswith("inpinity-drill-") and source["chain_id"]==network,"not a disposable export")
    require(number(json.loads((stopped/"data/priv_validator_state.json").read_bytes())["height"])==signed,"stopped signing state")
    candidate,report=draft(source,10**12);body=report["body"]
    require(body["power_preserved"] and not body["remaining_stake_paths"] and all(v["matches"] for v in body["staking_pools"].values()),"unsupported migration draft")
    new=network+"-native-copy";home=tmp/"native-migrated-copy"
    cli("init","native-migrated-copy","--chain-id",new,home=home)
    binary=build(tmp,home,new)
    candidate["chain_id"]=new
    initial=restore.check_export(candidate,new,pyramid,signed)
    (home/"config/genesis.json").write_text(json.dumps(candidate,sort_keys=True))
    restore.configure(home)
    # Copy only the stopped synthetic validator identity/signing state to
    # a DISTINCT chain ID; both source and copy are never concurrently run.
    for rel in ("config/priv_validator_key.json","data/priv_validator_state.json"):
        shutil.copyfile(stopped/rel,home/rel)
    expected=balances(candidate)
    # Copy only the ephemeral account keyring, inside the existing disposable
    # home. Never export raw private keys or log keyring contents.
    keyring=stopped/"keyring-test"
    require(keyring.is_dir() and not keyring.is_symlink() and
            not any(x.is_symlink() for x in keyring.rglob("*")),"disposable test keyring required")
    shutil.copytree(keyring,home/"keyring-test")
    delegations=candidate["app_state"]["staking"]["delegations"]
    require(len(delegations)==1,"single self-delegation fixture")
    delegation=delegations[0];owner=delegation["delegator_address"];operator=delegation["validator_address"]
    modules={a["name"]:a["base_account"]["address"] for a in candidate["app_state"]["auth"]["accounts"]
             if a.get("@type")=="/cosmos.auth.v1beta1.ModuleAccount"}
    distribution=modules["distribution"]
    require(owner!=distribution,"invalid withdrawal destination")
    proof={}
    withdrawal={}
    with tempfile.TemporaryFile(dir=tmp) as log:
        def command(*args):
            sp.run([binary,*args,"--home",home],env=env,cwd=home,stdout=log,stderr=log,check=True,timeout=60)
        command("genesis","validate")
        def probe(port,rpc):
            height=initial+2
            read=sdk_reader(port,height)
            state=supply_check.snapshot(read)
            require(state["denom"]=="uinpi" and state["supply"]==int(body["target_supply"]),"imported supply mismatch")
            require(state["module_balances"]["bonded_tokens_pool"]==int(body["staking_pools"]["bonded_tokens_pool"]["expected"]),"imported stake mismatch")
            for denom in sorted({k for v in expected.values() for k in v}):
                owners={}
                for item in paged(read,supply_check.BANK+"/denom_owners_by_query","denom_owners",denom=denom):
                    require(item["balance"]["denom"]==denom and item["address"] not in owners,"owner read")
                    owners[item["address"]]=integer(item["balance"]["amount"])
                require({k:v for k,v in owners.items() if v}=={a:c[denom] for a,c in expected.items() if c.get(denom)},"imported per-owner balance mismatch")
            require(read("/cosmos/bank/v1beta1/supply/by_denom?"+urlencode({"denom":"stake"}))["amount"]["amount"]=="0","legacy supply remains")
            validators=rpc("validators",height=height,page=1,per_page=100)["validators"]
            require(len(validators)==1 and number(validators[0]["voting_power"])==int(body["target_total_power"]),"imported voting power mismatch")
            proof.update(height=height,app_hash=block_record(rpc,height+1,network=new)["prior_app_hash"],supply=str(state["supply"]),
                         power=body["target_total_power"],per_owner_all_denoms_verified=True)
            def cli_json(*args):
                return json.loads(sp.check_output([binary,*args,"--home",home,"--keyring-backend","test"],
                    env=env,cwd=home,stderr=log,text=True,timeout=30))
            address=sp.check_output([binary,"keys","show","drill","-a","--home",home,"--keyring-backend","test"],
                        env=env,cwd=home,stderr=log,text=True,timeout=30).strip()
            require(address==owner,"disposable delegator key mismatch")
            reward_path=f"/cosmos/distribution/v1beta1/delegators/{owner}/rewards/{operator}"
            outstanding_path=f"/cosmos/distribution/v1beta1/validators/{operator}/outstanding_rewards"
            def dec_amount(coins):
                return sum((Fraction(c["amount"]) for c in coins if c["denom"]=="uinpi"),Fraction(0))
            tx=cli_json("tx","distribution","withdraw-rewards",operator,"--from","drill",
                        "--chain-id",new,"--node",f"tcp://127.0.0.1:{rpc_port}",
                        "--gas","250000","--broadcast-mode","sync","--yes","--output","json")
            require(number(tx.get("code",0))==0,"withdrawal CheckTx")
            txid=tx["txhash"].lower();deadline=time.monotonic()+30
            while True:
                try:included=rpc("tx",hash="0x"+txid,prove="true");break
                except (OSError,ValueError):
                    require(time.monotonic()<deadline,"withdrawal inclusion timeout");time.sleep(.1)
            h=number(included["height"])
            require(number(included["tx_result"]["code"])==0 and number(included["index"])==0,"withdrawal execution")
            while number(rpc("status")["sync_info"]["latest_block_height"])<=h+1:
                require(time.monotonic()<deadline,"withdrawal successor timeout");time.sleep(.1)
            require(rpc("block",height=h)["block"]["data"]["txs"]==[included["tx"]],"sole withdrawal fixture")
            before,after=sdk_reader(port,h-1),sdk_reader(port,h)
            # SDK intersects calculated F1 rewards with outstanding rewards,
            # then truncates to integer coins; no mint or new fees here.
            quoted=dec_amount(before(reward_path)["rewards"])
            outstanding=dec_amount(before(outstanding_path)["rewards"]["rewards"])
            wanted=min(quoted,outstanding);paid=wanted.numerator//wanted.denominator
            require(paid>0,"expected positive migrated F1 payout")
            def balance(read,address):
                return integer(read(supply_check.BANK+"/balances/"+address+"/by_denom?"+urlencode({"denom":"uinpi"}))["balance"]["amount"])
            require(balance(after,owner)-balance(before,owner)==paid,"migrated F1 recipient delta")
            require(balance(before,distribution)-balance(after,distribution)==paid,"migrated F1 reserve delta")
            require(supply_check.snapshot(before)["supply"]==supply_check.snapshot(after)["supply"]==int(body["target_supply"]),"withdrawal changed supply")
            require(dec_amount(after(reward_path)["rewards"])==0,"withdrawal left claimable reward")
            headers=capture(rpc,new,[block_record(rpc,h,network=new)])
            anchor=block_record(rpc,h+1,network=new)["block_hash"]
            verified=json.loads(sp.run(["go","run","-mod=readonly","./cmd/checkpointverify","--single-tx",anchor],
                        cwd=restore.CHAIN,input=json.dumps({"Headers":headers,"Tx":included["tx"]}).encode(),
                        stdout=sp.PIPE,check=True,timeout=120).stdout)
            require(verified["tx_hash"]==txid and verified["code"]==0,"withdrawal signed receipt mismatch")
            expected.setdefault(owner,{})["uinpi"]=expected.get(owner,{}).get("uinpi",0)+paid
            expected[distribution]["uinpi"]-=paid
            withdrawal.update(height=h,paid_units=str(paid),quoted_units=str(quoted),outstanding_units=str(outstanding),
                              signed_receipt=verified,supply_unchanged=True,claimable_after="0")
        with restore.run_node(binary,home,env,new,initial+5,log,probe_http=True,denom="uinpi",native_probe=probe) as (rpc,status,_,rpc_port):
            require(number(status["validator_info"]["voting_power"])==int(body["target_total_power"]),"migration signing power")
        require(proof and withdrawal,"missing native state or F1 withdrawal probe")
        out=tmp/"native-reexport.json"
        command("export","--output-document",out)
        second=json.loads(out.read_bytes());restore.check_export(second,new,pyramid,initial+3)
        require(normalize(balances(second))==normalize(expected),"re-export bank mismatch")
    result={"schema":"inpinity.native-import-rehearsal.v1","source_network":network,"copy_network":new,"genesis_root":ROOT,
            "migration_report_sha256":report["report_sha256"],"factor":body["factor"],"source_precision_assumption":6,
            "import_and_signed_blocks_verified":True,"bank_reexport_verified":True,"pyramid_http_verified":True,
            "checkpoint":proof,"f1_withdrawal":withdrawal,"legacy_mint_paused":True,"f1_withdrawal_after_migration_verified":True,
            "same_chain_upgrade_verified":False,"production_authorized":False,"existing_chain_mutated":False}
    return {"body":result,"report_sha256":digest(result)}
