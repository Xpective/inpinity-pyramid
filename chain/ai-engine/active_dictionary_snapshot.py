"""Recover the existing dictionary registry using retained original JSONL sources."""
import argparse
import json
from pathlib import Path
import sqlite3

from knowledge import dictionary_snapshot as d, active_snapshot as local


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest="action",required=True)
    a=sub.add_parser("inventory")
    a.add_argument("--db",required=True,type=Path)
    a=sub.add_parser("capture")
    a.add_argument("--db",required=True,type=Path)
    a.add_argument("--sources",required=True,type=Path,help="local JSON object mapping source IDs to original files")
    a.add_argument("--output",required=True,type=Path)
    for name in ("verify","restore"):
        a=sub.add_parser(name)
        a.add_argument("--package",required=True,type=Path)
        a.add_argument("--expect",required=True)
        if name=="restore":
            a.add_argument("--destination",required=True,type=Path)
    args=parser.parse_args()
    try:
        if args.action=="inventory":
            state,sources=d.database_state(args.db)
            result={"state":state,"sources":sources}
        elif args.action=="capture":
            with args.sources.open("rb") as stream:
                raw=stream.read(d.MAX_MANIFEST+1)
            if len(raw)>d.MAX_MANIFEST:raise ValueError("mapping budget")
            result=d.capture(args.db,json.loads(raw,object_pairs_hook=local.unique),args.output)
        else:
            result=d.verify(args.package,args.expect,getattr(args,"destination",None))
        print(json.dumps(result,ensure_ascii=False,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
