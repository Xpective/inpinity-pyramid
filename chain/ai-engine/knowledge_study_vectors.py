"""Produce real Python study archive vectors for the independent Go verifier."""
import argparse
from pathlib import Path
from knowledge import continuity as c, continuity_pages as p, celestial_lab, continuity_index as idx


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output",type=Path,required=True)
    parser.add_argument("--network",default="inpinity-cross-check")
    parser.add_argument("--genesis",default="a"*64)
    parser.add_argument("--anchor-only",action="store_true")
    args=parser.parse_args()
    root=args.output/"archive"
    raw=celestial_lab.CATALOG.read_bytes()
    catalogue=celestial_lab.catalogue_pin(raw)
    previous=None
    page_pin=""
    schedule=[([100],1000000)] if args.anchor_only else [([100,200],1000000),([400],5256000000),([500],1000000)]
    window="100" if args.anchor_only else "400"
    for ends,slots in schedule:
        obj=c.build_content(raw,catalogue,c.FOCUS,slots,c.PATTERN)
        h=c.pin(c.CONTENT,obj)
        entries=[]
        for end in ends:
            previous=c.receipt(args.network,args.genesis,str(end),h,previous)
            entries.append({"passport":previous,"content":obj})
        page_pin=p.append(root,entries,page_pin)["tail_page_sha256"]
    verified=p.verify(root,page_pin)
    (args.output/"expected.json").write_bytes(c.canonical(verified))
    path=args.output/"index.sqlite"
    manifest=idx.build(root,page_pin,path)
    proof=idx.prove(path,manifest["index_sha256"],window)
    (args.output/"index_proof.json").write_bytes(c.canonical(proof))
    (args.output/"index_expected.json").write_bytes(c.canonical(idx.verify(proof,manifest["index_sha256"],window)))


if __name__=="__main__":
    main()
