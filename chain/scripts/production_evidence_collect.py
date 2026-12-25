"""Collect limited, source-bound evidence references from the current CI run."""
import hashlib
import json
import re
import sys
from pathlib import Path

from mainnet_readiness import digest, require

def collect(revision, run_id, attempt, root):
    require(re.fullmatch(r"[a-f0-9]{40}", revision) is not None, "revision")
    require(all(re.fullmatch(r"[1-9][0-9]*", x) for x in (run_id, attempt)), "run identity")
    rows = []
    def add(gate, kind, name, check, result="pass"):
        path = root / name
        raw = path.read_bytes()
        require(0 < len(raw) <= 16 * 1024 * 1024, "artifact size")
        obj = json.loads(raw)
        require(check(obj), "invalid artifact: " + name)
        rows.append({"gate_id": gate, "kind": kind, "artifact_sha256": hashlib.sha256(raw).hexdigest(),
                     "reference": f"go-ci/{run_id}/attempt/{attempt}/{name}", "result": result})
    add("H2.1", "capability", "native-capabilities.json",
        lambda r: r["status"] == "TYPED_SELECTOR_REVIEW_ONLY" and r["production_authorized"] is False
        and bool(re.fullmatch(r"[a-f0-9]{64}", r["capability_sha256"])) and bool(r["sites"]))
    add("F4.1", "state-proof", "native-range-history/summary.json",
        lambda r: r["MembershipsVerified"] and len(r["Slots"]) == 4 and r["AppHashAuthenticatedByVerifier"] is False)
    add("H9.1", "migration", "native-upgrade-review.json",
        lambda r: r["schema"] == "inpinity.regular-native-upgrade-review.v1" and r["actual_cometbft"] is True
        and r["production_authorized"] is False and len(r["reports"]) == 3)
    # This workflow is still running. Never manufacture a completed CI result.
    metadata = {"revision": revision, "run_id": run_id, "attempt": attempt, "status": "in_progress"}
    (root / "production-ci-observation.json").write_text(json.dumps(metadata, sort_keys=True))
    add("H9.1", "ci", "production-ci-observation.json", lambda r: r == metadata, "pending")
    return {"revision": revision, "entries": rows}

if __name__ == "__main__":
    revision, run_id, attempt, directory = sys.argv[1:]
    root = Path(directory)
    manifest = collect(revision, run_id, attempt, root)
    (root / "production-evidence-manifest.json").write_text(json.dumps(manifest, sort_keys=True))
    (root / "production-evidence-manifest.sha256").write_text(digest(manifest) + "\n")
