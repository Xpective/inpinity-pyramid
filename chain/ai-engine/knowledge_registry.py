"""Register or audit the Mac's frozen V3 snapshot without changing chain state."""
import argparse
import json
from pathlib import Path

from knowledge import commitment_registry as registry
from knowledge_genome_v3 import SNAPSHOT

TRUSTED_GENOME = "fbcf6827bb06628e6b18cc460e659720df5d3f516c809a11ca780af988457707"


def run(home, register=False):
    pins = json.loads(SNAPSHOT.read_text(encoding="utf-8"))
    snapshot = registry.check_snapshot(home, pins)
    if snapshot["genome_sha256"] != TRUSTED_GENOME:
        raise ValueError("unreviewed genome")
    return registry.publish(home / "knowledge-registry", [snapshot], register=register)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--home", type=Path, default=Path.home() / ".inpinity-ai")
    parser.add_argument("--register", action="store_true", help="append the reviewed snapshot if absent")
    args = parser.parse_args()
    print(json.dumps(run(args.home, args.register), indent=2))
