"""Pinned module inventory for existing SDK export fragments; no node restore.

The external manifest pin authenticates the export bytes relative to the
supplied pin, not the exporter, original consensus state or canonical AppHash.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import tempfile

import archive_network
import recovery_witness as w
from block_evidence import ROOT, require
from native_migration_inventory import unique

SCHEMA = "inpinity.sdk-recovery-manifest.v1"
MAX_MANIFEST = 65536


def pin(body):
    return hashlib.sha256(SCHEMA.encode() + b"\x00" + w.encode(body)).hexdigest()


def hash_ok(value):
    return type(value) is str and re.fullmatch(r"[a-f0-9]{64}", value) is not None


def build(raw, archive_pin, network, state_height, expected_modules):
    require(hash_ok(archive_pin), "invalid fragment manifest pin")
    require(type(state_height) is int and 1 <= state_height < 2**63-1, "invalid state height")
    require(type(expected_modules) is list and 1 <= len(expected_modules) <= 128
            and all(type(k) is str and re.fullmatch(r"[A-Za-z0-9_.-]{1,80}", k) for k in expected_modules)
            and len(set(expected_modules)) == len(expected_modules), "invalid expected module inventory")
    identity = w.identity(raw)
    require(identity["network"] == network and identity["initial_height"] == state_height+1,
            "export network or height mismatch")
    doc = json.loads(raw, object_pairs_hook=unique)
    state = doc["app_state"]
    require(type(state) is dict and set(state) == set(expected_modules)
            and "pyramid" in state, "SDK module coverage mismatch")
    modules = []
    for name in sorted(state):
        require(type(state[name]) in (dict, list), "invalid module state")
        encoded = w.encode(state[name])
        modules.append({"name": name, "canonical_bytes": len(encoded), "sha256": w.sha(encoded)})
    body = {"schema": SCHEMA, "network": network, "state_height": state_height,
            "export_initial_height": identity["initial_height"], "genesis_root": ROOT,
            "archive_manifest_sha256": archive_pin, "export_sha256": identity["export_sha256"],
            "export_bytes": len(raw), "app_state_sha256": w.sha(w.encode(state)),
            "modules": modules, "app_hash_verified": False, "state_replay_verified": False,
            "scope": "sdk_export_bytes_only"}
    require(len(w.encode(body)) <= MAX_MANIFEST, "module manifest too large")
    return body


def verify(raw, body, expected_pin):
    require(type(body) is dict and hash_ok(expected_pin) and pin(body) == expected_pin,
            "module manifest pin mismatch")
    require(body["schema"] == SCHEMA, "unsupported module manifest")
    actual = build(raw, body["archive_manifest_sha256"], body["network"], body["state_height"],
                   [v["name"] for v in body["modules"]])
    require(w.encode(actual) == w.encode(body), "module manifest recomputation mismatch")
    return actual


def publish(raw, destination):
    # Publish only a single fully verified export into a new pathname.
    # No replacement, extraction, node startup or write to a source replica.
    require(destination.parent.is_dir() and not destination.parent.is_symlink(),
            "destination parent required")
    with tempfile.TemporaryDirectory(prefix=".recovery-", dir=destination.parent) as folder:
        stage = Path(folder)/"export.json"
        with stage.open("xb") as out:
            os.fchmod(out.fileno(), 0o600)
            out.write(raw)
            out.flush()
            os.fsync(out.fileno())
        require(w.read(stage, w.LIMIT) == raw, "staged export differs")
        # Hard-link publication is atomic and refuses an existing pathname,
        # including a symlink. Both paths are on the same filesystem.
        os.link(stage, destination)


def recover(paths, body, expected_pin, destination):
    require(type(body) is dict and hash_ok(expected_pin) and pin(body) == expected_pin,
            "module manifest pin mismatch")
    require(not destination.exists() and not destination.is_symlink(), "destination already exists")
    require(all(not destination.resolve().is_relative_to(p.resolve()) for p in paths),
            "destination inside source replica")
    raw, fragments = archive_network.reconstruct(paths, body["archive_manifest_sha256"])
    verified = verify(raw, body, expected_pin)
    publish(raw, destination)
    return {"manifest_sha256": expected_pin, "module_count": len(verified["modules"]),
            "export_sha256": verified["export_sha256"], "fragments": fragments,
            "atomic_export_published": True, "app_hash_recovered": False,
            "node_started": False, "migration_authorized": False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    b = sub.add_parser("build")
    b.add_argument("--export", type=Path, required=True)
    b.add_argument("--archive-pin", required=True)
    b.add_argument("--network", required=True)
    b.add_argument("--state-height", type=int, required=True)
    b.add_argument("--module", action="append", required=True)
    b.add_argument("--manifest", type=Path, required=True)
    r = sub.add_parser("recover")
    r.add_argument("--manifest", type=Path, required=True)
    r.add_argument("--expect", required=True)
    r.add_argument("--replica", type=Path, action="append", required=True)
    r.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.action == "build":
        body = build(w.read(args.export, w.LIMIT), args.archive_pin, args.network,
                     args.state_height, args.module)
        with args.manifest.open("xb") as out:
            out.write(w.encode(body))
        result = {"manifest_sha256": pin(body), "app_hash_verified": False}
    else:
        body = json.loads(w.read(args.manifest, MAX_MANIFEST), object_pairs_hook=unique)
        result = recover(args.replica, body, args.expect, args.output)
    print(json.dumps(result, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
