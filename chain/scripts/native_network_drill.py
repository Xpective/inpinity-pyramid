#!/usr/bin/env python3
"""Four-node native monetary network rehearsal with a disposable Go overlay.
No operator home, RPC, key, persistent binary or production flags accepted."""
import base64
from contextlib import ExitStack
from http.client import HTTPConnection
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess as sp
import sys
import tempfile
import time
import tomllib

from block_evidence import ROOT,block_record,digest,require,number,rpc_client
from node_restore import CHAIN,configure
from p0_sdk_overlay import replace_once
from recovery_checkpoint import capture,verify_headers
from state_sync_drill import update
from validator_drill import ready,identities,participation,stop
from validator_profile import integer
import supply_check
import native_row_economy as economy

DENOM="uinpi"
UNIT=10**18
WEIGHTS=(100,100,100,100)
BUCKETS=("chain_creator","community","humanity","rarity","token_creator","validators")

def build(tmp,network):
    overlay_dir=tmp/"overlay";overlay_dir.mkdir()
    config=CHAIN/"app/app_config.go"
    app=CHAIN/"app/app.go"
    sdk_config=CHAIN/"app/config.go"
    names=["inpinity_monetary"]+["inpinity_monetary_"+v for v in BUCKETS]
    text=config.read_text()
    text=replace_once(text,'{Account: minttypes.ModuleName, Permissions: []string{authtypes.Minter}},',
                      '{Account: minttypes.ModuleName},\n\t\t'+
                      '\n\t\t'.join('{Account: "'+n+'"'+(', Permissions: []string{authtypes.Minter, authtypes.Burner}' if i==0 else '')+'},' for i,n in enumerate(names)))
    text=replace_once(text,'blockAccAddrs = []string{','blockAccAddrs = []string{\n\t\t'+'\n\t\t'.join('"'+n+'",' for n in names))
    (overlay_dir/"app_config.go").write_text(text)
    text=sdk_config.read_text()
    text=replace_once(text,'import sdk "github.com/cosmos/cosmos-sdk/types"','import sdk "github.com/cosmos/cosmos-sdk/types"\nimport sdkmath "cosmossdk.io/math"')
    text=replace_once(text,'sdk.DefaultBondDenom = "stake"','sdk.DefaultBondDenom = "uinpi"\n\tsdk.DefaultPowerReduction = sdkmath.NewInt(1000000000000000000)')
    (overlay_dir/"config.go").write_text(text)
    text=app.read_text()
    text=replace_once(text,'"context"','"context"\n\t"fmt"\n\t"path/filepath"\n\tp0money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"')
    # Only the four exact generated homes are accepted by the replacement
    # App constructor. The binary and overlay are destroyed on exit.
    homes=[str(tmp/"nodes"/f"validator{i}") for i in range(4)]
    guard=''' ) *App {'''.strip()
    require(text.count(guard)==1,"app constructor anchor")
    allowed=" || ".join("clean == "+json.dumps(h) for h in homes)
    text=replace_once(text,guard,guard+'''
    rawHome, ok := appOpts.Get("home").(string)
    clean, err := filepath.Abs(rawHome)
    if !ok || err != nil || !('''+allowed+''') { panic("isolated native drill home required") }
    p0Key := storetypes.NewKVStoreKey("p0_native_network_fixture")
    baseAppOptions = append(baseAppOptions, func(b *baseapp.BaseApp){b.MountStores(p0Key)})
''')
    hook='''appOpts, // supply app options
                mintkeeper.MintFn(func(ctx sdk.Context, _ *mintkeeper.Keeper) error {
                    if ctx.ChainID() != '''+json.dumps(network)+''' {return fmt.Errorf("isolated native drill chain required")}
                    k, err := p0money.New(p0Key, app.BankKeeper, p0money.Config{
                        ChainID: ctx.ChainID(), Denom: "uinpi", Root: p0money.GenesisRoot, StartHeight: 2,
                    })
                    if err != nil {return err}
                    if ctx.BlockHeight() == 1 {
                        // Explicit deterministic account order, never map iteration.
                        for _, name := range []string{'''+",".join(json.dumps(n) for n in names)+'''} {
                            if app.AuthKeeper.GetModuleAccount(ctx,name)==nil {return fmt.Errorf("missing module account")}
                        }
                        return k.Init(ctx,app.BankKeeper.GetSupply(ctx,"uinpi").Amount)
                    }
                    cache, write := ctx.CacheContext()
                    if err = k.EmitBlock(cache); err != nil {return err}
                    if err = k.AllocateDecidedCommit(cache, app.StakingKeeper, app.DistrKeeper); err != nil {return err}
                    write()
                    return nil
                }),'''
    text=replace_once(text,'appOpts, // supply app options',hook)
    (overlay_dir/"app.go").write_text(text)
    spec=overlay_dir/"overlay.json"
    spec.write_text(json.dumps({"Replace":{str(x):str(overlay_dir/x.name) for x in (config,app,sdk_config)}}))
    binary=tmp/"chaind-native-fixture"
    sp.run(["go","build","-mod=readonly","-overlay="+str(spec),"-o",binary,"./cmd/chaind"],
           cwd=CHAIN,env=dict(os.environ,GOMAXPROCS="2"),check=True,timeout=180)
    return binary

def ports():
    with ExitStack() as stack:
        sockets=[stack.enter_context(socket.socket()) for _ in range(16)]
        for sock in sockets:sock.bind(("127.0.0.1",0))
        return [sock.getsockname()[1] for sock in sockets]

def sdk_reader(port,height):
    def read(path):
        c=HTTPConnection("127.0.0.1",port,timeout=10)
        try:
            c.request("GET",path,headers={"x-cosmos-block-height":str(height)})
            response=c.getresponse();raw=response.read(4*1024*1024+1)
            require(response.status==200 and response.getheader("x-cosmos-block-height")==str(height) and len(raw)<=4*1024*1024,
                    "historical SDK read unavailable")
            return json.loads(raw)
        finally:c.close()
    return read

def drill(tmp):
    network="inpinity-native-"+secrets.token_hex(6)
    binary=build(tmp,network)
    env=dict(PATH=os.environ["PATH"],HOME=str(tmp),TMPDIR=str(tmp),GOMAXPROCS="2")
    ps=ports();homes=[tmp/"nodes"/f"validator{i}" for i in range(4)]
    with ExitStack() as stack:
        private=stack.enter_context(tempfile.TemporaryFile(dir=tmp))
        sp.run([binary,"multi-node","--v","4","--chain-id",network,"--output-dir",tmp/"nodes",
                "--validators-stake-amount",",".join(str(w*UNIT) for w in WEIGHTS),
                "--starting-ip-address","127.0.0.1","--home",tmp/"bootstrap",
                "--list-ports",",".join(map(str,ps[:4]))],env=env,cwd=tmp,
               stdout=private,stderr=private,check=True,timeout=90)
        draft=tmp/"production.json"
        sp.run([sys.executable,"-B",CHAIN.parent/"scripts/build_production_genesis.py",
                "--input",homes[0]/"config/genesis.json","--output",draft],
               check=True,stdout=private,stderr=private,timeout=60)
        doc=json.loads(draft.read_bytes());state=doc["app_state"]
        require(doc["chain_id"]==network and base64.b64decode(state["pyramid"]["genesis_slot_root"]).hex()==ROOT,"genesis identity")
        require(state["staking"]["params"]["bond_denom"]==DENOM,"native staking genesis")
        state["mint"]["params"]["mint_denom"]=DENOM
        state["bank"]["denom_metadata"]=[{"description":"Disposable native network fixture",
          "denom_units":[{"denom":DENOM,"exponent":0,"aliases":[]},{"denom":"inpi","exponent":18,"aliases":[]}],
          "base":DENOM,"display":"inpi","name":"Inpinity fixture","symbol":"INPI","uri":"","uri_hash":""}]
        state["gov"]["params"]["min_deposit"]=[{"denom":DENOM,"amount":str(UNIT)}]
        state["gov"]["params"]["expedited_min_deposit"]=[{"denom":DENOM,"amount":str(2*UNIT)}]
        genesis=sum(integer(c["amount"]) for row in state["bank"]["balances"] for c in row["coins"] if c["denom"]==DENOM)
        require(genesis==2000*UNIT,"unexpected native allocation")
        raw=json.dumps(doc,sort_keys=True).encode()
        ids=[p.split("@")[0] for p in tomllib.loads((homes[0]/"config/config.toml").read_text())["p2p"]["persistent_peers"].split(",")]
        require(len(ids)==len(set(ids))==4,"peer identity")
        for home in homes:
            (home/"config/genesis.json").write_bytes(raw)
            configure(home)
            update(home/"config/config.toml","p2p",{"allow_duplicate_ip":"true"})
            update(home/"config/config.toml","instrumentation",{"prometheus":"false"})
        def start(i):
            home=homes[i];log=stack.enter_context(tempfile.TemporaryFile(dir=tmp))
            peers=",".join(f"{key}@127.0.0.1:{ps[j+4]}" for j,key in enumerate(ids) if i!=j)
            proc=sp.Popen([binary,"start","--home",home,"--minimum-gas-prices","0"+DENOM,
                "--rpc.laddr",f"tcp://127.0.0.1:{ps[i]}","--p2p.laddr",f"tcp://127.0.0.1:{ps[i+4]}",
                "--p2p.persistent_peers",peers,"--api.enable=true","--api.address",f"tcp://127.0.0.1:{ps[i+8]}",
                "--grpc.enable=true","--grpc.address",f"127.0.0.1:{ps[i+12]}"],
                env=env,cwd=home,stdout=log,stderr=log)
            stack.callback(stop,proc)
            return home,proc,log,rpc_client(ps[i])
        nodes=[start(i) for i in range(4)]
        statuses=ready(nodes,network,15);power=identities(statuses,WEIGHTS)
        require([s["node_info"]["id"] for s in statuses]==ids,"native peer identity")
        h=10;primary=nodes[0][-1]
        def compare_at(height):
            snapshots=[supply_check.snapshot(sdk_reader(ps[i+8],height)) for i in range(4)]
            require(all(x==snapshots[0] for x in snapshots),"native bank state divergence")
            expected=economy.project(height-1,genesis)
            s=snapshots[0];require(s["denom"]==DENOM and s["supply"]==expected["net"],"native supply mismatch")
            require(s["module_balances"]["bonded_tokens_pool"]==sum(WEIGHTS)*UNIT,"native bond mismatch")
            for name in BUCKETS:
                want=0 if name=="validators" else expected["buckets"][name]
                require(s["module_balances"]["inpinity_monetary_"+name]==want,"reserve mismatch "+name)
            require(s["module_balances"]["distribution"]>=expected["buckets"]["validators"],"unfunded F1 allocation")
            # Actual F1 liabilities for all validators, not only bank transfer.
            read=sdk_reader(ps[0+8],height)
            vals=read("/cosmos/staking/v1beta1/validators")["validators"]
            require(len(vals)==4,"validator count")
            from fractions import Fraction
            rewards={}
            for val in vals:
                op=val["operator_address"]
                data=read("/cosmos/distribution/v1beta1/validators/"+op+"/outstanding_rewards")["rewards"]["rewards"]
                rewards[op]=sum((Fraction(c["amount"]) for c in data if c["denom"]==DENOM),Fraction(0))
            require(sum(rewards.values())>=expected["buckets"]["validators"] and all(v>0 for v in rewards.values()),"F1 reward mismatch")
            require(sum(rewards.values())<=s["module_balances"]["distribution"],"F1 liability exceeds bank reserve")
            rows=[block_record(n[-1],height+1,network=network) for n in nodes]
            require(all(x==rows[0] for x in rows),"native committed header divergence")
            return {"height":height,"gross":str(expected["gross"]),"burned":str(expected["burned"]),
                    "net":str(expected["net"]),"app_hash":rows[0]["prior_app_hash"],
                    "validator_outstanding":{k:str(v) for k,v in sorted(rewards.items())}}
        first=compare_at(h)
        # One validator offline with >2/3 surviving power; then restart and
        # compare new state and signing identities across all four.
        stop(nodes[3][1])
        begin=number(primary("status")["sync_info"]["latest_block_height"])+2
        ready(nodes[:3],network,begin+5)
        votes=participation(primary,power,begin,begin+3)
        require(votes[statuses[3]["validator_info"]["address"].upper()]==0 and sum(votes.values())==12,"native outage voting")
        nodes[3]=start(3)
        final=ready(nodes,network,begin+10)
        require(identities(final,WEIGHTS)==power,"native power drift")
        height=min(number(x["sync_info"]["latest_block_height"]) for x in final)-2
        second=compare_at(height)
        evidence=verify_headers(capture(primary,network,[block_record(primary,height,network=network)]))
        require(evidence["app_hash_after_h"]==second["app_hash"] and evidence["total_power"]==400 and evidence["signed_power"]>266,"native signed checkpoint")
        body={"schema":"inpinity.native-network.study.v1","network":network,"genesis_root":ROOT,"denom":DENOM,
              "power_reduction":str(UNIT),"validators":4,"power":400,"checkpoints":[first,second],
              "actual_bank_supply_and_reserves_checked":True,"one_validator_restart_checked":True,
              "automatic_f1_distribution":True,"f1_policy":"current ordinal reward weighted by previous decided commit signers",
              "signed_power":evidence["signed_power"],"production_authorized":False,"existing_chain_mutated":False}
        return {"body":body,"report_sha256":digest(body)}

if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="inpinity-native-network-") as directory:
        print(json.dumps(drill(Path(directory).resolve()),indent=2,sort_keys=True),flush=True)
