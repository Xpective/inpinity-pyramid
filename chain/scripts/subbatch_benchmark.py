"""Measure the offline ISBP implementation, never submit transactions."""
import argparse
import base64
import json
from pathlib import Path
import platform
from statistics import median
import tempfile
from time import perf_counter_ns

from block_evidence import require
from subbatch_archive import rebuild, pinned_bytes, recover
from subbatch_study import Context, GROUPS, build, verify


def timing(fn, rounds):
    require(type(rounds) is int and 1 <= rounds <= 25, "Expected 1..25 runs")
    values = []
    for _ in range(rounds):
        start = perf_counter_ns()
        result = fn()
        values.append(perf_counter_ns()-start)
    return result, int(median(values))


def sample(count, group, rounds):
    require(count in (0, 10, 500, 8192), "Unknown load")
    ctx = Context("study-1", "11"*32, 42, "22"*32, group)
    txs = [i.to_bytes(4, "big") + bytes(296) for i in range(count)]
    target = count-1 if count else None
    (root, leaves, path), build_ns = timing(lambda: build(ctx, txs, target), rounds)
    verify_ns = None
    if count:
        _, verify_ns = timing(lambda: verify(ctx, count, target, txs[target], path, root), rounds)
    return dict(transactions=count, group=group, occupied=len(leaves), root=root.hex(),
                raw_bytes=sum(map(len, txs)), sibling_bytes=len(path)*32,
                build_with_path_ns=build_ns, verify_ns=verify_ns)


def measure(archive, pin, rounds):
    with tempfile.TemporaryDirectory() as folder:
        paths = []
        def run():
            paths.append(Path(folder)/f"index-{len(paths)}.sqlite")
            return rebuild(archive, pin, paths[-1])
        index, elapsed = timing(run, rounds)
        raw = pinned_bytes(archive, pin)
        source = json.loads(raw)
        # Exercise failover without touching the supplied archive or production paths.
        mirror = Path(folder)/"mirror"
        mirror.mkdir()
        replica = mirror/"isbp.json"
        replica.write_bytes(raw)
        damaged = Path(folder)/"damaged.json"
        damaged.write_bytes(raw[:-1])

        def failover():
            paths.append(Path(folder)/f"fallback-{len(paths)}.sqlite")
            selected, restored = recover([damaged, replica], pin, paths[-1])
            require(selected == 1 and restored == index, "Fallback index drift")
            return restored

        direct_size = paths[-1].stat().st_size
        _, fallback_ns = timing(failover, rounds)
        return dict(network=source["network"], archive_sha256=pin, archive_bytes=len(raw),
                    sqlite_bytes=direct_size, fallback_ns=fallback_ns,
                    archive_plus_index_bytes=len(raw)+direct_size,
                    rebuild_blocks_per_second=index["blocks"]*10**9//max(elapsed, 1),
                    index_sha256=index["index_sha256"],
                    blocks=index["blocks"], occupied=index["occupied"], rebuild_ns=elapsed,
                    tx_bytes=sum(len(base64.b64decode(t, validate=True)) for b in source["blocks"] for t in b["txs"]),
                    transactions=len(index["transactions"]),
                    failed=sum(t["code"] != 0 for t in index["transactions"]))


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--rounds", type=int, default=5)
    p.add_argument("--archive", type=Path)
    p.add_argument("--expect")
    args = p.parse_args()
    require(bool(args.archive) == bool(args.expect), "Archive and expected digest must be paired")
    report = dict(schema="inpinity.isbp.benchmark.v0", python=platform.python_version(),
                  host=platform.platform(), cpu=platform.processor(), rounds=args.rounds,
                  statistic="median", mode="offline", synthetic=[
                      sample(n, g, args.rounds) for n in (0,10,500,8192) for g in GROUPS])
    if args.archive:
        report["drill"] = measure(args.archive, args.expect, args.rounds)
    print(json.dumps(report, sort_keys=True))
