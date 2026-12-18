"""Check the S09 snapshot before producing a separate numeric report."""
import argparse
import json
from pathlib import Path

from knowledge.alignment_numbers import BATCH, build, verify_batch
from learning_cycle import persist
from pyramid_language import commitment


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    args = parser.parse_args()
    path = Path(__file__).parent / "datasets" / "sense_groups.json"
    groups = json.loads(path.read_text(encoding="utf-8"))
    verify_batch(args.home / "sense-alignments", BATCH, groups)
    result = build(groups, BATCH)
    output = args.home / "alignment-numbers"
    matched = (output / (commitment(result) + ".json")).exists()
    sums = {}
    for w in result["words"]:
        sums.setdefault(w["group"], {})[w["language"]] = w["encoding"]["sum"]
    print(json.dumps({"sha256": persist(output, result), "matched_existing": matched,
                      "batch": BATCH, "sums": sums, "tests": result["family_size"],
                      "trials": result["trials"],
                      "with_hits": sum(r["hits"] > 0 for r in result["results"]),
                      "adjusted_at_or_below_005": sum(
                          20 * r["adjusted_numerator"] <= result["adjusted_denominator"]
                          for r in result["results"])}, indent=2))


if __name__ == "__main__":
    main()
