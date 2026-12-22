"""Produce real Python study archive vectors for the independent Go verifier."""
import argparse
from pathlib import Path
from knowledge import continuity as c, continuity_pages as p, celestial_lab, continuity_index as idx


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output",type=Path,required=True)
    args=parser.parse_args()
    root=args.output/"archive"
    raw=celestial_lab.CATALOG.read_bytes()
    catalogue=celestial_lab.catalogue_pin(raw)
    previous=None
    page_pin=""
    for ends,slots in [([100,200],1000000),([400],5256000000),([500],1000000)]:
        obj=c.build_content(raw,catalogue,c.FOCUS,slots,c.PATTERN)
        h=c.pin(c.CONTENT,obj)
        entries=[]
        for end in ends:
            previous=c.receipt("inpinity-cross-check","a"*64,str(end),h,previous)
            entries.append({"passport":previous,"content":obj})
        page_pin=p.append(root,entries,page_pin)["tail_page_sha256"]
    verified=p.verify(root,page_pin)
    (args.output/"expected.json").write_bytes(c.canonical(verified))
    path=args.output/"index.sqlite"
    manifest=idx.build(root,page_pin,path)
    proof=idx.prove(path,manifest["index_sha256"],"400")
    (args.output/"index_proof.json").write_bytes(c.canonical(proof))
    (args.output/"index_expected.json").write_bytes(c.canonical(idx.verify(proof,manifest["index_sha256"],"400")))


if __name__=="__main__":
    main()
