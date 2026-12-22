"""Prepare/verify a local private Genome opening; no SDK transaction is sent."""
import argparse
import json
from pathlib import Path
import sqlite3
import subprocess

from knowledge import active_snapshot as local, private_genome_commitment as g


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest="action",required=True)
    a=sub.add_parser("prepare")
    for key in ("ciphertext","capture","manifest","network","authority","window","previous"):
        a.add_argument("--"+key,required=True)
    a.add_argument("--opening-output",required=True,type=Path)
    v=sub.add_parser("verify")
    v.add_argument("--opening",required=True,type=Path)
    v.add_argument("--expect",required=True)
    for p in (a,v):
        p.add_argument("--archive",required=True,type=Path)
        p.add_argument("--identity",required=True,type=Path)
    args=parser.parse_args()
    try:
        if args.action=="prepare":
            opening=g.prepare(archive=args.archive,ciphertext=args.ciphertext,capture=args.capture,
                manifest=args.manifest,identity=args.identity,network=args.network,authority=args.authority,
                window=args.window,previous=args.previous)
            local.write_new(args.opening_output,opening)
            report=g.public_request(opening,opening["commitment_sha256"])
        else:
            report=g.verify(g.read_opening(args.opening),args.expect,args.archive,args.identity)
        print(json.dumps(report,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        # Keep private fields out of errors; no raw exception contents.
        parser.error("private Genome commitment failed ("+type(exc).__name__+")")


if __name__=="__main__":
    main()
