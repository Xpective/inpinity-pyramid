"""Seal and verify a coordinated private Genome with native age recipients."""
import argparse
import json
from pathlib import Path
import sqlite3
import subprocess

from knowledge import encrypted_genome as g


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest="action",required=True)
    a=sub.add_parser("seal")
    a.add_argument("--root",required=True,type=Path)
    a.add_argument("--recipient",required=True,action="append")
    a.add_argument("--output",required=True,type=Path)
    for name in ("verify","restore"):
        a=sub.add_parser(name)
        a.add_argument("--file",required=True,type=Path)
        a.add_argument("--expect",required=True,help="independently retained ciphertext SHA-256")
        a.add_argument("--identity",required=True,type=Path)
        if name=="restore":a.add_argument("--destination",required=True,type=Path)
    for a in sub.choices.values():
        a.add_argument("--expect-capture",required=True)
        a.add_argument("--expect-manifest",required=True)
    args=parser.parse_args()
    try:
        if args.action=="seal":
            report=g.seal(args.root,args.expect_capture,args.expect_manifest,args.recipient,args.output)
        else:
            report=g.open_vault(args.file,args.expect,args.expect_capture,args.expect_manifest,args.identity,
                                getattr(args,"destination",None))
        print(json.dumps(report,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        # Never print subprocess stderr or key contents.
        parser.error(str(exc))


if __name__=="__main__":
    main()
