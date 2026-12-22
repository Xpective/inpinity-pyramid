"""Explicit one-shot 100-block study planning; no node calls or signing."""
import argparse
import json
from pathlib import Path
import sqlite3

from knowledge import continuity as c, continuity_scheduler as scheduler, celestial_lab


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--network",required=True)
    parser.add_argument("--genesis",required=True)
    parser.add_argument("--observed-tip",type=int,required=True)
    parser.add_argument("--archive",type=Path,required=True)
    parser.add_argument("--tail",required=True,help="independently retained page pin; empty for first capture")
    parser.add_argument("--keeper-window",type=int,required=True)
    parser.add_argument("--keeper-record",required=True,help="observed keeper head pin; empty for zero")
    sub=parser.add_subparsers(dest="action",required=True)
    sub.add_parser("plan")
    a=sub.add_parser("capture")
    a.add_argument("--expect-plan",required=True)
    a.add_argument("--catalogue-pin",required=True)
    a.add_argument("--slots",type=int,required=True)
    a=sub.add_parser("prepare")
    a.add_argument("--expect-plan",required=True)
    a.add_argument("--index",type=Path,required=True)
    a.add_argument("--index-pin",required=True)
    a.add_argument("--output",type=Path,required=True)
    args=parser.parse_args()
    kwargs=dict(network=args.network,genesis=args.genesis,observed_tip=args.observed_tip,
                archive_root=args.archive,tail=args.tail,keeper_window=args.keeper_window,
                keeper_record=args.keeper_record)
    try:
        if args.action=="plan":
            out=scheduler.plan(**kwargs)
        elif args.action=="capture":
            with celestial_lab.CATALOG.open("rb") as stream:
                raw=stream.read(65537)
            out=scheduler.capture(args.expect_plan,raw=raw,catalogue_pin=args.catalogue_pin,
                focus=c.FOCUS,slots=args.slots,pattern=c.PATTERN,**kwargs)
        else:
            out=scheduler.prepare(args.expect_plan,index_path=args.index,index_pin=args.index_pin,**kwargs)
            c.write_new(args.output,out)
        print(json.dumps(out,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,sqlite3.Error) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
