"""Pinned offline upgrade package inspection; never executes a binary."""
import hashlib
import json
import re
from pathlib import Path
from block_evidence import ROOT,require,digest

SCHEMA="inpinity.upgrade-manifest.study.v1"
def binary_hash(path):
    h=hashlib.sha256();size=0
    with path.open("rb") as f:
        while True:
            part=f.read(1024*1024)
            if not part:break
            size+=len(part);require(size<=512*1024*1024,"binary too large");h.update(part)
    require(size>0,"empty binary")
    return h.hexdigest(),size

def verify(doc,expected_pin,binary,network,current_height,current_revision,*,migration_spec=None):
    require(set(doc)=={"schema","network","genesis_root","name","height","source_revision","target_revision","binary_sha256","binary_bytes","migration_spec_sha256"},"manifest fields")
    require(digest(doc)==expected_pin and doc["schema"]==SCHEMA and doc["network"]==network and doc["genesis_root"]==ROOT,"manifest identity")
    require(type(doc["name"]) is str and re.fullmatch(r"[a-z0-9][a-z0-9-]{0,63}",doc["name"]),"plan name")
    require(type(current_height) is int and type(doc["height"]) is int and 0<current_height<doc["height"]<2**63,"future height")
    for k in ("source_revision","target_revision"):
        require(type(doc[k]) is str and re.fullmatch(r"[a-f0-9]{40}",doc[k]),"revision")
    require(doc["source_revision"]==current_revision and doc["target_revision"]!=current_revision,"wrong predecessor")
    require(type(doc["migration_spec_sha256"]) is str and re.fullmatch(r"[a-f0-9]{64}",doc["migration_spec_sha256"]),"migration digest")
    h,n=binary_hash(binary)
    require(type(doc["binary_bytes"]) is int and doc["binary_bytes"]==n and doc["binary_sha256"]==h,"binary mismatch")
    spec_verified=False
    if migration_spec is not None:
        require(type(migration_spec) is bytes and 0<len(migration_spec)<=1024*1024
                and hashlib.sha256(migration_spec).hexdigest()==doc["migration_spec_sha256"],"migration spec mismatch")
        spec_verified=True
    return {"schema":SCHEMA,"manifest_sha256":expected_pin,"binary_verified":True,"migration_spec_verified":spec_verified,
            "candidate_relative_path":"cosmovisor/upgrades/"+doc["name"]+"/bin/chaind",
            "governance_authorized":False,"binary_executed":False,"upgrade_ready":False,
            "required":["authenticated governance plan","migration spec bytes and approval","isolated replay and restart","pre/post invariant and AppHash checks"]}
