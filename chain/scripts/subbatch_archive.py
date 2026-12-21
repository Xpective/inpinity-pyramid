"""Offline drill archive. The caller must independently retain the archive digest."""
import argparse
import base64
import os
from pathlib import Path
import tempfile
from hashlib import sha256
import json
import sqlite3
import stat

from block_evidence import digest, hash32, number, require
from subbatch_study import Context, build, occupancy, verify


def sha(raw):
    return sha256(raw).digest()


def data_hash(txs):
    """CometBFT simple Merkle tree over SHA-256 transaction IDs."""
    nodes = [sha(b"\x00" + sha(tx)) for tx in txs]
    while len(nodes) > 1:
        nodes = [sha(b"\x01" + nodes[i] + nodes[i+1]) if i+1 < len(nodes) else nodes[i]
                 for i in range(0, len(nodes), 2)]
    return nodes[0] if nodes else sha(b"")


def capture(rpc, network, fingerprint, records):
    blocks = []
    for row in records:
        height = row["height"]
        response = rpc("block", height=height)
        block = response["block"]
        header = block["header"]
        require(hash32(response["block_id"]["hash"]) == row["block_hash"] and
                header["chain_id"] == network and number(header["height"]) == height and
                hash32(header["app_hash"]) == row["prior_app_hash"], "Archive header mismatch")
        encoded = block["data"]["txs"]
        if encoded is None:
            encoded = []
        require(type(encoded) is list, "Invalid transactions")
        occupancy(len(encoded), 16)
        codes = []
        if encoded:
            result = rpc("block_results", height=height)
            require(number(result["height"]) == height and
                    len(result["txs_results"]) == len(encoded), "Missing execution results")
            codes = [number(tx.get("code", 0)) for tx in result["txs_results"]]
        blocks.append(dict(height=height, block=row["block_hash"], prior_app=row["prior_app_hash"],
                           data_hash=hash32(header["data_hash"]), txs=encoded, codes=codes))
    return dict(schema="inpinity.isbp.archive.v0", network=network, fingerprint=fingerprint,
                blocks=blocks)


def audit_replicas(paths, pin):
    """Check all supplied local replicas and rebuild unique files in scratch space."""
    require(1 <= len(paths) <= 16 and hash32(pin) == pin, "Invalid replica audit")
    files, devices, rows = set(), set(), []
    baseline = None
    with tempfile.TemporaryDirectory() as folder:
        for i, path in enumerate(paths):
            row = dict(source=i, status="unavailable")
            rows.append(row)
            try:
                if not path.is_file():
                    continue
                with path.open("rb") as stream:
                    info = os.fstat(stream.fileno())
                    if not stat.S_ISREG(info.st_mode):
                        continue
                    identity = (info.st_dev, info.st_ino)
                    if identity in files:
                        row["status"] = "alias"
                        continue
                    raw = stream.read(64 * 1024**2 + 1)
            except OSError:
                continue
            if len(raw) > 64 * 1024**2 or sha(raw).hex() != pin:
                row["status"] = "mismatch"
                continue
            index = publish(raw, Path(folder)/f"{i}.sqlite")
            if baseline is None:
                baseline = index
            require(index == baseline, "Replica index mismatch")
            files.add(identity)
            devices.add(info.st_dev)
            row["status"] = "rebuilt"
    return dict(sources=rows, unique_files=len(files), filesystems=len(devices),
                index_sha256=baseline["index_sha256"] if baseline else None)


def recover(paths, pin, database):
    """Select the first available pinned replica. Never retry a database failure."""
    for position, path in enumerate(paths):
        try:
            raw = pinned_bytes(path, pin)
        except (OSError, ValueError):
            continue
        return position, publish(raw, database)
    raise ValueError("No matching archive")


def rebuild(archive, pin, database):
    return publish(pinned_bytes(archive, pin), database)


def pinned_bytes(archive, pin):
    """Create a fresh derived index. Never remove an existing index or archive."""
    with archive.open("rb") as source:
        raw = source.read(64 * 1024**2 + 1)
    require(len(raw) <= 64 * 1024**2, "Drill archive too large")
    require(sha(raw).hex() == pin, "Archive digest mismatch")
    return raw


def publish(raw, database):
    doc = json.loads(raw)
    require(doc["schema"] == "inpinity.isbp.archive.v0" and 1 <= len(doc["blocks"]) <= 1000,
            "Unsupported archive")
    with tempfile.TemporaryDirectory(dir=database.parent) as tmp:
        staged = Path(tmp).resolve()/"index.sqlite"
        result = write_index(doc, staged)
        # Publish only a complete index and refuse existing destinations.
        os.link(staged, database)
        return result


def write_index(doc, database):
    roots, receipts = [], []
    db = sqlite3.connect(database)
    try:
        db.execute("BEGIN")
        db.execute("CREATE TABLE blocks(height INTEGER PRIMARY KEY, block_id TEXT, prior_app TEXT, root BLOB)")
        db.execute("CREATE TABLE batches(height INTEGER, idx INTEGER, leaf BLOB, PRIMARY KEY(height,idx))")
        db.execute("CREATE TABLE tx(height INTEGER, idx INTEGER, txid TEXT, code INTEGER, PRIMARY KEY(height,idx))")
        for entry in doc["blocks"]:
            height = entry["height"]
            require(height == doc["blocks"][0]["height"] + len(roots), "Archive height gap")
            ctx = Context(doc["network"], doc["fingerprint"], height, entry["block"])
            occupancy(len(entry["txs"]), ctx.group)
            txs = [base64.b64decode(v, validate=True) for v in entry["txs"]]
            require(data_hash(txs).hex() == entry["data_hash"], "CometBFT DataHash mismatch")
            require(len(entry["codes"]) == len(txs), "Result count mismatch")
            root, leaves, _ = build(ctx, txs)
            roots.append(root)
            db.execute("INSERT INTO blocks VALUES(?,?,?,?)",
                       (height, ctx.block_id, hash32(entry["prior_app"]), root))
            db.executemany("INSERT INTO batches VALUES(?,?,?)",
                           ((height, i, leaf) for i, leaf in enumerate(leaves)))
            for i, tx in enumerate(txs):
                code = number(entry["codes"][i])
                require(code < 2**32, "Invalid result code")
                txid = sha(tx).hex()
                db.execute("INSERT INTO tx VALUES(?,?,?,?)", (height, i, txid, code))
                receipts.append(dict(height=height, index=i, txid=txid, code=code))
            if txs:
                # A bounded sample per block avoids quadratic proof generation.
                for i in sorted({0, len(txs)-1}):
                    verify(ctx, len(txs), i, txs[i], build(ctx, txs, i)[2], root)
        db.commit()
    finally:
        db.close()
    with sqlite3.connect(database.as_uri()+"?mode=ro", uri=True) as reader:
        tables = {name: list(reader.execute("SELECT * FROM "+name+" ORDER BY "+order))
                  for name, order in (("blocks","height"), ("batches","height,idx"), ("tx","height,idx"))}
    reader.close()
    for name in ("blocks","batches"):
        tables[name] = [[*r[:-1], r[-1].hex()] for r in tables[name]]
    return dict(index_sha256=digest(tables), roots_sha256=sha(b"".join(roots)).hex(),
                blocks=len(roots), occupied=len(tables["batches"]), transactions=receipts)


def serialize(doc):
    return json.dumps(doc, sort_keys=True, separators=(",", ":")).encode()


def compare_archive(rpc, network, fingerprint, records, pin):
    received = capture(rpc, network, fingerprint, records)
    raw = serialize(received)
    require(sha(raw).hex() == pin, "ISBP block or result mismatch")
    return raw


def exercise(tmp, rpc, network, fingerprint, records, expected, window):
    doc = capture(rpc, network, fingerprint, records)
    archive = tmp/"isbp.json"
    with archive.open("xb") as f:
        f.write(serialize(doc))
    pin = sha(archive.read_bytes()).hex()
    first = rebuild(archive, pin, tmp/"index.sqlite")
    second = rebuild(archive, pin, tmp/"recovered.sqlite")
    require(first == second and first["roots_sha256"] == window["roots_sha256"], "Index drift")
    txs = first["transactions"]
    require(len(set(expected)) == 20 and [tx["txid"] for tx in txs] == expected
            and [tx["code"] for tx in txs] == [0, 5] * 10,
            "Expected signed success and insufficient funds in order")
    return dict(first, archive_sha256=pin, group=16, first=records[0]["height"],
                network=network, fingerprint=fingerprint, schema="inpinity.isbp.drill.v0")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", required=True, type=Path)
    parser.add_argument("--expect", required=True, help="Trusted archive SHA-256")
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--database", type=Path, help="New SQLite file")
    mode.add_argument("--audit-replicas", action="store_true",
                      help="Rebuild all replicas in scratch space. Require two filesystems.")
    parser.add_argument("--fallback", action="append", type=Path, default=[])
    args = parser.parse_args()
    if args.audit_replicas:
        audit = audit_replicas([args.archive, *args.fallback], args.expect)
        print(json.dumps(audit, sort_keys=True))
        raise SystemExit(0 if audit["filesystems"] >= 2 else 1)
    if args.fallback:
        selected, index = recover([args.archive, *args.fallback], args.expect, args.database)
        print(json.dumps(dict(source_index=selected, index=index), sort_keys=True))
        raise SystemExit(0)
    print(json.dumps(rebuild(args.archive, args.expect, args.database), sort_keys=True))
