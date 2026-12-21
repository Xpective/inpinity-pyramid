"""One fixed loopback observation, no raw TX or mempool payloads in the response."""
import base64
import sys
import threading
import time
from pathlib import Path

sys.path.append(str(Path(__file__).resolve().parents[1]/"scripts"))
from block_evidence import NETWORK, block_record, number, require, status_height
from subbatch_archive import data_hash
from recovery_witness import restore_schedule
from block_evidence import hash32
from subbatch_study import occupancy


class Observer:
    def __init__(self):
        self.lock = threading.Lock()
        self.next_read = 0
        self.last = None

    def snapshot(self, reader, *, after=None):
        require(self.lock.acquire(blocking=False), "Observation in progress")
        try:
            return self._sample(reader, after)
        finally:
            self.lock.release()

    def _sample(self, reader, after):
        now = time.monotonic()
        require(now >= self.next_read, "Observation rate exceeded")
        self.next_read = now + 2
        cache = {}

        def rpc(method, **params):
            require(method in ("status", "net_info", "block", "commit", "block_results", "num_unconfirmed_txs"),
                    "Unsupported method")
            path = "/" + method
            if params:
                path += "?height=" + str(number(params["height"]))
            if path not in cache:
                cache[path] = reader(26657, path)["result"]
            return cache[path]

        height = status_height(rpc) - 1
        require(2 <= height < 2**63, "No historical commit")
        tip = height
        if after is None:
            start = height if self.last is None else min(height, max(height-8, self.last+1))
        else:
            require(2 <= number(after) < 2**63, "Invalid page height")
            start = min(height, after+1)
            height = min(height, after+9)
        trail = []
        for h in range(start, height+1):
            item = self._block(rpc, h)
            if trail:
                require(item["previous"] == trail[-1]["block"], "Broken backfill link")
            trail.append(item)
            if h < height:
                cache.clear()
        pending = number(rpc("num_unconfirmed_txs")["n_txs"])
        commit = rpc("commit", height=height)["signed_header"]["commit"]
        flags = [number(sig["block_id_flag"]) for sig in commit.get("signatures", [])]
        require(all(flag in (1, 2, 3) for flag in flags), "Unknown vote flag")
        following = rpc("block", height=height+1)["block"]["header"]
        require(following["chain_id"] == NETWORK and number(following["height"]) == height+1
                and hash32(following["last_block_id"]["hash"]) == trail[-1]["block"],
                "Checkpoint mismatch")
        health = dict(peers=str(number(rpc("net_info")["n_peers"])),
                      signed=flags.count(2), total=len(flags), app_hash=hash32(following["app_hash"]),
                      next_time=following["time"], boundary=restore_schedule(tip)["latest_boundary"])
        if after is None:
            self.last = height
        return dict(trail[-1], pending=str(pending), backfill=trail[:-1],
                    remaining=str(tip-height), health=health)

    @staticmethod
    def _block(rpc, height):
        row = block_record(rpc, height)
        block = rpc("block", height=height)["block"]
        encoded = block["data"]["txs"]
        if encoded is None:
            encoded = []
        require(type(encoded) is list, "Invalid transactions")
        count = len(encoded)
        used = occupancy(count, 16)
        raw = [base64.b64decode(tx, validate=True) for tx in encoded]
        require(data_hash(raw).hex() == block["header"]["data_hash"].lower(), "DataHash mismatch")
        results = rpc("block_results", height=height)
        codes = results.get("txs_results")
        if codes is None:
            codes = []
        require(number(results["height"]) == height and type(codes) is list and len(codes) == count,
                "Invalid result window")
        failures = [0]*used
        for i, result in enumerate(codes):
            require(type(result) is dict, "Missing execution result")
            code = number(result.get("code", 0))
            require(code < 2**32, "Invalid execution code")
            failures[i//16] += int(code != 0)
        return dict(network=NETWORK, height=str(height), block=row["block_hash"],
                    previous=row["previous_block_hash"], timestamp=block["header"]["time"], transactions=count,
                    failures=failures, group=16)
