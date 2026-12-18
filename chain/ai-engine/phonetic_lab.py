"""Produce a content-addressed pronunciation artifact."""
import argparse
import json
from semantic_learning import load
from knowledge.phonetic_graph import build
from learning_cycle import persist

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--graph",required=True)
    p.add_argument("--output",required=True)
    a = p.parse_args()
    report = build(load(a.graph))
    print(json.dumps({"sha256":persist(a.output,report),
        "pronunciations":len(report["pronunciations"]),
        "other_sounds":len(report["other_sounds"]),
        "unique_ipa":len(report["index"]),
        "variants":[{"word":r["origin"]["word"],"ipa":r["ipa"],
                     "source_value":r["source_value"]}
                    for r in report["pronunciations"]]},ensure_ascii=False,indent=2))

if __name__ == "__main__":
    main()
