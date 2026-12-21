"""Offline recovery evidence for the disposable node drill. Never archive node homes."""
import base64
import gzip
import hashlib
import io
import json
import re
import tarfile

from block_evidence import ROOT, digest, hash32, number, require

CHUNK = 256 * 1024
LIMIT = 32 * 1024 * 1024


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def network(value):
    require(type(value) is str and re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9._-]{0,49}", value),
            "Invalid network")
    return value


def checkpoint(chain, row, following):
    """Observation at H with the resulting application commitment from H+1."""
    h = number(row["height"])
    require(h > 0 and number(following["height"]) == h + 1 and
            following["previous_block_hash"] == row["block_hash"], "Checkpoint link mismatch")
    return {"network": network(chain), "height": h, "root": ROOT,
            "block": hash32(row["block_hash"]), "app_hash": hash32(following["prior_app_hash"])}


def agreement(observations):
    require(2 <= len(observations) <= 32, "Need distinct witnesses")
    seen = set()
    reference = observations[0][1]
    for name, point in observations:
        require(network(name) not in seen, "Duplicate witness")
        seen.add(name)
        require(set(point) == {"network", "height", "root", "block", "app_hash"} and
                type(point["height"]) is int and point["height"] > 0, "Invalid checkpoint")
        network(point["network"])
        for field in ("root", "block", "app_hash"):
            require(hash32(point[field]) == point[field], "Noncanonical hash")
        changed = sorted(k for k in reference if point[k] != reference[k])
        require(not changed, f"Checkpoint divergence at {reference['height']} for {name}: {changed}")
    require(reference["root"] == ROOT, "Wrong Genesis root")
    return {"witnesses": sorted(seen), "checkpoint": reference, "sha256": digest(reference)}


def label(chain, included, confirmations=0, beacon_verified=False):
    """Classify supplied observations only. No RPC, light client or finality proof."""
    require(chain in ("bitcoin", "ethereum") and type(included) is bool and
            type(beacon_verified) is bool and type(confirmations) is int and confirmations >= 0,
            "Invalid witness observation")
    require((chain == "bitcoin" and not beacon_verified) or
            (chain == "ethereum" and confirmations == 0), "Wrong network evidence")
    if not included:
        require(not confirmations and not beacon_verified, "Missing inclusion")
        return "submitted"
    if chain == "bitcoin":
        return "confirmed" if confirmations >= 6 else "included"
    return "finalized" if beacon_verified else "included"


def identity(raw):
    require(0 < len(raw) <= LIMIT, "Export size outside drill limits")
    doc = json.loads(raw)
    p = doc["app_state"]["pyramid"]
    root = base64.b64decode(p["genesis_slot_root"], validate=True).hex()
    require(root == ROOT and number(p["genesis_slot_count"]) == 1_000_000, "Wrong Pyramid identity")
    height = number(doc["initial_height"])
    require(height > 1, "Invalid export height")
    return {"network": network(doc["chain_id"]), "initial_height": height,
            "genesis_root": root, "export_sha256": sha(raw), "size": len(raw)}


def package(raw, origin):
    # Fixed entries, mode and timestamp. Never extract paths from incoming data.
    stream = io.BytesIO()
    with tarfile.open(fileobj=stream, mode="w", format=tarfile.USTAR_FORMAT) as tar:
        for name, data in (("manifest.json", encode(origin)), ("export.json", raw)):
            member = tarfile.TarInfo(name)
            member.size = len(data)
            member.mode = 0o600
            tar.addfile(member, io.BytesIO(data))
    return gzip.compress(stream.getvalue(), compresslevel=6, mtime=0)


def encode(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()


def archive(raw, path):
    origin = identity(raw)
    data = package(raw, origin)
    path.mkdir(mode=0o700)
    chunks = []
    for offset in range(0, len(data), CHUNK):
        piece = data[offset:offset+CHUNK]
        name = f"{len(chunks):04d}.part"
        (path / name).write_bytes(piece)
        chunks.append({"bytes": len(piece), "sha256": sha(piece)})
    manifest = {"schema": "inpinity.recovery.v1", "origin": origin, "chunks": chunks,
                "archive_sha256": sha(data)}
    (path / "manifest.json").write_bytes(encode(manifest))
    return digest(manifest)


def read(path, size):
    require(not path.is_symlink() and path.is_file() and path.stat().st_size <= size,
            "Invalid archive file")
    with path.open("rb") as stream:
        raw = stream.read(size + 1)
    require(len(raw) <= size, "Archive file too large")
    return raw


def recover(path, trusted):
    require(path.is_dir() and not path.is_symlink(), "Invalid archive directory")
    raw = read(path / "manifest.json", 65536)
    require(sha(raw) == trusted, "Manifest commitment mismatch")
    m = json.loads(raw)
    parts = m["chunks"]
    require(m["schema"] == "inpinity.recovery.v1" and 1 <= len(parts) <= LIMIT//CHUNK+1,
            "Invalid archive format")
    names = [f"{i:04d}.part" for i in range(len(parts))]
    require({p.name for p in path.iterdir()} == set(names + ["manifest.json"]), "Archive inventory mismatch")
    data = bytearray()
    for i, (name, spec) in enumerate(zip(names, parts)):
        piece = read(path / name, CHUNK)
        require(len(piece) == spec["bytes"] and (len(piece) == CHUNK or i == len(parts)-1)
                and sha(piece) == spec["sha256"], f"Damaged chunk {i}")
        data.extend(piece)
    require(sha(data) == m["archive_sha256"], "Archive digest mismatch")
    with gzip.GzipFile(fileobj=io.BytesIO(data)) as gz:
        content = gz.read(LIMIT + 32769)
    require(len(content) <= LIMIT + 32768, "Expanded archive too large")
    # Read only fixed regular entries in memory, never unpack to a filesystem.
    with tarfile.open(fileobj=io.BytesIO(content), mode="r:") as tar:
        result = []
        for name, bound in (("manifest.json", 4096), ("export.json", LIMIT)):
            member = tar.next()
            require(member and member.name == name and member.isfile() and
                    0 < member.size <= bound, "Unexpected archive entry")
            result.append(tar.extractfile(member).read(bound+1))
        require(tar.next() is None, "Extra archive entry")
    meta, export = result
    require(meta == encode(m["origin"]) == encode(identity(export)), "Export identity mismatch")
    return export


def availability(paths, trusted):
    require(2 <= len(paths) <= 8 and len({p.resolve() for p in paths}) == len(paths),
            "Expected separate archive paths")
    flags, selected = [], None
    for path in paths:
        try:
            data = recover(path, trusted)
        except (ValueError, OSError, EOFError, tarfile.TarError):
            flags.append(False)
        else:
            flags.append(True)
            if selected is None:
                selected = data
    require(selected is not None, "All archive paths failed")
    return selected, flags


def successor(raw, old, new, trusted):
    """Reconstruct and bind the exact pre-rename export to its proposed successor."""
    origin = identity(raw)
    require(origin["network"] == network(old) and old != network(new), "Invalid chain succession")
    require(origin["export_sha256"] == trusted, "Unexpected origin export")
    doc = json.loads(raw)
    doc["chain_id"] = new
    return doc, {"parent": origin, "successor": new, "genesis_sha256": digest(doc)}


def restore_schedule(tip, last_verified=0):
    """Report missed 10k boundaries without triggering any operation on a node."""
    tip, last_verified = number(tip), number(last_verified)
    require(last_verified <= tip < 2**63, "Invalid restore heights")
    interval = 10000
    due_count = tip // interval - last_verified // interval
    return dict(due_count=due_count, next_height=str((last_verified // interval + 1)*interval),
                latest_boundary=str(tip // interval * interval))
