"""Recover existing baseline/evolved character model artifacts, offline only."""
import argparse
import json
from pathlib import Path
import sqlite3

from knowledge import active_snapshot as local, model_snapshot as m


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dictionary",required=True,type=Path)
    parser.add_argument("--expect-dictionary",required=True)
    sub=parser.add_subparsers(dest="action",required=True)
    a=sub.add_parser("capture")
    a.add_argument("--report",required=True,action="append",type=Path)
    a.add_argument("--output",required=True,type=Path)
    for name in ("verify","restore"):
        a=sub.add_parser(name)
        a.add_argument("--file",required=True,type=Path)
        a.add_argument("--expect",required=True)
        if name=="restore":
            a.add_argument("--destination",required=True,type=Path)
    args=parser.parse_args()
    try:
        if args.action=="capture":
            snap=m.capture(args.dictionary,args.expect_dictionary,args.report)
            local.write_new(args.output,snap)
            result=m.review(snap)
        else:
            snap=local.read(args.file)
            result=(m.restore(snap,args.expect,args.dictionary,args.expect_dictionary,args.destination)
                    if args.action=="restore" else m.review(m.verify(snap,args.expect,args.dictionary,args.expect_dictionary)))
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
