"""ISBP V0 offline study. Inputs are ordered raw transactions, never receipts."""
from dataclasses import dataclass
from hashlib import sha256
import base64
import json
import re
from struct import pack

from block_evidence import hash32, number, require

WIDTH = 8192
GROUPS = (1, 4, 8, 16, 32)
MAX = 2**64 - 1


def uint(n, low=0, high=MAX):
    require(type(n) is int and low <= n <= high, "Integer outside profile")
    return n


def occupancy(count, group):
    require(type(group) is int and group in GROUPS, "Unknown group")
    require(uint(count) <= WIDTH * group, "UNSUPPORTED_PROFILE")
    return (count + group - 1) // group


def position(initial, height, index):
    offset = uint(height, uint(initial, 1)) - initial
    global_index = uint(offset * WIDTH + uint(index, 0, WIDTH-1))
    return dict(global_index=global_index, virtual_ns=index * 6_000_000_000 // WIDTH,
                digital_root=(1, 2, 4, 8, 7, 5)[index % 6])


def scenarios():
    for years in (4, 20, 250):
        blocks = years * 5_256_000
        for count in (10, 500, 8192):
            for group in GROUPS:
                used = occupancy(count, group)
                index = blocks * (32 + min(34 * used, WIDTH * 32))
                raw = blocks * count * 300
                yield dict(years=years, blocks=blocks, tx_per_block=count, group=group,
                           occupied=used, tx_bytes=raw, index_bytes=index,
                           root_only_bytes=blocks*32, archive_bytes=raw+blocks*1024+index)


def h(tag, *parts):
    return sha256(b"ISBP\x00" + bytes([tag]) + b"".join(parts)).digest()


def hash_bytes(value):
    require(type(value) is str and re.fullmatch("[0-9a-f]{64}", value), "Expected hash")
    return bytes.fromhex(value)


@dataclass(frozen=True)
class Context:
    chain: str
    fingerprint: str
    height: int
    block_id: str
    group: int = 16

    def prefix(self, count):
        occupancy(count, self.group)
        require(type(self.chain) is str and re.fullmatch("[a-zA-Z0-9._-]{1,50}", self.chain),
                "Invalid chain ID")
        return (pack(">H", len(self.chain)) + self.chain.encode() + hash_bytes(self.fingerprint)
                + pack(">Q", uint(self.height, 1)) + hash_bytes(self.block_id)
                + pack(">BI", self.group, count))


def tx_leaf(index, tx):
    require(type(tx) is bytes, "Expected raw TX")
    return h(0, pack(">I", index), sha256(tx).digest())


def reduce_tree(nodes, width, tag, empty, target, path):
    # Missing nodes form a suffix. Only its default hash per depth is needed.
    while width > 1:
        if target is not None:
            peer = target ^ 1
            path.append(nodes[peer] if peer < len(nodes) else empty)
            target >>= 1
        if len(nodes) % 2:
            nodes.append(empty)
        nodes = [h(tag, nodes[i], nodes[i+1]) for i in range(0, len(nodes), 2)]
        empty = h(tag, empty, empty)
        width //= 2
    return nodes[0] if nodes else empty


def build(ctx, txs, target=None):
    """Return root, occupied outer leaves and optional inner+outer siblings."""
    require(type(txs) in (list, tuple), "Ordered TX sequence required")
    count = len(txs)
    prefix = ctx.prefix(count)
    if target is not None:
        uint(target, 0, count-1)
    group = ctx.group
    leaves, path = [], []
    for start in range(0, count, group):
        nodes = [tx_leaf(i, txs[i]) for i in range(start, min(start+group, count))]
        size = len(nodes)
        local = target-start if target is not None and start <= target < start+size else None
        inner = reduce_tree(nodes, group, 1, h(2), local, path)
        leaves.append(h(3, pack(">HB", start//group, size), inner))
    outer = reduce_tree(leaves.copy(), WIDTH, 5, h(4),
                        None if target is None else target//group, path)
    return h(6, prefix, outer), tuple(leaves), tuple(path)


def verify(ctx, count, index, tx, path, trusted_root):
    prefix = ctx.prefix(count)
    group = ctx.group
    batch, local = divmod(uint(index, 0, count-1), group)
    depth = group.bit_length()-1
    require(type(path) in (tuple, list) and len(path) == depth+13 and
            all(type(v) is bytes and len(v) == 32 for v in path), "Invalid path")
    node = tx_leaf(index, tx)
    for level, peer in enumerate(path[:depth]):
        node = h(1, peer, node) if local >> level & 1 else h(1, node, peer)
    node = h(3, pack(">HB", batch, min(group, count-batch*group)), node)
    for level, peer in enumerate(path[depth:]):
        node = h(5, peer, node) if batch >> level & 1 else h(5, node, peer)
    require(type(trusted_root) is bytes and h(6, prefix, node) == trusted_root, "Wrong proof")
    return True


def replay(rpc, network, fingerprint, records):
    """Compare RPC payloads against a previously checked header window, without finality claims."""
    roots = []
    total = 0
    for row in records:
        height = row["height"]
        response = rpc("block", height=height)
        block = response["block"]
        require(hash32(response["block_id"]["hash"]) == row["block_hash"] and
                number(block["header"]["height"]) == height and
                block["header"]["chain_id"] == network, "Block context mismatch")
        encoded = block["data"]["txs"]
        if encoded is None:
            encoded = []
        require(type(encoded) is list, "Invalid TX array")
        ctx = Context(network, fingerprint, height, row["block_hash"])
        occupancy(len(encoded), ctx.group)
        txs = [base64.b64decode(raw, validate=True) for raw in encoded]
        roots.append(build(ctx, txs)[0])
        total += len(txs)
    require(roots, "Empty window")
    return dict(blocks=len(roots), transactions=total, roots_sha256=sha256(b"".join(roots)).hexdigest())


if __name__ == "__main__":
    print(json.dumps(dict(mode="offline_model", scenarios=list(scenarios())), indent=2))
