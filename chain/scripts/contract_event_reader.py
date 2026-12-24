#!/usr/bin/env python3
"""Read and filter detached Ethereum JSON-RPC receipt logs. No RPC or proof."""
import argparse
import hashlib
import json
from pathlib import Path
import re

SCHEMA = "inpinity.contract-event-observation.v1"
MAX_FILE = 4 * 1024 * 1024
MAX_LOGS = 4096
MAX_DATA = 1024 * 1024


def require(ok, message):
    if not ok:
        raise ValueError(message)


def fixed_hex(value, size):
    require(type(value) is str and len(value) == 2 + size * 2
            and re.fullmatch(r"0x[0-9a-f]+", value) is not None, "invalid hex identity")
    return value


def quantity(value, maximum=2**64 - 1):
    require(type(value) is str and 3 <= len(value) <= 66
            and re.fullmatch(r"0x(?:0|[1-9a-f][0-9a-f]*)", value) is not None,
            "noncanonical quantity")
    n = int(value, 16)
    require(n <= maximum, "quantity overflow")
    return n


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":"),
                                     ensure_ascii=True, allow_nan=False).encode("ascii")).hexdigest()


def review_receipt(receipt, expected, address=None, topic0=None):
    """Expected identity must be independently supplied by the host.

    This checks consistency, not receipt inclusion, finality, chain trust,
    contract code or execution. Never use as authority for asset settlement.
    Validate the entire receipt before applying any display filter.
    """
    require(type(expected) is dict and type(receipt) is dict, "invalid receipt or context")
    chain = quantity(expected.get("chain_id"), 2**256 - 1)
    require(chain > 0, "invalid chain ID")
    genesis = fixed_hex(expected.get("genesis_hash"), 32)
    block = fixed_hex(expected.get("block_hash"), 32)
    tx = fixed_hex(expected.get("tx_hash"), 32)
    height = quantity(expected.get("block_number"))
    tx_index = quantity(expected.get("transaction_index"), 2**32 - 1)
    require(receipt.get("blockHash") == block and receipt.get("transactionHash") == tx
            and quantity(receipt.get("blockNumber")) == height
            and quantity(receipt.get("transactionIndex"), 2**32 - 1) == tx_index,
            "receipt identity mismatch")
    status = quantity(receipt.get("status"), 1)
    if address is not None:
        fixed_hex(address, 20)
    if topic0 is not None:
        fixed_hex(topic0, 32)
    logs = receipt.get("logs")
    require(type(logs) is list and len(logs) <= MAX_LOGS and (status == 1 or not logs),
            "invalid receipt logs or failed execution")
    events, last, data_size = [], None, 0
    for i, log in enumerate(logs):
        require(type(log) is dict and log.get("removed") is False
                and log.get("blockHash") == block and log.get("transactionHash") == tx
                and quantity(log.get("blockNumber")) == height
                and quantity(log.get("transactionIndex"), 2**32 - 1) == tx_index,
                "log identity mismatch or removed log")
        index = quantity(log.get("logIndex"), 2**32 - 1)
        require(last is None or index == last + 1, "nonconsecutive log indices")
        last = index
        emitter = fixed_hex(log.get("address"), 20)
        topics = log.get("topics")
        require(type(topics) is list and len(topics) <= 4, "invalid topics")
        topics = [fixed_hex(t, 32) for t in topics]
        data = log.get("data")
        require(type(data) is str and 2 <= len(data) <= 2 + 2 * MAX_DATA
                and re.fullmatch(r"0x(?:[0-9a-f]{2})*", data) is not None, "invalid log data")
        data_size += (len(data) - 2) // 2
        require(data_size <= MAX_DATA, "receipt data budget exceeded")
        event = {"schema": SCHEMA, "chain_id": str(chain), "genesis_hash": genesis,
                 "block_hash": block, "height": str(height), "transaction_hash": tx,
                 "transaction_index": tx_index, "receipt_log_index": i,
                 "observed_block_log_index": index, "address": emitter,
                 "topics": topics, "data": data}
        event["event_id"] = digest([SCHEMA, str(chain), genesis, tx, i])
        event["content_sha256"] = digest(event)
        if (address is None or emitter == address) and (topic0 is None or (topics and topics[0] == topic0)):
            events.append(event)
    return {"schema": SCHEMA, "status": status, "events": events, "receipt_log_count": len(logs),
            "source": "detached-rpc-observation", "receipt_inclusion_verified": False,
            "execution_verified": False, "finality_verified": False,
            "settlement_authorized": False}


def load_json(path):
    def unique(pairs):
        out = {}
        for k, v in pairs:
            require(k not in out, "duplicate JSON key")
            out[k] = v
        return out
    def invalid(_):
        raise ValueError("nonfinite JSON value")
    with Path(path).open("rb") as f:
        raw = f.read(MAX_FILE + 1)
    require(len(raw) <= MAX_FILE, "JSON file exceeds limit")
    return json.loads(raw.decode("utf-8"), object_pairs_hook=unique, parse_constant=invalid)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--receipt", required=True, type=Path)
    parser.add_argument("--context", required=True, type=Path)
    parser.add_argument("--address")
    parser.add_argument("--topic0")
    args = parser.parse_args()
    print(json.dumps(review_receipt(load_json(args.receipt), load_json(args.context),
                                    args.address, args.topic0), sort_keys=True, indent=2))


if __name__ == "__main__":
    main()
