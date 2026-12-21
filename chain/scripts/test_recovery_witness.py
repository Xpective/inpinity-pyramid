import base64
import json
from pathlib import Path
import random
import shutil
import tempfile
import unittest

import recovery_witness as w


class RecoveryTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.a, self.b = Path(tmp.name)/"a", Path(tmp.name)/"b"
        self.pyramid = {"genesis_slot_root": base64.b64encode(bytes.fromhex(w.ROOT)).decode(),
                        "genesis_slot_count": "1000000"}

    def export(self, payload="sample"):
        return w.encode({"chain_id": "old", "initial_height": "105", "payload": payload,
                         "app_state": {"pyramid": self.pyramid}})

    def test_fragmented_restore(self):
        raw = self.export(random.Random(7).randbytes(700000).hex())
        trusted = w.archive(raw, self.a)
        self.assertEqual(trusted, w.archive(raw, self.b))
        self.assertGreater(len(list(self.a.glob("*.part"))), 2)
        self.assertEqual(w.availability([self.a, self.b], trusted), (raw, [True, True]))
        part = self.a/"0001.part"
        part.write_bytes(bytes(part.stat().st_size))
        self.assertEqual(w.availability([self.a, self.b], trusted), (raw, [False, True]))
        (self.b/"0000.part").unlink()
        with self.assertRaisesRegex(ValueError, "All archive"):
            w.availability([self.a, self.b], trusted)

    def test_untrusted_manifest_and_inventory(self):
        trusted = w.archive(self.export(), self.a)
        with self.assertRaisesRegex(ValueError, "separate"):
            w.availability([self.a, self.a], trusted)
        shutil.copytree(self.a, self.b)
        (self.b/"extra").touch()
        with self.assertRaisesRegex(ValueError, "inventory"):
            w.recover(self.b, trusted)
        m = self.a/"manifest.json"
        doc = json.loads(m.read_bytes())
        doc["origin"]["network"] = "other"
        m.write_bytes(w.encode(doc))
        with self.assertRaisesRegex(ValueError, "commitment"):
            w.recover(self.a, trusted)
        with self.assertRaisesRegex(ValueError, "identity"):
            w.recover(self.a, w.digest(doc))

    def test_linked_chunk(self):
        trusted = w.archive(self.export(), self.a)
        part = self.a/"0000.part"
        part.rename(self.b)
        part.symlink_to(self.b)
        with self.assertRaisesRegex(ValueError, "archive file"):
            w.recover(self.a, trusted)

    def test_lineage(self):
        raw = self.export()
        doc, ref = w.successor(raw, "old", "fresh", w.sha(raw))
        self.assertEqual(ref["parent"]["genesis_root"], w.ROOT)
        self.assertEqual(ref["genesis_sha256"], w.digest(doc))
        self.assertEqual(doc["chain_id"], "fresh")
        for old, new, origin in [("old", "old", w.sha(raw)), ("old", "", w.sha(raw)),
                                  ("unrelated", "new", w.sha(raw)), ("old", "new", "0"*64)]:
            with self.assertRaises(ValueError):
                w.successor(raw, old, new, origin)

    def test_root_preservation(self):
        for key, value in [("genesis_slot_root", base64.b64encode(bytes(32)).decode()),
                           ("genesis_slot_count", "999999")]:
            old = self.pyramid[key]
            self.pyramid[key] = value
            with self.assertRaisesRegex(ValueError, "Pyramid"):
                w.archive(self.export(), self.a)
            self.pyramid[key] = old

    def test_divergence(self):
        h = {"height": 100, "block_hash": "1"*64, "prior_app_hash": "2"*64}
        nxt = {"height": 101, "previous_block_hash": "1"*64, "prior_app_hash": "3"*64}
        p = w.checkpoint("old", h, nxt)
        self.assertEqual(p["app_hash"], "3"*64)
        points = [("a", p), ("b", p)]
        self.assertEqual(w.agreement(points), w.agreement(points[::-1]))
        for field, value in (("app_hash", "4"*64), ("block", "5"*64), ("root", "0"*64),
                             ("height", 101), ("network", "other")):
            with self.assertRaisesRegex(ValueError, "divergence.*"+field):
                w.agreement(points + [("c", dict(p, **{field: value}))])
        with self.assertRaisesRegex(ValueError, "Duplicate"):
            w.agreement(points + [("a", p)])
        with self.assertRaisesRegex(ValueError, "link"):
            w.checkpoint("old", h, dict(nxt, height=102))

    def test_network_labels(self):
        self.assertEqual(w.label("bitcoin", False), "submitted")
        self.assertEqual(w.label("bitcoin", True, 5), "included")
        self.assertEqual(w.label("bitcoin", True, 6), "confirmed")
        self.assertEqual(w.label("bitcoin", True, 900), "confirmed")
        self.assertEqual(w.label("ethereum", True), "included")
        self.assertEqual(w.label("ethereum", True, beacon_verified=True), "finalized")
        for args in [("ethereum", True, 32), ("bitcoin", True, 6, True),
                     ("ethereum", False, 0, True), ("bitcoin", False, 1),
                     ("unknown", False), ("bitcoin", True, True)]:
            with self.assertRaises(ValueError):
                w.label(*args)

    def test_restore_schedule(self):
        self.assertEqual(w.restore_schedule(9999)["due_count"], 0)
        self.assertEqual(w.restore_schedule(10000)["due_count"], 1)
        self.assertEqual(w.restore_schedule(40001, 10007),
                         dict(due_count=3, next_height="20000", latest_boundary="40000"))
        self.assertEqual(w.restore_schedule(40001, 40000)["due_count"], 0)
        for heights in ((20, 21), (True, 0), (2**63, 0)):
            with self.assertRaises(ValueError):
                w.restore_schedule(*heights)
