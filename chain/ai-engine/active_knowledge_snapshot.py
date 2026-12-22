"""Private lesson-core snapshot and recovery; never publishes lesson text."""
import argparse
import json
from pathlib import Path
import sqlite3

from knowledge import active_snapshot as s


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--expect-head",required=True)
    sub=parser.add_subparsers(dest="action",required=True)
    a=sub.add_parser("capture")
    a.add_argument("--db",required=True,type=Path)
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
            snapshot=s.capture(args.db,args.expect_head)
            s.write_new(args.output,snapshot)
            result=s.review(snapshot)
        else:
            snapshot=s.read(args.file)
            if args.action=="restore":
                result=s.restore(snapshot,args.expect,args.expect_head,args.destination)
            else:
                result=s.review(s.verify(snapshot,args.expect,args.expect_head))
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,sqlite3.Error) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
