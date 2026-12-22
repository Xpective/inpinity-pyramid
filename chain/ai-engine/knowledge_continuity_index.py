"""Build a derived local knowledge index and verify historical membership."""
import argparse
import json
from pathlib import Path
import sqlite3
from knowledge import continuity_index as idx


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest="action",required=True)
    a=sub.add_parser("build")
    a.add_argument("--root",type=Path,required=True)
    a.add_argument("--tail",required=True)
    a.add_argument("--output",type=Path,required=True)
    a.add_argument("--scan-limit",type=int,default=4096)
    for name in ("prove","verify"):
        a=sub.add_parser(name)
        a.add_argument("--expect",required=True)
        a.add_argument("--window-end",required=True)
        a.add_argument("--file",type=Path,required=True)
    args=parser.parse_args()
    try:
        if args.action=="build":
            result=idx.build(args.root,args.tail,args.output,scan_limit=args.scan_limit)
        elif args.action=="prove":
            result=idx.prove(args.file,args.expect,args.window_end)
        else:
            with args.file.open("rb") as stream:
                raw=stream.read(65537)
            if len(raw)>65536:
                raise ValueError("proof file budget")
            result=idx.verify(json.loads(raw),args.expect,args.window_end)
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,KeyError,TypeError,OSError,sqlite3.Error) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
