#!/usr/bin/env python3
"""Candidate role profiles from pinned source versions; no deploy or node mutation."""
import argparse
import json
from pathlib import Path
import re
from block_evidence import ROOT,require,digest
CHAIN=Path(__file__).resolve().parents[1]
def profile():
    raw=(CHAIN/"go.mod").read_text()
    go=re.search(r"^go (\S+)$",raw,re.M).group(1)
    deps={k:re.search(r"^\s*"+re.escape(k)+r" (\S+)$",raw,re.M).group(1) for k in
          ("github.com/cosmos/cosmos-sdk","github.com/cometbft/cometbft","github.com/cosmos/ibc-go/v11")}
    return {"schema":"inpinity.deployment-profile.study.v1","go":go,"dependencies":deps,"genesis_root":ROOT,
            "roles":{"validator":{"validator_key_required":True,"public_rpc":False,"archive_required":False},
                     "rpc":{"validator_key_required":False,"public_rpc":False,"archive_required":False},
                     "archive":{"validator_key_required":False,"public_rpc":False,"archive_required":True}},
            "network_configuration_required":True,"image_digests_verified":False,"container_built":False,
            "state_sync_verified":False,"deployment_authorized":False}
def check_image(value):
    require(type(value) is str and re.fullmatch(r"[a-zA-Z0-9._:/-]+@sha256:[a-f0-9]{64}",value),"digest-pinned image required")
    return value
if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--go-image");p.add_argument("--runtime-image")
    a=p.parse_args();out=profile()
    require(bool(a.go_image)==bool(a.runtime_image),"image pair required")
    if a.go_image:out["image_candidates"]=[check_image(a.go_image),check_image(a.runtime_image)]
    print(json.dumps({"body":out,"report_sha256":digest(out)},indent=2))
