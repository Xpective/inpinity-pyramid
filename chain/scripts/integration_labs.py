#!/usr/bin/env python3
"""Read-only combined report; real Genesis artifact, synthetic finance and upgrade fixtures."""
import argparse
import hashlib
import json
from pathlib import Path
import tempfile
from block_evidence import ROOT,digest,require
import pyramid_pool_lab
import asset_route_lab
import upgrade_manifest_lab as upgrade
import storage_oracle_lab as storage

def build():
    from genesis_guard import reference
    from genesis_integrity import artifact_hashes
    directory=reference.DEFAULT_GENESIS_DIR
    artifacts=reference.load_genesis_artifacts(directory)
    require(reference.compute_genesis_root(artifacts).hex()==ROOT,"Genesis root mismatch")
    hashes=artifact_hashes(directory)
    raw=(directory/"pi_dec.bin.gz").read_bytes()
    require(hashlib.sha256(raw).hexdigest()==hashes["pi_dec.bin.gz"],"artifact bytes changed")
    m=storage.manifest(raw)
    with tempfile.TemporaryDirectory() as tmp:
        binary=Path(tmp)/"chaind";binary.write_bytes(b"synthetic-not-an-executable")
        h,n=upgrade.binary_hash(binary);spec=b"synthetic migration specification"
        doc=dict(schema=upgrade.SCHEMA,network="fixture",genesis_root=ROOT,name="v2",height=100,
                 source_revision="a"*40,target_revision="b"*40,binary_sha256=h,binary_bytes=n,
                 migration_spec_sha256=hashlib.sha256(spec).hexdigest())
        u=upgrade.verify(doc,digest(doc),binary,"fixture",99,"a"*40,migration_spec=spec)
    obs=[dict(source=s,asset="fixture",unit="quote",at=100,numerator=n,denominator=1,evidence=digest([s,n]))
         for s,n in zip("abc",[99,100,101])]
    body={"schema":"inpinity.integration-labs.study.v1","genesis_root":ROOT,"artifact_set_sha256":digest(hashes),
          "pool":pyramid_pool_lab.demo(),"asset_route":asset_route_lab.demo(),"upgrade_fixture":u,
          "local_genesis_storage":storage.audit(m,digest(m),raw,"genesis-artifact"),
          "oracle_fixture":storage.oracle("fixture","quote",100,10,obs,set("abc")),
          "consensus_changed":False,"state_written":False,"live_execution":False}
    return {"body":body,"report_sha256":digest(body)}

def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--output",type=Path,required=True)
    a=p.parse_args();result=build()
    with a.output.open("x") as f:json.dump(result,f,indent=2,sort_keys=True)
    print(json.dumps(result,indent=2,sort_keys=True))
if __name__=="__main__":main()
