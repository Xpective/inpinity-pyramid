import base64
import unittest

from live_batches import Observer, NETWORK, data_hash


class ObserverTest(unittest.TestCase):
    def setUp(self):
        txs = [bytes([i]) for i in range(17)]
        header = dict(height="9", chain_id=NETWORK, app_hash="ab"*32, version=dict(block="11"),
                      last_block_id=dict(hash="aa"*32), time="2026-12-21T11:00:00Z",
                      data_hash=data_hash(txs).hex())
        block_id = dict(hash="cc"*32)
        self.results = {"/status": dict(node_info=dict(network=NETWORK),
                                        sync_info=dict(latest_block_height="10", catching_up=False)),
                        "/block?height=9": dict(block_id=block_id, block=dict(header=header, data=dict(
                            txs=[base64.b64encode(tx).decode() for tx in txs]))),
                        "/commit?height=9": dict(canonical=True, signed_header=dict(header=header,
                            commit=dict(height="9", block_id=block_id))),
                        "/block_results?height=9": dict(height="9", txs_results=[{}]*16+[{"code":5}]),
                        "/num_unconfirmed_txs": dict(n_txs="23")}

    def read(self, port, path):
        self.assertEqual(port, 26657)
        return {"result": self.results[path]}

    def test_separate_pending_and_failed(self):
        obs = Observer()
        out = obs.snapshot(self.read)
        self.assertEqual((out["height"], out["pending"], out["transactions"]), ("9", "23", 17))
        self.assertEqual(out["failures"], [0,1])
        self.assertEqual(out["previous"], "aa"*32)
        self.assertNotIn("txs", out)
        with self.assertRaisesRegex(ValueError, "rate"):
            obs.snapshot(self.read)

    def test_empty(self):
        block = self.results["/block?height=9"]["block"]
        block["header"]["data_hash"] = data_hash([]).hex()
        block["data"]["txs"] = None
        self.results["/block_results?height=9"]["txs_results"] = None
        self.assertEqual(Observer().snapshot(self.read)["failures"], [])

    def test_drift(self):
        for path, key, bad in [("/block_results?height=9","height","10"),
                               ("/block_results?height=9","txs_results",[]),
                               ("/commit?height=9","canonical",False),
                               ("/num_unconfirmed_txs","n_txs",-1)]:
            obj = self.results[path]
            old, obj[key] = obj[key], bad
            with self.assertRaises(ValueError):
                Observer().snapshot(self.read)
            obj[key] = old
        self.results["/block?height=9"]["block"]["data"]["txs"].reverse()
        with self.assertRaisesRegex(ValueError, "DataHash"):
            Observer().snapshot(self.read)
