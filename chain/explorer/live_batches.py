"""One fixed loopback observation, no raw TX or mempool payloads in the response."""
import base64
import sys
import threading
import time
from pathlib import Path

sys.path.append(str(Path(__file__).resolve().parents[1]/"scripts"))
from block_evidence import NETWORK, block_record, number, require, status_height
from subbatch_archive import data_hash
from subbatch_study import occupancy


class Observer:
    def __init__(self):
        self.lock = threading.Lock()
        self.next_read = 0
        self.last = None

    def snapshot(self, reader):
        require(self.lock.acquire(blocking=False), "Observation in progress")
        try:
            return self._sample(reader)
        finally:
            self.lock.release()

    def _sample(self, reader):
        now = time.monotonic()
        require(now >= self.next_read, "Observation rate exceeded")
        self.next_read = now + 2
        cache = {}

        def rpc(method, **params):
            require(method in ("status", "block", "commit", "block_results", "num_unconfirmed_txs"),
                    "Unsupported method")
            path = "/" + method
            if params:
                path += "?height=" + str(number(params["height"]))
            if path not in cache:
                cache[path] = reader(26657, path)["result"]
            return cache[path]

        height = status_height(rpc) - 1
        require(2 <= height < 2**63, "No historical commit")
        # Serve recent summaries to all tabs. Only a bounded suffix is fetched.
        start = height if self.last is None else min(height, max(height-8, self.last+1))
        trail = []
        for h in range(start, height+1):
            item = self._block(rpc, h)
            if trail:
                require(item["previous"] == trail[-1]["block"], "Broken backfill link")
            trail.append(item)
            cache.clear()
        pending = number(rpc("num_unconfirmed_txs")["n_txs"])
        self.last = height
        return dict(trail[-1], pending=str(pending), backfill=trail[:-1])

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
