"""Cold successor rehearsal for the guarded, disposable AI network only.

No external source homes or keys. All original processes must be stopped.
The new genesis is a new consensus trust boundary, even with the same ID.
"""
from concurrent.futures import ThreadPoolExecutor
import copy
import hashlib
import json
from pathlib import Path
import re
import subprocess as sp

from block_evidence import ROOT,number,require
from node_restore import configure
from validator_drill import stop
import knowledge_daemon_export as ai_export

REQUIRED={"ai","auth","bank","staking","distribution","slashing","gov","pyramid"}
KEYS=("config/priv_validator_key.json","data/priv_validator_state.json","config/node_key.json")


def plan(doc,network,actor,public,private,signed_heights):
    require(re.fullmatch(r"inpinity-knowledge-[0-9a-f]{12}",network) is not None,"disposable network only")
    require(REQUIRED<=set(doc["app_state"]),"incomplete application export")
    require(len(signed_heights)==4 and all(type(h) is int and h>0 for h in signed_heights),"four signing heights")
    projected=dict(doc,app_state={"ai":doc["app_state"]["ai"]})
    checked=ai_export.validate(projected,network,ROOT,actor,public,private)
    initial=checked["initial_height"]
    # Preserve the SDK-exported application state exactly. If votes for a
    # not-yet-committed block survive, do not reuse that height. A small
    # explicit gap is permitted in this NEW disposable genesis only.
    start=max(initial,max(signed_heights)+1)
    require(start-initial<=2 and start<2**63,"unsafe signing/commit height gap")
    successor=copy.deepcopy(doc)
    successor["initial_height"]=str(start) if isinstance(doc["initial_height"],str) else start
    require(successor["app_state"]==doc["app_state"],"state rewritten")
    return successor,dict(checked,module_only_export=False,source_initial_height=initial,
                          successor_initial_height=start,skipped_heights=list(range(initial,start)),
                          max_source_signed_height=max(signed_heights),
                          signed_history_continuity_verified=False,
                          fresh_consensus_anchor_required=True)


def prepare(tmp,binary,env,nodes,homes,network,actor,public,private):
    tmp=tmp.resolve()
    require(Path(env["HOME"]).resolve()==tmp and len(nodes)==len(homes)==4
            and homes==[tmp/"nodes"/f"validator{i}" for i in range(4)]
            and all(n[0]==h and n[1].poll() is None for n,h in zip(nodes,homes)),
            "disposable source homes/processes")
    require(re.fullmatch(r"inpinity-knowledge-[0-9a-f]{12}",network) is not None,"disposable network")
    require(Path(binary)==tmp/"chaind","guarded binary only")
    # Stop in parallel to minimize the height difference. Never reset a
    # validator signing file, even inside the fixture.
    with ThreadPoolExecutor(max_workers=4) as pool:
        list(pool.map(lambda n:stop(n[1]),nodes))
    require(all(n[1].poll() is not None for n in nodes),"source processes still running")
    for h in homes:
        for rel in KEYS:
            p=h/rel
            require(p.is_file() and not p.is_symlink() and p.resolve().is_relative_to(h),"unsafe signing file")
    signed=[number(json.loads((h/KEYS[1]).read_bytes())["height"]) for h in homes]
    exported=tmp/"full-ai-source-export.json"
    def command(home,*args):
        return sp.run([binary,*args,"--home",home],cwd=tmp,env=env,
                      stdout=nodes[0][2],stderr=nodes[0][2],check=True,timeout=120)
    command(homes[0],"export","--output-document",exported)
    source_raw=exported.read_bytes()
    successor,report=plan(json.loads(source_raw),network,actor,public,private,signed)
    raw=json.dumps(successor,ensure_ascii=True,separators=(",",":")).encode()
    report.update(source_export_sha256=hashlib.sha256(source_raw).hexdigest(),
                  successor_genesis_sha256=hashlib.sha256(raw).hexdigest())
    parent=tmp/"recovered";parent.mkdir(mode=0o700,exist_ok=False)
    fresh=[parent/f"validator{i}" for i in range(4)]
    for i,home in enumerate(fresh):
        command(home,"init",f"recovered-{i}","--chain-id",network)
        # No application or Comet block database is transferred.
        require(not (home/"data/application.db").exists() and
                not (home/"data/blockstore.db").exists(),"not a fresh database")
        (home/"config/genesis.json").write_bytes(raw)
        configure(home,commit_interval="1s")
        path=home/"config/config.toml";text=path.read_text()
        for key,val in (("allow_duplicate_ip","true"),("prometheus","false")):
            text,n=re.subn(r"(?m)^"+key+r"\s*=.*$",key+" = "+val,text)
            require(n==1,"unexpected fresh node config")
        path.write_text(text)
        command(home,"genesis","validate")
    # All fresh files were validated before moving any signing material.
    # No copy, no reset, no automatic fallback to the old processes.
    for source,dest in zip(homes,fresh):
        for rel in KEYS:
            before=(source/rel).read_bytes()
            (source/rel).replace(dest/rel)
            require(not (source/rel).exists() and (dest/rel).read_bytes()==before,"signing state transfer")
    require(all(not (h/rel).exists() for h in homes for rel in KEYS),"old identity retained")
    report.update(original_processes_stopped=True,validator_signing_state_moved=True,
                  source_database_copied=False,production_authorized=False)
    return fresh,report
