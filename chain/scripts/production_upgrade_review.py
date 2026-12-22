#!/usr/bin/env python3
"""Pinned offline production upgrade gate review. Never schedules an upgrade."""
import argparse
import json
from pathlib import Path
from block_evidence import ROOT,digest,require
import native_migration_draft as migration
import master_integration as master
import upgrade_manifest_lab as manifest

def review(*,source,source_pin,migration_report,migration_pin,master_report,master_pin,package,package_pin,binary,spec,current_height):
    require(digest(source)==source_pin,"source pin")
    m=master.verify(master_report,master_pin)
    require(m["state_review"]["state_sha256"]==source_pin and m["network"]==source["chain_id"],"master source mismatch")
    require(migration_report["report_sha256"]==migration_pin==digest(migration_report["body"]),"migration pin")
    _,expected=migration.draft(source,int(migration_report["body"]["factor"]))
    require(expected==migration_report,"migration recomputation mismatch")
    check=manifest.verify(package,package_pin,binary,source["chain_id"],current_height,m["revision"],migration_spec=spec)
    require(check["migration_spec_verified"],"missing migration spec")
    # Bind package migration-spec bytes to this exact verified draft.
    doc=json.loads(spec,object_pairs_hook=migration.unique)
    require(doc=={"schema":"inpinity.upgrade-spec.study.v1","network":source["chain_id"],
                  "genesis_root":ROOT,"source_state_sha256":source_pin,"migration_report_sha256":migration_pin,
                  "target_revision":package["target_revision"]},"migration spec identity mismatch")
    body={"schema":"inpinity.production-upgrade-review.v1","network":source["chain_id"],"genesis_root":ROOT,
          "source_state_sha256":source_pin,"master_sha256":master_pin,"migration_report_sha256":migration_pin,
          "package_sha256":package_pin,"source_revision":m["revision"],"target_revision":package["target_revision"],
          "candidate_height":package["height"],"checked_height":current_height,
          "stages":[{"stage":"pin source and reviewed build","status":"VERIFIED_RELATIVE_TO_PINS"},
                    {"stage":"recompute migration draft","status":"VERIFIED_DRAFT_ONLY"},
                    {"stage":"target binary and migration spec","status":"BYTES_VERIFIED_NOT_EXECUTED"},
                    {"stage":"coordinated SDK migration and replay","status":"BLOCKED"},
                    {"stage":"independent backup and recovery","status":"BLOCKED"},
                    {"stage":"governance authorization and activation","status":"BLOCKED"}],
          "remaining":migration_report["body"]["blockers"],
          "recovery_rule":"before activation retain verified old state; after activation do not blindly roll back signed chain history",
          "binary_executed":False,"upgrade_scheduled":False,"production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("source","migration","master","package","binary","spec"):p.add_argument("--"+name,type=Path,required=True)
    for name in ("source-pin","migration-pin","master-pin","package-pin"):p.add_argument("--"+name,required=True)
    p.add_argument("--height",type=int,required=True)
    a=p.parse_args()
    with a.spec.open("rb") as f:spec=f.read(1024*1024+1)
    print(json.dumps(review(source=migration.load(a.source),source_pin=a.source_pin,
      migration_report=migration.load(a.migration),migration_pin=a.migration_pin,
      master_report=migration.load(a.master),master_pin=a.master_pin,package=migration.load(a.package),package_pin=a.package_pin,
      binary=a.binary,spec=spec,current_height=a.height),indent=2,sort_keys=True))
