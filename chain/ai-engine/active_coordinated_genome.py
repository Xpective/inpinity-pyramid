"""Explicit coordinated capture of the four existing SQLite stores."""
import argparse
import json
from pathlib import Path
import sqlite3
import subprocess

from knowledge import coordinated_genome as g, unified_genome as unified


def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    a=sub.add_parser("capture")
    for kind in g.DATABASES:a.add_argument("--"+kind+"-db",required=True,type=Path)
    a.add_argument("--expect-lesson-head",required=True)
    a.add_argument("--expect-memory-checkpoint",required=True)
    a.add_argument("--recall-artifacts",required=True,type=Path)
    a.add_argument("--dictionary-sources",required=True,type=Path)
    a.add_argument("--model-report",required=True,type=Path,action="append")
    a.add_argument("--browser-export",type=Path)
    a.add_argument("--output",required=True,type=Path)
    for name in ("verify","restore"):
        a=sub.add_parser(name)
        a.add_argument("--root",required=True,type=Path)
        a.add_argument("--expect",required=True)
        a.add_argument("--expect-manifest",required=True)
        if name=="restore":a.add_argument("--destination",required=True,type=Path)
    args=p.parse_args()
    try:
        if args.action=="capture":
            result=g.capture(databases={k:getattr(args,k+"_db") for k in g.DATABASES},
                expected_lesson_head=args.expect_lesson_head,expected_memory_checkpoint=args.expect_memory_checkpoint,
                recall_artifacts=args.recall_artifacts,dictionary_sources=unified.read_small(args.dictionary_sources)[0],
                model_reports=args.model_report,browser_export=args.browser_export,destination=args.output)
        else:
            result=g.verify(args.root,args.expect,args.expect_manifest,getattr(args,"destination",None))
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,EOFError,sqlite3.Error,subprocess.SubprocessError) as exc:
        p.error(str(exc))


if __name__=="__main__":
    main()
