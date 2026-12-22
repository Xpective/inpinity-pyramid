"""Private visual snapshot of the existing server DB and/or browser JSON export."""
import argparse
import json
from pathlib import Path
import sqlite3
import subprocess

from knowledge import active_snapshot as local, visual_snapshot as v


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest="action",required=True)
    a=sub.add_parser("capture")
    a.add_argument("--db",type=Path)
    a.add_argument("--browser-export",type=Path)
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
            snap=v.capture(args.db,args.browser_export)
            local.write_new(args.output,snap)
            result=v.review(snap)
        else:
            snap=local.read(args.file)
            result=(v.restore(snap,args.expect,args.destination) if args.action=="restore"
                    else v.review(v.verify(snap,args.expect)))
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,sqlite3.Error,subprocess.SubprocessError) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
