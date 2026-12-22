"""Private knowledge-memory snapshot, verification and isolated restoration."""
import argparse
import json
from pathlib import Path
import sqlite3

from knowledge import active_snapshot as local, memory_snapshot as memory


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--expect-checkpoint",required=True)
    sub=p.add_subparsers(dest="action",required=True)
    a=sub.add_parser("capture")
    a.add_argument("--db",required=True,type=Path)
    a.add_argument("--artifacts",required=True,type=Path)
    a.add_argument("--output",required=True,type=Path)
    for name in ("verify","restore"):
        a=sub.add_parser(name)
        a.add_argument("--file",required=True,type=Path)
        a.add_argument("--expect",required=True)
        if name=="restore":
            a.add_argument("--destination",required=True,type=Path)
    args=p.parse_args()
    try:
        if args.action=="capture":
            s=memory.capture(args.db,args.artifacts,args.expect_checkpoint)
            local.write_new(args.output,s)
            result=memory.review(s)
        else:
            s=local.read(args.file)
            result=(memory.restore(s,args.expect,args.expect_checkpoint,args.destination)
                    if args.action=="restore" else memory.review(memory.verify(s,args.expect,args.expect_checkpoint)))
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,sqlite3.Error) as exc:
        p.error(str(exc))


if __name__=="__main__":
    main()
