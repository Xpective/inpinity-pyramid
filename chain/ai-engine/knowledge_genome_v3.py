"""Build the verified V3 snapshot or check one proof against repository pins."""
import argparse
import json
from pathlib import Path

from knowledge import genome_v3 as v3
from knowledge.alignment_numbers import read_artifact
from learning_cycle import persist
from pyramid_language import commitment

SNAPSHOT = Path(__file__).parent / "datasets" / "genome_v3_snapshot.json"


def run(home, pins):
    genome = v3.assemble(home, pins)
    proofs = v3.bundle(genome)
    output = home / "genomes-v3"
    existing = (output / (commitment(genome)+".json")).exists()
    digest = persist(output, genome)
    proof_id = persist(output / "proofs", proofs)
    return {"genome_sha256": digest, "merkle": genome["merkle"], "proofs_sha256": proof_id,
            "verified_proofs": len(proofs["proofs"]), "matched_existing": existing}


def check(home, pins, key):
    trusted = v3.manifest(pins)
    directory = home / "genomes-v3"
    saved = read_artifact(directory, commitment(trusted))
    proofs = read_artifact(directory / "proofs", commitment(v3.bundle(trusted)))
    proof = proofs["proofs"][key]
    if saved != trusted or not v3.verify(proof, trusted, key):
        raise ValueError("proof mismatch")
    return {"key": key, "artifact_sha256": pins[key], "root": proof["root"],
            "index": proof["index"], "count": proof["count"], "verified": True}


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    parser.add_argument("--verify", choices=sorted(v3.DIRS))
    args = parser.parse_args()
    pins = json.loads(SNAPSHOT.read_text(encoding="utf-8"))
    report = check(args.home, pins, args.verify) if args.verify else run(args.home, pins)
    print(json.dumps(report, indent=2))
