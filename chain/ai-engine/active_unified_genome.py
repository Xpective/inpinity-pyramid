"""Verify or recover the selected private unified genome components."""
import argparse
import json
from pathlib import Path
import sqlite3
import subprocess

from knowledge import unified_genome as g


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root",required=True,type=Path)
    sub=parser.add_subparsers(dest="action",required=True)
    b=sub.add_parser("build")
    b.add_argument("--selection",required=True,type=Path)
    for name in ("verify","restore","proof"):
        a=sub.add_parser(name);a.add_argument("--expect",required=True)
        if name=="restore":a.add_argument("--destination",required=True,type=Path)
        if name=="proof":a.add_argument("--component",required=True,choices=g.REQUIRED+g.OPTIONAL)
    args=parser.parse_args()
    try:
        if args.action=="build":
            result=g.build(args.root,g.read_small(args.selection)[0])
        elif args.action=="proof":
            result=g.component_proof(args.root,args.expect,args.component)
        else:
            result=g.verify(args.root,args.expect,getattr(args,"destination",None))
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
