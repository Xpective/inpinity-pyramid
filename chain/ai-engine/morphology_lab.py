"""Build a reproducible morphology artifact from an existing sense graph."""
import argparse
import json
from semantic_learning import load
from knowledge.morphology_graph import build, analyses
from learning_cycle import persist

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--graph", required=True)
    p.add_argument("--output", required=True)
    p.add_argument("--form")
    p.add_argument("--language")
    a = p.parse_args()
    if bool(a.form) != bool(a.language):
        p.error("--form and --language must be supplied together")
    report = build(load(a.graph))
    result = {"sha256": persist(a.output, report),
              "lemmas": len(report["lemmas"]), "forms": len(report["forms"]),
              "excluded": len(report["excluded"]), "surfaces": len(report["index"])}
    if a.form:
        result["analyses"] = analyses(report, a.form, a.language)
    print(json.dumps(result, ensure_ascii=False, indent=2))

if __name__ == "__main__":
    main()
