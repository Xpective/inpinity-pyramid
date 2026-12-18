"""Bounded reproducible row experiment."""
import argparse
import json
from pyramid_language import load_genesis, row_pair, partitions, hybrids, numeral, commitment, shuffled_control

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--row", type=int, default=2)
    parser.add_argument("--limit", type=int, default=8)
    parser.add_argument("--seed", type=int, default=1)
    args = parser.parse_args()
    if not 1 <= args.limit <= 100:
        parser.error("limit must be 1..100")
    pi, phi = row_pair(*load_genesis(), args.row)
    report = {"schema":1,"row":args.row,"limit":args.limit,"seed":args.seed,"pi":pi,"phi":phi,"partition_count_per_source":str(2**(len(pi)-1)),"samples":{}}
    for name, seq in (("pi",pi),("phi",phi),("pi_reverse",pi[::-1]),("phi_reverse",phi[::-1]),("control",shuffled_control(pi,args.seed))):
        report["samples"][name] = [{"groups":p,"he":[numeral(g,"he") for g in p],"gr":[numeral(g,"gr") for g in p]} for p in partitions(seq,args.limit)]
    report["hybrids"] = list(hybrids(pi,phi,args.limit))
    print(json.dumps({"report":report,"sha256":commitment(report)},ensure_ascii=False,indent=2))

if __name__ == "__main__":
    main()
