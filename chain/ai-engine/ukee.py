"""UKEE V1: reproducible discovery reports; no autonomous truth approval."""
import argparse
import json
from knowledge_search import encode_word, search
from knowledge_memory import Memory
from pyramid_language import load_genesis, commitment

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--word", default="λόγος")
    parser.add_argument("--script", choices=["he","gr"], default="gr")
    parser.add_argument("--rows", type=int, default=100)
    parser.add_argument("--mode", choices=["row","stream","vertical","left","right"], default="row")
    parser.add_argument("--limit", type=int, default=5)
    parser.add_argument("--memory", help="optional local SQLite database")
    args = parser.parse_args()
    word = encode_word(args.word, args.script)
    pi, phi = load_genesis()
    report = {"schema": 1, "encoding": word, "rows": args.rows,
              "mode": args.mode, "limit_per_search": args.limit, "matches": {}}
    for kind, target in (("sum", str(word["sum"])), ("letters", word["digits"])):
        for source in ("pi","phi","hybrid"):
            for reverse in (False, True):
                key = f"{kind}:{source}:{reverse}"
                report["matches"][key] = list(search(pi, phi, target, args.rows, args.mode, source, reverse, args.limit))
    report["interpretation"] = "numeric matches only; not evidence of semantic or historical relationships"
    digest = commitment(report)
    output = {"report": report, "sha256": digest}
    if args.memory:
        memory = Memory(args.memory)
        try:
            output["record"] = memory.append(report, "genesis digit search v1")
            output["checkpoint"] = memory.checkpoint()
        finally:
            memory.close()
    print(json.dumps(output, ensure_ascii=False, indent=2))

if __name__ == "__main__":
    main()
