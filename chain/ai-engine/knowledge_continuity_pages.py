"""Local paged research history. Retain the returned page pin separately."""
import argparse
import json
from pathlib import Path

from knowledge import continuity as c, continuity_pages as pages, celestial_lab


def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    a=sub.add_parser("import-v1")
    a.add_argument("--root",type=Path,required=True)
    a.add_argument("--history",type=Path,required=True)
    a.add_argument("--expect",required=True)
    for name in ("verify","lookup","append-demo"):
        a=sub.add_parser(name)
        a.add_argument("--root",type=Path,required=True)
        a.add_argument("--expect",required=True)
        a.add_argument("--scan-limit",type=int,default=pages.DEFAULT_SCAN)
        if name=="lookup":
            a.add_argument("--window-end",required=True)
        if name=="append-demo":
            a.add_argument("--chain-id",required=True)
            a.add_argument("--genesis-root",required=True)
            a.add_argument("--window-end",action="append",required=True)
            a.add_argument("--catalogue-pin",required=True)
            a.add_argument("--slots",type=int,default=1000000)
    args=p.parse_args()
    try:
        if args.action=="import-v1":
            out=pages.import_v1(args.root,c.read_history(args.history),args.expect)
        elif args.action=="append-demo":
            if not 1<=len(args.window_end)<=pages.MAX_ROWS:
                raise ValueError("page row budget")
            previous=pages.verify(args.root,args.expect,scan_limit=args.scan_limit)["tip"] if args.expect else None
            with celestial_lab.CATALOG.open("rb") as stream:
                raw=stream.read(65537)
            content=c.build_content(raw,args.catalogue_pin,c.FOCUS,args.slots,c.PATTERN)
            h=c.pin(c.CONTENT,content)
            entries=[]
            for end in args.window_end:
                previous=c.receipt(args.chain_id,args.genesis_root,end,h,previous)
                entries.append({"passport":previous,"content":content})
            out=pages.append(args.root,entries,args.expect,scan_limit=args.scan_limit)
        else:
            out=pages.verify(args.root,args.expect,window=getattr(args,"window_end",None),scan_limit=args.scan_limit)
        print(json.dumps(out,indent=2,sort_keys=True))
    except (ValueError,KeyError,TypeError,OSError) as exc:
        p.error(str(exc))


if __name__=="__main__":
    main()
