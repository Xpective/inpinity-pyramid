"""Explicit local Genome V3 recovery; never publish the archive publicly."""
import argparse
import json
from pathlib import Path

from knowledge import genome_recovery as r, continuity as c
from knowledge_genome_v3 import SNAPSHOT
from knowledge_registry import TRUSTED_GENOME


def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    a=sub.add_parser("capture")
    a.add_argument("--home",type=Path,required=True)
    a.add_argument("--output",type=Path,required=True)
    for name in ("verify","restore","bind-study"):
        v=sub.add_parser(name)
        v.add_argument("archive",type=Path)
        v.add_argument("--expect",required=True)
        if name=="restore":
            v.add_argument("--destination",type=Path,required=True)
        if name=="bind-study":
            v.add_argument("--study",type=Path,required=True)
            v.add_argument("--study-pin",required=True)
    args=p.parse_args()
    try:
        if args.action=="capture":
            archive=r.capture(args.home,r.read_json(SNAPSHOT),TRUSTED_GENOME)
            r.verify(archive,archive["recovery_sha256"],TRUSTED_GENOME)
            # Existing exclusive writer's 8 MiB limit is deliberately not reused.
            import os,tempfile
            raw=c.canonical(archive)
            with tempfile.NamedTemporaryFile(dir=args.output.parent) as tmp:
                tmp.write(raw)
                tmp.flush()
                os.fsync(tmp.fileno())
                os.link(tmp.name,args.output)
            result={"recovery_sha256":archive["recovery_sha256"],
                    "genome_sha256":TRUSTED_GENOME,"artifacts":len(archive["artifacts"]),
                    "active_knowledge":False}
        else:
            archive=r.read_json(args.archive,r.MAX_ARCHIVE)
            if args.action=="restore":
                result=r.restore(archive,args.expect,TRUSTED_GENOME,args.destination)
            elif args.action=="bind-study":
                result=r.bind_study(c.read_history(args.study),args.study_pin,
                                    archive,args.expect,TRUSTED_GENOME)
            else:
                verified=r.verify(archive,args.expect,TRUSTED_GENOME)
                result={"recovery_sha256":args.expect,"genome_sha256":TRUSTED_GENOME,
                        "verified_artifacts":len(verified["artifacts"]),
                        "verified_proofs":len(verified["proofs"]["proofs"]),
                        "active_knowledge":False}
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,KeyError,TypeError,OSError) as exc:
        p.error(str(exc))


if __name__=="__main__":
    main()
