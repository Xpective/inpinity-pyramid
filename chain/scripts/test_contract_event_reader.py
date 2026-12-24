from copy import deepcopy
import tempfile
from pathlib import Path
import unittest
import contract_event_reader as r


class ContractEventTests(unittest.TestCase):
    def setUp(self):
        self.a, self.b = "0x" + "11" * 20, "0x" + "22" * 20
        self.topic = "0x" + "33" * 32
        self.ctx = {"chain_id": "0x123", "genesis_hash": "0x" + "aa" * 32,
                    "block_hash": "0x" + "bb" * 32, "tx_hash": "0x" + "cc" * 32,
                    "block_number": "0x10", "transaction_index": "0x2"}
        self.receipt = {"blockHash": self.ctx["block_hash"], "transactionHash": self.ctx["tx_hash"],
                        "blockNumber": "0x10", "transactionIndex": "0x2", "status": "0x1"}
        self.receipt["logs"] = [dict(self.receipt, address=address, topics=[self.topic],
                                     data="0x0123", logIndex=hex(7+i), removed=False)
                                for i, address in enumerate((self.a, self.b))]

    def test_address_topic_and_position(self):
        out = r.review_receipt(self.receipt, self.ctx)
        self.assertEqual(len(out["events"]), 2)
        filtered = r.review_receipt(self.receipt, self.ctx, self.b, self.topic)
        self.assertEqual(filtered["events"], out["events"][1:])
        self.assertEqual(filtered["events"][0]["receipt_log_index"], 1)
        self.assertEqual(filtered["receipt_log_count"], 2)
        self.assertEqual(r.review_receipt(self.receipt, self.ctx, topic0="0x"+"44"*32)["events"], [])
        for flag in ("receipt_inclusion_verified", "execution_verified", "finality_verified", "settlement_authorized"):
            self.assertFalse(out[flag])

    def test_receipt_identity(self):
        for key, value in (("blockHash", "0x"+"00"*32), ("transactionHash", "0x"+"00"*32),
                           ("blockNumber", "0x010"), ("transactionIndex", "0x3"), ("status", "0x2")):
            with self.subTest(key=key), self.assertRaises(ValueError):
                r.review_receipt(dict(self.receipt, **{key: value}), self.ctx)

    def test_invalid_unselected_logs_rejected(self):
        for key, value in (("removed", True), ("logIndex", "0x7"), ("address", "0x01"),
                           ("data", "0x1"), ("topics", [self.topic]*5), ("blockHash", "0x"+"ee"*32)):
            receipt = deepcopy(self.receipt)
            receipt["logs"][1][key] = value
            with self.subTest(key=key), self.assertRaises(ValueError):
                r.review_receipt(receipt, self.ctx, self.a)

    def test_failed_execution_and_limits(self):
        with self.assertRaises(ValueError):
            r.review_receipt(dict(self.receipt, status="0x0"), self.ctx)
        self.assertEqual(r.review_receipt(dict(self.receipt, status="0x0", logs=[]), self.ctx)["events"], [])
        receipt = deepcopy(self.receipt)
        receipt["logs"][0]["data"] = "0x" + "aa"*(r.MAX_DATA+1)
        with self.assertRaises(ValueError):
            r.review_receipt(receipt, self.ctx)
        with self.assertRaises(ValueError):
            r.review_receipt(dict(self.receipt, logs=[{}]*(r.MAX_LOGS+1)), self.ctx)

    def test_chain_scope_and_reorg_identity(self):
        a = r.review_receipt(self.receipt, self.ctx)["events"][0]
        other = r.review_receipt(self.receipt, dict(self.ctx, chain_id="0x124"))["events"][0]
        self.assertNotEqual(a["event_id"], other["event_id"])
        receipt = deepcopy(self.receipt)
        block = "0x"+"dd"*32
        receipt["blockHash"] = block
        for log in receipt["logs"]:
            log["blockHash"] = block
        later = r.review_receipt(receipt, dict(self.ctx, block_hash=block))["events"][0]
        self.assertEqual(a["event_id"], later["event_id"])
        self.assertNotEqual(a["content_sha256"], later["content_sha256"])

    def test_strict_json(self):
        with tempfile.TemporaryDirectory() as tmp:
            p = Path(tmp)/"test.json"
            for raw in (b'{"a":1,"a":2}', b'{"a":NaN}', b'\xff', b' '*(r.MAX_FILE+1)):
                p.write_bytes(raw)
                with self.assertRaises(ValueError):
                    r.load_json(p)
            p.write_text('{"a":1}')
            self.assertEqual(r.load_json(p), {"a":1})


if __name__ == "__main__":
    unittest.main()
