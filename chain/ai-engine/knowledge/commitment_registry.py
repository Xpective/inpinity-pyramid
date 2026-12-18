"""Local, append-only receipts for an ordered sequence of reviewed snapshots."""
import hashlib
import json
import os
import tempfile

from knowledge import genome_v3 as v3
from pyramid_language import commitment


def receipt(genome):
    bundle = v3.bundle(genome)
    return {"genome_sha256": commitment(genome), "proofs_sha256": commitment(bundle),
            "root": genome["merkle"]["root"], "count": genome["merkle"]["count"],
            "algorithm": genome["algorithm"], "genome_schema": genome["schema"]}


def history(snapshots):
    previous = None
    seen = set()
    for version, snapshot in enumerate(snapshots, 1):
        if snapshot["genome_sha256"] in seen:
            raise ValueError("duplicate genome")
        seen.add(snapshot["genome_sha256"])
        record = dict(snapshot, kind="inpinity-knowledge-receipt-v1",
                      version=version, previous_sha256=previous)
        raw = (json.dumps(record, sort_keys=True, separators=(",", ":")) + "\n").encode("ascii")
        previous = hashlib.sha256(raw).hexdigest()
        yield version, raw, previous


def publish(directory, snapshots, *, register=False):
    """Only the final reviewed version can be appended. Replay all predecessors."""
    entries = list(history(snapshots))
    if not entries:
        raise ValueError("empty catalogue")
    if register:
        directory.mkdir(parents=True, exist_ok=True)
    names = {f"{i:08d}.json" for i, _, _ in entries}
    if any(p.name not in names for p in directory.glob("*.json")):
        raise ValueError("unexpected registry version")
    for version, raw, digest in entries:
        path = directory / f"{version:08d}.json"
        existing = True
        if register and version == len(entries) and not path.exists():
            # Link a complete file exclusively. A concurrent winner is checked below.
            with tempfile.NamedTemporaryFile(dir=directory) as tmp:
                tmp.write(raw)
                tmp.flush()
                os.fsync(tmp.fileno())
                try:
                    os.link(tmp.name, path)
                    existing = False
                except FileExistsError:
                    pass
        if path.is_symlink() or not path.is_file():
            raise ValueError(f"missing or invalid receipt {version}")
        with path.open("rb") as stream:
            if stream.read(len(raw)+1) != raw:
                raise ValueError(f"receipt mismatch at version {version}")
    return {"version": version, "receipt_sha256": digest, "matched_existing": existing,
            "verified_proofs": snapshots[-1]["count"], "root": snapshots[-1]["root"]}


def check_snapshot(home, pins):
    genome = v3.assemble(home, pins)
    directory = home / "genomes-v3"
    for folder, obj in ((directory, genome), (directory / "proofs", v3.bundle(genome))):
        path = folder / (commitment(obj) + ".json")
        expected = (json.dumps(obj, sort_keys=True, ensure_ascii=False, indent=2,
                               allow_nan=False) + "\n").encode("utf-8")
        with path.open("rb") as stream:
            if stream.read(len(expected)+1) != expected:
                raise ValueError(f"unexpected saved artifact {path.name}")
    return receipt(genome)
