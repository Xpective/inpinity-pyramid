#!/usr/bin/env python3
"""Four-validator knowledge cycle, disposable overlay only; no operator inputs."""
import base64
from contextlib import ExitStack
from datetime import datetime,timezone
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import subprocess as sp
import sys
import tempfile
import time
import tomllib

from block_evidence import ROOT,block_record,number,require,rpc_client
from node_restore import CHAIN,configure
from validator_drill import free_ports,ready,identities,stop
import recovery_checkpoint as cp
import knowledge_observation as obs
from knowledge import continuity as c,continuity_scheduler as scheduler,continuity_index as idx,celestial_lab

WEIGHTS=(100,)*4


def build(tmp,overlay):
    files=json.loads(overlay.read_bytes())["Replace"]
    app=CHAIN/"app/app.go"
    source=app.read_text()
    allowed=[str(tmp/"bootstrap")]+[str(tmp/"nodes"/f"validator{i}") for i in range(4)]
    guard=") *App {"
    require(source.count(guard)==1 and source.count('"context"')==1,"app guard anchor")
    source=source.replace('"context"','"context"\n "path/filepath"')
    source=source.replace(guard,guard+'''
 rawHome,ok:=appOpts.Get("home").(string)
 clean,err:=filepath.Abs(rawHome)
 if !ok||err!=nil||!('''+" || ".join("clean=="+json.dumps(h) for h in allowed)+'''){panic("disposable knowledge drill home required")}
 ''')
    target=tmp/"app_guard.go";target.write_text(source)
    files[str(app)]=str(target)
    staged=tmp/"overlay.json";staged.write_text(json.dumps({"Replace":files}))
    binary=tmp/"chaind";verifier=tmp/"checkpointverify"
    sp.run(["go","build","-mod=readonly","-overlay="+str(staged),"-tags=ai_knowledge_tx,ai_knowledge_app","-o",binary,"./cmd/chaind"],cwd=CHAIN,check=True,timeout=420)
    sp.run(["go","build","-mod=readonly","-o",verifier,"./cmd/checkpointverify"],cwd=CHAIN,check=True,timeout=180)
    return binary,verifier


def drill(tmp,overlay):
    binary,verifier=build(tmp,overlay)
    network="inpinity-knowledge-"+secrets.token_hex(6)
    env=dict(PATH=os.environ["PATH"],HOME=str(tmp),TMPDIR=str(tmp),GOMAXPROCS="2")
    ports=free_ports()
    homes=[tmp/"nodes"/f"validator{i}" for i in range(4)]
    with ExitStack() as stack:
        private=stack.enter_context(tempfile.TemporaryFile(dir=tmp))
        sp.run([binary,"multi-node","--v","4","--chain-id",network,"--output-dir",tmp/"nodes",
                "--validators-stake-amount",",".join(str(w*10**6) for w in WEIGHTS),
                "--starting-ip-address","127.0.0.1","--home",tmp/"bootstrap",
                "--list-ports",",".join(map(str,ports[:4]))],
               env=env,cwd=tmp,stdout=private,stderr=private,check=True,timeout=90)
        def cli(i,*args):
            return sp.check_output([binary,*args,"--home",homes[i],"--keyring-backend","test"],
                                   cwd=homes[i],env=env,stderr=private,text=True,timeout=40).strip()
        # Existing public TEST-ONLY scalar, matching the signed overlay.
        cli(0,"keys","import-hex","knowledge-fixture","0"*63+"1")
        actor=cli(0,"keys","show","knowledge-fixture","-a")
        cli(0,"genesis","add-genesis-account","knowledge-fixture","10000000stake")
        recipient=cli(1,"keys","show","validator1","-a")
        require(actor!=recipient,"fixture accounts")
        genesis="config/genesis.json"
        draft=tmp/"production.json"
        sp.run([sys.executable,"-B",CHAIN.parent/"scripts/build_production_genesis.py",
                "--input",homes[0]/genesis,"--output",draft],check=True,stdout=private,timeout=120)
        raw=draft.read_bytes();doc=json.loads(raw)
        require(doc["chain_id"]==network and "ai" in doc["app_state"] and
                base64.b64decode(doc["app_state"]["pyramid"]["genesis_slot_root"]).hex()==ROOT,"fixture genesis identity")
        config=tomllib.loads((homes[0]/"config/config.toml").read_text())
        ids=[p.split("@")[0] for p in config["p2p"]["persistent_peers"].split(",")]
        require(len(ids)==len(set(ids))==4 and all(re.fullmatch("[0-9a-f]{40}",i) for i in ids),"peer IDs")
        for home in homes:
            (home/genesis).write_bytes(raw)
            configure(home,commit_interval="400ms")
            path=home/"config/config.toml"
            text,n=re.subn(r"(?m)^prometheus\s*=.*$","prometheus = false",path.read_text())
            require(n==1 and tomllib.loads(text)["p2p"]["allow_duplicate_ip"],"unsafe drill config")
            path.write_text(text)
        def start(i):
            home=homes[i];log=stack.enter_context(tempfile.TemporaryFile(dir=tmp))
            peers=",".join(f"{key}@127.0.0.1:{ports[j+4]}" for j,key in enumerate(ids) if j!=i)
            proc=sp.Popen([binary,"start","--home",home,"--minimum-gas-prices","0stake",
                           "--grpc.enable=false","--api.enable=false","--rpc.laddr",f"tcp://127.0.0.1:{ports[i]}",
                           "--p2p.laddr",f"tcp://127.0.0.1:{ports[i+4]}","--p2p.persistent_peers",peers],
                          env=env,cwd=home,stdout=log,stderr=log)
            stack.callback(stop,proc)
            return home,proc,log,rpc_client(ports[i])
        nodes=[start(i) for i in range(4)]
        require(len(identities(ready(nodes,network,5),WEIGHTS))==4,"validator identity")
        rpc=nodes[0][-1];peer=nodes[1][-1]
        def verify(mode,evidence,*args):
            result=sp.run([verifier,mode,*map(str,args)],input=cp.canonical(evidence),stdout=sp.PIPE,
                          stderr=sp.PIPE,timeout=40)
            require(result.returncode==0,"verifier rejected "+mode+": "+result.stderr.decode(errors="replace")[:400])
            return json.loads(result.stdout)
        def submit(i,name,msg,success):
            unsigned=homes[i]/"knowledge-unsigned.json";signed=homes[i]/"knowledge-signed.json"
            template=json.loads(cli(i,"tx","bank","send",name,recipient if i==0 else actor,"1stake",
                "--chain-id",network,"--node",f"tcp://127.0.0.1:{ports[i]}","--fees","1stake",
                "--gas","2000000","--generate-only","--output","json"))
            template["body"]["messages"]=[msg]
            unsigned.write_text(json.dumps(template))
            signed.write_text(cli(i,"tx","sign",unsigned,"--from",name,"--chain-id",network,
                                   "--node",f"tcp://127.0.0.1:{ports[i]}","--sign-mode","direct","--output","json"))
            wire=base64.b64decode(cli(i,"tx","encode",signed),validate=True)
            txid=hashlib.sha256(wire).hexdigest()
            result=rpc("broadcast_tx_sync",tx="0x"+wire.hex())
            require(number(result.get("code",0))==0 and result["hash"].lower()==txid,"CheckTx rejection")
            deadline=time.monotonic()+40
            while True:
                try:included=rpc("tx",hash="0x"+txid,prove="true");break
                except (OSError,ValueError):
                    require(time.monotonic()<deadline,"transaction inclusion timeout");time.sleep(.1)
            h=number(included["height"])
            require((number(included["tx_result"]["code"])==0)==success,"unexpected execution code")
            ready(nodes,network,h+2)
            anchor=block_record(rpc,h+1,network=network)["block_hash"]
            require(block_record(peer,h+1,network=network)["block_hash"]==anchor,"peer successor differs")
            evidence={"Headers":cp.capture(rpc,network,[block_record(rpc,h,network=network)]),"Tx":included["tx"]}
            receipt=verify("--single-tx",evidence,anchor)
            require(receipt["tx_hash"]==txid and receipt["code"]==number(included["tx_result"]["code"]) and
                    receipt["inclusion_and_code_verified_relative_to_anchor"],"transaction proof mismatch")
            return h,anchor,receipt
        legacy=(CHAIN/"cmd/knowledgeverify/testdata/00000001.json").read_bytes()
        lh,_,_=submit(0,"knowledge-fixture",{"@type":"/inpinity.ai.v1.MsgRegisterKnowledge",
                        "authority":actor,"expected_current_version":"0",
                        "receipt":base64.b64encode(legacy).decode()},True)
        require(lh<101,"legacy registration missed first window")
        ready(nodes,network,103)
        anchor=block_record(rpc,101,network=network)["block_hash"]
        require(block_record(peer,101,network=network)["block_hash"]==anchor,"initial anchor peer mismatch")
        def observe(source,last,witness,empty=False):
            evidence=obs.capture(source,network,101,last,witness,empty=empty)
            args=(anchor,network,ROOT,actor,datetime.now(timezone.utc).isoformat(),86400,last)
            return verify("--knowledge-head",evidence,*args),evidence,args
        first,evidence,args=observe(rpc,102,None,True)
        other,_,_=observe(peer,102,None,True)
        require(first==other and first["checkpoint_prefix_empty_verified_relative_to_anchor"] is True,
                "empty namespace not proven by both nodes")
        bad=sp.run([verifier,"--knowledge-head","0"*64,*map(str,args[1:])],
                    input=cp.canonical(evidence),capture_output=True,timeout=40)
        require(bad.returncode!=0 and not bad.stdout,"wrong anchor accepted")
        archive=tmp/"archive";tail=""
        plan=obs.local_plan(first,archive,tail)
        require(plan["effective_action"]=="capture_current" and plan["scheduler_plan"]["target_window"]=="100","first schedule")
        kwargs=dict(network=network,genesis=ROOT,observed_tip=102,archive_root=archive,tail=tail,keeper_window=0,keeper_record="")
        catalog=celestial_lab.CATALOG.read_bytes()
        captured=scheduler.capture(plan["scheduler_plan"]["plan_sha256"],raw=catalog,
                    catalogue_pin=celestial_lab.catalogue_pin(catalog),focus=c.FOCUS,slots=1000000,pattern=c.PATTERN,**kwargs)
        tail=captured["tail_page_sha256"];kwargs["tail"]=tail
        index_path=tmp/"index.sqlite";manifest=idx.build(archive,tail,index_path)
        p=obs.local_plan(first,archive,tail)
        require(p["effective_action"]=="prepare_existing","work not prepared")
        work=scheduler.prepare(p["scheduler_plan"]["plan_sha256"],index_path=index_path,index_pin=manifest["index_sha256"],**kwargs)
        require(work["semantic_replay_verified"] and not work["signed"] and not work["broadcast"],"outbox status")
        witness=work["proof"]
        msg={"@type":"/inpinity.ai.v1.MsgSubmitKnowledgeCheckpoint","authority":actor,"window_end":"100",
             "expected_previous_record_sha256":"","index_sha256":work["index_sha256"],
             "proof":base64.b64encode(c.canonical(witness)).decode()}
        h,successor,receipt=submit(0,"knowledge-fixture",msg,True)
        require(h>102 and h+1-101<=128,"first inclusion outside bounded header sequence")
        record_key=b"\x07"+(100).to_bytes(8,"big")
        state=obs.state_query(rpc,record_key,h)
        r=json.loads(base64.b64decode(state["Value"],validate=True))
        require(r["PassportSHA256"]==work["passport_sha256"] and r["ContentSHA256"]==work["content_sha256"]
                and r["IncludedHeight"]==h and r["PreviousWindow"]==0 and r["PreviousRecordSHA256"]=="","record identity")
        def state_report(source):
            evidence={"following":{"commit":source("commit",height=h+1),"validators":cp.validators(source,h+1)},
                      "state":obs.state_query(source,record_key,h),"witness":witness}
            return verify("--knowledge-state",evidence,successor,network,ROOT,actor,work["index_sha256"],r["RecordSHA256"],100,h)
        proof=state_report(rpc)
        require(proof==state_report(peer) and proof["knowledge_state_verified_relative_to_anchor"],"state proof mismatch")
        latest,_,_=observe(rpc,h+1,witness)
        secondary,_,_=observe(peer,h+1,witness)
        require(latest==secondary and latest["record"]==r,"head proof mismatch")
        reconciled=obs.local_plan(latest,archive,tail)
        require(reconciled["reconciliation"]=="passport_and_content_match","archive reconciliation")
        duplicate,_,dup=submit(0,"knowledge-fixture",msg,False)
        denied,_,unauth=submit(1,"validator1",dict(msg,authority=recipient),False)
        require(duplicate<denied,"negative transaction order")
        for node in nodes:
            final=obs.state_query(node[-1],record_key,denied)
            require(final["Value"]==state["Value"],"checkpoint overwritten")
        print("PASS four-validator signed knowledge cycle",json.dumps({
            "network":network,"validators":4,"window":100,"included_height":h,
            "legacy_included_height":lh,"first_anchor":anchor,"inclusion_successor":successor,
            "tx":receipt,"record_sha256":r["RecordSHA256"],"archive_tail":tail,
            "index_sha256":work["index_sha256"],"work_sha256":work["work_sha256"],
            "state_proof":proof,"duplicate":dup,"unauthorized":unauth,
            "matching_final_records":4,"independent_chain_trust":False,"production_authorized":False},
            sort_keys=True),flush=True)


if __name__=="__main__":
    require(len(sys.argv)==2,"temporary overlay required")
    with tempfile.TemporaryDirectory(prefix="inpinity-knowledge-network-") as directory:
        drill(Path(directory).resolve(),Path(sys.argv[1]).resolve())
