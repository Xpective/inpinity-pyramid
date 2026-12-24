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
from p0_sdk_overlay import PRIVATE_APP_CONSTRUCTOR_ANCHOR, replace_once
from validator_drill import free_ports,ready,identities,stop
import recovery_checkpoint as cp
import knowledge_observation as obs
from knowledge import continuity as c,continuity_scheduler as scheduler,continuity_index as idx,celestial_lab

WEIGHTS=(100,)*4


def build(tmp,overlay):
    files=json.loads(overlay.read_bytes())["Replace"]
    app=CHAIN/"app/app.go"
    source=app.read_text()
    allowed=[str(tmp/"bootstrap")]+[str(tmp/folder/f"validator{i}") for folder in ("nodes","recovered") for i in range(4)]
    guard=PRIVATE_APP_CONSTRUCTOR_ANCHOR
    require(source.count(guard)==1 and source.count('"context"')==1,"app guard anchor")
    source=source.replace('"context"','"context"\n "path/filepath"')
    source=replace_once(source,guard,guard+'''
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
    from private_genome_network_fixture import EncryptedNetworkFixture
    encrypted_fixture=EncryptedNetworkFixture(tmp)
    ports=free_ports()
    homes=[tmp/"nodes"/f"validator{i}" for i in range(4)]
    with ExitStack() as stack:
        private_log=stack.enter_context(tempfile.TemporaryFile(dir=tmp))
        sp.run([binary,"multi-node","--v","4","--chain-id",network,"--output-dir",tmp/"nodes",
                "--validators-stake-amount",",".join(str(w*10**6) for w in WEIGHTS),
                "--starting-ip-address","127.0.0.1","--home",tmp/"bootstrap",
                "--list-ports",",".join(map(str,ports[:4]))],
               env=env,cwd=tmp,stdout=private_log,stderr=private_log,check=True,timeout=90)
        def cli(i,*args):
            return sp.check_output([binary,*args,"--home",homes[i],"--keyring-backend","test"],
                                   cwd=homes[i],env=env,stderr=private_log,text=True,timeout=40).strip()
        # Existing public TEST-ONLY scalar, matching the signed overlay.
        cli(0,"keys","import-hex","knowledge-fixture","0"*63+"1")
        actor=cli(0,"keys","show","knowledge-fixture","-a")
        cli(0,"genesis","add-genesis-account","knowledge-fixture","10000000stake")
        recipient=cli(1,"keys","show","validator1","-a")
        require(actor!=recipient,"fixture accounts")
        genesis="config/genesis.json"
        draft=tmp/"production.json"
        sp.run([sys.executable,"-B",CHAIN.parent/"scripts/build_production_genesis.py",
                "--input",homes[0]/genesis,"--output",draft],check=True,stdout=private_log,timeout=120)
        raw=draft.read_bytes();doc=json.loads(raw)
        require(doc["chain_id"]==network and "ai" in doc["app_state"] and
                base64.b64decode(doc["app_state"]["pyramid"]["genesis_slot_root"]).hex()==ROOT,"fixture genesis identity")
        config=tomllib.loads((homes[0]/"config/config.toml").read_text())
        ids=[p.split("@")[0] for p in config["p2p"]["persistent_peers"].split(",")]
        require(len(ids)==len(set(ids))==4 and all(re.fullmatch("[0-9a-f]{40}",i) for i in ids),"peer IDs")
        for home in homes:
            (home/genesis).write_bytes(raw)
            configure(home,commit_interval="1s")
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
        tx_evidence={}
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
            if success and msg["@type"]=="/inpinity.ai.v1.MsgSubmitKnowledgeCheckpoint":
                tx_evidence[msg["window_end"]]=evidence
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
        from private_genome_network import PrivateDrill
        private_drill=PrivateDrill(network=network,actor=actor,recipient=recipient,nodes=nodes,
            anchor=anchor,verify=verify,verifier=verifier,submit=submit,
            wait=lambda h:ready(nodes,network,h),encrypted_fixture=encrypted_fixture)
        private_drill.observe(102,empty=True)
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
        private_drill.admit(100)
        for node in nodes:
            final=obs.state_query(node[-1],record_key,denied)
            require(final["Value"]==state["Value"],"checkpoint overwritten")
        # Retain exact public proof captures plus the verification time.
        # These are test-network evidence only; never export validator keys.
        import knowledge_observation_store as journal
        policy=journal.policy(network,ROOT,actor,101,anchor,86400)
        journal_items=[]
        def retain(start,end,proof,empty=False):
            pair=[obs.capture(source,network,start,end,proof,empty=empty) for source in (rpc,peer)]
            journal_items.append({"through_height":end,"as_of":datetime.now(timezone.utc).isoformat(),"evidence":pair})
        retain(101,102,None,True)
        retain(102,h+1,witness)
        first_tail,first_work=tail,work
        # Continue from the verified successor, not a freshly advertised
        # hash. All segments link back to the original fixture anchor.
        from knowledge import continuity_pages as pages
        retained_height=h+1
        retained_hash=latest["last_block"]
        require(retained_hash==successor,"initial retained successor mismatch")
        records=[(100,h,state["Value"],r,witness,successor,receipt)]
        segments=[]
        content_pins=[r["ContentSHA256"]]
        last_record=r
        current_witness=witness
        def advance(target,proof):
            nonlocal retained_height,retained_hash
            require(0<target-retained_height<=128,"rolling anchor budget")
            ready(nodes,network,target+1)
            reports=[];captures=[]
            verified_at=datetime.now(timezone.utc).isoformat()
            for source in (rpc,peer):
                e=obs.capture(source,network,retained_height,target,proof)
                captures.append(e)
                report=verify("--knowledge-head",e,retained_hash,network,ROOT,actor,
                              verified_at,86400,target)
                require(report["header_lineage_verified_relative_to_anchor"] and
                        report["nonempty_head_verified_relative_to_anchor"],"rolling trust proof")
                reports.append(report)
            require(reports[0]==reports[1],"rolling observation differs")
            result=reports[0]
            journal_items.append({"through_height":target,"as_of":verified_at,"evidence":captures})
            segments.append({"from_height":retained_height,"from_hash":retained_hash,
                             "through_height":target,"through_hash":result["last_block"]})
            retained_height=target;retained_hash=result["last_block"]
            return result
        for window,slots,change,missing in ((200,1000000,"unchanged",0),
                                              (400,5256000000,"changed",1),
                                              (500,1000000,"changed",0)):
            if window==400:
                # The chain keeps progressing while the study worker is
                # intentionally inactive at 300. Only advance trust.
                skipped=advance(302,current_witness)
                private_drill.observe(302)
                require(skipped["record"]==last_record,"unexpected submission during gap")
                require(obs.local_plan(skipped,archive,tail)["scheduler_plan"]["target_window"]=="300",
                        "expected skipped opportunity")
                # Restart the fourth validator using its same disposable
                # home and keys; no reinitialization or state copying.
                stop(nodes[3][1])
                ready(nodes[:3],network,305)
                nodes[3]=start(3)
                require(len(identities(ready(nodes,network,306),WEIGHTS))==4,"restart validator identity")
            observed=advance(window+2,current_witness)
            require(observed["record"]==last_record,"unexpected keeper head")
            plan=obs.local_plan(observed,archive,tail)
            require(plan["effective_action"]=="capture_current" and
                    plan["scheduler_plan"]["target_window"]==str(window) and
                    plan["scheduler_plan"]["missing_capture_windows"]==str(missing),"multi-window schedule")
            kw=dict(network=network,genesis=ROOT,observed_tip=window+2,archive_root=archive,
                    tail=tail,keeper_window=last_record["WindowEnd"],keeper_record=last_record["RecordSHA256"])
            captured=scheduler.capture(plan["scheduler_plan"]["plan_sha256"],raw=catalog,
                    catalogue_pin=celestial_lab.catalogue_pin(catalog),focus=c.FOCUS,slots=slots,pattern=c.PATTERN,**kw)
            tail=captured["tail_page_sha256"];kw["tail"]=tail
            passport=captured["tip"]
            require(passport["change"]==change and passport["missing_windows_before"]==str(missing),
                    "archive change/gap mismatch")
            index_path=tmp/f"index-{window}.sqlite"
            manifest=idx.build(archive,tail,index_path)
            pending=obs.local_plan(observed,archive,tail)
            require(pending["effective_action"]=="prepare_existing","pending archive scheduling")
            work=scheduler.prepare(pending["scheduler_plan"]["plan_sha256"],index_path=index_path,
                                   index_pin=manifest["index_sha256"],**kw)
            current_witness=work["proof"]
            message={"@type":"/inpinity.ai.v1.MsgSubmitKnowledgeCheckpoint","authority":actor,"window_end":str(window),
                     "expected_previous_record_sha256":last_record["RecordSHA256"],"index_sha256":work["index_sha256"],
                     "proof":base64.b64encode(c.canonical(current_witness)).decode()}
            if window==200:
                stale=dict(message,expected_previous_record_sha256="")
                _,_,stale_receipt=submit(0,"knowledge-fixture",stale,False)
                require(stale_receipt["code"]!=0,"stale predecessor accepted")
            included,successor_pin,tx_receipt=submit(0,"knowledge-fixture",message,True)
            require(included>window+2 and included+1-retained_height<=128,"multi-window inclusion budget")
            key=b"\x07"+window.to_bytes(8,"big")
            stored=obs.state_query(rpc,key,included)
            record=json.loads(base64.b64decode(stored["Value"],validate=True))
            require(record["WindowEnd"]==window and record["IncludedHeight"]==included and
                    record["PreviousWindow"]==last_record["WindowEnd"] and
                    record["PreviousRecordSHA256"]==last_record["RecordSHA256"] and
                    record["MissingWindows"]==missing and record["PassportSHA256"]==work["passport_sha256"] and
                    record["ContentSHA256"]==work["content_sha256"],"committed epoch lineage")
            for source in (rpc,peer):
                e={"following":{"commit":source("commit",height=included+1),"validators":cp.validators(source,included+1)},
                   "state":obs.state_query(source,key,included),"witness":current_witness}
                checked=verify("--knowledge-state",e,successor_pin,network,ROOT,actor,work["index_sha256"],
                               record["RecordSHA256"],window,included)
                require(checked["record"]==record and checked["knowledge_state_verified_relative_to_anchor"],"epoch state proof")
            latest=advance(included+1,current_witness)
            require(latest["record"]==record and retained_hash==successor_pin and
                    obs.local_plan(latest,archive,tail)["reconciliation"]=="passport_and_content_match",
                    "epoch reconciliation")
            last_record=record;content_pins.append(record["ContentSHA256"])
            records.append((window,included,stored["Value"],record,current_witness,successor_pin,tx_receipt))
            print("PASS knowledge epoch",window,"included",included,"change",change,"missing",missing,flush=True)
            private_drill.admit(window)
        require(content_pins[0]==content_pins[1]==content_pins[3]!=content_pins[2],"content reuse mismatch")
        full=pages.verify(archive,tail)
        require(full["passports"]==4 and full["pages"]==4 and len(list((archive/"content").glob("*.json")))==2,
                "archive content reuse cardinality")
        try:pages.verify(archive,tail,window="300")
        except ValueError as exc:require(str(exc)=="requested window not recorded","unexpected archive error")
        else:raise ValueError("fabricated missing window")
        # Every validator must retain every admitted record. The restarted
        # node also re-verifies historical proofs against original roots.
        final_height=max(records[-1][1],private_drill.records[-1][1]+1)
        private_drill.finish(final_height)
        # Real same-root collection from the restarted validator and
        # another peer; use an already retained private signed successor
        # as anchor. The current public witness is selected by index pin.
        import knowledge_evolution_collect as collector
        prior=private_drill.segments[-2]
        items,dashboard=collector.acquire([nodes[0][-1],nodes[3][-1]],network=network,
            authority=actor,anchor=prior[2],anchor_height=prior[1],
            as_of=datetime.now(timezone.utc).isoformat(),trusting_seconds=86400,
            witnesses={last_record["IndexSHA256"]:current_witness},last_height=final_height+1)
        projection=dashboard["rows"][-1]
        require(projection["public"]["record"]==last_record["RecordSHA256"] and
                projection["private"]["record"]==private_drill.head["RecordSHA256"] and
                projection["block"]==private_drill.anchor,"actual dashboard observation mismatch")
        collection=collector.publish(tmp/"knowledge-dashboard",items,dashboard)
        require(collection["verified_through_height"]==str(final_height+1) and
                not collection["latest_network_tip_verified"],"dashboard publication profile")
        print("PASS real two-peer same-root knowledge dashboard collection",json.dumps(collection,sort_keys=True),flush=True)

        for window,at,value,record,old_witness,old_successor,tx_receipt in records:
            key=b"\x07"+window.to_bytes(8,"big")
            for node in nodes:
                require(obs.state_query(node[-1],key,final_height)["Value"]==value,"historical record changed")
            source=nodes[3][-1]
            e={"following":{"commit":source("commit",height=at+1),"validators":cp.validators(source,at+1)},
               "state":obs.state_query(source,key,at),"witness":old_witness}
            checked=verify("--knowledge-state",e,old_successor,network,ROOT,actor,record["IndexSHA256"],
                           record["RecordSHA256"],window,at)
            require(checked["record"]==record,"historical proof after restart")
        # Simulate a process restart by reconstructing only from disk and
        # retained external pins. The normal Go proof tool verifies both
        # captured evidence streams; no mocked cryptographic verifier.
        journal_root=tmp/"observation-journal"
        cut=len(journal_items)//2
        saved=journal.append(journal_root,policy,"",journal_items[:cut])
        first_journal_pin=saved["tail"]
        del saved
        recovered=journal.verify(journal_root,policy,first_journal_pin)
        require(recovered["segments"]==cut,"journal restart prefix")
        saved=journal.append(journal_root,policy,first_journal_pin,journal_items[cut:])
        final_journal_pin=saved["tail"]
        del saved
        recovered=journal.verify(journal_root,policy,final_journal_pin)
        require(recovered["height"]==retained_height and recovered["block"]==retained_hash and
                recovered["report"]["record"]==last_record,"journal recovered head mismatch")
        print("PASS persistent knowledge observation replay",json.dumps(journal.summary(policy,recovered),sort_keys=True),flush=True)
        import knowledge_evidence_vault as vault
        package=vault.make(archive,tail,journal_root,final_journal_pin,policy,tx_evidence)
        package_pin=vault.pin(package)
        package_file=tmp/"knowledge-vault.json"
        vault.write_new(package_file,package)
        del package
        package=vault.read(package_file)
        review=vault.verify(package,package_pin,journal.check_policy(policy),destination=tmp/"vault-recovered")
        require([x["window_end"] for x in review["records"]]==["100","200","400","500"],
                "vault recovery coverage")
        require([x["tx_hash"] for x in review["records"]]==[x[6]["tx_hash"] for x in records],
                "vault transaction coverage")
        print("PASS portable knowledge evidence vault",json.dumps(review,sort_keys=True),flush=True)
        # Exercise the actual SDK CLI export from a stopped node, not
        # only an in-memory AppModule router. Other validators keep running.
        import knowledge_daemon_export as daemon_export
        stop(nodes[3][1])
        exported=tmp/"ai-module-export.json"
        rejected=sp.run([binary,"export","--home",homes[3],"--for-zero-height",
                         "--modules-to-export","ai","--output-document",tmp/"invalid-zero-export.json"],
                        cwd=homes[3],env=env,stdout=nodes[3][2],stderr=nodes[3][2],timeout=90)
        require(rejected.returncode!=0 and not (tmp/"invalid-zero-export.json").exists(),
                "zero-height AI export accepted")
        sp.run([binary,"export","--home",homes[3],"--modules-to-export","ai",
                "--output-document",exported],cwd=homes[3],env=env,
               stdout=nodes[3][2],stderr=nodes[3][2],check=True,timeout=90)
        report=daemon_export.validate(json.loads(exported.read_bytes()),network,ROOT,actor,
                    [(r[0],r[2]) for r in records],[(r[0],r[4]) for r in private_drill.records])
        require(report["export_height"]>=final_height,"export behind verified records")
        nodes[3]=start(3)
        ready(nodes,network,report["export_height"]+2)
        for window,_,value,*_ in records:
            require(obs.state_query(nodes[3][-1],b"\x07"+window.to_bytes(8,"big"),report["export_height"])["Value"]==value,
                    "public record changed after export/restart")
        for window,_,_,_,value,_ in private_drill.records:
            require(obs.state_query(nodes[3][-1],b"\x08"+window.to_bytes(8,"big"),report["export_height"])["Value"]==value,
                    "private record changed after export/restart")
        # A separate synthetic opaque commitment tests continued admission
        # on the original chain, not a fifth encrypted learning fixture.
        tip=number(rpc("status")["sync_info"]["latest_block_height"])
        target=max(600,((tip+20+99)//100)*100)
        ready(nodes,network,target+2)
        opaque=hashlib.sha256(("post-export-test-only:"+network+":"+str(target)).encode()).hexdigest()
        msg={"@type":"/inpinity.ai.v1.MsgSubmitPrivateGenome","authority":actor,"window_end":str(target),
             "expected_previous_record_sha256":private_drill.head["RecordSHA256"],"commitment_sha256":opaque}
        at,successor,_=submit(0,"knowledge-fixture",msg,True)
        key=b"\x08"+target.to_bytes(8,"big")
        value=obs.state_query(rpc,key,at)["Value"]
        next_record=json.loads(base64.b64decode(value,validate=True))
        require(next_record["PreviousRecordSHA256"]==private_drill.head["RecordSHA256"] and
                next_record["CommitmentSHA256"]==opaque,"post-export continuity")
        proved,_,_=private_drill.state(nodes[3][-1],target,at,successor,opaque,next_record["RecordSHA256"])
        require(proved["record"]==next_record,"post-export restarted-node proof")
        print("PASS actual AI module daemon export and same-store restart",json.dumps(dict(report,
              restarted_original_store=True,continued_window=target,continued_inclusion=at,
              successor_record_verified=True,encrypted_fifth_fixture=False),sort_keys=True),flush=True)
        # Separate synthetic private lesson core. Never capture operator data.
        from knowledge import active_snapshot as private_snapshot, learning_core
        import active_knowledge_link
        lesson={"id":"fixture-1","task":"sense","language":"de","word":"Bank",
                "sentence":"die Bank steht am Fluss","label":"seat","source":"synthetic-fixture"}
        ledger=tmp/"fixture-lessons.sqlite"
        core,_=learning_core.transact(ledger,[lesson])
        private_fixture_snapshot=private_snapshot.capture(ledger,core.head)
        snapshot_pin=private_fixture_snapshot["snapshot_sha256"]
        private_snapshot.restore(private_fixture_snapshot,snapshot_pin,core.head,tmp/"fixture-lesson-recovered")
        association=active_knowledge_link.bind(private_fixture_snapshot,snapshot_pin,core.head,package,package_pin,
                  journal.check_policy(policy),"500",secrets.token_hex(32))
        require(association["record_sha256"]==records[-1][3]["RecordSHA256"] and
                association["historical_learning_existence_verified"] is False and
                association["stored_on_chain"] is False,"private_fixture_snapshot association boundary")
        print("PASS private_fixture_snapshot lesson replay and local verified-history association",flush=True)
        # Restore a separate actual Memory ledger and its recall artifacts.
        # All content is synthetic, never from the owner's AI directory.
        from knowledge import memory_snapshot
        from knowledge_memory import Memory
        from curriculum import semantic, sessions, adaptive
        from adaptive_learning import history
        from learning_cycle import persist
        memory_path=tmp/"fixture-memory.sqlite"
        artifact_root=tmp/"fixture-recall-artifacts"
        curriculum={"schema":1,"tasks":[{"id":"a","answer":"word"},{"id":"b","answer":"ratio"}]}
        persist(artifact_root,curriculum)
        evaluation=semantic.examine(curriculum,{"a":"word","b":"wrong"})
        persist(artifact_root,evaluation)
        memory=Memory(memory_path)
        try:
            claim={"kind":"fixture","text":"synthetic review"}
            old=memory.append(claim,"fixture")
            memory.append(claim,"fixture-review","rejected",old)
            sessions.record_session(memory,"fixture-session",evaluation)
            memory_head=memory.checkpoint()["sha256"]
            original_plan=adaptive.plan(curriculum,history(memory,artifact_root,curriculum))
        finally:
            memory.close()
        mem=memory_snapshot.capture(memory_path,artifact_root,memory_head)
        recovered_dir=tmp/"fixture-memory-recovered"
        memory_snapshot.restore(mem,mem["snapshot_sha256"],memory_head,recovered_dir)
        restored_memory=Memory(recovered_dir/"memory.sqlite")
        try:
            require(adaptive.plan(curriculum,history(restored_memory,recovered_dir/"recall-artifacts",curriculum))==original_plan,
                    "restored adaptive plan mismatch")
        finally:
            restored_memory.close()
        print("PASS private_fixture_snapshot memory replay, recall artifact recovery and adaptive schedule",flush=True)
        # Full SDK export into four fresh databases, AFTER original signed
        # proof checks. Same network label is required by historical AI
        # records, but a new Genesis is not the old signed block lineage.
        import knowledge_daemon_successor as cold
        from private_genome_network import capture as capture_private
        public_rows=[(r[0],r[2]) for r in records]
        private_rows=[(r[0],r[4]) for r in private_drill.records]+[(target,value)]
        fresh,cold_report=cold.prepare(tmp,binary,env,nodes,homes,network,actor,public_rows,private_rows)
        initial=cold_report["successor_initial_height"]
        homes[:]=fresh
        nodes[:]=[start(i) for i in range(4)]
        require(len(identities(ready(nodes,network,initial+4),WEIGHTS))==4,"fresh validator identity")
        # No old block DB: check the observed earliest block at each peer.
        for node in nodes:
            status=node[-1]("status")
            require(number(status["sync_info"]["earliest_block_height"])==initial,"fresh block history")
            for prefix,rows in ((b"\x07",public_rows),(b"\x08",private_rows)):
                for window,expected in rows:
                    stored=obs.state_query(node[-1],prefix+window.to_bytes(8,"big"),initial+2)
                    require(stored["Value"]==expected,"fresh genesis imported record differs")
                obs.state_query(node[-1],prefix+(300).to_bytes(8,"big"),initial+2,allow_absence=True)
        # Authenticate the restored HEAD at the new consensus root, not
        # a claim of original transaction inclusion in this new history.
        first=initial+1;last=initial+3
        new_anchor=block_record(nodes[0][-1],first,network=network)["block_hash"]
        require(block_record(nodes[1][-1],first,network=network)["block_hash"]==new_anchor,"new anchor peer disagreement")
        args=(new_anchor,network,ROOT,actor,datetime.now(timezone.utc).isoformat(),86400,last)
        heads=[verify("--private-genome-head",capture_private(n[-1],network,first,last,False),*args) for n in nodes[:2]]
        require(heads[0]==heads[1] and heads[0]["record"]==next_record and
                heads[0]["nonempty_head_verified_relative_to_anchor"],"fresh imported head proof")
        # Only the public fixture account is recreated. No original account
        # keyring or owner data is transferred.
        cli(0,"keys","import-hex","knowledge-fixture","0"*63+"1")
        require(cli(0,"keys","show","knowledge-fixture","-a")==actor,"fixture signer identity")
        tip=number(rpc("status")["sync_info"]["latest_block_height"])
        fresh_window=((max(tip+20,target+100)+99)//100)*100
        ready(nodes,network,fresh_window+2)
        fresh_opaque=hashlib.sha256(("fresh-genesis-test-only:"+network+":"+str(fresh_window)).encode()).hexdigest()
        msg={"@type":"/inpinity.ai.v1.MsgSubmitPrivateGenome","authority":actor,"window_end":str(fresh_window),
             "expected_previous_record_sha256":next_record["RecordSHA256"],"commitment_sha256":fresh_opaque}
        fresh_at,fresh_successor,_=submit(0,"knowledge-fixture",msg,True)
        fresh_value=obs.state_query(rpc,b"\x08"+fresh_window.to_bytes(8,"big"),fresh_at)["Value"]
        fresh_record=json.loads(base64.b64decode(fresh_value,validate=True))
        require(fresh_record["PreviousRecordSHA256"]==next_record["RecordSHA256"] and
                fresh_record["CommitmentSHA256"]==fresh_opaque,"fresh successor commitment")
        fresh_proof,_,_=private_drill.state(nodes[3][-1],fresh_window,fresh_at,fresh_successor,
                                         fresh_opaque,fresh_record["RecordSHA256"])
        require(fresh_proof["record"]==fresh_record,"fresh successor proof")
        print("PASS full AI genesis cold successor",json.dumps(dict(cold_report,genesis_import_verified=True,
              new_anchor=new_anchor,imported_record_comparisons=4*(len(public_rows)+len(private_rows)),
              restored_private_head_verified=True,continued_window=fresh_window,
              continued_inclusion=fresh_at,successor_record_verified=True,
              extra_opaque_fixture_only=True),sort_keys=True),flush=True)

        # Policy changes use the guarded fixture signer only, after cold
        # successor acceptance. Observe two peers at each committed root.
        import knowledge_policy_observation as policy_obs
        # Decode the payload of the locally generated SDK fixture addresses.
        # This is not a general Bech32 validator; the SDK already checks
        # canonical addresses on the signed messages.
        def fixture_hex(address):
            chars="qpzry9x8gf2tvdw0s3jn54khce6mua7l"
            require(re.fullmatch("inpi1["+chars+"]{38}",address) is not None,"fixture address profile")
            value=0
            for ch in address[5:-6]:value=value*32+chars.index(ch)
            return value.to_bytes(20,"big").hex()
        principal=fixture_hex(actor)
        policy_anchor=fresh_successor;policy_start=fresh_at+1
        observations=[]
        def policy_at(last,revision,paused,empty=False):
            nonlocal policy_anchor,policy_start
            ready(nodes,network,last+1)
            evidence=[policy_obs.capture(n[-1],network,policy_start,last,empty=empty) for n in nodes[:2]]
            now=datetime.now(timezone.utc).isoformat()
            report=policy_obs.verify_pair(evidence,verify,anchor=policy_anchor,network=network,genesis=ROOT,
                       principal=principal,as_of=now,trusting_seconds=86400,last_height=last,empty=empty)
            private=[verify("--private-genome-head",capture_private(n[-1],network,policy_start,last,False),
                       policy_anchor,network,ROOT,actor,now,86400,last) for n in nodes[:2]]
            require(private[0]==private[1] and private[0]["record"]==fresh_record,"private state disagreement")
            policy_obs.same_state(report,private[0])
            if not empty:
                state=report["record"]["State"]
                require(state["Revision"]==revision and state["Paused"] is paused,"policy transition mismatch")
                if revision==2:
                    require(state["Grant"]["Operator"]==fixture_hex(recipient) and
                            state["Grant"]["Window"]==grant_window and state["Grant"]["Scope"]==2,
                            "operator grant mismatch")
                else:
                    require(state["Grant"]["Operator"]=="" and state["Grant"]["Scope"]==0,"unexpected grant")
            observations.append({"revision":revision,"header":last,"paused":paused,
                                 "same_state_private_head":True,"empty":empty})
            # Reuse the newly verified terminal header as the next anchor.
            policy_anchor=report["last_block"];policy_start=last
            return evidence,report
        empty_evidence,_=policy_at(fresh_at+2,0,False,True)
        init_at,_,_=submit(0,"knowledge-fixture",{"@type":"/inpinity.ai.v1.MsgInitAdmissionPolicy",
                                                 "authority":actor},True)
        policy_at(init_at+1,1,True)
        tip=number(rpc("status")["sync_info"]["latest_block_height"])
        grant_window=((tip+30+99)//100)*100
        grant_at,_,_=submit(0,"knowledge-fixture",{"@type":"/inpinity.ai.v1.MsgUpdateAdmissionPolicy",
             "authority":actor,"expected_revision":"1","operator":recipient,"scope":2,
             "window_end":str(grant_window),"from_height":str(grant_window+1),
             "through_height":str(grant_window+88)},True)
        grant_evidence,_=policy_at(grant_at+1,2,False)
        pause_at,_,_=submit(0,"knowledge-fixture",{"@type":"/inpinity.ai.v1.MsgUpdateAdmissionPolicy",
             "authority":actor,"expected_revision":"2","paused":True},True)
        pause_anchor,pause_start=policy_anchor,policy_start
        pause_evidence,_=policy_at(pause_at+1,3,True)
        # Replacing a predecessor by a proof from a different AppHash must
        # fail even though it concerns the correct revision number.
        stale=dict(pause_evidence[0],previous=grant_evidence[0]["current"])
        rejected=sp.run([verifier,"--policy-head",pause_anchor,network,ROOT,principal,
                         datetime.now(timezone.utc).isoformat(),"86400",str(pause_at+1)],
                        input=cp.canonical(stale),capture_output=True,timeout=40)
        require(rejected.returncode!=0 and not rejected.stdout,"mixed-root policy predecessor accepted")
        resume_at,_,_=submit(0,"knowledge-fixture",{"@type":"/inpinity.ai.v1.MsgUpdateAdmissionPolicy",
             "authority":actor,"expected_revision":"3"},True)
        policy_at(resume_at+1,4,False)
        print("PASS two-peer signed policy observations",json.dumps({
              "observations":observations,"peer_reports":10,"private_head_reports":10,
              "mixed_root_predecessor_rejected":True,"same_host_fixture":True,
              "delegated_network_admission_executed":False,"latest_network_tip_verified":False,
              "production_authorized":False},sort_keys=True),flush=True)

        # A separate synthetic encrypted capture, after the five policy
        # states above. Never reuse deleted original recovery identities.
        # Public TEST-ONLY scalar 2, generated in the fresh disposable home.
        cli(1,"keys","import-hex","scoped-fixture","0"*63+"2")
        operator=cli(1,"keys","show","scoped-fixture","-a")
        require(operator not in (actor,recipient),"separate scoped fixture signer")
        submit(0,"knowledge-fixture",{"@type":"/cosmos.bank.v1beta1.MsgSend",
               "from_address":actor,"to_address":operator,"amount":[{"denom":"stake","amount":"10000"}]},True)
        tip=number(rpc("status")["sync_info"]["latest_block_height"])
        scoped_window=((max(tip+30,fresh_window+100)+99)//100)*100
        grant5,grant_anchor,_=submit(0,"knowledge-fixture",{"@type":"/inpinity.ai.v1.MsgUpdateAdmissionPolicy",
             "authority":actor,"expected_revision":"4","operator":operator,"scope":2,
             "window_end":str(scoped_window),"from_height":str(scoped_window+1),
             "through_height":str(scoped_window+88)},True)
        require(grant5<scoped_window,"scoped grant missed window")
        scoped_parent=tmp/"scoped-encrypted-fixture";scoped_parent.mkdir(mode=0o700)
        scoped_fixture=EncryptedNetworkFixture(scoped_parent,windows=(scoped_window,))
        scoped_drill=PrivateDrill(network=network,actor=actor,recipient=operator,nodes=nodes,
            anchor=grant_anchor,verify=verify,verifier=verifier,submit=submit,
            wait=lambda h:ready(nodes,network,h),encrypted_fixture=scoped_fixture)
        scoped_drill.height=grant5+1;scoped_drill.head=fresh_record
        scoped_drill.observe(scoped_window+2)
        scoped_msg=scoped_fixture.prepare(scoped_drill,scoped_window,operator=operator)
        require(scoped_msg["expected_revision"]=="5","wrong scoped review revision")
        # These signed failures exercise stale policy and the legacy bypass.
        # They must not change the stored private head.
        submit(1,"scoped-fixture",dict(scoped_msg,expected_revision="4"),False)
        legacy_msg={"@type":"/inpinity.ai.v1.MsgSubmitPrivateGenome","authority":actor,
             **{k:scoped_msg[k] for k in ("window_end","commitment_sha256","expected_previous_record_sha256")}}
        submit(0,"knowledge-fixture",legacy_msg,False)
        key=b"\x08"+scoped_window.to_bytes(8,"big")
        obs.state_query(rpc,key,number(rpc("status")["sync_info"]["latest_block_height"])-1,allow_absence=True)
        require(number(rpc("status")["sync_info"]["latest_block_height"])<=scoped_window+76,
                "scoped signing margin exhausted")
        scoped_at,scoped_successor,scoped_tx=submit(1,"scoped-fixture",scoped_msg,True)
        require(scoped_window<scoped_at<=scoped_window+88,"scoped lease inclusion")
        scoped_value=obs.state_query(rpc,key,scoped_at)["Value"]
        scoped_record=json.loads(base64.b64decode(scoped_value,validate=True))
        require(scoped_record["Authority"]==actor and scoped_record["IncludedHeight"]==scoped_at and
                scoped_record["PreviousRecordSHA256"]==fresh_record["RecordSHA256"] and
                scoped_record["CommitmentSHA256"]==scoped_msg["commitment_sha256"],"scoped historical lineage")
        for n in nodes:
            checked,_,_=scoped_drill.state(n[-1],scoped_window,scoped_at,scoped_successor,
                 scoped_msg["commitment_sha256"],scoped_record["RecordSHA256"])
            require(checked["record"]==scoped_record,"scoped validator membership")
        scoped_drill.head=scoped_record
        scoped_drill.observe(scoped_at+1)
        # Reconciliation must use the work's retained original observation
        # anchor (not the later review or transaction anchor).
        scoped_fixture.admitted(scoped_window,scoped_drill.last_report)
        restored_scoped=scoped_fixture.recover([(scoped_window,scoped_at,scoped_successor,
                         scoped_record,scoped_value,scoped_tx["tx_hash"])])
        require(restored_scoped["restored_lesson_versions"]==["1"] and
                restored_scoped["private_openings_match_authenticated_records"] is True,
                "scoped encrypted recovery")
        print("PASS scoped outbox to signed network and encrypted recovery",json.dumps({
              "window":scoped_window,"inclusion":scoped_at,"policy_revision":5,
              "validator_membership_proofs":4,"stale_revision_rejected":True,"legacy_bypass_rejected":True,
              "separate_synthetic_lesson_fixture":True,"recovery":restored_scoped,
              "production_authorized":False},sort_keys=True),flush=True)

        print("PASS multi-epoch knowledge continuity",json.dumps({
            "network":network,"windows":[x[0] for x in records],"inclusion_heights":[x[1] for x in records],
            "record_pins":[x[3]["RecordSHA256"] for x in records],"content_pins":content_pins,
            "missing_capture_windows":[300],"unique_content":2,"archive_tail":tail,"segments":segments,
            "validator_record_comparisons":16,"restarted_validator_historical_proofs":4,
            "independent_chain_trust":False,"active_knowledge":False,"production_authorized":False},
            sort_keys=True),flush=True)
        print("PASS four-validator signed knowledge cycle",json.dumps({
            "network":network,"validators":4,"window":100,"included_height":h,
            "legacy_included_height":lh,"first_anchor":anchor,"inclusion_successor":successor,
            "tx":receipt,"record_sha256":r["RecordSHA256"],"archive_tail":first_tail,
            "index_sha256":first_work["index_sha256"],"work_sha256":first_work["work_sha256"],
            "state_proof":proof,"duplicate":dup,"unauthorized":unauth,
            "matching_final_records":4,"independent_chain_trust":False,"production_authorized":False},
            sort_keys=True),flush=True)


if __name__=="__main__":
    require(len(sys.argv)==2,"temporary overlay required")
    with tempfile.TemporaryDirectory(prefix="inpinity-knowledge-network-") as directory:
        drill(Path(directory).resolve(),Path(sys.argv[1]).resolve())
