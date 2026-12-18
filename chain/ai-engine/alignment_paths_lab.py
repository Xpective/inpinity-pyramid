"""Verify the stored alignment batch and numeric V1 report before V2."""
import argparse
import json
from pathlib import Path

from knowledge.alignment_numbers import BATCH, read_artifact, verify_batch
from knowledge.alignment_paths import V1, build, summary
from learning_cycle import persist


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    home = parser.parse_args().home
    groups = json.loads((Path(__file__).parent / "datasets" / "sense_groups.json").read_text(
        encoding="utf-8"))
    verify_batch(home / "sense-alignments", BATCH, groups)
    base = read_artifact(home / "alignment-numbers", V1)
    report = build(base)
    output = home / "alignment-paths"
    result = summary(report)
    result["matched_existing"] = (output / (result["sha256"] + ".json")).exists()
    persist(output, report)
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
