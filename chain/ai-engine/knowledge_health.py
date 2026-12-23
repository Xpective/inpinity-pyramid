"""Local-only health projection of an explicitly replayed private backup.

No live database access, network, private opening or intelligence score.
The projection still contains potentially sensitive aggregate counts.
"""
import argparse
from datetime import datetime, timezone
import json
from pathlib import Path
import sqlite3
import subprocess

from knowledge import (active_snapshot as local, continuity as c,
                       coordinated_genome as coordinated, encrypted_genome as encrypted)

SCHEMA="inpinity.private-knowledge-health.v1"
LIMIT=2**63-1
COUNTS={"dictionary":("sources","accepted","rejected"),
        "lessons":("version","conflicts"),
        "memory":("records","recall_artifacts","unresolved_other_records"),
        "models":("reports","baselines","evolved")}
FLAGS=("full_ai_state","live_state_verified","learning_improvement_verified",
       "historical_capture_time_independently_verified","chain_binding_verified",
       "continuous_backup_availability_verified","live_activation","stored_on_chain")


def require(ok,message):
    if not ok:raise ValueError(message)


def count(value):
    require(type(value) is int and 0<=value<=LIMIT,"invalid recovery metric")
    return str(value)


def project(coverage,mode):
    require(mode in ("coordinated","encrypted") and
            set(coverage)==set(COUNTS)|{"visual"},"five selected components required")
    components={kind:{k:count(coverage[kind][k]) for k in keys}
                for kind,keys in COUNTS.items()}
    models=components["models"]
    require(int(models["reports"])==int(models["baselines"])+int(models["evolved"]),"model coverage")
    visual=coverage["visual"]
    require(visual["server_included"] is True,"coordinated visual store required")
    examples=visual["browser_examples"]
    components["visual"]={"server_included":True,"browser_examples":None if examples is None else count(examples)}
    return {"schema":SCHEMA,"classification":"private-local-aggregate",
            "source_mode":mode,"reviewed_at":datetime.now(timezone.utc).isoformat(timespec="seconds"),
            "components":components,"selected_components_replayed":True,
            "encrypted_archive_authenticated":mode=="encrypted",
            **{flag:False for flag in FLAGS}}


def inspect_coordinated(root,capture,manifest):
    checked=coordinated.verify(root,capture,manifest)
    require(checked["capture_sha256"]==capture and checked["manifest_sha256"]==manifest,
            "coordinated verifier identity")
    return project(checked["components"],"coordinated")


def inspect_encrypted(archive,ciphertext,capture,manifest,identity):
    checked=encrypted.open_vault(archive,ciphertext,capture,manifest,identity)
    require(checked["age_authenticated"] is True and checked["component_replay_verified"] is True and
            checked["ciphertext_sha256"]==ciphertext and checked["capture_sha256"]==capture and
            checked["manifest_sha256"]==manifest,"encrypted verifier identity")
    return project(checked["components"],"encrypted")


def publish(path,body):
    local.write_new(path,body)
    return {"health_sha256":c.pin(SCHEMA,body),"source_mode":body["source_mode"],
            "selected_components_replayed":True,
            "encrypted_archive_authenticated":body["encrypted_archive_authenticated"],
            "live_state_verified":False,"stored_on_chain":False}


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest="action",required=True)
    p=sub.add_parser("coordinated");p.add_argument("--root",type=Path,required=True)
    e=sub.add_parser("encrypted");e.add_argument("--archive",type=Path,required=True)
    e.add_argument("--identity",type=Path,required=True);e.add_argument("--expect-ciphertext",required=True)
    for a in (p,e):
        a.add_argument("--expect-capture",required=True);a.add_argument("--expect-manifest",required=True)
        a.add_argument("--output",type=Path,required=True)
    args=parser.parse_args()
    try:
        require(not args.output.exists() and not args.output.is_symlink(),"new output required")
        if args.action=="coordinated":
            require(not args.output.resolve().is_relative_to(args.root.resolve()),"output must be outside source package")
            body=inspect_coordinated(args.root,args.expect_capture,args.expect_manifest)
        else:
            body=inspect_encrypted(args.archive,args.expect_ciphertext,args.expect_capture,args.expect_manifest,args.identity)
        print(json.dumps(publish(args.output,body),indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        # Never echo paths, source labels, private pins or verifier errors.
        parser.error("knowledge health rejected ("+type(exc).__name__+")")


if __name__=="__main__":main()
