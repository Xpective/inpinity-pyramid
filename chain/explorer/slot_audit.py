"""Loopback Explorer reads. Only the immutable draft Genesis tree is cached."""
from collections import deque
import hashlib
import json
import math
from pathlib import Path
import re
import sys
import threading
import time

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from scripts import genesis_merkle as merkle

MANIFEST = "450ae2a6de5f8cad170aeb1f5a80304671507879d4015feec13b181150f79b39"
NETWORK = "inpinity-pyramid-1"


class Audit:
    def __init__(self):
        self.lock = threading.Lock()
        self.requests = deque()
        self.tree = None

    def load(self, base, expected):
        data = merkle.load_genesis_artifacts(base)
        # Packed levels keep the retained tree near 64 MiB.
        leaves = bytearray()
        for leaf in merkle.genesis_leaf_hashes(data):
            leaves.extend(leaf)
        leaves.extend(merkle.PADDING_HASH * (2**20 - 1_000_000))
        levels = [leaves]
        while len(levels[-1]) > 32:
            prev = levels[-1]
            level = bytearray()
            for i in range(0, len(prev), 64):
                level.extend(merkle.internal_hash(prev[i:i+32], prev[i+32:i+64]))
            levels.append(level)
        if levels[-1].hex() != expected or len(levels) != 21:
            raise ValueError("root mismatch")
        self.tree = data, levels

    def page(self, base, expected, start, count):
        if not (1 <= start <= 1_000_000 and 1 <= count <= 8 and start+count <= 1_000_001):
            raise ValueError("range")
        if not self.lock.acquire(False):
            return 429, {"error": "proof service busy"}
        try:
            now = time.monotonic()
            while self.requests and self.requests[0] <= now-60:
                self.requests.popleft()
            if len(self.requests) >= 30:
                return 429, {"error": "proof request limit"}
            self.requests.append(now)
            raw = (base / "manifest.json").read_bytes()
            if hashlib.sha256(raw).hexdigest() != MANIFEST:
                raise ValueError("manifest mismatch")
            if self.tree is None:
                self.load(base, expected)
            data, levels = self.tree
            items = []
            for i in range(start-1, start-1+count):
                row = math.isqrt(i)+1
                pi, phi = (3, 1) if not i else (data.pi_digits[i-1]-48, data.phi_digits[i-1]-48)
                siblings = []
                for depth, layer in enumerate(levels[:-1]):
                    offset = ((i >> depth) ^ 1)*32
                    siblings.append(layer[offset:offset+32].hex())
                items.append(dict(row=row, position=i-(row-1)**2+1, pi=pi, phi=phi, siblings=siblings))
            end = start+count
            return 200, dict(network=NETWORK, root=expected, version=1, manifest=raw.decode(),
                             items=items, next_slot=end if end <= 1_000_000 else None)
        finally:
            self.lock.release()

    def read(self, path, server, expected):
        if path == "peers":
            n = str(server.reader(26657, "/net_info")["result"]["n_peers"])
            if not re.fullmatch(r"[0-9]{1,6}", n):
                raise ValueError("peer count")
            return 200, {"peers": int(n)}
        match = re.fullmatch(r"checkpoint/([1-9][0-9]{0,14})", path)
        if match:
            height = int(match[1])
            header = server.reader(26657, f"/block?height={height+1}")["result"]["block"]["header"]
            if (header["chain_id"] != NETWORK or str(header["height"]) != str(height+1)
                    or not re.fullmatch("[a-fA-F0-9]{64}", header["app_hash"])):
                raise ValueError("checkpoint")
            return 200, dict(network=NETWORK, height=str(height), app_hash=header["app_hash"].lower())
        match = re.fullmatch(r"proof/([1-9][0-9]{0,6})/([1-8])", path)
        if match and int(match[1])+int(match[2]) <= 1_000_001:
            return self.page(server.root / "artifacts/genesis", expected, int(match[1]), int(match[2]))
        return 400, {"error": "invalid audit path"}
