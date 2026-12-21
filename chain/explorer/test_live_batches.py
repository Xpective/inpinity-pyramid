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

    def test_bounded_backfill(self):
        import copy
        obs = Observer()
        self.assertEqual(obs.snapshot(self.read)["backfill"], [])
        for h in range(10, 21):
            for method in ("block", "commit", "block_results"):
                path = f"/{method}?height="
                self.results[path+str(h)] = copy.deepcopy(self.results[path+"9"])
            entry = self.results[f"/block?height={h}"]
            entry["block_id"]["hash"] = f"{h:064x}"
            header = entry["block"]["header"]
            header.update(height=str(h), last_block_id=dict(hash=f"{h-1:064x}"))
            signed = self.results[f"/commit?height={h}"]["signed_header"]
            signed.update(header=header, commit=dict(height=str(h), block_id=entry["block_id"]))
            self.results[f"/block_results?height={h}"]["height"] = str(h)
        self.results["/status"]["sync_info"]["latest_block_height"] = "21"
        obs.next_read = 0
        header["last_block_id"]["hash"] = "ff"*32
        with self.assertRaisesRegex(ValueError, "Broken backfill"):
            obs.snapshot(self.read)
        self.assertEqual(obs.last, 9)
        header["last_block_id"]["hash"] = f"{19:064x}"
        obs.next_read = 0
        rows = obs.snapshot(self.read)["backfill"]
        self.assertEqual([int(r["height"]) for r in rows], list(range(12,20)))
        self.assertTrue(all("pending" not in r and "txs" not in r for r in rows))
